package main

import "math"

// 문명별 건축 특징과 건물 세부(문틀·창턱·모서리 돌·목조 골조·지붕 장식 등).
// 같은 양식(ArtStyle)을 쓰는 문명도 색과 특징 비트로 서로 다르게 보인다.

const (
	FHalfTimber  uint64 = 1 << iota // 목조 골조(하프팀버)
	FStepGable                      // 계단식 박공
	FBrick                          // 붉은 벽돌 석조
	FDormer                         // 지붕창
	FShutters                       // 색칠한 덧창
	FChimney                        // 굴뚝
	FStriped                        // 줄무늬 석조(아블라크·벽돌 띠)
	FArcade                         // 1층 아치 회랑
	FWindCatcher                    // 바람탑(바드기르)
	FPencil                         // 연필형 미너렛
	FIwan                           // 큰 아치 정문(이완)
	FRidgeOrn                       // 용마루 끝 장식(치미)
	FHornRoof                       // 뿔 모양 안장 지붕
	FPrang                          // 옥수수 모양 탑(프랑)
	FBangla                         // 휘어진 벵골 지붕
	FShikhara                       // 시카라 탑
	FGopuram                        // 고푸람 탑문
	FToron                          // 진흙 첨탑 부벽
	FRoofComb                       // 지붕 볏(마야)
	FTrapezoid                      // 사다리꼴 문·창
	FSpire                          // 높은 뾰족 첨탑
	FTileBand                       // 처마 밑 채색 타일 띠
	FDancheong                      // 단청 띠
	FGoldSpire                      // 금빛 겹지붕 첨탑
	FKasbah                         // 톱니 흉벽과 기운 모서리 탑
	FPattern                        // 마름모 무늬 채색 기와
	FDomes                          // 큰 건물 위 돔
	FIrimoya                        // 팔작지붕 박공(일본)
	FShinkabe                       // 흰 벽에 드러낸 검은 기둥·인방(일본)
	FMonkeyHead                     // 벽에서 튀어나온 나무 들보 끝(악숨)
	FPortico                        // 기둥 현관과 삼각 박공(로마 신전 정면)
	FRoundHouse                     // 개척기 원형 초가집(켈트)
	FPodium                         // 높은 돌 기단 위 목조·회벽 건물(동아시아)
)

func (st *ArtStyle) Has(f uint64) bool { return st.Feat&f != 0 }

type civArt struct {
	f                                             uint64
	upturn                                        float64 // 처마 끝 들림(동아시아)
	roofK                                         int     // RoofKind+1 (0 그대로)
	wall, stone, roof, roof2, trim, accent, cloth RGB
	wallM, stoneM, roofM                          Mat
	helm                                          int // HelmKind+1 (0 그대로)
	shield                                        int
	pitch                                         float64
	round                                         int // 1 둥근 탑, 2 네모 탑
}

func hk(k HelmKind) int { return int(k) + 1 }

var civArts = map[string]civArt{
	// 서유럽
	"england":   {f: FChimney | FDormer, roof: hexc(0x565c66), roofM: MatSlate, stone: hexc(0xa9a59a), accent: hexc(0x2a4a7a), helm: hk(HelmKettle), shield: 2, round: 1},
	"gaels":     {f: FChimney | FRoundHouse, wall: hexc(0xece6d6), roof: hexc(0xb89a52), roofM: MatThatch, stone: hexc(0x8e8a80), accent: hexc(0x2a6a3a), helm: hk(HelmNasal), cloth: hexc(0x3a6a3a), pitch: 1.2, round: 1},
	"francia":   {f: FDormer | FShutters, roof: hexc(0x4a5262), roofM: MatSlate, stone: hexc(0xd2c8b0), accent: hexc(0x2a4a9a), helm: hk(HelmNasal), shield: 2, pitch: 1.35, round: 1},
	"burgundy":  {f: FHalfTimber | FShutters | FPattern, roof: hexc(0x9a4a2a), roof2: hexc(0xd0a836), stone: hexc(0xd8cba8), accent: hexc(0x7a2a2a), helm: hk(HelmSallet), shield: 2},
	"heptarchy": {f: FHalfTimber | FChimney, roof: hexc(0xa88a4a), roofM: MatThatch, wall: hexc(0xe0d4b4), stone: hexc(0xa49e90), accent: hexc(0x6a3a22), helm: hk(HelmNasal), pitch: 1.15},
	// 중부 유럽
	"gothia":  {f: FHalfTimber, roof: hexc(0x5a4a3a), roofM: MatSlate, wall: hexc(0xc8b088), stone: hexc(0x948d80), accent: hexc(0x5a3a1a), helm: hk(HelmSpangen), cloth: hexc(0x6a4a2a)},
	"reich":   {f: FStepGable | FBrick | FHalfTimber, roof: hexc(0x8a3a28), stone: hexc(0xa8583a), accent: hexc(0x2a2a2a), helm: hk(HelmGreat), shield: 2},
	"bohemia": {f: FSpire | FShutters, roof: hexc(0xb0502a), roof2: hexc(0x3a5a50), stone: hexc(0xd8ceb6), accent: hexc(0x2a5a4a), helm: hk(HelmKettle), round: 2},
	// 북유럽
	"norse":    {f: FRidgeOrn, roof: hexc(0x3e2a1c), trim: hexc(0x8a2a1a), accent: hexc(0x8a2a1a), helm: hk(HelmNasal)},
	"denmark":  {f: FStepGable | FHalfTimber | FBrick, wall: hexc(0xe8dcc0), roof: hexc(0x9a3a28), roofM: MatTile, stone: hexc(0xa85a3e), accent: hexc(0xa82a2a), helm: hk(HelmSpectacle), pitch: 1.3},
	"rusnorse": {f: FRidgeOrn | FDomes, roof: hexc(0x4a6a3a), roof2: hexc(0xd8b040), accent: hexc(0x2a4a7a), helm: hk(HelmConical), shield: 2},
	// 동유럽
	"hungary":   {f: FShutters, wall: hexc(0xeae2cc), roof: hexc(0x7a4a2a), roofM: MatSlate, roof2: hexc(0x3a6a4a), accent: hexc(0x2a6a3a), helm: hk(HelmFur), round: 1},
	"slavia":    {roof: hexc(0x4b5a3a), roof2: hexc(0xd8b040), accent: hexc(0xa83a2a), helm: hk(HelmConical)},
	"bulgaria":  {f: FStriped, roof: hexc(0x9a4a2a), roofM: MatTile, roof2: hexc(0x4a7a5a), stone: hexc(0xd8c8a8), accent: hexc(0xa8583a), helm: hk(HelmShishak), round: 2},
	"lithuania": {f: FBrick | FStepGable, roof: hexc(0x8a3a28), roofM: MatTile, roof2: hexc(0x6a3a2a), stone: hexc(0xa8553a), accent: hexc(0x2a4a2a), helm: hk(HelmConical)},
	"poland":    {f: FBrick | FSpire | FShutters, roof: hexc(0x9a3a2a), roofM: MatTile, roof2: hexc(0x3a7a6a), stone: hexc(0xb0603e), accent: hexc(0xc8c8c8), helm: hk(HelmKettle)},
	// 지중해·로마
	"eastrome": {f: FStriped | FDomes, roof2: hexc(0x6a7a8a), stone: hexc(0xd8c8a8), accent: hexc(0xa8583a), helm: hk(HelmConical), shield: 2},
	"castile":  {f: FShutters | FTileBand, wall: hexc(0xf4eee2), stone: hexc(0xe8dcc0), roof2: hexc(0x2a6a8a), accent: hexc(0x2a5a8a), helm: hk(HelmMorion)},
	"comuni":   {f: FArcade | FStriped, roof: hexc(0xb85a30), stone: hexc(0xe0d4b8), accent: hexc(0x4a6a4a), helm: hk(HelmBarbute), round: 2},
	"portugal": {f: FShutters | FTileBand, wall: hexc(0xf6f2ea), roof: hexc(0xc0603a), stone: hexc(0xece4d0), accent: hexc(0x3a5aa8), helm: hk(HelmMorion)},
	"sicily":   {f: FArcade | FStriped | FDomes, roof2: hexc(0xc04a32), stone: hexc(0xd8c49a), accent: hexc(0x6a4a2a), helm: hk(HelmNasal), shield: 2},
	"roma":     {f: FArcade | FPortico, accent: hexc(0x9a2a24), helm: hk(HelmRoman), shield: 3},
	// 캅카스
	"armenia": {wall: hexc(0xc8907a), stone: hexc(0xc89078), roof: hexc(0x8f6a52), accent: hexc(0x8a3a2a), helm: hk(HelmConical)},
	"georgia": {stone: hexc(0xdacba2), wall: hexc(0xd2c098), roof: hexc(0x6a6a5a), roofM: MatSlate, accent: hexc(0xa82a2a), helm: hk(HelmConical), shield: 2},
	// 중동
	"eranshahr": {f: FIwan | FWindCatcher | FTileBand, roof2: hexc(0x2a82b8), accent: hexc(0x2a7ab0), helm: hk(HelmShishak)},
	"caliphate": {f: FStriped, roof2: hexc(0xd8c8a0), stone: hexc(0xe8d6aa), accent: hexc(0x8a5a3a), helm: hk(HelmTurban)},
	"osman":     {f: FPencil, roof2: hexc(0x6a7480), stone: hexc(0xe8e2d2), accent: hexc(0xa82a2a), helm: hk(HelmShishak)},
	"maghreb":   {f: FKasbah, wall: hexc(0xc08a5a), stone: hexc(0xc89a6a), roof: hexc(0xc89a6a), roof2: hexc(0x2a7a4a), accent: hexc(0x2a6a4a), helm: hk(HelmTurban), round: 2},
	// 아프리카
	"manden":    {f: FToron, accent: hexc(0xd8b040), helm: hk(HelmCap)},
	"abyssinia": {f: FMonkeyHead, wall: hexc(0x9a7a5a), stone: hexc(0x9a8068), roof: hexc(0xb89a52), roofM: MatThatch, accent: hexc(0xd8b040), helm: hk(HelmNone), round: 1},
	// 초원
	"ulus":     {roof2: hexc(0x3a7ab0), accent: hexc(0x3a7ab0), helm: hk(HelmFur)},
	"hunnic":   {wall: hexc(0xb8a888), roof: hexc(0x8a7a5a), roof2: hexc(0x6a2a1a), trim: hexc(0x6a2a1a), accent: hexc(0x6a2a1a), helm: hk(HelmConical)},
	"kipchaks": {wall: hexc(0xddcfb0), roof: hexc(0xc8b890), roof2: hexc(0xa83a2a), accent: hexc(0xa83a2a), helm: hk(HelmShishak)},
	"timurid":  {f: FTileBand, wall: hexc(0xece2c8), roof2: hexc(0x2a8a8a), accent: hexc(0x2a8a8a), helm: hk(HelmFur)},
	// 동아시아
	"zhongyuan":   {f: FRidgeOrn | FDancheong | FPodium, upturn: 1, roof: hexc(0x3e4a56), roof2: hexc(0xd8a830), trim: hexc(0xb0302a), accent: hexc(0x2e7a5a), helm: hk(HelmTassel)},
	"nihon":       {f: FIrimoya | FShinkabe | FPodium, wall: hexc(0xf2eee6), roof: hexc(0x2c3038), trim: hexc(0x2a2018), accent: hexc(0x2a2018), stone: hexc(0xbab4a8), helm: hk(HelmKabuto)},
	"haedong":     {f: FDancheong | FRidgeOrn | FPodium, upturn: 0.6, roof: hexc(0x4a5058), trim: hexc(0x2a7a6a), accent: hexc(0xb8382a), helm: hk(HelmConical)},
	"jurchen_jin": {f: FRidgeOrn | FPodium, upturn: 0.8, roof: hexc(0x4a6a4a), trim: hexc(0x8a2a2a), accent: hexc(0x8a2a2a), helm: hk(HelmFur)},
	"khitan_liao": {f: FBrick | FPodium, upturn: 0.7, roof: hexc(0x5a4a3a), trim: hexc(0x8a3a2a), stone: hexc(0xa86a4a), accent: hexc(0x8a3a2a), helm: hk(HelmFur)},
	"shuhan":      {f: FDancheong | FPodium, upturn: 0.9, roof: hexc(0x3a4a3a), trim: hexc(0x2a6a3a), accent: hexc(0x2a6a3a), wall: hexc(0xe2d6ba), helm: hk(HelmConical)},
	"caowei":      {f: FDancheong | FPodium, upturn: 0.9, roof: hexc(0x343644), trim: hexc(0x2a3a6a), accent: hexc(0x2a3a6a), helm: hk(HelmTassel)},
	"dongwu":      {f: FDancheong | FPodium, upturn: 1, roof: hexc(0x4a3a30), trim: hexc(0xa83a2a), accent: hexc(0xa83a2a), wall: hexc(0xeadfcc), helm: hk(HelmConical)},
	// 동남아시아
	"irrawaddy":    {f: FGoldSpire, wall: hexc(0x6a4a30), roof: hexc(0x4a3426), roofM: MatSlate, roof2: hexc(0xd8b040), trim: hexc(0xc89a3a), accent: hexc(0xd8b040), helm: hk(HelmConical)},
	"angkor_realm": {f: FPrang, wall: hexc(0xa88458), stone: hexc(0xb8a07a), roof: hexc(0xa8582c), roof2: hexc(0x3a7a4a), trim: hexc(0xc89a3a), accent: hexc(0x8a6a3a), helm: hk(HelmConical)},
	"nusantara":    {f: FHornRoof, wall: hexc(0x9a7a50), roof: hexc(0x3a3028), roofM: MatThatch, trim: hexc(0x6a4a2a), accent: hexc(0xc8a040), helm: hk(HelmCap)},
	"daiviet":      {f: FRidgeOrn | FPodium, upturn: 1.6, roofK: int(RoofCurved) + 1, roofM: MatTile, wall: hexc(0xdab45e), wallM: MatPlaster, trim: hexc(0x9a2a1a), stone: hexc(0x9a9082), pitch: 0.72, roof: hexc(0x8a4a2e), roof2: hexc(0xc8a040), accent: hexc(0xc8a040), helm: hk(HelmStraw)},
	// 남아시아
	"hindsultan": {wall: hexc(0xb8604a), stone: hexc(0xb8604a), roof: hexc(0xf2eee4), accent: hexc(0xf2eee4), helm: hk(HelmTurban)},
	"bengal":     {f: FBangla | FBrick, stone: hexc(0xb8603a), wall: hexc(0xc87a54), roof: hexc(0xa85a3a), roofM: MatTile, accent: hexc(0xd8b040), helm: hk(HelmTurban)},
	"tamil":      {f: FGopuram, roofK: int(RoofTerra) + 1, roof: hexc(0xb0583a), roofM: MatTile, pitch: 0.7, stone: hexc(0xc8a888), roof2: hexc(0xd8b040), accent: hexc(0x3a8a6a), helm: hk(HelmCap)},
	"rajput":     {f: FShikhara, stone: hexc(0xdacaa8), wall: hexc(0xd8b890), accent: hexc(0xa8583a), helm: hk(HelmTurban)},
	// 메소아메리카
	"mexica":      {wall: hexc(0xeee6d0), trim: hexc(0xb8442a), roof2: hexc(0x2a6aa8), accent: hexc(0x2a6aa8)},
	"maya_cities": {f: FRoofComb, wall: hexc(0xd8b890), stone: hexc(0xc8c0a8), trim: hexc(0xa83a2a), accent: hexc(0xa83a2a)},
	// 안데스·남미
	"tawantin":  {f: FTrapezoid, accent: hexc(0xd8b040), helm: hk(HelmCap)},
	"arauco":    {wall: hexc(0x8a6a44), wallM: MatPlank, stoneM: MatLog, stone: hexc(0x7a5a3a), roof: hexc(0xb89a5a), accent: hexc(0x2a4a8a), helm: hk(HelmCap)},
	"zipa":      {wall: hexc(0xc8b088), wallM: MatMud, stoneM: MatMud, stone: hexc(0xd2bc94), trim: hexc(0xd8b040), accent: hexc(0xd8b040)},
	"tupinamba": {wall: hexc(0xa8925a), wallM: MatThatch, stoneM: MatLog, stone: hexc(0x806040), roof: hexc(0x8a8a4a), accent: hexc(0xc83a2a)},
}

var civStyleCache = map[string]*ArtStyle{}

// styleOf는 문명의 양식(기본 양식 + 문명별 특징)을 돌려준다.
func styleOf(c *CivData) *ArtStyle {
	if s, ok := civStyleCache[c.Key]; ok {
		return s
	}
	base, ok := styles[c.Art]
	if !ok {
		base = styles["west"]
	}
	s := *base
	s.Civ = c.Key
	if a, ok := civArts[c.Key]; ok {
		s.Feat = a.f
		set := func(dst *RGB, v RGB) {
			if v != (RGB{}) {
				*dst = v
			}
		}
		set(&s.Wall, a.wall)
		set(&s.Stone, a.stone)
		set(&s.Roof, a.roof)
		set(&s.Roof2, a.roof2)
		set(&s.Trim, a.trim)
		set(&s.Accent, a.accent)
		set(&s.Cloth, a.cloth)
		if a.wallM != 0 {
			s.WallM = a.wallM
		}
		if a.stoneM != 0 {
			s.StoneM = a.stoneM
		}
		if a.roofM != 0 {
			s.RoofM = a.roofM
		}
		if a.f&FBrick != 0 {
			s.StoneM = MatBrick
		}
		if a.helm != 0 {
			s.Helm = HelmKind(a.helm - 1)
		}
		s.ShieldK = a.shield
		if a.pitch != 0 {
			s.Pitch = a.pitch
		}
		s.Upturn = a.upturn
		if a.roofK != 0 {
			s.RoofK = RoofKind(a.roofK - 1)
		}
		switch a.round {
		case 1:
			s.RoundTower = true
		case 2:
			s.RoundTower = false
		}
	}
	if s.Accent == (RGB{}) {
		s.Accent = s.Trim
	}
	applyCivShape(&s, c.Key)
	applyCivTune(&s, c.Key)
	civStyleCache[c.Key] = &s
	return &s
}

// ageStyle은 시대에 따라 재료를 바꾼 양식이다.
//
//	암흑(0): 낮은 흙벽(욋가지 미장)과 초가
//	봉건(1): 양식 본래의 벽과 지붕
//	성주(2): 석조 벽
//	제국(3): 다듬은 돌, 유리창, 더 밝고 깨끗한 석재
var ageStyleCache = map[*ArtStyle]*[4]*ArtStyle{}

func ageStyle(st *ArtStyle, age int) *ArtStyle {
	if st.base != nil {
		st = st.base
	}
	age = max(0, min(age, 3))
	c := ageStyleCache[st]
	if c == nil {
		c = &[4]*ArtStyle{}
		ageStyleCache[st] = c
	}
	if c[age] != nil {
		return c[age]
	}
	s := *st
	s.Age = age
	s.base = st
	switch age {
	case 0:
		s.Upturn = 0
		switch {
		case s.Key == "nordic":
			// 바이킹 시대 초기: 뗏장(잔디) 지붕
			s.Roof, s.RoofM = hexc(0x6a7440), MatThatch
		case s.Key == "meso" || s.Key == "southasia" && !s.Has(FBangla):
			// 서민 집: 욋가지 흙벽 + 초가 우진각
			s.RoofK, s.Roof, s.RoofM, s.Pitch = RoofThatch, hexc(0xb09452), MatThatch, 0.8
		case s.Has(FBangla):
			s.Roof, s.RoofM = hexc(0xb09452), MatThatch
		}
		switch s.WallM {
		case MatPlaster, MatCut, MatStone, MatMarble, MatBrick:
			s.Wall = s.Wall.Mix(hexc(0xa88c64), 0.4)
			s.WallM = MatMud
		}
		switch s.RoofK {
		case RoofGable, RoofNordic, RoofOnion, RoofTerra, RoofCurved, RoofTiered, RoofConeDome:
			if s.RoofM != MatThatch {
				s.Roof = hexc(0xb09452).Mix(s.Roof, 0.15)
				s.RoofM = MatThatch
			}
		}
	case 3:
		if s.StoneM == MatStone {
			s.StoneM = MatCut
		}
		s.Stone = s.Stone.Mix(hexc(0xf4eee0), 0.12)
		s.Win = s.Win.Mix(hexc(0x6a8aa8), 0.35)
	}
	c[age] = &s
	return &s
}

// ---- 벽면 좌표 도우미 ----

// wface는 건물의 보이는 앞면(+x 또는 +y)이다. u는 면을 따라가는 좌표, off는 바깥으로 띄우는 거리.
type wface struct {
	axis byte
	at   float64
}

func (f wface) p(u, z, off float64) V3 {
	if f.axis == 'y' {
		return v3(u, f.at+off, z)
	}
	return v3(f.at+off, u, z)
}

func (f wface) quad(m *Mesh, c RGB, u0, z0, u1, z1, off float64) {
	m.Face(c, f.p(u0, z0, off), f.p(u1, z0, off), f.p(u1, z1, off), f.p(u0, z1, off))
}

// box는 면에서 d0~d1만큼 튀어나온 상자다.
func (f wface) box(m *Mesh, u0, z0, u1, z1, d0, d1 float64, side, top RGB) {
	if f.axis == 'y' {
		m.Box(u0, f.at+d0, z0, u1, f.at+d1, z1, side, top)
	} else {
		m.Box(f.at+d0, u0, z0, f.at+d1, u1, z1, side, top)
	}
}

// beam은 (u0,z0)-(u1,z1) 선을 따라 폭 w인 띠(목조 골조 부재)다.
func (f wface) beam(m *Mesh, c RGB, u0, z0, u1, z1, w, off float64) {
	du, dz := u1-u0, z1-z0
	l := math.Hypot(du, dz)
	if l == 0 {
		return
	}
	nu, nz := -dz/l*w/2, du/l*w/2
	m.Face(c, f.p(u0-nu, z0-nz, off), f.p(u1-nu, z1-nz, off), f.p(u1+nu, z1+nz, off), f.p(u0+nu, z0+nz, off))
}

// opening은 문틀·인방·창턱·덧창을 갖춘 창이나 문이다.
func opening(m *Mesh, st *ArtStyle, f wface, u, z0, z1, w float64, arch, door bool) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	shape := func(u, z0, z1, w, off float64) []V3 {
		switch {
		case st.Has(FTrapezoid):
			return []V3{f.p(u-w/2, z0, off), f.p(u+w/2, z0, off), f.p(u+w*0.33, z1, off), f.p(u-w*0.33, z1, off)}
		case arch:
			return []V3{f.p(u-w/2, z0, off), f.p(u+w/2, z0, off), f.p(u+w/2, z1-w*0.4, off), f.p(u+w*0.3, z1-w*0.1, off), f.p(u, z1, off), f.p(u-w*0.3, z1-w*0.1, off), f.p(u-w/2, z1-w*0.4, off)}
		}
		return []V3{f.p(u-w/2, z0, off), f.p(u+w/2, z0, off), f.p(u+w/2, z1, off), f.p(u-w/2, z1, off)}
	}
	fr := st.Trim
	if st.Age >= 2 || st.WallM == MatCut || st.WallM == MatMarble {
		fr = st.Stone.Mix(hexc(0xfff8e8), 0.25)
		m.SetMat(MatCut)
	} else {
		m.SetMat(MatPlank)
	}
	mg := 0.024
	bot := z0 - mg
	if door {
		bot = z0
	}
	m.Face(fr, shape(u, bot, z1+mg, w+2*mg, 0.007)...)
	if door {
		m.SetMat(MatPlank)
		dc := st.Wood.Scale(0.78)
		if st.Has(FShutters) {
			dc = st.Accent.Mix(st.Wood, 0.35)
		}
		m.Face(dc, shape(u, z0, z1, w, 0.013)...)
		m.SetMat(MatFlat)
		top := z1 - 0.03
		if arch {
			top = z1 - w*0.35
		}
		f.quad(m, dc.Scale(0.55), u-0.005, z0, u+0.005, top, 0.016)
		m.SetMat(MatMetal)
		f.quad(m, hexc(0x2a2a2a), u+w*0.22, (z0+z1)*0.45, u+w*0.3, (z0+z1)*0.45+0.03, 0.017)
		// 문턱 돌
		m.SetMat(MatCut)
		f.box(m, u-w/2-0.04, z0-0.035, u+w/2+0.04, z0, 0, 0.07, st.Stone.Scale(0.85), st.Stone.Scale(0.95))
		return
	}
	m.SetMat(MatFlat)
	m.Face(st.Win, shape(u, z0, z1, w, 0.013)...)
	if w > 0.08 && !st.Has(FTrapezoid) {
		// 창살(세로 + 가로)
		top := z1
		if arch {
			top = z1 - w*0.2
		}
		f.quad(m, fr.Scale(0.9), u-0.006, z0, u+0.006, top, 0.016)
		zm := z0 + (z1-z0)*0.5
		f.quad(m, fr.Scale(0.9), u-w/2, zm-0.005, u+w/2, zm+0.005, 0.016)
	}
	// 창턱
	m.SetMat(MatCut)
	f.box(m, u-w/2-0.03, z0-0.03, u+w/2+0.03, z0-0.008, 0, 0.04, fr.Scale(0.85), fr)
	if st.Has(FShutters) && !arch {
		m.SetMat(MatPlank)
		sw := w * 0.55
		f.quad(m, st.Accent, u-w/2-0.012-sw, z0, u-w/2-0.012, z1, 0.015)
		f.quad(m, st.Accent, u+w/2+0.012, z0, u+w/2+0.012+sw, z1, 0.015)
	}
}

// quoins는 보이는 세 모서리에 엇갈린 모서리 돌을 붙인다.
func quoins(m *Mesh, c RGB, x0, y0, x1, y1, z0, z1 float64) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	fx := wface{'x', x1}
	fy := wface{'y', y1}
	i := 0
	for z := z0 + 0.04; z+0.09 < z1; z += 0.115 {
		la, lb := 0.17, 0.09
		if i%2 == 1 {
			la, lb = lb, la
		}
		zt := z + 0.095
		fx.quad(m, c, y1-la, z, y1, zt, 0.006)
		fy.quad(m, c, x1-lb, z, x1, zt, 0.006)
		fx.quad(m, c, y0, z, y0+lb, zt, 0.006)
		fy.quad(m, c, x0, z, x0+la, zt, 0.006)
		i++
	}
}

// halfTimber는 보이는 두 면에 기둥·띠장·가새를 그린다.
func halfTimber(m *Mesh, st *ArtStyle, x0, y0, x1, y1, zA, zB float64) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	c := st.Trim.Scale(0.9)
	w := 0.034
	for _, f := range []struct {
		f      wface
		u0, u1 float64
	}{{wface{'y', y1}, x0, x1}, {wface{'x', x1}, y0, y1}} {
		n := int(math.Max(2, math.Round((f.u1-f.u0)/0.32)))
		step := (f.u1 - f.u0) / float64(n)
		for i := 0; i <= n; i++ {
			u := f.u0 + step*float64(i)
			f.f.beam(m, c, u, zA, u, zB, w, 0.009)
		}
		zm := (zA + zB) / 2
		for _, z := range []float64{zA + w/2, zm, zB - w/2} {
			f.f.beam(m, c, f.u0, z, f.u1, z, w, 0.009)
		}
		// 양 끝 칸의 가새
		f.f.beam(m, c, f.u0, zA, f.u0+step, zm, w*0.9, 0.01)
		f.f.beam(m, c, f.u1, zA, f.u1-step, zm, w*0.9, 0.01)
		f.f.beam(m, c, f.u0+step, zm, f.u0, zB, w*0.9, 0.01)
		f.f.beam(m, c, f.u1-step, zm, f.u1, zB, w*0.9, 0.01)
	}
}

// stripes는 보이는 두 면에 가로 줄무늬(줄무늬 석조)를 그린다.
func stripes(m *Mesh, c RGB, x0, y0, x1, y1, z0, z1 float64) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	for z := z0 + 0.12; z+0.06 < z1; z += 0.17 {
		wface{'y', y1}.quad(m, c, x0, z, x1, z+0.065, 0.005)
		wface{'x', x1}.quad(m, c, y0, z, y1, z+0.065, 0.005)
	}
}

// band는 처마 밑 띠(타일·단청·코니스)다.
func band(m *Mesh, c RGB, x0, y0, x1, y1, z0, z1, d float64) {
	if d > 0 {
		m.Box(x0-d, y0-d, z0, x1+d, y1+d, z1, c, c.Scale(1.05))
		return
	}
	wface{'y', y1}.quad(m, c, x0, z0, x1, z1, 0.006)
	wface{'x', x1}.quad(m, c, y0, z0, y1, z1, 0.006)
}

// arcade는 1층 앞면의 아치 회랑(기둥 + 어두운 아치 개구부)이다.
func arcade(m *Mesh, st *ArtStyle, x0, y0, x1, y1, z0, h float64) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	col := st.Stone.Mix(hexc(0xfff8ec), 0.3)
	for _, f := range []struct {
		f      wface
		u0, u1 float64
	}{{wface{'y', y1}, x0, x1}, {wface{'x', x1}, y0, y1}} {
		n := int(math.Max(2, math.Round((f.u1-f.u0)/0.32)))
		step := (f.u1 - f.u0) / float64(n)
		for i := 0; i < n; i++ {
			u := f.u0 + step*(float64(i)+0.5)
			w := step * 0.7
			m.SetMat(MatFlat)
			m.Face(hexc(0x2a241e), f.f.p(u-w/2, z0, 0.012), f.f.p(u+w/2, z0, 0.012), f.f.p(u+w/2, z0+h-w*0.5, 0.012), f.f.p(u+w*0.35, z0+h-w*0.15, 0.012), f.f.p(u, z0+h, 0.012), f.f.p(u-w*0.35, z0+h-w*0.15, 0.012), f.f.p(u-w/2, z0+h-w*0.5, 0.012))
			m.SetMat(MatCut)
		}
		for i := 0; i <= n; i++ {
			u := f.u0 + step*float64(i)
			f.f.box(m, u-0.03, z0, u+0.03, z0+h, 0, 0.05, col, col)
		}
		f.f.box(m, f.u0, z0+h, f.u1, z0+h+0.05, 0, 0.05, col, col)
	}
}

// ---- 지붕 장식 ----

// ridgeCap은 용마루 덮개다.
func ridgeCap(m *Mesh, a, b V3, c RGB) {
	old := m.SetMat(MatTile)
	m.Rod(a, b, 0.024, 0.024, 5, c)
	m.SetMat(old)
}

// stepGable은 박공 위로 솟은 계단식 벽(x0·x1 끝 또는 y0·y1 끝)이다.
func stepGable(m *Mesh, c RGB, alongX bool, x0, y0, x1, y1, z0, h float64) {
	old := m.SetMat(MatBrick)
	defer m.SetMat(old)
	n := 4
	if alongX {
		ym := (y0 + y1) / 2
		for _, x := range []float64{x0, x1} {
			for i := 0; i < n; i++ {
				ua := y0 + (ym-y0)*float64(i)/float64(n)
				ub := y0 + (ym-y0)*float64(i+1)/float64(n)
				zt := z0 + h*float64(i+1)/float64(n) + 0.06
				m.Box(x-0.05, ua, z0, x+0.03, ub, zt, c, c.Scale(1.08))
				m.Box(x-0.05, y1-(ub-y0), z0, x+0.03, y1-(ua-y0), zt, c, c.Scale(1.08))
			}
			m.Box(x-0.05, ym-0.05, z0+h, x+0.03, ym+0.05, z0+h+0.16, c, c.Scale(1.08))
		}
		return
	}
	xm := (x0 + x1) / 2
	for _, y := range []float64{y0, y1} {
		for i := 0; i < n; i++ {
			ua := x0 + (xm-x0)*float64(i)/float64(n)
			ub := x0 + (xm-x0)*float64(i+1)/float64(n)
			zt := z0 + h*float64(i+1)/float64(n) + 0.06
			m.Box(ua, y-0.05, z0, ub, y+0.03, zt, c, c.Scale(1.08))
			m.Box(x1-(ub-x0), y-0.05, z0, x1-(ua-x0), y+0.03, zt, c, c.Scale(1.08))
		}
		m.Box(xm-0.05, y-0.05, z0+h, xm+0.05, y+0.03, z0+h+0.16, c, c.Scale(1.08))
	}
}

// dormer는 지붕 경사면(+y 쪽: alongX, +x 쪽: !alongX) 위의 지붕창이다.
func dormer(m *Mesh, st *ArtStyle, alongX bool, x0, y0, x1, y1, z0, h, o float64, at float64) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	wc := st.Wall
	t := 0.42
	if alongX {
		ym := (y0 + y1) / 2
		py := y1 + o - (y1+o-ym)*t
		pz := z0 - o*0.4 + (h+o*0.4)*t
		c := at
		m.SetMat(st.WallM)
		m.Box(c-0.1, py-0.22, pz-0.08, c+0.1, py, pz+0.15, wc, wc)
		m.SetMat(MatFlat)
		m.Face(st.Win, v3(c-0.05, py+0.012, pz-0.02), v3(c+0.05, py+0.012, pz-0.02), v3(c+0.05, py+0.012, pz+0.1), v3(c-0.05, py+0.012, pz+0.1))
		m.SetMat(st.RoofM)
		m.GableY(c-0.1, py-0.22, c+0.1, py+0.02, pz+0.15, 0.1, 0.025, st.Roof, wc)
		return
	}
	xm := (x0 + x1) / 2
	px := x1 + o - (x1+o-xm)*t
	pz := z0 - o*0.4 + (h+o*0.4)*t
	c := at
	m.SetMat(st.WallM)
	m.Box(px-0.22, c-0.1, pz-0.08, px, c+0.1, pz+0.15, wc, wc)
	m.SetMat(MatFlat)
	m.Face(st.Win, v3(px+0.012, c-0.05, pz-0.02), v3(px+0.012, c+0.05, pz-0.02), v3(px+0.012, c+0.05, pz+0.1), v3(px+0.012, c-0.05, pz+0.1))
	m.SetMat(st.RoofM)
	m.GableX(px-0.22, c-0.1, px+0.02, c+0.1, pz+0.15, 0.1, 0.025, st.Roof, wc)
}

// chimney는 돌 굴뚝(덮개 포함)이다.
func chimney(m *Mesh, st *ArtStyle, x, y, z0, z1 float64) {
	old := m.SetMat(MatStone)
	defer m.SetMat(old)
	if hdModels {
		z1 += 0.1 // 깊이 버퍼로 지붕 뒤 부분이 가려지므로 지붕 위로 더 솟게
	}
	c := st.Stone.Scale(0.92)
	m.Box(x-0.07, y-0.07, z0, x+0.07, y+0.07, z1, c, c)
	m.SetMat(MatCut)
	m.Box(x-0.09, y-0.09, z1, x+0.09, y+0.09, z1+0.035, c.Scale(1.1), c.Scale(0.6))
}

// ridgeHorn은 용마루 끝의 휘어진 장식(치미·용머리)이다.
func ridgeHorn(m *Mesh, p V3, out V3, c RGB) {
	old := m.SetMat(MatTile)
	defer m.SetMat(old)
	a := p.Add(out.Mul(0.04)).Add(v3(0, 0, 0.1))
	b := a.Add(out.Mul(-0.06)).Add(v3(0, 0, 0.07))
	m.Rod(p, a, 0.03, 0.022, 5, c)
	m.Rod(a, b, 0.022, 0.01, 5, c)
}

// saddleRoof는 용마루가 휜 맞배지붕이다. sag>0이면 가운데가 높고 양끝이 처지는 벵골식,
// sag<0이면 양끝이 뿔처럼 솟는 미낭카바우식(horn).
func saddleRoof(m *Mesh, x0, y0, x1, y1, z0, h, o, sag float64, roof, gable RGB) {
	alongX := x1-x0 >= y1-y0
	n := 8
	L0, L1, S0, S1 := x0, x1, y0, y1
	if !alongX {
		L0, L1, S0, S1 = y0, y1, x0, x1
	}
	ext := 0.0
	if sag < 0 {
		ext = 0.18
	}
	sm := (S0 + S1) / 2
	P := func(l, s, z float64) V3 {
		if alongX {
			return v3(l, s, z)
		}
		return v3(s, l, z)
	}
	ridge := func(t float64) float64 {
		e := 2*t - 1
		return z0 + h - sag*h*e*e
	}
	eave := func(t float64) float64 {
		e := 2*t - 1
		return z0 - o*0.4 - math.Max(0, sag)*0.12*e*e + math.Max(0, -sag)*0.1*e*e*e*e
	}
	for i := 0; i < n; i++ {
		ta, tb := float64(i)/float64(n), float64(i+1)/float64(n)
		la := L0 - o - ext + (L1-L0+2*o+2*ext)*ta
		lb := L0 - o - ext + (L1-L0+2*o+2*ext)*tb
		m.Face(roof, P(la, S0-o, eave(ta)), P(lb, S0-o, eave(tb)), P(lb, sm, ridge(tb)), P(la, sm, ridge(ta)))
		m.Face(roof.Scale(0.97), P(la, S1+o, eave(ta)), P(lb, S1+o, eave(tb)), P(lb, sm, ridge(tb)), P(la, sm, ridge(ta)))
	}
	for _, l := range []float64{L0, L1} {
		m.Face(gable, P(l, S0, z0), P(l, S1, z0), P(l, sm, z0+h*0.95))
	}
}

// diamondPattern은 +y(alongX) 또는 +x 경사면에 채색 기와 마름모 무늬를 놓는다.
func diamondPattern(m *Mesh, alongX bool, x0, y0, x1, y1, z0, h, o float64, c RGB) {
	old := m.SetMat(MatTile)
	defer m.SetMat(old)
	L0, L1, S1 := x0-o, x1+o, y1+o
	sm := (y0 + y1) / 2
	if !alongX {
		L0, L1, S1 = y0-o, y1+o, x1+o
		sm = (x0 + x1) / 2
	}
	ez := z0 - o*0.4
	P := func(l, t float64) V3 {
		s := S1 + (sm-S1)*t
		z := ez + (z0+h-ez)*t
		// 지붕면에서 조금 띄운다
		if alongX {
			return v3(l, s+0.006, z+0.006)
		}
		return v3(s+0.006, l, z+0.006)
	}
	nl := int((L1 - L0) / 0.22)
	for i := 0; i < nl; i++ {
		for j := 0; j < 4; j++ {
			if (i+j)%2 == 1 {
				continue
			}
			l := L0 + (float64(i)+0.5)*(L1-L0)/float64(nl)
			t := (float64(j) + 0.5) / 4.5
			dl, dt := 0.08, 0.09
			m.Face(c, P(l-dl, t), P(l, t-dt), P(l+dl, t), P(l, t+dt))
		}
	}
}

// ---- 탑과 특수 지붕 ----

// spireTower는 네 귀에 작은 첨탑을 둔 높은 팔각 뾰족탑이다.
func spireTower(m *Mesh, st *ArtStyle, cx, cy, z0, r, h float64) {
	old := m.SetMat(st.RoofM)
	defer m.SetMat(old)
	m.Cone(cx, cy, z0, h, r, 8, st.Roof2)
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Cone(cx+d[0]*r*0.85, cy+d[1]*r*0.85, z0, h*0.25, r*0.18, 6, st.Roof2)
	}
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, z0+h), v3(cx, cy, z0+h+0.14), 0.012, 0.008, 4, hexc(0xd8b040))
	m.Sphere(cx, cy, z0+h+0.03, 0.025, 5, hexc(0xd8b040))
}

// pencilMinaret은 오스만식 가는 미너렛(발코니 + 연필 끝 지붕)이다.
func pencilMinaret(m *Mesh, st *ArtStyle, x, y, h float64) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	m.Prism(x, y, 0, h, 0.1, 12, st.Stone)
	m.Cylinder(x, y, h*0.68, 0.05, 0.15, 12, st.Stone.Scale(1.05))
	m.Cylinder(x, y, h*0.9, 0.04, 0.14, 12, st.Stone.Scale(1.05))
	m.SetMat(MatMetal)
	m.Cone(x, y, h, 0.5, 0.11, 12, st.Roof2)
	m.Rod(v3(x, y, h+0.5), v3(x, y, h+0.62), 0.01, 0.006, 4, hexc(0xd8b040))
}

// windCatcher는 페르시아 바람탑이다.
func windCatcher(m *Mesh, st *ArtStyle, x, y, z0, h float64) {
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	m.Box(x-0.1, y-0.1, z0, x+0.1, y+0.1, z0+h, st.Wall, st.Wall.Scale(1.05))
	m.SetMat(MatFlat)
	for i := -1; i <= 1; i++ {
		d := float64(i) * 0.06
		m.Face(hexc(0x2a2018), v3(x+0.101, y+d-0.015, z0+h*0.5), v3(x+0.101, y+d+0.015, z0+h*0.5), v3(x+0.101, y+d+0.015, z0+h*0.92), v3(x+0.101, y+d-0.015, z0+h*0.92))
		m.Face(hexc(0x2a2018), v3(x+d-0.015, y+0.101, z0+h*0.5), v3(x+d+0.015, y+0.101, z0+h*0.5), v3(x+d+0.015, y+0.101, z0+h*0.92), v3(x+d-0.015, y+0.101, z0+h*0.92))
	}
}

// iwan은 +x 면 가운데의 높은 아치 정문(피시타크)이다.
func iwan(m *Mesh, st *ArtStyle, x1, ym, hw, h float64) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	c := st.Stone.Mix(hexc(0xfff4e0), 0.15)
	m.Box(x1-0.05, ym-hw, 0, x1+0.08, ym+hw, h, c, c)
	m.SetMat(MatTile)
	t := st.Accent
	m.Face(t, v3(x1+0.085, ym-hw+0.04, h-0.12), v3(x1+0.085, ym+hw-0.04, h-0.12), v3(x1+0.085, ym+hw-0.04, h-0.04), v3(x1+0.085, ym-hw+0.04, h-0.04))
	w := hw * 1.3
	m.Face(t.Mix(hexc(0xffffff), 0.2), v3(x1+0.084, ym-w/2-0.03, 0), v3(x1+0.084, ym+w/2+0.03, 0), v3(x1+0.084, ym+w/2+0.03, h*0.62), v3(x1+0.084, ym, h*0.86), v3(x1+0.084, ym-w/2-0.03, h*0.62))
	m.SetMat(MatFlat)
	m.Face(hexc(0x241c16), v3(x1+0.09, ym-w/2, 0), v3(x1+0.09, ym+w/2, 0), v3(x1+0.09, ym+w/2, h*0.58), v3(x1+0.09, ym, h*0.8), v3(x1+0.09, ym-w/2, h*0.58))
}

// prang은 크메르식 옥수수 모양 탑이다.
func prang(m *Mesh, st *ArtStyle, cx, cy, z0, r, h float64) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	m.Prism(cx, cy, z0, h*0.3, r, 8, st.Stone)
	prof := [][2]float64{}
	for i := 0; i <= 7; i++ {
		t := float64(i) / 7
		rr := r * 0.95 * math.Sqrt(1-t*0.98)
		if i%2 == 1 {
			rr *= 0.86
		}
		prof = append(prof, [2]float64{t, rr})
	}
	prof = append(prof, [2]float64{1.02, 0})
	m.Lathe(cx, cy, z0+h*0.3, h*0.7, prof, 8, st.Stone.Scale(0.95), false)
}

// shikhara는 곡선으로 솟은 북인도 사원 탑(꼭대기 아말라카)이다.
func shikhara(m *Mesh, st *ArtStyle, cx, cy, z0, r, h float64) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	prof := [][2]float64{{0, r}, {0.3, r * 0.97}, {0.55, r * 0.85}, {0.75, r * 0.62}, {0.9, r * 0.38}, {1, r * 0.22}}
	m.Lathe(cx, cy, z0, h, prof, 8, st.Stone, true)
	for z := 0.15; z < 0.9; z += 0.15 {
		m.Lathe(cx, cy, z0+h*z, 0.02, [][2]float64{{0, r * (1.0 - z*z*0.75)}, {1, r * (1.0 - z*z*0.75)}}, 8, st.Stone.Scale(0.85), false)
	}
	m.LatheAxis(v3(cx, cy, z0+h), v3(0, 0, 1), 0.06, [][2]float64{{0, r * 0.25}, {0.5, r * 0.4}, {1, r * 0.2}}, 12, st.Stone.Scale(1.05), true)
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, z0+h+0.06), v3(cx, cy, z0+h+0.18), 0.015, 0.006, 5, hexc(0xd8b040))
}

// gopuram은 남인도식 계단형 탑문이다.
func gopuram(m *Mesh, st *ArtStyle, cx, cy, z0, w, d, h float64) {
	old := m.SetMat(MatCut)
	defer m.SetMat(old)
	n := 5
	for i := 0; i < n; i++ {
		f := float64(i) / float64(n)
		ww, dd := w*(1-f*0.55), d*(1-f*0.45)
		za := z0 + h*f
		zb := za + h/float64(n)
		c := st.Stone.Mix(st.Accent, 0.12*float64(i%2))
		m.Box(cx-ww/2, cy-dd/2, za, cx+ww/2, cy+dd/2, zb, c, c.Scale(1.05))
		// 층마다 작은 조각상 감실
		m.SetMat(MatFlat)
		for k := -1; k <= 1; k++ {
			x := cx + float64(k)*ww*0.3
			m.Face(hexc(0x3a2a20), v3(x-0.04, cy+dd/2+0.008, za+0.04), v3(x+0.04, cy+dd/2+0.008, za+0.04), v3(x+0.04, cy+dd/2+0.008, zb-0.04), v3(x-0.04, cy+dd/2+0.008, zb-0.04))
		}
		m.SetMat(MatCut)
	}
	top := z0 + h
	ww := w * 0.45
	m.LatheAxis(v3(cx-ww/2, cy, top+0.06), v3(1, 0, 0), ww, [][2]float64{{0, d * 0.22}, {1, d * 0.22}}, 10, st.Roof2, true)
	m.SetMat(MatMetal)
	for k := -1; k <= 1; k++ {
		x := cx + float64(k)*ww*0.35
		m.Lathe(x, cy, top+0.06+d*0.2, 0.12, [][2]float64{{0, 0.03}, {0.5, 0.04}, {1, 0}}, 6, hexc(0xd8b040), false)
	}
}

// goldTiers는 미얀마식 금빛 겹지붕 첨탑(파야탓)이다.
func goldTiers(m *Mesh, st *ArtStyle, cx, cy, z0, r float64) {
	old := m.SetMat(MatTile)
	defer m.SetMat(old)
	z := z0
	for i := 0; i < 4; i++ {
		rr := r * (1 - float64(i)*0.2)
		m.Hip(cx-rr, cy-rr, cx+rr, cy+rr, z, rr*0.55, rr*0.15, 0.1, st.Roof)
		m.Box(cx-rr*0.5, cy-rr*0.5, z+rr*0.4, cx+rr*0.5, cy+rr*0.5, z+rr*0.55, st.Roof2, st.Roof2)
		z += rr * 0.55
	}
	m.SetMat(MatMetal)
	m.Lathe(cx, cy, z, r*1.4, [][2]float64{{0, r * 0.18}, {0.3, r * 0.1}, {1, 0}}, 8, st.Roof2, false)
}

// roofComb은 마야 신전 꼭대기의 구멍 뚫린 지붕 볏이다.
func roofComb(m *Mesh, st *ArtStyle, x0, x1, y, z0, h float64) {
	old := m.SetMat(MatStone)
	defer m.SetMat(old)
	m.Box(x0, y-0.05, z0, x1, y+0.05, z0+h, st.Stone, st.Stone.Scale(1.05))
	m.SetMat(MatFlat)
	n := 3
	for i := 0; i < n; i++ {
		u := x0 + (x1-x0)*(float64(i)+0.5)/float64(n)
		m.Face(hexc(0x2a221a), v3(u-0.05, y+0.052, z0+h*0.25), v3(u+0.05, y+0.052, z0+h*0.25), v3(u+0.05, y+0.052, z0+h*0.7), v3(u-0.05, y+0.052, z0+h*0.7))
	}
	m.Face(st.Trim, v3(x0, y+0.053, z0+h*0.8), v3(x1, y+0.053, z0+h*0.8), v3(x1, y+0.053, z0+h*0.9), v3(x0, y+0.053, z0+h*0.9))
}

// toron은 사헬 진흙 건축의 첨탑 부벽(모서리·벽 가운데)이다.
func toron(m *Mesh, st *ArtStyle, x0, y0, x1, y1, z1 float64) {
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	c := st.Wall.Scale(1.03)
	for _, p := range [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}, {(x0 + x1) / 2, y1}, {x1, (y0 + y1) / 2}} {
		m.Frustum(p[0], p[1], 0, z1+0.1, 0.09, 0.05, 6, c)
		m.Cone(p[0], p[1], z1+0.1, 0.16, 0.05, 6, c)
	}
}

// kasbahCrenel은 평지붕 가장자리의 톱니 흉벽이다.
func kasbahCrenel(m *Mesh, c RGB, x0, y0, x1, y1, z float64) {
	old := m.SetMat(MatMud)
	defer m.SetMat(old)
	for _, f := range []struct {
		f      wface
		u0, u1 float64
	}{{wface{'y', y1}, x0, x1}, {wface{'x', x1}, y0, y1}, {wface{'y', y0 + 0.06}, x0, x1}, {wface{'x', x0 + 0.06}, y0, y1}} {
		for u := f.u0 + 0.04; u+0.1 < f.u1; u += 0.15 {
			m.Face(c, f.f.p(u, z, -0.03), f.f.p(u+0.1, z, -0.03), f.f.p(u+0.05, z+0.1, -0.03))
		}
	}
}

// eaveTips는 처마 네 귀를 위로 들어 올린 끝(동아시아 추녀)이다.
func eaveTips(m *Mesh, x0, y0, x1, y1, z, lift float64, c RGB) {
	old := m.SetMat(MatTile)
	defer m.SetMat(old)
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		cx := ternF(d[0] < 0, x0, x1)
		cy := ternF(d[1] < 0, y0, y1)
		p := v3(cx, cy, z)
		a := p.Add(v3(-d[0]*0.28, 0, 0.02))
		b := p.Add(v3(0, -d[1]*0.28, 0.02))
		tip := p.Add(v3(d[0]*0.07, d[1]*0.07, 0.13*lift))
		m.Face(c, a, p, tip)
		m.Face(c.Scale(0.95), p, b, tip)
	}
}

// irimoyaGables는 우진각 지붕 위쪽 양끝에 세운 작은 박공(팔작지붕)이다.
func irimoyaGables(m *Mesh, r0, r1 V3, half, drop float64, wall, trim RGB) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	ax := r1.Sub(r0).Norm()
	side := v3(-ax.Y, ax.X, 0)
	for _, e := range []struct {
		p   V3
		out float64
	}{{r0, -1}, {r1, 1}} {
		p := e.p.Add(ax.Mul(e.out * 0.01))
		a := p.Add(side.Mul(half)).Add(v3(0, 0, -drop))
		b := p.Add(side.Mul(-half)).Add(v3(0, 0, -drop))
		m.Face(wall, a, b, p)
		// 박공 테두리
		m.Rod(a, p, 0.012, 0.012, 4, trim)
		m.Rod(p, b, 0.012, 0.012, 4, trim)
	}
}

// shinkabe는 흰 회벽 위로 드러난 검은 기둥과 인방(일본 성곽·민가)이다.
func shinkabe(m *Mesh, st *ArtStyle, x0, y0, x1, y1, zA, zB float64) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	c := st.Trim
	for _, f := range []struct {
		f      wface
		u0, u1 float64
	}{{wface{'y', y1}, x0, x1}, {wface{'x', x1}, y0, y1}} {
		n := int(math.Max(2, math.Round((f.u1-f.u0)/0.36)))
		for i := 0; i <= n; i++ {
			u := f.u0 + (f.u1-f.u0)*float64(i)/float64(n)
			f.f.beam(m, c, u, zA, u, zB, 0.03, 0.009)
		}
		for _, z := range []float64{zA + (zB-zA)*0.35, zB - 0.03} {
			f.f.beam(m, c, f.u0, z, f.u1, z, 0.03, 0.009)
		}
		// 아랫부분 판자 벽(下見板)
		f.f.quad(m, c.Mix(st.Wood, 0.4), f.u0, zA, f.u1, zA+(zB-zA)*0.32, 0.007)
	}
}

// monkeyHeads는 악숨식 석벽에서 튀어나온 네모 들보 끝 줄이다.
func monkeyHeads(m *Mesh, st *ArtStyle, x0, y0, x1, y1, zA, zB float64) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	c := st.Wood.Scale(0.85)
	for _, f := range []struct {
		f      wface
		u0, u1 float64
	}{{wface{'y', y1}, x0, x1}, {wface{'x', x1}, y0, y1}} {
		for z := zA + 0.16; z+0.05 < zB; z += 0.22 {
			f.f.beam(m, c, f.u0, z, f.u1, z, 0.03, 0.006)
			for u := f.u0 + 0.08; u < f.u1-0.04; u += 0.14 {
				f.f.box(m, u-0.022, z-0.022, u+0.022, z+0.022, 0, 0.04, c, c.Scale(1.1))
			}
		}
	}
}

// portico는 +x 앞면에 붙인 기둥 현관과 삼각 박공(신전 정면)이다.
func portico(m *Mesh, st *ArtStyle, x1, y0, y1, h float64) {
	old := m.SetMat(MatMarble)
	defer m.SetMat(old)
	c := st.Stone.Mix(hexc(0xfffaf0), 0.3)
	d := 0.32
	m.Box(x1, y0, 0, x1+d+0.06, y1, 0.08, c.Scale(0.92), c)
	n := int(math.Max(4, math.Round((y1-y0)/0.22)))
	for i := 0; i < n; i++ {
		y := y0 + 0.08 + (y1-y0-0.16)*float64(i)/float64(n-1)
		m.Lathe(x1+d, y, 0.08, h-0.08, [][2]float64{{0, 0.045}, {0.9, 0.038}, {1, 0.05}}, 8, c, true)
	}
	m.Box(x1, y0-0.02, h, x1+d+0.05, y1+0.02, h+0.08, c, c)
	ym := (y0 + y1) / 2
	ph := (y1 - y0) * 0.22
	m.Face(c.Scale(0.97), v3(x1+d+0.05, y0-0.02, h+0.08), v3(x1+d+0.05, y1+0.02, h+0.08), v3(x1+d+0.05, ym, h+0.08+ph))
	m.SetMat(MatTile)
	m.Face(st.Roof, v3(x1, y0-0.04, h+0.08), v3(x1+d+0.08, y0-0.04, h+0.08), v3(x1+d+0.08, ym, h+0.1+ph), v3(x1, ym, h+0.1+ph))
	m.Face(st.Roof.Scale(0.95), v3(x1, y1+0.04, h+0.08), v3(x1+d+0.08, y1+0.04, h+0.08), v3(x1+d+0.08, ym, h+0.1+ph), v3(x1, ym, h+0.1+ph))
}

// roundHouse는 원형 벽 + 원뿔 초가지붕 집이다(켈트 원형집, 에티오피아 투쿨, 무이스카 보이오).
func roundHouse(m *Mesh, st *ArtStyle, cx, cy, r, h float64, wallMat Mat, wall RGB) {
	m.Begin(1)
	om := m.SetMat(wallMat)
	defer m.SetMat(om)
	m.Cylinder(cx, cy, 0, h, r, 14, wall)
	m.SetMat(MatPlank)
	m.Face(st.Wood.Scale(0.75), v3(cx+r+0.012, cy-r*0.2, 0), v3(cx+r+0.012, cy+r*0.2, 0), v3(cx+r+0.012, cy+r*0.2, h*0.72), v3(cx+r+0.012, cy-r*0.2, h*0.72))
	m.Begin(2)
	m.SetMat(MatThatch)
	m.Lathe(cx, cy, h-0.06, r*1.6, [][2]float64{{0, r * 1.3}, {0.15, r * 1.12}, {0.7, r * 0.4}, {1, 0.02}}, 14, st.Roof, false)
	m.SetMat(MatPlank)
	m.Rod(v3(cx, cy, h-0.06+r*1.55), v3(cx, cy, h+r*1.7), 0.015, 0.008, 4, st.Wood)
}

// longHouse는 땅 가까이까지 덮은 긴 초가집이다(투피 말로카, 마푸체 루카).
func longHouse(m *Mesh, st *ArtStyle, x0, y0, x1, y1, wallH, roofH float64, round bool) {
	m.Begin(1)
	om := m.SetMat(MatPlank)
	defer m.SetMat(om)
	m.Box(x0, y0, 0, x1, y1, wallH, st.Wall, st.Wall)
	m.Face(st.Wood.Scale(0.6), v3(x1+0.012, (y0+y1)/2-0.1, 0), v3(x1+0.012, (y0+y1)/2+0.1, 0), v3(x1+0.012, (y0+y1)/2+0.1, wallH*0.9), v3(x1+0.012, (y0+y1)/2-0.1, wallH*0.9))
	m.Begin(2)
	m.SetMat(MatThatch)
	if round {
		// 둥근 등 모양 지붕
		n := 6
		ym := (y0 + y1) / 2
		hw := (y1-y0)/2 + 0.1
		for i := 0; i < n; i++ {
			a0 := math.Pi * float64(i) / float64(n)
			a1 := math.Pi * float64(i+1) / float64(n)
			p := func(x, a float64) V3 { return v3(x, ym-math.Cos(a)*hw, wallH+math.Sin(a)*roofH) }
			m.Face(st.Roof.Scale(0.95+0.05*math.Sin(a0)), p(x0-0.1, a0), p(x1+0.1, a0), p(x1+0.1, a1), p(x0-0.1, a1))
		}
		for _, x := range []float64{x0 - 0.1, x1 + 0.1} {
			var pts []V3
			for i := 0; i <= n; i++ {
				a := math.Pi * float64(i) / float64(n)
				pts = append(pts, v3(x, ym-math.Cos(a)*hw, wallH+math.Sin(a)*roofH))
			}
			m.Face(st.Roof.Scale(0.85), pts...)
		}
		return
	}
	m.Hip(x0, y0, x1, y1, wallH, roofH, 0.12, 0.55, st.Roof)
}

// fishTrapMesh는 물 위의 어살다: 말뚝을 둘러 박고 그물을 친 가두리, 한쪽이 열린 깔때기 입구,
// 가운데 작은 뗏목과 부표. depleted면 그물이 찢기고 말뚝이 기울어 물고기가 없다.
func fishTrapMesh(st *ArtStyle, pc RGB, depleted bool) *Mesh {
	m := NewMesh()
	m.Edges = true
	wood := st.Wood.Mix(hexc(0x8a6a44), 0.3)
	if depleted {
		wood = wood.Scale(0.75).Mix(hexc(0x6a6a60), 0.2)
	}
	net := hexc(0x3a3a30)
	m.Begin(1)
	m.SetMat(MatBark)
	// 둘레(1.5를 중심으로 반지름 1.05인 팔각 가두리), +x 쪽은 깔때기 입구
	n := 14
	var posts []V3
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + 0.2
		if math.Abs(math.Remainder(a, 2*math.Pi)) < 0.35 {
			continue // 입구
		}
		r := 1.05
		posts = append(posts, v3(1.5+math.Cos(a)*r, 1.5+math.Sin(a)*r, 0))
	}
	for i, p := range posts {
		top := p.Add(v3(0, 0, 0.42+0.06*float64(i%3)))
		if depleted && i%3 == 1 {
			top = p.Add(v3(0.12, -0.08, 0.28)) // 기운 말뚝
		}
		m.Rod(p.Add(v3(0, 0, -0.12)), top, 0.035, 0.028, 5, wood)
	}
	// 그물(반투명)과 위쪽 가로대
	m.SetMat(MatFlat)
	for i := 0; i+1 < len(posts); i++ {
		a, b := posts[i], posts[i+1]
		if depleted && i%2 == 0 {
			// 찢어진 그물: 아래쪽 조각만
			m.Face(net, a.Add(v3(0, 0, 0)), b.Add(v3(0, 0, 0)), b.Add(v3(0, 0, 0.08)), a.Add(v3(0, 0, 0.14)))
			m.cur.F[len(m.cur.F)-1].Alpha = 0.55
			continue
		}
		m.Face(net, a, b, b.Add(v3(0, 0, 0.32)), a.Add(v3(0, 0, 0.32)))
		m.cur.F[len(m.cur.F)-1].Alpha = 0.45
		if !depleted || i%3 != 0 {
			m.SetMat(MatBark)
			m.Rod(a.Add(v3(0, 0, 0.33)), b.Add(v3(0, 0, 0.33)), 0.014, 0.014, 4, wood.Scale(0.9))
			m.SetMat(MatFlat)
		}
	}
	// 깔때기 입구(안쪽으로 좁아지는 두 날개)
	m.SetMat(MatBark)
	for _, sd := range []float64{-1, 1} {
		o := v3(1.5+1.05*math.Cos(0.35), 1.5+sd*1.05*math.Sin(0.35), 0)
		in := v3(1.5+0.55, 1.5+sd*0.1, 0)
		m.Rod(in.Add(v3(0, 0, -0.1)), in.Add(v3(0, 0, 0.36)), 0.028, 0.024, 5, wood)
		m.SetMat(MatFlat)
		m.Face(net, o, in, in.Add(v3(0, 0, 0.3)), o.Add(v3(0, 0, 0.3)))
		m.cur.F[len(m.cur.F)-1].Alpha = 0.45
		m.SetMat(MatBark)
	}
	// 가운데 뗏목과 바구니
	m.Begin(1)
	m.SetMat(MatPlank)
	raft := wood.Mix(hexc(0xb89a6a), 0.25)
	m.Box(1.2, 1.25, 0.0, 1.75, 1.75, 0.07, raft.Scale(0.9), raft)
	m.SetMat(MatThatch)
	if !depleted {
		m.Lathe(1.62, 1.4, 0.07, 0.12, [][2]float64{{0, 0.07}, {1, 0.09}}, 8, hexc(0xb89a5a), false)
		m.Lathe(1.32, 1.62, 0.07, 0.1, [][2]float64{{0, 0.06}, {1, 0.08}}, 8, hexc(0xa88a4a), false)
	}
	// 부표(플레이어 색)
	m.SetMat(MatFlat)
	for i, a := range []float64{1.2, 2.6, 4.0, 5.3} {
		if depleted && i%2 == 1 {
			continue
		}
		p := v3(1.5+math.Cos(a)*0.95, 1.5+math.Sin(a)*0.95, 0.03)
		m.Sphere(p.X, p.Y, p.Z, 0.05, 6, ternRGB(i%2 == 0, pc, hexc(0xe8e0d0)))
	}
	if !depleted {
		// 가두리 안 물고기(물살에 비친 등)
		for i := 0; i < 6; i++ {
			a := float64(i) * 1.1
			p := v3(1.5+math.Cos(a)*0.55, 1.5+math.Sin(a)*0.55, 0.012)
			d := v3(math.Cos(a+1.6)*0.09, math.Sin(a+1.6)*0.09, 0)
			sd := v3(-d.Y*0.3, d.X*0.3, 0)
			m.Face(hexc(0x9aa8b0), p.Sub(d), p.Add(sd), p.Add(d), p.Sub(sd))
		}
	}
	return m
}

// dockMesh는 항구다: 뒤쪽 선착장(말뚝 위 마루)에 양식에 맞는 창고를 얹고, 앞으로 두 갈래 잔교를 내어
// 그 사이 물(정박지)에 배를 댄다. 시대가 오르면 석축 안벽, 바퀴 기중기, 등대가 생긴다.
func dockMesh(m *Mesh, st *ArtStyle, civ *CivData, age int, pc RGB) {
	const dz = 0.14 // 마루 높이(물 위)
	// 마루·말뚝은 문명의 칠한 나무색(동아시아의 붉은 기둥 등)이 아닌 바닷물에 바랜 판자색
	deck := hexc(0x9a7a56).Mix(st.Wood, 0.15)
	if age == 0 {
		deck = hexc(0x806448)
	}
	pile := hexc(0x4e3a28)
	stone := st.Stone.Scale(0.95)
	type rc struct{ x0, y0, x1, y1 float64 }
	back := rc{0.1, 0.1, 2.9, 1.25}
	pierA := rc{0.1, 1.25, 0.6, 2.92}
	pierB := rc{2.15, 1.25, 2.9, 2.92}
	if age == 0 {
		// 개척기: 좁은 잔교 하나와 작은 마루
		back = rc{0.1, 0.1, 2.4, 1.15}
		pierB = rc{2.15, 0.6, 2.6, 2.85}
		pierA = rc{}
	}
	// 말뚝(그림자 없음)
	m.Begin(0)
	m.parts0NoShadow()
	m.SetMat(MatBark)
	for _, r := range []rc{back, pierA, pierB} {
		if r.x1 == 0 {
			continue
		}
		stoneQuay := age >= 2 && r == back
		for x := r.x0 + 0.06; x <= r.x1-0.05; x += 0.42 {
			for _, y := range []float64{r.y0 + 0.06, r.y1 - 0.06} {
				if !stoneQuay {
					m.Rod(v3(x, y, -0.32), v3(x, y, dz), 0.045, 0.04, 6, pile)
				}
			}
		}
		for y := r.y0 + 0.06; y <= r.y1-0.05; y += 0.42 {
			for _, x := range []float64{r.x0 + 0.06, r.x1 - 0.06} {
				if !stoneQuay {
					m.Rod(v3(x, y, -0.32), v3(x, y, dz), 0.045, 0.04, 6, pile)
				}
			}
		}
	}
	// 마루와 테두리 들보: 창고보다 먼저 그리는 층(0)에 둔다.
	// 같은 층이면 창고 밑·뒤까지 깔린 큰 마루 면이 나중에 그려져 창고 벽 아래를 덮는다.
	m.Begin(0)
	for _, r := range []rc{back, pierA, pierB} {
		if r.x1 == 0 {
			continue
		}
		if age >= 2 && r == back {
			// 연맹기부터 뒤쪽 선착장은 돌로 쌓은 안벽
			m.SetMat(st.StoneM)
			if st.StoneM == MatMud || st.StoneM == MatLog || st.StoneM == MatPlank {
				m.SetMat(MatStone)
			}
			m.Box(r.x0, r.y0, -0.3, r.x1, r.y1, dz-0.02, stone, stone)
			m.SetMat(MatCut)
			m.Box(r.x0-0.02, r.y1-0.08, dz-0.04, r.x1+0.02, r.y1+0.02, dz+0.03, stone.Scale(1.08), stone.Scale(1.12))
		}
		m.SetMat(MatPlank)
		m.Box(r.x0, r.y0, dz-0.04, r.x1, r.y1, dz, deck.Scale(0.85), deck)
		m.SetMat(MatBark)
		m.Rod(v3(r.x0, r.y1, dz-0.03), v3(r.x1, r.y1, dz-0.03), 0.025, 0.025, 4, pile.Scale(1.15))
		m.Rod(v3(r.x1, r.y0, dz-0.03), v3(r.x1, r.y1, dz-0.03), 0.025, 0.025, 4, pile.Scale(1.15))
	}
	// 잔교 가장자리의 계류 기둥
	m.Begin(1)
	m.SetMat(MatMetal)
	bollard := hexc(0x3a3632)
	for _, r := range []rc{pierA, pierB} {
		if r.x1 == 0 {
			continue
		}
		for y := r.y0 + 0.35; y < r.y1-0.1; y += 0.55 {
			for _, x := range []float64{r.x0 + 0.08, r.x1 - 0.08} {
				m.Lathe(x, y, dz, 0.09, [][2]float64{{0, 0.035}, {0.7, 0.028}, {1, 0.04}}, 6, bollard, true)
			}
		}
	}
	// 창고(양식대로 짓고 마루 위로 올린다)
	wh := NewMesh()
	wh.Edges = true
	wx1 := 1.85
	if age == 0 {
		wx1 = 1.35
	}
	wh0 := []float64{0.5, 0.62, 0.7, 0.75}[min(age, 3)]
	if !sampleHall(wh, civ, st, age, back.x0+0.15, back.y0+0.1, wx1, back.y1-0.12, wh0) {
		hall(wh, st, age, back.x0+0.15, back.y0+0.1, wx1, back.y1-0.12, wh0, false)
	}
	wh.Transform(func(p V3) V3 { return p.Add(v3(0, 0, dz)) })
	m.Append(wh)
	// 짐: 상자·통·그물 말리는 틀·밧줄
	m.Begin(1)
	m.SetMat(MatPlank)
	cr := st.Wood.Mix(hexc(0xb08a5a), 0.4)
	for i, p := range [][2]float64{{2.05, 0.35}, {2.25, 0.4}, {2.12, 0.6}} {
		if age == 0 && i > 0 {
			break
		}
		m.Box(p[0]-0.08, p[1]-0.08, dz, p[0]+0.08, p[1]+0.08, dz+0.15, cr, cr.Scale(1.1))
	}
	for _, p := range [][2]float64{{2.5, 0.35}, {2.65, 0.5}} {
		m.Lathe(p[0], p[1], dz, 0.16, [][2]float64{{0, 0.055}, {0.5, 0.068}, {1, 0.055}}, 8, st.Wood.Mix(hexc(0x8a5a30), 0.4), true)
	}
	// 그물 틀
	m.SetMat(MatBark)
	nx := back.x1 - 0.25
	for _, y := range []float64{0.75, 1.1} {
		m.Rod(v3(nx, y, dz), v3(nx, y, dz+0.4), 0.015, 0.015, 4, pile)
	}
	m.Rod(v3(nx, 0.75, dz+0.38), v3(nx, 1.1, dz+0.38), 0.012, 0.012, 4, pile)
	m.SetMat(MatFlat)
	m.Face(hexc(0x5a5a48), v3(nx+0.01, 0.76, dz+0.37), v3(nx+0.01, 1.09, dz+0.37), v3(nx+0.01, 1.07, dz+0.08), v3(nx+0.01, 0.78, dz+0.1))
	m.cur.F[len(m.cur.F)-1].Alpha = 0.7
	// 기중기: 봉건까지 장대 데릭, 연맹기부터 바퀴 기중기
	m.Begin(3)
	timber := hexc(0x6a4e34)
	cx, cy := pierB.x1-0.22, pierB.y1-0.35
	m.SetMat(MatPlank)
	if age >= 2 {
		m.Box(cx-0.16, cy-0.16, dz, cx+0.16, cy+0.16, dz+0.06, timber, timber)
		for _, d := range []float64{-0.12, 0.12} {
			m.Rod(v3(cx-0.12, cy+d, dz+0.06), v3(cx, cy+d*0.3, dz+0.9), 0.025, 0.02, 5, timber)
			m.Rod(v3(cx+0.12, cy+d, dz+0.06), v3(cx, cy+d*0.3, dz+0.9), 0.025, 0.02, 5, timber)
		}
		// 사람이 걸어 돌리는 큰 바퀴
		m.LatheAxis(v3(cx-0.03, cy-0.04, dz+0.32), v3(1, 0, 0), 0.06, [][2]float64{{0, 0.24}, {1, 0.24}}, 12, timber.Scale(0.9), true)
		jib := v3(cx-0.15, cy+0.75, dz+1.05)
		m.Rod(v3(cx, cy, dz+0.9), jib, 0.025, 0.018, 5, timber)
		m.SetMat(MatFlat)
		m.Rod(jib, jib.Add(v3(0, 0, -0.55)), 0.005, 0.005, 3, hexc(0xc8b080))
		m.SetMat(MatPlank)
		m.Box(jib.X-0.07, jib.Y-0.07, jib.Z-0.7, jib.X+0.07, jib.Y+0.07, jib.Z-0.56, cr, cr)
	} else {
		m.Rod(v3(cx, cy, dz), v3(cx, cy, dz+0.85), 0.035, 0.03, 5, timber)
		tip := v3(cx-0.1, cy+0.55, dz+0.75)
		m.Rod(v3(cx, cy, dz+0.8), tip, 0.025, 0.02, 5, timber)
		m.SetMat(MatFlat)
		m.Rod(tip, tip.Add(v3(0, 0, -0.4)), 0.005, 0.005, 3, hexc(0xc8b080))
	}
	// 등대(통치 개혁기, 왼쪽 잔교 끝)
	if age >= 3 && pierA.x1 != 0 {
		lx, ly := (pierA.x0+pierA.x1)/2, pierA.y1-0.28
		m.SetMat(MatCut)
		m.Frustum(lx, ly, dz, 1.15, 0.22, 0.16, 12, st.Stone.Mix(hexc(0xf0ece0), 0.4))
		m.SetMat(MatFlat)
		for _, z := range []float64{0.35, 0.75} {
			m.Face(hexc(0xa83a2a), v3(lx+0.2-z*0.05, ly-0.04, dz+z), v3(lx+0.2-z*0.05, ly+0.04, dz+z), v3(lx+0.2-z*0.05, ly+0.04, dz+z+0.1), v3(lx+0.2-z*0.05, ly-0.04, dz+z+0.1))
		}
		m.Glow(hexc(0xffd070), v3(lx-0.09, ly, dz+1.17), v3(lx+0.09, ly, dz+1.17), v3(lx+0.06, ly, dz+1.33), v3(lx-0.06, ly, dz+1.33))
		m.SetMat(MatMetal)
		m.Cone(lx, ly, dz+1.33, 0.2, 0.17, 10, st.Roof)
	}
	// 정박지에 매어 둔 작은 고깃배(잔교와 나란히)
	if age >= 1 {
		bm := NewMesh()
		shipMesh(bm, "fishing", st, pc, 0, 0)
		bx, by := (pierA.x1+pierB.x0)/2, 2.15
		bm.Transform(func(p V3) V3 { return rotZ(p.Mul(0.85), math.Pi/2).Add(v3(bx, by, 0)) })
		m.Append(bm)
	}
	m.Flag(pierB.x0+0.12, pierB.y0+0.15, dz, 0.95, pc)
	_ = civ
}
