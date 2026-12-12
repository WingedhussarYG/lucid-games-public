package main

import (
	"math"
	"testing"
)

// A map animal that a player captures (walks up to) must stay the same animal:
// it used to turn into a person because the captured unit had no model of its own
// and fell through to the human figure.
func TestCapturedHerdKeepsAnimalModel(t *testing.T) {
	factionOrderData()
	civs := v22FamilyCivs(v22Science)
	g := NewGame(Settings{Mode: "random", MapType: sfDefaultMap, MapSize: 120, Seed: 11, Difficulty: 1,
		Players: []PlayerSetup{{CivKey: civs[0].Key, Human: true}, {CivKey: civs[1].Key, Color: 1}}})
	var w *Ent
	for _, e := range g.Kuli {
		if !e.Dead && e.T == EUnit && e.Owner == 0 && e.IsVillager() {
			w = e
			break
		}
	}
	if w == nil {
		t.Fatal("no worker for player 0")
	}
	var sheep *Ent
	for r := 1; r <= 4 && sheep == nil; r++ {
		for dx := -r; dx <= r && sheep == nil; dx++ {
			for dy := -r; dy <= r && sheep == nil; dy++ {
				sheep = g.AddNature(NSheep, int(w.X)+dx, int(w.Y)+dy, 100)
			}
		}
	}
	if sheep == nil {
		t.Fatal("no free tile next to the worker")
	}
	before := len(g.Kuli)
	g.updateHerds()
	if !sheep.Dead {
		t.Fatal("the map animal was not captured")
	}
	var got *Ent
	for _, e := range g.Kuli[before:] {
		if e.IsHerd() && e.Owner == 0 {
			got = e
		}
	}
	if got == nil {
		t.Fatal("no captured herd unit")
	}
	want := natMesh(NSheep, 0)
	m := unitMesh(got.U, g.P[0].Civ, g.P[0].Color, 0, 0, 0)
	wl, wh := meshBounds(want)
	ml, mh := meshBounds(m)
	// (the unit path draws a few curved parts with a slightly different segment count)
	near := func(a, b V3) bool {
		return math.Abs(a.X-b.X) < .05 && math.Abs(a.Y-b.Y) < .05 && math.Abs(a.Z-b.Z) < .05
	}
	if !near(wl, ml) || !near(wh, mh) {
		t.Errorf("captured animal does not look like the map animal: bounds %v-%v, want %v-%v", ml, mh, wl, wh)
	}
}
