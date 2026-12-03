package main

import "math"

// 나라별 고유 디자인: 같은 권역이라도 문명마다 집 모양·탑 지붕·성 본성·방패 문장·옷 강조색·투구·주민 모자가 다르다.

// 집 모양
const (
	hDefault    = iota
	hCrossGable // 브리튼: T자 맞배 돌집
	hJetty      // 부르고뉴·데인: 위층이 튀어나온 목조 골조 집
	hLonghouse  // 바이킹·고트·색슨: 긴 목조 홀
	hTowerHouse // 이탈리아: 높은 탑 집
	hManor      // 폴란드: 기둥 현관이 있는 흰 장원 저택
	hOverhang   // 튀르크·불가리아: 돌 1층 + 내민 나무 2층과 퇴창
	hCourtyard  // 로마·에스파냐·페르시아: 안뜰 집
	hIzba       // 슬라브·바랑인·리투아니아: 통나무 집과 조각 박공
	hGassho     // 일본: 가파른 초가(갓쇼즈쿠리) / 성주 이후 마치야
	hHanok      // 고려: ㄱ자 한옥
	hApsidal    // 마야: 끝이 둥근 초가 집
	hHazarashen // 아르메니아: 평지붕 위 층층 통나무 천창
	hTallHip    // 프랑크: 높은 우진각 지붕과 지붕창
	hMashrabiya // 사라센: 나무 격자 퇴창이 있는 2층 집
	hKasbah     // 베르베르: 기운 모서리 탑의 흙 성채 집
	hGranary    // 말리: 흙집과 원뿔 지붕 곳간
	hSiheyuan   // 중국: 담으로 두른 사합원
	hHanTower   // 위: 한나라 망루식 다층 집
	hStiltCurve // 오: 강남 물가 기둥 집
	hStoneBase  // 촉: 높은 돌 축대 위 집
	hLogKang    // 여진: 통나무 집과 큰 굴뚝(온돌)
	hFeltGate   // 거란: 펠트 천막과 목조 대문
	hWagon      // 훈: 바퀴 수레 위 천막
	hBalbal     // 쿠만: 유르트와 돌 석인상
	hOrnateYurt // 타타르: 무늬 띠 장식 유르트
	hHaveli     // 힌두스탄: 돌출 발코니(자로카)가 있는 하벨리
	hVeranda    // 구자라트: 기둥 베란다와 평지붕
	hGableTown  // 튜턴: 박공을 길로 낸 높은 상인 집
	hBaroque    // 보헤미아: 둥근 박공의 도시 집
	hPorchLong  // 마자르: 옆으로 기둥 툇마루가 달린 긴 집
	hHipCottage // 켈트: 낮은 회벽 초가 오두막
	hByzDome    // 비잔틴: 작은 돔을 얹은 집
	hCubeDome   // 시칠리아: 붉은 돔 정육면체 집
	hAdobeShrine
	hViet // 베트남: 붉은 기둥 툇마루 + 황토 벽 + 휜 기와
)

// 탑 지붕
const (
	cDefault   = iota
	cPepper    // 프랑크·부르고뉴: 가늘고 높은 원뿔
	cHelm      // 튜턴: 라인 투구 지붕(네 박공 + 마름모 첨탑)
	cSaddle    // 데인·색슨: 맞배지붕 탑
	cSpire4    // 마자르: 네 귀 작은 첨탑 + 가운데 높은 첨탑
	cTent      // 바랑인·슬라브: 높은 팔각 천막 지붕
	cAttic     // 폴란드: 물결 장식 난간(아티카)
	cBartizan  // 에스파냐·포르투갈: 모서리 망대 달린 흉벽
	cSwallow   // 이탈리아: 제비꼬리 흉벽
	cIrish     // 켈트: 가는 원형 탑 돌 원뿔
	cDome      // 비잔틴·시칠리아: 북 위의 작은 돔
	cSvan      // 조지아: 높은 탑 + 돌출 망루 + 낮은 피라미드
	cBulb      // 보헤미아: 바로크 양파 첨탑
	cBrickPyr  // 리투아니아: 벽돌 피라미드
	cMamluk    // 사라센: 팔각 + 구근 꼭대기
	cTileDome  // 페르시아·타타르: 푸른 타일 돔
	cPagoda2   // 중국: 두 겹 처마 누각
	cPavilion  // 고려: 열린 정자 지붕
	cOctPagoda // 거란: 벽돌 팔각탑
	cChhatri   // 힌두스탄: 차트리
	cShikhara  // 구자라트: 작은 시카라
	cOvoo      // 몽골·훈·쿠만: 나무 망루 + 깃발 장대
	cPyatthat  // 버마: 금빛 겹지붕 첨탑
	cPrangCap  // 크메르: 옥수수 모양 탑
	cHornCap   // 말레이: 뿔 지붕 망대
	cVietCap   // 베트남: 휜 겹처마 누각
)

// 성 본성
const (
	kDefault = iota
	kDonjon  // 프랑크: 높은 원형 주탑
	kNorman  // 브리튼·시칠리아: 네모 노르만 본성 + 모서리 소탑
	kOrden   // 튜턴·리투아니아·폴란드: 벽돌 기사단 성(가파른 붉은 지붕)
	kKremlin // 슬라브·바랑인: 가운데 양파 돔 대성당
	kRedFort // 힌두스탄: 붉은 사암 성문과 차트리
	kAlcazar // 에스파냐·포르투갈: 높은 오마주 탑
)

// 방패 문장
const (
	eNone = iota
	eCross
	eSaltire
	eChevron
	eNordic
	eDouble
	eCrescent
	eCrescentStar
	eSun
	eDisc
	eTriDots
	eFiveDots
	eWheel
	eEagle
	eTower
	eQuarter
	eTamga
	eLily
	eYinYang
	ePillars
	eWaves
	eTrident
	eLabrys // 미노아 양날 도끼
)

type civShapeDef struct {
	house, cap, keep, emblem int
	em, tunic                RGB
	vilHat                   int // HelmKind+1
}

var (
	emRed   = hexc(0xb82a24)
	emWhite = hexc(0xf0ece0)
	emGold  = hexc(0xd8b040)
	emBlack = hexc(0x222222)
	emBlue  = hexc(0x2a4a9a)
	emGreen = hexc(0x2a7a4a)
)

var civShapes = map[string]civShapeDef{
	"england":      {hCrossGable, cDefault, kNorman, eCross, emRed, hexc(0x6a2a2a), hk(HelmCap)},
	"gaels":        {hHipCottage, cIrish, kDefault, eTriDots, emWhite, hexc(0x2a6a3a), 0},
	"francia":      {hTallHip, cPepper, kDonjon, eLily, emGold, hexc(0x2a3a8a), hk(HelmCap)},
	"burgundy":     {hJetty, cPepper, kDefault, eSaltire, emRed, hexc(0x8a2a3a), hk(HelmCap)},
	"heptarchy":    {hLonghouse, cSaddle, kNorman, eChevron, emGold, hexc(0x6a5a2a), 0},
	"gothia":       {hLonghouse, cDefault, kDefault, eTamga, emGold, hexc(0x5a3a2a), hk(HelmFur)},
	"reich":        {hGableTown, cHelm, kOrden, eCross, emBlack, hexc(0x3a3a3a), hk(HelmCap)},
	"bohemia":      {hBaroque, cBulb, kDefault, eQuarter, emRed, hexc(0x8a2a2a), hk(HelmCap)},
	"norse":        {hLonghouse, cDefault, kDefault, eWheel, emWhite, hexc(0x8a6a2a), 0},
	"denmark":      {hJetty, cSaddle, kDefault, eNordic, emWhite, hexc(0xa82a2a), 0},
	"rusnorse":     {hIzba, cTent, kKremlin, eTrident, emGold, hexc(0x2a4a7a), hk(HelmFur)},
	"hungary":      {hPorchLong, cSpire4, kDefault, eDouble, emWhite, hexc(0x2a6a3a), hk(HelmKolpak)},
	"slavia":       {hIzba, cTent, kKremlin, eSun, emGold, hexc(0xa82a2a), hk(HelmFur)},
	"bulgaria":     {hOverhang, cDefault, kDefault, eChevron, emGold, hexc(0x2a6a3a), hk(HelmFur)},
	"lithuania":    {hIzba, cBrickPyr, kOrden, ePillars, emGold, hexc(0x2a4a2a), hk(HelmCap)}, // 주민: 양모 펠트 모자(추정)
	"poland":       {hManor, cAttic, kOrden, eEagle, emWhite, hexc(0xb82a2a), hk(HelmKolpak)},
	"eastrome":     {hByzDome, cDome, kDefault, eEagle, emGold, hexc(0x5a2a6a), 0},
	"castile":      {hCourtyard, cBartizan, kAlcazar, eTower, emGold, hexc(0xa8402a), hk(HelmCap)},
	"comuni":       {hTowerHouse, cSwallow, kDefault, eQuarter, emWhite, hexc(0x2a5a4a), hk(HelmCap)},
	"portugal":     {hDefault, cBartizan, kAlcazar, eFiveDots, emBlue, hexc(0x2a3a8a), hk(HelmCap)},
	"sicily":       {hCubeDome, cDome, kNorman, eTriDots, emGold, hexc(0xa8582a), 0},
	"roma":         {hCourtyard, cDefault, kDefault, eEagle, emGold, hexc(0x9a2a24), 0},
	"armenia":      {hHazarashen, cDefault, kDefault, eWheel, emGold, hexc(0xa83a2a), hk(HelmCap)},
	"georgia":      {hTowerHouse, cSvan, kDefault, eCross, emRed, hexc(0x8a2a2a), hk(HelmFur)},
	"eranshahr":    {hCourtyard, cTileDome, kDefault, eSun, emGold, hexc(0x2a6a8a), hk(HelmTurban)},
	"caliphate":    {hMashrabiya, cMamluk, kDefault, eCrescent, emWhite, hexc(0x6a5a3a), hk(HelmTurban)},
	"osman":        {hOverhang, cDefault, kDefault, eCrescentStar, emWhite, hexc(0xa82a2a), hk(HelmTurban)},
	"maghreb":      {hKasbah, cDefault, kDefault, eWaves, emGold, hexc(0x2a6a6a), hk(HelmTurban)},
	"manden":       {hGranary, cDefault, kDefault, eChevron, emGold, hexc(0xc8902a), hk(HelmCap)},
	"abyssinia":    {hDefault, cDefault, kDefault, eCross, emGold, hexc(0x2a7a3a), 0},
	"ulus":         {hDefault, cOvoo, kDefault, eSun, emGold, hexc(0x2a5a9a), hk(HelmFur)},
	"hunnic":       {hWagon, cOvoo, kDefault, eTamga, emRed, hexc(0x6a3a2a), hk(HelmFur)},
	"kipchaks":     {hBalbal, cOvoo, kDefault, eTamga, emGold, hexc(0x9a3a2a), hk(HelmFur)},
	"timurid":      {hOrnateYurt, cTileDome, kDefault, eCrescent, emGold, hexc(0x2a7a7a), hk(HelmFur)},
	"zhongyuan":    {hSiheyuan, cPagoda2, kDefault, eDisc, emGold, hexc(0xa82a24), hk(HelmStraw)},
	"nihon":        {hGassho, cDefault, kDefault, eDisc, emRed, hexc(0x2a2a3a), hk(HelmStraw)},
	"haedong":      {hHanok, cPavilion, kDefault, eYinYang, emRed, hexc(0x2a6a6a), hk(HelmGat)},
	"jurchen_jin":  {hLogKang, cDefault, kDefault, eSun, emGold, hexc(0x4a6a3a), hk(HelmFur)},
	"khitan_liao":  {hFeltGate, cOctPagoda, kDefault, eTamga, emGold, hexc(0x6a4a2a), hk(HelmFur)},
	"shuhan":       {hStoneBase, cDefault, kDefault, eDisc, emGreen, hexc(0x2a6a3a), hk(HelmStraw)},
	"caowei":       {hHanTower, cPagoda2, kDefault, eDisc, emBlue, hexc(0x2a3a6a), hk(HelmStraw)},
	"dongwu":       {hStiltCurve, cDefault, kDefault, eWaves, emRed, hexc(0xa83a2a), hk(HelmStraw)},
	"siam_realm":   {hDefault, cPrangCap, kDefault, eSun, emGold, hexc(0xb54a32), hk(HelmConical)},
	"irrawaddy":    {hDefault, cPyatthat, kDefault, eSun, emGold, hexc(0x8a5a2a), 0},
	"angkor_realm": {hDefault, cPrangCap, kDefault, eWheel, emGold, hexc(0x6a4a2a), 0},
	"nusantara":    {hDefault, cHornCap, kDefault, eWaves, emGold, hexc(0x2a5a3a), 0},
	"daiviet":      {hViet, cVietCap, kDefault, eSun, emGold, hexc(0x2a4a2a), hk(HelmStraw)},
	"hindsultan":   {hHaveli, cChhatri, kRedFort, eSun, emGold, hexc(0x2a5a3a), hk(HelmTurban)},
	"bengal":       {hDefault, cDefault, kDefault, eWheel, emGold, hexc(0xa83a2a), hk(HelmTurban)},
	"tamil":        {hDefault, cDefault, kDefault, eWheel, emGold, hexc(0xc8902a), 0},
	"rajput":       {hVeranda, cShikhara, kDefault, eSun, emRed, hexc(0xc85a2a), hk(HelmTurban)},
	"mexica":       {hAdobeShrine, cDefault, kDefault, eSun, emBlue, hexc(0x2a6aa8), 0},
	"maya_cities":  {hApsidal, cDefault, kDefault, eChevron, emGreen, hexc(0x2a8a6a), 0},
	"tawantin":     {hDefault, cDefault, kDefault, eSun, emGold, hexc(0xa82a2a), hk(HelmCap)},
	"arauco":       {hDefault, cDefault, kDefault, eTriDots, emWhite, hexc(0x2a3a8a), 0},
	"zipa":         {hDefault, cDefault, kDefault, eSun, emGold, hexc(0xc89a2a), 0},
	"tupinamba":    {hDefault, cDefault, kDefault, eWaves, emRed, hexc(0x2a8a3a), 0},
}

func applyCivShape(s *ArtStyle, key string) {
	d, ok := civShapes[key]
	if !ok {
		return
	}
	s.House, s.Cap, s.Keep, s.Emblem, s.EmCol, s.Tunic, s.VilHat = d.house, d.cap, d.keep, d.emblem, d.em, d.tunic, d.vilHat
}

// ---- 방패 문장 ----

// emblemOn은 방패 면(at(a,b): a 가로, b 세로, 단위는 방패 크기 s 기준) 위에 문명 문장을 그린다.
func emblemOn(m *Mesh, kind int, c RGB, at func(a, b float64) V3, r float64) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	q := func(a0, b0, a1, b1 float64) { m.Face(c, at(a0, b0), at(a1, b0), at(a1, b1), at(a0, b1)) }
	bar := func(a0, b0, a1, b1, w float64) {
		da, db := a1-a0, b1-b0
		l := math.Hypot(da, db)
		na, nb := -db/l*w/2, da/l*w/2
		m.Face(c, at(a0-na, b0-nb), at(a1-na, b1-nb), at(a1+na, b1+nb), at(a0+na, b0+nb))
	}
	disc := func(a, b, rr float64, n int) {
		var pts []V3
		for i := 0; i < n; i++ {
			t := float64(i) / float64(n) * 2 * math.Pi
			pts = append(pts, at(a+math.Cos(t)*rr, b+math.Sin(t)*rr))
		}
		m.Face(c, pts...)
	}
	w := r * 0.22
	switch kind {
	case eCross:
		q(-w/2, -r*0.8, w/2, r*0.8)
		q(-r*0.6, -w/2+r*0.15, r*0.6, w/2+r*0.15)
	case eSaltire:
		bar(-r*0.6, -r*0.6, r*0.6, r*0.6, w)
		bar(-r*0.6, r*0.6, r*0.6, -r*0.6, w)
	case eChevron:
		bar(-r*0.6, -r*0.2, 0, r*0.4, w)
		bar(0, r*0.4, r*0.6, -r*0.2, w)
	case eNordic:
		q(-r*0.3-w/2, -r*0.8, -r*0.3+w/2, r*0.8)
		q(-r*0.7, -w/2, r*0.7, w/2)
	case eDouble:
		q(-w/2, -r*0.8, w/2, r*0.8)
		q(-r*0.45, r*0.25, r*0.45, r*0.25+w*0.8)
		q(-r*0.3, r*0.55, r*0.3, r*0.55+w*0.8)
	case eCrescent, eCrescentStar:
		var pts []V3
		for i := 0; i <= 10; i++ {
			t := -2.2 + 4.4*float64(i)/10
			pts = append(pts, at(math.Cos(t)*r*0.55-r*0.1, math.Sin(t)*r*0.55))
		}
		for i := 10; i >= 0; i-- {
			t := -1.9 + 3.8*float64(i)/10
			pts = append(pts, at(math.Cos(t)*r*0.42+r*0.05, math.Sin(t)*r*0.42))
		}
		m.Face(c, pts...)
		if kind == eCrescentStar {
			disc(r*0.4, 0, r*0.12, 5)
		}
	case eSun:
		disc(0, 0, r*0.28, 10)
		for i := 0; i < 8; i++ {
			t := float64(i) / 8 * 2 * math.Pi
			bar(math.Cos(t)*r*0.35, math.Sin(t)*r*0.35, math.Cos(t)*r*0.65, math.Sin(t)*r*0.65, w*0.5)
		}
	case eDisc:
		disc(0, 0, r*0.42, 14)
	case eTriDots:
		for i := 0; i < 3; i++ {
			t := float64(i)/3*2*math.Pi + 0.5
			disc(math.Cos(t)*r*0.35, math.Sin(t)*r*0.35, r*0.16, 8)
		}
	case eFiveDots:
		for _, p := range [][2]float64{{0, 0}, {-0.35, 0.35}, {0.35, 0.35}, {-0.35, -0.35}, {0.35, -0.35}} {
			disc(p[0]*r, p[1]*r, r*0.13, 7)
		}
	case eWheel:
		disc(0, 0, r*0.12, 8)
		for i := 0; i < 8; i++ {
			t := float64(i) / 8 * 2 * math.Pi
			bar(0, 0, math.Cos(t)*r*0.6, math.Sin(t)*r*0.6, w*0.4)
		}
	case eEagle:
		// 펼친 날개와 몸통
		m.Face(c, at(0, r*0.45), at(-r*0.7, r*0.2), at(-r*0.5, -r*0.05), at(0, r*0.05))
		m.Face(c, at(0, r*0.45), at(0, r*0.05), at(r*0.5, -r*0.05), at(r*0.7, r*0.2))
		q(-w*0.6, -r*0.55, w*0.6, r*0.5)
		disc(0, r*0.55, r*0.1, 6)
	case eTower:
		q(-r*0.35, -r*0.55, r*0.35, r*0.25)
		for _, a := range []float64{-0.35, -0.05, 0.25} {
			q(a*r, r*0.25, (a+0.1)*r, r*0.4)
		}
	case eQuarter:
		q(-r*0.6, 0, 0, r*0.6)
		q(0, -r*0.6, r*0.6, 0)
	case eTamga:
		bar(0, -r*0.6, 0, r*0.1, w*0.6)
		bar(0, r*0.1, -r*0.4, r*0.55, w*0.6)
		bar(0, r*0.1, r*0.4, r*0.55, w*0.6)
	case eLily:
		m.Face(c, at(0, r*0.65), at(-r*0.14, r*0.1), at(0, -r*0.3), at(r*0.14, r*0.1))
		m.Face(c, at(-r*0.1, 0), at(-r*0.55, r*0.35), at(-r*0.45, -r*0.1), at(-r*0.15, -r*0.2))
		m.Face(c, at(r*0.1, 0), at(r*0.15, -r*0.2), at(r*0.45, -r*0.1), at(r*0.55, r*0.35))
		q(-r*0.3, -r*0.28, r*0.3, -r*0.18)
	case eYinYang:
		var pts []V3
		for i := 0; i <= 12; i++ {
			t := math.Pi/2 + math.Pi*float64(i)/12
			pts = append(pts, at(math.Cos(t)*r*0.5, math.Sin(t)*r*0.5))
		}
		m.Face(c, pts...)
		disc(0, r*0.25, r*0.12, 6)
	case ePillars:
		q(-r*0.4, -r*0.5, -r*0.15, r*0.3)
		q(r*0.15, -r*0.5, r*0.4, r*0.3)
		q(-r*0.5, r*0.3, r*0.5, r*0.45)
	case eWaves:
		for _, b := range []float64{-0.3, 0, 0.3} {
			for i := 0; i < 4; i++ {
				a0 := -0.6 + float64(i)*0.3
				bar(a0*r, b*r, (a0+0.15)*r, (b+0.12)*r, w*0.5)
				bar((a0+0.15)*r, (b+0.12)*r, (a0+0.3)*r, b*r, w*0.5)
			}
		}
	case eTrident:
		bar(0, -r*0.6, 0, r*0.5, w*0.6)
		bar(-r*0.4, r*0.5, -r*0.4, -r*0.05, w*0.5)
		bar(r*0.4, r*0.5, r*0.4, -r*0.05, w*0.5)
		bar(-r*0.4, -r*0.05, r*0.4, -r*0.05, w*0.5)
	case eLabrys:
		bar(0, -r*0.7, 0, r*0.7, w*0.4)
		m.Face(c, at(0, r*0.35), at(-r*0.6, r*0.65), at(-r*0.6, r*0.05))
		m.Face(c, at(0, r*0.35), at(r*0.6, r*0.05), at(r*0.6, r*0.65))
	}
}

// ---- 새 투구 ----

func helmetExtra(m *Mesh, l Look, head V3, s float64, metal, pc RGB) {
	switch l.Helm {
	case HelmMorion:
		// 챙이 위로 휜 투구와 높은 볏
		m.Lathe(head.X, head.Y, head.Z+0.0*s, 0.08*s, [][2]float64{{0, 0.1 * s}, {0.15, 0.06 * s}, {0.5, 0.058 * s}, {1, 0.02 * s}}, 12, metal, false)
		m.Face(metal.Scale(0.9), head.Add(v3(-0.06*s, 0, 0.06*s)), head.Add(v3(0.06*s, 0, 0.06*s)), head.Add(v3(0.03*s, 0, 0.13*s)), head.Add(v3(-0.03*s, 0, 0.13*s)))
	case HelmSallet:
		// 뒤로 길게 빠진 살레와 눈 틈
		m.LatheAxis(head.Add(v3(0.03*s, 0, -0.01*s)), v3(-1, 0, 0.12), 0.15*s, [][2]float64{{0, 0.064 * s}, {0.5, 0.066 * s}, {1, 0.03 * s}}, 10, metal, true)
		m.Lathe(head.X, head.Y, head.Z+0.01*s, 0.06*s, [][2]float64{{0, 0.064 * s}, {1, 0.02 * s}}, 10, metal, false)
		m.SetMat(MatFlat)
		m.Face(hexc(0x141414), head.Add(v3(0.063*s, -0.04*s, 0.0)), head.Add(v3(0.063*s, 0.04*s, 0.0)), head.Add(v3(0.063*s, 0.04*s, 0.012*s)), head.Add(v3(0.063*s, -0.04*s, 0.012*s)))
	case HelmKolpak:
		m.SetMat(MatFur)
		m.Lathe(head.X, head.Y, head.Z+0.0*s, 0.1*s, [][2]float64{{0, 0.066 * s}, {0.6, 0.064 * s}, {1, 0.055 * s}}, 10, hexc(0x2a2018), true)
		m.SetMat(MatCloth)
		m.Face(pc, head.Add(v3(-0.04*s, 0, 0.1*s)), head.Add(v3(0.0, 0, 0.1*s)), head.Add(v3(-0.06*s, 0.01*s, 0.06*s)))
		m.SetMat(MatFlat)
		m.Face(hexc(0xf0f0e8), head.Add(v3(0.0, 0.05*s, 0.06*s)), head.Add(v3(-0.02*s, 0.06*s, 0.2*s)), head.Add(v3(-0.035*s, 0.055*s, 0.19*s)))
	case HelmShishak:
		m.Lathe(head.X, head.Y, head.Z-0.005*s, 0.15*s, [][2]float64{{0, 0.06 * s}, {0.4, 0.056 * s}, {0.75, 0.025 * s}, {1, 0.004 * s}}, 10, metal, false)
		if hdModels {
			// 사슬 드림: 얼굴 앞은 열어 둔다
			old := m.SetMat(MatMail)
			eaFlaps(m, head, s, 0.95, 0.062, 0.0, 0.072, -0.075, 9, metal.Scale(0.75), RGB{}, 0, 0, RGB{})
			m.SetMat(old)
		} else {
			m.Lathe(head.X, head.Y, head.Z-0.07*s, 0.07*s, [][2]float64{{0, 0.07 * s}, {1, 0.062 * s}}, 10, metal.Scale(0.75), false)
		}
		m.SetMat(MatCloth)
		m.Lathe(head.X, head.Y, head.Z+0.0, 0.025*s, [][2]float64{{0, 0.063 * s}, {1, 0.063 * s}}, 10, pc.Mix(hexc(0xf0ece0), 0.4), false)
	case HelmGat:
		m.SetMat(MatFlat)
		blk := hexc(0x18181c)
		m.Lathe(head.X, head.Y, head.Z+0.035*s, 0.012*s, [][2]float64{{0, 0.13 * s}, {1, 0.13 * s}}, 14, blk, true)
		m.Lathe(head.X, head.Y, head.Z+0.045*s, 0.07*s, [][2]float64{{0, 0.045 * s}, {1, 0.04 * s}}, 10, blk, true)
	case HelmSpangen:
		m.Lathe(head.X, head.Y, head.Z-0.005*s, 0.12*s, [][2]float64{{0, 0.06 * s}, {0.5, 0.05 * s}, {1, 0.008 * s}}, 8, metal.Mix(hexc(0xc89a50), 0.35), false)
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			p := head.Add(v3(math.Cos(a)*0.058*s, math.Sin(a)*0.058*s, 0))
			m.Rod(p, head.Add(v3(0, 0, 0.11*s)), 0.006*s, 0.004*s, 3, hexc(0xc89a40))
		}
	case HelmBarbute:
		m.Lathe(head.X, head.Y, head.Z-0.07*s, 0.14*s, [][2]float64{{0, 0.064 * s}, {0.7, 0.064 * s}, {1, 0.03 * s}}, 12, metal, true)
		m.SetMat(MatFlat)
		// Y자 얼굴 틈
		m.Face(hexc(0x141414), head.Add(v3(0.065*s, -0.008*s, -0.06*s)), head.Add(v3(0.065*s, 0.008*s, -0.06*s)), head.Add(v3(0.065*s, 0.008*s, 0.0)), head.Add(v3(0.065*s, -0.008*s, 0.0)))
		m.Face(hexc(0x141414), head.Add(v3(0.065*s, -0.04*s, 0.0)), head.Add(v3(0.065*s, 0.04*s, 0.0)), head.Add(v3(0.065*s, 0.04*s, 0.012*s)), head.Add(v3(0.065*s, -0.04*s, 0.012*s)))
	case HelmSpectacle:
		m.Lathe(head.X, head.Y, head.Z-0.005*s, 0.11*s, [][2]float64{{0, 0.06 * s}, {0.5, 0.055 * s}, {1, 0.01 * s}}, 10, metal, false)
		for _, d := range []float64{-1, 1} {
			e := head.Add(v3(0.06*s, d*0.022*s, -0.01*s))
			m.LatheAxis(e, v3(1, 0, 0), 0.008*s, [][2]float64{{0, 0.016 * s}, {1, 0.016 * s}}, 8, metal.Scale(0.85), false)
		}
	case HelmBascinet, HelmHounskull:
		// 바시넷: 둥글고 뒤로 뾰족한 두개모와 어깨까지 덮는 사슬 목가리개
		m.Lathe(head.X, head.Y, head.Z-0.1*s, 0.09*s, [][2]float64{{0, 0.086 * s}, {0.6, 0.068 * s}, {1, 0.063 * s}}, 10, metal.Scale(0.78), false)
		m.LatheAxis(head.Add(v3(0.002*s, 0, -0.012*s)), v3(-0.12, 0, 1), 0.14*s, [][2]float64{{0, 0.065 * s}, {0.35, 0.062 * s}, {0.7, 0.042 * s}, {0.9, 0.018 * s}, {1, 0.004 * s}}, 10, metal, false)
		if l.Helm == HelmHounskull {
			// 앞으로 뾰족 튀어나온 면갑(눈 틈과 숨구멍)
			m.LatheAxis(head.Add(v3(0.035*s, 0, -0.012*s)), v3(1, 0, -0.05), 0.075*s, [][2]float64{{0, 0.052 * s}, {0.55, 0.032 * s}, {1, 0.004 * s}}, 8, metal.Scale(0.95), false)
			m.SetMat(MatFlat)
			for _, d := range []float64{-1, 1} {
				e := head.Add(v3(0.068*s, d*0.02*s, 0.008*s))
				m.Face(hexc(0x141414), e.Add(v3(0, -0.012*s, -0.003*s)), e.Add(v3(0, 0.012*s, -0.003*s)), e.Add(v3(-0.006*s, 0.012*s, 0.004*s)), e.Add(v3(-0.006*s, -0.012*s, 0.004*s)))
			}
		}
	case HelmAlopekis:
		// 알로페키스: 여우 가죽 모자(귀 둘, 뒤로 늘어진 꼬리 자락)
		m.SetMat(MatFur)
		fox := hexc(0xb0602a)
		m.Lathe(head.X-0.004*s, head.Y, head.Z-0.008*s, 0.095*s, [][2]float64{{0, 0.064 * s}, {0.5, 0.06 * s}, {1, 0.02 * s}}, 10, fox, true)
		for _, d := range []float64{-1, 1} {
			p := head.Add(v3(0.01*s, d*0.03*s, 0.07*s))
			m.Face(fox.Scale(0.85), p.Add(v3(0, -0.012*s, 0)), p.Add(v3(0, 0.012*s, 0)), p.Add(v3(-0.004*s, d*0.004*s, 0.04*s)))
		}
		m.Face(fox.Scale(0.9), head.Add(v3(-0.06*s, -0.03*s, 0.03*s)), head.Add(v3(-0.06*s, 0.03*s, 0.03*s)), head.Add(v3(-0.085*s, 0.02*s, -0.12*s)), head.Add(v3(-0.085*s, -0.02*s, -0.12*s)))
		m.Face(hexc(0xf0ece0), head.Add(v3(-0.085*s, 0.02*s, -0.12*s)), head.Add(v3(-0.085*s, -0.02*s, -0.12*s)), head.Add(v3(-0.088*s, 0, -0.15*s)))
	case HelmBork:
		// 뵈르크: 높은 흰 펠트 모자, 뒤로 늘어진 자락, 이마의 금 숟가락 꽂이
		m.SetMat(MatCloth)
		felt := hexc(0xece6d8)
		m.Lathe(head.X-0.006*s, head.Y, head.Z-0.005*s, 0.17*s, [][2]float64{{0, 0.062 * s}, {0.15, 0.06 * s}, {1, 0.07 * s}}, 10, felt, true)
		m.Face(felt.Scale(0.92), head.Add(v3(-0.07*s, -0.045*s, 0.16*s)), head.Add(v3(-0.07*s, 0.045*s, 0.16*s)), head.Add(v3(-0.095*s, 0.04*s, -0.07*s)), head.Add(v3(-0.095*s, -0.04*s, -0.07*s)))
		m.SetMat(MatMetal)
		m.Rod(head.Add(v3(0.058*s, 0, 0.0)), head.Add(v3(0.066*s, 0, 0.075*s)), 0.009*s, 0.006*s, 4, hexc(0xd8b040))
	case HelmLitham:
		// 리탐: 쪽빛 터번과 코·입을 가린 천
		m.SetMat(MatCloth)
		ind := hexc(0x2a2a40).Mix(pc, 0.15)
		m.Lathe(head.X-0.005*s, head.Y, head.Z+0.0*s, 0.085*s, [][2]float64{{0, 0.064 * s}, {0.3, 0.076 * s}, {0.6, 0.076 * s}, {0.9, 0.055 * s}, {1, 0.02 * s}}, 12, ind, false)
		m.Lathe(head.X-0.002*s, head.Y, head.Z-0.055*s, 0.05*s, [][2]float64{{0, 0.056 * s}, {1, 0.054 * s}}, 10, ind.Scale(0.9), false)
		m.Face(ind.Scale(0.85), head.Add(v3(-0.06*s, -0.02*s, -0.01*s)), head.Add(v3(-0.06*s, 0.02*s, -0.01*s)), head.Add(v3(-0.085*s, 0.015*s, -0.13*s)), head.Add(v3(-0.085*s, -0.015*s, -0.13*s)))
	case HelmTassel:
		m.Lathe(head.X, head.Y, head.Z-0.01*s, 0.11*s, [][2]float64{{0, 0.066 * s}, {0.3, 0.06 * s}, {1, 0.012 * s}}, 10, metal, false)
		m.Lathe(head.X, head.Y, head.Z-0.07*s, 0.07*s, [][2]float64{{0, 0.07 * s}, {1, 0.064 * s}}, 10, metal.Scale(0.8), false)
		m.SetMat(MatFur)
		m.Cone(head.X, head.Y, head.Z+0.1*s, 0.07*s, 0.03*s, 6, hexc(0xc82a24))
	default:
		if ancientHelm(l.Helm) {
			ancientHelmet(m, l, head, s, metal, pc)
		}
	}
}
