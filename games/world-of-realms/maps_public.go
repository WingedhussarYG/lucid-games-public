package main

import "math"

type publicLandform struct {
	key, name                string
	style, biome             int
	density, relief, bearing float64
	nomad                    bool
}

const (
	publicPlain = iota
	publicGrove
	publicShelf
	publicBend
	publicPools
	publicCoast
	publicIsles
	publicMoor
)

var publicLandformLabels = []string{"들판과 얕은 골짜기 사이에 마을을 세웁니다.", "숲띠의 틈 사이로 이동합니다.", "높이가 다른 두 암반 사이에 통로가 있습니다.", "굽은 물길을 따라 여울과 합류점이 생깁니다.", "흩어진 호수 사이로 건설할 땅이 이어집니다.", "바닷가와 내륙의 자원을 함께 이용합니다.", "출발 섬과 무인도를 잇는 해상 지도입니다.", "얕은 습지와 둔덕이 교차합니다."}

// stdMaps: 일반 게임 지도(maps_classic.go)에, 이전 공개판 지도를 숨김으로 덧붙인다.
// 이전 지도는 저장 파일과 캠페인이 계속 쓰므로 열쇠와 생성기를 그대로 둔다.
func stdMaps() []MapDef {
	result := classicMaps()
	for _, cfg := range publicLandforms {
		d := MapDef{Key: cfg.key, Name: cfg.name, Desc: publicLandformLabels[cfg.style], Biome: cfg.biome, Forest: cfg.density, Rad: .32, Nomad: cfg.nomad, Cat: "표준", Legacy: true}
		if cfg.style == publicGrove {
			d.Cat = "숲·닫힌 지형"
		}
		if cfg.style >= publicCoast || cfg.style == publicPools || cfg.style == publicBend {
			d.Cat = "물"
		}
		d.Island = cfg.style == publicIsles
		d.Naval = d.Island
		d.Shape = func(c *mapCtx) { cfg.shape(c) }
		if d.Island || cfg.style == publicCoast || cfg.style == publicPools {
			d.Res = func(c *mapCtx) { c.pondFish(7) }
		}
		result = append(result, d)
	}
	return result
}
func (m publicLandform) shape(c *mapCtx) {
	a := m.bearing + .16*(c.r.Float64()-.5)
	pt := func(x, y float64) fpt {
		return fpt{c.c + c.sc(math.Cos(a)*x-math.Sin(a)*y), c.c + c.sc(math.Sin(a)*x+math.Cos(a)*y)}
	}
	hill := func(x, y, r, h float64) { p := pt(x, y); c.raise(p.X, p.Y, c.sc(r), h*m.relief) }
	grove := func(x, y, xx, yy, w float64) { c.forestLine(pt(x, y), pt(xx, yy), c.sc(w), 2) }
	basin := func(x, y, r float64, t Terrain) { p := pt(x, y); c.blob(p.X, p.Y, c.sc(r), t, .2+c.r.Float64()*.23) }
	ridge := func(x, y, xx, yy, w float64) { c.peakRidge(pt(x, y), pt(xx, yy), c.sc(w), 2, true) }
	switch m.style {
	case publicPlain:
		hill(-.22, .09, .17, .45)
		hill(.16, -.25, .12, .72)
		grove(-.41, -.14, -.22, .04, .022)
		basin(.22, .19, .038, TShallow)
	case publicGrove:
		grove(-.46, -.13, -.08, .07, .039)
		grove(-.07, .10, .43, .31, .046)
		grove(-.27, .32, .10, .21, .024)
		hill(.2, -.15, .15, .65)
	case publicShelf:
		ridge(-.34, -.16, -.02, .06, .035)
		ridge(.10, -.12, .37, -.29, .027)
		hill(-.20, -.11, .19, .95)
		hill(.25, -.18, .18, .78)
		grove(.10, .27, .40, .17, .02)
	case publicBend:
		c.river([]fpt{pt(-.70, -.23), pt(-.19, -.05), pt(.03, .23), pt(.28, .17), pt(.70, .37)}, c.sc(.023), c.sc(.18), TWater)
		c.river([]fpt{pt(.30, -.48), pt(.12, -.12), pt(.03, .23)}, c.sc(.013), c.sc(.09), TShallow)
		hill(-.24, .20, .14, .75)
	case publicPools:
		for _, q := range [][3]float64{{-.27, -.15, .085}, {.03, -.19, .067}, {.16, .13, .113}, {-.19, .26, .055}} {
			basin(q[0], q[1], q[2]*m.relief, TWater)
		}
		grove(-.11, .08, -.23, .21, .015)
	case publicCoast:
		for y := 0; y < c.n; y++ {
			for x := 0; x < c.n; x++ {
				dx, dy := (float64(x)-c.c)/float64(c.n), (float64(y)-c.c)/float64(c.n)
				along, across := dx*math.Cos(a)+dy*math.Sin(a), -dx*math.Sin(a)+dy*math.Cos(a)
				edge := .32 + .088*math.Sin(9*along+m.bearing) + .037*math.Sin(18*along)
				if across > edge {
					c.set(x, y, TWater)
				} else if across > edge-.021 {
					c.set(x, y, TShallow)
				}
			}
		}
		hill(-.08, -.20, .15, .78)
	case publicIsles:
		c.fill(TWater)
		for i := range c.starts {
			p := c.center(i)
			r := math.Min(c.sc(.17), c.sc(.53)/math.Sqrt(float64(len(c.starts))))
			c.blob(p.X, p.Y, r, TGrass, .31)
			c.blob(p.X+r*.48, p.Y+r*.23, r*.64, TGrass2, .32)
		}
		basin(-.04, -.08, .082, TGrass)
		basin(.12, .06, .052, TGrass2)
		c.reForest(.63)
	case publicMoor:
		for j := 0; j < 6; j++ {
			p := pt(-.39+.14*float64(j), .09*math.Sin(float64(j)*1.8))
			c.blob(p.X, p.Y, c.sc(.068), TShallow, .28)
		}
		basin(-.20, -.26, .062, TWater)
		hill(.15, .24, .13, .58)
		grove(-.1, -.22, .20, -.13, .018)
	}
}

func mapKeysOf(ms []MapType) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.Key
	}
	return out
}
