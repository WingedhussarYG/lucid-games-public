package main

import (
	"strings"
	"testing"
)

func TestLevantDone62(t *testing.T) {
	done := map[string]bool{levantOldName62 + "/0": true, levantOldName62 + "/5": true, levantOldName62 + "/6": true, levantOldName62 + "/7": true,
		vladOldName62 + "/2": true, "잔 다르크/1": true}
	if !migrateDone62(done) {
		t.Fatal("nothing migrated")
	}
	want := map[string]bool{levantName62 + "/0": true, levantName62 + "/5": true, levantName62 + "/6": true, vladName62 + "/2": true, "잔 다르크/1": true}
	if len(done) != len(want) {
		t.Fatalf("done = %v", done)
	}
	for k := range want {
		if !done[k] {
			t.Errorf("missing %s in %v", k, done)
		}
	}
	if migrateDone62(done) {
		t.Error("second pass changed the record")
	}
}

func TestLevantCampaign62(t *testing.T) {
	ci := campIndex(t, levantName62)
	c := campData[ci]
	if len(c.Ms) != 7 || c.Ms[3].Title != "발리앙 디블랭" || c.Ms[5].Title != "문둥왕의 죽음" || c.Ms[6].Title != "예루살렘 공성전" {
		t.Fatalf("missions: %d", len(c.Ms))
	}
	if nextMissionIndex56(c, 5) != 6 || nextMissionIndex56(c, 6) != -1 {
		t.Error("mission order")
	}
	for _, s := range append(append([]*Scn{}, c.Ms...), levantRetiredScn62()) {
		if len(s.Brief) == 0 {
			t.Errorf("%s: no briefing", s.Title)
		}
		for _, b := range append(append([]string{c.Desc, s.Title}, s.Brief...), s.Guide...) {
			if strings.Contains(b, "영화") {
				t.Errorf("%s: %q", s.Title, b)
			}
		}
	}
	campIndex(t, vladName62)
}

// 이름을 바꾸고 일곱째 임무를 빼기 전의 저장도 그대로 이어서 한다.
func TestLevantOldSaves62(t *testing.T) {
	ci := campIndex(t, levantName62)
	save := func(g *Game, oldTitle string, oldMI int) string {
		for g.Time < 3 {
			g.Update(0.05)
		}
		name, err := SaveGameTo(g)
		if err != nil {
			t.Fatal(err)
		}
		rewriteSave(t, name, func(meta *SaveMeta, sg *SaveGame) {
			meta.Campaign = levantOldName62 + " — " + oldTitle
			sg.MI, sg.CampaignLegacyLevant62 = oldMI, false
		})
		return name
	}
	// 옛 8번째 임무(예루살렘 공성전) → 지금의 7번째
	g, m := campaignGameFor(t, levantName62, "예루살렘 공성전")
	name := save(g, "예루살렘 공성전", 7)
	defer DeleteSave(name)
	l, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	if lm := l.S.Campaign; lm == nil || lm.CI != ci || lm.MI != 6 || lm.Title != "예루살렘 공성전" || len(lm.Obj) != len(m.Obj) || lm.legacyLevant62 {
		t.Fatalf("siege save: %+v", l.S.Campaign)
	}
	// 옛 4번째 임무(이벨린): 제목만 바뀜
	g, _ = campaignGameFor(t, levantName62, "발리앙 디블랭")
	name2 := save(g, "이벨린", 3)
	defer DeleteSave(name2)
	for _, info := range ListSaves() {
		if info.File == name2 && info.Meta.Campaign != levantName62+" — 발리앙 디블랭" {
			t.Errorf("save list shows %q", info.Meta.Campaign)
		}
	}
	if l, err = LoadGameFrom(name2); err != nil || l.S.Campaign == nil || l.S.Campaign.MI != 3 || l.S.Campaign.Title != "발리앙 디블랭" {
		t.Fatalf("Ibelin save: %v %+v", err, l)
	}
	// 옛 7번째 임무(성 안의 방위 준비): 빠진 임무를 그대로 이어서 하고, 다음은 예루살렘 공성전
	old := loadLevantLegacy62(ci)
	name3 := save(NewGame(old.Settings(1)), levantRetired62, levantRetiredAt)
	defer DeleteSave(name3)
	l, err = LoadGameFrom(name3)
	if err != nil {
		t.Fatal(err)
	}
	lm := l.S.Campaign
	if lm == nil || lm.Title != levantRetired62 || !lm.legacyLevant62 || len(lm.Obj) != len(old.Obj) || lm.Campaign != levantName62 {
		t.Fatalf("retired mission save: %+v", lm)
	}
	if next := nextMissionIndex56(campData[ci], lm.MI); next != 6 || campData[ci].Ms[next].Title != "예루살렘 공성전" {
		t.Errorf("next mission after the retired one: %d", next)
	}
	if campData[ci].Ms[levantLegacySlot].Title != "문둥왕의 죽음" {
		t.Error("campaign table was not restored")
	}
	for i := 0; i < 40; i++ {
		l.Update(0.05)
	}
	// 다시 저장해도 같은 임무로 돌아온다
	name4, err := SaveGameTo(l)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name4)
	if l, err = LoadGameFrom(name4); err != nil || l.S.Campaign == nil || l.S.Campaign.Title != levantRetired62 {
		t.Fatalf("retired mission resave: %v", err)
	}
}
