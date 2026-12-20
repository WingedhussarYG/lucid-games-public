package main

import (
	"sort"
)

type accessNode55 struct {
	Age      int `json:"age"`
	Building int `json:"building"`
	Parent   int `json:"parent"`
}
type accessCiv55 struct {
	Tech     map[int][]accessNode55 `json:"tech"`
	Unit     map[int][]accessNode55 `json:"unit"`
	Building map[int][]accessNode55 `json:"building"`
}

var civAccess55 map[string]accessCiv55

func sourceBuildingKind55(c *CivData, id int) BKind {
	if id == 1808 {
		return BTownCenter
	}
	for k := BKind(0); k < NumBKinds; k++ {
		if bdefs[k].DataID == id || civVariant(c, k) == id {
			return k
		}
	}
	return -1
}

func researchAt55(c *CivData, t TechDef, b BKind) bool {
	// 153015: 전향·시나리오 지급 자원 캠프에서도 자기 문명의 연구를 한다.
	if (b == BLumber || b == BMining || b == BMill) && t.Bld == b {
		return true
	}
	nodes := civAccess55[c.Key].Tech[t.ID]
	if len(nodes) == 0 {
		return techAt(c, t.Bld, b)
	}
	for _, n := range nodes {
		if sourceBuildingKind55(c, n.Building) == b {
			return true
		}
	}
	return false
}

func buildingAge55(c *CivData, k BKind) int {
	id := bdefs[k].DataID
	if v := civVariant(c, k); v != 0 {
		id = v
	}
	if ns := civAccess55[c.Key].Building[id]; len(ns) > 0 {
		return ns[0].Age
	}
	return bdefs[k].Age
}

// 일반 대전·캠페인은 문명별 기술표를 따른다. 전체 기술은 샌드박스에서만 명시적으로 선택한다.
func restrictSettings55(s *Settings) {
	if s.Campaign != nil && s.Campaign.Ancient {
		s.Ancient = true
	}
	if s.Campaign != nil || s.Mode == "campaign" {
		s.Sandbox = false
	}
	if !s.Sandbox {
		s.AllTech = false
	}
}

func ownsProduction55(p *Player, b *Ent) bool {
	return p != nil && b != nil && b.T == EBuilding && b.Owner == p.ID && b.Built && !b.Dead
}

func allowedResearch55(p *Player, id int) bool {
	return id >= 101 && id <= 103 || p.Civ.HasTech(id)
}

// 무료 연구도 보유 문명·시대·선행 기술을 확인한다. 지도에 배치된 영웅과 전향 유닛은 제한하지 않는다.
func researchAge55(p *Player, t TechDef) int {
	if ns := civAccess55[p.Civ.Key].Tech[t.ID]; len(ns) > 0 {
		return ns[0].Age
	}
	return t.Age
}

func sourceUnit55(c *CivData, id int) int {
	if id == singiID {
		return 827
	}
	if id == singiEID {
		return 829
	}
	if id == hwachaID {
		if c.HasUnit(1904) {
			return 1904
		}
		return 280
	}
	if id == heavyHwachaID {
		if c.HasUnit(1907) {
			return 1907
		}
		return 550
	}
	return id
}

func lineRules55(c *CivData, l Line) Line {
	if l.Key == "pullrope" && c.Ancient != AncientNone {
		l.Bld, l.Ages = BCastle, []int{3}
		return l
	}
	if l.Tiers[0][0] == 1811 {
		l.Bld = BBarracks
		return l
	}
	if c.Key == "yamato_court" && (l.Key == "knight" || l.Key == "scout" || l.Key == "mountedbow") {
		for i := range l.Ages {
			l.Ages[i] = 3
		}
		return l
	}
	for i, tier := range l.Tiers {
		ns := civAccess55[c.Key].Unit[sourceUnit55(c, tier[0])]
		if len(ns) == 0 {
			continue
		}
		l.Ages[i] = ns[0].Age
		if i == 0 {
			if k := sourceBuildingKind55(c, ns[0].Building); k >= 0 {
				l.Bld = k
			}
		}
	}
	return l
}

func unitResearchReady55(p *Player, uid int) (bool, string) {
	if p.Civ.ancientArms() && ancientReplacement(uid) != 0 {
		return false, "이 문명은 지을 수 없음"
	}
	if !ancientUnitReady52(p, uid) {
		return false, "바퀴 필요"
	}
	req := 0
	switch uid {
	case 5, 36, 1709, 420, 691:
		req = 47
	}
	if req != 0 && !p.Techs[req] {
		return false, techNameFor(p, req) + " 필요"
	}
	return true, ""
}

// 생산 예약은 현재 승급 단계만 받는다. 이미 예약된 하위 단계는 완료 시 현재 단계로 생산한다.
func trainUnit55(p *Player, b *Ent, uid int, queued bool) (int, bool) {
	if !ownsProduction55(p, b) || !p.Civ.HasUnit(uid) || GD.Units[uid] == nil {
		return 0, false
	}
	if ok, _ := unitResearchReady55(p, uid); !ok {
		return 0, false
	}
	bk := tacProdKind(p, b)
	for _, l := range LinesFor(p.Civ) {
		if !lineAtB(p.Civ, l, bk) || p.tac && !tacLineOK(l) {
			continue
		}
		t := clampi(p.Tier[l.Key], 0, len(l.Tiers)-1)
		if ok, _ := productionReady551(p, l, t, bk); !ok {
			continue
		}
		for i, tier := range l.Tiers {
			if tier[0] == uid && (i == t || queued && i < t) {
				return l.Tiers[t][0], true
			}
		}
	}
	return 0, false
}

func (g *Game) researchOption55(p *Player, b *Ent, id int, line string, queued bool) (TechOpt, bool) {
	if !ownsProduction55(p, b) {
		return TechOpt{}, false
	}
	if queued {
		cp := *p
		cp.Busy = map[int]bool{}
		p = &cp
	}
	for _, o := range g.TechOptions(p, b) {
		if o.ID == id && o.Line == line {
			return o, o.OK
		}
	}
	return TechOpt{}, false
}

// 이전 저장의 제한 밖 연구를 다시 적용하지 않는다. 진행·자원·기존 군대는 보존한다.
func restoreResearch55(p *Player, saved map[int]bool) map[int]bool {
	out := map[int]bool{}
	for id, done := range saved {
		if id == 9413 {
			id = techTranshum
		}
		if id == 47 && p.Civ.ancientArms() {
			id = techArrowheads
		}
		if done && allowedResearch55(p, id) {
			out[id] = true
		}
	}
	return out
}

func clampTiers55(p *Player) {
	next := map[string]int{}
	for _, l := range LinesFor(p.Civ) {
		t := clampi(p.Tier[l.Key], 0, len(l.Tiers)-1)
		for t > 0 && p.Age < l.Ages[t] {
			t--
		}
		next[l.Key] = t
	}
	p.Tier = next
}

func (g *Game) cleanQueues55() {
	for _, p := range g.P {
		p.Busy = map[int]bool{}
		clampTiers55(p)
	}
	for _, b := range g.Ents {
		if b.T != EBuilding || b.Owner < 0 || b.Owner >= len(g.P) {
			continue
		}
		p := g.P[b.Owner]
		kept := b.BQueue[:0]
		for _, q := range b.BQueue {
			ok := false
			if q.Unit != 0 {
				_, ok = trainUnit55(p, b, q.Unit, true)
			} else if !p.Busy[q.Tech] {
				_, ok = g.researchOption55(p, b, q.Tech, q.Line, true)
			}
			if !ok {
				p.Refund(q.Cost)
				if q.Hero {
					delete(p.HeroMade, q.Unit)
				}
				continue
			}
			kept = append(kept, q)
			if q.Tech != 0 {
				p.Busy[q.Tech] = true
			}
		}
		b.BQueue = kept
	}
}

func sortedFreeTechs55(p *Player) []int {
	ids := make([]int, 0, len(p.Eco.FreeTechs))
	for id := range p.Eco.FreeTechs {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	return ids
}

// 고유 유닛 설명에서 정예 이름을 빠뜨렸어도 원본 승급 연결이 있으면 그 단계를 복구한다.
func fixUnitUpgrades55() {
	for _, c := range GD.Civs {
		for i, uu := range c.UU {
			if uu.Elite != 0 && !c.HasUnit(uu.Elite) {
				c.UU[i].Elite = 0
				uu.Elite = 0
			}
			if uu.Elite != 0 {
				continue
			}
			for id, ns := range civAccess55[c.Key].Unit {
				if !c.HasUnit(id) || GD.Upgrades[id] == nil {
					continue
				}
				for _, n := range ns {
					if n.Parent == uu.ID {
						c.UU[i].Elite = id
					}
				}
			}
		}
	}
}
