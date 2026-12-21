package main

import (
	"math"
	"reflect"
	"testing"
)

func TestColonyNature36(t *testing.T) {
	tacLoad()
	previous, region := curPlanet, region35
	defer func() { curPlanet, region35 = previous, region }()
	if len(sfPlanets) == 0 {
		t.Fatal("Missing planets")
	}
	compare := func(env string, kind, v int, base, m *Mesh) {
		t.Helper()
		a, b := meshBounds(base)
		c, d := meshBounds(m)
		if a.Sub(c).Len() > 1e-9 || b.Sub(d).Len() > 1e-9 || !m.ZBuf || !m.MapDetail || meshFaces(m) <= meshFaces(base) {
			t.Fatalf("%s kind=%d variant=%d bounds %v %v -> %v %v faces %d -> %d depth=%t detail=%t", env, kind, v, a, b, c, d, meshFaces(base), meshFaces(m), m.ZBuf, m.MapDetail)
		}
		for _, part := range m.Parts {
			for _, f := range part.F {
				for _, q := range f.P {
					if z := q.X + q.Y + q.Z; math.IsInf(z, 0) || math.IsNaN(z) {
						t.Fatalf("%s non-finite vertex", env)
					}
				}
			}
		}
		if v == 1 {
			raster := zbufRaster(planRender(m, colonySpriteScale, true, .23))
			visible := 0
			for i := 3; i < len(raster.pix); i += 4 {
				if raster.pix[i] != 0 {
					visible++
				}
			}
			if visible < 3 {
				t.Fatalf("Invisible %s kind=%d", env, kind)
			}
		}
	}
	count := 0
	for _, p := range sfPlanets {
		s := colonyLandscapeFor(p.Key)
		for v := 0; v < 3; v++ {
			w, h := 1.1, 1.9
			if s.style == "zikikar" {
				w, h = 2, 3.6
			}
			if s.style == "jungle" {
				w, h = 1.5, 2.1
			}
			setPlanet(p.Key)
			raw := func() *Mesh { return sfPlantMesh(p.Plant, p.PlantA, p.PlantB, v) }
			inside := colonyFitMesh(raw(), .33, .48)
			outside := colonyFitMesh(raw(), w, h)
			// Deliberately select another map first. Plant form, ore, snow
			// and fruit must still be computed from the colony environment.
			curPlanet = nil
			region35 = terrestrial35["norway"]
			before := region35
			compare(p.Key, -1, v, inside, colonyFitMesh(colonyPlant36(p, v), .33, .48))
			compare(p.Key, -2, v, colonyFitMesh(sfOreMesh(p.Ore, v), .69, .3), colonyFitMesh(colonyOre36(p, p.Ore, v), .69, .3))
			m := colonySceneryMesh(p.Key, -5, v)
			compare(p.Key, -5, v, outside, m)
			compare(p.Key, -6, v, colonyFitMesh(sfOreMesh(p.Ore, v), 1.9, .65+.3*float64(v)), colonySceneryMesh(p.Key, -6, v))
			if curPlanet != nil || before != region35 {
				t.Fatalf("Modified battle during colony render %s", p.Key)
			}
			if v == 1 {
				curPlanet = sfPlanets[0]
				if !reflect.DeepEqual(m, colonySceneryMesh(p.Key, -5, v)) {
					t.Fatalf("Colony changed with previous battle %s", p.Key)
				}
			}
			count += 4
		}
	}
	t.Logf("%d planet definitions, %d envelope/detail checks, %d raster checks", len(sfPlanets), count, count/3)
}
