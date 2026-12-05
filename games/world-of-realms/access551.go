package main

// 같은 병종에 생산 건물별 ID가 따로 붙어도 승급 단계는 공유한다.
// 쿠만 용병 1260은 수량 제한이 있는 별도 보상이라 여기에 넣지 않는다.
var productionAliases551 = map[int]int{
	1658: 1660, 1659: 1661, 93: 1786, 358: 1787, 359: 1788,
	1225: 1254, 1227: 1255, 41: 759, 555: 761, 755: 886, 757: 887,
}

// 생산 시대는 건물별로 다를 수 있다. 사전트는 주탑에서 봉건, 성에서 성주부터다.
func productionAge551(c *CivData, l Line, tier int, k BKind) (int, bool) {
	if tier < 0 || tier >= len(l.Tiers) {
		return 0, false
	}
	if isModLine(l) { // a user mod's production line (mods.go): its own building and age
		return l.Ages[tier], k == l.Bld
	}
	uid := l.Tiers[tier][0]
	if uid == publicCommanders[c.Key] {
		return l.Ages[tier], k == BCastle
	}
	if uid == publicAdmirals[c.Key] {
		return l.Ages[tier], k == BDock
	}
	if k == BCastle {
		return 0, false
	}
	if c.IsUU(uid) || l.Key == "counterweight" || l.Key == "sapper" {
		return l.Ages[tier], k == l.Bld
	}
	if uid == tractionTreb58 && c.Ancient != AncientNone {
		return 3, k == BSiege
	}
	if uid == 1811 {
		return 2, k == BBarracks
	}
	if c.Key == "gothia" && (uid == 2708 || uid == 2709) {
		return l.Ages[tier], k == BCastle || k == BStable
	}
	id := sourceUnit55(c, uid)
	known := false
	for _, uid := range []int{id, productionAliases551[id]} {
		for _, n := range civAccess55[c.Key].Unit[uid] {
			known = true
			if sourceBuildingKind55(c, n.Building) == k {
				return n.Age, true
			}
		}
	}
	// 고대·시암·팀 공유·명시적 모든 기술 유닛은 기존 계열을 사용한다.
	return l.Ages[tier], !known && l.Bld == k
}

func productionResearch551(p *Player, uid int, k BKind) int {
	switch {
	case p.Civ.Key == "gothia" && (uid == 2708 || uid == 2709) && k == BStable:
		return 16 // 무질서
	case p.Civ.Key == "hunnic" && (uid == 755 || uid == 757) && k == BStable:
		return 483 // 습격
	}
	return 0
}

func productionReady551(p *Player, l Line, tier int, k BKind) (bool, string) {
	age, at := productionAge551(p.Civ, l, tier, k)
	if p.RagnarChapter59 > 0 {
		uid := l.Tiers[tier][0]
		if p.RagnarChapter59 == 1 && uid == 250 && k == BDock {
			age, at = 1, true
		}
		if p.RagnarChapter59 == 4 && !p.RagnarHorses59 && GD.Units[uid] != nil && GD.Units[uid].Cat == "cavalry" {
			return false, "말 확보가 필요합니다."
		}
	}
	if !at {
		return false, "이 문명은 지을 수 없음"
	}
	if p.tac && l.Hero {
		age = 0 // 전술 전투: 지휘관은 처음부터 본부에서 부른다
	}
	if p.Age < age {
		return false, p.AgeName(age) + " 필요"
	}
	uid := l.Tiers[tier][0]
	if req := productionResearch551(p, uid, k); !p.Civ.IsUU(uid) && req != 0 && !p.Techs[req] {
		return false, techNameFor(p, req) + " 필요"
	}
	return unitResearchReady55(p, uid)
}

func upgradeAt551(c *CivData, l Line, k BKind) bool {
	return lineAtB(c, l, k)
}

func unitHero551(p *Player, uid int) bool {
	for _, l := range LinesFor(p.Civ) {
		if l.Hero {
			for _, tier := range l.Tiers {
				if tier[0] == uid {
					return true
				}
			}
		}
	}
	return false
}
