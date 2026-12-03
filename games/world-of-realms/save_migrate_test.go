package main

import (
	"encoding/json"
	"regexp"
	"testing"
)

// 변환표는 해시 키와 공개판 값만 담고, 공개판 문명을 모두 덮어야 한다.
func TestPublicSaveMigrateTable(t *testing.T) {
	var tab struct {
		V    int
		Civs []string
		Keys map[string]string
	}
	if err := json.Unmarshal(saveMigrateJSON, &tab); err != nil || tab.V != 1 {
		t.Fatalf("table: %v v=%d", err, tab.V)
	}
	if len(tab.Civs) != len(GD.Civs) {
		t.Fatalf("civs %d want %d", len(tab.Civs), len(GD.Civs))
	}
	values := map[string]bool{}
	hexKey := regexp.MustCompile(`^[0-9a-f]{20}$`)
	for k, v := range tab.Keys {
		if !hexKey.MatchString(k) || v == "" {
			t.Fatalf("bad entry %q", k)
		}
		values[v] = true
	}
	for i, c := range GD.Civs {
		if tab.Civs[i] != c.Key || !values[c.Key] {
			t.Fatalf("civ %d %s not covered", i, c.Key)
		}
	}
	// 공개판 값은 표에 걸리지 않고 그대로 통과한다.
	for _, c := range GD.Civs {
		if _, ok := migrateLookup("civ", c.Key); ok {
			t.Fatalf("public civ %s is remapped", c.Key)
		}
	}
	sg := &SaveGame{Players: []SavePlayer{{CivKey: GD.Civs[0].Key}}, MapKind: "x"}
	if _, ok := migratePrivateSave(nil, sg); ok || sg.Players[0].CivKey != GD.Civs[0].Key {
		t.Fatal("public save must pass through")
	}
}
