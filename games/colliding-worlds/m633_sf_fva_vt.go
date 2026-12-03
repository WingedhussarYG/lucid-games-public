package main

import "strings"

type qfAHLook struct{ Race, Kind string }

var qfAHLooks = map[string]qfAHLook{}

type qfAHRow struct {
	Key, Name, Race, Kind string
	Role                  Role
	Bld                   BKind
	Age                   int
	H, HP, Atk, Rng, Spd  float64
	AA                    int
}

func init() {
	for _, d := range []struct {
		key, name, en string
		pal           SFPal
		build         func(*SFFaction)
	}{
		{"fva_valentine", "부대", "Unit", SFPal{hexc(0x516eae), hexc(0xd6d0bf), hexc(0xd9ae51), hexc(0x9aa3b1), hexc(0x80cfff), hexc(0x343b50)}, qfAHAlliance},
		{"fva_tribes", "부대", "Unit", SFPal{hexc(0x934234), hexc(0x725847), hexc(0xdeb56c), hexc(0x65676b), hexc(0x76d8d6), hexc(0x342b27)}, qfAHHorde},
	} {
		f := &SFFaction{Key: d.key, Name: d.name, NameEn: d.en, Franchise: "badamaz", Origin: "세계관", Pal: d.pal, Style: d.key, Build: d.build,
			Type: "진영", Desc: "",
			Voice: SFVoice{Lang: ternS(d.key == "fva_valentine", "en_noble", "barbarian"), FX: 0}, ProjCol: d.pal.Glow, AgeNames: []string{"항목", "항목", "항목", "항목"},
			BldName: qfAHBuildingNames(d.key),
			BldDesc: map[BKind]string{BNursery: qfAHNurseryDesc(d.key)}, Supers: qfAHSupers(d.key),
			BldReq: map[BKind]BKind{BAirbase: BStable, BSpecA: BMarket, BSpecB: BTech, BTech: BUniversity},
		}
		sfDefine(f)

	}
}
func qfAHAdd(f *SFFaction, rows []qfAHRow) {
	for _, r := range rows {
		key := f.Key + "_" + r.Key
		qfAHLooks[key] = qfAHLook{r.Race, r.Kind}
		su := SFUnit{Key: key, Name: r.Name, Desc: "", Role: r.Role, Bld: r.Bld, Age: r.Age, H: r.H, Size: 1, HP: r.HP, Atk: r.Atk, Rng: r.Rng, Spd: r.Spd, AA: r.AA, Src: "base"}
		if su.H == 0 {
			su.H = 1
		}
		if r.Role == RHero {
			su.Hero = true
			su.Line = key
			su.Cost = &Cost{F: 160, G: 160}
			su.Time = 60
		}
		if r.Bld == NumBKinds {
			sc17MorphOnly[key] = true
			su.Cost = &Cost{}
			su.Time = 1
		}
		kind := r.Kind
		su.Tune = func(u *UnitData) {
			if u.Cat == "monk" {
				u.Cat = "infantry"
			}
			if r.Rng > 1 && u.Atk > 0 {
				u.Proj = 6
				if len(u.Attacks) > 0 {
					u.Attacks[0] = [2]int{clsPierce, int(u.Atk)}
				}
			}
			switch kind {
			case "helicopter", "tank", "mortar", "catapult", "robot", "gitugev", "sokevas", "factory":
				u.Cat = "vehicle"
				if kind == "mortar" || kind == "catapult" {
					u.Cat = "siege"
				}
			default:
				if u.Cat == "vehicle" || u.Cat == "siege" {
					u.Cat = "infantry"
				}
			}
			if strings.Contains(kind, "ward") || kind == "egg" || kind == "factory" {
				u.Spd = 0
				u.Fly = false
				u.Alt = 0
				if kind != "factory" {
					u.Cat = "other"
				}
			}
			if kind == "egg" || kind == "factory" || kind == "sentryward" || kind == "stillward" || kind == "tornado" {
				u.Atk = 0
				u.Rng = 0
				u.Attacks = nil
			}
			if kind == "tornado" {
				u.Fly = true
				u.Cat = "other"
			}
		}
		if r.Bld == BSpecB {
			su.Src = "mod"
			su.Note = ""
		}
		f.U(su)
	}
}
func qfAHAlliance(f *SFFaction) {
	qfAHAdd(f, []qfAHRow{
		{"peasant", "항목", "human", "worker", RWorker, BTownCenter, 0, 1, 0, 0, 0, 0, 0},
		{"militia", "항목", "human", "sword", RMelee, NumBKinds, 0, 1, 90, 9, .6, 1, 0},
		{"zuvefi", "항목", "human", "shield", RMelee, BBarracks, 0, 1, 130, 12, .6, 1, 0},
		{"rifleman", "항목", "dwarf", "rifle", RAntiAir, BBarracks, 0, .85, 110, 16, 5, 1, 1},
		{"knight", "항목", "human", "horse", RMounted, BStable, 2, 1.8, 260, 26, .7, 1.5, 0},
		{"priest", "항목", "nanoro", "staff", RMedic, BMonastery, 1, 1, 90, 0, 0, 1, 0},
		{"sorceress", "항목", "nanoro", "mage", RCaster, BMonastery, 1, 1, 85, 10, 5, 1, 1},
		{"dofazuz", "항목", "zudofev", "ferape", RElite, BMonastery, 2, 1.1, 200, 20, 3, 1.1, 0},
		{"flying_machine", "항목", "gnome", "helicopter", RFighter, BSiege, 1, 1.7, 170, 20, 4, 1.8, 1},
		{"mortar", "항목", "dwarf", "mortar", RArtillery, BSiege, 1, 1.5, 140, 38, 9, .8, 0},
		{"siege_ram", "항목", "gnome", "tank", RTank, BSiege, 2, 2.2, 540, 42, 5, .65, 1},
		{"gryphon", "항목", "dwarf", "gryphon", RGunship, BAirbase, 2, 2, 240, 32, 5, 1.4, 1},
		{"molozus", "항목", "zudofev", "molozus", RGunship, BAirbase, 1, 1.8, 180, 20, 5, 1.6, 1},
		{"paladin", "항목", "human", "hammer", RHero, BCastle, 1, 1.25, 560, 30, .7, 1.1, 0},
		{"lizolim", "항목", "human", "vafanaz", RHero, BCastle, 1, 1.8, 420, 25, 6, 1.4, 1},
		{"mountain_king", "항목", "dwarf", "hammer", RHero, BCastle, 1, 1.15, 620, 34, .7, 1.05, 0},
		{"blood_mage", "항목", "zudofev", "mage", RHero, BCastle, 1, 1.25, 480, 29, 6, 1.1, 1},
		{"water_elemental", "항목", "elemental", "water", RTrooper, NumBKinds, 1, 1.55, 230, 24, 5, 1, 1},
		{"phoenix", "항목", "elemental", "phoenix", RGunship, NumBKinds, 3, 2, 420, 42, 5, 1.4, 1},
		{"phoenix_egg", "항목", "elemental", "egg", RScout, NumBKinds, 3, .7, 160, 0, 0, 0, 0},
		{"gnome_engineer", "항목", "gnome", "rifle", RAntiArmor, BSpecB, 1, .68, 100, 20, 5, 1, 1},
		{"lumema_bekisaz", "항목", "lumema", "hammer", RElite, BSpecB, 1, 1.25, 240, 24, .7, 1, 0},
		{"dabigi_bapabi", "항목", "dabigi", "claws", RElite, BSpecB, 1, 1.2, 180, 22, .6, 1.5, 0},
		{"lolefis_monk", "항목", "lolefis", "fist", RMedic, BSpecB, 1, 1.1, 180, 12, .7, 1.1, 0},
		{"temezoz_evoker", "항목", "temezoz", "mage", RCaster, BSpecB, 2, 1.3, 220, 23, 6, 1.2, 1},
		{"bakolo_ranger", "항목", "bakolo", "bow", RSniper, BSpecB, 2, 1.05, 140, 27, 7, 1.1, 1},
		{"ligokab", "항목", "ligokab", "hammer", RElite, BSpecB, 2, 1.3, 280, 28, .7, 1, 0},
		{"momeveg", "항목", "momeveg", "mage", RTrooper, BSpecB, 2, .9, 180, 25, 5, 1, 0},
		{"dukosep", "항목", "dukosep", "staff", RCaster, BSpecB, 2, 1.25, 200, 20, 6, 1, 1},
		{"cogsmith", "항목", "cogsmith", "tool", RMedic, BSpecB, 1, .7, 130, 0, 0, 1.1, 0},
		{"earthen", "항목", "earthen", "shield", RHeavyInf, BSpecB, 2, 1, 300, 24, 3, 1, 0},
		{"kibomo", "항목", "kibomo", "staff", RCaster, BSpecB, 2, 1.2, 180, 18, 5, 1.2, 1},
	})
	f.ScoutKey = f.Key + "_zuvefi"
	qfAHEconomy(f, "human", "항목")
	qfAddTavern(f)
	qfAHConfigure(f)
}
func qfAHHorde(f *SFFaction) {
	qfAHAdd(f, []qfAHRow{
		{"bapo", "항목", "orc", "worker", RWorker, BTownCenter, 0, 1.1, 0, 0, 0, 0, 0},
		{"grunt", "항목", "orc", "axe", RMelee, BBarracks, 0, 1.15, 190, 18, .7, 1, 0},
		{"taririf", "항목", "troll", "spear", RAntiAir, BBarracks, 0, 1.1, 110, 18, 5, 1.1, 1},
		{"berserker", "항목", "troll", "spear", RAntiAir, BBarracks, 2, 1.15, 165, 25, 5, 1.2, 1},
		{"demolisher", "항목", "orc", "catapult", RArtillery, BSiege, 1, 2.2, 260, 45, 9, .7, 0},
		{"shaman", "항목", "orc", "staff", RCaster, BMonastery, 1, 1.1, 120, 14, 5, 1, 1},
		{"witch_doctor", "항목", "troll", "staff", RMedic, BMonastery, 1, 1.1, 110, 0, 0, 1, 0},
		{"spirit_walker", "항목", "miberi", "staff", RCaster, BMonastery, 2, 1.5, 220, 18, 5, 1, 1},
		{"raider", "항목", "orc", "wolf", RMounted, BStable, 1, 1.8, 210, 24, .7, 1.55, 0},
		{"fova", "항목", "orc", "fova", RAssault, BStable, 1, 2.5, 420, 18, 4, .85, 0},
		{"wind_rider", "항목", "orc", "wyvern", RGunship, BAirbase, 1, 2, 210, 29, 5, 1.6, 1},
		{"luguvit", "항목", "troll", "bat", RBomber, BAirbase, 1, 1.75, 150, 26, 4, 1.6, 0},
		{"miberi", "항목", "miberi", "totem", RAssault, BSpecB, 2, 1.7, 420, 40, .8, .9, 0},
		{"sesibar", "항목", "orc", "sword", RHero, BCastle, 1, 1.25, 520, 38, .7, 1.3, 0},
		{"dosire", "항목", "orc", "nagobiz", RHero, BCastle, 1, 1.9, 450, 27, 6, 1.4, 1},
		{"zufafos", "항목", "miberi", "totem", RHero, BCastle, 1, 1.9, 760, 42, .8, 1, 0},
		{"shadow_hunter", "항목", "troll", "ferape", RHero, BCastle, 1, 1.3, 490, 28, 5, 1.2, 1},
		{"spirit_wolf", "항목", "elemental", "wolf", RBeast, NumBKinds, 1, 1.2, 140, 18, .6, 1.6, 0},
		{"dire_wolf", "항목", "elemental", "wolf", RBeast, NumBKinds, 2, 1.4, 200, 25, .6, 1.6, 0},
		{"shadow_wolf", "항목", "elemental", "wolf", RBeast, NumBKinds, 3, 1.55, 260, 30, .6, 1.7, 0},
		{"serpent_ward", "항목", "elemental", "adderward", RTrooper, NumBKinds, 1, .9, 140, 24, 5, 0, 1},
		{"healing_ward", "항목", "elemental", "healward", RMedic, NumBKinds, 1, .7, 60, 0, 0, 0, 0},
		{"stasis_ward", "항목", "elemental", "stillward", RScout, NumBKinds, 1, .7, 60, 0, 0, 0, 0},
		{"sentry_ward", "항목", "elemental", "sentryward", RDetector, NumBKinds, 1, .7, 60, 0, 0, 0, 0},
		{"forsaken", "항목", "undead", "flask", RAntiArmor, BSpecB, 1, 1, 140, 24, 5, 1, 0},
		{"zudofev", "항목", "zudofev", "shield", RElite, BSpecB, 2, 1.1, 230, 25, .7, 1.1, 0},
		{"goblin", "항목", "goblin", "rocket", RAntiAir, BSpecB, 1, .7, 110, 30, 6, 1.1, 1},
		{"lolefis", "항목", "lolefis", "fist", RMedic, BSpecB, 1, 1.1, 180, 12, .7, 1.1, 0},
		{"temezoz", "항목", "temezoz", "mage", RCaster, BSpecB, 2, 1.3, 220, 23, 6, 1.2, 1},
		{"pokoneg", "항목", "pokoneg", "mage", RCaster, BSpecB, 2, 1.1, 160, 26, 6, 1.1, 1},
		{"nitugez", "항목", "nitugez", "spear", RHeavyInf, BSpecB, 1, 1.65, 330, 30, 3, 1, 1},
		{"putena", "항목", "putena", "wolf", RMounted, BSpecB, 2, 1.9, 280, 31, .7, 1.5, 0},
		{"pumimel", "항목", "pumimel", "raptor", RMounted, BSpecB, 2, 2, 300, 30, .8, 1.45, 0},
		{"lesusi", "항목", "lesusi", "rifle", RScout, BSpecB, 1, .78, 110, 20, 5, 1.5, 1},
		{"earthen", "항목", "earthen", "shield", RHeavyInf, BSpecB, 2, 1, 300, 24, 3, 1, 0},
		{"kibomo", "항목", "kibomo", "staff", RCaster, BSpecB, 2, 1.2, 180, 18, 5, 1.2, 1},
	})
	f.byKey[f.Key+"_taririf"].Line = f.Key + "_troll_spear"
	f.byKey[f.Key+"_berserker"].Line = f.Key + "_troll_spear"
	f.ScoutKey = f.Key + "_raider"
	qfAHEconomy(f, "orc", "항목")
	qfAddTavern(f)
	qfAHConfigure(f)
}
func qfAHEconomy(f *SFFaction, race, name string) {
	qfAHAdd(f, []qfAHRow{
		{"commander", name, race, "banner", RLeader, BCastle, 0, 1.3, 0, 0, 0, 0, 0},
		{"sheep", "항목", "animal", "sheep", RHerd, BNursery, 0, .6, 0, 0, 0, 0, 0},
		{"fishing", "항목", race, "fishing", RFisher, BDock, 0, 1.2, 0, 0, 0, 0, 0},
		{"transport", "항목", race, "transport", RTransport, BDock, 1, 2.2, 0, 0, 0, 0, 0},
		{"frigate", "항목", race, "frigate", RNaval, BDock, 1, 2.5, 0, 0, 0, 0, 1},
		{"caravan", "항목", race, "wagon", RTrader, BMarket, 1, 1.8, 0, 0, 0, 0, 0},
	})
}
