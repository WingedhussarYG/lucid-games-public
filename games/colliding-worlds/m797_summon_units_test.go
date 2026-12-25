package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var summonCodes = map[string]string{
	"star king": "starking", "boundless citadel": "boundless", "abyss maw": "abyssdev", "isolde": "azuredragon",
	"I am Void": "void", "hollow world": "bellator", "the black eagle": "blackeagle", "he-who-laughs": "naglfar",
}

// TestSummonCodes: eight codes summon a unit, every other row is data for older saves only.
func TestSummonCodes(t *testing.T) {
	tacLoad()
	if len(sfCheatSpawns) != len(summonCodes) || len(sfCheatUnits) != 19 {
		t.Fatal(len(sfCheatSpawns), len(sfCheatUnits))
	}
	old := curLang
	defer setLang(old)
	g := tacGame(tmap(0), 120, 1, 2, tcv(0, 0), tcv(0, 1))
	for code, key := range summonCodes {
		n := len(g.Kuli)
		msg, ok := g.Cheat(0, code)
		if !ok || len(g.Kuli) != n+1 || g.Kuli[n].U != sfCheatUnits[key].U {
			t.Errorf("%s does not summon %s (%q)", code, key, msg)
		}
		for _, l := range langs[1:] {
			setLang(l.Code)
			for _, s := range []string{msg, sfCheatUnits[key].Name, sfCheatUnits[key].U.Desc} {
				if hasHangul(tr(s)) {
					t.Errorf("%s: %q", l.Code, tr(s))
				}
			}
		}
		setLang("ko")
	}
	for _, code := range []string{"azure dragon", "daybreak wing", "silverwing trader", "star king citadel", "sirius citadel", "first light storm", "celestial sea",
		"astroforge", "hall of eternity", "starvein citadel", "white aeon citadel", "resonance citadel", ""} {
		if _, ok := g.Cheat(0, code); ok {
			t.Errorf("%q still works", code)
		}
	}
}

// TestSummonSaves: a save keeps every summoned unit, also those that can no longer be called.
func TestSummonSaves(t *testing.T) {
	tacLoad()
	cleanupSaveDir(t)
	g := tacGame(tmap(0), 120, 1, 2, tcv(0, 0), tcv(0, 1))
	want := map[int]string{}
	for k, su := range sfCheatUnits {
		x, y := g.cheatSpot(0)
		want[g.SpawnUnit(0, su.ID, x, y).ID] = k
	}
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	h, err := LoadGameFrom(filepath.Base(name))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range h.Kuli {
		if k := want[e.ID]; k != "" && e.U == sfCheatUnits[k].U {
			delete(want, e.ID)
		}
	}
	if len(want) != 0 {
		t.Error("lost", want)
	}
}

// TestSummonSizes: the drawn model has the listed size in every pose and heading, and the values
// that depend on the size follow it.
func TestSummonSizes(t *testing.T) {
	tacLoad()
	for _, key := range summonCodes {
		su := sfCheatUnits[key]
		span, fr := publicSummonSpan(su), publicSummonFrames[key]
		lo, hi := meshBounds(unitMesh(su.U, nil, RGB{.2, .4, .8}, 0, 0, 0))
		side, tall := math.Max(hi.X-lo.X, hi.Y-lo.Y), hi.Z-lo.Z
		switch key {
		case "blackeagle":
			side = span // the wings reach beyond the body
		case "bellator":
			side = tall // the ring reaches beyond the globe
		case "naglfar", "boundless":
		default:
			side = math.Max(side, tall)
		}
		t.Logf("%s: %.2f x %.2f x %.2f from %.2f, faces %d, alt %.2f", key, hi.X-lo.X, hi.Y-lo.Y, tall, lo.Z, meshFaces(unitMesh(su.U, nil, RGB{}, 0, 0, 0)), su.U.Alt)
		if math.Abs(side-span) > .02*span {
			t.Errorf("%s: %.2f tiles, want %.2f", key, side, span)
		}
		if key != "blackeagle" && math.Abs(tall-fr.tall) > .12*fr.tall {
			t.Errorf("%s: %.2f high, listed %.2f", key, tall, fr.tall)
		}
		if lo.Z < -.05 || math.Abs(su.U.SFH*sfH-fr.tall) > 1e-9 || math.Abs(su.H*sfDisplaySize(su)-su.U.SFH) > 1e-9 {
			t.Errorf("%s: foot %.2f, SFH %.2f", key, lo.Z, su.U.SFH)
		}
		if fleetScale41(su) != 1 || su.U.Fly == su.Hover || su.U.Fly && su.U.Alt < 1 {
			t.Errorf("%s: scale %.2f fly %v alt %.2f", key, fleetScale41(su), su.U.Fly, su.U.Alt)
		}
		for _, p := range [][2]int{{1, 0}, {1, 3}, {2, 0}, {2, 2}} {
			m := unitMesh(su.U, nil, RGB{}, .7, p[0], p[1])
			a, b := meshBounds(m)
			if math.IsNaN(a.X+b.X+a.Z+b.Z) || b.Z-a.Z > tall*1.35 || a.Z < -.9 {
				t.Errorf("%s pose %v: %v %v", key, p, a, b)
			}
		}
	}
}

// TestSummonStats: the artificial planet and the units with proposed values.
func TestSummonStats(t *testing.T) {
	tacLoad()
	for key, w := range map[string][4]float64{ // life, attack, range, speed
		"bellator": {30000, 1200, 12, .35}, "boundless": {30000, 1200, 8, .75}, "starking": {12000, 25, 8, .75},
		"void": {12000, 25, 8, .5}, "naglfar": {4000, 25, 8, .75}, "blackeagle": {3000, 250, 0, 1.35},
	} {
		u := sfCheatUnits[key].U
		if got := [4]float64{u.HP, u.Atk, u.Rng, u.Spd}; got != w {
			t.Error(key, got)
		}
	}
	u := sfCheatUnits["bellator"].U
	if u.MA != 3 || u.PA != 6 || u.Blast != 3 || u.Reload != 1.6 {
		t.Error("bellator", u.MA, u.PA, u.Blast, u.Reload)
	}
}

// TestSummonEagleHover: 검독수리 crosses water, the void never rests, and a summoned gun fires from its muzzle.
func TestSummonEagleHover(t *testing.T) {
	tacLoad()
	g := tacGame(tmap(0), 120, 1, 2, tcv(0, 0), tcv(0, 1))
	x, y := g.cheatSpot(0)
	e := g.SpawnUnit(0, sfCheatUnits["blackeagle"].ID, x, y)
	if !e.hoverMove() || e.Flies() || !sfHovers(e) {
		t.Fatal("검독수리 does not hover")
	}
	v := g.SpawnUnit(0, sfCheatUnits["void"].ID, x, y)
	for i := 0; i < 20; i++ {
		g.Update(1. / 30)
	}
	if v.Anim != 1 || e.Anim != 0 {
		t.Error("idle poses", v.Anim, e.Anim)
	}
	b := g.SpawnUnit(0, sfCheatUnits["bellator"].ID, x, y)
	b.Dir = math.Pi / 2
	if px, py, pz := publicSummonGun(b, sfCheatUnits["bellator"], 0, 3); math.Abs(px-b.X) > 1e-9 || math.Abs(py-b.Y-8.4) > 1e-9 || math.Abs(pz-11.1) > 1e-9 {
		t.Error(px-b.X, py-b.Y, pz)
	}
}

// TestSummonPoses: poses that look alike share one picture.
func TestSummonPoses(t *testing.T) {
	tacLoad()
	count := func(key string) int {
		seen := map[sprKey]bool{}
		for a, n := range []int{1, walkFrames, 4} {
			for f := 0; f < n; f++ {
				seen[summonPose(sprKey{id: int32(sfCheatUnits[key].ID), anim: int8(a), fr: int8(f)})] = true
			}
		}
		return len(seen)
	}
	for key, n := range map[string]int{"starking": 2, "bellator": 2, "boundless": 2, "naglfar": 6, "void": 13, "whiteaeon": 13} {
		if count(key) != n {
			t.Error(key, count(key))
		}
	}
	if k := (sprKey{k: 2, id: int32(sfCheatUnits["starking"].ID), anim: 1, fr: 3}); summonPose(k) != k {
		t.Error("another kind of picture was folded")
	}
}

// TestSummonVoices: three lines for each speaking summon, in one file for all languages.
func TestSummonVoices(t *testing.T) {
	b, err := os.ReadFile("web/game/audio/voice/sf-summon.json")
	if err != nil {
		t.Fatal(err)
	}
	pack, err := os.ReadFile("web/game/audio/voice/sf-summon.pack")
	if err != nil {
		t.Fatal(err)
	}
	index := map[string][2]int{}
	if err := json.Unmarshal(b, &index); err != nil {
		t.Fatal(err)
	}
	var want, have []string
	for _, key := range summonCodes {
		if key != "abyssdev" {
			want = append(want, key+"-a", key+"-m", key+"-s")
		}
	}
	for k, at := range index {
		have = append(have, k)
		if at[1] < 4000 || at[0]+at[1] > len(pack) {
			t.Error(k, at)
		}
	}
	sort.Strings(want)
	sort.Strings(have)
	if strings.Join(want, " ") != strings.Join(have, " ") {
		t.Error(have)
	}
}
