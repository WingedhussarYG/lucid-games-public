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
const modTestID = "sample-worlds-mod"

func modTestAsset(p string) string { return "/__lucid_mods/" + modTestID + "/assets/" + p }

func modTestManifest(t *testing.T, over func(m map[string]any)) []byte {
	t.Helper()
	a := modTestAsset
	content := map[string]any{
		"abilities": []any{
			map[string]any{"id": "sample-sprint", "name": "Sample Sprint", "names": map[string]any{"ko-KR": "샘플 질주"}, "basedOn": "force_speed",
				"params": map[string]any{"cooldown": 10, "duration": 9}, "icon": a("icons/sprint.png")},
			map[string]any{"id": "arc_lash", "name": "Sample Lash", "params": map[string]any{"damage": 150}},
		},
		"factions": []any{
			map[string]any{"id": "sample-legion", "name": "Sample Legion", "names": map[string]any{"ko": "샘플 군단"}, "basedOn": "sf_empire", "color": "#3366cc",
				"emblem": a("factions/legion.png"), "units": []any{"sample-ranger"}, "buildings": []any{"sample-bastion"}, "description": "A fictional legion."},
			map[string]any{"id": "sf_obsidianguild", "name": "Sample Guild"},
		},
		"units": []any{
			map[string]any{"id": "etr_trooper_recruit", "name": "Sample Line Trooper", "names": map[string]any{"ko-KR": "샘플 전열 사수", "en-GB": "Sample Line Trooper"},
				"stats": map[string]any{"hp": 60, "attack": 7, "armor": 2, "pierceArmor": 3, "cost": map[string]any{"food": 40, "gold": 15}}},
			map[string]any{"id": "sample-ranger", "name": "Sample Ranger", "names": map[string]any{"ko-KR": "샘플 순찰대"}, "faction": "sample-legion", "basedOn": "etr_trooper_recruit",
				"stats": map[string]any{"hp": 90, "speed": 1.1, "population": 2, "buildTime": 10, "attackSpeed": 1.5}, "abilities": []any{"sample-sprint"},
				"sprite":   map[string]any{"image": a("units/ranger.png"), "frameWidth": 32, "frameHeight": 48, "frames": 4, "fps": 6, "anchorX": 0.5, "anchorY": 1},
				"portrait": a("units/ranger-face.png")},
		},
		"buildings": []any{
			map[string]any{"id": "town-center", "name": "Sample Hall", "produces": []any{"sample-ranger"}},
			map[string]any{"id": "sample-bastion", "name": "Sample Bastion", "basedOn": "castle", "stats": map[string]any{"hp": 3000, "armor": 5, "population": 10, "buildTime": 90}},
		},
		"text": map[string]any{"en-GB": map[string]any{"저장": "Store", "Load": "Fetch"}, "ko": map[string]any{"불러오기": "샘플 불러오기"}},
	}
	mod := map[string]any{"id": modTestID, "version": "1.0.0", "name": "Sample Mod Pack", "author": "Sample Author",
		"permissions": []any{"names", "images", "text", "rts-factions", "rts-units", "rts-buildings", "rts-abilities"},
		"content":     content, "assets": []any{a("icons/sprint.png"), a("factions/legion.png"), a("units/ranger.png"), a("units/ranger-face.png")}}
	m := map[string]any{"schema": 1, "game": "colliding-worlds", "gameVersion": "2.5.2-public.12", "mods": []any{mod}}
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
	a := modTestAsset
	return map[string]*modImage{a("icons/sprint.png"): img(16, 16), a("factions/legion.png"): img(32, 32), a("units/ranger.png"): img(128, 48), a("units/ranger-face.png"): img(40, 40)}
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

func modTestStock(t *testing.T, key string) int {
	t.Helper()
	id := stockUnitKeys()[key]
	if id == 0 {
		t.Fatalf("stock unit %s missing", key)
	}
	return id
}

func modTestAbility(id int, key string) *SFAbility {
	for _, a := range abByUID[id] {
		if a.Key == key {
			return a
		}
	}
	return nil
}

func modTestGame(t *testing.T, seed int64, civs ...string) *Game {
	t.Helper()
	ps := []PlayerSetup{{CivKey: civs[0], Human: true}, {CivKey: civs[1], Color: 1, Team: 1}}
	return NewGame(Settings{Mode: "random", MapType: tmap(0), MapSize: 120, Seed: seed, Difficulty: 1, FactionFamily: v22Science, Players: ps})
}

func TestModsMerge(t *testing.T) {
	tacLoad()
	recruit := modTestStock(t, "etr_trooper_recruit")
	master := modTestStock(t, "etr_master")
	stock := *GD.Units[recruit]
	stock.Attacks = append([][2]int(nil), stock.Attacks...)
	stockLash := *modTestAbility(master, "arc_lash")
	civs := len(GD.Civs)
	defer resetMods()
	rt := applyMods(modTestManifest(t, nil), modTestImages())
	if rt == nil || len(rt.active) != 1 || len(rt.rejected) != 0 {
		t.Fatalf("mod not applied: %+v", rt)
	}
	// a stock unit: stats and name changed in place, main attack/armour classes kept in step
	lv := GD.Units[recruit]
	if lv.Name != "Sample Line Trooper" || lv.HP != 60 || lv.Atk != 7 || lv.MA != 2 || lv.PA != 3 || lv.Cost != (Cost{F: 40, G: 15}) {
		t.Fatalf("trooper override: %+v", lv)
	}
	if classOf(lv.Attacks, clsPierce) != classOf(stock.Attacks, clsPierce)+int(7-stock.Atk) || classOf(lv.Armors, clsMelee) != 2 || classOf(lv.Armors, clsPierce) != 3 {
		t.Fatalf("classes: %v %v (stock %v %v)", lv.Attacks, lv.Armors, stock.Attacks, stock.Armors)
	}
	// a new unit: a copy of its base (data, roster entry) with its own number and stats
	g := modTestUnit(t, "sample-ranger")
	if g.ID < modUnitFirstID || g.Int != stock.Int || g.Cat != stock.Cat || g.FacKey != stock.FacKey || g.HP != 90 || g.Spd != 1.1 || g.Time != 10 || g.Reload != 1.5 || unitPop(g) != 2 {
		t.Fatalf("ranger: %+v pop %d", g, unitPop(g))
	}
	if su := sfUnitByID[g.ID]; su == nil || su.ID != g.ID || su.U != g || su.Role != sfUnitByID[recruit].Role {
		t.Fatalf("ranger roster entry %+v", su)
	}
	if modAddedUnit(g) != GD.Units[recruit] || modAddedUnit(lv) != nil {
		t.Fatal("added-unit fallback")
	}
	// factions: a new one copies its base (and keeps its rules through Key and SF); a stock one is renamed
	so := GD.CivByKey["sample-legion"]
	emp := GD.CivByKey["sf_empire"]
	if so == nil || len(GD.Civs) != civs+1 || so.Key != "sf_empire" || so.SF != emp.SF || civID(so) != "sample-legion" || so.Name != "Sample Legion" || GD.CivByKey["sf_obsidianguild"].Name != "Sample Guild" {
		t.Fatalf("factions: %+v", so)
	}
	found := false
	for _, c := range sfCivs() {
		found = found || c == so
	}
	if !found || !v22FamilyAllowed(so, v22Science) {
		t.Fatal("the new faction is not offered in the faction list")
	}
	if !so.HasUnit(g.ID) || emp.HasUnit(g.ID) {
		t.Fatal("the ranger belongs to the sample legion only (its faction lists it)")
	}
	// production: the town centre ("produces") trains the ranger for the faction that has it, at its base's age
	var line *Line
	for _, l := range LinesFor(so) {
		if l.Tiers[0][0] == g.ID {
			l := l
			line = &l
		}
	}
	if line == nil || line.Bld != BTownCenter || line.Ages[0] != 0 || len(LinesFor(so)) != len(LinesFor(emp))+1 {
		t.Fatalf("ranger line: %+v", line)
	}
	for _, l := range LinesFor(emp) {
		if l.Tiers[0][0] == g.ID {
			t.Fatal("the stock faction trains the ranger")
		}
	}
	gm := modTestGame(t, 7, "sample-legion", "sf_obsidianguild")
	p := gm.P[0]
	if civID(p.Civ) != "sample-legion" || p.Civ.Name != "Sample Legion" {
		t.Fatalf("player civ %s", civID(p.Civ))
	}
	tc := gm.townCenter(0)
	if tc == nil {
		t.Fatal("no town centre")
	}
	p.Res = [4]float64{1000, 1000, 1000, 1000}
	if !gm.CmdTrain(p, tc, g.ID, false) {
		t.Fatal("cannot train the ranger at the town centre")
	}
	if gm.CmdTrain(gm.P[1], tc, g.ID, false) {
		t.Fatal("another player trains at my town centre")
	}
	for i := 0; i < 60*20 && !gm.Over; i++ {
		gm.Update(1.0 / 60)
	}
	trained := 0
	for _, e := range gm.Kuli {
		if e.T == EUnit && !e.Dead && e.Owner == 0 && e.U.ID == g.ID {
			trained++
			if e.St == nil || e.St.HP < 90 {
				t.Fatalf("trained ranger stats %+v", e.St)
			}
		}
	}
	if trained != 1 {
		t.Fatalf("%d rangers trained", trained)
	}
	// buildings: the new bastion is the fortress of the factions that list it; other factions keep theirs
	if d := bdataFor(p.Civ, BCastle); d.HP != 3000 || d.MA != 5 || d.Time != 90 || d.Name != "Sample Bastion" || bldPop(p.Civ, BCastle) != 10 {
		t.Fatalf("bastion: %+v pop %d", d, bldPop(p.Civ, BCastle))
	}
	if d := bdataFor(gm.P[1].Civ, BCastle); d.HP == 3000 || d.Name == "Sample Bastion" {
		t.Fatal("the other faction's fortress changed")
	}
	if bldNameFor(gm.P[1], BTownCenter) != "Sample Hall" || BTownCenter.Name() != "Sample Hall" {
		t.Fatal("town centre renamed for everyone")
	}
	// abilities: the ranger has the sprint copy (same rule, its own numbers); the stock one is unchanged; the retuned
	// stock ability changed for its carriers
	ge := &Ent{T: EUnit, U: g}
	sp := abFind(ge, "force_speed")
	if sp == nil || sp.Cool != 10 || sp.Dur != 9 || sp.Name != "Sample Sprint" || len(abList(ge)) != 1 {
		t.Fatalf("ranger sprint %+v (%d abilities)", sp, len(abList(ge)))
	}
	if st := stockAbilityByID("force_speed").A; st.Cool != 25 || st.Dur != 6 || st == sp {
		t.Fatalf("stock sprint changed: %+v", st)
	}
	if l := modTestAbility(master, "arc_lash"); l.Dmg != 150 || l.Cool != stockLash.Cool || l.Name != "Sample Lash" {
		t.Fatalf("retuned lash %+v", l)
	}
	if names, icons := modUnitAbilities(g); len(names) != 1 || names[0] != "Sample Sprint" || icons[0] == "" {
		t.Fatalf("abilities shown: %v %v", names, icons)
	}
	if modAbilityIcon(sp) == "" || modAbilityIcon(stockAbilityByID("force_speed").A) != "" {
		t.Fatal("ability icon")
	}
	// graphics: sprite, portrait and emblem resolved to the mod's images
	if s := modUnitSprite(g); s == nil || s.Frames != 4 || s.FPS != 6 {
		t.Fatalf("sprite %+v", s)
	}
	if _, emblem := modCivDesc(so); emblem == "" {
		t.Fatal("emblem")
	}
	if modUnitSprite(lv) != nil {
		t.Fatal("the trooper has no sprite: it keeps its model")
	}
	// text: names per language and the text tables
	old := curLang
	defer setLang(old)
	setLang("ko")
	if tr("Sample Line Trooper") != "샘플 전열 사수" || tr("Sample Legion") != "샘플 군단" || tr("불러오기") != "샘플 불러오기" || tr("Sample Ranger (W)") != "샘플 순찰대 (W)" {
		t.Fatalf("ko: %q %q %q", tr("Sample Line Trooper"), tr("Sample Legion"), tr("불러오기"))
	}
	setLang("en")
	if tr("Sample Line Trooper") != "Sample Line Trooper" || tr("저장") != "Store" || tr("Sample Ranger") != "Sample Ranger" || tr("능력: Sample Sprint") != "Abilities: Sample Sprint" {
		t.Fatalf("en: %q %q %q", tr("Sample Line Trooper"), tr("저장"), tr("능력: Sample Sprint"))
	}
	if v := trDict["불러오기"]; v != "" && tr("불러오기") != modTOut(v) {
		t.Fatal("shown-text key")
	}
}

func TestModsClamp(t *testing.T) {
	tacLoad()
	defer resetMods()
	raw := modTestManifest(t, func(m map[string]any) {
		c := m["mods"].([]any)[0].(map[string]any)["content"].(map[string]any)
		c["units"] = []any{map[string]any{"id": "etr_scout", "name": "Sample Scout", "stats": map[string]any{"hp": 1e9, "attack": -4, "speed": 500, "range": -1,
			"sight": 1e5, "buildTime": 0, "population": 1e4, "attackSpeed": 0, "cost": map[string]any{"gold": 5e7, "food": -9}}}}
		c["abilities"] = []any{map[string]any{"id": "ns_curse", "name": "Sample Curse", "params": map[string]any{"radius": 1e6, "duration": -3, "cooldown": 1e9}}}
		c["buildings"] = []any{map[string]any{"id": "house", "name": "Sample House", "stats": map[string]any{"hp": 1e12, "population": 9999, "buildTime": 0}}}
	})
	if rt := applyMods(raw, nil); rt == nil || len(rt.active) != 1 {
		t.Fatal("not applied")
	}
	u := GD.Units[modTestStock(t, "etr_scout")]
	if u.HP != 1e6 || u.Atk != 0 || u.Spd != 100 || u.Rng != 0 || u.LOS != 100 || u.Time != 1 || u.Reload != 0.05 || unitPop(u) != 100 || u.Cost != (Cost{G: 1e6}) {
		t.Fatalf("unit not clamped to the launcher's ranges: %+v pop %d", u, unitPop(u))
	}
	if a := modTestAbility(modTestStock(t, "obg_knight"), "ns_curse"); a.Radius != 100 || a.Dur != 0 || a.Cool != 3600 {
		t.Fatalf("params not clamped: %+v", a)
	}
	c := GD.CivByKey["sf_empire"]
	if d := bdataFor(c, BHouse); d.HP != 1e7 || d.Time != 1 || bldPop(c, BHouse) != 500 {
		t.Fatalf("building not clamped: %+v", d)
	}
	for _, s := range []float64{clampMod(math.NaN(), 1, 2), clampMod(math.Inf(1), 1, 2)} {
		if s < 1 || s > 2 {
			t.Fatal("clampMod")
		}
	}
}

func TestModsRejectOutsideFormat(t *testing.T) {
	tacLoad()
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
	bad("ability code", func(mod map[string]any) {
		content(mod)["abilities"].([]any)[0].(map[string]any)["params"] = map[string]any{"kind": 13}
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
	for _, raw := range [][]byte{[]byte(`{"schema":1,"game":"world-of-realms","mods":[]}`), []byte(`{`), []byte(`{"schema":2,"game":"colliding-worlds"}`), nil} {
		if rt := applyMods(raw, nil); len(activeMods()) != 0 {
			t.Errorf("manifest %q gave mods: %+v", raw, rt)
		}
		resetMods()
	}
	// images not listed in the mod's assets (or of another mod) are not used
	raw := modTestManifest(t, func(m map[string]any) {
		m["mods"].([]any)[0].(map[string]any)["assets"] = []any{"/__lucid_mods/other-mod/assets/units/ranger.png", "/__lucid_mods/" + modTestID + "/assets/../mod.json"}
	})
	applyMods(raw, modTestImages())
	if modUnitSprite(modTestUnit(t, "sample-ranger")) != nil {
		t.Error("an image outside the mod's asset list was used")
	}
	// the stand-alone (non-launcher) build never reads mods
	if b, imgs := readModManifest(); b != nil || imgs != nil {
		t.Error("native build read mods")
	}
}

func TestModsResetRestoresStock(t *testing.T) {
	tacLoad()
	recruit := modTestStock(t, "etr_trooper_recruit")
	master := modTestStock(t, "etr_master")
	type snap struct {
		u       UnitData
		civs    int
		sfCivs  int
		name    string
		castle  BuildingData
		lines   int
		units   int
		roster  int
		abil    int
		lash    SFAbility
		abilLen int
	}
	take := func() snap {
		return snap{*GD.Units[recruit], len(GD.Civs), len(sfCivs()), GD.CivByKey["sf_obsidianguild"].Name, *bdataFor(GD.CivByKey["sf_empire"], BCastle),
			len(LinesFor(GD.CivByKey["sf_empire"])), len(GD.Units), len(sfUnitByID), len(abByUID), *modTestAbility(master, "arc_lash"), len(abByUID[master])}
	}
	before := take()
	stockAtk := classOf(GD.Units[recruit].Attacks, clsPierce)
	applyMods(modTestManifest(t, nil), modTestImages())
	resetMods()
	after := take()
	if after.civs != before.civs || after.sfCivs != before.sfCivs || after.name != before.name || after.u.HP != before.u.HP || after.u.Name != before.u.Name ||
		after.castle.HP != before.castle.HP || after.lines != before.lines || after.units != before.units || after.roster != before.roster || after.abil != before.abil ||
		after.lash.Dmg != before.lash.Dmg || after.lash.Name != before.lash.Name || after.abilLen != before.abilLen || GD.CivByKey["sample-legion"] != nil || modRT != nil {
		t.Fatalf("stock not restored: %+v vs %+v", after, before)
	}
	if classOf(GD.Units[recruit].Attacks, clsPierce) != stockAtk {
		t.Fatal("attack classes not restored")
	}
	if a := stockAbilityByID("force_speed").A; a.Cool != 25 || a.Dur != 6 || !strings.Contains(a.Name, "·") {
		t.Fatalf("stock ability not restored: %+v", a)
	}
	if unitPop(GD.Units[recruit]) != 1 || modAddedUnit(GD.Units[recruit]) != nil || bdataFor(GD.CivByKey["sf_empire"], BTownCenter).Name == "Sample Hall" {
		t.Error("hooks without mods")
	}
}

func TestModsSaveRoundTrip(t *testing.T) {
	tacLoad()
	cleanupSaveDir(t)
	defer resetMods()
	recruit := modTestStock(t, "etr_trooper_recruit")
	applyMods(modTestManifest(t, nil), modTestImages())
	ranger := modTestUnit(t, "sample-ranger").ID
	g := modTestGame(t, 11, "sample-legion", "sf_obsidianguild")
	tc := g.townCenter(0)
	u := g.SpawnUnit(0, ranger, tc.X+6, tc.Y+6)
	g.P[0].Res = [4]float64{1000, 1000, 1000, 1000}
	if !g.CmdTrain(g.P[0], tc, ranger, false) {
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
	if civID(g2.P[0].Civ) != "sample-legion" || g2.byID[u.ID] == nil || g2.byID[u.ID].U.ID != ranger || g2.byID[u.ID].St.HP < 90 || g2.ModNotice != "" {
		t.Fatalf("load with mods: civ %s unit %+v notice %q", civID(g2.P[0].Civ), g2.byID[u.ID], g2.ModNotice)
	}
	queued := false
	for _, e := range g2.Kuli {
		for _, q := range e.BQueue {
			queued = queued || q.Unit == ranger
		}
	}
	if !queued {
		t.Error("queued ranger lost")
	}
	// mods switched off: stock definitions, the ranger becomes its base unit, the faction its base faction, a notice
	resetMods()
	old := curLang
	defer setLang(old)
	setLang("ko")
	g3, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	e := g3.byID[u.ID]
	if e == nil || e.U.ID != recruit || e.St.HP >= 90 || g3.P[0].Civ.Key != "sf_empire" || civID(g3.P[0].Civ) != "sf_empire" {
		t.Fatalf("stock fallback: unit %+v civ %s", e, civID(g3.P[0].Civ))
	}
	if GD.Units[recruit].Name == "Sample Line Trooper" || g3.P[1].Civ.Name == "Sample Guild" {
		t.Fatal("stock names not back")
	}
	if !strings.Contains(g3.ModNotice, "Sample Mod Pack 1.0.0") || !strings.Contains(g3.ModNotice, "모드") {
		t.Fatalf("notice %q", g3.ModNotice)
	}
	for _, e := range g3.Kuli {
		for _, q := range e.BQueue {
			if q.Unit >= modUnitFirstID && q.Unit < modUnitFirstID+10000 {
				t.Fatal("a queued mod unit survived without its mod")
			}
		}
	}
	for i := 0; i < 120; i++ {
		g3.Update(1.0 / 60)
	}
	for _, l := range langs[1:] {
		setLang(l.Code)
		n := tr(modMissingText([]SaveMod{{ID: modTestID, Version: "1.0.0", Name: "Sample Mod Pack"}}))
		if !strings.Contains(n, "Sample Mod Pack 1.0.0") || hasHangul(n) {
			t.Errorf("%s notice not translated: %q", l.Code, n)
		}
	}
	// a save made without mods records none and loads without a notice, with or without mods enabled
	setLang("ko")
	plain := modTestGame(t, 12, "sf_empire", "sf_obsidianguild")
	pn, err := SaveGameTo(plain)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(pn)
	applyMods(modTestManifest(t, nil), modTestImages())
	if g4, err := LoadGameFrom(pn); err != nil || g4.ModNotice != "" {
		t.Fatalf("save without mods: %v", err)
	}
}

// The public rename pass (m728) runs on saves with mods too and never renames what a mod added.
func TestModsRenamePassKeepsMods(t *testing.T) {
	tacLoad()
	cleanupSaveDir(t)
	defer resetMods()
	applyMods(modTestManifest(t, nil), modTestImages())
	g := modTestGame(t, 13, "sample-legion", "sf_obsidianguild")
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	// as if a later release renamed a key equal to the mod's faction id, and an old key the save holds
	cleanupInject(t, "sample-legion", "zznew_civ")
	meta := SaveMeta{Mode: "random"}
	sg := SaveGame{ModCivs: []SaveModCiv{{Key: "sample-legion", Base: "sf_empire"}}}
	sg.Players = []SavePlayer{{CivKey: "sample-legion", Tier: map[string]int{"mod:sample-ranger@town-center": 1}}}
	sg.Kuli = []SaveEnt{{E: Ent{BQueue: []QItem{{Line: "mod:sample-ranger@town-center"}}}}}
	if n := pubRenameSave(&meta, &sg); n != 0 || sg.Players[0].CivKey != "sample-legion" || sg.Players[0].Tier["mod:sample-ranger@town-center"] != 1 || sg.Kuli[0].E.BQueue[0].Line != "mod:sample-ranger@town-center" {
		t.Fatalf("rename pass changed mod keys: %d %+v", n, sg.Players[0])
	}
	// without the mod record the same key is renamed (the pass still runs)
	sg2 := SaveGame{Players: []SavePlayer{{CivKey: "sample-legion"}}}
	if n := pubRenameSave(&meta, &sg2); n != 1 || sg2.Players[0].CivKey != "zznew_civ" {
		t.Fatalf("rename pass did not run: %d %q", n, sg2.Players[0].CivKey)
	}
	g2, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	if civID(g2.P[0].Civ) != "sample-legion" || g2.ModNotice != "" {
		t.Fatalf("loaded civ %s notice %q", civID(g2.P[0].Civ), g2.ModNotice)
	}
}

// Saves from before mods (no mods fields) load unchanged: the tactical fixture, and the public.9 saves in
// CW_PUBLIC9_SAVES (old keys: the rename pass still converts them).
func TestModsOldSavesUnchanged(t *testing.T) {
	tacLoad()
	tacLoad()
	cleanupSaveDir(t)
	files := []string{filepath.Join("testdata", "tactical_phase1.rsav")}
	if dir := os.Getenv("CW_PUBLIC9_SAVES"); dir != "" {
		more, _ := filepath.Glob(filepath.Join(dir, "*.rsav"))
		files = append(files, more...)
	}
	for _, withMods := range []bool{false, true} {
		if withMods {
			applyMods(modTestManifest(t, nil), modTestImages())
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
			for k := 0; k < 30; k++ {
				g.Update(1.0 / 60)
			}
			t.Logf("%s (mods %v): %d players, %d entities, mode %s", filepath.Base(f), withMods, len(g.P), len(g.Kuli), g.S.Mode)
		}
		resetMods()
	}
}

func TestModTemplate(t *testing.T) {
	tacLoad()
	tpl := modTemplate()
	b, err := json.Marshal(tpl)
	if err != nil {
		t.Fatal(err)
	}
	var back struct {
		Factions []struct {
			ID, Short string
			Units     []string
			Buildings []string
		}
		Units []struct {
			ID      string
			Num     int
			Name    string
			Names   map[string]string
			Faction string
		}
		Buildings []struct{ ID string }
		Abilities []struct {
			ID, Key string
			Params  map[string]float64
			Units   []string
		}
	}
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	keys := stockUnitKeys()
	if len(back.Factions) != len(stockFactionCivs()) || len(back.Units) != len(keys) || len(back.Buildings) != int(NumBKinds) || len(back.Abilities) != len(stockAbilities()) {
		t.Fatalf("template sizes %d %d %d %d", len(back.Factions), len(back.Units), len(back.Buildings), len(back.Abilities))
	}
	seen := map[string]bool{}
	named := 0
	for _, u := range back.Units {
		if seen[u.ID] || keys[u.ID] != u.Num || !modRecordRe.MatchString(u.ID) {
			t.Fatalf("unit id %s (%d) does not resolve", u.ID, u.Num)
		}
		seen[u.ID] = true
		if u.Names["en"] != "" {
			named++
		}
	}
	if named < len(back.Units)/2 {
		t.Errorf("only %d of %d units have an English name", named, len(back.Units))
	}
	for _, f := range back.Factions {
		if !modRecordRe.MatchString(f.ID) || GD.CivByKey[f.ID] == nil || sfByKey[f.Short] == nil || len(f.Units) == 0 || len(f.Buildings) == 0 {
			t.Fatalf("faction id %s", f.ID)
		}
		for _, u := range f.Units {
			if !seen[u] {
				t.Fatalf("faction %s lists unit %s", f.ID, u)
			}
		}
	}
	for _, x := range back.Buildings {
		if _, ok := modBuildingKind(x.ID); !ok || !modRecordRe.MatchString(x.ID) {
			t.Fatalf("building id %s", x.ID)
		}
	}
	ab := map[string]bool{}
	for _, a := range back.Abilities {
		if ab[a.ID] || !modRecordRe.MatchString(a.ID) || stockAbilityByID(a.ID) == nil || stockAbilityByID(a.ID).A.Key != a.Key {
			t.Fatalf("ability id %s (%s)", a.ID, a.Key)
		}
		ab[a.ID] = true
	}
	if !ab["force_speed"] || !ab["arc_lash"] || keys["etr_trooper_recruit"] == 0 {
		t.Fatal("well-known ids")
	}
}

func TestModSpriteFrames(t *testing.T) {
	tacLoad()
	sp := &modSprite{FrameWidth: 32, FrameHeight: 48, Frames: 6, FPS: 6}
	// a 3×2 sheet: frames left to right, then the next row; frame numbers wrap
	for f, want := range map[int][2]int{0: {0, 0}, 2: {64, 0}, 3: {0, 48}, 5: {64, 48}, 6: {0, 0}, -1: {64, 48}} {
		r, ok := modFrameRect(sp, 96, 96, f)
		if !ok || r.Min.X != want[0] || r.Min.Y != want[1] || r.Dx() != 32 || r.Dy() != 48 {
			t.Errorf("frame %d at %v", f, r)
		}
	}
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
	tacLoad()
	old := curLang
	defer setLang(old)
	for ko, tab := range modUIText {
		for _, l := range langs[1:] {
			if tab[l.Code] == "" || hasHangul(tab[l.Code]) || strings.Count(tab[l.Code], "{0}") != strings.Count(ko, "%") {
				t.Errorf("%q: %s missing or wrong", ko, l.Code)
			}
		}
	}
	for _, l := range langs[1:] {
		setLang(l.Code)
		for _, s := range []string{"모드 적용 (3)", "모드를 불러오지 못했습니다: x-mod: bad", "능력: Sample"} {
			if v := tr(s); hasHangul(v) {
				t.Errorf("%s: %q → %q", l.Code, s, v)
			}
		}
	}
}
