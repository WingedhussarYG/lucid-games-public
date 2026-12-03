package main

func applyCivBonuses(g *Game, p *Player) {
	k := p.Civ.Key
	e := &p.Eco
	if p.Civ.SF != nil {
		applySFBonuses(p)
		sfEcoExtra(p)
	}
	switch k {
	case "Britons":
		e.ShepherdMul = 1.25
		e.BldCost[BTownCenter] = 0.85
		p.mod(selFootArc, "rng", 0)
	case "Byzantines":
		e.BldHP = 0.1
		p.mul(selOr(selCamel, selOr(selSpear, selSkirm)), "cost", 0.75)
		e.FreeTechs[8], e.FreeTechs[280] = true, true
	case "Celts":
		e.Gather[RWood] *= 1.15
		p.mul(selInf, "spd", 1.15)
		p.mul(selSiege, "reload", 0.8)
	case "Chinese":
		e.TechCost = 0.95
		e.PopBonus += 10
	case "Franks":
		e.Gather[RFood] *= 1.1
		e.FreeTechs[14], e.FreeTechs[13], e.FreeTechs[12] = true, true, true
		p.mul(selMounted, "hp", 1.2)
		e.BldCost[BCastle] = 0.85
	case "Goths":
		p.mul(selInf, "cost", 0.85)
		e.FreeTechs[22] = true
		e.HuntBonus = 0.15
	case "Japanese":
		e.BldCost[BMill], e.BldCost[BLumber], e.BldCost[BMining] = 0.5, 0.5, 0.5
		p.mul(selInf, "reload", 0.75)
		e.FishMul = 1.1
	case "Mongols":
		e.Gather[RFood] *= 1.1
		p.mul(selCavArc, "reload", 0.8)
	case "Persians":
		p.Res[0] += 50
		p.Res[1] += 50
		e.TrainSpeed[BTownCenter] *= 1.05
	case "Saracens":
		p.mul(selCamel, "hp", 1.25)
		p.mul(selGalley, "reload", 0.8)
	case "Teutons":
		e.BldCost[BFarm] = 0.6
		p.mod(selOr(selInf, selCav), "ma", 1)
		e.FreeTechs[322], e.FreeTechs[441] = true, true
	case "Turks":
		e.Gather[RGold] *= 1.2
		p.mul(selGun, "hp", 1.25)
		e.FreeTechs[47] = true
	case "Vikings":
		e.FreeTechs[213], e.FreeTechs[249] = true, true
		p.mul(selInf, "hp", 1.1)
		p.mul(selShip, "cost", 0.85)
	case "Aztecs":
		p.Res[2] += 50
		e.CarryBonus += 3
		for _, b := range []BKind{BBarracks, BArchery, BStable, BCastle, BSiege} {
			e.TrainSpeed[b] *= 1.15
		}
	case "Huns":
		e.NoHouses = true
		p.Res[1] -= 100
		p.mul(selCavArc, "cost", 0.9)
	case "Koreans":
		e.Gather[RStone] *= 1.2
		p.mod(selVil, "los", 3)
		p.mul(selOr(selArcher, selInf), "costw", 0.5)
	case "Mayans":
		e.Gather[RFood] *= 1.05
		e.Gather[RWood] *= 1.05
		e.Gather[RGold] *= 1.05
		e.Gather[RStone] *= 1.05
		p.mul(selFootArc, "cost", 0.85)
	case "Spanish":
		e.BuildSpeed += 0.3
		p.mul(selGun, "reload", 0.85)
	case "Incas":
		e.PopBonus += 5
		e.BldCost[BCastle] = 0.85
		p.mul(selMil, "costf", 0.8)
	case "Hindustanis":
		p.mul(selVil, "cost", 0.85)
		p.mul(selCamel, "reload", 0.8)
		p.mod(selGun, "ma", 1)
		p.mod(selGun, "pa", 1)
	case "Italians":
		e.AgeCost = 0.85
		p.mod(selFootArc, "ma", 1)
		p.mod(selFootArc, "pa", 1)
		p.mul(selGun, "cost", 0.8)
	case "Magyars":
		e.FreeTechs[67], e.FreeTechs[68], e.FreeTechs[75] = true, true, true
		p.mul(selScout, "cost", 0.85)
	case "Slavs":
		e.Gather[RFood] *= 1.1
		e.FreeTechs[602], e.FreeTechs[875] = true, true
		p.mul(selSiege, "cost", 0.85)
		p.mul(selMonk, "spd", 1.2)
	case "Berbers":
		p.mul(selVil, "spd", 1.1)
		p.mul(selShip, "spd", 1.1)
		p.mul(selMounted, "cost", 0.85)
	case "Ethiopians":
		p.mul(selFootArc, "reload", 0.85)
		e.FreeTechs[-359] = true
	case "Malians":
		for _, b := range []BKind{BHouse, BMill, BLumber, BMining, BBarracks, BArchery, BStable, BMarket, BBlacksmith, BMonastery, BUniversity, BDock} {
			e.BldCost[b] = 0.85
		}
		e.Gather[RGold] *= 1.1
		p.mod(selInf, "pa", 1)
	case "Portuguese":
		p.mul(selMil, "costg", 0.8)
		p.mul(selShip, "hp", 1.1)
		e.ResearchSpd = 1.25
	case "Burmese":
		e.FreeTechs[202], e.FreeTechs[203], e.FreeTechs[221] = true, true, true
		p.mod(selEle, "ma", 1)
		p.mod(selEle, "pa", 1)
	case "Khmer":
		p.mul(selEle, "spd", 1.15)
		e.Gather[RFood] *= 1.05
	case "Malay":
		e.AgeCost = 0.9
		e.FreeTechs[74], e.FreeTechs[76], e.FreeTechs[77] = true, true, true
		e.FishMul = 1.2
	case "Vietnamese":
		p.mul(selFootArc, "hp", 1.2)
		e.FreeTechs[315] = true
		p.RevealAll = false
	case "Bulgarians":
		e.FreeTechs[-75], e.FreeTechs[-77], e.FreeTechs[-473], e.FreeTechs[-567] = true, true, true, true
		e.BldCost[BTownCenter] = 0.75
	case "Cumans":
		p.mul(selMounted, "spd", 1.05)
		e.BldCost[BArchery], e.BldCost[BStable] = 0.6, 0.6
	case "Lithuanians":
		p.Res[0] += 150
		p.mul(selOr(selSpear, selSkirm), "spd", 1.1)
	case "Tatars":
		e.HuntBonus = 0.5
		e.FreeTechs[437], e.FreeTechs[436] = true, true
	case "Burgundians":
		e.TechCost = 0.9
		p.mul(selGun, "atk", 1.25)
	case "Sicilians":
		p.Res[3] += 100
		e.FarmFood += 50
		e.BuildSpeed += 0.5
		p.mod(selMil, "convres", 0.2)
	case "Bohemians":
		e.FreeTechs[55], e.FreeTechs[182], e.FreeTechs[278], e.FreeTechs[279] = true, true, true, true
		p.mul(selSpear, "atk", 1.25)
	case "Poles":
		p.mod(selVil, "regen", 15)
		e.StoneGold = 0.1
		p.mul(selScout, "costf", 0.85)
	case "Bengalis":
		p.mod(selEle, "convres", 0.5)
		p.mod(selMonk, "ma", 3)
		p.mod(selMonk, "pa", 3)
		p.mod(selShip, "regen", 15)
	case "Dravidians":
		e.FishMul = 1.15
		p.mul(selSkirm, "reload", 0.8)
		p.mul(selSiege, "costw", 0.67)
	case "Gurjaras":
		e.ShepherdMul = 1.2
		p.mul(selMounted, "atk", 1.1)
	case "Romans":
		p.mul(selVil, "work", 1.05)
		p.mod(selInf, "ma", 1)
		p.mod(selInf, "pa", 1)
		p.mul(func(u *UnitData) bool { return u.Int == "h_bolt_engine" || u.Int == "h_heavy_bolt_engine" }, "costg", 0.5)
	case "Armenians":
		p.mul(func(u *UnitData) bool { return u.ID == goliCartID }, "cost", 0.75)
		p.mod(selGalley, "proj", 1)
		p.mul(selInf, "hp", 1.05)
	case "Georgians":
		p.mod(selMounted, "regen", 8)
		e.BldHP = 0.1
	case "Jurchens":
		p.mul(selMounted, "reload", 0.8)
		e.HuntBonus = 0.2
	case "Khitans":
		p.mul(selOr(selSkirm, selOr(selSpear, selScout)), "time", 0.87)
	case "Shu":
		e.WoodGold = 0
		e.Gather[RWood] *= 1.1
		p.mul(selSiege, "spd", 1.1)
	case "Wei":
		p.mul(selMounted, "hp", 1.15)
		p.mul(func(u *UnitData) bool { return u.Int == "h_traction_engine" || u.Int == "h_storeyed_tower_ship" }, "cost", 0.75)
	case "Wu":
		p.mod(selInf, "regen", 10)
		e.FreeTechs[374], e.FreeTechs[375] = true, true
	case "Mapuche":
		e.DropBonus = 0.05
		e.GoldPerKill = 3
		p.mod(selOr(selInf, selSkirm), "hp", 5)
	case "Muisca":
		e.BldCost[BMill] = 0.67
		e.AgeCost = 0.85
		p.mod(selFootArc, "ma", 1)
		e.FreeTechs[48], e.FreeTechs[15] = true, true
	case "Tupi":
		for i := range p.Res {
			p.Res[i] += 25
		}
		p.mod(selMil, "hp", 0)
	case "Danes":
		e.DropBonus = 0.05
		e.LootPct = 0.25
	case "Saxons":
		p.mul(selInf, "cost", 0.9)
		e.TowerArrows += 1
		e.CastleArrows += 2
	case "Varangians":
		e.ShepherdMul = 1.1
		e.HuntBonus = 0.1
		p.mul(selShip, "reload", 0.87)
	}

	for id := range e.FreeTechs {
		if id > 0 {
			if t := techByID[id]; t != nil && p.Civ.HasTech(id) {
				p.Techs[id] = true
				t.Apply(g, p)
			}
		}
	}
	p.invalidate()
	applyAncientBonuses(g, p)
}

func applyAgeBonuses(g *Game, p *Player) {
	switch p.Civ.Key {
	case "Britons":
		if p.Age >= 2 {
			p.mod(selFootArc, "rng", 1)
		}
	case "Ethiopians":
		p.Res[0] += 100
		p.Res[2] += 100
	case "Dravidians":
		p.Res[1] += 200
	case "Bengalis":
		for i := 0; i < 2 && !g.loading; i++ {
			for _, b := range g.Kuli {
				if b.T == EBuilding && b.BK == BTownCenter && b.Owner == p.ID && b.Built {
					x, y, _ := g.Map.FreeNear(int(b.X)+4, int(b.Y)+4, false)
					g.SpawnUnit(p.ID, 83, float64(x)+0.5, float64(y)+0.5)
					break
				}
			}
		}
	case "Burmese", "Gurjaras":
		p.mod(selInf, "atk", 1)
	case "Goths":
		if p.Age == 3 {
			p.PopMax += 10
		}
	case "Chinese", "Incas":
	case "Mayans":
		p.mul(selFootArc, "cost", 0.9)
	}
	g.refreshStats(p)
}

var utEffects = map[int]func(g *Game, p *Player){}

func ut(id int, f func(p *Player)) { utEffects[id] = func(g *Game, p *Player) { f(p) } }

func init() {
	uu := func(names ...string) func(u *UnitData) bool { return selInt(names...) }
	ut(3, func(p *Player) { p.mod(selFootArc, "rng", 1); p.Eco.TowerArrows += 1 })
	ut(461, func(p *Player) {
		p.mod(selInt("h_counterweight_engine_2", "h_counterweight_engine"), "blast", 1)
		p.mod(selInt("h_counterweight_engine_2", "h_counterweight_engine"), "acc", 30)
	})
	ut(464, func(p *Player) {
		p.mod(uu("h_flame_ship", "h_swift_flame_ship", "h_flame_oarship", "h_fire_siphon_ship"), "rng", 1)
	})
	ut(61, func(p *Player) {
		p.mod(uu("h_full_mail_lancer", "h_full_mail_lancer_v", "h_wolf_rider"), "trample", 0.5)
	})
	ut(482, func(p *Player) { p.Eco.TowerArrows += 1; p.Eco.CastleArrows += 2 })
	ut(5, func(p *Player) { p.mul(selSiege, "hp", 1.4) })
	ut(462, func(p *Player) { p.Eco.BldHP += 0.15 })
	ut(52, func(p *Player) {
		p.mul(uu("h_repeating_crossbow_soldier", "h_repeating_crossbow_soldier_v", "h_bolt_engine", "h_heavy_bolt_engine"), "atk", 1.25)
	})
	ut(1496, func(p *Player) { p.mul(selCavArc, "costg", 0.6) })
	ut(493, func(p *Player) { p.Eco.TrainSpeed[BStable] *= 1.4 })
	ut(16, func(p *Player) { p.Eco.TrainSpeed[BCastle] *= 1.2 })
	ut(457, func(p *Player) { p.Eco.TrainSpeed[BBarracks] *= 2 })
	ut(484, func(p *Player) { p.Eco.TowerArrows += 3 })
	ut(59, func(p *Player) { p.mul(selInt("h_counterweight_engine_2", "h_counterweight_engine"), "reload", 0.7) })
	ut(487, func(p *Player) {})
	ut(6, func(p *Player) { p.mul(selSiege, "spd", 1.5) })
	ut(488, func(p *Player) { p.mul(selArcher, "costg", 0); p.mul(selArcher, "costw", 1.5) })
	ut(7, func(p *Player) { p.Eco.CastleArrows += 2 })
	ut(28, func(p *Player) { p.mod(selMonk, "regen", 0) })
	ut(454, func(p *Player) {
		p.mul(selInt("h_counterweight_engine_2", "h_counterweight_engine", "h_stone_engine", "h_heavy_stone_engine", "h_siege_stone_engine"), "atk", 1.15)
	})
	ut(489, func(p *Player) { p.mod(selSiege, "ma", 4) })
	ut(11, func(p *Player) { p.Eco.CastleArrows += 3 })
	ut(491, func(p *Player) { p.mod(selCavArc, "hp", 20) })
	ut(10, func(p *Player) { p.mod(uu("h_stone_shot_gun", "h_cannon_sailer", "h_cannon_sailer_v"), "rng", 2) })
	ut(463, func(p *Player) { p.mod(selInf, "vs8", 5); p.mod(selInf, "vs30", 4) })
	ut(49, func(p *Player) { p.mod(selArcher, "atk", 1); p.mod(selGalley, "atk", 1) })
	ut(460, func(p *Player) { p.mod(selSkirm, "atk", 1); p.mod(selSkirm, "rng", 1) })
	ut(24, func(p *Player) { p.mod(selInf, "atk", 4) })
	ut(483, func(p *Player) { p.Eco.TrainSpeed[BStable] *= 1.1 })
	ut(21, func(p *Player) { p.Eco.RelicGold -= 0.5 })
	ut(486, func(p *Player) { p.Eco.TowerArrows += 1 })
	ut(445, func(p *Player) {
		p.mod(uu("h_stone_engine", "h_heavy_stone_engine", "h_siege_stone_engine", "h_armoured_tortoise_ship"), "rng", 1)
	})
	ut(485, func(p *Player) { p.mod(selSkirm, "proj", 1) })
	ut(4, func(p *Player) {
		p.mod(uu("h_feathered_runner", "h_feathered_warrior", "h_feathered_warrior_v"), "hp", 40)
	})
	ut(492, func(p *Player) { p.mod(selMonk, "rng", 1) })
	ut(440, func(p *Player) {
		p.mod(selVil, "hp", 40)
		p.mod(selVil, "atk", 6)
		p.mod(selVil, "ma", 2)
		p.mod(selVil, "pa", 2)
	})
	ut(516, func(p *Player) { p.mod(selSkirm, "atk", 1) })
	ut(517, func(p *Player) {
		p.mod(uu("h_huacaychaq_spearman", "Uh_huacaychaq_spearman", "h_sling_thrower"), "ma", 1)
		p.mod(uu("h_huacaychaq_spearman", "Uh_huacaychaq_spearman"), "pa", 1)
	})
	ut(506, func(p *Player) { p.Eco.Gather[RGold] *= 1.1 })
	ut(507, func(p *Player) { p.mod(uu("h_matchlock_soldier"), "rng", 2) })
	ut(499, func(p *Player) {})
	ut(902, func(p *Player) { p.mul(selGun, "atk", 1.15); p.mod(selGun, "acc", 20) })
	ut(514, func(p *Player) { p.mul(uu("h_plains_light_lancer", "h_steppe_rider"), "costg", 0) })
	ut(515, func(p *Player) { p.mod(selCavArc, "rng", 1); p.mod(selCavArc, "atk", 1) })
	ut(455, func(p *Player) { p.Eco.BldCost[BCastle] = 0.6; p.Eco.BldCost[BTower] = 0.6 })
	ut(513, func(p *Player) { p.mod(selInf, "trample", 0.25) })
	ut(578, func(p *Player) { p.Eco.TrainSpeed[BCastle] *= 1.25 })
	ut(579, func(p *Player) { p.mod(selCamel, "regen", 15) })
	ut(574, func(p *Player) {
		p.mod(selOr(selCamel, uu("h_sickle_sword_warrior", "Uh_sickle_sword_warrior")), "arm8", 3)
	})
	ut(575, func(p *Player) { p.mod(selSiege, "blast", 0.3) })
	ut(576, func(p *Player) { p.Eco.TCArrows += 2 })
	ut(577, func(p *Player) { p.mod(selCav, "atk", 5) })
	ut(1404, func(p *Player) { p.Eco.TrainSpeed[BDock] *= 1.33; p.RevealAll = true })
	ut(573, func(p *Player) { p.mod(selGun, "acc", 20) })
	ut(627, func(p *Player) { p.mod(selCav, "vs15", 4) })
	ut(626, func(p *Player) { p.mod(selEle, "ma", 1); p.mod(selEle, "pa", 1) })
	ut(622, func(p *Player) { p.mod(selEle, "atk", 3) })
	ut(623, func(p *Player) {
		p.mod(uu("h_bolt_tusker", "Uh_bolt_tusker", "h_bolt_engine", "h_heavy_bolt_engine"), "proj", 1)
	})
	ut(624, func(p *Player) {})
	ut(625, func(p *Player) { p.mul(selMilitia, "costg", 0) })
	ut(628, func(p *Player) { p.mod(selEle, "hp", 100) })
	ut(629, func(p *Player) { p.Eco.WoodGold += 0.1 })
	ut(685, func(p *Player) { p.mul(selCav, "reload", 0.75) })
	ut(686, func(p *Player) { p.mod(selMilitia, "ma", 5) })
	ut(689, func(p *Player) { p.mul(selOr(selScout, selCavArc), "time", 0.5) })
	ut(690, func(p *Player) {})
	ut(691, func(p *Player) {})
	ut(692, func(p *Player) { p.mod(selOr(selSpear, selSkirm), "pa", 2) })
	ut(687, func(p *Player) {
		p.mod(selOr(selScout, selCavArc), "ma", 1)
		p.mod(selOr(selScout, selCavArc), "pa", 1)
	})
	ut(688, func(p *Player) { p.mod(selInt("h_counterweight_engine_2", "h_counterweight_engine"), "rng", 2) })
	ut(754, func(p *Player) { p.Eco.FarmGold += 0.05 })
	ut(755, func(p *Player) {})
	ut(756, func(p *Player) {})
	ut(757, func(p *Player) { p.mod(selKnight, "ma", 1); p.mod(selKnight, "pa", 2) })
	ut(782, func(p *Player) { p.mul(selKnight, "costg", 0.4) })
	ut(783, func(p *Player) { p.mod(selScout, "trample", 0.33) })
	ut(784, func(p *Player) { p.mul(selGun, "spd", 1.1) })
	ut(785, func(p *Player) { p.mul(selMonk, "costg", 0) })
	ut(833, func(p *Player) {
		p.mul(selOr(selEle, uu("h_pala_royal_guard_chariot", "h_pala_royal_guard_chariot_2", "Eh_pala_royal_guard_chariot", "Eh_pala_royal_guard_chariot_2")), "reload", 0.83)
	})
	ut(834, func(p *Player) {})
	ut(831, func(p *Player) { p.mod(selEle, "regen", 30) })
	ut(832, func(p *Player) { p.mod(selOr(selInf, selCav), "atk", 1) })
	ut(835, func(p *Player) { p.mul(selMil, "costf", 0.75) })
	ut(836, func(p *Player) { p.mod(selOr(selCamel, uu("h_howdah_bowman", "h_howdah_bowman_v")), "ma", 4) })
	ut(883, func(p *Player) {
		p.mul(uu("h_bolt_engine", "h_heavy_bolt_engine"), "reload", 0.75)
		p.mod(selGalley, "atk", 2)
	})
	ut(884, func(p *Player) { p.mul(selOr(selMilitia, selKnight), "time", 0.67) })
	ut(922, func(p *Player) { p.mod(selGalley, "rng", 1) })
	ut(921, func(p *Player) { p.mod(selInf, "hp", 30) })
	ut(923, func(p *Player) { p.Eco.TowerArrows += 1 })
	ut(924, func(p *Player) { p.Eco.PopBonus += 10 })
	ut(996, func(p *Player) { p.Eco.BldHP += 0.2 })
	ut(997, func(p *Player) { p.mod(selGun, "blast", 0.5) })
	ut(1006, func(p *Player) { p.mod(selOr(selInf, selSkirm), "ma", 2) })
	ut(1007, func(p *Player) { p.mod(selCav, "regen", 20) })
	ut(1061, func(p *Player) { p.Eco.FoodPerTick += 0.02 })
	ut(1062, func(p *Player) { p.mod(selMounted, "ma", 4) })
	ut(1069, func(p *Player) { p.mod(selOr(selArcher, uu("h_war_chariot")), "proj", 1) })
	ut(1070, func(p *Player) { p.mod(selOr(selSpear, uu("h_white_plume_guard", "Eh_white_plume_guard")), "hp", 15) })
	ut(1080, func(p *Player) { p.mod(uu("h_fire_arrow_bowman", "Eh_fire_arrow_bowman"), "vs21", 4) })
	ut(1081, func(p *Player) { p.mod(selInt("h_counterweight_engine_2", "h_counterweight_engine"), "proj", 1) })
	ut(1365, func(p *Player) { p.mul(selArcher, "spd", 1.15) })
	ut(1366, func(p *Player) { p.mod(uu("h_sling_thrower"), "rng", 1) })
	ut(1379, func(p *Player) {
		p.mod(uu("h_thong_stone_rider", "Eh_thong_stone_rider"), "atk", 1)
		p.mod(selSkirm, "atk", 1)
	})
	ut(1380, func(p *Player) { p.mul(selUU, "cost", 0.85) })
	ut(1392, func(p *Player) { p.mul(selInf, "reload", 0.8) })
	ut(1393, func(p *Player) { p.mod(selFootArc, "atk", 1); p.Eco.TowerArrows += 1 })
	ut(1464, func(p *Player) { p.mod(selInf, "ma", 1); p.mod(selInf, "pa", 1) })
	ut(1491, func(p *Player) { p.mod(selMonk, "rng", 1); p.Eco.TrainSpeed[BMonastery] *= 1.33 })
	ut(1473, func(p *Player) { p.mod(selKnight, "trample", 0.3) })
	ut(1474, func(p *Player) { p.mod(uu("h_wolf_rider", "h_wolf_rider_v"), "rng", 0) })
	ut(1483, func(p *Player) {
		p.mod(uu("h_stone_engine", "h_heavy_stone_engine", "h_siege_stone_engine"), "rng", 1)
		p.mul(selSiege, "atk", 1.2)
	})
	ut(1484, func(p *Player) { p.mul(selInf, "atk", 1.1) })
	ut(1452, func(p *Player) { p.mod(selCavArc, "rng", 1) })
	ut(1012, func(p *Player) {})
}
