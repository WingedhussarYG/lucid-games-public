package main

import (
	"math"
	"math/rand"
	"sort"
)

const (
	bTemperate = iota
	bArid
	bDesert
	bSnow
	bTropical
	bSteppe
)

type MapDef struct {
	Key, Name, Cat, Desc string
	Biome                int
	Forest               float64
	Rad                  float64
	Naval                bool
	NoLink               bool
	Island               bool
	Nomad                bool
	Mask                 []string
	Shape                func(c *mapCtx)
	Res                  func(c *mapCtx)
}

var mapCats = []string{"표준", "물", "숲·닫힌 지형", "특수", "실제 지형"}

type fpt struct{ X, Y float64 }

type mapCtx struct {
	g      *Game
	m      *Map
	n      int
	c      float64
	r      *rand.Rand
	def    *MapDef
	starts []Pt
	order  []int
	fords  [][3]float64
	lanes  []bool
	linked bool // linkStarts joined the starts (m040_maps.go unblockStarts)
	resv   []bool
	a0     float64
	biome  int
	rnz    [2]*valueNoise

	craterPts [][3]float64
}

func (c *mapCtx) in(x, y int) bool { return c.m.In(x, y) }
func (c *mapCtx) at(x, y int) Terrain {
	if !c.m.In(x, y) {
		return TWater
	}
	return c.m.T[c.m.I(x, y)]
}
func (c *mapCtx) set(x, y int, t Terrain) {
	if c.m.In(x, y) {
		c.m.T[c.m.I(x, y)] = t
	}
}

func (c *mapCtx) sc(f float64) float64 { return f * float64(c.n) }

func (c *mapCtx) center(i int) fpt {
	return fpt{float64(c.starts[i].X) + 2, float64(c.starts[i].Y) + 2}
}

func (c *mapCtx) angOf(i int) float64 {
	p := c.center(i)
	return math.Atan2(p.Y-c.c, p.X-c.c)
}

func (c *mapCtx) polar(a, d float64) fpt { return fpt{c.c + math.Cos(a)*d, c.c + math.Sin(a)*d} }

func (c *mapCtx) stamp(px, py, rad float64, t Terrain, only func(Terrain) bool) {
	ri := int(rad) + 1
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			x, y := int(px)+dx, int(py)+dy
			if !c.in(x, y) {
				continue
			}
			if math.Hypot(float64(x)+0.5-px, float64(y)+0.5-py) > rad {
				continue
			}
			if only != nil && !only(c.at(x, y)) {
				continue
			}
			c.set(x, y, t)
		}
	}
}

func (c *mapCtx) blob(cx, cy, rad float64, t Terrain, rough float64) {
	nz := newNoise(c.r, 16, math.Max(3, rad/2.5))
	ri := int(rad*(1+rough)) + 2
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			x, y := int(cx)+dx, int(cy)+dy
			if !c.in(x, y) {
				continue
			}
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy) / rad
			if d+(nz.at(float64(x), float64(y))-0.5)*rough*2 < 1 {
				c.set(x, y, t)
			}
		}
	}
}

func (c *mapCtx) river(pts []fpt, w, fordEvery float64, t Terrain) {
	nz := newNoise(c.r, 16, 7)
	acc := fordEvery * (0.35 + c.r.Float64()*0.3)
	amp := 2.5 + w
	for k := 0; k+1 < len(pts); k++ {
		a, b := pts[k], pts[k+1]
		L := math.Hypot(b.X-a.X, b.Y-a.Y)
		if L < 0.01 {
			continue
		}
		steps := int(L*2) + 1
		px0, py0 := -(b.Y-a.Y)/L, (b.X-a.X)/L
		for s := 0; s <= steps; s++ {
			f := float64(s) / float64(steps)
			x, y := a.X+(b.X-a.X)*f, a.Y+(b.Y-a.Y)*f
			off := (nz.at(x, y) - 0.5) * 2 * amp
			x, y = x+px0*off, y+py0*off
			c.stamp(x, y, w, t, nil)
			acc += L / float64(steps)
			if fordEvery > 0 && acc >= fordEvery {
				acc = 0
				if x > 3 && y > 3 && x < float64(c.n-3) && y < float64(c.n-3) {
					c.fords = append(c.fords, [3]float64{x, y, w + 1.6})
				}
			}
		}
	}
}

func (c *mapCtx) applyFords() {
	for _, f := range c.fords {
		c.stamp(f[0], f[1], f[2], TShallow, func(t Terrain) bool { return t == TWater })
	}
	c.fords = c.fords[:0]
}

func (c *mapCtx) ring(cx, cy, r0, r1 float64, t Terrain, gaps []float64, gapW float64) {
	nz := newNoise(c.r, 16, 4)
	ri := int(r1) + 3
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			x, y := int(cx)+dx, int(cy)+dy
			if !c.in(x, y) {
				continue
			}
			fx, fy := float64(x)+0.5-cx, float64(y)+0.5-cy
			d := math.Hypot(fx, fy) + (nz.at(float64(x), float64(y))-0.5)*2.4
			if d < r0 || d > r1 {
				continue
			}
			a := math.Atan2(fy, fx)
			open := false
			for _, g := range gaps {
				if math.Abs(math.Remainder(a-g, 2*math.Pi))*d < gapW {
					open = true
				}
			}
			if !open {
				c.set(x, y, t)
			}
		}
	}
}

func (c *mapCtx) edgeSea(w float64) {
	nz := newNoise(c.r, 16, 6)
	for y := 0; y < c.n; y++ {
		for x := 0; x < c.n; x++ {
			d := math.Min(math.Min(float64(x), float64(y)), math.Min(float64(c.n-1-x), float64(c.n-1-y)))
			if d < w+(nz.at(float64(x), float64(y))-0.5)*w*1.2 {
				c.set(x, y, TWater)
			}
		}
	}
}

func (c *mapCtx) outerSea(r float64) {
	nz := newNoise(c.r, 16, 7)
	for y := 0; y < c.n; y++ {
		for x := 0; x < c.n; x++ {
			d := math.Hypot(float64(x)-c.c, float64(y)-c.c)/c.c + (nz.at(float64(x), float64(y))-0.5)*0.22
			if d > r {
				c.set(x, y, TWater)
			}
		}
	}
}

func (c *mapCtx) fill(t Terrain) {
	for i := range c.m.T {
		c.m.T[i] = t
	}
}

func (c *mapCtx) betweenAngles() []float64 {
	np := len(c.order)
	var out []float64
	if np < 2 {
		return []float64{c.a0 + math.Pi}
	}
	for k := 0; k < np; k++ {
		a1 := c.angOf(c.order[k])
		a2 := c.angOf(c.order[(k+1)%np])
		d := math.Remainder(a2-a1, 2*math.Pi)
		if np == 2 {
			out = append(out, a1+math.Pi/2)
			continue
		}
		out = append(out, a1+d/2)
	}
	return out
}

func (c *mapCtx) divideAngle() float64 {
	np := len(c.order)
	if np < 2 {
		return c.a0 + math.Pi/2
	}
	half := np / 2
	a1 := c.angOf(c.order[half-1])
	a2 := c.angOf(c.order[half])
	return a1 + math.Remainder(a2-a1, 2*math.Pi)/2
}

func (c *mapCtx) towardCenter(i int) float64 {
	p := c.center(i)
	return math.Atan2(c.c-p.Y, c.c-p.X)
}

func isLandT(t Terrain) bool { return t != TWater && t != TShallow }

var mapDefs []MapDef

func init() {
	mapDefs = append(mapDefs, stdMaps()...)
	mapDefs = append(mapDefs, moreMaps()...)
	mapDefs = append(mapDefs, realMaps()...)
	mapTypes = mapTypes[:0]
	for _, d := range mapDefs {
		mapTypes = append(mapTypes, MapType{d.Key, d.Name})
	}
}

func mapDefOf(k string) *MapDef {
	for i := range mapDefs {
		if mapDefs[i].Key == k {
			return &mapDefs[i]
		}
	}
	return &mapDefs[0]
}

func resolveMapKey(k string, r *rand.Rand) string {
	switch k {
	case "randommap", "randomreal", "randomwater":
		if to, ok := pickListedMap(k, r); ok {
			return to
		}
		var pool []string
		for _, d := range mapDefs {
			if d.Shape == nil && d.Mask == nil && d.Key != "arabia" {
				continue
			}
			switch {
			case k == "randomreal" && d.Cat == "실제 지형":
				pool = append(pool, d.Key)
			case k == "randomwater" && d.Cat == "물":
				pool = append(pool, d.Key)
			case k == "randommap" && d.Cat != "실제 지형" && d.Cat != "특수" && !d.Naval:
				pool = append(pool, d.Key)
			}
		}
		if len(pool) > 0 {
			return pool[r.Intn(len(pool))]
		}
		return "arabia"
	}
	return k
}

func stdMaps() []MapDef {
	return []MapDef{

		{Key: "arabia", Name: "성긴 숲 들판", Cat: "표준", Biome: bArid, Forest: 0.74,
			Desc: "트인 마른 땅에 작은 숲이 흩어져 있습니다. 가장 기본이 되는 대전 지도."},
		{Key: "arena", Name: "숲 울타리 거점", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.72,
			Desc: "마을마다 두꺼운 숲 울타리가 둘러 있고 입구가 하나뿐입니다. 느긋한 성장전.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					c.ring(p.X, p.Y, 15, 17.5, TForest, []float64{c.towardCenter(i)}, 3.5)
				}
			}},
		{Key: "blackforest", Name: "빽빽한 숲길", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.5,
			Desc: "빽빽한 숲 사이로 좁은 길만 나 있습니다. 공격로가 적어 수비하기 좋습니다.",
			Shape: func(c *mapCtx) {
				for _, s := range c.starts {
					c.g.carve(s.X+2, s.Y+2, int(c.c), int(c.c), 2)
				}
				np := len(c.starts)
				for i := range c.starts {
					j := (i + 1) % np
					if np > 2 {
						c.g.carve(c.starts[i].X+2, c.starts[i].Y+2, c.starts[j].X+2, c.starts[j].Y+2, 1)
					}
				}
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						if x < 3 || y < 3 || x >= c.n-3 || y >= c.n-3 {
							c.set(x, y, TForest)
						}
					}
				}
			}},
		{Key: "goldrush", Name: "가운데 금맥", Cat: "표준", Biome: bArid, Forest: 0.73,
			Desc: "지도 한가운데 큰 금광이 있습니다. 가운데를 차지하려는 다툼이 벌어집니다.",
			Shape: func(c *mapCtx) {
				c.ring(c.c, c.c, c.sc(0.09), c.sc(0.12), TForest, c.towardAll(), 3)
			},
			Res: func(c *mapCtx) { c.g.cluster(NGold, int(c.c), int(c.c), 30, 800, c.resv) }},
		{Key: "nomad", Name: "떠돌이 정착 · 해안", Cat: "특수", Biome: bTemperate, Forest: 0.72, Nomad: true,
			Desc:  "마을 회관 없이 주민만으로 시작합니다. 자리를 골라 마을을 세우세요. 가장자리는 바다입니다.",
			Shape: func(c *mapCtx) { c.edgeSea(c.sc(0.06)) }},
		{Key: "basidek", Name: "떠돌이 정착 · 내륙", Cat: "특수", Biome: bArid, Forest: 0.74, Nomad: true,
			Desc: "물 없는 땅에서 마을 회관 없이 시작합니다."},
		{Key: "steppe", Name: "너른 풀밭", Cat: "표준", Biome: bSteppe, Forest: 0.82,
			Desc: "나무가 드문 넓은 풀밭. 사냥감이 많고 기병이 활약합니다."},
		{Key: "highland", Name: "굽이 강 고지", Cat: "표준", Biome: bTemperate, Forest: 0.7,
			Desc: "굽이진 강이 땅을 가르지만 곳곳의 얕은 여울로 건널 수 있습니다.",
			Shape: func(c *mapCtx) {
				for k := 0; k < 2; k++ {
					a := c.r.Float64() * math.Pi
					p0, p1 := c.polar(a, c.c*1.5), c.polar(a+math.Pi, c.c*1.5)
					mid := c.polar(a+math.Pi/2, (c.r.Float64()-0.5)*c.sc(0.3))
					c.river([]fpt{p0, mid, p1}, 2.4, 16, TWater)
				}
				for k := 0; k < 3; k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.3))
					c.blob(p.X, p.Y, c.sc(0.035)+2, TWater, 0.3)
				}
			}},
		{Key: "rivers", Name: "바퀴살 강", Cat: "표준", Biome: bTemperate, Forest: 0.72,
			Desc: "가운데 호수에서 강이 뻗어 나가 플레이어 사이를 가릅니다. 여울로 건너세요.",
			Shape: func(c *mapCtx) {
				for _, a := range c.betweenAngles() {
					c.river([]fpt{c.polar(a, c.sc(0.08)), c.polar(a+0.15, c.sc(0.3)), c.polar(a, c.c*1.5)}, 2.6, 20, TWater)
				}
				c.blob(c.c, c.c, c.sc(0.08), TWater, 0.3)
			}},
		{Key: "riverdivide", Name: "큰 강 가름", Cat: "물", Biome: bTemperate, Forest: 0.74,
			Desc: "큰 강 하나가 두 편을 가릅니다. 여울 몇 곳과 강 위의 배가 승부를 가릅니다.",
			Shape: func(c *mapCtx) {
				a := c.divideAngle()
				c.river([]fpt{c.polar(a, c.c*1.5), c.polar(a, c.sc(0.15)), c.polar(a+math.Pi, c.sc(0.15)), c.polar(a+math.Pi, c.c*1.5)}, 4.5, 34, TWater)
			}},
		{Key: "valley", Name: "강 골짜기", Cat: "표준", Biome: bTemperate, Forest: 0.78,
			Desc: "강이 흐르는 골짜기 양옆으로 숲이 긴 등성이를 이룹니다.",
			Shape: func(c *mapCtx) {
				a := c.divideAngle()
				c.river([]fpt{c.polar(a, c.c*1.5), c.polar(a+math.Pi, c.c*1.5)}, 2.2, 18, TWater)
				for _, side := range []float64{-1, 1} {
					off := fpt{math.Cos(a+math.Pi/2) * c.sc(0.12) * side, math.Sin(a+math.Pi/2) * c.sc(0.12) * side}
					p0, p1 := c.polar(a, c.c*1.4), c.polar(a+math.Pi, c.c*1.4)
					c.forestLine(fpt{p0.X + off.X, p0.Y + off.Y}, fpt{p1.X + off.X, p1.Y + off.Y}, 2.5, 3)
				}
			}},
		{Key: "mountainpass", Name: "능선 고갯길", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.76,
			Desc: "플레이어 사이를 숲 산줄기가 막고 좁은 고갯길만 열려 있습니다.",
			Shape: func(c *mapCtx) {
				for _, a := range c.betweenAngles() {
					c.forestLine(c.polar(a, c.sc(0.06)), c.polar(a, c.c*1.45), 3, 2)
				}
			}},
		{Key: "fortress", Name: "세 문 숲 성채", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.74,
			Desc: "마을마다 숲 성벽이 두르고 문이 셋 있습니다. 근처에 석재가 넉넉합니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					t := c.towardCenter(i)
					c.ring(p.X, p.Y, 14, 16.5, TForest, []float64{t, t + 2.1, t - 2.1}, 2.5)
				}
			},
			Res: func(c *mapCtx) { c.perPlayer(NStone, 2, 5, 350, 10, 14) }},
		{Key: "hideout", Name: "숲속 외길 빈터", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.6,
			Desc: "깊은 숲속 빈터에서 시작합니다. 바깥으로 나가는 길은 하나뿐입니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					c.ring(p.X, p.Y, 13, 19, TForest, []float64{c.towardCenter(i)}, 2.5)
				}
			}},
		{Key: "lombardia", Name: "호숫가 숲 마을", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.75,
			Desc: "숲으로 감싼 마을들이 가운데 호수를 둘러싸고 있습니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					c.ring(p.X, p.Y, 14, 17, TForest, []float64{c.towardCenter(i)}, 3)
				}
				c.blob(c.c, c.c, c.sc(0.09), TWater, 0.3)
			}},
		{Key: "hillfort", Name: "숲 두른 보물 언덕", Cat: "특수", Biome: bTemperate, Forest: 0.74,
			Desc: "가운데 숲으로 둘러싼 언덕에 금과 석재가 모여 있습니다.",
			Shape: func(c *mapCtx) {
				c.ring(c.c, c.c, c.sc(0.1), c.sc(0.14), TForest, c.towardAll(), 3)
			},
			Res: func(c *mapCtx) {
				c.g.cluster(NGold, int(c.c)-3, int(c.c), 12, 800, c.resv)
				c.g.cluster(NStone, int(c.c)+3, int(c.c), 8, 350, c.resv)
			}},
		{Key: "acropolis", Name: "유물 성채 언덕", Cat: "특수", Biome: bArid, Forest: 0.78,
			Desc: "가운데 성채 언덕에 유물이 모셔져 있습니다. 네 갈래 길로만 오를 수 있습니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.12), TDirt, 0.15)
				c.ring(c.c, c.c, c.sc(0.12), c.sc(0.15), TForest, []float64{c.a0 + math.Pi/4, c.a0 + 3*math.Pi/4, c.a0 - math.Pi/4, c.a0 - 3*math.Pi/4}, 2.5)
			},
			Res: func(c *mapCtx) {
				for k := 0; k < 2; k++ {
					if x, y, ok := c.g.Map.FreeNear(int(c.c)+k*4-2, int(c.c), false); ok {
						c.g.AddNature(NRelic, x, y, 0)
						c.g.relics++
					}
				}
				c.g.cluster(NStone, int(c.c), int(c.c)+4, 6, 350, c.resv)
			}},
		{Key: "goldenpit", Name: "트인 금 분지", Cat: "특수", Biome: bArid, Forest: 0.76,
			Desc:  "가운데 구덩이에 금이 가득합니다. 넓게 트여 있어 지키기 어렵습니다.",
			Shape: func(c *mapCtx) { c.blob(c.c, c.c, c.sc(0.11), TDirt, 0.2) },
			Res: func(c *mapCtx) {
				for k := 0; k < 4; k++ {
					p := c.polar(c.a0+float64(k)*math.Pi/2+math.Pi/4, c.sc(0.05))
					c.g.cluster(NGold, int(p.X), int(p.Y), 8, 800, c.resv)
				}
			}},
		{Key: "budapest", Name: "뒤뜰 연못", Cat: "표준", Biome: bTemperate, Forest: 0.73,
			Desc: "마을마다 뒤쪽에 작은 호수가 있어 물고기를 잡을 수 있습니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					a := c.towardCenter(i) + math.Pi
					c.blob(p.X+math.Cos(a)*17, p.Y+math.Sin(a)*17, 5.5, TWater, 0.25)
				}
			},
			Res: func(c *mapCtx) { c.pondFish(4) }},
		{Key: "oasis", Name: "야자 샘터", Cat: "표준", Biome: bDesert, Forest: 0.86,
			Desc: "사막 한가운데, 마을마다 야자수에 둘러싸인 오아시스가 있습니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					a := c.towardCenter(i) + math.Pi*0.75
					q := fpt{p.X + math.Cos(a)*16, p.Y + math.Sin(a)*16}
					c.ring(q.X, q.Y, 5, 8, TForest, []float64{a + math.Pi}, 2.5)
					c.blob(q.X, q.Y, 4.5, TWater, 0.2)
				}
			},
			Res: func(c *mapCtx) { c.pondFish(2) }},
		{Key: "cenotes", Name: "밀림 샘구멍", Cat: "특수", Biome: bTropical, Forest: 0.7,
			Desc: "밀림 곳곳에 깊은 샘(세노테)이 뚫려 있고 마을은 숲으로 둘러싸여 있습니다.",
			Shape: func(c *mapCtx) {
				for i := range c.starts {
					p := c.center(i)
					t := c.towardCenter(i)
					c.ring(p.X, p.Y, 14, 16.5, TForest, []float64{t + 0.8, t - 0.8}, 2.5)
				}
				for k := 0; k < 6+len(c.starts)*2; k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.42))
					c.blob(p.X, p.Y, 2.5+c.r.Float64()*1.5, TWater, 0.2)
				}
			}},
		{Key: "africanclearing", Name: "밀림 속 빈터", Cat: "표준", Biome: bTropical, Forest: 0.78,
			Desc: "둘레를 두꺼운 밀림이 감싼 넓은 빈터. 사냥감이 아주 많습니다.",
			Shape: func(c *mapCtx) {
				nz := newNoise(c.r, 16, 6)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						if math.Hypot(float64(x)-c.c, float64(y)-c.c)/c.c+(nz.at(float64(x), float64(y))-0.5)*0.2 > 0.9 {
							c.set(x, y, TForest)
						}
					}
				}
			},
			Res: func(c *mapCtx) { c.perPlayerSingle(NDeer, 5, 140, 12, 24); c.perPlayerSingle(NBoar, 1, 340, 14, 22) }},
		{Key: "kilimanjaro", Name: "가운데 큰 산", Cat: "특수", Biome: bTropical, Forest: 0.76,
			Desc: "한가운데 눈 덮인 큰 산이 솟아 있고 밀림이 산기슭을 둘러쌉니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.12), TSnow, 0.2)
				c.ring(c.c, c.c, c.sc(0.12), c.sc(0.17), TForest, c.towardAll(), 3)
			},
			Res: func(c *mapCtx) {
				x1, y1, x2, y2 := int(c.c)-2, int(c.c)-2, int(c.c)+3, int(c.c)+3
				if c.g.Map.Kind == "p_pebivo" && c.g.S.Campaign == nil {
					o := orvaneTempleObj(c.n, true)
					x1, y1, x2, y2 = int(o.X)-3, int(c.c), int(c.c), int(o.Y)+int(o.FP)+3
				}
				c.g.cluster(NGold, x1, y1, 8, 800, c.resv)
				c.g.cluster(NStone, x2, y2, 6, 350, c.resv)
			}},
		{Key: "mongolia", Name: "바위 초원", Cat: "표준", Biome: bSteppe, Forest: 0.86,
			Desc: "바위투성이 초원. 나무가 매우 귀하고 석재가 넉넉합니다.",
			Shape: func(c *mapCtx) {
				nz := newNoise(c.r, 16, 5)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						if nz.at(float64(x), float64(y)) > 0.66 && c.at(x, y) != TForest {
							c.set(x, y, TDirt)
						}
					}
				}
			},
			Res: func(c *mapCtx) { c.perPlayer(NStone, 1, 6, 350, 14, 22) }},
		{Key: "yucatan", Name: "밀림 해안", Cat: "표준", Biome: bTropical, Forest: 0.64,
			Desc: "밀림 덩어리가 많은 해안 지도. 한쪽은 바다이며 사냥감이 많습니다.",
			Shape: func(c *mapCtx) {
				nz := newNoise(c.r, 16, 6)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						if float64(x+y)/float64(2*c.n)+(nz.at(float64(x), float64(y))-0.5)*0.08 > 0.8 {
							c.set(x, y, TWater)
						}
					}
				}
			},
			Res: func(c *mapCtx) { c.perPlayerSingle(NDeer, 3, 140, 12, 24) }},
		{Key: "atacama", Name: "메마른 모래 평원", Cat: "표준", Biome: bDesert, Forest: 0.9,
			Desc: "비가 거의 오지 않는 사막. 나무는 귀하지만 금과 석재가 많습니다.",
			Res:  func(c *mapCtx) { c.perPlayer(NGold, 1, 5, 800, 14, 22); c.perPlayer(NStone, 1, 4, 350, 14, 22) }},
		{Key: "ghostlake", Name: "언 호수 벌판", Cat: "특수", Biome: bTemperate, Forest: 0.75,
			Desc: "꽁꽁 언 호수가 지도 가운데를 차지합니다. 얼음 위로 걸어서 건널 수 있습니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.17), TSnow, 0.15)
				for _, a := range c.betweenAngles() {
					c.forestLine(c.polar(a, c.sc(0.22)), c.polar(a, c.c*1.45), 2.5, 0)
				}
			}},
		{Key: "frigidlake", Name: "살얼음 호수", Cat: "물", Biome: bSnow, Forest: 0.72,
			Desc:  "눈 덮인 땅 한가운데 넓은 얕은 호수. 얼음처럼 걸어서 건널 수 있습니다.",
			Shape: func(c *mapCtx) { c.blob(c.c, c.c, c.sc(0.16), TShallow, 0.25) }},
		{Key: "fourlakes", Name: "사방 호수", Cat: "물", Biome: bTemperate, Forest: 0.73,
			Desc: "플레이어 사이에 호수 네 개가 있어 물과 땅을 함께 다뤄야 합니다.",
			Shape: func(c *mapCtx) {
				for k := 0; k < 4; k++ {
					p := c.polar(c.a0+math.Pi/4+float64(k)*math.Pi/2, c.sc(0.24))
					c.blob(p.X, p.Y, c.sc(0.075), TWater, 0.3)
				}
			}},
		{Key: "craterlake", Name: "칼데라 호수", Cat: "물", Biome: bTemperate, Forest: 0.75,
			Desc: "가운데 분화구 호수를 숲 둘레가 감싸고 있습니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.13), TWater, 0.2)
				c.ring(c.c, c.c, c.sc(0.16), c.sc(0.21), TForest, c.towardAll(), 3)
			}},
		{Key: "alpinelakes", Name: "눈 덮인 못골", Cat: "물", Biome: bSnow, Forest: 0.7,
			Desc: "눈 덮인 산골에 작은 호수가 여럿 흩어져 있습니다.",
			Shape: func(c *mapCtx) {
				for k := 0; k < 5+len(c.starts); k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.4))
					c.blob(p.X, p.Y, 4+c.r.Float64()*3, TWater, 0.3)
				}
			}},
		{Key: "mirata", Name: "막힌 숲 장벽", Cat: "숲·닫힌 지형", Biome: bTemperate, Forest: 0.8,
			Desc:   "두 편 사이를 두꺼운 숲이 완전히 막고 있습니다. 나무를 베거나 공성 무기로 길을 내야 합니다.",
			NoLink: true,
			Shape: func(c *mapCtx) {
				a := c.divideAngle()
				c.forestLine(c.polar(a, c.c*1.5), c.polar(a+math.Pi, c.c*1.5), 6, 0)
			}},
		{Key: "megarandom", Name: "뒤섞인 지형", Cat: "특수", Biome: -1,
			Desc:  "기후·물·숲이 매번 무작위로 섞인 지도입니다.",
			Shape: func(c *mapCtx) { c.megaRandom() }},
		{Key: "randommap", Name: "무작위 육지 지도", Cat: "특수", Desc: "물이 적은 지도 가운데 하나를 무작위로 고릅니다."},
		{Key: "randomwater", Name: "무작위 바다 지도", Cat: "특수", Desc: "물 지도 가운데 하나를 무작위로 고릅니다."},
		{Key: "randomreal", Name: "무작위 실제 지형", Cat: "특수", Desc: "실제 지형 지도 가운데 하나를 무작위로 고릅니다."},

		{Key: "islands", Name: "외딴 섬들", Cat: "물", Biome: bTemperate, Forest: 0.66, Naval: true, Island: true,
			Desc: "플레이어마다 섬 하나. 배를 만들어 바다를 건너야 합니다.",
			Shape: func(c *mapCtx) {
				c.fill(TWater)
				ir := c.sc(0.17)
				if np := len(c.starts); np > 4 {
					// keep every home island separate when the ring is crowded
					ir = math.Max(11.5, math.Min(ir, c.sc(0.36)*2*math.Pi/float64(np)*0.36))
				}
				for i := range c.starts {
					p := c.center(i)
					c.blob(p.X, p.Y, ir, TGrass, 0.3)
				}
				for k := 0; k < len(c.starts); k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.18))
					c.blob(p.X, p.Y, math.Min(c.sc(0.06), ir*0.5), TGrass2, 0.3)
				}
				c.reForest(0.7)
			}},
		{Key: "teamislands", Name: "동맹 섬", Cat: "물", Biome: bTemperate, Forest: 0.68, Naval: true, Island: true,
			Desc: "같은 편끼리 큰 섬 하나를 나눠 씁니다.",
			Shape: func(c *mapCtx) {
				c.fill(TWater)
				teams := map[int][]int{}
				for _, i := range c.order {
					t := teamOf(c.g.P[i])
					teams[t] = append(teams[t], i)
				}
				for _, mem := range teams {
					for k, i := range mem {
						p := c.center(i)
						c.blob(p.X, p.Y, c.sc(0.16), TGrass, 0.25)
						if k > 0 {
							q := c.center(mem[k-1])
							for f := 0.0; f <= 1; f += 0.02 {
								c.stamp(p.X+(q.X-p.X)*f, p.Y+(q.Y-p.Y)*f, c.sc(0.1), TGrass, nil)
							}
						}
					}
				}
				for k := 0; k < 3; k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.15))
					c.blob(p.X, p.Y, c.sc(0.05), TGrass2, 0.3)
				}
				c.reForest(0.7)
			}},
		{Key: "archipelago", Name: "잔섬 바다", Cat: "물", Biome: bTemperate, Forest: 0.68, Naval: true, Island: true,
			Desc: "작은 섬이 수없이 흩어진 바다. 섬을 건너다니며 자원을 모아야 합니다.",
			Shape: func(c *mapCtx) {
				c.fill(TWater)
				for i := range c.starts {
					p := c.center(i)
					c.blob(p.X, p.Y, math.Max(14, c.sc(0.12)), TGrass, 0.25)
				}
				for k := 0; k < 10+c.n/12; k++ {
					p := fpt{c.r.Float64() * float64(c.n), c.r.Float64() * float64(c.n)}
					c.blob(p.X, p.Y, 3+c.r.Float64()*c.sc(0.04), TGrass2, 0.35)
				}
				c.reForest(0.7)
			}},
		{Key: "migration", Name: "바다 건너 본토", Cat: "물", Biome: bTropical, Forest: 0.7, Naval: true, Island: true, Rad: 0.42,
			Desc: "가장자리의 작은 섬에서 시작해 자원이 많은 가운데 대륙으로 건너가야 합니다.",
			Shape: func(c *mapCtx) {
				c.fill(TWater)
				c.blob(c.c, c.c, c.sc(0.27), TGrass, 0.25)
				for i := range c.starts {
					p := c.center(i)
					c.blob(p.X, p.Y, math.Max(14, c.sc(0.1)), TGrass2, 0.2)
				}
				c.reForest(0.68)
			},
			Res: func(c *mapCtx) {
				for k := 0; k < 3+len(c.starts); k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.2))
					c.g.cluster(NGold, int(p.X), int(p.Y), 5, 800, c.resv)
				}
			}},
		{Key: "mediterranean", Name: "가운데 내해", Cat: "물", Biome: bTemperate, Forest: 0.7,
			Desc: "가운데 내해를 땅이 둘러싸고 있습니다. 땅과 바다 모두에서 싸웁니다.",
			Shape: func(c *mapCtx) {
				lake := newNoise(c.r, 16, 12)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						dc := math.Hypot(float64(x)-c.c, float64(y)-c.c) / c.c
						if lake.at(float64(x), float64(y))*0.25+dc < 0.44 {
							c.set(x, y, TWater)
						}
					}
				}
			}},
		{Key: "baltic", Name: "깊은 만 내해", Cat: "물", Biome: bTemperate, Forest: 0.68,
			Desc: "넓은 내해와 깊은 만이 땅을 파고듭니다. 바다를 쥔 쪽이 유리합니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.26), TWater, 0.35)
				for _, a := range c.betweenAngles() {
					c.river([]fpt{c.polar(a, c.sc(0.2)), c.polar(a, c.sc(0.38))}, 3.5, 0, TWater)
				}
			}},
		{Key: "coastal", Name: "바다 두른 땅", Cat: "물", Biome: bTemperate, Forest: 0.72,
			Desc:  "지도 둘레가 바다입니다. 땅 싸움과 바닷가 고기잡이를 함께 합니다.",
			Shape: func(c *mapCtx) { c.edgeSea(c.sc(0.09)) }},
		{Key: "continental", Name: "외딴 대륙", Cat: "물", Biome: bTemperate, Forest: 0.72, Rad: 0.32,
			Desc:  "큰 대륙 하나를 바다가 둘러쌉니다. 바다를 차지하면 해안을 위협할 수 있습니다.",
			Shape: func(c *mapCtx) { c.outerSea(0.82) }},
		{Key: "lakes", Name: "흩어진 호수", Cat: "물", Biome: bTemperate, Forest: 0.7,
			Desc: "크고 작은 호수가 흩어져 있습니다.",
			Shape: func(c *mapCtx) {
				lake := newNoise(c.r, 16, 12)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						if lake.at(float64(x), float64(y)) > 0.72 {
							c.set(x, y, TWater)
						}
					}
				}
			}},
		{Key: "scandinavia", Name: "눈 덮인 협만", Cat: "물", Biome: bSnow, Forest: 0.66,
			Desc: "눈 덮인 침엽수림 사이로 가운데 바다와 피오르가 파고듭니다.",
			Shape: func(c *mapCtx) {
				c.blob(c.c, c.c, c.sc(0.2), TWater, 0.3)
				for _, a := range c.betweenAngles() {
					c.river([]fpt{c.polar(a, c.sc(0.15)), c.polar(a+0.2, c.sc(0.3)), c.polar(a, c.sc(0.42))}, 2.6, 0, TWater)
				}
			}},
		{Key: "saltmarsh", Name: "갈대 늪지", Cat: "물", Biome: bTemperate, Forest: 0.74,
			Desc: "얕은 물웅덩이와 갈대밭이 가득한 늪지. 얕은 물은 걸어서 건널 수 있습니다.",
			Shape: func(c *mapCtx) {
				nz := newNoise(c.r, 16, 9)
				nz2 := newNoise(c.r, 16, 3.3)
				for y := 0; y < c.n; y++ {
					for x := 0; x < c.n; x++ {
						v := nz.at(float64(x), float64(y))*0.65 + nz2.at(float64(x), float64(y))*0.35
						if v > 0.72 {
							c.set(x, y, TWater)
						} else if v > 0.6 {
							c.set(x, y, TShallow)
						}
					}
				}
			}},
		{Key: "bogislands", Name: "얕은 늪 섬", Cat: "물", Biome: bTemperate, Forest: 0.68, Island: true,
			Desc: "섬들 사이가 모두 얕은 물이라 걸어서 건널 수 있습니다. 깊은 물웅덩이엔 물고기가 많습니다.",
			Shape: func(c *mapCtx) {
				c.fill(TShallow)
				for i := range c.starts {
					p := c.center(i)
					c.blob(p.X, p.Y, c.sc(0.15), TGrass, 0.3)
				}
				for k := 0; k < 4+len(c.starts); k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.42))
					c.blob(p.X, p.Y, c.sc(0.05), TGrass2, 0.3)
				}
				for k := 0; k < 4+len(c.starts); k++ {
					p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.42))
					c.blob(p.X, p.Y, 3, TWater, 0.2)
				}
				c.reForest(0.7)
			}},
		{Key: "pacificislands", Name: "모래톱 섬 사슬", Cat: "물", Biome: bTropical, Forest: 0.68, Island: true,
			Desc: "야자수 섬들이 얕은 모래톱(여울)으로 이어져 있습니다.",
			Shape: func(c *mapCtx) {
				c.fill(TWater)
				np := len(c.order)
				for k, i := range c.order {
					p := c.center(i)
					c.blob(p.X, p.Y, c.sc(0.15), TGrass, 0.25)
					q := c.center(c.order[(k+1)%np])
					if np > 1 {
						c.river([]fpt{p, q}, 2.2, 0, TShallow)
					}
				}
				c.blob(c.c, c.c, c.sc(0.07), TGrass2, 0.3)
				c.reForest(0.7)
			}},
		{Key: "sandbank", Name: "가운데 모래톱", Cat: "물", Biome: bTemperate, Forest: 0.72,
			Desc: "두 땅 사이를 바다가 가르고, 가운데 넓은 모래톱으로만 걸어서 건널 수 있습니다.",
			Shape: func(c *mapCtx) {
				a := c.divideAngle()
				c.river([]fpt{c.polar(a, c.c*1.5), c.polar(a+math.Pi, c.c*1.5)}, c.sc(0.06), 0, TWater)
				c.stamp(c.c, c.c, c.sc(0.12), TShallow, func(t Terrain) bool { return t == TWater })
			}},
	}
}

func (c *mapCtx) towardAll() []float64 {
	var out []float64
	for i := range c.starts {
		out = append(out, c.angOf(i))
	}
	return out
}

func (c *mapCtx) forestLine(a, b fpt, w float64, gaps int) {
	L := math.Hypot(b.X-a.X, b.Y-a.Y)
	steps := int(L*2) + 1
	var gp []float64
	for k := 0; k < gaps; k++ {
		gp = append(gp, (float64(k)+0.5+(c.r.Float64()-0.5)*0.5)/float64(gaps))
	}
	nz := newNoise(c.r, 16, 5)
	for s := 0; s <= steps; s++ {
		f := float64(s) / float64(steps)
		skip := false
		for _, g := range gp {
			if math.Abs(f-g)*L < 3 {
				skip = true
			}
		}
		if skip {
			continue
		}
		x, y := a.X+(b.X-a.X)*f, a.Y+(b.Y-a.Y)*f
		c.stamp(x, y, w*(0.8+nz.at(x, y)*0.5), TForest, isLandT)
	}
}

func (c *mapCtx) reForest(thr float64) {
	fn := newNoise(c.r, 32, 6)
	for y := 0; y < c.n; y++ {
		for x := 0; x < c.n; x++ {
			t := c.at(x, y)
			if (t == TGrass || t == TGrass2) && fn.at(float64(x), float64(y)) > thr {
				c.set(x, y, TForest)
			}
		}
	}
	if b := c.biome; b == bSnow || b == bDesert {
		for y := 0; y < c.n; y++ {
			for x := 0; x < c.n; x++ {
				if t := c.at(x, y); t == TGrass || t == TGrass2 {
					if b == bSnow {
						c.set(x, y, TSnow)
					} else {
						c.set(x, y, TSand)
					}
				}
			}
		}
	}
}

func (c *mapCtx) megaRandom() {
	k := c.r.Intn(6)
	switch k {
	case 0:
		c.outerSea(0.8 + c.r.Float64()*0.1)
	case 1:
		c.blob(c.c, c.c, c.sc(0.1+c.r.Float64()*0.12), TWater, 0.35)
	case 2:
		a := c.divideAngle()
		c.river([]fpt{c.polar(a, c.c*1.5), c.polar(a+math.Pi, c.c*1.5)}, 2.6, 18, TWater)
	case 3:
		for _, a := range c.betweenAngles() {
			c.forestLine(c.polar(a, c.sc(0.08)), c.polar(a, c.c*1.4), 3, 2)
		}
	case 4:
		for j := 0; j < 3+c.r.Intn(5); j++ {
			p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.42))
			c.blob(p.X, p.Y, 4+c.r.Float64()*6, TWater, 0.3)
		}
	}
	if c.r.Intn(2) == 0 {
		a := c.r.Float64() * math.Pi
		c.river([]fpt{c.polar(a, c.c*1.5), c.polar(a+math.Pi, c.c*1.5)}, 2.2, 15, TWater)
	}
}

func (c *mapCtx) perPlayer(k NatKind, piles, size int, amount, r0, r1 float64) {
	for _, s := range c.starts {
		for j := 0; j < piles; j++ {
			if x, y, ok := c.g.spotNear(s, r0, r1, c.starts, c.resv, 1); ok {
				c.g.cluster(k, x, y, size, amount, c.resv)
			}
		}
	}
}

func (c *mapCtx) perPlayerSingle(k NatKind, cnt int, amount, r0, r1 float64) {
	for _, s := range c.starts {
		for j := 0; j < cnt; j++ {
			if x, y, ok := c.g.spotNear(s, r0, r1, c.starts, c.resv, 0); ok {
				c.g.AddNature(k, x, y, amount)
			}
		}
	}
}

func (c *mapCtx) pondFish(cnt int) {
	for _, s := range c.starts {
		placed := 0
		for try := 0; try < 400 && placed < cnt; try++ {
			x, y := s.X+2+c.r.Intn(51)-25, s.Y+2+c.r.Intn(51)-25
			if c.in(x, y) && c.at(x, y) == TWater && c.m.Occ[c.m.I(x, y)] == 0 {
				if c.g.AddNature(NFish, x, y, 225) != nil {
					placed++
				}
			}
		}
	}
}

func (g *Game) newMapCtx() *mapCtx {
	m := g.Map
	c := &mapCtx{g: g, m: m, n: m.W, c: float64(m.W) / 2, r: g.rng, def: mapDefOf(m.Kind)}
	np := len(g.P)
	c.order = make([]int, np)
	for i := range c.order {
		c.order[i] = i
	}
	for i := 0; i < np; i++ {
		for j := i + 1; j < np; j++ {
			if teamOf(g.P[c.order[j]]) < teamOf(g.P[c.order[i]]) {
				c.order[i], c.order[j] = c.order[j], c.order[i]
			}
		}
	}
	return c
}

func (c *mapCtx) teamGroups() [][]int {
	var gs [][]int
	for k, i := range c.order {
		if k == 0 || teamOf(c.g.P[i]) != teamOf(c.g.P[c.order[k-1]]) {
			gs = append(gs, nil)
		}
		gs[len(gs)-1] = append(gs[len(gs)-1], i)
	}
	c.r.Shuffle(len(gs), func(a, b int) { gs[a], gs[b] = gs[b], gs[a] })
	for _, g := range gs {
		c.r.Shuffle(len(g), func(a, b int) { g[a], g[b] = g[b], g[a] })
	}
	return gs
}

func (c *mapCtx) freeStarts(valid func(fpt) bool) bool {
	n := float64(c.n)
	np := len(c.order)
	groups := c.teamGroups()
	minAll := math.Max(16, n*0.5/math.Sqrt(float64(np)))
	minTeam := math.Max(14, n*0.13)
	anchorD := n * 0.42
	if len(groups) > 2 {
		anchorD = n * 0.7 / math.Sqrt(float64(len(groups)))
	}
	rnd := func() fpt { return fpt{6 + c.r.Float64()*(n-16), 6 + c.r.Float64()*(n-16)} }
	dist := func(a, b fpt) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }
	for attempt := 0; attempt < 80; attempt++ {
		if attempt > 0 && attempt%5 == 0 {
			minAll = math.Max(14, minAll*0.93)
			anchorD *= 0.9
		}
		var placed, anchors []fpt
		var placedG []int
		pos := map[int]fpt{}
		ok := true
		gi := 0
		far := func(p fpt) bool {
			for k, q := range placed {
				if d := dist(p, q); d < minTeam || placedG[k] != gi && d < minAll {
					return false
				}
			}
			return true
		}
		for g, grp := range groups {
			gi = g
			var mine []fpt
			for mi, pid := range grp {
				found := false
				for t := 0; t < 500 && !found; t++ {
					var q fpt
					if mi == 0 {
						q = rnd()
						bad := false
						for _, a := range anchors {
							bad = bad || dist(q, a) < anchorD
						}
						if bad {
							continue
						}
					} else {

						b := mine[c.r.Intn(len(mine))]
						ang := c.r.Float64() * 2 * math.Pi
						rr := minTeam * (1.05 + 0.4*c.r.Float64())
						q = fpt{b.X + math.Cos(ang)*rr, b.Y + math.Sin(ang)*rr}
					}
					if valid(q) && far(q) {
						found = true
						placed = append(placed, q)
						placedG = append(placedG, gi)
						mine = append(mine, q)
						pos[pid] = q
						if mi == 0 {
							anchors = append(anchors, q)
						}
					}
				}
				if !found {
					ok = false
					break
				}
			}
			if !ok {
				break
			}
		}
		if !ok {
			continue
		}
		for pid, p := range pos {
			c.starts[pid] = Pt{clampi(int(p.X)-2, 4, c.n-9), clampi(int(p.Y)-2, 4, c.n-9)}
		}
		c.orderByAngle()
		return true
	}
	return false
}

func (c *mapCtx) ringRandomStarts(rad float64) {
	np := len(c.order)
	groups := c.teamGroups()
	base := 2 * math.Pi / float64(np)
	var steps []float64
	var seq []int
	for _, g := range groups {
		for k, pid := range g {
			seq = append(seq, pid)
			if k < len(g)-1 {
				steps = append(steps, base*(0.65+0.25*c.r.Float64()))
			} else {
				steps = append(steps, base*(1.0+0.6*c.r.Float64()))
			}
		}
	}
	sum := 0.0
	for _, s := range steps {
		sum += s
	}
	a := c.r.Float64() * 2 * math.Pi
	for k, pid := range seq {
		r := rad * (0.8 + 0.28*c.r.Float64())
		c.starts[pid] = Pt{int(c.c + math.Cos(a)*r), int(c.c + math.Sin(a)*r)}
		a += steps[k] / sum * 2 * math.Pi
	}
	c.order = seq
}

func (c *mapCtx) orderByAngle() {
	sort.SliceStable(c.order, func(a, b int) bool {
		pa, pb := c.starts[c.order[a]], c.starts[c.order[b]]
		return math.Atan2(float64(pa.Y)-c.c, float64(pa.X)-c.c) < math.Atan2(float64(pb.Y)-c.c, float64(pb.X)-c.c)
	})
}

func (g *Game) genTerrain() []Pt {
	c := g.newMapCtx()
	g.mctx = c
	def := c.def
	m := g.Map
	n := c.n
	np := len(g.P)
	r := c.r

	c.starts = make([]Pt, np)
	c.a0 = r.Float64() * 2 * math.Pi
	rad := float64(n) * 0.36
	if np <= 2 {
		rad = float64(n) * 0.33
	}
	if def.Rad > 0 {
		rad = float64(n) * def.Rad
	}
	for k, i := range c.order {
		a := c.a0 + float64(k)/float64(np)*2*math.Pi
		c.starts[i] = Pt{int(c.c + math.Cos(a)*rad), int(c.c + math.Sin(a)*rad)}
	}
	if def.Mask != nil {
		c.maskStarts()
	} else if g.S.RandStart && len(g.S.Starts) != np {

		margin := float64(n) * 0.1
		open := func(p fpt) bool {
			return p.X > margin && p.Y > margin && p.X < float64(n)-margin-4 && p.Y < float64(n)-margin-4
		}
		if def.Shape != nil || !c.freeStarts(open) {
			c.ringRandomStarts(rad)
		}
	}
	if len(g.S.Starts) == np {
		for i, f := range g.S.Starts {
			c.starts[i] = Pt{clampi(int(f.X*float64(n))-2, 4, n-9), clampi(int(f.Y*float64(n))-2, 4, n-9)}
		}
	}
	biome := def.Biome
	thr := def.Forest
	if biome < 0 {
		biome = r.Intn(6)
		thr = 0.6 + r.Float64()*0.24
	}
	c.biome = biome
	m.Biome = biome
	if namedSkirmish(m.Kind) {
		c.buildNamedSkirmish()
		return c.starts
	}
	c.baseFill(biome)
	if thr == 0 {
		thr = 0.72
	}
	forest := newNoise(r, 32, 7)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := m.I(x, y)
			if t := m.T[i]; t != TWater && t != TShallow && (t != TSand || biome == bDesert) && forest.at(float64(x), float64(y)) > thr {
				m.T[i] = TForest
			}
		}
	}
	if def.Mask != nil {
		c.applyMask()
	}
	if def.Shape != nil {
		def.Shape(c)
	}
	c.applyFords()
	if !voidMap() {
		g.shoreline()
	}

	if len(g.S.Starts) == np {
		for i, st := range c.starts {
			c.starts[i] = c.nearestLand(st)
		}
		c.spreadStarts()
	}
	if g.Map.Kind == "p_pebivo" && g.S.Campaign == nil {
		c.orvaneTemples()
	}

	for _, s := range c.starts {
		for dy := -11; dy <= 14; dy++ {
			for dx := -11; dx <= 14; dx++ {
				x, y := s.X+dx, s.Y+dy
				if !m.In(x, y) {
					continue
				}
				d := math.Hypot(float64(dx)-1.5, float64(dy)-1.5)
				i := m.I(x, y)
				if d < 10 {
					t := m.T[i]
					if t == TWater || t == TShallow || t == TForest || (def.Island && d < 8 && t == TSand) {
						if biome == bSnow {
							m.T[i] = TSnow
						} else if biome == bDesert {
							m.T[i] = TSand
						} else {
							m.T[i] = TGrass
						}
					}
				}
			}
		}
	}
	if !def.Naval && !def.NoLink {
		c.linkStarts()
	}
	return c.starts
}

func (c *mapCtx) spreadStarts() {
	n := float64(c.n)
	np := len(c.starts)
	landOK := func(p fpt) bool {
		x, y := int(p.X)+2, int(p.Y)+2
		if x < 7 || y < 7 || x > c.n-8 || y > c.n-8 {
			return false
		}
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if !isLandT(c.at(x+dx, y+dy)) {
					return false
				}
			}
		}
		return true
	}
	pos := make([]fpt, np)
	for i, s := range c.starts {
		pos[i] = fpt{float64(s.X), float64(s.Y)}
	}

	try := func(k int, dx, dy float64) bool {
		for _, a := range []float64{0, 0.785, -0.785, 1.57, -1.57} {
			ca, sa := math.Cos(a), math.Sin(a)
			q := fpt{pos[k].X + dx*ca - dy*sa, pos[k].Y + dx*sa + dy*ca}
			if landOK(q) {
				pos[k] = q
				return true
			}
		}
		return false
	}

	baseR := func(i int) float64 {
		m := c.g.S.Campaign
		if m == nil || m.scn == nil {
			return -1
		}
		if i == 0 {
			if m.scn.Start == "army" {
				return 6
			}
			return 13
		}
		if i-1 >= len(m.facs) {
			return -1
		}
		switch m.facs[i-1].Base {
		case "none":
			return 4
		case "outpost":
			return 6
		case "village":
			return 8
		case "camp", "docks":
			return 10
		case "fortress", "monastery":
			return 11
		case "city", "wonder":
			return 16
		}
		return 13
	}
	dminOf := func(i, j int) float64 {
		if ri, rj := baseR(i), baseR(j); ri >= 0 && rj >= 0 {
			return ri + rj + 4
		}
		ti, tj := c.g.S.Players[i].Team, c.g.S.Players[j].Team
		if (i == 0 || j == 0) && ti != tj {
			return math.Max(36, n*0.28)
		}
		return math.Max(22, n*0.18)
	}
	for iter := 0; iter < 120; iter++ {
		moved := false
		for i := 0; i < np; i++ {
			for j := i + 1; j < np; j++ {
				dmin := dminOf(i, j)
				dx, dy := pos[j].X-pos[i].X, pos[j].Y-pos[i].Y
				d := math.Hypot(dx, dy)
				if d >= dmin {
					continue
				}
				if d < 0.01 {
					a := float64(i*7+j*13) * 0.7
					dx, dy, d = math.Cos(a), math.Sin(a), 1
				}
				step := math.Min(4, (dmin-d)/2+0.5)
				ux, uy := dx/d*step, dy/d*step
				ok := false
				if i == 0 && iter < 80 {
					ok = try(j, ux*2, uy*2)
				} else {
					ok = try(j, ux, uy)
					ok = try(i, -ux, -uy) || ok
				}
				moved = moved || ok
			}
		}
		if !moved {
			break
		}
	}

	fits := func(k int, p fpt) bool {
		if !landOK(p) {
			return false
		}
		for o := range pos {
			if o != k && math.Hypot(pos[o].X-p.X, pos[o].Y-p.Y) < dminOf(min(o, k), max(o, k))*0.9 {
				return false
			}
		}
		return true
	}
	for k := 1; k < np; k++ {
		if fits(k, pos[k]) {
			continue
		}
		best, bd := pos[k], math.Inf(1)
		for y := 6.0; y < n-10; y += 3 {
			for x := 6.0; x < n-10; x += 3 {
				p := fpt{x, y}
				if d := math.Hypot(p.X-pos[k].X, p.Y-pos[k].Y); d < bd && fits(k, p) {
					best, bd = p, d
				}
			}
		}
		pos[k] = best
	}
	for i := range pos {
		c.starts[i] = Pt{int(pos[i].X), int(pos[i].Y)}
	}
}

func (c *mapCtx) nearestLand(st Pt) Pt {
	ok := func(x, y int) bool {
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if !isLandT(c.at(x+dx, y+dy)) {
					return false
				}
			}
		}
		return true
	}
	cx, cy := st.X+2, st.Y+2
	if ok(cx, cy) {
		return st
	}
	for r := 1; r < 50; r++ {
		for k := 0; k < 8*r; k++ {
			a := float64(k) / float64(8*r) * 2 * math.Pi
			x, y := cx+int(math.Round(math.Cos(a)*float64(r))), cy+int(math.Round(math.Sin(a)*float64(r)))
			if x > 6 && y > 6 && x < c.n-7 && y < c.n-7 && ok(x, y) {
				return Pt{x - 2, y - 2}
			}
		}
	}
	return st
}

func (c *mapCtx) baseFill(biome int) {
	m := c.m
	base := newNoise(c.r, 16, 9)
	base2 := newNoise(c.r, 16, 4)
	for y := 0; y < c.n; y++ {
		for x := 0; x < c.n; x++ {
			v := base.at(float64(x), float64(y))*0.7 + base2.at(float64(x), float64(y))*0.3
			t := TGrass
			switch biome {
			case bArid:
				if v > 0.62 {
					t = TDirt
				} else if v > 0.5 {
					t = TGrass2
				}
			case bSteppe:
				t = TGrass2
				if v > 0.55 {
					t = TDirt
				}
			case bDesert:
				t = TSand
				if v > 0.62 {
					t = TDirt
				} else if v < 0.24 {
					t = TGrass2
				}
			case bSnow:
				t = TSnow
				if v > 0.68 {
					t = TGrass2
				} else if v < 0.2 {
					t = TDirt
				}
			case bTropical:
				if v > 0.6 {
					t = TGrass2
				} else if v < 0.18 {
					t = TDirt
				}
			default:
				if v > 0.58 {
					t = TGrass2
				} else if v < 0.22 {
					t = TDirt
				}
			}
			m.T[m.I(x, y)] = t
		}
	}
}

func (c *mapCtx) linkStarts() {
	m := c.m
	n := c.n
	cost := func(t Terrain) int {
		if t == TWater || t == TForest {
			return 1
		}
		return 0
	}
	search := func() (dist, from []int32) {
		s0 := c.starts[0]
		src := int32(m.I(s0.X+2, s0.Y+2))
		dist = make([]int32, n*n)
		from = make([]int32, n*n)
		for i := range dist {
			dist[i] = 1 << 30
		}
		dist[src] = 0
		from[src] = -1
		dq := make([]int32, 0, n*n)
		front := []int32{src}

		for len(front) > 0 || len(dq) > 0 {
			var cur int32
			if len(front) > 0 {
				cur = front[len(front)-1]
				front = front[:len(front)-1]
			} else {
				cur = dq[0]
				dq = dq[1:]
			}
			cx, cy := int(cur)%n, int(cur)/n
			for _, d := range dirs8[:4] {
				x, y := cx+d[0], cy+d[1]
				if !m.In(x, y) {
					continue
				}
				j := int32(m.I(x, y))
				w := int32(cost(m.T[j]))
				if dist[cur]+w < dist[j] {
					dist[j] = dist[cur] + w
					from[j] = cur
					if w == 0 {
						front = append(front, j)
					} else {
						dq = append(dq, j)
					}
				}
			}
		}
		return dist, from
	}
	for pass := 0; pass < len(c.starts); pass++ {
		dist, from := search()
		fixed := false
		for _, s := range c.starts[1:] {
			t := int32(m.I(s.X+2, s.Y+2))
			if dist[t] == 0 {
				continue
			}
			for i := t; i >= 0; i = from[i] {
				x, y := int(i)%n, int(i)/n
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						switch c.at(x+dx, y+dy) {
						case TWater:
							c.set(x+dx, y+dy, TShallow)
						case TForest:
							c.set(x+dx, y+dy, TGrass2)
						}
					}
				}
			}
			fixed = true
			break
		}
		if !fixed {
			break
		}
	}
	c.linked = true
}

// unblockStarts runs after the resources are placed, on maps whose starts linkStarts joined.
// linkStarts counts any non-forest land as open, so a narrow natural gap it relied on can be
// plugged afterwards by a grove or a mine cluster, walling a start in (amazon, seed 90001).
// The cheapest way through, counting each blocking tree or resource tile, is opened by removing
// only those tiles; starts that are already joined are left exactly as generated.
func (g *Game) unblockStarts(starts []Pt) {
	if g.mctx == nil || !g.mctx.linked || len(starts) < 2 {
		return
	}
	m := g.Map
	n := m.W * m.H
	nat := func(i int) *Ent {
		if o := m.Occ[i]; o != 0 {
			if e := g.byID[int(o)]; e != nil && e.T == ENature {
				return e
			}
		}
		return nil
	}
	cost := func(i int) int32 {
		switch {
		case m.T[i] == TWater:
			return 1 << 20 // deep water: never (linkStarts already gave every start a land or ford route)
		case m.Occ[i] == 0:
			return 0
		case nat(i) != nil:
			return 1
		}
		return 0 // the start's own buildings
	}
	for pass := 0; pass < len(starts); pass++ {
		src := m.I(starts[0].X+2, starts[0].Y+2)
		dist := make([]int32, n)
		from := make([]int32, n)
		for i := range dist {
			dist[i] = 1 << 30
		}
		dist[src], from[src] = 0, -1
		front, dq := []int32{int32(src)}, []int32{}
		for len(front) > 0 || len(dq) > 0 {
			var cur int32
			if len(front) > 0 {
				cur, front = front[len(front)-1], front[:len(front)-1]
			} else {
				cur, dq = dq[0], dq[1:]
			}
			cx, cy := int(cur)%m.W, int(cur)/m.W
			for _, d := range dirs8[:4] {
				x, y := cx+d[0], cy+d[1]
				if !m.In(x, y) {
					continue
				}
				j := m.I(x, y)
				w := cost(j)
				if w >= 1<<20 || dist[cur]+w >= dist[j] {
					continue
				}
				dist[j], from[j] = dist[cur]+w, cur
				if w == 0 {
					front = append(front, int32(j))
				} else {
					dq = append(dq, int32(j))
				}
			}
		}
		fixed := false
		for _, s := range starts[1:] {
			t := m.I(s.X+2, s.Y+2)
			if dist[t] == 0 || dist[t] >= 1<<20 {
				continue
			}
			drop := map[int]bool{}
			for i := int32(t); i >= 0; i = from[i] {
				if e := nat(int(i)); e != nil {
					drop[e.ID] = true
					m.Occ[i] = 0
				}
			}
			out := g.Kuli[:0]
			for _, e := range g.Kuli {
				if drop[e.ID] {
					delete(g.byID, e.ID)
					continue
				}
				out = append(out, e)
			}
			g.Kuli = out
			fixed = true
			break
		}
		if !fixed {
			return
		}
	}
}

func (g *Game) treeKindAt(x, y int) int {
	m := g.Map
	for d := 1; d <= 3; d++ {
		for _, o := range dirs8 {
			t := m.At(x+o[0]*d, y+o[1]*d)
			if t == TSnow {
				return 1
			}
			if t == TSand && d == 1 && (x*5+y*3)%2 == 0 && (m.Biome == bArid || m.Biome == bDesert || m.Biome == bTropical) {
				return 2
			}
		}
	}
	switch m.Biome {
	case bSnow:
		return 1
	case bSteppe:
		if (x*7+y*13)%5 == 0 {
			return 0
		}
		return 1
	case bDesert:
		return 2
	case bTropical:
		if (x*3+y*5)%3 != 0 {
			return 2
		}
		return 0
	case bArid:
		if (x*5+y*3)%4 == 0 {
			return 2
		}
	}
	if m.Kind == "blackforest" {
		return 1
	}
	if (x*11+y*7)%6 == 0 {
		return 1
	}
	return 0
}
