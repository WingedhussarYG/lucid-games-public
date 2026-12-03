package main

import (
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

func voidMap() bool { return curPlanet != nil && curPlanet.Void }

const (
	spNone = iota
	spGothic
	spSleek
	spDark
	spRuin
	spBlock
)

func sfCityMaps() []MapDef {
	return []MapDef{
		{Key: "city_canyon", Name: "거대 도시 협곡", Cat: "도시 지형", Biome: bTemperate, Forest: 0.8,
			Desc: "바둑판 거리와 광장을 거대한 빌딩 블록이 사방에서 둘러쌉니다.", Shape: cityCanyon, Res: cityRes},
		{Key: "city_rooftops", Name: "옥상 전장", Cat: "도시 지형", Biome: bTemperate, Forest: 0.8, Rad: 0.34,
			Desc: "심연 위의 큰 옥상 몇 개가 좁은 하늘다리로 이어져 있습니다.", Shape: cityRooftops, Res: cityRes},
		{Key: "city_hive", Name: "군락 첨탑", Cat: "도시 지형", Biome: bTemperate, Forest: 0.8, Rad: 0.33,
			Desc: "가운데 첨탑 심연을 고리 모양 도시가 감쌉니다. 플레이어 사이는 갈라진 틈과 다리.", Shape: cityHive, Res: cityRes},
	}
}

func cityRes(c *mapCtx) {
	g, n := c.g, c.n
	open := func(x, y int) bool {
		for dy := -3; dy <= 3; dy++ {
			for dx := -3; dx <= 3; dx++ {
				if t := c.at(x+dx, y+dy); !isLandT(t) {
					return false
				}
			}
		}
		return g.freeLand(x, y, c.resv)
	}
	for _, s := range c.starts {
		placed := 0
		for try := 0; try < 120 && placed < 3; try++ {
			a, d := c.r.Float64()*2*math.Pi, 8+c.r.Float64()*22
			x, y := s.X+2+int(math.Cos(a)*d), s.Y+2+int(math.Sin(a)*d)
			if open(x, y) {
				g.cluster(NTree, x, y, 24, 100, c.resv)
				placed++
			}
		}
		for try := 0; try < 120; try++ {
			a, d := c.r.Float64()*2*math.Pi, 9+c.r.Float64()*14
			x, y := s.X+2+int(math.Cos(a)*d), s.Y+2+int(math.Sin(a)*d)
			if open(x, y) {
				g.cluster(NStone, x, y, 4, 350, c.resv)
				break
			}
		}
	}
	for k, placed := 0, 0; k < n*n/40 && placed < n*n/600; k++ {
		x, y := c.r.Intn(n), c.r.Intn(n)
		if open(x, y) {
			g.cluster(NTree, x, y, 10+c.r.Intn(10), 100, c.resv)
			placed++
		}
	}
	for k := 0; k < len(c.starts); k++ {
		x, y := n/4+c.r.Intn(n/2), n/4+c.r.Intn(n/2)
		g.cluster(NGold, x, y, 4, 800, c.resv)
	}
	cityUnblock(c)
}

func cityUnblock(c *mapCtx) {
	g, m, n := c.g, c.m, c.n
	const inf = int32(1 << 30)
	occ := func(i int) *Ent {
		if id := m.Occ[i]; id != 0 {
			return g.byID[int(id)]
		}
		return nil
	}
	cost := func(i int) int32 {
		if m.T[i] == TWater {
			return -1
		}
		e := occ(i)
		switch {
		case e == nil || e.T == EBuilding:
			return 1
		case e.T == ENature && e.NK == NTree:
			return 11
		}
		return -1
	}
	walk := make([]int32, n*n)
	dc := make([]int32, n*n)
	par := make([]int32, n*n)
	search := func(src int) {
		for i := range walk {
			walk[i], dc[i], par[i] = inf, inf, -1
		}
		walk[src] = 0
		q := []int{src}
		for k := 0; k < len(q); k++ {
			j := q[k]
			x, y := j%n, j/n
			for _, d := range dirs8[:4] {
				if nx, ny := x+d[0], y+d[1]; m.In(nx, ny) {
					if t := m.I(nx, ny); walk[t] == inf && cost(t) == 1 {
						walk[t] = walk[j] + 1
						q = append(q, t)
					}
				}
			}
		}

		dc[src] = 0
		buckets := [][]int{{src}}
		for b := 0; b < len(buckets); b++ {
			for k := 0; k < len(buckets[b]); k++ {
				j := buckets[b][k]
				if dc[j] != int32(b) {
					continue
				}
				x, y := j%n, j/n
				for _, d := range dirs8[:4] {
					nx, ny := x+d[0], y+d[1]
					if !m.In(nx, ny) {
						continue
					}
					t := m.I(nx, ny)
					w := cost(t)
					if w < 0 || dc[j]+w >= dc[t] {
						continue
					}
					dc[t], par[t] = dc[j]+w, int32(j)
					nb := int(dc[t])
					for len(buckets) <= nb {
						buckets = append(buckets, nil)
					}
					buckets[nb] = append(buckets[nb], t)
				}
			}
		}
	}
	var cut []*Ent
	for si := range c.starts {
		p := c.center(si)
		src := m.I(int(p.X), int(p.Y))
		for iter := 0; iter < 40; iter++ {
			search(src)
			best, gap := -1, int32(25)
			for y := max(0, int(p.Y)-16); y <= min(n-1, int(p.Y)+16); y++ {
				for x := max(0, int(p.X)-16); x <= min(n-1, int(p.X)+16); x++ {
					i := m.I(x, y)
					if cost(i) != 1 || occ(i) != nil || dc[i] >= inf {
						continue
					}
					w := walk[i]
					if w >= inf {
						w = 100000
					}
					if w-dc[i] > gap {
						best, gap = i, w-dc[i]
					}
				}
			}
			if best < 0 {
				break
			}
			for j := best; j >= 0 && j != src; j = int(par[j]) {
				if e := occ(j); e != nil && e.T == ENature && e.NK == NTree {
					g.occupy(e, false)
					e.Dead = true
					cut = append(cut, e)
				}
			}
		}
	}
	if len(cut) == 0 {
		return
	}
	alive := g.Kuli[:0]
	for _, e := range g.Kuli {
		if e.Dead && e.T == ENature {
			delete(g.byID, e.ID)
			continue
		}
		alive = append(alive, e)
	}
	g.Kuli = alive
}

func cityFill(c *mapCtx, x0, y0, x1, y1 int, f func(x, y int)) {
	for y := max(0, y0); y <= min(c.n-1, y1); y++ {
		for x := max(0, x0); x <= min(c.n-1, x1); x++ {
			f(x, y)
		}
	}
}

func cityBridge(c *mapCtx, a, b fpt, w int, xFirst bool) {
	ax, ay, bx, by := int(a.X), int(a.Y), int(b.X), int(b.Y)
	mx, my := bx, ay
	if !xFirst {
		mx, my = ax, by
	}
	seg := func(x0, y0, x1, y1 int) {
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		if y0 > y1 {
			y0, y1 = y1, y0
		}
		cityFill(c, x0-w/2, y0-w/2, x1+(w-1)/2, y1+(w-1)/2, func(x, y int) {
			if c.at(x, y) == TWater {
				c.set(x, y, TShallow)
			}
		})
	}
	seg(ax, ay, mx, my)
	seg(mx, my, bx, by)
}

func cityLine(c *mapCtx, a, b fpt, rad float64) {
	L := math.Hypot(b.X-a.X, b.Y-a.Y)
	for s := 0.0; s <= L; s += 0.5 {
		t := s / math.Max(L, 0.01)
		c.stamp(a.X+(b.X-a.X)*t, a.Y+(b.Y-a.Y)*t, rad, TShallow, func(t Terrain) bool { return t == TWater })
	}
}

func cityPlazas(c *mapCtx, h int) {
	for i := range c.starts {
		p := c.center(i)
		cityFill(c, int(p.X)-h, int(p.Y)-h, int(p.X)+h, int(p.Y)+h, func(x, y int) {
			if t := c.at(x, y); !isLandT(t) || t == TForest {
				c.set(x, y, TGrass)
			}
		})
	}
}

func cityCanyon(c *mapCtx) {
	n := c.n
	P := 13 + c.r.Intn(3)
	const qs = 4
	ox, oy := c.r.Intn(P), c.r.Intn(P)
	nb := n/P + 3
	plaza := make([]bool, nb*nb)
	segX := make([]int, nb*nb)
	segY := make([]int, nb*nb)
	for i := range plaza {
		plaza[i] = c.r.Float64() < 0.2
		for _, sg := range []*int{&segX[i], &segY[i]} {
			switch r := c.r.Float64(); {
			case r < 0.22:
				*sg = 1
			case r < 0.3:
				*sg = 2
			}
		}
	}
	border := int(c.sc(0.045)) + 2
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if x < border || y < border || x >= n-border || y >= n-border {
				c.set(x, y, TWater)
				continue
			}
			gx, gy := x+ox, y+oy
			bi := (gy/P)*nb + gx/P
			lx, ly := gx%P, gy%P
			street := func(sg, l int) {
				switch sg {
				case 1:
					if l == 0 || l == qs-1 {
						c.set(x, y, TWater)
					} else {
						c.set(x, y, TShallow)
					}
				case 2:
					c.set(x, y, TWater)
				default:
					if c.at(x, y) == TForest {
						c.set(x, y, TGrass2)
					}
				}
			}
			switch {
			case lx < qs && ly < qs:
				if c.at(x, y) == TForest {
					c.set(x, y, TGrass2)
				}
			case lx < qs:
				street(segX[bi], lx)
			case ly < qs:
				street(segY[bi], ly)
			default:
				if !plaza[bi] {
					c.set(x, y, TWater)
				}
			}
		}
	}
	cityPlazas(c, 12)
}

func cityRooftops(c *mapCtx) {
	n := c.n
	roof := make([]bool, n*n)
	add := func(cx, cy, hx, hy int) {
		cityFill(c, cx-hx, cy-hy, cx+hx, cy+hy, func(x, y int) { roof[y*n+x] = true })
	}
	for i := range c.starts {
		p := c.center(i)
		hx, hy := 11+c.r.Intn(3), 11+c.r.Intn(3)
		add(int(p.X), int(p.Y), hx, hy)
		a := c.r.Float64() * 2 * math.Pi
		add(int(p.X+math.Cos(a)*float64(hx)), int(p.Y+math.Sin(a)*float64(hy)), 4+c.r.Intn(3), 4+c.r.Intn(3))
	}
	cr := int(c.sc(0.075)) + 1
	add(int(c.c), int(c.c), cr, cr)
	var mids []fpt
	for _, a := range c.betweenAngles() {
		p := c.polar(a, c.sc(0.34))
		s := int(c.sc(0.04)) + 2
		add(int(p.X), int(p.Y), s, s+c.r.Intn(2))
		mids = append(mids, p)
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if !roof[y*n+x] {
				c.set(x, y, TWater)
			}
		}
	}
	ctr := fpt{c.c, c.c}
	for i := range c.starts {
		cityBridge(c, c.center(i), ctr, 2, c.r.Intn(2) == 0)
	}
	np := len(c.order)
	for k, m := range mids {
		if np == 0 {
			break
		}
		cityBridge(c, m, c.center(c.order[k%np]), 2, c.r.Intn(2) == 0)
		cityBridge(c, m, c.center(c.order[(k+1)%np]), 2, c.r.Intn(2) == 0)
	}
}

func cityHive(c *mapCtx) {
	n := c.n
	oct := func(dx, dy float64) float64 {
		ax, ay := math.Abs(dx), math.Abs(dy)
		return math.Max(math.Max(ax, ay), (ax+ay)/1.3)
	}
	rin, rout := c.sc(0.16), c.sc(0.475)
	gaps := c.betweenAngles()
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := float64(x)+0.5-c.c, float64(y)+0.5-c.c
			d := oct(dx, dy)
			if d < rin || d > rout {
				c.set(x, y, TWater)
				continue
			}
			a := math.Atan2(dy, dx)
			for _, g := range gaps {
				if math.Abs(math.Remainder(a-g, 2*math.Pi))*math.Hypot(dx, dy) < 1.9 {
					c.set(x, y, TWater)
				}
			}
		}
	}
	for _, g := range gaps {
		for _, f := range []float64{0.3, 0.75} {
			rm := rin + (rout-rin)*f
			da := 4.5 / rm
			cityLine(c, c.polar(g-da, rm), c.polar(g+da, rm), 1.0)
		}
	}

	a := c.a0 + math.Pi/float64(max(1, len(c.starts)))
	ux, uy := math.Cos(a), math.Sin(a)
	for _, off := range []float64{-7.5, 7.5} {
		ox, oy := c.c-uy*off, c.c+ux*off
		for t := -rin - 2; t <= rin+2; t += 0.5 {
			x, y := ox+ux*t, oy+uy*t
			if oct(x-c.c, y-c.c) < rin+0.5 {
				c.stamp(x, y, 1.0, TShallow, func(t Terrain) bool { return t == TWater })
			}
		}
	}
}

type cityTower struct {
	x, y     int16
	fp, h, v int8
	depth    float64
	mega     int8
	big      bool
}

type spireDraw struct {
	s    cityTower
	dark bool
}

var spireHs = []float64{0.5, 0.8, 1.2, 1.7, 2.4, 3.2, 4.2, 5.4, 7.0, 9.0}

var spireCache struct {
	m    *Map
	p    *Planet
	list []cityTower
	vis  []spireDraw
}

func sfSpires(m *Map) []cityTower {
	p := curPlanet
	if spireCache.m == m && spireCache.p == p {
		return spireCache.list
	}
	spireCache.m, spireCache.p, spireCache.list = m, p, nil
	if p == nil || !p.Void || p.Spire == spNone {
		return nil
	}
	n := m.W
	used := make([]bool, n*n)
	free := func(x, y int) bool { return m.In(x, y) && m.T[m.I(x, y)] == TWater && !used[m.I(x, y)] }
	land := func(x, y int) bool { return m.In(x, y) && m.T[m.I(x, y)] != TWater }

	deep := func(x, y int) bool {
		if !free(x, y) {
			return false
		}
		for _, d := range dirs8 {
			if land(x+d[0], y+d[1]) {
				return false
			}
		}
		return true
	}
	all := func(x0, y0, s int) bool {
		for dy := 0; dy < s; dy++ {
			for dx := 0; dx < s; dx++ {
				if !deep(x0+dx, y0+dy) {
					return false
				}
			}
		}
		return true
	}
	h := func(x, y, k int) float64 { return fxHash(x, y, k*7919+13) }
	var out []cityTower
	add := func(x0, y0, s int, want float64) {
		if !all(x0, y0, s) {
			return
		}

		d := 14
		for k := 1; k < 14 && d == 14; k++ {
			for i := 0; i <= s; i++ {
				if land(x0-k+i, y0-k) || land(x0-k, y0-k+i) {
					d = k
					break
				}
			}
		}
		hh := math.Min(want, 0.82*float64(d)-0.1)
		if hh < ternF(s == 1, 0.78, 1.15) {
			return
		}
		b := 0
		for b+1 < len(spireHs) && spireHs[b+1] <= hh {
			b++
		}
		for dy := 0; dy < s; dy++ {
			for dx := 0; dx < s; dx++ {
				used[m.I(x0+dx, y0+dy)] = true
			}
		}
		v := int(h(x0, y0, 5) * 3)
		if s >= 6 {
			v = 0
		}
		out = append(out, cityTower{int16(x0), int16(y0), int8(s), int8(b), int8(v), float64(x0+y0) + float64(s)*0.9, 0, false})
	}
	add(n/2-3, n/2-3, 6, 9)
	for y0 := 0; y0+4 <= n; y0 += 4 {
		for x0 := 0; x0+4 <= n; x0 += 4 {
			if h(x0, y0, 4) < 0.4 {
				add(x0, y0, 4, 3+3.5*h(x0, y0, 9))
			}
		}
	}
	for y0 := 0; y0+2 <= n; y0 += 2 {
		for x0 := 0; x0+2 <= n; x0 += 2 {
			if h(x0, y0, 2) < 0.5 {
				add(x0, y0, 2, 1+2.6*h(x0, y0, 8))
			}
		}
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if h(x, y, 1) < 0.16 {
				add(x, y, 1, 0.8+1.4*h(x, y, 6))
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].depth < out[j].depth })
	spireCache.list = out
	return out
}

func (r *Renderer) visibleSpires(g *Game, hp *Player) []spireDraw {
	list := sfSpires(g.Map)
	out := spireCache.vis[:0]
	if len(list) == 0 {
		return out
	}
	x0, x1 := float64(r.OX), float64(r.OX+r.W)
	y0, y1 := float64(r.OY), float64(r.OY+r.H)
	for _, s := range list {
		fp := float64(s.fp)
		sx, sy := r.ToScreen(float64(s.x)+fp/2, float64(s.y)+fp/2, 0)
		hw := (fp*isoHX + 8) * r.S
		if sx+hw < x0 || sx-hw > x1 || sy-(spireHs[s.h]*isoZ+fp*isoHY+40)*r.S > y1 || sy+(fp*isoHY+4)*r.S < y0 {
			continue
		}
		dark := false
		if !hp.NoFog && hp.Explored != nil {
			i := g.Map.I(int(s.x)+int(s.fp)/2, int(s.y)+int(s.fp)/2)
			if !hp.Explored[i] {
				continue
			}
			dark = !hp.Visible[i]
		}
		out = append(out, spireDraw{s, dark})
	}
	spireCache.vis = out
	return out
}

func (r *Renderer) spireSprite(d spireDraw, zb int) *Sprite {
	if d.s.mega != 0 {
		return r.megaSprite(d, zb)
	}
	p := curPlanet
	s := d.s
	fp, hb, v := int(s.fp), int(s.h), int(s.v)
	k := sprKey{k: 9, id: int32(fp*16 + v), fr: s.h, zb: int8(zb), civ: int16(sfPlanetIdx())}
	return r.sprite(k, func() *Mesh { return sfSpireMesh(p, fp, hb, v) }, false)
}

func (r *Renderer) drawSpire(dst *ebiten.Image, d spireDraw, zb int) {
	s := d.s
	sp := r.spireSprite(d, zb)
	if sp == nil {
		return
	}
	c := float64(s.fp) / 2
	x, y := float64(s.x)+c, float64(s.y)+c
	zb = spireZB(d, zb)
	if s.mega == mkOrvane && !d.dark {
		r.drawOrvaneTemple(dst, sp, d, zb, x, y)
		return
	}
	r.drawSprite(dst, sp, x, y, 0, zb, 1, RGB{}, d.dark)
}
