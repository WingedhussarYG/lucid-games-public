package main

// Cheat-code export for the wiki: the in-game help's cheat list, already translated by the
// game for every language. Kept in its own file so the main dump still builds without it.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestWikiDumpCheat(t *testing.T) {
	path := os.Getenv("WIKI_DUMP_CHEAT")
	if path == "" {
		t.Skip("set WIKI_DUMP_CHEAT")
	}
	intro, list := map[string]string{}, map[string][][2]string{}
	for _, l := range langs {
		setLang(l.Code)
		lines := cheatHelpLines()
		intro[l.Code] = lines[0]
		for _, s := range lines[1:] {
			code, desc, _ := strings.Cut(s, " — ")
			list[l.Code] = append(list[l.Code], [2]string{code, desc})
		}
	}
	setLang("ko")
	b, _ := json.Marshal(map[string]any{"intro": intro, "cheats": list})
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}
