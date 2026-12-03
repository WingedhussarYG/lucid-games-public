package main

import "testing"

func publicTestGame(players int, key string) *Game {
	s := Settings{Mode: "random", MapType: key, MapSize: 80, Seed: 71, Difficulty: 0}
	for i := 0; i < players; i++ {
		s.Players = append(s.Players, PlayerSetup{CivKey: "francia", Human: i == 0, Color: i})
	}
	return NewGame(s)
}

func TestPublicReserveAndResearch(t *testing.T) {
	g := publicTestGame(2, "aruen_plain")
	if len(reserveUnits) != 12 || len(publicStudies) != 14 {
		t.Fatal("public roster size")
	}
	for _, r := range reserveUnits {
		u := GD.Units[r.id]
		if u == nil || u.Name != r.name {
			t.Fatalf("missing reserve unit %d", r.id)
		}
		if _, ok := g.Cheat(0, r.code); !ok {
			t.Fatal(r.code)
		}
		found := false
		for _, e := range g.Ents {
			if e.T == EUnit && e.U == u && e.CheatUnit == u.Name {
				found = true
				break
			}
		}
		if !found {
			t.Fatal("spawn", r.code)
		}
		m := specialMesh(u, g.P[0].Civ, g.P[0].Color, .1, .2, true)
		shot, ok := reserveProjectile(u)
		if m == nil || len(m.Parts) == 0 || !ok || shot != r.projectile {
			t.Fatal("render or projectile", r.name)
		}
	}
	for _, c := range GD.Civs {
		primary, exchange := publicFields(c)
		for _, s := range publicStudies {
			want := s.field == 0 || s.field == primary || s.field == exchange && s.stage < 2
			if c.techSet[s.id] != want {
				t.Fatalf("%s %d", c.Key, s.id)
			}
		}
		p := Player{Civ: c, Techs: map[int]bool{}}
		end := 97202 + 10*primary
		other := 97200 + 10*exchange
		if publicPrerequisite(&p, end) != other {
			t.Fatal("secondary prerequisite", c.Key)
		}
		p.Techs[other] = true
		if publicPrerequisite(&p, end) != 0 {
			t.Fatal("completed prerequisite", c.Key)
		}
	}
}

func TestPublicCampaignStarts(t *testing.T) {
	chapters := 0
	roads := 0
	for ci, c := range campData {
		if !c.RecoveredHistory && c.Name != "예루살렘 왕국의 방어전" {
			continue
		}
		for mi := range c.Ms {
			m := buildMission(ci, mi)
			g := NewGame(m.Settings(0))
			if len(m.Obj) == 0 || len(g.P) < 2 || len(g.Ents) == 0 || g.Map.W < 64 {
				t.Fatalf("empty mission %s %d", c.Name, mi)
			}
			g.Update(.05)
			if c.RecoveredHistory {
				chapters++
			} else {
				roads++
			}
		}
	}
	if chapters != 297 || roads != 8 {
		t.Fatalf("started %d historical and %d Jerusalem chapters", chapters, roads)
	}
}

func TestPublicMaps(t *testing.T) {
	if len(publicLandforms) != 47 {
		t.Fatal("map catalog size")
	}
	for _, m := range publicLandforms {
		for _, n := range []int{2, 4, 8} {
			g := publicTestGame(n, m.key)
			if g.Map.W != 80 || len(g.P) != n || len(g.Map.T) != g.Map.W*g.Map.H {
				t.Fatalf("%s (%d players)", m.key, n)
			}
			for _, p := range g.P {
				found := false
				for _, e := range g.Ents {
					if e.Owner == p.ID && e.T == EUnit {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("empty start %s (%d players), player %d", m.key, n, p.ID)
				}
			}
		}
	}
}

func TestPublicPreservedHistoricalStarts(t *testing.T) {
	campaigns, chapters := 0, 0
	for ci, c := range campData {
		if c.RecoveredHistory || c.Name == "예루살렘 왕국의 방어전" {
			continue
		}
		campaigns++
		for mi := range c.Ms {
			m := buildMission(ci, mi)
			g := NewGame(m.Settings(1))
			if len(g.P) < 2 || len(g.Ents) == 0 {
				t.Fatalf("empty mission %s / %d", c.Name, mi)
			}
			chapters++
		}
	}
	if campaigns == 0 || chapters == 0 {
		t.Fatal("independent historical campaigns missing")
	}
	t.Logf("preserved %d additional campaigns and %d mission starts; loaded %d civilizations", campaigns, chapters, len(GD.Civs))
}

func TestPublicAISelectsResearch(t *testing.T) {
	game := publicTestGame(2, "aruen_plain")
	player := game.P[1]
	player.Res = [4]float64{2000, 2000, 2000, 2000}
	ai := player.AI
	if ai == nil {
		t.Fatal("missing computer player")
	}
	state := ai.scan(game, player)
	ai.research(game, player, state)
	tc := game.townCenter(player.ID)
	found := false
	for _, q := range tc.BQueue {
		if q.Tech == 97200 {
			found = true
		}
	}
	if !found {
		t.Fatal("computer did not queue its initial public research")
	}
	for _, s := range publicStudies {
		if _, ok := aiTechPrio[s.id]; !ok {
			t.Fatal("AI lacks a public research priority", s.id)
		}
	}
}

func TestPublicHighlandHerd(t *testing.T) {
	g := publicTestGame(2, "aruen_plain")
	p := g.P[1]
	before := fieldFood(p, BPasture)
	p.Techs[97201] = true
	if fieldFood(p, BPasture)-before != 2*pastureAnimal {
		t.Fatal("warehouse tags did not expand a new herd")
	}
	m := NewMesh()
	pastureMesh(m, styleOf(p.Civ), p.Color, 2, pastureBase)
	if len(m.Parts) < 3 || GD.Blds[pastureDataID].Name != "고원 방목지" {
		t.Fatal("highland pasture")
	}
	for _, id := range []int{techDomestic, techPastoralism, techTranshum} {
		if GD.Techs[id] != nil || techByID[id] != nil {
			t.Fatalf("retired technology %d still active", id)
		}
	}
}
