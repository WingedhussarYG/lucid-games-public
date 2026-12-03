package main

import (
	"math"
	"os"
)

// ---- 종교인(성직자·사제) ----
// 문명마다 종교와 교단에 맞춘 옷·머리·모자·지물을 고른다. 모든 성직자가 같은 갈색 수도복이던 것을
// 가톨릭 수도회(색), 정교회, 아르메니아·에티오피아 교회, 이슬람 이맘, 불교 승려(대승·상좌부),
// 도교 도사, 힌두 사제, 스텝·퉁구스 샤먼, 서아프리카 주술사, 아메리카 사제·샤먼, 고대 사제로 나눈다.
// 실제 복식의 대표 특징만 단순한 도형으로 옮긴다(기성 그림을 쓰지 않는다).

type clergyDef struct {
	ok    bool
	robe  RGB // 겉옷(아래)
	upper RGB // 윗몸 옷(0이면 robe와 같음: 흰 중백의 등 두 빛깔)
	robe2 RGB // 덧옷·가사·띠·망토 색
	sash  int
	bare  bool // 웃통을 드러냄
	short bool // 무릎 위 짧은 치마(다리가 보인다)
	hair  int
	hairC RGB // 0이면 문명 머리색
	beard int // 0 없음, 1 짧음, 2 긺
	hat   int
	hatC  RGB
	hatC2 RGB
	item  int
	hood  bool // 등에 늘어진 두건
	cross RGB  // 가슴 십자가 색(0이면 없음)
	paint RGB  // 몸 칠(0이면 없음)
	bead  bool // 목에 건 염주·묵주
	belt  RGB  // 허리띠(0이면 플레이어 색 끈)
}

const (
	sashNone = iota
	sashKasaya
	sashThread
	sashScap
	sashCape
	sashSkin
	sashStole
	sashCrossChest
	sashHem
	sashAmulets
	sashRibbons
	sashFish
)

const (
	hrTonsure = iota
	hrCeltic
	hrBald
	hrShort
	hrLong
	hrKnot
	hrTopKnot
	hrNone // 모자가 다 덮는다
)

const (
	hatNone = iota
	hatKalim
	hatKalimVeil
	hatKukol
	hatVeghar
	hatTurban
	hatTurbanTall
	hatSkull
	hatEboshi
	hatWreath
	hatFox
	hatModius
	hatCone
	hatMagi
	hatFeather
	hatFringe
	hatAntler
	hatLotus
	hatHood
	hatHeadband
	hatMayaTall
	hatScarf
	hatMitre
	hatFish
	hatCap
	hatDiadem
	hatFur
)

const (
	itCross = iota
	itCrozier
	itCelticCross
	itTau
	itKhakkhara
	itPlain
	itBeads
	itDrum
	itRattle
	itCenserLadle
	itCenserBowl
	itAnkh
	itLituus
	itThyrsus
	itLabrys
	itGohei
	itBarsom
	itWhisk
	itHandCross
	itShell
	itBells
	itTrident
	itBook
	itBowl
	itKultrun
	itSunStaff
	itPoporo
	itChalice
	itHorseStaff
	itLadle
	itJar
	itBucket
	itPhiale
	itLamp
	itIronStaff
	itKrivule
	itNinoCross
	itMirrorDrum
)

// cl: 표 쓰기를 짧게
func cl(robe uint32, hair, beard, hat, item int) clergyDef {
	return clergyDef{ok: true, robe: hexc(robe), hair: hair, beard: beard, hat: hat, item: item}
}

func (d clergyDef) with(f func(*clergyDef)) clergyDef { f(&d); return d }

var clergyTab = map[string]clergyDef{
	// ---- 가톨릭: 수도회마다 옷 빛깔 ----
	"england": cl(0x6e6a66, hrTonsure, 0, hatNone, itCross).with(func(d *clergyDef) { d.hood = true }), // 회색 수사(Greyfriars)
	"gaels": cl(0xd6cbb0, hrCeltic, 0, hatNone, itCelticCross).with(func(d *clergyDef) { // 아일랜드 성직자: 표백 안 한 양모, 앞머리 삭발
		d.hood = true
	}),
	"francia": cl(0x1c1b1e, hrTonsure, 0, hatNone, itCrozier).with(func(d *clergyDef) { // 클뤼니 베네딕토회: 검은 수도복, 수도원장 지팡이
		d.hood, d.cross = true, hexc(0xd8b040)
	}),
	"burgundy": cl(0xe8e4d8, hrTonsure, 0, hatNone, itCross).with(func(d *clergyDef) { // 시토회: 흰 수도복과 검은 스카풀라
		d.robe2, d.sash, d.hood = hexc(0x1c1c1e), sashScap, true
	}),
	"castile": cl(0xece8dc, hrTonsure, 0, hatNone, itCross).with(func(d *clergyDef) { // 도미니코회: 흰 옷에 검은 망토
		d.robe2, d.sash, d.hood = hexc(0x16161a), sashCape, true
	}),
	"comuni": cl(0x6a4a30, hrTonsure, 1, hatNone, itPlain).with(func(d *clergyDef) { // 프란치스코회: 갈색 수도복, 흰 매듭 끈
		d.hood, d.belt, d.bead = true, hexc(0xe8e0c8), true
	}),
	"portugal": cl(0x18181c, hrShort, 0, hatSkull, itCross).with(func(d *clergyDef) { // 예수회 순회 성직자: 검은 수단, 십자고상
		d.hatC, d.cross = hexc(0x141416), hexc(0xd8c070)
	}),
	"reich": cl(0xecebe6, hrTonsure, 1, hatNone, itCross).with(func(d *clergyDef) { // 튜턴 기사단 사제: 흰 망토에 검은 십자
		d.robe2, d.sash = hexc(0x141414), sashCrossChest
	}),
	"gothia":    cl(0x5a4a3a, hrLong, 2, hatNone, itPlain), // 아리우스파 성직자: 긴 머리·수염
	"heptarchy": cl(0x5a4632, hrTonsure, 0, hatNone, itBook).with(func(d *clergyDef) { d.hood = true }),
	"denmark": cl(0xeeeae0, hrShort, 0, hatMitre, itCrozier).with(func(d *clergyDef) { // 북유럽 선교 주교: 주교관·제의
		d.robe2, d.sash, d.hatC, d.hatC2 = hexc(0xa82a2a), sashStole, hexc(0xf0ece0), hexc(0xd8b040)
	}),
	"poland": cl(0x18181c, hrTonsure, 0, hatNone, itCross).with(func(d *clergyDef) { // 검은 수단 위 흰 중백의
		d.upper, d.cross = hexc(0xeeece4), hexc(0xd8b040)
	}),
	"bohemia": cl(0x202024, hrShort, 1, hatNone, itChalice), // 후스파 사제: 검은 가운과 성작
	"hungary": cl(0xeae6da, hrTonsure, 0, hatNone, itCross).with(func(d *clergyDef) { // 바오로 은수자회(헝가리): 흰 수도복
		d.hood = true
	}),
	"norse": cl(0x2a3a5a, hrLong, 2, hatHood, itIronStaff).with(func(d *clergyDef) { // 노르드 고디: 털 두른 망토와 쇠 지팡이
		d.hatC, d.robe2, d.sash = hexc(0x6a5a44), hexc(0x8a7458), sashCape
	}),
	"lithuania": cl(0xe8e4d4, hrLong, 2, hatWreath, itKrivule).with(func(d *clergyDef) { // 이교 사제 크리비스: 흰 옷, 참나무 관
		d.hatC, d.hairC = hexc(0x4a6a2a), hexc(0xd8d0c0)
	}),
	// ---- 정교회·동방 교회 ----
	"eastrome": cl(0x141418, hrLong, 2, hatKalimVeil, itTau).with(func(d *clergyDef) {
		d.hatC, d.cross, d.bead = hexc(0x101012), hexc(0xd8b040), true
	}),
	"slavia": cl(0x16161a, hrNone, 2, hatKukol, itTau).with(func(d *clergyDef) { // 대 스키마 성직자: 흰 십자가 수놓은 뾰족 두건
		d.hatC, d.hatC2, d.robe2, d.sash = hexc(0x121214), hexc(0xe8e0c8), hexc(0xe8e0c8), sashStole
	}),
	"bulgaria": cl(0x2a221c, hrLong, 2, hatKalim, itPlain).with(func(d *clergyDef) { d.hatC, d.bead = hexc(0x141414), true }),
	"rusnorse": cl(0x18181c, hrLong, 2, hatKalimVeil, itCross).with(func(d *clergyDef) { d.hatC = hexc(0x121214) }),
	"georgia":  cl(0x1a1a1e, hrLong, 2, hatKalim, itNinoCross).with(func(d *clergyDef) { d.hatC, d.cross = hexc(0x121214), hexc(0xc8a040) }),
	"sicily": cl(0x2a2420, hrLong, 2, hatKalim, itPlain).with(func(d *clergyDef) { // 시칠리아의 그리스식(바실리오회) 성직자
		d.hatC = hexc(0x1c1a18)
	}),
	"armenia": cl(0x16161a, hrNone, 2, hatVeghar, itTau).with(func(d *clergyDef) { d.hatC, d.cross = hexc(0x101012), hexc(0xd8b040) }),
	"abyssinia": cl(0xc89a3a, hrNone, 1, hatTurban, itHandCross).with(func(d *clergyDef) { // 에티오피아 정교회: 노란 수도복, 흰 샴마, 흰 두건, 손 십자가
		d.robe2, d.sash, d.hatC, d.hatC2 = hexc(0xf2efe6), sashCape, hexc(0xf4f2ea), hexc(0xf4f2ea)
	}),
	"roma": cl(0xf0ece0, hrNone, 0, hatHood, itLituus).with(func(d *clergyDef) { // 대신관: 토가 자락을 머리에 덮는다(카피테 벨라토)
		d.hatC, d.robe2, d.sash = hexc(0xf0ece0), hexc(0x6a2a5a), sashHem
	}),
	// ---- 이슬람 ----
	"caliphate": cl(0xece8dc, hrNone, 2, hatTurban, itPlain).with(func(d *clergyDef) {
		d.robe2, d.sash, d.hatC, d.hatC2, d.bead = hexc(0x3a2c22), sashCape, hexc(0xf2f0ea), hexc(0xf2f0ea), true
	}),
	"eranshahr": cl(0xe4e0d4, hrNone, 2, hatTurban, itBeads).with(func(d *clergyDef) {
		d.robe2, d.sash, d.hatC, d.hatC2 = hexc(0x2a3a5a), sashCape, hexc(0x1c1c22), hexc(0x1c1c22)
	}),
	"osman": cl(0x2e5a3a, hrNone, 2, hatTurbanTall, itBeads).with(func(d *clergyDef) { // 오스만 이맘: 녹색 겉옷, 붉은 모자에 감은 흰 터번
		d.hatC, d.hatC2 = hexc(0xf2f0ea), hexc(0xa82a24)
	}),
	"maghreb": cl(0xe8e2d2, hrNone, 2, hatHood, itBeads).with(func(d *clergyDef) { // 흰 부르누스 두건
		d.hatC = hexc(0xe8e2d2)
	}),
	"timurid": cl(0x3a5a3a, hrNone, 2, hatTurban, itPlain).with(func(d *clergyDef) {
		d.hatC, d.hatC2, d.robe2, d.sash = hexc(0xf0eee6), hexc(0x2a6a3a), hexc(0x7a5a2a), sashCape
	}),
	"hindsultan": cl(0xd8c8a0, hrNone, 2, hatSkull, itBeads).with(func(d *clergyDef) { // 수피 성자: 초록 숄, 작은 모자
		d.robe2, d.sash, d.hatC = hexc(0x2a6a3a), sashStole, hexc(0xf0ece0)
	}),
	"nusantara": cl(0xece8dc, hrNone, 1, hatSkull, itBook).with(func(d *clergyDef) { // 송콕과 사롱
		d.hatC, d.robe2, d.sash = hexc(0x18181a), hexc(0x7a2a3a), sashHem
	}),
	"manden": cl(0x7a5530, hrNone, 1, hatCone, itWhisk).with(func(d *clergyDef) { // 서아프리카 주술사(마라부): 진흙 염색 옷, 부적 주머니
		d.hatC, d.hatC2, d.sash, d.robe2 = hexc(0x8a3a24), hexc(0xf0e8d0), sashAmulets, hexc(0x3a2414)
	}),
	// ---- 불교 ----
	"zhongyuan":    cl(0xb88a3a, hrBald, 0, hatNone, itKhakkhara).with(func(d *clergyDef) { d.robe2, d.sash, d.bead = hexc(0xa83028), sashKasaya, true }),
	"haedong":      cl(0x8a8a86, hrBald, 0, hatNone, itKhakkhara).with(func(d *clergyDef) { d.robe2, d.sash, d.bead = hexc(0x9a3a2a), sashKasaya, true }),
	"nihon":        cl(0x1c1c20, hrBald, 0, hatNone, itKhakkhara).with(func(d *clergyDef) { d.robe2, d.sash = hexc(0xa88a3a), sashKasaya }),
	"daiviet":      cl(0x7a5a3a, hrBald, 0, hatNone, itBeads).with(func(d *clergyDef) { d.robe2, d.sash = hexc(0x8a6a3a), sashKasaya }),
	"khitan_liao":  cl(0x7a2a22, hrBald, 0, hatNone, itKhakkhara).with(func(d *clergyDef) { d.robe2, d.sash, d.bead = hexc(0xc89a30), sashKasaya, true }),
	"irrawaddy":    cl(0x8a2420, hrBald, 0, hatNone, itBowl).with(func(d *clergyDef) { d.robe2, d.sash = hexc(0x7a1e1a), sashKasaya }), // 상좌부: 짙은 적갈색 가사
	"angkor_realm": cl(0xe08a1e, hrBald, 0, hatNone, itBowl).with(func(d *clergyDef) { d.robe2, d.sash = hexc(0xd07a18), sashKasaya }), // 상좌부: 주황 가사
	"bengal":       cl(0xc8902a, hrBald, 0, hatNone, itBook).with(func(d *clergyDef) { d.robe2, d.sash = hexc(0xa8701e), sashKasaya }), // 팔라 시대 학승
	// ---- 도교 ----
	"shuhan": cl(0x3a6a4a, hrNone, 2, hatLotus, itWhisk).with(func(d *clergyDef) { d.robe2, d.sash = hexc(0x1c2a22), sashHem }),
	"caowei": cl(0x3a4a7a, hrNone, 2, hatLotus, itWhisk).with(func(d *clergyDef) { d.robe2, d.sash = hexc(0x1c2238), sashHem }),
	"dongwu": cl(0x8a3a2a, hrNone, 2, hatLotus, itWhisk).with(func(d *clergyDef) { d.robe2, d.sash = hexc(0x2a1a14), sashHem }),
	// ---- 힌두 ----
	"rajput": cl(0xd8781e, hrKnot, 2, hatNone, itTrident).with(func(d *clergyDef) { d.bare, d.sash, d.robe2, d.bead = true, sashThread, hexc(0xf0ece0), true }), // 사두: 사프란 옷
	"tamil": cl(0xf0ece0, hrTopKnot, 0, hatNone, itLamp).with(func(d *clergyDef) { // 브라만 사제: 흰 베슈티, 성스러운 실, 정수리 뒤 상투
		d.bare, d.sash, d.robe2 = true, sashThread, hexc(0xf4f0e4)
	}),
	// ---- 샤먼 ----
	"ulus":        cl(0x2a3450, hrNone, 0, hatFringe, itDrum).with(func(d *clergyDef) { d.sash, d.hatC, d.hatC2 = sashRibbons, hexc(0x4a3a2a), hexc(0x1c1c1c) }),
	"hunnic":      cl(0x6a5038, hrLong, 1, hatFur, itDrum).with(func(d *clergyDef) { d.sash, d.hatC = sashRibbons, hexc(0x5a4632) }),
	"kipchaks":    cl(0xe0d8c4, hrLong, 1, hatFeather, itHorseStaff).with(func(d *clergyDef) { d.sash, d.hatC, d.hatC2 = sashRibbons, hexc(0x4a3a2a), hexc(0x2a2a2a) }),
	"jurchen_jin": cl(0x5a4a3a, hrNone, 0, hatAntler, itMirrorDrum).with(func(d *clergyDef) { d.sash, d.hatC = sashRibbons, hexc(0xb08a4a) }), // 퉁구스 샤먼: 사슴뿔 관, 청동 거울
	// ---- 아메리카 ----
	"mexica": cl(0x1c1c1e, hrLong, 0, hatNone, itCenserLadle).with(func(d *clergyDef) { // 검게 칠한 몸, 엉킨 긴 머리, 해골 무늬 망토, 향로
		d.paint, d.hairC, d.robe2, d.sash = hexc(0x2a2a2e), hexc(0x141414), hexc(0xe8e4d8), sashHem
	}),
	"maya_cities": cl(0xf0ece0, hrLong, 0, hatMayaTall, itCenserBowl).with(func(d *clergyDef) { d.robe2, d.sash, d.hatC = hexc(0x3a8aa8), sashHem, hexc(0x2a8a4a) }),
	"tawantin":    cl(0xa83a2a, hrShort, 0, hatHeadband, itSunStaff).with(func(d *clergyDef) { d.robe2, d.sash, d.hatC = hexc(0xf0e8d0), sashHem, hexc(0xc83a2a) }),
	"zipa":        cl(0xe4dcc4, hrLong, 0, hatNone, itPoporo).with(func(d *clergyDef) { d.robe2, d.sash = hexc(0x8a3a24), sashHem }),
	"arauco": cl(0x22284a, hrLong, 0, hatScarf, itKultrun).with(func(d *clergyDef) { // 마치: 쪽빛 옷, 은 가슴 장식, 쿨트룬 북
		d.hatC, d.hatC2, d.robe2, d.sash = hexc(0x2a3a7a), hexc(0xd8dce4), hexc(0xd8dce4), sashAmulets
	}),
	"tupinamba": cl(0xc8a060, hrLong, 0, hatFeather, itRattle).with(func(d *clergyDef) { // 파제: 붉게 칠한 몸, 깃털 관, 마라카
		d.bare, d.short, d.paint, d.hatC, d.hatC2 = true, true, hexc(0xb83a24), hexc(0xd83a24), hexc(0xf0c020)
	}),
	// ---- 고대 ----
	"kemet": cl(0xf4f2ea, hrBald, 0, hatNone, itAnkh).with(func(d *clergyDef) { // 셈 사제: 흰 아마 치마, 표범 가죽
		d.bare, d.short, d.sash, d.robe2 = true, true, sashSkin, hexc(0xd8a040)
	}),
	"sumer": cl(0xd8ccb0, hrBald, 0, hatNone, itJar).with(func(d *clergyDef) { d.bare, d.sash, d.robe2 = true, sashHem, hexc(0xb8a888) }), // 카우나케스 털 치마
	"babylon": cl(0xe8e4d8, hrNone, 2, hatFish, itBucket).with(func(d *clergyDef) { // 압칼루: 물고기 망토, 물통과 솔방울
		d.hatC, d.robe2, d.sash = hexc(0x6a8aa0), hexc(0x6a8aa0), sashFish
	}),
	"ashur": cl(0xa83a2a, hrLong, 2, hatCap, itPlain).with(func(d *clergyDef) {
		d.robe2, d.sash, d.hatC, d.hairC = hexc(0xd8b040), sashHem, hexc(0xe8e0d0), hexc(0x141010)
	}),
	"hatti":       cl(0x6a4a8a, hrLong, 0, hatCap, itLituus).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0x2a2a3a), hexc(0xd8b040), sashHem }),
	"athens":      cl(0xf0ece2, hrShort, 2, hatWreath, itPhiale).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0x6a7a3a), hexc(0x2a4a8a), sashHem }),
	"lakedaimon":  cl(0xa8302a, hrLong, 2, hatWreath, itPlain).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0x5a6a2a), hexc(0xf0e8d8), sashHem }),
	"makedon":     cl(0x5a2a6a, hrShort, 1, hatWreath, itPhiale).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0xd8b040), hexc(0xd8b040), sashHem }),
	"hellas":      cl(0xf0ece0, hrLong, 1, hatDiadem, itLabrys).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0xd8b040), hexc(0xa83a2a), sashHem }), // 미케네 시대
	"knossos":     cl(0x2a4a8a, hrLong, 0, hatDiadem, itLabrys).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0xd8b040), hexc(0xd8a030), sashHem }),
	"thracia":     cl(0x8a5a3a, hrLong, 1, hatFox, itThyrsus).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0xb8743a), hexc(0x3a5a3a), sashHem }),
	"achaemenid":  cl(0xf2efe6, hrNone, 2, hatMagi, itBarsom).with(func(d *clergyDef) { d.hatC = hexc(0xf2efe6) }), // 마기: 입 가리개와 바르솜
	"AncPersians": cl(0xe8dcc0, hrNone, 2, hatMagi, itBarsom).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0xe8dcc0), hexc(0xa83a2a), sashHem }),
	"phoenicia":   cl(0xf0ece0, hrNone, 0, hatCone, itCenserBowl).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0xf0ece0), hexc(0x6a2a5a), sashStole }),
	"carthage":    cl(0x6a2a5a, hrNone, 1, hatCone, itPhiale).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0xe8e4d8), hexc(0xe8e4d8), sashStole }),
	"palmyra": cl(0xe8e0cc, hrNone, 0, hatModius, itJar).with(func(d *clergyDef) {
		d.hatC, d.hatC2, d.robe2, d.sash = hexc(0xf0ece0), hexc(0x5a7a3a), hexc(0x8a6a4a), sashCape
	}),
	"paurava":      cl(0xf0ece0, hrKnot, 2, hatNone, itLadle).with(func(d *clergyDef) { d.bare, d.sash, d.robe2 = true, sashThread, hexc(0xf4f0e4) }),                      // 베다 사제
	"gojoseon":     cl(0xe8e4d8, hrLong, 1, hatFeather, itBells).with(func(d *clergyDef) { d.hatC, d.hatC2, d.cross = hexc(0x2a2a2a), hexc(0x5a4a3a), hexc(0x9a8a4a) }),    // 청동 거울·팔주령
	"yinshang":     cl(0x3a2a24, hrNone, 1, hatCone, itShell).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0x1c1c1c), hexc(0xa8302a), sashHem }),               // 점복관: 거북 배딱지
	"aulac":        cl(0x8a6a44, hrLong, 0, hatFeather, itDrum).with(func(d *clergyDef) { d.bare, d.short, d.hatC, d.hatC2 = true, true, hexc(0x5a4a3a), hexc(0xe0d8c0) }), // 동선 북의 깃털 관
	"yamato_court": cl(0xf4f2ec, hrShort, 0, hatEboshi, itGohei).with(func(d *clergyDef) { d.hatC, d.robe2, d.sash = hexc(0x161616), hexc(0x8a9ac8), sashHem }),            // 신관: 흰 옷, 에보시, 고헤이
}

// clergyOff: 개발용 비교(REALMS_NOCLERGY=1이면 옛 갈색 수도복)
var clergyOff = os.Getenv("REALMS_NOCLERGY") == "1"

// clergyOf: 이 문명의 종교인 모습(없으면 ok=false: 옛 갈색 수도복)
func clergyOf(civ string) clergyDef {
	if clergyOff {
		return clergyDef{}
	}
	return clergyTab[civ]
}

// clergyFor: 성직자·순회 성직자(지팡이를 든 수도복)만
func clergyFor(st *ArtStyle, l Look) clergyDef {
	if !l.Robe || l.Weapon != WStaff || st == nil {
		return clergyDef{}
	}
	return clergyOf(st.Civ)
}

// robeR: 수도복 고리표에서 높이 비율 t의 반지름
func robeR(rs []ring, t float64) float64 {
	for i := 0; i+1 < len(rs); i++ {
		a, b := rs[i], rs[i+1]
		if t <= b.t {
			k := (t - a.t) / math.Max(1e-9, b.t-a.t)
			return a.rx + (b.rx-a.rx)*k
		}
	}
	return rs[len(rs)-1].rx
}

// subRings: 고리표에서 t0~t1 구간을 0~1로 다시 늘린다
func subRings(rs []ring, t0, t1 float64) []ring {
	var out []ring
	at := func(t float64) ring {
		r := robeR(rs, t)
		return ring{t, r, r, 0, 0, 0}
	}
	out = append(out, at(t0))
	for _, r := range rs {
		if r.t > t0+1e-6 && r.t < t1-1e-6 {
			out = append(out, r)
		}
	}
	out = append(out, at(t1))
	for i := range out {
		out[i].t = (out[i].t - t0) / (t1 - t0)
	}
	return out
}

// clergyRobe: 수도복 아랫자락과 띠·가사·십자가. 윗몸은 unitmodel의 가슴 곡면(chestAt)이 그리므로
// 장식은 그 곡면을 따라 붙인다. 몸통을 납작하게 누르기 전에 부른다.
func clergyRobe(m *Mesh, d clergyDef, base V3, s, L float64, rs []ring, skin, pc RGB, tw, chestZ float64) {
	m.SetMat(MatCloth)
	bot := base.Add(v3(0, 0, 0.004*s))
	twa := 0.62 // 허리
	t0 := 0.0
	if d.short {
		t0 = 0.3 // 무릎 위
	}
	lower := subRings(rs, t0, twa+0.03)
	if t0 > 0 {
		for i := range lower {
			lower[i].fold = 0.03 * (1 - lower[i].t)
		}
	}
	m.Loft(bot.Add(v3(0, 0, t0*L)), v3(0, 0, 1), v3(1, 0, 0), (twa+0.03-t0)*L, lower, 28, 7, d.robe, false)
	// 허리띠: 플레이어 색 끈(종교인을 편 구별)
	belt := pc.Mix(hexc(0xd8c898), 0.35)
	if d.belt != (RGB{}) {
		belt = d.belt.Mix(pc, 0.25)
	}
	m.SetMat(MatFlat)
	wz := bot.Z + twa*L
	wr := robeR(rs, twa) * 1.06
	m.Lathe(base.X, base.Y, wz-0.004*s, 0.014*s, [][2]float64{{0, wr}, {1, wr}}, 16, belt, false)
	if d.belt != (RGB{}) && !d.bare {
		k0 := base.Add(v3(0.06*s, 0.035*s, 0)).Add(v3(0, 0, wz-base.Z))
		m.Rod(k0, k0.Add(v3(0.01*s, 0.004*s, -0.2*s)), 0.005*s, 0.005*s, 4, belt)
		for i := 1; i <= 3; i++ {
			q := k0.Add(v3(0.0025*s*float64(i), 0.001*s*float64(i), -0.05*s*float64(i)))
			m.Sphere(q.X, q.Y, q.Z, 0.008*s, 5, belt) // 매듭
		}
	}
	// 몸통 겉면 위 점(a=0 앞, π/2 왼쪽): 가슴 곡면 높이에서는 가슴을, 그 아래는 수도복 자락을 따른다
	surf := func(t, a, out float64) V3 {
		z := t*L + 0.004*s
		if c := (z/s - chestZ) / 0.24; c >= 0 && c <= 1 {
			r, dx := chestAt(c, tw)
			return base.Add(v3((dx+math.Cos(a)*r*out)*s, math.Sin(a)*r*out*s, z))
		}
		r := robeR(rs, t) * out
		return bot.Add(v3(math.Cos(a)*r, math.Sin(a)*r, t*L))
	}
	band := func(c RGB, n int, f func(u float64) (t, a float64), w, out float64) {
		for i := 0; i < n; i++ {
			u0, u1 := float64(i)/float64(n), float64(i+1)/float64(n)
			ta, aa := f(u0)
			tb, ab := f(u1)
			m.Face(c, surf(ta-w, aa, out), surf(tb-w, ab, out), surf(tb+w, ab, out), surf(ta+w, aa, out))
		}
	}
	c2 := d.robe2
	switch d.sash {
	case sashKasaya:
		// 왼어깨에서 앞가슴을 비스듬히 건너 오른허리로(등도 같은 띠), 띠 가장자리는 조금 어둡게
		for _, back := range []float64{1, -1} {
			band(c2, 12, func(u float64) (float64, float64) {
				return 0.95 - u*0.33, math.Pi/2 - back*u*math.Pi
			}, 0.055, 1.05)
		}
		// 아래로 늘어진 가사 자락(왼쪽 옆)
		band(c2.Scale(0.92), 6, func(u float64) (float64, float64) { return 0.62 - u*0.3, math.Pi/2 - 0.2 }, 0.0, 1.08)
		for i := 0; i < 6; i++ {
			t0 := 0.62 - float64(i)*0.05
			m.Face(c2.Scale(0.92), surf(t0, math.Pi/2+0.25, 1.08), surf(t0, math.Pi/2-0.55, 1.08), surf(t0-0.05, math.Pi/2-0.55, 1.08), surf(t0-0.05, math.Pi/2+0.25, 1.08))
		}
	case sashThread:
		for _, back := range []float64{1, -1} {
			band(c2, 12, func(u float64) (float64, float64) {
				return 0.95 - u*0.33, math.Pi/2 - back*u*math.Pi
			}, 0.008, 1.04)
		}
	case sashScap:
		// 앞뒤로 어깨에서 단 가까이 내려오는 스카풀라
		for _, a0 := range []float64{0, math.Pi} {
			for i := 0; i < 10; i++ {
				t1, t2 := 0.98-float64(i)*0.08, 0.98-float64(i+1)*0.08
				m.Face(c2, surf(t1, a0-0.42, 1.05), surf(t1, a0+0.42, 1.05), surf(t2, a0+0.42, 1.05), surf(t2, a0-0.42, 1.05))
			}
		}
	case sashCape:
		// 어깨 망토(가슴 중간까지)
		m.SetMat(MatCloth)
		cr := []ring{{0, robeR(rs, 0.8) * 1.22, robeR(rs, 0.8) * 1.22, 0, 0, 0.03}, {0.6, robeR(rs, 0.92) * 1.16, robeR(rs, 0.92) * 1.16, 0, 0, 0}, {1, robeR(rs, 1) * 1.3, robeR(rs, 1) * 1.3, 0, 0, 0}}
		m.Loft(bot.Add(v3(0, 0, 0.76*L)), v3(0, 0, 1), v3(1, 0, 0), 0.24*L, cr, 22, 6, c2, false)
		m.SetMat(MatFlat)
	case sashSkin:
		// 표범 가죽: 왼어깨에서 비스듬히, 검은 점
		for _, back := range []float64{1, -1} {
			band(c2, 10, func(u float64) (float64, float64) {
				return 0.92 - u*0.3, math.Pi/2 - back*u*math.Pi*0.9
			}, 0.09, 1.08)
		}
		for i := 0; i < 8; i++ {
			u := float64(i)/8 + 0.06
			t, a := 0.92-u*0.3+0.03*float64(i%3-1), math.Pi/2-u*math.Pi*0.9
			p := surf(t, a, 1.1)
			m.Face(hexc(0x2a1a10), p.Add(v3(0, -0.008*s, 0)), p.Add(v3(0, 0, -0.008*s)), p.Add(v3(0, 0.008*s, 0)), p.Add(v3(0, 0, 0.008*s)))
		}
	case sashStole:
		// 목에서 앞으로 늘어진 두 줄(영대·숄)
		for _, a0 := range []float64{-0.35, 0.35} {
			band(c2, 8, func(u float64) (float64, float64) { return 0.97 - u*0.55, a0 * (1 - u*0.3) }, 0, 1.06)
			for i := 0; i < 8; i++ {
				t1, t2 := 0.97-float64(i)*0.07, 0.97-float64(i+1)*0.07
				m.Face(c2, surf(t1, a0-0.12, 1.06), surf(t1, a0+0.12, 1.06), surf(t2, a0+0.12, 1.06), surf(t2, a0-0.12, 1.06))
			}
		}
	case sashCrossChest:
		// 가슴 한가운데 큰 검은 십자
		for i := 0; i < 3; i++ {
			t1, t2 := 0.9-float64(i)*0.08, 0.9-float64(i+1)*0.08
			m.Face(c2, surf(t1, -0.12, 1.06), surf(t1, 0.12, 1.06), surf(t2, 0.12, 1.06), surf(t2, -0.12, 1.06))
		}
		band(c2, 8, func(u float64) (float64, float64) { return 0.83, -0.55 + 1.1*u }, 0.03, 1.06)
	case sashHem:
		// 단과 목둘레의 색 띠
		for i := 0; i < 16; i++ {
			a1, a2 := float64(i)/16*2*math.Pi, float64(i+1)/16*2*math.Pi
			tb := t0 + 0.02
			m.Face(c2, surf(tb, a1, 1.05), surf(tb, a2, 1.05), surf(tb+0.07, a2, 1.05), surf(tb+0.07, a1, 1.05))
			if !d.bare {
				m.Face(c2, surf(0.93, a1, 1.06), surf(0.93, a2, 1.06), surf(0.98, a2, 1.04), surf(0.98, a1, 1.04))
			}
		}
	case sashAmulets:
		// 부적 주머니·은 장식: 가슴과 배에 작은 네모
		for i := 0; i < 14; i++ {
			t := 0.72 + 0.2*float64(i%4)/3
			a := -0.9 + 1.8*float64(i)/13
			p := surf(t, a, 1.07)
			w := 0.011 * s
			m.Face(c2, p.Add(v3(0, -w, w)), p.Add(v3(0, w, w)), p.Add(v3(0, w, -w)), p.Add(v3(0, -w, -w)))
		}
	case sashRibbons:
		// 샤먼 옷: 어깨와 허리에 늘어진 색 끈
		cols := []RGB{hexc(0xc83a2a), hexc(0x2a6ac8), hexc(0xf0d040), hexc(0xf0ece0), hexc(0x3a8a3a)}
		for i := 0; i < 12; i++ {
			a := float64(i)/12*2*math.Pi + 0.2
			t := 0.62
			p := surf(t, a, 1.06)
			q := surf(t-0.3-0.05*float64(i%3), a, 1.1)
			sd := v3(-math.Sin(a)*0.008*s, math.Cos(a)*0.008*s, 0)
			m.Face(cols[i%len(cols)], p.Sub(sd), p.Add(sd), q.Add(sd), q.Sub(sd))
		}
	case sashFish:
		// 물고기 비늘 망토: 등 뒤로 늘어진 비늘 무늬
		for i := 0; i < 9; i++ {
			for j := -2; j <= 2; j++ {
				t := 0.92 - float64(i)*0.09
				a := math.Pi + float64(j)*0.3
				p := surf(t, a, 1.08)
				m.Face(c2.Scale(0.85+0.1*float64((i+j)&1)), surf(t+0.03, a-0.15, 1.08), surf(t+0.03, a+0.15, 1.08), p.Add(v3(0, 0, -0.03*s)))
			}
		}
	}
	// 가슴 십자가(금·나무)
	if d.cross != (RGB{}) {
		p := surf(0.84, 0, 1.08)
		cw, ch := 0.008*s, 0.03*s
		m.Face(d.cross, p.Add(v3(0, -cw/2, ch/2)), p.Add(v3(0, cw/2, ch/2)), p.Add(v3(0, cw/2, -ch/2)), p.Add(v3(0, -cw/2, -ch/2)))
		m.Face(d.cross, p.Add(v3(0, -ch/3, ch/5)), p.Add(v3(0, ch/3, ch/5)), p.Add(v3(0, ch/3, ch/5-cw)), p.Add(v3(0, -ch/3, ch/5-cw)))
		band(d.cross.Scale(0.8), 8, func(u float64) (float64, float64) { return 0.86 + u*0.12, 0.5 * (1 - u) }, 0, 1.06)
		band(d.cross.Scale(0.8), 8, func(u float64) (float64, float64) { return 0.86 + u*0.12, -0.5 * (1 - u) }, 0, 1.06)
	}
	if d.bead {
		// 목에 건 염주·묵주(가슴 위 반원)
		for i := 0; i < 11; i++ {
			a := -1.0 + 2.0*float64(i)/10
			t := 0.88 + 0.08*math.Abs(a)
			p := surf(t, a, 1.09)
			m.Sphere(p.X, p.Y, p.Z, 0.0055*s, 4, hexc(0x4a2a1a))
		}
	}
}

// clergyHair: 머리 모양과 수염(정밀 모형)
func clergyHair(m *Mesh, d clergyDef, head V3, s float64, hair RGB) {
	if d.hairC != (RGB{}) {
		hair = d.hairC
	}
	switch d.hair {
	case hrTonsure:
		hairMesh(m, head, s, hair.Mix(hexc(0x6a5a4a), 0.4), 0.02, -0.044, 0.78, false)
	case hrCeltic:
		hairMesh(m, head, s, hair.Mix(hexc(0x6a5a4a), 0.3), 0.055, -0.05, 1, true) // 앞머리를 귀에서 귀까지 밀었다
	case hrShort:
		hairMesh(m, head, s, hair, 0.026, -0.046, 1, false)
	case hrLong:
		hairMesh(m, head, s, hair, 0.026, -0.05, 1, true)
	case hrKnot:
		hairMesh(m, head, s, hair, 0.028, -0.05, 1, true)
		m.SetMat(MatFur)
		k := headPt(head, s, 0.97, math.Pi, 1.05)
		m.Ellipsoid(k.Add(v3(0.004*s, 0, 0.002*s)), k.Add(v3(0, 0, 0.038*s)), 0.022*s, 8, hair)
	case hrTopKnot:
		// 앞머리를 밀고 뒤통수에 상투(쿠두미)
		hairMesh(m, head, s, hair, 0.06, -0.048, 1, false)
		m.SetMat(MatFur)
		k := headPt(head, s, 0.6, math.Pi, 1.1)
		m.Sphere(k.X-0.01*s, k.Y, k.Z, 0.018*s, 7, hair)
	}
	if d.beard > 0 {
		beardMesh(m, head, s, hair.Scale(0.9), d.beard >= 2)
	}
}

// clergyHat: 종교인의 모자·관·두건
func clergyHat(m *Mesh, d clergyDef, head V3, s float64, pc RGB) {
	m.Begin(1)
	m.SetMat(MatCloth)
	c, c2 := d.hatC, d.hatC2
	if c == (RGB{}) {
		c = d.robe
	}
	if c2 == (RGB{}) {
		c2 = c.Scale(0.85)
	}
	up := v3(0, 0, 1)
	fwd := v3(1, 0, 0)
	hb := func(z float64) V3 { return head.Add(v3(-0.006*s, 0, z*s)) }
	veil := func(top float64, col RGB) {
		// 모자 뒤에서 어깨로 늘어진 너울
		m.Surf(6, 5, func(u, v float64) V3 {
			y := (u*2 - 1) * (0.05 + 0.015*v) * s
			return head.Add(v3((-0.05-0.03*v)*s-math.Abs(y)*0.3, y, (top-0.2*v)*s))
		}, col, false)
	}
	switch d.hat {
	case hatKalim, hatKalimVeil:
		// 정교회 칼리마프키온: 위로 조금 넓어지는 검은 원통
		m.Loft(hb(0.035), up, fwd, 0.08*s, []ring{{0, 0.05 * s, 0.045 * s, 0, 0, 0}, {1, 0.056 * s, 0.05 * s, 0, 0, 0}}, 18, 0, c, true)
		m.Lathe(head.X-0.006*s, head.Y, head.Z+0.112*s, 0.006*s, [][2]float64{{0, 0.059 * s}, {1, 0.059 * s}}, 18, c.Scale(1.15), true)
		if d.hat == hatKalimVeil {
			veil(0.115, c.Scale(0.9))
		}
	case hatKukol:
		// 대 스키마의 뾰족 두건과 흰 십자가 수
		m.Loft(head.Add(v3(-0.008*s, 0, -0.06*s)), v3(-0.08, 0, 1), fwd, 0.22*s, []ring{{0, 0.07 * s, 0.068 * s, 0, 0, 0.02}, {0.35, 0.062 * s, 0.058 * s, 0, 0, 0}, {0.6, 0.058 * s, 0.052 * s, 0, 0, 0}, {0.85, 0.03 * s, 0.026 * s, 0, 0, 0}, {1, 0, 0, -0.01 * s, 0, 0}}, 18, 4, c, false)
		for _, a := range []float64{math.Pi / 2, -math.Pi / 2, math.Pi} {
			p := head.Add(v3(math.Cos(a)*0.068*s, math.Sin(a)*0.064*s, 0.04*s))
			n := v3(-math.Sin(a), math.Cos(a), 0).Mul(0.012 * s)
			m.Face(c2, p.Sub(n.Mul(0.25)).Add(v3(0, 0, 0.018*s)), p.Add(n.Mul(0.25)).Add(v3(0, 0, 0.018*s)), p.Add(n.Mul(0.25)).Add(v3(0, 0, -0.018*s)), p.Sub(n.Mul(0.25)).Add(v3(0, 0, -0.018*s)))
			m.Face(c2, p.Sub(n).Add(v3(0, 0, 0.005*s)), p.Add(n).Add(v3(0, 0, 0.005*s)), p.Add(n), p.Sub(n))
		}
	case hatVeghar:
		// 아르메니아 베가르: 머리를 덮고 위로 솟은 뾰족 두건
		m.Loft(head.Add(v3(-0.006*s, 0, -0.03*s)), up, fwd, 0.21*s, []ring{{0, 0.064 * s, 0.06 * s, 0, 0, 0}, {0.4, 0.06 * s, 0.054 * s, 0, 0, 0}, {0.7, 0.04 * s, 0.034 * s, -0.004 * s, 0, 0}, {1, 0, 0, -0.008 * s, 0, 0}}, 18, 0, c, false)
		veil(0.05, c.Scale(0.9))
	case hatTurban, hatTurbanTall:
		z0, h := 0.02, 0.07
		if d.hat == hatTurbanTall {
			// 붉은 모자 위로 솟고 아래를 흰 터번이 감는다
			m.Loft(hb(0.03), up, fwd, 0.13*s, []ring{{0, 0.046 * s, 0.042 * s, 0, 0, 0}, {1, 0.04 * s, 0.036 * s, 0, 0, 0}}, 16, 0, c2, true)
			h = 0.06
		}
		m.Loft(hb(z0), up, fwd, h*s, []ring{{0, 0.056 * s, 0.05 * s, 0, 0, 0.012}, {0.35, 0.068 * s, 0.062 * s, 0, 0, 0.016}, {0.75, 0.064 * s, 0.058 * s, 0, 0, 0.012}, {1, 0.036 * s, 0.032 * s, 0, 0, 0}}, 20, 7, c, d.hat == hatTurban)
		if d.hat == hatTurban && c2 != c {
			m.Sphere(head.X-0.006*s, head.Y, head.Z+(z0+h)*s, 0.032*s, 8, c2)
		}
	case hatSkull:
		m.Loft(hb(0.035), up, fwd, 0.035*s, []ring{{0, 0.05 * s, 0.045 * s, 0, 0, 0}, {1, 0.048 * s, 0.043 * s, 0, 0, 0}}, 16, 0, c, true)
	case hatEboshi:
		// 에보시: 뒤로 살짝 누운 높은 검은 관
		m.Loft(hb(0.03), v3(-0.3, 0, 1), fwd, 0.13*s, []ring{{0, 0.048 * s, 0.042 * s, 0, 0, 0}, {0.5, 0.046 * s, 0.03 * s, 0, 0, 0}, {1, 0.04 * s, 0.014 * s, -0.004 * s, 0, 0}}, 14, 0, c, true)
	case hatWreath, hatDiadem:
		// 나뭇잎 관(올리브·월계수·참나무) 또는 금 머리띠
		if d.hat == hatDiadem {
			m.SetMat(MatMetal)
			m.Loft(hb(0.02), up, fwd, 0.014*s, []ring{{0, 0.052 * s, 0.047 * s, 0, 0, 0}, {1, 0.053 * s, 0.048 * s, 0, 0, 0}}, 18, 0, c, false)
			break
		}
		for i := 0; i < 14; i++ {
			a := float64(i) / 14 * 2 * math.Pi
			p := head.Add(v3(-0.006*s+math.Cos(a)*0.052*s, math.Sin(a)*0.047*s, 0.026*s))
			q := p.Add(v3(math.Cos(a+1.2)*0.016*s, math.Sin(a+1.2)*0.016*s, 0.008*s))
			m.Ellipsoid(p, q, 0.006*s, 5, c.Scale(0.9+0.15*float64(i%2)))
		}
	case hatFox:
		// 트라키아 여우 가죽 모자: 둥근 정수리, 귀 덮개, 뒤로 늘어진 꼬리
		m.SetMat(MatFur)
		m.Loft(hb(0.0), up, fwd, 0.1*s, []ring{{0, 0.058 * s, 0.053 * s, 0, 0, 0}, {0.6, 0.056 * s, 0.05 * s, 0.004 * s, 0, 0}, {0.9, 0.034 * s, 0.03 * s, 0.012 * s, 0, 0}, {1, 0.008 * s, 0.008 * s, 0.018 * s, 0, 0}}, 16, 0, c, false)
		for _, y := range []float64{-1, 1} {
			p := head.Add(v3(-0.004*s, y*0.05*s, -0.005*s))
			m.Ellipsoid(p, p.Add(v3(0.01*s, y*0.004*s, -0.07*s)), 0.012*s, 6, c.Scale(0.92))
		}
		t := head.Add(v3(-0.06*s, 0, 0.02*s))
		m.Ellipsoid(t, t.Add(v3(-0.03*s, 0, -0.12*s)), 0.016*s, 6, c.Scale(1.05))
	case hatModius:
		// 팔미라 사제의 높은 원통 모자와 잎 관
		m.Loft(hb(0.03), up, fwd, 0.1*s, []ring{{0, 0.05 * s, 0.045 * s, 0, 0, 0}, {1, 0.054 * s, 0.049 * s, 0, 0, 0}}, 18, 0, c, true)
		m.Lathe(head.X-0.006*s, head.Y, head.Z+0.06*s, 0.016*s, [][2]float64{{0, 0.056 * s}, {1, 0.056 * s}}, 18, c2, false)
	case hatCone:
		m.Loft(hb(0.025), up, fwd, 0.14*s, []ring{{0, 0.052 * s, 0.047 * s, 0, 0, 0}, {0.5, 0.042 * s, 0.038 * s, -0.004 * s, 0, 0}, {0.9, 0.016 * s, 0.014 * s, -0.008 * s, 0, 0}, {1, 0.004 * s, 0.004 * s, -0.009 * s, 0, 0}}, 16, 0, c, false)
		if c2 != c.Scale(0.85) {
			m.SetMat(MatFlat)
			for i := 0; i < 10; i++ {
				a := float64(i) / 10 * 2 * math.Pi
				p := head.Add(v3(-0.006*s+math.Cos(a)*0.053*s, math.Sin(a)*0.048*s, 0.03*s))
				m.Sphere(p.X, p.Y, p.Z, 0.005*s, 4, c2) // 개오지 조개
			}
		}
	case hatMagi:
		// 마기: 머리와 턱을 감싼 바실릭 두건, 입을 가린 파담
		m.Loft(head.Add(v3(-0.008*s, 0, -0.07*s)), v3(-0.12, 0, 1), fwd, 0.19*s, []ring{{0, 0.06 * s, 0.058 * s, 0, 0, 0.02}, {0.45, 0.064 * s, 0.058 * s, 0, 0, 0}, {0.8, 0.044 * s, 0.04 * s, 0, 0, 0}, {1, 0.012 * s, 0.012 * s, 0.02 * s, 0, 0}}, 18, 4, c, false)
		m.SetMat(MatFlat)
		z0, z1 := -0.05, -0.012
		pa := func(y, z float64) V3 { return head.Add(v3((headSurfX(z, y)+0.012)*s, y*s, z*s)) }
		m.Face(c.Scale(1.04), pa(-0.03, z1), pa(0.03, z1), pa(0.026, z0), pa(-0.026, z0))
	case hatFeather:
		// 깃털 관: 머리띠와 위·뒤로 퍼진 깃털
		m.SetMat(MatFlat)
		m.Loft(hb(0.012), up, fwd, 0.014*s, []ring{{0, 0.054 * s, 0.049 * s, 0, 0, 0}, {1, 0.054 * s, 0.049 * s, 0, 0, 0}}, 16, 0, c, false)
		n := 11
		for i := 0; i < n; i++ {
			a := math.Pi*0.35 + float64(i)/float64(n-1)*math.Pi*1.3
			p := head.Add(v3(-0.006*s+math.Cos(a)*0.05*s, math.Sin(a)*0.045*s, 0.02*s))
			tip := p.Add(v3(math.Cos(a)*0.03*s, math.Sin(a)*0.03*s, (0.09+0.02*float64(i%3))*s))
			sd := v3(-math.Sin(a)*0.008*s, math.Cos(a)*0.008*s, 0)
			col := ternRGB(i%2 == 0, c2, hexc(0xc83a24))
			if d.hatC2 == (RGB{}) {
				col = hexc(0xe8e0d0)
			}
			m.Face(col, p.Sub(sd.Mul(0.5)), p.Add(sd.Mul(0.5)), tip.Add(sd), tip.Sub(sd))
		}
	case hatFringe:
		// 몽골 샤먼: 털 모자, 눈을 가린 술, 위로 꽂은 깃털
		m.SetMat(MatFur)
		m.Loft(hb(0.015), up, fwd, 0.065*s, []ring{{0, 0.058 * s, 0.052 * s, 0, 0, 0}, {0.7, 0.054 * s, 0.048 * s, 0, 0, 0}, {1, 0.02 * s, 0.018 * s, 0, 0, 0}}, 16, 0, c, false)
		m.SetMat(MatFlat)
		for i := 0; i < 9; i++ {
			y := (float64(i)/8*2 - 1) * 0.04 * s
			p := head.Add(v3((headSurfX(0.02, y/s)+0.008)*s, y, 0.02*s))
			m.Rod(p, p.Add(v3(0.004*s, 0, -0.045*s)), 0.0025*s, 0.002*s, 3, c2)
		}
		for _, y := range []float64{-0.02, 0.02} {
			p := head.Add(v3(-0.01*s, y*s, 0.075*s))
			m.Face(hexc(0xe8e0d0), p, p.Add(v3(-0.01*s, y*0.4*s, 0.09*s)), p.Add(v3(-0.02*s, y*0.4*s, 0.085*s)))
		}
	case hatAntler:
		// 퉁구스 샤먼: 쇠 머리띠와 사슴뿔
		m.SetMat(MatMetal)
		m.Loft(hb(0.02), up, fwd, 0.015*s, []ring{{0, 0.054 * s, 0.049 * s, 0, 0, 0}, {1, 0.054 * s, 0.049 * s, 0, 0, 0}}, 16, 0, hexc(0x8a7a5a), false)
		m.SetMat(MatBark)
		for _, y := range []float64{-1, 1} {
			b := head.Add(v3(-0.004*s, y*0.03*s, 0.06*s))
			t := b.Add(v3(-0.02*s, y*0.04*s, 0.1*s))
			m.Rod(b, t, 0.006*s, 0.003*s, 4, c)
			for k := 1; k <= 2; k++ {
				q := lerp3(b, t, 0.35*float64(k))
				m.Rod(q, q.Add(v3(0.025*s, y*0.008*s, 0.035*s)), 0.004*s, 0.002*s, 3, c)
			}
		}
		// 앞에 늘어진 술
		m.SetMat(MatFlat)
		for i := 0; i < 7; i++ {
			y := (float64(i)/6*2 - 1) * 0.035 * s
			p := head.Add(v3((headSurfX(0.025, y/s)+0.006)*s, y, 0.025*s))
			m.Rod(p, p.Add(v3(0.003*s, 0, -0.04*s)), 0.002*s, 0.002*s, 3, hexc(0x3a2a1a))
		}
	case hatLotus:
		// 도사: 정수리 상투와 작은 관, 비녀
		m.SetMat(MatFur)
		hairMesh(m, head, s, hexc(0x1a1612), 0.03, -0.046, 1, false)
		top := head.Add(v3(-0.01*s, 0, 0.062*s))
		m.Sphere(top.X, top.Y, top.Z+0.012*s, 0.02*s, 8, hexc(0x1a1612))
		m.SetMat(MatMetal)
		m.Lathe(top.X, top.Y, top.Z+0.004*s, 0.03*s, [][2]float64{{0, 0.016 * s}, {0.5, 0.024 * s}, {1, 0.02 * s}}, 10, hexc(0x2a2a2a), false)
		m.Rod(top.Add(v3(0, -0.04*s, 0.02*s)), top.Add(v3(0, 0.04*s, 0.02*s)), 0.003*s, 0.003*s, 4, hexc(0xd8c070))
	case hatHood:
		// 머리를 덮은 두건(얼굴은 열림): 부르누스·토가·노르드 두건
		m.Surf(12, 6, func(u, v float64) V3 {
			a := 0.85 + u*(2*math.Pi-1.7)
			t := 0.15 + 0.85*v
			p := headPt(head, s, t, a, 1.22)
			if v > 0.92 {
				p = p.Add(v3(-0.012*s, 0, 0.012*s))
			}
			return p
		}, c, false)
		m.Loft(head.Add(v3(-0.01*s, 0, -0.075*s)), up, fwd, 0.06*s, []ring{{0, 0.075 * s, 0.085 * s, 0, 0, 0.02}, {1, 0.058 * s, 0.062 * s, 0, 0, 0}}, 18, 5, c.Scale(0.95), false)
	case hatHeadband:
		// 잉카 사제: 여러 빛깔 머리띠(야우투)와 깃털 두 개
		m.SetMat(MatFlat)
		m.Loft(hb(0.012), up, fwd, 0.016*s, []ring{{0, 0.054 * s, 0.049 * s, 0, 0, 0}, {1, 0.054 * s, 0.049 * s, 0, 0, 0}}, 16, 0, c, false)
		for _, y := range []float64{-0.012, 0.012} {
			p := head.Add(v3(0.03*s, y*s, 0.05*s))
			m.Face(hexc(0xf0e8d0), p, p.Add(v3(-0.01*s, y*0.3*s, 0.08*s)), p.Add(v3(-0.02*s, y*0.3*s, 0.075*s)))
		}
	case hatMayaTall:
		// 마야 사제: 높은 틀 관과 뒤로 휘어진 초록 깃털
		m.Loft(hb(0.02), up, fwd, 0.08*s, []ring{{0, 0.054 * s, 0.049 * s, 0, 0, 0}, {1, 0.06 * s, 0.054 * s, 0.006 * s, 0, 0}}, 16, 0, hexc(0xe8dcc0), true)
		for i := 0; i < 7; i++ {
			y := (float64(i)/6*2 - 1) * 0.04 * s
			p := head.Add(v3(-0.01*s, y, 0.1*s))
			m.Face(c.Scale(0.9+0.15*float64(i%2)), p, p.Add(v3(0.0, 0.004*s, 0)), p.Add(v3(-0.13*s, y*0.6, -0.02*s)), p.Add(v3(-0.06*s, y*0.3, 0.07*s)))
		}
	case hatScarf:
		// 마치: 머리에 두른 푸른 수건과 은 머리띠
		m.Surf(12, 5, func(u, v float64) V3 {
			a := 0.9 + u*(2*math.Pi-1.8)
			return headPt(head, s, 0.3+0.7*v, a, 1.12)
		}, c, false)
		m.SetMat(MatMetal)
		m.Loft(hb(0.03), up, fwd, 0.01*s, []ring{{0, 0.055 * s, 0.05 * s, 0, 0, 0}, {1, 0.055 * s, 0.05 * s, 0, 0, 0}}, 16, 0, c2, false)
		for i := 0; i < 5; i++ {
			y := (float64(i)/4*2 - 1) * 0.03
			p := head.Add(v3((headSurfX(0.025, y)+0.008)*s, y*s, 0.022*s))
			m.Sphere(p.X, p.Y, p.Z, 0.005*s, 4, c2)
		}
	case hatMitre:
		// 주교관: 앞뒤가 뾰족한 흰 관, 금 띠, 뒤로 늘어진 두 자락
		m.Loft(hb(0.03), up, v3(0, 1, 0), 0.13*s, []ring{{0, 0.046 * s, 0.052 * s, 0, 0, 0}, {0.6, 0.044 * s, 0.03 * s, 0, 0, 0}, {1, 0.04 * s, 0.002 * s, 0, 0, 0}}, 14, 0, c, false)
		m.SetMat(MatFlat)
		p := head.Add(v3(0.042*s, 0, 0.03*s))
		m.Face(c2, p.Add(v3(0, -0.006*s, 0)), p.Add(v3(0, 0.006*s, 0)), p.Add(v3(-0.012*s, 0.004*s, 0.12*s)), p.Add(v3(-0.012*s, -0.004*s, 0.12*s)))
		for _, y := range []float64{-0.02, 0.02} {
			q := head.Add(v3(-0.05*s, y*s, 0.03*s))
			m.Face(c2, q, q.Add(v3(0, 0.01*s, 0)), q.Add(v3(-0.01*s, 0.01*s, -0.12*s)), q.Add(v3(-0.01*s, 0, -0.12*s)))
		}
	case hatFish:
		// 압칼루: 머리 위 물고기 머리, 입이 위를 향한다
		m.SetMat(MatCloth)
		m.Ellipsoid(head.Add(v3(-0.01*s, 0, 0.02*s)), head.Add(v3(0.0, 0, 0.13*s)), 0.05*s, 12, c)
		mo := head.Add(v3(0.0, 0, 0.13*s))
		m.Face(hexc(0x2a2a2a), mo.Add(v3(0.012*s, -0.01*s, -0.004*s)), mo.Add(v3(0.012*s, 0.01*s, -0.004*s)), mo.Add(v3(0.004*s, 0, 0.008*s)))
		for _, y := range []float64{-1, 1} {
			e := head.Add(v3(0.04*s, y*0.03*s, 0.095*s))
			m.Sphere(e.X, e.Y, e.Z, 0.006*s, 4, hexc(0x1a1a1a))
		}
		veil(0.06, c.Scale(0.9))
	case hatCap:
		// 둥근 모자(히타이트 사제·아시리아 폴로스)
		m.Loft(hb(0.025), up, fwd, 0.07*s, []ring{{0, 0.052 * s, 0.047 * s, 0, 0, 0}, {0.8, 0.05 * s, 0.045 * s, 0, 0, 0}, {1, 0.03 * s, 0.028 * s, 0, 0, 0}}, 16, 0, c, true)
	case hatFur:
		m.SetMat(MatFur)
		m.Loft(hb(0.0), up, fwd, 0.09*s, []ring{{0, 0.066 * s, 0.06 * s, 0, 0, 0.02}, {0.3, 0.064 * s, 0.058 * s, 0, 0, 0.02}, {0.45, 0.05 * s, 0.045 * s, 0, 0, 0}, {1, 0.012 * s, 0.012 * s, 0, 0, 0}}, 16, 6, c, false)
	}
	m.SetMat(MatFlat)
}

// clergyItem: 종교인의 지물(오른손 hand, 왼손 handL)
func clergyItem(m *Mesh, d clergyDef, hand, handL V3, s float64, rest bool, gz float64, pc RGB) {
	wood := hexc(0x6a4a2a)
	gold := hexc(0xd8b040)
	bronze := hexc(0xa8783a)
	white := hexc(0xf0ece0)
	staff := func(top float64, c RGB) V3 {
		m.SetMat(MatPlank)
		bot := hand.Add(v3(0, 0, -0.3*s))
		if rest && hand.Z-gz > 0.3*s {
			bot.Z = gz
		}
		t := hand.Add(v3(0.01*s, 0, top*s))
		m.Rod(bot, t, 0.011*s, 0.01*s, 5, c)
		return t
	}
	m.Begin(1)
	switch d.item {
	case itCross:
		t := staff(0.22, wood)
		m.SetMat(MatMetal)
		m.Rod(t.Add(v3(0, -0.03*s, 0)), t.Add(v3(0, 0.03*s, 0)), 0.006*s, 0.006*s, 4, gold)
		m.Rod(t, t.Add(v3(0, 0, 0.05*s)), 0.006*s, 0.006*s, 4, gold)
	case itCrozier:
		// 목자 지팡이: 위가 둥글게 말린 금 갈고리
		t := staff(0.26, wood)
		m.SetMat(MatMetal)
		p := t
		for i := 0; i < 8; i++ {
			a := float64(i+1) / 8 * math.Pi * 1.4
			q := t.Add(v3((0.03-0.03*math.Cos(a))*s, 0, 0.03*math.Sin(a)*s+0.01*s))
			m.Rod(p, q, 0.007*s, 0.007*s, 4, gold)
			p = q
		}
	case itCelticCross:
		t := staff(0.2, wood)
		m.SetMat(MatPlank)
		m.Rod(t.Add(v3(0, -0.035*s, 0.02*s)), t.Add(v3(0, 0.035*s, 0.02*s)), 0.006*s, 0.006*s, 4, wood.Scale(1.2))
		m.Rod(t, t.Add(v3(0, 0, 0.07*s)), 0.006*s, 0.006*s, 4, wood.Scale(1.2))
		m.LatheAxis(t.Add(v3(-0.003*s, 0, 0.02*s)), v3(1, 0, 0), 0.006*s, [][2]float64{{0, 0.022 * s}, {1, 0.022 * s}}, 12, wood.Scale(1.2), false)
	case itTau, itNinoCross:
		// 정교회 주교 지팡이(파테리차): T자 위에 두 뱀 머리 / 성 니노 십자가: 팔이 처진 포도 덩굴 십자
		t := staff(0.24, hexc(0x2a1e16))
		m.SetMat(MatMetal)
		if d.item == itNinoCross {
			m.Rod(t, t.Add(v3(0, 0, 0.06*s)), 0.006*s, 0.006*s, 4, gold)
			for _, y := range []float64{-1, 1} {
				m.Rod(t.Add(v3(0, 0, 0.035*s)), t.Add(v3(0, y*0.03*s, 0.02*s)), 0.006*s, 0.006*s, 4, gold)
			}
			break
		}
		for _, y := range []float64{-1, 1} {
			q := t.Add(v3(0, y*0.03*s, 0.01*s))
			m.Rod(t, q, 0.007*s, 0.007*s, 4, gold)
			m.Rod(q, q.Add(v3(0.004*s, -y*0.012*s, 0.025*s)), 0.007*s, 0.004*s, 4, gold)
		}
		m.Sphere(t.X, t.Y, t.Z+0.02*s, 0.012*s, 6, gold)
	case itKhakkhara:
		// 석장: 꼭대기 쇠고리에 고리 여섯
		t := staff(0.26, hexc(0x5a3a1e))
		m.SetMat(MatMetal)
		m.LatheAxis(t.Add(v3(0, -0.003*s, 0.035*s)), v3(0, 1, 0), 0.006*s, [][2]float64{{0, 0.035 * s}, {1, 0.035 * s}}, 14, bronze, false)
		for i := 0; i < 6; i++ {
			a := float64(i) / 6 * 2 * math.Pi
			p := t.Add(v3(math.Cos(a)*0.03*s, 0.004*s*float64(i%2*2-1), 0.035*s+math.Sin(a)*0.03*s))
			m.LatheAxis(p, v3(0, 1, 0), 0.003*s, [][2]float64{{0, 0.009 * s}, {1, 0.009 * s}}, 8, gold, false)
		}
	case itPlain:
		staff(0.24, wood)
	case itBeads, itBook, itBowl, itChalice, itPoporo, itJar, itPhiale, itLamp, itShell, itKultrun:
		// 한 손 지물: 오른손엔 짧은 지팡이 대신 염주를 늘어뜨리고, 왼손에 든다
		m.SetMat(MatFlat)
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			p := hand.Add(v3(0.01*s+math.Sin(a)*0.012*s, 0, -0.035*s-0.035*s*(1-math.Cos(a))/2))
			m.Sphere(p.X, p.Y, p.Z, 0.005*s, 4, hexc(0x5a3a22))
		}
		h := handL.Add(v3(0.02*s, 0, 0.01*s))
		switch d.item {
		case itBook:
			m.SetMat(MatPlank)
			m.Box(h.X-0.025*s, h.Y-0.03*s, h.Z, h.X+0.025*s, h.Y+0.03*s, h.Z+0.016*s, hexc(0x6a2a1e), hexc(0xe8dcc0))
		case itBowl:
			m.SetMat(MatMetal)
			m.Lathe(h.X, h.Y, h.Z, 0.03*s, [][2]float64{{0, 0.012 * s}, {0.4, 0.03 * s}, {1, 0.034 * s}}, 12, hexc(0x2a2420), false)
		case itChalice:
			m.SetMat(MatMetal)
			m.Lathe(h.X, h.Y, h.Z, 0.065*s, [][2]float64{{0, 0.02 * s}, {0.15, 0.006 * s}, {0.55, 0.005 * s}, {0.6, 0.012 * s}, {1, 0.024 * s}}, 12, gold, false)
		case itPoporo:
			m.SetMat(MatMetal)
			m.Ellipsoid(h, h.Add(v3(0, 0, 0.05*s)), 0.02*s, 10, gold)
			m.Rod(h.Add(v3(0, 0, 0.05*s)), h.Add(v3(0.01*s, 0, 0.1*s)), 0.003*s, 0.003*s, 4, gold)
		case itJar:
			m.SetMat(MatPlank)
			m.Lathe(h.X, h.Y, h.Z-0.02*s, 0.075*s, [][2]float64{{0, 0.012 * s}, {0.3, 0.026 * s}, {0.75, 0.02 * s}, {0.85, 0.01 * s}, {1, 0.014 * s}}, 12, hexc(0xb8784a), false)
		case itPhiale:
			m.SetMat(MatMetal)
			m.Lathe(h.X, h.Y, h.Z+0.02*s, 0.012*s, [][2]float64{{0, 0.015 * s}, {1, 0.04 * s}}, 14, gold, false)
		case itLamp:
			m.SetMat(MatMetal)
			m.Lathe(h.X, h.Y, h.Z, 0.02*s, [][2]float64{{0, 0.02 * s}, {1, 0.03 * s}}, 12, bronze, false)
			m.SetMat(MatFlat)
			m.Glow(hexc(0xffb040), h.Add(v3(-0.008*s, 0, 0.02*s)), h.Add(v3(0.008*s, 0, 0.02*s)), h.Add(v3(0, 0, 0.05*s)))
		case itShell:
			m.SetMat(MatPlank)
			m.Ellipsoid(h.Add(v3(-0.03*s, 0, 0.01*s)), h.Add(v3(0.03*s, 0, 0.01*s)), 0.03*s, 10, hexc(0xc8b088))
		case itKultrun:
			// 쿨트룬: 왼손에 든 얕은 그릇 북(네 갈래 무늬)
			m.SetMat(MatPlank)
			m.LatheAxis(h.Add(v3(0.0, 0, 0)), v3(0.3, 0, 1), 0.03*s, [][2]float64{{0, 0.01 * s}, {1, 0.055 * s}}, 14, hexc(0x8a5a2a), true)
			top := h.Add(v3(0.3*0.03*s, 0, 0.03*s))
			m.SetMat(MatFlat)
			m.Face(hexc(0x2a3a8a), top.Add(v3(0, -0.05*s, 0.002*s)), top.Add(v3(0, 0.05*s, 0.002*s)), top.Add(v3(0, 0.05*s, 0.008*s)), top.Add(v3(0, -0.05*s, 0.008*s)))
		}
	case itDrum, itMirrorDrum:
		// 샤먼 북: 왼손에 큰 테 북, 오른손에 북채
		m.SetMat(MatPlank)
		c := handL.Add(v3(0.05*s, 0.0, 0.06*s))
		m.LatheAxis(c, v3(1, 0.2, 0.15), 0.025*s, [][2]float64{{0, 0.09 * s}, {1, 0.09 * s}}, 18, hexc(0xd8c090), true)
		m.SetMat(MatFlat)
		m.Rod(hand, hand.Add(v3(0.04*s, 0.0, 0.12*s)), 0.005*s, 0.005*s, 4, wood)
		m.Sphere(hand.X+0.04*s, hand.Y, hand.Z+0.12*s, 0.012*s, 5, hexc(0x8a5a3a))
		if d.item == itMirrorDrum {
			// 청동 거울 여럿(허리·가슴에 단다)
			m.SetMat(MatMetal)
			for _, o := range []V3{v3(0.07, 0, -0.03), v3(0.065, -0.04, -0.06), v3(0.065, 0.04, -0.06)} {
				p := handL.Add(v3(0, -0.06*s, 0.05*s)).Add(o.Mul(s))
				m.LatheAxis(p, v3(1, 0, 0), 0.004*s, [][2]float64{{0, 0.016 * s}, {1, 0.016 * s}}, 10, bronze, true)
			}
		}
	case itRattle:
		m.SetMat(MatPlank)
		m.Rod(hand, hand.Add(v3(0.02*s, 0, 0.09*s)), 0.005*s, 0.005*s, 4, wood)
		p := hand.Add(v3(0.025*s, 0, 0.12*s))
		m.Sphere(p.X, p.Y, p.Z, 0.028*s, 8, hexc(0x8a5a2a))
		m.SetMat(MatFlat)
		for _, y := range []float64{-1, 0, 1} {
			m.Face(ternRGB(y == 0, hexc(0xf0c020), hexc(0xd83a24)), p.Add(v3(0, y*0.008*s, 0.025*s)), p.Add(v3(0, y*0.008*s+0.006*s, 0.025*s)), p.Add(v3(-0.01*s, y*0.02*s, 0.07*s)))
		}
	case itCenserLadle, itCenserBowl:
		// 향로: 아즈텍은 긴 자루 국자 향로, 마야·페니키아는 손에 든 그릇. 향 연기
		m.SetMat(MatPlank)
		var bowl V3
		if d.item == itCenserLadle {
			bowl = hand.Add(v3(0.16*s, 0, 0.04*s))
			m.Rod(hand.Add(v3(-0.03*s, 0, -0.01*s)), bowl, 0.008*s, 0.008*s, 5, hexc(0xb8784a))
		} else {
			bowl = handL.Add(v3(0.03*s, 0, 0.02*s))
			staff(0.2, wood)
		}
		m.Lathe(bowl.X, bowl.Y, bowl.Z-0.02*s, 0.03*s, [][2]float64{{0, 0.012 * s}, {0.5, 0.028 * s}, {1, 0.03 * s}}, 12, hexc(0xb8784a), false)
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			p := bowl.Add(v3(-0.01*s*float64(i), 0, (0.03+0.035*float64(i))*s))
			m.Sphere(p.X, p.Y, p.Z, (0.012+0.006*float64(i))*s, 6, hexc(0xd8d4cc).Scale(1-0.06*float64(i)))
		}
	case itAnkh:
		// 앙크를 얹은 지팡이
		t := staff(0.22, hexc(0x3a2a1a))
		m.SetMat(MatMetal)
		m.Rod(t.Add(v3(0, -0.025*s, 0)), t.Add(v3(0, 0.025*s, 0)), 0.006*s, 0.006*s, 4, gold)
		m.LatheAxis(t.Add(v3(-0.003*s, 0, 0.03*s)), v3(1, 0, 0), 0.006*s, [][2]float64{{0, 0.016 * s}, {1, 0.016 * s}}, 10, gold, false)
	case itLituus:
		// 리투우스: 끝이 말린 짧은 지팡이(점술관·히타이트 왕-사제)
		m.SetMat(MatPlank)
		b := hand.Add(v3(0, 0, -0.05*s))
		t := hand.Add(v3(0.03*s, 0, 0.18*s))
		m.Rod(b, t, 0.008*s, 0.008*s, 5, wood)
		p := t
		for i := 0; i < 7; i++ {
			a := float64(i+1) / 7 * math.Pi * 1.5
			q := t.Add(v3((0.025-0.025*math.Cos(a))*s, 0, 0.025*math.Sin(a)*s))
			m.Rod(p, q, 0.007*s, 0.006*s, 4, wood)
			p = q
		}
	case itThyrsus:
		t := staff(0.24, hexc(0x8a7a3a))
		m.SetMat(MatBark)
		m.Ellipsoid(t, t.Add(v3(0, 0, 0.06*s)), 0.02*s, 8, hexc(0x7a5a2a))
		m.SetMat(MatFlat)
		for i := 0; i < 4; i++ {
			q := t.Add(v3(0, 0, -0.03*s*float64(i)))
			m.Face(hexc(0x3a6a2a), q, q.Add(v3(0.03*s, 0.01*s, 0.01*s)), q.Add(v3(0.01*s, 0.03*s, -0.01*s)))
		}
	case itLabrys:
		t := staff(0.24, wood)
		m.SetMat(MatMetal)
		for _, y := range []float64{-1, 1} {
			m.Face(bronze, t.Add(v3(0, 0, 0.0)), t.Add(v3(0, y*0.045*s, 0.03*s)), t.Add(v3(0, y*0.045*s, -0.03*s)))
			m.Face(bronze, t.Add(v3(0, 0, 0.0)), t.Add(v3(0, y*0.045*s, -0.03*s)), t.Add(v3(0, y*0.045*s, 0.03*s)))
		}
	case itGohei:
		// 고헤이: 짧은 나무 막대에 지그재그 흰 종이
		m.SetMat(MatPlank)
		t := hand.Add(v3(0.04*s, 0, 0.16*s))
		m.Rod(hand.Add(v3(-0.01*s, 0, -0.04*s)), t, 0.005*s, 0.005*s, 4, hexc(0xc8a878))
		m.SetMat(MatFlat)
		for _, y := range []float64{-1, 1} {
			p := t
			for k := 0; k < 4; k++ {
				q := p.Add(v3(0.004*s*float64(k%2*2-1), y*0.012*s, -0.03*s))
				m.Face(white, p, p.Add(v3(0, y*0.012*s, 0)), q.Add(v3(0, y*0.012*s, 0)), q)
				p = q.Add(v3(0, -y*0.012*s, 0))
			}
		}
	case itBarsom:
		// 바르솜: 가는 막대 다발
		m.SetMat(MatPlank)
		for i := 0; i < 6; i++ {
			o := v3(0, (float64(i)-2.5)*0.004*s, 0)
			m.Rod(hand.Add(o).Add(v3(0, 0, -0.04*s)), hand.Add(o).Add(v3(0.03*s, 0, 0.16*s)), 0.002*s, 0.002*s, 3, hexc(0x9a7a3a))
		}
	case itWhisk:
		// 불자·말총 채: 짧은 자루와 긴 털
		m.SetMat(MatPlank)
		t := hand.Add(v3(0.02*s, 0, 0.08*s))
		m.Rod(hand.Add(v3(0, 0, -0.03*s)), t, 0.006*s, 0.006*s, 4, hexc(0x5a3a1e))
		m.SetMat(MatFur)
		m.Ellipsoid(t, t.Add(v3(0.04*s, -0.02*s, -0.09*s)), 0.018*s, 6, hexc(0xe8e0d0))
	case itHandCross:
		// 에티오피아 행렬 십자가: 지팡이 위 격자 무늬 금속 십자
		t := staff(0.26, wood)
		m.SetMat(MatMetal)
		m.LatheAxis(t.Add(v3(-0.003*s, 0, 0.04*s)), v3(1, 0, 0), 0.006*s, [][2]float64{{0, 0.04 * s}, {1, 0.04 * s}}, 16, bronze, false)
		m.Rod(t, t.Add(v3(0, 0, 0.08*s)), 0.005*s, 0.005*s, 4, bronze)
		m.Rod(t.Add(v3(0, -0.04*s, 0.04*s)), t.Add(v3(0, 0.04*s, 0.04*s)), 0.005*s, 0.005*s, 4, bronze)
		for _, o := range [][2]float64{{0, 0.08}, {0, 0}, {-0.04, 0.04}, {0.04, 0.04}} {
			m.Sphere(t.X, t.Y+o[0]*s, t.Z+o[1]*s, 0.008*s, 5, bronze)
		}
	case itBells:
		// 팔주령: 여덟 갈래 청동 방울
		m.SetMat(MatMetal)
		c := hand.Add(v3(0.03*s, 0, 0.05*s))
		m.LatheAxis(c, v3(1, 0, 0), 0.006*s, [][2]float64{{0, 0.03 * s}, {1, 0.03 * s}}, 10, bronze, true)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			p := c.Add(v3(0, math.Cos(a)*0.045*s, math.Sin(a)*0.045*s))
			m.Sphere(p.X, p.Y, p.Z, 0.009*s, 5, bronze)
		}
	case itTrident:
		t := staff(0.28, wood)
		m.SetMat(MatMetal)
		m.Rod(t.Add(v3(0, -0.03*s, 0)), t.Add(v3(0, 0.03*s, 0)), 0.005*s, 0.005*s, 4, hexc(0xb8b8b8))
		for _, y := range []float64{-0.03, 0, 0.03} {
			m.Rod(t.Add(v3(0, y*s, 0)), t.Add(v3(0, y*s*1.1, 0.06*s)), 0.005*s, 0.002*s, 4, hexc(0xc8c8c8))
		}
		m.SetMat(MatFlat)
		m.Lathe(t.X, t.Y, t.Z-0.04*s, 0.02*s, [][2]float64{{0, 0.012 * s}, {1, 0.012 * s}}, 8, hexc(0xa8783a), true) // 다마루 북
	case itSunStaff:
		t := staff(0.26, wood)
		m.SetMat(MatMetal)
		m.LatheAxis(t.Add(v3(-0.003*s, 0, 0.035*s)), v3(1, 0, 0), 0.006*s, [][2]float64{{0, 0.035 * s}, {1, 0.035 * s}}, 16, gold, true)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			p := t.Add(v3(0, math.Cos(a)*0.035*s, 0.035*s+math.Sin(a)*0.035*s))
			m.Face(gold, p, p.Add(v3(0, math.Cos(a+0.2)*0.018*s, math.Sin(a+0.2)*0.018*s)), p.Add(v3(0, math.Cos(a-0.2)*0.018*s, math.Sin(a-0.2)*0.018*s)))
		}
	case itHorseStaff:
		// 말머리 지팡이(시베리아 샤먼)
		t := staff(0.24, wood)
		m.SetMat(MatPlank)
		m.Ellipsoid(t, t.Add(v3(0.05*s, 0, 0.02*s)), 0.012*s, 6, wood.Scale(1.2))
		m.Face(hexc(0x2a1a10), t.Add(v3(-0.005*s, 0, 0.015*s)), t.Add(v3(0.02*s, 0, 0.02*s)), t.Add(v3(0.0, 0, 0.04*s)))
	case itLadle:
		// 베다 제사 국자(스루크)
		m.SetMat(MatPlank)
		t := hand.Add(v3(0.06*s, 0, 0.14*s))
		m.Rod(hand.Add(v3(-0.02*s, 0, -0.04*s)), t, 0.005*s, 0.005*s, 4, hexc(0x9a6a3a))
		m.Ellipsoid(t, t.Add(v3(0.03*s, 0, 0.01*s)), 0.014*s, 6, hexc(0x9a6a3a))
	case itBucket:
		// 압칼루: 오른손 솔방울, 왼손 물통
		m.SetMat(MatBark)
		p := hand.Add(v3(0.03*s, 0, 0.05*s))
		m.Ellipsoid(p, p.Add(v3(0.02*s, 0, 0.04*s)), 0.016*s, 8, hexc(0x8a6a3a))
		m.SetMat(MatMetal)
		b := handL.Add(v3(0.01*s, 0, -0.04*s))
		m.Lathe(b.X, b.Y, b.Z, 0.04*s, [][2]float64{{0, 0.016 * s}, {1, 0.022 * s}}, 10, bronze, false)
		m.Rod(b.Add(v3(0, -0.02*s, 0.04*s)), handL, 0.002*s, 0.002*s, 3, bronze)
		m.Rod(b.Add(v3(0, 0.02*s, 0.04*s)), handL, 0.002*s, 0.002*s, 3, bronze)
	case itIronStaff:
		// 노르드 쇠 지팡이: 꼭대기에 쇠 바구니
		t := staff(0.26, hexc(0x4a3a2a))
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			a := float64(i) / 4 * 2 * math.Pi
			m.Rod(t, t.Add(v3(math.Cos(a)*0.02*s, math.Sin(a)*0.02*s, 0.04*s)), 0.003*s, 0.003*s, 3, hexc(0x5a5a5a))
		}
		m.Sphere(t.X, t.Y, t.Z+0.05*s, 0.008*s, 5, hexc(0x5a5a5a))
	case itKrivule:
		// 크리불레: 끝이 굽은 지팡이
		t := staff(0.22, wood)
		m.SetMat(MatPlank)
		q := t.Add(v3(0.04*s, 0, 0.03*s))
		m.Rod(t, q, 0.01*s, 0.008*s, 5, wood)
		m.Rod(q, q.Add(v3(0.01*s, 0, -0.03*s)), 0.008*s, 0.006*s, 5, wood)
	}
	m.SetMat(MatFlat)
}
