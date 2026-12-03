package main

import "math"

const (
	r24tCartMax  = 10
	r24tShipMax  = 5
	r24tCartUnit = 20.0
	r24tShipUnit = 25.0
)

func r24tTradeMesh(civ *CivData, pc RGB, ship bool, dir int) *Mesh {
	var ud *UnitData
	if f := sfOf(civ); f != nil {
		id := f.Trader
		if ship {
			id = f.TradeSh
		}
		if id != 0 {
			ud = GD.Units[id]
		}
	}
	if ud == nil {
		ud = GD.Units[ternI(ship, 17, 128)]
	}
	if ud == nil {
		ud = GD.Units[83]
	}
	m := unitMesh(ud, civ, pc, float64(dir)*math.Pi/2, 0, 0)
	if ship {

		return colonyFitMesh(m, .72*fantasyShipDisplayMul(ud), 0)
	}
	return colonyFitMesh(m, .55, 0)
}

func r24tHarbourMesh(civ *CivData, pc RGB, level int) *Mesh {
	f := qfCityFaction(civ)
	m := NewMesh()
	m.ZBuf = true
	stone, wood := hexc(0x80796c), hexc(0x755135)
	if f != nil {
		stone = stone.Mix(f.Pal.Main, .22)
		wood = f.Pal.Sec.Mix(wood, .62)
	}
	m.SetMat(MatCut)
	m.BevelBox(WorldFrame().At(0, 0, .025), .445, .445, .025, .012, stone.Scale(.75), stone)
	b := colonyFitMesh(qfCityBuildingBase(civ, pc, BDock, level), .52, .42+.08*float64(level))
	b.Transform(func(p V3) V3 { return p.Add(v3(-.17, -.17, .05)) })
	m.Append(b)

	m.SetMat(MatPlank)
	for i := 0; i < 6; i++ {
		t := -.40 + float64(i)*.15
		m.Box(.30, t, .05, .45, t+.13, .085, wood.Scale(.8), wood)
		m.Box(t, .30, .05, t+.13, .45, .085, wood.Scale(.8), wood)
	}
	for _, p := range [][2]float64{{.44, -.40}, {.44, .05}, {.44, .44}, {-.40, .44}, {.05, .44}} {
		m.Cylinder(p[0], p[1], 0, .16, .022, 6, wood.Scale(.6))
	}

	m.Rod(v3(.2, .2, .08), v3(.2, .2, .62), .022, .018, 6, wood.Scale(.7))
	m.Rod(v3(.2, .2, .6), v3(.38, .38, .66), .016, .012, 5, wood)
	m.Rod(v3(.38, .38, .66), v3(.38, .38, .42), .004, .004, 3, hexc(0x3b342c))
	for i := 0; i < level+1; i++ {
		x := .10 - float64(i)*.12
		m.Box(x, .12, .05, x+.09, .21, .14, wood.Scale(.65), wood.Scale(.9))
	}
	m.Cylinder(.14, -.02, .05, .1, .045, 8, wood.Scale(.75))
	m.SetMat(MatCloth)
	m.Flag(-.38, .38, .02, .62, pc)
	return m
}

type r24tPath struct {
	pts [][2]float64
	cum []float64
}

func (p *r24tPath) add(x, y float64) {
	l := 0.0
	if n := len(p.pts); n > 0 {
		l = p.cum[n-1] + math.Hypot(x-p.pts[n-1][0], y-p.pts[n-1][1])
	}
	p.pts = append(p.pts, [2]float64{x, y})
	p.cum = append(p.cum, l)
}

func (p *r24tPath) length() float64 {
	if len(p.cum) == 0 {
		return 0
	}
	return p.cum[len(p.cum)-1]
}

func (p *r24tPath) at(s float64) (x, y, dx, dy float64) {
	for i := 1; i < len(p.pts); i++ {
		if s <= p.cum[i] || i == len(p.pts)-1 {
			a, b := p.pts[i-1], p.pts[i]
			seg := math.Max(1e-9, p.cum[i]-p.cum[i-1])
			t := clamp01((s - p.cum[i-1]) / seg)
			return a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, b[0] - a[0], b[1] - a[1]
		}
	}
	return p.pts[0][0], p.pts[0][1], 1, 0
}

type r24tPathSet struct {
	rev   int
	gates int
	cart  []*r24tPath
	ship  *r24tPath
}

var r24tPaths = map[*ColonyCity]*r24tPathSet{}

func r24tSearch(c *ColonyCity, start int, pass, goal func(i int) bool) []int {
	prev := make([]int, len(c.Tiles))
	for i := range prev {
		prev[i] = -2
	}
	prev[start] = -1
	q := []int{start}
	for h := 0; h < len(q); h++ {
		i := q[h]
		if goal(i) {
			var out []int
			for j := i; j >= 0; j = prev[j] {
				out = append(out, j)
			}
			return out
		}
		x, y := i%c.Size, i/c.Size
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			j := colonyTileIndex(c, x+d[0], y+d[1])
			if j >= 0 && prev[j] == -2 && pass(j) {
				prev[j] = i
				q = append(q, j)
			}
		}
	}
	return nil
}

func r24tNextTo(c *ColonyCity, i, kind int) int {
	x, y := i%c.Size, i/c.Size
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		if j := colonyTileIndex(c, x+d[0], y+d[1]); j >= 0 && c.Tiles[j].Kind == kind && c.Tiles[j].Work <= 0 && c.Tiles[j].Damage < 1 {
			return j
		}
	}
	return -1
}

func (gx *Galaxy) r24tPathsFor(p, r int, c *ColonyCity) *r24tPathSet {
	gates := gx.r24cGates(p, r)
	if ps := r24tPaths[c]; ps != nil && ps.rev == c.Revision && ps.gates == len(gates) {
		return ps
	}
	if len(r24tPaths) > 8 {
		r24tPaths = map[*ColonyCity]*r24tPathSet{}
	}
	ps := &r24tPathSet{rev: c.Revision, gates: len(gates), cart: make([]*r24tPath, len(gates))}
	r24tPaths[c] = ps
	outward := func(path *r24tPath, g r24cGate, far float64) {
		for t := 1.0; t <= far; t++ {
			x, y := r24cGatePoint(g, t)
			path.add(x, y)
		}
	}
	for gi, g := range gates {
		start := colonyTileIndex(c, g.X, g.Y)
		if start < 0 {
			continue
		}
		switch {
		case g.Kind == r24cGateRoad && r24cGateOpen(c, g):

			road := r24tSearch(c, start, func(i int) bool { return c.Tiles[i].Kind == cbRoad }, func(i int) bool { return r24tNextTo(c, i, cbSpaceport) >= 0 })
			if road == nil {
				continue
			}
			path := &r24tPath{}
			post := r24tNextTo(c, road[0], cbSpaceport)
			path.add(float64(post%c.Size)+.5, float64(post/c.Size)+.5)
			for _, i := range road {
				path.add(float64(i%c.Size)+.5, float64(i/c.Size)+.5)
			}
			outward(path, g, 8)
			ps.cart[gi] = path
		case g.Kind == r24cGateSea && ps.ship == nil && colonyCityCount(c, cbHarbor) > 0:

			sea := gx.r24tSeaWater(p, r, c)
			water := r24tSearch(c, start, func(i int) bool { return sea[i] }, func(i int) bool { return r24tNextTo(c, i, cbHarbor) >= 0 })
			path := &r24tPath{}
			if water != nil {
				dock := r24tNextTo(c, water[0], cbHarbor)
				path.add(float64(dock%c.Size)+.5, float64(dock/c.Size)+.5)
				for _, i := range water {
					path.add(float64(i%c.Size)+.5, float64(i/c.Size)+.5)
				}
			} else {
				path.add(float64(g.X)+.5, float64(g.Y)+.5)
			}
			outward(path, g, 10)
			ps.ship = path
		}
	}
	return ps
}

func r24tDir(dx, dy float64) int {
	if math.Abs(dx) >= math.Abs(dy) {
		return ternI(dx >= 0, 0, 2)
	}
	return ternI(dy >= 0, 1, 3)
}

func (gx *Galaxy) r24tTradeItems(items []colonyDrawItem, p, r int, c *ColonyCity, clock float64) []colonyDrawItem {
	if !gx.isContinent() || c == nil || c.Caravan == nil {
		return items
	}
	l := c.Caravan
	ps := gx.r24tPathsFor(p, r, c)
	move := func(path *r24tPath, kind, i, n int, speed float64) {
		L := path.length()
		if L <= 0 {
			return
		}
		s := math.Mod(clock*speed+float64(i)*L/float64(n)+float64(p%7)*.37, L)
		back := i%2 == 1
		if back {
			s = L - s
		}
		x, y, dx, dy := path.at(s)
		if back {
			dx, dy = -dx, -dy
		}
		items = append(items, colonyDrawItem{x, y, x + y + .03, kind, 1, r24tDir(dx, dy), -1})
	}
	if total := l.cart(); total > 0 {
		n := min(r24tCartMax, int(math.Ceil(total/r24tCartUnit)))
		used := 0
		for gi, v := range l.Cart {
			if v <= 0 || gi >= len(ps.cart) || ps.cart[gi] == nil || used >= r24tCartMax {
				continue
			}
			k := min(r24tCartMax-used, max(1, int(math.Round(float64(n)*v/total))))
			for i := 0; i < k; i++ {
				move(ps.cart[gi], -11, i, k, .34)
			}
			used += k
		}
	}
	if l.Ship > 0 && ps.ship != nil {
		n := min(r24tShipMax, int(math.Ceil(l.Ship/r24tShipUnit)))
		for i := 0; i < n; i++ {
			move(ps.ship, -12, i, n, .26)
		}
	}
	return items
}
