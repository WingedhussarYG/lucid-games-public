package main

// 건축 양식(아트 세트). 문명마다 하나가 정해지고 건물·유닛 외형이 이를 따른다.

type RoofKind int

const (
	RoofGable    RoofKind = iota // 가파른 맞배(서·중부 유럽)
	RoofNordic                   // 매우 가파른 목조 맞배 + 용머리 장식
	RoofTerra                    // 낮은 테라코타 우진각(지중해·로마)
	RoofFlat                     // 평지붕 + 난간(중동)
	RoofMud                      // 진흙 평지붕 + 토론 막대(사헬)
	RoofCurved                   // 처마가 들린 기와(동아시아)
	RoofTiered                   // 여러 겹 가파른 지붕(동남아시아)
	RoofChhatri                  // 평지붕 + 작은 정자 돔(남아시아)
	RoofTent                     // 천막·유르트(초원)
	RoofOnion                    // 맞배 + 양파 돔(동유럽)
	RoofConeDome                 // 원뿔 돔(캅카스)
	RoofStepped                  // 계단식 석조(메소아메리카)
	RoofThatch                   // 원뿔 초가(안데스·남미)
)

type HelmKind int

const (
	HelmNone HelmKind = iota
	HelmKettle
	HelmNasal
	HelmGreat
	HelmTurban
	HelmKabuto
	HelmFeather
	HelmConical
	HelmFur
	HelmCap
	HelmRoman
	HelmStraw
	HelmMorion    // 모리온(에스파냐·포르투갈)
	HelmSallet    // 살레(부르고뉴)
	HelmKolpak    // 털 칼팍과 깃털(마자르)
	HelmShishak   // 뾰족 투구 + 사슬 드림(튀르크·페르시아·쿠만)
	HelmGat       // 갓(고려 주민)
	HelmSpangen   // 스팡겐헬름(고트)
	HelmBarbute   // 바르부타(이탈리아)
	HelmSpectacle // 안경 투구(데인)
	HelmTassel    // 붉은 술 달린 투구(중국 계열)
)

type ArtStyle struct {
	Key, Name  string
	Wall       RGB // 초기(나무·흙) 벽
	Stone      RGB // 연맹기 이후 석조 벽
	Wood       RGB
	Roof       RGB
	Roof2      RGB
	Trim       RGB
	Win        RGB
	RoofK      RoofKind
	Pitch      float64
	Skin       RGB
	Cloth      RGB
	Pants      RGB
	Helm       HelmKind
	Metal      RGB
	Tree       int // 0 활엽, 1 침엽, 2 야자, 3 대나무
	RoundTower bool
	WallM      Mat // 초기 벽 재질
	StoneM     Mat // 석조 벽 재질
	RoofM      Mat // 지붕 재질
	Civ        string
	Feat       uint64  // 문명별 건축 특징(archdetail.go)
	Upturn     float64 // 처마 끝 들림 정도
	Accent     RGB     // 덧창·타일 띠 등 강조색
	ShieldK    int     // 보병 방패 모양(0 기본)
	Age        int     // 건물 모형의 시대(ageStyle)
	House      int     // 문명 고유 집 모양(civdesign.go)
	Cap        int     // 탑 지붕 모양
	Keep       int     // 성 본성 모양
	Emblem     int     // 방패 문장
	EmCol      RGB     // 문장 색
	Tunic      RGB     // 옷 강조색(띠·장식)
	VilHat     int     // 주민 모자(HelmKind+1)
	Sail       RGB     // 돛 바탕색(civlook.go, 0이면 배 양식 기본)
	SailEm     int     // 돛 무늬(civlook.go)
	Band       RGB     // 선체 칠한 띠
	base       *ArtStyle
}

var styles = map[string]*ArtStyle{
	"west": {Key: "west", WallM: MatPlaster, StoneM: MatStone, RoofM: MatTile, Name: "서유럽", Wall: hexc(0xd8c9a8), Stone: hexc(0xb9b2a4), Wood: hexc(0x6b4a2b),
		Roof: hexc(0x7a3b2a), Roof2: hexc(0x5d5d66), Trim: hexc(0x5a3d22), Win: hexc(0x2a2522),
		RoofK: RoofGable, Pitch: 1.0, Skin: hexc(0xe3b896), Cloth: hexc(0x6d5a3c), Pants: hexc(0x4a4038),
		Helm: HelmKettle, Metal: hexc(0xa6aab0), Tree: 0, RoundTower: true},
	"central": {Key: "central", WallM: MatPlaster, StoneM: MatStone, RoofM: MatTile, Name: "중부 유럽", Wall: hexc(0xe2d6b8), Stone: hexc(0xa8a196), Wood: hexc(0x5e3e22),
		Roof: hexc(0x8a3a28), Roof2: hexc(0x4f5761), Trim: hexc(0x3f2a18), Win: hexc(0x2a2522),
		RoofK: RoofGable, Pitch: 1.25, Skin: hexc(0xe6bc9a), Cloth: hexc(0x5b5f3a), Pants: hexc(0x3e3a33),
		Helm: HelmGreat, Metal: hexc(0x9ea3aa), Tree: 1, RoundTower: false},
	"nordic": {Key: "nordic", WallM: MatLog, StoneM: MatStone, RoofM: MatSlate, Name: "북유럽", Wall: hexc(0x8a5e3a), Stone: hexc(0x9c968a), Wood: hexc(0x5a3a20),
		Roof: hexc(0x3e2a1c), Roof2: hexc(0x4a5a3a), Trim: hexc(0x2e1d10), Win: hexc(0x1e1814),
		RoofK: RoofNordic, Pitch: 1.5, Skin: hexc(0xebc4a4), Cloth: hexc(0x6b6046), Pants: hexc(0x463b2c),
		Helm: HelmNasal, Metal: hexc(0x9a9fa6), Tree: 1, RoundTower: false},
	"easteu": {Key: "easteu", WallM: MatLog, StoneM: MatPlaster, RoofM: MatSlate, Name: "동유럽", Wall: hexc(0xa7764a), Stone: hexc(0xd9d2c2), Wood: hexc(0x6a4425),
		Roof: hexc(0x4b5a3a), Roof2: hexc(0x3b7a5a), Trim: hexc(0x4a2c16), Win: hexc(0x251d17),
		RoofK: RoofOnion, Pitch: 1.2, Skin: hexc(0xe6bf9e), Cloth: hexc(0x7a3a30), Pants: hexc(0x3e3530),
		Helm: HelmConical, Metal: hexc(0xa0a4aa), Tree: 1, RoundTower: true},
	"med": {Key: "med", WallM: MatPlaster, StoneM: MatCut, RoofM: MatTile, Name: "지중해", Wall: hexc(0xeee3cc), Stone: hexc(0xe2d6bc), Wood: hexc(0x7a5636),
		Roof: hexc(0xb5582f), Roof2: hexc(0x9c4a2a), Trim: hexc(0x8a6a48), Win: hexc(0x2b2420),
		RoofK: RoofTerra, Pitch: 0.55, Skin: hexc(0xd9a882), Cloth: hexc(0x8a7a5a), Pants: hexc(0x4d4236),
		Helm: HelmKettle, Metal: hexc(0xb0b2b4), Tree: 0, RoundTower: false},
	"roman": {Key: "roman", WallM: MatMarble, StoneM: MatMarble, RoofM: MatTile, Name: "로마", Wall: hexc(0xf1e8d6), Stone: hexc(0xefe6d2), Wood: hexc(0x7a5636),
		Roof: hexc(0xb9603a), Roof2: hexc(0xa04f30), Trim: hexc(0xc9b48c), Win: hexc(0x2b2420),
		RoofK: RoofTerra, Pitch: 0.5, Skin: hexc(0xd9a882), Cloth: hexc(0x9a2a24), Pants: hexc(0x6a4a30),
		Helm: HelmRoman, Metal: hexc(0xc2a464), Tree: 0, RoundTower: false},
	"caucasus": {Key: "caucasus", WallM: MatCut, StoneM: MatCut, RoofM: MatSlate, Name: "캅카스", Wall: hexc(0xc79c78), Stone: hexc(0xd2a984), Wood: hexc(0x6a4a2e),
		Roof: hexc(0x8f6a52), Roof2: hexc(0x7a5a44), Trim: hexc(0x6a4630), Win: hexc(0x2a2018),
		RoofK: RoofConeDome, Pitch: 0.9, Skin: hexc(0xdcaa86), Cloth: hexc(0x6a3a3a), Pants: hexc(0x3a3030),
		Helm: HelmConical, Metal: hexc(0xa8a8ac), Tree: 0, RoundTower: true},
	"mideast": {Key: "mideast", WallM: MatMud, StoneM: MatCut, RoofM: MatPlaster, Name: "중동", Wall: hexc(0xe0c896), Stone: hexc(0xe6d2a6), Wood: hexc(0x7a5a38),
		Roof: hexc(0xd9c08a), Roof2: hexc(0x2f8f8a), Trim: hexc(0xa88550), Win: hexc(0x2b2218),
		RoofK: RoofFlat, Pitch: 0.4, Skin: hexc(0xc99872), Cloth: hexc(0xd8d0bc), Pants: hexc(0x6a5a44),
		Helm: HelmTurban, Metal: hexc(0xb4b0a6), Tree: 2, RoundTower: true},
	"africa": {Key: "africa", WallM: MatMud, StoneM: MatMud, RoofM: MatMud, Name: "아프리카", Wall: hexc(0xb07a4a), Stone: hexc(0xa8724a), Wood: hexc(0x5a3a22),
		Roof: hexc(0xa06a3e), Roof2: hexc(0xc89a5a), Trim: hexc(0x4a2e1a), Win: hexc(0x23170e),
		RoofK: RoofMud, Pitch: 0.5, Skin: hexc(0x6a4430), Cloth: hexc(0xd8b04a), Pants: hexc(0x6a3a22),
		Helm: HelmCap, Metal: hexc(0xa09a8a), Tree: 2, RoundTower: false},
	"steppe": {Key: "steppe", WallM: MatCloth, StoneM: MatStone, RoofM: MatCloth, Name: "초원", Wall: hexc(0xe8e0cc), Stone: hexc(0x9aa6b0), Wood: hexc(0x7a5634),
		Roof: hexc(0xd8ccb0), Roof2: hexc(0x3a7aa8), Trim: hexc(0xa83a2a), Win: hexc(0x2a2018),
		RoofK: RoofTent, Pitch: 0.7, Skin: hexc(0xd8aa80), Cloth: hexc(0x3a5a8a), Pants: hexc(0x4a3a2a),
		Helm: HelmFur, Metal: hexc(0xa8a49a), Tree: 1, RoundTower: true},
	"eastasia": {Key: "eastasia", WallM: MatPlaster, StoneM: MatStone, RoofM: MatTile, Name: "동아시아", Wall: hexc(0xe6dccb), Stone: hexc(0xc9c2b6), Wood: hexc(0x9a3324),
		Roof: hexc(0x4a5560), Roof2: hexc(0x2e6a5a), Trim: hexc(0xa8342a), Win: hexc(0x2a1e1a),
		RoofK: RoofCurved, Pitch: 0.75, Skin: hexc(0xe6c29a), Cloth: hexc(0x4a5a7a), Pants: hexc(0x3a3a40),
		Helm: HelmKabuto, Metal: hexc(0x8a8a8a), Tree: 1, RoundTower: false},
	"seasia": {Key: "seasia", WallM: MatPlank, StoneM: MatCut, RoofM: MatTile, Name: "동남아시아", Wall: hexc(0xc9a878), Stone: hexc(0xb8a07a), Wood: hexc(0x6a4024),
		Roof: hexc(0x8a3a24), Roof2: hexc(0xc9a040), Trim: hexc(0xc99a3a), Win: hexc(0x2a1a10),
		RoofK: RoofTiered, Pitch: 1.3, Skin: hexc(0xc4926a), Cloth: hexc(0xb07a2a), Pants: hexc(0x5a3a24),
		Helm: HelmConical, Metal: hexc(0xb09a5a), Tree: 2, RoundTower: false},
	"southasia": {Key: "southasia", WallM: MatCut, StoneM: MatCut, RoofM: MatPlaster, Name: "남아시아", Wall: hexc(0xc87a54), Stone: hexc(0xd4885e), Wood: hexc(0x6a3e24),
		Roof: hexc(0xe8dcc4), Roof2: hexc(0xd9b44a), Trim: hexc(0xf0e6d0), Win: hexc(0x2a1a14),
		RoofK: RoofChhatri, Pitch: 0.5, Skin: hexc(0xa8724e), Cloth: hexc(0xe8e0d0), Pants: hexc(0xc8a040),
		Helm: HelmTurban, Metal: hexc(0xb4aa8a), Tree: 2, RoundTower: true},
	"meso": {Key: "meso", WallM: MatPlaster, StoneM: MatStone, RoofM: MatPlaster, Name: "메소아메리카", Wall: hexc(0xd8ccb0), Stone: hexc(0xc8bca0), Wood: hexc(0x6a4a2a),
		Roof: hexc(0xc9a86a), Roof2: hexc(0x2f8a7a), Trim: hexc(0xb8442a), Win: hexc(0x221a12),
		RoofK: RoofStepped, Pitch: 0.6, Skin: hexc(0xb07a50), Cloth: hexc(0xe8e0c8), Pants: hexc(0xb8442a),
		Helm: HelmFeather, Metal: hexc(0x8a8a7a), Tree: 2, RoundTower: false},
	"andes": {Key: "andes", WallM: MatStone, StoneM: MatStone, RoofM: MatThatch, Name: "안데스·남미", Wall: hexc(0xa89a84), Stone: hexc(0x9c9282), Wood: hexc(0x6a4a2a),
		Roof: hexc(0xc8a456), Roof2: hexc(0xa8843e), Trim: hexc(0x9a3a2a), Win: hexc(0x221a12),
		RoofK: RoofThatch, Pitch: 1.0, Skin: hexc(0xa8704a), Cloth: hexc(0xc84a2a), Pants: hexc(0x3a4a8a),
		Helm: HelmFeather, Metal: hexc(0x9a9a8a), Tree: 2, RoundTower: true},
}

// 플레이어 색(파랑, 빨강, 초록, 노랑, 청록, 보라, 회색, 주황)
var playerColors = []RGB{
	hexc(0x2f5fd8), hexc(0xd82f2f), hexc(0x3aa83a), hexc(0xe8d02a),
	hexc(0x2ac0c8), hexc(0x9a3ad0), hexc(0x8a8a8a), hexc(0xf08a2a),
}

var playerColorNames = []string{"파랑", "빨강", "초록", "노랑", "청록", "보라", "회색", "주황"}

func wallM(st *ArtStyle, age int) Mat {
	if age >= 2 {
		if age >= 3 && st.StoneM == MatStone {
			return MatCut
		}
		return st.StoneM
	}
	return st.WallM
}
