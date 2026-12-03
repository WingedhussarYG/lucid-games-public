package main

import "testing"

// 모든 문명(중세·고대) × 모든 건물 종류 × 모든 시대 모형이 오류 없이 만들어지고 비어 있지 않은가(견본·꾸러미·성벽 꼴)
func TestAllBuildingMeshes(t *testing.T) {
	kinds := []BKind{BTownCenter, BHouse, BLumber, BMining, BMill, BFarm, BDock, BBarracks, BArchery, BStable, BBlacksmith,
		BMarket, BMonastery, BUniversity, BSiege, BCastle, BTower, BWonder, BPalisade, BWall, BGate, BPalGate}
	for _, c := range GD.Civs {
		cc := c
		if c.Ancient == AncientOnly {
			cc = playerCiv(c, false, true)
		}
		for _, k := range kinds {
			for age := 0; age <= 3; age++ {
				m := buildingMesh(k, cc, hexc(0x2040c0), age)
				n := 0
				for _, p := range m.Parts {
					n += len(p.F)
				}
				if n == 0 {
					t.Fatalf("%s %s 시대 %d: 빈 모형", c.Key, k.Name(), age)
				}
			}
		}
	}
}

// 견본 꾸러미가 없는 중세 문명이 없어야 한다(동아시아 8문명은 eaCiv)
func TestEveryMedievalCivHasKit(t *testing.T) {
	for _, c := range GD.Civs {
		if c.Ancient != AncientNone { // 고대 문명(중세에도 나오는 것 포함)은 ancFallback 권역 재료
			continue
		}
		if sampleKits[c.Key] == nil && eaCivs[c.Key] == nil {
			t.Errorf("%s: 견본 꾸러미 없음", c.Key)
		}
	}
}
