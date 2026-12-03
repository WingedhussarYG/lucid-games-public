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
			unit.Name = civ.Name + " 지휘관"
			unit.Desc = "문명 원정군을 지휘합니다."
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
		if item.id != 0 {
			lines = append(lines, Line{Key: "commander:" + strconv.Itoa(item.id), Bld: item.at, Tiers: [][]int{{item.id}}, Ages: []int{2}, Hero: true})
		}
	}
	return lines
}
