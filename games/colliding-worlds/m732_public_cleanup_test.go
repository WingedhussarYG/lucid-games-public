package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Tests for the 2.5.2-public.10 cleanup: renamed keys in old saves, hover trade units and the
// boss-scale summoned creatures.

// cleanupSaveDir points the save folder at a temporary directory for the test.
func cleanupSaveDir(t *testing.T) {
	t.Helper()
	tacNeedFiles(t)
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("HOME", d)
	t.Setenv("AppData", d)
}

// cleanupKnownLines: every line key the loaded civilisations use.
func cleanupKnownLines() map[string]bool {
	known := map[string]bool{}
	for _, c := range GD.Civs {
		for _, l := range LinesFor(c) {
			known[l.Key] = true
		}
	}
	return known
}

// cleanupCheckLoaded: after migration every key of a loaded game must be a current one.
func cleanupCheckLoaded(t *testing.T, name string, g *Game) {
	t.Helper()
	lines := cleanupKnownLines()
	if !modeKnown(g.S.Mode) && g.S.Mode != "campaign" {
		t.Errorf("%s: unknown mode %q", name, g.S.Mode)
	}
	for _, p := range g.P {
		if p.Civ == nil || GD.CivByKey[p.Civ.Key] == nil {
			t.Errorf("%s: player %d has no current civilisation", name, p.ID)
			continue
		}
		for k := range p.Tier {
			if _, ok := pubRenameKey(k); ok {
				t.Errorf("%s: tier key %q still renamable", name, k)
			}
			if !lines[k] {
				t.Errorf("%s: tier key %q is not a current line", name, k)
			}
		}
	}
	cools, traders := 0, 0
	for _, e := range g.Kuli {
		if e.Dead || e.T != EUnit || e.U == nil {
			continue
		}
		if GD.Units[e.U.ID] == nil {
			t.Errorf("%s: unit %d not in the unit table", name, e.U.ID)
		}
		for _, q := range e.BQueue {
			if _, ok := pubRenameKey(q.Line); ok {
				t.Errorf("%s: queued line %q still renamable", name, q.Line)
			}
		}
		if e.Ab != nil {
			keys := map[string]bool{}
			for _, a := range abList(e) {
				keys[a.Key] = true
			}
			for k := range e.Ab.Cool {
				cools++
				if _, ok := pubRenameKey(k); ok {
					t.Errorf("%s: cooldown key %q still renamable", name, k)
				}
				if !keys[k] && !strings.ContainsAny(k, ":") && !strings.HasPrefix(k, "_") {
					t.Errorf("%s: cooldown key %q is not an ability of %s", name, k, e.U.Name)
				}
			}
		}
		if su := sfUnitByID[e.U.ID]; sfLandTrader(su) {
			traders++
			if !e.hoverMove() || !tradeHoverUnit(e.U) {
				t.Errorf("%s: land trader %s does not hover", name, su.Key)
			}
		}
	}
	t.Logf("%s: %d units, %d ability cooldowns kept, %d land traders", name, len(g.Kuli), cools, traders)
}

// TestPublic9SavesMigrate loads saves written by 2.5.2-public.9 (classic SF, classic historical,
// tactical). The fixtures hold the old names, so they are kept outside the repository and the test
// runs when CW_PUBLIC9_SAVES names their folder.
func TestPublic9SavesMigrate(t *testing.T) {
	dir := os.Getenv("CW_PUBLIC9_SAVES")
	if dir == "" {
		t.Skip("CW_PUBLIC9_SAVES not set")
	}
	tacLoad()
	cleanupSaveDir(t)
	for _, name := range []string{"public9_classic_sf.rsav", "public9_classic_hist.rsav", "public9_tactical.rsav"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		meta, sg, private, _, err := migDecodeSave(name, b)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if private {
			t.Errorf("%s: public save taken for a private one", name)
		}
		if n := pubRenameSave(&meta, &sg); n != 0 {
			t.Errorf("%s: %d keys left to rename after decoding", name, n)
		}
		if err := os.WriteFile(filepath.Join(saveDir(), name), b, 0o644); err != nil {
			t.Fatal(err)
		}
		g, err := LoadGameFrom(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		cleanupCheckLoaded(t, name, g)
		for i := 0; i < 400 && !g.Over; i++ {
			g.Update(0.05)
		}
	}
}

// cleanupInject adds a synthetic rename for the duration of a test.
func cleanupInject(t *testing.T, old, cur string) {
	t.Helper()
	h := sfKeyHash("cw/rename/", old)
	if _, ok := pubRenameKeys[h]; ok {
		t.Fatal("synthetic key collides", old)
	}
	pubRenameKeys[h] = cur
	t.Cleanup(func() { delete(pubRenameKeys, h) })
}

// TestPubRenameSaveKeys: every kind of string key a save holds is renamed.
func TestPubRenameSaveKeys(t *testing.T) {
	tacLoad()
	cleanupInject(t, "zzold_line", "zznew_line")
	cleanupInject(t, "zzold_ab", "zznew_ab")
	cleanupInject(t, "zzold_mode", "zznew_mode")
	cleanupInject(t, "zzold_civ", "zznew_civ")
	cleanupInject(t, "zzold_unit", "zznew_unit")
	meta := SaveMeta{Mode: "zzold_mode"}
	sg := SaveGame{}
	sg.S.Mode = "zzold_mode"
	sg.S.Players = []PlayerSetup{{CivKey: "zzold_civ"}}
	sg.Players = []SavePlayer{{CivKey: "zzold_civ", Tier: map[string]int{"zzold_line": 2, "zznew_line": 1, "keep": 3}}}
	sg.AbilityFields = []*abField{{Key: "zzold_ab"}}
	e := Ent{CheatUnit: "zzold_unit", BQueue: []QItem{{Line: "zzold_line"}}, Ab: &AbState{PKey: "zzold_ab", Cool: map[string]float64{"zzold_ab": 9, "keep": 1}}}
	sg.Kuli = []SaveEnt{{E: e}}
	n := pubRenameSave(&meta, &sg)
	se := sg.Kuli[0].E
	switch {
	case meta.Mode != "zznew_mode" || sg.S.Mode != "zznew_mode":
		t.Error("mode", meta.Mode, sg.S.Mode)
	case sg.S.Players[0].CivKey != "zznew_civ" || sg.Players[0].CivKey != "zznew_civ":
		t.Error("civ")
	case sg.Players[0].Tier["zznew_line"] != 2 || sg.Players[0].Tier["keep"] != 3 || len(sg.Players[0].Tier) != 2:
		t.Error("tier", sg.Players[0].Tier)
	case sg.AbilityFields[0].Key != "zznew_ab":
		t.Error("field")
	case se.CheatUnit != "zznew_unit" || se.BQueue[0].Line != "zznew_line" || se.Ab.PKey != "zznew_ab":
		t.Error("entity keys", se.CheatUnit, se.BQueue[0].Line, se.Ab.PKey)
	case se.Ab.Cool["zznew_ab"] != 9 || se.Ab.Cool["keep"] != 1 || len(se.Ab.Cool) != 2:
		t.Error("cooldowns", se.Ab.Cool)
	}
	if n != 10 {
		t.Errorf("renamed %d keys, want 10", n)
	}
	if pubRenameSave(&meta, &sg) != 0 {
		t.Error("second pass renamed again")
	}
}

// TestPrivateSaveChain: a private save key converts to the old public key, then to the new one.
func TestPrivateSaveChain(t *testing.T) {
	tacLoad()
	migTable()
	cleanupInject(t, "zzold_line", "zznew_line")
	for k, v := range map[string]string{migKey("line", "zzpriv_line"): "zzold_line"} {
		if _, ok := migKeys[k]; ok {
			t.Fatal("synthetic private key collides")
		}
		migKeys[k] = v
		t.Cleanup(func() { delete(migKeys, k) })
	}
	civ := GD.Civs[0].Key
	meta := SaveMeta{Mode: "random"}
	sg := SaveGame{}
	sg.S.Mode = "random"
	sg.S.Players = []PlayerSetup{{CivKey: civ}}
	sg.Players = []SavePlayer{{CivKey: civ, Tier: map[string]int{"zzpriv_line": 2}}}
	sg.Kuli = []SaveEnt{{E: Ent{BQueue: []QItem{{Line: "zzpriv_line"}}}}}
	migConvertSave(&meta, &sg)
	pubRenameSave(&meta, &sg)
	if sg.Players[0].Tier["zznew_line"] != 2 || sg.Kuli[0].E.BQueue[0].Line != "zznew_line" {
		t.Errorf("private chain: tier %v queue %q", sg.Players[0].Tier, sg.Kuli[0].E.BQueue[0].Line)
	}
}

// TestMigrateTableCurrent: the private conversion table already gives current names, and the
// unit numbers it gives exist.
func TestMigrateTableCurrent(t *testing.T) {
	tacLoad()
	units, renamable := 0, 0
	for _, v := range migTable() {
		if n, err := strconv.Atoi(v); err == nil {
			units++
			if GD.Units[n] == nil {
				t.Errorf("migration gives unknown unit %d", n)
			}
			continue
		}
		if _, ok := pubRenameKeys[sfKeyHash("cw/rename/", v)]; ok {
			renamable++
		}
	}
	if renamable > 0 {
		t.Errorf("%d private-table values are old public keys", renamable)
	}
	t.Logf("%d table entries, %d unit numbers", len(migTable()), units)
}

// TestTradeHoverPaths: a hover trader crosses a water strip, but cliffs and blocked tiles still
// stop it; a ground unit cannot cross the water.
func TestTradeHoverPaths(t *testing.T) {
	const w, h = 24, 10
	m := NewMap(w, h)
	m.Relief = make([]uint8, (w+1)*(h+1))
	for y := 0; y < h; y++ {
		m.T[m.I(8, y)], m.T[m.I(9, y)] = TWater, TShallow
		m.T[m.I(10, y)] = TWater
	}
	try := func(hover bool) bool {
		m.Hover = hover
		m.FindPath(2, 5, 20, 5, 20, 5, false, false, 20000)
		return m.LastFound
	}
	if try(false) {
		t.Error("ground unit crossed the water")
	}
	if !try(true) {
		t.Error("hover trader cannot cross the water strip")
	}
	for y := 0; y < h; y++ {
		m.Occ[m.I(15, y)] = megaOcc
	}
	if try(true) {
		t.Error("hover trader crossed a cliff")
	}
	for y := 0; y < h; y++ {
		m.Occ[m.I(15, y)] = 0
		m.Occ[m.I(16, y)] = 1
	}
	if try(true) {
		t.Error("hover trader crossed blocked tiles")
	}
}

// TestTradeUnitsUniform: every land trader is a hover vehicle of the reference transport's size,
// keeps the trade role tag, and still does so after a save round trip.
func TestTradeUnitsUniform(t *testing.T) {
	tacLoad()
	var ref *SFUnit
	var traders []*SFUnit
	for _, su := range sfUnitByID {
		if su.Key == tradeRefKey {
			ref = su
		}
		if sfLandTrader(su) {
			traders = append(traders, su)
		}
	}
	if ref == nil || len(traders) < 10 {
		t.Fatal("reference transport or traders missing", len(traders))
	}
	for _, su := range traders {
		if su.U.SFH != ref.U.SFH || su.U.Radius != ref.U.Radius || sfDisplaySize(su) != sfDisplaySize(ref) || g9RadByUID[su.ID] != g9RadByUID[ref.ID] {
			t.Errorf("%s: size %.3f/%.2f/%.3f differs from %s %.3f/%.2f/%.3f", su.Key, su.U.SFH, su.U.Radius, g9RadByUID[su.ID], ref.Key, ref.U.SFH, ref.U.Radius, g9RadByUID[ref.ID])
		}
		if !tradeHoverUnit(su.U) || su.U.Int != "h_trade_wagon" {
			t.Errorf("%s: lost the trade role tag (%q)", su.Key, su.U.Int)
		}
	}
	if runtime.GOOS == "js" {
		return
	}
	cleanupSaveDir(t)
	civ := traders[0].f.civ
	g := NewGame(Settings{Mode: "random", MapType: tmap(0), MapSize: 120, Seed: 5, Difficulty: 1,
		Players: []PlayerSetup{{CivKey: civ.Key}, {CivKey: GD.Civs[0].Key, Color: 1, Team: 1}}})
	tc := g.townCenter(0)
	e := g.SpawnUnit(0, sfSubst(civ, traders[0].ID), tc.X+6, tc.Y)
	if e == nil || !e.hoverMove() {
		t.Fatal("spawned trader does not hover")
	}
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	g2, err := LoadGameFrom(filepath.Base(name))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e2 := range g2.Kuli {
		if e2.ID == e.ID {
			found = e2.hoverMove() && e2.U.SFH == ref.U.SFH
		}
	}
	if !found {
		t.Error("trader lost its hover mobility or size after a save round trip")
	}
}

// TestSummonSizes: every summon is drawn at its listed size in every edition of its model, the
// ring and collision radius follow it, and the citadel and creatures top the regular units.
func TestSummonSizes(t *testing.T) {
	tacLoad()
	if len(sfCheatUnits) != len(publicSummons) || len(sfCheatSpawns) != len(publicSummons) {
		t.Fatal("duplicate summon key or code")
	}
	prev := 0.0
	for i := range publicSummons {
		d := &publicSummons[i]
		su := &d.unit
		if su.U == nil || d.span <= prev {
			t.Fatal(su.Key, "missing or out of size order")
		}
		prev = d.span
		bakedLookup(su.ID)
		for _, off := range []bool{false, true} {
			was := bakedOff
			bakedOff = off
			lo, hi := meshBounds(sfUnitMesh(su.U, nil, RGB{1, 0, 0}, 0, 0, 0))
			a, b := meshBounds(unitMesh(su.U, nil, RGB{1, 0, 0}, 0, 0, 0))
			bakedOff = was
			if got := math.Max(hi.X-lo.X, math.Max(hi.Y-lo.Y, hi.Z-lo.Z)); math.Abs(got-d.span) > .05*d.span {
				t.Errorf("%s baked=%v: model %.2f tiles, want %.2f", su.Key, !off, got, d.span)
			}
			if got := math.Max(b.X-a.X, b.Y-a.Y); got > 1.05*d.span || got < .95*d.span || b.Z-a.Z > .9*got { // lies level, not on end
				t.Errorf("%s baked=%v: drawn %.2f tiles wide, want about %.2f", su.Key, !off, got, d.span)
			}
		}
		if math.Abs(su.H*sfDisplaySize(su)*sfH-d.span) > 1e-9 || su.U.Radius != d.span*publicSummonRing || g9RadByUID[su.ID] <= 0 || g9RadByUID[su.ID] > g9RadMaxG {
			t.Errorf("%s: SFH %.2f ring %.2f collision %.2f", su.Key, su.U.SFH, su.U.Radius, g9RadByUID[su.ID])
		}
		if publicSummonCreature(su) && (su.U.Proj == 0 || su.U.Atk <= 0) {
			t.Errorf("%s: no breath attack", su.Key)
		}
	}
}

// TestSummonsFly: every summon is an air unit: created by its code it hovers at its height, is
// drawn off the ground and crosses water in a straight line.
func TestSummonsFly(t *testing.T) {
	tacLoad()
	for i := range publicSummons {
		d := &publicSummons[i]
		g := tacGame(tmap(0), 120, 1, 2, tcv(0, 0), tcv(0, 1))
		if _, ok := g.Cheat(0, d.code); !ok {
			t.Fatal(d.code)
		}
		e := g.Kuli[len(g.Kuli)-1]
		if e.U != d.unit.U || !e.Flies() || e.U.Alt < 1 || sfLandsIdle(e.U) || layerOf(e) != 2 {
			t.Errorf("%s: not an air unit (alt %.2f)", d.code, e.U.Alt)
			continue
		}
		y := g.Map.H / 2
		for x := 30; x <= 60; x++ { // a sea right across the way
			for k := 0; k < g.Map.H; k++ {
				g.Map.T[k*g.Map.W+x] = TWater
			}
		}
		e.X, e.Y = 20.5, float64(y)+.5
		g.CmdMove(e, 70.5, e.Y)
		wet, off := false, 0.0
		for k := 0; k < 4000 && math.Abs(e.X-70.5) > 2 && !e.Dead; k++ {
			g.Update(.05)
			wet = wet || e.X > 40 && e.X < 50
			off = math.Max(off, math.Abs(e.Y-float64(y)-.5))
		}
		if !wet || math.Abs(e.X-70.5) > 2 || off > 3 {
			t.Errorf("%s: stopped at %.1f,%.1f (off the line %.1f)", d.code, e.X, e.Y, off)
		}
	}
}

// TestRetiredSummons: the removed codes are refused and a saved unit loads as the one it joined.
func TestRetiredSummons(t *testing.T) {
	tacLoad()
	for old, now := range publicRetiredSummons {
		id := sfStableUnitID(old)
		if sfCheatUnits[old] != nil || GD.Units[id] != nil {
			t.Error(old, "still in the game")
		}
		if n, ok := migUnit(id); !ok || sfUnitByID[n] == nil || sfUnitByID[n].Key != now {
			t.Error(old, "does not load as", now)
		}
	}
	g := tacGame(tmap(0), 120, 1, 2, tcv(0, 0), tcv(0, 1))
	if _, ok := g.Cheat(0, "star king citadel"); ok {
		t.Error("retired code still works")
	}
}

func auditFNV(b []byte) uint64 {
	h := uint64(0xcbf29ce484222325)
	for _, c := range b {
		h ^= uint64(c)
		h *= 0x100000001b3
	}
	return h
}

// auditScan reports the audit terms found in the printable strings of a binary: Latin terms as
// whole words or phrases (words joined by spaces or hyphens; a one-word term matches one word),
// the others as plain substrings.
func auditScan(data []byte) (latin, cjk int, samples []string) {
	isText := func(c byte) bool { return c >= 0x20 && c <= 0x7e || c >= 0x80 }
	note := func(s string) {
		if len(samples) < 20 {
			samples = append(samples, s)
		}
	}
	for i := 0; i < len(data); {
		if !isText(data[i]) {
			i++
			continue
		}
		j := i
		for j < len(data) && isText(data[j]) {
			j++
		}
		run := data[i:j]
		i = j
		if len(run) < 4 {
			continue
		}
		// Latin words: whole words, joined into phrases by spaces or hyphens only
		alnum := func(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' }
		var phrase [][]byte
		flush := func() {
			var buf []byte
			for a := range phrase {
				buf = buf[:0]
				for n := 0; n < auditLatinMaxWords && a+n < len(phrase); n++ {
					if n > 0 {
						buf = append(buf, ' ')
					}
					buf = append(buf, phrase[a+n]...)
					if len(buf) >= 5 && auditLatinTerms[auditFNV(buf)] {
						latin++
						note(string(buf))
					}
				}
			}
			phrase = phrase[:0]
		}
		for a := 0; a < len(run); {
			if !alnum(run[a]) {
				if run[a] != ' ' && run[a] != '-' {
					flush()
				}
				a++
				continue
			}
			b := a
			for b < len(run) && alnum(run[b]) {
				b++
			}
			phrase = append(phrase, bytes.ToLower(run[a:b]))
			a = b
		}
		flush()
		// other scripts
		if bytes.IndexFunc(run, func(r rune) bool { return r >= 0x80 }) < 0 {
			continue
		}
		rs := []rune(string(run))
		for a := range rs {
			if rs[a] < 0x80 {
				continue
			}
			for _, n := range auditCJKLens {
				if a+n <= len(rs) && auditCJKTerms[auditFNV([]byte(string(rs[a:a+n])))] {
					cjk++
					note(string(rs[max(0, a-8):min(len(rs), a+n+8)]))
				}
			}
		}
	}
	return
}

// TestWasmNoAuditTerms scans a built WebAssembly binary (CW_WASM, plain or gzip) for the
// third-party names removed in public.10.
func TestWasmNoAuditTerms(t *testing.T) {
	path := os.Getenv("CW_WASM")
	if path == "" {
		t.Skip("CW_WASM not set")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		if b, err = io.ReadAll(zr); err != nil {
			t.Fatal(err)
		}
	}
	latin, cjk, samples := auditScan(b)
	if latin+cjk > 0 {
		t.Errorf("%d Latin and %d other audit terms in %s; e.g. %q", latin, cjk, path, samples)
	}
	t.Logf("%d bytes scanned against %d+%d hashed terms", len(b), len(auditLatinTerms), len(auditCJKTerms))
}

// TestAuditScanFinds: the scanner finds a hashed term written in any of the forms it accepts.
func TestAuditScanFinds(t *testing.T) {
	for _, k := range []string{"zzqfoobarunit", "zzq foobar unit"} {
		h := auditFNV([]byte(k))
		auditLatinTerms[h] = true
		defer delete(auditLatinTerms, h)
	}
	for _, s := range []string{"x ZzqFooBarUnit y", "zzq foobar unit", "zzq-foobar unit"} {
		if l, _, _ := auditScan([]byte("\x00" + s + "\x00")); l == 0 {
			t.Errorf("not found in %q", s)
		}
	}
	for _, s := range []string{"zzqfoobarunits", "pre_zzq_foobar_unit", "zzq-foo-bar-unit"} {
		if l, _, _ := auditScan([]byte(s)); l != 0 {
			t.Errorf("matched inside %q", s)
		}
	}
}

// TestModeList: the skirmish setup offers exactly these modes; "문화 승리" names only the former
// wonder race, and the retired modes stay known (for old saves) without being offered.
func TestModeList(t *testing.T) {
	var keys []string
	names := map[string]int{}
	for _, m := range gameModes {
		keys = append(keys, m.Key)
		names[m.Name]++
	}
	if got := strings.Join(keys, " "); got != "random regicide deathmatch sudden wonderrace defendwonder relic battleroyale "+tacMode {
		t.Errorf("offered modes: %s", got)
	}
	for _, m := range legacyModes {
		names[m.Name]++
		if modeOffered(m.Key) || !modeKnown(m.Key) || modeName(m.Key) != m.Name {
			t.Errorf("retired mode %s offered or unknown", m.Key)
		}
	}
	for n, c := range names {
		if c > 1 {
			t.Errorf("mode name %q used %d times", n, c)
		}
	}
	if modeName("wonderrace") != "문화 승리" || modeName("culture") == "문화 승리" {
		t.Error("문화 승리 must name the former wonder race only")
	}
	c := configFromData([]byte(`{"Mode":"koth"}`))
	if c.Mode != "random" {
		t.Errorf("config with a retired mode starts as %q", c.Mode)
	}
}

// TestRetiredModeSavesLoad: a game in each retired mode saves, loads with its mode and plays on.
func TestRetiredModeSavesLoad(t *testing.T) {
	tacLoad()
	cleanupSaveDir(t)
	for i, m := range legacyModes {
		g := NewGame(Settings{Mode: m.Key, MapType: tmap(i), MapSize: 96, Seed: int64(40 + i), Difficulty: 1,
			Players: []PlayerSetup{{CivKey: tcv(0, i)}, {CivKey: tcv(0, i+1), Color: 1, Team: 1}}})
		for g.Time < 30 {
			g.Update(0.05)
		}
		name, err := SaveGameTo(g)
		if err != nil {
			t.Fatal(err)
		}
		g2, err := LoadGameFrom(filepath.Base(name))
		if err != nil {
			t.Fatalf("%s: %v", m.Key, err)
		}
		if g2.S.Mode != m.Key {
			t.Errorf("%s: loaded as %q", m.Key, g2.S.Mode)
		}
		for g2.Time < 60 && !g2.Over {
			g2.Update(0.05)
		}
		os.Remove(name)
	}
}

// TestTradeHoverLooks: every land trader stands on a ground lift field with no round wheel-like
// parts under the hull, and its hull matches the reference transport's body (its area-weighted
// extent, so the transport's aerial and gun barrel do not count).
func TestTradeHoverLooks(t *testing.T) {
	tacLoad()
	var ref *SFUnit
	var traders []*SFUnit
	for _, su := range sfUnitByID {
		if su.Key == tradeRefKey {
			ref = su
		}
		if sfLandTrader(su) {
			traders = append(traders, su)
		}
	}
	if ref == nil || len(traders) < 10 {
		t.Fatal("reference transport or traders missing")
	}
	body := func(m *Mesh) V3 {
		type wv struct {
			v [3]float64
			w float64
		}
		var all []wv
		tot := 0.
		for _, p := range m.Parts {
			for _, f := range p.F {
				a := 0.
				for i := 1; i+1 < len(f.P); i++ {
					a += f.P[i].Sub(f.P[0]).Cross(f.P[i+1].Sub(f.P[0])).Len() / 2
				}
				for _, q := range f.P {
					all = append(all, wv{[3]float64{q.X, q.Y, q.Z}, a / float64(len(f.P))})
					tot += a / float64(len(f.P))
				}
			}
		}
		var out [3]float64
		for k := 0; k < 3; k++ {
			sort.Slice(all, func(i, j int) bool { return all[i].v[k] < all[j].v[k] })
			lo, hi, acc := 0., 0., 0.
			for _, e := range all {
				if acc < tot*.01 {
					lo = e.v[k]
				}
				if acc < tot*.99 {
					hi = e.v[k]
				}
				acc += e.w
			}
			out[k] = hi - lo
		}
		return v3(out[0], out[1], out[2])
	}
	rb := body(sfUnitMesh(ref.U, nil, playerColors[0], 0, 0, 0))
	for _, su := range traders {
		m := sfUnitMesh(su.U, nil, playerColors[0], 0, 0, 0)
		lo, hi := meshBounds(m)
		h := hi.Z - lo.Z
		groundGlow := false
		for _, p := range m.Parts {
			for _, f := range p.F {
				low := true
				for _, q := range f.P {
					low = low && q.Z-lo.Z < h*.12
				}
				if !low {
					continue
				}
				if f.Glow {
					groundGlow = groundGlow || len(f.P) >= 4 && f.P[0].Z-lo.Z < h*.02
				} else if len(f.P) >= 6 {
					t.Errorf("%s: round %d-sided part under the hull (reads as a wheel)", su.Key, len(f.P))
				}
			}
		}
		if !groundGlow {
			t.Errorf("%s: no lift field on the ground", su.Key)
		}
		for k, r := range [][3]float64{{hi.X - lo.X, rb.X, .9}, {hi.Y - lo.Y, rb.Y, .7}, {h, rb.Z, .85}} {
			if q := r[0] / r[1]; q < r[2] || q > 1.08 {
				t.Errorf("%s: axis %d is %.2f, reference body %.2f (ratio %.2f)", su.Key, k, r[0], r[1], q)
			}
		}
	}
}

// TestDigUsable: every dig-in (현장 작전) ability can be used — it needs no research, or one that
// exists — and its tooltip has real lines that translate into every language.
func TestDigUsable(t *testing.T) {
	tacLoad()
	old := curLang
	defer setLang(old)
	n := 0
	seen := map[string]bool{}
	for _, su := range sfUnitByID {
		for _, a := range su.Abilities {
			if a == nil || a.Key != "dig" {
				continue
			}
			n++
			b := g9BurUID[su.ID]
			if b == nil {
				t.Errorf("%s: dig ability without burrow data", su.Key)
				continue
			}
			if b.Tech != 0 && GD.Techs[b.Tech] == nil {
				t.Errorf("%s: dig needs research %d, which does not exist", su.Key, b.Tech)
			}
			lines := g9DigDesc(a)
			if strings.Join(lines, "") == "" {
				t.Errorf("%s: empty dig tooltip", su.Key)
			}
			for _, l := range lines {
				if strings.Contains(l, "항목") || strings.Contains(l, "연구 연구") || strings.Contains(l, "?") {
					t.Errorf("%s: placeholder in dig tooltip: %q", su.Key, l)
				}
				if l != "" {
					seen[l] = true
				}
			}
		}
	}
	if n < 20 {
		t.Fatalf("only %d dig abilities found", n)
	}
	seen["여기서는 땅속에 숨을 수 없음"] = true
	for _, lang := range langs[1:] {
		setLang(lang.Code)
		for l := range seen {
			if s := tr(l); hasHangul(s) || placeholderRe.MatchString(s) {
				t.Errorf("%s: %q translates to %q", lang.Code, l, s)
			}
		}
	}
	setLang("ko")

	// a dig unit really digs in at the start of a game, and a tunnel unit moves underground
	// once its owner reaches the second tech level
	if runtime.GOOS == "js" {
		return
	}
	cleanupSaveDir(t)
	civ := (*CivData)(nil)
	for _, f := range sfDefs {
		if f.Key == "kabilavanguard" {
			civ = f.civ
		}
	}
	if civ == nil {
		t.Fatal("dig faction missing")
	}
	g := NewGame(Settings{Mode: "random", MapType: tmap(0), MapSize: 120, Seed: 7, Difficulty: 1,
		Players: []PlayerSetup{{CivKey: civ.Key}, {CivKey: GD.Civs[0].Key, Color: 1, Team: 1}}})
	g.P[0].AI = nil // a human player: no AI orders that make the unit surface again
	tc := g.townCenter(0)
	unit := func(key string) *Ent {
		for _, su := range sfUnitByID {
			if su.Key == key {
				return g.SpawnUnit(0, su.ID, tc.X+6, tc.Y+2)
			}
		}
		t.Fatal("unit missing", key)
		return nil
	}
	rb := unit("kvg_ribike")
	a := abFind(rb, "dig")
	if a == nil {
		t.Fatal("tunnel unit has no dig ability")
	}
	if w := g.g9Block(rb, a); w != "" {
		t.Fatalf("dig blocked at the start: %q", w)
	}
	if !g.CmdAbility(rb, "dig", rb.X, rb.Y, nil) {
		t.Fatal("dig did not start")
	}
	for i := 0; i < 60; i++ {
		g.Update(0.05)
	}
	if rb.Ab == nil || rb.Ab.Bur != burDown {
		t.Fatal("unit did not finish digging in")
	}
	if !g.g9Rooted(rb) {
		t.Error("tunnel unit moves underground before tech level 2")
	}
	g.P[0].Age = 1
	if g.g9Rooted(rb) {
		t.Error("tunnel unit still rooted at tech level 2")
	}
}
