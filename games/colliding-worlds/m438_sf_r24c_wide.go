package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const (
	r24cPortHops     = 2
	r24cPortPartners = 3
	r24cUnlimited    = 99
)

type r24cWideDef struct {
	Size   int
	Months float64
	Range  float64
	Mark   string
}

var r24cWideDefs = map[int]r24cWideDef{
	cbSpaceCenter:   {3, 12, 0, "센"},
	cbHyperGate:     {3, 14, 0, "관"},
	cbRingPort:      {4, 18, 0, "환"},
	cbMonFaction:    {4, 16, 60, "진"},
	cbMonTomb:       {3, 12, 42, "신"},
	cbMonTree:       {3, 12, 48, "수"},
	cbMonPalace:     {3, 12, 42, "궐"},
	cbMonLibrary:    {3, 12, 42, "서"},
	cbMonColossus:   {3, 12, 42, "상"},
	cbMonLighthouse: {3, 12, 55, "등"},
}

var r24cMegaKinds = []int{cbSpaceCenter, cbHyperGate, cbRingPort}
var r24cMonumentKinds = []int{cbMonFaction, cbMonTomb, cbMonTree, cbMonPalace, cbMonLibrary, cbMonColossus, cbMonLighthouse}

func r24cWide(kind int) bool     { _, ok := r24cWideDefs[kind]; return ok }
func r24cMonument(kind int) bool { return kind >= cbMonFaction && kind <= cbMonLighthouse }
func colonyFootprint(kind int) int {
	if d, ok := r24cWideDefs[kind]; ok {
		return d.Size
	}
	return 1
}
func colonyBuildMonths(kind int) float64 {
	if d, ok := r24cWideDefs[kind]; ok {
		return d.Months
	}
	if kind == cbRoad {
		return 0
	}
	if colonyGreatKind(kind) {
		return 6
	}
	return 2
}

func r24cAnchor(c *ColonyCity, i int) int {
	if c != nil && i >= 0 && i < len(c.Tiles) && c.Tiles[i].Kind == cbPart {
		if a := c.Tiles[i].Anchor - 1; a >= 0 && a < len(c.Tiles) && r24cWide(c.Tiles[a].Kind) {
			return a
		}
	}
	return i
}

func r24cConnectWide(c *ColonyCity) {
	for i, t := range c.Tiles {
		if !r24cWide(t.Kind) {
			continue
		}
		n := colonyFootprint(t.Kind)
		x0, y0 := i%c.Size, i/c.Size
		on := false
		for y := y0; y < y0+n && y < c.Size; y++ {
			for x := x0; x < x0+n && x < c.Size; x++ {
				on = on || c.Connected[y*c.Size+x]
			}
		}
		for y := y0; y < y0+n && y < c.Size; y++ {
			for x := x0; x < x0+n && x < c.Size; x++ {
				c.Connected[y*c.Size+x] = on
			}
		}
	}
}

type r24cMod struct {
	Food, Ore, Goods, Industry, Tax, Trade, Science, Growth float64
	Defense, Attack, Recruit, BuildCost, Upkeep, BuildSpeed float64
	Happy, Service                                          float64
	TradeHops                                               float64
	Lines                                                   []string
}

func (m *r24cMod) addBonus(b v21Bonus) string {
	v := math.Abs(b.Value)
	flat := b.Stat == "rng" || b.Stat == "los" || b.Stat == "ma" || b.Stat == "pa" || b.Stat == "armor" || b.Stat == "sefoni"
	if flat {
		v *= .05
	}
	add := func(dst *float64, name string, scale float64) string {
		*dst += v * scale
		return fmt.Sprintf("%s +%.0f%%", name, v*scale*100)
	}
	sub := func(dst *float64, name string, scale float64) string {
		*dst += v * scale
		return fmt.Sprintf("%s -%.0f%%", name, v*scale*100)
	}
	unit := b.Target != "building" && b.Target != "house" && b.Target != "age" && b.Target != "all" && b.Target != "defense"
	switch b.Stat {
	case "gather":
		switch b.Target {
		case "food":
			return add(&m.Food, "식량 생산", 1)
		case "wood":
			return add(&m.Goods, "소비재 생산", 1)
		case "gold":
			return add(&m.Tax, "세금 수입", 1)
		case "stone":
			return add(&m.Ore, "광석 생산", 1)
		case "goldstone":
			m.Tax += v
			return add(&m.Ore, "세금 수입·광석 생산", 1)
		}
		return add(&m.Industry, "산업 생산", 1)
	case "carry":
		return add(&m.Trade, "교역 운송량", 1)
	case "cost":
		if b.Target == "worker" || !unit {
			return sub(&m.BuildCost, "건설비", 1)
		}
		if b.Target == "trader" {
			return add(&m.Trade, "교역 운송량", 1)
		}
		return add(&m.Recruit, "병력 모집", 1)
	case "time", "train":
		if b.Target == "worker" {
			return add(&m.Growth, "인구 성장", 1)
		}
		return add(&m.Recruit, "병력 모집", 1)
	case "hp", "ma", "pa", "armor", "los":
		if b.Target == "worker" {
			return add(&m.Industry, "산업 생산", .5)
		}
		return add(&m.Defense, "방어력", 1)
	case "atk", "sefoni", "rng":
		return add(&m.Attack, "원정 공격력", 1)
	case "spd":
		if b.Target == "trader" || b.Target == "ship" {
			return add(&m.Trade, "교역 운송량", 1)
		}
		return add(&m.Attack, "원정 공격력", .5)
	case "build":
		return add(&m.BuildSpeed, "공사 속도", 1)
	case "repair":
		return sub(&m.Upkeep, "시설 유지비", .5)
	case "research", "lekuvuk":
		return add(&m.Science, "연구", 1)
	case "work":
		return add(&m.Service, "공공서비스", 1)
	}
	return add(&m.Industry, "산업 생산", .5)
}

func (m *r24cMod) addType(kind int) string {
	switch kind {
	case cbMonFaction:
		m.Happy += 5
		return "만족도 +5"
	case cbMonTomb:
		m.Happy += 8
		m.Defense += .25
		return "만족도 +8 · 방어력 +25%"
	case cbMonTree:
		m.Food += .30
		m.Growth += .30
		m.Service += .15
		return "식량 생산 +30% · 인구 성장 +30% · 공공서비스 +15%"
	case cbMonPalace:
		m.Tax += .25
		m.Upkeep += .15
		return "세금 수입 +25% · 시설 유지비 -15%"
	case cbMonLibrary:
		m.Science += .40
		return "연구 +40%"
	case cbMonColossus:
		m.Attack += .20
		m.Recruit += .30
		return "원정 공격력 +20% · 병력 모집 +30%"
	case cbMonLighthouse:
		m.TradeHops = math.Max(m.TradeHops, 3)
		m.Trade += .50
		return "역참 교역 거리 3배 · 교역 상대 제한 없음 · 교역 운송량 +50%"
	}
	return ""
}

func r24cFactionKey(gx *Galaxy, f int) string {
	if f < 0 || f >= len(gx.Fac) {
		return ""
	}
	if s := sfOf(GD.CivByKey[gx.Fac[f].Civ]); s != nil {
		return s.Key
	}
	return ""
}

func r24cBonusLines(key string, civ bool) []string {
	spec, ok := v21FactionBonuses[key]
	if !ok {
		return nil
	}
	var m r24cMod
	var out []string
	if civ {
		for _, list := range [][]v21Bonus{spec.Economy, spec.Military} {
			for _, b := range list {
				out = append(out, m.addBonus(b))
			}
		}
	}
	return append(out, m.addBonus(spec.Team))
}

type r24cWideItem struct {
	P, R, Owner, Kind int
	Done              bool
	Progress          float64
}
type r24cWideCache struct {
	key   int
	ok    bool
	items []r24cWideItem
}

func (gx *Galaxy) r24cWideItems() []r24cWideItem {
	if gx.Colony == nil {
		return nil
	}
	key := gx.Turn * 7919
	for p := range gx.Planets {
		for r := range gx.Planets[p].Regions {
			g := &gx.Planets[p].Regions[r]
			key = key*31 + g.Owner + 2
			if g.City != nil {
				key = key*31 + g.City.Revision
			}
		}
	}
	w := &gx.Colony.wide
	if w.ok && w.key == key {
		return w.items
	}
	w.items = w.items[:0]
	for p := range gx.Planets {
		for r := range gx.Planets[p].Regions {
			g := &gx.Planets[p].Regions[r]
			if g.City == nil || g.Owner < 0 || g.Owner >= len(gx.Fac) {
				continue
			}
			c := g.City
			if len(c.Connected) != len(c.Tiles) {
				colonyConnect(c)
			}
			for i, t := range c.Tiles {
				if !r24cWide(t.Kind) {
					continue
				}
				months := colonyBuildMonths(t.Kind)
				w.items = append(w.items, r24cWideItem{p, r, g.Owner, t.Kind,
					t.Work <= 0 && t.Damage < 1 && i < len(c.Connected) && c.Connected[i], 1 - math.Min(1, t.Work/months)})
			}
		}
	}
	w.key, w.ok = key, true
	return w.items
}

func (gx *Galaxy) r24cDistance(a, b int) float64 {
	if a < 0 || b < 0 || a >= len(gx.Planets) || b >= len(gx.Planets) {
		return math.Inf(1)
	}
	if !gx.isContinent() {
		return math.Hypot(gx.Planets[a].X-gx.Planets[b].X, gx.Planets[a].Y-gx.Planets[b].Y)
	}
	return math.Hypot((gx.Planets[a].X-gx.Planets[b].X)*continentWidth, (gx.Planets[a].Y-gx.Planets[b].Y)*continentHeight)
}

func (gx *Galaxy) r24cAllied(a, b int) bool {
	return a >= 0 && b >= 0 && (a == b || gx.colonyRelation(a, b) == 2 && gx.colonyRelation(b, a) == 2)
}

func (gx *Galaxy) r24cMods(p, r int) r24cMod {
	var m r24cMod
	if gx.Colony == nil || !gx.isContinent() || p < 0 || p >= len(gx.Planets) || r < 0 || r >= len(gx.Planets[p].Regions) {
		return m
	}
	owner := gx.Planets[p].Regions[r].Owner
	if owner < 0 {
		return m
	}
	types := map[int]bool{}
	team, civ := map[string]bool{}, map[string]bool{}
	for _, it := range gx.r24cWideItems() {
		if !it.Done || !r24cMonument(it.Kind) || !gx.r24cAllied(owner, it.Owner) || gx.r24cDistance(p, it.P) > r24cWideDefs[it.Kind].Range {
			continue
		}
		name := colonyBuildDef(it.Kind).Name
		if !types[it.Kind] {
			types[it.Kind] = true
			m.Lines = append(m.Lines, fmt.Sprintf("%s(%s): %s", name, gx.Planets[it.P].Regions[it.R].Name, m.addType(it.Kind)))
		}
		key := r24cFactionKey(gx, it.Owner)
		spec, ok := v21FactionBonuses[key]
		if !ok {
			continue
		}
		var parts []string
		if it.Kind == cbMonFaction && !civ[key] {
			civ[key] = true
			for _, list := range [][]v21Bonus{spec.Economy, spec.Military} {
				for _, b := range list {
					parts = append(parts, m.addBonus(b))
				}
			}
		}
		if !team[key] {
			team[key] = true
			parts = append(parts, m.addBonus(spec.Team))
		}
		if len(parts) > 0 {
			m.Lines = append(m.Lines, fmt.Sprintf("%s 보너스: %s", gxFacName(gx, it.Owner), strings.Join(parts, " · ")))
		}
	}
	m.BuildCost, m.Upkeep = math.Min(.5, m.BuildCost), math.Min(.5, m.Upkeep)
	return m
}

func (gx *Galaxy) r24cTradeProfile(p, f int) (hops, partners int, add, mul float64) {
	hops, partners, mul = r24cPortHops, r24cPortPartners, 1
	if gx.isContinent() {
		m := gx.r24cMods(p, 0)
		if m.TradeHops > 0 {
			hops, partners = int(float64(r24cPortHops)*m.TradeHops), r24cUnlimited
		}
		return hops, partners, 0, 1 + m.Trade
	}
	for _, it := range gx.r24cWideItems() {
		if it.P != p || it.Owner != f || !it.Done {
			continue
		}
		switch it.Kind {
		case cbSpaceCenter:
			hops, partners, add = max(hops, r24cPortHops*2), r24cUnlimited, add+300
		case cbHyperGate:
			hops, add = max(hops, r24cPortHops*3), add+150
			if partners < r24cUnlimited {
				partners = max(partners, r24cPortPartners+5)
			}
		case cbRingPort:
			hops, partners, mul = r24cUnlimited, r24cUnlimited, 2
		}
	}
	return
}

func r24cHopText(n int) string {
	if n >= r24cUnlimited {
		return "제한 없음"
	}
	return fmt.Sprintf("%d칸", n)
}
func r24cPartnerText(n int) string {
	if n >= r24cUnlimited {
		return "제한 없음"
	}
	return fmt.Sprintf("%d곳", n)
}

func (gx *Galaxy) r24cHopMap(f, from int) []int {
	dist := make([]int, len(gx.Planets))
	for i := range dist {
		dist[i] = -1
	}
	if from < 0 || from >= len(gx.Planets) {
		return dist
	}
	dist[from] = 0
	q := []int{from}
	for h := 0; h < len(q); h++ {
		for _, p := range gx.Planets[q[h]].Lanes {
			if p < 0 || p >= len(gx.Planets) || dist[p] >= 0 || !gx.continentTradeEdge(f, q[h], p) {
				continue
			}
			blocked := false
			for _, reg := range gx.Planets[p].Regions {
				if reg.Owner >= 0 && gx.colonyRelation(f, reg.Owner) < 0 && colonyCityCount(reg.City, cbDefense) >= 1 {
					blocked = true
					break
				}
			}
			if blocked {
				continue
			}
			dist[p] = dist[q[h]] + 1
			q = append(q, p)
		}
	}
	return dist
}

func (gx *Galaxy) r24cWideUnlock(f, p, r int, c *ColonyCity, kind int) error {
	a := &gx.Colony.Factions[f]
	if kind == cbPart {
		return fmt.Errorf("올바른 건물을 선택하세요.")
	}
	if r24cMonument(kind) != gx.isContinent() {
		if gx.isContinent() {
			return fmt.Errorf("대륙에서는 광역 거대구조물 대신 광역 거대 기념물을 건설합니다.")
		}
		return fmt.Errorf("광역 거대 기념물은 대륙 캠페인에서만 건설합니다.")
	}
	need := func(ok bool, text string) error {
		if ok {
			return nil
		}
		return fmt.Errorf("%s", text)
	}
	var err error
	switch kind {
	case cbSpaceCenter:
		err = need(a.Tech[1] >= 2, "성간 물류 2 연구가 필요합니다.")
	case cbHyperGate:
		err = need(a.Tech[1] >= 3, "성간 물류 3 연구가 필요합니다.")
	case cbRingPort:
		err = need(a.Tech[1] >= 3 && a.Tech[0] >= 2 && c.Population >= 650, "성간 물류 3·산업 공학 2와 인구 650이 필요합니다.")
	case cbMonFaction:
		err = need(a.Tech[2] >= 3 && a.Tech[0] >= 2, "도시계획 3·산업 공학 2 연구가 필요합니다.")
	case cbMonColossus:
		err = need(a.Tech[0] >= 2, "산업 공학 2 연구가 필요합니다.")
	case cbMonLighthouse:
		err = need(a.Tech[1] >= 2 && gx.r24cCoastal(p, r), "성간 물류 2 연구와 해안 영지가 필요합니다.")
	default:
		err = need(a.Tech[2] >= 2, "도시계획 2 연구가 필요합니다.")
	}
	if err != nil {
		return err
	}
	for pi := range gx.Planets {
		if !gx.isContinent() && pi != p {
			continue
		}
		for _, g := range gx.Planets[pi].Regions {
			if g.Owner == f && g.City != nil && colonyBuilt(g.City, kind) > 0 {
				if gx.isContinent() {
					return fmt.Errorf("같은 광역 거대 기념물은 세력마다 하나만 건설할 수 있습니다.")
				}
				return fmt.Errorf("이 행성에는 같은 광역 거대구조물이 이미 있습니다.")
			}
		}
	}
	return nil
}

func r24cFactionMonumentName(civ *CivData) string {
	if f := sfOf(civ); f != nil {
		if n := f.BldName[BWonder]; n != "" {
			return fmt.Sprintf("대기념물 · %s", n)
		}
		return fmt.Sprintf("%s 대기념물", f.Name)
	}
	return "진영 대기념물"
}

func r24cMonumentBonusText(civ *CivData, kind int) string {
	f := sfOf(civ)
	if f == nil || !r24cMonument(kind) {
		return ""
	}
	lines := r24cBonusLines(f.Key, kind == cbMonFaction)
	if len(lines) == 0 {
		return ""
	}
	sort.Strings(lines[:len(lines)-1])
	return fmt.Sprintf(" %s 보너스: %s.", f.Name, strings.Join(lines, " · "))
}
