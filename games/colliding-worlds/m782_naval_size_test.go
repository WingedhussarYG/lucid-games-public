package main

import (
	"math"
	"testing"
)

// Verify the exact path used by the sprite cache, including age overrides.
// In particular, pre-measuring the concept pack alone misses period hulls.
func TestSkirmishMaritimeDimensions(t *testing.T) {
	tacLoad()
	old := bakedOff
	defer func() { bakedOff = old }()
	pc := hexc(0x3c84c0)
	check := func(key string, m *Mesh, want V3, dir float64) {
		if dir != 0 {
			m.Transform(func(p V3) V3 { return rotZ(p, -dir) })
		}
		lo, hi := meshBounds(m)
		got := hi.Sub(lo)
		d := got.Sub(want)
		if !(math.Abs(d.X) <= .000006 && math.Abs(d.Y) <= .000006 && math.Abs(d.Z) <= .000006) {
			t.Fatalf("%s fallback=%v: dimensions %v, want %v", key, bakedOff, got, want)
		}
	}
	seen := map[int]bool{}
	ships, piers := 0, 0
	for _, s := range sfUnitByID {
		if s.f == nil || s.U == nil || s.f.civ == nil || len(s.f.Units) == 0 {
			continue
		}
		c := s.f.civ
		id := s.f.Units[0].ID
		if !seen[id] {
			seen[id] = true
			for age := 0; age <= 3; age++ {
				dim, ok := publicDockDimensions(id, age)
				if !ok {
					t.Fatal("missing pier dimensions", s.f.Key, age)
				}
				check(s.f.Key, buildingMesh(BDock, c, pc, age), dim, 0)
				piers++
			}
		}
		dim, ok := publicShipDimensions(s)
		expected := !s.U.Fly && (s.U.Cat == "ship" || s.Bld == BDock || s.Role == RTransport)
		if ok != expected {
			t.Fatal("maritime classification", s.Key, ok)
		}
		if !ok {
			continue
		}
		ships++
		h, r := s.U.SFH, s.U.Radius
		for _, cold := range []bool{true, false} {
			bakedOff = cold
			// Request a moving pose first. Do not calibrate on a moving pose.
			_ = unitMesh(s.U, c, pc, .3, 1, 1)
			check(s.Key, unitMesh(s.U, c, pc, .73, 0, 0), dim, .73)
		}
		if h != s.U.SFH || r != s.U.Radius {
			t.Fatal("simulation size changed", s.Key)
		}
	}
	if ships != 366 || piers != 284 {
		t.Fatalf("vessels %d, dock models %d", ships, piers)
	}
	t.Logf("verified %d vessels in both render paths and %d age-specific piers", ships, piers)
}
