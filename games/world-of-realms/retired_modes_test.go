package main

import (
	"testing"
)

// Empire Wars, King of the Hill and Turbo Random Map left the public skirmish setup in 6.0.2-public.10. Games saved
// in them before still load and finish (their rules stay); nothing offers them for a new game.
func TestRetiredModesNotOffered(t *testing.T) {
	for _, k := range []string{"empirewars", "koth", "turbo"} {
		if offeredMode(k) {
			t.Errorf("%s still offered", k)
		}
		for _, m := range gameModes {
			if m.Key == k {
				t.Errorf("%s in the setup list", k)
			}
		}
		if modeName(k) == k {
			t.Errorf("%s: an old save would show no mode name", k)
		}
	}
	if len(gameModes) != 9 || !offeredMode("random") || !offeredMode(tacMode) {
		t.Fatalf("offered modes: %d", len(gameModes))
	}
	// a setup remembered with a retired mode starts as Random Map
	c := defaultConfig()
	c.Mode = "koth"
	if !offeredMode(c.Mode) {
		c.Mode = "random"
	}
	if c.Mode != "random" {
		t.Fatal("config fallback")
	}
	// translations of the names remain for old saves
	old := curLang
	defer setLang(old)
	for _, l := range langs[1:] {
		setLang(l.Code)
		for _, m := range retiredModes {
			if hasHangul(T(m.Name)) {
				t.Errorf("%s: %s untranslated", l.Code, m.Key)
			}
		}
	}
}

func TestRetiredModeSavesLoadAndFinish(t *testing.T) {
	for _, mode := range []string{"empirewars", "koth", "turbo"} {
		// a game as public.9 created it (NewGame keeps the rules for exactly this)
		g := NewGame(Settings{Mode: mode, MapType: "aruen_plain", MapSize: 96, Difficulty: 1, Seed: 21,
			Players: []PlayerSetup{{CivKey: "england", Human: true}, {CivKey: "francia", Team: 0, Color: 1}}})
		for i := 0; i < 20*60; i++ {
			g.Update(1.0 / 20)
		}
		name, err := SaveGameTo(g)
		if err != nil {
			t.Fatal(err)
		}
		l, err := LoadGameFrom(name)
		DeleteSave(name)
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		if l.S.Mode != mode || l.Over {
			t.Fatalf("%s: loaded as %q over=%v", mode, l.S.Mode, l.Over)
		}
		switch mode {
		case "turbo":
			if !l.S.Turbo {
				t.Fatal("turbo rules lost")
			}
		case "koth":
			if l.Hill == nil {
				t.Fatal("monument lost")
			}
			// the hill victory still completes: player 0 holds the monument to the end
			l.HillOwner = 0
			l.P[0].HillT = hillYears*yearSec - 0.5
		case "empirewars":
			if l.P[0].Age < 1 {
				t.Fatal("empire wars start lost")
			}
		}
		if mode != "koth" {
			l.defeat(l.P[1], "test")
		}
		for i := 0; i < 20*5 && !l.Over; i++ {
			l.Update(1.0 / 20)
		}
		if !l.Over || l.Winner != teamOf(l.P[0]) {
			t.Fatalf("%s: did not finish (over=%v winner=%d %q)", mode, l.Over, l.Winner, l.WinText)
		}
		t.Logf("%s: finished at %.0f s: %q", mode, l.Time, l.WinText)
	}
}
