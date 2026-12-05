package main

import "strings"

type mofiRow struct {
	key, name, shape, source string
	role                     Role
	bld                      BKind
	age                      int
	h, hp, atk, rng          float64
}

func init() {
	for _, d := range []struct {
		key, name, en, desc string
		pal                 SFPal
		build               func(*SFFaction)
	}{
		{"fhb_sect", "부대", "Unit", "", SFPal{hexc(0x51435f), hexc(0x272b36), hexc(0xc7af77), hexc(0x92989b), hexc(0x6be6c3), hexc(0x191b25)}, mofiUndead},
		{"fhb_cults", "부대", "Unit", "", SFPal{hexc(0x302f36), hexc(0x754238), hexc(0xc9a16a), hexc(0x70737b), hexc(0xf78350), hexc(0x16171c)}, mofiWarriors},
		{"fhb_horned", "부대", "Unit", "", SFPal{hexc(0x7b5b40), hexc(0x42382f), hexc(0xcab98d), hexc(0x666b68), hexc(0x9bce65), hexc(0x24271f)}, mofiHornedclan},
	} {
		f := &SFFaction{Key: d.key, Name: d.name, NameEn: d.en, Franchise: "fhb", Origin: "세계관", Type: "진영", Desc: d.desc,
			Pal: d.pal, ProjCol: d.pal.Glow, Style: d.key, Voice: SFVoice{Lang: "kdaux", FX: 3}, Build: d.build,
			AgeNames: []string{"항목", "항목", "항목", "항목"}, BldName: mofiBuildingNames(d.key),
			BldReq:  map[BKind]BKind{BAirbase: BStable, BTech: BUniversity, BSpecB: BTech},
			BldDesc: map[BKind]string{BPowerGen: "", BShieldGen: "", BSpecA: "", BSpecB: "", BNursery: mofiNurseryDesc(d.key)},
			Supers:  mofiMonumentSupports(d.key),
		}
		if d.key == "fhb_sect" {
			f.Voice = SFVoice{Lang: "en_noble", FX: 5}
		}
		sfDefine(f)

	}
	v21FactionBonuses["fhb_sect"] = vs(vb("worker", "cost", -.10), vb("caster", "train", .05), vb("foot", "hp", .10), vb("medic", "work", .15))
	v21FactionBonuses["fhb_cults"] = vs(vb("gold", "gather", .10), vb("melee", "hp", .05), vb("melee", "atk", .10), vb("foot", "ma", 1))
	v21FactionBonuses["fhb_horned"] = vs(vb("food", "gather", .15), vb("army", "los", 1), vb("melee", "spd", .10), vb("melee", "train", .15))
}

func mofiAdd(f *SFFaction, rows []mofiRow) {
	for _, r := range rows {
		u := SFUnit{Key: f.Key + "_" + r.key, Name: r.name, Role: r.role, Bld: r.bld, Age: r.age, H: r.h, Size: 1, HP: r.hp, Atk: r.atk, Rng: r.rng, Src: "base", Note: r.source, Desc: mofiRoleDesc(r.role)}
		if u.H == 0 {
			u.H = 1
		}
		fwdShapeOfKey[u.Key] = r.shape
		if strings.HasPrefix(r.source, "게임용 추가") {
			u.Src = "game"
		}
		if strings.HasPrefix(r.source, "확장 전역") {
			u.Src = "expansion"
		}
		if r.role == RHero {
			u.Hero = true
			u.Line = u.Key
			u.Cost = &Cost{F: 200, G: 250}
			u.Time = 65
		}
		if r.rng > 1 && r.atk > 0 {
			u.AA = 1
			u.Proj = 1
		}
		if r.role == RCaster || r.shape == "ghost" || r.shape == "rekedo" {
			u.Proj = 6
		}
		if r.role == RArtillery {
			u.Proj = 3
			u.AA = 0
			u.Cost = &Cost{W: 180, G: 130}
			u.Time = 55
		}
		if strings.Contains(r.shape, "gun") || r.shape == "gemoraz" || r.shape == "kuzicannon" {
			u.Proj = 12
		}
		if r.shape == "rivumi" {
			u.Proj = 3
			u.Blast = 1.2
		}
		if r.h >= 2.5 && r.role != RHero {
			u.Cost = &Cost{F: 220, G: 180}
			u.Time = 65
		}
		if r.key == "rekedo" {
			u.Cost = &Cost{F: 350, G: 650, S: 200}
			u.Time = 110
			u.NeedTech = true
		}
		if r.key == "fegodu" {
			u.Cost = &Cost{F: 300, G: 500}
			u.Time = 95
			u.NeedTech = true
		}
		if r.bld == BSpecB {
			u.NeedTech = true
		}
		u.Abilities = mofiAbilities(f.Key, r.key)
		shape, role, rng, bld := r.shape, r.role, r.rng, r.bld
		u.Tune = func(d *UnitData) {

			if role == RCaster || (d.Cat == "vehicle" && shape != "gemoraz" && shape != "crawler" && shape != "catapult" && shape != "kuzicannon") {
				d.Cat = "infantry"
			}
			if shape == "rivumi" {
				d.Cat = "infantry"
			}
			if shape == "scorpion" || shape == "kekuko" || shape == "pegunat" || shape == "nopapef" || shape == "favegav" || shape == "gipides" {
				d.Cat = "infantry"
			}
			if rng > 1 && d.Atk > 0 && len(d.Attacks) > 0 {
				d.Attacks[0] = [2]int{clsPierce, int(d.Atk)}
			}
			if rng > 0 && rng <= 1.2 && d.Atk > 0 {
				d.Proj = 0
				d.AA = 0
				if len(d.Attacks) > 0 {
					d.Attacks[0] = [2]int{clsMelee, int(d.Atk)}
				}
			}
			if role == RMounted || role == RScout || role == RBeast {
				d.Cat = "cavalry"
			}
			if role == RArtillery && shape != "rivumi" {
				d.Cat = "siege"
				d.AA = 0
			}
			if role == RLeader {
				d.Rng = .7
				d.Proj = 0
				d.Attacks = [][2]int{{clsMelee, int(d.Atk)}}
			}
			if bld == BDock {
				d.Cat = "ship"
			}
		}
		f.U(u)
	}
}

func mofiRoleDesc(r Role) string {
	switch r {
	case RWorker:
		return "자원을 채집하고 건물을 건설·수리합니다. 아군 기갑과 공성 병기도 수리합니다."
	case RScout:
		return "빠르게 이동해 지형과 적의 움직임을 정찰합니다."
	case RMedic:
		return "다친 아군을 치료하고 마법으로 전투를 지원합니다."
	case RCaster:
		return "마력을 사용해 적을 공격하거나 아군을 지원합니다."
	case RArtillery:
		return "먼 거리에서 범위 공격을 가합니다. 지면 공격으로 숲을 제거할 수 있습니다."
	case RMounted:
		return "빠른 기동으로 측면과 후방을 공격하는 기병입니다."
	case RHero:
		return "고유 능력을 가진 영웅입니다. 살아 있는 동안 한 명만 보유하며 사망 후 다시 생산할 수 있습니다."
	case RLeader:
		return "국왕 수호전에서 보호해야 하는 군세의 지휘자입니다."
	case RFisher:
		return "물고기를 채집하는 어선입니다."
	case RTrader:
		return "시장이나 항구 사이를 왕래하며 교역 수익을 얻습니다."
	case RTransport:
		return "지상 병력을 태워 물을 건넙니다."
	case RNaval:
		return "해상에서 적 선박과 해안 병력을 공격합니다."
	case RHerd:
		return "목장에서 기를 수 있는 가축입니다."
	case RGunship, RFighter:
		return "지형을 넘어 적을 공격하는 비행 병력입니다."
	case RAntiAir:
		return "멀리 있는 적과 비행 유닛을 공격합니다."
	case RBeast, RAssault:
		return "강한 체력과 근접 공격으로 적 전열을 무너뜨리는 괴수입니다."
	default:
		return "무장과 방어력을 갖춘 전투 병력입니다."
	}
}

func mofiUtility(f *SFFaction) {
	names := map[string][]string{
		"fhb_sect":   {"항목", "항목", "항목", "항목", "항목", "항목", "항목"},
		"fhb_cults":  {"항목", "항목", "항목", "항목", "항목", "항목", "항목"},
		"fhb_horned": {"항목", "항목", "항목", "항목", "항목", "항목", "항목"},
	}[f.Key]
	mofiAdd(f, []mofiRow{
		{"leader", names[0], "leader", "항목", RLeader, BCastle, 0, 1.05, 0, 0, .7},
		{"fisher", names[1], "fisher", "항목", RFisher, BDock, 0, 1.2, 0, 0, 0},
		{"transport", names[2], "transport", "항목", RTransport, BDock, 0, 1.8, 0, 0, 0},
		{"trader", names[3], "cart", "항목", RTrader, BMarket, 0, 1.2, 0, 0, 0},
		{"trade_ship", names[4], "tradeboat", "항목", RTrader, BDock, 0, 1.7, 0, 0, 0},
		{"warship", names[5], "warship", "항목", RNaval, BDock, 1, 2, 320, 32, 6},
		{"herd", names[6], "herd", "항목", RHerd, BNursery, 0, .65, 0, 0, 0},
	})
}

func mofiUndead(f *SFFaction) {
	mofiAdd(f, []mofiRow{
		{"worker", "항목", "worker", "항목", RWorker, BTownCenter, 0, 1, 0, 0, 0},
		{"dire_wolf", "항목", "wolf", "항목", RScout, BStable, 0, .95, 95, 11, .7},
		{"zombie", "항목", "zombie", "항목", RMelee, BBarracks, 0, 1, 100, 8, .6},
		{"skeleton", "항목", "skeleton", "항목", RMelee, BBarracks, 0, 1, 90, 12, .7},
		{"skeleton_spear", "항목", "spear", "항목", RAntiArmor, BBarracks, 0, 1, 100, 15, .9},
		{"skeleton_archer", "항목", "bow", "항목", RAntiAir, BArchery, 0, 1, 75, 14, 5},
		{"ravener", "항목", "ravener", "항목", RMelee, BBarracks, 0, .95, 130, 17, .6},
		{"mound_guard", "항목", "biluzav", "항목", RElite, BBarracks, 1, 1.05, 200, 23, .7},
		{"barrow_guard", "항목", "domilos", "항목", RElite, BBarracks, 1, 1.05, 220, 25, .8},
		{"black_knight", "항목", "lezavit", "항목", RMounted, BStable, 1, 1.65, 250, 25, .8},
		{"crimson_knight", "항목", "tavuveg", "항목", RMounted, BStable, 2, 1.75, 330, 34, .8},
		{"tifazol", "항목", "tifazol", "항목", RMounted, BStable, 2, 1.65, 240, 28, 1},
		{"necromancer", "항목", "necromancer", "항목", RCaster, BMonastery, 1, 1, 120, 15, 5},
		{"sagifo_priest", "항목", "sagifo", "항목", RMedic, BMonastery, 1, 1, 125, 0, 0},
		{"dufope", "항목", "ghost", "항목", RCaster, BMonastery, 1, 1.1, 130, 18, 5},
		{"vault_horror", "항목", "horror", "항목", RBeast, BStable, 1, 1.8, 340, 30, .8},
		{"potimiz", "항목", "potimiz", "항목", RFighter, BAirbase, 1, 1.8, 230, 27, 3},
		{"forotir", "항목", "forotir", "항목", RGunship, BAirbase, 3, 3, 650, 48, 5},
		{"budozi_engine", "항목", "budozi", "항목", RCaster, BSpecA, 2, 2, 480, 28, 5},
		{"kekuko", "항목", "kekuko", "항목", RAssault, BSpecA, 1, 2, 420, 40, .9},
		{"kekuko_bow", "항목", "pegunat", "항목", RAntiAir, BSpecA, 2, 2, 370, 38, 7},
		{"scorpion", "항목", "scorpion", "항목", RAssault, BSpecA, 2, 2.4, 550, 44, 1},
		{"nopapef", "항목", "nopapef", "항목", RAssault, BSpecB, 2, 3, 800, 54, 1},
		{"favegav", "항목", "favegav", "항목", RAssault, BSpecB, 3, 3.3, 900, 65, 1.1},
		{"gipides", "항목", "gipides", "항목", RAssault, BSpecB, 3, 3.4, 1000, 68, 1.1},
		{"skull_catapult", "항목", "catapult", "항목", RArtillery, BSiege, 1, 1.7, 240, 55, 10},
		{"casket", "항목", "casket", "항목", RCaster, BSiege, 2, 1.5, 350, 40, 8},
		{"deckhand", "항목", "deckhand", "항목", RMelee, BBarracks, 0, 1, 105, 12, .7},
		{"handgunvoru", "항목", "handgun", "항목", RAntiAir, BArchery, 1, 1, 90, 21, 6},
		{"depth_guard", "항목", "dikinul", "항목", RElite, BBarracks, 2, 1.15, 260, 33, .7},
		{"ship_gunner", "항목", "deckgun", "항목", RAntiAir, BArchery, 2, 1.05, 105, 32, 8},
		{"mortar", "항목", "mortar", "항목", RArtillery, BSiege, 1, 1.5, 230, 58, 10},
		{"muletig", "항목", "muletig", "항목", RBeast, BStable, 2, 2, 400, 41, 1},
		{"gemoraz", "항목", "gemoraz", "항목", RArtillery, BSpecB, 3, 3.5, 920, 82, 10},
		{"soveda", "항목", "soveda", "항목", RElite, BSpecA, 1, 1.05, 210, 25, .8},
		{"nezazit", "항목", "nezazit", "항목", RMounted, BStable, 2, 1.7, 310, 31, .9},
		{"harvester", "항목", "harvester", "항목", RAssault, BSpecB, 2, 2.7, 720, 52, 1},
		{"crawler", "항목", "crawler", "항목", RArtillery, BSiege, 3, 2.6, 550, 77, 11},
		{"sarofab", "항목", "sarofab", "항목", RMelee, BBarracks, 1, 1.05, 145, 18, .7},
		{"fidilod", "항목", "fidilod", "항목", RElite, BSpecA, 2, 1.15, 225, 29, .8},
		{"vault_flayer", "항목", "flayer", "항목", RFighter, BAirbase, 2, 1.9, 300, 32, 3},
		{"rekedo", "항목", "rekedo", "항목", RHero, BCastle, 3, 2.8, 1250, 48, 7},
		{"fugumer", "항목", "furiduz", "항목", RHero, BCastle, 2, 1.2, 620, 36, .8},
		{"natesar", "항목", "bomizov", "항목", RHero, BCastle, 2, 1.15, 570, 31, .8},
		{"fisigi", "항목", "fisigi", "항목", RHero, BCastle, 2, 1.35, 720, 42, .9},
		{"demipu", "항목", "kireted", "항목", RHero, BCastle, 2, 1.3, 580, 35, 6},
		{"tavukez", "항목", "razafos", "항목", RHero, BCastle, 2, 1.25, 670, 38, 5},
		{"kamosi", "항목", "kamosi", "항목", RHero, BCastle, 2, 1.4, 600, 34, 6},
		{"purura", "항목", "purura", "항목", RHero, BCastle, 3, 2.3, 880, 52, 1},
	})
	mofiUtility(f)
}

func mofiWarriors(f *SFFaction) {
	mofiAdd(f, []mofiRow{
		{"worker", "항목", "worker", "항목", RWorker, BTownCenter, 0, 1, 0, 0, 0},
		{"vefozaf", "항목", "wolf", "항목", RScout, BStable, 0, 1, 105, 13, .7},
		{"modozof", "항목", "modozof", "항목", RMelee, BBarracks, 0, 1.05, 125, 16, .7},
		{"hunter", "항목", "javelin", "항목", RAntiAir, BArchery, 0, 1.05, 100, 18, 5},
		{"warrior", "항목", "piludun", "항목", RElite, BBarracks, 1, 1.15, 240, 25, .8},
		{"halberd", "항목", "popofek", "항목", RAntiArmor, BBarracks, 1, 1.15, 220, 31, 1},
		{"chosen", "항목", "chosen", "항목", RElite, BBarracks, 2, 1.3, 330, 35, .8},
		{"zuvofi_chosen", "항목", "zuvofi", "항목", RElite, BSpecA, 2, 1.3, 300, 41, .8},
		{"salavi_chosen", "항목", "salavi", "항목", RElite, BSpecA, 2, 1.35, 410, 30, .8},
		{"fipifut_chosen", "항목", "fipifut", "항목", RElite, BSpecA, 2, 1.3, 325, 34, .8},
		{"rukupop_chosen", "항목", "rukupop", "항목", RElite, BSpecA, 2, 1.25, 290, 37, .8},
		{"knight", "항목", "fesosum", "항목", RMounted, BStable, 1, 1.8, 330, 33, .9},
		{"bofukos", "항목", "bofukos", "항목", RMounted, BStable, 3, 1.95, 450, 44, 1},
		{"foruzem", "항목", "foruzem", "항목", RMelee, BBarracks, 0, 1.05, 140, 18, .7},
		{"mevemal", "항목", "mevemal", "항목", RMounted, BStable, 1, 1.65, 230, 22, 4},
		{"sorcerer", "항목", "sorcerer", "항목", RCaster, BMonastery, 1, 1.15, 165, 21, 6},
		{"shaman", "항목", "shaman", "항목", RMedic, BMonastery, 1, 1.05, 145, 0, 0},
		{"spawn", "항목", "spawn", "항목", RBeast, BStable, 1, 1.65, 360, 28, .9},
		{"troll", "항목", "troll", "항목", RBeast, BStable, 1, 2, 440, 36, 1},
		{"bofovo", "항목", "bofovo", "항목", RAssault, BStable, 2, 2, 480, 43, 1},
		{"veravub", "항목", "veravub", "항목", RBeast, BStable, 2, 1.9, 360, 37, 1},
		{"fadebe", "항목", "fadebe", "항목", RAssault, BSpecB, 3, 3.5, 1100, 63, 1.2},
		{"didakev", "항목", "didakev", "항목", RAssault, BSpecB, 3, 3.2, 950, 68, 1.2},
		{"chariot", "항목", "chariot", "항목", RMounted, BStable, 2, 1.8, 470, 40, 1},
		{"kuzicannon", "항목", "kuzicannon", "항목", RArtillery, BSiege, 2, 2, 430, 75, 11},
		{"rerones", "항목", "rerones", "항목", RCaster, BSpecA, 2, 2.1, 580, 22, 5},
		{"posagiz", "항목", "posagiz", "항목", RFighter, BAirbase, 1, 2.2, 360, 35, 3},
		{"viligip", "항목", "viligip", "항목", RGunship, BAirbase, 3, 3.2, 720, 52, 5},
		{"doom_knight", "항목", "guvesup", "항목", RFighter, BAirbase, 2, 1.65, 280, 31, 4},
		{"fegodu", "항목", "fegodu", "항목", RHero, BCastle, 3, 2, 1000, 56, 1},
		{"nifama", "항목", "nifama", "항목", RHero, BCastle, 2, 1.3, 700, 43, .9},
		{"paviku", "항목", "paviku", "항목", RHero, BCastle, 2, 2.4, 900, 51, 1},
		{"legese", "항목", "legese", "항목", RHero, BCastle, 3, 3.5, 1250, 70, 1.2},
	})
	mofiUtility(f)
}

func mofiHornedclan(f *SFFaction) {
	mofiAdd(f, []mofiRow{
		{"worker", "항목", "paluvak", "항목", RWorker, BTownCenter, 0, .85, 0, 0, 0},
		{"vefozaf", "항목", "wolf", "항목", RScout, BStable, 0, .9, 90, 12, .7},
		{"fetika", "항목", "vemusot", "항목", RMelee, BBarracks, 0, .85, 85, 13, .8},
		{"raider", "항목", "kalimul", "항목", RAntiAir, BArchery, 0, .85, 75, 15, 5},
		{"hornkin", "항목", "hornkin", "항목", RMelee, BBarracks, 0, 1.1, 150, 20, .8},
		{"hornkin_shield", "항목", "gireror", "항목", RMelee, BBarracks, 1, 1.1, 180, 20, .8},
		{"fitagap", "항목", "fitagap", "항목", RElite, BBarracks, 2, 1.25, 260, 31, .9},
		{"befagil", "항목", "befagil", "항목", RMounted, BStable, 1, 1.55, 240, 27, .9},
		{"befagil_axe", "항목", "zadivil", "항목", RMounted, BStable, 1, 1.55, 220, 25, 4.5},
		{"zigikur", "항목", "zigikur", "항목", RBeast, BStable, 1, 1.35, 290, 30, .9},
		{"chariot", "항목", "beastchariot", "항목", RMounted, BStable, 1, 1.65, 330, 31, 1},
		{"minotaur", "항목", "minotaur", "항목", RAssault, BStable, 1, 1.8, 430, 43, 1},
		{"bibufep", "항목", "bibufep", "항목", RAssault, BSpecA, 2, 2, 570, 50, 1},
		{"shaman", "항목", "mopomum", "항목", RCaster, BMonastery, 1, 1.1, 145, 19, 5.5},
		{"herd_healer", "항목", "fezegus", "항목", RMedic, BMonastery, 1, 1.05, 130, 0, 0},
		{"harpy", "항목", "harpy", "항목", RFighter, BAirbase, 1, 1.15, 170, 20, 3},
		{"cockatrice", "항목", "cockatrice", "항목", RGunship, BAirbase, 2, 2.1, 330, 31, 5},
		{"rivumi", "항목", "rivumi", "항목", RArtillery, BSiege, 2, 2.8, 650, 70, 10},
		{"rutevi", "항목", "rutevi", "항목", RAssault, BSpecB, 3, 3.2, 950, 70, 1.2},
		{"gotidop", "항목", "gotidop", "항목", RAssault, BSpecB, 3, 2.7, 800, 55, 1.1},
		{"kdaux_giant", "항목", "giant", "항목", RAssault, BSpecB, 2, 3, 850, 58, 1.1},
		{"gefepe", "항목", "gefepe", "항목", RHero, BCastle, 2, 1.3, 660, 42, .9},
		{"kezivo", "항목", "kezivo", "항목", RHero, BCastle, 2, 1.5, 550, 31, 6},
		{"razofe", "항목", "razofe", "항목", RHero, BCastle, 2, 1.6, 720, 35, 5},
		{"kepera", "항목", "kepera", "항목", RHero, BCastle, 3, 2.2, 1050, 64, 1},
	})
	mofiUtility(f)
}
