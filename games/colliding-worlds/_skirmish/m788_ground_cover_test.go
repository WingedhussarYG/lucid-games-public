package main

import (
	"bytes"
	"math"
	"testing"
)

// 생성기 단독 출력과 실제 렌더러에 전달되는 모델을 비교한다.
func TestSkirmishGroundCover35(t *testing.T) {
	tacLoad()
	prev, old := curPlanet, xteOld
	defer func() { curPlanet, xteOld = prev, old }()
	xteOld = false
	for _, group := range []struct {
		key         string
		first, last int
		base, build func(int, int) *Mesh
	}{
		{"iberia", dTuft, dReeds, earthGroundCover, doodadMesh},
		{"p_foburor", dTuft, sdPod, xteDoodad, sfDoodadMesh},
		{"p_desebeb", qhmDSagepe, qhmDTendril, qhmDoodadMesh, sfDoodadMesh},
		{"p_paribuz", kabuDLantern, kabuDWreck, kabuDoodad, sfDoodadMesh},
		{"p_muvesab", pozaDHedgehog, pozaDPaving, pozaDoodad, sfDoodadMesh},
	} {
		setPlanet(group.key)
		// 공개 대전 목록에 없는 보관용 두 테마는 생성기만 별도 검증한다.
		if curPlanet == nil && (group.key == "p_paribuz" || group.key == "p_muvesab") {
			curPlanet = &Planet{Key: group.key}
			t.Logf("%s: archived decoration set, no live map binding", group.key)
		}
		if (curPlanet == nil) != (group.key == "iberia") {
			t.Fatalf("map binding: %s", group.key)
		}
		for k := group.first; k <= group.last; k++ {
			for v := 0; v < 4; v++ {
				base, got := group.base(k, v), group.build(k, v)
				if got == nil || !got.MapDetail || !got.ZBuf || meshFaces(got) <= meshFaces(base) {
					t.Fatalf("missing detail %s %d/%d", group.key, k, v)
				}
				alo, ahi := meshBounds(base)
				blo, bhi := meshBounds(got)
				if alo.Sub(blo).Len()+ahi.Sub(bhi).Len() > 1e-9 {
					t.Errorf("bounds changed %s %d/%d", group.key, k, v)
				}
				start := len(base.Parts)
				if k == kabuDPetals {
					start = 0
				}
				for _, p := range got.Parts[start:] {
					for _, f := range p.F {
						for _, a := range f.P {
							if z := a.X + a.Y + a.Z; math.IsNaN(z) || math.IsInf(z, 0) {
								t.Fatalf("invalid vertex %s %d/%d", group.key, k, v)
							}
						}
						if len(f.P) < 3 || f.P[1].Sub(f.P[0]).Cross(f.P[2].Sub(f.P[0])).Len() < 1e-11 {
							t.Fatalf("degenerate detail %s %d/%d: %v", group.key, k, v, f.P)
						}
					}
				}
				base.MapDetail = true
				raster := func(m *Mesh) []byte { return zbufRaster(planRender(m, 2, false, 0)).pix }
				if bytes.Equal(raster(base), raster(got)) {
					t.Errorf("invisible change %s %d/%d", group.key, k, v)
				}
			}
		}
		t.Logf("%s: %d variants", group.key, 4*(group.last-group.first+1))
	}
}
