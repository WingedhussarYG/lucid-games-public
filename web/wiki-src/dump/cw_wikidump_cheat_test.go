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
		for _, s := range helpLines {
			if strings.HasPrefix(s, "[치트]") {
				intro[l.Code] = tr(s)
			}
		}
		for _, c := range sfCheatHelp {
			list[l.Code] = append(list[l.Code], [2]string{sfCheatCode(c.Code), tr(c.Desc)})
		}
	}
	setLang("ko")
	b, _ := json.Marshal(map[string]any{"intro": intro, "cheats": list})
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}
