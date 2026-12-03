package main

import "math"

// 고대 문명별 복식: 몸 꼴(치마·긴 옷·흉갑 등), 머리 모양·수염, 목장식·망토 무늬, 신발.
// 옷은 문명 색이 주인이고 플레이어 색은 허리띠·단·망토 끝에만 쓴다(같은 플레이어 색이어도 문명이 갈린다).
// 근거: docs/research/research_ancient.md, research_ancient2.md. 확인 못 한 것은 '추정'.

type ancBody int

const (
	abTunic    ancBody = iota // 무릎 튜닉
	abKilt                    // 이집트: 맨가슴 + 흰 허리치마(앞자락)
	abRobe                    // 발목까지 긴 옷(바빌로니아·아케메네스 궁정복)
	abKaunakes                // 수메르: 층층 털술 치마
	abLoin                    // 미노아·락비엣: 짧은 허리싸개
	abTrousers                // 메디아·팔미라: 무릎 웃옷 + 바지
	abDhoti                   // 푸루: 흰 도티 + 어깨 천
	abHoplite                 // 그리스계: 흉갑 + 띠 치마(프테루게스) + 정강이받이
	abRoman                   // 로마: 붉은 튜닉 + 띠 갑옷
	abKeiko                   // 야마토: 괘갑 + 무릎 아래를 묶은 통바지
	abShang                   // 상: 짙은 웃옷과 붉은 단, 가죽 미늘
	abChoson                  // 고조선: 흰 삼베 저고리·바지
)

type ancDressT struct {
	body    ancBody
	cloth   RGB  // 웃옷(문명 색)
	cloth2  RGB  // 치마·바지
	trim    RGB  // 단·띠
	pattern int  // 0 없음, 1 앞 세로 띠, 2 바둑 무늬 망토(트라키아), 3 단 술(아시리아·바빌로니아)
	collar  RGB  // 넓은 목걸이(이집트)
	cloak   RGB  // 늘 두르는 망토(0이면 없음)
	beard   int  // 0 없음, 1 짧은, 2 길게 땋은 네모(메소포타미아·페르시아)
	hair    int  // 0 짧게, 1 길게 늘어뜨림, 2 상투, 3 땋은 꼬리(히타이트), 4 미즈라(야마토), 5 뒷머리 덩어리(아시리아)
	cap     int  // 투구 없을 때 쓰개: 0 없음, 1 고깔 펠트 모자(페니키아), 2 카우시아(마케도니아), 3 깃털 관(동선), 4 터번(인도), 5 머리띠(아케메네스), 6 흰 두건(이집트 카트)
	shoe    RGB  // 신(0이면 샌들: 맨발에 가죽 끈)
	upturn  bool // 코가 들린 신(히타이트)
	greaves bool // 무장 보병 정강이받이
	skin    RGB  // 피부 색(0이면 문명 기본)
	soft    bool // 청동 흉갑 대신 천·아마(스파르타)
	helm    int  // 병사 투구 덮어쓰기: HelmKind+1, helmCap이면 투구 없이 쓰개
	eliteH  int  // 정예 투구(HelmKind+1, 0이면 helm과 같음)
	eliteB  ancBody
	eliteOn bool // 정예는 eliteB 몸 꼴(아케메네스 궁정복·히타이트 긴 옷)
	wlen    float64
}

const helmCap = -1 // 투구 대신 문명 쓰개(ancHead의 cap)

// ancHelm: ancientLook 끝에서 병사 투구·무기 길이를 문명 고증대로 바꾼다
func ancHelm(u *UnitData, l *Look, st *ArtStyle) {
	d, ok := ancDressOf(st.Civ)
	if !ok || l.Weapon == WTool || l.Robe || l.Ship != "" || l.Siege != "" {
		return
	}
	elite := l.Elite || l.Tier >= 2
	h := d.helm
	if elite && d.eliteH != 0 {
		h = d.eliteH
	}
	switch {
	case h == helmCap:
		l.Helm = HelmNone
	case h > 0:
		l.Helm = HelmKind(h - 1)
	}
	if d.wlen > 0 && (l.Weapon == WPike || l.Weapon == WBow) {
		l.WLen = math.Max(l.WLen, d.wlen)
	}
}

// bodyFor: 정예는 다른 몸 꼴을 쓸 수 있다
func (d ancDressT) bodyFor(l Look) ancDressT {
	if d.eliteOn && (l.Elite || l.Tier >= 2) {
		d.body = d.eliteB
		if d.body == abRobe {
			d.cap = 5
		}
	}
	return d
}

var ancDress = map[string]ancDressT{
	// 로마: 붉은 튜닉, 무장은 띠 갑옷, 징 박은 샌들(칼리가)
	"roma": {body: abRoman, cloth: hexc(0xa02a24), cloth2: hexc(0xa02a24), trim: hexc(0xc9a040), beard: 0, hair: 0, greaves: false},
	// 아케메네스: 연노랑 궁정복(주름)과 자주 단, 꼰 머리띠, 길게 땋은 수염
	// 아케메네스: 보병은 턱끈 맨 부드러운 티아라·무릎 튜닉·바지, 정예는 발목 궁정복과 머리띠(수사 벽돌, 헤로도토스 7.61)
	"achaemenid": {body: abTrousers, cloth: hexc(0xd8c890), cloth2: hexc(0x8a6a4a), trim: hexc(0x6a3a8a), beard: 2, hair: 5, cap: 8, shoe: hexc(0x8a6a3a),
		helm: helmCap, eliteOn: true, eliteB: abRobe},
	// 메디아(고대 페르시아): 무릎 웃옷 + 바지 + 칸디스 망토, 두건
	"AncPersians": {body: abTrousers, cloth: hexc(0x8a5a2a), cloth2: hexc(0x6a4a30), trim: hexc(0xa8402a), cloak: hexc(0xa8402a), beard: 1, hair: 5, shoe: hexc(0x5a3a22), helm: int(HelmHood) + 1},
	// 아테네: 흰 아마 흉갑(리노토락스)과 청색 단, 정강이받이
	"athens": {body: abHoplite, cloth: hexc(0xe8e0cc), cloth2: hexc(0xe8e0cc), trim: hexc(0x2a4a8a), beard: 1, greaves: true},
	// 스파르타: 붉은 키톤과 붉은 망토, 긴 머리, 청동 흉갑
	"lakedaimon": {body: abHoplite, cloth: hexc(0x8a1e18), cloth2: hexc(0x8a1e18), trim: hexc(0xd8b040), cloak: hexc(0xa82a1a), beard: 1, hair: 1, greaves: true, soft: true, helm: int(HelmPilos) + 1},
	// 마케도니아: 흰 흉갑과 자줏빛 클라미스, 수염 없음, 가벼운 병사는 카우시아
	"makedon": {body: abHoplite, cloth: hexc(0xe8dcc4), cloth2: hexc(0xe8dcc4), trim: hexc(0x8a2a6a), cloak: hexc(0x8a2a6a), beard: 0, cap: 2, greaves: true, wlen: 1.75},
	// 그리스(미케네·호메로스 시대 해석): 짧은 튜닉에 띠 무늬 단, 청동 정강이받이
	"hellas": {body: abTunic, cloth: hexc(0xd8c8a8), cloth2: hexc(0x3a5a8a), trim: hexc(0x3a5a8a), pattern: 1, beard: 1, hair: 1, greaves: true},
	// 트라키아: 바둑 무늬 긴 망토(제이라)와 사슴가죽 장화, 여우털 모자
	"thracia": {body: abTunic, cloth: hexc(0xc8b48a), cloth2: hexc(0x9a7a54), trim: hexc(0x8a2a1a), pattern: 2, cloak: hexc(0x8a2a1a), beard: 1, shoe: hexc(0x9a7a54)},
	// 미노아: 맨가슴, 허리를 졸라맨 띠와 허리싸개, 긴 곱슬머리, 붉은 갈색 피부(벽화 관례)
	"knossos": {body: abLoin, cloth: hexc(0xd8a838), cloth2: hexc(0xd8a838), trim: hexc(0x2a6aa0), hair: 1, skin: hexc(0xc07a4a), helm: helmCap, eliteH: int(HelmBoar) + 1, cap: 9},
	// 히타이트: 짧은 소매 무릎 튜닉, 뒤로 땋은 머리, 코가 들린 신, 수염 없음
	"hatti": {body: abTunic, cloth: hexc(0xd8c8a8), cloth2: hexc(0xd8c8a8), trim: hexc(0x8a3a2a), hair: 3, shoe: hexc(0x7a2a1e), upturn: true,
		helm: int(HelmCrest) + 1, eliteOn: true, eliteB: abRobe},
	// 아시리아: 무릎 튜닉과 술 달린 단, 끈 장화, 길게 땋은 수염과 뒷머리
	"ashur": {body: abTunic, cloth: hexc(0x8a2a2a), cloth2: hexc(0x8a2a2a), trim: hexc(0xc8a040), pattern: 3, beard: 2, hair: 5, shoe: hexc(0x5a3a22), helm: int(HelmConical) + 1},
	// 바빌로니아: 발목까지 긴 술 달린 옷, 둥근 모자, 길게 땋은 수염
	// 바빌로니아: 뒤로 꼬리가 늘어진 천 터번, 발목까지 긴 술 달린 옷 위에 흰 망토
	"babylon": {body: abRobe, cloth: hexc(0x2a4a8a), cloth2: hexc(0x2a4a8a), trim: hexc(0xd8b040), pattern: 3, cloak: hexc(0xe8e0cc), beard: 2, hair: 1, cap: 7, shoe: hexc(0x6a4a2a), helm: helmCap},
	// 수메르: 층층 털술 치마(카우나케스), 맨가슴, 무장은 쇠 원판 박은 망토
	"sumer": {body: abKaunakes, cloth: hexc(0xe8dcc0), cloth2: hexc(0xe8dcc0), trim: hexc(0xb0703a), skin: hexc(0xb88a5e)},
	// 페니키아: 자주 띠를 두른 긴 튜닉, 고깔 펠트 모자, 수염
	// 페니키아: 위가 평평한 낮은 원통 모자(자주, 텔 도르), 미색 아마 흉갑과 흰 주름 치마
	"phoenicia": {body: abTunic, cloth: hexc(0xe8dcc0), cloth2: hexc(0xf0ece0), trim: hexc(0x6a1a5a), beard: 1, cap: 1, helm: helmCap},
	// 카르타고: 흰 아마 흉갑과 붉은 단(헬레니즘식), 짧은 수염
	"carthage": {body: abHoplite, cloth: hexc(0xf0ece0), cloth2: hexc(0xa8322a), trim: hexc(0xa8322a), beard: 1, greaves: true},
	// 팔미라: 긴소매 웃옷과 수놓은 세로 띠, 파르티아식 바지, 수염 없음
	"palmyra": {body: abTrousers, cloth: hexc(0xe8dcc0), cloth2: hexc(0x3a4a6a), trim: hexc(0x7a2a3a), pattern: 1, hair: 5, shoe: hexc(0x5a3a22)},
	// 이집트(신왕국): 맨가슴, 흰 허리치마 앞자락, 넓은 목걸이, 흰 두건, 수염 없음
	// 이집트: 검은 단발 가발에 청·흰 줄무늬 띠, 네메스는 정예(파라오)만
	"kemet": {body: abKilt, cloth: hexc(0xf0ece0), cloth2: hexc(0xf0ece0), trim: hexc(0x2a6aa8), collar: hexc(0x2a6aa8), cap: 6, skin: hexc(0xb07a50), helm: helmCap, eliteH: int(HelmNemes) + 1},
	// 푸루: 흰 도티와 어깨 천(우타리야), 상투·터번
	// 푸루: 흰 터번(위에 둥근 매듭), 정강이까지 흰 면 옷과 어깨 숄, 맨발, 몸보다 큰 긴 활(아리아노스 『인디카』 16)
	"paurava": {body: abDhoti, cloth: hexc(0xf0ece0), cloth2: hexc(0xf0ece0), trim: hexc(0xc8902a), hair: 2, cap: 4, beard: 1, helm: helmCap, wlen: 1.45},
	// 고조선: 흰 삼베 저고리·바지, 상투
	"gojoseon": {body: abChoson, cloth: hexc(0xd8ccb0), cloth2: hexc(0x8a7a5a), trim: hexc(0x6a4a2a), hair: 2, beard: 1, helm: helmCap, eliteH: int(HelmCap) + 1},
	// 상: 짙은 웃옷과 붉은 단, 가죽 미늘(무장), 상투
	// 상: 주칠 가죽 조끼(흰 무늬 선)와 흑칠색 무릎 치마, 맨다리, 둥근 청동 투구(도철 눈·깃털)
	"yinshang": {body: abShang, cloth: hexc(0xa82a1a), cloth2: hexc(0x2a1a14), trim: hexc(0xe8e0d0), hair: 2, helm: int(HelmShang) + 1},
	// 락비엣(동선): 허리싸개, 맨가슴, 깃털 관(동선 북의 전사 무늬)
	"aulac": {body: abLoin, cloth: hexc(0xb08a3a), cloth2: hexc(0x6a4a2a), trim: hexc(0x3a2a1a), cap: 3, skin: hexc(0xa8784a), helm: helmCap},
	// 야마토(고분 시대): 흰 웃옷에 무릎을 묶은 통바지(하니와), 미즈라 머리, 무장은 검은 괘갑
	"yamato_court": {body: abKeiko, cloth: hexc(0xe8e0d0), cloth2: hexc(0xe8e0d0), trim: hexc(0xa8402a), hair: 4, eliteH: int(HelmMabizashi) + 1},
}

func ancDressOf(civ string) (ancDressT, bool) {
	d, ok := ancDress[civ]
	return d, ok
}

// legs: 아랫도리 색(맨다리면 피부)
func (d ancDressT) legs(skin RGB) RGB {
	switch d.body {
	case abTrousers, abKeiko, abChoson:
		return d.cloth2
	}
	if d.shoe != (RGB{}) && d.body == abTunic && d.pattern == 2 {
		return d.cloth2 // 트라키아: 바지에 장화
	}
	return skin
}

// shin·feet: 정강이(장화·정강이받이·맨살)와 발(신)
func (d ancDressT) shinFeet(l Look, skin, metal RGB) (RGB, RGB) {
	foot := skin.Mix(hexc(0x6a4a2c), 0.55) // 샌들
	if d.shoe != (RGB{}) {
		foot = d.shoe
	}
	shin := d.legs(skin)
	if d.shoe != (RGB{}) && d.body != abRobe {
		shin = d.shoe // 장화
	}
	if d.greaves && l.Armor > 0.3 {
		shin = metal.Mix(hexc(0xc89a4a), 0.5) // 청동 정강이받이
	}
	if d.body == abKeiko {
		shin = d.cloth2.Scale(0.9)
	}
	return shin, foot
}

// ancChest: 가슴 색. 맨가슴은 피부, 무장 흉갑은 청동·쇠, 아마 흉갑은 흰 천.
func (d ancDressT) chest(l Look, skin, metal, cloth RGB) (RGB, Mat) {
	armored := l.Armor > 0.3
	switch d.body {
	case abKilt, abLoin, abDhoti:
		if !armored {
			return skin, MatSkin
		}
		if d.body == abKilt {
			return hexc(0xc8a060), MatMetal // 비늘 갑옷(신왕국 전차병·정예)
		}
		return hexc(0x8a6a3a), MatCloth // 가죽 웃옷
	case abKaunakes:
		if !armored {
			return skin, MatSkin
		}
		return hexc(0x6a4a2a), MatCloth // 쇠 원판 박은 가죽 망토(우르의 깃발)
	case abHoplite:
		if l.Armor > 0.55 && !d.soft {
			return hexc(0xc8964a), MatMetal // 청동 근육 흉갑
		}
		return d.cloth, MatCloth // 아마 흉갑
	case abRoman:
		if armored {
			return hexc(0xb8bcc0), MatMetal // 띠 갑옷
		}
	case abKeiko:
		if armored {
			return hexc(0x3a3a40), MatMetal // 검은 괘갑
		}
	case abShang:
		return d.cloth, MatCloth // 주칠 가죽 조끼
	case abTunic, abTrousers, abRobe:
		if l.Armor > 0.55 {
			return metal, MatMetal // 비늘·미늘 갑옷
		}
	}
	return cloth, MatCloth
}

// ancSkirt: 허리 아래 옷 꼴(humanMesh의 튜닉 자락 대신)
func ancSkirt(m *Mesh, d ancDressT, l Look, base V3, s, hipZ float64, cloth, pc, skin RGB) {
	cx, cy := base.X, base.Y
	Z := func(z float64) float64 { return base.Z + z*s }
	low := cloth.Mix(d.cloth2, 0.6)
	m.SetMat(MatCloth)
	switch d.body {
	case abKilt:
		// 흰 허리치마: 앞이 트인 사다리꼴 자락 + 플레이어 색 띠
		m.Lathe(cx, cy, Z(hipZ-0.12), 0.16*s, [][2]float64{{0, 0.082 * s}, {0.55, 0.07 * s}, {1, 0.064 * s}}, 10, d.cloth2, false)
		f := base.Add(v3(0.075*s, 0, 0))
		m.Face(d.cloth2.Scale(0.94), f.Add(v3(0.006*s, -0.03*s, (hipZ+0.04)*s)), f.Add(v3(0.006*s, 0.03*s, (hipZ+0.04)*s)), f.Add(v3(0.02*s, 0.045*s, (hipZ-0.15)*s)), f.Add(v3(0.02*s, -0.045*s, (hipZ-0.15)*s)))
		m.SetMat(MatFlat)
		m.Lathe(cx, cy, Z(hipZ+0.02), 0.022*s, [][2]float64{{0, 0.068 * s}, {1, 0.067 * s}}, 10, pc, false)
	case abRobe:
		// 발목까지 긴 옷: 아래가 넓고 단에 띠
		m.Lathe(cx, cy, Z(0.025), (hipZ+0.03)*s, [][2]float64{{0, 0.098 * s}, {0.4, 0.084 * s}, {0.8, 0.07 * s}, {1, 0.066 * s}}, 10, low, false)
		m.SetMat(MatFlat)
		m.Lathe(cx, cy, Z(0.025), 0.03*s, [][2]float64{{0, 0.1 * s}, {1, 0.097 * s}}, 10, d.trim, false)
		f := base.Add(v3(0.08*s, 0, 0))
		m.Face(pc, f.Add(v3(0.016*s, -0.01*s, 0.05*s)), f.Add(v3(0.016*s, 0.01*s, 0.05*s)), f.Add(v3(-0.012*s, 0.01*s, (hipZ+0.02)*s)), f.Add(v3(-0.012*s, -0.01*s, (hipZ+0.02)*s)))
		if d.pattern == 3 {
			ancFringe(m, cx, cy, Z(0.025), 0.098*s, 0.03*s, d.trim, 14)
		}
	case abKaunakes:
		// 층층 털술 치마: 세 단, 단마다 아래로 삐죽한 술
		for i := 0; i < 3; i++ {
			z0 := hipZ - 0.2 + float64(i)*0.07
			r := (0.092 - 0.008*float64(i)) * s
			m.SetMat(MatFur)
			m.Lathe(cx, cy, Z(z0), 0.075*s, [][2]float64{{0, r}, {1, r * 0.86}}, 10, d.cloth.Scale(1-0.04*float64(i)), false)
			m.SetMat(MatFlat)
			ancFringe(m, cx, cy, Z(z0), r, 0.025*s, d.cloth.Scale(0.8), 12)
		}
		m.SetMat(MatFlat)
		m.Lathe(cx, cy, Z(hipZ+0.01), 0.02*s, [][2]float64{{0, 0.068 * s}, {1, 0.067 * s}}, 10, pc, false)
	case abLoin:
		// 허리싸개: 굵은 띠와 앞 자락
		m.Lathe(cx, cy, Z(hipZ-0.05), 0.09*s, [][2]float64{{0, 0.07 * s}, {1, 0.066 * s}}, 10, d.cloth, false)
		f := base.Add(v3(0.07*s, 0, 0))
		m.Face(d.cloth.Scale(0.85), f.Add(v3(0, -0.025*s, (hipZ-0.04)*s)), f.Add(v3(0, 0.025*s, (hipZ-0.04)*s)), f.Add(v3(0.012*s, 0.018*s, (hipZ-0.16)*s)), f.Add(v3(0.012*s, -0.018*s, (hipZ-0.16)*s)))
		m.SetMat(MatMetal)
		m.Lathe(cx, cy, Z(hipZ+0.03), 0.03*s, [][2]float64{{0, 0.062 * s}, {0.5, 0.058 * s}, {1, 0.062 * s}}, 10, d.trim, false)
		m.SetMat(MatFlat)
		m.Lathe(cx, cy, Z(hipZ-0.05), 0.016*s, [][2]float64{{0, 0.071 * s}, {1, 0.071 * s}}, 10, pc, false)
	case abTrousers:
		// 무릎까지 오는 웃옷 자락(트인 앞) + 띠
		m.Lathe(cx, cy, Z(hipZ-0.2), 0.27*s, [][2]float64{{0, 0.09 * s}, {0.5, 0.078 * s}, {1, 0.066 * s}}, 10, cloth, false)
		m.SetMat(MatFlat)
		m.Lathe(cx, cy, Z(hipZ-0.2), 0.022*s, [][2]float64{{0, 0.091 * s}, {1, 0.089 * s}}, 10, d.trim, false)
		m.Lathe(cx, cy, Z(hipZ+0.02), 0.02*s, [][2]float64{{0, 0.068 * s}, {1, 0.067 * s}}, 10, pc, false)
	case abDhoti:
		// 무릎까지 늘어진 흰 도티(가랑이 사이 주름) + 플레이어 색 허리띠
		m.Lathe(cx, cy, Z(hipZ-0.17), 0.22*s, [][2]float64{{0, 0.07 * s}, {0.4, 0.08 * s}, {1, 0.066 * s}}, 10, d.cloth2, false)
		f := base.Add(v3(0.07*s, 0, 0))
		m.Face(d.cloth2.Scale(0.88), f.Add(v3(0.008*s, -0.012*s, (hipZ+0.03)*s)), f.Add(v3(0.008*s, 0.012*s, (hipZ+0.03)*s)), f.Add(v3(0.014*s, 0.008*s, (hipZ-0.16)*s)), f.Add(v3(0.014*s, -0.008*s, (hipZ-0.16)*s)))
		m.SetMat(MatFlat)
		m.Lathe(cx, cy, Z(hipZ+0.02), 0.022*s, [][2]float64{{0, 0.069 * s}, {1, 0.068 * s}}, 10, pc, false)
	case abHoplite:
		// 키톤 자락 위에 가죽·아마 띠(프테루게스)를 한 바퀴
		m.Lathe(cx, cy, Z(hipZ-0.12), 0.16*s, [][2]float64{{0, 0.078 * s}, {1, 0.064 * s}}, 10, d.cloth2.Mix(cloth, 0.3), false)
		m.SetMat(MatFlat)
		n := 12
		for i := 0; i < n; i++ {
			a0 := float64(i) / float64(n) * 2 * math.Pi
			a1 := (float64(i) + 0.8) / float64(n) * 2 * math.Pi
			r0, r1 := 0.07*s, 0.084*s
			z0, z1 := Z(hipZ+0.03), Z(hipZ-0.09)
			col := ternRGB(i%2 == 0, d.cloth, d.cloth.Scale(0.85))
			if l.Armor > 0.55 && !d.soft {
				col = ternRGB(i%2 == 0, hexc(0x8a5a32), hexc(0x7a4e2a))
			}
			m.Face(col, v3(cx+math.Cos(a0)*r0, cy+math.Sin(a0)*r0, z0), v3(cx+math.Cos(a1)*r0, cy+math.Sin(a1)*r0, z0),
				v3(cx+math.Cos(a1)*r1, cy+math.Sin(a1)*r1, z1), v3(cx+math.Cos(a0)*r1, cy+math.Sin(a0)*r1, z1))
		}
		m.Lathe(cx, cy, Z(hipZ+0.03), 0.02*s, [][2]float64{{0, 0.069 * s}, {1, 0.068 * s}}, 10, pc, false)
	case abRoman:
		// 붉은 튜닉 자락 + 앞에 늘어뜨린 가죽 띠(발테우스 앞치마)
		m.Lathe(cx, cy, Z(hipZ-0.13), 0.17*s, [][2]float64{{0, 0.08 * s}, {1, 0.064 * s}}, 10, d.cloth, false)
		m.SetMat(MatFlat)
		for k := -1; k <= 1; k++ {
			p := base.Add(v3(0.074*s, float64(k)*0.014*s, (hipZ+0.02)*s))
			m.Rod(p, p.Add(v3(0.012*s, 0, -0.13*s)), 0.005*s, 0.005*s, 3, hexc(0x4a3420))
		}
		m.Lathe(cx, cy, Z(hipZ+0.02), 0.022*s, [][2]float64{{0, 0.069 * s}, {1, 0.068 * s}}, 10, pc, false)
	case abKeiko:
		// 하니와의 통바지: 엉덩이~무릎이 불룩하고 무릎 아래를 끈으로 묶는다(다리는 humanMesh가 그림)
		if l.Armor > 0.3 {
			// 괘갑 자락(검은 미늘 치마)
			m.SetMat(MatMetal)
			m.Lathe(cx, cy, Z(hipZ-0.12), 0.16*s, [][2]float64{{0, 0.086 * s}, {1, 0.068 * s}}, 10, hexc(0x3a3a40), false)
			m.SetMat(MatFlat)
			for k := 0; k < 3; k++ {
				m.Lathe(cx, cy, Z(hipZ-0.11+float64(k)*0.05), 0.008*s, [][2]float64{{0, (0.085 - 0.005*float64(k)) * s}, {1, (0.084 - 0.005*float64(k)) * s}}, 10, d.trim, false)
			}
		} else {
			m.Lathe(cx, cy, Z(hipZ-0.08), 0.13*s, [][2]float64{{0, 0.074 * s}, {1, 0.066 * s}}, 10, d.cloth, false)
		}
		m.SetMat(MatFlat)
		m.Lathe(cx, cy, Z(hipZ+0.02), 0.02*s, [][2]float64{{0, 0.069 * s}, {1, 0.068 * s}}, 10, pc, false)
	case abShang, abChoson:
		// 엉덩이를 덮는 웃옷 자락(상은 무릎 치마)
		h := 0.12
		if d.body == abShang {
			h = 0.17
		}
		m.Lathe(cx, cy, Z(hipZ-h+0.05), (h+0.0)*s, [][2]float64{{0, 0.082 * s}, {1, 0.066 * s}}, 10, ternRGB(d.body == abShang, d.cloth, cloth), false)
		m.SetMat(MatFlat)
		m.Lathe(cx, cy, Z(hipZ-h+0.05), 0.02*s, [][2]float64{{0, 0.083 * s}, {1, 0.081 * s}}, 10, d.trim, false)
		m.Lathe(cx, cy, Z(hipZ+0.02), 0.02*s, [][2]float64{{0, 0.069 * s}, {1, 0.068 * s}}, 10, pc, false)
	default: // abTunic
		top := hipZ + 0.05
		bot := hipZ - 0.15
		if d.pattern == 3 {
			bot = hipZ - 0.2 // 아시리아: 조금 긴 튜닉
		}
		m.Lathe(cx, cy, Z(bot), (top-bot)*s, [][2]float64{{0, 0.082 * s}, {0.6, 0.068 * s}, {1, 0.064 * s}}, 10, cloth, false)
		m.SetMat(MatFlat)
		m.Lathe(cx, cy, Z(bot), 0.022*s, [][2]float64{{0, 0.083 * s}, {1, 0.081 * s}}, 10, d.trim, false)
		if d.pattern == 3 {
			ancFringe(m, cx, cy, Z(bot), 0.083*s, 0.03*s, d.trim, 14)
		}
		m.Lathe(cx, cy, Z(hipZ+0.02), 0.02*s, [][2]float64{{0, 0.069 * s}, {1, 0.068 * s}}, 10, pc, false)
	}
}

// ancFringe: 단 끝에 늘어진 술(작은 세모 줄)
func ancFringe(m *Mesh, cx, cy, z, r, h float64, c RGB, n int) {
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		a1 := a + math.Pi/float64(n)
		p0 := v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z)
		p1 := v3(cx+math.Cos(a1)*r, cy+math.Sin(a1)*r, z)
		pm := v3(cx+math.Cos((a+a1)/2)*r*1.02, cy+math.Sin((a+a1)/2)*r*1.02, z-h)
		m.Face(c, p0, p1, pm)
	}
}

// ancChestExtras: 가슴 둘레 장식(목걸이·어깨 천·띠 갑옷·괘갑 줄·수놓은 띠·원판)
func ancChestExtras(m *Mesh, d ancDressT, l Look, base V3, s, chestZ float64, pc RGB) {
	cx, cy := base.X, base.Y
	Z := func(z float64) float64 { return base.Z + z*s }
	m.Begin(1)
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	armored := l.Armor > 0.3
	if d.collar != (RGB{}) {
		// 이집트 넓은 목걸이(우세크): 금·청 두 줄
		m.Lathe(cx, cy, Z(chestZ+0.19), 0.035*s, [][2]float64{{0, 0.072 * s}, {1, 0.05 * s}}, 10, d.collar, false)
		m.Lathe(cx, cy, Z(chestZ+0.215), 0.016*s, [][2]float64{{0, 0.058 * s}, {1, 0.046 * s}}, 10, hexc(0xd8b040), false)
	}
	switch d.body {
	case abDhoti:
		// 어깨에 걸친 천(우타리야): 왼어깨에서 오른허리로
		m.SetMat(MatCloth)
		a := base.Add(v3(0.06*s, 0.05*s, (chestZ+0.22)*s))
		b := base.Add(v3(0.07*s, -0.06*s, (chestZ+0.03)*s))
		m.Face(d.trim, a, a.Add(v3(0.004*s, -0.03*s, -0.012*s)), b, b.Add(v3(0, 0.03*s, 0.012*s)))
	case abRoman:
		if armored {
			// 띠 갑옷: 가로 쇠띠
			for k := 0; k < 4; k++ {
				z := chestZ + 0.03 + float64(k)*0.045
				m.Lathe(cx, cy, Z(z), 0.006*s, [][2]float64{{0, 0.077 * s}, {1, 0.077 * s}}, 10, hexc(0x5a5a60), false)
			}
		}
	case abKeiko:
		if armored {
			for k := 0; k < 4; k++ {
				z := chestZ + 0.03 + float64(k)*0.05
				m.Lathe(cx, cy, Z(z), 0.006*s, [][2]float64{{0, 0.078 * s}, {1, 0.078 * s}}, 10, d.trim, false)
			}
		} else {
			// 곡옥 목걸이
			for k := -2; k <= 2; k++ {
				p := base.Add(v3(0.068*s, float64(k)*0.014*s, (chestZ+0.2-math.Abs(float64(k))*0.008)*s))
				m.Sphere(p.X, p.Y, p.Z, 0.007*s, 4, ternRGB(k == 0, hexc(0x2a8a5a), hexc(0xd8c8a0)))
			}
		}
	case abShang:
		// 주칠 가죽 조끼의 흰 무늬 선(무장은 줄이 촘촘)
		n := ternI(armored, 4, 2)
		for k := 0; k < n; k++ {
			z := chestZ + 0.04 + float64(k)*0.18/float64(n)
			m.Lathe(cx, cy, Z(z), 0.006*s, [][2]float64{{0, 0.078 * s}, {1, 0.078 * s}}, 10, d.trim, false)
		}
	case abKaunakes:
		if armored {
			// 어깨에 두른 점박이 망토(흰 점)
			for k := 0; k < 9; k++ {
				a := -1.6 + float64(k)*0.4
				z := chestZ + 0.08 + float64(k%2)*0.06
				m.Sphere(cx+math.Cos(a)*0.078*s, cy+math.Sin(a)*0.078*s, Z(z), 0.009*s, 4, hexc(0xe8e0d0))
			}
		}
	case abHoplite:
		if l.Armor > 0.55 && !d.soft {
			// 청동 근육 흉갑의 가슴 선
			p := base.Add(v3(0.078*s, 0, (chestZ+0.15)*s))
			m.Rod(p.Add(v3(0, -0.035*s, 0)), p.Add(v3(0, 0.035*s, 0)), 0.004*s, 0.004*s, 3, hexc(0x8a5a2a))
		} else {
			// 아마 흉갑의 어깨덮개와 단 색
			m.Lathe(cx, cy, Z(chestZ+0.01), 0.018*s, [][2]float64{{0, 0.07 * s}, {1, 0.07 * s}}, 10, d.trim, false)
		}
	case abTunic, abTrousers, abRobe:
		if d.pattern == 1 {
			// 앞 가운데 세로 띠(수놓은 띠·자주 띠)
			f := base.Add(v3(0.077*s, 0, 0))
			m.Face(d.trim, f.Add(v3(0, -0.011*s, (chestZ+0.02)*s)), f.Add(v3(0, 0.011*s, (chestZ+0.02)*s)), f.Add(v3(0.003*s, 0.011*s, (chestZ+0.2)*s)), f.Add(v3(0.003*s, -0.011*s, (chestZ+0.2)*s)))
		}
		if d.body == abRobe {
			// 궁정복 어깨 주름 띠
			m.Lathe(cx, cy, Z(chestZ+0.17), 0.02*s, [][2]float64{{0, 0.082 * s}, {1, 0.07 * s}}, 10, d.trim, false)
		}
	}
}

// ancCloak: 늘 두르는 망토(스파르타 붉은 망토·메디아 칸디스·트라키아 바둑 무늬 제이라)
func ancCloak(m *Mesh, d ancDressT, neck V3, s, sw float64, pc RGB) {
	m.Begin(1)
	m.SetMat(MatCloth)
	fl := 0.04 + math.Abs(sw)*0.05
	a, b := neck.Add(v3(-0.06*s, 0.075*s, -0.02*s)), neck.Add(v3(-0.06*s, -0.075*s, -0.02*s))
	c, e := neck.Add(v3(-(0.1+fl)*s, -0.1*s, -0.4*s)), neck.Add(v3(-(0.1+fl)*s, 0.1*s, -0.4*s))
	if d.pattern != 2 {
		m.Face(d.cloak, a, b, c, e)
		// 끝단에 플레이어 색
		m.Face(pc, lerp3(e, a, 0.12), lerp3(c, b, 0.12), c, e)
		return
	}
	// 트라키아 제이라: 바둑 무늬(4×5칸)
	for i := 0; i < 4; i++ {
		for j := 0; j < 5; j++ {
			u0, u1 := float64(i)/4, float64(i+1)/4
			v0, v1 := float64(j)/5, float64(j+1)/5
			p := func(u, v float64) V3 { return lerp3(lerp3(a, b, u), lerp3(e, c, u), v) }
			col := ternRGB((i+j)%2 == 0, d.cloak, hexc(0xe8dcc0))
			if j == 4 {
				col = pc
			}
			m.Face(col, p(u0, v0), p(u1, v0), p(u1, v1), p(u0, v1))
		}
	}
}

// ancHead: 머리 모양·수염·투구 없을 때의 쓰개
func ancHead(m *Mesh, d ancDressT, l Look, head V3, s float64, hair, skin, pc RGB) {
	m.Begin(1)
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	bare := l.Helm == HelmNone
	// 수염
	switch d.beard {
	case 2:
		// 길게 땋은 네모 수염(가로 줄)
		top := head.Add(v3(0.042*s, 0, -0.03*s))
		m.Box(top.X-0.012*s, top.Y-0.03*s, top.Z-0.085*s, top.X+0.012*s, top.Y+0.03*s, top.Z, hair, hair.Scale(1.1))
		for k := 1; k < 4; k++ {
			z := top.Z - float64(k)*0.021*s
			m.Face(hair.Scale(0.6), v3(top.X+0.0125*s, top.Y-0.03*s, z), v3(top.X+0.0125*s, top.Y+0.03*s, z), v3(top.X+0.0125*s, top.Y+0.03*s, z-0.004*s), v3(top.X+0.0125*s, top.Y-0.03*s, z-0.004*s))
		}
	case 1:
		m.Face(hair.Scale(0.9), head.Add(v3(0.04*s, -0.035*s, -0.025*s)), head.Add(v3(0.04*s, 0.035*s, -0.025*s)), head.Add(v3(0.055*s, 0.015*s, -0.07*s)), head.Add(v3(0.052*s, -0.015*s, -0.07*s)))
	}
	// 머리 모양
	switch d.hair {
	case 1:
		// 등까지 늘어뜨린 긴 머리
		m.Rod(head.Add(v3(-0.04*s, 0, 0.01*s)), head.Add(v3(-0.06*s, 0, -0.14*s)), 0.04*s, 0.03*s, 6, hair)
	case 3:
		// 히타이트: 뒤로 땋아 늘인 꼬리
		m.Rod(head.Add(v3(-0.045*s, 0, 0.0)), head.Add(v3(-0.07*s, 0, -0.18*s)), 0.014*s, 0.008*s, 4, hair)
	case 5:
		// 아시리아·페르시아: 목덜미에 뭉친 곱슬 뒷머리
		m.Sphere(head.X-0.045*s, head.Y, head.Z-0.05*s, 0.042*s, 6, hair)
	case 2:
		if bare || d.cap == 4 && l.Helm == HelmNone {
			m.Sphere(head.X-0.01*s, head.Y, head.Z+0.07*s, 0.022*s, 5, hair) // 상투
		}
	case 4:
		if bare {
			// 미즈라: 귀 옆에 묶어 늘인 고리 둘
			for _, sd := range []float64{-1, 1} {
				p := head.Add(v3(0, sd*0.055*s, -0.03*s))
				m.Sphere(p.X, p.Y, p.Z, 0.02*s, 5, hair)
				m.Sphere(p.X, p.Y, p.Z-0.035*s, 0.016*s, 5, hair)
			}
		}
	}
	if !bare {
		return
	}
	// 투구 없을 때 쓰개
	switch d.cap {
	case 1:
		// 페니키아: 위가 평평한 낮은 원통 모자(페즈형)
		m.SetMat(MatCloth)
		m.Lathe(head.X-0.006*s, head.Y, head.Z+0.015*s, 0.06*s, [][2]float64{{0, 0.055 * s}, {1, 0.05 * s}}, 9, d.trim, true)
	case 2:
		if l.Weapon != WTool {
			// 마케도니아 카우시아(넓적한 펠트 모자)
			m.SetMat(MatCloth)
			m.Lathe(head.X-0.004*s, head.Y, head.Z+0.035*s, 0.03*s, [][2]float64{{0, 0.062 * s}, {0.6, 0.068 * s}, {1, 0.03 * s}}, 10, hexc(0xc8b48a), true)
		}
	case 3:
		// 동선 깃털 관: 머리띠에 꽂아 뒤로 펼친 긴 깃털
		m.Lathe(head.X-0.004*s, head.Y, head.Z+0.02*s, 0.02*s, [][2]float64{{0, 0.054 * s}, {1, 0.052 * s}}, 9, d.trim, false)
		for k := -3; k <= 3; k++ {
			a := float64(k) * 0.3
			p := head.Add(v3(-0.02*s, math.Sin(a)*0.04*s, 0.035*s))
			q := p.Add(v3(-0.08*s, math.Sin(a)*0.07*s, 0.14*s*math.Cos(a*0.6)))
			m.Face(ternRGB(k%2 == 0, hexc(0xe8e0c8), hexc(0x3a2a1a)), p.Add(v3(0, -0.006*s, 0)), p.Add(v3(0, 0.006*s, 0)), q.Add(v3(0, 0.01*s, 0)), q.Add(v3(0, -0.01*s, 0)))
		}
	case 4:
		if l.Weapon != WTool {
			// 인도 터번(흰 천을 감아 올림)
			m.SetMat(MatCloth)
			m.Lathe(head.X-0.006*s, head.Y, head.Z+0.0*s, 0.075*s, [][2]float64{{0, 0.056 * s}, {0.6, 0.06 * s}, {1, 0.03 * s}}, 9, hexc(0xf0ece0), true)
			m.SetMat(MatFlat)
			m.Lathe(head.X-0.006*s, head.Y, head.Z+0.02*s, 0.012*s, [][2]float64{{0, 0.059 * s}, {1, 0.059 * s}}, 9, d.trim, false)
		}
	case 5:
		// 아케메네스 꼰 머리띠
		m.Lathe(head.X-0.004*s, head.Y, head.Z+0.03*s, 0.014*s, [][2]float64{{0, 0.054 * s}, {1, 0.053 * s}}, 9, d.trim, false)
	case 6:
		// 이집트: 어깨에 닿는 검은 단발 가발과 청·흰 줄무늬 머리띠
		if !hdModels {
			m.Lathe(head.X-0.01*s, head.Y, head.Z-0.055*s, 0.125*s, [][2]float64{{0, 0.062 * s}, {0.6, 0.06 * s}, {1, 0.02 * s}}, 9, hexc(0x14100e), false)
		}
		// 정밀 모형은 얼굴을 열어 둔 단발 가발(body.go wigMesh)을 머리띠 아래에 따로 그린다
		m.Lathe(head.X-0.004*s, head.Y, head.Z+0.02*s, 0.008*s, [][2]float64{{0, 0.061 * s}, {1, 0.06 * s}}, 9, d.trim, false)
		m.Lathe(head.X-0.004*s, head.Y, head.Z+0.028*s, 0.006*s, [][2]float64{{0, 0.06 * s}, {1, 0.059 * s}}, 9, hexc(0xf0ece0), false)
	case 7:
		// 바빌로니아: 감아 올린 천 터번과 뒤로 늘어진 꼬리
		m.SetMat(MatCloth)
		m.Lathe(head.X-0.006*s, head.Y, head.Z+0.0*s, 0.065*s, [][2]float64{{0, 0.056 * s}, {0.7, 0.058 * s}, {1, 0.04 * s}}, 9, hexc(0xe8e0cc), true)
		m.Face(hexc(0xd8d0bc), head.Add(v3(-0.05*s, -0.02*s, 0.03*s)), head.Add(v3(-0.05*s, 0.02*s, 0.03*s)), head.Add(v3(-0.09*s, 0.015*s, -0.12*s)), head.Add(v3(-0.09*s, -0.015*s, -0.12*s)))
	case 8:
		if l.Weapon != WTool {
			// 아케메네스 보병: 턱끈으로 묶은 부드러운 펠트 티아라(둥근 천 모자)
			m.SetMat(MatCloth)
			m.Lathe(head.X-0.008*s, head.Y, head.Z-0.03*s, 0.11*s, [][2]float64{{0, 0.058 * s}, {0.5, 0.062 * s}, {0.85, 0.05 * s}, {1, 0.02 * s}}, 9, d.cloth.Scale(0.95), true)
		}
	case 9:
		// 미노아: 이마 띠
		m.Lathe(head.X-0.004*s, head.Y, head.Z+0.02*s, 0.012*s, [][2]float64{{0, 0.056 * s}, {1, 0.056 * s}}, 9, d.trim, false)
	}
}
