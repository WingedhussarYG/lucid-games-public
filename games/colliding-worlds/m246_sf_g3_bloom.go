package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	biomatTC    = 11.5
	biomatBud   = 8.0
	biomatGrow  = 0.4
	biomatShrnk = 0.5
)

type sfGameExt struct {
	biomat *sfBiomat
	pyl    map[int][]*Ent
	pylT   float64
	pylN   int
	pylOK  bool
}

type biomatSrc struct {
	x, y, r, max float64
	mark         int
}

type sfBiomat struct {
	w, h int
	sive []float32
	jit  []float32
	srcs map[int]*biomatSrc
	gone []*biomatSrc
	ver  int
	gen  int
	t    float64
}

func biomatFreeK(k BKind) bool {
	switch k {
	case BTownCenter, BMill, BLumber, BMining, BDock, BFishTrap, BHouse:
		return true
	}
	return wallFam(k) != 0
}

func sfBiomatFac(p *Player) bool {
	return p != nil && p.Civ.SF != nil && p.Civ.SF.Key == "kabilavanguard"
}

func (g *Game) biomatRadius(e *Ent) float64 {
	if ith17BiomatSource(e) {
		return biomatBud
	}
	if e.Owner < 0 || e.Owner >= len(g.P) || !sfBiomatFac(g.P[e.Owner]) {
		return 0
	}
	switch {
	case e.BK == BTownCenter:
		return biomatTC
	case e.BK == BTower:
		return biomatBud
	case e.BK == BHouse:
		return biomatTC
	case isFieldK(e.BK) || biomatFreeK(e.BK):
		return 0
	}
	return float64(e.Size)/2 + 2.5
}

func newBiomat(g *Game) *sfBiomat {
	w, h := g.Map.W, g.Map.H
	c := &sfBiomat{w: w, h: h, sive: make([]float32, w*h), jit: make([]float32, w*h), srcs: map[int]*biomatSrc{}}

	cell := func(i, j int) float64 {
		v := uint32(i*73856093) ^ uint32(j*19349663) ^ 0x9e3779b9
		v ^= v >> 13
		v *= 0x5bd1e995
		v ^= v >> 15
		return float64(v&0xffff) / 65535
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			fx, fy := float64(x)/3, float64(y)/3
			i, j := int(fx), int(fy)
			u, v := fx-float64(i), fy-float64(j)
			u, v = u*u*(3-2*u), v*v*(3-2*v)
			a := cell(i, j) + (cell(i+1, j)-cell(i, j))*u
			b := cell(i, j+1) + (cell(i+1, j+1)-cell(i, j+1))*u
			c.jit[y*w+x] = float32((a + (b-a)*v - 0.5) * 2.6)
		}
	}

	for _, e := range g.Kuli {
		if !e.Dead && (e.T == EBuilding && e.Built || ith17BiomatSource(e)) {
			if r := g.biomatRadius(e); r > 0 {
				c.srcs[e.ID] = &biomatSrc{x: e.CX(), y: e.CY(), r: r, max: r}
			}
		}
	}
	c.rebuild(g)
	return c
}

func (g *Game) updateBiomat(dt float64) {
	c := g.sfx.biomat
	if c == nil || c.w != g.Map.W || c.h != g.Map.H {
		has := false
		for _, p := range g.P {
			if sfBiomatFac(p) {
				has = true
			}
		}
		if !has {
			return
		}
		g.sfx.biomat = newBiomat(g)
		return
	}
	c.t += dt
	if c.t < 0.25 {
		return
	}
	step := c.t
	c.t = 0
	c.gen++
	changed := false
	for _, e := range g.Kuli {
		if e.Dead || !(e.T == EBuilding && e.Built || ith17BiomatSource(e)) {
			continue
		}
		max := g.biomatRadius(e)
		if max <= 0 {
			continue
		}
		s := c.srcs[e.ID]
		if s == nil {
			s = &biomatSrc{x: e.CX(), y: e.CY(), r: math.Min(max, float64(e.Size)/2+0.8)}
			c.srcs[e.ID] = s
			changed = true
		}
		s.max, s.mark = max, c.gen
		if s.r < s.max {
			s.r = math.Min(s.max, s.r+biomatGrow*step)
			changed = true
		} else if s.r > s.max {
			s.r = s.max
			changed = true
		}
	}
	for id, s := range c.srcs {
		if s.mark != c.gen {
			delete(c.srcs, id)
			c.gone = append(c.gone, s)
		}
	}
	k := 0
	for _, s := range c.gone {
		s.r -= biomatShrnk * step
		changed = true
		if s.r > 0 {
			c.gone[k] = s
			k++
		}
	}
	c.gone = c.gone[:k]
	if changed {
		c.rebuild(g)
	}
}

func (c *sfBiomat) rebuild(g *Game) {
	for i := range c.sive {
		c.sive[i] = 0
	}
	stamp := func(s *biomatSrc) {
		if s.r <= 0 {
			return
		}
		js := math.Min(1, s.r/6)
		x0, x1 := max(0, int(s.x-s.r-3)), min(c.w-1, int(s.x+s.r+3))
		y0, y1 := max(0, int(s.y-s.r-3)), min(c.h-1, int(s.y+s.r+3))
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				i := y*c.w + x
				if g.Map.T[i] == TWater {
					continue
				}
				d := math.Hypot(float64(x)+0.5-s.x, float64(y)+0.5-s.y) + float64(c.jit[i])*js
				v := float32(math.Max(0, math.Min(1, (s.r-d)*0.7+0.5)))
				if v > c.sive[i] {
					c.sive[i] = v
				}
			}
		}
	}
	for _, s := range c.srcs {
		stamp(s)
	}
	for _, s := range c.gone {
		stamp(s)
	}
	c.ver++
}

func (g *Game) onBiomat(x, y, s int) bool {
	c := g.sfx.biomat
	if c == nil {
		return false
	}
	for ty := y; ty < y+s; ty++ {
		for tx := x; tx < x+s; tx++ {
			if tx < 0 || ty < 0 || tx >= c.w || ty >= c.h || c.sive[ty*c.w+tx] < 0.5 {
				return false
			}
		}
	}
	return true
}

func (g *Game) sfPlaceOK(p *Player, k BKind, x, y, s int) bool {
	if sfBiomatFac(p) && !biomatFreeK(k) && !g.onBiomat(x, y, s) {
		return false
	}
	if sfPowerFac(p) && powerNeedK(k) && !g.powerAt(p.ID, float64(x)+float64(s)/2, float64(y)+float64(s)/2) {
		return false
	}
	return true
}

func (g *Game) sfPlaceWhy(p *Player, k BKind, x, y int) string {
	s := bldSize(p.Civ, k)
	if g.iceUnder(k, x, y, s) {
		return seaIceWhy
	}
	if sfBiomatFac(p) && !biomatFreeK(k) && !bdefs[k].Water && !g.onBiomat(x, y, s) {
		return "군락 살막 위에만 지을 수 있습니다."
	}
	if sfPowerFac(p) && powerNeedK(k) && !bdefs[k].Water && !g.powerAt(p.ID, float64(x)+float64(s)/2, float64(y)+float64(s)/2) {
		return "동력탑 동력장 안에만 지을 수 있습니다."
	}
	return ""
}

type sfRenderExt struct {
	tex *ebiten.Image
	pix []byte
	src *sfBiomat
	ver int
}

func (r *Renderer) biomatImage(g *Game) *ebiten.Image {
	c := g.sfx.biomat
	if c == nil || c.w != r.mapW || c.h != r.mapW {
		return nil
	}
	x := &r.sfx
	if x.tex == nil || x.tex.Bounds().Dx() != c.w {
		if x.tex != nil {
			x.tex.Deallocate()
		}
		x.tex = ebiten.NewImage(c.w, c.h)
		x.pix = make([]byte, c.w*c.h*4)
		x.src = nil
	}
	if x.src != c || x.ver != c.ver {
		x.src, x.ver = c, c.ver
		for i, v := range c.sive {
			x.pix[i*4] = byte(v * 255)
			x.pix[i*4+3] = 255
		}
		x.tex.WritePixels(x.pix)
	}
	return x.tex
}
