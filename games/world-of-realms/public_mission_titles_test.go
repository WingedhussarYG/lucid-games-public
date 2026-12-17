package main

import (
	"strings"
	"testing"
)

// Compare the real seed and save key against the pre-rename campaign data.
// No dependence on display order, which can differ from the storage index.
func TestPublicMissionTitles(t *testing.T) {
	if len(publicNames) != len(publicTitleChanges) || len(originalNames) != len(publicTitleChanges) {
		t.Fatal("duplicate mission aliases")
	}
	newTitles := map[string]bool{}
	for _, r := range publicTitleChanges {
		if newTitles[r.KO] || r.KO == r.Original {
			t.Fatalf("duplicate title %s", r.KO)
		}
		newTitles[r.KO] = true
		c := campData[campIndex(t, r.Campaign)]
		matches := 0
		for mi, s := range c.Ms {
			if s.Title == r.Original {
				t.Errorf("old menu entry %s", r.Original)
			}
			if s.Title != r.KO {
				continue
			}
			matches++
			m := buildMission(campIndex(t, c.Name), mi)
			old := &Mission{Campaign: c.Name, Title: r.Original}
			if m.Title != r.KO || m.seed() != old.seed() {
				t.Errorf("mission or seed changed for %s", r.KO)
			}
			meta := SaveMeta{Campaign: c.Name + " — " + r.Original}
			if !migrateSaveMeta(&meta) || meta.Campaign != c.Name+" — "+r.KO || migrateSaveMeta(&meta) {
				t.Errorf("legacy save label %s", meta.Campaign)
			}
		}
		if matches != 1 {
			t.Errorf("%s matched %d records", r.KO, matches)
		}
	}
	// A shared geographic label in a different campaign must remain untouched.
	meta := SaveMeta{Campaign: "제1차 십자군 — 예루살렘"}
	if migrateSaveMeta(&meta) || meta.Campaign != "제1차 십자군 — 예루살렘" {
		t.Fatal(meta.Campaign)
	}
	prev := curLang
	defer setLang(prev)
	for _, lang := range langs {
		setLang(lang.Code)
		seen := map[string]bool{}
		for title := range newTitles {
			translated := T(title)
			if translated == "" || seen[translated] || curLang != lang.Code || (curLang != "ko" && (hasHangul(translated) || hasHangul(T(title+" — 임무 완수!")))) {
				t.Errorf("%s %s => %s", lang.Code, title, translated)
			}
			if !strings.Contains(T(title+" — 임무 완수!"), translated) {
				t.Errorf("missing victory title %s (%s)", title, lang.Code)
			}
			seen[translated] = true
		}
	}
}

func TestPublicMissionOldSaveRoundTrips(t *testing.T) {
	for _, r := range publicTitleChanges {
		g, m := campaignGameFor(t, r.Campaign, r.KO)
		name, err := SaveGameTo(g)
		if err != nil {
			t.Fatal(err)
		}
		rewriteSave(t, name, func(meta *SaveMeta, sg *SaveGame) {
			meta.Campaign = r.Campaign + " — " + r.Original
		})
		loaded, err := LoadGameFrom(name)
		DeleteSave(name)
		if err != nil {
			t.Fatal(r.KO, err)
		}
		restored := loaded.S.Campaign
		if restored == nil || restored.CI != m.CI || restored.MI != m.MI || restored.Title != r.KO || loaded.S.Seed != g.S.Seed || len(restored.Obj) != len(m.Obj) {
			t.Fatalf("old save did not resume %s", r.KO)
		}
	}
}
