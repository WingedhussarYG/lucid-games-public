package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	gxmTexW, gxmTexH   = 256, 128
	gxmXtrW, gxmXtrH   = 128, 64
	gxmMargin          = 1.18
	gxmRingW, gxmRingH = 160, 48
	gxmBuildBudget     = 1
)

type gxmGlobeCache struct {
	day, aux map[int][]byte
	key      map[int]string
	rev      map[int]int
	Builds   int
}

var gxmLookC = map[*Planet]*gxmLook{}

var gxmMoonLookC = gxmMoonLook()

func gxmLookFor(sp *Planet) *gxmLook {
	lk := gxmLookC[sp]
	if lk == nil {
		lk = gxmLookOf(sp)
		gxmLookC[sp] = lk
	}
	return lk
}

func gxmPlanetSeed(gx *Galaxy, pi int) uint32 {
	pl := &gx.Planets[pi]
	return gxmHashStr(pl.Name+"|"+pl.Env) ^ uint32(pi)*7919 ^ uint32(gx.Seed)*2654435761
}

func gxmLights(pl *GxPlanet) []gxmLight {
	var out []gxmLight
	for _, g := range pl.Regions {
		k := .22
		if g.Owner >= 0 {
			k = .55 + .15*float64(g.Value)
		}
		if g.Capital {
			k += .35
		}
		out = append(out, gxmLight{g.X, g.Y, k})
	}
	return out
}

func gxmOwnersKey(pl *GxPlanet) string {
	b := make([]byte, 0, len(pl.Regions)*4)
	for _, g := range pl.Regions {
		b = strconv.AppendInt(b, int64(g.Owner), 10)
		if g.Capital {
			b = append(b, 'c')
		}
		b = append(b, ',')
	}
	return string(b)
}

func (c *gxmGlobeCache) get(gx *Galaxy, pi int, budget *int) (day, aux []byte, rev int) {
	if c.day == nil {
		c.day, c.aux, c.key, c.rev = map[int][]byte{}, map[int][]byte{}, map[int]string{}, map[int]int{}
	}
	pl := &gx.Planets[pi]
	key := pl.Env + "|" + gxmOwnersKey(pl)
	if c.key[pi] == key && c.day[pi] != nil {
		return c.day[pi], c.aux[pi], c.rev[pi]
	}
	if budget != nil {
		if *budget <= 0 {
			return c.day[pi], c.aux[pi], c.rev[pi]
		}
		*budget--
	}
	lk := gxmLookFor(sfPlanetByKey[pl.Env])
	c.day[pi], c.aux[pi] = gxmGlobe(lk, gxmPlanetSeed(gx, pi), gxmTexW, gxmTexH, gxmLights(pl))
	c.key[pi] = key
	c.rev[pi]++
	c.Builds++
	return c.day[pi], c.aux[pi], c.rev[pi]
}

type gxmSurfCache struct {
	base             map[int]*gxmSurf
	baseKey          map[int]string
	pix, fx          map[int][]byte
	key              map[int]string
	rev              map[int]int
	Builds, Composes int
}

func (c *gxmSurfCache) get(gx *Galaxy, pi, size int) (pix, fx []byte, rev int) {
	if c.base == nil {
		c.base, c.baseKey, c.pix, c.fx, c.key, c.rev = map[int]*gxmSurf{}, map[int]string{}, map[int][]byte{}, map[int][]byte{}, map[int]string{}, map[int]int{}
	}
	pl := &gx.Planets[pi]
	seed := gxmPlanetSeed(gx, pi)
	bk := fmt.Sprint(pl.Env, "|", size, "|", seed)
	if c.baseKey[pi] != bk || c.base[pi] == nil {
		c.base[pi] = gxmSurfBase(gxmLookFor(sfPlanetByKey[pl.Env]), seed, pl, size)
		c.baseKey[pi] = bk
		c.key[pi] = ""
		c.Builds++
	}
	sel := -1
	if gx.SelP == pi {
		sel = gx.SelR
	}
	key := fmt.Sprint(bk, "|", gxmOwnersKey(pl), "|", sel)
	if c.key[pi] == key && c.pix[pi] != nil {
		return c.pix[pi], c.fx[pi], c.rev[pi]
	}
	col := func(o int) (RGB, bool) {
		if o < 0 || o >= len(gx.Fac) {
			return RGB{}, false
		}
		return playerColors[gx.Fac[o].Color%8], true
	}
	c.pix[pi], c.fx[pi] = c.base[pi].Compose(pl, col, sel, seed)
	c.key[pi] = key
	c.rev[pi]++
	c.Composes++
	return c.pix[pi], c.fx[pi], c.rev[pi]
}

type gxmImg struct {
	img *ebiten.Image
	rev int
}

func (g *gxmImg) set(pix []byte, w, h, rev int) *ebiten.Image {
	if g.img == nil || g.img.Bounds().Dx() != w || g.img.Bounds().Dy() != h {
		if g.img != nil {
			g.img.Deallocate()
		}
		g.img = ebiten.NewImage(w, h)
		g.rev = -1
	}
	if g.rev != rev {
		g.img.WritePixels(pix)
		g.rev = rev
	}
	return g.img
}

type gxmStar struct {
	X, Y, R, Ph, F float64
	C              RGB
}

type gxmState struct {
	gx              *Galaxy
	globes          gxmGlobeCache
	surfs           gxmSurfCache
	day, aux, still map[int]*gxmImg
	surfImg, surfFx map[int]*gxmImg
	xtr             map[string][2]*ebiten.Image
	xstill          map[string]*gxmImg
	bg              *ebiten.Image
	bgW, bgH        int
	bright          []gxmStar
	terr            *ebiten.Image
	terrKey         string
	glow, ring      *ebiten.Image
	shader          *ebiten.Shader
	shaderTried     bool
	shaderOff       bool
	budget          int
}

func (s *gxmState) reset(gx *Galaxy) {
	for _, m := range []map[int]*gxmImg{s.day, s.aux, s.still, s.surfImg, s.surfFx} {
		for _, g := range m {
			if g.img != nil {
				g.img.Deallocate()
			}
		}
	}
	for _, g := range s.xstill {
		if g.img != nil {
			g.img.Deallocate()
		}
	}
	for _, p := range s.xtr {
		p[0].Deallocate()
		p[1].Deallocate()
	}
	if s.terr != nil {
		s.terr.Deallocate()
	}
	keep := *s
	*s = gxmState{gx: gx, bg: keep.bg, bgW: keep.bgW, bgH: keep.bgH, bright: keep.bright, glow: keep.glow, ring: keep.ring,
		shader: keep.shader, shaderTried: keep.shaderTried, shaderOff: keep.shaderOff}
	s.day, s.aux, s.still, s.surfImg, s.surfFx = map[int]*gxmImg{}, map[int]*gxmImg{}, map[int]*gxmImg{}, map[int]*gxmImg{}, map[int]*gxmImg{}
	s.xtr = map[string][2]*ebiten.Image{}
	s.xstill = map[string]*gxmImg{}
}

func (a *App) gxmSt() *gxmState {
	s := &a.gxu.gxm
	if s.gx != a.gx || s.day == nil {
		s.reset(a.gx)
	}
	return s
}

func gxmClock() float64 { return float64(time.Now().UnixMilli()%3600000) / 1000 }

const gxmPlanetSrc = `//kage:unit pixels
package main

var Rot float
var CRot float
var Light vec3
var Atmo vec3
var AtmoK float
var Night float
var Emit vec3
var CloudCol vec3
var Rad float
var Margin float

func tex0(t vec2) vec4 {
	o := imageSrc0Origin()
	s := imageSrc0Size()
	t -= 0.5
	i := floor(t)
	f := t - i
	x0 := mod(i.x, s.x)
	x1 := mod(i.x+1.0, s.x)
	y0 := clamp(i.y, 0.0, s.y-1.0)
	y1 := clamp(i.y+1.0, 0.0, s.y-1.0)
	a := imageSrc0At(o + vec2(x0, y0) + 0.5)
	b := imageSrc0At(o + vec2(x1, y0) + 0.5)
	c := imageSrc0At(o + vec2(x0, y1) + 0.5)
	d := imageSrc0At(o + vec2(x1, y1) + 0.5)
	return mix(mix(a, b, f.x), mix(c, d, f.x), f.y)
}

func tex1(t vec2) vec4 {
	o := imageSrc0Origin()
	s := imageSrc0Size()
	t -= 0.5
	i := floor(t)
	f := t - i
	x0 := mod(i.x, s.x)
	x1 := mod(i.x+1.0, s.x)
	y0 := clamp(i.y, 0.0, s.y-1.0)
	y1 := clamp(i.y+1.0, 0.0, s.y-1.0)
	a := imageSrc1At(o + vec2(x0, y0) + 0.5)
	b := imageSrc1At(o + vec2(x1, y0) + 0.5)
	c := imageSrc1At(o + vec2(x0, y1) + 0.5)
	d := imageSrc1At(o + vec2(x1, y1) + 0.5)
	return mix(mix(a, b, f.x), mix(c, d, f.x), f.y)
}

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	s := imageSrc0Size()
	p := ((srcPos-imageSrc0Origin())/s*2.0 - 1.0) * Margin
	d2 := dot(p, p)
	L := normalize(Light)
	d := sqrt(d2)
	pd := p / max(d, 0.0001)
	glow := AtmoK * 0.55 * exp(-(d-1.0)*11.0) * clamp(dot(pd, L.xy)*0.8+0.5, 0.0, 1.0) * (1.0 - smoothstep(Margin-0.04, Margin, d))
	if d2 >= 1.0 {
		return vec4(Atmo*glow, glow)
	}
	n := vec3(p.x, p.y, sqrt(1.0-d2))
	lon := atan2(n.x, n.z)/6.2831853 + Rot
	th := acos(clamp(-n.y, -1.0, 1.0)) / 3.1415927
	t := vec2(fract(lon)*s.x, th*s.y)
	alb := tex0(t).rgb
	aux := tex1(t)
	cl := tex1(vec2(fract(lon+CRot)*s.x, th*s.y)).g
	nl := dot(n, L)
	lit := smoothstep(-0.12, 0.45, nl)
	// 구름 그림자를 조금 비켜 깔고 구름을 덮는다
	col := alb * (1.0 - 0.25*cl)
	col = mix(col, CloudCol, cl)
	col *= 0.035 + 0.965*lit*(0.55+0.45*max(nl, 0.0))
	// 낮/밤 경계의 붉은 노을
	col += Atmo * 0.18 * AtmoK * exp(-nl*nl*60.0)
	hv := normalize(L + vec3(0.0, 0.0, 1.0))
	col += vec3(1.0, 0.97, 0.9) * pow(max(dot(n, hv), 0.0), 36.0) * aux.b * 0.55 * (1.0 - cl) * lit
	em := aux.r * Night * (1.0 - smoothstep(-0.1, 0.25, nl)) * (1.0 - cl*0.7)
	col += Emit * em
	f := pow(1.0-n.z, 2.5) * AtmoK * (lit*0.9 + 0.1)
	col = mix(col, Atmo, clamp(f, 0.0, 1.0))
	a := clamp((1.0-d)*Rad*1.5, 0.0, 1.0)
	return vec4(col*a, a) + vec4(Atmo*glow, glow)*(1.0-a)
}
`

func (s *gxmState) planetShader() *ebiten.Shader {
	if s.shaderOff {
		return nil
	}
	if !s.shaderTried {
		s.shaderTried = true
		s.shader, _ = ebiten.NewShader([]byte(gxmPlanetSrc))
	}
	return s.shader
}

func (s *gxmState) sphereDraw(dst, day, aux *ebiten.Image, lk *gxmLook, still *gxmImg, x, y, rad, rot, crot, night float64, L [3]float64) {
	if day == nil || rad < 1 {
		return
	}
	sd := 2 * rad * gxmMargin
	w, h := day.Bounds().Dx(), day.Bounds().Dy()
	if sh := s.planetShader(); sh != nil {
		op := &ebiten.DrawRectShaderOptions{}
		op.GeoM.Scale(sd/float64(w), sd/float64(h))
		op.GeoM.Translate(x-sd/2, y-sd/2)
		op.Images[0], op.Images[1] = day, aux
		op.Uniforms = map[string]any{
			"Rot": float32(rot), "CRot": float32(crot), "Light": []float32{float32(L[0]), float32(L[1]), float32(L[2])},
			"Atmo": []float32{float32(lk.Atmo.R), float32(lk.Atmo.G), float32(lk.Atmo.B)}, "AtmoK": float32(lk.AtmoK),
			"Night": float32(night), "Emit": []float32{float32(lk.Emit.R), float32(lk.Emit.G), float32(lk.Emit.B)},
			"CloudCol": []float32{float32(lk.CloudCol.R), float32(lk.CloudCol.G), float32(lk.CloudCol.B)},
			"Rad":      float32(rad), "Margin": float32(gxmMargin),
		}
		dst.DrawRectShader(w, h, sh, op)
		return
	}
	if still == nil {
		return
	}

	S := max(8, int(math.Ceil(sd)))
	if still.img == nil || still.img.Bounds().Dx() != S {
		dp, ap := make([]byte, w*h*4), make([]byte, w*h*4)
		day.ReadPixels(dp)
		aux.ReadPixels(ap)
		still.set(gxmSphere(lk, dp, ap, w, h, S, 0, L[0], L[1], L[2], night), S, S, 1)
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x-float64(S)/2, y-float64(S)/2)
	dst.DrawImage(still.img, op)
}

func (a *App) gxmBackground(dst *ebiten.Image, s *gxmState, clock float64) {
	u := &a.ui
	if s.bg == nil || s.bgW != u.W || s.bgH != u.H {
		if s.bg != nil {
			s.bg.Deallocate()
		}
		s.bg = ebiten.NewImage(u.W, u.H)
		s.bgW, s.bgH = u.W, u.H
		mr := a.gxMapRect()
		cx, cy := (mr.X+mr.W*.46)/float64(u.W), (mr.Y+mr.H*.52)/float64(u.H)
		nw, nh := max(8, u.W/4), max(8, u.H/4)
		neb := ebiten.NewImage(nw, nh)
		neb.WritePixels(gxmNebula(nw, nh, 77, cx, cy))
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(float64(u.W)/float64(nw), float64(u.H)/float64(nh))
		op.Filter = ebiten.FilterLinear
		s.bg.DrawImage(neb, op)
		neb.Deallocate()

		step := 110 * u.Sc
		for gx := mr.X + math.Mod(mr.W/2, step); gx < mr.X+mr.W; gx += step {
			vector.StrokeLine(s.bg, float32(gx), float32(mr.Y), float32(gx), float32(mr.Y+mr.H), 1, color.NRGBA{120, 170, 230, 14}, false)
		}
		for gy := mr.Y + math.Mod(mr.H/2, step); gy < mr.Y+mr.H; gy += step {
			vector.StrokeLine(s.bg, float32(mr.X), float32(gy), float32(mr.X+mr.W), float32(gy), 1, color.NRGBA{120, 170, 230, 14}, false)
		}
		r := rand.New(rand.NewSource(3))
		asp := float64(u.W) / float64(u.H)
		tints := []RGB{{1, 1, 1}, {.78, .86, 1}, {1, .92, .78}, {1, .8, .7}, {.9, .95, 1}}
		for i := 0; i < u.W*u.H/520; i++ {
			x, y := r.Float64(), r.Float64()
			if r.Float64() > gxmArmDensity(x, y, asp, cx, cy, 77) {
				continue
			}
			b := .35 + .65*math.Pow(r.Float64(), 2.2)
			c := tints[r.Intn(len(tints))].Scale(b)
			vector.FillCircle(s.bg, float32(x*float64(u.W)), float32(y*float64(u.H)), float32(.45+r.Float64()*.9), rgba(c, uint8(150+r.Intn(105))), true)
		}
		s.bright = s.bright[:0]
		for i := 0; i < 34; i++ {
			s.bright = append(s.bright, gxmStar{X: r.Float64() * float64(u.W), Y: r.Float64() * float64(u.H), R: 1 + r.Float64()*1.6,
				Ph: r.Float64() * 6.28, F: .6 + r.Float64()*1.6, C: tints[r.Intn(len(tints))]})
		}
	}
	dst.DrawImage(s.bg, nil)

	for _, st := range s.bright {
		k := .55 + .45*math.Sin(clock*st.F+st.Ph)
		r := st.R * u.Sc * (.8 + .4*k)
		c := rgba(st.C, uint8(150*k+60))
		s.glowAt(dst, st.X, st.Y, r*5, st.C, .35*k)
		vector.StrokeLine(dst, float32(st.X-r*4), float32(st.Y), float32(st.X+r*4), float32(st.Y), float32(.8*u.Sc), rgba(st.C, uint8(90*k)), true)
		vector.StrokeLine(dst, float32(st.X), float32(st.Y-r*4), float32(st.X), float32(st.Y+r*4), float32(.8*u.Sc), rgba(st.C, uint8(90*k)), true)
		vector.FillCircle(dst, float32(st.X), float32(st.Y), float32(r*.6), c, true)
	}
}

func (s *gxmState) glowAt(dst *ebiten.Image, x, y, r float64, c RGB, k float64) {
	if s.glow == nil {
		s.glow = ebiten.NewImage(64, 64)
		s.glow.WritePixels(gxmGlowPix(64))
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(2*r/64, 2*r/64)
	op.GeoM.Translate(x-r, y-r)
	op.ColorScale.Scale(float32(c.R*k), float32(c.G*k), float32(c.B*k), float32(k))
	op.Blend = ebiten.BlendLighter
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(s.glow, op)
}

type gxmTerrPt struct {
	X, Y float64
	F    int
	C    RGB
}

func gxmTerritory(W, H int, pts []gxmTerrPt, reach float64) []byte {
	pix := make([]byte, W*H*4)
	if len(pts) == 0 {
		return pix
	}
	for j := 0; j < H; j++ {
		for i := 0; i < W; i++ {
			x, y := float64(i)+.5, float64(j)+.5
			d1, d2, i1 := math.Inf(1), math.Inf(1), -1
			for k, p := range pts {
				d := math.Hypot(p.X-x, p.Y-y)
				if d < d1 {
					d2, d1, i1 = d1, d, k
				} else if d < d2 {
					d2 = d
				}
			}
			p := pts[i1]
			if p.F < 0 || d1 > reach {
				continue
			}
			f := 1 - gxmSmooth(reach*.55, reach, d1)
			a := .16 * f

			i2 := -1
			for k, q := range pts {
				if k != i1 && math.Abs(math.Hypot(q.X-x, q.Y-y)-d2) < 1e-9 {
					i2 = k
				}
			}
			if i2 >= 0 && pts[i2].F != p.F {
				a = math.Max(a, .45*f*(1-gxmSmooth(0, 5, d2-d1)))
			}
			a = math.Max(a, .26*f*math.Exp(-math.Pow((d1-reach*.8)/2.2, 2)))
			c := p.C.Mix(RGB{1, 1, 1}, .15)
			pix[(j*W+i)*4] = uint8(clamp01(c.R) * a * 255)
			pix[(j*W+i)*4+1] = uint8(clamp01(c.G) * a * 255)
			pix[(j*W+i)*4+2] = uint8(clamp01(c.B) * a * 255)
			pix[(j*W+i)*4+3] = uint8(a * 255)
		}
	}
	return pix
}

func gxmDominant(pl *GxPlanet) int {
	cnt := map[int]int{}
	best, bn := -1, 0
	for _, g := range pl.Regions {
		if g.Owner < 0 {
			continue
		}
		cnt[g.Owner] += 2
		if g.Capital {
			cnt[g.Owner]++
		}
	}
	for f, n := range cnt {
		if n > bn || n == bn && f < best {
			best, bn = f, n
		}
	}
	return best
}

func (a *App) gxmTerritoryLayer(dst *ebiten.Image, s *gxmState) {
	gx, u := a.gx, &a.ui
	mr := a.gxMapRect()
	const q = 2
	W, H := max(4, int(mr.W)/q), max(4, int(mr.H)/q)
	var b strings.Builder
	fmt.Fprint(&b, W, "x", H, ":")
	pts := make([]gxmTerrPt, len(gx.Planets))
	for i := range gx.Planets {
		f := gxmDominant(&gx.Planets[i])
		pts[i] = gxmTerrPt{X: gx.Planets[i].X * float64(W), Y: gx.Planets[i].Y * float64(H), F: f}
		if f >= 0 {
			pts[i].C = playerColors[gx.Fac[f].Color%8]
		}
		fmt.Fprint(&b, f, ",")
	}
	if s.terr == nil || s.terrKey != b.String() {
		if s.terr == nil || s.terr.Bounds().Dx() != W || s.terr.Bounds().Dy() != H {
			if s.terr != nil {
				s.terr.Deallocate()
			}
			s.terr = ebiten.NewImage(W, H)
		}
		s.terr.WritePixels(gxmTerritory(W, H, pts, 95*u.Sc/q))
		s.terrKey = b.String()
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(mr.W/float64(W), mr.H/float64(H))
	op.GeoM.Translate(mr.X, mr.Y)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(s.terr, op)
}

var gxmStarCols = []RGB{hexc(0xffe7b0), hexc(0xffc27a), hexc(0xff9a72), hexc(0xcfe0ff), hexc(0xffffff), hexc(0xfff2d0)}

func (a *App) gxmSystem(i int, x, y, rad float64) (sx, sy float64, sc RGB, L [3]float64) {
	h := gxmPlanetSeed(a.gx, i)
	ang := -2.35 + (float64(h%1000)/1000-.5)*.8
	dist := rad*1.55 + 16*a.ui.Sc
	sx, sy = x+math.Cos(ang)*dist, y+math.Sin(ang)*dist
	sc = gxmStarCols[(h>>10)%uint32(len(gxmStarCols))]
	dx, dy := sx-x, sy-y
	l := math.Hypot(dx, dy)
	L = [3]float64{dx / l, dy / l, .62}
	return
}

func (s *gxmState) xtrTex(key string, lk *gxmLook, seed uint32) (day, aux *ebiten.Image) {
	if p, ok := s.xtr[key]; ok {
		return p[0], p[1]
	}
	d, x := gxmGlobe(lk, seed, gxmXtrW, gxmXtrH, nil)
	day, aux = ebiten.NewImage(gxmXtrW, gxmXtrH), ebiten.NewImage(gxmXtrW, gxmXtrH)
	day.WritePixels(d)
	aux.WritePixels(x)
	s.xtr[key] = [2]*ebiten.Image{day, aux}
	return
}

func (s *gxmState) xs(key string) *gxmImg {
	g := s.xstill[key]
	if g == nil {
		g = &gxmImg{}
		s.xstill[key] = g
	}
	return g
}

func (s *gxmState) ringImg() *ebiten.Image {
	if s.ring == nil {
		s.ring = ebiten.NewImage(gxmRingW, gxmRingH)
		s.ring.WritePixels(gxmRingPix(gxmRingW, gxmRingH, 5, RGB{.86, .8, .7}))
	}
	return s.ring
}

func (s *gxmState) drawRing(dst *ebiten.Image, x, y, rad, tilt float64, c RGB, back bool) {
	img := s.ringImg()
	W, H := gxmRingW, gxmRingH
	var sub *ebiten.Image
	op := &ebiten.DrawImageOptions{}
	if back {
		sub = img.SubImage(image.Rect(0, 0, W, H/2)).(*ebiten.Image)
		op.GeoM.Translate(-float64(W)/2, -float64(H)/2)
	} else {
		sub = img.SubImage(image.Rect(0, H/2, W, H)).(*ebiten.Image)
		op.GeoM.Translate(-float64(W)/2, 0)
	}
	ro := rad * 2.05
	op.GeoM.Scale(2*ro/float64(W), 2*ro/float64(W))
	op.GeoM.Rotate(tilt)
	op.GeoM.Translate(x, y)
	op.ColorScale.Scale(float32(c.R), float32(c.G), float32(c.B), 1)
	if back {
		op.ColorScale.ScaleAlpha(.75)
	}
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(sub, op)
}

func (a *App) gxmPlanet(dst *ebiten.Image, s *gxmState, i int, x, y, rad, clock float64) {
	gx := a.gx
	pl := &gx.Planets[i]
	lk := gxmLookFor(sfPlanetByKey[pl.Env])
	h := gxmPlanetSeed(gx, i)
	_, _, _, L := a.gxmSystem(i, x, y, rad)
	day, aux, rev := s.globes.get(gx, i, &s.budget)
	if day == nil {
		base := lk.Grass[0]
		vector.FillCircle(dst, float32(x), float32(y), float32(rad), rgba(base.Scale(.6), 255), true)
		return
	}
	if s.day[i] == nil {
		s.day[i], s.aux[i], s.still[i] = &gxmImg{}, &gxmImg{}, &gxmImg{}
	}
	if s.day[i].rev != rev {
		s.still[i].rev = -1
		if s.still[i].img != nil {
			s.still[i].img.Deallocate()
			s.still[i].img = nil
		}
	}
	di := s.day[i].set(day, gxmTexW, gxmTexH, rev)
	ai := s.aux[i].set(aux, gxmTexW, gxmTexH, rev)
	owned, total := 0, len(pl.Regions)
	for _, g := range pl.Regions {
		if g.Owner >= 0 {
			owned++
		}
	}
	night := .35 + .65*float64(owned)/math.Max(1, float64(total))
	tilt := -.32 + float64(h%100)/100*.4
	rc := lk.Sand[0].Mix(RGB{.9, .86, .8}, .5)
	if lk.Rings {
		s.drawRing(dst, x, y, rad, tilt, rc, true)
	}

	type moon struct{ x, y, r float64 }
	var moons []moon
	for m := 0; m < lk.Moons; m++ {
		ang := clock*(.11+.05*float64(m)) + float64(h>>uint(8+m*3)%628)/100
		rm := rad*(1.55+.35*float64(m)) + 8*a.ui.Sc
		moons = append(moons, moon{x + math.Cos(ang)*rm, y + math.Sin(ang)*rm*.38, math.Max(2.2, rad*(.15+.04*float64(m)))})
	}
	ml := gxmMoonLookC
	md, ma := s.xtrTex("moon", ml, 911)
	for k, m := range moons {
		if m.y < y {
			s.sphereDraw(dst, md, ma, ml, s.xs(fmt.Sprint("moon", i, k)), m.x, m.y, m.r, clock*.01, 0, 0, L)
		}
	}
	rot := math.Mod(clock/110+float64(h%997)/997, 1)
	s.sphereDraw(dst, di, ai, lk, s.still[i], x, y, rad, rot, math.Mod(clock/260, 1), night, L)
	if lk.Rings {
		s.drawRing(dst, x, y, rad, tilt, rc, false)
	}
	for k, m := range moons {
		if m.y >= y {
			s.sphereDraw(dst, md, ma, ml, s.xs(fmt.Sprint("moon", i, k)), m.x, m.y, m.r, clock*.01, 0, 0, L)
		}
	}
}

func (a *App) gxmStarsAndCompanions(dst *ebiten.Image, s *gxmState, clock float64) {
	gx, u := a.gx, &a.ui
	for i := range gx.Planets {
		x, y, rad := a.gxPlanetPos(i)
		sx, sy, sc, _ := a.gxmSystem(i, x, y, rad)
		h := gxmPlanetSeed(gx, i)
		lk := gxmLookFor(sfPlanetByKey[gx.Planets[i].Env])

		orb := math.Hypot(x-sx, y-sy)
		a0 := math.Atan2(y-sy, x-sx)
		var p vector.Path
		p.Arc(float32(sx), float32(sy), float32(orb), float32(a0-.55), float32(a0+.55), vector.Clockwise)
		vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: float32(.9 * u.Sc)}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(color.NRGBA{150, 190, 230, 46})})
		k := .85 + .15*math.Sin(clock*1.7+float64(h%50))
		sr := (2.2 + float64(h%3)*.6) * u.Sc
		s.glowAt(dst, sx, sy, sr*7, sc, .55*k)
		s.glowAt(dst, sx, sy, sr*2.6, sc.Mix(RGB{1, 1, 1}, .5), .9)
		vector.StrokeLine(dst, float32(sx-sr*5), float32(sy), float32(sx+sr*5), float32(sy), float32(.7*u.Sc), rgba(sc, uint8(110*k)), true)
		vector.StrokeLine(dst, float32(sx), float32(sy-sr*5), float32(sx), float32(sy+sr*5), float32(.7*u.Sc), rgba(sc, uint8(110*k)), true)
		vector.FillCircle(dst, float32(sx), float32(sy), float32(sr*.7), color.NRGBA{255, 255, 250, 255}, true)
		if lk.Binary {
			bx, by := sx+sr*3.2, sy+sr*1.6
			s.glowAt(dst, bx, by, sr*4, hexc(0xffb070), .5)
			vector.FillCircle(dst, float32(bx), float32(by), float32(sr*.5), color.NRGBA{255, 230, 200, 255}, true)
		}

		if h%3 == 0 && lk.Kind != gxmGas {
			ga := a0 + 1.25 + float64(h%7)*.08
			gr := orb * 1.32
			cxp, cyp := sx+math.Cos(ga)*gr, sy+math.Sin(ga)*gr
			cr := math.Max(4*u.Sc, rad*.34)
			gl := gxmGasLook(h >> 3)
			gd, gaux := s.xtrTex(fmt.Sprint("gas", (h>>3)%5), gl, 300+(h>>3)%5)
			dx, dy := sx-cxp, sy-cyp
			l := math.Hypot(dx, dy)
			L := [3]float64{dx / l, dy / l, .62}
			if gl.Rings {
				s.drawRing(dst, cxp, cyp, cr, -.25, gl.Band[2], true)
			}
			s.sphereDraw(dst, gd, gaux, gl, s.xs(fmt.Sprint("gas", i)), cxp, cyp, cr, math.Mod(clock/60, 1), 0, 0, L)
			if gl.Rings {
				s.drawRing(dst, cxp, cyp, cr, -.25, gl.Band[2], false)
			}
		}
	}
}

func (a *App) gxmLanes(dst *ebiten.Image, clock float64) {
	gx, u := a.gx, &a.ui
	memu := make([]int, len(gx.Planets))
	for i := range gx.Planets {
		memu[i] = gxmDominant(&gx.Planets[i])
	}
	base := RGB{.36, .7, 1}
	for i, p := range gx.Planets {
		x0, y0, r0 := a.gxPlanetPos(i)
		for _, l := range p.Lanes {
			if l < i {
				continue
			}
			x1, y1, r1 := a.gxPlanetPos(l)
			c := base
			if memu[i] >= 0 && memu[i] == memu[l] {
				c = base.Mix(playerColors[gx.Fac[memu[i]].Color%8], .55)
			}
			vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(7*u.Sc), rgba(c, 18), true)
			vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(3*u.Sc), rgba(c, 30), true)
			vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(1.1*u.Sc), rgba(c.Mix(RGB{1, 1, 1}, .3), 120), true)

			L := math.Hypot(x1-x0, y1-y0)
			if L < 1 {
				continue
			}
			n := max(2, int(L/(30*u.Sc)))
			sp := .045 + float64((i*7+l*3)%5)*.006
			for k := 0; k < n; k++ {
				t := math.Mod(clock*sp*(220*u.Sc/L)+float64(k)/float64(n), 1)
				d := t * L
				if d < r0+4 || d > L-r1-4 {
					continue
				}
				px, py := x0+(x1-x0)*t, y0+(y1-y0)*t
				al := math.Sin(t * math.Pi)
				vector.FillCircle(dst, float32(px), float32(py), float32(1.7*u.Sc), rgba(c.Mix(RGB{1, 1, 1}, .55), uint8(70+150*al)), true)
				tx, ty := (x1-x0)/L, (y1-y0)/L
				vector.StrokeLine(dst, float32(px), float32(py), float32(px-tx*7*u.Sc), float32(py-ty*7*u.Sc), float32(1.2*u.Sc), rgba(c, uint8(60*al)), true)
			}
		}
	}
}

func (a *App) gxmSurface(pi, size int) (img, fx *ebiten.Image) {
	s := a.gxmSt()
	pix, fxp, rev := s.surfs.get(a.gx, pi, size)
	if s.surfImg[pi] == nil {
		s.surfImg[pi], s.surfFx[pi] = &gxmImg{}, &gxmImg{}
	}
	return s.surfImg[pi].set(pix, size, size, rev), s.surfFx[pi].set(fxp, size, size, rev)
}

func (a *App) gxmSurfacePanel(dst *ebiten.Image, pi int, x, y, sz float64) {
	u, gx := &a.ui, a.gx
	if sz < 16 || pi < 0 || pi >= len(gx.Planets) {
		return
	}
	isz := int(sz)
	img, fx := a.gxmSurface(pi, isz)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y)
	dst.DrawImage(img, op)
	clock := gxmClock()
	if gx.SelP == pi && gx.SelR >= 0 {
		op.ColorScale.ScaleAlpha(float32(.45 + .55*(.5+.5*math.Sin(clock*4.2))))
		dst.DrawImage(fx, op)
	}
	pl := &gx.Planets[pi]
	pos := func(g GxRegion) (float64, float64) {
		return x + (g.X*gxmDisc+1)/2*float64(isz), y + (g.Y*gxmDisc+1)/2*float64(isz)
	}
	for _, g := range pl.Regions {
		px, py := pos(g)
		dark := color.NRGBA{10, 12, 18, 220}
		if g.Owner >= 0 && g.Owner < len(gx.Fac) {
			fc := playerColors[gx.Fac[g.Owner].Color%8]
			if g.Capital {
				a.gxmSt().glowAt(dst, px, py, 13*u.Sc, fc.Mix(RGB{1, 1, 1}, .3), .8)
				vector.StrokeCircle(dst, float32(px), float32(py), float32(6.5*u.Sc), float32(3*u.Sc), dark, true)
				vector.StrokeCircle(dst, float32(px), float32(py), float32(6.5*u.Sc), float32(1.6*u.Sc), rgba(fc.Mix(RGB{1, 1, 1}, .35), 255), true)
				vector.FillCircle(dst, float32(px), float32(py), float32(2.6*u.Sc), color.NRGBA{255, 240, 190, 255}, true)
			} else {
				var p vector.Path
				r := float32(4.2 * u.Sc)
				p.MoveTo(float32(px), float32(py)-r)
				p.LineTo(float32(px)+r, float32(py))
				p.LineTo(float32(px), float32(py)+r)
				p.LineTo(float32(px)-r, float32(py))
				p.Close()
				vector.FillPath(dst, &p, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(rgba(fc, 255))})
				vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: float32(1.2 * u.Sc)}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(dark)})
			}
		} else {
			vector.StrokeCircle(dst, float32(px), float32(py), float32(3.2*u.Sc), float32(2.4*u.Sc), dark, true)
			vector.StrokeCircle(dst, float32(px), float32(py), float32(3.2*u.Sc), float32(1.1*u.Sc), color.NRGBA{200, 200, 190, 230}, true)
		}
	}
	for _, g := range pl.Regions {
		px, py := pos(g)
		lbl := g.Name
		if g.Capital {
			lbl = "★" + lbl
		}
		ly := py - 22*u.Sc
		u.text(dst, lbl, px+1.2*u.Sc, ly+1.2*u.Sc, 11, color.NRGBA{0, 0, 0, 230}, alignCenter)
		u.text(dst, lbl, px, ly, 11, color.NRGBA{238, 236, 226, 255}, alignCenter)
	}
	if u.clicked(rect{x, y, sz, sz}) {
		px := ((u.mx-x)/sz*2 - 1) / gxmDisc
		py := ((u.my-y)/sz*2 - 1) / gxmDisc
		if px*px+py*py <= 1 {
			gx.SelP = pi
			gx.SelR = gxmRegionAt(pl, px, py, gxmPlanetSeed(gx, pi))
		}
	}
}

func (a *App) gxmGalaxyBack(dst *ebiten.Image) {
	s := a.gxmSt()
	clock := gxmClock()
	s.budget = gxmBuildBudget
	a.gxmBackground(dst, s, clock)
	a.gxmTerritoryLayer(dst, s)
	a.gxmStarsAndCompanions(dst, s, clock)
	a.gxmLanes(dst, clock)
}
