package main

import "strings"

type vupoRow struct {
	Key, Name, Shape string
	Role             Role
	Bld              BKind
	Age              int
	H, Pow           float64
	Source           string
}

func init() {
	for _, d := range []struct {
		key, name, en, desc string
		pal                 SFPal
		build               func(*SFFaction)
		bonus               v21FactionBonus
	}{
		{"fhb_wasteland", "부대", "Unit", "", SFPal{hexc(0x536a30), hexc(0x684a32), hexc(0xd5ad42), hexc(0x727367), hexc(0x9fdf48), hexc(0x252d20)}, vupoWasteclan, vs(vb("house", "cost", -.20), vb("melee", "train", .05), vb("melee", "atk", .10), vb("foot", "train", .10))},
		{"fhb_deep", "부대", "Unit", "", SFPal{hexc(0x756747), hexc(0x493d35), hexc(0xa58e43), hexc(0x777267), hexc(0x9dff4c), hexc(0x24281d)}, vupoDeepcult, vs(vb("worker", "cost", -.10), vb("siege", "train", .05), vb("foot", "cost", -.10), vb("siege", "atk", .10))},
		{"fhb_orius", "부대", "Unit", "", SFPal{hexc(0x318d94), hexc(0x376455), hexc(0xd0ad52), hexc(0xa09e78), hexc(0x6adbf5), hexc(0x1e3f3e)}, vupoOrius, vs(vb("wood", "gather", .10), vb("caster", "hp", .05), vb("melee", "hp", .15), vb("caster", "train", .10))},
		{"fhb_giants", "부대", "Unit", "", SFPal{hexc(0x6e7e8e), hexc(0x5b4f45), hexc(0xd8dce0), hexc(0x77746e), hexc(0x6ad8ff), hexc(0x2b2f35)}, vupoFrostkin, vs(vb("food", "gather", .15), vb("army", "hp", .05), vb("melee", "hp", .10), vb("trader", "spd", .15))},
	} {
		f := &SFFaction{Key: d.key, Name: d.name, NameEn: d.en, Franchise: "fhb", Origin: "세계관", Type: "진영", Desc: d.desc, Pal: d.pal, Style: d.key, Build: d.build, ProjCol: d.pal.Glow,
			Voice: SFVoice{Lang: ternS(d.key == "fhb_wasteland", "barbarian", "en_noble"), FX: ternI(d.key == "fhb_deep", 3, 0)}, AgeNames: []string{"항목", "항목", "항목", "항목"},
			BldName: vupoBuildingNames(d.key), BldDesc: vupoBuildingDescs(), BldReq: map[BKind]BKind{BTech: BUniversity, BSpecB: BTech},
		}
		v21FactionBonuses[f.Key] = d.bonus
		for _, b := range append(append([]v21Bonus{}, d.bonus.Economy...), d.bonus.Military...) {
			f.Bonuses = append(f.Bonuses, b.Text())
		}
		sfDefine(f)

	}
}

func vupoAdd(f *SFFaction, rows []vupoRow) {
	for _, r := range rows {
		key := f.Key + "_" + r.Key
		desc := "항목"
		switch r.Role {
		case RWorker:
			desc = ""
		case RTrooper, RAntiAir, RSniper, RHeavyInf:
			desc = ""
		case RMedic:
			desc = "항목"
		case RCaster:
			desc = ""
		case RArtillery:
			desc = ""
		case RHero:
			desc = ""
		case RLeader:
			desc = ""
		case RScout:
			desc = ""
		case RGunship, RFighter, RBomber:
			desc = ""
		case RTrader:
			desc = ""
		case RFisher:
			desc = ""
		case RTransport:
			desc = ""
		case RNaval, RNavalLight, RNavalHeavy:
			desc = ""
		case RHerd:
			desc = ""
		}
		su := SFUnit{Key: key, Name: r.Name, Desc: desc, Role: r.Role, Bld: r.Bld, Age: r.Age, H: r.H, Size: 1, Pow: r.Pow, Line: key, Src: r.Source, Abilities: vupoAbilities(f.Key, r.Key)}
		if su.Src == "" {
			su.Src = "base"
		}
		if su.H == 0 {
			su.H = 1
		}
		if su.Pow == 0 {
			su.Pow = 1
		}
		if su.Src == "game" {
			su.Note = ""
		}
		if su.Src == "bafo" {
			su.Note = ""
		}
		if r.Role == RHero {
			su.Hero = true
			su.Cost = &Cost{F: 250, G: 300}
			su.Time = 65
		}
		if r.Role == RTrooper || r.Role == RAntiAir || r.Role == RSniper || r.Role == RHeavyInf {
			su.AA = 1
		}
		if r.Role == RCaster {
			su.Atk = 9
			su.Rng = 5
			su.AA = 1
		}

		melee := r.Role == RMounted || r.Role == RElite || r.Role == RLeader || r.Key == "grinder" || r.Key == "rukotil" || r.Key == "zabusun" || r.Key == "wolf"
		if melee {
			su.Rng = .65
			su.AA = 0
			if r.Role == RMounted || r.Key == "grinder" || r.Key == "rukotil" {
				su.Atk = 18
			}
		}
		magicHero := r.Role == RHero && (r.Key == "mufefa" || r.Key == "sariral" || r.Key == "tulu" || r.Key == "logisu" || r.Key == "kevuliz" || r.Key == "vifepe" || r.Key == "tapolif" || r.Key == "nebele")
		if magicHero {
			su.Rng, su.Atk, su.AA = 5, 17, 1
		}
		if r.Key == "lunano" {
			su.Rng, su.Atk, su.AA = 7, 18, 1
		}
		shape := r.Shape
		su.Tune = func(u *UnitData) {

			if u.Cat == "monk" {
				u.Cat = "infantry"
			}
			if melee {
				u.Proj, u.AA = 0, 0
				u.Rng, u.MinR = .65, 0
				if len(u.Attacks) > 0 {
					u.Attacks[0] = [2]int{clsMelee, int(u.Atk)}
				}
				if r.Role == RElite {
					u.Cat = "infantry"
					for i := len(u.Armors) - 1; i >= 0; i-- {
						if u.Armors[i][0] == clsRanged {
							u.Armors = append(u.Armors[:i], u.Armors[i+1:]...)
						}
					}
				}
			}
			if u.Atk > 0 && u.Rng > 1 {
				u.Proj = 0
				if len(u.Attacks) > 0 {
					u.Attacks[0] = [2]int{clsPierce, int(u.Atk)}
				}
				if strings.Contains(shape, "cannon") || strings.Contains(shape, "rifle") || strings.Contains(shape, "soveki") {
					u.Proj = 12
				}
				if r.Role == RCaster || magicHero || strings.Contains(shape, "warp") || strings.Contains(shape, "donini") {
					u.Proj = 11
				}
				if r.Role == RArtillery {
					u.Proj = 3
				}
				if r.Key == "flamer" || r.Key == "salamander" || r.Key == "dobama" {
					u.Proj = 10
				}
			}
			if r.Role != RHerd && (strings.HasPrefix(shape, "monster_") || strings.HasPrefix(shape, "dinosaur_") || strings.HasPrefix(shape, "giant_") || strings.HasPrefix(shape, "beast_")) {
				u.Cat = "infantry"
			}
			if r.Role == RMounted || strings.HasPrefix(shape, "mount_") || r.Key == "salumed" || r.Key == "zabusun" {
				u.Cat = "cavalry"
			}
			if r.Role == RLightVeh || (r.Role == RTrader && r.Bld != BDock) {
				u.Cat = "vehicle"
			}
			if r.Role == RTrader && r.Bld == BDock {
				u.Cat = "ship"
			}
			if u.Fly {
				u.Cat = "air"
			}
		}
		if r.Key == "flamer" || r.Key == "salamander" || r.Key == "dobama" {
			su.Proj = 10
			su.Blast = .7
		}
		if r.Key == "soveki" {
			su.Volley = 3
			su.Atk = 8
			su.Rng = 5
		}
		if r.Key == "rosadu" {
			su.Rng = 8
		}
		if r.Key == "nufavip" {
			su.AA = 1
			su.Proj = 11
			su.Blast = .4
		}
		f.U(su)
	}
}

func vupoEconomy(f *SFFaction) {
	vupoAdd(f, []vupoRow{
		{"fisher", "항목", "boat_fisher", RFisher, BDock, 0, 1.2, 1, "game"},
		{"transport", "항목", "boat_transport", RTransport, BDock, 0, 1.8, 1, "game"},
		{"warship", "항목", "boat_war", RNaval, BDock, 1, 2, 1, "game"},
		{"trader", "항목", "cart_trade", RTrader, BMarket, 0, 1.2, 1, "game"},
		{"tradeboat", "항목", "boat_trade", RTrader, BDock, 0, 1.5, 1, "game"},
		{"herd", "항목", "beast_herd", RHerd, BNursery, 0, .75, 1, "game"},
	})
	support := SFSuper{Key: f.Key + "_monument", Name: "항목", Desc: "", Bld: BWonder, Age: 3, Kind: SupBuff, Cool: 220, Cost: Cost{F: 150, G: 200}, Radius: 7, Dmg: 1.35, Dur: 22, Col: f.Pal.Glow}
	f.Supers = append(f.Supers, support)
}
