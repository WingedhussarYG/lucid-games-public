package main

// 기존 군대, 생산 예약, 정예 연구를 새 문명의 같은 단계로 함께 옮긴다.
func migrateSave57(s *SaveGame) {
	if s.RulesRevision >= 57 {
		return
	}
	remap := func(key string, id int) int {
		switch key {
		case "gothia":
			if id == 41 || id == 759 {
				return 2708
			}
			if id == 555 || id == 761 {
				return 2709
			}
		case "rusnorse":
			if id == 2708 {
				return 41
			}
			if id == 2709 {
				return 555
			}
		case "haedong":
			if id == 442 {
				return panokseon57
			}
		case "osman":
			if id == 569 {
				return sipahi57
			}
		}
		return id
	}
	line := func(key, value string) string {
		pairs := [][2]int{}
		if key == "gothia" {
			pairs = append(pairs, [2]int{41, 2708})
		}
		if key == "rusnorse" {
			pairs = append(pairs, [2]int{2708, 41})
		}
		for _, pair := range pairs {
			if value == "uu:"+GD.Units[pair[0]].Int {
				return "uu:" + GD.Units[pair[1]].Int
			}
		}
		return value
	}
	for i := range s.Players {
		p := &s.Players[i]
		if p.CivKey == "AncPersians" {
			p.CivKey = "achaemenid"
		}
		for k, v := range p.Tier {
			if n := line(p.CivKey, k); n != k {
				delete(p.Tier, k)
				p.Tier[n] = v
			}
		}
		for id, v := range p.Techs {
			if id < 0 {
				if n := -remap(p.CivKey, -id); n != id {
					delete(p.Techs, id)
					p.Techs[n] = v
				}
			}
		}
	}
	for i := range s.S.Players {
		if s.S.Players[i].CivKey == "AncPersians" {
			s.S.Players[i].CivKey = "achaemenid"
		}
	}
	for i := range s.Ents {
		e := &s.Ents[i]
		if e.E.Owner < 0 || e.E.Owner >= len(s.Players) {
			continue
		}
		key := s.Players[e.E.Owner].CivKey
		e.UID = remap(key, e.UID)
		for j := range e.E.BQueue {
			q := &e.E.BQueue[j]
			q.Unit = remap(key, q.Unit)
			if q.Tech < 0 {
				q.Tech = -remap(key, -q.Tech)
			}
			q.Line = line(key, q.Line)
		}
	}
}

func loadCampaign57(s SaveGame) *Mission {
	if s.CampaignLegacyLevant62 && campData[s.CI].Name == levantName62 {
		if m := loadLevantLegacy62(s.CI); m != nil {
			return m
		}
	}
	if campData[s.CI].Civ == "yamato_court" && (s.RulesRevision < 57 || s.CampaignLegacyYamato57) {
		current := campData[s.CI].Ms[s.MI]
		campData[s.CI].Ms[s.MI] = legacyYamato57().Ms[s.MI]
		m := buildMission(s.CI, s.MI)
		campData[s.CI].Ms[s.MI] = current
		m.legacyYamato57 = true
		return m
	}
	return loadCampaign56(s.CI, s.MI, s.RulesRevision, s.CampaignLegacy56)
}

func (g *Game) yamatoTeam57(owner int) bool {
	for _, p := range g.P {
		if !p.Defeated && p.Civ.Key == "yamato_court" && g.Allied(owner, p.ID) {
			return true
		}
	}
	return false
}
