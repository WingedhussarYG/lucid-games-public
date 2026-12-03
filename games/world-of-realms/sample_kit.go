package main

import "math"

// ---- 문명별 견본 양식 꾸러미(5.1) ----
// 견본 빌더(eu_bld·am_bld·as_bld)가 문명마다 따로 짓지 않는 건물(궁술장·기마 훈련장·대학·공성 공방·
// 제재목·채굴장·방앗간, 그리고 견본이 없던 병영·대장간·시장, 선착장 창고)을
// 그 문명 견본과 같은 벽·지붕·기단·문 꼴·천 빛깔로 짓는다. 색은 각 문명 견본 빌더의 팔레트에서 옮겼다.

type sKit struct {
	wall  RGB
	wmat  Mat
	base  RGB      // 돌 기단(0이면 없음)
	trim  RGB      // 모서리·띠·들보
	roof  *eaRoofP // nil이면 평지붕(par 난간)
	par   int
	wood  RGB
	pave  RGB
	awn   RGB // 차양·노점 천
	dome  RGB // 큰 건물 돔(0이면 없음)
	domeK int
	arch  int // 문: 0 네모, 1 둥근 아치, 2 뾰족 아치
	feat  int
	stilt float64 // 고상 마루 높이
	tent  RGB     // 펠트 천막(0이면 집)
	tower int     // 대학 탑: towerBell·towerMinaret·towerOnion·towerShikhara·towerTiers
	tallC RGB     // 탑 지붕 색(0이면 지붕 색)
	wind  bool    // 방앗간을 풍차로(유럽)
}

const (
	featNone = iota
	featTimber
	featStepGable
	featBands   // 가로 벽돌 띠(비잔틴·불가리아)
	featAblaq   // 흑백 줄 석조(사라센)
	featToron   // 벽에 박힌 나무 말뚝(말리)
	featBeams   // 악숨식 들보 끝(에티오피아)
	featQuoin   // 모서리 돌
	featCorner  // 붉은 띠 모서리(아즈텍)
	featAzulejo // 아래 벽의 푸른 타일 띠(포르투갈)
)

const (
	towerNone = iota
	towerBell
	towerMinaret
	towerOnion
	towerShikhara
	towerTiers
	towerSpire
	towerCone
)

// rpk: 꾸러미용 지붕(박공·우진각)
func rpk(form int, pitch float64, roof, eave, gable RGB, mat Mat, o float64) *eaRoofP {
	return &eaRoofP{form: form, o: o, pitch: pitch, roof: roof, eave: eave, gable: gable, ridgeH: 0.025, mat: mat, hips: form != eaGable}
}

var sampleKits = map[string]*sKit{}

func init() {
	k := func(key string, kt sKit) { c := kt; sampleKits[key] = &c }
	// ---- 유럽 ----
	k("england", sKit{wind: true, wall: hexc(0xe0d8c0), wmat: MatPlaster, base: hexc(0x8a8478), trim: hexc(0x4a3424), roof: rpk(eaGable, 1.0, hexc(0x9a4a32), hexc(0x4a3424), hexc(0xe0d8c0), MatTile, 0.08), wood: hexc(0x5a4030), pave: hexc(0xa8a090), awn: hexc(0x2a4a7a), arch: 2, feat: featTimber, tower: towerBell})
	k("gaels", sKit{wind: true, wall: hexc(0xece6d6), wmat: MatPlaster, base: hexc(0x8e8a80), trim: hexc(0x8e8a80), roof: rpk(eaGable, 1.15, hexc(0xb09452), hexc(0x8a7040), hexc(0xece6d6), MatThatch, 0.12), wood: hexc(0x5a4030), pave: hexc(0xa09a88), awn: hexc(0x3a6a3a), arch: 1, tower: towerCone, tallC: hexc(0x8e8a80)})
	k("francia", sKit{wind: true, wall: hexc(0xefe8d8), wmat: MatCut, base: hexc(0xb8b0a0), trim: hexc(0xd8d0bc), roof: rpk(eaHip, 1.25, hexc(0x3e4656), hexc(0x3e4656), hexc(0xefe8d8), MatSlate, 0.06), wood: hexc(0x5a4030), pave: hexc(0xb8b0a0), awn: hexc(0x2a3a8a), arch: 2, tower: towerSpire})
	k("burgundy", sKit{wind: true, wall: hexc(0xa85a3e), wmat: MatBrick, base: hexc(0xc8c0a8), trim: hexc(0xe8e0cc), roof: rpk(eaHip, 1.35, hexc(0x3e4656), hexc(0x2e3440), hexc(0xa85a3e), MatSlate, 0.06), wood: hexc(0x5a4030), pave: hexc(0xb0a890), awn: hexc(0xc8a030), arch: 2, feat: featQuoin, tower: towerSpire, tallC: hexc(0x2e3440)})
	k("heptarchy", sKit{wind: true, wall: hexc(0x8a6a48), wmat: MatPlank, base: hexc(0x8a7a50), trim: hexc(0x5a4030), roof: rpk(eaGable, 1.1, hexc(0xb09452), hexc(0x6a5030), hexc(0x8a6a48), MatThatch, 0.12), wood: hexc(0x5a4030), pave: hexc(0x9a8a68), awn: hexc(0x6a3a2a), arch: 1, tower: towerBell, tallC: hexc(0x8a8478)})
	k("gothia", sKit{wind: true, wall: hexc(0xd8cca8), wmat: MatCut, base: hexc(0xa89c80), trim: hexc(0xb8a888), roof: rpk(eaGable, 0.55, hexc(0xb8603a), hexc(0x8a5a3a), hexc(0xd8cca8), MatTile, 0.06), wood: hexc(0x5a4030), pave: hexc(0xb0a488), awn: hexc(0x7a2a3a), arch: 1, tower: towerBell})
	k("reich", sKit{wind: true, wall: hexc(0xa8583a), wmat: MatBrick, base: hexc(0x8a8478), trim: hexc(0xe8e0cc), roof: rpk(eaGable, 1.3, hexc(0xc87a54), hexc(0x7a3a2a), hexc(0xa8583a), MatTile, 0.05), wood: hexc(0x4a3424), pave: hexc(0xa8a090), awn: hexc(0x1a1a1a), arch: 2, feat: featStepGable, tower: towerSpire, tallC: hexc(0x4a6a5a)})
	k("bohemia", sKit{wind: true, wall: hexc(0xf0e8d8), wmat: MatPlaster, base: hexc(0x8a8478), trim: hexc(0x3a3a40), roof: rpk(eaHip, 1.25, hexc(0xa8402a), hexc(0x3a3a40), hexc(0xf0e8d8), MatTile, 0.06), wood: hexc(0x4a3424), pave: hexc(0xa8a090), awn: hexc(0xa8302a), arch: 2, feat: featQuoin, tower: towerSpire, tallC: hexc(0x3a3a40)})
	k("norse", sKit{wind: true, wall: hexc(0x4a3424), wmat: MatPlank, base: hexc(0x7a6a48), trim: hexc(0x2a1e16), roof: rpk(eaGable, 1.0, hexc(0x5a6a3a), hexc(0x2a1e16), hexc(0x4a3424), MatThatch, 0.1), wood: hexc(0x4a3424), pave: hexc(0x8a7a58), awn: hexc(0xa83a2a), arch: 0, tower: towerTiers, tallC: hexc(0x2a1e16)})
	k("denmark", sKit{wind: true, wall: hexc(0xf2ede2), wmat: MatPlaster, base: hexc(0x7a6a48), trim: hexc(0x2a2622), roof: rpk(eaGable, 1.2, hexc(0x9a3a28), hexc(0x2a2622), hexc(0xf2ede2), MatTile, 0.05), wood: hexc(0x5a4030), pave: hexc(0x9a9080), awn: hexc(0xa82a2a), arch: 1, feat: featStepGable, tower: towerBell})
	k("rusnorse", sKit{wind: true, wall: hexc(0x8a6040), wmat: MatLog, base: hexc(0x7a6a48), trim: hexc(0x5a3a22), roof: rpk(eaGable, 1.1, hexc(0x6a5a48), hexc(0x5a3a22), hexc(0x8a6040), MatSlate, 0.1), wood: hexc(0x6a4a2a), pave: hexc(0x8a7a58), awn: hexc(0x2a4a7a), arch: 0, tower: towerOnion, tallC: hexc(0x7a8590)})
	k("eastrome", sKit{wind: true, wall: hexc(0xd8c8a8), wmat: MatPlaster, base: hexc(0xa89c88), trim: hexc(0xa8583a), roof: rpk(eaHip, 0.5, hexc(0xb05a3a), hexc(0x8a4a30), hexc(0xd8c8a8), MatTile, 0.05), wood: hexc(0x5a4030), pave: hexc(0xb8ac94), awn: hexc(0x6a2a6a), dome: hexc(0x7a8590), domeK: 0, arch: 1, feat: featBands})
	k("castile", sKit{wind: true, wall: hexc(0xe6d2a8), wmat: MatPlaster, base: hexc(0xb0a080), trim: hexc(0xb0603e), roof: rpk(eaHip, 0.5, hexc(0xb0603e), hexc(0x8a4a30), hexc(0xe6d2a8), MatTile, 0.05), wood: hexc(0x5a4030), pave: hexc(0xc0b090), awn: hexc(0x2a7a4a), arch: 1, feat: featBands, tower: towerBell, tallC: hexc(0x2a7a4a)})
	k("portugal", sKit{wind: true, wall: hexc(0xf6f2ea), wmat: MatPlaster, base: hexc(0x9a9890), trim: hexc(0x2a5aa8), roof: rpk(eaHip, 0.55, hexc(0xc0603a), hexc(0x9a9890), hexc(0xf6f2ea), MatTile, 0.06), wood: hexc(0x5a4030), pave: hexc(0xb8b4a8), awn: hexc(0x2a4a9a), arch: 1, feat: featAzulejo, tower: towerBell})
	k("comuni", sKit{wind: true, wall: hexc(0xa8583a), wmat: MatBrick, base: hexc(0xece4d0), trim: hexc(0xece4d0), roof: rpk(eaHip, 0.45, hexc(0xb85a30), hexc(0x8a4a2a), hexc(0xa8583a), MatTile, 0.06), wood: hexc(0x5a4030), pave: hexc(0xc8bca0), awn: hexc(0x3a5a4a), arch: 1, tower: towerBell})
	k("sicily", sKit{wind: true, wall: hexc(0xd8c49a), wmat: MatCut, base: hexc(0x4e4844), trim: hexc(0x4e4844), par: parLip, wood: hexc(0x5a4030), pave: hexc(0xc8b890), awn: hexc(0xc04a32), dome: hexc(0xc04a32), domeK: 0, arch: 2, tower: towerBell, tallC: hexc(0xc04a32)})
	k("hungary", sKit{wind: true, wall: hexc(0xeae2cc), wmat: MatPlaster, base: hexc(0x8a8478), trim: hexc(0x7a5a3a), roof: rpk(eaHip, 1.1, hexc(0xb89a5a), hexc(0x7a5a3a), hexc(0xeae2cc), MatThatch, 0.12), wood: hexc(0x6a4a2a), pave: hexc(0xa89a78), awn: hexc(0x2a7a3a), arch: 1, tower: towerSpire, tallC: hexc(0x6a5a48)})
	k("slavia", sKit{wind: true, wall: hexc(0xa7764a), wmat: MatLog, base: hexc(0x7a6a48), trim: hexc(0x8a6040), roof: rpk(eaGable, 1.2, hexc(0x8a6040), hexc(0x6a4a2a), hexc(0xa7764a), MatPlank, 0.1), wood: hexc(0x6a4a2a), pave: hexc(0x8a7a58), awn: hexc(0xa82a2a), arch: 0, tower: towerOnion, tallC: hexc(0xd8b040)})
	k("bulgaria", sKit{wind: true, wall: hexc(0xe0d4b8), wmat: MatCut, base: hexc(0x9a9488), trim: hexc(0xa8583a), roof: rpk(eaHip, 0.6, hexc(0xa8583a), hexc(0x7a3a2a), hexc(0xe0d4b8), MatTile, 0.06), wood: hexc(0x5a4030), pave: hexc(0xb0a890), awn: hexc(0x4a7a5a), dome: hexc(0xa8583a), arch: 1, feat: featBands})
	k("lithuania", sKit{wind: true, wall: hexc(0x8a6a44), wmat: MatLog, base: hexc(0x7a6a48), trim: hexc(0xa8553a), roof: rpk(eaGable, 1.15, hexc(0x9a8a58), hexc(0x5a4030), hexc(0x8a6a44), MatThatch, 0.12), wood: hexc(0x5a4030), pave: hexc(0x8a7a58), awn: hexc(0xa8302a), arch: 0, tower: towerCone, tallC: hexc(0xa8553a)})
	k("poland", sKit{wind: true, wall: hexc(0xf0ece4), wmat: MatPlaster, base: hexc(0xb0603e), trim: hexc(0xb0603e), roof: rpk(eaGable, 1.3, hexc(0x6a5a48), hexc(0x4a3a2a), hexc(0xf0ece4), MatSlate, 0.08), wood: hexc(0x5a4030), pave: hexc(0xa8a090), awn: hexc(0xc82a3a), arch: 2, tower: towerSpire})
	k("armenia", sKit{wall: hexc(0xc08878), wmat: MatCut, base: hexc(0x4a4644), trim: hexc(0x4a4644), roof: rpk(eaGable, 0.55, hexc(0x9a6a5a), hexc(0x4a4644), hexc(0xc08878), MatCut, 0.04), wood: hexc(0x5a4030), pave: hexc(0xa89488), awn: hexc(0x9a3a2a), arch: 1, tower: towerCone})
	k("georgia", sKit{wall: hexc(0xd8c8a0), wmat: MatCut, base: hexc(0x9a9488), trim: hexc(0x7a5a3a), roof: rpk(eaGable, 0.6, hexc(0x6a6a5a), hexc(0x4a4a40), hexc(0xd8c8a0), MatSlate, 0.05), wood: hexc(0x7a5a3a), pave: hexc(0xb0a890), awn: hexc(0x8a2a2a), arch: 1, tower: towerCone})
	// ---- 아메리카 ----
	k("mexica", sKit{wall: hexc(0xeee6d0), wmat: MatPlaster, base: hexc(0xb8442a), trim: hexc(0xb8442a), par: parLip, wood: hexc(0x6a4a2a), pave: hexc(0xc8bca0), awn: hexc(0x2a6aa8), arch: 0, feat: featCorner, tower: towerTiers, tallC: hexc(0xb8442a)})
	k("maya_cities", sKit{wall: hexc(0xd8c8a8), wmat: MatPlaster, base: hexc(0xb8503a), trim: hexc(0xb8503a), roof: rpk(eaHip, 1.1, hexc(0xa88a4a), hexc(0x6a5030), hexc(0xd8c8a8), MatThatch, 0.14), wood: hexc(0x6a4a2a), pave: hexc(0xc8b898), awn: hexc(0x2a8a6a), arch: 0, tower: towerTiers, tallC: hexc(0xb8503a)})
	k("tawantin", sKit{wall: hexc(0xa89a84), wmat: MatStone, base: hexc(0x8a7e6c), trim: hexc(0x8a7e6c), roof: rpk(eaGable, 1.2, hexc(0xb89a5a), hexc(0x7a6040), hexc(0xa89a84), MatThatch, 0.1), wood: hexc(0x6a4a2a), pave: hexc(0xa89a84), awn: hexc(0xc83a2a), arch: 0, tower: towerCone})
	k("arauco", sKit{wall: hexc(0x6a4a2a), wmat: MatPlank, trim: hexc(0x4a3424), roof: rpk(eaHip, 1.25, hexc(0x9a8a5a), hexc(0x6a5030), hexc(0x9a8a5a), MatThatch, 0.16), wood: hexc(0x6a4a2a), pave: hexc(0x8a7a50), awn: hexc(0x2a3a7a), arch: 0, tower: towerCone})
	k("zipa", sKit{wall: hexc(0xc8b088), wmat: MatMud, trim: hexc(0x8a4a32), roof: rpk(eaHip, 1.3, hexc(0xb8a060), hexc(0x7a4a2a), hexc(0xc8b088), MatThatch, 0.14), wood: hexc(0x7a4a2a), pave: hexc(0xa89870), awn: hexc(0x8a4a32), arch: 0, tower: towerCone, tallC: hexc(0xb8a060)})
	k("tupinamba", sKit{wall: hexc(0x8a8a4a), wmat: MatThatch, trim: hexc(0x6a5034), roof: rpk(eaGable, 1.4, hexc(0x8a8a4a), hexc(0x6a5034), hexc(0x8a8a4a), MatThatch, 0.2), wood: hexc(0x6a5034), pave: hexc(0x8a7a50), awn: hexc(0xa83a2a), arch: 0})
	// ---- 스텝: 펠트 천막 ----
	k("ulus", sKit{wall: hexc(0xe8e2d0), wmat: MatCloth, trim: hexc(0x7a5a3a), wood: hexc(0x7a5a3a), pave: hexc(0xc8b48a), awn: hexc(0x2a5aa8), tent: hexc(0xece6d6)})
	k("hunnic", sKit{wall: hexc(0x9a7a50), wmat: MatPlank, trim: hexc(0x6a4a2a), wood: hexc(0x6a4a2a), pave: hexc(0x9a8a68), awn: hexc(0x8a3a2a), tent: hexc(0x6a5a40)})
	k("kipchaks", sKit{wall: hexc(0xc8b890), wmat: MatCloth, trim: hexc(0x7a5a3a), wood: hexc(0x7a5a3a), pave: hexc(0x9a9a6a), awn: hexc(0x3a6a8a), tent: hexc(0xc8b890)})
	k("timurid", sKit{wall: hexc(0xb07850), wmat: MatBrick, base: hexc(0xb89a6a), trim: hexc(0x2a5aa8), par: parLip, wood: hexc(0x6a4a2a), pave: hexc(0xc8b48a), awn: hexc(0x5a3a8a), dome: hexc(0x2a5aa8), domeK: 1, arch: 2, tower: towerMinaret, tallC: hexc(0x2a5aa8)})
	// ---- 중동·아프리카 ----
	k("eranshahr", sKit{wall: hexc(0xd8c09a), wmat: MatMud, base: hexc(0xb88a5a), trim: hexc(0x2a8ab0), par: parStepped, wood: hexc(0x6a4a2a), pave: hexc(0xc8b898), awn: hexc(0x2a8ab0), dome: hexc(0x2a8ab0), domeK: 1, arch: 2, tower: towerMinaret, tallC: hexc(0x2a8ab0)})
	k("caliphate", sKit{wall: hexc(0xe8d6aa), wmat: MatCut, base: hexc(0x3a3430), trim: hexc(0x8a7a64), par: parStepped, wood: hexc(0x6a4a2a), pave: hexc(0xd0c098), awn: hexc(0x2a6a3a), dome: hexc(0xe8d6aa), domeK: 1, arch: 2, feat: featAblaq, tower: towerMinaret})
	k("osman", sKit{wall: hexc(0xe8e2d2), wmat: MatCut, base: hexc(0xa8a090), trim: hexc(0xc8c0b0), roof: rpk(eaHip, 0.45, hexc(0xb0603e), hexc(0x8a8478), hexc(0xe8e2d2), MatTile, 0.1), wood: hexc(0x6a4a2a), pave: hexc(0xc8c0b0), awn: hexc(0xa82a2a), dome: hexc(0x7a828a), domeK: 0, arch: 1, tower: towerMinaret, tallC: hexc(0x7a828a)})
	k("maghreb", sKit{wall: hexc(0xc08a5a), wmat: MatMud, base: hexc(0xa87a4a), trim: hexc(0x2a7a4a), roof: rpk(eaHip, 0.75, hexc(0x2a7a4a), hexc(0x1e5a36), hexc(0xc08a5a), MatTile, 0.06), wood: hexc(0x6a4a2a), pave: hexc(0xc8a878), awn: hexc(0x2a7a4a), arch: 2, tower: towerMinaret, tallC: hexc(0x2a7a4a)})
	k("abyssinia", sKit{wall: hexc(0xc8b898), wmat: MatStone, base: hexc(0x9a8a70), trim: hexc(0x4a2e1a), roof: rpk(eaHip, 1.1, hexc(0xb89a52), hexc(0x6a5030), hexc(0xc8b898), MatThatch, 0.12), wood: hexc(0x4a2e1a), pave: hexc(0xb0a080), awn: hexc(0xd8b040), arch: 0, feat: featBeams, tower: towerCone})
	k("manden", sKit{wall: hexc(0xb07a4a), wmat: MatMud, trim: hexc(0x5a3a22), par: parLip, wood: hexc(0x5a3a22), pave: hexc(0xb89a6a), awn: hexc(0xb89a5a), arch: 0, feat: featToron, tower: towerCone, tallC: hexc(0xb07a4a)})
	// ---- 남·동남아 ----
	k("hindsultan", sKit{wall: hexc(0xb8604a), wmat: MatCut, base: hexc(0xf2eee4), trim: hexc(0xf2eee4), par: parLip, wood: hexc(0x6a4a2a), pave: hexc(0xc8a888), awn: hexc(0x2a6a3a), dome: hexc(0xf2eee4), domeK: 2, arch: 2, tower: towerMinaret, tallC: hexc(0xf2eee4)})
	k("bengal", sKit{wall: hexc(0xc87a54), wmat: MatBrick, base: hexc(0xa8583a), trim: hexc(0xa89060), roof: &eaRoofP{form: eaHip, o: 0.1, pitch: 0.8, sag: 0.35, lift: 0.08, liftL: 0.5, liftP: 2, roof: hexc(0xc8a868), eave: hexc(0xa89060), gable: hexc(0xc87a54), ridgeH: 0.03, hips: true, mat: MatThatch}, wood: hexc(0xa89060), pave: hexc(0xb89a78), awn: hexc(0xc85a2a), arch: 1, tower: towerShikhara, tallC: hexc(0xc87a54)})
	k("tamil", sKit{wall: hexc(0xb8a890), wmat: MatStone, base: hexc(0x9a8a70), trim: hexc(0xf0ece0), par: parSquare, wood: hexc(0x6a4a2a), pave: hexc(0xb8a888), awn: hexc(0xc8402a), arch: 0, tower: towerShikhara, tallC: hexc(0xf0ece0)})
	k("rajput", sKit{wall: hexc(0xd8b890), wmat: MatCut, base: hexc(0xf0ece0), trim: hexc(0xf0ece0), par: parLip, wood: hexc(0x6a4a2a), pave: hexc(0xc8b098), awn: hexc(0xd88a2a), arch: 2, tower: towerShikhara, tallC: hexc(0xf0ece0)})
	k("irrawaddy", sKit{wall: hexc(0x6a4a30), wmat: MatPlank, base: hexc(0xa8583a), trim: hexc(0xd8b040), roof: &eaRoofP{form: eaGable, o: 0.12, pitch: 1.1, sag: 0.2, roof: hexc(0x5a4030), eave: hexc(0xd8b040), gable: hexc(0x6a4a30), ridgeH: 0.04, mat: MatPlank}, wood: hexc(0x6a4a30), pave: hexc(0xb09a78), awn: hexc(0xc87a2a), arch: 0, stilt: 0.18, tower: towerTiers, tallC: hexc(0xd8b040)})
	k("angkor_realm", sKit{wall: hexc(0x6a4a2a), wmat: MatPlank, base: hexc(0xa0503a), trim: hexc(0xa8582c), roof: &eaRoofP{form: eaHipGable, o: 0.12, pitch: 1.0, sag: 0.25, gableV: 0.5, roof: hexc(0xa8582c), eave: hexc(0x6a4a2a), gable: hexc(0x6a4a2a), ridgeH: 0.04, hips: true}, wood: hexc(0x6a4a2a), pave: hexc(0x9c9688), awn: hexc(0xd8a030), arch: 0, stilt: 0.22, tower: towerShikhara, tallC: hexc(0x9c9688)})
	k("nusantara", sKit{wall: hexc(0x6a4a2a), wmat: MatPlank, trim: hexc(0xc8a040), roof: &eaRoofP{form: eaGable, o: 0.14, pitch: 1.3, sag: 0.3, rSag: 0.08, roof: hexc(0x3a3028), eave: hexc(0xc8a040), gable: hexc(0x6a4a2a), ridgeH: 0.04, mat: MatThatch}, wood: hexc(0x6a4a2a), pave: hexc(0x9a8a68), awn: hexc(0xc8a040), arch: 0, stilt: 0.26, tower: towerTiers, tallC: hexc(0x3a3028)})
	k("daiviet", sKit{wall: hexc(0xdab45e), wmat: MatPlaster, base: hexc(0x9a9a88), trim: hexc(0x9a2a1a), roof: &eaRoofP{form: eaHipGable, o: 0.22, pitch: 0.8, lift: 0.14, liftL: 0.5, liftP: 2.4, flare: 0.08, tip: 0.12, sag: 0.4, gableV: 0.5, roof: hexc(0x8a4a2e), eave: hexc(0x9a2a1a), gable: hexc(0xdab45e), ridgeH: 0.05, hips: true}, wood: hexc(0x9a2a1a), pave: hexc(0xa8a090), awn: hexc(0xc8a030), arch: 0, tower: towerTiers, tallC: hexc(0x8a4a2e)})
}

// kitOf: 이 문명의 견본 꾸러미(동아시아·고대는 따로 짓는다)
func kitOf(civ *CivData) *sKit {
	if !archV2 || civ == nil {
		return nil
	}
	return sampleKits[civ.Key]
}

// kitHall: 꾸러미대로 지은 집채(벽·기단·문·꾸밈·지붕). 지붕 꼭대기 높이를 돌려준다.
func kitHall(m *Mesh, kt *sKit, x0, y0, x1, y1, h float64, doors int, frontY bool) float64 {
	if kt.tent != (RGB{}) {
		return kitTents(m, kt, x0, y0, x1, y1, h)
	}
	z0 := 0.0
	if kt.stilt > 0 {
		// 고상 마루: 기둥 위에 집을 올린다
		m.Begin(1)
		m.SetMat(MatPlank)
		for x := x0 + 0.06; x <= x1-0.05; x += 0.36 {
			for _, y := range []float64{y0 + 0.06, y1 - 0.06} {
				m.Rod(v3(x, y, 0), v3(x, y, kt.stilt), 0.025, 0.025, 5, kt.wood.Scale(0.85))
			}
		}
		for y := y0 + 0.42; y < y1-0.2; y += 0.36 {
			for _, x := range []float64{x0 + 0.06, x1 - 0.06} {
				m.Rod(v3(x, y, 0), v3(x, y, kt.stilt), 0.025, 0.025, 5, kt.wood.Scale(0.85))
			}
		}
		m.Box(x0-0.04, y0-0.04, kt.stilt-0.03, x1+0.04, y1+0.04, kt.stilt, kt.wood, kt.wood.Scale(1.1))
		// 사다리
		lx := ternF(frontY, (x0+x1)/2, x1+0.04)
		ly := ternF(frontY, y1+0.04, (y0+y1)/2)
		m.Rod(v3(lx-0.05+ternF(frontY, 0, 0.18), ly+ternF(frontY, 0.18, 0), 0), v3(lx-0.05, ly, kt.stilt), 0.012, 0.012, 4, kt.wood)
		m.Rod(v3(lx+0.05+ternF(frontY, 0, 0.18), ly+ternF(frontY, 0.18, 0), 0), v3(lx+0.05, ly, kt.stilt), 0.012, 0.012, 4, kt.wood)
		z0 = kt.stilt
	} else if kt.base != (RGB{}) {
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(x0-0.05, y0-0.05, 0, x1+0.05, y1+0.05, 0.06, kt.base.Scale(0.92), kt.base)
		z0 = 0.06
	}
	m.Begin(1)
	var top float64
	if kt.roof == nil {
		top = flatBox(m, x0, y0, x1, y1, z0, h, kt.wmat, kt.wall, kt.par, 0.06, RGB{})
	} else {
		m.SetMat(kt.wmat)
		m.Box(x0, y0, z0, x1, y1, z0+h, kt.wall, kt.wall)
		top = z0 + h
	}
	// 꾸밈
	switch kt.feat {
	case featTimber:
		st := &ArtStyle{Trim: kt.trim}
		halfTimber(m, st, x0, y0, x1, y1, z0, z0+h)
	case featBands:
		m.SetMat(MatBrick)
		for z := z0 + h*0.3; z < z0+h-0.05; z += h * 0.3 {
			band(m, kt.trim, x0, y0, x1, y1, z, z+0.035, 0.006)
		}
	case featAblaq:
		stripes(m, kt.trim, x0, y0, x1, y1, z0, z0+h)
	case featAzulejo:
		m.SetMat(MatFlat)
		band(m, kt.trim, x0, y0, x1, y1, z0+0.02, z0+h*0.32, 0.005)
		band(m, hexc(0xf0f0f4), x0, y0, x1, y1, z0+h*0.32, z0+h*0.36, 0.006)
	case featQuoin, featCorner:
		quoins(m, kt.trim, x0, y0, x1, y1, z0, z0+h)
		if kt.feat == featCorner {
			band(m, kt.trim, x0, y0, x1, y1, z0+h-0.05, z0+h, 0.006)
		}
	case featToron:
		m.SetMat(MatPlank)
		for _, f := range []struct {
			f      wface
			u0, u1 float64
		}{{wface{'y', y1}, x0, x1}, {wface{'x', x1}, y0, y1}} {
			for u := f.u0 + 0.15; u < f.u1-0.1; u += 0.28 {
				for _, z := range []float64{z0 + h*0.45, z0 + h*0.8} {
					p := f.f.p(u, z, 0)
					d := f.f.p(u, z, 0.09).Sub(p)
					m.Rod(p, p.Add(d), 0.012, 0.01, 4, kt.trim)
				}
			}
		}
	case featBeams:
		m.SetMat(MatPlank)
		for _, z := range []float64{z0 + h*0.35, z0 + h*0.72} {
			band(m, kt.trim, x0, y0, x1, y1, z, z+0.035, 0.008)
			for _, f := range []struct {
				f      wface
				u0, u1 float64
			}{{wface{'y', y1}, x0, x1}, {wface{'x', x1}, y0, y1}} {
				for u := f.u0 + 0.12; u < f.u1-0.05; u += 0.24 {
					f.f.box(m, u-0.018, z-0.005, u+0.018, z+0.04, 0, 0.035, kt.trim, kt.trim.Scale(1.1))
				}
			}
		}
	}
	// 문·창
	f := wface{'y', y1}
	u0, u1 := x0, x1
	if !frontY {
		f, u0, u1 = wface{'x', x1}, y0, y1
	}
	for i := 0; i < doors; i++ {
		u := u0 + (u1-u0)*(float64(i)+0.5)/float64(doors)
		switch kt.arch {
		case 1:
			m.Begin(1)
			archDoorZ(m, f, u, 0.16, z0, h*0.62)
		case 2:
			pointedArch(m, f, u, z0, 0.16, h*0.62, darkDoor)
		default:
			door(m, f, u, 0.16, z0, h*0.6)
		}
	}
	m.Begin(2)
	if kt.roof != nil {
		top += eaRoof(m, kt.roof, x0, y0, x1, y1, z0+h)
		if kt.feat == featStepGable {
			alongX := x1-x0 >= y1-y0
			stepGable(m, kt.wall, alongX, x0, y0, x1, y1, z0+h, math.Min(x1-x0, y1-y0)/2*kt.roof.pitch)
		}
	}
	return top
}

// archDoorZ: 둥근 아치 문(바닥 높이 z0)
func archDoorZ(m *Mesh, f wface, u, w, z0, h float64) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	f.quad(m, darkDoor, u-w/2, z0, u+w/2, z0+h-w/2, 0.005)
	for i := 0; i < 6; i++ {
		a0 := math.Pi * float64(i) / 6
		a1 := math.Pi * float64(i+1) / 6
		m.Face(darkDoor, f.p(u, z0+h-w/2, 0.005), f.p(u+math.Cos(a0)*w/2, z0+h-w/2+math.Sin(a0)*w/2, 0.005), f.p(u+math.Cos(a1)*w/2, z0+h-w/2+math.Sin(a1)*w/2, 0.005))
	}
}

// kitTents: 스텝 문명은 집 대신 펠트 천막 무리(사각 터에 한두 채)
func kitTents(m *Mesh, kt *sKit, x0, y0, x1, y1, h float64) float64 {
	alongX := x1-x0 >= y1-y0
	n := 1
	L := math.Max(x1-x0, y1-y0)
	S := math.Min(x1-x0, y1-y0)
	if L > S*1.6 {
		n = 2
	}
	r := math.Min(S/2, L/float64(n)/2) * 0.95
	top := 0.0
	for i := 0; i < n; i++ {
		var cx, cy float64
		if alongX {
			cx, cy = x0+L/float64(n)*(float64(i)+0.5), (y0+y1)/2
		} else {
			cx, cy = (x0+x1)/2, y0+L/float64(n)*(float64(i)+0.5)
		}
		m.Begin(1)
		m.SetMat(MatCloth)
		wh := math.Min(h*0.7, 0.42)
		m.Cylinder(cx, cy, 0, wh, r, 16, kt.tent)
		m.SetMat(MatFlat)
		// 둘레 끈과 문
		m.Lathe(cx, cy, wh*0.55, 0.02, [][2]float64{{0, r * 1.005}, {1, r * 1.005}}, 16, kt.trim, false)
		ff := wface{'y', cy + r}
		ff.quad(m, kt.awn.Scale(0.8), cx-0.08, 0, cx+0.08, wh*0.8, 0.01)
		m.Begin(2)
		m.SetMat(MatCloth)
		m.Lathe(cx, cy, wh, r*0.55, [][2]float64{{0, r * 1.03}, {0.85, r * 0.2}, {1, r * 0.12}}, 16, kt.tent.Scale(0.95), false)
		m.SetMat(MatPlank)
		m.Cylinder(cx, cy, wh+r*0.5, 0.04, r*0.13, 8, kt.wood)
		tentDeco60(m, cx, cy, r, wh, wh+r*0.55)
		top = math.Max(top, wh+r*0.55)
	}
	return top
}

// kitTower: 대학 등 큰 건물에 붙는 탑(문명 꼴)
func kitTower(m *Mesh, kt *sKit, cx, cy, w, h float64) {
	tc := kt.tallC
	if tc == (RGB{}) {
		if kt.roof != nil {
			tc = kt.roof.roof
		} else {
			tc = kt.trim
		}
	}
	m.Begin(3)
	switch kt.tower {
	case towerBell, towerSpire:
		m.SetMat(kt.wmat)
		m.Box(cx-w, cy-w, 0, cx+w, cy+w, h, kt.wall, kt.wall)
		slits(m, wface{'y', cy + w}, cx-w*0.5, cx+w*0.5, h*0.72, h*0.14, 2)
		slits(m, wface{'x', cx + w}, cy-w*0.5, cy+w*0.5, h*0.72, h*0.14, 2)
		if kt.tower == towerSpire {
			m.SetMat(kitRoofMat(kt, MatSlate))
			m.Pyramid(cx-w*1.05, cy-w*1.05, cx+w*1.05, cy+w*1.05, h, w*3.2, tc)
		} else {
			m.Pyramid(cx-w*1.1, cy-w*1.1, cx+w*1.1, cy+w*1.1, h, w*0.9, tc)
		}
	case towerMinaret:
		minaretRound(m, cx, cy, h*1.15, w*0.75, 1, 0, kt.wall, tc, false)
	case towerOnion:
		m.SetMat(kt.wmat)
		m.Cylinder(cx, cy, 0, h, w*0.9, 12, kt.wall)
		domeP(m, cx, cy, h, w*1.05, w*0.6, 2, tc, kt.wall, false)
	case towerShikhara:
		m.SetMat(kt.wmat)
		m.Box(cx-w, cy-w, 0, cx+w, cy+w, h*0.45, kt.wall, kt.wall)
		m.Lathe(cx, cy, h*0.45, h*0.85, [][2]float64{{0, w * 1.0}, {0.5, w * 0.82}, {0.85, w * 0.45}, {1, w * 0.15}}, 8, tc, false)
		m.SetMat(MatMetal)
		m.Sphere(cx, cy, h*1.32, w*0.18, 6, hexc(0xd8b040))
	case towerTiers:
		z := 0.0
		for i := 0; i < 3; i++ {
			s := w * (1.2 - 0.25*float64(i))
			m.SetMat(kt.wmat)
			m.Box(cx-s*0.8, cy-s*0.8, z, cx+s*0.8, cy+s*0.8, z+h*0.22, kt.wall, kt.wall)
			z += h * 0.22
			m.SetMat(kitRoofMat(kt, MatTile))
			m.Pyramid(cx-s*1.1, cy-s*1.1, cx+s*1.1, cy+s*1.1, z, h*0.12, tc)
			z += h * 0.1
		}
	case towerCone:
		m.SetMat(kt.wmat)
		m.Cylinder(cx, cy, 0, h, w*0.95, 12, kt.wall)
		m.SetMat(kitRoofMat(kt, MatStone))
		m.Cone(cx, cy, h, w*1.6, w*1.1, 12, tc)
	}
}

// kitMesh: 견본 빌더가 짓지 않은 건물을 꾸러미로 짓는다. 지었으면 true.
func kitMesh(m *Mesh, k BKind, civ *CivData, st *ArtStyle, pc RGB) bool {
	return kitMeshWithKit(m, k, kitOf(civ), st, pc)
}

// 꾸러미를 복사해 시대별 외형을 만들 때 전역 sampleKits를 바꾸지 않는다.
func kitMeshWithKit(m *Mesh, k BKind, kt *sKit, st *ArtStyle, pc RGB) bool {
	if kt == nil {
		return false
	}
	switch k {
	case BBarracks, BArchery, BStable, BBlacksmith, BMarket, BUniversity, BSiege, BLumber, BMining, BMill:
	default:
		return false
	}
	pave(m, 0.15, 0.15, float64(bdefs[k].Size)-0.15, float64(bdefs[k].Size)-0.15, kt.pave)
	switch k {
	case BBarracks:
		kitHall(m, kt, 0.3, 0.3, 2.6, 1.15, 0.5, 3, true)
		kitYard(m, kt, 0.15, 0.15, 2.85, 2.85)
		m.Begin(1)
		m.SetMat(MatPlank)
		for i := 0; i < 5; i++ {
			x := 1.9 + float64(i)*0.1
			m.Rod(v3(x, 2.25, 0), v3(x+0.02, 2.3, 0.72), 0.01, 0.006, 3, kt.wood)
		}
		m.Rod(v3(0.8, 2.2, 0), v3(0.8, 2.2, 0.5), 0.03, 0.03, 5, kt.wood)
		m.Rod(v3(0.65, 2.2, 0.4), v3(0.95, 2.2, 0.4), 0.025, 0.025, 4, kt.wood)
		m.Sphere(0.8, 2.2, 0.56, 0.07, 6, hexc(0xc8b080))
		flagAt(m, 2.7, 2.7, 1.1, pc)
	case BArchery:
		kitHall(m, kt, 0.3, 0.3, 1.6, 1.3, 0.48, 1, true)
		kitYard(m, kt, 0.15, 0.15, 2.85, 2.85)
		for _, y := range []float64{0.6, 1.4, 2.2} {
			target(m, 2.45, y, 0.26)
		}
		flagAt(m, 0.4, 2.6, 1.0, pc)
	case BStable:
		kitHall(m, kt, 0.25, 0.25, 2.75, 1.1, 0.42, 5, true)
		hitchRail(m, 0.5, 1.9, 1.8, kt.wood)
		m.Begin(1)
		m.SetMat(MatThatch)
		for _, p := range [][2]float64{{0.5, 2.45}, {0.85, 2.5}} {
			m.Box(p[0], p[1], 0, p[0]+0.28, p[1]+0.22, 0.2, hexc(0xc8a860), hexc(0xd8b870))
		}
		m.SetMat(MatPlank)
		m.Box(1.6, 2.4, 0, 2.4, 2.55, 0.12, kt.wood, kt.wood.Scale(1.1)) // 여물통
		flagAt(m, 2.7, 2.7, 0.9, pc)
	case BBlacksmith:
		kitHall(m, kt, 0.3, 0.3, 2.2, 1.2, 0.5, 2, true)
		m.Begin(3)
		m.SetMat(MatStone)
		cz := 0.95
		if kt.stilt > 0 {
			cz += kt.stilt
		}
		m.Box(1.75, 0.45, 0, 2.0, 0.7, cz, hexc(0x8a847a), hexc(0x6a665e)) // 굴뚝
		forge(m, 1.3, 1.9)
	case BMarket:
		top := kitHall(m, kt, 0.3, 0.3, 3.7, 1.0, 0.55, 5, true)
		_ = top
		stallsRow(m, []float64{0.5, 1.6, 2.7}, 2.0, kt.awn.Mix(hexc(0xf0ece0), 0.35), kt.wood, MatCloth)
		goods(m, 1.4, 3.3)
		goods(m, 2.6, 3.3)
	case BUniversity:
		if kt.tent != (RGB{}) {
			kitTents(m, kt, 0.3, 0.3, 2.7, 1.5, 0.5)
			kitTents(m, kt, 1.6, 1.7, 2.7, 2.7, 0.5)
			break
		}
		top := kitHall(m, kt, 0.3, 0.3, 2.3, 1.6, 0.75, 3, true)
		if kt.dome != (RGB{}) {
			m.Begin(3)
			domeP(m, 1.3, 0.95, top, 0.42, 0.22, kt.domeK, kt.dome, kt.wall, false)
		}
		if kt.tower != towerNone {
			kitTower(m, kt, 2.5, 2.3, 0.2, 1.3+kt.stilt)
		}
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.6, 2.0, 0, 1.4, 2.6, 0.04, kt.pave.Scale(1.08), kt.pave.Scale(1.1)) // 마당
		m.Lathe(1.0, 2.3, 0.04, 0.3, [][2]float64{{0, 0.05}, {0.6, 0.045}, {1, 0.06}}, 8, kt.trim.Mix(hexc(0xd8d0c0), 0.5), true)
	case BSiege:
		kitShed(m, kt, 0.3, 0.3, 3.2, 1.9, 0.75)
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Rod(v3(2.6, 2.9, 0), v3(2.6, 2.9, 1.1), 0.05, 0.04, 6, kt.wood)
		m.Rod(v3(2.6, 2.9, 1.05), v3(1.9, 3.2, 0.7), 0.035, 0.03, 5, kt.wood)
		for i := 0; i < 4; i++ {
			y := 2.4 + float64(i)*0.13
			m.Rod(v3(0.5, y, 0.07), v3(1.7, y, 0.07), 0.06, 0.06, 6, kt.wood.Scale(0.9))
		}
		flagAt(m, 3.5, 3.5, 1.2, pc)
	case BLumber:
		kitShed(m, kt, 0.3, 0.3, 1.4, 1.15, 0.5)
		logPile(m, &ArtStyle{Wood: kt.wood}, 0.5, 1.35)
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Rod(v3(1.6, 0.6, 0), v3(1.6, 0.6, 0.14), 0.11, 0.11, 8, hexc(0xb08a5a))
	case BMining:
		kitShed(m, kt, 0.3, 0.3, 1.45, 1.1, 0.5)
		orePile(m, 0.5, 1.4, hexc(0xd8b040))
		orePile(m, 1.2, 1.45, hexc(0x9a9a9a))
		m.Begin(1)
		m.SetMat(MatPlank)
		m.Box(1.45, 0.6, 0.1, 1.8, 0.95, 0.3, kt.wood, kt.wood)
		m.Rod(v3(1.45, 0.62, 0.08), v3(1.45, 0.92, 0.08), 0.08, 0.08, 8, kt.wood.Scale(0.7))
	case BMill:
		kitMill(m, kt, st)
	default:
		return false
	}
	return true
}

// kitYard: 마당 둘레(평지붕 문명은 낮은 흙·돌담, 나무 문명은 울타리, 천막 문명은 말뚝)
func kitYard(m *Mesh, kt *sKit, x0, y0, x1, y1 float64) {
	m.Begin(1)
	switch {
	case kt.tent != (RGB{}) || kt.stilt > 0 || kt.wmat == MatLog || kt.wmat == MatPlank || kt.wmat == MatThatch:
		eaFenceRect(m, 3, x0, y0, x1, y1, 0.32, 0.04, 0.6, kt.wood, RGB{}, true)
	default:
		wallLoop(m, x0, y0, x1, y1, 0.3, 0.08, ternMat(kt.wmat == MatMud, MatMud, MatStone), kt.wall.Scale(0.95), ternI(kt.roof == nil, kt.par, parLip), 0.04, 0, 0, 0, 0, RGB{}, 0.6)
	}
}

// kitShed: 기둥만 선 열린 헛간(공성 공방·캠프)
func kitShed(m *Mesh, kt *sKit, x0, y0, x1, y1, h float64) {
	if kt.tent != (RGB{}) {
		// 펠트 천막 한두 채와 수레 천막
		kitTents(m, kt, x0, y0, x1, y1, h)
		wagonTent(m, x1+0.15, y1+0.35, 0.55, kt.tent.Scale(0.92), kt.wood)
		return
	}
	m.Begin(1)
	m.SetMat(MatPlank)
	pts := [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}}
	if x1-x0 > 1.6 {
		pts = append(pts, [2]float64{(x0 + x1) / 2, y0}, [2]float64{(x0 + x1) / 2, y1})
	}
	for _, p := range pts {
		m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], h), 0.03, 0.028, 6, kt.wood)
	}
	m.SetMat(kt.wmat)
	m.Box(x0, y0, 0, x1, y0+0.08, h*0.55, kt.wall, kt.wall)
	m.Begin(2)
	if kt.roof != nil {
		r := *kt.roof
		r.form = eaGable
		r.hips = false
		r.pitch = math.Min(r.pitch, 0.8)
		eaRoof(m, &r, x0, y0, x1, y1, h)
	} else {
		// 평지붕 문명: 들보 위 갈대·멍석 덮개
		m.SetMat(MatPlank)
		m.Box(x0-0.05, y0-0.05, h, x1+0.05, y1+0.05, h+0.05, kt.wood, kt.awn.Mix(hexc(0xb89a5a), 0.7))
	}
}

// kitMill: 유럽식 지붕 문명은 풍차(벽·지붕 색), 그 밖은 맷돌 헛간과 곡식 독
func kitMill(m *Mesh, kt *sKit, st *ArtStyle) {
	if kt.wind {
		m.Begin(1)
		m.SetMat(kt.wmat)
		m.Frustum(1, 1, 0, 1.1, 0.55, 0.42, 12, kt.wall)
		m.WinX(1.55, 1, 0, 0.45, 0.18, darkDoor, true)
		m.Begin(2)
		m.SetMat(kitRoofMat(kt, MatTile))
		capC := kt.trim
		if kt.roof != nil {
			capC = kt.roof.roof
		}
		m.Cone(1, 1, 1.1, 0.45, 0.48, 12, capC)
		m.Begin(3)
		m.SetMat(MatPlank)
		hub := v3(1.45, 1.45, 1.05)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + 0.3
			dir := v3(math.Cos(a)*0.7, -math.Cos(a)*0.7, math.Sin(a)).Norm()
			side := v3(0.707, 0.707, 0).Cross(dir).Norm()
			tip := hub.Add(dir.Mul(0.95))
			m.Rod(hub, tip, 0.015, 0.015, 4, kt.wood)
			p1 := hub.Add(dir.Mul(0.25)).Add(side.Mul(0.12))
			p2 := tip.Add(side.Mul(0.12))
			m.SetMat(MatCloth)
			m.Face(hexc(0xe8e0cc), hub.Add(dir.Mul(0.25)), tip, p2, p1)
			m.SetMat(MatPlank)
		}
		return
	}
	kitShed(m, kt, 0.3, 0.3, 1.45, 1.2, 0.48)
	m.Begin(1)
	m.SetMat(MatStone)
	m.Cylinder(1.72, 0.9, 0, 0.1, 0.2, 10, hexc(0x9a948a))
	m.Cylinder(1.72, 0.9, 0.1, 0.06, 0.16, 10, hexc(0xa8a298))
	m.SetMat(MatMud)
	jar := kt.trim.Mix(hexc(0xa86a3a), 0.6)
	for _, p := range [][2]float64{{0.55, 1.65}, {0.85, 1.72}, {1.15, 1.65}} {
		m.Lathe(p[0], p[1], 0, 0.28, [][2]float64{{0, 0.07}, {0.55, 0.12}, {0.9, 0.08}, {1, 0.09}}, 10, jar, true)
	}
}

// sampleHall: 선착장 창고처럼 공용 모형 안에 넣는 집채를 그 문명 견본 양식으로(동아시아·고대·중세 꾸러미).
// 지었으면 true(아니면 예전 hall을 쓴다).
func sampleHall(m *Mesh, civ *CivData, st *ArtStyle, age int, x0, y0, x1, y1, h float64) bool {
	if !archV2 || civ == nil {
		return false
	}
	if c := eaCivOf(civ); c != nil {
		eaHall2(m, c, &c.minor, x0, y0, x1, y1, 0.04, h*0.85, false)
		return true
	}
	if kt := kitOf(civ); kt != nil {
		if civ.Key == "siam_realm" {
			kt = siamKit(age)
		}
		k2 := *kt
		k2.stilt, k2.base = 0, RGB{} // 선착장 마루 위
		kitHall(m, &k2, x0, y0, x1, y1, h, 1, false)
		return true
	}
	if isAncientArt(st) || st.Key == "roman" {
		ancHall(m, st, x0, y0, x1, y1, h)
		return true
	}
	return false
}

// kitRoofMat: 지붕 재질(평지붕·기와 기본값이면 def)
func kitRoofMat(kt *sKit, def Mat) Mat {
	if kt.roof == nil {
		return def
	}
	if kt.roof.mat == 0 {
		return MatTile
	}
	return kt.roof.mat
}
