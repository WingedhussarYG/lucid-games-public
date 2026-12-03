package main

import "testing"

// 시대가 오르면 이미 지은 건물의 시대(그림)도 따라 바뀐다.
func TestAgeUpdatesBuildings(t *testing.T) {
	g := wallTestGame(t)
	p := g.P[0]
	house := g.PlaceBuilding(0, BHouse, 44, 44, true)
	found := g.PlaceBuilding(0, BBarracks, 48, 44, false)
	if house.Age != 0 {
		t.Fatalf("house age %d, want 0", house.Age)
	}
	g.setAge(p, 1)
	if house.Age != 1 || found.Age != 1 {
		t.Errorf("after feudal: house %d foundation %d, want 1", house.Age, found.Age)
	}
	g.quietAge(p, 3)
	if house.Age != 3 {
		t.Errorf("after imperial: house %d, want 3", house.Age)
	}
	if other := g.townCenter(1); other != nil && other.Age == 3 {
		t.Errorf("other player's buildings changed age")
	}
}
