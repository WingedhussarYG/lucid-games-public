package main

func init() {
	for _, d := range []struct {
		key, name, en, kind, desc string
		pal                       SFPal
		build                     func(*SFFaction)
	}{
		{"fva_warlords", "부대", "Unit", "항목", "", SFPal{hexc(0x554877), hexc(0x303741), hexc(0xb8a87b), hexc(0x8c919a), hexc(0x55e9ae), hexc(0x181b27)}, qfDBuildUndead},
		{"fva_nightwood", "부대", "Unit", "항목", "", SFPal{hexc(0x566849), hexc(0x68428a), hexc(0xc5b284), hexc(0xa7abc8), hexc(0xa3c7ff), hexc(0x293b2e)}, qfDBuildDuskElf},
		{"fva_infernal", "부대", "Unit", "항목", "", SFPal{hexc(0x453a43), hexc(0x652c35), hexc(0xa9a059), hexc(0x777f6b), hexc(0x9cf43d), hexc(0x171c1c)}, qfDBuildLegion},
	} {
		descriptions := map[BKind]string{BSpecA: "시설", BPowerGen: "시설", BShieldGen: "시설"}
		if d.key == "fva_warlords" || d.key == "fva_nightwood" {
			descriptions[BSiege] = ""
		}
		sfDefine(&SFFaction{Key: d.key, Name: d.name, NameEn: d.en, Franchise: "badamaz", Origin: "세계관", Type: d.kind, Desc: d.desc,
			Pal: d.pal, ProjCol: d.pal.Glow, Style: "fva_dark", Voice: SFVoice{Lang: "en_mil", FX: ternI(d.key == "fva_warlords", 7, 0)}, Build: d.build,
			BldName: qfDBuildingNames(d.key), BldDesc: descriptions,
			BldReq: map[BKind]BKind{BTech: BUniversity, BSpecB: BTech}, Bonuses: qfDBonuses(d.key),
		})

	}

	sfAddBurrower("fva_warlords_vault_stalker", SFDig{Age: 1, RegenHP: 5})
	sfAddUnits("fva_nightwood", func(f *SFFaction) {
		for _, su := range f.Units {
			if form, ok := v21MobileForms[su.Key]; ok && form.Fac == f.Key {
				su.Abilities = append(su.Abilities, qfDAb(SFAbility{Key: "eat_tree", Name: "항목", Kind: AbCustom, Tgt: AtGround, Range: 3, Cool: 15, Dmg: 160, Desc: ""}))
				su.Abilities = append(su.Abilities, qfDPassive("nature_blessing", "항목", ""))
			}
		}
	})
}
func qfDBonuses(key string) []string {
	switch key {
	case "fva_warlords":
		return []string{"항목", "항목"}
	case "fva_nightwood":
		return []string{"항목", "항목"}
	}
	return []string{"항목", "항목"}
}
func qfDBuildingNames(key string) map[BKind]string {
	switch key {
	case "fva_warlords":
		return map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설", BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWall: "시설", BGate: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	case "fva_nightwood":
		return map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설", BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWall: "시설", BGate: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	default:
		return map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMill: "시설", BLumber: "시설", BMining: "시설", BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설", BBlacksmith: "시설", BUniversity: "시설", BMarket: "시설", BMonastery: "시설", BCastle: "시설", BSpecA: "시설", BSpecB: "시설", BTech: "시설", BWonder: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWall: "시설", BGate: "시설", BPowerGen: "시설", BShieldGen: "시설"}
	}
}

type qfDUnitDef struct {
	key, name, desc, shape string
	role                   Role
	bld                    BKind
	age                    int
	h, pow                 float64
	aa                     int
	hero, hidden           bool
}

func qfDUnits(f *SFFaction, defs []qfDUnitDef) {
	for _, d := range defs {
		key := f.Key + "_" + d.key
		if d.hidden {
			ith17MorphOnly[key] = true
			d.bld = NumBKinds
		}
		h := d.h
		if h == 0 {
			h = 1
		}
		pow := d.pow
		if pow == 0 {
			pow = 1
		}
		su := SFUnit{Key: key, Name: d.name, Desc: d.desc, Role: d.role, Bld: d.bld, Age: d.age, H: h, Pow: pow, AA: d.aa, Hero: d.hero, Size: 1, Src: "base", Abilities: qfDAbilities(f.Key, d.key)}
		if d.role == RCaster {
			su.Atk = 10
			su.Rng = 5
			su.AA = 1
		}
		if d.key == "sovenu_claw" || d.key == "basalt_idol" {
			su.Atk = 8
			su.Rng = 4
			su.AA = 1
		}
		if d.hero {
			su.Line = f.Key + "_" + d.key
		}
		if d.hidden {
			su.Src = "campaign"
			su.Note = ""
		}
		shape := d.shape
		su.Tune = func(u *UnitData) {
			switch shape {
			case "wagon", "ferape", "tunupop", "engine":
				u.Cat = "siege"
			case "statue", "destroyer":
				u.Cat = "vehicle"
			case "boat", "fisher", "transport", "tradeboat":
				u.Cat = "ship"
			default:
				if u.Cat == "vehicle" || u.Cat == "siege" || u.Cat == "monk" {
					u.Cat = "infantry"
				}
			}
			if shape == "stone" {
				u.Atk = 0
				u.Attacks = nil
				u.Spd = 0
			}
			if shape == "shade" {
				u.Fly = false
				u.Alt = 0
				u.Cat = "infantry"
			}
			switch shape {
			case "frostwight", "keeper", "pitomun", "tivotum", "niririm", "sibigak", "zeviro":
				if u.Rng < 4 {
					u.Rng = 5.5
					u.Proj = 6
					u.Attacks = [][2]int{{clsPierce, int(u.Atk)}}
				}
			}
			if shape == "spider" {
				u.AA = 1
			}
		}
		if d.key == "destroyer" {
			su.Fly = true
			su.Alt = 1.6
		}
		if d.key == "archer" {
			f.ScoutKey = key
		}
		if d.key == "ravener" || d.key == "sekanog" {
			f.ScoutKey = key
		}
		f.U(su)
	}
	qfDEconomy(f)
	qfAddTavern(f)
}
func qfDEconomy(f *SFFaction) {
	for _, d := range []qfDUnitDef{
		{key: "fisher", name: "항목", desc: "", shape: "fisher", role: RFisher, bld: BDock, h: 1.2},
		{key: "transport", name: "항목", desc: "", shape: "transport", role: RTransport, bld: BDock, h: 2},
		{key: "trader", name: "항목", desc: "항목", shape: "cart", role: RTrader, bld: BMarket, h: 1.4},
		{key: "warship", name: "항목", desc: "", shape: "boat", role: RNaval, bld: BDock, age: 1, h: 2.2, aa: 1},
		{key: "herd", name: "항목", desc: "", shape: "deer", role: RHerd, bld: BNursery, h: .7},
	} {
		f.U(SFUnit{Key: f.Key + "_" + d.key, Name: d.name, Desc: d.desc, Role: d.role, Bld: d.bld, Age: d.age, H: d.h, Size: 1, AA: d.aa, Src: "mod", Note: ""})
	}
}
func qfDBuildUndead(f *SFFaction) {
	qfDUnits(f, []qfDUnitDef{
		{key: "acolyte", name: "항목", desc: "", shape: "acolyte", role: RWorker, bld: BTownCenter, h: 1},
		{key: "ravener", name: "항목", desc: "", shape: "ravener", role: RMelee, bld: BBarracks, pow: .9},
		{key: "vault_stalker", name: "항목", desc: "", shape: "spider", role: RAntiAir, bld: BBarracks, age: 1, h: 1.5, aa: 1},
		{key: "stonewing", name: "항목", desc: "", shape: "stonewing", role: RFighter, bld: BBarracks, age: 1, h: 1.4, aa: 1},
		{key: "stonewing_stone", name: "항목", desc: "", shape: "stone", role: RScout, h: 1.4, hidden: true},
		{key: "stitchbrute", name: "항목", desc: "", shape: "stitchbrute", role: RBeast, bld: BStable, age: 2, h: 1.9, pow: 1.5},
		{key: "corpse_cart", name: "항목", desc: "", shape: "wagon", role: RArtillery, bld: BStable, age: 1, h: 1.6, pow: 1.1},
		{key: "necromancer", name: "항목", desc: "", shape: "necromancer", role: RCaster, bld: BUniversity, age: 1, aa: 1},
		{key: "dufope", name: "항목", desc: "", shape: "dufope", role: RCaster, bld: BUniversity, age: 1, h: 1.1, aa: 1},
		{key: "frost_loni", name: "항목", desc: "", shape: "loni", role: RGunship, bld: BAirbase, age: 3, h: 2.8, pow: 1.7, aa: 1},
		{key: "shade", name: "항목", desc: "", shape: "shade", role: RDetector, age: 1, h: .9, hidden: true},
		{key: "basalt_idol", name: "항목", desc: "", shape: "statue", role: RMedic, bld: BStable, age: 1, h: 1.6},
		{key: "destroyer", name: "항목", desc: "", shape: "destroyer", role: RGunship, age: 3, h: 2, pow: 1.3, aa: 1, hidden: true},
		{key: "doom_rider", name: "항목", desc: "", shape: "ralufom", role: RHero, bld: BCastle, age: 1, h: 1.5, pow: 1.25, hero: true},
		{key: "frostwight", name: "항목", desc: "", shape: "frostwight", role: RHero, bld: BCastle, age: 1, h: 1.2, pow: 1.1, aa: 1, hero: true},
		{key: "danoruk", name: "항목", desc: "", shape: "danoruk", role: RHero, bld: BCastle, age: 1, h: 1.4, pow: 1.2, hero: true},
		{key: "vault_lord", name: "항목", desc: "", shape: "beetle", role: RHero, bld: BCastle, age: 1, h: 1.8, pow: 1.4, hero: true},
		{key: "nivipuk", name: "항목", desc: "", shape: "frostwight", role: RLeader, bld: BCastle, h: 1.4},
		{key: "skeleton", name: "항목", desc: "", shape: "skeleton", role: RMelee, h: .9, pow: .65, hidden: true},
		{key: "skeletal_mage", name: "항목", desc: "", shape: "zekadem", role: RTrooper, h: .9, pow: .65, aa: 1, hidden: true},
		{key: "infernal", name: "항목", desc: "", shape: "infernal", role: RBeast, h: 2.4, pow: 2, hidden: true},
		{key: "carrion_beetle", name: "항목", desc: "", shape: "beetle", role: RMelee, h: .65, pow: .6, hidden: true},
	})
}
func qfDBuildDuskElf(f *SFFaction) {
	qfDUnits(f, []qfDUnitDef{
		{key: "meko", name: "항목", desc: "", shape: "meko", role: RWorker, bld: BTownCenter, h: .65},
		{key: "archer", name: "항목", desc: "", shape: "archer", role: RTrooper, bld: BBarracks, aa: 1},
		{key: "vuzipot", name: "항목", desc: "", shape: "vuzipot", role: RMounted, bld: BBarracks, age: 1, h: 1.3},
		{key: "ferape_thrower", name: "항목", desc: "", shape: "ferape", role: RArtillery, bld: BBarracks, age: 1, h: 1.6},
		{key: "ratusi", name: "항목", desc: "", shape: "ratusi", role: RAntiAir, bld: BStable, age: 1, h: 1.3, aa: 1},
		{key: "sovenu_claw", name: "항목", desc: "", shape: "fitalor", role: RMedic, bld: BStable, age: 1, h: 1.2},
		{key: "sovenu_bear", name: "항목", desc: "", shape: "bear", role: RBeast, h: 1.8, pow: 1.4, hidden: true},
		{key: "stone_labudur", name: "항목", desc: "", shape: "giant", role: RBeast, bld: BStable, age: 2, h: 2.7, pow: 1.8},
		{key: "zasalez", name: "항목", desc: "", shape: "zasalez", role: RFighter, bld: BAirbase, age: 1, h: 1.7, aa: 2},
		{key: "zasalez_rider", name: "항목", desc: "", shape: "verofed", role: RFighter, h: 1.8, aa: 1, hidden: true},
		{key: "sovenu_talon", name: "항목", desc: "", shape: "ruzefaz", role: RCaster, bld: BAirbase, age: 1, h: 1.1, aa: 1},
		{key: "sovenu_crow", name: "항목", desc: "", shape: "crow", role: RFighter, h: 1.2, aa: 2, hidden: true},
		{key: "sprite_drake", name: "항목", desc: "", shape: "faponi", role: RFighter, bld: BAirbase, age: 2, h: 1.3, aa: 1},
		{key: "kudepik", name: "항목", desc: "", shape: "kudepik", role: RGunship, bld: BSpecB, age: 3, h: 2.8, pow: 1.7},
		{key: "fiend_bapabi", name: "항목", desc: "", shape: "kozatib", role: RHero, bld: BCastle, age: 1, h: 1.15, pow: 1.3, hero: true},
		{key: "fiend_form", name: "항목", desc: "", shape: "tivotum", role: RHero, h: 2, pow: 1.8, aa: 1, hero: true, hidden: true},
		{key: "keeper", name: "항목", desc: "", shape: "keeper", role: RHero, bld: BCastle, age: 1, h: 1.5, aa: 1, hero: true},
		{key: "pitomun", name: "항목", desc: "", shape: "pitomun", role: RHero, bld: BCastle, age: 1, h: 1.5, aa: 1, hero: true},
		{key: "warden", name: "항목", desc: "", shape: "warden", role: RHero, bld: BCastle, age: 1, h: 1.15, pow: 1.3, hero: true},
		{key: "vudobo", name: "항목", desc: "", shape: "pitomun", role: RLeader, bld: BCastle, h: 1.6},
		{key: "segiku", name: "항목", desc: "", shape: "segiku", role: RMelee, h: 1.4, pow: .8, hidden: true},
		{key: "owl", name: "항목", desc: "", shape: "owl", role: RDetector, h: .65, hidden: true},
		{key: "effigy", name: "항목", desc: "", shape: "effigy", role: RElite, h: 1.5, pow: 1.6, aa: 1, hidden: true},
		{key: "vengeance", name: "항목", desc: "", shape: "vengeance", role: RTrooper, h: .9, pow: .9, aa: 1, hidden: true},
	})
	f.byKey["fva_nightwood_fiend_form"].Line = f.byKey["fva_nightwood_fiend_bapabi"].Line
}
func qfDBuildLegion(f *SFFaction) {
	qfDUnits(f, []qfDUnitDef{
		{key: "rigape", name: "항목", desc: "", shape: "rigape", role: RWorker, bld: BTownCenter, h: .85},
		{key: "imp", name: "항목", desc: "", shape: "imp", role: RTrooper, bld: BBarracks, h: .65, aa: 1},
		{key: "nonorak", name: "항목", desc: "", shape: "nonorak", role: RMelee, bld: BBarracks, h: 1.35, pow: 1.3},
		{key: "sekanog", name: "항목", desc: "", shape: "sekanog", role: RScout, bld: BStable, h: 1.2},
		{key: "somebup", name: "항목", desc: "", shape: "somebup", role: RBeast, bld: BStable, age: 1, h: 1.6, pow: 1.2},
		{key: "succubus", name: "항목", desc: "", shape: "succubus", role: RCaster, bld: BUniversity, age: 1, h: 1.1},
		{key: "satyr", name: "항목", desc: "", shape: "satyr", role: RElite, bld: BArchery, age: 1, h: 1.1},
		{key: "warlock", name: "항목", desc: "", shape: "zeviro", role: RCaster, bld: BUniversity, age: 1, h: 1.4, aa: 1},
		{key: "ridifob", name: "항목", desc: "", shape: "ridifob", role: RBeast, bld: BBarracks, age: 2, h: 1.8, pow: 1.4},
		{key: "nibisi", name: "항목", desc: "", shape: "nibisi", role: RBeast, bld: BSiege, age: 2, h: 2, pow: 1.5},
		{key: "bidinet", name: "항목", desc: "", shape: "bidinet", role: RBeast, bld: BCastle, age: 2, h: 1.8, pow: 1.6, aa: 1},
		{key: "infernal", name: "항목", desc: "", shape: "infernal", role: RBeast, bld: BSpecB, age: 3, h: 2.4, pow: 2},
		{key: "tunupop", name: "항목", desc: "", shape: "tunupop", role: RAssault, bld: BSiege, age: 3, h: 3, pow: 1.6},
		{key: "siege_ram", name: "항목", desc: "", shape: "engine", role: RArtillery, bld: BSiege, age: 2, h: 2, pow: 1.4},
		{key: "watcher", name: "항목", desc: "", shape: "watcher", role: RDetector, bld: BAirbase, age: 1, h: 1.2},
		{key: "fufage", name: "항목", desc: "", shape: "fufage", role: RFighter, bld: BAirbase, age: 1, h: 1.5, aa: 1},
		{key: "danoruk", name: "항목", desc: "", shape: "danoruk", role: RElite, bld: BUniversity, age: 2, h: 1.5},
		{key: "dezamig", name: "항목", desc: "", shape: "lumiruk", role: RMedic, bld: BMonastery, age: 1, h: 1.3},
		{key: "niririm", name: "항목", desc: "", shape: "niririm", role: RHero, bld: BCastle, age: 3, h: 2.4, pow: 2.2, aa: 1, hero: true},
		{key: "sibigak", name: "항목", desc: "", shape: "sibigak", role: RHero, bld: BCastle, age: 3, h: 2.4, pow: 2.1, aa: 1, hero: true},
		{key: "gofupun", name: "항목", desc: "", shape: "gofupun", role: RHero, bld: BCastle, age: 3, h: 2.7, pow: 2.2, hero: true},
		{key: "bonupef", name: "항목", desc: "", shape: "danoruk", role: RHero, bld: BCastle, age: 2, h: 1.8, pow: 1.7, hero: true},
		{key: "commander", name: "항목", desc: "", shape: "zeviro", role: RLeader, bld: BCastle, h: 1.8},
	})
}
