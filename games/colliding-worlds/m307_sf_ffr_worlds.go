package main

const (
	qhmAnSentinel = 300 + iota
	qhmAnCombat
	qhmAnCarrier
	qhmAnMoa
)

const qhmSpRotemak = 40

func sfFfrPlanets() []*Planet {
	const hw = "행성 환경"
	return []*Planet{
		{Key: "p_desebeb", Name: "코레쉬 서녘 여울", Cat: hw, Base: "mongolia", Biome: bTemperate, Forest: 0.8, Desc: "넓은 공터와 좁은 접근로가 번갈아 나타납니다.",
			Pal:   pal(0xd8b458, 0xb89238, 0xb8a854, 0x98883a, 0x8a6a44, 0x6a4c2e, 0xd8c898, 0xb8a878, 0x6a6a30, 0x4a4a20, 0x78b0b0, 0x5a9098, 0x4a8ab0, 0x2a6890, 0xf0f0f0, 0xd8d8e0),
			Water: [2]RGB{hexc(0x78b8c0), hexc(0x2a6890)}, Plant: plBroad, PlantA: hexc(0x7a8a2a), PlantB: hexc(0x6a4a30), Crystal: hexc(0x90c8ff), Ore: hexc(0x8a8070), Fruit: hexc(0xd83a2a),
			Herd: anShagbeast, Game: qhmAnMoa, Beast: anKone, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기", Fauna: hexc(0x8a6a50)},
		{Key: "p_mumivig", Name: "키오레 돌담 분수령", Cat: hw, Base: "yucatan", Biome: bTropical, Forest: 0.62, Desc: "넓은 공터와 좁은 접근로가 번갈아 나타납니다.",
			Pal:   pal(0x4e9a38, 0x307a22, 0x6aa840, 0x4a882c, 0xa06a3c, 0x7e4e28, 0xe2cc92, 0xc2aa70, 0x285a1c, 0x183e10, 0x50c0b0, 0x30a098, 0x2a90b0, 0x0a6080, 0xf0f0e8, 0xd8d8d0),
			Water: [2]RGB{hexc(0x50c8c0), hexc(0x0a5a80)}, Plant: plPalm, PlantA: hexc(0x3a9a3a), PlantB: hexc(0x7a5a38), Crystal: hexc(0x70d8ff), Ore: hexc(0x8a7058), Fruit: hexc(0xffa020),
			Herd: anGedasu, Game: anLizard, Beast: anRaptor, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
		{Key: "p_fadode", Name: "데시란 점토 평원", Cat: hw, Base: "city_rooftops", Biome: bTemperate, Forest: 0.8, Desc: "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.",
			Pal:   pal(0x5a9a80, 0x3e7a64, 0x74a48e, 0x56866e, 0x8a949c, 0x6a747c, 0xbcc6cc, 0x9aa4ac, 0x2e5a4c, 0x1e4034, 0x7ae0f0, 0x40a8c8, 0x2a5a70, 0x061018, 0xe8f0f4, 0xd0dce4),
			Water: [2]RGB{hexc(0x3a6a80), hexc(0x050c14)}, Plant: plBroad, PlantA: hexc(0x3a8a70), PlantB: hexc(0x5a5a58), Crystal: hexc(0x60e8ff), Ore: hexc(0x8a949c), Fruit: hexc(0x80f0ff),
			Herd: anGedasu, Game: anSadasi, Beast: qhmAnSentinel, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기",
			Void: true, Spire: qhmSpRotemak, Tower: hexc(0x8a96a0), Lights: hexc(0x60e0ff)},
		{Key: "p_zefogi", Name: "모헤르 풍절 고원", Cat: hw, Base: "arabia", Biome: bArid, Desc: "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.",
			Pal:   pal(0xb09a68, 0x90784a, 0x8e9a6c, 0x6e7a4e, 0xa8643e, 0x864a2c, 0xd8b07e, 0xb88e5c, 0x5a6844, 0x3e4a2e, 0x7ab8b8, 0x5a98a0, 0x3a7898, 0x1a5070, 0xf0e8e0, 0xd8d0c8),
			Water: [2]RGB{hexc(0x7ac0c0), hexc(0x1a4a6a)}, Plant: plAcacia, PlantA: hexc(0x6a8a4a), PlantB: hexc(0x6a4a30), Crystal: hexc(0x60e8ff), Ore: hexc(0x8a6a50), Fruit: hexc(0xd0a040),
			Herd: anGupigi, Game: anSadasi, Beast: qhmAnSentinel, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기", Fauna: hexc(0xa07a58)},
		{Key: "p_bonume", Name: "타비스 조석 분지", Cat: hw, Base: "lakes", Biome: bTemperate, Desc: "넓은 공터와 좁은 접근로가 번갈아 나타납니다.",
			Pal:   pal(0x5a9a3a, 0x3e7a2a, 0x7aa850, 0x5a8838, 0x7a7468, 0x5a5448, 0xc8c0a0, 0xa8a080, 0x2e5a24, 0x1e4018, 0x60b0c0, 0x4090a8, 0x2a70a8, 0x104a80, 0xf0f4f8, 0xd8e0e8),
			Water: [2]RGB{hexc(0x60c0d0), hexc(0x104a80)}, Plant: plConifer, PlantA: hexc(0x2e5a3a), PlantB: hexc(0x5a4030), Crystal: hexc(0x70d8ff), Ore: hexc(0x7a7a80), Fruit: hexc(0x9050c0),
			Herd: anShagbeast, Game: anSadasi, Beast: qhmAnSentinel, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기", Fauna: hexc(0x7a6a58)},
		{Key: "p_rekemod", Name: "세누아 빛고랑", Cat: hw, Base: "craterlake", Biome: bArid, Desc: "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.",
			Pal:   pal(0x9a8a5a, 0x7a6a40, 0xa07a68, 0x80584a, 0x6a5a40, 0x4a3e2a, 0xb09a70, 0x907a50, 0x5a4a30, 0x3e3020, 0x8a9a50, 0x6a7a34, 0x3e4a20, 0x1e240e, 0xe0d8c8, 0xc8c0b0),
			Water: [2]RGB{hexc(0x8a9a48), hexc(0x242c10)}, Plant: plTentacle, PlantA: hexc(0xc0a070), PlantB: hexc(0x6a5a3a), Crystal: hexc(0x90ff70), Ore: hexc(0x6a5a48), Fruit: hexc(0x90ff60),
			Herd: anKone, Game: qhmAnCarrier, Beast: qhmAnCombat, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기", Fauna: hexc(0xa08a5a)},
	}
}

var sfFfrFX = map[string]planetFX{
	"p_desebeb": {wxDust, dtNone, 0.55, RGB{0.5, 0.38, 0.18}}, "p_mumivig": {wxSpore, dtNone, 0.6, RGB{}},
	"p_fadode": {wxNone, dtNone, 0.3, RGB{0.15, 0.35, 0.45}}, "p_zefogi": {wxDust, dtRubble, 0.3, RGB{0.5, 0.32, 0.15}},
	"p_bonume": {wxNone, dtNone, 0.6, RGB{}}, "p_rekemod": {wxSpore, dtBiomat, 0.45, RGB{0.35, 0.3, 0.1}},
}

const (
	qhmDSagepe = sdExtra + iota
	qhmDBlock
	qhmDSpire
	qhmDPlate
	qhmDSentinel
	qhmDWreck
	qhmDCrate
	qhmDPod
	qhmDSive
	qhmDSivePod
	qhmDExilefleet
	qhmDFarm
	qhmDHay
	qhmDWheat
	qhmDJotun
	qhmDColony
	qhmDLamp
	qhmDBlightform
	qhmDTendril
)

type qhmPick struct {
	n    int
	kind int
}

func qhmTable(t Terrain, r, v int, land, forest, sand, snow []qhmPick) (int, int) {
	tb := land
	switch t {
	case TForest:
		tb = forest
	case TSand, TDirt:
		if sand != nil {
			tb = sand
		}
	case TSnow:
		tb = snow
	}
	for _, p := range tb {
		if r < p.n {
			return p.kind, v
		}
	}
	return -1, 0
}

var qhmSnow = []qhmPick{{14, sdShard}, {30, dRock}, {34, qhmDWreck}}

func init() {
	sfDoodadMeshX = qhmDoodadMesh
	sfSpireX[qhmSpRotemak] = qhmRotemakSpire

	sfDoodadPick["p_desebeb"] = func(t Terrain, r, v int) (int, int) {
		return qhmTable(t, r, v,
			[]qhmPick{{150, qhmDWheat}, {168, qhmDHay}, {178, qhmDFarm}, {180, qhmDJotun}, {184, qhmDWreck}, {188, qhmDSive}, {191, qhmDSivePod}, {195, qhmDCrate}, {205, dRock}, {225, dPebbles}, {260, dFlowers}},
			[]qhmPick{{100, dFern}, {130, dTuft}},
			[]qhmPick{{40, qhmDWheat}, {48, qhmDFarm}, {52, qhmDWreck}, {56, qhmDSive}, {90, dPebbles}, {105, dRock}},
			qhmSnow)
	}

	sfDoodadPick["p_mumivig"] = func(t Terrain, r, v int) (int, int) {
		return qhmTable(t, r, v,
			[]qhmPick{{28, qhmDColony}, {40, qhmDLamp}, {48, qhmDCrate}, {54, qhmDWreck}, {64, qhmDSive}, {68, qhmDSivePod}, {72, qhmDPod}, {120, dTuft}, {165, dFern}, {190, dFlowers}, {200, dRock}},
			[]qhmPick{{150, dFern}, {180, dTuft}},
			[]qhmPick{{10, qhmDColony}, {16, qhmDLamp}, {22, qhmDWreck}, {28, qhmDSive}, {60, dPebbles}, {72, dRock}, {90, dTuft}},
			qhmSnow)
	}

	sfDoodadPick["p_fadode"] = func(t Terrain, r, v int) (int, int) {
		return qhmTable(t, r, v,
			[]qhmPick{{18, qhmDPlate}, {27, qhmDSagepe}, {38, qhmDBlock}, {42, qhmDSentinel}, {46, qhmDCrate}, {50, qhmDSive}, {110, dTuft}, {125, dFlowers}, {138, dRock}},
			[]qhmPick{{100, dFern}, {130, dTuft}},
			[]qhmPick{{30, qhmDPlate}, {40, qhmDSagepe}, {58, qhmDBlock}, {62, qhmDSentinel}, {90, dPebbles}, {100, dRock}},
			qhmSnow)
	}

	sfDoodadPick["p_zefogi"] = func(t Terrain, r, v int) (int, int) {
		return qhmTable(t, r, v,
			[]qhmPick{{8, qhmDSagepe}, {16, qhmDSpire}, {28, qhmDBlock}, {32, qhmDSentinel}, {40, qhmDExilefleet}, {45, qhmDSive}, {49, qhmDWreck}, {53, qhmDCrate}, {90, dRock}, {130, dPebbles}, {175, dTuft}},
			[]qhmPick{{90, dTuft}, {120, dFern}},
			[]qhmPick{{8, qhmDSagepe}, {18, qhmDSpire}, {32, qhmDBlock}, {40, qhmDExilefleet}, {44, qhmDSive}, {90, dRock}, {170, dPebbles}},
			qhmSnow)
	}

	sfDoodadPick["p_bonume"] = func(t Terrain, r, v int) (int, int) {
		return qhmTable(t, r, v,
			[]qhmPick{{12, qhmDBlock}, {20, qhmDSagepe}, {28, qhmDPlate}, {34, qhmDPod}, {42, qhmDSive}, {46, qhmDSivePod}, {50, qhmDSentinel}, {53, qhmDWreck}, {120, dTuft}, {145, dFlowers}, {160, dRock}, {175, dPebbles}},
			[]qhmPick{{110, dFern}, {140, dTuft}},
			[]qhmPick{{10, qhmDBlock}, {16, qhmDSagepe}, {22, qhmDPod}, {28, qhmDSive}, {70, dPebbles}, {90, dRock}},
			qhmSnow)
	}

	sfDoodadPick["p_rekemod"] = func(t Terrain, r, v int) (int, int) {
		return qhmTable(t, r, v,
			[]qhmPick{{45, qhmDBlightform}, {75, qhmDTendril}, {100, sdPod}, {125, qhmDSive}, {135, qhmDSivePod}, {140, qhmDWreck}, {148, qhmDBlock}, {190, dFern}, {230, dTuft}},
			[]qhmPick{{60, qhmDTendril}, {110, dFern}, {130, sdPod}},
			[]qhmPick{{40, qhmDBlightform}, {60, qhmDTendril}, {85, qhmDSive}, {92, qhmDBlock}, {120, dPebbles}, {135, dRock}},
			qhmSnow)
	}
}
