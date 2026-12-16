package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"testing"
)

func landmarkGame30(t *testing.T, key string, size, count int) *Game {
	t.Helper()
	s := Settings{Mode: "random", FactionFamily: v22Science, MapType: key, MapSize: size, Difficulty: 1, Seed: 2027}
	for i := 0; i < count; i++ {
		s.Players = append(s.Players, PlayerSetup{CivKey: v22FamilyCivs(v22Science)[0].Key, Color: i})
	}
	g := NewGame(s)
	if g.Map.Kind != key {
		t.Fatalf("%s generated %s", key, g.Map.Kind)
	}
	return g
}

// Check markers from the actual maps, including the two versions of the coastal fort.
// The summit must be unique: ordinary crags should never acquire the canopy.
func TestSkirmishDistinctLandmarks(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	type landmark struct {
		k, v     int8
		minFaces int
		height   float64
	}
	for _, world := range []struct {
		key   string
		sites []landmark
	}{
		{"p_buturov", []landmark{{mkRainkeep, 1, 12000, .32}}},
		{"p_fepesep", []landmark{{mkTifelit, redcoastCapital251, 7800, .33}, {mkTifelit, redcoastGate251, 3500, .33}}},
		{"p_fogarof", []landmark{{mkDeremevCrag251, 0, 14000, 1.23}, {mkDeremevPorubul251, 0, 14000, 1.46}}},
		{"p_podugap", []landmark{{mkFrostward, 24, 3500, 1.34}, {mkPlaguehostWall, -1, 1500, .34}, {mkPlaguehostGate, -1, 1700, .50}}},
		{"p_supidar", []landmark{{mkTemplePrime, 0, 1300, .66}}},
		{"p_gabosil", []landmark{{mkThresholdTower, 0, 7400, 1.80}}},
	} {
		g := landmarkGame30(t, world.key, 144, 4)
		for _, spec := range world.sites {
			count := 0
			for _, o := range g.megas {
				if o.K != spec.k || (spec.v >= 0 && o.V != spec.v) || (spec.k == mkDeremevCrag251 && o.H != 0) {
					continue
				}
				count++
				m := megaMesh(curPlanet, o)
				top := 0.
				for _, p := range m.Parts {
					for _, face := range p.F {
						for _, v := range face.P {
							if z := v.X + v.Y + v.Z; math.IsNaN(z) || math.IsInf(z, 0) {
								t.Fatal("nonfinite geometry", world.key, o)
							}
							top = math.Max(top, v.Z)
						}
					}
				}
				if !m.ZBuf || !m.MapDetail || meshFaces(m) < spec.minFaces || top < spec.height*float64(o.FP) || top > megaHeight(o) {
					t.Errorf("%s %+v faces=%d peak=%.3f bounds=%.3f", world.key, o, meshFaces(m), top, megaHeight(o))
				}
			}
			if count == 0 || (spec.v >= 0 && count != 1) {
				t.Errorf("%s marker %d/%d appeared %d times", world.key, spec.k, spec.v, count)
			}
		}
	}
}

// Check the original homes after reshaping the mainland.
// Validate starts independently of the regenerated resources and surface relief.
func TestSkirmishCoastStarts(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	starts := map[string][][2]int{}
	for _, n := range []int{96, 120, 144, 168, 200} {
		for count := 2; count <= 8; count++ {
			g := landmarkGame30(t, "p_fepesep", n, count)
			key := fmt.Sprintf("%d-%d", n, count)
			for _, p := range g.P {
				c := g.townCenter(p.ID)
				if c == nil {
					t.Fatal("missing start", key, p.ID)
				}
				starts[key] = append(starts[key], [2]int{int(c.CX()), int(c.CY())})
			}
			if len(starts[key]) != count {
				t.Fatal(key, starts[key])
			}
			for _, o := range g.megas {
				if o.K != mkTifelit || o.V != redcoastGate251 {
					continue
				}
				x := int(o.X) + int(o.FP)/2
				for dy := -1; dy <= 1; dy++ {
					i := g.Map.I(x, int(o.Y)+int(o.FP)/2+dy)
					if g.Map.Occ[i] == megaOcc || !isLandT(g.Map.T[i]) {
						t.Errorf("blocked south gate %s", key)
					}
				}
			}
		}
	}
	raw, err := json.Marshal(starts)
	if err != nil {
		t.Fatal(err)
	}
	// Town centres from 2.5.2-public.29, seed 2027.
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "8d31377fa5208d0d69b45d42c5fe9a2b9d4d31ce6fa008d829cf238ff67e4c19" {
		t.Errorf("changed starts: %s", raw)
	}
}

// Inspect the final landmark, after both placement and rendering transforms.
// The only offset allowed on the reference geometry is the summit position.
func TestSkirmishSummitGeometry(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	ref := NewMesh()
	deremevWorldTree27(ref, 0)
	for _, tc := range []struct{ n, span int }{{96, 31}, {120, 39}, {144, 47}, {168, 55}, {200, 65}} {
		g := landmarkGame30(t, "p_fogarof", tc.n, 4)
		o := g.megas[0]
		if o.K != mkDeremevCrag251 || o.V != 0 || o.H != 0 || summitDrawSpan(o) != float64(tc.span) {
			t.Fatal("wrong summit", tc, o)
		}
		m := megaMesh(curPlanet, o)
		base := len(m.Parts) - len(ref.Parts)
		if base <= 0 {
			t.Fatal("missing rock or tree", tc)
		}
		var origin V3
		points := 0
		for i, p := range ref.Parts {
			part := m.Parts[base+i]
			if len(p.F) != len(part.F) || p.Layer != part.Layer {
				t.Fatal("tree topology", tc, i)
			}
			for j, src := range p.F {
				face := part.F[j]
				if len(src.P) != len(face.P) || src.M != face.M || src.C != face.C {
					t.Fatal("tree face", tc, i, j)
				}
				for k, v := range src.P {
					q := v.Mul(float64(tc.span))
					q.Z = math.Max(0, q.Z)
					if points == 0 {
						origin = face.P[k].Sub(q)
					}
					if face.P[k].Sub(origin.Add(q)).Len() > 1e-9 {
						t.Fatalf("deformed tree at %d, part %d face %d point %d", tc.n, i, j, k)
					}
					points++
				}
			}
		}
		if points != 25186 || origin.Z <= 0 {
			t.Fatal("incomplete or unseated tree", tc, points, origin)
		}
		t.Logf("size=%d span=%d faces=%d face vertices=%d", tc.n, tc.span, meshFaces(ref), points)
	}
}

// Project the full mesh, including its relief offset, at the actual camera
// limits. A tall tree can otherwise exist but be impossible to see in full.
func TestSkirmishSummitCamera(t *testing.T) {
	tacLoad()
	prev := curPlanet
	defer func() { curPlanet = prev }()
	for _, size := range mapSizes {
		g := landmarkGame30(t, "p_fogarof", size.N, 4)
		o, ok := summitCamera(g)
		if !ok {
			t.Fatal("missing summit", size.N)
		}
		x, y := float64(o.X)+float64(o.FP)/2, float64(o.Y)+float64(o.FP)/2
		cx, cy := projIso(v3(x, y, g.Map.groundZ(x, y)))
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
			fit := mapZoomFloor(g, w, h, base) * base
			r := Renderer{W: w, H: h, S: fit, CamX: cx, CamY: (minY+maxY)/2 + .08*float64(h)/fit}
			r.ClampCam(g)
			first, last := (minY-r.CamY)*fit+float64(h)*.5, (maxY-r.CamY)*fit+float64(h)*.5
			if first < .08*float64(h) || last > .78*float64(h) || extent*fit > .49*float64(w) {
				t.Errorf("clipped %v %d %g %g", dims, size.N, first, last)
			}
			r.S = base
			r.CamY = -1e5
			r.ClampCam(g)
			if (minY-r.CamY)*r.S+float64(h)*.5 < .08*float64(h) {
				t.Fatal("cannot pan to canopy", size.N, dims)
			}
		}
	}
	coast := landmarkGame30(t, "p_fepesep", 144, 4)
	r := Renderer{S: 1, W: 1280, H: 720, CamY: -500}
	r.ClampCam(coast)
	if r.CamY != 0 || mapZoomFloor(coast, 1280, 720, 1) != .45 {
		t.Fatal("unrelated camera changed")
	}
}
