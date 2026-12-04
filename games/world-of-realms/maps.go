package main

import (
	"math"
	"math/rand"
	"sort"
)

// 지도 정의: 지형 유형별 자체 생성기와 실제 지형(밑그림) 지도.
// 모든 지형은 이 코드의 생성기가 만든다.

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
	Forest               float64 // 숲 잡음 문턱(0이면 0.72). 높을수록 숲이 적다
	Rad                  float64 // 시작 위치 반지름(지도 너비 대비, 0이면 기본)
	Naval                bool    // 물로 갈라진 지도(땅길을 억지로 잇지 않음)
	NoLink               bool    // 숲으로 막힌 지도(길을 내지 않음)
	Island               bool    // 플레이어마다 섬 하나(시작 주변을 더 넓게 땅으로)
	Nomad                bool    // 중심 회당 없이 시작
	Legacy               bool    // 이전 공개판 지도: 저장 파일·캠페인에서만 쓰고 지도 고르기에는 나오지 않는다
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
	order  []int // 팀 순서로 늘어선 플레이어 색인
	fords  [][3]float64
	resv   []bool
	a0     float64
	biome  int
	rnz    [2]*valueNoise
	peak   []bool    // 산봉우리 칸(elevation.go)
	hb     []float32 // 지도 모양이 더하는 높이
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

// sc: 지도 크기에 비례한 길이
func (c *mapCtx) sc(f float64) float64 { return f * float64(c.n) }

// center: 시작 위치 i(중심 회당 가운데)
func (c *mapCtx) center(i int) fpt {
	return fpt{float64(c.starts[i].X) + 2, float64(c.starts[i].Y) + 2}
}

func (c *mapCtx) angOf(i int) float64 {
	p := c.center(i)
	return math.Atan2(p.Y-c.c, p.X-c.c)
}

func (c *mapCtx) polar(a, d float64) fpt { return fpt{c.c + math.Cos(a)*d, c.c + math.Sin(a)*d} }

// stamp: 원 하나를 칠한다. keep이 참이면 그 지형은 덮지 않는다.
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

// blob: 가장자리가 울퉁불퉁한 원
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

// river: 점들을 잇는 굽이진 물길. fordEvery마다 얕은 여울을 낸다.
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

// applyFords: 기록해 둔 여울 자리의 물을 얕은 물로 바꾼다.
func (c *mapCtx) applyFords() {
	for _, f := range c.fords {
		c.stamp(f[0], f[1], f[2], TShallow, func(t Terrain) bool { return t == TWater })
	}
	c.fords = c.fords[:0]
}

// ring: 중심 둘레의 고리(gaps 각도 방향은 비운다)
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

// edgeSea: 지도 가장자리를 물로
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

// radialSea: 가운데에서 dist(정규화)가 넘으면 물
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

// between: 이웃한 두 시작 위치 사이 방향들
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

// divideAngle: 두 편(팀 순서로 앞쪽 절반과 뒤쪽 절반)을 가르는 선의 방향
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

// ---- 지도 목록 ----

var mapDefs []MapDef

// mapPickTypes: 일반 게임에서 고를 수 있는 지도(이전 공개판 지도 제외). mapTypes는 이름 찾기용으로 모두 담는다.
var mapPickTypes []MapType

func init() {
	mapDefs = append(mapDefs, stdMaps()...)
	mapDefs = append(mapDefs, realMaps()...)
	mapTypes, mapPickTypes = mapTypes[:0], mapPickTypes[:0]
	for _, d := range mapDefs {
		mapTypes = append(mapTypes, MapType{d.Key, d.Name})
		if !d.Legacy {
			mapPickTypes = append(mapPickTypes, MapType{d.Key, d.Name})
		}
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

// resolveMapKey: 무작위 지도를 실제 지도 하나로 바꾼다.
func resolveMapKey(k string, r *rand.Rand) string {
	switch k {
	case "randommap", "randomreal", "randomwater":
		var pool []string
		for _, d := range mapDefs {
			if d.Legacy || d.Shape == nil && d.Mask == nil && d.Key != "arabia" {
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

func (c *mapCtx) towardAll() []float64 {
	var out []float64
	for i := range c.starts {
		out = append(out, c.angOf(i))
	}
	return out
}

// forestLine: 두 점을 잇는 숲 띠. gaps개의 틈을 낸다.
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

// reForest: 섬 지도에서 땅 위에 숲을 다시 뿌린다.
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

func (c *mapCtx) scatterRandom() {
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

// perPlayer: 시작 위치마다 자원 무더기를 더 놓는다.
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

// pondFish: 시작 위치 가까운 물에 물고기를 놓는다.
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

// ---- 생성 ----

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

// teamGroups: c.order를 팀별 묶음으로 나눈다(묶음 순서와 묶음 안 순서는 무작위로 섞는다).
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

// freeStarts: 완전 무작위 시작 위치. 팀마다 무작위 중심을 고르고, 팀원은 그 둘레에 이웃하게 놓는다.
// valid는 마을을 놓을 수 있는 자리인지 알려 준다. 고르지 못하면 false.
func (c *mapCtx) freeStarts(valid func(fpt) bool) bool {
	n := float64(c.n)
	np := len(c.order)
	groups := c.teamGroups()
	minAll := math.Max(16, n*0.5/math.Sqrt(float64(np))) // 다른 팀 마을 사이
	minTeam := math.Max(14, n*0.13)                      // 같은 팀 마을 사이
	anchorD := n * 0.42                                  // 팀 중심 사이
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
						// 이미 놓은 팀원 하나 곁에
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

// ringRandomStarts: 원 둘레 아무 각도·거리에 놓는다(팀원은 이웃한 각도). 시작 위치를 따라 숲 울타리·강·섬을 만드는 지도용.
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
				steps = append(steps, base*(0.65+0.25*c.r.Float64())) // 팀 안은 가깝게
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

// orderByAngle: 시작 위치를 중심 둘레 각도 순서로 c.order에 다시 적는다(이웃 사이 길·강 만들기용).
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
	// 시작 위치: 원 위에 고르게(팀원은 이웃하게)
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
	custom56 := g.S.Campaign != nil && g.S.Campaign.scn.Code56 != ""
	customBruce := g.S.Campaign != nil && g.S.Campaign.Campaign == bruceCampaignName
	if customBruce || custom56 {
		local := *def
		local.NoLink = true
		def, c.def = &local, &local
	}
	if def.Mask != nil {
		c.maskStarts()
	} else if g.S.RandStart && len(g.S.Starts) != np {
		// 무작위 시작 위치: 트인 땅 지도는 아무 곳에나, 지형이 시작 위치를 따라 만들어지는 지도는 원 위 아무 각도·거리에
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
	if g.S.Campaign != nil && g.S.Campaign.isRagnar59() {
		ragnarTerrain59(c, g.S.Campaign)
	} else if custom56 {
		ancientTerrain56(c, g.S.Campaign.scn)
	} else if customBruce {
		bruceTerrain54(c, g.S.Campaign.MI)
	} else if def.Shape != nil {
		def.Shape(c)
	}
	c.applyFords()
	g.shoreline()
	// 정해 준 시작 지점이 물이면 가장 가까운 땅으로
	if len(g.S.Starts) == np {
		for i, st := range c.starts {
			c.starts[i] = c.nearestLand(st)
		}
		c.spreadStarts()
	}
	// 시작 위치는 땅으로, 마을 주변은 비운다
	for _, s := range c.starts {
		for dy := -11; dy <= 14; dy++ {
			for dx := -11; dx <= 14; dx++ {
				x, y := s.X+dx, s.Y+dy
				if !m.In(x, y) {
					continue
				}
				d := math.Hypot(float64(dx)-1.5, float64(dy)-1.5)
				i := m.I(x, y)
				if d < 12 {
					c.clearPeak(i)
				}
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
	c.genHeight()
	return c.starts
}

// spreadStarts: 정해 준 시작 지점이 너무 붙어 있으면 땅 위에서 벌린다(사람과 적은 더 멀리).
// 사람의 시작 지점은 되도록 그대로 두고, 막히면 다른 방향으로 비켜 간다.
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
	// try: 지점 k를 (dx,dy) 쪽으로 옮겨 본다(막히면 ±45°, ±90° 돌려서)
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
	// 캠페인: 정한 자리를 되도록 지키고, 기지 크기만큼만 떨어뜨린다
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
	// 그래도 붙어 있으면 조건을 모두 만족하는 가장 가까운 땅을 찾아 옮긴다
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

// nearestLand: 중심 회당 자리(st+2)가 물이면 가까운 넓은 땅으로 옮긴다.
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

// linkStarts: 땅으로 이어지지 않은 시작 위치까지 가장 짧게 물을 건너는 여울(숲이면 길)을 낸다.
func (c *mapCtx) linkStarts() {
	m := c.m
	n := c.n
	cost := func(j int32) int {
		if t := m.T[j]; t == TWater || t == TForest || c.peakAt(int(j)) {
			return 1
		}
		return 0
	}
	for pass := 0; pass < len(c.starts); pass++ {
		s0 := c.starts[0]
		src := int32(m.I(s0.X+2, s0.Y+2))
		dist := make([]int32, n*n)
		from := make([]int32, n*n)
		for i := range dist {
			dist[i] = 1 << 30
		}
		dist[src] = 0
		from[src] = -1
		dq := make([]int32, 0, n*n)
		front := []int32{src}
		// 0-1 BFS(두 줄 큐)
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
				w := int32(cost(j))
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
						if c.in(x+dx, y+dy) && c.peakAt(m.I(x+dx, y+dy)) {
							c.clearPeak(m.I(x+dx, y+dy))
							c.set(x+dx, y+dy, TDirt)
						}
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
			return
		}
	}
}

// treeKind: 0 활엽수, 1 침엽수, 2 야자수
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
	if m.Kind == "irmos_grove" || m.Kind == "blackforest" {
		return 1
	}
	if (x*11+y*7)%6 == 0 {
		return 1
	}
	return 0
}
