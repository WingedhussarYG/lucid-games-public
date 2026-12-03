package main

import (
	"math"
	"sort"
	"strings"
)

// 임무의 영구 번호는 유지하고 표시·다음 임무 순서만 바꾼다.
func missionOrder56(c Camp) []int {
	out := make([]int, len(c.Ms))
	for i := range out {
		out[i] = i
	}
	if c.Name == "신라의 삼국 통일" && len(out) == 7 {
		return []int{0, 1, 2, 6, 3, 4, 5}
	}
	return out
}
func nextMissionIndex56(c Camp, old int) int {
	a := missionOrder56(c)
	for i, v := range a {
		if v == old && i+1 < len(a) {
			return a[i+1]
		}
	}
	return -1
}

var legacyPyongyang56 *Scn

func configureAncient56() {
	for i := range campData {
		c := &campData[i]
		switch c.Name {
		case "다키아 전쟁과 동방 원정", "서고트의 로마 진군", "훈 제국의 서진", "촉한 건국기", "위의 패업", "강동의 3대":
			c.Cont = ancientCont
		}
		if c.Name == "신라의 삼국 통일" {
			legacyPyongyang56 = c.Ms[3]
			c.Ms[3] = pyongyang56()
			c.Ms = append(c.Ms, baekgang56())
		}
	}
}
func loadCampaign56(ci, mi, revision int, legacy bool) *Mission {
	m := buildMission(ci, mi)
	if m.Campaign == "신라의 삼국 통일" && mi == 3 && (revision < 56 || legacy) {
		current := campData[ci].Ms[mi]
		campData[ci].Ms[mi] = legacyPyongyang56
		m = buildMission(ci, mi)
		campData[ci].Ms[mi] = current
		m.legacy56 = true
	}
	return m
}

type ScnToken56 struct {
	Name, Unit, At, Fac string
	Recover             bool
	Delayed             bool
}

func (s *Scn) Token56(name, unit, at string) *Scn {
	s.Tokens56 = append(s.Tokens56, ScnToken56{Name: name, Unit: unit, At: at, Fac: "me", Recover: true})
	return s
}
func (s *Scn) Code(code string) *Scn           { s.Code56 = code; return s }
func Act56(kind string, args ...string) ScnAct { return ScnAct{kind, args} }
func alliedAttack56(fac, target string) ScnAct { return Act56("alliedattack56", fac, target) }

func (m *Mission) setupAncient56(g *Game) {
	s := m.scn
	for _, p := range g.P {
		p.Civ.Name = campaignCivName56(m.Campaign, p.Civ.Key, m.Ancient)
	}
	if s.Code56 == "" {
		return
	}
	p := g.P[0]
	if s.Start != "army" {
		at := m.humanCenter(g)
		g.buildTemplate(&Fac{Name: "", Base: "town", Age: s.AgeN}, 0, at)
		for _, k := range []BKind{BSiege, BStable} {
			if ok, _ := g.CanBuildKind(p, k); ok {
				g.placeNear(0, k, int(at.X), int(at.Y), 7, 16, true)
			}
		}
	}
	for _, t := range s.Tokens56 {
		if t.Delayed {
			continue
		}
		m.spawnToken56(g, t)
	}
	// 이동 야영지는 주민을 보존하면 회복·재생산할 수 있다.
	if s.Profile56 == "C" || s.Profile56 == "E" {
		at := m.humanCenter(g)
		g.placeNear(0, BBarracks, int(at.X), int(at.Y), 5, 10, true)
		g.placeNear(0, BMonastery, int(at.X), int(at.Y), 5, 10, true)
		for k := 0; k < 5; k++ {
			g.placeNear(0, BHouse, int(at.X), int(at.Y), 5, 16, true)
		}
	}
	if s.Profile56 == "D" || s.Code56 == "BG01" {
		at := m.humanCenter(g)
		if x, y, ok := g.harborFor(0, int(at.X), int(at.Y)); ok {
			g.PlaceBuilding(0, BDock, x, y, true)
		}
	}
	for _, o := range s.Objs {
		if o.Kind == "hold56" || o.Kind == "tribute56" || o.Kind == "deliver56" {
			at := arg(o.Args, 0)
			m.run(g, []ScnAct{Reveal(at)})
		}
	}
}
func (m *Mission) spawnToken56(g *Game, t ScnToken56) *Ent {
	at := regionAt(g.Map.W, t.At)
	pid := m.facPID(t.Fac)
	uid := unitID(g.P[pid].Civ, t.Unit)
	es := g.spawnGroup(pid, uid, 1, int(at.X), int(at.Y))
	if len(es) == 0 {
		return nil
	}
	e := es[0]
	e.Label = t.Name
	e.HP = e.St.HP
	return e
}
func (g *Game) captureOrRecover56(e *Ent) bool {
	m := g.S.Campaign
	if m == nil || m.scn.Code56 == "" || e.Label == "" {
		return false
	}
	for _, o := range m.scn.Objs {
		if o.Kind == "capture56" && arg(o.Args, 0) == e.Label && e.Owner != g.Human {
			g.convertOwner(e, g.Human)
			e.King = false
			e.HP = math.Max(1, e.St.HP*.3)
			g.Flags["captured56:"+e.Label] = true
			return true
		}
	}
	for _, t := range m.scn.Tokens56 {
		if t.Name == e.Label && t.Recover {
			e.HP = 1
			e.Ord = OIdle
			e.Path = nil
			g.Flags["disabled56:"+t.Name] = true
			return true
		}
	}
	return false
}
func (m *Mission) tickAncient56(g *Game) {
	if m.scn.Code56 == "" {
		return
	}
	for _, t := range m.scn.Tokens56 {
		if !g.Flags["disabled56:"+t.Name] {
			continue
		}
		e := g.byLabel(t.Name)
		if e == nil {
			continue
		}
		e.Ord = OIdle
		e.Path = nil
		for _, v := range g.Ents {
			if !v.Dead && v.Owner == g.Human && v.IsVillager() && v.In == 0 && math.Hypot(v.X-e.X, v.Y-e.Y) < 6 {
				e.HP = e.St.HP
				g.Flags["disabled56:"+t.Name] = false
				break
			}
		}
	}
}
func (m *Mission) checkAncient56(g *Game, i int) (bool, bool) {
	o := m.scn.Objs[i]
	a := o.Args
	switch o.Kind {
	case "deliver56":
		at := m.target(g, arg(a, 0))
		r := atof(a, 1, 10)
		for _, name := range a[2:] {
			e := g.byLabel(name)
			if e == nil || e.In != 0 || e.Owner != g.Human || g.Flags["disabled56:"+name] || math.Hypot(e.X-at.X, e.Y-at.Y) > r {
				return false, true
			}
		}
		return true, true
	case "hold56":
		at := m.target(g, arg(a, 0))
		r := atof(a, 2, 10)
		need := atoi(a, 3, 3)
		own, foe := 0, 0
		for _, e := range g.Ents {
			if e.Dead || e.In != 0 || e.T != EUnit || !e.IsMilitary() || math.Hypot(e.X-at.X, e.Y-at.Y) > r {
				continue
			}
			if e.Owner == g.Human {
				own++
			} else if e.Owner >= 0 && !g.Allied(e.Owner, g.Human) && g.P[e.Owner].Diplomacy[g.Human] == 0 {
				foe++
			}
		}
		if own < need || foe > 0 {
			m.objT[i] = g.Time
			return false, true
		}
		return g.Time-m.objT[i] >= atof(a, 1, 30), true
	case "tribute56":
		if !g.whoAt("any", m.target(g, arg(a, 0)), 10) {
			return false, true
		}
		p := g.P[g.Human]
		for r := 0; r < 3; r++ {
			if p.Res[r] < atof(a, r+1, 0) {
				return false, true
			}
		}
		for r := 0; r < 3; r++ {
			p.Res[r] -= atof(a, r+1, 0)
		}
		return true, true
	case "choice56":
		n := 0
		for _, id := range a[1:] {
			if j := m.objIndex(id); j >= 0 && m.Obj[j].Done {
				n++
			}
		}
		return n >= atoi(a, 0, 1), true
	case "capture56":
		return g.Flags["captured56:"+arg(a, 0)], true
	case "harvest56":
		return g.P[g.Human].Gathered[0] >= atof(a, 0, 600), true
	case "clear56":
		pid := m.facPID(arg(a, 0))
		return g.count(pid, func(e *Ent) bool { return e.T == EUnit && e.IsMilitary() }) <= atoi(a, 1, 0), true
	}
	return false, false
}
func (m *Mission) runAncient56(g *Game, a ScnAct) bool {
	switch a.Kind {
	case "alliedattack56":
		pid := m.facPID(arg(a.Args, 0))
		if pid <= 0 {
			return true
		}
		at := m.target(g, arg(a.Args, 1))
		for _, e := range g.Ents {
			if !e.Dead && e.Owner == pid && e.T == EUnit && e.IsMilitary() {
				if e.IsShip() {
					var target *Ent
					for _, enemy := range g.Ents {
						if !enemy.Dead && enemy.Owner == m.facPID(arg(a.Args, 1)) && (enemy.IsShip() || enemy.T == EBuilding && enemy.BK == BDock) {
							target = enemy
							if enemy.IsShip() {
								break
							}
						}
					}
					if target != nil {
						g.CmdAttack(e, target)
					}
				} else {
					g.CmdAttackMove(e, at.X, at.Y)
				}
			}
		}
	case "retire56":
		name := arg(a.Args, 0)
		g.Flags["retired56:"+name] = true
		if e := g.byLabel(name); e != nil {
			g.removeQuiet(e)
		}
		for i := range m.Obj {
			if m.Obj[i].Protect && strings.HasPrefix(m.Obj[i].Text, name) {
				m.Obj[i].Done = true
			}
		}
	case "token56":
		for _, t := range m.scn.Tokens56 {
			if t.Name == arg(a.Args, 0) && g.byLabel(t.Name) == nil {
				m.spawnToken56(g, t)
			}
		}
	case "open56":
		pid := m.facPID(arg(a.Args, 0))
		for _, e := range g.Ents {
			if !e.Dead && e.Owner == pid && e.T == EBuilding && isGateK(e.BK) {
				g.convertOwner(e, g.Human)
			}
		}
	case "retreat56":
		pid := m.facPID(arg(a.Args, 0))
		at := m.target(g, arg(a.Args, 1))
		for _, e := range g.Ents {
			if !e.Dead && e.Owner == pid && e.T == EUnit {
				g.CmdMove(e, at.X, at.Y)
			}
		}
	default:
		return false
	}
	return true
}

// 사료 속 거리의 축척 복원이 아니라 임무 목표에 맞춘 전술 지도다.
func ancientTerrain56(c *mapCtx, s *Scn) {
	n := float64(c.n)
	// 모든 거점은 육지에 놓고 해군 임무는 아래쪽에 연결된 강어귀를 둔다.
	for i, t := range c.g.Map.T {
		if t.Water() {
			c.g.Map.T[i] = TGrass
		}
	}
	if s.Profile56 == "D" || s.Code56 == "BG01" {
		for y := int(n * .65); y < c.n; y++ {
			for x := 0; x < c.n; x++ {
				c.set(x, y, TWater)
			}
		}
		c.river([]fpt{{n * .5, 0}, {n * .52, n * .28}, {n * .5, n * .65}}, 4, 0, TWater)
		c.fords = append(c.fords, [3]float64{n * .51, n * .27, 8}, [3]float64{n * .5, n * .49, 8})
	} else if s.Map == "tarno_confluence" || s.Map == "maset_confluence" {
		c.river([]fpt{{n * .52, 0}, {n * .48, n * .4}, {n * .55, n}}, 2.5, 0, TWater)
		c.fords = append(c.fords, [3]float64{n * .5, n * .24, 7}, [3]float64{n * .5, n * .52, 8}, [3]float64{n * .53, n * .78, 8})
	} else if s.Map == "belnia_shelf" {
		c.peakRidge(fpt{n * .48, n * .32}, fpt{n * .53, n * .47}, 3, 0, false)
		c.peakRidge(fpt{n * .5, n * .6}, fpt{n * .55, n * .72}, 3, 0, false)
	}
	// 보급 지점과 분기 길을 숲이 완전히 막지 않게 한다.
	points := []fpt{{n * .18, n * .48}, {n * .35, n * .24}, {n * .35, n * .76}, {n * .7, n * .48}}
	for _, f := range s.Facs {
		points = append(points, regionAt(c.n, f.At))
	}
	for _, t := range s.Tokens56 {
		points = append(points, regionAt(c.n, t.At))
	}
	sort.SliceStable(points, func(i, j int) bool { return points[i].X < points[j].X })
	for k := 1; k < len(points); k++ {
		a, b := points[k-1], points[k]
		steps := int(math.Hypot(b.X-a.X, b.Y-a.Y)*2) + 1
		for j := 0; j <= steps; j++ {
			f := float64(j) / float64(steps)
			c.stamp(a.X+(b.X-a.X)*f, a.Y+(b.Y-a.Y)*f, 3, TDirt, func(t Terrain) bool { return !t.Water() })
		}
	}
}

func campaignCivName56(camp, key string, ancient bool) string {
	if camp == "촉한 건국기" || camp == "위의 패업" || camp == "강동의 3대" || camp == "제갈공명" {
		switch key {
		case "caowei":
			return "위"
		case "dongwu":
			return "오"
		case "shuhan":
			return "촉"
		}
	}
	return dispCivName(key, ancient)
}
