package main

import (
	"fmt"
	"math"
	"sort"
)

func init() {

	colonyBuildDefs = append(colonyBuildDefs, ColonyBuildDef{cbHarbor, "군항", "판타지 대륙 캠페인의 해안 영지에만 짓는 교역선·수송선 부두입니다.", 380, 5, BDock, 0})
	colonyModelKinds[cbHarbor] = BDock
}

func colonyGreatKind(kind int) bool { return kind >= cbMegaTower && kind != cbHarbor }

func r24tFantasySF(f *SFFaction) bool {
	return f != nil && (v22FantasyFaction(f) || f.Key == "hellhost")
}

type r24tLog struct {
	Cart   []float64 `json:",omitempty"`
	Ship   float64   `json:",omitempty"`
	CartTo []int     `json:",omitempty"`
	ShipTo []int     `json:",omitempty"`
}

func (l *r24tLog) cart() float64 {
	if l == nil {
		return 0
	}
	s := 0.0
	for _, v := range l.Cart {
		s += v
	}
	return s
}

func (gx *Galaxy) r24tSeaWater(p, r int, c *ColonyCity) []bool {
	sea := make([]bool, len(c.Tiles))
	var q []int
	for _, g := range gx.r24cGates(p, r) {
		if g.Kind != r24cGateSea {
			continue
		}
		if i := colonyTileIndex(c, g.X, g.Y); i >= 0 && !sea[i] {
			sea[i] = true
			q = append(q, i)
		}
	}
	for h := 0; h < len(q); h++ {
		x, y := q[h]%c.Size, q[h]/c.Size
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			j := colonyTileIndex(c, x+d[0], y+d[1])
			if j >= 0 && j < len(c.Terrain) && !sea[j] && c.Terrain[j] == 1 {
				sea[j] = true
				q = append(q, j)
			}
		}
	}
	return sea
}

func r24tHarbourSite(c *ColonyCity, sea []bool, x, y int) bool {
	i := colonyTileIndex(c, x, y)
	if i < 0 || i >= len(c.Terrain) || c.Terrain[i] != 0 || sea[i] {
		return false
	}
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		if j := colonyTileIndex(c, x+d[0], y+d[1]); j >= 0 && sea[j] {
			return true
		}
	}
	return false
}

func (gx *Galaxy) r24tCanBuild(p, r, x, y, kind int) error {
	if kind != cbHarbor {
		return nil
	}
	if !gx.isContinent() {
		return fmt.Errorf("올바른 건물을 선택하세요.")
	}
	if !gx.r24cCoastal(p, r) {
		return fmt.Errorf("항구는 해안 영지에만 지을 수 있습니다.")
	}
	c := gx.colonyCity(p, r)
	if c == nil || !r24tHarbourSite(c, gx.r24tSeaWater(p, r, c), x, y) {
		return fmt.Errorf("항구는 바다로 이어진 물가의 땅에 지어야 합니다.")
	}
	return nil
}

func (gx *Galaxy) r24tShore(p, r int, c *ColonyCity) {
	if !gx.isContinent() || c == nil || c.Size != colonySide || len(c.Terrain) != len(c.Tiles) {
		return
	}
	var sea *r24cGate
	for i := range c.gates {
		if c.gates[i].Kind == r24cGateSea {
			sea = &c.gates[i]
		}
	}
	if sea == nil {
		return
	}
	n := c.Size

	vertical := sea.X == 0 || sea.X == n-1
	if (sea.Y == 0 || sea.Y == n-1) && (!vertical || math.Abs(sea.DY) > math.Abs(sea.DX)) {
		vertical = false
	}
	changed := false
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var depth, side int
			if vertical {
				depth, side = x, abs(y-sea.Y)
				if sea.X == n-1 {
					depth = n - 1 - x
				}
			} else {
				depth, side = y, abs(x-sea.X)
				if sea.Y == n-1 {
					depth = n - 1 - y
				}
			}
			if !(depth <= 1 && side <= 7 || depth == 2 && side <= 3) {
				continue
			}
			i := y*n + x
			if c.Terrain[i] != 0 || c.Tiles[i].Kind != cbEmpty {
				continue
			}
			keep := false
			for _, g := range c.gates {
				if g.Kind == r24cGateRoad && max(abs(g.X-x), abs(g.Y-y)) <= 1 {
					keep = true
				}
			}
			if !keep {
				c.Terrain[i] = 1
				changed = true
			}
		}
	}
	if changed {
		c.Revision++
	}
}

type r24tNode struct {
	p, owner    int
	c           *ColonyCity
	left        float64
	hops, limit int
}

func (gx *Galaxy) r24tTrade() {
	for p := range gx.Planets {
		for r := range gx.Planets[p].Regions {
			if c := gx.Planets[p].Regions[r].City; c != nil {
				c.Caravan = nil
			}
		}
	}
	gx.r24tTradeNet(false)
	gx.r24tTradeNet(true)
}

func (gx *Galaxy) r24tBlocked(f, p int) bool {
	for _, reg := range gx.Planets[p].Regions {
		if reg.Owner >= 0 && gx.colonyRelation(f, reg.Owner) < 0 && colonyCityCount(reg.City, cbDefense) >= 1 {
			return true
		}
	}
	return false
}

func (gx *Galaxy) r24tLandRoutes(f, from int) (dist, out, in []int) {
	n := len(gx.Planets)
	dist, out, in = make([]int, n), make([]int, n), make([]int, n)
	via := make([]int, n)
	for i := range dist {
		dist[i], out[i], in[i], via[i] = -1, -1, -1, -1
	}
	gates := gx.r24cGates(from, 0)
	cf := gx.colonyCity(from, 0)
	near := make([]int, n)
	for i := range near {
		near[i] = -1
	}
	near[from] = 0
	var q []int
	for gi, g := range gates {
		if g.Kind != r24cGateRoad || len(g.To) == 0 || !r24cGateOpen(cf, g) {
			continue
		}
		j := g.To[0].P
		if j < 0 || j >= n || near[j] >= 0 {
			continue
		}
		near[j], via[j] = 1, gi
		if !gx.r24tBlocked(f, j) {
			q = append(q, j)
		}
	}
	for h := 0; h < len(q); h++ {
		for _, j := range gx.Continent.Regions[q[h]].Adj {
			if j < 0 || j >= n || near[j] >= 0 {
				continue
			}
			near[j], via[j] = near[q[h]]+1, via[q[h]]
			if !gx.r24tBlocked(f, j) {
				q = append(q, j)
			}
		}
	}
	for b := 0; b < n; b++ {
		cb := gx.colonyCity(b, 0)
		if b == from || cb == nil {
			continue
		}
		for gi, g := range gx.r24cGates(b, 0) {
			if g.Kind != r24cGateRoad || len(g.To) == 0 || !r24cGateOpen(cb, g) {
				continue
			}
			k := g.To[0].P
			d, o := -1, -1
			if k == from {
				if near[b] == 1 && via[b] >= 0 && gates[via[b]].To[0].P == b {
					d, o = 1, via[b]
				}
			} else if k >= 0 && k < n && near[k] >= 1 && !gx.r24tBlocked(f, k) {
				d, o = near[k]+1, via[k]
			}
			if d > 0 && (dist[b] < 0 || d < dist[b]) {
				dist[b], out[b], in[b] = d, o, gi
			}
		}
	}
	return
}

func (gx *Galaxy) r24tSeaRoutes(f, from int) []int {
	n := len(gx.Planets)
	dist := make([]int, n)
	for i := range dist {
		dist[i] = -1
	}
	if !gx.r24cCoastal(from, 0) {
		return dist
	}
	dist[from] = 0
	q := []int{from}
	for h := 0; h < len(q); h++ {
		for _, t := range gx.r24cSeaNeighbours(q[h], 0) {
			j := t.P
			if j < 0 || j >= n || dist[j] >= 0 {
				continue
			}
			dist[j] = dist[q[h]] + 1
			if !gx.r24tBlocked(f, j) {
				q = append(q, j)
			}
		}
	}
	return dist
}

func r24tSeaGate(gates []r24cGate) int {
	for i, g := range gates {
		if g.Kind == r24cGateSea {
			return i
		}
	}
	return -1
}

func r24tAddTo(list []int, p int) []int {
	for _, q := range list {
		if q == p {
			return list
		}
	}
	return append(list, p)
}

func (gx *Galaxy) r24tTradeNet(sea bool) {
	kind := cbSpaceport
	if sea {
		kind = cbHarbor
	}
	var nodes []r24tNode
	for p := range gx.Planets {
		reg := gx.Planets[p].Regions[0]
		if reg.Owner < 0 || reg.Owner >= len(gx.Fac) || !gx.Fac[reg.Owner].Alive || reg.City == nil {
			continue
		}
		c := reg.City
		count := colonyCityCount(c, kind)
		if count <= 0 || sea && !gx.r24cCoastal(p, 0) {
			continue
		}
		hops, limit, add, mul := gx.r24cTradeProfile(p, reg.Owner)
		base := (60 + float64(gx.Colony.Factions[reg.Owner].Tech[1])*25 + colonyCityCount(c, cbOrbitalLift)*80) * count
		if !sea {
			base *= math.Max(.35, 1-c.Traffic/140)
		}
		nodes = append(nodes, r24tNode{p: p, owner: reg.Owner, c: c, left: (base*(1+gx.colonyOrbitLevel(p, reg.Owner, 2)) + add) * mul, hops: hops, limit: limit})
	}
	type pair struct{ i, j, d, gi, gj int }
	var pairs []pair
	for i := range nodes {
		a := nodes[i]
		var dist, out, in []int
		if sea {
			dist = gx.r24tSeaRoutes(a.owner, a.p)
		} else {
			dist, out, in = gx.r24tLandRoutes(a.owner, a.p)
		}
		for j := i + 1; j < len(nodes); j++ {
			b := nodes[j]
			if a.p == b.p || gx.colonyRelation(a.owner, b.owner) < 1 {
				continue
			}
			d := dist[b.p]
			if d < 1 || d > max(a.hops, b.hops) {
				continue
			}
			pr := pair{i, j, d, -1, -1}
			if sea {
				pr.gi, pr.gj = r24tSeaGate(gx.r24cGates(a.p, 0)), r24tSeaGate(gx.r24cGates(b.p, 0))
			} else {
				pr.gi, pr.gj = out[b.p], in[b.p]
			}
			pairs = append(pairs, pr)
		}
	}
	sort.SliceStable(pairs, func(x, y int) bool { return pairs[x].d < pairs[y].d })
	partners := map[int]map[int]bool{}
	slot := func(q r24tNode, other int) bool {
		m := partners[q.p]
		return q.limit >= r24cUnlimited || m[other] || len(m) < q.limit
	}
	logOf := func(c *ColonyCity) *r24tLog {
		if c.Caravan == nil {
			c.Caravan = &r24tLog{}
		}
		return c.Caravan
	}
	for _, pr := range pairs {
		a, b := &nodes[pr.i], &nodes[pr.j]
		if a.left < 1 || b.left < 1 || !slot(*a, b.p) || !slot(*b, a.p) {
			continue
		}
		moved := 0.0
		for k := 0; k < 4; k++ {
			seller, buyer := a, b
			ss, bs := r24cStock(seller.c, k), r24cStock(buyer.c, k)
			if *bs > *ss {
				seller, buyer, ss, bs = b, a, bs, ss
			}
			if *ss < 150 || *bs > 95 {
				continue
			}
			qty := math.Min(math.Min(*ss-120, 110-*bs), math.Min(a.left, b.left))
			price := r24cGoodsPrice[k]
			if buyer.owner != seller.owner {
				qty = math.Min(qty, gx.Colony.Factions[buyer.owner].Treasury/price)
			}
			if qty < 1 {
				continue
			}
			*ss -= qty
			*bs += qty
			a.left -= qty
			b.left -= qty
			moved += qty
			if buyer.owner != seller.owner {
				money := qty * price
				gx.Colony.Factions[buyer.owner].Treasury -= money
				gx.Colony.Factions[seller.owner].Treasury += money
				gx.Colony.Factions[buyer.owner].LastExpense += money
				gx.Colony.Factions[seller.owner].LastIncome += money
				seller.c.BusinessIncome += money
				seller.c.Income += money
				buyer.c.Expense += money
			}
		}
		if moved <= 0 {
			continue
		}
		for _, e := range []struct {
			n     *r24tNode
			other int
			gate  int
		}{{a, b.p, pr.gi}, {b, a.p, pr.gj}} {
			if partners[e.n.p] == nil {
				partners[e.n.p] = map[int]bool{}
			}
			partners[e.n.p][e.other] = true
			l := logOf(e.n.c)
			if sea {
				l.Ship += moved
				l.ShipTo = r24tAddTo(l.ShipTo, e.other)
				continue
			}
			l.CartTo = r24tAddTo(l.CartTo, e.other)
			if n := len(gx.r24cGates(e.n.p, 0)); len(l.Cart) != n {
				l.Cart = append(l.Cart, make([]float64, max(0, n-len(l.Cart)))...)[:n]
			}
			if e.gate >= 0 && e.gate < len(l.Cart) {
				l.Cart[e.gate] += moved
			}
		}
	}
}

func (gx *Galaxy) r24tAIPriorities(f, p, r int, pri []int) []int {
	if !gx.isContinent() {
		return pri
	}
	c := gx.colonyCity(p, r)
	a := &gx.Colony.Factions[f]
	if c == nil {
		return pri
	}
	if colonyBuilt(c, cbSpaceport) == 0 && a.Treasury > 900 {
		pri = append(pri, cbSpaceport)
	}
	if gx.r24cCoastal(p, r) && colonyBuilt(c, cbHarbor) == 0 && a.Treasury > 1400 && c.Population >= 130 {
		pri = append([]int{cbHarbor}, pri...)
	} else if colonyBuilt(c, cbHarbor) == 1 && a.Treasury > 6000 && c.Population >= 400 {
		pri = append(pri, cbHarbor)
	}
	return pri
}

func (gx *Galaxy) r24tAIRoads(f int) {
	if !gx.isContinent() {
		return
	}
	for p := range gx.Planets {
		if gx.Turn%2 == (f+p+1)%2 {
			gx.r24tAICity(f, p)
		}
	}
}

func (gx *Galaxy) r24tAICity(f, p int) {
	a := &gx.Colony.Factions[f]
	reg := gx.Planets[p].Regions[0]
	c := reg.City
	if reg.Owner != f || c == nil || a.Treasury < 400 || len(c.Connected) != len(c.Tiles) {
		return
	}

	if gx.r24cCoastal(p, 0) && colonyBuilt(c, cbHarbor) == 0 && a.Treasury >= 1400 {
		sea := gx.r24tSeaWater(p, 0, c)
		target := make([]bool, len(c.Tiles))
		ready, any := false, false
		for i := range c.Tiles {
			x, y := i%c.Size, i/c.Size
			if c.Tiles[i].Kind != cbEmpty || !r24tHarbourSite(c, sea, x, y) {
				continue
			}
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				j := colonyTileIndex(c, x+d[0], y+d[1])
				if j < 0 || j >= len(c.Terrain) || sea[j] || c.Terrain[j] == 2 {
					continue
				}
				if c.Connected[j] && (c.Tiles[j].Kind == cbRoad || j == (c.Size/2)*c.Size+c.Size/2) {
					ready = true
				}
				if c.Tiles[j].Kind == cbEmpty && c.Terrain[j] == 0 {
					target[j], any = true, true
				}
			}
		}
		if !ready && gx.r24tAIPathTo(f, p, c, target, any) {
			return
		}
	}

	target := make([]bool, len(c.Tiles))
	any := false
	for _, g := range gx.r24cGates(p, 0) {
		if g.Kind != r24cGateRoad || len(g.To) == 0 || r24cGateOpen(c, g) {
			continue
		}
		o := gx.Planets[g.To[0].P].Regions[0].Owner
		if o >= 0 && o != f && gx.colonyRelation(f, o) < 0 {
			continue
		}
		if i := colonyTileIndex(c, g.X, g.Y); i >= 0 && (c.Tiles[i].Kind == cbEmpty || c.Tiles[i].Kind == cbRoad) {
			target[i], any = true, true
		}
	}
	gx.r24tAIPathTo(f, p, c, target, any)
}

func (gx *Galaxy) r24tAIPathTo(f, p int, c *ColonyCity, target []bool, any bool) bool {
	if !any {
		return false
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
	goal := -1
	for h := 0; h < len(q) && goal < 0; h++ {
		x, y := q[h]%c.Size, q[h]/c.Size
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			j := colonyTileIndex(c, x+d[0], y+d[1])
			if j < 0 || prev[j] != -2 || c.Terrain[j] != 0 || c.Tiles[j].Kind != cbEmpty && c.Tiles[j].Kind != cbRoad {
				continue
			}
			prev[j] = q[h]
			if target[j] {
				goal = j
				break
			}
			q = append(q, j)
		}
	}
	if goal < 0 {
		return false
	}
	var path []int
	for i := goal; i >= 0 && prev[i] != -1; i = prev[i] {
		path = append(path, i)
	}
	built := 0
	for k := len(path) - 1; k >= 0 && built < 4; k-- {
		i := path[k]
		if c.Tiles[i].Kind == cbRoad {
			continue
		}
		if gx.colonyBuild(f, p, 0, i%c.Size, i/c.Size, cbRoad) != nil {
			break
		}
		built++
	}
	return built > 0
}

func (gx *Galaxy) r24tNames(list []int) string {
	s := ""
	for i, p := range list {
		if i >= 3 {
			s += fmt.Sprintf(" 외 %d곳", len(list)-3)
			break
		}
		if i > 0 {
			s += ", "
		}
		s += gx.r24cRegionName(r24cRef{p, 0})
	}
	return s
}

func (gx *Galaxy) r24tTradeLines(p, r, hops, partners int) []string {
	c := gx.colonyCity(p, r)
	out := []string{fmt.Sprintf("교역소 교역(교역 수레·육로): %s · 동시 상대 %s", r24cHopText(hops), r24cPartnerText(partners))}
	if c != nil && c.Caravan != nil && len(c.Caravan.CartTo) > 0 {
		out = append(out, fmt.Sprintf("이번 달 교역 수레 %.0f: %s", c.Caravan.cart(), gx.r24tNames(c.Caravan.CartTo)))
	}
	if !gx.r24cCoastal(p, r) {
		return append(out, "항구 교역: 내륙 영지라 항구를 지을 수 없습니다")
	}
	out = append(out, fmt.Sprintf("항구 교역(교역선·해로): %s · 동시 상대 %s", r24cHopText(hops), r24cPartnerText(partners)))
	if c != nil && colonyCityCount(c, cbHarbor) <= 0 {
		out = append(out, "항구가 없습니다 — 바다로 이어진 물가에 항구를 지으세요")
	} else if c != nil && c.Caravan != nil && len(c.Caravan.ShipTo) > 0 {
		out = append(out, fmt.Sprintf("이번 달 교역선 %.0f: %s", c.Caravan.Ship, gx.r24tNames(c.Caravan.ShipTo)))
	}
	return out
}
