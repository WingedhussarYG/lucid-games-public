package main

import (
	"math"
	"reflect"
	"testing"
)

// Reconstruct the old marker in the save stream. No terrain migration is
// necessary: the original footprint continues to define the world centre.
func TestSkirmishLegacySummitCamera(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	for _, k := range []string{"HOME", "XDG_CONFIG_HOME", "APPDATA"} {
		t.Setenv(k, t.TempDir())
	}
	for _, size := range mapSizes {
		g := landmarkGame30(t, "p_fogarof", size.N, 4)
		current, ok := summitCamera(g)
		if !ok || g.megas[0] != current {
			t.Fatal("missing modern summit", size.N)
		}
		n := float64(size.N)
		fp := math.Round(n * .311)
		legacy := megaObj{K: mkTerovak, FP: int8(fp), Big: true,
			X: int16(math.Round(n*.646 - fp/2)), Y: int16(math.Round(n*.169 - fp/2))}
		g.megas[0] = legacy
		if size.N == 144 && len(g.megas) > 1 {
			g.megas[0], g.megas[1] = g.megas[1], g.megas[0]
		}
		file, err := SaveGameTo(g)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := LoadGameFrom(file)
		if err != nil {
			t.Fatal(err)
		}
		o, ok := summitCamera(loaded)
		if !ok || o != legacy || summitRenderMarker(o).FP != current.FP ||
			summitDrawSpan(o) != summitDrawSpan(current) || megaHeight(o) != megaHeight(current) {
			t.Fatalf("legacy summit mismatch on %d: %+v vs %+v", size.N, o, current)
		}
		modern := &Game{Map: g.Map, megas: []megaObj{current}}
		x, y := float64(o.X)+fp/2, float64(o.Y)+fp/2
		cx, cy := projIso(v3(x, y, loaded.Map.groundZ(x, y)))
		minY, maxY, extent := cy, cy, 0.
		for _, part := range megaMesh(curPlanet, o).Parts {
			for _, face := range part.F {
				for _, p := range face.P {
					u, v := projIso(p)
					extent = math.Max(extent, math.Abs(u))
					minY = math.Min(minY, cy+v)
					maxY = math.Max(maxY, cy+v)
				}
			}
		}
		for _, dims := range [][2]int{{1320, 775}, {1280, 720}, {1920, 1080}, {1024, 640}, {800, 390}} {
			w, h := dims[0], dims[1]
			base := math.Max(.7, float64(h)/1080*1.3)
			floor := mapZoomFloor(loaded, w, h, base)
			if floor != mapZoomFloor(modern, w, h, base) || floor >= .45 {
				t.Errorf("legacy zoom %d %v %g", size.N, dims, floor)
			}
			fit := floor * base
			r := Renderer{W: w, H: h, S: fit, CamX: cx, CamY: cy}
			r.relief.world = loaded.Map
			r.ClampCam(loaded)
			first, last := (minY-r.CamY)*fit+float64(h)*.5, (maxY-r.CamY)*fit+float64(h)*.5
			if first < .08*float64(h) || last > .78*float64(h) || (extent+math.Abs(cx-r.CamX))*fit > .49*float64(w) {
				t.Errorf("legacy clipped %d %v %g %g", size.N, dims, first, last)
			}
			r.S, r.CamY = base, -1e5
			r.ClampCam(loaded)
			if (minY-r.CamY)*r.S+float64(h)*.5 < .08*float64(h) {
				t.Errorf("cannot pan to legacy canopy %d %v", size.N, dims)
			}
			// Even when the base is off screen the crown must stay in the draw list.
			drawn := false
			for _, d := range r.visibleSpiresMega(loaded, &Player{NoFog: true}) {
				if d.s.mega != mkTerovak {
					continue
				}
				drawn = true
				want := spireDraw{s: cityTower{mega: current.K, fp: current.FP, h: current.H, v: current.V}}
				zb := len(zoomBuckets) - 1
				if spireZB(d, zb) != spireZB(want, zb) {
					t.Errorf("different sprite resolution for legacy tree %d", size.N)
				}
			}
			if !drawn {
				t.Errorf("legacy canopy culled %d %v", size.N, dims)
			}
		}
		if !reflect.DeepEqual(g.megas, loaded.megas) || !reflect.DeepEqual(g.Map.Occ, loaded.Map.Occ) ||
			!reflect.DeepEqual(g.Map.T, loaded.Map.T) || !reflect.DeepEqual(g.Map.Relief, loaded.Map.Relief) {
			t.Errorf("legacy terrain or markers changed %d", size.N)
		}
		loaded.Map.Kind = "p_fepesep"
		if mapZoomFloor(loaded, 1280, 720, 1) != .45 {
			t.Error("legacy marker on unrelated map changed zoom")
		}
	}
}
