package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fictional sample data only ("Sample Mod Pack"), shaped as the desktop launcher hands it to the game
// (launcher-desktop/app/mods.cjs prepare: asset paths already under /__lucid_mods/<id>/).
const modTestID = "sample-realms-mod"

func modTestManifest(t *testing.T, over func(m map[string]any)) []byte {
	t.Helper()
	a := func(p string) string { return "/__lucid_mods/" + modTestID + "/assets/" + p }
	content := map[string]any{
		"abilities": []any{
			map[string]any{"id": "sample-shield", "name": "Sample Shield", "names": map[string]any{"ko-KR": "샘플 방패"}, "basedOn": "shield-mode",
				"params": map[string]any{"damage": 6, "cooldown": 2}, "icon": a("icons/shield.png")},
			map[string]any{"id": "charge", "name": "Sample Charge", "params": map[string]any{"damage": 80}},
		},
		"factions": []any{
			map[string]any{"id": "sample-order", "name": "Sample Order", "names": map[string]any{"ko": "샘플 기사단"}, "basedOn": "francia", "color": "#3366cc",
				"emblem": a("factions/order.png"), "units": []any{"sample-guard"}, "buildings": []any{"sample-keep"}, "description": "A fictional order."},
			map[string]any{"id": "england", "name": "Sample Kingdom"},
		},
		"units": []any{
			map[string]any{"id": "levy_footman", "name": "Sample Levy", "names": map[string]any{"ko-KR": "샘플 향토병", "en-GB": "Sample Levy"},
				"stats": map[string]any{"hp": 80, "attack": 12, "armor": 2, "pierceArmor": 3, "cost": map[string]any{"food": 50, "gold": 5}}},
			map[string]any{"id": "sample-guard", "name": "Sample Guard", "names": map[string]any{"ko-KR": "샘플 근위병"}, "faction": "sample-order", "basedOn": "levy_footman",
				"stats": map[string]any{"hp": 120, "speed": 1.1, "population": 2, "buildTime": 10, "attackSpeed": 1.5}, "abilities": []any{"sample-shield"},
				"sprite":   map[string]any{"image": a("units/guard.png"), "frameWidth": 32, "frameHeight": 48, "frames": 4, "fps": 6, "anchorX": 0.5, "anchorY": 1},
				"portrait": a("units/guard-face.png")},
		},
		"buildings": []any{
			map[string]any{"id": "town-center", "name": "Sample Hall", "produces": []any{"sample-guard"}},
			map[string]any{"id": "sample-keep", "name": "Sample Keep", "basedOn": "castle", "stats": map[string]any{"hp": 3000, "armor": 5, "population": 10, "buildTime": 90}},
		},
		"text": map[string]any{"en-GB": map[string]any{"저장": "Store", "Load": "Fetch"}, "ko": map[string]any{"불러오기": "샘플 불러오기"}},
	}
	mod := map[string]any{"id": modTestID, "version": "1.0.0", "name": "Sample Mod Pack", "author": "Sample Author",
		"permissions": []any{"names", "images", "text", "rts-factions", "rts-units", "rts-buildings", "rts-abilities"},
		"content":     content, "assets": []any{a("icons/shield.png"), a("factions/order.png"), a("units/guard.png"), a("units/guard-face.png")}}
	m := map[string]any{"schema": 1, "game": "world-of-realms", "gameVersion": "6.0.2-public.11", "mods": []any{mod}}
	if over != nil {
		over(m)
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func modTestImages() map[string]*modImage {
	img := func(w, h int) *modImage { return &modImage{W: w, H: h, Pix: make([]byte, w*h*4)} }
	a := func(p string) string { return "/__lucid_mods/" + modTestID + "/assets/" + p }
	return map[string]*modImage{a("icons/shield.png"): img(16, 16), a("factions/order.png"): img(32, 32), a("units/guard.png"): img(128, 48), a("units/guard-face.png"): img(40, 40)}
}

func modTestUnit(t *testing.T, key string) *UnitData {
	t.Helper()
	if modRT == nil {
		t.Fatal("no mods applied")
	}
	id, ok := modRT.unitKeys[key]
	if !ok || GD.Units[id] == nil {
		t.Fatalf("unit %s missing", key)
	}
	return GD.Units[id]
}

func classOf(list [][2]int, c int) int {
	for _, a := range list {
		if a[0] == c {
			return a[1]
		}
	}
	return -1
}

func TestModsMerge(t *testing.T) {
	stock := *GD.Units[74]
	stock.Attacks = append([][2]int(nil), stock.Attacks...)
	civs := len(GD.Civs)
	defer resetMods()
	rt := applyMods(modTestManifest(t, nil), modTestImages())
	if rt == nil || len(rt.active) != 1 || len(rt.rejected) != 0 {
		t.Fatalf("mod not applied: %+v", rt)
	}
	// a stock unit: stats and name changed in place, main attack/armour classes kept in step
	lv := GD.Units[74]
	if lv.Name != "Sample Levy" || lv.HP != 80 || lv.Atk != 12 || lv.MA != 2 || lv.PA != 3 || lv.Cost != (Cost{F: 50, G: 5}) {
		t.Fatalf("levy override: %+v", lv)
	}
	if classOf(lv.Attacks, 4) != classOf(stock.Attacks, 4)+3 || classOf(lv.Armors, 4) != 2 || classOf(lv.Armors, 3) != 3 {
		t.Fatalf("classes: %v %v (stock %v %v)", lv.Attacks, lv.Armors, stock.Attacks, stock.Armors)
	}
	// a new unit: a copy of its base with its own number and stats
	g := modTestUnit(t, "sample-guard")
	if g.ID < modUnitFirstID || g.Int != stock.Int || g.Cat != stock.Cat || g.HP != 120 || g.Spd != 1.1 || g.Time != 10 || g.Reload != 1.5 || unitPop(g) != 2 {
		t.Fatalf("guard: %+v pop %d", g, unitPop(g))
	}
	if modAddedUnit(g) != GD.Units[74] || modAddedUnit(lv) != nil {
		t.Fatal("added-unit fallback")
	}
	// factions: a new one copies its base (and keeps its rules through Key); a stock one is renamed
	so := GD.CivByKey["sample-order"]
	if so == nil || len(GD.Civs) != civs+1 || so.Key != "francia" || civID(so) != "sample-order" || so.Name != "Sample Order" || GD.CivByKey["england"].Name != "Sample Kingdom" {
		t.Fatalf("factions: %+v", so)
	}
	if !so.HasUnit(g.ID) || GD.CivByKey["francia"].HasUnit(g.ID) || GD.CivByKey["england"].HasUnit(g.ID) {
		t.Fatal("the guard belongs to the sample order only (its faction lists it)")
	}
	// production: the town centre ("produces") trains the guard for the faction that has it, at its base's age
	var line *Line
	for _, l := range LinesFor(so) {
		if l.Tiers[0][0] == g.ID {
			l := l
			line = &l
		}
	}
	if line == nil || line.Bld != BTownCenter || line.Ages[0] != 0 {
		t.Fatalf("guard line: %+v", line)
	}
	for _, l := range LinesFor(GD.CivByKey["england"]) {
		if l.Tiers[0][0] == g.ID {
			t.Fatal("england trains the guard")
		}
	}
	gm := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 7, Players: []PlayerSetup{{CivKey: "sample-order", Human: true}, {CivKey: "england", Color: 1}}})
	p := gm.P[0]
	if civID(p.Civ) != "sample-order" || p.Civ.Name != "Sample Order" {
		t.Fatalf("player civ %s", civID(p.Civ))
	}
	var tc *Ent
	for _, e := range gm.Ents {
		if e.T == EBuilding && e.Owner == 0 && e.BK == BTownCenter {
			tc = e
		}
	}
	if tc == nil {
		t.Fatal("no town centre")
	}
	p.Res = [4]float64{1000, 1000, 1000, 1000}
	if !gm.CmdTrain(p, tc, g.ID, false) {
		t.Fatal("cannot train the guard at the town centre")
	}
	if gm.CmdTrain(gm.P[1], tc, g.ID, false) {
		t.Fatal("another player trains at my town centre")
	}
	// buildings: the new keep is the castle of the factions that list it; other civilisations keep theirs
	if d := bdataFor(p.Civ, BCastle); d.HP != 3000 || d.MA != 5 || d.Time != 90 || d.Name != "Sample Keep" || bldPop(p.Civ, BCastle) != 10 {
		t.Fatalf("keep: %+v pop %d", d, bldPop(p.Civ, BCastle))
	}
	if d := bdataFor(gm.P[1].Civ, BCastle); d.HP == 3000 || d.Name == "Sample Keep" {
		t.Fatal("england's castle changed")
	}
	if bldNameFor(gm.P[1], BTownCenter) != "Sample Hall" || BTownCenter.Name() != "Sample Hall" {
		t.Fatal("town centre renamed for everyone")
	}
	// abilities: the guard has the retuned shield stance; stock carriers get a retuned stock rule
	ge := &Ent{T: EUnit, U: g}
	if !unitID57(ge, 1751, 1753) || unitID57(ge, 232) {
		t.Fatal("guard ability rules")
	}
	if p := abilP(ge, "shield-mode"); p.Damage != 6 || p.Cooldown != 2 {
		t.Fatalf("guard shield params %+v", p)
	}
	if p := abilP(&Ent{T: EUnit, U: GD.Units[1751]}, "shield-mode"); p.Damage != 10 {
		t.Fatalf("stock shield changed: %+v", p)
	}
	if p := abilP(&Ent{T: EUnit, U: GD.Units[232]}, "charge"); p.Damage != 80 || p.Range != 2.5 {
		t.Fatalf("retuned charge %+v", p)
	}
	if names, icons := modUnitAbilities(g); len(names) != 1 || names[0] != "Sample Shield" || icons[0] == "" {
		t.Fatalf("abilities shown: %v %v", names, icons)
	}
	// graphics: sprite, portrait and emblem resolved to the mod's images
	if sp := modUnitSprite(g); sp == nil || sp.Frames != 4 || sp.FPS != 6 {
		t.Fatalf("sprite %+v", sp)
	}
	if _, emblem := modCivDesc(so); emblem == "" {
		t.Fatal("emblem")
	}
	if modUnitSprite(GD.Units[74]) != nil {
		t.Fatal("levy has no sprite: it keeps its model")
	}
	// text: names per language and the text tables
	old := curLang
	defer setLang(old)
	setLang("ko")
	if T("Sample Levy") != "샘플 향토병" || TCiv("Sample Order") != "샘플 기사단" || T("불러오기") != "샘플 불러오기" || Tf("%s 분대가 전멸했습니다.", "Sample Guard") != "샘플 근위병 분대가 전멸했습니다." || T("Sample Guard (W)") != "샘플 근위병 (W)" {
		t.Fatalf("ko: %q %q %q %q", T("Sample Levy"), TCiv("Sample Order"), T("불러오기"), Tf("%s 분대가 전멸했습니다.", "Sample Guard"))
	}
	setLang("en")
	if T("Sample Levy") != "Sample Levy" || T("저장") != "Store" || T("Sample Guard") != "Sample Guard" {
		t.Fatalf("en: %q %q", T("Sample Levy"), T("저장"))
	}
	if v := trMap["불러오기"]; v != "" && T("불러오기") != modTOut(v) {
		t.Fatal("shown-text key")
	}
}

func TestModsClamp(t *testing.T) {
	defer resetMods()
	raw := modTestManifest(t, func(m map[string]any) {
		c := m["mods"].([]any)[0].(map[string]any)["content"].(map[string]any)
		c["units"] = []any{map[string]any{"id": "bowman", "name": "Sample Bowman", "stats": map[string]any{"hp": 1e9, "attack": -4, "speed": 500, "range": -1,
			"sight": 1e5, "buildTime": 0, "population": 1e4, "attackSpeed": 0, "cost": map[string]any{"gold": 5e7, "food": -9}}}}
		c["abilities"] = []any{map[string]any{"id": "terror", "name": "Sample Fear", "params": map[string]any{"radius": 1e6, "duration": -3, "cooldown": 1e9}}}
		c["buildings"] = []any{map[string]any{"id": "house", "name": "Sample House", "stats": map[string]any{"hp": 1e12, "population": 9999, "buildTime": 0}}}
	})
	if rt := applyMods(raw, nil); rt == nil || len(rt.active) != 1 {
		t.Fatal("not applied")
	}
	u := GD.Units[4]
	if u.HP != 1e6 || u.Atk != 0 || u.Spd != 100 || u.Rng != 0 || u.LOS != 100 || u.Time != 1 || u.Reload != 0.05 || unitPop(u) != 100 || u.Cost != (Cost{G: 1e6}) {
		t.Fatalf("unit not clamped to the launcher's ranges: %+v pop %d", u, unitPop(u))
	}
	if p := abilP(&Ent{T: EUnit, U: GD.Units[755]}, "terror"); p.Radius != 100 || p.Duration != 0 || p.Cooldown != 3600 {
		t.Fatalf("params not clamped: %+v", p)
	}
	if d := bdataFor(GD.CivByKey["england"], BHouse); d.HP != 1e7 || d.Time != 1 || bldPop(GD.CivByKey["england"], BHouse) != 500 {
		t.Fatalf("building not clamped: %+v", d)
	}
	for _, s := range []float64{clampMod(math.NaN(), 1, 2), clampMod(math.Inf(1), 1, 2)} {
		if s < 1 || s > 2 {
			t.Fatal("clampMod")
		}
	}
}

func TestModsRejectOutsideFormat(t *testing.T) {
	defer resetMods()
	bad := func(name string, change func(mod map[string]any)) {
		raw := modTestManifest(t, func(m map[string]any) {
			good := m["mods"].([]any)[0].(map[string]any)
			b, _ := json.Marshal(good)
			var other map[string]any
			json.Unmarshal(b, &other)
			other["id"] = "sample-bad-mod"
			change(other)
			m["mods"] = append(m["mods"].([]any), other)
		})
		rt := applyMods(raw, nil)
		if rt == nil || len(rt.active) != 1 || rt.active[0].ID != modTestID || len(rt.rejected) != 1 {
			t.Errorf("%s: the bad mod was not refused alone: %+v", name, rt)
		}
		resetMods()
	}
	content := func(mod map[string]any) map[string]any { return mod["content"].(map[string]any) }
	bad("unknown field", func(mod map[string]any) { content(mod)["units"].([]any)[0].(map[string]any)["script"] = "x" })
	bad("sports section", func(mod map[string]any) { content(mod)["clubs"] = map[string]any{"1": map[string]any{"name": "X"}} })
	bad("unknown stat", func(mod map[string]any) {
		content(mod)["units"].([]any)[0].(map[string]any)["stats"] = map[string]any{"mana": 3}
	})
	bad("bad record id", func(mod map[string]any) { content(mod)["units"].([]any)[0].(map[string]any)["id"] = "Bad Id" })
	bad("markup in a name", func(mod map[string]any) { content(mod)["units"].([]any)[0].(map[string]any)["name"] = "<b>x</b>" })
	bad("permission missing", func(mod map[string]any) { mod["permissions"] = []any{"text"} })
	bad("bad mod id", func(mod map[string]any) { mod["id"] = "X" })
	bad("duplicate unit", func(mod map[string]any) {
		u := content(mod)["units"].([]any)
		content(mod)["units"] = append(u, u[0])
	})
	// a manifest for another game, or a broken one, gives no mods
	for _, raw := range [][]byte{[]byte(`{"schema":1,"game":"colliding-worlds","mods":[]}`), []byte(`{`), []byte(`{"schema":2,"game":"world-of-realms"}`), nil} {
		if rt := applyMods(raw, nil); len(activeMods()) != 0 {
			t.Errorf("manifest %q gave mods: %+v", raw, rt)
		}
		resetMods()
	}
	// images not listed in the mod's assets (or of another mod) are not used
	raw := modTestManifest(t, func(m map[string]any) {
		m["mods"].([]any)[0].(map[string]any)["assets"] = []any{"/__lucid_mods/other-mod/assets/units/guard.png", "/__lucid_mods/" + modTestID + "/assets/../mod.json"}
	})
	applyMods(raw, modTestImages())
	if modUnitSprite(modTestUnit(t, "sample-guard")) != nil {
		t.Error("an image outside the mod's asset list was used")
	}
	// the stand-alone (non-launcher) build never reads mods
	if b, imgs := readModManifest(); b != nil || imgs != nil {
		t.Error("native build read mods")
	}
}

func TestModsResetRestoresStock(t *testing.T) {
	type snap struct {
		u      UnitData
		civs   int
		name   string
		castle BuildingData
		lines  int
	}
	take := func() snap {
		return snap{*GD.Units[74], len(GD.Civs), GD.CivByKey["england"].Name, *bdataFor(GD.CivByKey["francia"], BCastle), len(LinesFor(GD.CivByKey["francia"]))}
	}
	before := take()
	stockAtk := classOf(GD.Units[74].Attacks, 4)
	applyMods(modTestManifest(t, nil), modTestImages())
	resetMods()
	after := take()
	if after.civs != before.civs || after.name != before.name || after.u.HP != before.u.HP || after.u.Name != before.u.Name || after.castle.HP != before.castle.HP ||
		after.lines != before.lines || GD.CivByKey["sample-order"] != nil || modRT != nil {
		t.Fatalf("stock not restored: %+v vs %+v", after, before)
	}
	if classOf(GD.Units[74].Attacks, 4) != stockAtk {
		t.Fatal("attack classes not restored")
	}
	// with no mods every hook gives the stock numbers
	for _, s := range stockAbilities {
		if abilP(&Ent{T: EUnit, U: GD.Units[s.Carriers[0]]}, s.ID) != s.P {
			t.Errorf("%s: stock params changed", s.ID)
		}
	}
	if unitPop(GD.Units[74]) != 1 || modAddedUnit(GD.Units[74]) != nil || modCarrier(GD.Units[74], []int{1751}) {
		t.Error("hooks without mods")
	}
}

func TestModsSaveRoundTrip(t *testing.T) {
	defer resetMods()
	applyMods(modTestManifest(t, nil), modTestImages())
	guard := modTestUnit(t, "sample-guard").ID
	g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 11, Players: []PlayerSetup{{CivKey: "sample-order", Human: true}, {CivKey: "england", Color: 1}}})
	var tc *Ent
	for _, e := range g.Ents {
		if e.T == EBuilding && e.Owner == 0 && e.BK == BTownCenter {
			tc = e
		}
	}
	u := g.SpawnUnit(0, guard, tc.X+6, tc.Y+6)
	g.P[0].Res = [4]float64{1000, 1000, 1000, 1000}
	if !g.CmdTrain(g.P[0], tc, guard, false) {
		t.Fatal("train")
	}
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	// the same mods: everything as saved, no notice
	g2, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	if civID(g2.P[0].Civ) != "sample-order" || g2.byID[u.ID] == nil || g2.byID[u.ID].U.ID != guard || g2.byID[u.ID].St.HP != 120 || g2.ModNotice != "" {
		t.Fatalf("load with mods: civ %s unit %+v notice %q", civID(g2.P[0].Civ), g2.byID[u.ID], g2.ModNotice)
	}
	queued := false
	for _, e := range g2.Ents {
		for _, q := range e.BQueue {
			queued = queued || q.Unit == guard
		}
	}
	if !queued {
		t.Error("queued guard lost")
	}
	// the save records the mods (id, version, name) and the bases of what they added
	data, _ := storageRead(filepath.Join(saveDir(), name))
	if len(data) == 0 {
		t.Fatal("save file")
	}
	// mods switched off: stock definitions, the guard becomes its base unit, the faction its base civilisation, a notice
	resetMods()
	old := curLang
	defer setLang(old)
	setLang("ko")
	g3, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	e := g3.byID[u.ID]
	if e == nil || e.U.ID != 74 || e.St.HP != GD.Units[74].HP || g3.P[0].Civ.Key != "francia" || civID(g3.P[0].Civ) != "francia" {
		t.Fatalf("stock fallback: unit %+v civ %s", e, civID(g3.P[0].Civ))
	}
	if GD.Units[74].Name == "Sample Levy" || g3.P[1].Civ.Name == "Sample Kingdom" {
		t.Fatal("stock names not back")
	}
	if !strings.Contains(g3.ModNotice, "Sample Mod Pack 1.0.0") || !strings.Contains(g3.ModNotice, "모드") {
		t.Fatalf("notice %q", g3.ModNotice)
	}
	for _, e := range g3.Ents {
		for _, q := range e.BQueue {
			if q.Unit >= modUnitFirstID {
				t.Fatal("a queued mod unit survived without its mod")
			}
		}
	}
	for _, l := range langs[1:] {
		setLang(l.Code)
		n := modMissingText([]SaveMod{{ID: modTestID, Version: "1.0.0", Name: "Sample Mod Pack"}})
		if !strings.Contains(n, "Sample Mod Pack 1.0.0") || hasHangul(n) {
			t.Errorf("%s notice not translated: %q", l.Code, n)
		}
	}
	// a save made without mods records none and loads without a notice, with or without mods enabled
	setLang("ko")
	plain := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 12, Players: []PlayerSetup{{CivKey: "england", Human: true}, {CivKey: "francia", Color: 1}}})
	pn, err := SaveGameTo(plain)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(pn)
	applyMods(modTestManifest(t, nil), modTestImages())
	if g4, err := LoadGameFrom(pn); err != nil || g4.ModNotice != "" {
		t.Fatalf("save without mods: %v %q", err, g4.ModNotice)
	}
}

// Saves from before mods (no mods fields) load unchanged: the phase-1 fixture, and any folder of older saves given
// in REALMS_OLD_SAVES (e.g. public.7/.8 saves).
func TestModsOldSavesUnchanged(t *testing.T) {
	files := []string{filepath.Join("testdata", "tactical_phase1.rsav")}
	if dir := os.Getenv("REALMS_OLD_SAVES"); dir != "" {
		more, _ := filepath.Glob(filepath.Join(dir, "*.rsav"))
		files = append(files, more...)
	}
	for i, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Logf("skip %s: %v", f, err)
			continue
		}
		name := "mods-old-save-" + string(rune('a'+i)) + ".rsav"
		if err := storageWrite(filepath.Join(saveDir(), name), data); err != nil {
			t.Fatal(err)
		}
		g, err := LoadGameFrom(name)
		DeleteSave(name)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if g.ModNotice != "" || len(g.P) == 0 {
			t.Fatalf("%s: notice %q", f, g.ModNotice)
		}
		for _, p := range g.P {
			if p.Civ == nil || p.Civ.ModKey != "" {
				t.Fatalf("%s: civ", f)
			}
		}
		g.Update(1.0 / 60)
		t.Logf("%s: %d players, %d entities, mode %s", filepath.Base(f), len(g.P), len(g.Ents), g.S.Mode)
	}
}

func TestModTemplate(t *testing.T) {
	tpl := modTemplate()
	b, err := json.Marshal(tpl)
	if err != nil {
		t.Fatal(err)
	}
	var back struct {
		Factions []struct{ ID string }
		Units    []struct {
			ID  string
			Num int
		}
		Buildings []struct {
			ID       string
			Produces []string
		}
		Abilities []struct {
			ID    string
			Units []string
		}
	}
	json.Unmarshal(b, &back)
	if len(back.Factions) != len(GD.Civs) || len(back.Units) != len(GD.Units) || len(back.Buildings) != int(NumBKinds) || len(back.Abilities) != len(stockAbilities) {
		t.Fatalf("template sizes %d %d %d %d", len(back.Factions), len(back.Units), len(back.Buildings), len(back.Abilities))
	}
	keys := modUnitKeys()
	seen := map[string]bool{}
	for _, u := range back.Units {
		if seen[u.ID] || keys[u.ID] != u.Num || !modRecordRe.MatchString(u.ID) {
			t.Fatalf("unit id %s (%d) does not resolve", u.ID, u.Num)
		}
		seen[u.ID] = true
	}
	for _, f := range back.Factions {
		if !modRefRe.MatchString(f.ID) || GD.CivByKey[f.ID] == nil {
			t.Fatalf("faction id %s", f.ID)
		}
	}
	for _, x := range back.Buildings {
		if _, ok := modBuildingKind(x.ID); !ok || !modRecordRe.MatchString(x.ID) {
			t.Fatalf("building id %s", x.ID)
		}
	}
	if keys["levy_footman"] != 74 || keys["bowman"] != 4 || keys["settler"] != 83 {
		t.Fatal("well-known ids")
	}
}

func TestModSpriteFrames(t *testing.T) {
	sp := &modSprite{FrameWidth: 32, FrameHeight: 48, Frames: 6, FPS: 6}
	// a 3×2 sheet: frames left to right, then the next row; frame numbers wrap
	for f, want := range map[int][2]int{0: {0, 0}, 2: {64, 0}, 3: {0, 48}, 5: {64, 48}, 6: {0, 0}, -1: {64, 48}} {
		r, ok := modFrameRect(sp, 96, 96, f)
		if !ok || r.Min.X != want[0] || r.Min.Y != want[1] || r.Dx() != 32 || r.Dy() != 48 {
			t.Errorf("frame %d at %v", f, r)
		}
	}
	// more frames declared than fit: only the ones on the sheet are used; a frame larger than the sheet: none
	if r, _ := modFrameRect(&modSprite{FrameWidth: 32, FrameHeight: 48, Frames: 99}, 64, 48, 3); r.Min.X != 32 {
		t.Errorf("frames beyond the sheet: %v", r)
	}
	if _, ok := modFrameRect(&modSprite{FrameWidth: 200, FrameHeight: 48, Frames: 1}, 64, 48, 0); ok {
		t.Error("frame larger than the sheet")
	}
	e := &Ent{Anim: 1, AnimT: 0.5}
	if modSpriteFrame(sp, e) != 3 || modSpriteFrame(sp, &Ent{}) != 0 {
		t.Error("animation frame")
	}
}

func TestModUIStringsTranslated(t *testing.T) {
	for ko, tr := range modUIText {
		for _, l := range langs[1:] {
			if tr[l.Code] == "" || hasHangul(tr[l.Code]) || strings.Count(tr[l.Code], "%") != strings.Count(ko, "%") {
				t.Errorf("%q: %s missing or wrong", ko, l.Code)
			}
		}
	}
	for _, s := range stockAbilities {
		if modUIText[s.Name] == nil {
			t.Errorf("ability %s name not translated", s.ID)
		}
	}
}
