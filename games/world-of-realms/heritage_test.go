package main

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func TestHeritagePeriodSites(t *testing.T) {
	for text, year := range map[string]int{"": 0, "기원전 326": -326, "기원전 3세기": -250, "9세기 전반": 850, "1040": 1040, "1592–1598": 1592} {
		if y := missionHeritageYear(text); y != year {
			t.Errorf("%q gives %d, want %d", text, y, year)
		}
	}
	for _, e := range []struct{ key, date string }{
		{"angkor_realm", "1040"}, {"paurava", "기원전 326"}, {"haedong", "1592"}, {"norse", "9세기 전반"}, {"shuhan", "223"}, {"bulgaria", "1278"}, {"nusantara", "1330"},
	} {
		stock := GD.CivByKey[e.key]
		g := &Game{P: []*Player{{Civ: stock}}}
		applyCampaignHeritage(g, &Mission{Civ: e.key, Year: e.date})
		local := g.P[0].Civ
		if local == stock || stock.heritageYear != 0 || local.Wonder.Recipe != periodSites[e.key].recipe || local.Wonder.Name == stock.Wonder.Name {
			t.Errorf("mission site was not isolated for %s: %+v", e.key, local.Wonder)
		}
		if bldSize(stock, BWonder) != bldSize(local, BWonder) || heritageIconVariant(stock) == heritageIconVariant(local) {
			t.Errorf("wrong footprint or cache key for %s", e.key)
		}
		a, b := NewMesh(), NewMesh()
		wonderMesh(a, stock, playerColors[0])
		wonderMesh(b, local, playerColors[0])
		if geometryDigest(a) == geometryDigest(b) {
			t.Errorf("same mesh for %s", e.key)
		}
		count := 0
		for _, p := range b.Parts {
			count += len(p.F)
			for _, f := range p.F {
				for _, v := range f.P {
					if math.IsNaN(v.X+v.Y+v.Z) || v.X < -0.3 || v.X > 5.3 || v.Y < -0.3 || v.Y > 5.3 || v.Z < -0.3 || v.Z > 6 {
						t.Fatalf("site %s outside wonder space: %v", e.key, v)
					}
				}
			}
		}
		if count < 1000 || count > 7000 {
			t.Errorf("%s: %d faces outside the wonder budget", e.key, count)
		}
	}
}

func TestHeritageWestBaraySave(t *testing.T) {
	var mission *Mission
	for i, c := range campData {
		if c.Civ != "angkor_realm" {
			continue
		}
		for j, s := range c.Ms {
			if s.Year == "1040" {
				mission = buildMission(i, j)
			}
		}
	}
	if mission == nil {
		t.Fatal("West Baray is missing")
	}
	objective := false
	for _, o := range mission.scn.Objs {
		if o.Kind == "wonder" && !o.Optional && strings.Contains(o.Text, "수문") {
			objective = true
		}
	}
	if !objective {
		t.Fatal("West Baray needs the mandatory wonder objective")
	}
	stock := GD.CivByKey["angkor_realm"]
	g := NewGame(mission.Settings(1))
	file, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer storageRemove(filepath.Join(saveDir(), file))
	loaded, err := LoadGameFrom(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, game := range []*Game{g, loaded} {
		c := game.P[game.Human].Civ
		if c.Wonder.Recipe != "west_baray" || c.heritageYear != 1040 || stock.Wonder.Name == c.Wonder.Name {
			t.Errorf("lost project state in %s", c.Wonder.Name)
		}
	}
	for _, year := range []string{"1002", "1022", "1120"} {
		control := &Game{P: []*Player{{Civ: stock}}}
		applyCampaignHeritage(control, &Mission{Civ: stock.Key, Year: year})
		if control.P[0].Civ.Wonder != stock.Wonder {
			t.Errorf("Baray leaked into %s", year)
		}
	}
}

func TestHeritageNamesAndCaptions(t *testing.T) {
	for key, s := range heritageSites {
		if c := GD.CivByKey[key]; c.Wonder.Name != s.name || c.Wonder.Recipe != s.recipe {
			t.Errorf("missing %s", key)
		}
	}
	if GD.CivByKey["arauco"].Wonder.Name != "체마물 목상 언덕" {
		t.Error("Chemamüll should be wooden")
	}
	for _, l := range langs[1:] {
		cat := map[string]string{}
		localiseHeritage(l.Code, cat)
		for _, v := range heritageNotes {
			if cat[v] == "" {
				t.Errorf("%s caption %s", l.Code, v)
			}
		}
		for _, items := range []map[string]heritageSite{heritageSites, periodSites} {
			for _, site := range items {
				if cat[site.name] == "" {
					t.Errorf("%s site %s", l.Code, site.name)
				}
			}
		}
	}
}

func TestHeritageArchitecture(t *testing.T) {
	for _, tc := range []struct {
		key           string
		k             BKind
		first, second int
	}{
		{"norse", BMonastery, 851, 1120}, {"haedong", BTownCenter, 1592, 1777}, {"bengal", BMonastery, 834, 1490}, {"caliphate", BMonastery, 1187, 1490}, {"rajput", BCastle, 1191, 1460},
		{"daiviet", BCastle, 1288, 1418}, {"tamil", BCastle, 1023, 1510}, {"hindsultan", BCastle, 1526, 1590}, {"jurchen_jin", BWonder, 1160, 1300},
		{"castile", BWonder, 1500, 1760}, {"reich", BWonder, 1250, 1928}, {"comuni", BWonder, 1500, 1840}, {"burgundy", BWonder, 1455, 1720},
		{"poland", BWonder, 1350, 1715}, {"heptarchy", BWonder, 980, 1670}, {"lakedaimon", BWonder, -440, 250},
	} {
		c := *GD.CivByKey[tc.key]
		c.heritageYear = tc.first
		a := geometryDigest(buildingMesh(tc.k, &c, playerColors[0], 3))
		c.heritageYear = tc.second
		b := geometryDigest(buildingMesh(tc.k, &c, playerColors[0], 3))
		if a == b {
			t.Errorf("%s %s ignores period", tc.key, tc.k.Name())
		}
	}
	for _, key := range []string{"georgia", "sicily"} {
		c := GD.CivByKey[key]
		if geometryDigest(buildingMeshV(BHouse, c, playerColors[0], 2, 0)) == geometryDigest(buildingMeshV(BHouse, c, playerColors[0], 2, 1)) {
			t.Errorf("%s house has no terrain or roof variant", key)
		}
	}
}
