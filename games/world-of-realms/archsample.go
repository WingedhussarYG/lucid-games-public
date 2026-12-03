package main

import (
	"os"
	"strconv"
	"strings"
)

// 건축 견본 시트: 문명별 재설계 모형을 게임에 넣기 전에 따로 그려 본다.
//
//	-sheetkind roofs      동아시아 곡선 지붕 꼴 비교
//	-sheetkind archsample SHEET_CIVS 문명마다 한 줄, 견본 건물 8종(시대 3)
func archSampleCells(kind string) []*Sprite {
	sc := 1.3
	if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
		sc = v
	}
	var cells []*Sprite
	switch kind {
	case "roofs":
		for _, p := range roofSamples() {
			m := NewMesh()
			m.Edges = true
			m.SetMat(MatPlaster)
			m.Box(0.4, 0.5, 0, 2.6, 1.9, 0.7, hexc(0xe8e0cc), hexc(0xe8e0cc))
			m.Begin(2)
			eaRoof(m, p, 0.4, 0.5, 2.6, 1.9, 0.7)
			cells = append(cells, RenderMesh(m, sc, true, 0.3))
		}
	case "archsample":
		for _, key := range strings.Split(os.Getenv("SHEET_CIVS"), ",") {
			c := GD.CivByKey[key]
			if c == nil {
				continue
			}
			if c.Ancient == AncientOnly {
				c = playerCiv(c, false, true)
			}
			for _, k := range []BKind{BTownCenter, BHouse, BBarracks, BMarket, BMonastery, BCastle, BTower, BBlacksmith} {
				cells = append(cells, RenderMesh(sampleBuilding(k, c, playerColors[0], 3), sc, true, 0.3))
			}
		}
	}
	return cells
}

// sampleBuilding: 견본 모형이 있으면 그것을, 없으면 지금 게임 모형을 쓴다.
func sampleBuilding(k BKind, c *CivData, pc RGB, age int) *Mesh {
	old := archV2
	archV2 = true
	defer func() { archV2 = old }()
	return buildingMesh(k, c, pc, age)
}

// archV2: 견본 건축을 쓰는 중인가. 견본 시트에서만 켜고, 게임 화면 견본 사진은 REALMS_ARCHV2=1로 켠다.
var archV2 = os.Getenv("REALMS_ARCHV2") != "0"

func roofSamples() []*eaRoofP {
	gray := hexc(0x4a5058)
	return []*eaRoofP{
		// 조선 팔작: 고른 곡선, 흰 양성
		{form: eaHipGable, o: 0.32, pitch: 0.95, lift: 0.16, liftL: 1.1, liftP: 1.8, flare: 0.12, sag: 0.45, gableV: 0.5, rSag: 0.025, roof: gray, eave: hexc(0x2a6a5a), gable: hexc(0xc8b8a0), ridge: hexc(0xf0ece4), ridgeT: gray.Scale(0.8), ridgeH: 0.06, hips: true, orn: ornKorean, ornC: gray.Scale(0.85), figs: 3},
		// 명 북방 헐산: 모서리만 들림, 황색 유리기와
		{form: eaHipGable, o: 0.26, pitch: 1.0, lift: 0.08, liftL: 0.45, liftP: 3, flare: 0.04, sag: 0.55, gableV: 0.45, roof: hexc(0xd8a830), eave: hexc(0x2a5a7a), gable: hexc(0xa83a2a), ridge: hexc(0xc89a28), ridgeH: 0.07, hips: true, orn: ornDragon, ornC: hexc(0xc89a28), figs: 4},
		// 강남 헐산: 추녀 끝이 크게 솟는다
		{form: eaHipGable, o: 0.28, pitch: 1.05, lift: 0.22, liftL: 0.7, liftP: 2.6, flare: 0.1, tip: 0.22, sag: 0.6, gableV: 0.45, roof: hexc(0x4a4a50), eave: hexc(0x3a2a20), gable: hexc(0xf0ece4), ridgeH: 0.06, hips: true, orn: ornChiwen},
		// 일본 이리모야: 깊은 처마, 곧은 면, 오니가와라
		{form: eaHipGable, o: 0.4, pitch: 1.05, lift: 0.05, liftL: 0.6, liftP: 2.5, flare: 0.03, sag: 0.25, gableV: 0.55, roof: hexc(0x30343c), eave: hexc(0x5a4a3a), gable: hexc(0xf2eee6), ridgeH: 0.08, hips: true, orn: ornOni, ornC: hexc(0x30343c)},
		// 한대 우진각: 곧은 면, 마루 끝만 들림
		{form: eaHip, o: 0.24, pitch: 0.75, sag: 0.05, roof: hexc(0x5a5a58), eave: hexc(0x3a2a20), ridgeH: 0.05, hips: true, orn: ornHanUp},
		// 요 우진각: 낮은 물매, 넓은 처마, 큰 치미
		{form: eaHip, o: 0.36, pitch: 0.62, lift: 0.06, liftL: 0.8, liftP: 2, flare: 0.05, sag: 0.3, roof: hexc(0x5a5850), eave: hexc(0x8a3a2a), ridgeH: 0.06, hips: true, orn: ornChiwen, ornC: hexc(0x4a4a48)},
		// 맞배(한국 민가·사당)
		{form: eaGable, o: 0.22, pitch: 0.9, sag: 0.35, rSag: 0.02, roof: gray, eave: hexc(0x5a3a2a), gable: hexc(0xe8e0cc), ridgeH: 0.05},
		// 일본 성 샤치호코
		{form: eaHipGable, o: 0.3, pitch: 1.1, lift: 0.04, liftL: 0.5, liftP: 2.5, sag: 0.25, gableV: 0.55, roof: hexc(0x3a4048), eave: hexc(0xf2eee6), gable: hexc(0xf2eee6), ridgeH: 0.07, hips: true, orn: ornShachi, ornC: hexc(0xd8b040)},
	}
}

// sampleAge: 견본 건물의 시대 변화(재질·빛깔 눈속임, 모양은 그대로).
// 암흑: 기와·슬레이트 지붕 → 초가, 다듬은 돌·대리석·벽돌·회벽 → 흙벽(서민 건축)
// 봉건: 다듬은 돌·대리석 → 거친 돌. 성주: 견본 그대로.
// 제국: 거친 돌 → 다듬은 돌, 쇠 장식을 금빛으로, 중심 회당·성에 큰 깃발 둘
func sampleAge(m *Mesh, k BKind, age int, pc RGB, size float64) {
	thatch, mud := hexc(0xb09452), hexc(0xa88c64)
	for _, pt := range m.Parts {
		for i := range pt.F {
			f := &pt.F[i]
			if f.Glow {
				continue
			}
			switch age {
			case 0:
				switch f.M {
				case MatTile, MatSlate:
					f.M, f.C = MatThatch, thatch.Mix(f.C, 0.2)
				case MatCut, MatMarble, MatBrick, MatPlaster:
					f.M, f.C = MatMud, f.C.Mix(mud, 0.45)
				case MatStone:
					f.C = f.C.Mix(mud, 0.25)
				}
			case 1:
				if f.M == MatCut || f.M == MatMarble {
					f.M = MatStone
				}
			case 3:
				switch f.M {
				case MatStone:
					f.M, f.C = MatCut, f.C.Mix(hexc(0xf4eee0), 0.1)
				case MatMetal:
					f.C = f.C.Mix(hexc(0xe8c050), 0.35)
				}
			}
		}
	}
	if age >= 3 && (k == BTownCenter || k == BCastle) {
		m.Begin(5)
		m.SetMat(MatCloth)
		h := 1.6 + 0.15*size
		m.Flag(size-0.12, 0.12, 0.02, h, pc)
		m.Flag(0.12, size-0.12, 0.02, h, pc)
	}
}
