package main

import (
	"os"
	"path/filepath"
	"testing"
)

func accessGame55(civ string) *Game {
	return NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 55,
		Players: []PlayerSetup{{CivKey: civ, Human: true}, {CivKey: "england", Color: 1}}})
}

func accessBuilding55(p *Player, k BKind) *Ent {
	return &Ent{T: EBuilding, BK: k, Owner: p.ID, Built: true}
}

func TestNormalModeAndSaveRestrictions55(t *testing.T) {
	g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 55, AllTech: true,
		Players: []PlayerSetup{{CivKey: "england", Human: true}, {CivKey: "francia", Color: 1}}})
	if g.S.AllTech || g.P[0].Civ.HasTech(437) {
		t.Fatal("normal mode retained full technology tree")
	}
	p := g.P[0]
	p.Age = 3
	p.Techs[437] = true
	p.Tier["knight"] = 99
	b := g.townCenter(0)
	b.BQueue = append(b.BQueue, QItem{Tech: 437, Cost: Cost{F: 200}})
	before := p.Res[0]
	file, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(filepath.Join(saveDir(), file))
	r, err := LoadGameFrom(file)
	if err != nil {
		t.Fatal(err)
	}
	if r.P[0].Techs[437] || r.P[0].Tier["knight"] > 1 || len(r.townCenter(0).BQueue) != 0 {
		t.Fatal("save restored invalid research/tier/queue")
	}
	if r.P[0].Res[0] != before+200 {
		t.Fatal("invalid queued research not refunded")
	}
	g = NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 55, AllTech: true, Sandbox: true,
		Players: []PlayerSetup{{CivKey: "england", Human: true}, {CivKey: "francia", Color: 1}}})
	if !g.S.AllTech || !g.P[0].Civ.HasTech(437) {
		t.Fatal("explicit sandbox full tree missing")
	}
}
