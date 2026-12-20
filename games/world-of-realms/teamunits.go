package main

// 플레이어마다 나라 데이터를 복제해 쓴다: 팀 보너스로 생기는 유닛, '모든 기술' 설정을 플레이어별로 반영하기 위해서다.

var teamUnits = map[string][]int{}

// playerCiv: 나라 데이터 복제. allTech면 다른 나라의 고유 유닛·고유 기술을 뺀 모든 유닛·기술·건물을 쓸 수 있다.
func playerCiv(c *CivData, allTech, ancient bool) *CivData {
	n := *c
	n.ancientBattle = ancient
	describeCiv58(&n)
	n.unitSet, n.techSet, n.bldSet = map[int]bool{}, map[int]bool{}, map[int]bool{}
	for k, v := range c.unitSet {
		n.unitSet[k] = v
	}
	for k, v := range c.techSet {
		n.techSet[k] = v
	}
	for k, v := range c.bldSet {
		n.bldSet[k] = v
	}
	if allTech {
		otherUU, otherUT := map[int]bool{}, map[int]bool{}
		for _, o := range GD.Civs {
			if o.Key == c.Key || !civAllowed(o, ancient) {
				continue
			}
			for _, u := range o.UU {
				otherUU[u.ID] = true
				if u.Elite != 0 {
					otherUU[u.Elite] = true
				}
			}
			for _, t := range o.UT {
				otherUT[t.ID] = true
			}
		}
		for _, o := range GD.Civs {
			if !civAllowed(o, ancient) {
				continue
			}
			for id := range o.unitSet {
				if !otherUU[id] && (id != muleCartID || c.unitSet[id]) {
					n.unitSet[id] = true
				}
			}
			for id := range o.techSet {
				if !otherUT[id] {
					n.techSet[id] = true
				}
			}
			for id := range o.bldSet {
				if !uniqueBlds[id] { // 다른 문명의 고유 건물은 빼고
					n.bldSet[id] = true
				}
			}
		}
		// 팀 공유 유닛(다른 나라 고유 유닛이라도 일반 건물에서 나오는 것)은 모든 기술에 포함
		for _, ids := range teamUnits {
			for _, id := range ids {
				n.unitSet[id] = true
			}
		}
		ancientTrim(&n)
		// 동아시아는 망고넬 투석기 대신 신기전 화차, 그 밖의 나라는 신기전 화차 없음
		if isEastAsian(c) {
			for _, id := range []int{280, 550, 588} {
				delete(n.unitSet, id)
			}
		} else {
			delete(n.unitSet, hwachaID)
			delete(n.unitSet, heavyHwachaID)
		}
	}
	if ancient && (c.Ancient == AncientNone || inString57(c.Key, "roma", "caowei", "shuhan", "dongwu")) {
		eraize(&n) // 고대 캠페인에 나오는 일반 문명은 그 시대 병종으로
		if c.Ancient == AncientOnly {
			n.Name = c.Name
			n.Ancient = AncientOnly
		}
	}
	if ancient {
		setAncientResearch52(&n)
	}
	n.unitSet[sheepUnitID], n.bldSet[barnData58] = true, true
	if n.Ancient != AncientNone {
		n.unitSet[tractionTreb58] = true
	}
	// 항구는 제해권을 연구해야 선착장을 대체한다. 문명 목록에 있다는 이유로 미리 지급하지 않는다.
	delete(n.bldSet, bHarbor)
	n.filterAncientArms()
	return &n
}

// refreshTeamUnits: 동맹(같은 팀 포함) 가운데 팀 보너스 유닛을 가진 나라가 있으면 그 유닛을 쓸 수 있게 한다.
func (g *Game) refreshTeamUnits() {
	defer g.refreshTeamBonuses58()
	for _, p := range g.P {
		for owner, ids := range teamUnits {
			if p.Civ.Key == owner {
				continue
			}
			has := g.S.AllTech
			for _, q := range g.P {
				if q.ID != p.ID && q.Civ.Key == owner && !q.Defeated && g.Allied(p.ID, q.ID) {
					has = true
				}
			}
			for _, id := range ids {
				if has {
					p.Civ.unitSet[id] = true
				} else {
					delete(p.Civ.unitSet, id)
				}
			}
		}
		p.Civ.filterAncientArms()
	}
}
