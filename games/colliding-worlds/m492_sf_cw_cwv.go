package main

const rayOrigin = ""

var (
	rayPurple  = hexc(0x6a3a8c)
	rayPurpleD = hexc(0x3e2454)
	rayMagenta = hexc(0xd23cc8)
	rayGrey    = hexc(0x8a8696)
	rayGreyD   = hexc(0x4a4652)
	rayMind    = hexc(0xff6af0)
	rayGreen   = hexc(0x7ae04a)
	rayBlack   = hexc(0x1c1820)
)

func init() {

	sfDefine(&SFFaction{Key: "cw_vampires", Name: "진영", NameEn: "Faction", Franchise: "cw", Origin: rayOrigin,
		Type: "진영", Desc: "",
		Bonuses: []string{"항목", ""},
		Pal:     SFPal{Main: rayPurple, Sec: rayGreyD, Acc: rayMagenta, Metal: rayGrey, Glow: rayMind, Dark: rayBlack},
		ProjCol: hexc(0xff70f0), Style: "cw_vampires",
		Voice:  SFVoice{Lang: "en_vampcorps", FX: 5, Pitch: 0.92},
		NoBld:  map[BKind]bool{BAirbase: true, BSiege: true},
		BldReq: map[BKind]BKind{BUniversity: BTech, BSpecB: BUniversity, BDefVeh: BStable},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설",
			BFarm: "시설", BNursery: "시설", BDock: "시설", BBarracks: "시설", BStable: "시설",
			BBlacksmith: "시설", BTech: "시설", BUniversity: "시설", BCastle: "시설",
			BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설", BWonder: "시설",
			BSpecB: "시설", BMarket: "시설", BWall: "시설", BGate: "시설",
		},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BMining:     "",
			BLumber:     "",
			BMill:       "",
			BFarm:       "",
			BNursery:    "",
			BDock:       "",
			BBarracks:   "",
			BStable:     "",
			BBlacksmith: "",
			BTech:       "",
			BUniversity: "",
			BCastle:     "",
			BTower:      "",
			BDefInf:     "",
			BDefVeh:     "",
			BDefAir:     "",
			BWonder:     "",
			BMarket:     "",
			BSpecB:      "",
		},
		BldTune: map[BKind]func(d *BuildingData){
			BDefInf: func(d *BuildingData) {
				d.Atk, d.Rng = 4, 6
				d.Attacks = [][2]int{{clsPierce, 4}, {clsInf, 4}}
			},
		},
		Supers: raySupers(),
		Techs:  rayTechs(),
		Build:  buildZraVampcorps,
	})
}

func rayTechs() []SFTech {
	return []SFTech{
		{ID: 79871, Bld: BBlacksmith, Age: 1, Name: "연구", Desc: "연구",
			Cost: Cost{G: 200, S: 100}, Time: 45, Bonus: []string{"항목"}},
		{ID: 79872, Bld: BUniversity, Age: 2, Name: "연구", Desc: "연구",
			Cost: Cost{F: 250, G: 200}, Time: 50, Bonus: []string{"항목"}},
	}
}

func rayAb(a SFAbility) *SFAbility { return &a }

func buildZraVampcorps(f *SFFaction) {
	yr, zra2, add := "base", "base", "base"
	_ = add
	mc := func(rng, cool float64) *SFAbility {
		return rayAb(SFAbility{Key: "cwv_mc", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Cool: cool, Range: rng, Count: 1, Col: rayMind})
	}
	wave := func(rad, dmg float64) *SFAbility {
		return rayAb(SFAbility{Key: "cwv_wave", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 25, Radius: rad, Dmg: dmg, Col: rayMind})
	}

	publicRegisterUnit(f, 50568, "cwv_slave", "")
	publicRegisterUnit(f, 50569, "cwv_initiate", "")
	f.U(SFUnit{Key: "cwv_engineer", Name: "항목", Role: RWorker, Bld: BBarracks, Pow: 1.3, Src: yr,
		Desc: "",
		Note: "",
		Abilities: []*SFAbility{
			rayAb(SFAbility{Key: "cwv_capture", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 45, Range: 1.6, Radius: 1, Col: rayMind}),
			rayAb(SFAbility{Key: "cwv_repair", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 20, Range: 1.6, Radius: 1, Dmg: 0.5, Col: abcHeal}),
		}})
	publicRegisterUnit(f, 50571, "cwv_medic", "")
	publicRegisterUnit(f, 50572, "cwv_vivani", "")
	f.U(SFUnit{Key: "cwv_virus", Name: "항목", Role: RSniper, Bld: BBarracks, Age: 2, Src: yr,
		Desc: "",
		Abilities: []*SFAbility{rayAb(SFAbility{Key: "cwv_toxin", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Cool: 12, Range: 9, Dmg: 90, Radius: 1.4,
			Only: OnlyBio, Col: rayGreen, Est: true})}})
	f.U(SFUnit{Key: "cwv_replica", Name: "항목", Role: RCaster, Bld: BBarracks, Age: 2, Src: yr,
		Desc:      "",
		Abilities: []*SFAbility{mc(7, 3), wave(2.6, 90)}})

	f.U(SFUnit{Key: "cwv_vuvesed", Name: "항목", Role: RHarvester, Bld: BStable, Age: 1, H: 3.1, Pow: 1.4, Src: yr,
		Cost: &Cost{W: 200, G: 200}, Desc: "",
		Abilities: []*SFAbility{rayAb(SFAbility{Key: "cwv_deploy_miner", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 2, Count: 5, Col: rayMind})}})
	publicRegisterUnit(f, 50576, "cwv_tusuta", "")
	publicRegisterUnit(f, 50577, "cwv_kusodom", "")
	f.U(SFUnit{Key: "cwv_kdaux", Name: "항목", Role: RLightVeh, Bld: BStable, Age: 2, H: 1.7, Atk: 2, Rng: 2, Src: yr,
		Desc: "",
		Abilities: []*SFAbility{rayAb(SFAbility{Key: "cwv_kdaux_gas", Name: "항목", Kind: AbControl, Tgt: AtSelf, Cool: 18, Radius: 2.6, Dur: 9, Col: hexc(0xb060ff),
			Est: true})}})
	f.U(SFUnit{Key: "cwv_vonumod", Name: "항목", Role: RArtillery, Bld: BStable, Age: 2, H: 2.6, Rng: 10, Proj: 9, ProjCol: hexc(0x70a0ff), Src: yr,
		Desc: "",
		Abilities: []*SFAbility{rayAb(SFAbility{Key: "cwv_gufobo", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 10, Range: 9, Dmg: 50, Stun: 3, Push: -6,
			Only: OnlyMech, Col: hexc(0x70a0ff)})}})
	f.U(SFUnit{Key: "cwv_bodigek", Name: "항목", Role: RCaster, Bld: BStable, Age: 3, H: 3.0, HP: 700, Spd: 0.7, Arm: [2]float64{4, 7},
		Cost: &Cost{W: 250, G: 300, S: 100}, NeedTech: true, Src: yr,
		Desc:      "",
		Abilities: []*SFAbility{rayAb(SFAbility{Key: "cwv_mm_control", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Cool: 3, Range: 7, Count: 3, Col: rayMind})}})
	f.U(SFUnit{Key: "cwv_disc", Name: "항목", Role: RGunship, Bld: BStable, Age: 3, H: 2.6, AA: 1, NeedTech: true, Proj: 9, ProjCol: hexc(0xff60f0), Src: yr,
		Desc: "",
		Abilities: []*SFAbility{
			rayAb(SFAbility{Key: "cwv_drain_power", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 30, Range: 1.5, Radius: 1.5, Dur: 15, Col: hexc(0x80c0ff)}),
			rayAb(SFAbility{Key: "cwv_drain_ore", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 30, Range: 1.5, Radius: 1.5, Dmg: 150, Col: abcGold}),
		}})
	f.U(SFUnit{Key: "cwv_loru", Name: "항목", Role: RWorker, Bld: BStable, Age: 1, H: 3.6, Pow: 3, Src: yr,
		Desc:      "",
		Abilities: []*SFAbility{rayAb(SFAbility{Key: "cwv_deploy_loru", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 2, Col: rayMind})}})

	f.U(SFUnit{Key: "cwv_foleve", Name: "항목", Role: RNaval, Bld: BDock, Age: 2, H: 3.6, Pow: 1.5, NeedTech: true, Src: yr,
		Desc: "",
		Abilities: []*SFAbility{
			rayAb(SFAbility{Key: "cwv_submerge", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Passive: true, Col: abcCloak}),
			rayAb(SFAbility{Key: "cwv_foleve_missile", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 25, Range: 13, Radius: 1.6, Dmg: 220, Bld: true,
				Col: hexc(0xffa040)}),
		}})
	publicRegisterUnit(f, 50584, "cwv_hover", "")
	publicRegisterUnit(f, 50585, "cwv_cargo", "")
	publicRegisterUnit(f, 50586, "cwv_fisher", "")

	f.U(SFUnit{Key: "cwv_prime", Name: "항목", Role: RCaster, Bld: BCastle, Age: 2, Hero: true, H: 1.35, HP: 320, Pow: 2, Src: yr,
		Desc: "",
		Note: "",
		Abilities: []*SFAbility{mc(8, 2.5),
			rayAb(SFAbility{Key: "cwv_bld_control", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 40, Range: 7, Radius: 1.2, Col: rayMind}),
			wave(3.2, 140)}})
	f.U(SFUnit{Key: "cwv_vampcorps", Name: "항목", Role: RLeader, Bld: BCastle, H: 1.05, Src: zra2,
		Desc:      "",
		Note:      "",
		Abilities: []*SFAbility{mc(8, 3), wave(3, 120)}})
	publicRegisterUnit(f, 50589, "cwv_hulk", "")
}

func raySupers() []SFSuper {
	return []SFSuper{
		{Key: "cwv_reveal", Name: "작전", Desc: "작전",
			Bld: BBlacksmith, Age: 1, Cost: Cost{G: 50}, Cool: 120, Kind: SupSky, Radius: 9, Dur: 25, Sky: "cwv_reveal", Col: rayMind},
		{Key: "cwv_patote", Name: "작전", Desc: "작전",
			Bld: BSpecB, Age: 2, Cost: Cost{G: 200}, Cool: 300, Kind: SupSky, Radius: 3.2, Delay: 3, Sky: "cwv_patote", Col: rayGreen},
		{Key: "cwv_overseer", Name: "작전", Desc: "작전",
			Bld: BWonder, Age: 3, Cost: Cost{G: 300, S: 300}, Cool: 420, Kind: SupSky, Radius: 5, Delay: 5, Sky: "cwv_overseer", Col: hexc(0xc050ff)},
	}
}
