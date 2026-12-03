package main

type civTuneT struct {
	wall, stone, roof, roof2, trim, accent RGB
	cloth, tunic, pants, metal             RGB
	sail                                   RGB
	sailEm                                 int
	band                                   RGB
	helm                                   int
	vilHat                                 int
	feat, featOff                          uint64
	roofK                                  int
	pitch                                  float64
	shield                                 int
	wood                                   RGB
	charge                                 int
	chargeC                                RGB
}

func rk(k RoofKind) int { return int(k) + 1 }

const (
	HelmBascinet HelmKind = iota + 120
	HelmHounskull
	HelmBork
	HelmLitham
	HelmAlopekis
)

func softHelm(h HelmKind) bool { return h == HelmBork || h == HelmLitham || h == HelmAlopekis }

var civTune = map[string]civTuneT{

	"Koreans": {cloth: hexc(0xe8e2d2), pants: hexc(0xd8d2c0), sail: hexc(0xddd2b6)},

	"Chinese": {cloth: hexc(0x3a4a6a), pants: hexc(0x2a2a30), sail: hexc(0xa8643a), band: hexc(0x2a2018)},

	"Japanese": {cloth: hexc(0x2a3a5a), pants: hexc(0x3a3a40), sail: hexc(0xe2d8c0)},

	"Jurchens": {cloth: hexc(0x4a4a52), pants: hexc(0x3a3020), sail: hexc(0x8a7050), band: hexc(0x2a2a30)},

	"Khitans": {cloth: hexc(0x3a5a4a), pants: hexc(0x4a3a2a), sail: hexc(0x9a8a60), band: hexc(0x5a3a22)},

	"Mongols": {cloth: hexc(0x3a5a8a), pants: hexc(0x4a3a2a), sail: hexc(0xb0a080)},

	"Shu": {cloth: hexc(0x3a5a3a), sail: hexc(0x9a8a5a), band: hexc(0x2a4a2a)},
	"Wei": {cloth: hexc(0x3a4a6a), sail: hexc(0x7a6a5a), band: hexc(0x2a3048)},
	"Wu":  {cloth: hexc(0x7a3a2a), sail: hexc(0xb88a50), band: hexc(0x7a2a1a)},

	"Britons": {wall: hexc(0xece6d6), trim: hexc(0x3a2a1a), roof: hexc(0x8a4a32), accent: hexc(0xb82a24), feat: FHalfTimber, featOff: FChimney,
		cloth: hexc(0xd8ccb0), tunic: hexc(0x2a6a3a), helm: hk(HelmBascinet), sail: hexc(0xa8302a), band: hexc(0x6a2a2a), chargeC: hexc(0xb82a24)},

	"Celts": {trim: hexc(0x3a3028), accent: hexc(0xc89a3a), cloth: hexc(0xc8b88a), tunic: hexc(0xd8a838), helm: hk(HelmShishak), sail: hexc(0xd8c8a0), band: hexc(0x2a2a2a)},

	"Franks": {wall: hexc(0xefe8d8), stone: hexc(0xe6dcc4), roof: hexc(0x3e4656), roof2: hexc(0x3e4656), cloth: hexc(0x2a3a8a), tunic: hexc(0xd8b040), pants: hexc(0x8a2a2a),
		helm: hk(HelmHounskull), sail: hexc(0x2a3a8a), sailEm: 7, band: hexc(0xd8b040), charge: 2, chargeC: hexc(0xd8b040)},

	"Burgundians": {wall: hexc(0xe8dcc0), accent: hexc(0x2a6a3a), trim: hexc(0x4a2e1a), cloth: hexc(0xf0ece0), tunic: hexc(0x2a4a9a),
		sail: hexc(0xf0ece0), sailEm: 7, band: hexc(0x2a4a9a), charge: 1, chargeC: hexc(0xb82a24)},

	"Saxons": {wall: hexc(0x8a6a48), roof: hexc(0x8a7040), trim: hexc(0x4a3020), featOff: FChimney | FHalfTimber, tunic: hexc(0x8a3a2a), pants: hexc(0x5a5040),
		sail: hexc(0xd8ccb0), band: hexc(0x4a3020)},

	"Goths": {stone: hexc(0xd8cca8), roof: hexc(0xa8583a), trim: hexc(0xc8a040), featOff: FHalfTimber, cloth: hexc(0x6a4a2a), tunic: hexc(0x7a2a2a), pants: hexc(0x4a3a2a),
		sail: hexc(0xd8c8a0), band: hexc(0xa82a2a)},

	"Teutons": {trim: hexc(0x7a3a22), featOff: FHalfTimber, cloth: hexc(0xf0ece0), tunic: hexc(0x222222), sail: hexc(0xf0ece0), sailEm: 7, band: hexc(0x5a3a22), chargeC: hexc(0x222222)},

	"Bohemians": {wall: hexc(0xf0e8d8), roof2: hexc(0x3a3a40), accent: hexc(0x3a3a3a), cloth: hexc(0xf0ece0), tunic: hexc(0xb82a24), sail: hexc(0xb82a24), band: hexc(0xf0ece0), chargeC: hexc(0xf0ece0)},

	"Vikings": {wall: hexc(0x6a5a3a), roof2: hexc(0x4a5a3a), helm: hk(HelmSpectacle), sail: hexc(0xd8a838), band: hexc(0x2a2a2a)},

	"Danes": {wall: hexc(0xf2eee4), stone: hexc(0xf2eee4), trim: hexc(0xa85a3e), featOff: FBrick, helm: hk(HelmNasal), tunic: hexc(0xa82a2a), sail: hexc(0xf0ece0), band: hexc(0xa82a2a)},

	"Varangians": {wall: hexc(0xa07a48), stone: hexc(0xc8b8a0), tunic: hexc(0x8a2a2a), sail: hexc(0xe8dcc0), band: hexc(0xd8b040)},

	"Spanish": {wall: hexc(0xe6d2a8), stone: hexc(0xd8b888), accent: hexc(0xa8402a), feat: FBrick, cloth: hexc(0xb82a24), tunic: hexc(0xd8b040),
		sail: hexc(0xf0ece0), sailEm: 7, band: hexc(0xb82a24), charge: 2, chargeC: hexc(0xd8b040)},

	"Portuguese": {accent: hexc(0x2a5ab0), cloth: hexc(0xf0ece0), tunic: hexc(0x2a4a9a), helm: hk(HelmKettle), sail: hexc(0xf4f0e6), band: hexc(0x2a4a9a), chargeC: hexc(0x2a4a9a)},

	"Italians": {wall: hexc(0xd8b48a), trim: hexc(0x6a4a30), feat: FBrick, sail: hexc(0xa82a24), band: hexc(0xa82a24), charge: 2},

	"Sicilians": {wall: hexc(0xd8b888), accent: hexc(0x2a7a6a), featOff: FStriped, cloth: hexc(0xe8dcc0), tunic: hexc(0x8a2a3a), sail: hexc(0xd8b040), band: hexc(0xd8b040), chargeC: hexc(0xd8b040)},

	"Byzantines": {wall: hexc(0xe4ceb0), roof: hexc(0xa8502c), roof2: hexc(0x7a8590), accent: hexc(0xa8402a), cloth: hexc(0x6a2a4a), tunic: hexc(0xd8b040), sail: hexc(0xe8dcc0), band: hexc(0x6a2a4a)},

	"Romans": {stone: hexc(0xe6dcc6), trim: hexc(0xd8ccb0), accent: hexc(0xa8482e), cloth: hexc(0x9a2a24), tunic: hexc(0xc9a040), sail: hexc(0xf0ece0), band: hexc(0x2a2420)},

	"Magyars": {roofK: rk(RoofGable), pitch: 1.1, roof: hexc(0xa89060), roof2: hexc(0x6a6a64), accent: hexc(0xb8282a), featOff: FShutters, cloth: hexc(0xa8845a), tunic: hexc(0xd8b040),
		vilHat: hk(HelmCap), sail: hexc(0xf0ece0), sailEm: 5, band: hexc(0xb8282a)},

	"Slavs": {roof: hexc(0x8a8478), cloth: hexc(0xd8ccb0), helm: hk(HelmShishak), sail: hexc(0xe0d0b0), band: hexc(0xa82a2a)},

	"Bulgarians": {roofK: rk(RoofTerra), wall: hexc(0xd8c8a8), stone: hexc(0xe8dcc4), roof: hexc(0xa8502c), roof2: hexc(0xa8502c), trim: hexc(0xb0482a), accent: hexc(0x3a7a5a),
		feat: FStriped | FDomes | FTileBand, cloth: hexc(0x7a2030), tunic: hexc(0xd8b040), helm: hk(HelmConical), sail: hexc(0xe8d8b0), band: hexc(0x7a2030)},

	"Lithuanians": {roofK: rk(RoofNordic), wall: hexc(0x8a7a62), roof: hexc(0x6a5a48), roof2: hexc(0x5a3a28), trim: hexc(0xc8c0b0), cloth: hexc(0x2a4a2a), tunic: hexc(0xb82a2a),
		sail: hexc(0xb82a2a), band: hexc(0x2a4a2a)},

	"Poles": {roofK: rk(RoofGable), pitch: 1.3, wall: hexc(0xb89a70), roof: hexc(0xb0502a), trim: hexc(0xd8d0c0), cloth: hexc(0xb82a2a), tunic: hexc(0xf0ece0),
		sail: hexc(0xb82a2a), sailEm: 7, band: hexc(0xb82a2a), charge: 2, chargeC: hexc(0xf0ece0)},

	"Armenians": {stone: hexc(0xc08878), roof: hexc(0xa07060), roof2: hexc(0xb07a58), accent: hexc(0x3a2e2e), feat: FStriped, cloth: hexc(0xa8282a), tunic: hexc(0xd8b040),
		sail: hexc(0xd8b040), band: hexc(0xa8282a)},

	"Georgians": {stone: hexc(0xd8c8a0), roof2: hexc(0x5a5e58), accent: hexc(0xa82a2a), cloth: hexc(0x3a3a40), tunic: hexc(0xe8e2d4), helm: hk(HelmShishak),
		sail: hexc(0xf0ece0), sailEm: 7, band: hexc(0x3a3a40)},

	"Persians": {wall: hexc(0xd8c09a), roof2: hexc(0x2a8ab0), accent: hexc(0x2a8ab0), tunic: hexc(0x2a8a9a), sail: hexc(0xe8dcc0), band: hexc(0x3a2a1a)},

	"Saracens": {wall: hexc(0xe6d4b0), stone: hexc(0xe8d6aa), trim: hexc(0x8a6a48), accent: hexc(0x3a3430), cloth: hexc(0xe8dcc4), tunic: hexc(0xd8b040), sail: hexc(0xf0e8d8), band: hexc(0xd8b040)},

	"Turks": {wall: hexc(0xe8dcc8), roof2: hexc(0x7a828a), accent: hexc(0xa82a2a), feat: FPencil | FDomes, cloth: hexc(0xe8e0d0), tunic: hexc(0xa82a2a), pants: hexc(0x2a3a6a),
		helm: hk(HelmBork), sail: hexc(0xf0ece0), band: hexc(0xa82a2a)},

	"Berbers": {roof: hexc(0xc89a6a), trim: hexc(0x7a5a38), accent: hexc(0x2a7a4a), cloth: hexc(0xece4d4), tunic: hexc(0x2a2a40), helm: hk(HelmLitham), sail: hexc(0xf0e8d8), band: hexc(0x2a7a4a)},

	"Ethiopians": {roofK: rk(RoofFlat), wall: hexc(0xc8b898), stone: hexc(0x6a6258), trim: hexc(0x4a2e1a), accent: hexc(0xa83a2a), cloth: hexc(0xf0ece0), tunic: hexc(0xa83a2a),
		pants: hexc(0xe8e0d0), sail: hexc(0xe8dcc0), band: hexc(0xa83a2a)},

	"Malians": {stone: hexc(0xa8724a), roof: hexc(0xa06a3e), trim: hexc(0x5a3a22), cloth: hexc(0x2a3a6a), tunic: hexc(0xe8dcc0), pants: hexc(0xd8c8a8), band: hexc(0x3a2a1a)},

	"Huns": {wall: hexc(0x9a7a50), roof: hexc(0x6a5a40), roof2: hexc(0x5a3a20), trim: hexc(0x5a3a20), accent: hexc(0x8a1a1a), cloth: hexc(0x5a4632), tunic: hexc(0xd8b040), band: hexc(0x5a3a20)},

	"Cumans": {roof: hexc(0xc8b890), roof2: hexc(0xa83a2a), accent: hexc(0xa83a2a), cloth: hexc(0xc8b07a), tunic: hexc(0xa83a2a), sail: hexc(0xd8c890), sailEm: 5, band: hexc(0xa83a2a)},

	"Tatars": {wall: hexc(0xd8c4a0), stone: hexc(0xb07850), roof2: hexc(0x2a5aa8), accent: hexc(0x5a3a8a), feat: FBrick | FTileBand | FDomes, cloth: hexc(0x4a3a5a), tunic: hexc(0xe8e0d0),
		helm: hk(HelmKolpak), sail: hexc(0xe8e0d0), sailEm: 5, band: hexc(0x5a3a8a)},

	"Hindustanis": {stone: hexc(0xb0583e), roof: hexc(0xf2eee4), trim: hexc(0xf2eee4), accent: hexc(0xf2eee4), feat: FDomes | FArcade | FTileBand, cloth: hexc(0xe8e0d0), tunic: hexc(0x2a5a3a),
		pants: hexc(0xf0ece0), sail: hexc(0xf0ece0), band: hexc(0x2a5a3a)},

	"Bengalis": {accent: hexc(0xc88a5a), feat: FDomes, cloth: hexc(0xf2eee4), tunic: hexc(0xa83a2a), pants: hexc(0xf2eee4), helm: hk(HelmCap), sail: hexc(0xd8c49a), band: hexc(0xa83a2a)},

	"Dravidians": {stone: hexc(0xb8a890), roof: hexc(0xb0583a), feat: FPodium, cloth: hexc(0xf0ece0), tunic: hexc(0xb8302a), pants: hexc(0xf0ece0), helm: hk(HelmNone),
		sail: hexc(0xe0d4b0), band: hexc(0xb8302a)},

	"Gurjaras": {wall: hexc(0xd8b890), stone: hexc(0xdcc08a), roof: hexc(0xe8dcc4), accent: hexc(0xa8583a), feat: FPodium, tunic: hexc(0xd8902a), pants: hexc(0xf0ece0),
		sail: hexc(0xf0ece0), band: hexc(0xd8902a)},

	"Burmese": {stone: hexc(0xa8583a), roof: hexc(0x4a3426), accent: hexc(0xf0ece0), cloth: hexc(0xf0e6d0), tunic: hexc(0xa83a2a), band: hexc(0xd8b040)},

	"Khmer": {wall: hexc(0xa88458), stone: hexc(0x9c9688), roof2: hexc(0x7a7468), accent: hexc(0xa0503a), feat: FPodium, tunic: hexc(0x8a2a2a), helm: hk(HelmNone), band: hexc(0xa83a2a)},

	"Malay": {roof: hexc(0x7a6a4a), tunic: hexc(0xc8a040), pants: hexc(0x2a2a30), sail: hexc(0xb89a6a), band: hexc(0xc8a040)},

	"Vietnamese": {wall: hexc(0xb88a5a), roof2: hexc(0x3a7a4a), sail: hexc(0x8a5a3a), band: hexc(0xb8302a)},

	"Aztecs": {wall: hexc(0xeee6d0), stone: hexc(0xd8ccb0), trim: hexc(0xb8442a), cloth: hexc(0xf0ece0), tunic: hexc(0x2a6aa8), pants: hexc(0xf0ece0), band: hexc(0x2a6aa8)},

	"Mayans": {stone: hexc(0xb8503a), roof: hexc(0xc9a86a), trim: hexc(0xe8d8a8), accent: hexc(0xd8b040), tunic: hexc(0xc8902a), pants: hexc(0xe8e0c8), band: hexc(0xa83a2a)},

	"Incas": {roofK: rk(RoofGable), roof: hexc(0xc8a456), cloth: hexc(0xf0ece0), tunic: hexc(0x1e1e22)},

	"Mapuche": {wall: hexc(0x8a6a44), roof: hexc(0x9a8a5a), stone: hexc(0x7a5a3a), cloth: hexc(0x1e1e22), tunic: hexc(0xf0ece0), pants: hexc(0x3a3a40)},

	"Muisca": {wall: hexc(0xc8b088), feat: FRoundHouse, cloth: hexc(0xece4d0), tunic: hexc(0x7a4a2a), band: hexc(0xd8b040)},

	"Tupi": {cloth: hexc(0xc8302a), tunic: hexc(0x1e1e22), pants: hexc(0x9a5a3a), band: hexc(0xc8302a)},

	"Achaemenids": {stone: hexc(0xa8a294), accent: hexc(0x5aa08a), cloth: hexc(0xd8c890), tunic: hexc(0x6a3a8a), sail: hexc(0xe8dcb0), band: hexc(0x6a3a8a)},

	"AncPersians": {wall: hexc(0xc4a47a), stone: hexc(0xb08a60), roof: hexc(0xc4a47a), trim: hexc(0x8a6a40), accent: hexc(0x3a7a6a), featOff: FColumns,
		cloth: hexc(0x8a5a2a), tunic: hexc(0xa8402a), shield: 1, sail: hexc(0xc8a878), band: hexc(0x8a5a2a)},

	"Athenians": {accent: hexc(0x2a5aa8), cloth: hexc(0xe8e0cc), tunic: hexc(0x2a4a8a), sail: hexc(0xf0ece0), band: hexc(0x2a2a30)},

	"Spartans": {wall: hexc(0xd8c8a8), stone: hexc(0xc4baa4), roof: hexc(0x9a4a2a), trim: hexc(0x6a3a22), featOff: FPortico, tunic: hexc(0x7a1a14),
		helm: hk(HelmPilos), sail: hexc(0xe8dcc8), sailEm: 5, band: hexc(0x8a2a1a)},

	"Macedonians": {trim: hexc(0x2a3a5a), accent: hexc(0xd8b040), cloth: hexc(0xe8dcc4), tunic: hexc(0x8a2a6a), sail: hexc(0xf0ece0), band: hexc(0x8a2a6a)},

	"Greeks": {wall: hexc(0xd8c8a8), stone: hexc(0xa8a08e), trim: hexc(0x8a3a2a), accent: hexc(0x2a6a8a), featOff: FPortico, cloth: hexc(0xd8c8a8), tunic: hexc(0x3a5a8a),
		metal: hexc(0xc8a050), helm: hk(HelmBoar), shield: 3, sail: hexc(0xf0e8d8), band: hexc(0x8a3a2a)},

	"Thracians": {cloth: hexc(0xc8b48a), tunic: hexc(0x8a2a1a), pants: hexc(0x9a7a54), helm: hk(HelmAlopekis), sail: hexc(0xc8b48a), sailEm: 6, band: hexc(0x7a4a2a)},

	"Minoans": {wood: hexc(0xa82a1a), trim: hexc(0x2a1a14), accent: hexc(0x2a6aa0), sail: hexc(0xf0e8d8), band: hexc(0x2a6aa0)},

	"Hittites": {wall: hexc(0xb8946a), stone: hexc(0x8a8478), accent: hexc(0x8a3a2a), cloth: hexc(0xd8c8a8), tunic: hexc(0x8a3a2a), sail: hexc(0xc8a878), band: hexc(0x8a3a2a)},

	"Assyrians": {stone: hexc(0xd0ccbc), roof: hexc(0xc0a07a), cloth: hexc(0x8a2a2a), tunic: hexc(0xc8a040), sail: hexc(0xe8dcc0), band: hexc(0x8a2a2a)},

	"Babylonians": {accent: hexc(0x1f4ea0), roof2: hexc(0x1f4ea0), trim: hexc(0xc8a040), cloth: hexc(0xe8e0cc), tunic: hexc(0x2a4a8a), helm: hk(HelmCap), sail: hexc(0xe8e0cc), band: hexc(0x1f4ea0)},

	"Sumerians": {featOff: FStepMerlon, feat: FTileBand, cloth: hexc(0xc8b48a), tunic: hexc(0xe8dcc0), metal: hexc(0xb0703a), sail: hexc(0xd8c8a0), band: hexc(0x2a2420)},

	"Phoenicians": {wood: hexc(0x7a4a2a), accent: hexc(0x6a1a5a), cloth: hexc(0xe8e0cc), tunic: hexc(0x6a1a5a), sail: hexc(0xe8dcc8), sailEm: 2, band: hexc(0x6a1a5a)},

	"Carthaginians": {wall: hexc(0xf0ece0), stone: hexc(0xd8c8a4), trim: hexc(0x8a2a2a), accent: hexc(0xa8322a), cloth: hexc(0xf0ece0), tunic: hexc(0xa8322a), sail: hexc(0xf0ece0), band: hexc(0xa8322a)},

	"Palmyrans": {feat: FStepMerlon, cloth: hexc(0xe8dcc0), tunic: hexc(0x7a2a3a), pants: hexc(0x3a4a6a), sail: hexc(0xc89a5a), band: hexc(0x7a2a3a)},

	"Egyptians": {accent: hexc(0x2a7aa0), band: hexc(0x2a6aa8)},

	"Puru": {cloth: hexc(0xf0ece0), tunic: hexc(0xc8902a), pants: hexc(0xe8e0d0), band: hexc(0xc8902a)},

	"Choson": {wall: hexc(0xb8a07a), roof: hexc(0xa88a4a), trim: hexc(0x6a4a2a), accent: hexc(0x6a4a2a), cloth: hexc(0xd8ccb0), tunic: hexc(0x6a4a2a), pants: hexc(0x8a7a5a), helm: hk(HelmCap), band: hexc(0x6a4a2a)},

	"Shang": {stone: hexc(0xa89060), trim: hexc(0x1e1a18), accent: hexc(0xa82a1a), feat: FPodium, cloth: hexc(0x3a2a20), tunic: hexc(0xa82a1a), band: hexc(0xa82a1a)},

	"LacViet": {accent: hexc(0xb08a3a), band: hexc(0xb08a3a)},

	"Sopuvi": {tunic: hexc(0xa8402a), metal: hexc(0x3a3a40), band: hexc(0xa8402a)},
}

var civCostume = map[string]costume{
	"Bulgarians": cNone,
	"Cumans":     cKaftan,
	"Poles":      cSurcoat,
	"Burmese":    cKaftan,
}

func civLookTweak(u *UnitData, l *Look, st *ArtStyle) {
	if l.Ship != "" || l.Siege != "" || l.Cart != "" || l.Robe || l.Weapon == WTool || l.Weapon == WNone || l.EA != eaNone {
		return
	}
	foot := l.Mount == MFoot
	switch st.Civ {
	case "Tupi":

		if foot {
			l.Bare, l.HasPnt, l.Paint, l.Armor = true, true, hexc(0xb83020), 0
			if l.Helm != HelmNone {
				l.Helm = HelmFeather
			}
		}
	case "Dravidians", "Khmer":

		if foot && l.Armor <= 0.3 {
			l.Bare, l.Armor = true, 0
		}
	case "Turks":
		if l.Mount == MHorse && l.Helm == HelmBork {
			l.Helm = HelmShishak
		}
	}
}

func applyCivTune(s *ArtStyle, key string) {
	t, ok := civTune[key]
	if !ok {
		return
	}
	set := func(dst *RGB, v RGB) {
		if v != (RGB{}) {
			*dst = v
		}
	}
	set(&s.Wall, t.wall)
	set(&s.Stone, t.stone)
	set(&s.Roof, t.roof)
	set(&s.Roof2, t.roof2)
	set(&s.Trim, t.trim)
	set(&s.Accent, t.accent)
	set(&s.Cloth, t.cloth)
	set(&s.Tunic, t.tunic)
	set(&s.Wood, t.wood)
	if t.shield != 0 {
		s.ShieldK = t.shield
	}
	set(&s.Pants, t.pants)
	set(&s.Metal, t.metal)
	set(&s.Sail, t.sail)
	set(&s.Band, t.band)
	if t.sailEm != 0 {
		s.SailEm = t.sailEm
	}
	if t.helm != 0 {
		s.Helm = HelmKind(t.helm - 1)
	}
	if t.vilHat != 0 {
		s.VilHat = t.vilHat
	}
	s.Feat = (s.Feat | t.feat) &^ t.featOff
	if t.roofK != 0 {
		s.RoofK = RoofKind(t.roofK - 1)
	}
	if t.pitch != 0 {
		s.Pitch = t.pitch
	}
}

var curSail struct {
	em int
	st *ArtStyle
}

func sailCloth(st *ArtStyle, def RGB) RGB {
	if st.Sail != (RGB{}) {
		return st.Sail
	}
	return def
}
