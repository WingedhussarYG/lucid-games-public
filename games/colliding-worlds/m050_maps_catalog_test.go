package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

// Every map id that shipped before the catalogue was reorganised. Saved games refer to these.
const legacyMapIDs = `arabia arena blackforest goldrush nomad basidek steppe highland rivers riverdivide valley mountainpass fortress hideout lombardia hillfort acropolis goldenpit budapest oasis cenotes africanclearing kilimanjaro mongolia yucatan atacama ghostlake frigidlake fourlakes craterlake alpinelakes mirata megarandom randommap randomwater randomreal islands teamislands archipelago migration mediterranean baltic coastal continental lakes scandinavia saltmarsh bogislands pacificislands sandbank britain france iberia italy mideast norway eastsea texas byzantium centralamerica caucasus india indochina blacksea aralsea westafrica hornofafrica caribbean amazon siberia levant mexico korea aegean egypt china japan anatolia city_canyon city_rooftops city_hive p_pakobar p_razosa p_tosime p_mupuvo p_vigila p_latusep p_tapezuk p_vireluk p_divovuf p_ravogal p_ludipar p_dadotev p_bitates p_naruvit p_simupa p_zikafe p_veronad p_zurimad e_forge e_city e_ice e_desert e_agri e_temperate e_ocean e_hulk e_mining e_ruins e_senike e_zikikar e_jungle e_migration p_makura p_genitef p_lesobiz p_nusolov p_dunoriv p_pirefaf p_vabena p_pivovos p_zofadug p_lemutol p_lebobus p_ripimu p_zezofal p_lagavir p_zadulug p_rakizev p_rulezim p_foburor p_nubusu p_pebivo p_tobadar p_nakisu p_pagumaz p_fuzumuz p_nuramo p_vipavaf c_canyon c_rooftops c_hive p_desebeb p_mumivig p_fadode p_zefogi p_bonume p_rekemod p_fogarof p_supidar p_tegokeb p_gabosil p_buturov p_fepesep p_kolari p_podugap p_random`

func TestMapCatalog(t *testing.T) {
	loadGameData()
	count := map[string]int{}
	seen := map[string]bool{}
	gens := map[string]string{}
	for _, mt := range mapTypes {
		d := mapDefOf(mt.Key)
		if d.Key != mt.Key || seen[mt.Key] {
			t.Fatalf("map %q is not registered exactly once", mt.Key)
		}
		seen[mt.Key] = true
		if indexOf(mapCats, d.Cat) == 0 && d.Cat != mapCats[0] {
			t.Errorf("map %q has unknown category %q", d.Key, d.Cat)
		}
		if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Desc) == "" {
			t.Errorf("map %q lacks a name or description", d.Key)
		}
		count[d.Cat]++
		if d.Mask != nil || namedSkirmish(d.Key) || d.Cat == mcMisc {
			continue
		}
		g := mapGen[d.Key]
		if o := gens[g]; o != "" && !(g == "goldrush") {
			t.Errorf("maps %q and %q share the layout %q", o, d.Key, g)
		}
		gens[g] = d.Key
	}
	lo, hi := 1<<30, 0
	for _, c := range mapCats {
		n := count[c]
		if n == 0 {
			t.Errorf("category %q is empty", c)
		}
		lo, hi = min(lo, n), max(hi, n)
	}
	if hi > 16 {
		t.Errorf("largest category holds %d maps", hi)
	}
	names := map[string]string{}
	for _, mt := range mapTypes {
		if o := names[mt.Name]; o != "" {
			t.Errorf("maps %q and %q share the name %q", o, mt.Key, mt.Name)
		}
		names[mt.Name] = mt.Key
	}
	legacy := strings.Fields(legacyMapIDs)
	for _, k := range legacy {
		if mapDefOf(k).Key != k {
			t.Errorf("legacy map id %q is no longer registered", k)
		}
		if to := canonMapKey(k); !seen[to] {
			t.Errorf("legacy map id %q resolves to unlisted %q", k, to)
		}
	}
	if canonMapKey("no-such-map") != sfDefaultMap || !seen[sfDefaultMap] {
		t.Errorf("unknown ids must fall back to the listed default map")
	}
	for _, k := range []string{"randommap", "randomwater", "randomreal", "p_random"} {
		pool := mapPool(k)
		if len(pool) < 5 {
			t.Errorf("random picker %q has only %d maps", k, len(pool))
		}
		for _, m := range pool {
			if !seen[m] || mapDefOf(m).Cat == mcMisc {
				t.Errorf("random picker %q offers %q", k, m)
			}
		}
	}
	for _, l := range langs {
		if l.Code == "ko" {
			continue
		}
		b, err := langFS.ReadFile("assets/lang/" + l.Code + ".json")
		if err != nil {
			t.Fatal(err)
		}
		dict := map[string]string{}
		if err := json.Unmarshal(b, &dict); err != nil {
			t.Fatal(err)
		}
		miss := 0
		need := append([]string{"지도 선택"}, mapCats...)
		for _, mt := range mapTypes {
			need = append(need, mt.Name, mapDefOf(mt.Key).Desc)
		}
		for _, s := range need {
			if tr := dict[s]; strings.TrimSpace(tr) == "" || hasHangul(tr) {
				miss++
				if miss <= 80 {
					t.Errorf("%s: no translation for %q", l.Code, s)
				}
			}
		}
	}
	t.Logf("%d listed maps in %d categories (%d-%d per category); %d legacy ids resolve; %d languages checked", len(mapTypes), len(mapCats), lo, hi, len(legacy), len(langs)-1)
}

type mapProbe struct {
	water, shallow, forest float64
	land                   []int32
	gold, stone, wood      []int
	walk, sail, docks      bool
	minSep                 float64
}

func probeMap(g *Game) mapProbe {
	m := g.Map
	var pr mapProbe
	n := float64(len(m.T))
	for _, t := range m.T {
		switch t {
		case TWater:
			pr.water += 1 / n
		case TShallow:
			pr.shallow += 1 / n
		case TForest:
			pr.forest += 1 / n
		}
	}
	flood := func(x0, y0 int, ok func(i int) bool) []bool {
		seen := make([]bool, len(m.T))
		if !m.In(x0, y0) {
			return seen
		}
		q := []int{m.I(x0, y0)}
		seen[q[0]] = true
		for k := 0; k < len(q); k++ {
			x, y := q[k]%m.W, q[k]/m.W
			for _, d := range dirs8[:4] {
				nx, ny := x+d[0], y+d[1]
				if m.In(nx, ny) && !seen[m.I(nx, ny)] && ok(m.I(nx, ny)) {
					seen[m.I(nx, ny)] = true
					q = append(q, m.I(nx, ny))
				}
			}
		}
		return seen
	}
	walkable := func(i int) bool { return m.T[i] != TWater && m.Occ[i] == 0 }
	type home struct {
		x, y int
		p    *Player
	}
	var homes []home
	for _, p := range g.P {
		if tc := g.townCenter(p.ID); tc != nil {
			x, y, _ := m.FreeNear(int(tc.CX())+4, int(tc.CY())+4, false)
			homes = append(homes, home{x, y, p})
			continue
		}
		for _, e := range g.Kuli {
			if !e.Dead && e.Owner == p.ID && e.T == EUnit {
				homes = append(homes, home{int(e.X), int(e.Y), p})
				break
			}
		}
	}
	pr.walk, pr.sail, pr.docks, pr.minSep = true, true, true, math.Inf(1)
	// the main sea is the largest body of water ships can use
	var sea []bool
	done := make([]bool, len(m.T))
	best := 0
	for i, t := range m.T {
		if t != TWater || done[i] {
			continue
		}
		f := flood(i%m.W, i/m.W, func(j int) bool { return shipWaterT(m.T[j]) })
		cnt := 0
		for j, v := range f {
			if v {
				done[j] = true
				cnt++
			}
		}
		if cnt > best {
			best, sea = cnt, f
		}
	}
	for i, h := range homes {
		for _, o := range homes[:i] {
			pr.minSep = math.Min(pr.minSep, math.Hypot(float64(h.x-o.x), float64(h.y-o.y)))
		}
		reach := flood(h.x, h.y, walkable)
		for _, o := range homes {
			if !reach[m.I(o.x, o.y)] {
				pr.walk = false
			}
		}
		pr.land = append(pr.land, m.landAt(h.x, h.y))
		gold, stone, wood := 0, 0, 0
		for _, e := range g.Kuli {
			if e.Dead || e.T != ENature || math.Hypot(e.X-float64(h.x), e.Y-float64(h.y)) > 30 {
				continue
			}
			near := false
			for _, d := range dirs8 {
				if x, y := int(e.X)+d[0], int(e.Y)+d[1]; m.In(x, y) && reach[m.I(x, y)] {
					near = true
				}
			}
			if !near {
				continue
			}
			switch e.NK {
			case NGold:
				gold++
			case NStone:
				stone++
			case NTree:
				wood++
			}
		}
		pr.gold, pr.stone, pr.wood = append(pr.gold, gold), append(pr.stone, stone), append(pr.wood, wood)
		// open water of the main sea and a dock site, both on a shore this player can walk to
		water, dock := false, false
		for y := 0; y < m.H && !(water && dock); y++ {
			for x := 0; x < m.W; x++ {
				near := func(r int) bool {
					for dy := -r; dy <= r; dy++ {
						for dx := -r; dx <= r; dx++ {
							if m.In(x+dx, y+dy) && reach[m.I(x+dx, y+dy)] {
								return true
							}
						}
					}
					return false
				}
				if !water && sea != nil && sea[m.I(x, y)] && m.T[m.I(x, y)] == TWater && near(3) {
					water = true
				}
				if !dock && g.CanPlace(h.p, BDock, x, y) && near(5) {
					dock = true
				}
			}
		}
		if !water {
			pr.sail = false
		}
		if !dock {
			pr.docks = false
		}
	}
	return pr
}

type waterBand struct{ lo, hi float64 }

// Intended share of open water plus shallows, by layout, at the recommended map size.
var mapWaterBands = map[string]waterBand{
	"twinseas": {0.2, 0.42}, "isthmus": {0.14, 0.34}, "strait": {0.2, 0.4}, "peninsulas": {0.25, 0.7}, "atoll": {0.35, 0.58},
	"fjords": {0.3, 0.58}, "greatbay": {0.15, 0.36}, "skerries": {0.38, 0.6}, "delta": {0.14, 0.34}, "canals": {0.14, 0.32},
	"moats": {0.04, 0.3}, "islands": {0.5, 0.86}, "teamislands": {0.3, 0.88}, "archipelago": {0.5, 0.88}, "migration": {0.45, 0.8},
	"coastal": {0.22, 0.42}, "continental": {0.38, 0.56}, "baltic": {0.18, 0.4}, "mediterranean": {0.05, 0.16}, "sandbank": {0.1, 0.26},
	"yucatan": {0.04, 0.14}, "scandinavia": {0.1, 0.28}, "bogislands": {0.3, 0.9}, "pacificislands": {0.4, 0.9},
	"lanes": {0, 0.01}, "ridgemaze": {0, 0.01}, "groves": {0, 0.01}, "craters": {0, 0.01},
}

func TestMapGeneration(t *testing.T) {
	loadGameData()
	type cfg struct {
		size, np int
		teams    bool
	}
	cfgs := []cfg{{96, 2, false}, {120, 2, false}, {120, 3, false}, {144, 4, false}, {144, 4, true}, {168, 6, true}, {200, 8, false}}
	seeds := []int64{11, 2027, 90001}
	if os.Getenv("CW_MAPTEST_QUICK") != "" {
		seeds = seeds[:1]
	}
	games, naval, fails := 0, 0, 0
	bad := func(format string, a ...any) {
		fails++
		if fails <= 60 {
			t.Errorf(format, a...)
		}
	}
	var rows []string
	for _, fam := range []string{v22Science, v22Fantasy} {
		civs := v22FamilyCivs(fam)
		for mi, mt := range mapTypes {
			d := mapDefOf(mt.Key)
			if d.Cat == mcMisc && d.Shape == nil && !d.Nomad {
				continue
			}
			if fam == v22Fantasy && mi%3 != 0 {
				continue
			}
			planet := sfPlanetByKey[d.Key]
			void := planet != nil && planet.Void
			var wsum float64
			wn := 0
			for _, c := range cfgs {
				for _, seed := range seeds {
					var ps []PlayerSetup
					for i := 0; i < c.np; i++ {
						team := 0
						if c.teams {
							team = 1 + i*2/c.np
						}
						ps = append(ps, PlayerSetup{CivKey: civs[(i*5+int(seed)+mi)%len(civs)].Key, Color: i, Team: team})
					}
					g := NewGame(Settings{FactionFamily: fam, Mode: "random", MapType: d.Key, MapSize: c.size, Players: ps, Difficulty: 1, Seed: seed + int64(mi)*131})
					games++
					id := fmt.Sprintf("%s(%s) %s size=%d players=%d teams=%v seed=%d", d.Key, d.Name, fam, c.size, c.np, c.teams, seed)
					pr := probeMap(g)
					if len(pr.land) != c.np {
						bad("%s: only %d of %d players were placed", id, len(pr.land), c.np)
						continue
					}
					if pr.minSep < 12 {
						bad("%s: two starts are only %.0f tiles apart", id, pr.minSep)
					}
					wet := pr.water + pr.shallow
					if c.np <= 4 {
						wsum += wet
						wn++
					}
					if d.Naval {
						naval++
						if !pr.sail {
							bad("%s: a start has no open water joined to the common sea", id)
						}
						if !pr.docks {
							bad("%s: a start has no dock site on its own shore", id)
						}
					} else if !d.NoLink && !pr.walk {
						bad("%s: starts are not joined by land or shallows", id)
					}
					if d.Mask != nil || namedSkirmish(d.Key) || d.Nomad {
						continue
					}
					for _, set := range []struct {
						name string
						v    []int
						min  int
					}{{"gold", pr.gold, 7}, {"stone", pr.stone, 4}, {"wood", pr.wood, 20}} {
						lo, hi := set.v[0], set.v[0]
						for _, v := range set.v {
							lo, hi = min(lo, v), max(hi, v)
						}
						if lo < set.min {
							bad("%s: a start has only %d %s tiles in reach", id, lo, set.name)
						}
						if set.name == "gold" && d.Cat != mcPrize && d.Cat != mcCity && float64(lo) < 0.33*float64(hi) {
							bad("%s: gold in reach ranges from %d to %d tiles", id, lo, hi)
						}
					}
				}
			}
			if wn > 0 && !void && fam == v22Science {
				w := wsum / float64(wn)
				rows = append(rows, fmt.Sprintf("%s|%s|%s|%s|%.1f", d.Key, d.Name, d.Cat, mapGen[d.Key], w*100))
				if b, ok := mapWaterBands[mapGen[d.Key]]; ok && d.Mask == nil && !namedSkirmish(d.Key) && (w < b.lo || w > b.hi) {
					bad("%s(%s): water share %.1f%% is outside the intended %.0f-%.0f%%", d.Key, d.Name, w*100, b.lo*100, b.hi*100)
				}
				switch d.Cat {
				case mcIsles:
					if w < 0.2 {
						bad("%s(%s): an island map with %.1f%% water", d.Key, d.Name, w*100)
					}
				case mcCoast:
					if w < 0.04 {
						bad("%s(%s): a coast map with %.1f%% water", d.Key, d.Name, w*100)
					}
				case mcOpen, mcForest:
					if w > 0.06 {
						bad("%s(%s): a land map with %.1f%% water", d.Key, d.Name, w*100)
					}
				case mcRealS:
					if w < 0.38 {
						bad("%s(%s): filed under sea with %.1f%% water", d.Key, d.Name, w*100)
					}
				case mcRealL:
					if w > 0.48 {
						bad("%s(%s): filed under land with %.1f%% water", d.Key, d.Name, w*100)
					}
				}
			}
		}
	}
	if out := os.Getenv("CW_MAPTEST_OUT"); out != "" {
		os.WriteFile(out, []byte(strings.Join(rows, "\n")+"\n"), 0o644)
	}
	t.Logf("%d generated games over %d listed maps (%d on ship-only maps), %d failed checks", games, len(mapTypes), naval, fails)
}
