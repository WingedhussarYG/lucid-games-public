package main

var teamUnits = map[string][]int{
	"Berbers":    {1010, 1012},
	"Italians":   {882},
	"Vietnamese": {1155},
}

func playerCiv(c *CivData, allTech, ancient bool) *CivData {
	if c.SF != nil {
		allTech, ancient = false, false
	}
	n := *c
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
			if o.Key == c.Key || !civAllowedRaw(o, ancient) {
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
			if !civAllowedRaw(o, ancient) {
				continue
			}
			for id := range o.unitSet {
				if !otherUU[id] && (id != goliCartID || c.unitSet[id]) {
					n.unitSet[id] = true
				}
			}
			for id := range o.techSet {
				if !otherUT[id] {
					n.techSet[id] = true
				}
			}
			for id := range o.bldSet {
				if !uniqueBlds[id] {
					n.bldSet[id] = true
				}
			}
		}

		for _, ids := range teamUnits {
			for _, id := range ids {
				n.unitSet[id] = true
			}
		}
		ancientTrim(&n)

		if isEastAsian(c) {
			for _, id := range []int{280, 550, 588} {
				delete(n.unitSet, id)
			}
		} else {
			delete(n.unitSet, hwachaID)
			delete(n.unitSet, heavyHwachaID)
		}
	}
	if ancient && c.Ancient == AncientNone {
		eraize(&n)
	}
	return &n
}

func (g *Game) refreshTeamUnits() {
	g.v21RefreshTeamBonuses()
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
	}
}
