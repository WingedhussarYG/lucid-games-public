package main

import "strconv"

// The recruitment catalogue is separate from campaign setup. Previously saved
// scenario unit IDs remain valid, including named heroes placed by missions.
var publicCommanders = map[string]int{}
var publicAdmirals = map[string]int{}

func addPublicCommanders() {
	for _, civ := range GD.Civs {
		land, sea := 0, 0
		for _, camp := range campData {
			if camp.Civ != civ.Key {
				continue
			}
			for _, mission := range camp.Ms {
				for _, hero := range mission.Heroes {
					id := campaignHeroID(hero.Name)
					unit := GD.Units[id]
					if unit == nil {
						continue
					}
					if unit.Cat == "ship" {
						if sea == 0 {
							sea = id
						}
					} else if land == 0 {
						land = id
					}
				}
			}
		}
		if land == 0 {
			base := GD.Units[38]
			if civ.Ancient == AncientOnly && GD.Units[aCavalry] != nil {
				base = GD.Units[aCavalry]
			}
			unit := *base
			land = 98000 + civ.Index
			unit.ID = land
			unit.Name = commanderNames[civ.Key] // 문명별 역사 지휘관(public_commander_names.go)
			if unit.Name == "" {
				unit.Name = "지휘관"
			}
			unit.Desc = "문명 원정군을 지휘합니다."
			if d, ok := commanderLegend[civ.Key]; ok {
				unit.Desc = d
			}
			GD.Units[land] = &unit
		}
		publicCommanders[civ.Key] = land
		if sea != 0 {
			publicAdmirals[civ.Key] = sea
		}
		for _, id := range []int{land, sea} {
			if id == 0 {
				continue
			}
			unit := GD.Units[id]
			unit.Cost = Cost{F: 120, G: 90}
			unit.Time = 65
			civ.unitSet[id] = true
		}
	}
}

func publicProductionBuilding(unit *UnitData) BKind {
	switch unit.Cat {
	case "ship":
		return BDock
	case "siege":
		return BSiege
	case "archer", "horsearcher":
		return BArchery
	case "cavalry", "elephant", "camel":
		return BStable
	case "monk":
		return BMonastery
	}
	return BBarracks
}

func publicProductionLines(c *CivData, lines []Line) []Line {
	for i := range lines {
		l := &lines[i]
		if l.Bld == BCastle {
			l.Bld = publicProductionBuilding(GD.Units[l.Tiers[0][0]])
		}
	}
	for _, item := range []struct {
		id int
		at BKind
	}{{publicCommanders[c.Key], BCastle}, {publicAdmirals[c.Key], BDock}} {
		if item.id != 0 && (!c.ancientArms() || c.HasUnit(item.id)) {
			lines = append(lines, Line{Key: "commander:" + strconv.Itoa(item.id), Bld: item.at, Tiers: [][]int{{item.id}}, Ages: []int{2}, Hero: true})
		}
	}
	return lines
}

// commanderIDs: 문명의 지휘관(요새)·배 지휘관(선착장) 유닛 ID. 지휘 효과(commander_aura.go)가 쓴다.
func commanderIDs(c *CivData) (int, int) {
	if c == nil {
		return 0, 0
	}
	return publicCommanders[c.Key], publicAdmirals[c.Key]
}

// aiCommander: 컴퓨터가 요새(선착장)에서 지휘관을 부른다. 살아 있거나 대기열에 있으면 다시 부르지 않는다.
// 캠페인·전술 전투에서는 부르지 않는다(지휘 효과도 일반 게임에만 있다).
func (a *AI) aiCommander(g *Game, p *Player, b *Ent, lines []Line) int {
	if g.S.Campaign != nil || g.Tac != nil {
		return 0
	}
	land, sea := commanderIDs(p.Civ)
	for _, l := range lines {
		uid := l.Tiers[0][0]
		if !l.Hero || uid == 0 || uid != land && uid != sea || !lineAtB(p.Civ, l, b.BK) {
			continue
		}
		if ready, _ := productionReady551(p, l, 0, b.BK); !ready || g.heroPresent58(p.ID, uid) || !p.CanAfford(p.UnitCost(GD.Units[uid])) {
			continue
		}
		return uid
	}
	return 0
}
