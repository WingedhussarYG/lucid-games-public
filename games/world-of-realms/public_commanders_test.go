package main

import "testing"

func TestPublicCommandersAndPages(t *testing.T) {
	g := publicTestGame(2, "aruen_plain")
	for _, c := range GD.Civs {
		commander := publicCommanders[c.Key]
		if commander == 0 || GD.Units[commander] == nil || !c.HasUnit(commander) {
			t.Fatal(c.Key, "commander")
		}
		castleUnits := 0
		for _, line := range LinesFor(c) {
			if lineAtB(c, line, BCastle) {
				castleUnits++
				if line.Tiers[0][0] != commander || !line.Hero {
					t.Fatal(c.Key, "fortress", line)
				}
			}
			if id := publicAdmirals[c.Key]; id != 0 && line.Tiers[0][0] == id && !lineAtB(c, line, BDock) {
				t.Fatal(c.Key, "port")
			}
			if c.IsUU(line.Tiers[0][0]) && !lineAtB(c, line, line.Bld) {
				t.Fatal(c.Key, "unique", line)
			}
		}
		if castleUnits != 1 {
			t.Fatal(c.Key, castleUnits)
		}
	}
	p := g.P[0]
	p.Age = 3
	p.Res = [4]float64{2000, 2000, 2000, 2000}
	b := accessBuilding55(p, BCastle)
	b.HP = 100
	g.Ents = append(g.Ents, b)
	id := publicCommanders[p.Civ.Key]
	if !g.CmdTrain(p, b, id, false) || g.CmdTrain(p, b, id, false) {
		t.Fatal("commander limit")
	}
	h := &HUD{}
	cmds := []Cmd{}
	for i := 0; i < 34; i++ {
		cmds = append(cmds, Cmd{Name: itoa(i), Pos: i})
	}
	seen := map[string]bool{}
	for page := 0; page < 3; page++ {
		out := h.pageCmds(append([]Cmd(nil), cmds...), Cmd{Name: "del", Pos: 14})
		for _, c := range out {
			if c.Pos < 13 {
				seen[c.Name] = true
			}
			if c.Pos == 13 {
				c.Do()
			}
			if c.Pos > 14 {
				t.Fatal("page overflow")
			}
		}
	}
	if len(seen) != 34 {
		t.Fatal(len(seen))
	}
	t.Logf("%d civilizations and %d officer entries; 34 commands in 3 pages", len(GD.Civs), len(publicCommanders)+len(publicAdmirals))
}

func TestPublicHistoricalResearch(t *testing.T) {
	g := publicTestGame(2, "aruen_plain")
	if g == nil || GD.Techs[437] == nil || GD.Techs[437].Name != "활깍지 조련" {
		t.Fatal("활깍지 조련")
	}
	for _, civ := range []string{"goguryeo", "baekje", "silla", "siam_realm"} {
		c := GD.CivByKey[civ]
		if c == nil && civ == "siam_realm" {
			c = GD.CivByKey["Siam"]
		}
		if c == nil || len(c.UT) != 2 {
			t.Fatalf("historical technology list missing for %s", civ)
		}
		for _, study := range c.UT {
			if !c.HasTech(study.ID) || GD.Techs[study.ID] == nil || GD.Techs[study.ID].Name != study.Name {
				t.Fatalf("missing historical technology %s", study.Name)
			}
		}
	}
}
