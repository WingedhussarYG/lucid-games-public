package main

type reseRow struct {
	key, name, shape string
	role             Role
	bld              BKind
	age              int
	h, hp, atk, rng  float64
	source           string
}

var reseLooks = map[string]string{}

func init() {
	for _, d := range []struct {
		key, name, en, desc string
		pal                 SFPal
		build               func(*SFFaction)
	}{
		{"fwc_talons", "부대", "Unit", "", SFPal{hexc(0x71849a), hexc(0xe2e1d5), hexc(0xd0b773), hexc(0xbac3c9), hexc(0xe7e4b4), hexc(0x26313b)}, reseMen},
		{"fwc_aurelian", "부대", "Unit", "", SFPal{hexc(0x63806c), hexc(0xd9d2b1), hexc(0xd7bd6a), hexc(0xc1c9bd), hexc(0xaee2d4), hexc(0x293c32)}, reseElves},
		{"fwc_veinguard", "부대", "Unit", "", SFPal{hexc(0x4c7890), hexc(0x777972), hexc(0xc8a14e), hexc(0x9eabb0), hexc(0xefc77d), hexc(0x302f2d)}, reseDwarves},
		{"fwc_transylvania", "부대", "Unit", "", SFPal{hexc(0x66816e), hexc(0xc2c6b7), hexc(0xb2bdca), hexc(0x9ba5a9), hexc(0xb8d7ed), hexc(0x2d3938)}, reseTransylv},
	} {
		f := &SFFaction{Key: d.key, Name: d.name, NameEn: d.en, Franchise: "fwc", Origin: "세계관", Type: "진영", Desc: d.desc,
			Pal: d.pal, Style: d.key, Voice: SFVoice{Lang: "en_noble"}, ProjCol: d.pal.Acc, Build: d.build,
			AgeNames: []string{"항목", "항목", "항목", "항목"}, BldName: reseBuildingNames(d.key),
			BldReq:  map[BKind]BKind{BAirbase: BMonastery, BTech: BUniversity, BSpecB: BTech},
			BldDesc: reseBuildingDescriptions(),
			Supers:  reseSupers(d.key),
		}
		sfDefine(f)

	}
	v21FactionBonuses["fwc_talons"] = vs(vb("food", "gather", .10), vb("medic", "work", .10), vb("melee", "hp", .10), vb("vehicle", "train", .10))
	v21FactionBonuses["fwc_aurelian"] = vs(vb("wood", "gather", .10), vb("zavizus", "los", 1), vb("zavizus", "atk", .10), vb("army", "spd", .05))
	v21FactionBonuses["fwc_veinguard"] = vs(vb("stone", "gather", .15), vb("building", "hp", .05), vb("foot", "armor", 1), vb("siege", "atk", .10))
	v21FactionBonuses["fwc_transylvania"] = vs(vb("building", "cost", -.10), vb("worker", "los", 1), vb("zavizus", "rng", 1), vb("defense", "hp", .15))
}

func reseAdd(f *SFFaction, rows []reseRow) {
	for _, r := range rows {
		key := f.Key + "_" + r.key
		reseLooks[key] = r.shape
		u := SFUnit{Key: key, Name: r.name, Desc: reseUnitDesc(r.role), Role: r.role, Bld: r.bld, Age: r.age, H: r.h, Size: 1,
			HP: r.hp, Atk: r.atk, Rng: r.rng, Line: key, Src: r.source, Abilities: reseAbilities(f.Key, r.key)}
		if u.Src == "" {
			u.Src = "base"
		}
		if u.H == 0 {
			u.H = 1
		}
		if r.source == "adapted" {
			u.Src = "mod"
			u.Note = ""
		}
		if f.Key == "fwc_transylvania" && r.source == "campaign" {
			u.Note = ""
		}
		if r.role == RHero {
			u.Hero = true
			u.Cost = &Cost{F: 180, G: 240}
			u.Time = 60
		}
		if r.rng > 1 && r.atk > 0 {
			u.AA = 1
			u.Proj = 3
		}
		if r.role == RArtillery {
			u.AA = 0
			u.Proj = 1
			u.Blast = 1.3
		}
		if r.key == "merisan" {
			u.NeedRelics = 1
			u.Cost = &Cost{F: 500, G: 900}
			u.Time = 120
			u.Note = ""
		}
		if r.bld == NumBKinds {
			sc17MorphOnly[key] = true
			u.Cost = &Cost{}
			u.Time = 1
			u.Note = ""
		}
		shape, role := r.shape, r.role
		u.Tune = func(d *UnitData) {

			if role == RTrader && r.bld == BDock {
				d.Cat = "ship"
				d.Armors = [][2]int{{clsMelee, int(d.MA)}, {clsPierce, int(d.PA)}, {clsShip, 0}}
			}
			if role == RCaster {
				d.Cat = "infantry"
			}
			if shape == "ent" || shape == "zufuran" {
				d.Cat = "infantry"
				d.Proj = 1
				d.Blast = 1.3
			}
			if role == RArtillery {
				d.AA = 0
				d.Proj = 1
			}
			if r.rng > 1 && r.atk > 0 && role != RArtillery {
				d.Proj = 0
			}
			if shape == "ent" || shape == "zufuran" {
				d.Proj = 1
			}
			if role == RLeader {
				d.Proj = 0
			}
			if role == RNaval {
				d.Proj = 0
			}
			if role == RNavalHeavy {
				d.Proj = 1
			}
			if shape == "hillkin" {
				d.Proj = 1
			}
			if r.rng <= 1 && r.atk > 0 {
				d.Proj = 0
				if !d.Fly {
					d.Cat = "infantry"
				}
				if len(d.Attacks) > 0 {
					d.Attacks[0] = [2]int{clsMelee, int(d.Atk)}
				}
			}
			if r.rng > 1 && r.atk > 0 && len(d.Attacks) > 0 {
				d.Attacks[0] = [2]int{clsPierce, int(d.Atk)}
			}
			if role == RMounted || shape == "zoturu" || shape == "fufalu" || shape == "dadeke" {
				d.Cat = "cavalry"
			}
			if shape == "battlewagon" || shape == "demolisher" {
				d.Cat = "vehicle"
			}
		}
		f.U(u)
	}
}

func reseUnitDesc(role Role) string {
	switch role {
	case RWorker:
		return "건설·자원 채집·아군 건물 및 지상 기계 수리를 맡습니다."
	case RMedic:
		return "다친 아군을 치료하는 자유민 지원 병력입니다."
	case RArtillery:
		return "원거리에서 건물을 공격합니다. 지면 포격으로 숲을 제거할 수 있습니다."
	case RHero:
		return "고유 능력을 사용하는 영웅입니다. 생존 개체는 하나이며 사망 후 다시 생산할 수 있습니다."
	case RLeader:
		return "국왕 시해 대전에서 보호해야 하는 진영 지도자입니다."
	case RMounted:
		return "빠른 이동으로 적의 원거리 병력과 측면을 공격합니다."
	case RAntiArmor:
		return "긴 창으로 적 기병과 대형 지상 병력을 견제합니다."
	case RAntiAir, RTrooper, RSniper:
		return "활과 투척 무기로 지상 및 공중의 적을 공격합니다."
	case RFighter:
		return "하늘에서 적 병력과 비행 생물을 공격하는 독수리입니다."
	case RTrader:
		return "아군 시장 또는 항구 사이를 오가며 교역합니다."
	case RFisher:
		return "물고기를 채집해 식량을 공급합니다."
	case RTransport:
		return "병력을 싣고 물을 건넙니다."
	case RHerd:
		return "목장에 넣어 식량을 얻는 가축입니다."
	default:
		return "무장과 방어력을 살려 전열에서 싸우는 자유민 병력입니다."
	}
}

func reseEconomy(f *SFFaction, dwarf bool) {
	shape, h := "worker", 1.0
	if dwarf {
		shape, h = "dwarf_worker", .78
	}
	reseAdd(f, []reseRow{
		{"builder", "항목", shape, RWorker, BTownCenter, 0, h, 0, 0, 0, "base"},
		{"healer", "항목", "healer", RMedic, BMonastery, 1, .98, 110, 0, 0, "adapted"},
		{"steward", "항목", "banner", RLeader, BCastle, 0, h, 0, 0, 0, "adapted"},
		{"scout", "항목", "ranger", RScout, BTownCenter, 0, .96, 90, 9, 4, "adapted"},
		{"trader", "항목", "tradecart", RTrader, BMarket, 0, 1.35, 0, 0, 0, "adapted"},
		{"fisher", "항목", "fisher", RFisher, BDock, 0, 1.5, 0, 0, 0, "adapted"},
		{"transport", "항목", "transport", RTransport, BDock, 0, 2.2, 0, 0, 0, "base"},
		{"tradeboat", "항목", "tradeboat", RTrader, BDock, 0, 2.0, 0, 0, 0, "adapted"},
		{"battleship", "항목", "battleship", RNaval, BDock, 1, 2.8, 0, 0, 0, "base"},
		{"bombardship", "항목", "bombardship", RNavalHeavy, BDock, 2, 3.2, 0, 0, 0, "base"},
		{"stormship", "항목", "stormship", RNaval, BDock, 2, 2.6, 340, 20, 5, "base"},
		{"sheep", "항목", "sheep", RHerd, BNursery, 0, .55, 0, 0, 0, "adapted"},
		{"merisan", "항목", "merisan", RHero, BSpecB, 3, 1.12, 1300, 72, 5.5, "base"},
	})
	if f.Key != "fwc_aurelian" {
		reseAdd(f, []reseRow{{"eagle", "항목", "eagle", RFighter, BAirbase, 2, 2.5, 300, 31, .9, "adapted"}})
	}
}

func reseMen(f *SFFaction) {
	reseEconomy(f, false)
	reseAdd(f, []reseRow{
		{"goldmarch_soldier", "항목", "goldmarch_sword", RMelee, BBarracks, 0, 1, 125, 13, .7, "base"},
		{"tower_guard", "항목", "tower_pike", RAntiArmor, BBarracks, 2, 1.08, 205, 23, .9, "base"},
		{"tosepi_spearman", "항목", "tosepi_pike", RAntiArmor, BBarracks, 0, 1, 110, 14, .9, "expansion"},
		{"goldmarch_archer", "항목", "goldmarch_bow", RAntiAir, BArchery, 0, 1, 95, 14, 5.5, "base"},
		{"ranefez_ranger", "항목", "ranger", RSniper, BArchery, 2, 1, 130, 25, 7, "base"},
		{"goldmarch_knight", "항목", "horse_sword", RMounted, BStable, 1, 1.65, 240, 24, .8, "base"},
		{"puzapez", "항목", "horse_spear", RMounted, BStable, 2, 1.7, 290, 29, .8, "base"},
		{"dol_futuvo", "항목", "swan_knight", RMounted, BStable, 3, 1.8, 430, 39, .8, "expansion"},
		{"trebuchet", "항목", "trebuchet", RArtillery, BSiege, 2, 2.1, 240, 58, 10, "base"},
		{"tobotis", "항목", "tobotis", RSniper, BSpecA, 1, 1.02, 145, 24, 6.5, "base"},
		{"elven_ally", "항목", "elf_sword", RMelee, BSpecA, 1, 1.04, 135, 19, .8, "base"},
		{"altarin", "항목", "altarin", RHero, BCastle, 2, 1.12, 780, 41, .8, "base"},
		{"mavren", "항목", "mavren", RHero, BCastle, 3, 1.13, 650, 34, 5.5, "base"},
		{"zefemo", "항목", "zefemo", RHero, BCastle, 1, 1.1, 700, 32, .8, "base"},
		{"gubera", "항목", "gubera", RHero, BCastle, 1, 1.04, 520, 28, 6.5, "base"},
		{"zoturu", "항목", "zoturu", RHero, BCastle, 1, 1.68, 580, 31, .8, "base"},
		{"fufalu", "항목", "fufalu", RHero, BCastle, 1, 1.72, 650, 35, .8, "base"},
		{"tibovo", "항목", "tibovo", RHero, BCastle, 1, 1.03, 520, 32, .8, "base"},
		{"dead", "항목", "ghost", RElite, NumBKinds, 3, 1.1, 390, 47, .8, "base"},
		{"hillkin", "항목", "hillkin", RTrooper, BSpecA, 0, .65, 65, 11, 4, "base"},
	})
}

func reseElves(f *SFFaction) {
	reseEconomy(f, false)
	reseAdd(f, []reseRow{
		{"disoge_warrior", "항목", "elf_sword", RMelee, BBarracks, 0, 1.04, 110, 15, .8, "base"},
		{"disoge_archer", "항목", "elf_bow", RAntiAir, BArchery, 0, 1.04, 90, 19, 6, "base"},
		{"pevifez_sentry", "항목", "elf_pike", RAntiArmor, BBarracks, 1, 1.08, 145, 20, 1, "base"},
		{"windmere_lancer", "항목", "elf_horse", RMounted, BStable, 1, 1.7, 245, 26, .9, "base"},
		{"gloomwood_archer", "항목", "gloomwood", RSniper, BArchery, 2, 1.08, 135, 32, 7.5, "base"},
		{"gegutu_archer", "항목", "horse_bow", RMounted, BStable, 2, 1.65, 190, 22, 6, "expansion"},
		{"defaka_warrior", "항목", "defaka", RElite, BArchery, 3, 1.12, 310, 39, 7, "expansion"},
		{"ent", "항목", "ent", RArtillery, BSiege, 2, 3.3, 740, 68, 8.5, "base"},
		{"eagle", "항목", "eagle", RFighter, BAirbase, 2, 2.8, 390, 39, .9, "base"},
		{"zufuran", "항목", "zufuran", RHero, BSiege, 3, 3.7, 1250, 74, 8.5, "base"},
		{"divero", "항목", "divero", RHero, BCastle, 1, 1.05, 470, 26, .8, "base"},
		{"vellian", "항목", "vellian", RHero, BCastle, 2, 1.1, 730, 39, .8, "base"},
		{"teraref", "항목", "teraref", RHero, BCastle, 2, 1.12, 720, 44, .8, "base"},
		{"zizave", "항목", "zizave", RHero, BCastle, 1, 1.06, 500, 27, 6, "base"},
		{"elenvar", "항목", "elenvar", RHero, BCastle, 2, 1.04, 480, 36, 7.5, "base"},
		{"amarion", "항목", "amarion", RHero, BCastle, 3, 1.12, 530, 40, 8, "base"},
		{"hillkin", "항목", "hillkin", RTrooper, BSpecA, 0, .65, 65, 11, 4, "base"},
		{"peasant_ally", "항목", "tosepi_pike", RMelee, BSpecA, 0, 1, 90, 13, .8, "base"},
	})
}

func reseDwarves(f *SFFaction) {
	reseEconomy(f, true)
	reseAdd(f, []reseRow{
		{"guardian", "항목", "dwarf_axe", RMelee, BBarracks, 0, .82, 175, 18, .75, "base"},
		{"phalanx", "항목", "dwarf_pike", RAntiArmor, BBarracks, 1, .84, 190, 24, 1, "base"},
		{"axethrower", "항목", "dwarf_throw", RAntiAir, BArchery, 0, .81, 135, 19, 4.8, "base"},
		{"dale_archer", "항목", "dale_bow", RSniper, BArchery, 2, 1, 145, 28, 6.5, "base"},
		{"battlewagon", "항목", "battlewagon", RTank, BStable, 1, 1.8, 390, 30, 3, "base"},
		{"demolisher", "항목", "demolisher", RAssault, BSiege, 1, 1.8, 620, 48, .8, "base"},
		{"catapult", "항목", "catapult", RArtillery, BSiege, 2, 1.8, 300, 64, 10, "base"},
		{"bavuvo", "항목", "bavuvo", RElite, BBarracks, 3, .94, 340, 39, .8, "expansion"},
		{"defato", "항목", "defato", RHero, BCastle, 1, .94, 760, 42, .8, "base"},
		{"durven", "항목", "durven", RHero, BCastle, 2, .95, 850, 47, .8, "base"},
		{"tizu", "항목", "tizu", RHero, BCastle, 2, 1, 940, 43, .8, "base"},
		{"brand", "항목", "brand", RHero, BCastle, 1, 1.05, 540, 32, 7, "expansion"},
		{"hillkin", "항목", "hillkin", RTrooper, BSpecA, 0, .65, 65, 11, 4, "base"},
		{"royal_guard", "항목", "dwarf_royal", RElite, NumBKinds, 3, .88, 300, 34, .8, "base"},
	})
}

func reseTransylv(f *SFFaction) {
	reseEconomy(f, false)
	reseAdd(f, []reseRow{
		{"soldier", "항목", "transylv_sword", RMelee, BBarracks, 0, 1, 130, 14, .8, "campaign"},
		{"spearman", "항목", "transylv_pike", RAntiArmor, BBarracks, 1, 1.05, 170, 21, 1, "campaign"},
		{"archer", "항목", "transylv_bow", RAntiAir, BArchery, 0, 1, 100, 16, 5.5, "campaign"},
		{"ranger", "항목", "tobotis", RSniper, BArchery, 2, 1.03, 150, 27, 7, "campaign"},
		{"knight", "항목", "transylv_horse", RMounted, BStable, 1, 1.7, 265, 27, .8, "campaign"},
		{"trebuchet", "항목", "trebuchet", RArtillery, BSiege, 2, 2.05, 250, 58, 10, "campaign"},
		{"hillkin", "항목", "hillkin_bow", RTrooper, BSpecA, 0, .65, 80, 13, 5, "campaign"},
		{"vosako", "항목", "transylv_king", RHero, BCastle, 1, 1.1, 650, 35, .8, "campaign"},
		{"fufuba", "항목", "fufuba", RHero, BCastle, 2, 1.12, 760, 38, .8, "campaign"},
		{"babivo", "항목", "babivo", RHero, BCastle, 2, 1.12, 790, 41, .8, "campaign"},
		{"vobelep", "항목", "vobelep", RHero, BCastle, 1, 1.05, 570, 29, 6.5, "campaign"},
		{"dadeke", "항목", "dadeke", RHero, BCastle, 3, 1.75, 780, 44, .8, "campaign"},
		{"gegutu_guard", "항목", "elf_pike", RAntiArmor, BSpecA, 2, 1.08, 180, 25, 1, "adapted"},
	})
}
