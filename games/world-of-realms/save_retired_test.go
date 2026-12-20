package main

import (
	"bytes"
	"compress/gzip"
	"encoding/gob"
	"path/filepath"
	"strconv"
	"testing"
)

// 이전 공개판(6.0.2-public.9 이전)이 쓰던 이름 → 되살린 실제 역사 이름 (표의 pcampaign·pmission·plabel 표본)
var retiredPublicSamples = []struct{ kind, old, now string }{
	{"pcampaign", "루아르에서 랭스까지", "잔 다르크"},
	{"pcampaign", "초원의 통일과 대원정", "칭기즈 칸"},
	{"pcampaign", "아이유브 왕조의 성전", "살라딘"},
	{"pcampaign", "스코틀랜드의 봉기", "윌리엄 월리스"},
	{"pcampaign", "갈리아 전쟁과 내전", "카이사르"},
	{"pcampaign", "호엔슈타우펜의 이탈리아 원정", "바르바로사"},
	{"pcampaign", "훈 제국의 서진", "아틸라"},
	{"pcampaign", "왈라키아의 군주", vladName62},
	{"pcampaign", vladOldName62, vladName62},
	{"pcampaign", levantOldName62, levantName62},
	{"pmission", "예루살렘 왕국의 방어전\x1f이벨린", "발리앙 디블랭"},
	{"pcampaign", "강동의 3대", "손씨 가문"},
	{"pcampaign", "남이탈리아의 노르만 기사들", "오트빌 가문"},
	{"pcampaign", "페텍스바툰의 백 년", "도스 필라스"},
	{"pcampaign", "아마존강의 첫 항해", "엘도라도"},
	{"pmission", "루아르에서 랭스까지\x1f오를레앙 포위 해제", "오를레앙의 처녀"},
	{"pmission", "호엔슈타우펜의 이탈리아 원정\x1f작센 공작의 실각", "사자공의 몰락"},
	{"pmission", "훈 제국의 서진\x1f마우리아쿰의 결전", "카탈라우눔 평원"},
	{"pmission", "아이유브 왕조의 성전\x1f하틴 전투", "하틴의 뿔"},
	{"pmission", "테노치티틀란의 마지막 날들\x1f둑길 위의 탈출", "슬픈 밤"},
	{"pmission", "예루살렘 왕국의 방어전\x1f몽기사르의 접근로", "몽기사르"},
	{"pmission", "예루살렘 왕국의 방어전\x1f여울의 교두보", "야곱의 여울"},
	{"pmission", "예루살렘 왕국의 방어전\x1f왕위 계승기의 호송", "하틴 그 이후"},
	{"pmission", "예루살렘 왕국의 방어전\x1f예루살렘 방어선", "예루살렘 공성전"},
}

func campIndex(t *testing.T, name string) int {
	t.Helper()
	for ci, c := range campData {
		if c.Name == name {
			return ci
		}
	}
	t.Fatalf("campaign %q missing", name)
	return -1
}

// 표의 이전 공개판 항목은 모두 지금 캠페인·임무 이름으로 이어진다.
func TestRetiredPublicNamesTable(t *testing.T) {
	titles := map[string]bool{}
	for _, c := range campData {
		titles[c.Name] = true
		for _, s := range c.Ms {
			titles[c.Name+"\x1f"+s.Title] = true
		}
	}
	for _, x := range retiredPublicSamples {
		got, ok := migrateLookup(x.kind, x.old)
		if !ok || got != x.now {
			t.Errorf("%s %q -> %q, %v; want %q", x.kind, x.old, got, ok, x.now)
		}
	}
	ci := campIndex(t, "상·하 이집트의 통일")
	if got, ok := migrateLookup("plabel", strconv.Itoa(ci)+"\x1f노포차 왕"); !ok || got != "스콜피온 왕" {
		t.Errorf("hero label: %q %v", got, ok)
	}
	// 되살린 이름(캠페인·임무·인물 이름표·지도 열쇠)은 어떤 종류의 항목에도 걸리지 않는다.
	for ci, c := range campData {
		for _, kind := range []string{"campaign", "pcampaign"} {
			if v, ok := migrateLookup(kind, c.Name); ok {
				t.Errorf("current campaign %q is rewritten by %s to %q", c.Name, kind, v)
			}
		}
		for _, s := range c.Ms {
			for _, kind := range []string{"mission", "pmission"} {
				if v, ok := migrateLookup(kind, c.Name+"\x1f"+s.Title); ok {
					t.Errorf("current mission %q / %q is rewritten by %s to %q", c.Name, s.Title, kind, v)
				}
			}
			for _, h := range s.Heroes {
				for _, kind := range []string{"label", "plabel"} {
					if v, ok := migrateLookup(kind, strconv.Itoa(ci)+"\x1f"+h.Name); ok {
						t.Errorf("current hero %q (campaign %d) is rewritten by %s to %q", h.Name, ci, kind, v)
					}
				}
			}
		}
	}
	for _, k := range []string{"lombardia", "acropolis", "budapest", "cenotes", "africanclearing", "kilimanjaro", "mongolia", "yucatan",
		"atacama", "alpinelakes", "mediterranean", "baltic", "scandinavia", "pacificislands"} {
		if v, ok := migrateLookup("map", k); ok {
			t.Errorf("real-place map %s is rewritten to %s", k, v)
		}
	}
	for _, name := range []string{"예니체리", "숙련 예니체리", "사무라이", "거북선", "카라벨 선", "트레뷰셋 투석기", "망고넬 투석기", "스콜피온 노포", "허스칼", "맘루크"} {
		if v, ok := migrateLookup("unitname", name); ok {
			t.Errorf("restored unit %s is rewritten to %s", name, v)
		}
	}
	// 이전 공개판의 지도 열쇠는 그대로 찾아지고 실제 지명으로 보인다.
	for k, want := range map[string]string{"bashul_bay": "지중해", "drasen_confluence": "부다페스트", "sarien_plain": "롬바르디아",
		"karaun_shelf": "킬리만자로", "nubiar_grove": "몽골", "heron_isles": "태평양 섬"} {
		if d := mapDefOf(k); d.Key != k || mapName(k) != want {
			t.Errorf("previous public map %s shows %q, want %q", k, mapName(k), want)
		}
	}
	// 저장 목록: 이전 공개판 이름은 바뀌고, 지금 이름은 그대로 남는다.
	meta := SaveMeta{Campaign: "루아르에서 랭스까지 — 오를레앙 포위 해제", MapType: "bashul_bay"}
	if !migrateSaveMeta(&meta) || meta.Campaign != "잔 다르크 — 생루에서 투렐까지" || meta.MapType != "bashul_bay" {
		t.Errorf("retired meta: %+v", meta)
	}
	if migrateSaveMeta(&meta) || meta.Campaign != "잔 다르크 — 생루에서 투렐까지" {
		t.Errorf("restored meta rewritten: %+v", meta)
	}
}

func rewriteSave(t *testing.T, name string, fix func(*SaveMeta, *SaveGame)) {
	t.Helper()
	path := filepath.Join(saveDir(), name)
	data, err := storageRead(path)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	dec := gob.NewDecoder(zr)
	var meta SaveMeta
	var sg SaveGame
	if err := dec.Decode(&meta); err != nil {
		t.Fatal(err)
	}
	if err := dec.Decode(&sg); err != nil {
		t.Fatal(err)
	}
	fix(&meta, &sg)
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	enc := gob.NewEncoder(zw)
	if err := enc.Encode(meta); err != nil {
		t.Fatal(err)
	}
	if err := enc.Encode(sg); err != nil {
		t.Fatal(err)
	}
	zw.Close()
	if err := storageWrite(path, buf.Bytes()); err != nil {
		t.Fatal(err)
	}
}

// 이전 공개판 형식의 세이브(옛 인물 이름표·캠페인 이름·지도 열쇠)를 불러오면 실제 역사 이름으로 보인다.
func TestRetiredPublicSaveLoads(t *testing.T) {
	g, m := campaignGameFor(t, "상·하 이집트의 통일", "두 땅의 왕들")
	for g.Time < 5 {
		g.Update(0.05)
	}
	if g.byLabel("스콜피온 왕") == nil {
		t.Fatal("hero missing before save")
	}
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	heroes := 0
	rewriteSave(t, name, func(meta *SaveMeta, sg *SaveGame) {
		for i := range sg.Ents {
			if sg.Ents[i].E.Label == "스콜피온 왕" {
				sg.Ents[i].E.Label = "노포차 왕"
				heroes++
			}
		}
		if sg.Flags == nil {
			sg.Flags = map[string]bool{}
		}
		sg.Flags["captured56:노포차 왕"] = true
		meta.Campaign = m.Campaign + " — " + m.Title
	})
	if heroes == 0 {
		t.Fatal("no hero label in the save")
	}
	l, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	if l.byLabel("스콜피온 왕") == nil || l.byLabel("노포차 왕") != nil {
		t.Error("hero label was not restored")
	}
	if !l.Flags["captured56:스콜피온 왕"] || l.Flags["captured56:노포차 왕"] {
		t.Errorf("flags not restored: %v", l.Flags)
	}
	if l.S.Campaign == nil || l.S.Campaign.Campaign != "상·하 이집트의 통일" {
		t.Error("campaign not resumed")
	}

	// 무작위 지도 판: 이전 공개판 지도 열쇠와 캠페인 이름이 든 목록 정보
	g2 := NewGame(Settings{Mode: "random", MapType: "bashul_bay", MapSize: 96, Seed: 4, Players: []PlayerSetup{{CivKey: GD.Civs[0].Key, Human: true}, {CivKey: GD.Civs[1].Key, Color: 1}}})
	for g2.Time < 5 {
		g2.Update(0.05)
	}
	name2, err := SaveGameTo(g2)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name2)
	rewriteSave(t, name2, func(meta *SaveMeta, sg *SaveGame) {
		meta.Campaign = "아이유브 왕조의 성전 — 하틴 전투"
	})
	var found bool
	for _, s := range ListSaves() {
		if s.File == name2 {
			found = true
			if s.Meta.Campaign != "살라딘 — 왕에게 남겨 둔 물 한 잔" || mapName(s.Meta.MapType) != "지중해" {
				t.Errorf("listed meta %+v (%s)", s.Meta, mapName(s.Meta.MapType))
			}
		}
	}
	if !found {
		t.Fatal("save not listed")
	}
	l2, err := LoadGameFrom(name2)
	if err != nil || l2.Map.Kind != "bashul_bay" || mapName(l2.Map.Kind) != "지중해" || len(l2.Ents) == 0 {
		t.Fatalf("previous public map save: %v", err)
	}
	for l2.Time < 10 {
		l2.Update(0.05)
	}
}
