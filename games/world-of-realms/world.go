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
	TForest // 숲 바닥(나무가 서 있음)
	TShallow
	TWater
	TSnow
	NumTerrain
)

// 여울은 지상 유닛과 선박이 함께 통과하는 물이다.
func (t Terrain) Water() bool { return t == TWater || t == TShallow }

// 땅 유닛이 다닐 수 있는가(얕은 물은 둘 다 가능)
func (t Terrain) Land() bool { return t != TWater }

type Pt struct{ X, Y int }

type Map struct {
	W, H  int
	T     []Terrain
	Occ   []int32 // 칸을 차지한 개체 ID(건물·나무·광산). 0이면 빈칸
	Kind  string
	Biome int
	// 성문: 칸마다 주인+1(다 지은 성문), -1 잠김, 0 성문 아님.
	Gate []int8
	// Who: 지금 길을 찾거나 움직이는 유닛의 주인(-1 없음). Friend로 성문 통과를 판단한다.
	Who    int
	Friend func(a, b int) bool
	// Amphib: 지금 움직이는 유닛이 땅과 깊은 물을 모두 다닌다(플라잉 더치맨)
	Amphib bool

	LastFound bool
	// Hgt: 칸마다 땅 높이(0 물가 ~ 255 산꼭대기). 그림자·바위 비탈·미니맵 음영과 높은 곳 공격 보너스에 쓴다.
	Hgt []uint8
}

func NewMap(w, h int) *Map {
	return &Map{W: w, H: h, T: make([]Terrain, w*h), Occ: make([]int32, w*h), Gate: make([]int8, w*h), Hgt: make([]uint8, w*h), Who: -1}
}

// HgtAt: 높이(맵 밖·옛 저장 파일은 0)
func (m *Map) HgtAt(x, y int) int {
	if !m.In(x, y) || len(m.Hgt) != m.W*m.H {
		return 0
	}
	return int(m.Hgt[m.I(x, y)])
}

func (m *Map) In(x, y int) bool { return x >= 0 && y >= 0 && x < m.W && y < m.H }
func (m *Map) I(x, y int) int   { return y*m.W + x }
func (m *Map) At(x, y int) Terrain {
	if !m.In(x, y) {
		return TWater
	}
	return m.T[m.I(x, y)]
}

// TerrainOK: 지형만 본다(배는 물·여울, 땅 유닛은 깊은 물이 아닌 곳).
func (m *Map) TerrainOK(x, y int, water bool) bool {
	if !m.In(x, y) {
		return false
	}
	if m.Amphib {
		return true
	}
	if water {
		return m.T[m.I(x, y)].Water()
	}
	return m.T[m.I(x, y)] != TWater
}

// gateOpenFor: 지금 움직이는 유닛(Who)이 이 성문 칸을 지나갈 수 있는가
func (m *Map) gateOpenFor(i int) bool {
	if m.Who < 0 || len(m.Gate) <= i || m.Gate[i] <= 0 || m.Friend == nil {
		return false
	}
	return m.Friend(m.Who, int(m.Gate[i])-1)
}

// Passable: water=true면 배(물 칸만), 아니면 땅 유닛.
func (m *Map) Passable(x, y int, water bool) bool {
	if !m.In(x, y) {
		return false
	}
	i := m.I(x, y)
	if m.Occ[i] != 0 && !m.gateOpenFor(i) {
		return false
	}
	t := m.T[i]
	if m.Amphib {
		return true
	}
	if water {
		return t.Water()
	}
	// 땅 유닛은 땅과 얕은 여울만 건넌다
	return t != TWater
}

// ---- 맵 생성 ----

type MapType struct {
	Key, Name string
}

var mapTypes []MapType // maps.go의 init에서 채운다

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

// ---- 길찾기(A*, 8방향) ----

// 길찾기용 이진 힙(할당 없음)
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

// FindPath는 (sx,sy)에서 목표 사각형(gx0..gx1, gy0..gy1)에 닿는(또는 안의) 칸까지 경로를 찾는다.
// adjacent=true면 사각형 둘레의 빈칸에 도착하면 된다(건물·자원 접근). 실패 시 가장 가까이 간 칸까지의 경로.
// 결과로 m.LastFound에 목표 도달 여부를 남긴다.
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

// FreeNear는 (x,y) 근처의 빈 땅 칸을 찾는다.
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
