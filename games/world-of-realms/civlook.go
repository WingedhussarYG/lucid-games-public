package main

// 문명별 고증 색·돛 무늬(4.5). 사료 조사로 정한 값이며, 빈 값은 기존 양식(styles·civArts·civShapes)을 따른다.
// 형태로 가르기 어려울 만큼 닮은 문명은 최소한 벽·지붕·옷·돛 색이 다르도록 한다.

type civTuneT struct {
	wall, stone, roof, roof2, trim, accent RGB
	cloth, tunic, pants, metal             RGB
	sail                                   RGB // 돛 바탕색
	sailEm                                 int // 돛 무늬: 0 배 양식 기본, 1 십자, 2 세로 줄, 3 원, 5 가로 줄, 6 바둑판, 7 문명 문장
	band                                   RGB // 선체 칠한 띠
	helm                                   int // HelmKind+1 (0 그대로)
	vilHat                                 int // 주민 모자 HelmKind+1
	feat, featOff                          uint64
	roofK                                  int // RoofKind+1 (0 그대로)
	pitch                                  float64
	shield                                 int // 보병 방패(ShieldK, 0 그대로)
	wood                                   RGB
	charge                                 int // 서코트 가슴 무늬: 0 십자, 1 X자, 2 문명 문장
	chargeC                                RGB // 서코트 무늬 색(0이면 밝은 플레이어 색)
}

func rk(k RoofKind) int { return int(k) + 1 }

// 사료 조사로 더한 투구(동북아 투구 뒤 120번부터)
const (
	HelmBascinet  HelmKind = iota + 120 // 열린 바시넷: 둥글고 뾰족한 두개모 + 사슬 목가리개(14세기 잉글랜드)
	HelmHounskull                       // 개주둥이 면갑 바시넷(14세기 프랑스)
	HelmBork                            // 술탄 화승총대 뵈르크: 높은 흰 펠트 모자와 뒤로 늘어진 자락
	HelmLitham                          // 리탐: 터번과 얼굴 아래를 가린 쪽빛 천(알모라비드)
	HelmAlopekis                        // 알로페키스: 귀 달린 여우 가죽 모자(트라키아, 헤로도토스 7.75)
)

// softHelm: 천·펠트 모자(사슬 두건을 덧대지 않는다)
func softHelm(h HelmKind) bool { return h == HelmBork || h == HelmLitham || h == HelmAlopekis }

var civTune = map[string]civTuneT{
	// ---- 동북아 ----
	// 조선: 백성은 흰 무명옷(백의), 배는 칠하지 않은 소나무와 무명 돛
	"haedong": {cloth: hexc(0xe8e2d2), pants: hexc(0xd8d2c0), sail: hexc(0xddd2b6)},
	// 명: 쪽빛 무명(남포), 정크는 붉은 갈색 대자리 돛과 검은 칠 선체
	"zhongyuan": {cloth: hexc(0x3a4a6a), pants: hexc(0x2a2a30), sail: hexc(0xa8643a), band: hexc(0x2a2018)},
	// 일본: 쪽물(아이조메) 옷, 무명 돛
	"nihon": {cloth: hexc(0x2a3a5a), pants: hexc(0x3a3a40), sail: hexc(0xe2d8c0)},
	// 여진(금): 검은 털옷, 짙은 돛
	"jurchen_jin": {cloth: hexc(0x4a4a52), pants: hexc(0x3a3020), sail: hexc(0x8a7050), band: hexc(0x2a2a30)},
	// 거란(요): 요 벽화의 녹갈색 단령포, 누런 돛
	"khitan_liao": {cloth: hexc(0x3a5a4a), pants: hexc(0x4a3a2a), sail: hexc(0x9a8a60), band: hexc(0x5a3a22)},
	// 몽골: 푸른 델(쾨케 몽골), 원 수군 정크의 밝은 돛
	"ulus": {cloth: hexc(0x3a5a8a), pants: hexc(0x4a3a2a), sail: hexc(0xb0a080)},
	// 삼국: 나라 색을 옷·돛에(촉 녹·위 청·오 적)
	"shuhan": {cloth: hexc(0x3a5a3a), sail: hexc(0x9a8a5a), band: hexc(0x2a4a2a)},
	"caowei": {cloth: hexc(0x3a4a6a), sail: hexc(0x7a6a5a), band: hexc(0x2a3048)},
	"dongwu": {cloth: hexc(0x7a3a2a), sail: hexc(0xb88a50), band: hexc(0x7a2a1a)},

	// ---- 서·중·북유럽 ----
	// 브리튼: 석회칠 욋가지 벽에 검은 참나무 골조, 점토 기와. 주목 장궁대 리버리는 녹·백(웨일스 박물관 c.1405 모형), 성 게오르기우스 십자
	"england": {wall: hexc(0xece6d6), trim: hexc(0x3a2a1a), roof: hexc(0x8a4a32), accent: hexc(0xb82a24), feat: FHalfTimber, featOff: FChimney,
		cloth: hexc(0xd8ccb0), tunic: hexc(0x2a6a3a), helm: hk(HelmBascinet), sail: hexc(0xa8302a), band: hexc(0x6a2a2a), chargeC: hexc(0xb82a24)},
	// 켈트(게일): 사프란 레너와 누빈 아케톤, 뾰족 바시넷(아이오나·리스모어 묘석), 버를린
	"gaels": {trim: hexc(0x3a3028), accent: hexc(0xc89a3a), cloth: hexc(0xc8b88a), tunic: hexc(0xd8a838), helm: hk(HelmShishak), sail: hexc(0xd8c8a0), band: hexc(0x2a2a2a)},
	// 프랑크: 루아르의 흰 튀포와 청회색 슬레이트, 청 바탕 금 백합, 개주둥이 면갑 바시넷
	"francia": {wall: hexc(0xefe8d8), stone: hexc(0xe6dcc4), roof: hexc(0x3e4656), roof2: hexc(0x3e4656), cloth: hexc(0x2a3a8a), tunic: hexc(0xd8b040), pants: hexc(0x8a2a2a),
		helm: hk(HelmHounskull), sail: hexc(0x2a3a8a), sailEm: 7, band: hexc(0xd8b040), charge: 2, chargeC: hexc(0xd8b040)},
	// 부르고뉴: 본 오텔디외의 4색 유약 기와, 상비군의 청·백 서코트와 붉은 X자(1471 아브빌 칙령)
	"burgundy": {wall: hexc(0xe8dcc0), accent: hexc(0x2a6a3a), trim: hexc(0x4a2e1a), cloth: hexc(0xf0ece0), tunic: hexc(0x2a4a9a),
		sail: hexc(0xf0ece0), sailEm: 7, band: hexc(0x2a4a9a), charge: 1, chargeC: hexc(0xb82a24)},
	// 색슨: 땅에 박은 기둥과 판자벽, 짚 초가(웨스트 스토), 굴뚝·하프팀버 없음. 서튼 후 배는 노 배
	"heptarchy": {wall: hexc(0x8a6a48), roof: hexc(0x8a7040), trim: hexc(0x4a3020), featOff: FChimney | FHalfTimber, tunic: hexc(0x8a3a2a), pants: hexc(0x5a5040),
		sail: hexc(0xd8ccb0), band: hexc(0x4a3020)},
	// 고트: 테오도리쿠스 영묘의 밝은 석회암, 로마식 기와, 금·석류석 독수리 피불라, 지중해 갤리
	"gothia": {stone: hexc(0xd8cca8), roof: hexc(0xa8583a), trim: hexc(0xc8a040), featOff: FHalfTimber, cloth: hexc(0x6a4a2a), tunic: hexc(0x7a2a2a), pants: hexc(0x4a3a2a),
		sail: hexc(0xd8c8a0), band: hexc(0xa82a2a)},
	// 튜턴: 말보르크의 붉은 벽돌 고딕(하프팀버 없음), 흰 망토에 검은 십자, 브레멘 코그
	"reich": {trim: hexc(0x7a3a22), featOff: FHalfTimber, cloth: hexc(0xf0ece0), tunic: hexc(0x222222), sail: hexc(0xf0ece0), sailEm: 7, band: hexc(0x5a3a22), chargeC: hexc(0x222222)},
	// 보헤미아: 흰 회벽과 어두운 첨탑 다발(틴 성당), 붉은 바탕 흰 성배·흰 사자(빨강·흰)
	"bohemia": {wall: hexc(0xf0e8d8), roof2: hexc(0x3a3a40), accent: hexc(0x3a3a3a), cloth: hexc(0xf0ece0), tunic: hexc(0xb82a24), sail: hexc(0xb82a24), band: hexc(0xf0ece0), chargeC: hexc(0xf0ece0)},
	// 바이킹: 잔디 벽 장옥(보르그), 기에르문부 안경 투구, 빨강·노랑 줄무늬 양모 돛(로스킬레 용머리 장선 박물관)
	"norse": {wall: hexc(0x6a5a3a), roof2: hexc(0x4a5a3a), helm: hk(HelmSpectacle), sail: hexc(0xd8a838), band: hexc(0x2a2a2a)},
	// 데인: 흰 회칠 교회와 벽돌 계단 박공, 코가리개 투구, 빨강·흰 줄무늬 돛
	"denmark": {wall: hexc(0xf2eee4), stone: hexc(0xf2eee4), trim: hexc(0xa85a3e), featOff: FBrick, helm: hk(HelmNasal), tunic: hexc(0xa82a2a), sail: hexc(0xf0ece0), band: hexc(0xa82a2a)},
	// 바랑인(추정): 밝은 통나무 벽과 금 돔, 비잔틴 진홍, 드네프르 통나무배(로댜)
	"rusnorse": {wall: hexc(0xa07a48), stone: hexc(0xc8b8a0), tunic: hexc(0x8a2a2a), sail: hexc(0xe8dcc0), band: hexc(0xd8b040)},
	// 스페인(추정): 황토빛 벽과 무데하르 벽돌, 카스티야의 붉은 바탕 금 성
	"castile": {wall: hexc(0xe6d2a8), stone: hexc(0xd8b888), accent: hexc(0xa8402a), feat: FBrick, cloth: hexc(0xb82a24), tunic: hexc(0xd8b040),
		sail: hexc(0xf0ece0), sailEm: 7, band: hexc(0xb82a24), charge: 2, chargeC: hexc(0xd8b040)},
	// 포르투갈(추정): 흰 회칠과 청 아줄레주, 흰 바탕 청 퀴나스, 카파세테, 붉은 그리스도 기사단 십자 돛
	"portugal": {accent: hexc(0x2a5ab0), cloth: hexc(0xf0ece0), tunic: hexc(0x2a4a9a), helm: hk(HelmKettle), sail: hexc(0xf4f0e6), band: hexc(0x2a4a9a), chargeC: hexc(0x2a4a9a)},
	// 이탈리아(추정): 벽돌빛 회벽과 사각 탑집, 줄무늬 석조, 베네치아의 붉은 돛
	"comuni": {wall: hexc(0xd8b48a), trim: hexc(0x6a4a30), feat: FBrick, sail: hexc(0xa82a24), band: hexc(0xa82a24), charge: 2},
	// 시칠리아(추정): 황색 석회암, 아랍·노르만 붉은 돔, 아라곤 금·적 줄무늬
	"sicily": {wall: hexc(0xd8b888), accent: hexc(0x2a7a6a), featOff: FStriped, cloth: hexc(0xe8dcc0), tunic: hexc(0x8a2a3a), sail: hexc(0xd8b040), band: hexc(0xd8b040), chargeC: hexc(0xd8b040)},

	// ---- 동유럽·비잔티움·캅카스 ----
	// 비잔티움: 돌·벽돌을 번갈아 쌓은 벽(오푸스 믹스툼), 납판 돔, 자주·금, 화염 분사선
	"eastrome": {wall: hexc(0xe4ceb0), roof: hexc(0xa8502c), roof2: hexc(0x7a8590), accent: hexc(0xa8402a), cloth: hexc(0x6a2a4a), tunic: hexc(0xd8b040), sail: hexc(0xe8dcc0), band: hexc(0x6a2a4a)},
	// 로마: 테굴라·임브렉스 기와, 트래버틴, 붉은 튜닉과 황동, 타르 칠한 리부르나
	"roma": {stone: hexc(0xe6dcc6), trim: hexc(0xd8ccb0), accent: hexc(0xa8482e), cloth: hexc(0x9a2a24), tunic: hexc(0xc9a040), sail: hexc(0xf0ece0), band: hexc(0x2a2420)},
	// 마자르: 흰 흙벽과 갈대 이엉 맞배(양파 돔 아님), 금도금 사브르타슈, 아르파드 적·은 줄무늬
	"hungary": {roofK: rk(RoofGable), pitch: 1.1, roof: hexc(0xa89060), roof2: hexc(0x6a6a64), accent: hexc(0xb8282a), featOff: FShutters, cloth: hexc(0xa8845a), tunic: hexc(0xd8b040),
		vilHat: hk(HelmCap), sail: hexc(0xf0ece0), sailEm: 5, band: hexc(0xb8282a)},
	// 슬라브: 통나무 가로쌓기와 양파 돔(이 묶음에서 슬라브만), 사시나무 널, 무염 리넨, 사슬 드림 투구
	"slavia": {roof: hexc(0x8a8478), cloth: hexc(0xd8ccb0), helm: hk(HelmShishak), sail: hexc(0xe0d0b0), band: hexc(0xa82a2a)},
	// 불가리아: 네세바르의 흰 돌·붉은 벽돌 줄무늬와 세라믹 띠, 기와 지붕, 높은 원뿔 투구와 사슬
	"bulgaria": {roofK: rk(RoofTerra), wall: hexc(0xd8c8a8), stone: hexc(0xe8dcc4), roof: hexc(0xa8502c), roof2: hexc(0xa8502c), trim: hexc(0xb0482a), accent: hexc(0x3a7a5a),
		feat: FStriped | FDomes | FTileBand, cloth: hexc(0x7a2030), tunic: hexc(0xd8b040), helm: hk(HelmConical), sail: hexc(0xe8d8b0), band: hexc(0x7a2030)},
	// 리투아니아: 케르나베의 침엽수 통나무 집과 판자 맞배, 트라카이 붉은 벽돌 성, 비티스(적·백)
	"lithuania": {roofK: rk(RoofNordic), wall: hexc(0x8a7a62), roof: hexc(0x6a5a48), roof2: hexc(0x5a3a28), trim: hexc(0xc8c0b0), cloth: hexc(0x2a4a2a), tunic: hexc(0xb82a2a),
		sail: hexc(0xb82a2a), band: hexc(0x2a4a2a)},
	// 폴란드: 벽돌 고딕과 가파른 붉은 기와, 붉은 바탕 흰 독수리, 비스와 강배
	"poland": {roofK: rk(RoofGable), pitch: 1.3, wall: hexc(0xb89a70), roof: hexc(0xb0502a), trim: hexc(0xd8d0c0), cloth: hexc(0xb82a2a), tunic: hexc(0xf0ece0),
		sail: hexc(0xb82a2a), sailEm: 7, band: hexc(0xb82a2a), charge: 2, chargeC: hexc(0xf0ece0)},
	// 아르메니아: 분홍·주황 응회암에 검은 응회암 띠, 원뿔 돔, 금 바탕 붉은 사자
	"armenia": {stone: hexc(0xc08878), roof: hexc(0xa07060), roof2: hexc(0xb07a58), accent: hexc(0x3a2e2e), feat: FStriped, cloth: hexc(0xa8282a), tunic: hexc(0xd8b040),
		sail: hexc(0xd8b040), band: hexc(0xa8282a)},
	// 조지아: 슬레이트 지붕과 스반 탑, 루스타비 투구(구형 원뿔+사슬), 흰 바탕 붉은 다섯 십자
	"georgia": {stone: hexc(0xd8c8a0), roof2: hexc(0x5a5e58), accent: hexc(0xa82a2a), cloth: hexc(0x3a3a40), tunic: hexc(0xe8e2d4), helm: hk(HelmShishak),
		sail: hexc(0xf0ece0), sailEm: 7, band: hexc(0x3a3a40)},

	// ---- 중동·아프리카·서부 초원 ----
	// 페르시아: 흙벽돌과 청록 타일·돔, 쿨라 쿠드(진홍 깃털), 시라프의 꿰맨 다우
	"eranshahr": {wall: hexc(0xd8c09a), roof2: hexc(0x2a8ab0), accent: hexc(0x2a8ab0), tunic: hexc(0x2a8a9a), sail: hexc(0xe8dcc0), band: hexc(0x3a2a1a)},
	// 사라센(궁정 낙타 창병): 흑백 아블라크 석조, 노란 칼라우타·술탄 깃발, 파티마 갤리(시니)
	"caliphate": {wall: hexc(0xe6d4b0), stone: hexc(0xe8d6aa), trim: hexc(0x8a6a48), accent: hexc(0x3a3430), cloth: hexc(0xe8dcc4), tunic: hexc(0xd8b040), sail: hexc(0xf0e8d8), band: hexc(0xd8b040)},
	// 튀르크: 납판 돔과 연필 미너렛(시난), 술탄 화승총대의 흰 뵈르크, 카디르가와 붉은 깃발
	"osman": {wall: hexc(0xe8dcc8), roof2: hexc(0x7a828a), accent: hexc(0xa82a2a), feat: FPencil | FDomes, cloth: hexc(0xe8e0d0), tunic: hexc(0xa82a2a), pants: hexc(0x2a3a6a),
		helm: hk(HelmBork), sail: hexc(0xf0ece0), band: hexc(0xa82a2a)},
	// 베르베르: 다진 흙 카스바와 초록 유약 기와(쿠르무드), 얼굴 가린 리탐(알모라비드), 하트형 아다르가
	"maghreb": {roof: hexc(0xc89a6a), trim: hexc(0x7a5a38), accent: hexc(0x2a7a4a), cloth: hexc(0xece4d4), tunic: hexc(0x2a2a40), helm: hk(HelmLitham), sail: hexc(0xf0e8d8), band: hexc(0x2a7a4a)},
	// 에티오피아: 악숨 원숭이 머리 들보와 곤다르의 어두운 돌·흉벽 평지붕, 붉은 테 두른 흰 샴마
	"abyssinia": {roofK: rk(RoofFlat), wall: hexc(0xc8b898), stone: hexc(0x6a6258), trim: hexc(0x4a2e1a), accent: hexc(0xa83a2a), cloth: hexc(0xf0ece0), tunic: hexc(0xa83a2a),
		pants: hexc(0xe8e0d0), sail: hexc(0xe8dcc0), band: hexc(0xa83a2a)},
	// 말리: 진흙 회반죽과 토론 들보(젠네), 쪽빛·생지 면(텔렘 직물), 니제르강 통나무배
	"manden": {stone: hexc(0xa8724a), roof: hexc(0xa06a3e), trim: hexc(0x5a3a22), cloth: hexc(0x2a3a6a), tunic: hexc(0xe8dcc0), pants: hexc(0xd8c8a8), band: hexc(0x3a2a1a)},
	// 훈: 아틸라의 판자 저택(프리스쿠스), 금판 장식·붉은 석류석, 다뉴브 통나무배
	"hunnic": {wall: hexc(0x9a7a50), roof: hexc(0x6a5a40), roof2: hexc(0x5a3a20), trim: hexc(0x5a3a20), accent: hexc(0x8a1a1a), cloth: hexc(0x5a4632), tunic: hexc(0xd8b040), band: hexc(0x5a3a20)},
	// 쿠만: 쿠르간 위 돌 석상(발발), 카프탄과 흉갑, 밀짚색 옷, 붉은 줄무늬 돛(추정)
	"kipchaks": {roof: hexc(0xc8b890), roof2: hexc(0xa83a2a), accent: hexc(0xa83a2a), cloth: hexc(0xc8b07a), tunic: hexc(0xa83a2a), sail: hexc(0xd8c890), sailEm: 5, band: hexc(0xa83a2a)},
	// 타타르(금장한국): 흙벽돌·구운 벽돌 도시와 흰·파랑·자주 유약 타일, 칼팍
	"timurid": {wall: hexc(0xd8c4a0), stone: hexc(0xb07850), roof2: hexc(0x2a5aa8), accent: hexc(0x5a3a8a), feat: FBrick | FTileBand | FDomes, cloth: hexc(0x4a3a5a), tunic: hexc(0xe8e0d0),
		helm: hk(HelmKolpak), sail: hexc(0xe8e0d0), sailEm: 5, band: hexc(0x5a3a8a)},

	// ---- 남아시아·동남아시아 ----
	// 힌두스탄(델리 술탄국): 붉은 사암에 흰 대리석 띠, 돔과 뾰족 아치
	"hindsultan": {stone: hexc(0xb0583e), roof: hexc(0xf2eee4), trim: hexc(0xf2eee4), accent: hexc(0xf2eee4), feat: FDomes | FArcade | FTileBand, cloth: hexc(0xe8e0d0), tunic: hexc(0x2a5a3a),
		pants: hexc(0xf0ece0), sail: hexc(0xf0ece0), band: hexc(0x2a5a3a)},
	// 벵골: 테라코타 벽돌과 휜 처마, 북 없는 낮은 돔, 흰 면옷의 파이크 보병
	"bengal": {accent: hexc(0xc88a5a), feat: FDomes, cloth: hexc(0xf2eee4), tunic: hexc(0xa83a2a), pants: hexc(0xf2eee4), helm: hk(HelmCap), sail: hexc(0xd8c49a), band: hexc(0xa83a2a)},
	// 드라비다(촐라): 화강암 비마나와 회반죽 고푸람, 맨 상체에 흰 베슈티
	"tamil": {stone: hexc(0xb8a890), roof: hexc(0xb0583a), feat: FPodium, cloth: hexc(0xf0ece0), tunic: hexc(0xb8302a), pants: hexc(0xf0ece0), helm: hk(HelmNone),
		sail: hexc(0xe0d4b0), band: hexc(0xb8302a)},
	// 구르자라(솔란키): 노란 사암 시카라(모데라), 사프란 터번과 앙가르카, 구자라트 다우
	"rajput": {wall: hexc(0xd8b890), stone: hexc(0xdcc08a), roof: hexc(0xe8dcc4), accent: hexc(0xa8583a), feat: FPodium, tunic: hexc(0xd8902a), pants: hexc(0xf0ece0),
		sail: hexc(0xf0ece0), band: hexc(0xd8902a)},
	// 버마(버강): 붉은 벽돌 탑과 흰 회반죽, 금 피야탓, 긴 웃옷, 용머리 노배
	"irrawaddy": {stone: hexc(0xa8583a), roof: hexc(0x4a3426), accent: hexc(0xf0ece0), cloth: hexc(0xf0e6d0), tunic: hexc(0xa83a2a), band: hexc(0xd8b040)},
	// 크메르(앙코르): 회색 사암과 붉은 라테라이트 기단, 맨 상체·짧은 머리(바욘 부조), 가루다 선수
	"angkor_realm": {wall: hexc(0xa88458), stone: hexc(0x9c9688), roof2: hexc(0x7a7468), accent: hexc(0xa0503a), feat: FPodium, tunic: hexc(0x8a2a2a), helm: hk(HelmNone), band: hexc(0xa83a2a)},
	// 말레이: 기둥 위 집과 니파 초가, 바주 멜라유와 금실 삼핑, 탄자 돛
	"nusantara": {roof: hexc(0x7a6a4a), tunic: hexc(0xc8a040), pants: hexc(0x2a2a30), sail: hexc(0xb89a6a), band: hexc(0xc8a040)},
	// 베트남(리·쩐): 탕롱 황성의 벽돌·유약 기와, 돗자리 돛, 선수 눈
	"daiviet": {wall: hexc(0xb88a5a), roof2: hexc(0x3a7a4a), sail: hexc(0x8a5a3a), band: hexc(0xb8302a)},

	// ---- 아메리카 ----
	// 아즈텍: 흰 회반죽에 원색, 템플로 마요르의 빨강·파랑 쌍둥이 사당
	"mexica": {wall: hexc(0xeee6d0), stone: hexc(0xd8ccb0), trim: hexc(0xb8442a), cloth: hexc(0xf0ece0), tunic: hexc(0x2a6aa8), pants: hexc(0xf0ece0), band: hexc(0x2a6aa8)},
	// 마야: 붉게 칠한 회반죽과 지붕 볏, 재규어 가죽 전사(보남팍), 차양 카누
	"maya_cities": {stone: hexc(0xb8503a), roof: hexc(0xc9a86a), trim: hexc(0xe8d8a8), accent: hexc(0xd8b040), tunic: hexc(0xc8902a), pants: hexc(0xe8e0c8), band: hexc(0xa83a2a)},
	// 잉카: 회색 마름돌과 가파른 맞배 초가, 흑백 체크 군대 운쿠에 붉은 V자
	"tawantin": {roofK: rk(RoofGable), roof: hexc(0xc8a456), cloth: hexc(0xf0ece0), tunic: hexc(0x1e1e22)},
	// 마푸체: 땅까지 내려온 풀 초가 루카, 검은 바탕 흰 계단 무늬 판초(마쿠ㄴ)
	"arauco": {wall: hexc(0x8a6a44), roof: hexc(0x9a8a5a), stone: hexc(0x7a5a3a), cloth: hexc(0x1e1e22), tunic: hexc(0xf0ece0), pants: hexc(0x3a3a40)},
	// 무이스카: 원형 보히오와 칠한 말뚝 울타리, 흰 면 망토의 갈색·청 무늬, 금 장신구
	"zipa": {wall: hexc(0xc8b088), feat: FRoundHouse, cloth: hexc(0xece4d0), tunic: hexc(0x7a4a2a), band: hexc(0xd8b040)},
	// 투피(투피남바): 초가 공동 가옥과 목책, 붉은 따오기 깃털, 우루쿰 몸칠
	"tupinamba": {cloth: hexc(0xc8302a), tunic: hexc(0x1e1e22), pants: hexc(0x9a5a3a), band: hexc(0xc8302a)},

	// ---- 고대 ----
	// 아케메네스: 페르세폴리스의 회색 석조 열주, 수사 궁수 프리즈의 청록 유약, 궁정복과 꼰 머리띠
	"achaemenid": {stone: hexc(0xa8a294), accent: hexc(0x5aa08a), cloth: hexc(0xd8c890), tunic: hexc(0x6a3a8a), sail: hexc(0xe8dcb0), band: hexc(0x6a3a8a)},
	// 고대 페르시아(메디아·엘람): 흙벽돌과 녹청 유약(초가 잔빌), 승마복과 칸디스, 둥근 방패
	"AncPersians": {wall: hexc(0xc4a47a), stone: hexc(0xb08a60), roof: hexc(0xc4a47a), trim: hexc(0x8a6a40), accent: hexc(0x3a7a6a), featOff: FColumns,
		cloth: hexc(0x8a5a2a), tunic: hexc(0xa8402a), shield: 1, sail: hexc(0xc8a878), band: hexc(0x8a5a2a)},
	// 아테네: 파르테논 처마의 이집트 청, 아마 흉갑(리노토락스), 흰·청 눈을 그린 삼층 노선
	"athens": {accent: hexc(0x2a5aa8), cloth: hexc(0xe8e0cc), tunic: hexc(0x2a4a8a), sail: hexc(0xf0ece0), band: hexc(0x2a2a30)},
	// 스파르타: 대리석 대신 회색 석회암과 라코니아 기와, 붉은 망토, 필로스 투구
	"lakedaimon": {wall: hexc(0xd8c8a8), stone: hexc(0xc4baa4), roof: hexc(0x9a4a2a), trim: hexc(0x6a3a22), featOff: FPortico, tunic: hexc(0x7a1a14),
		helm: hk(HelmPilos), sail: hexc(0xe8dcc8), sailEm: 5, band: hexc(0x8a2a1a)},
	// 마케도니아: 2단 기둥 무덤 정면, 자주 클라미스, 프리기아 투구
	"makedon": {trim: hexc(0x2a3a5a), accent: hexc(0xd8b040), cloth: hexc(0xe8dcc4), tunic: hexc(0x8a2a6a), sail: hexc(0xf0ece0), band: hexc(0x8a2a6a)},
	// 그리스(청동기 미케네): 키클롭스 회색 거석, 멧돼지 엄니 투구, 큰 사각 방패
	"hellas": {wall: hexc(0xd8c8a8), stone: hexc(0xa8a08e), trim: hexc(0x8a3a2a), accent: hexc(0x2a6a8a), featOff: FPortico, cloth: hexc(0xd8c8a8), tunic: hexc(0x3a5a8a),
		metal: hexc(0xc8a050), helm: hk(HelmBoar), shield: 3, sail: hexc(0xf0e8d8), band: hexc(0x8a3a2a)},
	// 트라키아: 여우 가죽 모자와 무늬 망토(zeira), 새끼사슴 가죽 장화
	"thracia": {cloth: hexc(0xc8b48a), tunic: hexc(0x8a2a1a), pants: hexc(0x9a7a54), helm: hk(HelmAlopekis), sail: hexc(0xc8b48a), sailEm: 6, band: hexc(0x7a4a2a)},
	// 미노아: 흰 회벽과 붉은 나무 기둥, 검은 기둥머리, 청 줄무늬 돛(추정)
	"knossos": {wood: hexc(0xa82a1a), trim: hexc(0x2a1a14), accent: hexc(0x2a6aa0), sail: hexc(0xf0e8d8), band: hexc(0x2a6aa0)},
	// 히타이트: 회색 거석 기초 위 흙벽돌(하투사), 짧은 킬트와 볏 투구
	"hatti": {wall: hexc(0xb8946a), stone: hexc(0x8a8478), accent: hexc(0x8a3a2a), cloth: hexc(0xd8c8a8), tunic: hexc(0x8a3a2a), sail: hexc(0xc8a878), band: hexc(0x8a3a2a)},
	// 아시리아: 석고 판석과 삼나무 들보 평지붕, 붉은 옷, 바이림의 방패 줄
	"ashur": {stone: hexc(0xd0ccbc), roof: hexc(0xc0a07a), cloth: hexc(0x8a2a2a), tunic: hexc(0xc8a040), sail: hexc(0xe8dcc0), band: hexc(0x8a2a2a)},
	// 바빌로니아: 이슈타르 문의 짙은 청 유약 벽돌과 노란 동물 띠, 흰 망토와 천모자(헤로도토스 1.195)
	"babylon": {accent: hexc(0x1f4ea0), roof2: hexc(0x1f4ea0), trim: hexc(0xc8a040), cloth: hexc(0xe8e0cc), tunic: hexc(0x2a4a8a), helm: hk(HelmCap), sail: hexc(0xe8e0cc), band: hexc(0x1f4ea0)},
	// 수메르: 점토 원뿔 모자이크 띠, 갈대 집, 구리, 역청 칠한 갈대배
	"sumer": {featOff: FStepMerlon, feat: FTileBand, cloth: hexc(0xc8b48a), tunic: hexc(0xe8dcc0), metal: hexc(0xb0703a), sail: hexc(0xd8c8a0), band: hexc(0x2a2420)},
	// 페니키아: 티레 자주와 삼나무, 말머리 이물(히포스), 자주 줄무늬 돛
	"phoenicia": {wood: hexc(0x7a4a2a), accent: hexc(0x6a1a5a), cloth: hexc(0xe8e0cc), tunic: hexc(0x6a1a5a), sail: hexc(0xe8dcc8), sailEm: 2, band: hexc(0x6a1a5a)},
	// 카르타고: 흰 스투코의 여러 층 집, 진홍, 신성대의 흰 방패(플루타르코스), 마르살라 전함
	"carthage": {wall: hexc(0xf0ece0), stone: hexc(0xd8c8a4), trim: hexc(0x8a2a2a), accent: hexc(0xa8322a), cloth: hexc(0xf0ece0), tunic: hexc(0xa8322a), sail: hexc(0xf0ece0), band: hexc(0xa8322a)},
	// 팔미라: 열주 거리와 계단 흉벽, 파르티아풍 바지와 로제트 띠 튜닉
	"palmyra": {feat: FStepMerlon, cloth: hexc(0xe8dcc0), tunic: hexc(0x7a2a3a), pants: hexc(0x3a4a6a), sail: hexc(0xc89a5a), band: hexc(0x7a2a3a)},
	// 이집트: 흰 아마 킬트, 청·노랑 띠 배
	"kemet": {accent: hexc(0x2a7aa0), band: hexc(0x2a6aa8)},
	// 푸루(추정): 흰 면옷과 사프란 띠
	"paurava": {cloth: hexc(0xf0ece0), tunic: hexc(0xc8902a), pants: hexc(0xe8e0d0), band: hexc(0xc8902a)},
	// 고조선(추정): 삼베와 가죽, 억새 지붕, 통나무배
	"gojoseon": {wall: hexc(0xb8a07a), roof: hexc(0xa88a4a), trim: hexc(0x6a4a2a), accent: hexc(0x6a4a2a), cloth: hexc(0xd8ccb0), tunic: hexc(0x6a4a2a), pants: hexc(0x8a7a5a), helm: hk(HelmCap), band: hexc(0x6a4a2a)},
	// 상(추정): 다진 흙 기단과 흑·주칠, 도철 청동 투구
	"yinshang": {stone: hexc(0xa89060), trim: hexc(0x1e1a18), accent: hexc(0xa82a1a), feat: FPodium, cloth: hexc(0x3a2a20), tunic: hexc(0xa82a1a), band: hexc(0xa82a1a)},
	// 락비엣(추정): 청동북의 동심원·지그재그 띠
	"aulac": {accent: hexc(0xb08a3a), band: hexc(0xb08a3a)},
	// 야마토(추정): 하니와의 붉은 칠, 검게 옻칠한 철판 단갑
	"yamato_court": {tunic: hexc(0xa8402a), metal: hexc(0x3a3a40), band: hexc(0xa8402a)},
}

// civCostume: 사료와 맞지 않는 문명권 복식을 문명별로 바꾼다
var civCostume = map[string]costume{
	"bulgaria":  cNone,    // 사슬·비늘 갑옷
	"kipchaks":  cKaftan,  // 석상 속 카프탄과 흉갑
	"poland":    cSurcoat, // 서방식 기사, 흰 독수리 서코트
	"irrawaddy": cKaftan,  // 꼰바웅 군복의 긴 웃옷
}

// civLookTweak: 문명별 병사 외형(맨몸·몸칠·기병 투구 등)
func civLookTweak(u *UnitData, l *Look, st *ArtStyle) {
	if l.Ship != "" || l.Siege != "" || l.Cart != "" || l.Robe || l.Weapon == WTool || l.Weapon == WNone || l.EA != eaNone {
		return
	}
	foot := l.Mount == MFoot
	switch st.Civ {
	case "tupinamba":
		// 맨몸에 우루쿰 붉은 몸칠과 붉은 깃털관
		if foot {
			l.Bare, l.HasPnt, l.Paint, l.Armor = true, true, hexc(0xb83020), 0
			if l.Helm != HelmNone {
				l.Helm = HelmFeather
			}
		}
	case "tamil", "angkor_realm":
		// 맨 상체(경무장)
		if foot && l.Armor <= 0.3 {
			l.Bare, l.Armor = true, 0
		}
	case "osman":
		if l.Mount == MHorse && l.Helm == HelmBork {
			l.Helm = HelmShishak // 기병은 치첵(챙·코가리개 달린 투구)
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

// curSail: 지금 만드는 배의 문명 돛 무늬(shipMesh가 배를 만드는 동안만 채운다)
var curSail struct {
	em int
	st *ArtStyle
}

// sailCloth: 문명 돛 색(없으면 기본)
func sailCloth(st *ArtStyle, def RGB) RGB {
	if st.Sail != (RGB{}) {
		return st.Sail
	}
	return def
}
