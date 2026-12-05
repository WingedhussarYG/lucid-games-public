package main

func init() {
	sfDefine(&SFFaction{Key: "leonard", Name: "진영", NameEn: "Faction", Franchise: "ith", Origin: "세계관",
		Type:    "진영",
		Desc:    "",
		Bonuses: []string{"", "", ""},
		Pal:     SFPal{Main: hexc(0x7d848c), Sec: hexc(0x3c424a), Acc: hexc(0xe2a42a), Metal: hexc(0xa8adb4), Glow: hexc(0xffa040), Dark: hexc(0x23262b)},
		ProjCol: hexc(0xffb030), Style: "ith_leonard",
		Voice: SFVoice{Lang: "en_leonard", FX: 1},
		BldName: map[BKind]string{
			BTownCenter: "시설", BHouse: "시설", BMining: "시설", BLumber: "시설", BMill: "시설", BFarm: "시설",
			BBarracks: "시설", BArchery: "시설", BStable: "시설", BSiege: "시설", BAirbase: "시설",
			BDock: "시설", BBlacksmith: "시설", BUniversity: "시설", BCastle: "시설", BMonastery: "시설",
			BMarket: "시설", BTower: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
			BSpecA: "시설", BSpecB: "시설", BTech: "시설", BNursery: "시설", BWonder: "시설",
			BWall: "시설", BGate: "시설",
		},
		BldReq: map[BKind]BKind{BTech: BAirbase},
		BldDesc: map[BKind]string{
			BTownCenter: "",
			BHouse:      "",
			BMining:     "",
			BLumber:     "",
			BMill:       "",
			BBarracks:   "",
			BArchery:    "",
			BStable:     "",
			BSiege:      "",
			BAirbase:    "",
			BDock:       "",
			BBlacksmith: "",
			BUniversity: "",
			BCastle:     "",
			BMonastery:  "",
			BMarket:     "",
			BTower:      "",
			BDefInf:     "",
			BDefVeh:     "",
			BDefAir:     "",
			BSpecA:      "",
			BTech:       "",
			BSpecB:      "",
		},
		Build: buildLeonard,
	})
}

func buildLeonard(f *SFFaction) {
	steel := hexc(0x7d848c)

	publicRegisterUnit(f, 50687, "subu_kalu", "")
	publicRegisterUnit(f, 50688, "subu_goli", "")
	publicRegisterUnit(f, 50689, "subu_laborer", "")

	publicRegisterUnit(f, 50690, "subu_lineman", "")
	publicRegisterUnit(f, 50691, "subu_modozof", "")
	publicRegisterUnit(f, 50692, "subu_dumono", "")
	publicRegisterUnit(f, 50693, "subu_medic", "")

	publicRegisterUnit(f, 50694, "subu_gasema", "")
	publicRegisterUnit(f, 50695, "subu_ghost", "")
	publicRegisterUnit(f, 50696, "subu_buzova", "")
	publicRegisterUnit(f, 50697, "subu_beme", "")
	publicRegisterUnit(f, 50698, "subu_zigopa", "")

	publicRegisterUnit(f, 50699, "subu_fomapo", "")
	publicRegisterUnit(f, 50700, "subu_malado", "")
	publicRegisterUnit(f, 50701, "subu_roposem", "")
	publicRegisterUnit(f, 50702, "subu_nigoro", "")

	publicRegisterUnit(f, 50703, "subu_tank", "")
	publicRegisterUnit(f, 50704, "subu_tank_siege", "")
	publicRegisterUnit(f, 50705, "subu_vobi", "")

	publicRegisterUnit(f, 50706, "subu_nukani", "")
	publicRegisterUnit(f, 50707, "subu_nukani_g", "")
	publicRegisterUnit(f, 50708, "subu_divile", "")
	publicRegisterUnit(f, 50709, "subu_semomot", "")
	publicRegisterUnit(f, 50710, "subu_kapide", "")
	publicRegisterUnit(f, 50711, "subu_dufope", "")
	publicRegisterUnit(f, 50712, "subu_bc", "")
	publicRegisterUnit(f, 50713, "subu_autoturret", "")

	publicRegisterUnit(f, 50714, "subu_kefafo", "")
	publicRegisterUnit(f, 50715, "subu_vatuta", "")
	publicRegisterUnit(f, 50716, "subu_tipilo", "")
	publicRegisterUnit(f, 50717, "subu_zudalaz", "")
	publicRegisterUnit(f, 50718, "subu_polasa", "")
	publicRegisterUnit(f, 50719, "subu_kilubun", "")
	publicRegisterUnit(f, 50720, "subu_punigal", "")
	publicRegisterUnit(f, 50721, "subu_ares", "")
	publicRegisterUnit(f, 50722, "subu_votisel", "")
	publicRegisterUnit(f, 50723, "subu_nikimi", "")
	publicRegisterUnit(f, 50724, "subu_sovepub", "")
	publicRegisterUnit(f, 50725, "subu_aegis", "")
	publicRegisterUnit(f, 50726, "subu_girulek", "")
	publicRegisterUnit(f, 50727, "subu_pederim", "")

	publicRegisterUnit(f, 50728, "subu_beve", "")
	publicRegisterUnit(f, 50729, "subu_kadizak", "")
	publicRegisterUnit(f, 50730, "subu_disebus", "")
	publicRegisterUnit(f, 50731, "subu_pikopam", "")
	publicRegisterUnit(f, 50732, "subu_geripop", "")
	publicRegisterUnit(f, 50733, "subu_radevon", "")
	publicRegisterUnit(f, 50734, "subu_guregos", "")
	publicRegisterUnit(f, 50735, "subu_verapov", "")
	publicRegisterUnit(f, 50736, "subu_griffin", "")

	publicRegisterUnit(f, 50737, "subu_vasalu", "")
	outlaw := func(key, name string, role Role, h float64, o terInfOpt, note, desc string, aa int) {
		f.U(SFUnit{Key: key, Name: name, Role: role, Bld: BArchery, Age: 2, H: h, Hero: true, AA: aa, Pow: 2.0, Src: "coop", Note: "항목" + note, Desc: desc})
	}
	outlaw("subu_sirius", "항목", RElite, 1.3, terInfOpt{Armor: hexc(0x2a2c30), Under: hexc(0x18181a), Trim: hexc(0x2a2c30), Helm: hexc(0x2a2c30), Visor: hexc(0x60d0ff), S: 1.25, W: 1.3, Pad: 1.0, Head: thLineman, Gun: tgRifle, GunCol: hexc(0x5a3020), Pack: tpBox}, "항목", "항목", 1)
	outlaw("subu_sam", "항목", RElite, 1.3, terInfOpt{Armor: hexc(0x6a5038), Under: hexc(0x2e2420), Trim: hexc(0x6a5038), Skin: hexc(0xd8a888), Hair: hexc(0x3a2a20), Cape: hexc(0x4a3828), S: 1.22, W: 1.15, Pad: 0.7, Head: thHat, Gun: tgPistols, Big: true, Pack: tpNone}, "항목", "항목", 1)
	outlaw("subu_blaze", "항목", RHeavyInf, 1.4, terInfOpt{Armor: hexc(0xa04a24), Under: hexc(0x3a241c), Trim: hexc(0xa04a24), Helm: hexc(0x8a3e20), Visor: hexc(0xffa020), S: 1.35, W: 1.45, Pad: 1.3, Head: thBucket, Gun: tgArmFlame, Big: true, Pack: tpTanks3}, "항목", "항목", 0)
	outlaw("subu_rattlesnake", "항목", RElite, 1.3, terInfOpt{Armor: hexc(0x3a5a34), Under: hexc(0x1c2218), Trim: hexc(0x3a5a34), Helm: hexc(0x2e4a2a), Visor: hexc(0x90ff60), S: 1.25, W: 1.2, Pad: 0.9, Head: thLineman, Gun: tgRifle, Pack: tpMedic}, "항목", "항목", 1)
	outlaw("subu_cannonball", "항목", RElite, 1.6, terInfOpt{Armor: hexc(0x6a6e74), Under: hexc(0x2a2a2e), Trim: hexc(0xc89030), Helm: hexc(0x6a6e74), Visor: hexc(0xffb040), S: 1.5, W: 1.55, Pad: 1.5, Head: thDome, Gun: tgArmCannon, Pack: tpGrapple}, "항목", "항목", 0)
	outlaw("subu_paku", "항목", RCaster, 1.0, terInfOpt{Armor: hexc(0x7a2424), Under: hexc(0x1a1416), Trim: hexc(0x7a2424), Skin: hexc(0xe8c0a0), Hair: hexc(0x1a1414), Line: hexc(0xc060ff), S: 0.98, W: 0.78, Pad: 0.4, Head: thFemale, Gun: tgMind, Pack: tpCloak, Slim: true}, "항목", "항목", 1)
	outlaw("subu_ridu", "항목", RHeavyInf, 1.3, terInfOpt{Armor: hexc(0x5a4c3e), Under: hexc(0x282420), Trim: hexc(0x5a4c3e), Helm: hexc(0x4a3e34), Visor: hexc(0xa0ff80), S: 1.22, W: 1.2, Pad: 0.9, Head: thLineman, Gun: tgRifle, GunCol: hexc(0x4a5a3a), Pack: tpSpeakers}, "항목", "항목", 0)
	publicRegisterUnit(f, 50745, "subu_bemari", "")
	publicRegisterUnit(f, 50746, "subu_bagurig", "")

	publicRegisterUnit(f, 50747, "subu_reromi", "")
	publicRegisterUnit(f, 50748, "subu_bofaran", "")
	publicRegisterUnit(f, 50749, "subu_vessel", "")
	publicRegisterUnit(f, 50750, "subu_sivovok", "")
	publicRegisterUnit(f, 50751, "subu_gobugo", "")
	publicRegisterUnit(f, 50752, "subu_gugubik", "")
	publicRegisterUnit(f, 50753, "subu_bekagem", "")
	publicRegisterUnit(f, 50754, "subu_galleon", "")
	publicRegisterUnit(f, 50755, "subu_zetebiz", "")
	publicRegisterUnit(f, 50756, "subu_vonoma", "")
	publicRegisterUnit(f, 50757, "subu_litigab", "")
	publicRegisterUnit(f, 50758, "subu_sovereign", "")
	publicRegisterUnit(f, 50759, "subu_pride", "")
	publicRegisterUnit(f, 50760, "subu_kopi", "")
	publicRegisterUnit(f, 50761, "subu_nivotav", "")
	terMercs(f)
	terBosses(f)
	scLeonardSupers(f)

	publicRegisterUnit(f, 50770, "subu_fisher", "")
	publicRegisterUnit(f, 50771, "subu_transport", "")
	f.U(SFUnit{Key: "subu_cargoship", Name: "항목", Role: RTrader, Bld: BDock, Age: 1, H: 2.6, Note: "",
		Desc: ""})
	publicRegisterUnit(f, 50772, "subu_gunboat", "")
	publicRegisterUnit(f, 50773, "subu_truck", "")
	_ = steel
}

const (
	thLineman = iota
	thModozof
	thBucket
	thFace
	thBald
	thGhost
	thSkull
	thMono
	thHat
	thFemale
	thDome
	thRound
	thDread
	thMedic
)

const (
	tgRifle = iota
	tgArmLaunch
	tgArmFlame
	tgPistols
	tgSniper
	tgMinigun
	tgHeal
	tgNone
	tgShieldGun
	tgArmCannon
	tgLMG
	tgMind
)

const (
	tpNone = iota
	tpLineman
	tpTanks2
	tpTanks3
	tpJet
	tpCloak
	tpMedic
	tpBox
	tpSpeakers
	tpAntenna
	tpGrapple
	tpSpikes
	tpFlag
)

type terInfOpt struct {
	Armor, Under, Trim, Helm, Visor, Skin, Hair, GunCol RGB
	Line                                                RGB
	Cape                                                RGB
	S, W, Pad                                           float64
	Head, Gun, Pack                                     int
	Slim, Beard, Big                                    bool
	Tusks                                               bool
	PCTrim                                              float64
}
