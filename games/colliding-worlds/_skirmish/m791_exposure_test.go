package main

import (
	"bytes"
	"math"
	"testing"
)

func TestSkirmishExposure36(t *testing.T) {
	tacLoad()
	saved, reg := curPlanet, region35
	defer func() { curPlanet, region35 = saved, reg }()
	setPlanet("korea")
	m := NewMap(5, 5)
	spot := func(p *Planet) int8 { return exposure36(m, 2, 2, p) }
	if exposure36(m, 0, 0, nil) != exposureNone36 || spot(nil) != exposureNone36 {
		t.Fatal("dry land or border treated as water")
	}
	m.T[m.I(2, 2)] = TForest
	m.T[m.I(1, 2)] = TSnow
	if spot(nil) != exposureSnow36 {
		t.Fatal("snow line missed")
	}
	m.T[m.I(1, 2)] = TSand
	if spot(nil) != exposureDune36 {
		t.Fatal("dune missed")
	}
	m.T[m.I(3, 2)] = TShallow
	if spot(nil) != exposureTide36 {
		t.Fatal("shore missed")
	}
	if spot(&Planet{Void: true}) != exposureNone36 || spot(&Planet{Lava: true}) != exposureCinder36 {
		t.Fatal("non-water planet treated as coast")
	}
	if natureExposure36(m, &Ent{NK: NDeer, X: 2, Y: 2}) != exposureNone36 || coverExposure36(m, 2, 2, sdPipe) != exposureNone36 {
		t.Fatal("wildlife or machinery received landscape treatment")
	}
	curPlanet = &Planet{Biome: bSnow, Plant: plConifer}
	if coverExposure36(m, 2, 2, dRock) != exposureNone36 || natureExposure36(m, &Ent{NK: NTree, X: 2, Y: 2}) != exposureNone36 {
		t.Fatal("native snow applied twice")
	}
	setPlanet("korea")
	for k, build := range []func() *Mesh{
		func() *Mesh { return treeMesh(1, 0) }, func() *Mesh { return natMesh(NStone, 2) }, func() *Mesh { return doodadMesh(dRock, 1) },
	} {
		base := build()
		pixel := func(m *Mesh) []byte { return zbufRaster(planRender(m, 2.4, false, 0)).pix }
		old := pixel(base)
		lo, hi := meshBounds(base)
		for z := exposureSnow36; z <= exposureCinder36; z++ {
			got := coatExposure36(build(), z)
			a, b := meshBounds(got)
			if lo != a || hi != b {
				t.Fatalf("climate changed bounds %d/%d", k, z)
			}
			if k == 1 && (meshFaces(got) <= meshFaces(base) || bytes.Equal(old, pixel(got))) {
				t.Errorf("missing mineral relief %d/%d", k, z)
			}
			for _, p := range got.Parts[len(base.Parts):] {
				for _, f := range p.F {
					size := f.P[1].Sub(f.P[0]).Cross(f.P[2].Sub(f.P[0])).Len()
					if size < 1e-10 || math.IsInf(size, 0) || math.IsNaN(size) {
						t.Fatalf("invalid deposit %d/%d", k, z)
					}
				}
			}
		}
	}
}
