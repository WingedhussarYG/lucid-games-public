package main

import "testing"

// Use the same base meshes as the map. The additions must be actual geometry,
// with no changes to the existing placement or the saved model envelope.
func TestSkirmishSiteRelief35(t *testing.T) {
	if xteOld {
		t.Skip("legacy renderer")
	}
	check := func(m *Mesh, k, v int, refine func()) {
		lo, hi := meshBounds(m)
		old := meshFaces(m)
		refine()
		l, h := meshBounds(m)
		if lo != l || hi != h || meshFaces(m) <= old {
			t.Errorf("model %d/%d: %d -> %d, bounds %v %v -> %v %v", k, v, old, meshFaces(m), lo, hi, l, h)
		}
	}
	site := func(kind, v int8) {
		o := megaObj{K: kind, V: v, FP: 10}
		m := NewMesh()
		skirmishLandmarkMesh(m, o)
		check(m, int(kind), int(v), func() { refineSite35(m, &Planet{}, o) })
	}
	for _, kind := range []int8{mkStuttgartPower, mkIbrebelRuin, mkDeremevCinders251, mkDeremevShrine251, mkDeremevCliff251, mkIceCliff251, mkIceVault251, mkIceForge251, mkIceLists251, mkIceHarbor251, mkTusevoBridge251, mkTusevoTower251, mkTusevoAbbey251, mkTusevoFarm251, mkTusevoLogging251} {
		site(kind, 0)
	}
	for _, v := range []int8{redcoastAtoll251, redcoastPalm251, redcoastBridge251, redcoastMast251, redcoastCamp251, redcoastRavine251} {
		site(mkTifelit, v)
	}
	for _, style := range []int{spGothic, spBlock, spDark, spRuin, spSleek, qhmSpRotemak} {
		m := NewMesh()
		m.ZBuf = true
		m.SetMat(MatFerro)
		m.Box(-.8, -.8, 0, .8, .8, 2, hexc(0x687074), hexc(0x9aaba4))
		m.Box(-.9, -.9, 0, .9, .9, .035, hexc(0x303439), hexc(0x656b71))
		check(m, style, 1, func() { refineSpire35(m, &Planet{Spire: style}, 2, 4, 1) })
	}
}
