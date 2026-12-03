package main

type mavaRow struct {
	key, name, shape string
	role             Role
	bld              BKind
	age              int
	h, pow           float64
	hero             bool
	src              string
}

func mavaR(k, n, s string, r Role, b BKind, a int, h, p float64) mavaRow {
	return mavaRow{k, n, s, r, b, a, h, p, false, "base"}
}
func mavaH(k, n, s string, a int, h float64) mavaRow {
	return mavaRow{k, n, s, RHero, BCastle, a, h, 1, true, "base"}
}
func mavaAirHero(r mavaRow) mavaRow { r.bld = BAirbase; return r }
func mavaX(r mavaRow) mavaRow       { r.src = "expansion"; return r }
func init() {
	defs := []struct {
		key, name, en, desc string
		pal                 SFPal
		build               func(*SFFaction)
		bonus               v21FactionBonus
	}{
		{"fwc_iron", "부대", "Unit", "", SFPal{hexc(0x484c48), hexc(0x302c28), hexc(0xd7ceae), hexc(0x7d8281), hexc(0xf0983c), hexc(0x1e2221)}, mavaIronmarch, vs(vb("wood", "gather", .15), vb("siege", "train", .05), vb("foot", "pa", 1), vb("siege", "cost", -.10))},
		{"fwc_atlantica", "부대", "Unit", "", SFPal{hexc(0x55413a), hexc(0x302a2b), hexc(0xcaa46c), hexc(0x636568), hexc(0xf17936), hexc(0x201f23)}, mavaCinderfield, vs(vb("food", "gather", .10), vb("foot", "train", .05), vb("foot", "cost", -.15), vb("melee", "hp", .10))},
		{"fwc_cavern", "부대", "Unit", "", SFPal{hexc(0x676447), hexc(0x3f3832), hexc(0xbfa16a), hexc(0x777569), hexc(0x8aa949), hexc(0x29282a)}, mavaGoblins, vs(vb("worker", "cost", -.15), vb("army", "los", 1), vb("foot", "train", .20), vb("melee", "spd", .10))},
		{"fwc_north", "부대", "Unit", "", SFPal{hexc(0x536575), hexc(0x303b4c), hexc(0xb7c5ce), hexc(0x8e98a5), hexc(0x9ed7e8), hexc(0x222936)}, mavaNorthwar, vs(vb("stone", "gather", .15), vb("caster", "train", .05), vb("building", "hp", .15), vb("caster", "hp", .15))},
	}
	for _, d := range defs {
		v21FactionBonuses[d.key] = d.bonus
		f := &SFFaction{Key: d.key, Name: d.name, NameEn: d.en, Franchise: "fwc", Origin: "세계관", Type: "진영", Desc: d.desc, Pal: d.pal, ProjCol: d.pal.Glow, Style: "mava", Voice: SFVoice{Lang: "en_noble", FX: 3}, Build: d.build, BldName: mavaBldNames(d.key), AgeNames: []string{"항목", "항목", "항목", "항목"}, BldReq: map[BKind]BKind{BAirbase: BStable, BSpecA: BStable, BSpecB: BTech, BTech: BUniversity}, BldDesc: map[BKind]string{BPowerGen: "", BShieldGen: "", BSpecB: ""}}
		for _, b := range append(append([]v21Bonus{}, d.bonus.Economy...), d.bonus.Military...) {
			f.Bonuses = append(f.Bonuses, b.Text())
		}
		f.Supers = mavaSupers(d.key)
		f.BldDesc[BNursery] = sfPenDesc("항목")
		sfDefine(f)

	}
}

var mavaShapes = map[string]string{}

func mavaAdd(f *SFFaction, rows []mavaRow) {
	for _, r := range rows {
		key := f.Key + "_" + r.key
		mavaShapes[key] = r.shape
		u := SFUnit{Key: key, Name: r.name, Desc: mavaUnitDesc(r.shape), Role: r.role, Bld: r.bld, Age: r.age, Line: key, H: r.h, Size: 1, Pow: r.pow, Hero: r.hero, Src: r.src, Abilities: mavaAbilities(f.Key, r.key)}
		if r.role == RElite || r.role == RLeader || (r.role == RScout && r.shape == "orc") {
			u.Rng = .7
			u.Proj = 0
		}
		if r.role == RCaster {
			u.Atk = 8
			u.Rng = 4
			u.Proj = 9
			u.AA = 1
		}
		if r.hero {
			u.HP = 560
			u.Atk = 34
			u.Rng = .7
			u.Time = 65
			u.Cost = &Cost{F: 180, G: 220}
			u.Note = ""
		}
		if r.src == "adaptation" {
			u.Note = ""
		}
		if r.bld == NumBKinds {
			sc17MorphOnly[key] = true
			u.Note = ""
		}
		switch r.shape {
		case "archer", "crossbow", "ranger", "fakizof", "axethrower":
			u.Rng = 5
			u.AA = 1
			u.Proj = 1
		case "pike", "todeket", "sisozag":
			u.Rng = 1.1
			u.Bonus = append(u.Bonus, [2]int{clsMount, 18})
		case "rigo", "wolf", "gunolib", "spider", "rigo_rider", "wolf_rider", "lancer", "sanefen", "murelem", "wraithrider", "mouth", "mikarap", "kobepu", "donovo":
			u.Rng = .7
			u.Proj = 0
		case "spider_rider":
			u.Rng = 4.5
			u.AA = 1
			u.Proj = 1
		case "sorcerer", "orvel", "dufifi":
			u.Rng = 5.5
			u.Atk = 22
			u.AA = 1
			u.Proj = 9
		case "sipobi":
			u.Rng = 6
			u.AA = 1
			u.Proj = 1
		case "direwyrm", "zusutar_fly", "dragon", "crow":
			u.Fly = true
			u.Rng = 3.5
			u.AA = 1
			u.Proj = 10
		case "drake", "drake_brood":
			u.Rng = 3
			u.Atk = 42
			u.Proj = 10
			u.Blast = 1.1
		case "colossant":
			u.HP = 1150
			u.Atk = 62
			u.Rng = 5
			u.AA = 1
			u.Proj = 1
			u.Volley = 3
		case "giant", "stone_troll":
			u.HP = 450
			u.Rng = 10
			u.Proj = 3
			u.Blast = 1.6
		case "ram", "ladder", "siege_tower":
			u.Rng = .7
			u.Proj = 0
			u.Bonus = append(u.Bonus, [2]int{clsBld2, 90})
		case "ballista", "catapult":
			u.Rng = 10
			u.Proj = 3
		case "mine":
			u.Blast = 2.5
			u.Bonus = append(u.Bonus, [2]int{clsBld2, 300})
		case "corsairship":
			u.Rng = 6
			u.Proj = 1
		case "bombardship":
			u.Rng = 10
			u.Proj = 3
		case "fireship":
			u.Rng = 3
			u.Proj = 10
		case "varnek":
			u.HP = 1800
			u.Atk = 90
			u.Blast = 1.5
			u.Cost = &Cost{F: 700, G: 900, S: 300}
			u.Time = 120
		case "pyrebeast":
			u.HP = 1500
			u.Atk = 65
			u.Blast = 1.5
			u.Rng = 2
			u.Proj = 10
		case "shade_wolf":
			u.HP = 1200
			u.Atk = 70
			u.Blast = 1.5
		}
		if r.shape == "crow" {
			u.Rng = 2
			u.Proj = 1
		}
		shape, role, rng, proj := r.shape, r.role, u.Rng, u.Proj
		u.Tune = func(d *UnitData) {

			switch shape {
			case "ram", "ballista", "catapult", "ladder", "siege_tower", "mine":
				d.Cat = "siege"
			case "fisher", "transport", "tradeboat", "corsairship", "bombardship", "fireship":
				d.Cat = "ship"
			default:
				if d.Cat == "vehicle" || d.Cat == "siege" || d.Cat == "monk" {
					d.Cat = "infantry"
				}
			}
			if rng > 0 {
				d.Rng = rng
			}
			if rng > 1 && d.Atk > 0 {
				d.Proj = proj
				if len(d.Attacks) > 0 {
					d.Attacks[0] = [2]int{clsPierce, int(d.Atk)}
				}
			}
			if rng > 0 && rng <= 1.1 {
				d.Proj = 0
				if len(d.Attacks) > 0 {
					d.Attacks[0] = [2]int{clsMelee, int(d.Atk)}
				}
			}
			if shape == "ladder" || shape == "siege_tower" {
				d.Garrison = 6
			}
			if role == RMedic {
				d.Atk = 0
				d.Attacks = nil
			}
		}
		f.U(u)
	}
}
func mavaUtility(f *SFFaction) {
	names := map[string][]string{
		"fwc_iron":      {"항목", "항목", "항목", "항목", "항목", "항목", "항목", "항목"},
		"fwc_atlantica": {"항목", "항목", "항목", "항목", "항목", "항목", "항목", "항목"},
		"fwc_cavern":    {"항목", "항목", "항목", "항목", "항목", "항목", "항목", "항목"},
		"fwc_north":     {"항목", "항목", "항목", "항목", "항목", "항목", "항목", "항목"},
	}[f.Key]
	rows := []mavaRow{mavaR("builder", names[0], "worker", RWorker, BTownCenter, 0, 1, 1), mavaR("steward", names[1], "captain", RLeader, BCastle, 0, 1.1, 1), mavaR("healer", names[2], "healer", RMedic, BMonastery, 1, 1, 1), mavaR("trader", names[3], "cart", RTrader, BMarket, 0, 1.4, 1), mavaR("fisher", names[4], "fisher", RFisher, BDock, 0, 1.5, 1), mavaR("transport", names[5], "transport", RTransport, BDock, 1, 2.5, 1), mavaR("tradeboat", names[6], "tradeboat", RTrader, BDock, 1, 2.2, 1), mavaR("herd", names[7], "herd", RHerd, BNursery, 0, .8, 1), mavaR("corsairship", "항목", "corsairship", RNaval, BDock, 1, 2.5, 1), mavaR("bombardship", "항목", "bombardship", RNavalHeavy, BDock, 2, 3, 1), mavaR("fireship", "항목", "fireship", RNavalLight, BDock, 1, 2.1, 1)}
	for i := range rows {
		if i > 0 {
			rows[i].src = "adaptation"
		}
	}
	mavaAdd(f, rows)
	if f.Key == "fwc_iron" {
		mavaAdd(f, []mavaRow{{"pezigu", "항목", "crow", RGunship, BAirbase, 2, .85, .65, false, "adaptation"}})
	}
	if f.Key == "fwc_north" {
		mavaAdd(f, []mavaRow{{"frost_bat", "항목", "crow", RGunship, BAirbase, 2, 1.25, .85, false, "adaptation"}})
	}
	if f.Key == "fwc_atlantica" {
		f.ScoutKey = f.Key + "_orc_scout"
		mavaAdd(f, []mavaRow{{"orc_scout", "항목", "orc", RScout, BTownCenter, 0, .95, 1, false, "adaptation"}})
	}
	if f.Key == "fwc_iron" {
		f.ScoutKey = f.Key + "_rigo"
	}
	if f.Key == "fwc_cavern" {
		f.ScoutKey = f.Key + "_gunolib"
	}
	if f.Key == "fwc_north" {
		f.ScoutKey = f.Key + "_kilomip"
	}
	mavaAdd(f, []mavaRow{{"varnek", "항목", "varnek", RHero, BSpecB, 3, 2.7, 1, true, "adaptation"}})
}
func mavaIronmarch(f *SFFaction) {
	mavaAdd(f, []mavaRow{
		mavaR("stoneborn", "항목", "stoneborn", RMelee, BBarracks, 0, 1.1, 1.1), mavaR("crossbow", "항목", "crossbow", RAntiAir, BBarracks, 0, 1.1, 1), mavaR("pikeman", "항목", "pike", RMelee, BBarracks, 1, 1.1, 1), mavaR("berserker", "항목", "berserker", RElite, BBarracks, 2, 1.2, 1.2), mavaR("wildman", "항목", "wildman", RMelee, BArchery, 0, 1, 1), mavaX(mavaR("axethrower", "항목", "axethrower", RTrooper, BArchery, 1, 1, 1)), mavaX(mavaR("deathbringer", "항목", "deathbringer", RElite, BSpecA, 3, 1.2, 1.5)), mavaR("labourer", "항목", "worker", RWorker, BLumber, 0, .9, 1), mavaX(mavaR("rigo", "항목", "rigo", RScout, BStable, 0, 1.15, 1)), mavaR("rigo_rider", "항목", "rigo_rider", RMounted, BStable, 1, 1.6, 1.1), mavaR("ram", "항목", "ram", RTank, BSiege, 1, 1.8, 1), mavaR("ballista", "항목", "ballista", RArtillery, BSiege, 2, 1.8, 1), mavaR("mine", "항목", "mine", RSuicide, BSiege, 2, 1.1, 1), mavaR("ladder", "항목", "ladder", RTank, BSiege, 1, 2, .6), mavaH("lurumef", "항목", "lurumef", 1, 1), mavaH("sipobi", "항목", "sipobi", 1, 1.25), mavaH("donovo", "항목", "donovo", 2, 1.8), mavaH("orvel", "항목", "orvel", 2, 1.2),
	})
	mavaUtility(f)
}
func mavaCinderfield(f *SFFaction) {
	mavaAdd(f, []mavaRow{
		mavaR("orc", "항목", "orc", RMelee, BBarracks, 0, .95, .8), mavaR("archer", "항목", "archer", RAntiAir, BBarracks, 0, .95, .85), mavaX(mavaR("black_orc", "항목", "bamanuz", RElite, BBarracks, 2, 1.15, 1.2)), mavaR("todeket", "항목", "todeket", RMelee, BArchery, 1, 1.05, 1.1), mavaR("corsair", "항목", "corsair", RElite, BArchery, 1, 1, 1), mavaR("sandmarcher_archer", "항목", "fakizof", RAntiAir, BArchery, 1, 1.05, 1.15), mavaX(mavaR("sandmarcher_lancer", "항목", "lancer", RMounted, BStable, 1, 1.7, 1.05)), mavaR("mountain_troll", "항목", "troll", RBeast, BStable, 1, 2.1, 1.35), mavaR("drummer_troll", "항목", "drummer", RBeast, BStable, 2, 2.2, 1.1), mavaR("attack_troll", "항목", "armored_troll", RBeast, BStable, 3, 2.5, 1.8), mavaR("colossant", "항목", "colossant", RAssault, BSpecA, 3, 3.6, 1.5), mavaX(mavaR("shadow_rider", "항목", "murelem", RMounted, BSpecA, 3, 1.75, 1.6)), mavaH("wraithrider", "항목", "wraithrider", 1, 1.7), mavaR("labourer", "항목", "worker", RWorker, BLumber, 0, .9, 1), mavaR("ram", "항목", "ram", RTank, BSiege, 1, 1.8, 1), mavaR("catapult", "항목", "catapult", RArtillery, BSiege, 2, 1.85, 1), mavaR("siege_tower", "항목", "siege_tower", RTank, BSiege, 2, 2.5, 1), mavaX(mavaH("fegivi", "항목", "fegivi", 1, 1.2)), mavaH("mouth", "항목", "mouth", 2, 1.8), mavaAirHero(mavaH("gupufi", "항목", "direwyrm", 2, 2.8)), mavaAirHero(mavaH("mikarap", "항목", "direwyrm", 2, 2.8)), mavaH("zusutar", "항목", "zusutar_fly", 3, 3.1), mavaR("pyrebeast", "항목", "pyrebeast", RBeast, NumBKinds, 3, 3.1, 2),
	})
	mavaUtility(f)
}
func mavaGoblins(f *SFFaction) {
	mavaAdd(f, []mavaRow{
		mavaR("goblin", "항목", "goblin", RMelee, BBarracks, 0, .8, .8), mavaR("archer", "항목", "archer", RAntiAir, BBarracks, 0, .8, .8), mavaX(mavaR("half_troll_sword", "항목", "kumifod", RElite, BArchery, 2, 1.4, 1.2)), mavaR("half_troll_pike", "항목", "pike", RMelee, BArchery, 1, 1.4, 1.3), mavaR("cave_troll", "항목", "troll", RBeast, BStable, 1, 2.2, 1.4), mavaR("gunolib", "항목", "gunolib", RScout, BStable, 0, .65, 1), mavaR("spider", "항목", "spider", RBeast, BStable, 1, 1.1, 1), mavaR("spider_rider", "항목", "spider_rider", RMounted, BStable, 1, 1.6, 1), mavaX(mavaR("drake_brood", "항목", "drake_brood", RBeast, BSpecA, 2, 1.8, 1.4)), mavaR("fire_drake", "항목", "drake", RBeast, BSpecB, 3, 2.8, 1.6), mavaR("giant", "항목", "giant", RArtillery, BSiege, 2, 3.1, 1.2), mavaX(mavaH("bune", "항목", "bune", 1, 1.3)), mavaH("kobepu", "항목", "kobepu", 1, 1.65), mavaH("sepeta", "항목", "spider", 2, 2.5), mavaAirHero(mavaH("rubasi", "항목", "dragon", 3, 3.4)), mavaR("pyrebeast", "항목", "pyrebeast", RBeast, NumBKinds, 3, 3.1, 2),
	})
	mavaUtility(f)
}
func mavaNorthwar(f *SFFaction) {
	mavaAdd(f, []mavaRow{
		mavaX(mavaR("varek", "항목", "varek", RCaster, BBarracks, 0, 1.1, 1)), mavaX(mavaR("gunrikevo", "항목", "gunrikevo", RMelee, BBarracks, 0, 1, 1)), mavaX(mavaR("kenune_spear", "항목", "pike", RMelee, BBarracks, 0, 1, 1)), mavaX(mavaR("kenune_axe", "항목", "axethrower", RAntiAir, BBarracks, 0, 1, 1)), mavaX(mavaR("black_sizobam", "항목", "sizobam", RElite, BArchery, 2, 1.2, 1.3)), mavaX(mavaR("dark_ranger", "항목", "ranger", RAntiAir, BArchery, 2, 1.1, 1.35)), mavaX(mavaR("snow_troll", "항목", "sanefen", RMounted, BStable, 2, 1.9, 1.5)), mavaX(mavaR("hill_troll", "항목", "sisozag", RBeast, BStable, 2, 2.5, 1.6)), mavaX(mavaR("sorcerer", "항목", "sorcerer", RCaster, BMonastery, 1, 1.1, 1)), mavaX(mavaR("wight", "항목", "wight", RMelee, BSpecA, 2, 1.15, 1.5)), mavaX(mavaR("kilomip", "항목", "wolf", RScout, BStable, 0, 1.2, 1)), mavaX(mavaR("wolf_rider", "항목", "wolf_rider", RMounted, BStable, 1, 1.65, 1)), mavaX(mavaR("stone_thrower", "항목", "stone_troll", RArtillery, BSiege, 2, 2.6, 1.2)), mavaX(mavaH("nefogu", "항목", "nefogu", 1, 1.2)), mavaX(mavaH("dufifi", "항목", "dufifi", 2, 1.2)), mavaX(mavaH("fivoni", "항목", "fivoni", 2, 2.6)), mavaX(mavaH("mikarap", "항목", "mikarap", 2, 1.8)), mavaX(mavaH("zusutar", "항목", "zusutar", 3, 1.4)), mavaX(mavaR("shade_wolf", "항목", "shade_wolf", RBeast, NumBKinds, 3, 3.2, 2)),
	})
	mavaUtility(f)
}
func mavaUnitDesc(shape string) string {
	switch shape {
	case "worker":
		return "건물 건설, 자원 채집과 기계 병기 수리를 담당합니다."
	case "pike", "todeket", "sisozag":
		return "긴 창과 중무장으로 적 기병을 저지합니다."
	case "archer", "crossbow", "ranger", "fakizof", "axethrower":
		return "지상과 공중의 적을 공격하는 원거리 병력입니다."
	case "ballista", "catapult", "giant", "stone_troll":
		return "먼 거리에서 포격하며 지면 공격으로 숲을 제거할 수 있습니다."
	case "ram", "ladder", "siege_tower":
		return "공성 부대입니다. 적 건물에 강하며 사다리와 공성탑은 병력을 수송합니다."
	case "healer":
		return "상처 입은 아군을 치료합니다. 이 게임의 지원 병종으로 추가했습니다."
	case "direwyrm", "zusutar_fly", "dragon", "crow":
		return "지형을 넘어 비행하며 적을 공격합니다. 궁수와 방어탑에 주의해야 합니다."
	case "varnek":
		return "막대한 비용이 필요한 인장 영웅입니다. 인장 획득 대신 후기 기술 시설에서 소환합니다."
	case "varek":
		return "네 종류의 병력을 잠시 불러 지원합니다. 해당 병종은 병영과 야수우리에서도 모두 직접 생산됩니다."
	default:
		return "대륙 전투의 무장과 역할을 단일 개체 전투에 맞게 재구성한 병력입니다."
	}
}
