package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

func (gx *Galaxy) colonyEnsure() {
	if gx == nil || len(gx.Fac) == 0 {
		return
	}
	if gx.Colony != nil && gx.Colony.ready && gx.Colony.Version == 1 && len(gx.Colony.Factions) == len(gx.Fac) {
		return
	}
	if gx.Colony == nil {
		gx.Colony = &ColonyWorld{FreePlay: true}
	}
	w := gx.Colony
	old := w.Factions
	w.Factions = make([]ColonyFaction, len(gx.Fac))
	for i := range gx.Fac {
		if i < len(old) {
			w.Factions[i] = old[i]
		} else {
			w.Factions[i] = ColonyFaction{Treasury: 6000}
		}
		f := &w.Factions[i]
		r := f.Relations
		f.Relations = make([]int, len(gx.Fac))
		copy(f.Relations, r)
		f.Relations[i] = 2
		for j := range f.Tech {
			f.Tech[j] = clampi(f.Tech[j], 0, 3)
		}
		f.Policy = clampi(f.Policy, 0, 3)
	}
	for p := range gx.Planets {
		for r := range gx.Planets[p].Regions {
			reg := &gx.Planets[p].Regions[r]
			if reg.Owner >= 0 && reg.Owner < len(gx.Fac) && reg.City == nil {
				reg.City = gx.colonyNewCity(p, r)
			}
			if reg.City != nil {
				colonyGrow(reg.City, gx.Seed+int64(p)*100003+int64(r)*7919, colonyWaterShare(gx.Planets[p].Env))
				colonyConnect(reg.City)
				reg.City.gatesReady = false
			}
		}
	}
	w.Version = 1
	w.ready = true
}

func (gx *Galaxy) colonyCity(p, r int) *ColonyCity {
	if p < 0 || p >= len(gx.Planets) || r < 0 || r >= len(gx.Planets[p].Regions) {
		return nil
	}
	return gx.Planets[p].Regions[r].City
}

func (gx *Galaxy) colonyNewCity(p, r int) *ColonyCity {

	c := &ColonyCity{Size: colonyLegacySide, Tiles: make([]ColonyTile, colonyLegacySide*colonyLegacySide), Terrain: make([]uint8, colonyLegacySide*colonyLegacySide),
		Population: 120, Happiness: 72, Food: 220, Ore: 180, Alloys: 160, Goods: 160, Army: 12, Fleet: 3}
	rng := rand.New(rand.NewSource(gx.Seed + int64(p)*100003 + int64(r)*7919))
	env := gx.Planets[p].Env
	water := colonyWaterShare(env)
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			z := rng.Float64()
			if z < water {
				c.Terrain[y*c.Size+x] = 1
			} else if z > .91 {
				c.Terrain[y*c.Size+x] = 2
			}
			if x >= 5 && x <= 14 && y >= 5 && y <= 14 {
				c.Terrain[y*c.Size+x] = 0
			}
		}
	}
	place := func(x, y, k int) { c.Tiles[y*c.Size+x] = ColonyTile{Kind: k, Level: 1} }
	for n := 5; n <= 14; n++ {
		place(n, 9, cbRoad)
		place(n, 11, cbRoad)
		place(7, n, cbRoad)
		place(13, n, cbRoad)
	}
	place(10, 10, cbWarehouse)
	for _, b := range [][3]int{{8, 8, cbHome}, {10, 8, cbHome}, {12, 8, cbHome}, {8, 12, cbFarm}, {10, 12, cbFarm},
		{12, 12, cbMine}, {8, 10, cbFactory}, {12, 10, cbMarket}, {6, 8, cbPower}, {6, 10, cbWater},
		{6, 12, cbClinic}, {14, 8, cbSchool}, {14, 10, cbPolice}, {14, 12, cbPark}, {8, 6, cbSpaceport},
		{12, 6, cbResearch}, {6, 6, cbBarracks}} {
		place(b[0], b[1], b[2])
	}

	for n := 7; n <= 13; n++ {
		place(n, 7, cbRoad)
	}
	if gx.Planets[p].Regions[r].Capital {
		c.Population = 160
	}
	c.Capacity, c.Power, c.Water, c.Jobs = 270, 100, 120, 160
	c.PowerNeed, c.WaterNeed = c.Population*.08+37, c.Population*.18+19
	c.Services = math.Min(100, 530/math.Max(1, c.Population*2)*100)
	colonyGrow(c, gx.Seed+int64(p)*100003+int64(r)*7919, water)
	c.Revision = 0
	colonyConnect(c)
	return c
}

func colonyWaterShare(env string) float64 {
	if env == "e_ocean" || strings.Contains(env, "rainward") {
		return .36
	} else if env == "e_desert" || env == "e_forge" || env == "e_mining" || env == "e_hulk" {
		return .02
	}
	return .08
}

func colonyGrow(c *ColonyCity, seed int64, water float64) {
	if c == nil || c.Size < 1 || c.Size >= colonySide || len(c.Tiles) != c.Size*c.Size {
		return
	}
	old, pad := c.Size, (colonySide-c.Size)/2
	tiles, terrain := make([]ColonyTile, colonySide*colonySide), make([]uint8, colonySide*colonySide)
	move := func(i int) int { return (i/old+pad)*colonySide + i%old + pad }
	for y := 0; y < colonySide; y++ {
		for x := 0; x < colonySide; x++ {
			ox, oy := x-pad, y-pad
			if ox >= 0 && oy >= 0 && ox < old && oy < old {
				t := c.Tiles[oy*old+ox]
				if t.Anchor > 0 {
					t.Anchor = move(t.Anchor-1) + 1
				}
				tiles[y*colonySide+x] = t
				if oy*old+ox < len(c.Terrain) {
					terrain[y*colonySide+x] = c.Terrain[oy*old+ox]
				}
				continue
			}
			z := float64(continentNoise(uint64(seed)^0x24c0de, x, y)) / 1001
			if z < water {
				terrain[y*colonySide+x] = 1
			} else if z > .91 {
				terrain[y*colonySide+x] = 2
			}
		}
	}
	c.Size, c.Tiles, c.Terrain, c.Connected = colonySide, tiles, terrain, nil
	c.gates, c.gatesReady = nil, false
	if c.Exch != nil {
		c.Exch.Gate = nil
	}
	c.Revision++
}

func colonyTileIndex(c *ColonyCity, x, y int) int {
	if c == nil || c.Size <= 0 || x < 0 || y < 0 || x >= c.Size || y >= c.Size || len(c.Tiles) != c.Size*c.Size {
		return -1
	}
	return y*c.Size + x
}

func colonyConnect(c *ColonyCity) {
	if c == nil || c.Size < 1 || len(c.Tiles) != c.Size*c.Size {
		return
	}
	c.Connected = make([]bool, len(c.Tiles))
	center := (c.Size/2)*c.Size + c.Size/2
	if c.Tiles[center].Kind != cbWarehouse || c.Tiles[center].Work > 0 || c.Tiles[center].Damage >= 1 {
		return
	}
	q := []int{center}
	c.Connected[center] = true
	for head := 0; head < len(q); head++ {
		i := q[head]
		x, y := i%c.Size, i/c.Size
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			j := colonyTileIndex(c, x+d[0], y+d[1])
			if j < 0 || c.Connected[j] {
				continue
			}
			t := c.Tiles[j]
			if t.Kind == cbRoad && t.Work <= 0 && t.Damage < 1 {
				c.Connected[j] = true
				q = append(q, j)
			}
		}
	}

	for _, i := range q {
		x, y := i%c.Size, i/c.Size
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			j := colonyTileIndex(c, x+d[0], y+d[1])
			if j >= 0 && c.Tiles[j].Kind != cbEmpty {
				c.Connected[j] = true
			}
		}
	}
	r24cConnectWide(c)
}

func colonyCityCount(c *ColonyCity, kind int) float64 {
	if c == nil {
		return 0
	}
	n := 0.0
	for i, t := range c.Tiles {
		if t.Kind == kind && t.Work <= 0 && t.Damage < 1 && i < len(c.Connected) && c.Connected[i] {
			n += float64(max(1, t.Level)) * (1 - clamp01(t.Damage))
		}
	}
	return n
}

func (gx *Galaxy) colonyOwner(f, p, r int) (*ColonyCity, error) {
	if err := gx.campaignWritable(); err != nil {
		return nil, err
	}
	gx.colonyEnsure()
	if gx.Colony == nil || f < 0 || f >= len(gx.Fac) || !gx.Fac[f].Alive {
		return nil, fmt.Errorf("활성 진영이 아닙니다.")
	}
	if gx.locked() {
		return nil, fmt.Errorf("종료된 캠페인에서는 건설할 수 없습니다.")
	}
	c := gx.colonyCity(p, r)
	if c == nil || gx.Planets[p].Regions[r].Owner != f {
		return nil, fmt.Errorf("내가 소유한 도시를 선택하세요.")
	}
	return c, nil
}

func colonyMaterialCost(kind int, cost float64) float64 {
	if kind == cbRoad || kind == cbPark || kind == cbFarm {
		return 0
	}
	if kind == cbPart {
		return 0
	}
	if r24cWide(kind) {
		return math.Min(400, math.Ceil(cost*.03))
	}
	if colonyGreatKind(kind) {
		return math.Ceil(cost * .05)
	}
	return math.Ceil(cost * .025)
}

func (gx *Galaxy) colonyBuildUnlock(f int, c *ColonyCity, kind int) error {
	a := &gx.Colony.Factions[f]
	if kind < 1 || kind >= cbCount {
		return fmt.Errorf("올바른 건물을 선택하세요.")
	}
	if colonyGreatKind(kind) {
		if c.Population < 400 || a.LastIncome <= a.LastExpense {
			return fmt.Errorf("대역사에는 인구 400 이상 도시와 흑자 재정이 필요합니다.")
		}
		switch kind {
		case cbMegaTower:
			if a.Tech[2] < 2 {
				return fmt.Errorf("도시계획 2 연구가 필요합니다.")
			}
		case cbArcology:
			if a.Tech[2] < 3 || a.Tech[0] < 3 || c.Population < 650 {
				return fmt.Errorf("산업 3·도시계획 3과 인구 650이 필요합니다.")
			}
		case cbFusion:
			if a.Tech[0] < 2 {
				return fmt.Errorf("산업 공학 2 연구가 필요합니다.")
			}
		case cbWorldFair:
			if a.Tech[2] < 2 || a.Tech[1] < 1 {
				return fmt.Errorf("도시계획 2·성간 물류 1 연구가 필요합니다.")
			}
		case cbOrbitalLift:
			if a.Tech[1] < 2 {
				return fmt.Errorf("성간 물류 2 연구가 필요합니다.")
			}
		}
	} else if colonyBuildDef(kind).Unlock > 0 && a.Tech[0]+a.Tech[1]+a.Tech[2] < colonyBuildDef(kind).Unlock {
		return fmt.Errorf("기초 연구를 먼저 완료하세요.")
	}
	return nil
}

func (gx *Galaxy) colonyCanBuild(f, p, r, x, y, kind int) error {
	c, err := gx.colonyOwner(f, p, r)
	if err != nil {
		return err
	}
	i := colonyTileIndex(c, x, y)
	if i < 0 || kind <= cbEmpty || kind >= cbCount {
		return fmt.Errorf("건설 가능한 지도 안 부지를 선택하세요.")
	}
	if kind == cbPart {
		return fmt.Errorf("올바른 건물을 선택하세요.")
	}
	gx.r24cGates(p, r)
	size := colonyFootprint(kind)
	if x+size > c.Size || y+size > c.Size {
		return fmt.Errorf("건설 가능한 지도 안 부지를 선택하세요.")
	}
	if r24cWide(kind) {
		if err := gx.r24cWideUnlock(f, p, r, c, kind); err != nil {
			return err
		}
	}
	if err := gx.r24tCanBuild(p, r, x, y, kind); err != nil {
		return err
	}
	linked := false
	for yy := y; yy < y+size; yy++ {
		for xx := x; xx < x+size; xx++ {
			j := yy*c.Size + xx
			if c.Tiles[j].Kind != cbEmpty {
				return fmt.Errorf("이미 건물이 있는 부지입니다.")
			}
			if kind != cbRoad && r24cGateTile(c, xx, yy) {
				return fmt.Errorf("외부 진출입로 자리에는 도로만 놓을 수 있습니다.")
			}
			if j < len(c.Terrain) && c.Terrain[j] != 0 && kind != cbRoad {
				return fmt.Errorf("건물은 평탄한 육지에만 건설할 수 있습니다.")
			}
			if j < len(c.Terrain) && c.Terrain[j] == 2 && kind == cbRoad {
				return fmt.Errorf("암반에는 도로를 건설할 수 없습니다.")
			}
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				k := colonyTileIndex(c, xx+d[0], yy+d[1])
				if k >= 0 && k < len(c.Connected) && c.Connected[k] && (c.Tiles[k].Kind == cbRoad || k == (c.Size/2)*c.Size+c.Size/2) {
					linked = true
				}
			}
		}
	}
	if err := gx.colonyBuildUnlock(f, c, kind); err != nil {
		return err
	}
	if !linked {
		return fmt.Errorf("중앙 창고에 연결된 도로 옆에 건설하세요.")
	}
	cost := gx.colonyCost(p, r, x, y, kind)
	if gx.Colony.Factions[f].Treasury < cost || c.Alloys < colonyMaterialCost(kind, cost) {
		return fmt.Errorf("건설 예산 또는 합금이 부족합니다.")
	}
	return nil
}

func (gx *Galaxy) colonyCost(p, r, x, y, kind int) float64 {
	c := gx.colonyCity(p, r)
	cost := colonyBuildDef(kind).Cost
	if i := colonyTileIndex(c, x, y); kind == cbRoad && i >= 0 && i < len(c.Terrain) && c.Terrain[i] == 1 {
		cost *= 3
	}
	return cost * (1 - gx.r24cMods(p, r).BuildCost)
}

func (gx *Galaxy) colonyRelation(a, b int) int {
	if a == b {
		return 2
	}
	if gx.Colony == nil || a < 0 || a >= len(gx.Colony.Factions) || b < 0 || b >= len(gx.Colony.Factions[a].Relations) {
		return 0
	}
	return gx.Colony.Factions[a].Relations[b]
}

type colonyPort struct {
	p, r, owner int
	c           *ColonyCity
}

func (gx *Galaxy) colonyPorts() []colonyPort {
	var ports []colonyPort
	for p := range gx.Planets {
		for r, reg := range gx.Planets[p].Regions {
			if reg.Owner >= 0 && reg.Owner < len(gx.Fac) && gx.Fac[reg.Owner].Alive && colonyCityCount(reg.City, cbSpaceport) > 0 {
				ports = append(ports, colonyPort{p, r, reg.Owner, reg.City})
			}
		}
	}
	return ports
}

func (gx *Galaxy) colonyTrade() {
	if gx.isContinent() {
		gx.r24tTrade()
		return
	}
	ports := gx.colonyPorts()

	remaining := make([]float64, len(ports))
	hops, limit := make([]int, len(ports)), make([]int, len(ports))
	for i, q := range ports {
		var add, mul float64
		hops[i], limit[i], add, mul = gx.r24cTradeProfile(q.p, q.owner)
		remaining[i] = (60 + float64(gx.Colony.Factions[q.owner].Tech[1])*25 + colonyCityCount(q.c, cbOrbitalLift)*80) *
			colonyCityCount(q.c, cbSpaceport) * math.Max(.35, 1-q.c.Traffic/140)
		remaining[i] = (remaining[i]*(1+gx.colonyOrbitLevel(q.p, q.owner, 2)) + add) * mul
	}

	type pair struct{ i, j, d int }
	var pairs []pair
	maps := map[[2]int][]int{}
	dist := func(f, from, to int) int {
		k := [2]int{f, from}
		if maps[k] == nil {
			maps[k] = gx.r24cHopMap(f, from)
		}
		return maps[k][to]
	}
	for i := range ports {
		for j := i + 1; j < len(ports); j++ {
			a, b := ports[i], ports[j]
			if a.p == b.p || gx.colonyRelation(a.owner, b.owner) < 1 {
				continue
			}
			d, back := dist(a.owner, a.p, b.p), dist(b.owner, b.p, a.p)
			if d < 0 || back < 0 || max(d, back) > max(hops[i], hops[j]) {
				continue
			}
			pairs = append(pairs, pair{i, j, max(d, back)})
		}
	}
	sort.SliceStable(pairs, func(x, y int) bool { return pairs[x].d < pairs[y].d })
	partners := map[[2]int]map[int]bool{}
	slot := func(q colonyPort, other, lim int) bool {
		m := partners[[2]int{q.owner, q.p}]
		return lim >= r24cUnlimited || m[other] || len(m) < lim
	}
	for _, pr := range pairs {
		i, j := pr.i, pr.j
		a, b := ports[i], ports[j]
		if remaining[i] < 1 || remaining[j] < 1 {
			continue
		}

		free := limit[i] >= r24cUnlimited || limit[j] >= r24cUnlimited
		if !free && (!slot(a, b.p, limit[i]) || !slot(b, a.p, limit[j])) {
			continue
		}
		traded := false
		for k := 0; k < 4; k++ {
			seller, buyer := a, b
			ss, bs := r24cStock(seller.c, k), r24cStock(buyer.c, k)
			if *bs > *ss {
				seller, buyer, ss, bs = b, a, bs, ss
			}
			if *ss < 150 || *bs > 95 {
				continue
			}
			qty := math.Min(math.Min(*ss-120, 110-*bs), math.Min(remaining[i], remaining[j]))
			price := r24cGoodsPrice[k]
			if buyer.owner != seller.owner {
				qty = math.Min(qty, gx.Colony.Factions[buyer.owner].Treasury/price)
			}
			if qty < 1 {
				continue
			}
			traded = true
			*ss -= qty
			*bs += qty
			remaining[i] -= qty
			remaining[j] -= qty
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
		if traded && !free {
			for _, e := range [][3]int{{a.owner, a.p, b.p}, {b.owner, b.p, a.p}} {
				k := [2]int{e[0], e[1]}
				if partners[k] == nil {
					partners[k] = map[int]bool{}
				}
				partners[k][e[2]] = true
			}
		}
	}
}

func (gx *Galaxy) colonyDiplomacy(f, other, action int) error {
	if err := gx.campaignWritable(); err != nil {
		return err
	}
	gx.colonyEnsure()
	if gx.Colony == nil || f < 0 || other < 0 || f >= len(gx.Fac) || other >= len(gx.Fac) || f == other || !gx.Fac[f].Alive || !gx.Fac[other].Alive || gx.locked() {
		return fmt.Errorf("외교할 다른 활성 진영을 선택하세요.")
	}
	for _, b := range gx.Pending {
		if b.Att == other || b.Att == f {
			return fmt.Errorf("진행 중인 방어전을 먼저 해결하세요.")
		}
	}
	if action < 0 || action > 3 {
		return fmt.Errorf("올바른 외교 행동을 선택하세요.")
	}
	value := []int{-1, 0, 1, 2}[action]
	if gx.colonyRelation(f, other) == value {
		return fmt.Errorf("이미 같은 외교 관계입니다.")
	}
	cost := []float64{0, 250, 350, 600}[action]
	if action >= 2 && gx.colonyRelation(f, other) < 0 {
		return fmt.Errorf("전쟁을 끝낸 뒤 협정을 체결하세요.")
	}
	if action == 3 && gx.Colony.Factions[f].Tech[1] < 1 {
		return fmt.Errorf("동맹에는 성간 물류 1 연구가 필요합니다.")
	}
	if gx.Colony.Factions[f].Treasury < cost {
		return fmt.Errorf("외교 예산이 부족합니다.")
	}
	gx.Colony.Factions[f].Treasury -= cost
	gx.Colony.Factions[f].Relations[other] = value
	gx.Colony.Factions[other].Relations[f] = value
	labels := []string{"전쟁", "평화", "교역 협정", "동맹"}
	gx.log(fmt.Sprintf("%s · %s: %s.", gxFacName(gx, f), gxFacName(gx, other), labels[action]))
	return nil
}

func (gx *Galaxy) colonyFleetStrength(f int) (army, fleet float64) {
	for _, pl := range gx.Planets {
		for _, r := range pl.Regions {
			if r.Owner == f && r.City != nil {
				army += r.City.Army
				fleet += r.City.Fleet
			}
		}
	}
	return
}

func (gx *Galaxy) colonyAttackNeeds(f, p, r int) (money, army, fleet float64, err error) {
	if err = gx.campaignWritable(); err != nil {
		return
	}
	gx.colonyEnsure()
	if gx.Colony == nil || f < 0 || f >= len(gx.Fac) || !gx.Fac[f].Alive || p < 0 || p >= len(gx.Planets) || r < 0 || r >= len(gx.Planets[p].Regions) || gx.locked() {
		err = fmt.Errorf("원정할 구역을 선택하세요.")
		return
	}
	if gx.Cur != nil || len(gx.Pending) > 0 {
		err = fmt.Errorf("진행 중인 전투를 먼저 해결하세요.")
		return
	}
	def := gx.Planets[p].Regions[r].Owner
	if def == f || !gx.canAttack(f, p, r) {
		err = fmt.Errorf("이웃 구역 또는 초공간 항로로 연결된 행성만 원정할 수 있습니다.")
		return
	}
	if def >= 0 && gx.colonyRelation(f, def) != -1 {
		err = fmt.Errorf("다른 진영의 구역을 정복하려면 먼저 전쟁을 선포해야 합니다.")
		return
	}
	if def < 0 {
		money, army, fleet = 700, 6, 1
	} else {
		money, army, fleet = 850, 12, 3
	}
	if gx.isContinent() && gx.continentLandAttack(f, p) {
		fleet = 0
	}
	aa, ff := gx.colonyFleetStrength(f)
	if aa < army || ff < fleet || gx.Colony.Factions[f].Treasury < money {
		err = fmt.Errorf("원정 예산과 병력·함대가 부족합니다.")
	}
	return
}

func (gx *Galaxy) colonyPrepareAttack(f, p, r int) error {
	money, army, fleet, err := gx.colonyAttackNeeds(f, p, r)
	if err != nil {
		return err
	}
	gx.Colony.Factions[f].Treasury -= money

	totalArmy, totalFleet := gx.colonyFleetStrength(f)
	for pi := range gx.Planets {
		for ri := range gx.Planets[pi].Regions {
			reg := &gx.Planets[pi].Regions[ri]
			if reg.Owner == f && reg.City != nil {
				reg.City.Army = math.Max(0, reg.City.Army-army*reg.City.Army/math.Max(1, totalArmy))
				reg.City.Fleet = math.Max(0, reg.City.Fleet-fleet*reg.City.Fleet/math.Max(1, totalFleet))
			}
		}
	}
	return nil
}

func (gx *Galaxy) colonyDefense(p, r int) float64 {
	reg := &gx.Planets[p].Regions[r]
	if reg.City == nil || reg.Owner < 0 {
		return 8 + float64(reg.Value)*2
	}
	c := reg.City
	tech := 0
	if gx.Colony != nil && reg.Owner < len(gx.Colony.Factions) {
		tech = gx.Colony.Factions[reg.Owner].Tech[0]
	}
	return (10 + c.Army*.5 + c.Fleet*1.8 + colonyCityCount(c, cbDefense)*12 + c.Population*.015 + ternF(reg.Capital, 8, 0)) * (1 + float64(tech)*.15) * (1 + gx.r24cMods(p, r).Defense)
}

func (gx *Galaxy) colonyAttackPower(f int) float64 {
	army, fleet := gx.colonyFleetStrength(f)

	bonus := 0.0
	if gx.isContinent() && army > 0 {
		for p := range gx.Planets {
			for r, reg := range gx.Planets[p].Regions {
				if reg.Owner == f && reg.City != nil && reg.City.Army > 0 {
					bonus += gx.r24cMods(p, r).Attack * reg.City.Army / army
				}
			}
		}
	}
	return (22 + math.Min(70, army)*.35 + math.Min(20, fleet)*2) * (1 + float64(gx.Colony.Factions[f].Tech[0])*.18) * (1 + bonus)
}

func (gx *Galaxy) colonyAttack(f, p, r int) (bool, error) {
	if err := gx.colonyPrepareAttack(f, p, r); err != nil {
		return false, err
	}
	def := gx.Planets[p].Regions[r].Owner
	win := true
	if def >= 0 || gx.isContinent() {
		power, defense := gx.colonyAttackPower(f), gx.colonyDefense(p, r)
		rng := rand.New(rand.NewSource(gx.Seed + int64(gx.Turn)*7919 + int64(f*1009+p*97+r*13)))
		win = power*(.85+rng.Float64()*.3) >= defense
	}
	if win {
		gx.capture(p, r, f)

	} else {
		if c := gx.colonyCity(p, r); c != nil {
			c.Army *= .82
			c.Fleet *= .9
		}
		gx.log(fmt.Sprintf("%s의 %s 원정이 실패했습니다.", gxFacName(gx, f), gx.Planets[p].Regions[r].Name))
	}
	return win, nil
}

func (gx *Galaxy) colonyAutoResolve(b GxBattle) bool {
	gx.colonyEnsure()
	if gx.Colony == nil || b.Att < 0 || b.Att >= len(gx.Fac) || b.P < 0 || b.P >= len(gx.Planets) || b.R < 0 || b.R >= len(gx.Planets[b.P].Regions) {
		return false
	}
	rng := rand.New(rand.NewSource(gx.Seed + int64(gx.Turn)*7919 + int64(b.Att*1009+b.P*97+b.R*13)))
	attackerWins := gx.colonyAttackPower(b.Att)*(.85+rng.Float64()*.3) >= gx.colonyDefense(b.P, b.R)
	if b.Defense {
		return !attackerWins
	}
	return attackerWins
}

func (gx *Galaxy) colonyOnCapture(p, r, oldOwner int) {
	if gx.Colony == nil {
		return
	}
	reg := &gx.Planets[p].Regions[r]
	if reg.City == nil {
		reg.City = gx.colonyNewCity(p, r)
		reg.City.Population = 80
		reg.City.Army, reg.City.Fleet = 3, 0
	} else if oldOwner >= 0 && oldOwner != reg.Owner {
		c := reg.City
		c.Population *= .85
		c.Happiness = math.Min(c.Happiness, 45)
		c.Army, c.Fleet = 0, 0
		for i := range c.Tiles {
			if c.Tiles[i].Kind > cbRoad && i != (c.Size/2)*c.Size+c.Size/2 {
				c.Tiles[i].Damage = math.Min(.8, c.Tiles[i].Damage+.18)
			}
		}
		c.Revision++
	}
	colonyConnect(reg.City)
	if oldOwner >= 0 && !gx.owns(oldOwner, p) {
		for i := range gx.Planets[p].Orbital {
			if gx.Planets[p].Orbital[i].Owner == oldOwner {
				gx.Planets[p].Orbital[i].Owner = reg.Owner
			}
		}
	}
}

func (gx *Galaxy) colonyBuild(f, p, r, x, y, kind int) error {
	if err := gx.colonyCanBuild(f, p, r, x, y, kind); err != nil {
		return err
	}
	c := gx.colonyCity(p, r)
	i := y*c.Size + x
	cost := gx.colonyCost(p, r, x, y, kind)
	gx.Colony.Factions[f].Treasury -= cost
	c.Alloys -= colonyMaterialCost(kind, cost)
	c.Tiles[i] = ColonyTile{Kind: kind, Level: 1, Work: colonyBuildMonths(kind)}
	for size, yy := colonyFootprint(kind), y; yy < y+size; yy++ {
		for xx := x; xx < x+size; xx++ {
			if j := yy*c.Size + xx; j != i {
				c.Tiles[j] = ColonyTile{Kind: cbPart, Level: 1, Anchor: i + 1}
			}
		}
	}
	c.Revision++
	colonyConnect(c)
	return nil
}

func (gx *Galaxy) colonyDemolish(f, p, r, x, y int) error {
	c, err := gx.colonyOwner(f, p, r)
	if err != nil {
		return err
	}
	i := colonyTileIndex(c, x, y)
	if i < 0 || c.Tiles[i].Kind == cbEmpty {
		return fmt.Errorf("철거할 건물을 선택하세요.")
	}
	if i == (c.Size/2)*c.Size+c.Size/2 && c.Tiles[i].Kind == cbWarehouse {
		return fmt.Errorf("도시 중심의 물류 창고는 철거할 수 없습니다.")
	}
	i = r24cAnchor(c, i)
	t := c.Tiles[i]
	gx.Colony.Factions[f].Treasury += colonyBuildDef(t.Kind).Cost * .2 * (1 - clamp01(t.Damage))
	c.Tiles[i] = ColonyTile{}
	for j := range c.Tiles {
		if c.Tiles[j].Kind == cbPart && c.Tiles[j].Anchor == i+1 {
			c.Tiles[j] = ColonyTile{}
		}
	}
	c.Revision++
	colonyConnect(c)
	return nil
}

func (gx *Galaxy) colonyUpgrade(f, p, r, x, y int) error {
	c, err := gx.colonyOwner(f, p, r)
	if err != nil {
		return err
	}
	i := colonyTileIndex(c, x, y)
	if i < 0 || c.Tiles[i].Kind <= cbRoad {
		return fmt.Errorf("확장할 건물을 선택하세요.")
	}
	if i == (c.Size/2)*c.Size+c.Size/2 {
		return fmt.Errorf("중앙 창고는 유지하고 추가 물류 창고를 건설하세요.")
	}
	if i = r24cAnchor(c, i); r24cWide(c.Tiles[i].Kind) || c.Tiles[i].Kind == cbPart {
		return fmt.Errorf("광역 거대 건조물은 확장할 수 없습니다. 피해는 매달 자동으로 복구됩니다.")
	}
	colonyConnect(c)
	t := &c.Tiles[i]
	if t.Work > 0 || t.Level >= 3 || !c.Connected[i] {
		return fmt.Errorf("공사를 마치고 연결된 3단계 미만 건물만 확장할 수 있습니다.")
	}
	fac := &gx.Colony.Factions[f]
	branch := 0
	if t.Kind == cbHome || t.Kind == cbMegaTower || t.Kind == cbArcology || t.Kind == cbClinic || t.Kind == cbSchool || t.Kind == cbPark {
		branch = 2
	} else if t.Kind == cbRoad || t.Kind == cbSpaceport || t.Kind == cbWarehouse || t.Kind == cbTransit || t.Kind == cbOrbitalLift {
		branch = 1
	}
	if fac.Tech[branch] < t.Level {
		return fmt.Errorf("해당 건물의 다음 단계 연구가 필요합니다.")
	}
	cost := colonyBuildDef(t.Kind).Cost * .7 * float64(t.Level)
	alloys := colonyMaterialCost(t.Kind, cost)
	if fac.Treasury < cost || c.Alloys < alloys {
		return fmt.Errorf("확장 예산 또는 합금이 부족합니다.")
	}
	fac.Treasury -= cost
	c.Alloys -= alloys
	t.Level++
	t.Work = 2
	t.Damage = 0
	c.Revision++
	return nil
}

func (gx *Galaxy) colonyPlanetCount(p, f, kind int) float64 {
	n := 0.0
	for _, r := range gx.Planets[p].Regions {
		if r.Owner == f {
			n += colonyCityCount(r.City, kind)
		}
	}
	return n
}

func (gx *Galaxy) colonyOrbitLevel(p, f, kind int) float64 {
	if gx.Colony.Factions[f].Treasury <= 0 || gx.colonyPlanetCount(p, f, cbSpaceport) <= 0 {
		return 0
	}
	for _, z := range gx.Planets[p].Orbital {
		if z.Owner == f && z.Kind == kind && z.Stage >= 3 {
			return 1
		}
	}
	return 0
}

func colonyRatio(supply, need float64) float64 {
	if need <= 0 {
		return 1
	}
	return clamp01(supply / need)
}

func (gx *Galaxy) colonyEconomy(p, r int) {
	reg := &gx.Planets[p].Regions[r]
	f := reg.Owner
	c := reg.City
	if c == nil || f < 0 || f >= len(gx.Colony.Factions) {
		return
	}
	a := &gx.Colony.Factions[f]
	colonyConnect(c)
	mod := gx.r24cMods(p, r)
	commuteIn, commuteOut := r24cCommute(c)
	c.Income, c.Expense, c.TaxIncome, c.BusinessIncome = 0, 0, 0, 0
	repairBudget := a.Treasury
	for i := range c.Tiles {
		t := &c.Tiles[i]
		if t.Kind == cbEmpty {
			continue
		}
		if t.Work > 0 && c.Connected[i] && a.Treasury > 0 {
			t.Work = math.Max(0, t.Work-1-mod.BuildSpeed)
			c.Revision++
		}
		if t.Damage > 0 && repairBudget >= 8 && c.Alloys >= 1 && c.Connected[i] {
			t.Damage = math.Max(0, t.Damage-.08)
			c.Alloys--
			c.Expense += 8
			repairBudget -= 8
			c.Revision++
		}
		c.Expense += colonyBuildDef(t.Kind).Upkeep * float64(max(1, t.Level)) * (1 - mod.Upkeep)
	}
	colonyConnect(c)
	n := make([]float64, cbCount)
	for k := range n {
		n[k] = colonyCityCount(c, k)
	}
	industry := 1 + float64(a.Tech[0])*.18
	taxMul, tradeMul, pollutionMul := 1.0, 1.0, 1.0
	switch a.Policy {
	case 1:
		industry *= 1.2
		pollutionMul = 1.3
	case 2:
		industry *= .9
		pollutionMul = .55
		c.Expense += c.Population * .025
	case 3:
		tradeMul = 1.25
		taxMul = .92
	}
	planetFusion := gx.colonyPlanetCount(p, f, cbFusion)
	planetFair := gx.colonyPlanetCount(p, f, cbWorldFair)
	habitat := gx.colonyOrbitLevel(p, f, 0)
	ring := gx.colonyOrbitLevel(p, f, 2)
	collector := gx.colonyOrbitLevel(p, f, 3)
	c.Capacity = n[cbHome]*90 + n[cbMegaTower]*420 + n[cbArcology]*720 + habitat*250
	c.Power = n[cbPower]*100 + planetFusion*220 + n[cbArcology]*70 + collector*320
	c.Water = n[cbWater]*120 + n[cbArcology]*160
	c.Jobs = n[cbFarm]*12 + n[cbMine]*14 + n[cbFactory]*28 + n[cbMarket]*24 + n[cbResearch]*16 +
		n[cbSpaceport]*20 + n[cbSchool]*12 + n[cbClinic]*12 + n[cbPolice]*10 + n[cbMegaTower]*180 + n[cbArcology]*260
	c.PowerNeed = c.Population*.08 + n[cbFactory]*12 + n[cbMine]*6 + n[cbMarket]*3 + n[cbSpaceport]*8 + n[cbResearch]*8
	c.WaterNeed = c.Population*.18 + n[cbFarm]*6 + n[cbFactory]*5 + n[cbMarket]*2
	water, power := colonyRatio(c.Water, c.WaterNeed), colonyRatio(c.Power, c.PowerNeed)
	labor := colonyRatio(c.Population*.6+commuteIn-commuteOut, c.Jobs)
	roadCapacity := n[cbRoad]*(8+float64(a.Tech[1])*2) + n[cbTransit]*160 + n[cbOrbitalLift]*200 + ring*220
	demand := c.Population*.5 + n[cbFactory]*20 + n[cbMarket]*15 + n[cbSpaceport]*24
	c.Traffic = math.Min(100, demand/math.Max(1, roadCapacity)*65)
	logistics := math.Max(.4, 1-math.Max(0, c.Traffic-55)/100)
	service := math.Min(1, (n[cbClinic]*190+n[cbPolice]*160+n[cbSchool]*180+n[cbMegaTower]*350+n[cbArcology]*600)/math.Max(1, c.Population*2)*(1+mod.Service))
	c.Services = service * 100
	c.Pollution = math.Min(100, math.Max(0, (n[cbFactory]*8+n[cbMine]*5+n[cbPower]*4-n[cbPark]*4-n[cbRecycle]*18-n[cbArcology]*8-collector*10)*pollutionMul))
	prod := industry * (1 + mod.Industry) * math.Min(water, power) * math.Max(.2, labor) * logistics
	farmMul, oreMul := 1.0, 1.0
	switch gx.Planets[p].Env {
	case "e_agri", "e_temperate", "e_zikikar":
		farmMul = 1.35
	case "e_desert", "e_ice", "e_hulk", "e_forge":
		farmMul = .8
	}
	if gx.Planets[p].Env == "e_mining" || gx.Planets[p].Env == "e_forge" {
		oreMul = 1.4
	}
	foodProduced := (n[cbFarm]*42*farmMul + n[cbArcology]*80) * prod * (1 + mod.Food)
	oreProduced := n[cbMine] * (18 + float64(reg.Value)*2) * oreMul * prod * (1 + mod.Ore)
	c.Food += foodProduced
	c.Ore += oreProduced
	factoryCycles := math.Min(n[cbFactory]*prod, math.Min(c.Ore/10, c.Food/7))
	c.Ore -= factoryCycles * 10
	c.Food -= factoryCycles * 7
	c.Alloys += factoryCycles*8 + n[cbRecycle]*2*power
	c.Goods += (factoryCycles*16 + n[cbArcology]*12*prod) * (1 + mod.Goods)
	foodNeed, goodsNeed := math.Max(1, c.Population*.14), math.Max(1, c.Population*.035)
	foodOK, goodsOK := colonyRatio(c.Food, foodNeed), colonyRatio(c.Goods, goodsNeed)
	foodUse, goodsUse := math.Min(c.Food, foodNeed), math.Min(c.Goods, goodsNeed)
	c.Food -= foodUse
	c.Goods -= goodsUse
	employed := colonyRatio(c.Jobs+commuteOut-commuteIn, c.Population*.6)
	happiness := 25 + 17*foodOK + 8*goodsOK + 12*water + 12*power + 16*service + 8*employed +
		math.Min(10, n[cbPark]*3) + math.Min(8, planetFair*4) - c.Pollution*.22 - math.Max(0, c.Traffic-65)*.2 + mod.Happy
	if a.Treasury <= 0 {
		happiness -= 12
	}
	c.Happiness = math.Max(0, math.Min(100, c.Happiness*.55+happiness*.45))
	need := math.Min(foodOK, math.Min(water, power))
	growth := (4 + c.Population*.025) * (c.Happiness - 40) / 45 * need
	if growth > 0 {
		growth *= 1 + mod.Growth
	}
	if need < .75 || c.Happiness < 35 {
		growth = -math.Max(2, c.Population*(1-need)*.04)
	}
	if c.Population > c.Capacity {
		growth = -math.Max(2, (c.Population-c.Capacity)*.15)
	}
	c.Population = math.Max(0, math.Min(math.Max(c.Population, c.Capacity), c.Population+growth))
	c.TaxIncome = c.Population * .85 * (.65 + c.Happiness/200) * taxMul * (1 + mod.Tax)
	marketSales := math.Min(c.Goods, n[cbMarket]*5*logistics)
	c.Goods -= marketSales
	c.BusinessIncome = (marketSales*4 + factoryCycles*9 + n[cbMegaTower]*38 + n[cbArcology]*45) * tradeMul * (1 + planetFair*.12 + ring*.12)
	c.Income = c.TaxIncome + c.BusinessIncome
	science := (n[cbResearch]*8 + n[cbSchool]*2 + habitat*5 + n[cbArcology]*5) * power * math.Max(.3, labor) * (1 + mod.Science)
	c.Science += science
	a.Science += science

	budget := math.Max(0, a.Treasury+c.Income-c.Expense)
	if n[cbBarracks] > 0 && c.Army < 80 && c.Alloys >= 2 && budget >= 18 && foodOK > .8 {
		amount := math.Min(1.6*n[cbBarracks]*(1+float64(a.Tech[0])*.1)*(1+mod.Recruit), (80 - c.Army))
		amount = math.Min(amount, math.Min(c.Alloys/2, budget/18))
		c.Army += amount
		c.Alloys -= amount * 2
		c.Expense += amount * 18
		budget -= amount * 18
	}
	ports := n[cbSpaceport]
	if gx.isContinent() {
		ports = n[cbHarbor]
	}
	if ports > 0 && c.Fleet < 24 && c.Alloys >= 3 && budget >= 28 {
		amount := math.Min(.45*ports+gx.colonyOrbitLevel(p, f, 1)*.7, 24-c.Fleet)
		amount = math.Min(amount, math.Min(c.Alloys/6, budget/28))
		c.Fleet += amount
		c.Alloys -= amount * 6
		c.Expense += amount * 28
	}
	c.Expense += c.Army*.18 + c.Fleet*.6
	stockCap := 500 + n[cbWarehouse]*500 + n[cbOrbitalLift]*1000
	c.Food = math.Max(0, math.Min(stockCap, c.Food))
	c.Ore = math.Max(0, math.Min(stockCap, c.Ore))
	c.Goods = math.Max(0, math.Min(stockCap, c.Goods))
	c.Alloys = math.Max(0, math.Min(stockCap, c.Alloys))
	a.LastIncome += c.Income
	a.LastExpense += c.Expense

	a.Treasury = math.Max(0, a.Treasury+c.Income-c.Expense)
}

func (gx *Galaxy) colonyStep() {
	gx.colonyEnsure()
	if gx.Colony == nil || gx.campaignWritable() != nil || gx.locked() || gx.Cur != nil || len(gx.Pending) > 0 {
		return
	}
	for i := range gx.Colony.Factions {
		gx.Colony.Factions[i].LastIncome, gx.Colony.Factions[i].LastExpense = 0, 0
	}

	for p := range gx.Planets {
		for r := range gx.Planets[p].Regions {
			if c := gx.Planets[p].Regions[r].City; c != nil {
				colonyConnect(c)
			}
		}
	}
	for p := range gx.Planets {
		for r := range gx.Planets[p].Regions {
			gx.colonyEconomy(p, r)
		}
		gx.colonyOrbitStep(p)
	}
	gx.r24cExchange()
	gx.colonyTrade()
	for f := 1; f < len(gx.Fac); f++ {
		if gx.Fac[f].Alive {
			gx.colonyAI(f)
		}
	}
	gx.Turn++
	gx.checkEnd()
}

func (gx *Galaxy) colonyResearchCost(f, branch int) (float64, float64) {
	if gx.Colony == nil || f < 0 || f >= len(gx.Colony.Factions) || branch < 0 || branch > 2 {
		return math.Inf(1), math.Inf(1)
	}
	n := float64(gx.Colony.Factions[f].Tech[branch] + 1)
	return 450 * n * n, 70 * n * n
}

func (gx *Galaxy) colonyResearch(f, branch int) error {
	if err := gx.campaignWritable(); err != nil {
		return err
	}
	gx.colonyEnsure()
	if gx.Colony == nil || f < 0 || f >= len(gx.Fac) || branch < 0 || branch > 2 || !gx.Fac[f].Alive || gx.locked() {
		return fmt.Errorf("연구할 활성 진영과 분야를 선택하세요.")
	}
	a := &gx.Colony.Factions[f]
	if a.Tech[branch] >= 3 {
		return fmt.Errorf("이 분야의 모든 연구를 마쳤습니다.")
	}
	money, science := gx.colonyResearchCost(f, branch)
	if a.Treasury < money || a.Science < science {
		return fmt.Errorf("연구 예산 또는 연구 점수가 부족합니다.")
	}
	a.Treasury -= money
	a.Science -= science
	a.Tech[branch]++
	gx.log(fmt.Sprintf("%s: %s %d단계 연구 완료.", gxFacName(gx, f), colonyResearchNames[branch], a.Tech[branch]))
	return nil
}

func (gx *Galaxy) colonySetPolicy(f, policy int) error {
	if err := gx.campaignWritable(); err != nil {
		return err
	}
	gx.colonyEnsure()
	if gx.Colony == nil || f < 0 || f >= len(gx.Fac) || policy < 0 || policy >= len(colonyPolicyNames) || !gx.Fac[f].Alive || gx.locked() {
		return fmt.Errorf("올바른 진영과 정책을 선택하세요.")
	}
	gx.Colony.Factions[f].Policy = policy
	return nil
}

func (gx *Galaxy) colonyOrbitalBuild(f, p, kind int) error {
	if err := gx.campaignWritable(); err != nil {
		return err
	}
	gx.colonyEnsure()
	if gx.Colony == nil || f < 0 || f >= len(gx.Fac) || !gx.Fac[f].Alive || p < 0 || p >= len(gx.Planets) || kind < 0 || kind >= len(colonyOrbitDefs) || gx.locked() {
		return fmt.Errorf("거대구조물을 건설할 아군 행성과 종류를 선택하세요.")
	}
	a := &gx.Colony.Factions[f]
	d := colonyOrbitDefs[kind]
	branch := []int{2, 1, 1, 0}[kind]
	if a.Tech[branch] < d.Tech || a.LastIncome <= a.LastExpense {
		return fmt.Errorf("흑자 재정과 %s %d 연구가 필요합니다.", colonyResearchNames[branch], d.Tech)
	}
	for _, q := range gx.Planets[p].Orbital {
		if q.Kind == kind {
			return fmt.Errorf("이 행성에는 같은 거대구조물이 이미 존재하거나 건설 중입니다.")
		}
	}
	alloys, people, ports := 0.0, 0.0, 0.0
	for _, r := range gx.Planets[p].Regions {
		if r.Owner == f && r.City != nil {
			alloys += r.City.Alloys
			people += r.City.Population
			ports += colonyCityCount(r.City, cbSpaceport)
		}
	}
	material := math.Ceil(d.Cost * .025)
	if people < 400 || ports < 1 {
		return fmt.Errorf("같은 행성에 아군 인구 400 이상과 도로에 연결된 우주 항구가 필요합니다.")
	}
	if a.Treasury < d.Cost || alloys < material {
		return fmt.Errorf("착공비 %.0f와 행성 공동 합금 %.0f가 필요합니다.", d.Cost, material)
	}
	a.Treasury -= d.Cost
	for _, r := range gx.Planets[p].Regions {
		if r.Owner == f && r.City != nil {
			part := math.Min(r.City.Alloys, material)
			r.City.Alloys -= part
			material -= part
		}
	}
	gx.Planets[p].Orbital = append(gx.Planets[p].Orbital, ColonyProject{Kind: kind, Owner: f})
	gx.log(fmt.Sprintf("%s: %s %s 착공.", gxFacName(gx, f), gx.Planets[p].Name, d.Name))
	return nil
}

func (gx *Galaxy) colonyOrbitStep(p int) {
	for i := range gx.Planets[p].Orbital {
		q := &gx.Planets[p].Orbital[i]
		if q.Owner < 0 || q.Owner >= len(gx.Fac) || q.Kind < 0 || q.Kind >= len(colonyOrbitDefs) || !gx.owns(q.Owner, p) {
			continue
		}
		a := &gx.Colony.Factions[q.Owner]
		ports := gx.colonyPlanetCount(p, q.Owner, cbSpaceport)
		if ports < 1 {
			continue
		}
		cost := colonyOrbitDefs[q.Kind].Upkeep
		if q.Stage < 3 {
			cost *= .5
		}
		if a.Treasury < cost {
			continue
		}
		a.Treasury -= cost
		a.LastExpense += cost
		for _, reg := range gx.Planets[p].Regions {
			if reg.Owner == q.Owner && reg.City != nil {
				reg.City.Expense += cost
				break
			}
		}
		if q.Stage < 3 {
			q.Progress += (1 + math.Min(1, gx.colonyPlanetCount(p, q.Owner, cbOrbitalLift))*.5) / 3
			if q.Progress >= 1-1e-9 {
				q.Stage++
				q.Progress = 0
				if q.Stage == 3 {
					q.Progress = 1
					gx.log(fmt.Sprintf("%s: %s 완공.", gx.Planets[p].Name, colonyOrbitDefs[q.Kind].Name))
				}
			}
		}
	}
}

func colonyBuildingPending(c *ColonyCity, kind int) bool {
	for _, t := range c.Tiles {
		if t.Kind == kind && t.Work > 0 {
			return true
		}
	}
	return false
}

func colonyBuilt(c *ColonyCity, kind int) float64 {
	n := 0.0
	for _, t := range c.Tiles {
		if t.Kind == kind {
			n += float64(max(1, t.Level))
		}
	}
	return n
}

func (gx *Galaxy) colonyAIBuild(f, p, r, kind int) bool {
	c := gx.colonyCity(p, r)
	if c == nil || colonyBuildingPending(c, kind) {
		return false
	}

	for i, tile := range c.Tiles {
		if tile.Kind == kind && tile.Level < 3 && tile.Work <= 0 && i != (c.Size/2)*c.Size+c.Size/2 {
			if gx.colonyUpgrade(f, p, r, i%c.Size, i/c.Size) == nil {
				return true
			}
		}
	}
	for radius := 0; radius <= c.Size; radius++ {
		for i, tile := range c.Tiles {
			x, y := i%c.Size, i/c.Size
			if tile.Kind != cbEmpty || abs(x-c.Size/2)+abs(y-c.Size/2) != radius {
				continue
			}
			if gx.colonyCanBuild(f, p, r, x, y, kind) == nil {
				return gx.colonyBuild(f, p, r, x, y, kind) == nil
			}
		}
	}
	return false
}

func (gx *Galaxy) colonyAIRoad(f, p, r int) bool {
	c := gx.colonyCity(p, r)
	for i, tile := range c.Tiles {
		if tile.Kind != cbEmpty || c.Terrain[i] == 2 {
			continue
		}
		x, y := i%c.Size, i/c.Size
		open := 0
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			j := colonyTileIndex(c, x+d[0], y+d[1])
			if j >= 0 && c.Tiles[j].Kind == cbEmpty && c.Terrain[j] == 0 {
				open++
			}
		}
		if open >= 2 && gx.colonyBuild(f, p, r, x, y, cbRoad) == nil {
			return true
		}
	}
	return false
}

func (gx *Galaxy) colonyAI(f int) {
	a := &gx.Colony.Factions[f]
	if a.Treasury < 100 {
		return
	}

	branch := 2
	for _, b := range []int{0, 1} {
		if a.Tech[b] < a.Tech[branch] {
			branch = b
		}
	}
	money, science := gx.colonyResearchCost(f, branch)
	if a.Tech[branch] < 3 && a.Science >= science && a.Treasury >= money+1800 {
		_ = gx.colonyResearch(f, branch)
	}
	if gx.Turn%12 == f%12 {
		_ = gx.colonySetPolicy(f, 1+f%3)
	}

	for p := range gx.Planets {
		for r, reg := range gx.Planets[p].Regions {
			if reg.Owner == f && reg.City != nil && a.Treasury >= 300 && gx.Turn%2 == (f+p+r)%2 {
				gx.r24cAIGate(f, p, r)
			}
		}
	}
	gx.r24tAIRoads(f)
	built := false
	for p := range gx.Planets {
		for r, reg := range gx.Planets[p].Regions {
			if reg.Owner != f || reg.City == nil || a.Treasury < 650 || built {
				continue
			}
			c := reg.City
			var priorities []int
			if c.Power < c.PowerNeed*1.15 {
				priorities = append(priorities, cbPower)
			}
			if c.Water < c.WaterNeed*1.15 {
				priorities = append(priorities, cbWater)
			}
			if c.Food < math.Max(90, c.Population*.4) {
				priorities = append(priorities, cbFarm)
			}
			if c.Ore < 75 {
				priorities = append(priorities, cbMine)
			}
			if c.Goods < 65 || c.Alloys < 65 {
				priorities = append(priorities, cbFactory)
			}
			if c.Population > c.Capacity*.8 {
				priorities = append(priorities, cbHome)
			}
			if c.Traffic > 65 {
				priorities = append(priorities, cbTransit)
			}
			if c.Pollution > 40 {
				priorities = append(priorities, cbRecycle)
			}
			if c.Services < 75 {
				service := cbClinic
				if colonyBuilt(c, cbSchool) < colonyBuilt(c, service) {
					service = cbSchool
				}
				if colonyBuilt(c, cbPolice) < colonyBuilt(c, service) {
					service = cbPolice
				}
				priorities = append(priorities, service)
			}
			if c.Jobs < c.Population*.55 {
				priorities = append(priorities, cbMarket, cbFactory)
			}
			if c.Population >= 400 && a.Treasury > 5500 {
				priorities = append(priorities, cbMegaTower, cbFusion, cbWorldFair, cbOrbitalLift, cbArcology)
			}

			wide := r24cMegaKinds
			if gx.isContinent() {
				wide = r24cMonumentKinds
			}
			for _, kind := range wide {
				if c.Population >= 400 && a.Treasury > colonyBuildDef(kind).Cost+3000 {
					if gx.Turn%4 == f%4 {
						priorities = append([]int{kind}, priorities...)
					} else {
						priorities = append(priorities, kind)
					}
				}
			}
			if a.Treasury > 2500 && colonyBuilt(c, cbResearch) < 2 {
				priorities = append(priorities, cbResearch)
			}
			priorities = gx.r24tAIPriorities(f, p, r, priorities)
			for _, kind := range priorities {
				if colonyGreatKind(kind) && colonyBuilt(c, kind) > 0 {
					continue
				}
				if gx.colonyAIBuild(f, p, r, kind) {
					built = true
					break
				}
			}
			if !built && len(priorities) > 0 && gx.Turn%3 == 0 {
				built = gx.colonyAIRoad(f, p, r)
			}
		}
		if gx.Turn%9 == f%9 && a.Treasury > 8500 && gx.owns(f, p) {
			for kind := range colonyOrbitDefs {
				if a.Treasury > colonyOrbitDefs[kind].Cost+2200 && gx.colonyOrbitalBuild(f, p, kind) == nil {
					break
				}
			}
		}
	}
	if gx.Turn%15 == f%15 && a.Treasury > 2500 {
		for other := 1; other < len(gx.Fac); other++ {
			if other != f && gx.Fac[other].Alive && gx.colonyRelation(f, other) == 0 {
				_ = gx.colonyDiplomacy(f, other, 2)
				break
			}
		}
	}
	if gx.Turn < 8 || gx.Turn%7 != f%7 || a.Treasury < 2200 {
		return
	}

	for p, pl := range gx.Planets {
		for r, reg := range pl.Regions {
			if reg.Owner < 0 && gx.canAttack(f, p, r) {
				if _, err := gx.colonyAttack(f, p, r); err == nil {
					return
				}
			}
		}
	}
	if gx.Turn < 25 {
		return
	}
	for p, pl := range gx.Planets {
		for r, reg := range pl.Regions {
			if reg.Owner < 0 || reg.Owner == f || !gx.canAttack(f, p, r) || gx.colonyRelation(f, reg.Owner) >= 1 {
				continue
			}
			if gx.colonyAttackPower(f) < gx.colonyDefense(p, r)*1.2 {
				continue
			}
			if gx.colonyRelation(f, reg.Owner) == 0 {
				if gx.colonyDiplomacy(f, reg.Owner, 0) != nil {
					continue
				}
			}
			if reg.Owner == 0 {
				if len(gx.Pending) == 0 && gx.colonyPrepareAttack(f, p, r) == nil {
					battle := GxBattle{P: p, R: r, Att: f, Def: 0, Defense: true, Prepared: true}
					gx.nextContinentBattle(&battle)
					gx.Pending = append(gx.Pending, battle)
					gx.log(fmt.Sprintf("%s의 원정군이 %s에 도착했습니다.", gxFacName(gx, f), reg.Name))
				}
				return
			}
			if _, err := gx.colonyAttack(f, p, r); err == nil {
				return
			}
		}
	}
}
