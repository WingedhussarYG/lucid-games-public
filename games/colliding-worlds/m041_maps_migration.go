package main

import (
	"math"
	"sort"
)

var _ = func() int {
	sfPlanets = append(sfPlanets, &Planet{Key: "e_migration", Name: "바다 건너 본토", Cat: "행성 환경", Base: "migration", Biome: bTropical, Forest: 0.74,
		Desc:  "작은 섬에서 시작해 자원이 넉넉한 가운데 대륙으로 수송선을 타고 건너가야 하는 바다 행성. 섬 둘레에는 물고기가 많습니다.",
		Pal:   pal(0x72b04a, 0x529034, 0x84bc56, 0x64a03e, 0xb09a68, 0x907a4a, 0xecdcaa, 0xccbc8a, 0x3e7a2a, 0x2a6020, 0x58c4c0, 0x38a4b0, 0x2a7ab0, 0x0a4278, 0xf0f0f0, 0xd8d8e0),
		Water: [2]RGB{hexc(0x58c8c4), hexc(0x0a4278)}, Plant: plPalm, PlantA: hexc(0x4a9a3a), PlantB: hexc(0x8a6a44), Crystal: hexc(0x80e8ff), Ore: hexc(0x8a8a80), Fruit: hexc(0xf0b040),
		Herd: anGedasu, Game: anSadasi, Beast: anLizard, HerdName: "가축", GameName: "해안 짐승", BeastName: "대륙 포식자", PlantName: "야자수"})
	return 0
}()

func init() {

	for i := range mapDefs {
		if k := mapDefs[i].Key; k == "migration" || k == "e_migration" {
			mapDefs[i].Shape, mapDefs[i].Res = migrationShape, migrationRes
			mapDefs[i].Rad, mapDefs[i].Naval, mapDefs[i].Island = 0.42, true, true
		}
	}
	if _, ok := planetFXs["e_migration"]; !ok {
		planetFXs["e_migration"] = planetFX{wxNone, dtNone, 0.6, RGB{}}
	}
}

func migrationGeom(c *mapCtx) (ri, gap, rc float64) { return math.Max(14, c.sc(0.1)), 0, c.sc(0.27) }
func migrationShape(c *mapCtx) {
	c.fill(TWater)
	ri, _, rc := migrationGeom(c)
	if c.n <= 120 && len(c.starts) >= 6 {
		ri = 10.8
	}
	c.blob(c.c, c.c, rc, TGrass, 0.25)

	mainland := append([]Terrain(nil), c.m.T...)
	target := 0
	for _, v := range mainland {
		if v != TWater {
			target++
		}
	}
	owner := make([]int, len(c.m.T))
	for j := range owner {
		owner[j] = -1
	}
	for i := range c.starts {
		c.fill(TWater)
		p := c.center(i)
		c.blob(p.X, p.Y, ri, TGrass2, 0.2)
		c.stamp(p.X, p.Y, 10.8, TGrass2, nil)
		for j, v := range c.m.T {
			if v == TWater {
				continue
			}
			if owner[j] >= 0 {
				q := c.center(owner[j])
				x, y := float64(j%c.n)+.5, float64(j/c.n)+.5
				if math.Hypot(x-q.X, y-q.Y) <= math.Hypot(x-p.X, y-p.Y) {
					continue
				}
			}
			owner[j] = i
		}
	}
	c.fill(TWater)
	blocked := make([]bool, len(owner))
	channel := 4
	if c.n <= 96 && len(c.starts) >= 8 {
		channel = 3
	}
	for j, o := range owner {
		if o < 0 {
			continue
		}
		x, y := j%c.n, j/c.n
		keep := true
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				if c.in(x+dx, y+dy) {
					other := owner[c.m.I(x+dx, y+dy)]
					if other >= 0 && other != o {
						keep = false
					}
				}
			}
		}
		p := c.center(o)
		if math.Hypot(float64(x)+.5-p.X, float64(y)+.5-p.Y) <= 10.8 {
			keep = true
		}
		if !keep {
			continue
		}
		c.m.T[j] = TGrass2
		for dy := -channel; dy <= channel; dy++ {
			for dx := -channel; dx <= channel; dx++ {
				if c.in(x+dx, y+dy) {
					blocked[c.m.I(x+dx, y+dy)] = true
				}
			}
		}
	}
	count := 0
	for j, v := range mainland {
		if blocked[j] {
			continue
		}
		if v != TWater {
			c.m.T[j] = TGrass
		}
	}

	labels := landLabels(c.m)
	mid := labels[c.m.I(int(c.c), int(c.c))]
	var candidates []int
	for j, v := range c.m.T {
		if blocked[j] {
			continue
		}
		if v == TGrass && labels[j] == mid {
			count++
		} else {
			c.m.T[j] = TWater
			candidates = append(candidates, j)
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		return math.Hypot(float64(a%c.n)+.5-c.c, float64(a/c.n)+.5-c.c) < math.Hypot(float64(b%c.n)+.5-c.c, float64(b/c.n)+.5-c.c)
	})

	for changed := true; count < target && changed; {
		changed = false
		for _, j := range candidates {
			if c.m.T[j] != TWater || count >= target {
				continue
			}
			x, y := j%c.n, j/c.n
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				if c.in(x+d[0], y+d[1]) && c.at(x+d[0], y+d[1]) == TGrass {
					c.m.T[j], count, changed = TGrass, count+1, true
					break
				}
			}
		}
	}
	c.reForest(0.68)
}

func migrationRes(c *mapCtx) {
	g, m := c.g, c.m
	ri, _, rc := migrationGeom(c)
	np := len(c.starts)

	spot := func(r0, r1 float64, clear int) (int, int, bool) {
		for try := 0; try < 300; try++ {
			p := c.polar(c.r.Float64()*2*math.Pi, r0+c.r.Float64()*(r1-r0))
			x, y := int(p.X), int(p.Y)
			ok := true
			for dy := -clear; dy <= clear && ok; dy++ {
				for dx := -clear; dx <= clear && ok; dx++ {
					ok = g.freeLand(x+dx, y+dy, c.resv)
				}
			}
			if ok {
				return x, y, true
			}
		}
		return 0, 0, false
	}
	for k := 0; k < np+2; k++ {
		if x, y, ok := spot(rc*0.15, rc*0.85, 1); ok {
			g.cluster(NGold, x, y, 6+c.r.Intn(2), 800, c.resv)
		}
	}
	for k := 0; k < np/2+2; k++ {
		if x, y, ok := spot(rc*0.15, rc*0.85, 1); ok {
			g.cluster(NStone, x, y, 5, 350, c.resv)
		}
	}
	for k := 0; k < np; k++ {
		if x, y, ok := spot(rc*0.2, rc*0.8, 1); ok {
			g.cluster(NBerry, x, y, 6, 125, c.resv)
		}
	}
	for k := 0; k < np*3; k++ {
		if x, y, ok := spot(rc*0.1, rc*0.85, 0); ok {
			g.AddNature(NDeer, x, y, 140)
		}
	}
	for k := 0; k < np+1; k++ {
		if x, y, ok := spot(rc*0.1, rc*0.8, 0); ok {
			g.AddNature(NBoar, x, y, 340)
		}
	}
	for k := 0; k < np*2; k++ {
		if x, y, ok := spot(rc*0.2, rc*0.8, 0); ok {
			g.AddNature(NSheep, x, y, 100)
			if x2, y2, ok := m.FreeNear(x+1, y, false); ok {
				g.AddNature(NSheep, x2, y2, 100)
			}
		}
	}

	for i := range c.starts {
		p := c.center(i)
		for k, try := 0, 0; k < 5 && try < 200; try++ {
			a := c.r.Float64() * 2 * math.Pi
			d := ri*1.12 + 1.5 + c.r.Float64()*3.5
			x, y := int(p.X+math.Cos(a)*d), int(p.Y+math.Sin(a)*d)
			if m.In(x, y) && m.T[m.I(x, y)] == TWater && g.AddNature(NFish, x, y, 225) != nil {
				k++
			}
		}
	}
}
