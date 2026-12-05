package main

import (
	"math"
	"math/rand"
)

type Terrain uint8

const (
	TGrass Terrain = iota
	TGrass2
	TDirt
	TSand
	TForest
	TShallow
	TWater
	TSnow
	NumTerrain
)

func (t Terrain) Water() bool { return t == TWater }

func (t Terrain) Land() bool { return t != TWater }

type Pt struct{ X, Y int }

type Map struct {
	W, H   int
	T      []Terrain
	Occ    []int32
	Relief []uint8
	Kind   string
	Biome  int

	Gate []int8

	Who    int
	Friend func(a, b int) bool

	LastFound bool

	Hover bool

	Ice []bool // 얼어붙은 바다(m719_sea_ice.go). nil = 없음

	comp []int32

	ff    []uint8
	crush bool
}

func NewMap(w, h int) *Map {
	return &Map{W: w, H: h, T: make([]Terrain, w*h), Occ: make([]int32, w*h), Gate: make([]int8, w*h), Who: -1}
}

func (m *Map) In(x, y int) bool { return x >= 0 && y >= 0 && x < m.W && y < m.H }
func (m *Map) I(x, y int) int   { return y*m.W + x }
func (m *Map) At(x, y int) Terrain {
	if !m.In(x, y) {
		return TWater
	}
	return m.T[m.I(x, y)]
}

func (m *Map) TerrainOK(x, y int, water bool) bool {
	if !m.In(x, y) {
		return false
	}
	if len(m.Relief) > 0 && m.Occ[m.I(x, y)] == megaOcc {
		return false
	}
	if water {
		return m.ShipWater(m.I(x, y)) || m.Hover && !voidMap()
	}
	return m.T[m.I(x, y)] != TWater || m.Hover && !voidMap()
}

func shipWaterT(t Terrain) bool { return t == TWater || t == TShallow }

func (m *Map) gateOpenFor(i int) bool {
	if m.Who < 0 || len(m.Gate) <= i || m.Gate[i] <= 0 || m.Friend == nil {
		return false
	}
	return m.Friend(m.Who, int(m.Gate[i])-1)
}

func (m *Map) Passable(x, y int, water bool) bool {
	if !m.In(x, y) {
		return false
	}
	i := m.I(x, y)
	if m.Occ[i] != 0 && !m.gateOpenFor(i) {
		return false
	}
	t := m.T[i]
	if m.ff != nil && !water && m.ff[i] != 0 && !m.crush {
		return false
	}
	if water {

		return shipWaterT(t) && !m.IsIce(i) || m.Hover && !voidMap()
	}

	return t != TWater || m.Hover && !voidMap()
}

type MapType struct {
	Key, Name string
}

var mapTypes []MapType

type valueNoise struct {
	g  []float64
	n  int
	sz float64
}

func newNoise(r *rand.Rand, n int, sz float64) *valueNoise {
	v := &valueNoise{g: make([]float64, n*n), n: n, sz: sz}
	for i := range v.g {
		v.g[i] = r.Float64()
	}
	return v
}

func (v *valueNoise) at(x, y float64) float64 {
	x, y = x/v.sz, y/v.sz
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	g := func(i, j int) float64 { return v.g[((j%v.n+v.n)%v.n)*v.n+(i%v.n+v.n)%v.n] }
	sx, sy := fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	a := g(x0, y0) + (g(x0+1, y0)-g(x0, y0))*sx
	b := g(x0, y0+1) + (g(x0+1, y0+1)-g(x0, y0+1))*sx
	return a + (b-a)*sy
}

type pqItem struct {
	f float32
	i int32
}

type pathfinder struct {
	g     []float32
	from  []int32
	stamp []uint32
	cur   uint32
	heap  []pqItem
}

func (p *pathfinder) push(it pqItem) {
	h := append(p.heap, it)
	i := len(h) - 1
	for i > 0 {
		j := (i - 1) / 2
		if h[j].f <= h[i].f {
			break
		}
		h[i], h[j] = h[j], h[i]
		i = j
	}
	p.heap = h
}

func (p *pathfinder) pop() pqItem {
	h := p.heap
	top := h[0]
	n := len(h) - 1
	h[0] = h[n]
	h = h[:n]
	i := 0
	for {
		l := 2*i + 1
		if l >= n {
			break
		}
		if r := l + 1; r < n && h[r].f < h[l].f {
			l = r
		}
		if h[i].f <= h[l].f {
			break
		}
		h[i], h[l] = h[l], h[i]
		i = l
	}
	p.heap = h
	return top
}

var pfCache = map[*Map]*pathfinder{}

func (m *Map) pf() *pathfinder {
	p := pfCache[m]
	if p == nil || len(p.g) != m.W*m.H {
		n := m.W * m.H
		p = &pathfinder{g: make([]float32, n), from: make([]int32, n), stamp: make([]uint32, n)}
		pfCache = map[*Map]*pathfinder{m: p}
	}
	return p
}

func (m *Map) FindPath(sx, sy, gx0, gy0, gx1, gy1 int, water bool, adjacent bool, maxNodes int) []Pt {
	m.LastFound = false
	if !m.In(sx, sy) {
		return nil
	}
	p := m.pf()
	p.cur++
	if p.cur == 0 {
		for i := range p.stamp {
			p.stamp[i] = 0
		}
		p.cur = 1
	}
	dist := func(x, y int) float32 {
		dx := 0
		if x < gx0 {
			dx = gx0 - x
		} else if x > gx1 {
			dx = x - gx1
		}
		dy := 0
		if y < gy0 {
			dy = gy0 - y
		} else if y > gy1 {
			dy = y - gy1
		}
		mn, mx := dx, dy
		if mn > mx {
			mn, mx = mx, mn
		}
		return float32(mx-mn) + float32(mn)*1.4142
	}
	goal := func(x, y int) bool {
		if adjacent {
			return x >= gx0-1 && x <= gx1+1 && y >= gy0-1 && y <= gy1+1 && !(x >= gx0 && x <= gx1 && y >= gy0 && y <= gy1)
		}
		return x >= gx0 && x <= gx1 && y >= gy0 && y <= gy1
	}
	start := m.I(sx, sy)
	p.stamp[start] = p.cur
	p.g[start] = 0
	p.from[start] = -1
	p.heap = p.heap[:0]
	p.push(pqItem{f: dist(sx, sy), i: int32(start)})
	best, bestH := start, dist(sx, sy)
	nodes := 0
	found := -1
	for len(p.heap) > 0 && nodes < maxNodes {
		it := p.pop()
		ci := int(it.i)
		cx, cy := ci%m.W, ci/m.W
		if goal(cx, cy) {
			found = ci
			break
		}
		nodes++
		if h := dist(cx, cy); h < bestH {
			best, bestH = ci, h
		}
		for d := 0; d < 8; d++ {
			dx, dy := dirs8[d][0], dirs8[d][1]
			nx, ny := cx+dx, cy+dy
			if !m.Passable(nx, ny, water) {
				continue
			}
			var cost float32 = 1
			if dx != 0 && dy != 0 {
				if !m.Passable(cx+dx, cy, water) || !m.Passable(cx, cy+dy, water) {
					continue
				}
				cost = 1.4142
			}
			ni := m.I(nx, ny)
			ng := p.g[ci] + cost
			if p.stamp[ni] == p.cur && ng >= p.g[ni] {
				continue
			}
			p.stamp[ni] = p.cur
			p.g[ni] = ng
			p.from[ni] = int32(ci)
			p.push(pqItem{f: ng + dist(nx, ny)*1.001, i: int32(ni)})
		}
	}
	end := found
	if end < 0 {
		end = best
	} else {
		m.LastFound = true
	}
	var path []Pt
	for i := end; i != -1 && i != start; i = int(p.from[i]) {
		path = append(path, Pt{i % m.W, i / m.W})
	}
	if end == start && found >= 0 {
		m.LastFound = true
	}
	for a, b := 0, len(path)-1; a < b; a, b = a+1, b-1 {
		path[a], path[b] = path[b], path[a]
	}
	return path
}

var dirs8 = [8][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}}

func (m *Map) FreeNear(x, y int, water bool) (int, int, bool) {
	for r := 0; r < 12; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if abs(dx) != r && abs(dy) != r {
					continue
				}
				if m.Passable(x+dx, y+dy, water) {
					return x + dx, y + dy, true
				}
			}
		}
	}
	return x, y, false
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
