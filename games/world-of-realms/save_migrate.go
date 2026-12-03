package main

// 이전 비공개판 세이브(.rsav)를 공개판 이름으로 옮긴다.
// 변환표는 해시 키만 담는다: key = hex(sha256("lucid-migrate/v1/world-of-realms/" + 종류 + "/" + 옛 값))[:20].
// 세이브 안의 옛 값을 같은 방식으로 해시해 찾고, 공개판과 같은 값(숫자 유닛 ID 등)은 그대로 둔다.

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
)

// 웹 모듈의 migrate-private.mjs 와 같은 표를 쓴다.
//
//go:embed web/migrate/world-of-realms-v1.json
var saveMigrateJSON []byte

var (
	saveMigrateOnce  sync.Once
	saveMigrateTable map[string]string
)

const saveMigratePrefix = "lucid-migrate/v1/world-of-realms/"

func migrateLookup(kind, value string) (string, bool) {
	saveMigrateOnce.Do(func() {
		var t struct{ Keys map[string]string }
		_ = json.Unmarshal(saveMigrateJSON, &t)
		saveMigrateTable = t.Keys
	})
	sum := sha256.Sum256([]byte(saveMigratePrefix + kind + "/" + value))
	v, ok := saveMigrateTable[hex.EncodeToString(sum[:])[:20]]
	return v, ok
}

// migrateLabel: 캠페인 이름표를 통째로(캠페인 번호 범위) 찾고, 없으면 "세력 이름 + 바뀐 건물 꼬리"로 나눠 바꾼다.
func migrateLabel(ci int, s string) (string, bool) {
	scope := strconv.Itoa(ci) + "\x1f"
	if n, ok := migrateLookup("label", scope+s); ok {
		return n, true
	}
	for j := 1; j < len(s); j++ {
		if suf, ok := migrateLookup("suffix", s[j:]); ok {
			head := s[:j]
			if n, ok := migrateLookup("label", scope+head); ok {
				head = n
			}
			return head + suf, true
		}
	}
	return "", false
}

// saveMigration: 변환 결과(바꾼 값 수, 공개판에 대응이 없어 버리거나 대체한 값 수)
type saveMigration struct {
	Converted, Dropped int
}

// isPrivateSave: 공개판에 없는 문명 키가 변환표에 있으면 이전 비공개판 세이브다.
func isPrivateSave(sg *SaveGame) bool {
	keys := []string{}
	for _, p := range sg.Players {
		keys = append(keys, p.CivKey)
	}
	for _, p := range sg.S.Players {
		keys = append(keys, p.CivKey)
	}
	for _, k := range keys {
		if GD.CivByKey[k] == nil {
			if _, ok := migrateLookup("civ", k); ok {
				return true
			}
		}
	}
	return false
}

// migratePrivateSave: 비공개판 세이브면 문명·맵·계열·연구 키를 공개판 값으로 바꾼다.
func migratePrivateSave(meta *SaveMeta, sg *SaveGame) (saveMigration, bool) {
	var r saveMigration
	if !isPrivateSave(sg) {
		return r, false
	}
	conv := func(kind string, v *string) {
		if n, ok := migrateLookup(kind, *v); ok {
			*v = n
			r.Converted++
		}
	}
	civ := func(v *string) {
		conv("civ", v)
		if GD.CivByKey[*v] == nil && len(GD.Civs) > 0 {
			*v = GD.Civs[0].Key // 대응이 없는 문명: 첫 문명으로 대체
			r.Dropped++
		}
	}
	for i := range sg.S.Players {
		civ(&sg.S.Players[i].CivKey)
	}
	conv("map", &sg.S.MapType)
	conv("map", &sg.MapKind)
	for i := range sg.Players {
		p := &sg.Players[i]
		civ(&p.CivKey)
		if p.Tier != nil {
			tier := make(map[string]int, len(p.Tier))
			for k, v := range p.Tier {
				conv("line", &k)
				tier[k] = max(tier[k], v)
			}
			p.Tier = tier
		}
		if p.Techs != nil {
			techs := make(map[int]bool, len(p.Techs))
			for id, done := range p.Techs {
				if n, ok := migrateLookup("tech", strconv.Itoa(id)); ok {
					if v, err := strconv.Atoi(n); err == nil {
						id = v
						r.Converted++
					}
				}
				techs[id] = techs[id] || done
			}
			p.Techs = techs
		}
	}
	label := func(v *string) {
		if n, ok := migrateLabel(sg.CI, *v); ok {
			*v = n
			r.Converted++
		}
	}
	for i := range sg.Ents {
		e := &sg.Ents[i].E
		for j := range e.BQueue {
			conv("line", &e.BQueue[j].Line)
		}
		if e.CheatUnit != "" {
			conv("unitname", &e.CheatUnit)
			if u := GD.Units[sg.Ents[i].UID]; u != nil {
				e.CheatUnit = u.Name
			}
		}
		if e.Label != "" {
			label(&e.Label)
		}
		if GD.Units[sg.Ents[i].UID] == nil && sg.Ents[i].UID != 0 {
			r.Dropped++
		}
	}
	if sg.HasCamp {
		for i := range sg.Players {
			label(&sg.Players[i].Name)
		}
	}
	if len(sg.Flags) > 0 {
		flags := make(map[string]bool, len(sg.Flags))
		for k, v := range sg.Flags {
			if j := strings.LastIndex(k, ":"); j >= 0 {
				if n, ok := migrateLabel(sg.CI, k[j+1:]); ok {
					k = k[:j+1] + n
					r.Converted++
				}
			}
			flags[k] = flags[k] || v
		}
		sg.Flags = flags
	}
	sg.Msgs = nil // 옛 이름이 든 알림 기록은 비운다
	if sg.S.Campaign != nil {
		m := sg.S.Campaign
		old := m.Campaign
		conv("campaign", &m.Campaign)
		conv("civ", &m.Civ)
		if n, ok := migrateLookup("mission", old+"\x1f"+m.Title); ok {
			m.Title = n
			r.Converted++
		}
	}
	if meta != nil {
		migrateSaveMeta(meta)
		if sg.HasCamp {
			for i, p := range meta.Players {
				if j := strings.LastIndex(p, " ("); j >= 0 {
					if n, ok := migrateLabel(sg.CI, p[:j]); ok {
						meta.Players[i] = n + p[j:]
					}
				}
			}
		}
	}
	return r, true
}

// migrateSaveMeta: 저장 목록에 보이는 이름(맵·문명·캠페인)을 공개판 이름으로 바꾼다.
// 공개판 세이브는 표에 걸리지 않으므로 그대로다.
func migrateSaveMeta(meta *SaveMeta) bool {
	changed := false
	conv := func(kind string, v *string) {
		if n, ok := migrateLookup(kind, *v); ok {
			*v, changed = n, true
		}
	}
	conv("map", &meta.MapType)
	conv("civname", &meta.Civ)
	for i, s := range meta.Players {
		if j := strings.LastIndex(s, " ("); j >= 0 && strings.HasSuffix(s, ")") {
			name := s[j+2 : len(s)-1]
			conv("civname", &name)
			meta.Players[i] = s[:j] + " (" + name + ")"
		}
	}
	if camp, title, ok := strings.Cut(meta.Campaign, " — "); ok {
		oldCamp := camp
		conv("campaign", &camp)
		if n, ok := migrateLookup("mission", oldCamp+"\x1f"+title); ok {
			title, changed = n, true
		}
		meta.Campaign = camp + " — " + title
	}
	return changed
}
