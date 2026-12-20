package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestCampaign19Names(t *testing.T) {
	done := map[string]bool{"잔 다르크/2": true}
	for old, now := range campaignAliases19 {
		done[old+"/0"], done[old+"/2"], done[now+"/2"] = true, false, true
		meta := SaveMeta{Campaign: old + " — 예전 저장"}
		if !migrateSaveMeta(&meta) || meta.Campaign != now+" — 예전 저장" || migrateSaveMeta(&meta) {
			t.Fatal(old, meta.Campaign)
		}
	}
	migrateCampaignNames19(done)
	migrateCampaignNames19(done)
	if !done["잔 다르크/2"] || len(done) != 1+2*len(campaignAliases19) {
		t.Fatal(done)
	}
	for _, now := range campaignAliases19 {
		if !done[now+"/0"] || !done[now+"/2"] {
			t.Fatal(now, done)
		}
	}
	for old, now := range map[string]string{
		"살라딘 — 왕에게 남겨 둔 물 한 잔": "살라딘 — 하틴의 물 한 잔",
		"살라딘 — 왕에게 남겨둔 물 한 잔":  "살라딘 — 하틴의 물 한 잔",
		"임진왜란 — 명량":            "임진왜란 — 명량, 울부짖는 바다",
		"임진왜란 — 한산도":           "임진왜란 — 날개를 펼친 학",
	} {
		meta := SaveMeta{Campaign: old}
		if !migrateSaveMeta(&meta) || meta.Campaign != now || migrateSaveMeta(&meta) {
			t.Fatal(old, meta.Campaign)
		}
	}
}

func TestCampaign19Progress(t *testing.T) {
	ci := campIndex(t, goguryeoCampaign19)
	key := func(i int) string { return fmt.Sprintf("%s/%d", goguryeoCampaign19, i) }
	for mi, next := range []int{0, 1, 2, 3, 3, 4, 4, 5, 6, 7, 8, -1} {
		legacy := operationLoad(SaveGame{CI: ci, MI: mi, OperationRevision: 1, RulesRevision: 61})
		code := fmt.Sprintf("GK%02d", mi+1)
		if mi == 11 {
			code = "GK12D"
		}
		if legacy == nil || !legacy.legacyGoguryeo19 || legacy.scn.Code56 != code || legacy.completionKey19() != key(mi) || legacy.nextIndex19() != next {
			t.Fatalf("legacy mission %d did not resume in the correct chapter", mi+1)
		}
	}
	for mi, old := range []int{1, 2, 3, 5, 7, 8, 9, 10, 11} {
		current := buildMission(ci, mi)
		original := operationLoad(SaveGame{CI: ci, MI: old, RulesRevision: 61})
		if current.Map != original.Map || current.seed() != original.seed() {
			t.Fatal("changed battlefield", current.Title, original.Title)
		}
		next := mi + 1
		if mi == 8 {
			next = -1
		}
		if current.completionKey19() != key(old) || current.nextIndex19() != next || current.scn.Code56 != fmt.Sprintf("GK%02d", old+1) {
			t.Fatal("current mission", mi+1, current.completionKey19(), current.nextIndex19(), current.scn.Code56)
		}
	}
	for _, invalid := range []SaveGame{{CI: ci, MI: 9, GoguryeoNine: true}, {CI: ci, MI: 12}, {CI: ci, MI: -1}, {CI: len(campData)}} {
		if operationLoad(invalid) != nil {
			t.Fatal("invalid save index", invalid.CI, invalid.MI)
		}
	}
}

func TestCampaign19RoundTrip(t *testing.T) {
	ci := campIndex(t, goguryeoCampaign19)
	for _, tc := range []struct {
		slot            int
		legacy, classic bool
		code, civ       string
	}{
		{11, true, true, "GK12", "silla"},
		{11, true, false, "GK12D", "goguryeo"},
		{6, true, false, "GK07", "goguryeo"},
		{4, false, false, "GK08", "goguryeo"},
		{8, false, false, "GK12", "silla"},
	} {
		t.Run(fmt.Sprintf("%s_%d", tc.code, tc.slot), func(t *testing.T) {
			rev := 1
			if tc.classic {
				rev = 0
			}
			m := operationLoad(SaveGame{CI: ci, MI: tc.slot, GoguryeoNine: !tc.legacy, RulesRevision: 61, OperationRevision: rev})
			g := NewGame(m.Settings(1))
			m.fired[777] = 2
			m.Obj[0].Done = true
			if !tc.classic {
				m.op.v["test19"] = 17
			}
			name, err := SaveGameTo(g)
			if err != nil {
				t.Fatal(err)
			}
			defer DeleteSave(name)
			loaded, err := LoadGameFrom(name)
			if err != nil {
				t.Fatal(err)
			}
			got := loaded.S.Campaign
			if got == nil || got.MI != tc.slot || got.scn.Code56 != tc.code || got.Civ != tc.civ || got.Map != m.Map || got.seed() != m.seed() || got.legacyGoguryeo19 != tc.legacy || got.classicOps != tc.classic || got.nextIndex19() != m.nextIndex19() {
				t.Fatal("wrong campaign restored")
			}
			if got.fired[777] != 2 || len(got.Obj) != len(m.Obj) || !got.Obj[0].Done || got.Obj[0].Text != m.Obj[0].Text {
				t.Fatal("lost objectives or events")
			}
			if tc.classic {
				if got.op != nil {
					t.Fatal("classic save started a newer operation")
				}
			} else if got.op == nil || got.op.ch != tc.slot+1 || got.op.v["test19"] != 17 {
				t.Fatal("operation state did not resume")
			}
			if tc.code == "GK12D" {
				got.Obj[0].Done = false
				for i := 0; i < 50 && !loaded.Over; i++ {
					autoSolve(loaded, got)
					loaded.Time += 20
					loaded.rebuildGrid()
					scnTick(loaded, got)
				}
				if !loaded.Over || !strings.HasPrefix(loaded.WinText, "승리") {
					t.Fatal(got.Obj, loaded.WinText)
				}
			}
		})
	}
}
