package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	wxNone = iota
	wxSnow
	wxSand
	wxAsh
	wxSpore
	wxRain
	wxSmog
	wxRift
	wxDust
)

const (
	dtNone = iota
	dtSand
	dtSnow
	dtDeck
	dtVolcano
	dtBiomat
	dtIce
	dtRubble
)

type planetFX struct {
	Weather int
	Detail  int
	Clouds  float64
	Haze    RGB
}

var planetFXs = map[string]planetFX{
	"p_podugap": {wxSnow, dtIce, .46, RGB{}},
	"p_pakobar": {wxSand, dtSand, 0.25, RGB{}}, "p_razosa": {wxNone, dtNone, 0.6, RGB{}}, "p_tosime": {wxSnow, dtSnow, 0.4, RGB{}},
	"p_mupuvo": {wxSpore, dtNone, 0.5, RGB{}}, "p_vigila": {wxSpore, dtNone, 0.5, RGB{}}, "p_latusep": {wxSpore, dtNone, 0.55, RGB{}},
	"p_tapezuk": {wxDust, dtRubble, 0.2, RGB{0.55, 0.3, 0.15}}, "p_vireluk": {wxRain, dtDeck, 0.8, RGB{0.35, 0.45, 0.55}}, "p_divovuf": {wxSpore, dtBiomat, 0.7, RGB{0.25, 0.35, 0.2}},
	"p_ravogal": {wxSpore, dtBiomat, 0.5, RGB{}}, "p_ludipar": {wxAsh, dtVolcano, 0.3, RGB{0.5, 0.15, 0.05}}, "p_dadotev": {wxSmog, dtDeck, 0.3, RGB{0.45, 0.4, 0.3}},
	"p_bitates": {wxSand, dtSand, 0.15, RGB{0.6, 0.4, 0.2}}, "p_naruvit": {wxSpore, dtRubble, 0.35, RGB{0.2, 0.45, 0.15}}, "p_simupa": {wxAsh, dtVolcano, 0.35, RGB{0.45, 0.12, 0.05}},
	"p_zikafe": {wxNone, dtNone, 0.5, RGB{}}, "p_veronad": {wxDust, dtRubble, 0.3, RGB{}}, "p_zurimad": {wxDust, dtRubble, 0.4, RGB{}},
	"e_forge": {wxAsh, dtDeck, 0.4, RGB{0.45, 0.25, 0.1}}, "e_city": {wxSmog, dtDeck, 0.35, RGB{0.4, 0.38, 0.32}}, "e_ice": {wxSnow, dtIce, 0.45, RGB{}},
	"e_desert": {wxSand, dtSand, 0.15, RGB{}}, "e_agri": {wxNone, dtNone, 0.6, RGB{}}, "e_temperate": {wxNone, dtNone, 0.6, RGB{}},
	"e_ocean": {wxRain, dtNone, 0.7, RGB{}}, "e_hulk": {wxNone, dtDeck, 0, RGB{0.15, 0.2, 0.3}}, "e_mining": {wxDust, dtRubble, 0.3, RGB{}},
	"e_ruins": {wxDust, dtRubble, 0.45, RGB{}}, "e_senike": {wxRift, dtVolcano, 0.5, RGB{0.35, 0.1, 0.4}}, "e_zikikar": {wxSpore, dtNone, 0.65, RGB{}},
	"e_jungle": {wxSpore, dtBiomat, 0.6, RGB{0.2, 0.35, 0.15}},
}

func curPlanetFX() planetFX {
	if curPlanet == nil {
		return planetFX{}
	}
	return planetFXs[curPlanet.Key]
}

type wxPart struct {
	x, y, vx, vy, s, ph float64
	ember               bool
}

type weather struct {
	kind   int
	ps     []wxPart
	camX   float64
	camY   float64
	clock  float64
	img    *ebiten.Image
	streak *ebiten.Image
	flake  *ebiten.Image
}

func (r *Renderer) drawWeather(dst *ebiten.Image, g *Game) {
	fx := curPlanetFX()
	w := &r.wx
	if w.img == nil {
		dot := image.NewRGBA(image.Rect(0, 0, 8, 8))
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				d := math.Hypot(float64(x)-3.5, float64(y)-3.5) / 4
				a := clamp01(1 - d)
				dot.Set(x, y, color.NRGBA{255, 255, 255, uint8(255 * a * a)})
			}
		}
		st := image.NewRGBA(image.Rect(0, 0, 16, 2))
		for x := 0; x < 16; x++ {
			a := math.Sin(float64(x) / 15 * math.Pi)
			st.Set(x, 0, color.NRGBA{255, 255, 255, uint8(200 * a)})
			st.Set(x, 1, color.NRGBA{255, 255, 255, uint8(120 * a)})
		}
		w.img, w.streak = ebiten.NewImageFromImage(dot), ebiten.NewImageFromImage(st)
	}
	W, H := float64(r.W), float64(r.H)
	if fx.Haze != (RGB{}) {
		vector.FillRect(dst, float32(r.OX), float32(r.OY), float32(W), float32(H), color.NRGBA{uint8(fx.Haze.R * 255), uint8(fx.Haze.G * 255), uint8(fx.Haze.B * 255), 16}, false)
	}
	frostward := g.Map.Kind == "p_podugap"
	if fx.Weather == wxNone || r.S < 0.3 && !frostward {
		return
	}
	dt := r.clock - w.clock
	if dt <= 0 || dt > 0.25 {
		dt = 1.0 / 60
	}
	w.clock = r.clock
	n := int(math.Min(260, W*H/6500))
	if frostward {
		n = int(math.Min(290, math.Max(24, W*H/4200)))
		if w.flake == nil {
			flake := image.NewNRGBA(image.Rect(0, 0, 10, 10))
			for y := 0; y < 10; y++ {
				for x := 0; x < 10; x++ {
					d := math.Hypot(float64(x)-4.5, float64(y)-4.5) / 5
					edge := clamp01((d - .38) * 2)
					flake.SetNRGBA(x, y, color.NRGBA{uint8(255 - 108*edge), uint8(255 - 78*edge), uint8(255 - 44*edge), uint8(255 * clamp01((1-d)*2.8))})
				}
			}
			w.flake = ebiten.NewImageFromImage(flake)
		}
	}
	if w.kind != fx.Weather || len(w.ps) != n {
		w.kind, w.ps = fx.Weather, make([]wxPart, n)
		for i := range w.ps {
			w.ps[i] = wxSpawn(fx.Weather, fxHash(i, 3, 9)*W, fxHash(i, 5, 7)*H, i)
		}
		w.camX, w.camY = r.CamX, r.CamY
	}

	dx, dy := (r.CamX-w.camX)*r.S, (r.CamY-w.camY)*r.S
	w.camX, w.camY = r.CamX, r.CamY
	for i := range w.ps {
		p := &w.ps[i]
		p.ph += dt
		p.x += p.vx*dt - dx
		p.y += p.vy*dt - dy
		if fx.Weather == wxSnow || fx.Weather == wxAsh && !p.ember {
			p.x += math.Sin(p.ph*1.3+float64(i)) * 12 * dt
		}
		if p.x < -20 || p.x > W+20 || p.y < -20 || p.y > H+20 {
			*p = wxSpawn(fx.Weather, math.Mod(p.x+W+40, W+40)-20, math.Mod(p.y+H+40, H+40)-20, i+int(r.clock*60))
			if fx.Weather == wxSnow || fx.Weather == wxRain || fx.Weather == wxAsh && !p.ember {
				p.y = -10
			}
		}
		x, y := float64(r.OX)+p.x, float64(r.OY)+p.y
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		var c RGB
		a := 0.8
		img := w.img
		switch fx.Weather {
		case wxSnow:
			c = RGB{1, 1, 1}
			if frostward {
				img = w.flake
				size := (p.s + 1.4) * math.Min(1.3, .74+.34*r.S)
				op.GeoM.Scale(size/10, size/10)
			} else {
				op.GeoM.Scale(p.s/8, p.s/8)
			}
		case wxRain:
			img, c, a = w.streak, RGB{0.75, 0.85, 1}, 0.45
			op.GeoM.Scale(p.s/16*1.6, 1)
			op.GeoM.Rotate(1.25)
		case wxSand, wxDust:
			img, c, a = w.streak, RGB{0.95, 0.82, 0.6}, 0.35
			if fx.Weather == wxDust {
				img, a = w.img, 0.25
				op.GeoM.Scale(p.s/8, p.s/8)
			} else {
				op.GeoM.Scale(p.s/16*2, 1)
				op.GeoM.Rotate(0.08)
			}
		case wxAsh:
			c, a = RGB{0.6, 0.58, 0.55}, 0.7
			if p.ember {
				c, a = RGB{1, 0.55, 0.2}, 0.9*(0.6+0.4*math.Sin(p.ph*6))
				op.Blend = ebiten.BlendLighter
			}
			op.GeoM.Scale(p.s/8, p.s/8)
		case wxSpore:
			c, a = RGB{0.85, 1, 0.6}, 0.35+0.25*math.Sin(p.ph*2+float64(i))
			op.Blend = ebiten.BlendLighter
			op.GeoM.Scale(p.s/8, p.s/8)
		case wxSmog:
			c, a = RGB{0.7, 0.68, 0.6}, 0.18
			op.GeoM.Scale(p.s/8*3, p.s/8*3)
		case wxRift:
			c, a = RGB{0.8, 0.4, 1}, 0.5+0.3*math.Sin(p.ph*3+float64(i))
			op.Blend = ebiten.BlendLighter
			op.GeoM.Scale(p.s/8, p.s/8)
		}
		op.GeoM.Translate(x, y)
		op.ColorScale.Scale(float32(c.R*a), float32(c.G*a), float32(c.B*a), float32(a))
		dst.DrawImage(img, op)
	}
}

func wxSpawn(kind int, x, y float64, i int) wxPart {
	h := func(k int) float64 { return fxHash(i, k, kind) }
	p := wxPart{x: x, y: y, ph: h(1) * 10}
	switch kind {
	case wxSnow:
		p.vx, p.vy, p.s = -8+h(2)*6, 22+h(3)*22, 2+h(4)*2.5
	case wxRain:
		p.vx, p.vy, p.s = -120, 420+h(3)*120, 10+h(4)*8
	case wxSand:
		p.vx, p.vy, p.s = 160+h(2)*120, 8+h(3)*10, 8+h(4)*10
	case wxDust:
		p.vx, p.vy, p.s = 18+h(2)*20, -4+h(3)*8, 2+h(4)*3
	case wxAsh:
		p.ember = h(5) < 0.25
		if p.ember {
			p.vx, p.vy, p.s = -6+h(2)*12, -26-h(3)*24, 1.5+h(4)*1.5
		} else {
			p.vx, p.vy, p.s = -10+h(2)*8, 16+h(3)*14, 1.8+h(4)*2
		}
	case wxSpore:
		p.vx, p.vy, p.s = -6+h(2)*12, -8-h(3)*8, 1.8+h(4)*2.2
	case wxSmog:
		p.vx, p.vy, p.s = 6+h(2)*6, -2+h(3)*4, 6+h(4)*6
	case wxRift:
		p.vx, p.vy, p.s = -10+h(2)*20, -14-h(3)*10, 1.5+h(4)*2.5
	}
	return p
}
