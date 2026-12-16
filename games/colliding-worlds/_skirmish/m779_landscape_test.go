package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestSkirmishLandscapeModels(t *testing.T) {
	tacLoad()
	prev, old := curPlanet, xteOld
	defer func() { curPlanet, xteOld = prev, old }()
	xteOld = false
	// The menu order, public IDs, names and categories of .28, including random choices.
	digest := sha256.New()
	registered := map[string]bool{}
	for _, mt := range mapTypes {
		fmt.Fprintf(digest, "%s\t%s\t%s\n", mt.Key, mt.Name, mapDefOf(mt.Key).Cat)
		registered[mt.Key] = true
	}
	if fmt.Sprintf("%x", digest.Sum(nil)) != "f120a7e894348c5eb4a7bade84a673a392b37471110028f68caa4641fbd094b0" {
		t.Error("public map catalogue changed")
	}

	check := func(tag string, m *Mesh, floor int) {
		t.Helper()
		if m == nil || !m.ZBuf || !m.MapDetail || meshFaces(m) < floor {
			t.Fatalf("missing landscape detail: %s (minimum %d)", tag, floor)
		}
		for _, part := range m.Parts {
			for _, f := range part.F {
				for _, q := range f.P {
					if v := q.X + q.Y + q.Z; math.IsNaN(v) || math.IsInf(v, 0) {
						t.Fatalf("invalid point %s", tag)
					}
				}
				if len(f.P) < 3 || f.P[1].Sub(f.P[0]).Cross(f.P[2].Sub(f.P[0])).Len() < 1e-11 {
					t.Fatalf("degenerate face %s %v", tag, f.P)
				}
			}
		}
		for _, zoom := range []float64{.65, 1.6} {
			plan := planRender(m, zoom, false, 0)
			if plan.lod {
				t.Fatalf("low detail at %.2f: %s", zoom, tag)
			}
			raw := zbufRaster(plan)
			visible := 0
			for i := 3; i < len(raw.pix); i += 4 {
				if raw.pix[i] > 0 {
					visible++
				}
			}
			if visible < 3 {
				t.Errorf("invisible sprite at %.2f: %s", zoom, tag)
			}
		}
	}

	earth := strings.Fields("iberia mideast texas byzantium caucasus blacksea aralsea westafrica hornofafrica amazon siberia levant mexico egypt china anatolia britain france italy norway eastsea centralamerica india indochina caribbean korea aegean japan megarandom nomad basidek")
	for _, key := range earth {
		setPlanet(key)
		if !registered[key] || curPlanet != nil {
			t.Fatalf("terrestrial map binding changed: %s", key)
		}
	}
	for k, n := range []int{1250, 820, 1150, 510} {
		for v := 0; v < 3; v++ {
			check(fmt.Sprintf("tree %d/%d", k, v), treeMesh(k, v), n)
		}
	}
	for v := 3; v < 6; v++ {
		check("autumn", treeMesh(0, v), 1250)
	}
	for k, n := range map[NatKind]int{NGold: 550, NStone: 550, NBerry: 900, NSheep: 1200, NDeer: 820, NBoar: 850, NRelic: 295, NMonument: 400, NCarcass: 135} {
		for v := 0; v < 3; v++ {
			check(fmt.Sprintf("resource %d/%d", k, v), natMesh(k, v), n)
		}
	}
	for v := 0; v < 4; v++ {
		for i := 0; i < 3; i++ {
			check("fish", v17FishMesh(i, v), 320)
		}
		for k, n := range []int{50, 260, 130, 130, 370, 180} {
			check(fmt.Sprintf("doodad %d/%d", k, v), doodadMesh(k, v), n)
		}
	}
	sites := strings.Fields("p_foburor e_ice p_tosime p_ludipar p_simupa p_pagumaz p_vireluk e_senike p_zezofal p_pebivo c_canyon")
	for _, key := range sites {
		setPlanet(key)
		if !registered[key] || curPlanet == nil {
			t.Fatalf("missing %s", key)
		}
		for v := 0; v < 12; v++ {
			m := treeMesh(v/3, v%3)
			check(fmt.Sprintf("%s/%d", key, v), m, 500)
			lo, hi := meshBounds(m)
			if math.Max(math.Max(-lo.X, -lo.Y), math.Max(hi.X, hi.Y)) > .62 || hi.Z > 2.45 {
				t.Errorf("fibre sprite extends outside plot: %s/%d %v %v", key, v, lo, hi)
			}
		}
	}
	t.Logf("landscape paths: %d terrestrial, %d special sites", len(earth), len(sites))
}
