package main

import (
	"math"
	"sort"
	"strings"
)

const (
	r24cGateRoad = iota
	r24cGateSea
	r24cGateAir
)

type r24cRef struct{ P, R int }

type r24cGate struct {
	Kind   int
	X, Y   int
	DX, DY float64
	To     []r24cRef
	Dock   bool
}

var r24cGateGoods = [3]float64{90, 160, 60}
var r24cGateLabour = [3]float64{60, 15, 40}
var r24cGoodsPrice = [4]float64{1, 1.4, 3, 2.5}
var r24cGoodsNames = [4]string{"식량", "광석", "합금", "소비재"}

func (gx *Galaxy) r24cRegionWord() string {
	if gx.isContinent() {
		return "영지"
	}
	return "구역"
}

func (gx *Galaxy) r24cRegionName(q r24cRef) string {
	if q.P < 0 || q.P >= len(gx.Planets) || q.R < 0 || q.R >= len(gx.Planets[q.P].Regions) {
		return ""
	}
	return gx.Planets[q.P].Regions[q.R].Name
}

func (gx *Galaxy) r24cCoastal(p, r int) bool {
	if p < 0 || p >= len(gx.Planets) || r < 0 || r >= len(gx.Planets[p].Regions) {
		return false
	}
	if gx.isContinent() {
		return p < len(gx.Continent.Terrain) && gx.Continent.Terrain[p].Coastal
	}
	env := gx.Planets[p].Env
	if env == "e_ocean" || strings.Contains(env, "rainward") {
		return true
	}
	if env == "e_desert" || env == "e_forge" || env == "e_mining" || env == "e_hulk" {
		return false
	}
	g := gx.Planets[p].Regions[r]
	return g.X*g.X+g.Y*g.Y >= .2
}

func (gx *Galaxy) r24cLandNeighbours(p, r int) []r24cRef {
	var out []r24cRef
	if gx.isContinent() {
		for _, j := range gx.Continent.Regions[p].Adj {
			out = append(out, r24cRef{j, 0})
		}
		return out
	}
	for _, j := range gx.Planets[p].Regions[r].Adj {
		if j >= 0 && j < len(gx.Planets[p].Regions) && j != r {
			out = append(out, r24cRef{p, j})
		}
	}
	return out
}

func (gx *Galaxy) r24cSeaNeighbours(p, r int) []r24cRef {
	if !gx.r24cCoastal(p, r) {
		return nil
	}
	var out []r24cRef
	if gx.isContinent() {
		w := gx.Continent
		seen := map[int]bool{}
		for _, j := range w.Terrain[p].Sea {
			if !seen[j] {
				seen[j] = true
				out = append(out, r24cRef{j, 0})
			}
		}
		for _, j := range w.Regions[p].Adj {
			if !seen[j] && w.Terrain[j].Coastal {
				seen[j] = true
				out = append(out, r24cRef{j, 0})
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].P < out[j].P })
		return out
	}
	for j := range gx.Planets[p].Regions {
		if j != r && gx.r24cCoastal(p, j) {
			out = append(out, r24cRef{p, j})
		}
	}
	return out
}

func (gx *Galaxy) r24cAirNeighbours(p, r int) []r24cRef {
	if gx.isContinent() {
		return nil
	}
	var out []r24cRef
	for j := range gx.Planets[p].Regions {
		if j != r {
			out = append(out, r24cRef{p, j})
		}
	}
	return out
}

func r24cTileDir(dx, dy float64) (float64, float64) {
	tx, ty := dx+dy, dy-dx
	l := math.Hypot(tx, ty)
	if l < 1e-9 {
		return 0, 1
	}
	return tx / l, ty / l
}

func (gx *Galaxy) r24cDirection(p, r int, to r24cRef) (float64, float64) {
	if gx.isContinent() {
		a, b := gx.Continent.Regions[p], gx.Continent.Regions[to.P]
		return r24cTileDir((b.X-a.X)*continentWidth, (b.Y-a.Y)*continentHeight)
	}
	a, b := gx.Planets[p].Regions[r], gx.Planets[p].Regions[to.R]
	return r24cTileDir(b.X-a.X, b.Y-a.Y)
}

func (gx *Galaxy) r24cSeaDirection(p, r int) (float64, float64) {
	if gx.isContinent() {
		w := gx.Continent
		g := w.Regions[p]
		cx, cy := int(g.X*float64(w.Width)), int(g.Y*float64(w.Height))
		sx, sy := 0.0, 0.0
		for y := cy - 14; y <= cy+14; y++ {
			for x := cx - 14; x <= cx+14; x++ {
				if x < 0 || y < 0 || x >= w.Width || y >= w.Height || w.Cells[y*w.Width+x] >= 0 {
					continue
				}
				d := math.Hypot(float64(x-cx), float64(y-cy))
				if d > 0 {
					sx += float64(x-cx) / (d * d)
					sy += float64(y-cy) / (d * d)
				}
			}
		}
		if math.Hypot(sx, sy) < 1e-6 && len(w.Terrain[p].Sea) > 0 {
			return gx.r24cDirection(p, r, r24cRef{w.Terrain[p].Sea[0], 0})
		}
		return r24cTileDir(sx, sy)
	}
	g := gx.Planets[p].Regions[r]
	if math.Hypot(g.X, g.Y) < 1e-6 {
		return r24cTileDir(0, 1)
	}
	return r24cTileDir(g.X, g.Y)
}

func r24cEdgeTile(n int, dx, dy float64) (int, int) {
	m := math.Max(math.Abs(dx), math.Abs(dy))
	h := float64(n) / 2
	return clampi(int(math.Floor(h+dx/m*h)), 0, n-1), clampi(int(math.Floor(h+dy/m*h)), 0, n-1)
}

func (gx *Galaxy) r24cBuildGates(p, r int, c *ColonyCity) []r24cGate {
	if c == nil || c.Size < 4 || p < 0 || p >= len(gx.Planets) || r < 0 || r >= len(gx.Planets[p].Regions) {
		return nil
	}
	var gates []r24cGate
	place := func(kind int, dx, dy float64, to []r24cRef) {
		base := math.Atan2(dy, dx)
		for try := 0; try < 44; try++ {
			a := base + float64((try+1)/2)*.145*float64(1-2*(try%2))
			vx, vy := math.Cos(a), math.Sin(a)
			x, y := r24cEdgeTile(c.Size, vx, vy)
			i := y*c.Size + x
			if i < len(c.Terrain) && c.Terrain[i] == 2 {
				continue
			}
			ok := true
			for _, g := range gates {
				if g.X >= 0 && max(abs(g.X-x), abs(g.Y-y)) < 2 {
					ok = false
				}
			}
			if ok {
				gates = append(gates, r24cGate{Kind: kind, X: x, Y: y, DX: vx, DY: vy, To: to})
				return
			}
		}
	}
	for _, q := range gx.r24cLandNeighbours(p, r) {
		dx, dy := gx.r24cDirection(p, r, q)
		place(r24cGateRoad, dx, dy, []r24cRef{q})
	}
	if sea := gx.r24cSeaNeighbours(p, r); len(sea) > 0 {
		dx, dy := gx.r24cSeaDirection(p, r)
		place(r24cGateSea, dx, dy, sea)
		if n := len(gates); n > 0 && gates[n-1].Kind == r24cGateSea && gx.isContinent() {
			gates[n-1].Dock = true
		}
	}
	if air := gx.r24cAirNeighbours(p, r); len(air) > 0 {
		gates = append(gates, r24cGate{Kind: r24cGateAir, X: -1, Y: -1, To: air})
	}
	return gates
}

func (gx *Galaxy) r24cGates(p, r int) []r24cGate {
	c := gx.colonyCity(p, r)
	if c == nil {
		return nil
	}
	if !c.gatesReady {
		c.gates = gx.r24cBuildGates(p, r, c)
		c.gatesReady = true
		gx.r24tShore(p, r, c)
	}
	return c.gates
}

func r24cGateTile(c *ColonyCity, x, y int) bool {
	for _, g := range c.gates {
		if g.X == x && g.Y == y && !g.Dock {
			return true
		}
	}
	return false
}

func r24cGateOpen(c *ColonyCity, g r24cGate) bool {
	if c == nil {
		return false
	}
	if g.Kind == r24cGateAir {
		return colonyCityCount(c, cbSpaceport) > 0
	}
	if g.Dock {
		return colonyCityCount(c, cbHarbor) > 0
	}
	i := colonyTileIndex(c, g.X, g.Y)
	if i < 0 || i >= len(c.Connected) {
		return false
	}
	t := c.Tiles[i]
	return t.Kind == cbRoad && t.Work <= 0 && t.Damage < 1 && c.Connected[i]
}

func r24cGateTo(gates []r24cGate, kind int, q r24cRef) int {
	for i, g := range gates {
		if g.Kind != kind {
			continue
		}
		for _, t := range g.To {
			if t == q {
				return i
			}
		}
	}
	return -1
}

func (gx *Galaxy) r24cFriendly(a, b r24cRef) bool {
	ca, cb := gx.colonyCity(a.P, a.R), gx.colonyCity(b.P, b.R)
	if ca == nil || cb == nil {
		return false
	}
	oa, ob := gx.Planets[a.P].Regions[a.R].Owner, gx.Planets[b.P].Regions[b.R].Owner
	if oa < 0 || ob < 0 || oa >= len(gx.Fac) || ob >= len(gx.Fac) || !gx.Fac[oa].Alive || !gx.Fac[ob].Alive {
		return false
	}
	return oa == ob || gx.colonyRelation(oa, ob) >= 1
}

func (gx *Galaxy) r24cLinkState(a r24cRef, gi int, b r24cRef) int {
	ga := gx.r24cGates(a.P, a.R)
	if gi < 0 || gi >= len(ga) {
		return 3
	}
	if !gx.r24cFriendly(a, b) {
		return 3
	}
	if !r24cGateOpen(gx.colonyCity(a.P, a.R), ga[gi]) {
		return 1
	}
	gb := gx.r24cGates(b.P, b.R)
	j := r24cGateTo(gb, ga[gi].Kind, a)
	if j < 0 || !r24cGateOpen(gx.colonyCity(b.P, b.R), gb[j]) {
		return 2
	}
	return 0
}

func r24cExch(c *ColonyCity) *ColonyExchange {
	if c.Exch == nil {
		c.Exch = &ColonyExchange{}
	}
	return c.Exch
}

func r24cCommute(c *ColonyCity) (in, out float64) {
	if c == nil || c.Exch == nil {
		return 0, 0
	}
	return c.Exch.CommuteIn, c.Exch.CommuteOut
}

func r24cStock(c *ColonyCity, k int) *float64 {
	switch k {
	case 0:
		return &c.Food
	case 1:
		return &c.Ore
	case 2:
		return &c.Alloys
	}
	return &c.Goods
}

func r24cLevels(c *ColonyCity, k int) (low, high float64) {
	need := 20.0
	switch k {
	case 0:
		need = c.Population * .14
	case 1:
		need = colonyCityCount(c, cbFactory) * 10
	case 3:
		need = c.Population*.035 + colonyCityCount(c, cbMarket)*5
	}
	return need*2 + 30, need*4 + 60
}

func (gx *Galaxy) r24cExchange() {
	if gx.Colony == nil {
		return
	}
	type node struct {
		q            r24cRef
		c            *ColonyCity
		goods, crowd []float64
	}
	var nodes []*node
	index := map[r24cRef]*node{}
	for p := range gx.Planets {
		for r := range gx.Planets[p].Regions {
			c := gx.Planets[p].Regions[r].City
			o := gx.Planets[p].Regions[r].Owner
			if c == nil {
				continue
			}
			if c.Exch != nil {
				*c.Exch = ColonyExchange{}
			}
			if o < 0 || o >= len(gx.Fac) || !gx.Fac[o].Alive {
				continue
			}
			gates := gx.r24cGates(p, r)
			n := &node{q: r24cRef{p, r}, c: c, goods: make([]float64, len(gates)), crowd: make([]float64, len(gates))}
			mul := (1 + .25*float64(gx.Colony.Factions[o].Tech[1])) * (1 + gx.r24cMods(p, r).Trade)
			for i, g := range gates {
				n.goods[i], n.crowd[i] = r24cGateGoods[g.Kind]*mul, r24cGateLabour[g.Kind]*mul
			}
			nodes = append(nodes, n)
			index[n.q] = n
		}
	}
	used := func(n *node, gi int, amount float64) {
		e := r24cExch(n.c)
		if len(e.Gate) != len(n.goods) {
			e.Gate = make([]float64, len(n.goods))
		}
		e.Gate[gi] += amount
	}
	for _, a := range nodes {
		ga := gx.r24cGates(a.q.P, a.q.R)
		for gi, g := range ga {
			for _, to := range g.To {
				b := index[to]
				if b == nil || to.P < a.q.P || to.P == a.q.P && to.R <= a.q.R {
					continue
				}
				if gx.r24cLinkState(a.q, gi, to) != 0 {
					continue
				}
				gj := r24cGateTo(gx.r24cGates(to.P, to.R), g.Kind, a.q)
				oa, ob := gx.Planets[a.q.P].Regions[a.q.R].Owner, gx.Planets[to.P].Regions[to.R].Owner

				for k := 0; k < 4; k++ {
					s, d, si, di := a, b, gi, gj
					for pass := 0; pass < 2; pass++ {
						if pass == 1 {
							s, d, si, di = b, a, gj, gi
						}
						_, high := r24cLevels(s.c, k)
						low, dhigh := r24cLevels(d.c, k)
						ss, ds := r24cStock(s.c, k), r24cStock(d.c, k)
						if *ss <= high || *ds >= low {
							continue
						}
						qty := math.Min(math.Min(*ss-high, (low+dhigh)/2-*ds), math.Min(s.goods[si], d.goods[di]))
						so, do := oa, ob
						if pass == 1 {
							so, do = ob, oa
						}
						if so != do {
							qty = math.Min(qty, gx.Colony.Factions[do].Treasury/r24cGoodsPrice[k])
						}
						if qty < 1 {
							continue
						}
						*ss -= qty
						*ds += qty
						s.goods[si] -= qty
						d.goods[di] -= qty
						r24cExch(s.c).Out[k] += qty
						r24cExch(d.c).In[k] += qty
						used(s, si, qty)
						used(d, di, qty)
						if so != do {
							money := qty * r24cGoodsPrice[k]
							gx.Colony.Factions[do].Treasury -= money
							gx.Colony.Factions[so].Treasury += money
							gx.Colony.Factions[do].LastExpense += money
							gx.Colony.Factions[so].LastIncome += money
							s.c.BusinessIncome += money
							s.c.Income += money
							d.c.Expense += money
						}
						break
					}
				}

				for pass := 0; pass < 2; pass++ {
					s, d, si, di := a, b, gi, gj
					if pass == 1 {
						s, d, si, di = b, a, gj, gi
					}
					se, de := r24cExch(s.c), r24cExch(d.c)
					spare := s.c.Population*.6 - s.c.Jobs - se.CommuteOut + se.CommuteIn
					vacant := d.c.Jobs - d.c.Population*.6 - de.CommuteIn + de.CommuteOut
					n := math.Min(math.Min(spare, vacant), math.Min(s.crowd[si], d.crowd[di]))
					if n >= 1 {
						se.CommuteOut += n
						de.CommuteIn += n
						s.crowd[si] -= n
						d.crowd[di] -= n
						used(s, si, n)
						used(d, di, n)
					}

					push := math.Max(s.c.Population-s.c.Capacity*.92, math.Max(0, spare-n)*.25)
					room := (d.c.Capacity*.85 - d.c.Population) * .5
					if d.c.Happiness < s.c.Happiness-5 {
						room = 0
					}
					mig := math.Min(math.Min(push, room), math.Min(s.c.Population*.03, r24cGateLabour[g.Kind]*.25))
					if mig >= 1 {
						s.c.Population -= mig
						d.c.Population += mig
						se.MigrOut += mig
						de.MigrIn += mig
						used(s, si, mig)
						used(d, di, mig)
					}
				}
			}
		}
	}

	for _, n := range nodes {
		if e := n.c.Exch; e != nil && len(e.Gate) == 0 && e.CommuteIn == 0 && e.CommuteOut == 0 {
			n.c.Exch = nil
		}
	}
}

func (gx *Galaxy) r24cAIGate(f, p, r int) bool {
	c := gx.colonyCity(p, r)
	if c == nil || len(c.Connected) != len(c.Tiles) {
		return false
	}
	me := r24cRef{p, r}
	for _, g := range gx.r24cGates(p, r) {
		if g.Kind == r24cGateAir || g.Dock || r24cGateOpen(c, g) {
			continue
		}
		want := false
		for _, to := range g.To {
			if gx.r24cFriendly(me, to) {
				want = true
			}
		}
		gi := colonyTileIndex(c, g.X, g.Y)
		if !want || gi < 0 || c.Tiles[gi].Kind != cbEmpty && c.Tiles[gi].Kind != cbRoad {
			continue
		}

		prev := make([]int, len(c.Tiles))
		for i := range prev {
			prev[i] = -2
		}
		var q []int
		for i, t := range c.Tiles {
			if c.Connected[i] && (t.Kind == cbRoad || i == (c.Size/2)*c.Size+c.Size/2) {
				prev[i] = -1
				q = append(q, i)
			}
		}
		for h := 0; h < len(q) && prev[gi] == -2; h++ {
			x, y := q[h]%c.Size, q[h]/c.Size
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				j := colonyTileIndex(c, x+d[0], y+d[1])
				if j < 0 || prev[j] != -2 || c.Terrain[j] == 2 || c.Tiles[j].Kind != cbEmpty && c.Tiles[j].Kind != cbRoad {
					continue
				}
				prev[j] = q[h]
				q = append(q, j)
			}
		}
		if prev[gi] == -2 {
			continue
		}
		var path []int
		for i := gi; i >= 0 && prev[i] != -1; i = prev[i] {
			path = append(path, i)
		}
		built := 0
		for k := len(path) - 1; k >= 0 && built < 4; k-- {
			i := path[k]
			if c.Tiles[i].Kind == cbRoad {
				continue
			}
			if gx.colonyBuild(f, p, r, i%c.Size, i/c.Size, cbRoad) != nil {
				break
			}
			built++
		}
		if built > 0 {
			return true
		}
	}
	return false
}
