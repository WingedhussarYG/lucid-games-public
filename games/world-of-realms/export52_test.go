package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestExport52(t *testing.T) {
	path := os.Getenv("REALMS_EXPORT52")
	if path == "" {
		t.Skip("export path absent")
	}
	type td struct {
		ID       int
		Building string
		Age, Req int
	}
	defs := []td{}
	for _, d := range techDefs {
		defs = append(defs, td{d.ID, d.Bld.Name(), d.Age, d.Req})
	}
	anc := map[string][]int{}
	for _, c := range GD.Civs {
		if c.Ancient == AncientNone {
			continue
		}
		p := playerCiv(c, false, true)
		for id, on := range p.techSet {
			if on {
				anc[c.Key] = append(anc[c.Key], id)
			}
		}
	}
	b, err := json.MarshalIndent(struct {
		Camps        []Camp
		Civs         []*CivData
		Techs        map[int]*TechData
		Heroes       []campaignHeroDef
		Units        map[int]*UnitData
		Definitions  []td
		AncientTechs map[string][]int
	}{campData, GD.Civs, GD.Techs, campaignHeroes52, GD.Units, defs, anc}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
}
