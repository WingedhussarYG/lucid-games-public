package main

import (
	"math"
	"math/rand"
)

type Planet struct {
	Key, Name, Desc string
	Cat             string
	Base            string
	Biome           int
	Forest          float64
	Pal             [8][2]RGB
	Water           [2]RGB
	Lava            bool
	Plant           int
	PlantA, PlantB  RGB
	Crystal         RGB
	Ore             RGB
	Fruit           RGB
	Herd, Game      int
	Beast           int
	HerdName        string
	GameName        string
	BeastName       string
	PlantName       string
	Fauna           RGB
	Void            bool
	Spire           int
	Tower           RGB
	Lights          RGB
}

func pal(c ...uint32) [8][2]RGB {
	var p [8][2]RGB
	for i := 0; i < 8; i++ {
		p[i] = [2]RGB{hexc(c[i*2]), hexc(c[i*2+1])}
	}
	return p
}

const (
	plBroad = iota
	plConifer
	plPalm
	plGiant
	plScrub
	plFungus
	plIce
	plSwamp
	plScrap
	plJungle
	plRedwood
	plCrystalTree
	plThorn
	plTentacle
	plReromi
	plAcacia
	plPlanter
)

const (
	anSheep = iota
	anVobogo
	anGedasu
	anTabobus
	anNerf
	anGupigi
	anSadasi
	anResobo
	anGisipo
	anLizard
	anDezive
	anKone
	anWorm
	anCentipede
	anWolf
	anBogale
	anSasapo
	anRaptor
)

var sfPlanets = []*Planet{

	{Key: "p_pakobar", Name: "나레움 점토 평원", Cat: "행성 환경", Base: "atacama", Biome: bDesert, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0xd8b47c, 0xb8945e, 0xc8a46c, 0xa8844e, 0xa07848, 0x80603a, 0xe8cc94, 0xd0b07a, 0x9a7a52, 0x7a5a3a, 0xc8b088, 0xa89068, 0x6a90a0, 0x4a7088, 0xe8d8b8, 0xd0c098),
		Water: [2]RGB{hexc(0x7aa8b0), hexc(0x3a6880)}, Plant: plScrub, PlantA: hexc(0x8a8a50), PlantB: hexc(0x6a5034), Crystal: hexc(0x70b8ff), Ore: hexc(0x8a6a4a), Fruit: hexc(0xe08040),
		Herd: anVobogo, Game: anGupigi, Beast: anGisipo, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_razosa", Name: "솔다리 풍절 고원", Cat: "행성 환경", Base: "lakes", Biome: bTemperate, Desc: "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.",
		Pal:   pal(0x6aa048, 0x4a8030, 0x7aa850, 0x5a8838, 0x9a8858, 0x7a6840, 0xd8cc98, 0xb8ac78, 0x3a6a28, 0x2a5018, 0x78b0a8, 0x5890a0, 0x4a90b8, 0x2a6898, 0xf0f0f0, 0xd8d8e0),
		Water: [2]RGB{hexc(0x68b8c0), hexc(0x2a70a8)}, Plant: plBroad, PlantA: hexc(0x4a8a38), PlantB: hexc(0x6a5038), Crystal: hexc(0x88c8ff), Ore: hexc(0x8a8a8a), Fruit: hexc(0xd04060),
		Herd: anGedasu, Game: anSadasi, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_tosime", Name: "벨토라 조석 분지", Cat: "행성 환경", Base: "frigidlake", Biome: bSnow, Desc: "넓은 공터와 좁은 접근로가 번갈아 나타납니다.",
		Pal:   pal(0xd8e4ec, 0xb8c8d8, 0xc8d8e4, 0xa8b8c8, 0x8a96a4, 0x6a7684, 0xe0e8f0, 0xc8d4e0, 0xa8b8c8, 0x8898a8, 0xa8c8d8, 0x88a8c0, 0x7ab0d0, 0x4a80a8, 0xf4f8fc, 0xe0ecf4),
		Water: [2]RGB{hexc(0xa8d0e0), hexc(0x5a90b8)}, Plant: plIce, PlantA: hexc(0xc8e0f0), PlantB: hexc(0x7a8a9a), Crystal: hexc(0x90e0ff), Ore: hexc(0x6a7280), Fruit: hexc(0x80c0ff),
		Herd: anTabobus, Game: anTabobus, Beast: anResobo, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_mupuvo", Name: "코레쉬 빛고랑", Cat: "행성 환경", Base: "blackforest", Biome: bTemperate, Forest: 0.55, Desc: "넓은 공터와 좁은 접근로가 번갈아 나타납니다.",
		Pal:   pal(0x4a7034, 0x3a5a28, 0x5a7a38, 0x445e2a, 0x6a5a3a, 0x4a3e28, 0x8a7a50, 0x6a5a38, 0x2e4420, 0x1e3014, 0x5a8878, 0x3a6860, 0x3a6878, 0x1a4858, 0xe8ece8, 0xd0d8d0),
		Water: [2]RGB{hexc(0x4a8878), hexc(0x1a4858)}, Plant: plRedwood, PlantA: hexc(0x2e5a28), PlantB: hexc(0x6a4228), Crystal: hexc(0x88d0ff), Ore: hexc(0x707060), Fruit: hexc(0x9040a0),
		Herd: anNerf, Game: anSadasi, Beast: anGisipo, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_vigila", Name: "키오레 깊은 단층", Cat: "행성 환경", Base: "yucatan", Biome: bTropical, Desc: "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.",
		Pal:   pal(0x4a8a34, 0x2e6a20, 0x5a9a3c, 0x3a7a28, 0x8a6a40, 0x6a4a28, 0xc8b078, 0xa89058, 0x2a5418, 0x1a3c0e, 0x5a9a88, 0x3a7a70, 0x3a8a98, 0x1a6078, 0xf0f0e8, 0xd8d8d0),
		Water: [2]RGB{hexc(0x5aa898), hexc(0x1a6078)}, Plant: plJungle, PlantA: hexc(0x2a7a2a), PlantB: hexc(0x5a4028), Crystal: hexc(0x80e0ff), Ore: hexc(0x7a7058), Fruit: hexc(0xf0a020),
		Herd: anNerf, Game: anSadasi, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_latusep", Name: "데시란 남쪽 기슭", Cat: "행성 환경", Base: "highland", Biome: bTropical, Forest: 0.6, Desc: "넓은 공터와 좁은 접근로가 번갈아 나타납니다.",
		Pal:   pal(0x5a8a3a, 0x3e6a28, 0x6a9a44, 0x4a7a30, 0x7a5a38, 0x5a4026, 0xb09868, 0x907848, 0x30501e, 0x203812, 0x5a9080, 0x3a7068, 0x3a7888, 0x1a5068, 0xf0f0e8, 0xd8d8d0),
		Water: [2]RGB{hexc(0x5a9888), hexc(0x1a5068)}, Plant: plGiant, PlantA: hexc(0x3a7030), PlantB: hexc(0x7a5a38), Crystal: hexc(0x88d8ff), Ore: hexc(0x6a6a58), Fruit: hexc(0xe06030),
		Herd: anVobogo, Game: anSadasi, Beast: anGisipo, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_tapezuk", Name: "모헤르 서녘 여울", Cat: "행성 환경", Base: "arabia", Biome: bArid, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0xc87850, 0xa85a38, 0xb86a44, 0x985030, 0x9a5a3a, 0x7a3e24, 0xd89068, 0xb87048, 0x8a4a30, 0x6a3420, 0xa88070, 0x886050, 0x8a7a70, 0x6a5a50, 0xe8c8b0, 0xd0a890),
		Water: [2]RGB{hexc(0x9a8a78), hexc(0x5a4a40)}, Plant: plFungus, PlantA: hexc(0xa06040), PlantB: hexc(0x6a3a28), Crystal: hexc(0x80c0ff), Ore: hexc(0x9a5a40), Fruit: hexc(0xd0c040),
		Herd: anNerf, Game: anLizard, Beast: anGisipo, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_vireluk", Name: "타비스 돌담 분수령", Cat: "행성 환경", Base: "archipelago", Biome: bTemperate, Desc: "넓은 공터와 좁은 접근로가 번갈아 나타납니다.",
		Pal:   pal(0x6a7a7e, 0x4a5a5e, 0x7a8a8e, 0x5a6a6e, 0x8a8a84, 0x6a6a64, 0xa8aca8, 0x888c88, 0x4a5a58, 0x3a4a48, 0x5a7888, 0x3a5868, 0x2a5070, 0x10304a, 0xe8ecf0, 0xd0d8e0),
		Water: [2]RGB{hexc(0x4a7088), hexc(0x10304a)}, Plant: plScrap, PlantA: hexc(0x7a8a90), PlantB: hexc(0x4a5a60), Crystal: hexc(0x90d8ff), Ore: hexc(0x6a7078), Fruit: hexc(0x60a0c0),
		Herd: anGedasu, Game: anLizard, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_divovuf", Name: "세누아 점토 평원", Cat: "행성 환경", Base: "saltmarsh", Biome: bTemperate, Forest: 0.62, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0x4a5a34, 0x34442a, 0x5a6a3a, 0x445230, 0x5a4a34, 0x403424, 0x7a7050, 0x5a5038, 0x2e3a22, 0x1e2816, 0x4a6050, 0x34483c, 0x3a5040, 0x1e3024, 0xd8dcd0, 0xc0c8b8),
		Water: [2]RGB{hexc(0x4a6048), hexc(0x1e3024)}, Plant: plSwamp, PlantA: hexc(0x3a5a2a), PlantB: hexc(0x4a3a28), Crystal: hexc(0x80e0c0), Ore: hexc(0x5a5a4a), Fruit: hexc(0xc0a040),
		Herd: anNerf, Game: anLizard, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_ravogal", Name: "타르센 풍절 고원", Cat: "행성 환경", Base: "mirata", Biome: bTropical, Forest: 0.62, Desc: "넓은 공터와 좁은 접근로가 번갈아 나타납니다.",
		Pal:   pal(0x8aa040, 0x6a8030, 0xa0a848, 0x7a8838, 0x9a6a5a, 0x7a4a40, 0xd0a878, 0xb08858, 0x5a4a6a, 0x3a2e4e, 0x7aa0a0, 0x5a8080, 0x5a8890, 0x2a5868, 0xf0e8f0, 0xd8d0d8),
		Water: [2]RGB{hexc(0x7aa0a0), hexc(0x2a5868)}, Plant: plFungus, PlantA: hexc(0xe06080), PlantB: hexc(0xe8d8b0), Crystal: hexc(0xa0ffd0), Ore: hexc(0x7a6a80), Fruit: hexc(0xffa020),
		Herd: anGedasu, Game: anSadasi, Beast: anGisipo, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_ludipar", Name: "루보르 조석 분지", Cat: "행성 환경", Base: "riverdivide", Biome: bArid, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.", Lava: true,
		Pal:   pal(0x4a4040, 0x2e2828, 0x5a4a44, 0x3a302c, 0x6a4a3a, 0x4a3428, 0x5a4a40, 0x3e322a, 0x3a2e2a, 0x241c1a, 0x8a3a20, 0x5a2414, 0xffb040, 0xff6010, 0x8a8080, 0x6a6262),
		Water: [2]RGB{hexc(0xffc050), hexc(0x3a1a10)}, Plant: plScrap, PlantA: hexc(0x5a5a5a), PlantB: hexc(0x3a3a3a), Crystal: hexc(0xff9060), Ore: hexc(0x5a4a44), Fruit: hexc(0xff6020),
		Herd: anLizard, Game: anLizard, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_dadotev", Name: "밀다움 빛고랑", Cat: "행성 환경", Base: "arena", Biome: bTemperate, Forest: 0.8, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0x8a8e94, 0x6a6e74, 0x9a9ea4, 0x7a7e84, 0x7a7068, 0x5a5048, 0xa8a8a0, 0x888880, 0x5a5e64, 0x3a3e44, 0x6a8090, 0x4a6070, 0x4a6880, 0x2a4860, 0xd8dce0, 0xc0c4c8),
		Water: [2]RGB{hexc(0x6a8090), hexc(0x2a4860)}, Plant: plScrap, PlantA: hexc(0x8a8e94), PlantB: hexc(0x4a4e54), Crystal: hexc(0x80c8ff), Ore: hexc(0x6a6e74), Fruit: hexc(0x60e0ff),
		Herd: anNerf, Game: anLizard, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},

	{Key: "p_bitates", Name: "에오진 깊은 단층", Cat: "행성 환경", Base: "oasis", Biome: bDesert, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0xd89a5a, 0xb87a40, 0xc88a4c, 0xa86a34, 0x8a6040, 0x6a4428, 0xe8aa68, 0xc88a4c, 0x7a5a3a, 0x5a3e26, 0xb89070, 0x987050, 0x9a7050, 0x6a4a30, 0xf0d8b8, 0xd8c098),
		Water: [2]RGB{hexc(0xa88868), hexc(0x6a4a30)}, Plant: plScrub, PlantA: hexc(0x9a8a58), PlantB: hexc(0x6a4a30), Crystal: hexc(0xff8030), Ore: hexc(0x7a5a40), Fruit: hexc(0xd07030),
		Herd: anVobogo, Game: anLizard, Beast: anWorm, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_naruvit", Name: "라쿠렌 남쪽 기슭", Cat: "행성 환경", Base: "rivers", Biome: bArid, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0x8a8a58, 0x6a6a40, 0x9a9060, 0x7a7048, 0x7a6a4a, 0x5a4a34, 0xb0a070, 0x908050, 0x5a6a3a, 0x3a4a28, 0x6a8a70, 0x4a6a50, 0x4a6a70, 0x2a4a50, 0xe0e0d0, 0xc8c8b8),
		Water: [2]RGB{hexc(0x6a8a70), hexc(0x2a4a50)}, Plant: plBroad, PlantA: hexc(0x6a7a3a), PlantB: hexc(0x5a4a34), Crystal: hexc(0x50ff60), Ore: hexc(0x6a6a5a), Fruit: hexc(0xa0c040),
		Herd: anNerf, Game: anLizard, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_simupa", Name: "나지르 서녘 여울", Cat: "행성 환경", Base: "riverdivide", Biome: bArid, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.", Lava: true,
		Pal:   pal(0x3a3438, 0x241e22, 0x4a3e40, 0x302628, 0x5a3a34, 0x3a2420, 0x4a4040, 0x302828, 0x2a2224, 0x181214, 0x7a3020, 0x4a1a10, 0xff9040, 0xff5010, 0x7a7276, 0x5a5256),
		Water: [2]RGB{hexc(0xff9a40), hexc(0x2a1210)}, Plant: plScrap, PlantA: hexc(0x4a3a3a), PlantB: hexc(0x2a2222), Crystal: hexc(0x70b0ff), Ore: hexc(0x4a3a3a), Fruit: hexc(0xa040a0),
		Herd: anLizard, Game: anLizard, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_zikafe", Name: "보렌 돌담 분수령", Cat: "행성 환경", Base: "yucatan", Biome: bTropical, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0x6a9a40, 0x4a7a2e, 0x8aa048, 0x6a8034, 0xa08850, 0x806838, 0xd8c080, 0xb8a060, 0x3a6a2a, 0x24501a, 0x5aa0a0, 0x3a8080, 0x3a88a8, 0x1a6080, 0xf4f0e0, 0xdcd8c8),
		Water: [2]RGB{hexc(0x5aa0a0), hexc(0x1a6080)}, Plant: plCrystalTree, PlantA: hexc(0x50a8c0), PlantB: hexc(0x8a7040), Crystal: hexc(0x60c8ff), Ore: hexc(0x9a8a60), Fruit: hexc(0xffd040),
		Herd: anSadasi, Game: anSadasi, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_veronad", Name: "이오드 점토 평원", Cat: "행성 환경", Base: "steppe", Biome: bSteppe, Desc: "넓은 공터와 좁은 접근로가 번갈아 나타납니다.",
		Pal:   pal(0xa89060, 0x887040, 0xb89a68, 0x987a48, 0x9a7a50, 0x7a5a38, 0xc8aa78, 0xa88a58, 0x6a6a3a, 0x4a4a28, 0x8a9080, 0x6a7060, 0x5a7080, 0x3a5060, 0xe8e0d0, 0xd0c8b8),
		Water: [2]RGB{hexc(0x8a9080), hexc(0x3a5060)}, Plant: plScrub, PlantA: hexc(0x8a8a48), PlantB: hexc(0x6a5034), Crystal: hexc(0x60b0ff), Ore: hexc(0x8a7050), Fruit: hexc(0xe0a040),
		Herd: anNerf, Game: anLizard, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "p_zurimad", Name: "티오라 풍절 고원", Cat: "행성 환경", Base: "highland", Biome: bTemperate, Desc: "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.",
		Pal:   pal(0x7a7a5a, 0x5a5a40, 0x8a8460, 0x6a6448, 0x7a6a50, 0x5a4a38, 0xa09878, 0x807858, 0x4a4a34, 0x343424, 0x6a7a70, 0x4a5a50, 0x4a5a68, 0x2a3a48, 0xe0e0d8, 0xc8c8c0),
		Water: [2]RGB{hexc(0x6a7a70), hexc(0x2a3a48)}, Plant: plConifer, PlantA: hexc(0x3a4a2a), PlantB: hexc(0x4a3a2a), Crystal: hexc(0x80c0ff), Ore: hexc(0x6a6a5a), Fruit: hexc(0xa06040),
		Herd: anKone, Game: anLizard, Beast: anDezive, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},

	{Key: "e_forge", Name: "나레움 풍절 고원", Cat: "행성 환경", Base: "riverdivide", Biome: bArid, Desc: "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.", Lava: true,
		Pal:   pal(0x5a5450, 0x3e3a36, 0x6a625a, 0x4a443e, 0x5a4a3e, 0x3e3228, 0x7a706a, 0x5a524c, 0x3a3634, 0x262422, 0x7a4a30, 0x4a2a1a, 0xffb050, 0xff6020, 0x9a948e, 0x7a746e),
		Water: [2]RGB{hexc(0xffb050), hexc(0x2a1a14)}, Plant: plScrap, PlantA: hexc(0x6a645e), PlantB: hexc(0x3a3634), Crystal: hexc(0x80c8ff), Ore: hexc(0x5a5048), Fruit: hexc(0xffa040),
		Herd: anKone, Game: anLizard, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_city", Name: "솔다리 조석 분지", Cat: "행성 환경", Base: "arena", Biome: bTemperate, Forest: 0.8, Desc: "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.",
		Pal:   pal(0x8a8c90, 0x6a6c70, 0x9a9ca0, 0x7a7c80, 0x7a7470, 0x5a5450, 0xaaa8a0, 0x8a8880, 0x5a5c60, 0x3a3c40, 0x6a8090, 0x4a6070, 0x4a6880, 0x2a4860, 0xdcdee0, 0xc4c6c8),
		Water: [2]RGB{hexc(0x6a8090), hexc(0x2a4860)}, Plant: plScrap, PlantA: hexc(0x8a8c90), PlantB: hexc(0x4a4c50), Crystal: hexc(0x80c8ff), Ore: hexc(0x6a6c70), Fruit: hexc(0x60e0ff),
		Herd: anNerf, Game: anLizard, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_ice", Name: "벨토라 빛고랑", Cat: "행성 환경", Base: "alpinelakes", Biome: bSnow, Desc: "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.",
		Pal:   pal(0xdce6ee, 0xbccad8, 0xccdae6, 0xacbcca, 0x8e9aa6, 0x6e7a86, 0xe4ecf2, 0xccd6e2, 0xacbcca, 0x8c9caa, 0xaccad8, 0x8cacc0, 0x7ab2d0, 0x4a82a8, 0xf6f8fc, 0xe2ecf4),
		Water: [2]RGB{hexc(0xaad2e2), hexc(0x5a92ba)}, Plant: plIce, PlantA: hexc(0xd0e4f0), PlantB: hexc(0x7a8a9a), Crystal: hexc(0x90e0ff), Ore: hexc(0x6a7280), Fruit: hexc(0x80c0ff),
		Herd: anTabobus, Game: anTabobus, Beast: anResobo, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_desert", Name: "코레쉬 깊은 단층", Cat: "행성 환경", Base: "atacama", Biome: bDesert, Desc: "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.",
		Pal:   pal(0xdcb47c, 0xbc945e, 0xcca46c, 0xac844e, 0xa47848, 0x84603a, 0xeccc94, 0xd4b07a, 0x9e7a52, 0x7e5a3a, 0xccb088, 0xac9068, 0x6a90a0, 0x4a7088, 0xecd8b8, 0xd4c098),
		Water: [2]RGB{hexc(0x7aa8b0), hexc(0x3a6880)}, Plant: plScrub, PlantA: hexc(0x8a8a50), PlantB: hexc(0x6a5034), Crystal: hexc(0x70b8ff), Ore: hexc(0x8a6a4a), Fruit: hexc(0xe08040),
		Herd: anVobogo, Game: anGupigi, Beast: anGisipo, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_agri", Name: "키오레 남쪽 기슭", Cat: "행성 환경", Base: "steppe", Biome: bTemperate, Forest: 0.8, Desc: "외곽에서 자원을 확보하고 중앙 지역의 통로를 연결할 수 있습니다.",
		Pal:   pal(0x8ab048, 0x6a9034, 0xb0b858, 0x909840, 0x9a7a48, 0x7a5a30, 0xd8c890, 0xb8a870, 0x4a7a2a, 0x34601c, 0x78b0a8, 0x5890a0, 0x4a90b8, 0x2a6898, 0xf0f0f0, 0xd8d8e0),
		Water: [2]RGB{hexc(0x68b8c0), hexc(0x2a70a8)}, Plant: plBroad, PlantA: hexc(0x5a9a38), PlantB: hexc(0x6a5038), Crystal: hexc(0x88c8ff), Ore: hexc(0x8a8a7a), Fruit: hexc(0xe04040),
		Herd: anKone, Game: anSadasi, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_temperate", Name: "데시란 서녘 여울", Cat: "행성 환경", Base: "rivers", Biome: bTemperate, Desc: "넓은 공터와 좁은 접근로가 번갈아 나타납니다.",
		Pal:   pal(0x5a9a40, 0x3e7a2c, 0x6aa248, 0x4e8234, 0x8a7a50, 0x6a5a38, 0xd0c090, 0xb0a070, 0x34601e, 0x204414, 0x6aa8a0, 0x4a8890, 0x3a88b0, 0x1a6090, 0xf0f0f0, 0xd8d8e0),
		Water: [2]RGB{hexc(0x60b0b8), hexc(0x1a6090)}, Plant: plBroad, PlantA: hexc(0x3e7a30), PlantB: hexc(0x6a4a30), Crystal: hexc(0x88c8ff), Ore: hexc(0x808078), Fruit: hexc(0xd04050),
		Herd: anNerf, Game: anSadasi, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_ocean", Name: "모헤르 돌담 분수령", Cat: "행성 환경", Base: "archipelago", Biome: bTropical, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0x7ab050, 0x5a9038, 0x8ab858, 0x6a9840, 0xb8a070, 0x988050, 0xe8d8a8, 0xc8b888, 0x4a8030, 0x346820, 0x60c0c0, 0x40a0b0, 0x2a80b0, 0x0a4a80, 0xf0f0f0, 0xd8d8e0),
		Water: [2]RGB{hexc(0x50c8c8), hexc(0x0a4a80)}, Plant: plPalm, PlantA: hexc(0x4a9a3a), PlantB: hexc(0x8a6a44), Crystal: hexc(0x80e8ff), Ore: hexc(0x8a8a80), Fruit: hexc(0xf0c040),
		Herd: anGedasu, Game: anLizard, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_hulk", Name: "타비스 점토 평원", Cat: "행성 환경", Base: "fortress", Biome: bTemperate, Forest: 0.8, Desc: "넓은 공터와 좁은 접근로가 번갈아 나타납니다.",
		Pal:   pal(0x5a5e66, 0x3e424a, 0x6a6e76, 0x4a4e56, 0x5a5048, 0x3e3630, 0x7a7a74, 0x5a5a54, 0x3a3e44, 0x262a30, 0x30343c, 0x1a1e24, 0x101418, 0x04060a, 0xa8acb4, 0x888c94),
		Water: [2]RGB{hexc(0x1a2028), hexc(0x04060a)}, Plant: plScrap, PlantA: hexc(0x6a6e76), PlantB: hexc(0x3a3e44), Crystal: hexc(0x60d0ff), Ore: hexc(0x5a5e66), Fruit: hexc(0x60ff90),
		Herd: anKone, Game: anLizard, Beast: anDezive, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_mining", Name: "세누아 풍절 고원", Cat: "행성 환경", Base: "goldrush", Biome: bArid, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0x8a7a6a, 0x6a5a4a, 0x9a8a78, 0x7a6a58, 0x7a6450, 0x5a4636, 0xa89880, 0x887860, 0x5a4e44, 0x3e342c, 0x7a8080, 0x5a6060, 0x4a6070, 0x2a4050, 0xd8d4d0, 0xc0bcb8),
		Water: [2]RGB{hexc(0x7a8080), hexc(0x2a4050)}, Plant: plScrub, PlantA: hexc(0x7a7a50), PlantB: hexc(0x5a4a3a), Crystal: hexc(0x70c0ff), Ore: hexc(0x8a6a50), Fruit: hexc(0xc08040),
		Herd: anKone, Game: anLizard, Beast: anDezive, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_ruins", Name: "타르센 조석 분지", Cat: "행성 환경", Base: "acropolis", Biome: bArid, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0xb8a07a, 0x98805a, 0xc8b088, 0xa89068, 0x9a8460, 0x7a6440, 0xd8c098, 0xb8a078, 0x7a6a4a, 0x5a4a30, 0x8aa098, 0x6a8078, 0x4a7080, 0x2a5060, 0xe8e0d0, 0xd0c8b8),
		Water: [2]RGB{hexc(0x8aa098), hexc(0x2a5060)}, Plant: plScrub, PlantA: hexc(0x8a8a58), PlantB: hexc(0x6a5a40), Crystal: hexc(0x60ff9a), Ore: hexc(0x9a8a6a), Fruit: hexc(0xd09040),
		Herd: anNerf, Game: anLizard, Beast: anGisipo, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_senike", Name: "루보르 빛고랑", Cat: "행성 환경", Base: "hillfort", Biome: bArid, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0x5a4a5e, 0x3e3044, 0x6a5a6e, 0x4a3e52, 0x5a4458, 0x3e2c3e, 0x7a6a7a, 0x5a4a5a, 0x3a2e3e, 0x261e2a, 0x6a4a7a, 0x4a2e5a, 0x8a4ab0, 0x3a1a5a, 0xc8b8d0, 0xa898b0),
		Water: [2]RGB{hexc(0xa060d0), hexc(0x20103a)}, Lava: true, Plant: plCrystalTree, PlantA: hexc(0x9a50c0), PlantB: hexc(0x3a2e3e), Crystal: hexc(0xc080ff), Ore: hexc(0x5a4a5e), Fruit: hexc(0xd040a0),
		Herd: anKone, Game: anLizard, Beast: anGisipo, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_zikikar", Name: "밀다움 깊은 단층", Cat: "행성 환경", Base: "mirata", Biome: bTropical, Forest: 0.6, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0x5a9a44, 0x3e7a30, 0x6aa84c, 0x4e8838, 0x8a6a44, 0x6a4a2e, 0xc0a878, 0xa08858, 0x30601e, 0x1e4412, 0x5aa090, 0x3a8070, 0x3a90a0, 0x1a6878, 0xf0f0e8, 0xd8d8d0),
		Water: [2]RGB{hexc(0x5aa090), hexc(0x1a6878)}, Plant: plGiant, PlantA: hexc(0x4a9a3a), PlantB: hexc(0x8a6a44), Crystal: hexc(0x90ffd0), Ore: hexc(0x7a7058), Fruit: hexc(0xffd060),
		Herd: anGedasu, Game: anSadasi, Beast: anGisipo, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
	{Key: "e_jungle", Name: "에오진 남쪽 기슭", Cat: "행성 환경", Base: "yucatan", Biome: bTropical, Forest: 0.62, Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.",
		Pal:   pal(0x4a8e34, 0x2e6e20, 0x5a9e3c, 0x3a7e28, 0x8a6a40, 0x6a4a28, 0xc8b078, 0xa89058, 0x2a5818, 0x1a400e, 0x5a9e88, 0x3a7e70, 0x3a8e98, 0x1a6478, 0xf0f0e8, 0xd8d8d0),
		Water: [2]RGB{hexc(0x5aa898), hexc(0x1a6478)}, Plant: plJungle, PlantA: hexc(0x2a7e2a), PlantB: hexc(0x5a4028), Crystal: hexc(0x80e0ff), Ore: hexc(0x7a7058), Fruit: hexc(0xf0a020),
		Herd: anNerf, Game: anSadasi, Beast: anLizard, HerdName: "둥근뿔 가축", GameName: "들갈기 초식수", BeastName: "돌턱 포식수", PlantName: "세잎 줄기"},
}

var sfPlanetHooks []func() []*Planet

var (
	sfPlanetByKey = map[string]*Planet{}
	curPlanet     *Planet
)

func init() {
	mapDefs = append(mapDefs, sfCityMaps()...)
	sfPlanets = append(sfPlanets, sfMorePlanets()...)
	sfPlanets = append(sfPlanets, sfFfrPlanets()...)
	for _, fn := range sfPlanetHooks {
		sfPlanets = append(sfPlanets, fn()...)
	}
	for k, v := range sfMoreFX {
		planetFXs[k] = v
	}
	for k, v := range sfFfrFX {
		planetFXs[k] = v
	}
	sfPlanets = append(sfPlanets, skirmishPlanets(sfPlanets)...)
	for _, p := range sfPlanets {
		if p.Cat == "도시 행성" {
			p.Cat = "원정 연합 행성"
		}
		sfPlanetByKey[p.Key] = p
		base := mapDefOf(p.Base)
		d := *base
		d.Key, d.Name, d.Cat, d.Desc = p.Key, p.Name, p.Cat, p.Desc
		d.Biome = p.Biome
		if p.Forest != 0 {
			d.Forest = p.Forest
		}
		d.Mask = nil
		mapDefs = append(mapDefs, d)
	}
	mapDefs = append(mapDefs, MapDef{Key: "p_random", Name: "무작위 행성", Cat: "행성 환경", Desc: "산등성이가 엄폐물을 제공하며 골짜기에서 자원을 모을 수 있습니다.", Biome: bTemperate})
	if sfOnly {
		mapCats = []string{"성간 조약 행성", "다른 행성", "원정 연합 행성", "독립 전구 행성", "원거리 개척지", "근대 전구 지구", "행성 환경"}
		mapTypes = mapTypes[:0]
		for _, d := range mapDefs {
			if indexOf(mapCats, d.Cat) >= 0 {
				mapTypes = append(mapTypes, MapType{d.Key, d.Name})
			}
		}
		sfDefaultMap = "p_pakobar"
	}
}

func sfResolvePlanet(k string, r *rand.Rand) string {
	if k != "p_random" {
		return k
	}
	var pool []string
	for _, p := range sfPlanets {
		if p.Cat == "성간 조약 행성" {
			pool = append(pool, p.Key)
		}
	}
	return pool[r.Intn(len(pool))]
}

func setPlanet(kind string) { curPlanet = sfPlanetByKey[kind] }

func sfThemeUniforms(u map[string]any, g *Game) {
	p := curPlanet
	if p == nil {
		u["Theme"], u["Lava"], u["Void"] = float32(0), float32(0), float32(0)
		u["TP"] = make([]float32, 54)
		u["Detail"], u["Clouds"] = float32(0), float32(0)
		return
	}
	fx := planetFXs[p.Key]
	u["Detail"], u["Clouds"] = float32(fx.Detail), float32(fx.Clouds)
	tp := make([]float32, 54)
	for i := 0; i < 8; i++ {
		for j := 0; j < 2; j++ {
			c := p.Pal[i][j]
			tp[i*6+j*3], tp[i*6+j*3+1], tp[i*6+j*3+2] = float32(c.R), float32(c.G), float32(c.B)
		}
	}
	w0, w1 := p.Water[0], p.Water[1]
	tp[36], tp[37], tp[38] = float32(w0.R), float32(w0.G), float32(w0.B)
	tp[48], tp[49], tp[50] = float32(w1.R), float32(w1.G), float32(w1.B)
	if p.Void {

		tp[39], tp[40], tp[41] = float32(p.Lights.R), float32(p.Lights.G), float32(p.Lights.B)
	}
	u["Void"] = float32(ternF(p.Void, 1, 0))
	u["Theme"] = float32(1)
	u["Lava"] = float32(ternF(p.Lava, 1, 0))
	u["TP"] = tp
}

func sfTerrainMini(t Terrain) RGB {
	p := curPlanet
	if p == nil {
		return terrainMini[t]
	}
	if t == TWater {
		return p.Water[1].Mix(p.Water[0], 0.4)
	}
	return p.Pal[t][0].Mix(p.Pal[t][1], 0.5)
}

func sfNatName(k NatKind) string {
	p := curPlanet
	if p == nil {
		return natNames[k]
	}
	switch k {
	case NTree:
		return p.PlantName + "(섬유)"
	case NGold:
		return "에테르 수정"
	case NStone:
		return "광석 광맥"
	case NBerry:
		return "과일 덤불"
	case NSheep:
		return p.HerdName
	case NDeer:
		return p.GameName
	case NBoar:
		return p.BeastName
	case NRelic:
		return "길찾기 유물"
	}
	return natNames[k]
}

func sfNatMesh(k NatKind, v int) *Mesh {
	p := curPlanet
	if p == nil {
		return nil
	}
	switch k {
	case NGold:
		return sfCrystalMesh(p.Crystal, p.Ore, v)
	case NStone:
		return sfOreMesh(p.Ore, v)
	case NBerry:
		return sfFruitMesh(p, v)
	case NSheep:
		return sfAnimalMesh(p.Herd, v, false)
	case NDeer:
		return sfAnimalMesh(p.Game, v, false)
	case NBoar:
		return sfAnimalMesh(p.Beast, v, true)
	case NRelic:
		m := NewMesh()
		m.SetMat(MatMetal)
		m.Begin(1)
		m.Pyramid(-0.12, -0.12, 0.12, 0.12, 0, 0.1, hexc(0x8a7a50))
		m.Glow(hexc(0x60c0ff), v3(-0.08, 0, 0.12), v3(0, -0.08, 0.12), v3(0.08, 0, 0.12), v3(0, 0.08, 0.12))
		m.Sphere(0, 0, 0.28, 0.12, 8, hexc(0xd8c070))
		return m
	}
	return nil
}

func sfTreeMesh(v int) *Mesh {
	p := curPlanet
	if p == nil {
		return nil
	}
	if pesoselSkirmish(p.Key) {
		m := NewMesh()
		m.ZBuf = true
		m.Cone(0, 0, 0, .43, .20, 6, p.Crystal)
		m.Cone(.17, .09, 0, .19, .10, 5, p.Crystal.Scale(.8))
		return m
	}
	return sfPlantMesh(p.Plant, p.PlantA, p.PlantB, v)
}

func sfPlantMesh(kind int, a, b RGB, v int) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	shape := (kind%5 + 5) % 5
	s := .86 + float64(v%4)*.048
	stem := b.Mix(hexc(0x655343), .48)
	h := 1.16 * s
	if shape == 2 {
		h *= .60
	}
	m.Rod(v3(0, 0, 0), v3(.03, -.04, h), .11, .039, 8, stem)
	for i := 0; i < 5; i++ {
		ang := float64(i)*2.399 + float64(v%5)*.13
		start := v3(.025, -.025, h*(.31+.10*float64(i)))
		reach := .32 - .035*float64(i)
		end := v3(reach*math.Cos(ang), reach*math.Sin(ang), start.Z+.28)
		m.Rod(start, end, .045, .018, 6, stem)
		col := a.Mix(b, .08*float64(i))
		switch shape {
		case 0:
			m.Cone(end.X, end.Y, end.Z-.12, .43, .24, 7, col)
		case 1, 3:
			m.Ellipsoid(v3(end.X-.14, end.Y-.08, end.Z), v3(end.X+.12, end.Y+.08, end.Z+.17), .15, 8, col)
		case 2:
			m.Sphere(end.X, end.Y, end.Z, .16, 7, col)
		case 4:
			tip := end.Add(v3(.16*math.Cos(ang), .16*math.Sin(ang), .20))
			m.Rod(end, tip, .095, .008, 5, col)
		}
	}
	return m
}
func sfCrystalMesh(col, rock RGB, v int) *Mesh {
	m := NewMesh()
	m.Edges = true
	m.SetMat(MatRock)
	m.Begin(1)
	for i := 0; i < 4; i++ {
		a := float64(i)*1.6 + float64(v)
		m.rock(math.Cos(a)*0.2, math.Sin(a)*0.2, 0, 0.16, 0.12, a, 6, rock.Scale(0.85), i+v)
	}
	m.SetMat(MatFlat)
	m.Begin(2)
	for i := 0; i < 7; i++ {
		a := float64(i)*0.9 + float64(v)*0.5
		d := 0.05 + 0.1*float64(i%3)
		b := v3(math.Cos(a)*d, math.Sin(a)*d, 0.02)
		tip := b.Add(v3(math.Cos(a)*0.12, math.Sin(a)*0.12, 0.3+0.12*float64((i+v)%3)))
		c := col.Scale(0.85 + 0.15*float64(i%2))
		m.Prism(0, 0, 0, 0, 0, 6, c)
		m.Rod(b, tip, 0.06, 0.012, 6, c)
		m.cur.F[len(m.cur.F)-1].Glow = i%2 == 0
	}
	return m
}

func sfOreMesh(col RGB, v int) *Mesh {
	m := NewMesh()
	m.Edges = true
	m.SetMat(MatRock)
	for i := 0; i < 6; i++ {
		a := float64(i)*1.1 + float64(v)
		d := 0.12 + 0.16*float64(i%3)/2
		m.Begin(1)
		m.rock(math.Cos(a)*d, math.Sin(a)*d, 0, 0.17-0.02*float64(i%3), 0.22+0.08*float64((i+v)%3), a, 6, col.Scale(0.85+0.08*float64(i%3)), i+v)
	}
	m.SetMat(MatMetal)
	m.Begin(2)
	for i := 0; i < 4; i++ {
		a := float64(i)*1.7 + float64(v)
		p := v3(math.Cos(a)*0.15, math.Sin(a)*0.15, 0.18)
		m.Box(p.X-0.04, p.Y-0.03, p.Z, p.X+0.04, p.Y+0.03, p.Z+0.06, hexc(0xb8b0a0), hexc(0xd8d0c0))
	}
	return m
}

func sfFruitMesh(p *Planet, v int) *Mesh {
	m := NewMesh()
	m.SetMat(MatLeaf)
	m.Begin(1)
	for i := 0; i < 4; i++ {
		a := float64(i)*1.5 + float64(v)
		m.Sphere(math.Cos(a)*0.14, math.Sin(a)*0.14, 0.18, 0.18, 8, p.PlantA.Scale(0.9+0.08*float64(i%2)))
	}
	m.SetMat(MatFlat)
	m.Begin(2)
	for i := 0; i < 9; i++ {
		a := float64(i)*0.8 + float64(v)
		d := 0.12 + 0.08*float64(i%3)
		m.Sphere(math.Cos(a)*d, math.Sin(a)*d, 0.22+0.08*float64(i%2), 0.04, 6, p.Fruit)
	}
	return m
}

func sfAnimalMesh(kind, v int, beast bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	coat := hexc(0x878266)
	if curPlanet != nil && curPlanet.Fauna != (RGB{}) {
		coat = curPlanet.Fauna
	}
	belly := coat.Mix(hexc(0xebdec7), .34)
	hoof := coat.Scale(.52)
	length := .42 + .035*float64((kind+v)%4)
	height := .47
	if beast {
		height = .41
		length += .07
		coat = coat.Scale(.84)
	}
	m.Ellipsoid(v3(-length, 0, height), v3(length*.70, 0, height+.04), .20, 9, coat)
	m.Ellipsoid(v3(length*.53, 0, height+.09), v3(length*.94, 0, height+.34), .11, 8, belly)
	m.Ellipsoid(v3(length*.89, 0, height+.31), v3(length*1.32, 0, height+.29), .095, 8, coat)
	for _, d := range []float64{-1, 1} {
		m.Sphere(length*1.11, d*.073, height+.335, .017, 5, hoof)
		for _, x := range []float64{-length * .64, length * .43} {
			foot := v3(x+.023*d, d*.13, .041)
			m.Rod(v3(x, d*.11, height), v3(x-.05, d*.125, .23), .055, .043, 7, coat)
			m.Rod(v3(x-.05, d*.125, .23), foot, .043, .029, 6, belly)
			m.Sphere(foot.X, foot.Y, .035, .04, 6, hoof)
		}
		if !beast {
			m.Rod(v3(length*.94, d*.066, height+.38), v3(length*.79, d*.12, height+.51), .029, .009, 6, belly)
		}
	}
	m.Rod(v3(-length, 0, height), v3(-length-.20, .045, height-.12), .051, .013, 7, coat)
	return m
}

var pidxCache struct {
	p *Planet
	i int
}

func sfPlanetIdx() int {
	if pidxCache.p == curPlanet && curPlanet != nil {
		return pidxCache.i
	}
	for i, p := range sfPlanets {
		if p == curPlanet {
			pidxCache.p, pidxCache.i = p, i+1
			return i + 1
		}
	}
	return 0
}
