package main

import "strings"

type gaviRow struct {
	key, name, race, shape string
	role                   Role
	bld                    BKind
	age                    int
	h, pow                 float64
	skill                  string
}

var gaviLooks = map[string]gaviRow{}

func init() {
	for _, d := range []struct {
		key, name, en, desc string
		pal                 SFPal
		build               func(*SFFaction)
		bonus               v21FactionBonus
	}{
		{"fhb_romulia", "부대", "Unit", "", SFPal{hexc(0x8f2935), hexc(0xe4dac2), hexc(0xd4ab52), hexc(0x939fa4), hexc(0x91d8ff), hexc(0x332c33)}, gaviHuman, vs(vb("food", "gather", .10), vb("medic", "work", .10), vb("siege", "atk", .10), vb("foot", "train", .10))},
		{"fhb_seonhwan", "부대", "Unit", "", SFPal{hexc(0x267e71), hexc(0xce3e39), hexc(0xe2b956), hexc(0x9aa9a5), hexc(0x85f1ce), hexc(0x26343a)}, gaviSeonhwan, vs(vb("trader", "spd", .15), vb("zavizus", "los", 1), vb("zavizus", "atk", .10), vb("building", "hp", .10))},
		{"fhb_silien", "부대", "Unit", "", SFPal{hexc(0x416d9a), hexc(0xcbd6d6), hexc(0xd8be76), hexc(0xacbdc6), hexc(0xa3f1d2), hexc(0x273643)}, gaviElf, vs(vb("wood", "gather", .15), vb("caster", "hp", .05), vb("zavizus", "rng", 1), vb("army", "spd", .05))},
		{"fhb_halfmen", "부대", "Unit", "", SFPal{hexc(0x365978), hexc(0x6e4935), hexc(0xd5a550), hexc(0x969d9b), hexc(0xffb655), hexc(0x2d2f35)}, gaviDwarf, vs(vb("stone", "gather", .15), vb("worker", "repair", .15), vb("siege", "hp", .15), vb("foot", "pa", 1))},
	} {
		f := &SFFaction{Key: d.key, Name: d.name, NameEn: d.en, Franchise: "fhb", Origin: "세계관", Type: "진영", Desc: d.desc, Pal: d.pal, Style: d.key, Voice: SFVoice{Lang: "en_noble"}, ProjCol: d.pal.Glow, Build: d.build, BldName: gaviBuildingNames(d.key), AgeNames: []string{"항목", "항목", "항목", "항목"}, BldReq: map[BKind]BKind{BTech: BUniversity, BSpecB: BTech, BAirbase: BStable}, BldDesc: map[BKind]string{BSpecA: "", BSpecB: "", BPowerGen: "", BShieldGen: ""}}
		f.Supers = gaviMonumentSupports(f.Key)
		f.BldDesc[BNursery] = gaviNurseryDescription(f.Key)
		v21FactionBonuses[d.key] = d.bonus
		for _, b := range append(append([]v21Bonus{}, d.bonus.Economy...), d.bonus.Military...) {
			f.Bonuses = append(f.Bonuses, b.Text())
		}
		sfDefine(f)
	}
}

func gaviAdd(f *SFFaction, rows []gaviRow) {
	for _, r := range rows {
		key := f.Key + "_" + r.key
		gaviLooks[key] = r
		su := SFUnit{Key: key, Name: r.name, Desc: gaviRoleDescription(r), Role: r.role, Bld: r.bld, Age: r.age, Line: key, H: r.h, Size: 1, Pow: r.pow, Src: "base", Abilities: gaviAbilities(f, key, r.skill)}
		if su.H == 0 {
			su.H = 1
		}
		if su.Pow == 0 {
			su.Pow = 1
		}
		if r.role == RHero {
			su.Hero = true
		}
		if r.role == RCaster || (r.role == RHero && r.shape == "mage") {
			su.Atk = ternF(r.role == RHero, 25, 9)
			su.Rng = 5
			su.AA = 1
			su.Proj = 11
		}
		if strings.HasPrefix(r.race, "bafo_") {
			su.Src = "expansion"
			su.Note = ""
		}
		if r.skill == "utility" {
			su.Src = "mod"
			su.Note = ""
		}
		switch r.shape {
		case "sword", "spear", "halberd", "tamifug", "axe", "hammer", "slayer", "lotapid", "gazuvup", "zuteruf", "ratusi", "vunome", "nigusup", "bear", "lion", "terracotta":
			su.Rng = .65
		case "horse", "gavapat", "mugimer", "zavupil", "tarafa", "deer", "subekev":
			su.Rng = .7
		case "bow", "crossbow", "crane", "handgun", "hailgun", "flamegun", "dogiro", "kalelu", "dotuni", "dwarfgun":
			su.AA = 1
		}
		if r.shape == "dragon" || r.shape == "flamebird" || r.shape == "pegasus" || r.shape == "zasalez" || r.shape == "fefepu" || r.shape == "relarat" || r.shape == "posagiz" || r.shape == "prosecutor" || r.shape == "katare" || r.shape == "poduduk" || r.shape == "sutepog" || r.shape == "airship" || r.shape == "fepofi" || r.shape == "segegiv" {
			su.Fly = true
			su.AA = 1
		}
		rCopy := r
		su.Tune = func(u *UnitData) {
			if u.Cat == "monk" {
				u.Cat = "infantry"
			}
			if rCopy.shape == "terracotta" {
				u.Cat = "infantry"
			}
			if rCopy.shape == "shark" || rCopy.shape == "turtle" || rCopy.shape == "subekev" {
				u.Cat = "cavalry"
			}
			if rCopy.shape == "balltatide" {
				u.Fly = true
				u.Cat = "air"
				u.Alt = 1.6
				u.AA = 1
				u.Rng = 5
				u.Proj = 12
				if len(u.Attacks) > 0 {
					u.Attacks[0] = [2]int{clsPierce, int(u.Atk)}
				}
			}
			switch rCopy.shape {
			case "tradeboat":
				u.Cat = "ship"
			case "mage":
				u.Rng = 5
				u.Proj = 11
				if len(u.Attacks) > 0 {
					u.Attacks[0] = [2]int{clsPierce, int(u.Atk)}
				}
			case "sword", "spear", "halberd", "tamifug", "axe", "hammer", "slayer", "lotapid", "gazuvup", "zuteruf", "ratusi", "vunome", "nigusup", "bear", "lion", "terracotta", "horse", "gavapat", "mugimer", "zavupil", "tarafa", "deer", "subekev":
				if rCopy.role == RMounted || rCopy.role == RBeast || rCopy.role == RScout {
					u.Cat = "cavalry"
				} else {
					u.Cat = "infantry"
				}
				if u.Atk > 0 {
					u.Proj = 0
					u.MinR = 0
					u.Rng = .7
					u.Attacks[0] = [2]int{clsMelee, int(u.Atk)}
				}
			case "bow", "crossbow", "dogiro", "kalelu", "dotuni":
				u.Proj = 0
			case "horsegun":
				u.Cat = "cavalry"
				u.AA = 1
				u.Rng = 5
				u.Proj = 12
			case "handgun", "hailgun", "crane", "dwarfgun":
				u.Proj = 12
			case "cannon", "mortar", "rocket", "organ", "steam", "vugagaz", "kezosir", "compass", "trebuchet", "dezedun":
				u.Cat = "siege"
			case "dragon", "flamebird", "pegasus", "zasalez", "fefepu", "relarat", "posagiz", "prosecutor", "katare":
				u.Cat = "air"
			default:
				if u.Cat == "vehicle" && rCopy.role != RTank && rCopy.role != RAssault {
					u.Cat = "infantry"
				}
			}
		}
		f.U(su)
	}
}
func gaviRoleDescription(r gaviRow) string {
	switch r.role {
	case RWorker:
		return "자원을 채집하고 건물을 건설하며 아군 건물과 기계를 수리합니다."
	case RLeader:
		return "국왕 수호전에서 지켜야 하는 통합 진영의 지도자입니다."
	case RMedic:
		return "아군 생체 병력을 치료하고 마법으로 지원합니다."
	case RCaster:
		return "마법 공격과 능동 주문으로 아군을 지원하거나 적 전열을 무너뜨립니다."
	case RArtillery:
		return "먼 거리에서 범위 피해를 주는 공성 병기입니다. 지면 포격으로 나무를 제거할 수 있습니다."
	case RHero:
		return "고유 능력을 가진 영웅입니다. 한 명만 보유하며 사망하면 다시 생산할 수 있습니다."
	case RScout:
		return "빠른 이동과 넓은 시야로 지형과 적의 위치를 정찰합니다."
	case RMounted, RBeast:
		return "기동력과 돌격을 이용해 적의 측면과 원거리 병력을 공격합니다."
	case RAntiAir:
		return "지상과 공중의 적을 모두 공격하는 원거리 병력입니다."
	case RGunship, RFighter, RBomber:
		return "지형을 넘어 비행하며 적을 공격합니다. 지상 대공 병력에 주의해야 합니다."
	case RFisher:
		return "물가의 어족 자원을 채집합니다."
	case RTransport:
		return "아군 병력을 싣고 수로를 건넙니다."
	case RTrader:
		return "아군 교역소 사이를 오가며 교역 수익을 얻습니다."
	default:
		return "장비와 역할에 맞춰 전열에서 싸웁니다. 같은 진영의 다른 계열 병종과 함께 생산할 수 있습니다."
	}
}
func gaviUtility(f *SFFaction, race, worker, healer, scout, leader string) {
	gaviAdd(f, []gaviRow{
		{"worker", worker, race, "worker", RWorker, BTownCenter, 0, .98, 1, "utility"},
		{"scout", scout, race, "horse", RScout, BStable, 0, 1.45, 1, "utility"},
		{"healer", healer, race, "priest", RMedic, BMonastery, 1, 1, 1, "heal"},
		{"leader", leader, race, "noble", RLeader, BCastle, 0, 1.15, 1, "utility"},
		{"fisher", "항목", race, "fisher", RFisher, BDock, 0, 1.4, 1, "utility"},
		{"transport", "항목", race, "transport", RTransport, BDock, 0, 2.1, 1, "utility"},
		{"trader", "항목", race, "wagon", RTrader, BMarket, 0, 1.35, 1, "utility"},
		{"trade_ship", "항목", race, "tradeboat", RTrader, BDock, 0, 2.0, 1, "utility"},
		{"warship", "항목", race, "warship", RNaval, BDock, 1, 2.5, 1, "utility"},
	})
}
func gaviHuman(f *SFFaction) {
	gaviUtility(f, "empire", "항목", "항목", "항목", "항목")
	gaviAdd(f, []gaviRow{
		{"swordsman", "항목", "empire", "sword", RMelee, BBarracks, 0, 1, 1, ""},
		{"spearman", "항목", "empire", "spear", RMelee, BBarracks, 0, 1, 1, ""},
		{"halberdier", "항목", "empire", "halberd", RMelee, BBarracks, 1, 1, 1.25, ""},
		{"tamifug", "항목", "empire", "tamifug", RElite, BBarracks, 2, 1.08, 1.25, ""},
		{"crossbow", "항목", "empire", "crossbow", RAntiAir, BArchery, 0, 1, 1.1, ""},
		{"handgunvoru", "항목", "empire", "handgun", RAntiAir, BArchery, 1, 1, 1.35, ""},
		{"outrider", "항목", "empire", "horsegun", RMounted, BStable, 1, 1.5, 1.15, ""},
		{"zavupil", "항목", "empire", "zavupil", RBeast, BStable, 2, 1.9, 2, "charge"},
		{"mortar", "항목", "empire", "mortar", RArtillery, BSiege, 1, 1.25, .85, ""},
		{"great_cannon", "항목", "empire", "cannon", RArtillery, BSiege, 2, 1.45, 1.2, ""},
		{"mufofel", "항목", "empire", "rocket", RArtillery, BSiege, 3, 1.7, 1.55, ""},
		{"boiler_wagon", "항목", "empire", "steam", RTank, BSiege, 3, 2.2, 1.8, "steam"},
		{"bibekub", "항목", "empire", "kezosir", RArtillery, BSiege, 3, 1.9, 1.3, "light"},
		{"battle_cleric", "항목", "empire", "hammer", RDuelist, BMonastery, 1, 1.1, 1.25, "faith"},
		{"flame_magister", "항목", "empire", "mage", RCaster, BMonastery, 2, 1.1, 1.1, "fire"},
		{"nuvadof", "항목", "porokuv", "spear", RMelee, BBarracks, 0, 1, .9, ""},
		{"peasant_archer", "항목", "porokuv", "bow", RAntiAir, BArchery, 0, 1, .9, ""},
		{"errant_knight", "항목", "porokuv", "horse", RMounted, BStable, 1, 1.7, 1.5, "charge"},
		{"relic_knight", "항목", "porokuv", "gavapat", RMounted, BStable, 3, 1.8, 2.1, "blessing"},
		{"winged_knight", "항목", "porokuv", "pegasus", RGunship, BAirbase, 2, 2, 1.2, "charge"},
		{"zasalez", "항목", "porokuv", "zasalez", RGunship, BAirbase, 3, 2.5, 1.8, "charge"},
		{"trebuchet", "항목", "porokuv", "trebuchet", RArtillery, BSiege, 1, 1.8, 1, ""},
		{"gokito", "항목", "fazeba", "bow", RAntiAir, BArchery, 0, 1, 1.15, ""},
		{"armoured_gokito", "항목", "fazeba", "axe", RMelee, BBarracks, 1, 1.08, 1.5, ""},
		{"kivolug", "항목", "fazeba", "handgun", RAntiAir, BArchery, 2, 1.1, 1.6, ""},
		{"ice_guard", "항목", "fazeba", "kalelu", RAntiAir, BArchery, 3, 1.1, 1.8, "ice"},
		{"winged_lancer", "항목", "fazeba", "horse", RMounted, BStable, 1, 1.8, 1.5, "charge"},
		{"bear_lancer", "항목", "fazeba", "mugimer", RBeast, BStable, 2, 2, 2.3, "charge"},
		{"elemental_bear", "항목", "fazeba", "bear", RBeast, BSpecB, 3, 3.3, 5, "ice"},
		{"frost_seer", "항목", "fazeba", "mage", RCaster, BMonastery, 2, 1.1, 1.2, "ice"},
		{"fokuniv", "항목", "bafo_city", "sword", RMelee, BSpecA, 1, 1, 1.3, ""},
		{"fusilier", "항목", "bafo_city", "hailgun", RAntiAir, BSpecA, 2, 1, 1.5, ""},
		{"cavalier", "항목", "bafo_city", "horse", RMounted, BSpecA, 2, 1.8, 1.6, "charge"},
		{"semomot", "항목", "bafo_storm", "gazuvup", RElite, BSpecA, 2, 1.3, 1.8, "faith"},
		{"annihilator", "항목", "bafo_storm", "gazuvup", RElite, BSpecB, 3, 1.5, 2.5, "thunder"},
		{"prosecutor", "항목", "bafo_storm", "prosecutor", RGunship, BAirbase, 2, 1.6, 1.3, "thunder"},
		{"guzopel", "항목", "bafo_storm", "dragon", RGunship, BSpecB, 3, 3.0, 2.3, "fire"},
		{"tute_podaba", "항목", "empire", "zasalez", RHero, BCastle, 2, 2.6, 1.4, "emperor"},
		{"nevure", "항목", "porokuv", "zasalez", RHero, BCastle, 2, 2.6, 1.3, "blessing"},
		{"noratu", "항목", "fazeba", "mage", RHero, BCastle, 2, 1.2, 1.2, "dadunof"},
	})
}
func gaviSeonhwan(f *SFFaction) {
	gaviUtility(f, "seonhwan", "항목", "항목", "항목", "항목")
	gaviAdd(f, []gaviRow{
		{"peasant_spear", "항목", "seonhwan", "spear", RMelee, BBarracks, 0, 1, .9, ""},
		{"peasant_archer", "항목", "seonhwan", "bow", RAntiAir, BArchery, 0, 1, .9, ""},
		{"verdant_warrior", "항목", "seonhwan", "sword", RMelee, BBarracks, 1, 1.1, 1.35, "harmony"},
		{"verdant_halberd", "항목", "seonhwan", "halberd", RMelee, BBarracks, 1, 1.15, 1.4, "harmony"},
		{"verdant_crossbow", "항목", "seonhwan", "crossbow", RAntiAir, BArchery, 1, 1.1, 1.35, ""},
		{"dragon_guard", "항목", "seonhwan", "halberd", RElite, BBarracks, 3, 1.2, 1.9, "harmony"},
		{"dragon_crossbow", "항목", "seonhwan", "crossbow", RAntiAir, BArchery, 3, 1.2, 1.9, ""},
		{"iron_rain", "항목", "seonhwan", "hailgun", RHeavyInf, BArchery, 1, 1.1, 1.2, ""},
		{"heron_gunner", "항목", "seonhwan", "crane", RSniper, BArchery, 2, 1.1, 1.2, "snipe"},
		{"peasant_horse", "항목", "seonhwan", "horse", RMounted, BStable, 0, 1.5, .9, ""},
		{"verdant_lancer", "항목", "seonhwan", "horse", RMounted, BStable, 1, 1.7, 1.4, "charge"},
		{"fefepu", "항목", "seonhwan", "fefepu", RGunship, BAirbase, 2, 2.2, 1.45, "charge"},
		{"cloud_lamp", "항목", "seonhwan", "segegiv", RGunship, BAirbase, 1, 2.1, .9, "reveal"},
		{"cloud_barge", "항목", "seonhwan", "fepofi", RBomber, BAirbase, 3, 3.2, 1.6, ""},
		{"sentinel", "항목", "seonhwan", "terracotta", RAssault, BSpecB, 3, 3.5, 1.35, "stone"},
		{"grand_cannon", "항목", "seonhwan", "cannon", RArtillery, BSiege, 2, 1.5, 1.2, ""},
		{"fire_rain", "항목", "seonhwan", "rocket", RArtillery, BSiege, 3, 1.7, 1.5, ""},
		{"war_compass", "항목", "seonhwan", "compass", RArtillery, BSiege, 2, 2, 1.1, "comet"},
		{"alchemist", "항목", "seonhwan", "mage", RCaster, BMonastery, 1, 1.1, 1, "metal"},
		{"masulol", "항목", "seonhwan", "mage", RCaster, BMonastery, 2, 1.1, 1.15, "comet"},
		{"mipimot", "항목", "seonhwan", "mage", RCaster, BMonastery, 3, 1.2, 1.4, "harmony"},
		{"heaven_lion", "항목", "seonhwan", "lion", RBeast, BSpecA, 2, 2.4, 3, "charge"},
		{"moon_bird", "항목", "seonhwan", "relarat", RGunship, BAirbase, 3, 2.8, 1.7, "light"},
		{"onyx_dezupu", "항목", "seonhwan", "katare", RFighter, BAirbase, 1, 1.4, 1.15, ""},
		{"verdant_lion", "항목", "seonhwan", "lion", RBeast, BSpecA, 2, 2.0, 2.2, "harmony"},
		{"jet_lion", "항목", "seonhwan", "lion", RBeast, BSpecA, 2, 2.0, 2.3, "metal"},
		{"nuni_podu", "항목", "seonhwan", "mage", RHero, BCastle, 2, 1.2, 1.2, "gisokum"},
		{"suva_panu", "항목", "seonhwan", "mage", RHero, BCastle, 2, 1.2, 1.3, "ligakob"},
		{"goge_bo", "항목", "seonhwan", "tamifug", RHero, BCastle, 3, 1.25, 1.5, "notuniv"},
	})
	gaviDragonForms(f)
}
func gaviElf(f *SFFaction) {
	gaviUtility(f, "high", "항목", "항목", "항목", "항목")
	gaviAdd(f, []gaviRow{
		{"spearman", "항목", "high", "spear", RMelee, BBarracks, 0, 1.06, 1.1, ""},
		{"archer", "항목", "high", "dogiro", RAntiAir, BArchery, 0, 1.06, 1.15, ""},
		{"faropep", "항목", "high", "crossbow", RAntiAir, BArchery, 1, 1.08, 1.5, ""},
		{"fidekem", "항목", "high", "tamifug", RElite, BBarracks, 2, 1.12, 1.8, ""},
		{"flamebird_guard", "항목", "high", "halberd", RElite, BBarracks, 3, 1.15, 2.1, "blessing"},
		{"argent_lancer", "항목", "high", "horse", RMounted, BStable, 1, 1.75, 1.4, "charge"},
		{"wyrm_noble", "항목", "high", "gavapat", RMounted, BStable, 3, 1.9, 2, "charge"},
		{"dezedun", "항목", "high", "dezedun", RArtillery, BSiege, 1, 1.5, 1, ""},
		{"flamebird", "항목", "high", "flamebird", RGunship, BAirbase, 2, 2.3, 1.3, "fire"},
		{"astral_wyrm", "항목", "high", "dragon", RGunship, BSpecB, 3, 3.6, 2.5, "fire"},
		{"mage", "항목", "high", "mage", RCaster, BMonastery, 1, 1.1, 1, "light"},
		{"padudad", "항목", "dark", "spear", RMelee, BBarracks, 0, 1.05, 1.1, ""},
		{"dafimeb", "항목", "dark", "crossbow", RAntiAir, BArchery, 1, 1.05, 1.4, ""},
		{"blade_sister", "항목", "dark", "zuteruf", RMelee, BBarracks, 1, 1.05, 1.5, "frenzy"},
		{"black_guard", "항목", "dark", "halberd", RElite, BBarracks, 3, 1.15, 2, ""},
		{"executioner", "항목", "dark", "tamifug", RElite, BBarracks, 2, 1.1, 1.85, ""},
		{"tarafa", "항목", "dark", "tarafa", RMounted, BStable, 2, 1.8, 1.7, "charge"},
		{"mafedo", "항목", "dark", "mafedo", RBeast, BSpecB, 3, 2.7, 4, "fire"},
		{"black_dragon", "항목", "dark", "dragon", RGunship, BSpecB, 3, 3.4, 2.4, "fire"},
		{"sorceress", "항목", "dark", "mage", RCaster, BMonastery, 2, 1.1, 1.1, "shadow"},
		{"grove_guard", "항목", "wood", "dogiro", RAntiAir, BArchery, 0, 1.05, 1.2, ""},
		{"mofoveb", "항목", "wood", "dogiro", RSniper, BArchery, 2, 1.1, 1.5, "stalk"},
		{"warddifudi", "항목", "wood", "zuteruf", RMelee, BBarracks, 1, 1.08, 1.5, "frenzy"},
		{"thorn_rider", "항목", "wood", "deer", RMounted, BStable, 2, 1.8, 1.8, "charge"},
		{"ratusi", "항목", "wood", "ratusi", RMelee, BSpecA, 1, 1.5, 1.6, ""},
		{"vunome", "항목", "wood", "vunome", RBeast, BSpecB, 3, 3, 4, "roots"},
		{"bovorip", "항목", "wood", "mage", RCaster, BMonastery, 2, 1.1, 1.2, "growth"},
		{"warden", "항목", "bafo_kolezid", "spear", RElite, BSpecA, 2, 1.15, 1.5, "harmony"},
		{"sentinel", "항목", "bafo_kolezid", "kalelu", RAntiAir, BSpecA, 2, 1.1, 1.65, "light"},
		{"bonazet", "항목", "bafo_kolezid", "hammer", RElite, BSpecA, 3, 1.25, 2, "stone"},
		{"bonedo", "항목", "bafo_dapivi", "tamifug", RMelee, BSpecA, 1, 1.05, 1.4, ""},
		{"galefut", "항목", "bafo_dapivi", "subekev", RMounted, BStable, 2, 2, 1.9, "thunder"},
		{"vufime", "항목", "bafo_dapivi", "shark", RBeast, BSpecA, 2, 2.3, 2.7, ""},
		{"vanetig", "항목", "bafo_dapivi", "turtle", RBeast, BSpecB, 3, 3.5, 5, "blessing"},
		{"blood_votary", "항목", "bafo_rivapi", "snake", RElite, BSpecA, 2, 1.5, 1.75, "frenzy"},
		{"tebafep", "항목", "bafo_rivapi", "prosecutor", RFighter, BAirbase, 2, 1.5, 1.4, ""},
		{"koguke", "항목", "bafo_gazadot", "vunome", RElite, BSpecA, 2, 2, 2.5, "roots"},
		{"bark_revenant", "항목", "bafo_gazadot", "ratusi", RMelee, BSpecA, 1, 1.4, 1.5, "blink"},
		{"radovi", "항목", "wood", "vunome", RHero, BCastle, 3, 3.1, 2, "roots"},
		{"kokoki", "항목", "high", "sword", RHero, BCastle, 2, 1.25, 1.35, "emperor"},
		{"kobano", "항목", "high", "mage", RHero, BCastle, 2, 1.2, 1.15, "lizolim"},
		{"pidofob", "항목", "dark", "noble", RHero, BCastle, 2, 1.3, 1.45, "shadow"},
		{"sivegi", "항목", "bafo_rivapi", "snake", RHero, BCastle, 3, 2.5, 1.7, "shadow"},
	})
}
func gaviDwarf(f *SFFaction) {
	gaviUtility(f, "dwarf", "항목", "항목", "항목", "항목")
	gaviAdd(f, []gaviRow{
		{"warrior", "항목", "dwarf", "axe", RMelee, BBarracks, 0, .85, 1.2, ""},
		{"miner", "항목", "dwarf", "worker", RMelee, BBarracks, 0, .85, 1.05, ""},
		{"segutus", "항목", "dwarf", "axe", RElite, BBarracks, 1, .9, 1.45, ""},
		{"maulguard", "항목", "dwarf", "hammer", RElite, BBarracks, 2, .9, 1.85, ""},
		{"gumepet", "항목", "dwarf", "axe", RElite, BBarracks, 3, .95, 2.1, "stone"},
		{"slayer", "항목", "slayer", "slayer", RMelee, BBarracks, 1, .95, 1.5, "frenzy"},
		{"crossman", "항목", "dwarf", "crossbow", RAntiAir, BArchery, 0, .85, 1.2, ""},
		{"firelock", "항목", "dwarf", "dwarfgun", RAntiAir, BArchery, 1, .85, 1.4, ""},
		{"sonilon", "항목", "dwarf", "flamegun", RHeavyInf, BArchery, 2, .95, 1.7, "fire"},
		{"feud_sling", "항목", "dwarf", "trebuchet", RArtillery, BSiege, 1, 1.3, 1, ""},
		{"cannon", "항목", "dwarf", "cannon", RArtillery, BSiege, 2, 1.3, 1.35, ""},
		{"volley_gun", "항목", "dwarf", "organ", RArtillery, BSiege, 2, 1.4, 1.4, ""},
		{"flame_cannon", "항목", "dwarf", "cannon", RArtillery, BSiege, 3, 1.5, 1.6, "fire"},
		{"poduduk", "항목", "dwarf", "poduduk", RGunship, BAirbase, 1, 1.7, 1, ""},
		{"sutepog", "항목", "dwarf", "sutepog", RBomber, BAirbase, 3, 2, 1.4, ""},
		{"pikuned", "항목", "dwarf", "priest", RCaster, BMonastery, 1, .9, 1.1, "rune"},
		{"kdaux_warrior", "항목", "ashdwarf", "lotapid", RMelee, BSpecA, 1, .9, 1.4, ""},
		{"blunderbuss", "항목", "ashdwarf", "hailgun", RHeavyInf, BSpecA, 1, .9, 1.4, ""},
		{"infernal_guard", "항목", "ashdwarf", "lotapid", RElite, BSpecA, 2, 1, 1.85, ""},
		{"tenufag", "항목", "ashdwarf", "dwarfgun", RAntiAir, BSpecA, 3, 1, 1.85, ""},
		{"bull_centaur", "항목", "ashdwarf", "nigusup", RBeast, BStable, 2, 1.8, 2.4, "charge"},
		{"magma_cannon", "항목", "ashdwarf", "cannon", RArtillery, BSiege, 2, 1.6, 1.5, "fire"},
		{"fifafek", "항목", "ashdwarf", "vugagaz", RArtillery, BSiege, 3, 2.3, 2, "quake"},
		{"goruvo", "항목", "ashdwarf", "nigusup", RBeast, BSpecB, 3, 3, 4.7, "fire"},
		{"modade", "항목", "ashdwarf", "posagiz", RGunship, BAirbase, 2, 2.4, 1.4, "shadow"},
		{"ash_seer", "항목", "ashdwarf", "mage", RCaster, BMonastery, 2, 1, 1.35, "fire"},
		{"nidipo", "항목", "bafo_didu", "slayer", RMelee, BSpecA, 1, 1, 1.5, "frenzy"},
		{"zivazig", "항목", "bafo_didu", "slayer", RElite, BSpecA, 2, 1.05, 1.9, "rune"},
		{"auric_guard", "항목", "bafo_didu", "flamegun", RHeavyInf, BSpecA, 2, .95, 1.6, "fire"},
		{"sosuver", "항목", "bafo_didu", "lizard", RBeast, BSpecB, 3, 2.7, 3.7, "fire"},
		{"fonurez", "항목", "bafo_fapafom", "dwarfgun", RAntiAir, BSpecA, 1, .9, 1.35, ""},
		{"kigepor", "항목", "bafo_fapafom", "hailgun", RHeavyInf, BSpecA, 2, .95, 1.7, ""},
		{"larupeb", "항목", "bafo_fapafom", "balltatide", RGunship, BAirbase, 1, 1.2, 1, "repair"},
		{"kebobil", "항목", "bafo_fapafom", "airship", RGunship, BAirbase, 2, 2.1, 1.2, ""},
		{"frigate", "항목", "bafo_fapafom", "airship", RGunship, BAirbase, 3, 3, 1.7, ""},
		{"ironclad", "항목", "bafo_fapafom", "airship", RCapital, BSpecB, 3, 3.7, 1.6, "barrage"},
		{"rebiruz", "항목", "dwarf", "throne", RHero, BCastle, 2, 1.5, 1.6, "rune"},
		{"nenupe", "항목", "slayer", "slayer", RHero, BCastle, 2, 1.1, 1.4, "frenzy"},
		{"tenofop", "항목", "ashdwarf", "exosuit", RHero, BCastle, 2, 1.6, 1.35, "fire"},
		{"daditi", "항목", "bafo_fapafom", "balltatide", RHero, BCastle, 3, 1.7, 1.4, "barrage"},
	})
}
