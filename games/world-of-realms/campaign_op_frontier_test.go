package main

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func solveFrontier(o *operation, id string) {
	g := o.g
	move := func(name, at string) {
		if e := g.byLabel(name); e != nil {
			p := o.at(at)
			e.X, e.Y = p.X, p.Y
			e.Ord = OIdle
			e.Path = nil
		}
	}
	add := func(at string, n int, unit string) {
		p := o.at(at)
		g.spawnGroup(0, unitID(g.P[0].Civ, unit), n, int(p.X), int(p.Y))
	}
	switch o.ci*100 + o.ch {
	case 7802:
		o.v["choice:signal"] = 2
		add("0.43,0.41", 4, "spear")
		add("0.52,0.54", 4, "spear")
		move("키트부카", "0.49,0.46")
	case 8504:
		if o.count("0.55,0.38", 11) < 4 {
			add("0.55,0.38", 7, "hoplite")
		}
	case 8612:
		switch id {
		case "refuge":
			for i := 1; i <= 12; i++ {
				move(fmt.Sprintf("성밖 주민 %d", i), "home")
			}
		case "pass":
			if o.count("0.73,0.24", 10) < 5 {
				add("0.73,0.24", 8, "hoplite")
			}
		case "envoy":
			for i := 1; i <= 12; i++ {
				move(fmt.Sprintf("성밖 주민 %d", i), "0.85,0.16")
			}
			move("항복 사절", "0.85,0.16")
		}
	case 8702:
		if id == "east" {
			g.P[0].Res[0] += 500
			o.v["choice:pay"] = 2
		} else if id == "supply" {
			g.P[0].Res[0] += 1200
			o.v["choice:ration"] = 2
		}
	case 8703:
		if id == "release" {
			o.v["choice:group"] = 1
		} else {
			move("로마 교섭 사절", "home")
			for i := 1; i <= 8; i++ {
				move(fmt.Sprintf("석방 포로 %d", i), "home")
			}
		}
	case 8801:
		if id == "signals" {
			move("제갈량", "0.38,0.44")
			add("0.41,0.8", 6, "trireme")
		} else {
			move("제갈량", "home")
			add("0.17,0.8", 5, "trireme")
		}
	}
}
func TestOperationTitles(t *testing.T) {
	expected := map[[2]int]string{{1, 2}: "생루에서 투렐까지", {26, 3}: "왕에게 남겨 둔 물 한 잔", {26, 4}: "예루살렘 공방전", {46, 7}: "노량의 북소리", {87, 2}: "군단이 황제를 세우는 날", {87, 3}: "황제의 빈 안장"}
	// Hash of all 521 ordered mission IDs, campaign names and titles in
	// the .16 public atlas. Undoing precisely the six changes must match it.
	prior := sha256.New()
	for ci, c := range campData {
		for mi, s := range c.Ms {
			fmt.Fprintf(prior, "m%d-%d\t%s\t%s\n", ci+1, mi+1, c.Name, originalMissionTitle(c.Name, s.Title))
		}
	}
	if fmt.Sprintf("%x", prior.Sum(nil)) != "e184d706eff45ce472ddb09acf44b55c8c4298c535b437fd16528922efb9fb2e" {
		t.Fatal("unapproved public campaign or title change")
	}
	if len(publicTitleChanges) != 6 {
		t.Fatal("only six approved titles")
	}
	for k, title := range expected {
		if campData[k[0]].Ms[k[1]-1].Title != title {
			t.Fatal(k, title)
		}
	}
	if campData[21].Ms[3].Title != "예루살렘" || campData[22].Ms[6].Title != "예루살렘 공성전" {
		t.Fatal("unrelated siege renamed")
	}
	for _, r := range publicTitleChanges {
		meta := SaveMeta{Campaign: r.Campaign + " — " + r.Original}
		if !migrateSaveMeta(&meta) || meta.Campaign != r.Campaign+" — "+r.KO {
			t.Fatal(meta)
		}
		for _, code := range []string{"en", "es", "ja", "zh", "fr", "de"} {
			tr := map[string]string{}
			localisePublicMissionTitles(code, tr)
			if tr[r.KO] == "" {
				t.Fatal(code, r)
			}
		}
	}
}
func TestOperationBranches(t *testing.T) {
	for _, ci := range []int{78, 85, 86, 87, 88} {
		for mi, s := range campData[ci].Ms {
			active := false
			for _, a := range s.Objs {
				active = active || a.Kind == "event" && !a.Optional
			}
			if !active {
				continue
			}
			m := buildMission(ci, mi)
			g := NewGame(m.Settings(1))
			for i := 0; i < 50 && !g.Over; i++ {
				autoSolve(g, m)
				g.Time += 20
				g.rebuildGrid()
				scnTick(g, m)
			}
			if !g.Over || !strings.HasPrefix(g.WinText, "승리") {
				t.Errorf("%s %v %s", s.Title, m.Obj, g.WinText)
			}
		}
	}
}
func TestOperationReturnAndLegacy(t *testing.T) {
	m := buildMission(87, 2)
	g := NewGame(m.Settings(1))
	for i := 0; i < 2; i++ {
		autoSolve(g, m)
		g.Time += 10
		g.rebuildGrid()
		scnTick(g, m)
	}
	if !m.op.done("release") || g.Over {
		t.Fatal("freed is not returned", m.Obj)
	}
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer storageRemove(filepath.Join(saveDir(), name))
	loaded, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	ro := loaded.S.Campaign.op
	if ro == nil || ro.v["prisoners"] != 4 || ro.v["choice:group"] != 1 {
		t.Fatal("lost negotiation")
	}
	loaded.Time = 721
	scnTick(loaded, ro.m)
	if !strings.HasPrefix(loaded.WinText, "패배") {
		t.Fatal("missed deadline")
	}
	old := operationLoad(SaveGame{CI: 87, MI: 2, RulesRevision: 61})
	if !old.classicOps || old.objIndex("ransom") < 0 || old.objIndex("parley") != -1 {
		t.Fatal("legacy convoy changed")
	}
	oldPy := operationLoad(SaveGame{CI: 86, MI: 11, RulesRevision: 61})
	if oldPy.Civ != "silla" || buildMission(86, 11).Civ != "goguryeo" {
		t.Fatal("wrong side on resume")
	}
}
func TestOperationCarry(t *testing.T) {
	g := NewGame(buildMission(76, 6).Settings(1))
	o := g.S.Campaign.op
	if o.ch != 4 {
		t.Fatal("display order")
	}
	o.remember("landing", 1)
	c := Config{}
	c.recordOperations(g)
	if len(c.Operations) > 0 {
		t.Fatal("reward before victory")
	}
	g.win(teamOf(g.P[0]), "")
	c.recordOperations(g)
	s := buildMission(76, 3).Settings(1)
	s.Operations = operationHistory(c.Operations, s.Campaign)
	if NewGame(s).S.Campaign.op.past("landing") != 1 {
		t.Fatal("lost chapter bonus")
	}
	if len(operationHistory(c.Operations, buildMission(86, 11))) != 0 {
		t.Fatal("reward leaked across campaigns")
	}
}
