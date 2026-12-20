package main

import "math"

// 고대 문명의 건축·유닛·배 양식.
//   이집트: 흙벽돌 집과 평지붕, 바깥으로 휜 코니스, 탑문(필론) 신전, 파피루스 다발 모양 배.
//   헬라스(그리스·마케도니아): 회벽 집과 기와 지붕, 대리석 기둥과 박공, 삼단노선(충각·눈·뒤로 휜 고물).
//   메소포타미아: 흙벽돌 안뜰 집, 계단 흉벽, 바빌론의 푸른 유약 벽돌 띠, 지구라트.
//   아나톨리아(히타이트): 거석 기단 위 흙벽돌, 계단 흉벽, 사자문. 허리가 잘록한 방패.
//   레반트(페니키아·카르타고·팔미라): 삼나무와 회벽, 이집트풍 코니스, 말머리 뱃머리와 방패 줄.
//   미노아: 붉은 기둥(아래가 가는), 성스러운 뿔, 8자 방패.
//   고대 페르시아: 가는 기둥 홀(황소 머리 기둥머리), 계단 흉벽, 불의 제단.
//   고대 동아시아(상·고조선): 다진 흙벽과 초가 우진각, 움집.
//   야마토: 움집과 높은 마루 창고, 지기·가쓰오기를 얹은 맞배, 하니와 배.
//   동선(락비엣): 기둥 위 마루와 양끝이 솟은 안장 지붕, 새머리 배, 청동북.
//   고대 인도(푸루): 나무·벽돌 집과 차이티야(둥근 볼트) 지붕, 스투파.
//   트라키아: 회벽 초가집, 둥근 고분.

const (
	FCavetto    uint64 = 1 << (40 + iota) // 바깥으로 휜 코니스(이집트·페니키아)
	FStepMerlon                           // 계단 흉벽(메소포타미아·페르시아·히타이트)
	FHornsCons                            // 성스러운 뿔(미노아)
	FChigi                                // 지기·가쓰오기(야마토)
	FColumns                              // 앞 기둥 회랑(페르시아·미노아·팔미라)
	FGlazed                               // 푸른 유약 벽돌 띠(바빌로니아·아케메네스)
	FLintel                               // 아치 없이 기둥과 인방만 쓰는 개구부
)

// 고대 투구·머리쓰개
const (
	HelmCorinth   HelmKind = iota + HelmTassel + 1 // 코린트 투구(얼굴을 덮는 청동, 말총 볏)
	HelmNemes                                      // 이집트 머릿수건(줄무늬)
	HelmPhrygian                                   // 프리기아·트라키아 투구(앞으로 휜 꼭대기)
	HelmHood                                       // 페르시아 두건(바실리크)
	HelmPilos                                      // 필로스(원뿔 청동 모자)
	HelmMabizashi                                  // 야마토 차양 투구
	HelmPlume                                      // 동선 깃털 관
	HelmShang                                      // 둥근 청동 투구(상·수메르)
	HelmCrest                                      // 볏 달린 원뿔 투구(히타이트)
	HelmBoar                                       // 멧돼지 엄니 투구(미노아·미케네)
)

// 고대 지붕: 돔 없는 평지붕(흉벽·코니스 장식은 특징 비트로)
const RoofPlain = RoofThatch + 1

// 고대 집 모양
const (
	hPitHouse   = 100 + iota // 움집 → 높은 마루 집(야마토·고조선·상)
	hEgyptHouse              // 이집트: 옥상 테라스와 바람 구멍(말카프)이 있는 흙벽돌 집
)

var ancientArt = map[string]bool{"egypt": true, "hellenic": true, "mesopotamia": true, "anatolia_anc": true, "levant_anc": true,
	"minoan": true, "persia_anc": true, "eastasia_anc": true, "yamato": true, "dongson": true, "india_anc": true, "thrace": true}

func isAncientArt(st *ArtStyle) bool { return ancientArt[st.Key] }

var ancStyles = map[string]*ArtStyle{
	"egypt": {Key: "egypt", WallM: MatMud, StoneM: MatCut, RoofM: MatMud, Name: "고대 이집트", Wall: hexc(0xd8c09a), Stone: hexc(0xe2d2aa), Wood: hexc(0x7a5a38),
		Roof: hexc(0xd2b98a), Roof2: hexc(0x2a6ab0), Trim: hexc(0x8a6a3a), Win: hexc(0x2a2018),
		RoofK: RoofPlain, Pitch: 0.4, Skin: hexc(0xb07a50), Cloth: hexc(0xf0ece0), Pants: hexc(0xe8e0c8),
		Helm: HelmNemes, Metal: hexc(0xc8a060), Tree: 2},
	"hellenic": {Key: "hellenic", WallM: MatPlaster, StoneM: MatMarble, RoofM: MatTile, Name: "헬라스", Wall: hexc(0xece4d0), Stone: hexc(0xf0eadc), Wood: hexc(0x7a5636),
		Roof: hexc(0xb4583a), Roof2: hexc(0x2a5a8a), Trim: hexc(0xa83a2a), Win: hexc(0x2b2420),
		RoofK: RoofTerra, Pitch: 0.5, Skin: hexc(0xd9a882), Cloth: hexc(0xb03a2a), Pants: hexc(0x6a4a30),
		Helm: HelmCorinth, Metal: hexc(0xc8a464), Tree: 0},
	"mesopotamia": {Key: "mesopotamia", WallM: MatMud, StoneM: MatBrick, RoofM: MatMud, Name: "메소포타미아", Wall: hexc(0xc8a878), Stone: hexc(0xb88a5a), Wood: hexc(0x6a4a2a),
		Roof: hexc(0xc8a878), Roof2: hexc(0x2a5aa8), Trim: hexc(0x8a6a40), Win: hexc(0x2a1e14),
		RoofK: RoofPlain, Pitch: 0.4, Skin: hexc(0xc08a62), Cloth: hexc(0xc8b48a), Pants: hexc(0x6a4a30),
		Helm: HelmConical, Metal: hexc(0xb09060), Tree: 2},
	"anatolia_anc": {Key: "anatolia_anc", WallM: MatMud, StoneM: MatRock, RoofM: MatMud, Name: "고대 아나톨리아", Wall: hexc(0xc0a07a), Stone: hexc(0x9a9082), Wood: hexc(0x5a3a20),
		Roof: hexc(0xb89a72), Roof2: hexc(0x8a5a3a), Trim: hexc(0x6a4a2a), Win: hexc(0x221a12),
		RoofK: RoofPlain, Pitch: 0.4, Skin: hexc(0xd0a07a), Cloth: hexc(0x8a6a4a), Pants: hexc(0x5a4030),
		Helm: HelmCrest, Metal: hexc(0xb89a60), Tree: 1, RoundTower: false},
	"levant_anc": {Key: "levant_anc", WallM: MatPlaster, StoneM: MatCut, RoofM: MatMud, Name: "고대 레반트", Wall: hexc(0xe6dcc4), Stone: hexc(0xd8c8a4), Wood: hexc(0x6a4024),
		Roof: hexc(0xd8c8a8), Roof2: hexc(0x6a2a6a), Trim: hexc(0x6a2a5a), Win: hexc(0x2a2018),
		RoofK: RoofPlain, Pitch: 0.4, Skin: hexc(0xc89870), Cloth: hexc(0x7a2a6a), Pants: hexc(0x5a4030),
		Helm: HelmPilos, Metal: hexc(0xc0a060), Tree: 2},
	"minoan": {Key: "minoan", WallM: MatPlaster, StoneM: MatCut, RoofM: MatMud, Name: "크레타 궁전국", Wall: hexc(0xf0e6d0), Stone: hexc(0xe0d0aa), Wood: hexc(0x9a2a1a),
		Roof: hexc(0xe8dcc0), Roof2: hexc(0x2a6aa0), Trim: hexc(0xa82a1a), Win: hexc(0x2a1a14),
		RoofK: RoofPlain, Pitch: 0.4, Skin: hexc(0xc88a5a), Cloth: hexc(0xd8a838), Pants: hexc(0x6a3a2a),
		Helm: HelmBoar, Metal: hexc(0xc8a464), Tree: 0},
	"persia_anc": {Key: "persia_anc", WallM: MatMud, StoneM: MatCut, RoofM: MatMud, Name: "고대 페르시아", Wall: hexc(0xd8c4a0), Stone: hexc(0xb8aa94), Wood: hexc(0x5a3a20),
		Roof: hexc(0xc8b48a), Roof2: hexc(0x2a6aa8), Trim: hexc(0xc8a040), Win: hexc(0x2a1e14),
		RoofK: RoofPlain, Pitch: 0.4, Skin: hexc(0xc8946c), Cloth: hexc(0x6a3a8a), Pants: hexc(0x5a4030),
		Helm: HelmHood, Metal: hexc(0xc0a068), Tree: 2},
	"eastasia_anc": {Key: "eastasia_anc", WallM: MatMud, StoneM: MatStone, RoofM: MatThatch, Name: "고대 동아시아", Wall: hexc(0xb89a6a), Stone: hexc(0xa89878), Wood: hexc(0x5a3a20),
		Roof: hexc(0xb09452), Roof2: hexc(0x4a7a6a), Trim: hexc(0x8a2a1a), Win: hexc(0x221a12),
		RoofK: RoofThatch, Pitch: 0.75, Skin: hexc(0xe0b890), Cloth: hexc(0x6a5a3a), Pants: hexc(0x3a3a30),
		Helm: HelmShang, Metal: hexc(0xb8985a), Tree: 0},
	"yamato": {Key: "yamato", WallM: MatPlank, StoneM: MatStone, RoofM: MatThatch, Name: "야마토 왕권", Wall: hexc(0x9a7a52), Stone: hexc(0xa49e90), Wood: hexc(0x6a4a2a),
		Roof: hexc(0xa88a4a), Roof2: hexc(0x3a3a3a), Trim: hexc(0x4a3020), Win: hexc(0x1e1814),
		RoofK: RoofGable, Pitch: 1.35, Skin: hexc(0xe0b890), Cloth: hexc(0xe8e0d0), Pants: hexc(0x5a5048),
		Helm: HelmMabizashi, Metal: hexc(0x6a6a70), Tree: 1},
	"dongson": {Key: "dongson", WallM: MatPlank, StoneM: MatStone, RoofM: MatThatch, Name: "동선", Wall: hexc(0x9a7a50), Stone: hexc(0x9a9080), Wood: hexc(0x6a4a2a),
		Roof: hexc(0x8a7a4a), Roof2: hexc(0xb89a52), Trim: hexc(0x6a4a2a), Win: hexc(0x1e1610),
		RoofK: RoofTiered, Pitch: 1.2, Skin: hexc(0xb88a60), Cloth: hexc(0x8a6a3a), Pants: hexc(0x5a3a24),
		Helm: HelmPlume, Metal: hexc(0xb0904a), Tree: 2},
	"india_anc": {Key: "india_anc", WallM: MatPlaster, StoneM: MatCut, RoofM: MatThatch, Name: "고대 인도", Wall: hexc(0xd8c0a0), Stone: hexc(0xc8a078), Wood: hexc(0x6a4024),
		Roof: hexc(0x8a6a44), Roof2: hexc(0xd8b040), Trim: hexc(0x6a3e24), Win: hexc(0x2a1a14),
		RoofK: RoofPlain, Pitch: 0.5, Skin: hexc(0xa8724e), Cloth: hexc(0xe8e0d0), Pants: hexc(0xc8a040),
		Helm: HelmTurban, Metal: hexc(0xb4aa8a), Tree: 2},
	"thrace": {Key: "thrace", WallM: MatPlaster, StoneM: MatStone, RoofM: MatThatch, Name: "트라키아 부족", Wall: hexc(0xd8ccb0), Stone: hexc(0xa49a8a), Wood: hexc(0x5a3a20),
		Roof: hexc(0xa88a4a), Roof2: hexc(0x8a3a2a), Trim: hexc(0x6a3a22), Win: hexc(0x221a12),
		RoofK: RoofGable, Pitch: 1.0, Skin: hexc(0xe0b090), Cloth: hexc(0x7a4a2a), Pants: hexc(0x4a3a2a),
		Helm: HelmPhrygian, Metal: hexc(0xc8a464), Tree: 0, RoundTower: true},
}

var ancArts = map[string]civArt{
	"achaemenid":   {f: FColumns | FStepMerlon | FGlazed, accent: hexc(0x2a6aa8), shield: 3},
	"AncPersians":  {f: FColumns | FStepMerlon, stone: hexc(0xc8b89a), cloth: hexc(0x8a5a2a), accent: hexc(0xa8402a), shield: 3},
	"athens":       {f: FPortico, accent: hexc(0x2a4a8a), cloth: hexc(0x2a4a8a), shield: 4},
	"lakedaimon":   {f: FPortico, wall: hexc(0xe0d4b8), cloth: hexc(0xa82a1a), accent: hexc(0xa82a1a), shield: 4},
	"makedon":      {f: FPortico, stone: hexc(0xe8dcc4), roof: hexc(0xa85030), cloth: hexc(0x8a2a6a), accent: hexc(0xd8b040), helm: hk(HelmPhrygian), shield: 4},
	"hellas":       {f: FPortico, accent: hexc(0x2a6a8a), cloth: hexc(0x3a5a8a), shield: 4},
	"thracia":      {f: FRoundHouse, shield: 6, accent: hexc(0x8a3a2a)},
	"paurava":      {f: FBangla, accent: hexc(0xd8b040)},
	"ashur":        {f: FStepMerlon, stone: hexc(0xc0a07a), accent: hexc(0xa83a2a), cloth: hexc(0x8a2a2a), shield: 1},
	"babylon":      {f: FStepMerlon | FGlazed, roof2: hexc(0x2a4aa8), accent: hexc(0x2a4aa8), cloth: hexc(0x2a4a8a), shield: 1},
	"sumer":        {f: FStepMerlon, wall: hexc(0xc8a070), stone: hexc(0xb89a6a), accent: hexc(0xc8a040), helm: hk(HelmShang), shield: 3},
	"carthage":     {f: FCavetto, cloth: hexc(0x6a2a6a), accent: hexc(0x6a2a6a), shield: 4},
	"phoenicia":    {f: FCavetto, accent: hexc(0x7a2a7a), shield: 1},
	"palmyra":      {f: FColumns, wall: hexc(0xe0c8a0), stone: hexc(0xe0c49a), accent: hexc(0xc8902a), cloth: hexc(0xc89a5a), helm: hk(HelmConical), shield: 1},
	"gojoseon":     {f: FRoundHouse, wall: hexc(0xb8a07a), accent: hexc(0x2a6a6a), shield: 1},
	"yinshang":     {f: FRoundHouse, accent: hexc(0x8a2a1a), shield: 3},
	"kemet":        {f: FCavetto | FWindCatcher, accent: hexc(0x2a7aa0), shield: 5},
	"hatti":        {f: FStepMerlon, accent: hexc(0x8a3a2a), shield: 7},
	"aulac":        {f: FHornRoof, accent: hexc(0xb08a3a), shield: 3},
	"knossos":      {f: FHornsCons | FColumns, accent: hexc(0xa82a1a), shield: 7},
	"yamato_court": {f: FChigi | FRoundHouse, accent: hexc(0x8a2a1a), shield: 3},
}

var ancShapes = map[string]civShapeDef{
	"achaemenid":   {hCourtyard, cDefault, kDefault, eEagle, emGold, hexc(0x6a3a8a), 0},
	"AncPersians":  {hCourtyard, cDefault, kDefault, eTower, emGold, hexc(0x8a5a2a), 0},
	"athens":       {hCourtyard, cDefault, kDefault, eTrident, emWhite, hexc(0x2a4a8a), 0},
	"lakedaimon":   {hCourtyard, cDefault, kDefault, eChevron, emWhite, hexc(0xa82a1a), 0},
	"makedon":      {hCourtyard, cDefault, kDefault, eSun, emGold, hexc(0x8a2a6a), 0},
	"hellas":       {hCourtyard, cDefault, kDefault, eTriDots, emWhite, hexc(0x3a5a8a), 0},
	"thracia":      {hDefault, cDefault, kDefault, eWheel, emGold, hexc(0x7a4a2a), hk(HelmPhrygian)},
	"paurava":      {hDefault, cDefault, kDefault, eSun, emGold, hexc(0xc8902a), hk(HelmTurban)},
	"ashur":        {hCourtyard, cDefault, kDefault, eSun, emWhite, hexc(0x8a2a2a), 0},
	"babylon":      {hCourtyard, cDefault, kDefault, eFiveDots, emGold, hexc(0x2a4a8a), 0},
	"sumer":        {hCourtyard, cDefault, kDefault, eSun, emGold, hexc(0xc8902a), 0},
	"carthage":     {hCourtyard, cDefault, kDefault, eCrescent, emWhite, hexc(0x6a2a6a), 0},
	"phoenicia":    {hDefault, cDefault, kDefault, eWaves, emGold, hexc(0x7a2a7a), 0},
	"palmyra":      {hCourtyard, cDefault, kDefault, eCrescentStar, emGold, hexc(0xc89a5a), 0},
	"gojoseon":     {hPitHouse, cDefault, kDefault, eTriDots, emGold, hexc(0x2a6a6a), 0},
	"yinshang":     {hPitHouse, cDefault, kDefault, eTamga, emGold, hexc(0x8a2a1a), 0},
	"kemet":        {hEgyptHouse, cDefault, kDefault, eDisc, emGold, hexc(0x2a6aa8), 0},
	"hatti":        {hDefault, cDefault, kDefault, eEagle, emGold, hexc(0x8a3a2a), 0},
	"aulac":        {hDefault, cDefault, kDefault, eSun, emWhite, hexc(0xb08a3a), 0},
	"knossos":      {hDefault, cDefault, kDefault, eLabrys, emGold, hexc(0xa82a1a), 0},
	"yamato_court": {hPitHouse, cDefault, kDefault, eDisc, emWhite, hexc(0x6a3a2a), 0},
}

// 고대 배 꼴
const (
	aaGreek     = iota + 1 // 그리스 삼단노선
	aaPhoen                // 페니키아: 말머리 뱃머리, 방패 줄
	aaMinoan               // 미노아: 높은 이물 장대, 칠한 선체
	aaEgypt                // 이집트: 파피루스 다발 모양(양끝이 솟아 안으로 휨)
	aaBird                 // 동선: 새머리 이물, 노 젓는 무사
	aaHaniwa               // 야마토: 양끝 판이 갈래로 솟은 준구조선
	aaMycenae              // 미케네: 양끝 새머리 기둥과 이물·고물 성채(키노스 크라테르)
	aaRoman                // 로마 리부르나: 검은 선체, 2단 노, 거위목 고물(케니스쿠스)
	aaPunic                // 카르타고: 큰 노선, 소용돌이 고물, 말머리 없음
	aaMerchant             // 팔미라: 충각 없는 둥근 상선, 앞돛(아르테몬), 백조목 고물
	aaReed                 // 수메르: 역청 바른 갈대 다발배, 양끝이 높이 말림
	aaKuphar               // 메소포타미아 둥근 가죽배(쿠파), 전선은 페니키아형
	aaThrace               // 트라키아: 작은 1단 연안 노선
	aaHittite              // 히타이트: 우가리트형(말머리 없는 페니키아 꼴)
	aaPlank                // 상: 짧고 폭 넓은 널배(가로 칸막이, 흑칠에 붉은 띠, 삿대)
	aaLongCanoe            // 고조선: 긴 통나무배(노꾼 한 줄, 이물의 작살잡이, 반구대 암각화)
)

var ancShipArch = map[string]int{
	"athens": aaGreek, "lakedaimon": aaGreek, "makedon": aaGreek, "hellas": aaMycenae, "thracia": aaThrace,
	"carthage": aaPunic, "phoenicia": aaPhoen, "palmyra": aaMerchant, "achaemenid": aaPhoen, "AncPersians": aaKuphar,
	"ashur": aaPhoen, "babylon": aaKuphar, "sumer": aaReed, "hatti": aaHittite, "roma": aaRoman,
	"knossos": aaMinoan, "kemet": aaEgypt, "aulac": aaBird, "yamato_court": aaHaniwa,
	"yinshang": aaPlank, "gojoseon": aaLongCanoe,
}

func init() {
	for k, s := range ancStyles {
		styles[k] = s
	}
	for k, a := range ancArts {
		a.f |= FLintel
		civArts[k] = a
	}
	for k, d := range ancShapes {
		civShapes[k] = d
	}
	civShipArch["gojoseon"], civShipArch["yinshang"], civShipArch["paurava"] = aCanoe, aCanoe, aIndia // 고대 동아시아는 통나무배(정크는 시대에 맞지 않다)
}

func ancientHelm(h HelmKind) bool { return h >= HelmCorinth && h < HelmCheomju }

// ---- 지붕 ----

// ancientRoof: 고대 양식 지붕. 처리했으면 (높이, true).
func ancientRoof(m *Mesh, st *ArtStyle, x0, y0, x1, y1, z0 float64, big bool) (float64, bool) {
	if st.Has(FChigi) && (st.RoofK == RoofGable || st.RoofK == RoofNordic) {
		s2 := *st
		s2.Feat &^= FChigi
		h := roofOn(m, &s2, x0, y0, x1, y1, z0, big)
		if st.Age >= 1 {
			chigi(m, st, x0, y0, x1, y1, z0, h)
		}
		return h, true
	}
	if st.RoofK != RoofPlain {
		return 0, false
	}
	if st.Has(FBangla) {
		// 차이티야: 둥근 볼트 지붕(나무 서까래를 드러낸 말굽 박공)
		h := math.Min(x1-x0, y1-y0) * 0.45
		saddleRoof(m, x0, y0, x1, y1, z0, h, 0.08, 0.15, st.Roof, wallOfZ(st))
		return h, true
	}
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	wall := wallOfZ(st)
	m.Box(x0, y0, z0, x1, y1, z0+0.03, st.Roof, st.Roof)
	pz := 0.1
	rim := 0.05
	m.SetMat(wallM(st, st.Age))
	if st.Has(FCavetto) {
		// 휜 코니스(바깥으로 벌어진 띠)와 그 아래 둥근 띠
		c := wall.Mix(hexc(0xfff4dc), 0.15)
		if st.Age >= 2 {
			c = st.Stone.Mix(hexc(0xfff4dc), 0.15)
		}
		o := 0.06
		m.Face(c, v3(x0, y1, z0-0.02), v3(x1, y1, z0-0.02), v3(x1+o, y1+o, z0+0.1), v3(x0-o, y1+o, z0+0.1))
		m.Face(c.Scale(0.95), v3(x1, y0, z0-0.02), v3(x1, y1, z0-0.02), v3(x1+o, y1+o, z0+0.1), v3(x1+o, y0-o, z0+0.1))
		m.Face(c, v3(x0, y0, z0-0.02), v3(x1, y0, z0-0.02), v3(x1+o, y0-o, z0+0.1), v3(x0-o, y0-o, z0+0.1))
		m.Face(c.Scale(0.95), v3(x0, y0, z0-0.02), v3(x0, y1, z0-0.02), v3(x0-o, y1+o, z0+0.1), v3(x0-o, y0-o, z0+0.1))
		m.Box(x0-o, y0-o, z0+0.1, x1+o, y1+o, z0+0.13, c, st.Roof)
		m.Box(x0-0.012, y0-0.012, z0-0.06, x1+0.012, y1+0.012, z0-0.03, c.Scale(0.9), c)
		if st.Age >= 1 {
			// 코니스 밑 채색 띠(파랑·초록·빨강 세로 줄)
			m.SetMat(MatFlat)
			cols := []RGB{st.Accent, hexc(0x3a8a5a), hexc(0xa83a2a)}
			for i, u := 0, x0; u < x1-0.02; i, u = i+1, u+0.06 {
				m.Face(cols[i%3], v3(u, y1+0.004, z0-0.13), v3(u+0.03, y1+0.004, z0-0.13), v3(u+0.03, y1+0.004, z0-0.07), v3(u, y1+0.004, z0-0.07))
			}
			for i, u := 0, y0; u < y1-0.02; i, u = i+1, u+0.06 {
				m.Face(cols[i%3], v3(x1+0.004, u, z0-0.13), v3(x1+0.004, u+0.03, z0-0.13), v3(x1+0.004, u+0.03, z0-0.07), v3(x1+0.004, u, z0-0.07))
			}
		}
		pz = 0.13
	} else {
		m.Box(x0, y0, z0, x1, y0+rim, z0+pz, wall, wall)
		m.Box(x0, y1-rim, z0, x1, y1, z0+pz, wall, wall)
		m.Box(x0, y0, z0, x0+rim, y1, z0+pz, wall, wall)
		m.Box(x1-rim, y0, z0, x1, y1, z0+pz, wall, wall)
	}
	if st.Has(FStepMerlon) {
		// 계단 흉벽: 두 단으로 쌓은 톱니
		mc := ternRGB(st.Age >= 2, st.Stone, wall)
		edge := func(a0, a1 float64, at func(u float64) (float64, float64)) {
			for u := a0 + 0.04; u < a1-0.08; u += 0.17 {
				px, py := at(u)
				m.Box(px, py, z0+pz, px+0.1, py+0.05, z0+pz+0.05, mc, mc)
				m.Box(px+0.025, py, z0+pz+0.05, px+0.075, py+0.05, z0+pz+0.09, mc, mc)
			}
		}
		edge(x0, x1, func(u float64) (float64, float64) { return u, y1 - rim })
		edge(x0, x1, func(u float64) (float64, float64) { return u, y0 })
		for u := y0 + 0.04; u < y1-0.08; u += 0.17 {
			for _, px := range []float64{x1 - rim, x0} {
				m.Box(px, u, z0+pz, px+0.05, u+0.1, z0+pz+0.05, mc, mc)
				m.Box(px, u+0.025, z0+pz+0.05, px+0.05, u+0.075, z0+pz+0.09, mc, mc)
			}
		}
		pz += 0.09
	}
	if st.Has(FGlazed) && st.Age >= 1 {
		// 푸른 유약 벽돌 띠와 노란 장미 무늬
		m.SetMat(MatTile)
		band(m, st.Roof2, x0, y0, x1, y1, z0-0.16, z0-0.06, 0)
		m.SetMat(MatFlat)
		for u := x0 + 0.12; u < x1-0.05; u += 0.22 {
			m.Face(hexc(0xe8c040), v3(u-0.02, y1+0.008, z0-0.13), v3(u+0.02, y1+0.008, z0-0.13), v3(u+0.02, y1+0.008, z0-0.09), v3(u-0.02, y1+0.008, z0-0.09))
		}
		for u := y0 + 0.12; u < y1-0.05; u += 0.22 {
			m.Face(hexc(0xe8c040), v3(x1+0.008, u-0.02, z0-0.13), v3(x1+0.008, u+0.02, z0-0.13), v3(x1+0.008, u+0.02, z0-0.09), v3(x1+0.008, u-0.02, z0-0.09))
		}
	}
	if st.Has(FHornsCons) {
		// 성스러운 뿔(흰 회반죽 U자 장식)
		m.SetMat(MatPlaster)
		hc := hexc(0xf2ece0)
		horn := func(x, y float64, alongX bool) {
			d := v3(0, 0.035, 0)
			if alongX {
				d = v3(0.035, 0, 0)
			}
			b := v3(x, y, z0+pz)
			m.Box(b.X-0.04, b.Y-0.02, b.Z, b.X+0.04, b.Y+0.02, b.Z+0.025, hc, hc)
			m.Rod(b.Add(d).Add(v3(0, 0, 0.02)), b.Add(d.Mul(1.5)).Add(v3(0, 0, 0.09)), 0.012, 0.006, 4, hc)
			m.Rod(b.Sub(d).Add(v3(0, 0, 0.02)), b.Sub(d.Mul(1.5)).Add(v3(0, 0, 0.09)), 0.012, 0.006, 4, hc)
		}
		for u := x0 + 0.2; u < x1-0.1; u += 0.36 {
			horn(u, y1-0.025, true)
		}
		for u := y0 + 0.2; u < y1-0.1; u += 0.36 {
			horn(x1-0.025, u, false)
		}
	}
	if st.Has(FWindCatcher) && st.Age >= 1 && !big {
		// 이집트 말카프: 바람을 받는 비스듬한 지붕 구멍
		m.SetMat(MatMud)
		bx, by := x0+0.14, y0+0.14
		m.Box(bx, by, z0, bx+0.24, by+0.2, z0+0.16, wall, wall)
		m.Face(wall.Scale(0.92), v3(bx, by, z0+0.16), v3(bx+0.24, by, z0+0.16), v3(bx+0.24, by+0.2, z0+0.3), v3(bx, by+0.2, z0+0.3))
		m.Face(wall, v3(bx, by+0.2, z0+0.16), v3(bx+0.24, by+0.2, z0+0.16), v3(bx+0.24, by+0.2, z0+0.3), v3(bx, by+0.2, z0+0.3))
		m.SetMat(MatFlat)
		m.Face(hexc(0x1a1410), v3(bx+0.04, by+0.205, z0+0.17), v3(bx+0.2, by+0.205, z0+0.17), v3(bx+0.2, by+0.205, z0+0.27), v3(bx+0.04, by+0.205, z0+0.27))
	}
	if st.Has(FColumns) && big {
		colonnade(m, st, x1, y0+0.12, y1-0.12, z0)
	}
	return pz + 0.03, true
}

// colonnade: 앞면(+x) 기둥 회랑과 평지붕 차양
func colonnade(m *Mesh, st *ArtStyle, x1, y0, y1, h float64) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	d := 0.3
	sc := st.Stone.Mix(hexc(0xfff6e4), 0.2)
	m.Box(x1, y0, 0, x1+d+0.06, y1, 0.05, sc.Scale(0.92), sc)
	n := int(math.Max(3, math.Round((y1-y0)/0.26)))
	for i := 0; i < n; i++ {
		y := y0 + 0.06 + (y1-y0-0.12)*float64(i)/float64(n-1)
		switch st.Key {
		case "minoan":
			// 아래가 가늘고 위가 굵은 붉은 기둥, 검은 쿠션 기둥머리
			m.SetMat(MatPlank)
			m.Lathe(x1+d, y, 0.05, h-0.12, [][2]float64{{0, 0.03}, {1, 0.048}}, 8, st.Wood, true)
			m.SetMat(MatFlat)
			m.Lathe(x1+d, y, h-0.07, 0.07, [][2]float64{{0, 0.06}, {0.5, 0.075}, {1, 0.06}}, 8, hexc(0x1e1814), true)
			m.SetMat(MatCut)
		case "persia_anc":
			// 가는 홈기둥과 황소 두 마리 기둥머리
			m.Lathe(x1+d, y, 0.05, h-0.13, [][2]float64{{0, 0.04}, {0.08, 0.03}, {1, 0.026}}, 8, sc, true)
			m.Box(x1+d-0.035, y-0.07, h-0.12, x1+d+0.035, y+0.07, h-0.04, sc.Scale(0.88), sc)
			m.Box(x1+d-0.02, y-0.08, h-0.07, x1+d+0.05, y-0.04, h-0.02, sc.Scale(0.8), sc)
			m.Box(x1+d-0.02, y+0.04, h-0.07, x1+d+0.05, y+0.08, h-0.02, sc.Scale(0.8), sc)
		default:
			m.Lathe(x1+d, y, 0.05, h-0.05, [][2]float64{{0, 0.04}, {0.9, 0.034}, {1, 0.046}}, 8, sc, true)
		}
	}
	m.Box(x1, y0-0.03, h-0.02, x1+d+0.06, y1+0.03, h+0.05, sc, st.Roof)
}

// chigi: 박공 끝에서 교차해 솟은 판(지기)과 용마루를 가로지른 통나무(가쓰오기)
func chigi(m *Mesh, st *ArtStyle, x0, y0, x1, y1, z0, h float64) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	w, d := x1-x0, y1-y0
	cx, cy := (x0+x1)/2, (y0+y1)/2
	top := z0 + h
	c := st.Wood.Scale(0.85)
	if w >= d {
		for _, e := range []float64{x0 - 0.06, x1 + 0.06} {
			for _, s := range []float64{-1, 1} {
				a, b := v3(e, cy-s*0.12, top-0.12), v3(e, cy+s*0.12, top+0.16)
				m.Rod(a, b, 0.012, 0.012, 4, c)
			}
		}
		n := int(math.Max(2, math.Round(w/0.28)))
		for i := 0; i < n; i++ {
			x := x0 + 0.12 + (w-0.24)*float64(i)/float64(n-1)
			m.Rod(v3(x, cy-0.07, top+0.02), v3(x, cy+0.07, top+0.02), 0.022, 0.022, 6, c)
		}
	} else {
		for _, e := range []float64{y0 - 0.06, y1 + 0.06} {
			for _, s := range []float64{-1, 1} {
				a, b := v3(cx-s*0.12, e, top-0.12), v3(cx+s*0.12, e, top+0.16)
				m.Rod(a, b, 0.012, 0.012, 4, c)
			}
		}
		n := int(math.Max(2, math.Round(d/0.28)))
		for i := 0; i < n; i++ {
			y := y0 + 0.12 + (d-0.24)*float64(i)/float64(n-1)
			m.Rod(v3(cx-0.07, y, top+0.02), v3(cx+0.07, y, top+0.02), 0.022, 0.022, 6, c)
		}
	}
}

// ---- 집 ----

func ancientHouse(m *Mesh, st *ArtStyle, civ *CivData, age int) bool {
	wall := wallOf(st, age)
	switch st.House {
	case hPitHouse:
		if age <= 1 {
			// 움집: 얕게 판 바닥 둘레의 흙둑과 땅까지 덮은 초가
			m.Begin(1)
			m.SetMat(MatGround)
			m.Lathe(1, 1, 0, 0.08, [][2]float64{{0, 0.78}, {1, 0.7}}, 14, hexc(0x8a7050), true)
			m.Begin(2)
			m.SetMat(MatThatch)
			if age == 0 {
				m.Lathe(1, 1, 0.06, 0.95, [][2]float64{{0, 0.78}, {0.55, 0.42}, {1, 0.04}}, 14, st.Roof, false)
			} else {
				// 우진각 움집(용마루 끝에 연기 구멍)
				m.Hip(0.25, 0.3, 1.75, 1.7, 0.06, 0.95, 0.06, 0.25, st.Roof)
				m.SetMat(MatPlank)
				m.Face(st.Wood.Scale(0.6), v3(1.4, 0.95, 0.75), v3(1.4, 1.05, 0.75), v3(1.4, 1.05, 0.9), v3(1.4, 0.95, 0.9))
			}
			m.SetMat(MatPlank)
			m.Face(st.Wood.Scale(0.65), v3(1.79, 0.88, 0.06), v3(1.79, 1.12, 0.06), v3(1.66, 1.12, 0.36), v3(1.66, 0.88, 0.36))
			return true
		}
		if st.Key == "yamato" {
			// 높은 마루 집(다카유카): 기둥 위 판자 벽과 지기 맞배
			m.Begin(1)
			m.SetMat(MatPlank)
			for _, p := range [][2]float64{{0.4, 0.45}, {1.6, 0.45}, {0.4, 1.55}, {1.6, 1.55}, {1.0, 0.45}, {1.0, 1.55}} {
				m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.32), 0.035, 0.035, 6, st.Wood)
			}
			m.Box(0.35, 0.4, 0.3, 1.65, 1.6, 0.36, st.Wood.Scale(0.9), st.Wood)
			m.Box(0.45, 0.5, 0.36, 1.55, 1.5, 0.78, wall, wall)
			opening(m, st, wface{'x', 1.55}, 1.0, 0.36, 0.68, 0.18, false, true)
			m.Rod(v3(1.85, 1.0, 0), v3(1.6, 1.0, 0.34), 0.03, 0.03, 4, st.Wood.Scale(0.8)) // 사다리
			m.Begin(2)
			roofOn(m, ageStyle(st, age), 0.4, 0.45, 1.6, 1.55, 0.78, false)
			return true
		}
		return false
	case hEgyptHouse:
		// 흙벽돌 2층 집, 옥상 테라스의 차양과 바람 구멍
		m.Begin(1)
		m.SetMat(wallM(st, min(age, 1)))
		h := []float64{0.42, 0.55, 0.62, 0.7}[age]
		m.Box(0.3, 0.3, 0, 1.7, 1.7, h, wall, wall)
		if age >= 1 {
			m.Box(0.3, 0.3, h, 1.0, 1.7, h+0.32, wall.Scale(0.97), wall)
			opening(m, st, wface{'x', 1.0}, 1.0, h, h+0.24, 0.1, false, true)
		}
		opening(m, st, wface{'x', 1.7}, 1.0, 0, h*0.68, 0.17, false, true)
		for _, u := range []float64{0.6, 1.4} {
			opening(m, st, wface{'y', 1.7}, u, h*0.7, h*0.88, 0.07, false, false)
		}
		// 벽에서 튀어나온 야자 들보 끝
		m.SetMat(MatBark)
		for u := 0.42; u < 1.7; u += 0.2 {
			m.Rod(v3(u, 1.7, h-0.04), v3(u, 1.78, h-0.04), 0.014, 0.014, 4, st.Wood)
			m.Rod(v3(1.7, u, h-0.04), v3(1.78, u, h-0.04), 0.014, 0.014, 4, st.Wood)
		}
		m.Begin(2)
		m.SetMat(MatMud)
		m.Box(0.3, 0.3, h, 1.7, 1.7, h+0.03, st.Roof, st.Roof)
		m.Box(1.66, 0.3, h, 1.7, 1.7, h+0.1, wall, wall)
		m.Box(0.3, 1.66, h, 1.7, 1.7, h+0.1, wall, wall)
		if age >= 1 {
			top := h + 0.32
			m.Box(0.3, 0.3, top, 1.0, 1.7, top+0.03, st.Roof, st.Roof)
			// 바람 구멍
			m.Box(0.4, 0.4, top, 0.7, 0.62, top+0.16, wall, wall)
			m.Face(wall.Scale(0.92), v3(0.4, 0.4, top+0.16), v3(0.7, 0.4, top+0.16), v3(0.7, 0.62, top+0.3), v3(0.4, 0.62, top+0.3))
			m.Face(wall, v3(0.4, 0.62, top+0.16), v3(0.7, 0.62, top+0.16), v3(0.7, 0.62, top+0.3), v3(0.4, 0.62, top+0.3))
			m.SetMat(MatFlat)
			m.Face(hexc(0x1a1410), v3(0.45, 0.625, top+0.17), v3(0.65, 0.625, top+0.17), v3(0.65, 0.625, top+0.27), v3(0.45, 0.625, top+0.27))
			// 테라스 차양(나무 기둥 위 천)
			m.SetMat(MatPlank)
			for _, p := range [][2]float64{{1.6, 0.4}, {1.6, 1.6}} {
				m.Rod(v3(p[0], p[1], h), v3(p[0], p[1], h+0.3), 0.015, 0.015, 4, st.Wood)
			}
			m.SetMat(MatCloth)
			m.Face(hexc(0xe8dcc0), v3(1.0, 0.36, h+0.3), v3(1.64, 0.36, h+0.28), v3(1.64, 1.64, h+0.28), v3(1.0, 1.64, h+0.3))
		}
		return true
	}
	return false
}

// ---- 신전(수도원 자리) ----

func ancientTemple(m *Mesh, st *ArtStyle, civ *CivData, age int) bool {
	if !isAncientArt(st) {
		return false
	}
	imp := age >= 3
	gold := hexc(0xd8b040)
	stone := st.Stone
	switch st.Key {
	case "egypt":
		// 탑문 신전: 기운 탑문 둘, 그 뒤 기둥 홀, 앞에 오벨리스크
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.3, 0.5, 0, 1.9, 2.5, 0.75, stone, stone)
		m.Begin(2)
		for _, y := range []float64{0.35, 1.75} {
			pylon(m, 2.0, y, 2.5, y+0.9, ternF(imp, 1.55, 1.3), stone)
		}
		m.SetMat(MatFlat)
		m.Face(hexc(0x1a1410), v3(2.51, 1.32, 0), v3(2.51, 1.68, 0), v3(2.51, 1.68, 0.8), v3(2.51, 1.32, 0.8))
		m.Box(2.0, 1.25, 0.8, 2.5, 1.75, 0.92, stone, stone)
		for _, y := range []float64{0.55, 2.45} {
			m.Face(st.Roof2, v3(2.52, y-0.1, 0.3), v3(2.52, y+0.1, 0.3), v3(2.52, y+0.1, 1.0), v3(2.52, y-0.1, 1.0))
		}
		m.Begin(3)
		m.SetMat(MatCut)
		for _, y := range []float64{0.5, 2.5} {
			obelisk(m, 2.75, y, ternF(imp, 1.2, 0.9), stone.Mix(hexc(0xd88a6a), 0.25))
		}
	case "hellenic":
		greekTemple(m, st, 0.35, 0.55, 2.65, 2.45, ternF(imp, 0.95, 0.8), ternI(imp, 8, 6))
	case "thrace":
		// 둥근 성소(톨로스)와 원뿔 지붕
		m.Begin(1)
		m.SetMat(MatStone)
		m.Cylinder(1.5, 1.5, 0, 0.15, 1.1, 18, stone)
		m.Cylinder(1.5, 1.5, 0.15, 0.75, 0.7, 16, st.Wall)
		m.SetMat(MatCut)
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			m.Rod(v3(1.5+math.Cos(a)*0.95, 1.5+math.Sin(a)*0.95, 0.15), v3(1.5+math.Cos(a)*0.95, 1.5+math.Sin(a)*0.95, 0.9), 0.04, 0.035, 6, stone.Mix(hexc(0xffffff), 0.2))
		}
		m.Begin(2)
		m.SetMat(st.RoofM)
		m.Lathe(1.5, 1.5, 0.9, ternF(imp, 0.9, 0.7), [][2]float64{{0, 1.05}, {1, 0.04}}, 18, st.Roof, false)
	case "mesopotamia":
		// 작은 지구라트와 꼭대기 사당
		m.Begin(1)
		m.SetMat(MatBrick)
		top := steppedPyramid(m, 0.3, 0.3, 2.7, 2.7, ternI(imp, 4, 3), 0.35, stone)
		m.Face(stone.Scale(0.85), v3(2.75, 1.35, 0), v3(2.75, 1.65, 0), v3(1.9, 1.65, top), v3(1.9, 1.35, top))
		m.Begin(2)
		m.SetMat(MatMud)
		in := 0.3 + 2.4*0.35*float64(ternI(imp, 3, 2))/float64(ternI(imp, 4, 3))
		m.Box(in+0.15, in+0.15, top, 3-in-0.15, 3-in-0.15, top+0.4, st.Wall, st.Wall)
		if st.Has(FGlazed) {
			m.SetMat(MatTile)
			band(m, st.Roof2, in+0.15, in+0.15, 3-in-0.15, 3-in-0.15, top+0.22, top+0.4, 0)
		}
		m.SetMat(MatFlat)
		m.Face(hexc(0x1a1410), v3(3-in-0.149, 1.42, top), v3(3-in-0.149, 1.58, top), v3(3-in-0.149, 1.58, top+0.26), v3(3-in-0.149, 1.42, top+0.26))
	case "persia_anc":
		// 불의 신전: 네모 돌탑과 계단 위 불의 제단
		hall(m, st, age, 0.3, 0.4, 1.7, 2.6, 0.8, false)
		m.Begin(2)
		m.SetMat(MatCut)
		m.Box(1.9, 0.6, 0, 2.6, 1.3, ternF(imp, 1.9, 1.5), stone, stone)
		for _, z := range []float64{0.5, 1.0} {
			m.SetMat(MatFlat)
			m.Face(hexc(0x2a241e), v3(2.61, 0.85, z), v3(2.61, 1.05, z), v3(2.61, 1.05, z+0.3), v3(2.61, 0.85, z+0.3))
		}
		m.SetMat(MatCut)
		m.Box(1.85, 0.55, ternF(imp, 1.9, 1.5), 2.65, 1.35, ternF(imp, 1.97, 1.57), stone.Scale(0.9), stone)
		fireAltar(m, 2.3, 2.0, stone)
		if imp {
			fireAltar(m, 2.3, 2.6, stone)
		}
	case "levant_anc":
		// 높은 기단 위 신전과 입구의 청동 기둥 둘
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.4, 0.5, 0, 2.6, 2.5, 0.35, stone, stone)
		m.Box(2.6, 1.2, 0, 2.85, 1.8, 0.18, stone.Scale(0.95), stone)
		hall(m, st, 1, 0.6, 0.7, 2.3, 2.3, 1.0, false)
		m.Begin(3)
		m.SetMat(MatMetal)
		for _, y := range []float64{1.15, 1.85} {
			m.Lathe(2.45, y, 0.35, ternF(imp, 1.15, 0.95), [][2]float64{{0, 0.07}, {0.08, 0.055}, {0.9, 0.055}, {1, 0.09}}, 10, hexc(0xb08a4a), true)
		}
	case "minoan":
		// 성소: 세 칸 기둥 정면, 지붕 위 성스러운 뿔
		hall(m, st, age, 0.4, 0.5, 2.0, 2.5, 0.9, true)
		m.Begin(3)
		m.SetMat(MatCut)
		m.Box(2.1, 0.8, 0, 2.7, 2.2, 0.08, stone, stone)
		m.SetMat(MatPlaster)
		hc := hexc(0xf2ece0)
		m.Box(2.25, 1.3, 0.08, 2.55, 1.7, 0.25, hc, hc)
		m.Rod(v3(2.4, 1.36, 0.25), v3(2.4, 1.24, ternF(imp, 0.75, 0.6)), 0.04, 0.02, 6, hc)
		m.Rod(v3(2.4, 1.64, 0.25), v3(2.4, 1.76, ternF(imp, 0.75, 0.6)), 0.04, 0.02, 6, hc)
		m.SetMat(MatMetal)
		labrys(m, 2.4, 1.5, 0.25, ternF(imp, 0.7, 0.55), gold)
	case "anatolia_anc":
		// 거석 기단과 흙벽 신전, 입구의 사자 둘
		m.Begin(1)
		m.SetMat(MatRock)
		m.Box(0.3, 0.3, 0, 2.7, 2.7, 0.35, stone, stone)
		hall(m, st, 1, 0.5, 0.5, 2.3, 2.5, 0.95, false)
		m.Begin(3)
		for _, y := range []float64{1.1, 1.9} {
			lion(m, 2.55, y, 0.35, stone.Scale(0.95))
		}
	case "eastasia_anc":
		// 다진 흙 기단 위 사당(초가 우진각)과 앞마당의 청동 솥
		m.Begin(1)
		m.SetMat(MatMud)
		m.Box(0.3, 0.4, 0, 2.6, 2.6, 0.3, st.Wall.Scale(0.9), st.Wall)
		m.SetMat(MatPlank)
		for x := 0.55; x < 2.2; x += 0.35 {
			m.Rod(v3(x, 2.25, 0.3), v3(x, 2.25, 1.0), 0.035, 0.035, 6, st.Wood)
		}
		m.SetMat(MatMud)
		m.Box(0.5, 0.6, 0.3, 2.0, 2.2, 1.0, st.Wall, st.Wall)
		m.Begin(2)
		m.SetMat(MatThatch)
		m.Hip(0.35, 0.45, 2.15, 2.4, 1.0, ternF(imp, 0.95, 0.8), 0.15, 0.4, st.Roof)
		m.Begin(3)
		ding(m, 2.55, 1.4, 0.3, ternF(imp, 0.32, 0.26), st.Roof2)
	case "yamato":
		// 신사: 높은 마루 위 신전(지기·가쓰오기)과 도리이
		m.Begin(1)
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{0.6, 0.8}, {2.0, 0.8}, {0.6, 2.2}, {2.0, 2.2}, {1.3, 0.8}, {1.3, 2.2}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.4), 0.04, 0.04, 6, st.Wood)
		}
		m.Box(0.5, 0.7, 0.38, 2.1, 2.3, 0.45, st.Wood.Scale(0.9), st.Wood)
		m.Box(0.65, 0.85, 0.45, 1.95, 2.15, 1.0, st.Wall, st.Wall)
		ys := ageStyle(st, max(age, 1))
		m.Begin(2)
		roofOn(m, ys, 0.6, 0.8, 2.0, 2.2, 1.0, false)
		m.Begin(3)
		torii(m, 2.65, 1.5, 0.95, hexc(0xb83a24))
	case "dongson":
		// 기둥 위 공회당(양끝이 솟은 안장 지붕)과 청동북
		m.Begin(1)
		m.SetMat(MatPlank)
		for x := 0.5; x < 2.6; x += 0.5 {
			for _, y := range []float64{0.8, 2.2} {
				m.Rod(v3(x, y, 0), v3(x, y, 0.45), 0.035, 0.035, 6, st.Wood)
			}
		}
		m.Box(0.4, 0.7, 0.43, 2.6, 2.3, 0.5, st.Wood.Scale(0.9), st.Wood)
		m.Box(0.55, 0.85, 0.5, 2.45, 2.15, 0.9, st.Wall, st.Wall)
		m.Begin(2)
		m.SetMat(MatThatch)
		saddleRoof(m, 0.5, 0.8, 2.5, 2.2, 0.9, ternF(imp, 0.85, 0.7), 0.12, -0.6, st.Roof, st.Wood)
		m.Begin(3)
		bronzeDrum(m, 2.75, 1.5, 0, 0.22, 0.25, hexc(0xa8884a))
	case "india_anc":
		// 스투파와 돌난간, 탑문(토라나)
		m.Begin(1)
		m.SetMat(MatCut)
		m.Cylinder(1.5, 1.5, 0, 0.18, 1.2, 20, stone)
		stupa(m, 1.5, 1.5, 0.18, ternF(imp, 0.95, 0.8), ternF(imp, 1.35, 1.1), st.Wall, gold)
		m.Begin(2)
		vedika(m, 1.5, 1.5, 1.35, 0.3, stone.Scale(0.95))
		torana(m, 2.85, 1.5, 0.7, stone)
	default:
		return false
	}
	return true
}

func pylon(m *Mesh, x0, y0, x1, y1, h float64, c RGB) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	in := 0.12
	a, b := v3(x0, y0, 0), v3(x1, y0, 0)
	cc, d := v3(x1, y1, 0), v3(x0, y1, 0)
	ta, tb := v3(x0+in, y0+in, h), v3(x1-in, y0+in, h)
	tc, td := v3(x1-in, y1-in, h), v3(x0+in, y1-in, h)
	m.Face(c, a, b, tb, ta)
	m.Face(c.Scale(0.96), b, cc, tc, tb)
	m.Face(c, cc, d, td, tc)
	m.Face(c.Scale(0.96), d, a, ta, td)
	// 휜 코니스
	o := 0.05
	m.Face(c.Mix(hexc(0xfff4dc), 0.15), v3(x1-in, y0+in, h), v3(x1-in, y1-in, h), v3(x1-in+o, y1-in+o, h+0.1), v3(x1-in+o, y0+in-o, h+0.1))
	m.Face(c.Mix(hexc(0xfff4dc), 0.15), v3(x0+in, y1-in, h), v3(x1-in, y1-in, h), v3(x1-in+o, y1-in+o, h+0.1), v3(x0+in-o, y1-in+o, h+0.1))
	m.Box(x0+in-o, y0+in-o, h+0.1, x1-in+o, y1-in+o, h+0.13, c, c)
}

func obelisk(m *Mesh, cx, cy, h float64, c RGB) {
	r := h * 0.07
	m.Box(cx-r*1.4, cy-r*1.4, 0, cx+r*1.4, cy+r*1.4, 0.06, c.Scale(0.9), c)
	a := [4]V3{v3(cx-r, cy-r, 0.06), v3(cx+r, cy-r, 0.06), v3(cx+r, cy+r, 0.06), v3(cx-r, cy+r, 0.06)}
	t := r * 0.62
	b := [4]V3{v3(cx-t, cy-t, h*0.9), v3(cx+t, cy-t, h*0.9), v3(cx+t, cy+t, h*0.9), v3(cx-t, cy+t, h*0.9)}
	for i := 0; i < 4; i++ {
		m.Face(c.Scale(1-0.04*float64(i%2)), a[i], a[(i+1)%4], b[(i+1)%4], b[i])
	}
	m.SetMat(MatMetal)
	m.Pyramid(cx-t, cy-t, cx+t, cy+t, h*0.9, h*0.1, hexc(0xd8b040))
	m.SetMat(MatCut)
}

func fireAltar(m *Mesh, cx, cy float64, c RGB) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	m.Box(cx-0.22, cy-0.22, 0, cx+0.22, cy+0.22, 0.12, c.Scale(0.9), c)
	m.Box(cx-0.15, cy-0.15, 0.12, cx+0.15, cy+0.15, 0.24, c, c)
	m.Box(cx-0.1, cy-0.1, 0.24, cx+0.1, cy+0.1, 0.55, c, c)
	m.Box(cx-0.16, cy-0.16, 0.55, cx+0.16, cy+0.16, 0.62, c.Scale(1.05), c)
	m.Glow(hexc(0xff8a20), v3(cx-0.08, cy, 0.62), v3(cx+0.08, cy, 0.62), v3(cx, cy, 0.85))
	m.Glow(hexc(0xffd070), v3(cx, cy-0.07, 0.62), v3(cx, cy+0.07, 0.62), v3(cx, cy, 0.76))
}

func labrys(m *Mesh, cx, cy, z0, h float64, c RGB) {
	m.Rod(v3(cx, cy, z0), v3(cx, cy, z0+h), 0.012, 0.012, 4, c)
	z := z0 + h*0.8
	for _, s := range []float64{-1, 1} {
		m.Face(c, v3(cx, cy, z), v3(cx, cy+s*0.12, z+0.08), v3(cx, cy+s*0.12, z-0.08))
	}
}

func lion(m *Mesh, x, y, z0 float64, c RGB) {
	old := m.SetMat(MatRock)
	defer m.SetMat(old)
	m.Box(x-0.18, y-0.08, z0, x+0.12, y+0.08, z0+0.18, c, c)
	m.Sphere(x+0.14, y, z0+0.24, 0.09, 8, c.Scale(1.04))
	m.Box(x+0.16, y-0.04, z0+0.15, x+0.25, y+0.04, z0+0.22, c, c)
}

func ding(m *Mesh, cx, cy, z0, s float64, c RGB) {
	old := m.SetMat(MatMetal)
	defer m.SetMat(old)
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Rod(v3(cx+d[0]*s*0.45, cy+d[1]*s*0.45, z0), v3(cx+d[0]*s*0.45, cy+d[1]*s*0.45, z0+s*0.5), s*0.07, s*0.08, 5, c.Scale(0.8))
	}
	m.Box(cx-s*0.6, cy-s*0.6, z0+s*0.45, cx+s*0.6, cy+s*0.6, z0+s*1.2, c, c.Scale(0.6))
	for _, sy := range []float64{-1, 1} {
		m.Box(cx-s*0.08, cy+sy*s*0.45, z0+s*1.2, cx+s*0.08, cy+sy*s*0.55, z0+s*1.5, c, c)
	}
	m.SetMat(MatFlat)
	m.Face(c.Scale(0.6), v3(cx+s*0.605, cy-s*0.3, z0+s*0.7), v3(cx+s*0.605, cy+s*0.3, z0+s*0.7), v3(cx+s*0.605, cy+s*0.3, z0+s*0.95), v3(cx+s*0.605, cy-s*0.3, z0+s*0.95))
}

func torii(m *Mesh, x, cy, h float64, c RGB) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(x, cy+s*0.35, 0), v3(x, cy+s*0.32, h), 0.035, 0.03, 6, c)
	}
	m.Box(x-0.04, cy-0.5, h, x+0.04, cy+0.5, h+0.06, c, c)
	m.Box(x-0.03, cy-0.42, h-0.2, x+0.03, cy+0.42, h-0.15, c, c)
}

func bronzeDrum(m *Mesh, cx, cy, z0, r, h float64, c RGB) {
	old := m.SetMat(MatMetal)
	defer m.SetMat(old)
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r * 0.95}, {0.45, r * 0.8}, {0.7, r * 0.85}, {0.9, r * 1.05}, {1, r * 1.0}}, 16, c, true)
	m.SetMat(MatFlat)
	var pts []V3
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		rr := r * ternF(i%2 == 0, 0.35, 0.15)
		pts = append(pts, v3(cx+math.Cos(a)*rr, cy+math.Sin(a)*rr, z0+h+0.004))
	}
	m.Face(c.Mix(hexc(0xf0d890), 0.4), pts...)
}

func vedika(m *Mesh, cx, cy, r, h float64, c RGB) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	n := 28
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		m.Box(cx+math.Cos(a)*r-0.025, cy+math.Sin(a)*r-0.025, 0, cx+math.Cos(a)*r+0.025, cy+math.Sin(a)*r+0.025, h, c, c)
	}
	m.Lathe(cx, cy, h, 0.05, [][2]float64{{0, r + 0.03}, {1, r + 0.03}}, n, c.Scale(1.05), false)
	m.Lathe(cx, cy, h*0.5, 0.04, [][2]float64{{0, r + 0.03}, {1, r + 0.03}}, n, c.Scale(1.05), false)
}

func torana(m *Mesh, x, cy, h float64, c RGB) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	for _, s := range []float64{-1, 1} {
		m.Box(x-0.04, cy+s*0.3-0.04, 0, x+0.04, cy+s*0.3+0.04, h, c, c)
	}
	for i, z := range []float64{h - 0.25, h - 0.13, h} {
		w := 0.42 + 0.03*float64(i)
		m.Box(x-0.035, cy-w, z, x+0.035, cy+w, z+0.06, c, c.Scale(1.05))
	}
}

// greekTemple: 계단 기단 위 둘레 기둥(주주식)과 박공 지붕
func greekTemple(m *Mesh, st *ArtStyle, x0, y0, x1, y1, h float64, nFront int) {
	old := m.SetMat(MatMarble)
	defer m.SetMat(old)
	c := st.Stone.Mix(hexc(0xfffaf0), 0.3)
	m.Begin(1)
	for i := 0; i < 3; i++ {
		f := float64(i) * 0.06
		m.Box(x0-0.18+f, y0-0.18+f, float64(i)*0.06, x1+0.18-f, y1+0.18-f, float64(i+1)*0.06, c.Scale(0.94), c)
	}
	z := 0.18
	m.Box(x0+0.35, y0+0.35, z, x1-0.35, y1-0.35, z+h*0.9, st.Wall, st.Wall)
	nSide := int(math.Round(float64(nFront) * (x1 - x0) / (y1 - y0) * 0.9))
	col := func(x, y float64) {
		m.Lathe(x, y, z, h, [][2]float64{{0, 0.05}, {0.9, 0.042}, {0.95, 0.055}, {1, 0.06}}, 8, c, true)
	}
	for i := 0; i < nFront; i++ {
		y := y0 + (y1-y0)*float64(i)/float64(nFront-1)
		col(x1, y)
		col(x0, y)
	}
	for i := 1; i < nSide-1; i++ {
		x := x0 + (x1-x0)*float64(i)/float64(nSide-1)
		col(x, y1)
		col(x, y0)
	}
	m.Begin(2)
	m.Box(x0-0.06, y0-0.06, z+h, x1+0.06, y1+0.06, z+h+0.1, c, c)
	// 프리즈 띠(채색)
	m.SetMat(MatFlat)
	for u := x0; u < x1; u += 0.12 {
		m.Face(ternRGB(int((u-x0)/0.12)%2 == 0, st.Roof2, st.Trim), v3(u, y1+0.061, z+h+0.03), v3(u+0.06, y1+0.061, z+h+0.03), v3(u+0.06, y1+0.061, z+h+0.08), v3(u, y1+0.061, z+h+0.08))
	}
	m.SetMat(MatTile)
	m.GableX(x0-0.06, y0-0.06, x1+0.06, y1+0.06, z+h+0.1, (y1-y0)*0.18, 0.06, st.Roof, c)
	m.SetMat(MatMetal)
	m.Rod(v3(x1+0.08, (y0+y1)/2, z+h+0.1+(y1-y0)*0.18), v3(x1+0.08, (y0+y1)/2, z+h+0.22+(y1-y0)*0.18), 0.02, 0.01, 4, hexc(0xd8b040))
}

// ---- 투구 ----

func ancientHelmet(m *Mesh, l Look, head V3, s float64, metal, pc RGB) {
	bronze := metal.Mix(hexc(0xd8a850), 0.35)
	at := func(x, y, z float64) V3 { return head.Add(v3(x*s, y*s, z*s)) }
	switch l.Helm {
	case HelmCorinth:
		m.SetMat(MatMetal)
		m.Lathe(head.X, head.Y, head.Z-0.075*s, 0.15*s, [][2]float64{{0, 0.06 * s}, {0.5, 0.067 * s}, {0.82, 0.056 * s}, {1, 0.014 * s}}, 12, bronze, true)
		m.SetMat(MatFlat)
		dk := hexc(0x141210)
		// T자 틈(눈 + 코·입 아래 틈)
		m.Face(dk, at(0.066, -0.042, 0.0), at(0.066, 0.042, 0.0), at(0.066, 0.042, 0.016), at(0.066, -0.042, 0.016))
		m.Face(dk, at(0.066, -0.012, -0.06), at(0.066, 0.012, -0.06), at(0.066, 0.012, 0.0), at(0.066, -0.012, 0.0))
		m.SetMat(MatFur)
		cc := hexc(0xb82a24).Mix(pc, 0.3)
		m.Box(head.X-0.008*s, head.Y-0.006*s, head.Z+0.07*s, head.X+0.008*s, head.Y+0.006*s, head.Z+0.1*s, bronze, bronze)
		m.Face(cc, at(0.05, 0, 0.1), at(-0.09, 0, 0.1), at(-0.11, 0, 0.0), at(-0.05, 0, 0.17), at(0.04, 0, 0.16))
		m.Face(cc.Scale(0.85), at(0.05, 0.008, 0.1), at(-0.09, 0.008, 0.1), at(-0.05, 0.008, 0.17), at(0.04, 0.008, 0.16))
	case HelmNemes:
		m.SetMat(MatCloth)
		w := hexc(0xf0ece0)
		b := hexc(0x2a5aa8).Mix(pc, 0.25)
		m.Lathe(head.X-0.004*s, head.Y, head.Z-0.005*s, 0.085*s, [][2]float64{{0, 0.068 * s}, {0.6, 0.064 * s}, {1, 0.02 * s}}, 12, w, false)
		m.Lathe(head.X-0.004*s, head.Y, head.Z+0.012*s, 0.016*s, [][2]float64{{0, 0.07 * s}, {1, 0.07 * s}}, 12, b, false)
		for _, sd := range []float64{-1, 1} {
			for k := 0; k < 3; k++ {
				z0 := -0.11 + float64(k)*0.035
				m.Face(ternRGB(k%2 == 0, b, w), at(0.03, sd*0.066, z0), at(0.0, sd*0.07, z0), at(0.0, sd*0.07, z0+0.035), at(0.03, sd*0.066, z0+0.035))
			}
		}
		m.Face(w.Scale(0.9), at(-0.06, -0.05, -0.12), at(-0.06, 0.05, -0.12), at(-0.065, 0.05, 0.0), at(-0.065, -0.05, 0.0))
	case HelmPhrygian:
		m.SetMat(MatMetal)
		m.Lathe(head.X, head.Y, head.Z-0.04*s, 0.08*s, [][2]float64{{0, 0.066 * s}, {0.5, 0.064 * s}, {1, 0.05 * s}}, 12, bronze, false)
		m.LatheAxis(at(0, 0, 0.035), v3(0.55, 0, 1), 0.11*s, [][2]float64{{0, 0.05 * s}, {0.6, 0.032 * s}, {1, 0.012 * s}}, 10, bronze, true)
		for _, sd := range []float64{-1, 1} {
			m.Face(bronze.Scale(0.9), at(0.045, sd*0.066, -0.01), at(0.0, sd*0.069, -0.01), at(0.0, sd*0.066, -0.075), at(0.035, sd*0.06, -0.075))
		}
	case HelmHood:
		m.SetMat(MatCloth)
		hc := hexc(0xe8dcc0).Mix(pc, 0.22)
		m.Lathe(head.X-0.005*s, head.Y, head.Z-0.01*s, 0.11*s, [][2]float64{{0, 0.07 * s}, {0.5, 0.07 * s}, {0.85, 0.052 * s}, {1, 0.03 * s}}, 12, hc, true)
		// 앞으로 접힌 꼭대기와 턱·뒷목 가리개
		m.LatheAxis(at(-0.005, 0, 0.09), v3(0.7, 0, 0.5), 0.05*s, [][2]float64{{0, 0.03 * s}, {1, 0.008 * s}}, 8, hc, true)
		m.Box(head.X-0.068*s, head.Y-0.058*s, head.Z-0.1*s, head.X-0.005*s, head.Y+0.058*s, head.Z-0.005*s, hc.Scale(0.92), hc)
		for _, sd := range []float64{-1, 1} {
			m.Face(hc.Scale(0.95), at(0.05, sd*0.066, -0.01), at(-0.005, sd*0.07, -0.01), at(-0.005, sd*0.066, -0.1), at(0.04, sd*0.05, -0.1))
		}
	case HelmPilos:
		m.SetMat(MatMetal)
		m.Lathe(head.X, head.Y, head.Z-0.005*s, 0.13*s, [][2]float64{{0, 0.066 * s}, {0.1, 0.06 * s}, {0.5, 0.042 * s}, {1, 0.004 * s}}, 12, bronze, false)
		m.Lathe(head.X, head.Y, head.Z-0.008*s, 0.012*s, [][2]float64{{0, 0.07 * s}, {1, 0.07 * s}}, 12, bronze.Scale(0.85), false)
	case HelmMabizashi:
		m.SetMat(MatMetal)
		iron := hexc(0x4a4a50)
		m.Lathe(head.X, head.Y, head.Z-0.01*s, 0.095*s, [][2]float64{{0, 0.066 * s}, {0.55, 0.062 * s}, {1, 0.018 * s}}, 12, iron, false)
		m.Lathe(head.X-0.01*s, head.Y, head.Z-0.07*s, 0.06*s, [][2]float64{{0, 0.085 * s}, {1, 0.066 * s}}, 12, iron.Scale(0.85), false)
		m.Face(iron.Mix(hexc(0xd8b040), 0.3), at(0.05, -0.06, 0.012), at(0.05, 0.06, 0.012), at(0.11, 0.035, 0.018), at(0.11, -0.035, 0.018))
		m.Rod(at(0, 0, 0.085), at(0, 0, 0.13), 0.006*s, 0.006*s, 4, iron)
		m.Lathe(head.X, head.Y, head.Z+0.13*s, 0.03*s, [][2]float64{{0, 0.008 * s}, {1, 0.025 * s}}, 8, iron.Mix(hexc(0xd8b040), 0.4), false)
	case HelmPlume:
		m.SetMat(MatCloth)
		m.Lathe(head.X, head.Y, head.Z+0.012*s, 0.03*s, [][2]float64{{0, 0.064 * s}, {1, 0.062 * s}}, 10, hexc(0x8a5a2a), false)
		m.SetMat(MatFlat)
		for i := -3; i <= 3; i++ {
			a := float64(i) * 0.22
			p := at(-0.01, math.Sin(a)*0.05, 0.04)
			col := ternRGB(i%2 == 0, hexc(0xe8dcc0), hexc(0x6a4a2a))
			m.Face(col, p, p.Add(v3(-0.06*s, math.Sin(a)*0.05*s, 0.24*s)), p.Add(v3(-0.09*s, math.Sin(a)*0.05*s+0.015*s, 0.2*s)))
		}
	case HelmShang:
		m.SetMat(MatMetal)
		m.Lathe(head.X, head.Y, head.Z-0.04*s, 0.12*s, [][2]float64{{0, 0.068 * s}, {0.45, 0.068 * s}, {0.8, 0.054 * s}, {1, 0.02 * s}}, 12, bronze, true)
		m.Rod(at(0, 0, 0.075), at(0, 0, 0.115), 0.008*s, 0.006*s, 4, bronze)
		m.SetMat(MatFlat)
		// 앞이마 짐승 얼굴(도철) 무늬와 얼굴 틈
		m.Face(hexc(0x141210), at(0.067, -0.04, -0.035), at(0.067, 0.04, -0.035), at(0.067, 0.04, 0.02), at(0.067, -0.04, 0.02))
		for _, sd := range []float64{-1, 1} {
			m.Face(bronze.Scale(0.7), at(0.066, sd*0.012, 0.03), at(0.066, sd*0.035, 0.03), at(0.066, sd*0.035, 0.05), at(0.066, sd*0.012, 0.05))
		}
	case HelmCrest:
		m.SetMat(MatMetal)
		m.Lathe(head.X, head.Y, head.Z-0.01*s, 0.13*s, [][2]float64{{0, 0.064 * s}, {0.35, 0.058 * s}, {1, 0.006 * s}}, 12, bronze, false)
		for _, sd := range []float64{-1, 1} {
			m.Face(bronze.Scale(0.9), at(0.03, sd*0.065, -0.01), at(-0.02, sd*0.067, -0.01), at(-0.02, sd*0.064, -0.08), at(0.02, sd*0.06, -0.08))
		}
		m.SetMat(MatFur)
		cc := hexc(0x2a2018)
		m.Face(cc, at(-0.005, 0, 0.115), at(-0.07, 0.01, 0.06), at(-0.1, 0, -0.08), at(-0.06, -0.01, 0.05))
	case HelmBoar:
		m.SetMat(MatFlat)
		tusk, felt := hexc(0xece4d0), hexc(0x6a4a2a)
		for k := 0; k < 4; k++ {
			z0 := head.Z - 0.005*s + float64(k)*0.028*s
			r0 := (0.068 - 0.012*float64(k)) * s
			m.Lathe(head.X, head.Y, z0, 0.028*s, [][2]float64{{0, r0}, {1, r0 - 0.012*s}}, 12, ternRGB(k%2 == 0, tusk, felt), false)
		}
		m.SetMat(MatMetal)
		m.Sphere(head.X, head.Y, head.Z+0.12*s, 0.012*s, 5, metal)
	}
}

// ---- 방패 ----

// ancientShield: 4 큰 둥근 방패(아스피스), 5 이집트 쇠가죽 방패, 6 펠타(초승달), 7 8자·허리 잘록한 방패
func ancientShield(m *Mesh, kind int, at func(a, b float64) V3, n V3, s float64, pc, light, rim RGB, st *ArtStyle) float64 {
	off := func(p V3, k float64) V3 { return p.Add(n.Mul(k * s)) }
	ring := func(r float64, ns int, a0, a1 float64, fx, fy func(float64) float64) []V3 {
		var pts []V3
		for i := 0; i <= ns; i++ {
			a := a0 + (a1-a0)*float64(i)/float64(ns)
			pts = append(pts, at(fx(a)*r, fy(a)*r))
		}
		return pts
	}
	cosf, sinf := math.Cos, math.Sin
	switch kind {
	case 4:
		r := 0.115
		m.SetMat(MatMetal)
		m.Face(st.Metal.Mix(hexc(0xd8a850), 0.4), ring(r, 18, 0, 2*math.Pi, cosf, sinf)...)
		m.SetMat(MatPlank)
		in := ring(r*0.86, 18, 0, 2*math.Pi, cosf, sinf)
		for i := range in {
			in[i] = off(in[i], 0.003)
		}
		m.Face(pc, in...)
		return 0.08
	case 5:
		// 위가 둥근 세로 방패(얼룩 쇠가죽)
		m.SetMat(MatFur)
		pts := []V3{at(-0.05, -0.12), at(0.05, -0.12)}
		for i := 0; i <= 8; i++ {
			a := float64(i) / 8 * math.Pi
			pts = append(pts, at(0.05*math.Cos(a), 0.05+0.05*math.Sin(a)))
		}
		m.Face(hexc(0xe8dcc0), pts...)
		m.SetMat(MatFlat)
		for _, p := range [][3]float64{{-0.02, 0.02, 0.022}, {0.022, -0.05, 0.026}, {-0.015, -0.08, 0.018}} {
			var sp []V3
			for i := 0; i < 7; i++ {
				a := float64(i) / 7 * 2 * math.Pi
				sp = append(sp, off(at(p[0]+math.Cos(a)*p[2], p[1]+math.Sin(a)*p[2]), 0.004))
			}
			m.Face(hexc(0x2a1e16), sp...)
		}
		m.Face(pc, off(at(-0.05, 0.06), 0.004), off(at(0.05, 0.06), 0.004), off(at(0.05, 0.08), 0.004), off(at(-0.05, 0.08), 0.004))
		return 0
	case 6:
		// 초승달 모양 버들 방패
		m.SetMat(MatPlank)
		var pts []V3
		for i := 0; i <= 10; i++ {
			a := math.Pi*1.05 + math.Pi*0.9*float64(i)/10
			pts = append(pts, at(math.Cos(a)*0.09, math.Sin(a)*0.09+0.04))
		}
		for i := 10; i >= 0; i-- {
			a := math.Pi*1.05 + math.Pi*0.9*float64(i)/10
			pts = append(pts, at(math.Cos(a)*0.06, math.Sin(a)*0.035+0.065))
		}
		m.Face(pc.Mix(hexc(0x8a6a44), 0.4), pts...)
		return 0
	case 7:
		// 8자(위아래 둥근 두 쪽, 허리가 잘록)
		m.SetMat(MatFur)
		var pts []V3
		for i := 0; i <= 10; i++ {
			a := -0.25 + (math.Pi+0.5)*float64(i)/10
			pts = append(pts, at(math.Cos(a)*0.07, 0.06+math.Sin(a)*0.06))
		}
		for i := 0; i <= 10; i++ {
			a := math.Pi - 0.25 + (math.Pi+0.5)*float64(i)/10
			pts = append(pts, at(math.Cos(a)*0.075, -0.06+math.Sin(a)*0.065))
		}
		m.Face(rim, pts...)
		for i := range pts {
			pts[i] = off(lerp3(pts[i], at(0, 0), 0.15), 0.003)
		}
		m.Face(pc.Mix(light, 0.3), pts...)
		return 0
	}
	return -1
}

// ---- 유닛 외형 ----

func ancientLook(u *UnitData, l *Look, st *ArtStyle) {
	sk := st.ShieldK
	if sk == 0 {
		sk = 1
	}
	bare := st.Key == "egypt" || st.Key == "dongson" || st.Key == "india_anc"
	switch u.Int {
	case "A_cudgel_fighter":
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare = WClub, 0, HelmNone, 0, true
	case "A_stone_axe_fighter":
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Bare, l.Tier = WAxe, 0, HelmNone, 0, true, 1
	case "A_bronze_shortblade":
		l.Weapon, l.Shield, l.Armor, l.WLen = WSword, sk, 0.2, 0.75
	case "A_iron_blade_footman":
		l.Weapon, l.Shield, l.Armor, l.WLen, l.Tier = WSword, sk, 0.4, 1.05, 1
	case "A_heavy_cohort_footman":
		l.Weapon, l.Shield, l.Armor, l.WLen, l.Tier, l.Plume = WSword, 3, 0.7, 0.9, 2, true
	case "A_bronze_shield_spearman", "A_close_order_spearman", "A_guard_close_order_spearman":
		l.Weapon, l.Armor = WSpear, 0.5
		l.Shield = ternI(sk == 1, 4, sk)
		if u.Int == "A_close_order_spearman" {
			l.Weapon, l.Armor, l.Tier, l.WLen = WPike, 0.6, 1, 1.15
		}
		if u.Int == "A_guard_close_order_spearman" {
			l.Armor, l.Tier, l.Plume, l.Cape = 0.8, 2, true, true
		}
	case "A_sling_thrower", "A_sling_thrower_v":
		l.Weapon, l.Shield, l.Helm, l.Armor = WSling, 0, HelmNone, 0
		if u.Int == "A_sling_thrower_v" {
			l.Helm, l.Tier, l.Armor = HelmCap, 1, 0.1
		}
	case "A_short_bow_shooter":
		l.Weapon, l.Helm, l.Armor = WBow, HelmNone, 0
	case "A_stiff_bow_shooter":
		l.Weapon, l.Armor, l.Tier = WBow, 0.15, 1
	case "A_horn_bow_shooter":
		l.Weapon, l.Armor, l.Tier, l.WLen = WBow, 0.3, 2, 1.1
	case "A_horseback_shooter", "A_armoured_horseback_shooter":
		l.Mount, l.Weapon, l.Armor = MHorse, WBow, 0.1
		if u.Int == "A_armoured_horseback_shooter" {
			l.Armor, l.Tier = 0.45, 1
		}
	case "A_elephant_back_shooter", "A_elephant_back_shooter_v":
		l.Mount, l.Howdah, l.Weapon = MElephant, 1, WBow
	case "A_outrider":
		l.Mount, l.Weapon, l.Armor, l.Helm, l.Shield = MHorse, WJavelin, 0, HelmCap, 0
	case "A_spear_horseman":
		l.Mount, l.Weapon, l.Armor, l.Shield = MHorse, WSpear, 0.3, ternI(sk == 4, 4, 1)
	case "A_armoured_spear_horseman":
		l.Mount, l.Weapon, l.Armor, l.Shield, l.Tier = MHorse, WSpear, 0.6, ternI(sk == 4, 4, 1), 1
	case "A_scale_clad_spear_horseman":
		l.Mount, l.Weapon, l.Armor, l.Barding, l.Shield, l.Tier = MHorse, WLance, 1, true, 0, 2
	case "A_camel_trooper", "A_armoured_camel_trooper":
		l.Mount, l.Weapon, l.Armor = MCamel, WSpear, ternF(u.Int == "A_armoured_camel_trooper", 0.4, 0.15)
	case "A_battle_tusker", "A_armoured_battle_tusker", "A_paurava_elephant", "A_paurava_elephant_v":
		l.Mount, l.Weapon, l.Howdah = MElephant, WSpear, 0
		if u.Int != "A_battle_tusker" {
			l.Tier = 1
		}
	case "A_two_wheel_chariot":
		l.Mount, l.Cart, l.Weapon = MFoot, "chariot", WSpear
	case "A_blade_wheel_chariot":
		l.Mount, l.Cart, l.Weapon, l.Armor, l.Tier = MFoot, "scythe", WSpear, 0.5, 1
	case "A_chariot_shooter":
		l.Mount, l.Cart, l.Weapon = MFoot, "chariot", WBow
	case "A_rock_hurler", "A_great_rock_hurler", "A_siege_rock_hurler":
		l.Siege = "stonecart"
		l.Tier = map[string]int{"A_rock_hurler": 0, "A_great_rock_hurler": 1, "A_siege_rock_hurler": 2}[u.Int]
	case "A_great_bolt_bow":
		l.Siege = "boltcart"
	case "A_rapid_bolt_bow":
		l.Siege = "tower"
	case "A_priest":
		l.Robe, l.Weapon, l.Helm, l.Shield = true, WStaff, HelmNone, 0
	case "A_lookout_boat", "A_war_oarboat", "A_three_bank_oarship":
		l.Ship = "galley"
		l.Tier = map[string]int{"A_lookout_boat": 0, "A_war_oarboat": 1, "A_three_bank_oarship": 2}[u.Int]
	case "A_stone_engine_three_banker":
		l.Ship, l.Tier = "cattrireme", 1
	case "A_colossus_stone_ship":
		l.Ship, l.Tier = "juggernaut", 2
	case "A_flame_oarboat", "A_armoured_flame_oarboat":
		l.Ship, l.Tier = "fire", ternI(u.Int == "A_armoured_flame_oarboat", 1, 0)
	// 연대기 고유 유닛
	case "A_the_immortals", "A_the_immortals_v":
		l.Weapon, l.Shield, l.Helm, l.Armor = WSpear, 3, HelmHood, 0.35
	case "A_epibatai", "A_epibatai_v":
		l.Weapon, l.Shield, l.Helm, l.Armor = WSpear, 4, HelmCorinth, 0.45
	case "A_spartan_shield_spearman", "A_spartan_shield_spearman_v":
		l.Weapon, l.Shield, l.Helm, l.Armor, l.Cape = WSpear, 4, HelmCorinth, 0.65, true
	case "A_hetairoi", "A_hetairoi_v":
		l.Mount, l.Weapon, l.Helm, l.Armor, l.Shield, l.Cape = MHorse, WLance, HelmPhrygian, 0.6, 0, true
	case "A_rhomphaia_warrior", "A_rhomphaia_warrior_v":
		l.Weapon, l.Shield, l.Helm, l.Armor, l.WLen = WScimitar, 0, HelmPhrygian, 0.15, 1.5
	}
	if bare && l.Armor < 0.45 && !l.Robe && l.Mount == MFoot && l.Cart == "" && l.Siege == "" && l.Ship == "" {
		l.Bare = true
	}
	if l.Siege != "" || l.Ship != "" {
		l.Weapon, l.Shield = WNone, 0
	}
	ancHelm(u, l, st)
}

// ---- 배 ----

func ancientShip(m *Mesh, kind string, st *ArtStyle, pc RGB, anim float64, tier, id int, atk float64) bool {
	arch, ok := ancShipArch[st.Civ]
	if st.Civ == "nihon" && id == 9237 {
		// The old mission token "trireme" denotes the Wa reinforcements.
		arch, ok = aaHaniwa, true
	}
	if arch == aaMycenae && (kind == "galley" && tier >= 2 || kind == "cattrireme" || kind == "juggernaut") {
		arch = aaGreek
	}
	if !ok {
		return false
	}
	L, W, H := shipDims(kind)
	war := kind == "galley" || kind == "fire" || kind == "cattrireme" || kind == "juggernaut"
	if arch == aaKuphar && war {
		arch = aaHittite // 아시리아·바빌로니아의 전선은 페니키아 배였다(말머리 없이)
	}
	switch kind {
	case "cattrireme":
		L, W, H = 0.74, 0.22, 0.17
	case "juggernaut":
		L, W, H = 0.82, 0.27, 0.2
	case "cog", "transport":
		L, W, H = 0.6, 0.25, 0.19 // 둥근 상선
	}
	banks := 1
	switch {
	case kind == "galley":
		banks = min(3, 1+tier)
	case kind == "cattrireme" || kind == "juggernaut":
		banks = 3
	case kind == "fire":
		banks = 2
	}
	if arch == aaMinoan {
		banks = 1
	}
	wood := st.Wood.Mix(hexc(0x8a6a44), 0.25)
	cloth := sailCloth(st, hexc(0xf0e8d8))
	if kind == "fire" {
		cloth = hexc(0x7a3a24)
	}
	h := &hull{wood: wood, band: wood.Mix(pc, 0.35)}
	if st.Band != (RGB{}) {
		h.band = st.Band.Mix(pc, 0.35)
	}
	curSail.em, curSail.st = st.SailEm, st
	defer func() { curSail.em, curSail.st = 0, nil }()
	h.L, h.W, h.H = L, W, H
	if arch != aaKuphar {
		defer fitBoat(m, h, st, pc)
	}
	if (kind == "transport" || kind == "cog") && arch != aaKuphar {
		// Wait for the hull builder to apply its regional dimensions.
		defer civilianDeck(m, h, st, pc, kind, aCog)
	}
	gold := hexc(0xc8a040)
	bronze := hexc(0xb08040)
	switch arch {
	case aaEgypt:
		if war {
			ancEgyptWarship(m, h, kind, pc, anim, tier, cloth)
			break
		}
		h.bowUp, h.sternUp, h.full, h.bottom, h.strakes = 0.12, 0.2, 2.0, 0.25, 3
		h.wood = hexc(0x9a7a44)
		h.band = h.wood.Mix(pc, 0.4)
		h.draw(m)
		// 녹·청·적·백 띠와 이물 눈(수송·고깃배)
		m.Begin(1)
		m.SetMat(MatFlat)
		for i, c := range []RGB{hexc(0x2a8a5a), hexc(0x2a6aa8), hexc(0xa83a2a), hexc(0xf0ece0)} {
			fz := 0.25 + float64(i)*0.13
			for _, sd := range []float64{-1, 1} {
				a, b := h.pt(-0.7, sd, fz), h.pt(0.7, sd, fz)
				m.Face(c, a.Add(v3(0, sd*0.004, -0.008)), b.Add(v3(0, sd*0.004, -0.008)), b.Add(v3(0, sd*0.004, 0.008)), a.Add(v3(0, sd*0.004, 0.008)))
			}
		}
		eyes(m, h, 0.84)
		m.Begin(1)
		m.SetMat(MatThatch)
		// 파피루스 다발 끝: 이물은 위로, 고물은 안으로 말린 꽃
		bow := v3(L, 0, h.sheer(1))
		m.Rod(bow, bow.Add(v3(0.06, 0, 0.12)), 0.03, 0.02, 6, h.wood)
		m.Lathe(bow.X+0.06, 0, bow.Z+0.12, 0.06, [][2]float64{{0, 0.015}, {1, 0.045}}, 8, hexc(0x8aa04a), false)
		st0 := v3(-L, 0, h.sheer(-1))
		m.Rod(st0, st0.Add(v3(-0.05, 0, 0.12)), 0.03, 0.02, 6, h.wood)
		m.Rod(st0.Add(v3(-0.05, 0, 0.12)), st0.Add(v3(0.02, 0, 0.2)), 0.02, 0.012, 6, h.wood)
		m.Lathe(st0.X+0.02, 0, st0.Z+0.12, 0.08, [][2]float64{{0, 0.04}, {1, 0.012}}, 8, hexc(0x8aa04a), false)
		// 키잡이 노 둘
		m.SetMat(MatPlank)
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(-L*0.8, sd*W*0.7, H+0.1), v3(-L*1.05, sd*W*1.1, -0.04), 0.008, 0.008, 3, h.wood)
		}
		// 갑판 위 정자(채색 띠)
		if kind != "fishing" && kind != "transport" {
			m.SetMat(MatPlank)
			m.Box(-L*0.55, -W*0.5, H-0.02, -L*0.2, W*0.5, H+0.12, h.wood.Scale(0.9), h.wood)
			m.SetMat(MatFlat)
			m.Face(hexc(0x2a6ab0), v3(-L*0.55, W*0.501, H+0.06), v3(-L*0.2, W*0.501, H+0.06), v3(-L*0.2, W*0.501, H+0.1), v3(-L*0.55, W*0.501, H+0.1))
		}
		// 넓고 낮은 사각 돛(아래 활대)
		mh := ternF(kind == "fishing", 0.42, 0.62)
		mast(m, 0.05, H-0.03, mh, 0.014, h.wood)
		squareSail(m, 0.05, H+0.12, H+mh-0.02, ternF(kind == "fishing", 0.18, 0.32), cloth, pc, ternI(war, 3, 0), h.wood)
		m.SetMat(MatLog)
		m.Rod(v3(0.05, -0.33, H+0.12), v3(0.05, 0.33, H+0.12), 0.008, 0.008, 4, h.wood.Scale(0.75))
		if kind != "fishing" {
			ancOars(m, h, 7+tier, -L*0.5, L*0.55, 0.15, anim, h.wood)
		}
	case aaReed:
		ancReedBoat(m, h, kind, st, pc, anim, tier, war)
	case aaKuphar:
		ancKuphar(m, kind, pc, anim)
		return true
	case aaMerchant:
		ancMerchant(m, h, kind, st, pc, anim, tier, war, cloth)
	case aaPlank, aaLongCanoe:
		ancEastBoat(m, h, arch, kind, st, pc, anim, tier, war)
	case aaBird, aaHaniwa:
		h.bowUp, h.sternUp, h.full, h.strakes = 0.2, 0.2, 2.2, 2
		if arch == aaHaniwa {
			h.bowUp, h.sternUp = 0.1, 0.1
		}
		h.draw(m)
		m.Begin(1)
		m.SetMat(MatPlank)
		if arch == aaBird {
			// 새머리 이물(긴 부리)과 갈라져 솟은 깃털 고물, 가운데 궁수 단(동선 북의 배 그림)
			bow := v3(L, 0, h.sheer(1))
			m.Rod(bow, bow.Add(v3(0.03, 0, 0.12)), 0.022, 0.018, 6, h.wood)
			m.Sphere(bow.X+0.04, 0, bow.Z+0.14, 0.03, 6, h.wood.Scale(1.1))
			m.Rod(v3(bow.X+0.06, 0, bow.Z+0.14), v3(bow.X+0.2, 0, bow.Z+0.11), 0.012, 0.002, 4, gold)
			m.SetMat(MatFlat)
			for _, sd := range []float64{-1, 1} {
				m.Sphere(bow.X+0.05, sd*0.02, bow.Z+0.155, 0.006, 4, hexc(0x1a1410))
			}
			m.SetMat(MatPlank)
			if war {
				m.Box(-L*0.05, -W*0.4, H, L*0.15, W*0.4, H+0.08, h.wood.Scale(0.9), h.wood)
			}
			sz := h.sheer(-1)
			for i := -1; i <= 1; i++ {
				m.Face(hexc(0xe8dcc0), v3(-L, 0, sz), v3(-L-0.1, float64(i)*0.04, sz+0.14), v3(-L-0.05, float64(i)*0.04, sz+0.16))
			}
			paddles(m, h, 6+tier, anim, h.wood, st.Skin)
			if war {
				bronzeDrum(m, -L*0.15, 0, H-0.02, 0.05, 0.05, hexc(0xa8884a))
			}
		} else {
			// 하니와 배: 이물·고물 판이 두 갈래로 솟는다
			for _, e := range []float64{1, -1} {
				z := h.sheer(e)
				x := e * L
				m.Face(h.wood.Scale(0.9), v3(x, -0.03, z-0.04), v3(x, 0.03, z-0.04), v3(x+e*0.06, 0.03, z+0.12), v3(x+e*0.06, -0.03, z+0.12))
				m.Face(h.wood, v3(x-e*0.04, -W*0.6, z-0.02), v3(x-e*0.04, W*0.6, z-0.02), v3(x-e*0.02, W*0.7, z+0.08), v3(x-e*0.02, -W*0.7, z+0.08))
			}
			paddles(m, h, 6+tier, anim, h.wood, st.Skin)
			if kind != "fishing" && samgukCiv60(st.Civ) {
				samgukMatSail60(m, h, st, pc, tier)
			} else if war && st.Civ == "yamato_court" && id >= 95100 && id <= 95151 {
				// 갑판의 일산(둥근 덮개)과 세운 큰칼(다카라즈카 1호분 배 하니와)
				m.SetMat(MatFlat)
				m.Rod(v3(-L*0.2, 0, H), v3(-L*0.2, 0, H+0.3), 0.007, 0.007, 4, h.wood.Scale(0.7))
				m.SetMat(MatCloth)
				m.Lathe(-L*0.2, 0, H+0.26, 0.06, [][2]float64{{0, 0.12}, {0.5, 0.09}, {1, 0.01}}, 10, hexc(0xa8402a), true)
				m.SetMat(MatMetal)
				m.Rod(v3(L*0.25, 0, H), v3(L*0.25, 0, H+0.22), 0.01, 0.006, 4, hexc(0xb8bcc0))
				m.Rod(v3(L*0.25, -0.03, H+0.05), v3(L*0.25, 0.03, H+0.05), 0.006, 0.006, 3, hexc(0xc8a040))
			}
		}
		if war && arch == aaHaniwa && (st.Civ == "yamato_court" || st.Civ == "nihon") {
			fightingBenches(m, h, pc, min(tier, 1))
			if tier > 1 {
				shieldRow(m, h, 6, pc, h.wood.Scale(1.6), .036)
			}
		}
		// 동선 카누·하니와 배는 돛이 없다(노·패들만)
	default: // 지중해(그리스·페니키아·미노아)
		h.bowUp, h.sternUp, h.full, h.strakes = 0.02, 0.12, 2.6, 3
		if kind == "cog" || kind == "transport" {
			h.bowUp, h.sternUp, h.full = 0.06, 0.1, 2.2
		}
		switch arch {
		case aaMinoan:
			h.bowUp, h.sternUp = 0.03, 0.2
			h.band = hexc(0x2a6aa0).Mix(pc, 0.25)
		case aaMycenae:
			h.bowUp, h.sternUp, h.full = 0.1, 0.12, 2.3
			h.wood, h.band = hexc(0x2a2420), hexc(0x8a3a2a).Mix(pc, 0.3)
		case aaRoman:
			h.sternUp = 0.16
			h.wood, h.band = hexc(0x2a2420), hexc(0x9a2a24).Mix(pc, 0.3)
		case aaPunic:
			h.sternUp = 0.18
			h.band = hexc(0xa8322a).Mix(pc, 0.3)
		case aaThrace:
			h.L, h.W = L*0.82, W*0.85
			L, W = h.L, h.W
			h.bowUp, h.sternUp = 0.06, 0.08
		case aaGreek:
			if st.Civ == "athens" || st.Civ == "lakedaimon" {
				h.wood = hexc(0x2a2420) // 타르 바른 검은 삼단노선
			}
		}
		h.draw(m)
		m.Begin(1)
		if war && arch != aaMycenae && arch != aaThrace && arch != aaMinoan {
			// 청동 충각(물 높이로 뻗은 부리)
			m.SetMat(MatMetal)
			m.Rod(v3(L*0.92, 0, H*0.35), v3(L*1.22, 0, H*0.22), 0.035, 0.012, 6, bronze)
			m.Rod(v3(L*1.02, 0, H*0.62), v3(L*1.12, 0, H*0.58), 0.015, 0.008, 4, bronze)
		}
		m.SetMat(MatPlank)
		sz := h.sheer(-1)
		switch arch {
		case aaPhoen:
			// 말머리 이물(히포스)과 물고기 꼬리 고물
			bz := h.sheer(1)
			if war {
				m.SetMat(MatMetal)
				m.Rod(v3(L*.91, 0, H*.34), v3(L*1.2, 0, H*.26), .046, .022, 6, bronze)
				m.SetMat(MatPlank)
			} else {
				m.Rod(v3(L, 0, bz), v3(L*1.04, 0, bz+.12), .02, .016, 6, h.wood)
				m.Ellipsoid(v3(L*1.03, 0, bz+.12), v3(L*1.12, 0, bz+.1), .025, 6, h.wood.Scale(1.1))
			}
			m.Rod(v3(-L, 0, sz), v3(-L*1.08, 0, sz+0.14), 0.02, 0.01, 5, h.wood)
			for _, sd := range []float64{-1, 1} {
				m.Face(h.wood.Scale(0.9), v3(-L*1.08, 0, sz+0.14), v3(-L*1.02, sd*0.06, sz+0.2), v3(-L*1.12, sd*0.03, sz+0.22))
			}
			if war {
				shieldRow(m, h, 7, pc, gold, 0.022)
			}
		case aaMinoan:
			// 이물: 앞으로 수평으로 뻗은 막대 끝에 꽃 장식, 고물은 높이 휘어 오름, 고물 차양 상자(이크리아)
			bz := h.sheer(1)
			m.Rod(v3(L, 0, bz-0.02), v3(L*1.2, 0, bz-0.01), 0.012, 0.01, 4, h.wood)
			m.SetMat(MatFlat)
			for k := 0; k < 6; k++ {
				a := float64(k) / 6 * 2 * math.Pi
				m.Rod(v3(L*1.2, 0, bz), v3(L*1.2+math.Cos(a)*0.012, math.Sin(a)*0.025, bz+math.Cos(a)*0.025), 0.006, 0.003, 3, hexc(0xe8c040))
			}
			m.SetMat(MatPlank)
			m.Rod(v3(-L, 0, sz), v3(-L*1.06, 0, sz+0.1), 0.02, 0.012, 5, h.wood)
			m.Rod(v3(-L*1.06, 0, sz+0.1), v3(-L*1.0, 0, sz+0.17), 0.012, 0.006, 5, h.wood)
			m.SetMat(MatCloth)
			m.Box(-L*0.82, -W*0.55, H-0.01, -L*ternF(kind == "transport", .69, .6), W*0.55, H+0.08, hexc(0xe8dcc0), hexc(0xd8a838))
			m.SetMat(MatFlat)
			// 선체 옆 흰 나선·꽃 띠
			for i := 0; i < 7; i++ {
				t := -0.65 + float64(i)*0.22
				for _, sd := range []float64{-1, 1} {
					p := h.pt(t, sd, 0.4)
					m.Sphere(p.X, p.Y+sd*0.004, p.Z, 0.013, 5, ternRGB(i%2 == 0, hexc(0xf0e6d0), hexc(0xe8c040)))
				}
			}
			m.SetMat(MatPlank)
		case aaMycenae:
			// 양끝에 솟은 기둥 + 새머리(둥근 머리와 앞으로 뾰족한 부리), 이물·고물 낮은 성채
			for _, e := range []float64{1, -1} {
				z := h.sheer(e)
				x := e * L
				top := v3(x+e*0.03, 0, z+0.14)
				m.Rod(v3(x, 0, z-0.02), top, 0.018, 0.014, 5, h.wood)
				m.Sphere(top.X, 0, top.Z+0.015, 0.024, 6, h.wood.Scale(1.4))
				m.Rod(v3(top.X+e*0.015, 0, top.Z+0.015), v3(top.X+e*0.07, 0, top.Z+0.005), 0.01, 0.002, 4, hexc(0xc8a040))
				m.SetMat(MatFlat)
				m.Sphere(top.X+e*0.012, 0.018, top.Z+0.022, 0.006, 4, hexc(0xf0e8d0))
				m.Sphere(top.X+e*0.012, -0.018, top.Z+0.022, 0.006, 4, hexc(0xf0e8d0))
				m.SetMat(MatPlank)
				x0, x1 := e*L*0.62, e*L*0.88
				m.Box(math.Min(x0, x1), -W*0.5, H-0.01, math.Max(x0, x1), W*0.5, H+0.05, h.wood.Scale(1.3), h.band)
			}
			m.Rod(v3(-L*0.62, 0, H+0.04), v3(L*0.62, 0, H+0.04), 0.008, 0.008, 4, h.band)
		case aaRoman:
			// 거위목 고물(케니스쿠스)과 붉은 띠, 이물 위 작은 탑
			m.Rod(v3(-L, 0, sz), v3(-L*1.08, 0, sz+0.12), 0.022, 0.014, 5, h.wood)
			m.Rod(v3(-L*1.08, 0, sz+0.12), v3(-L*1.03, 0, sz+0.2), 0.014, 0.01, 5, hexc(0xc8a040))
			m.Sphere(-L*1.02, 0, sz+0.21, 0.018, 5, hexc(0xc8a040))
			eyes(m, h, 0.86)
			if tier >= 1 && kind == "galley" {
				castleBox(m, L*0.45, L*0.7, W*0.6, H-0.02, H+0.1, h.wood.Scale(1.4), pc, true)
			}
		case aaPunic:
			// 고물 소용돌이: 위로 솟아 안으로 말린 판
			for k := 0; k < 6; k++ {
				a0 := float64(k) * 0.6
				a1 := float64(k+1) * 0.6
				r0, r1 := 0.1-0.013*float64(k), 0.1-0.013*float64(k+1)
				p0 := v3(-L*1.02-math.Sin(a0)*r0, 0, sz+0.1-math.Cos(a0)*r0+0.1)
				p1 := v3(-L*1.02-math.Sin(a1)*r1, 0, sz+0.1-math.Cos(a1)*r1+0.1)
				m.Rod(p0, p1, 0.016-0.0015*float64(k), 0.016-0.0015*float64(k+1), 5, h.band)
			}
			m.Rod(v3(-L, 0, sz), v3(-L*1.02, 0, sz+0.1), 0.02, 0.016, 5, h.wood)
			eyes(m, h, 0.86)
		case aaThrace:
			// 작은 연안 노선: 낮은 이물·고물 기둥
			m.Rod(v3(L, 0, h.sheer(1)), v3(L*1.04, 0, h.sheer(1)+0.08), 0.014, 0.01, 4, h.wood)
			m.Rod(v3(-L, 0, sz), v3(-L*1.05, 0, sz+0.1), 0.014, 0.008, 4, h.wood)
		case aaHittite:
			// 우가리트형: 곧게 솟은 이물 기둥과 휜 고물(말머리 없음), 방패 줄
			bz := h.sheer(1)
			m.Rod(v3(L, 0, bz), v3(L*1.03, 0, bz+0.14), 0.02, 0.014, 5, h.wood)
			m.Rod(v3(-L, 0, sz), v3(-L*1.08, 0, sz+0.14), 0.02, 0.01, 5, h.wood)
			m.Rod(v3(-L*1.08, 0, sz+0.14), v3(-L*1.02, 0, sz+0.2), 0.01, 0.006, 4, h.wood)
			if war {
				shieldRow(m, h, 7, pc, hexc(0x8a3a2a), 0.022)
			}
		default:
			// 그리스: 뱃머리 눈, 부채꼴로 휜 고물 장식(아플라스톤)
			eyes(m, h, 0.86)
			for i := 0; i < 3; i++ {
				dy := float64(i-1) * 0.02
				m.Rod(v3(-L*0.98, dy, sz), v3(-L*1.08, dy, sz+0.12), 0.012, 0.009, 4, h.wood)
				m.Rod(v3(-L*1.08, dy, sz+0.12), v3(-L*1.0+float64(i)*0.02, dy*1.5, sz+0.22), 0.009, 0.005, 4, h.wood)
			}
		}
		// 돛대와 사각 돛
		mh := ternF(kind == "fishing", 0.42, ternF(kind == "juggernaut", 0.72, 0.62))
		mast(m, 0.04, H-0.03, mh, 0.014, h.wood)
		em := 0
		if arch == aaPhoen && war {
			em = 2
		} else if war {
			em = 3
		}
		squareSail(m, 0.04, H+0.16, H+mh-0.02, ternF(kind == "fishing", 0.16, ternF(war, 0.27, 0.3)), cloth, pc, em, h.wood)
		if kind == "fishing" {
			m.SetMat(MatFlat)
			m.Rod(v3(-0.1, 0.05, h.H), v3(-0.4, 0.25, h.H+0.22), 0.006, 0.004, 3, h.wood)
			m.Rod(v3(-0.4, 0.25, h.H+0.22), v3(-0.45, 0.3, -0.02), 0.002, 0.002, 3, hexc(0xe0e0d0))
			return true
		}
		if kind == "cog" || kind == "transport" {
			ancOars(m, h, 5, -L*0.4, L*0.4, 0.2, anim, h.wood)
			return true
		}
	}
	if war && arch != aaEgypt && arch != aaBird && arch != aaHaniwa && arch != aaReed && arch != aaMerchant && arch != aaPlank && arch != aaLongCanoe {
		n := 7 + tier
		for b := 0; b < banks; b++ {
			ancOars(m, h, n, -L*0.55, L*0.6, 0.16+0.14*float64(b), anim+float64(b)*0.3, h.wood)
		}
		if banks >= 3 {
			// 노받이(파렉세이레시아): 뱃전 밖으로 튀어나온 상자
			m.Begin(1)
			m.SetMat(MatPlank)
			for _, sd := range []float64{-1, 1} {
				y := sd * (W + 0.025)
				m.Box(-L*0.6, math.Min(y, y+sd*0.03), H-0.05, L*0.62, math.Max(y, y+sd*0.03), H-0.01, h.band, h.wood)
			}
		}
	}
	if id == 95135 {
		agrippaDeck(m, h, pc)
	}
	if arch == aaMinoan && kind == "galley" && tier > 0 || arch == aaEgypt && kind == "galley" && tier >= 2 {
		deckBowmen(m, h, st.Skin, pc, 2*tier, atk)
	}
	switch kind {
	case "cattrireme", "juggernaut":
		if arch == aaMinoan {
			deckBowmen(m, h, st.Skin, pc, ternI(kind == "juggernaut", 6, 4), atk)
		} else {
			deckStoneEngine(m, h, kind == "juggernaut", atk)
			if kind == "juggernaut" {
				castleBox(m, -L*.75, -L*.45, W*.65, H-.02, H+.14, h.wood, pc, true)
			}
		}
	case "fire":
		for _, sd := range []float64{-1, 1} {
			deckJar(m, L*.39, W*.42*sd, H-.033, hexc(0xb05c32))
		}
		m.Begin(1)
		m.SetMat(MatFlat)
		m.Rod(v3(L*0.85, 0, H), v3(L*1.05, 0, H+0.14), 0.006, 0.006, 3, h.wood)
		m.Glow(hexc(0xff7a1a), v3(L*1.0, 0, H+0.12), v3(L*1.1, 0.03, H+0.15), v3(L*1.05, 0, H+0.26))
		m.Glow(hexc(0xffe080), v3(L*1.02, 0, H+0.13), v3(L*1.08, 0.02, H+0.15), v3(L*1.05, 0, H+0.2))
	}
	shipFlag(m, -L*0.85, 0, h.sheer(-0.85), 0.2, pc)
	return true
}

// ancOars: frac 높이(뱃전에서 바닥 쪽 비율)에 한 줄 노
func ancOars(m *Mesh, h *hull, n int, x0, x1, frac, anim float64, wood RGB) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	for i := 0; i < n; i++ {
		x := x0 + (x1-x0)*float64(i)/math.Max(1, float64(n-1))
		t := x / h.L
		sw := math.Sin(anim) * 0.06
		for _, side := range []float64{-1, 1} {
			p := h.pt(t, side, frac)
			m.Rod(p, v3(x-0.04+sw, side*(h.half(t)+0.2+frac*0.1), -0.03), 0.005, 0.005, 3, wood)
		}
	}
	m.SetMat(old)
}

// ---- 대기념물 ----

func ancientWonder(m *Mesh, civ *CivData, pc RGB) bool {
	st := styleOf(civ)
	stone := st.Stone
	sand := hexc(0xe6d6b0)
	water := hexc(0x3a6a8a)
	switch civ.Wonder.Recipe {
	case "pyramid":
		// 기자: 큰 피라미드(금빛 머릿돌), 작은 피라미드, 스핑크스
		m.Begin(0)
		m.Box(0.05, 0.05, 0, 4.95, 4.95, 0.05, sand, sand)
		m.Begin(1)
		m.SetMat(MatCut)
		lime := hexc(0xeee2c4)
		m.Pyramid(0.3, 0.3, 3.5, 3.5, 0.05, 2.5, lime)
		m.SetMat(MatMetal)
		m.Pyramid(1.73, 1.73, 2.07, 2.07, 2.3, 0.27, cGold)
		m.Begin(2)
		m.SetMat(MatCut)
		m.Pyramid(3.7, 0.4, 4.7, 1.4, 0.05, 0.8, lime.Scale(0.95))
		m.Pyramid(0.4, 3.75, 1.3, 4.65, 0.05, 0.7, lime.Scale(0.95))
		m.Begin(3)
		// 스핑크스
		sc := hexc(0xd8b880)
		m.Box(3.4, 3.7, 0.05, 4.4, 4.0, 0.3, sc, sc)
		m.Box(4.0, 3.72, 0.05, 4.65, 3.82, 0.12, sc, sc)
		m.Box(4.0, 3.88, 0.05, 4.65, 3.98, 0.12, sc, sc)
		m.Box(4.05, 3.72, 0.25, 4.35, 3.98, 0.58, sc, sc)
		m.SetMat(MatCloth)
		m.Face(hexc(0x2a5aa8), v3(4.05, 3.7, 0.58), v3(4.05, 4.0, 0.58), v3(4.0, 4.05, 0.3), v3(4.0, 3.65, 0.3))
		obelisk(m, 4.6, 2.6, 1.0, hexc(0xc88a6a))
	case "greek_temple":
		m.Begin(0)
		m.SetMat(MatStone)
		m.Box(0.1, 0.1, 0, 4.9, 4.9, 0.08, cGrey, cGrey)
		greekTemple(m, st, 0.6, 1.1, 4.4, 3.9, 1.35, 8)
		m.Begin(3)
		m.SetMat(MatMetal)
		// 신상 앞 청동 제단
		m.Box(4.6, 2.3, 0.08, 4.85, 2.7, 0.3, hexc(0xb08a4a), hexc(0xb08a4a))
	case "acropolis":
		// 아크로폴리스: 바위 언덕 위 파르테논, 앞의 문(프로필라이아)
		m.Begin(0)
		m.SetMat(MatRock)
		m.Lathe(2.5, 2.5, 0, 0.55, [][2]float64{{0, 2.45}, {0.7, 2.3}, {1, 2.2}}, 8, hexc(0x9a9488), true)
		m.Begin(1)
		m.SetMat(MatMarble)
		cm := st.Stone.Mix(hexc(0xfffaf0), 0.3)
		sub := NewMesh()
		greekTemple(sub, st, 0.8, 1.3, 3.8, 3.7, 1.15, 8)
		sub.Transform(func(p V3) V3 { return p.Add(v3(0, 0, 0.55)) })
		m.Append(sub)
		m.Begin(2)
		for _, y := range []float64{2.2, 2.8} {
			m.Box(4.2, y-0.25, 0.55, 4.6, y+0.25, 1.0, cm, cm)
		}
		m.Face(cm.Scale(0.85), v3(4.95, 2.2, 0), v3(4.95, 2.8, 0), v3(4.3, 2.8, 0.55), v3(4.3, 2.2, 0.55))
	case "orthia":
		// 아르테미스 오르티아 성소: 도리스식 작은 신전, 큰 제단, 반원 관람석
		m.Begin(0)
		m.SetMat(MatStone)
		m.Box(0.1, 0.1, 0, 4.9, 4.9, 0.06, cGrey, cGrey)
		greekTemple(m, st, 0.5, 0.7, 2.6, 2.3, 0.9, 6)
		m.Begin(2)
		m.SetMat(MatCut)
		m.Box(3.4, 1.0, 0.06, 4.3, 2.0, 0.4, st.Stone, st.Stone)
		m.Glow(hexc(0xff8a20), v3(3.7, 1.5, 0.4), v3(4.0, 1.5, 0.4), v3(3.85, 1.5, 0.65))
		m.SetMat(MatStone)
		// 계단식 관람석
		for k := 0; k < 4; k++ {
			m.Box(2.9, 3.0+float64(k)*0.3, 0.06, 4.7, 3.3+float64(k)*0.3, 0.12+float64(k)*0.1, st.Stone.Scale(0.95), st.Stone)
		}
	case "aigai":
		// 아이가이 궁전: 열주 안뜰을 둘러싼 2층 회랑
		m.Begin(0)
		m.SetMat(MatCut)
		m.Box(0.2, 0.2, 0, 4.8, 4.8, 0.12, st.Stone, st.Stone)
		wl := st.Wall
		m.Begin(1)
		m.SetMat(MatPlaster)
		for _, w := range [][4]float64{{0.3, 0.3, 4.7, 1.1}, {0.3, 0.3, 1.1, 4.7}, {0.3, 3.9, 4.7, 4.7}, {3.9, 0.3, 4.7, 4.7}} {
			m.Box(w[0], w[1], 0.12, w[2], w[3], 1.1, wl, wl)
		}
		m.SetMat(MatMarble)
		cm := st.Stone.Mix(hexc(0xfffaf0), 0.3)
		for u := 1.25; u < 3.8; u += 0.32 {
			for _, p := range [][2]float64{{u, 1.2}, {1.2, u}, {u, 3.8}, {3.8, u}} {
				m.Lathe(p[0], p[1], 0.12, 0.88, [][2]float64{{0, 0.045}, {0.9, 0.038}, {1, 0.05}}, 8, cm, true)
			}
		}
		m.Begin(2)
		m.SetMat(MatTile)
		for _, w := range [][4]float64{{0.25, 0.25, 4.75, 1.3}, {0.25, 3.7, 4.75, 4.75}} {
			m.GableX(w[0], w[1], w[2], w[3], 1.1, 0.35, 0.05, st.Roof, wl)
		}
		for _, w := range [][4]float64{{0.25, 1.3, 1.3, 3.7}, {3.7, 1.3, 4.75, 3.7}} {
			m.GableY(w[0], w[1], w[2], w[3], 1.1, 0.35, 0.05, st.Roof, wl)
		}
		m.Begin(3)
		m.SetMat(MatFlat)
		m.Face(hexc(0xc8a060), v3(1.4, 1.4, 0.13), v3(3.6, 1.4, 0.13), v3(3.6, 3.6, 0.13), v3(1.4, 3.6, 0.13))
		m.Face(st.Accent, v3(2.2, 2.2, 0.135), v3(2.8, 2.2, 0.135), v3(2.8, 2.8, 0.135), v3(2.2, 2.8, 0.135))
	case "cyrus_tomb":
		// 파사르가대: 여섯 단 기단 위 맞배 돌방(키루스의 무덤), 둘레 정원 물길
		m.Begin(0)
		m.Box(0.05, 0.05, 0, 4.95, 4.95, 0.04, hexc(0x7a8a4a), hexc(0x7a8a4a))
		m.SetMat(MatFlat)
		for _, w := range [][4]float64{{0.3, 0.3, 4.7, 0.42}, {0.3, 4.58, 4.7, 4.7}, {0.3, 0.3, 0.42, 4.7}, {4.58, 0.3, 4.7, 4.7}} {
			m.Face(water, v3(w[0], w[1], 0.045), v3(w[2], w[1], 0.045), v3(w[2], w[3], 0.045), v3(w[0], w[3], 0.045))
		}
		m.Begin(1)
		m.SetMat(MatCut)
		tc := hexc(0xd8ccb0)
		top := 0.04
		for i := 0; i < 6; i++ {
			f := float64(i) * 0.2
			hh := ternF(i < 3, 0.24, 0.16)
			m.Box(1.0+f, 1.0+f, top, 4.0-f, 4.0-f, top+hh, tc.Scale(1-0.02*float64(i%2)), tc)
			top += hh
		}
		m.Begin(2)
		m.Box(1.9, 2.0, top, 3.1, 3.0, top+0.75, tc, tc)
		m.GableX(1.85, 1.95, 3.15, 3.05, top+0.75, 0.38, 0.05, tc.Scale(0.95), tc)
		m.SetMat(MatFlat)
		m.Face(hexc(0x1a1410), v3(3.11, 2.35, top), v3(3.11, 2.65, top), v3(3.11, 2.65, top+0.45), v3(3.11, 2.35, top+0.45))
		m.Begin(3)
		m.SetMat(MatLeaf)
		for _, p := range [][2]float64{{0.7, 0.7}, {4.3, 0.7}, {0.7, 4.3}, {4.3, 4.3}} {
			m.Cone(p[0], p[1], 0.04, 0.9, 0.18, 8, hexc(0x3a6a2a))
		}
	case "apadana":
		// 페르세폴리스: 높은 기단과 계단, 기둥 숲, 계단 흉벽
		m.Begin(0)
		m.SetMat(MatCut)
		m.Box(0.1, 0.1, 0, 4.9, 4.9, 0.4, stone, stone.Scale(1.04))
		for i := 0; i < 4; i++ {
			f := float64(i) * 0.1
			m.Box(4.9, 1.6, 0, 5.0+0.3-f, 3.4, 0.1*float64(i+1), stone.Scale(0.95), stone)
		}
		m.Begin(1)
		hc := stone.Mix(hexc(0xfff4e0), 0.15)
		for i := 0; i < 6; i++ {
			for j := 0; j < 6; j++ {
				x, y := 0.75+float64(i)*0.62, 0.75+float64(j)*0.62
				m.Lathe(x, y, 0.4, 1.6, [][2]float64{{0, 0.07}, {0.06, 0.05}, {1, 0.045}}, 8, hc, true)
				m.Box(x-0.06, y-0.13, 1.9, x+0.06, y+0.13, 2.05, hc.Scale(0.9), hc)
			}
		}
		m.Begin(2)
		m.SetMat(MatMud)
		m.Box(0.5, 0.5, 2.05, 4.5, 4.5, 2.2, hexc(0x6a4a2a), st.Roof)
		m.SetMat(MatCut)
		for u := 0.55; u < 4.4; u += 0.26 {
			for _, p := range [][2]float64{{u, 4.42}, {4.42, u}, {u, 0.5}, {0.5, u}} {
				m.Box(p[0], p[1], 2.2, p[0]+0.12, p[1]+0.08, 2.28, hc, hc)
				m.Box(p[0]+0.03, p[1], 2.28, p[0]+0.09, p[1]+0.08, 2.36, hc, hc)
			}
		}
		m.SetMat(MatTile)
		band(m, st.Roof2, 0.5, 0.5, 4.5, 4.5, 2.05, 2.15, 0)
	case "ziggurat":
		// 지구라트: 흙벽돌 계단 탑, 앞 세 갈래 계단, 꼭대기 신전(바빌론은 일곱 층, 푸른 신전)
		babylon := civ.Key == "babylon"
		m.Begin(0)
		m.Box(0.05, 0.05, 0, 4.95, 4.95, 0.05, sand, sand)
		m.Begin(1)
		m.SetMat(MatBrick)
		brick := hexc(0xb88a5a)
		steps, sh := 3, 0.55
		if babylon {
			steps, sh = 6, 0.36
		}
		top := steppedPyramid(m, 0.4, 0.4, 4.6, 4.6, steps, sh, brick)
		m.Begin(2)
		m.SetMat(MatCut)
		m.Face(brick.Scale(0.85), v3(4.9, 2.3, 0.05), v3(4.9, 2.7, 0.05), v3(3.4, 2.7, top*0.8), v3(3.4, 2.3, top*0.8))
		m.Face(brick.Scale(0.8), v3(4.7, 0.9, 0.05), v3(4.7, 1.2, 0.05), v3(4.0, 1.9, sh), v3(4.0, 1.6, sh))
		m.Face(brick.Scale(0.8), v3(4.7, 3.8, 0.05), v3(4.7, 4.1, 0.05), v3(4.0, 3.4, sh), v3(4.0, 3.1, sh))
		in := 0.4 + 4.2*0.35*float64(steps-1)/float64(steps)
		m.Begin(3)
		m.SetMat(ternMat(babylon, MatTile, MatMud))
		sc := ternRGB(babylon, hexc(0x2a4aa8), hexc(0xd8c49a))
		m.Box(in+0.1, in+0.1, top, 5-in-0.1, 5-in-0.1, top+0.5, sc, sc)
		m.SetMat(MatFlat)
		m.Face(hexc(0x1a1410), v3(5-in-0.099, 2.35, top), v3(5-in-0.099, 2.65, top), v3(5-in-0.099, 2.65, top+0.35), v3(5-in-0.099, 2.35, top+0.35))
		if babylon {
			m.SetMat(MatMetal)
			m.Box(in+0.05, in+0.05, top+0.5, 5-in-0.05, 5-in-0.05, top+0.56, cGold, cGold)
		}
	case "assyrian_palace":
		// 니네베: 계단 흉벽의 성벽, 날개 달린 황소(라마수) 둘이 지키는 문, 뒤의 작은 지구라트
		m.Begin(0)
		m.Box(0.05, 0.05, 0, 4.95, 4.95, 0.05, sand, sand)
		m.Begin(1)
		m.SetMat(MatBrick)
		brick := hexc(0xc0a07a)
		m.Box(0.4, 0.4, 0.05, 4.4, 4.4, 1.1, brick, brick)
		m.SetMat(MatFlat)
		m.Face(hexc(0x1a1410), v3(4.41, 2.15, 0.05), v3(4.41, 2.85, 0.05), v3(4.41, 2.85, 0.8), v3(4.41, 2.15, 0.8))
		m.SetMat(MatTile)
		band(m, hexc(0x2a5aa8), 0.4, 0.4, 4.4, 4.4, 0.85, 0.98, 0)
		m.SetMat(MatBrick)
		for _, y := range []float64{1.5, 3.5} {
			m.Box(4.2, y-0.35, 0.05, 4.7, y+0.35, 1.4, brick, brick)
		}
		for u := 0.45; u < 4.3; u += 0.25 {
			for _, p := range [][2]float64{{u, 4.32}, {4.32, u}} {
				m.Box(p[0], p[1], 1.1, p[0]+0.12, p[1]+0.08, 1.17, brick, brick)
				m.Box(p[0]+0.03, p[1], 1.17, p[0]+0.09, p[1]+0.08, 1.24, brick, brick)
			}
		}
		m.Begin(2)
		for _, y := range []float64{2.0, 3.0} {
			lamassu(m, 4.55, y, hexc(0xd8ccb0))
		}
		m.Begin(3)
		top := steppedPyramid(m, 1.0, 1.0, 3.2, 3.2, 4, 0.48, brick.Scale(0.95))
		m.SetMat(MatTile)
		m.Box(1.85, 1.85, top, 2.35, 2.35, top+0.3, hexc(0x2a5aa8), hexc(0x2a5aa8))
	case "phoenician_temple":
		// 멜카르트·바알 신전: 높은 기단, 이집트풍 코니스, 앞의 청동·금 기둥 둘
		m.Begin(0)
		m.SetMat(MatCut)
		m.Box(0.4, 0.6, 0, 4.4, 4.4, 0.5, stone, stone)
		for i := 0; i < 4; i++ {
			m.Box(4.4, 2.0, 0, 4.4+0.12*float64(4-i), 3.0, 0.125*float64(i+1), stone.Scale(0.95), stone)
		}
		m.Begin(1)
		m.SetMat(MatCut)
		w := hexc(0xe6dcc4)
		m.Box(0.8, 1.0, 0.5, 3.9, 4.0, 1.9, w, w)
		o := 0.1
		m.Face(w.Scale(1.04), v3(3.9, 1.0, 1.85), v3(3.9, 4.0, 1.85), v3(3.9+o, 4.0+o, 2.05), v3(3.9+o, 1.0-o, 2.05))
		m.Face(w.Scale(1.04), v3(0.8, 4.0, 1.85), v3(3.9, 4.0, 1.85), v3(3.9+o, 4.0+o, 2.05), v3(0.8-o, 4.0+o, 2.05))
		m.Box(0.8-o, 1.0-o, 2.05, 3.9+o, 4.0+o, 2.12, w, st.Roof)
		m.SetMat(MatFlat)
		m.Face(hexc(0x1a1410), v3(3.91, 2.2, 0.5), v3(3.91, 2.8, 0.5), v3(3.91, 2.8, 1.4), v3(3.91, 2.2, 1.4))
		m.Begin(2)
		m.SetMat(MatMetal)
		for _, y := range []float64{1.85, 3.15} {
			m.Lathe(4.15, y, 0.5, 1.7, [][2]float64{{0, 0.12}, {0.06, 0.09}, {0.92, 0.09}, {1, 0.15}}, 12, ternRGB(y < 2.5, cGold, hexc(0x3a8a6a)), true)
		}
	case "bel_temple":
		// 팔미라 벨 신전: 기둥 회랑 안뜰과 가운데 계단 흉벽 신전
		m.Begin(0)
		m.SetMat(MatCut)
		m.Box(0.1, 0.1, 0, 4.9, 4.9, 0.1, stone, stone)
		gs := hexc(0xe6c89a)
		for _, w := range [][4]float64{{0.1, 0.1, 4.9, 0.3}, {0.1, 4.7, 4.9, 4.9}, {0.1, 0.1, 0.3, 4.9}, {4.7, 0.1, 4.9, 4.9}} {
			m.Box(w[0], w[1], 0.1, w[2], w[3], 0.75, gs, gs)
		}
		m.Begin(1)
		for u := 0.6; u < 4.5; u += 0.4 {
			for _, p := range [][2]float64{{u, 4.45}, {4.45, u}} {
				m.Lathe(p[0], p[1], 0.1, 0.65, [][2]float64{{0, 0.05}, {0.9, 0.042}, {1, 0.06}}, 8, gs, true)
			}
		}
		m.Begin(2)
		m.SetMat(MatCut)
		m.Box(1.4, 1.6, 0.1, 3.6, 3.4, 0.35, gs, gs)
		m.Box(1.6, 1.8, 0.35, 3.4, 3.2, 1.4, gs, gs)
		for x := 1.65; x < 3.4; x += 0.25 {
			m.Lathe(x, 3.35, 0.35, 1.05, [][2]float64{{0, 0.05}, {0.9, 0.042}, {1, 0.06}}, 8, gs, true)
		}
		for u := 1.62; u < 3.3; u += 0.2 {
			for _, p := range [][2]float64{{u, 3.12}, {3.32, u}} {
				m.Box(p[0], p[1], 1.4, p[0]+0.1, p[1]+0.08, 1.46, gs, gs)
				m.Box(p[0]+0.025, p[1], 1.46, p[0]+0.075, p[1]+0.08, 1.52, gs, gs)
			}
		}
		m.SetMat(MatFlat)
		m.Face(hexc(0x1a1410), v3(3.41, 2.25, 0.35), v3(3.41, 2.75, 0.35), v3(3.41, 2.75, 1.1), v3(3.41, 2.25, 1.1))
	case "cothon":
		// 카르타고 코톤: 둥근 군항, 가운데 섬의 제독 관저, 둘레 배 창고
		m.Begin(0)
		m.SetMat(MatCut)
		m.Box(0.05, 0.05, 0, 4.95, 4.95, 0.15, stone, stone)
		m.SetMat(MatFlat)
		var pts []V3
		for i := 0; i < 24; i++ {
			a := float64(i) / 24 * 2 * math.Pi
			pts = append(pts, v3(2.5+math.Cos(a)*2.05, 2.5+math.Sin(a)*2.05, 0.155))
		}
		m.Face(water, pts...)
		m.Face(water, v3(4.2, 2.2, 0.156), v3(4.95, 2.2, 0.156), v3(4.95, 2.8, 0.156), v3(4.2, 2.8, 0.156))
		m.Begin(1)
		m.SetMat(MatCut)
		for i := 0; i < 20; i++ {
			a := float64(i)/20*2*math.Pi + 0.16
			if math.Abs(math.Remainder(a, 2*math.Pi)) < 0.35 {
				continue
			}
			c, s := math.Cos(a), math.Sin(a)
			x0, y0 := 2.5+c*1.95, 2.5+s*1.95
			m.Rod(v3(x0, y0, 0.15), v3(x0, y0, 0.55), 0.04, 0.04, 6, stone.Scale(1.05))
		}
		m.SetMat(MatTile)
		m.Lathe(2.5, 2.5, 0.55, 0.25, [][2]float64{{0, 2.15}, {1, 1.85}}, 24, st.Roof.Scale(0.9), false)
		m.Begin(2)
		m.SetMat(MatCut)
		m.Cylinder(2.5, 2.5, 0.0, 0.3, 0.75, 18, stone)
		m.Cylinder(2.5, 2.5, 0.3, 0.7, 0.45, 16, hexc(0xe6dcc4))
		m.SetMat(MatMud)
		m.Cylinder(2.5, 2.5, 1.0, 0.08, 0.5, 16, hexc(0xd8c8a8))
		m.Cylinder(2.5, 2.5, 1.08, 0.5, 0.18, 10, hexc(0xe6dcc4))
		m.Begin(3)
		sm := NewMesh()
		shipMesh(sm, "galley", st, pc, 0, 2)
		sm.Transform(func(p V3) V3 { return rotZ(p, 0.4).Mul(1.3).Add(v3(3.6, 1.3, 0.15)) })
		m.Append(sm)
	case "tumulus":
		// 카잔락: 둥근 흙무덤, 돌 입구 통로(드로모스), 둘레 돌 고리
		m.Begin(0)
		m.SetMat(MatLeaf)
		m.Lathe(2.5, 2.5, 0, 1.4, [][2]float64{{0, 2.2}, {0.4, 1.8}, {0.8, 1.0}, {1, 0.3}}, 20, hexc(0x5a7a3a), true)
		m.Begin(1)
		m.SetMat(MatStone)
		m.Box(3.5, 2.2, 0, 4.85, 2.8, 0.55, hexc(0xa49a8a), hexc(0xb4aa9a))
		m.SetMat(MatFlat)
		m.Face(hexc(0x1a1410), v3(4.86, 2.33, 0), v3(4.86, 2.67, 0), v3(4.86, 2.67, 0.42), v3(4.86, 2.33, 0.42))
		m.Begin(2)
		m.SetMat(MatStone)
		for i := 0; i < 16; i++ {
			a := float64(i) / 16 * 2 * math.Pi
			if math.Abs(a) < 0.3 || math.Abs(a-2*math.Pi) < 0.3 {
				continue
			}
			x, y := 2.5+math.Cos(a)*2.3, 2.5+math.Sin(a)*2.3
			m.Box(x-0.08, y-0.08, 0, x+0.08, y+0.08, 0.25, hexc(0x9a9082), hexc(0xa8a092))
		}
		m.Begin(3)
		m.SetMat(MatCut)
		m.Lathe(2.5, 2.5, 1.4, 0.35, [][2]float64{{0, 0.3}, {1, 0.05}}, 10, hexc(0xa49a8a), false)
	case "stupa":
		// 탁실라 대탑: 높은 원통 기단, 반구 탑신, 난간과 네 탑문
		m.Begin(0)
		m.SetMat(MatCut)
		m.Box(0.1, 0.1, 0, 4.9, 4.9, 0.1, stone, stone)
		m.Begin(1)
		m.Cylinder(2.5, 2.5, 0.1, 0.5, 1.5, 24, stone)
		stupa(m, 2.5, 2.5, 0.6, 1.35, 2.0, hexc(0xece4d4), cGold)
		m.Begin(2)
		vedika(m, 2.5, 2.5, 2.15, 0.45, stone.Scale(0.95))
		torana(m, 4.75, 2.5, 1.0, stone)
		m.Begin(3)
		m.SetMat(MatMetal)
		for i := 0; i < 3; i++ {
			z := 2.75 + float64(i)*0.12
			m.Lathe(2.5, 2.5, z, 0.03, [][2]float64{{0, 0.25 - float64(i)*0.06}, {1, 0.25 - float64(i)*0.06}}, 10, cGold, true)
		}
	case "lion_gate":
		// 하투샤: 거석 성벽과 두 탑, 사자 둘이 지키는 포물선 아치 문
		m.Begin(0)
		m.SetMat(MatRock)
		m.Box(0.05, 0.05, 0, 4.95, 4.95, 0.1, hexc(0x9a9082), hexc(0x9a9082))
		rc := hexc(0x9a9082)
		m.Begin(1)
		m.Box(3.2, 0.2, 0.1, 4.0, 4.8, 1.0, rc, rc)
		m.SetMat(MatMud)
		m.Box(3.2, 0.2, 1.0, 4.0, 4.8, 1.6, hexc(0xc0a07a), hexc(0xc0a07a))
		for _, y := range []float64{1.5, 3.5} {
			m.SetMat(MatRock)
			m.Box(3.0, y-0.45, 0.1, 4.3, y+0.45, 1.3, rc, rc)
			m.SetMat(MatMud)
			m.Box(3.0, y-0.45, 1.3, 4.3, y+0.45, 2.1, hexc(0xc0a07a), hexc(0xc0a07a))
			m.Crenel(3.0, y-0.45, 4.3, y+0.45, 2.1, 0.08, hexc(0xc0a07a))
		}
		m.SetMat(MatFlat)
		var arch []V3
		for i := 0; i <= 10; i++ {
			t := float64(i)/10*2 - 1
			arch = append(arch, v3(4.01, 2.5+t*0.38, 0.1+1.1*(1-t*t)))
		}
		m.Face(hexc(0x1a1410), arch...)
		m.Begin(2)
		for _, y := range []float64{2.0, 3.0} {
			lion(m, 4.15, y, 0.1, rc.Scale(1.08))
		}
		m.Begin(3)
		m.SetMat(MatMud)
		hall(m, st, 2, 0.4, 0.8, 2.6, 4.2, 1.0, false)
	case "minoan_palace":
		// 크노소스: 가운데 안뜰을 둘러싼 층층 평지붕 건물, 붉은 기둥, 성스러운 뿔
		m.Begin(0)
		m.SetMat(MatCut)
		m.Box(0.1, 0.1, 0, 4.9, 4.9, 0.1, stone, stone)
		w := hexc(0xf0e6d0)
		blocks := [][5]float64{{0.3, 0.3, 4.7, 1.4, 1.2}, {0.3, 1.4, 1.5, 4.7, 1.6}, {3.6, 1.4, 4.7, 3.4, 0.9}, {1.5, 3.8, 4.7, 4.7, 1.3}}
		m.Begin(1)
		m.SetMat(MatPlaster)
		for _, b := range blocks {
			m.Box(b[0], b[1], 0.1, b[2], b[3], b[4], w, st.Roof)
			for u := b[0] + 0.25; u < b[2]-0.1; u += 0.4 {
				m.WinY(b[3], u, b[4]*0.55, b[4]*0.8, 0.08, hexc(0x2a1a14), false)
			}
		}
		m.Begin(2)
		m.SetMat(MatPlank)
		for y := 1.6; y < 3.7; y += 0.35 {
			m.Lathe(3.45, y, 0.1, 0.75, [][2]float64{{0, 0.035}, {1, 0.055}}, 8, hexc(0x9a2a1a), true)
			m.SetMat(MatFlat)
			m.Lathe(3.45, y, 0.85, 0.06, [][2]float64{{0, 0.065}, {0.5, 0.08}, {1, 0.065}}, 8, hexc(0x1e1814), true)
			m.SetMat(MatPlank)
		}
		m.SetMat(MatPlaster)
		m.Box(3.3, 1.45, 0.9, 3.65, 3.75, 0.98, w, st.Roof)
		m.Begin(3)
		hc := hexc(0xf2ece0)
		for _, p := range [][3]float64{{2.0, 1.35, 1.2}, {3.4, 1.35, 1.2}, {1.45, 2.5, 1.6}, {3.0, 4.75, 1.3}} {
			m.Box(p[0]-0.12, p[1]-0.05, p[2], p[0]+0.12, p[1]+0.05, p[2]+0.08, hc, hc)
			m.Rod(v3(p[0]-0.09, p[1], p[2]+0.06), v3(p[0]-0.16, p[1], p[2]+0.3), 0.03, 0.015, 5, hc)
			m.Rod(v3(p[0]+0.09, p[1], p[2]+0.06), v3(p[0]+0.16, p[1], p[2]+0.3), 0.03, 0.015, 5, hc)
		}
		m.SetMat(MatFlat)
		// 황소 뛰어넘기 벽화 띠
		m.Face(hexc(0x2a6aa0), v3(4.71, 1.5, 0.45), v3(4.71, 3.3, 0.45), v3(4.71, 3.3, 0.7), v3(4.71, 1.5, 0.7))
	case "ding_palace":
		// 은허: 다진 흙 기단 위 큰 전각(초가 우진각), 마당의 큰 청동 솥(정)
		m.Begin(0)
		m.SetMat(MatMud)
		m.Box(0.3, 0.6, 0, 4.0, 4.4, 0.45, hexc(0xa88a5a), hexc(0xb89a6a))
		m.Begin(1)
		m.SetMat(MatPlank)
		for x := 0.6; x < 3.8; x += 0.42 {
			m.Rod(v3(x, 4.05, 0.45), v3(x, 4.05, 1.5), 0.05, 0.05, 6, hexc(0x5a3a20))
		}
		m.SetMat(MatMud)
		m.Box(0.6, 0.9, 0.45, 3.7, 3.9, 1.5, hexc(0xc0a070), hexc(0xc0a070))
		m.Begin(2)
		m.SetMat(MatThatch)
		m.Hip(0.4, 0.7, 3.9, 4.3, 1.5, 1.2, 0.18, 0.4, hexc(0xb09452))
		m.Begin(3)
		ding(m, 4.45, 2.5, 0, 0.6, hexc(0x4a7a6a))
	case "dolmen":
		// 고인돌 제단: 큰 탁자식 고인돌과 둘레의 작은 고인돌·선돌
		m.Begin(0)
		m.Box(0.05, 0.05, 0, 4.95, 4.95, 0.05, hexc(0x7a8a5a), hexc(0x7a8a5a))
		rock := hexc(0x8a8478)
		m.Begin(1)
		m.SetMat(MatRock)
		for _, y := range []float64{1.9, 3.1} {
			m.Box(1.6, y-0.12, 0.05, 3.4, y+0.12, 1.2, rock, rock)
		}
		m.Box(1.2, 1.4, 1.2, 3.9, 3.6, 1.55, rock.Scale(1.05), rock.Scale(1.1))
		m.Begin(2)
		for _, p := range [][2]float64{{0.6, 0.7}, {4.3, 0.8}, {0.7, 4.3}, {4.2, 4.3}} {
			for _, d := range []float64{-0.18, 0.18} {
				m.Box(p[0]-0.25, p[1]+d-0.05, 0.05, p[0]+0.25, p[1]+d+0.05, 0.35, rock, rock)
			}
			m.Box(p[0]-0.35, p[1]-0.3, 0.35, p[0]+0.35, p[1]+0.3, 0.48, rock, rock.Scale(1.08))
		}
		m.Begin(3)
		for _, p := range [][2]float64{{4.6, 2.0}, {4.6, 3.0}} {
			m.Box(p[0]-0.08, p[1]-0.06, 0.05, p[0]+0.08, p[1]+0.06, 1.1, rock.Scale(0.95), rock)
		}
		// 비파형 동검을 놓은 제단
		m.SetMat(MatMetal)
		m.Rod(v3(2.3, 2.5, 1.56), v3(2.9, 2.5, 1.56), 0.03, 0.005, 4, hexc(0xb8985a))
	case "bronze_drum":
		// 꼬로아: 소용돌이처럼 감긴 세 겹 흙성, 해자, 가운데 기둥 집과 큰 청동북
		m.Begin(0)
		m.SetMat(MatFlat)
		var pts []V3
		for i := 0; i < 28; i++ {
			a := float64(i) / 28 * 2 * math.Pi
			pts = append(pts, v3(2.5+math.Cos(a)*2.4, 2.5+math.Sin(a)*2.4, 0.01))
		}
		m.Face(water, pts...)
		m.SetMat(MatLeaf)
		for k, r := range []float64{2.2, 1.6, 1.05} {
			n := 28
			for i := 0; i < n; i++ {
				a0 := float64(i) / float64(n) * 2 * math.Pi
				a1 := float64(i+1) / float64(n) * 2 * math.Pi
				if i < 2+k {
					continue // 성문 틈
				}
				x0, y0 := 2.5+math.Cos(a0)*r, 2.5+math.Sin(a0)*r
				x1, y1 := 2.5+math.Cos(a1)*r, 2.5+math.Sin(a1)*r
				m.Rod(v3(x0, y0, 0.1), v3(x1, y1, 0.1), 0.16, 0.16, 5, hexc(0x6a8a3a))
			}
		}
		m.Begin(1)
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{2.0, 2.1}, {3.0, 2.1}, {2.0, 2.9}, {3.0, 2.9}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.45), 0.04, 0.04, 6, st.Wood)
		}
		m.Box(1.9, 2.0, 0.43, 3.1, 3.0, 0.75, st.Wall, st.Wall)
		m.Begin(2)
		m.SetMat(MatThatch)
		saddleRoof(m, 1.85, 1.95, 3.15, 3.05, 0.75, 0.6, 0.1, -0.6, st.Roof, st.Wood)
		m.Begin(3)
		bronzeDrum(m, 3.6, 3.6, 0, 0.4, 0.45, hexc(0xa8884a))
	case "kofun":
		// 다이센: 열쇠 구멍 모양 무덤(둥근 뒷부분 + 사다리꼴 앞부분), 둘레 해자, 하니와 줄
		m.Begin(0)
		m.SetMat(MatFlat)
		m.Face(water, v3(0.1, 0.4, 0.01), v3(4.9, 0.4, 0.01), v3(4.9, 4.6, 0.01), v3(0.1, 4.6, 0.01))
		m.Begin(1)
		m.SetMat(MatLeaf)
		g := hexc(0x4a7a3a)
		for k := 0; k < 3; k++ {
			z := float64(k) * 0.35
			r := 1.35 - float64(k)*0.33
			m.Lathe(1.8, 2.5, z, 0.35, [][2]float64{{0, r}, {1, r - 0.12}}, 18, g.Scale(1-0.04*float64(k)), true)
			w0 := 1.25 - float64(k)*0.3
			x1 := 4.4 - float64(k)*0.3
			m.Face(g, v3(1.8, 2.5-w0*0.6, z+0.35), v3(x1, 2.5-w0, z+0.35), v3(x1, 2.5+w0, z+0.35), v3(1.8, 2.5+w0*0.6, z+0.35))
			m.Face(g.Scale(0.9), v3(x1, 2.5-w0, z), v3(x1, 2.5+w0, z), v3(x1, 2.5+w0, z+0.35), v3(x1, 2.5-w0, z+0.35))
			m.Face(g.Scale(0.95), v3(1.8, 2.5+w0*0.6, z), v3(x1, 2.5+w0, z), v3(x1, 2.5+w0, z+0.35), v3(1.8, 2.5+w0*0.6, z+0.35))
			m.Face(g.Scale(0.95), v3(1.8, 2.5-w0*0.6, z), v3(x1, 2.5-w0, z), v3(x1, 2.5-w0, z+0.35), v3(1.8, 2.5-w0*0.6, z+0.35))
		}
		m.Begin(2)
		m.SetMat(MatMud)
		for i := 0; i < 14; i++ {
			a := float64(i)/14*2*math.Pi + 0.2
			m.Cylinder(1.8+math.Cos(a)*1.3, 2.5+math.Sin(a)*1.3, 0.35, 0.12, 0.03, 6, hexc(0xc87a4a))
		}
	default:
		return threeKingdomsWonder60(m, civ, pc)
	}
	return true
}

func lamassu(m *Mesh, x, y float64, c RGB) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	m.Box(x-0.35, y-0.1, 0.05, x+0.1, y+0.1, 0.55, c, c)
	m.Box(x+0.05, y-0.08, 0.4, x+0.2, y+0.08, 0.8, c, c)
	m.Face(c.Scale(0.9), v3(x-0.3, y+0.105, 0.35), v3(x+0.05, y+0.105, 0.5), v3(x-0.1, y+0.105, 0.75), v3(x-0.4, y+0.105, 0.55))
	m.SetMat(MatFlat)
	m.Face(hexc(0x3a3028), v3(x+0.201, y-0.06, 0.4), v3(x+0.201, y+0.06, 0.4), v3(x+0.201, y+0.05, 0.55), v3(x+0.201, y-0.05, 0.55))
}

func ancientWonderMat(r string) (Mat, bool) {
	switch r {
	case "pyramid", "apadana", "cyrus_tomb", "phoenician_temple", "bel_temple", "cothon", "stupa":
		return MatCut, true
	case "greek_temple", "acropolis", "orthia", "aigai":
		return MatMarble, true
	case "ziggurat", "assyrian_palace":
		return MatBrick, true
	case "tumulus", "kofun", "dolmen", "lion_gate":
		return MatRock, true
	case "minoan_palace":
		return MatPlaster, true
	case "ding_palace", "bronze_drum":
		return MatMud, true
	}
	return 0, false
}
