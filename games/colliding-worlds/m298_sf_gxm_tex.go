package main

import (
	"math"
	"strings"
)

const (
	gxmLeonard = iota
	gxmJungle
	gxmOcean
	gxmArid
	gxmDesert
	gxmIce
	gxmLava
	gxmCity
	gxmHulk
	gxmBarren
	gxmGas
)

type gxmLook struct {
	Kind                                    int
	Sea                                     float64
	Cap                                     float64
	Rough                                   float64
	Clouds                                  float64
	CloudCol                                RGB
	Atmo                                    RGB
	AtmoK                                   float64
	Emit                                    RGB
	EmitBase                                float64
	Craters                                 int
	Rivers                                  bool
	Rings                                   bool
	Moons                                   int
	Binary                                  bool
	Grass, Grass2, Dirt, Sand, Forest, Snow [2]RGB
	Shallow, Deep, Tower, Lights            RGB
	Band                                    [3]RGB
}

func gxmHashStr(s string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

func gxmHas(s string, keys ...string) bool {
	for _, k := range keys {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

func gxmLookOf(sp *Planet) *gxmLook {
	if sp == nil {
		sp = &Planet{Key: "?", Pal: pal(0x8a8a86, 0x6a6a66, 0x7a7670, 0x5a5650, 0x6a625a, 0x4a443e, 0x9a948a, 0x7a746a, 0x5a5650, 0x3a3630, 0x7a8a96, 0x5a6a76, 0x4a5a6a, 0x2a3a4a, 0xe0e0e0, 0xc8c8c8),
			Water: [2]RGB{hexc(0x7a8a96), hexc(0x2a3a4a)}}
	}
	h := gxmHashStr(sp.Key)
	lk := &gxmLook{Grass: sp.Pal[0], Grass2: sp.Pal[1], Dirt: sp.Pal[2], Sand: sp.Pal[3], Forest: sp.Pal[4], Snow: sp.Pal[7],
		Shallow: sp.Water[0], Deep: sp.Water[1], Tower: sp.Tower, Lights: sp.Lights,
		Sea: .5, Cap: .8, Rough: 1, Clouds: .5, CloudCol: RGB{.96, .97, 1}, AtmoK: .9, Emit: hexc(0xffd88a), Rivers: true}
	if lk.Shallow == (RGB{}) {
		lk.Shallow, lk.Deep = sp.Pal[5][0], sp.Pal[6][1]
	}
	if lk.Lights == (RGB{}) {
		lk.Lights = hexc(0xffd890)
	}
	if lk.Tower == (RGB{}) {
		lk.Tower = sp.Pal[2][1].Mix(RGB{.5, .52, .56}, .5)
	}
	desc := sp.Name + " " + sp.Desc
	wet := lk.Shallow.Mix(hexc(0x86c4ff), .55)
	dry := sp.Pal[3][0].Mix(hexc(0xffc890), .45)
	lk.Atmo = wet
	switch {
	case sp.Key == "e_hulk":
		lk.Kind, lk.Sea, lk.Cap, lk.Clouds, lk.AtmoK, lk.EmitBase, lk.Rivers = gxmHulk, .3, 2, 0, .25, .25, false
		lk.Atmo, lk.Emit = hexc(0x9ab4c8), hexc(0x9ad8ff)
	case sp.Void || sp.Key == "e_city" || gxmHas(sp.Desc, "전체가 도시", "도시 행성"):
		lk.Kind, lk.Sea, lk.Cap, lk.Clouds, lk.EmitBase, lk.Rivers = gxmCity, .4, .93, .22, .75, false
		lk.CloudCol, lk.Emit, lk.Atmo = hexc(0xc8bca8), lk.Lights, dry.Mix(hexc(0xb0c0d0), .5)
	case sp.Lava:
		lk.Kind, lk.Sea, lk.Cap, lk.Clouds, lk.EmitBase, lk.Rough = gxmLava, .4, 2, .3, .9, 1.3
		lk.CloudCol, lk.Emit, lk.Atmo = hexc(0x6a5a50), lk.Shallow.Mix(hexc(0xff7a20), .5), hexc(0xff8a50)
	case gxmHas(desc, "가스 행성", "가스 거인", "가스 구름"):
		lk.Kind, lk.Sea, lk.Cap, lk.Clouds, lk.Rivers = gxmGas, 0, 2, 0, false
	case sp.Biome == bSnow:
		lk.Kind, lk.Sea, lk.Cap, lk.Clouds, lk.Rivers = gxmIce, .44, .5, .35, false
		lk.Atmo = hexc(0xbfe6ff)
	case sp.Key == "e_ocean" || sp.Base == "archipelago" || gxmHas(desc, "바다 행성", "물의 행성"):
		lk.Kind, lk.Sea, lk.Cap, lk.Clouds = gxmOcean, .6, .86, .62
	case sp.Biome == bDesert:
		lk.Kind, lk.Sea, lk.Cap, lk.Clouds, lk.Rivers, lk.Craters = gxmDesert, .3, .92, .12, false, 6
		lk.Atmo = dry
	case gxmHas(desc, "크레이터", "분화구", "소행성", "대기가 없", "죽은 행성", "황량", "무덤", "광산"):
		lk.Kind, lk.Sea, lk.Cap, lk.Clouds, lk.AtmoK, lk.Craters, lk.Rivers = gxmBarren, .26, .9, .05, .35, 46, false
		lk.Atmo = dry.Mix(RGB{.7, .7, .75}, .5)
	case sp.Biome == bArid:
		lk.Kind, lk.Sea, lk.Cap, lk.Clouds, lk.Craters = gxmArid, .38, .9, .22, 10
		lk.Atmo = dry.Mix(wet, .35)
	case sp.Biome == bTropical:
		lk.Kind, lk.Sea, lk.Cap, lk.Clouds = gxmJungle, .5, .92, .68
	default:
		lk.Kind = gxmLeonard
	}
	if gxmHas(desc, "보랏빛", "보라") {
		lk.Atmo = hexc(0xb68cff)
	}
	if gxmHas(desc, "용암", "화산") && lk.Kind != gxmLava {
		lk.Emit, lk.EmitBase = hexc(0xff8a3a), .35
	}
	lk.Binary = gxmHas(desc, "쌍둥이 태양")
	lk.Rings = gxmHas(desc, "고리 행성") || (h%6 == 0 && lk.Kind != gxmCity && lk.Kind != gxmHulk)
	lk.Moons = []int{0, 1, 1, 2}[h>>4%4]
	lk.Band = [3]RGB{sp.Pal[3][0], sp.Pal[2][0], sp.Pal[6][0]}
	return lk
}

func gxmGasLook(seed uint32) *gxmLook {
	bands := [][3]uint32{{0xe8c89a, 0xb07a4a, 0xf4e6cc}, {0x9ad0e8, 0x4a86b8, 0xd8f0f8}, {0xf0e0a0, 0xc8a060, 0xfff4d0}, {0xc8a0d8, 0x7a5a9a, 0xeadcf4}, {0xd89a7a, 0x8a4a3a, 0xf0d0b8}}
	b := bands[seed%uint32(len(bands))]
	return &gxmLook{Kind: gxmGas, Cap: 2, Atmo: hexc(b[0]).Mix(RGB{1, 1, 1}, .3), AtmoK: .6, Band: [3]RGB{hexc(b[0]), hexc(b[1]), hexc(b[2])}, Rings: seed%3 == 0}
}

func gxmMoonLook() *gxmLook {
	g := [2]RGB{hexc(0xa8a49c), hexc(0x7a766e)}
	return &gxmLook{Kind: gxmBarren, Cap: 2, Rough: .6, Craters: 40, Grass: g, Grass2: g, Dirt: [2]RGB{hexc(0x8a867e), hexc(0x5e5a54)}, Sand: g, Forest: g, Snow: [2]RGB{hexc(0xd8d8d8), hexc(0xc0c0c0)}}
}

func gxmHash3(x, y, z int32, s uint32) uint32 {
	h := uint32(x)*0x8da6b343 ^ uint32(y)*0xd8163841 ^ uint32(z)*0xcb1ab31f ^ s*0x9e3779b9
	h ^= h >> 13
	h *= 0x85ebca6b
	h ^= h >> 16
	h *= 0xc2b2ae35
	h ^= h >> 15
	return h
}

func gxmFade(t float64) float64 { return t * t * (3 - 2*t) }

func gxmVal3(x, y, z float64, s uint32) float64 {
	fx, fy, fz := math.Floor(x), math.Floor(y), math.Floor(z)
	ix, iy, iz := int32(fx), int32(fy), int32(fz)
	tx, ty, tz := gxmFade(x-fx), gxmFade(y-fy), gxmFade(z-fz)
	v := func(a, b, c int32) float64 { return float64(gxmHash3(ix+a, iy+b, iz+c, s)&0xffff) / 65535 }
	l := func(a, b, t float64) float64 { return a + (b-a)*t }
	return l(l(l(v(0, 0, 0), v(1, 0, 0), tx), l(v(0, 1, 0), v(1, 1, 0), tx), ty),
		l(l(v(0, 0, 1), v(1, 0, 1), tx), l(v(0, 1, 1), v(1, 1, 1), tx), ty), tz)
}

func gxmFbm3(x, y, z float64, s uint32, oct int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for o := 0; o < oct; o++ {
		sum += amp * gxmVal3(x, y, z, s+uint32(o)*101)
		norm += amp
		amp *= .5
		x, y, z = x*2.03+1.7, y*2.03-3.1, z*2.03+0.9
	}
	return sum / norm
}

func gxmRidge3(x, y, z float64, s uint32, oct int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for o := 0; o < oct; o++ {
		v := 1 - math.Abs(gxmVal3(x, y, z, s+uint32(o)*131)*2-1)
		sum += amp * v * v
		norm += amp
		amp *= .5
		x, y, z = x*2.11-0.7, y*2.11+2.3, z*2.11+1.3
	}
	return sum / norm
}

func gxmSmooth(a, b, x float64) float64 {
	if a == b {
		if x < a {
			return 0
		}
		return 1
	}
	t := clamp01((x - a) / (b - a))
	return t * t * (3 - 2*t)
}

type gxmCrater struct{ X, Y, Z, R float64 }

func gxmCraters(lk *gxmLook, seed uint32) []gxmCrater {
	var out []gxmCrater
	s := seed*2654435761 + 7
	rnd := func() float64 {
		s ^= s << 13
		s ^= s >> 17
		s ^= s << 5
		return float64(s&0xffffff) / 0xffffff
	}
	for i := 0; i < lk.Craters; i++ {
		z := rnd()*2 - 1
		a := rnd() * 2 * math.Pi
		r := math.Sqrt(1 - z*z)
		size := .035 + .2*math.Pow(rnd(), 3)
		out = append(out, gxmCrater{r * math.Cos(a), z, r * math.Sin(a), size})
	}
	return out
}

type gxmPt struct {
	C     RGB
	E     float64
	Water bool
	Emit  float64
	Cloud float64
}

func gxmTerrain(lk *gxmLook, seed uint32, cr []gxmCrater, x, y, z float64) gxmPt {
	var p gxmPt
	lat := math.Abs(y)
	if lk.Kind == gxmGas {
		w := gxmFbm3(x*2.2, y*2.2, z*2.2, seed+5, 4)
		t := y*7 + (w-.5)*2.6
		b := .5 + .5*math.Sin(t*2.1)
		b2 := .5 + .5*math.Sin(t*5.3+1.1)
		c := lk.Band[0].Mix(lk.Band[1], gxmSmooth(.25, .85, b)).Mix(lk.Band[2], gxmSmooth(.55, 1, b2)*.55)

		dx, dy, dz := x-.62, y-.3, z-.72
		if d := dx*dx + dy*dy*3 + dz*dz; d < .05 {
			c = c.Mix(lk.Band[1].Mix(RGB{.8, .35, .25}, .4), (1-d/.05)*.75)
		}
		p.C, p.E = c, b*.2
		return p
	}
	e := .62*gxmFbm3(x*1.7, y*1.7, z*1.7, seed, 6) + .38*gxmFbm3(x*.8+3, y*.8, z*.8, seed+1, 3)
	ridge := gxmRidge3(x*2.6, y*2.6, z*2.6, seed+2, 4)
	m := gxmFbm3(x*2.3+5, y*2.3, z*2.3, seed+3, 4)
	land := gxmSmooth(lk.Sea, lk.Sea+.12, e)
	mm := gxmSmooth(.5, .8, ridge) * land * lk.Rough
	e += .22 * mm

	floor := 0.0
	for _, c := range cr {
		d := 1 - (x*c.X + y*c.Y + z*c.Z)
		r2 := c.R * c.R / 2
		if d > r2*1.7 {
			continue
		}
		t := math.Sqrt(math.Max(0, d/r2))
		k := c.R * 1.6
		if t < 1 {
			e -= .25 * k * (1 - t*t)
			floor = math.Max(floor, 1-t)
		}
		e += .14 * k * math.Exp(-(t-1)*(t-1)/.03)
	}
	p.E = e
	sea := lk.Sea
	switch lk.Kind {
	case gxmCity, gxmHulk:
		k := 9.0
		if lk.Kind == gxmHulk {
			k = 5
		}
		fx, fy, fz := x*k, y*k, z*k
		gx, gy, gz := fx-math.Floor(fx), fy-math.Floor(fy), fz-math.Floor(fz)
		edge := math.Min(math.Min(math.Min(gx, 1-gx), math.Min(gy, 1-gy)), math.Min(gz, 1-gz))
		cell := gxmHash3(int32(math.Floor(fx)), int32(math.Floor(fy)), int32(math.Floor(fz)), seed)
		sub := gxmVal3(x*k*4, y*k*4, z*k*4, seed+9)
		if e < sea {
			p.C = lk.Deep.Scale(.45).Mix(lk.Lights.Scale(.3), .25*sub)
			p.Emit = .55 * gxmSmooth(.55, .8, sub)
			p.E = sea
			return p
		}
		base := lk.Tower.Mix(lk.Dirt[0], .35)
		if lk.Kind == gxmHulk {
			base = lk.Tower.Mix(lk.Grass[1], .3)
		}
		p.C = base.Scale(.78+.4*float64(cell&255)/255).Mix(lk.Grass[0], .12*m)

		hx, hy, hz := fx*3-math.Floor(fx*3), fy*3-math.Floor(fy*3), fz*3-math.Floor(fz*3)
		minor := math.Min(math.Min(math.Min(hx, 1-hx), math.Min(hy, 1-hy)), math.Min(hz, 1-hz))
		speck := gxmSmooth(.3, .75, gxmVal3(x*70, y*70, z*70, seed+19))
		switch {
		case edge < .035:
			p.C = p.C.Scale(.5)
			p.Emit = .25 + .6*speck
			if lk.Kind == gxmHulk {
				p.Emit = .2 * speck
			}
		case minor < .05 && lk.Kind == gxmCity:
			p.C = p.C.Scale(.78)
			p.Emit = .3 * speck
		case sub > .66:
			p.C = p.C.Scale(.88)
			p.Emit = .3 * gxmSmooth(.66, .9, sub) * speck
		}
		if lk.Kind == gxmCity && m > .62 {
			p.C = p.C.Mix(lk.Grass[0], .45)
		}
		p.E += .05 * float64(cell&7) / 7
		p.Cloud = gxmSmooth(.55, .8, gxmFbm3(x*2+9, y*2, z*2, seed+11, 4))
		return p
	case gxmLava:
		crack := gxmRidge3(x*4.2, y*4.2, z*4.2, seed+7, 3)
		crust := lk.Dirt[1].Scale(.8).Mix(lk.Forest[1].Scale(.85), m).Mix(lk.Dirt[0], .25*gxmSmooth(.4, .7, e))
		if e < sea {
			p.C = lk.Shallow.Mix(lk.Deep, gxmSmooth(0, .2, sea-e)*.6)
			p.Emit = 1
			p.E = sea
		} else {
			p.C = crust.Mix(lk.Dirt[0].Scale(.7), mm*.6)
			if crack > .86 {
				t := gxmSmooth(.86, .96, crack)
				p.C = p.C.Mix(lk.Shallow, t)
				p.Emit = t * .9
			}
		}
		p.Cloud = gxmSmooth(.6, .82, gxmFbm3(x*2.4+9, y*2.4, z*2.4, seed+11, 4))
		return p
	}
	if e < sea && sea > 0 {
		p.Water = true
		depth := (sea - e) / math.Max(.05, sea)
		p.C = lk.Shallow.Mix(lk.Deep, gxmSmooth(0, .35, depth))
		if lk.Kind == gxmIce || lat > lk.Cap+.06 {
			cr := gxmRidge3(x*6, y*6, z*6, seed+8, 2)
			p.C = lk.Snow[1].Mix(lk.Shallow, .35).Scale(.95 + .1*m)
			if cr > .88 {
				p.C = p.C.Mix(lk.Deep, .5)
			}
			p.Water = false
		}
	} else {
		h := (e - sea) / math.Max(.05, 1-sea)
		c := lk.Grass[0].Mix(lk.Grass2[1], m)
		switch lk.Kind {
		case gxmDesert:
			ryp := .5 + .5*math.Sin((x*31+z*17)+gxmFbm3(x*3, y*3, z*3, seed+6, 3)*9)
			c = lk.Sand[0].Mix(lk.Sand[1], ryp*.6).Mix(lk.Dirt[0], gxmSmooth(.45, .7, m)*.6)
		case gxmBarren:
			c = lk.Dirt[0].Mix(lk.Sand[1], m).Mix(lk.Dirt[1], floor*.6)
		case gxmArid:
			c = lk.Dirt[0].Mix(lk.Sand[0], gxmSmooth(.55, .3, m)).Mix(lk.Grass[1], gxmSmooth(.6, .75, m)*.7)
		case gxmIce:
			cr := gxmRidge3(x*5, y*5, z*5, seed+8, 3)
			c = lk.Grass[0].Mix(lk.Snow[0], .4).Mix(lk.Dirt[1], gxmSmooth(.55, .8, m)*.35)
			if cr > .9 {
				c = c.Mix(lk.Shallow.Scale(.8), .45)
			}
		default:
			if m > .55 {
				c = c.Mix(lk.Forest[0].Mix(lk.Forest[1], m), gxmSmooth(.55, .66, m))
			}
			if m < .42 {
				c = c.Mix(lk.Dirt[0].Mix(lk.Sand[0], .4), gxmSmooth(.42, .3, m))
			}
			if h < .035 && sea > 0 {
				c = c.Mix(lk.Sand[0], gxmSmooth(.035, .01, h))
			}
		}
		c = c.Mix(lk.Dirt[1], gxmSmooth(.3, .6, h)*.55)
		c = c.Mix(lk.Dirt[1].Mix(RGB{.48, .46, .44}, .5), mm*.7)
		if h > .62 && mm > .45 && lk.Kind != gxmDesert {
			c = c.Mix(lk.Snow[0], gxmSmooth(.62, .8, h))
		}
		p.C = c
	}

	if lk.Cap < 1.5 {
		edge := lk.Cap + (gxmFbm3(x*4, y*4, z*4, seed+4, 3)-.5)*.14
		if lat > edge {
			p.C = p.C.Mix(lk.Snow[0].Mix(RGB{.97, .98, 1}, .4), gxmSmooth(edge, edge+.04, lat))
			p.Water = false
		}
	}

	if lk.Clouds > 0 {
		w := gxmFbm3(x*1.3+7, y*1.3, z*1.3, seed+12, 3)
		c := gxmFbm3(x*2.6+w*1.6, y*5.2+w*1.2, z*2.6, seed+13, 5)
		p.Cloud = gxmSmooth(.56-.12*lk.Clouds, .8-.08*lk.Clouds, c)
	}
	return p
}

func gxmShade(gx, gy, k float64) float64 {
	return math.Max(.55, math.Min(1.35, 1+(gx*.7+gy*.7)*k))
}

func gxmPut(pix []byte, i int, c RGB, a float64) {
	pix[i*4] = uint8(clamp01(c.R)*255 + .5)
	pix[i*4+1] = uint8(clamp01(c.G)*255 + .5)
	pix[i*4+2] = uint8(clamp01(c.B)*255 + .5)
	pix[i*4+3] = uint8(clamp01(a)*255 + .5)
}

type gxmLight struct{ X, Y, K float64 }

func gxmGlobe(lk *gxmLook, seed uint32, W, H int, lights []gxmLight) (day, aux []byte) {
	day, aux = make([]byte, W*H*4), make([]byte, W*H*4)
	cr := gxmCraters(lk, seed)
	es := make([]float64, W*H)
	pts := make([]gxmPt, W*H)
	type lc struct{ x, y, z, k float64 }
	var lcs []lc
	for _, l := range lights {
		z := math.Sqrt(math.Max(0, 1-l.X*l.X-l.Y*l.Y))
		lcs = append(lcs, lc{l.X, l.Y, z, l.K})
	}
	for j := 0; j < H; j++ {
		th := (float64(j) + .5) / float64(H) * math.Pi
		st, ct := math.Sin(th), math.Cos(th)
		for i := 0; i < W; i++ {
			lon := (float64(i) + .5) / float64(W) * 2 * math.Pi
			x, y, z := st*math.Sin(lon), -ct, st*math.Cos(lon)
			p := gxmTerrain(lk, seed, cr, x, y, z)
			if !p.Water && len(lcs) > 0 {
				sp := gxmSmooth(.5, .8, gxmVal3(x*38, y*38, z*38, seed+21))
				for _, l := range lcs {
					d := 1 - (x*l.x + y*l.y + z*l.z)
					if d < .09 {
						p.Emit += l.k * math.Exp(-d/.022) * (.25 + .75*sp)
					}
				}
			}
			pts[j*W+i], es[j*W+i] = p, p.E
		}
	}
	for j := 0; j < H; j++ {
		for i := 0; i < W; i++ {
			k := j*W + i
			p := pts[k]
			e0 := es[j*W+(i+W-1)%W]
			e1 := es[j*W+(i+1)%W]
			n0 := es[max(0, j-1)*W+i]
			n1 := es[min(H-1, j+1)*W+i]
			sh := gxmShade((e0-e1)*float64(W)/40, (n0-n1)*float64(H)/20, 1.1)
			if p.Water {
				sh = 1
			}
			gxmPut(day, k, p.C.Scale(sh), 1)
			em := p.Emit
			if lk.Kind == gxmCity || lk.Kind == gxmLava || lk.Kind == gxmHulk {
				em *= .5 + .5*lk.EmitBase
			}
			em = clamp01(em)
			w := 0.0
			if p.Water {
				w = 1
			}
			aux[k*4], aux[k*4+1], aux[k*4+2], aux[k*4+3] = uint8(em*255+.5), uint8(clamp01(p.Cloud*lk.Clouds*1.4)*255+.5), uint8(w*255), 255
		}
	}
	return day, aux
}

func gxmSphere(lk *gxmLook, day, aux []byte, W, H, S int, rot, lx, ly, lz, night float64) []byte {
	out := make([]byte, S*S*4)
	ln := math.Sqrt(lx*lx + ly*ly + lz*lz)
	if ln == 0 {
		lx, ly, lz, ln = -.6, -.5, .6, 1
	}
	lx, ly, lz = lx/ln, ly/ln, lz/ln
	const margin = 1.18
	for j := 0; j < S; j++ {
		for i := 0; i < S; i++ {
			px := ((float64(i)+.5)/float64(S)*2 - 1) * margin
			py := ((float64(j)+.5)/float64(S)*2 - 1) * margin
			d2 := px*px + py*py
			o := (j*S + i) * 4
			if d2 > 1 {
				d := math.Sqrt(d2)
				g := lk.AtmoK * .55 * math.Exp(-(d-1)*11) * clamp01((px*lx+py*ly)/d*.8+.5) * gxmSmooth(margin, margin-.04, d)
				c := lk.Atmo.Scale(g)
				out[o], out[o+1], out[o+2], out[o+3] = uint8(clamp01(c.R)*255), uint8(clamp01(c.G)*255), uint8(clamp01(c.B)*255), uint8(clamp01(g)*255)
				continue
			}
			nz := math.Sqrt(1 - d2)
			lon := math.Atan2(px, nz)/(2*math.Pi) + rot
			lon -= math.Floor(lon)
			th := math.Acos(math.Max(-1, math.Min(1, -py))) / math.Pi
			ti := min(W-1, int(lon*float64(W)))
			tj := min(H-1, int(th*float64(H)))
			k := (tj*W + ti) * 4
			c := RGB{float64(day[k]) / 255, float64(day[k+1]) / 255, float64(day[k+2]) / 255}
			cl := float64(aux[k+1]) / 255
			c = c.Mix(lk.CloudCol, cl)
			nl := px*lx + py*ly + nz*lz
			lit := gxmSmooth(-.12, .45, nl)
			c = c.Scale(.035 + .965*lit*(.55+.45*math.Max(0, nl)))
			em := float64(aux[k]) / 255 * night * (1 - gxmSmooth(-.1, .25, nl)) * (1 - cl*.7)
			c = RGB{c.R + lk.Emit.R*em, c.G + lk.Emit.G*em, c.B + lk.Emit.B*em}
			f := math.Pow(1-nz, 2.5) * lk.AtmoK * (lit*.9 + .1)
			c = c.Mix(lk.Atmo, clamp01(f))
			a := clamp01((1 - math.Sqrt(d2)) * float64(S) / 2 / margin * 1.5)
			out[o], out[o+1], out[o+2], out[o+3] = uint8(clamp01(c.R)*a*255), uint8(clamp01(c.G)*a*255), uint8(clamp01(c.B)*a*255), uint8(a*255)
		}
	}
	return out
}

const gxmDisc = .92

func gxmWarp(x, y float64, seed uint32) (float64, float64) {
	wx := gxmFbm3(x*2.6, y*2.6, 1.3, seed+31, 3) - .5
	wy := gxmFbm3(x*2.6, y*2.6, 7.9, seed+37, 3) - .5
	return x + wx*.09, y + wy*.09
}

func gxmRegionAt(pl *GxPlanet, x, y float64, seed uint32) int {
	if len(pl.Regions) == 0 {
		return -1
	}
	wx, wy := gxmWarp(x, y, seed)
	return gxNearest(pl, wx, wy)
}

type gxmSurf struct {
	S     int
	Col   []RGB
	Shade []float32
	Night []float32
	Emit  []float32
	Reg   []int8
	Water []bool
	Atmo  []byte
	Rim   []RGB
	lk    *gxmLook
}

var gxmSurfL = [3]float64{-.46, -.5, .73}

func gxmSurfBase(lk *gxmLook, seed uint32, pl *GxPlanet, S int) *gxmSurf {
	n := S * S
	s := &gxmSurf{S: S, Col: make([]RGB, n), Shade: make([]float32, n), Night: make([]float32, n), Emit: make([]float32, n),
		Reg: make([]int8, n), Water: make([]bool, n), Atmo: make([]byte, n*4), Rim: make([]RGB, n), lk: lk}
	cr := gxmCraters(lk, seed)
	es := make([]float64, n)
	ln := math.Sqrt(gxmSurfL[0]*gxmSurfL[0] + gxmSurfL[1]*gxmSurfL[1] + gxmSurfL[2]*gxmSurfL[2])
	lx, ly, lz := gxmSurfL[0]/ln, gxmSurfL[1]/ln, gxmSurfL[2]/ln
	for j := 0; j < S; j++ {
		for i := 0; i < S; i++ {
			k := j*S + i
			x := ((float64(i)+.5)/float64(S)*2 - 1) / gxmDisc
			y := ((float64(j)+.5)/float64(S)*2 - 1) / gxmDisc
			d2 := x*x + y*y
			if d2 > 1 {
				s.Reg[k] = -1
				d := math.Sqrt(d2)
				g := lk.AtmoK * .6 * math.Exp(-(d-1)*14) * clamp01((x*lx+y*ly)/d*.7+.55) * gxmSmooth(1/gxmDisc, 1/gxmDisc-.03, d)
				c := lk.Atmo.Scale(g)
				s.Atmo[k*4], s.Atmo[k*4+1], s.Atmo[k*4+2], s.Atmo[k*4+3] = uint8(clamp01(c.R)*255), uint8(clamp01(c.G)*255), uint8(clamp01(c.B)*255), uint8(clamp01(g)*255)
				continue
			}
			z := math.Sqrt(1 - d2)
			p := gxmTerrain(lk, seed, cr, x, y, z)

			p.C = p.C.Mix(lk.CloudCol, p.Cloud*lk.Clouds*.28)
			s.Col[k], s.Water[k], s.Emit[k], es[k] = p.C, p.Water, float32(p.Emit), p.E
			s.Reg[k] = int8(gxmRegionAt(pl, x, y, seed))
			nl := x*lx + y*ly + z*lz
			lit := gxmSmooth(-.18, .4, nl)
			s.Shade[k] = float32((.07 + .93*lit) * (.62 + .38*math.Pow(z, .45)))
			s.Night[k] = float32(1 - gxmSmooth(-.2, .2, nl))
			f := math.Pow(1-z, 2.6) * lk.AtmoK * .9 * (lit*.85 + .15)
			s.Rim[k] = lk.Atmo.Scale(clamp01(f))
		}
	}

	for j := 1; j < S-1; j++ {
		for i := 1; i < S-1; i++ {
			k := j*S + i
			if s.Reg[k] < 0 || s.Water[k] {
				continue
			}
			gx := es[k-1] - es[k+1]
			gy := es[k-S] - es[k+S]
			if s.Reg[k-1] < 0 || s.Reg[k+1] < 0 || s.Reg[k-S] < 0 || s.Reg[k+S] < 0 {
				continue
			}
			s.Col[k] = s.Col[k].Scale(gxmShade(gx*float64(S)/9, gy*float64(S)/9, 1))
		}
	}
	if lk.Sea > 0 && lk.Kind != gxmCity && lk.Kind != gxmHulk && lk.Kind != gxmLava {
		near := gxmNearLand(s, 3)
		for k := range s.Col {
			if s.Reg[k] < 0 {
				continue
			}
			if s.Water[k] && near[k] > 0 {
				s.Col[k] = s.Col[k].Mix(lk.Shallow.Mix(RGB{1, 1, 1}, .35), .5/float64(near[k]))
			} else if !s.Water[k] && near[k] == 1 {
				s.Col[k] = s.Col[k].Scale(.72)
			}
		}
	}
	if lk.Rivers {
		gxmRivers(s, es, seed)
	}
	return s
}

func gxmNearLand(s *gxmSurf, r int) []uint8 {
	S := s.S
	out := make([]uint8, S*S)
	for j := 0; j < S; j++ {
		for i := 0; i < S; i++ {
			k := j*S + i
			if s.Reg[k] < 0 {
				continue
			}
			best := 0
			for d := 1; d <= r && best == 0; d++ {
				for _, o := range [][2]int{{d, 0}, {-d, 0}, {0, d}, {0, -d}, {d, d}, {-d, -d}, {d, -d}, {-d, d}} {
					ii, jj := i+o[0], j+o[1]
					if ii < 0 || jj < 0 || ii >= S || jj >= S || s.Reg[jj*S+ii] < 0 {
						continue
					}
					if s.Water[jj*S+ii] != s.Water[k] {
						best = d
						break
					}
				}
			}
			out[k] = uint8(best)
		}
	}
	return out
}

func gxmRivers(s *gxmSurf, es []float64, seed uint32) {
	S := s.S
	lk := s.lk
	n := 5 + int(seed%5) + S/60
	rs := seed*747796405 + 2891336453
	rnd := func() int {
		rs ^= rs << 13
		rs ^= rs >> 17
		rs ^= rs << 5
		return int(rs & 0x7fffffff)
	}
	riv := lk.Shallow.Mix(lk.Deep, .35)
	for r := 0; r < n*6 && n > 0; r++ {
		k := rnd() % (S * S)
		if s.Reg[k] < 0 || s.Water[k] || es[k] < lk.Sea+.12 {
			continue
		}
		n--
		var path []int
		seen := map[int]bool{}
		cur := k
		for step := 0; step < S*2; step++ {
			path = append(path, cur)
			seen[cur] = true
			i, j := cur%S, cur/S
			best, be := -1, es[cur]+.004
			for _, o := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
				ii, jj := i+o[0], j+o[1]
				if ii < 1 || jj < 1 || ii >= S-1 || jj >= S-1 {
					continue
				}
				q := jj*S + ii
				if s.Reg[q] < 0 || seen[q] {
					continue
				}
				if es[q] < be {
					best, be = q, es[q]
				}
			}
			if best < 0 {

				if len(path) > 8 {
					cx, cy := cur%S, cur/S
					rr := 1 + S/120
					for dy := -rr - 1; dy <= rr+1; dy++ {
						for dx := -rr - 1; dx <= rr+1; dx++ {
							q := (cy+dy)*S + cx + dx
							if dx*dx+dy*dy <= rr*rr+1 && q >= 0 && q < S*S && s.Reg[q] >= 0 {
								s.Col[q], s.Water[q] = lk.Shallow, true
							}
						}
					}
				}
				break
			}
			if s.Water[best] {
				break
			}
			cur = best
		}
		if len(path) < 10 {
			continue
		}
		for pi, q := range path {
			t := float64(pi) / float64(len(path))
			s.Col[q] = s.Col[q].Mix(riv, .55+.35*t)
			s.Water[q] = true
		}
	}
}

type gxmOwnerCol func(owner int) (RGB, bool)

func (s *gxmSurf) Compose(pl *GxPlanet, col gxmOwnerCol, sel int, seed uint32) (pix, fx []byte) {
	S := s.S
	n := S * S
	pix, fx = make([]byte, n*4), make([]byte, n*4)
	own := func(r int8) (RGB, bool) {
		if r < 0 || int(r) >= len(pl.Regions) {
			return RGB{}, false
		}
		return col(pl.Regions[r].Owner)
	}

	light := make([]float32, n)
	ls := seed*2246822519 + 3266489917
	rnd := func() float64 {
		ls ^= ls << 13
		ls ^= ls >> 17
		ls ^= ls << 5
		return float64(ls&0xffffff) / 0xffffff
	}
	for ri, g := range pl.Regions {
		_, owned := col(g.Owner)
		cnt := 5 + 3*g.Value
		k0 := .45
		if owned {
			cnt, k0 = 12+7*g.Value, .9
		}
		if g.Capital {
			cnt += 16
		}
		cx, cy := (g.X*gxmDisc+1)/2*float64(S), (g.Y*gxmDisc+1)/2*float64(S)
		spread := float64(S) * .09
		for c := 0; c < cnt; c++ {

			a := rnd() * 2 * math.Pi
			rr := spread * math.Sqrt(-2*math.Log(math.Max(1e-6, rnd()))) * .55
			if c%5 == 4 {
				rr *= 1.8
			}
			px, py := int(cx+math.Cos(a)*rr), int(cy+math.Sin(a)*rr)
			if px < 1 || py < 1 || px >= S-1 || py >= S-1 {
				continue
			}
			q := py*S + px
			if int(s.Reg[q]) != ri || s.Water[q] {
				continue
			}
			k := float32(k0 * (.6 + .4*rnd()))
			light[q] += k
			for _, o := range []int{1, -1, S, -S} {
				light[q+o] += k * .35
			}
		}
	}

	selD := make([]int8, n)
	for k := range selD {
		selD[k] = -1
	}
	var queue []int
	for j := 0; j < S; j++ {
		for i := 0; i < S; i++ {
			k := j*S + i
			r := s.Reg[k]
			if r < 0 {
				continue
			}
			border, kind := 0, 0
			var other int8 = -1
			for _, o := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}, {2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
				ii, jj := i+o[0], j+o[1]
				var r2 int8 = -1
				if ii >= 0 && jj >= 0 && ii < S && jj < S {
					r2 = s.Reg[jj*S+ii]
				}
				if r2 != r {
					d := max(abs(o[0]), abs(o[1]))
					if border == 0 || d < border {
						border = d
						kind = 1
						other = r2
						if r2 < 0 {
							kind = 2
						}
					}
				}
			}
			c := s.Col[k]
			fc, owned := own(r)
			if owned {
				c = c.Mix(fc, .2)
			} else {
				c = c.Scale(.93)
			}
			if int(r) == sel {
				c = c.Mix(RGB{1, .96, .78}, .1)
			}
			if border > 0 && kind == 1 {
				_, oo := own(other)
				switch {
				case owned && border == 1:
					c = fc.Mix(RGB{1, 1, 1}, .25)
				case owned:
					c = c.Mix(fc, .6)
				case border == 1 && !oo:
					c = c.Mix(RGB{.08, .08, .1}, .55)
				}
			}
			if int(r) == sel && border > 0 && border <= 2 && kind == 1 || int(r) == sel && kind == 2 && border == 1 {
				selD[k] = 0
				queue = append(queue, k)
			}
			sh := float64(s.Shade[k])
			c = c.Scale(sh)
			c = RGB{c.R + s.Rim[k].R, c.G + s.Rim[k].G, c.B + s.Rim[k].B}
			nt := float64(s.Night[k])
			em := float64(light[k])*(.55+1.1*nt) + float64(s.Emit[k])*(.15+.85*nt)*.8
			if em > 0 {
				lc := s.lk.Emit
				c = RGB{c.R + lc.R*em, c.G + lc.G*em, c.B + lc.B*em}
			}
			gxmPut(pix, k, c, 1)
		}
	}
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		d := selD[k]
		if d >= 7 {
			continue
		}
		for _, o := range []int{1, -1, S, -S} {
			q := k + o
			if q >= 0 && q < n && s.Reg[q] >= 0 && int(s.Reg[q]) == sel && selD[q] < 0 {
				selD[q] = d + 1
				queue = append(queue, q)
			}
		}
	}
	for k, d := range selD {
		if d < 0 {
			continue
		}
		a := 1.0
		if d > 0 {
			a = .4 * (1 - float64(d)/8)
		}
		c := RGB{1, .84, .36}
		fx[k*4], fx[k*4+1], fx[k*4+2], fx[k*4+3] = uint8(c.R*a*255), uint8(c.G*a*255), uint8(c.B*a*255), uint8(a*255)
	}

	for k := 0; k < n; k++ {
		if s.Reg[k] < 0 {
			copy(pix[k*4:k*4+4], s.Atmo[k*4:k*4+4])
		}
	}
	return pix, fx
}

func gxmNebula(W, H int, seed uint32, cx, cy float64) []byte {
	pix := make([]byte, W*H*4)
	asp := float64(W) / float64(H)
	for j := 0; j < H; j++ {
		for i := 0; i < W; i++ {
			u, v := float64(i)/float64(W), float64(j)/float64(H)
			dx, dy := (u-cx)*asp, (v-cy)*1.6
			r := math.Hypot(dx, dy) + 1e-6
			th := math.Atan2(dy, dx)

			arm := .5 + .5*math.Cos(2*(th-math.Log(r)*2.4)+gxmFbm3(u*3, v*3, .5, seed, 3)*2.2)
			arm = math.Pow(arm, 2.2) * math.Exp(-r*1.1)
			n := gxmFbm3(u*4.5, v*4.5, 1.7, seed+1, 5)
			n2 := gxmFbm3(u*7, v*7, 3.1, seed+2, 4)
			dust := gxmRidge3(u*5, v*5, 2.2, seed+3, 4)
			den := arm*(.55+.9*n) + .18*gxmSmooth(.55, .85, n)
			core := math.Exp(-r * r * 9)
			c1 := RGB{.30, .18, .52}.Mix(RGB{.12, .32, .58}, gxmSmooth(.35, .7, n2))
			c1 = c1.Mix(RGB{.62, .22, .42}, gxmSmooth(.62, .82, n)*.6)
			c := RGB{.018, .024, .05}
			c = c.Mix(c1, clamp01(den*.75))
			c = c.Mix(RGB{1, .86, .66}, clamp01(core*.55))
			c = c.Scale(1 - .55*gxmSmooth(.72, .92, dust)*clamp01(den*2))
			gxmPut(pix, j*W+i, c, 1)
		}
	}
	return pix
}

func gxmArmDensity(u, v, asp, cx, cy float64, seed uint32) float64 {
	dx, dy := (u-cx)*asp, (v-cy)*1.6
	r := math.Hypot(dx, dy) + 1e-6
	th := math.Atan2(dy, dx)
	arm := .5 + .5*math.Cos(2*(th-math.Log(r)*2.4)+gxmFbm3(u*3, v*3, .5, seed, 3)*2.2)
	return clamp01(math.Pow(arm, 2)*math.Exp(-r*.9) + .15)
}

func gxmRingPix(W, H int, seed uint32, c RGB) []byte {
	pix := make([]byte, W*H*4)
	S := W
	for j := 0; j < H; j++ {
		for i := 0; i < W; i++ {
			x, y := (float64(i)+.5)/float64(W)*2-1, (float64(j)+.5)/float64(H)*2-1
			r := math.Hypot(x, y)
			if r < .62 || r > 1 {
				continue
			}
			t := (r - .62) / .38
			band := .6 + .4*math.Sin(t*15+gxmVal3(t*6, 0, .5, seed)*3)
			gap := gxmSmooth(.05, 0, math.Abs(t-.62))
			a := band * (1 - gap) * gxmSmooth(0, .08, t) * gxmSmooth(1, .9, t) * .75
			cc := c.Mix(RGB{1, 1, 1}, .25*band)
			pix[(j*S+i)*4] = uint8(clamp01(cc.R) * a * 255)
			pix[(j*S+i)*4+1] = uint8(clamp01(cc.G) * a * 255)
			pix[(j*S+i)*4+2] = uint8(clamp01(cc.B) * a * 255)
			pix[(j*S+i)*4+3] = uint8(a * 255)
		}
	}
	return pix
}

func gxmGlowPix(S int) []byte {
	pix := make([]byte, S*S*4)
	for j := 0; j < S; j++ {
		for i := 0; i < S; i++ {
			x, y := (float64(i)+.5)/float64(S)*2-1, (float64(j)+.5)/float64(S)*2-1
			r := math.Hypot(x, y)
			a := clamp01(math.Exp(-r*r*7)*.85 + math.Exp(-r*r*60)*.6 - gxmSmooth(.9, 1, r)*.05)
			if r >= 1 {
				a = 0
			}
			v := uint8(a * 255)
			pix[(j*S+i)*4], pix[(j*S+i)*4+1], pix[(j*S+i)*4+2], pix[(j*S+i)*4+3] = v, v, v, v
		}
	}
	return pix
}
