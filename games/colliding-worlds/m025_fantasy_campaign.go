package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func (gx *Galaxy) isContinent() bool { return gx != nil && gx.Continent != nil }
func (gx *Galaxy) campaignFamily() string {
	if gx.isContinent() {
		return v22Fantasy
	}
	return v22Science
}
func campaignAllowed(gx *Galaxy) bool {
	if gx == nil || len(gx.Fac) == 0 || len(gx.Fac) > 8 {
		return false
	}
	for _, f := range gx.Fac {
		if !v22FamilyAllowed(GD.CivByKey[f.Civ], gx.campaignFamily()) {
			return false
		}
	}
	return !gx.isContinent() || gx.validateContinent() == nil
}

func (gx *Galaxy) attachContinent() {
	w := gx.Continent
	if w == nil {
		return
	}
	gx.Planets = make([]GxPlanet, len(w.Regions))
	for i, r := range w.Regions {
		t := w.Terrain[i]
		lanes := append(append([]int(nil), r.Adj...), t.Sea...)
		gx.Planets[i] = GxPlanet{Name: r.Name, Env: t.Env, X: r.X, Y: r.Y, Lanes: lanes, Regions: w.Regions[i : i+1], Orbital: t.Projects}
	}
}
func (gx Galaxy) MarshalJSON() ([]byte, error) {
	type plain Galaxy
	if gx.Continent == nil {
		return json.Marshal(plain(gx))
	}
	w := *gx.Continent
	w.Terrain = append([]ContinentTerrain(nil), w.Terrain...)
	for i := range w.Terrain {
		if i < len(gx.Planets) {
			w.Terrain[i].Projects = gx.Planets[i].Orbital
		}
	}
	gx.Continent = &w
	gx.Planets = nil
	return json.Marshal(plain(gx))
}
func (gx *Galaxy) UnmarshalJSON(b []byte) error {
	type plain Galaxy
	if err := json.Unmarshal(b, (*plain)(gx)); err != nil {
		return err
	}
	if gx.Continent != nil {
		if err := gx.validateContinent(); err != nil {
			return err
		}
		gx.attachContinent()
	}
	return nil
}
func (gx *Galaxy) validateContinent() error {
	w := gx.Continent
	fail := func() error {
		return fmt.Errorf("대륙 저장 데이터가 손상되었거나 지원하지 않는 형식입니다.")
	}
	if w == nil || len(gx.Fac) < 2 || w.Version < 1 || w.Version > 3 || (w.Version == 3 && !r24vValid(w)) || (w.Version < 3 && (w.Tmpl != 0 || w.Tmpl2 != 0)) || w.Width != continentWidth || w.Height != continentHeight || len(w.Cells) != w.Width*w.Height || len(w.Regions) < 36 || len(w.Regions) > 84 || len(w.Terrain) != len(w.Regions) || w.Kind < 1 || w.Kind >= len(continentKinds) {
		return fail()
	}
	for _, id := range w.Cells {
		if id < -1 || int(id) >= len(w.Regions) {
			return fail()
		}
	}
	for i, r := range w.Regions {
		if r.Owner < -1 || r.Owner >= len(gx.Fac) || r.X < 0 || r.X >= 1 || r.Y < 0 || r.Y >= 1 || math.IsNaN(r.X) || math.IsNaN(r.Y) || sfPlanetByKey[w.Terrain[i].Env] == nil {
			return fail()
		}
		if c := r.City; c != nil {
			if c.Size != colonySide && c.Size != colonyLegacySide || len(c.Tiles) != c.Size*c.Size || len(c.Terrain) != len(c.Tiles) {
				return fail()
			}
			for _, t := range c.Tiles {
				if t.Kind < 0 || t.Kind >= cbCount || t.Level < 0 || t.Level > 3 {
					return fail()
				}
			}
		}
		for _, j := range r.Adj {
			if j < 0 || j >= len(w.Regions) || j == i || !gxHas(w.Regions[j].Adj, i) {
				return fail()
			}
		}
		for _, j := range w.Terrain[i].Sea {
			if j < 0 || j >= len(w.Regions) || j == i || !w.Terrain[i].Coastal || !w.Terrain[j].Coastal || !gxHas(w.Terrain[j].Sea, i) {
				return fail()
			}
		}
	}
	for _, t := range w.Terrain {
		for _, p := range t.Projects {
			if p.Kind < 0 || p.Kind >= len(colonyOrbitDefs) || p.Owner < 0 || p.Owner >= len(gx.Fac) || p.Stage < 0 || p.Stage > 3 {
				return fail()
			}
		}
	}
	battles := append([]GxBattle(nil), gx.Pending...)
	if gx.Cur != nil {
		battles = append(battles, *gx.Cur)
	}
	for _, b := range battles {
		if b.P < 0 || b.P >= len(w.Regions) || b.R != 0 || b.Att < 0 || b.Att >= len(gx.Fac) || b.Def < -1 || b.Def >= len(gx.Fac) || b.ID > w.NextBattle {
			return fail()
		}
	}
	for _, f := range gx.Fac {
		if !v22FamilyAllowed(GD.CivByKey[f.Civ], v22Fantasy) || f.Home < 0 || f.Home >= len(w.Regions) || f.Color < 0 || f.Color >= len(playerColors) {
			return fail()
		}
	}
	return nil
}
func newContinent(civ string, rivals, diff, kind, count int, seed int64) *Galaxy {
	if !v22FamilyAllowed(GD.CivByKey[civ], v22Fantasy) {
		return nil
	}
	gx := &Galaxy{Seed: seed, Diff: clampi(diff, 0, 3), Rivals: clampi(rivals, 1, 7), Turn: 1, SelR: 0, Continent: generateContinent(seed, kind, count)}
	rng := rand.New(rand.NewSource(seed ^ 0x736f6369))
	pool := v22FamilyCivs(v22Fantasy)
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	gx.Fac = append(gx.Fac, GxFaction{Civ: civ, Color: 0, Alive: true, Human: true})
	for _, c := range pool {
		if c.Key == civ {
			continue
		}
		gx.Fac = append(gx.Fac, GxFaction{Civ: c.Key, Color: len(gx.Fac), Alive: true})
		if len(gx.Fac) == gx.Rivals+1 {
			break
		}
	}

	w := gx.Continent
	var homes []int
	for try := 1; !gx.continentHomes(rng, &homes); try++ {
		if try > 24 {
			return nil
		}
		t2 := w.Tmpl2
		if try > 12 {
			t2 = 0
		}
		gx.Continent = generateContinentT(seed, w.Kind, count, w.Tmpl, t2, (w.Var+try*7717)&(1<<20-1))
		gx.Continent.Kind = w.Kind
	}
	w = gx.Continent
	gx.attachContinent()
	gx.SelP = homes[0]
	gx.colonyEnsure()
	gx.log(fmt.Sprintf("대륙 정복이 시작되었습니다. %s · 영지 %d개", r24vTitle(w), len(w.Regions)))
	return gx
}

func (gx *Galaxy) continentHomes(rng *rand.Rand, out *[]int) bool {
	w := gx.Continent
	var homes []int
	reserved := map[int]bool{}
	for fi := range gx.Fac {
		best, score := -1, -1.0
		bestSecond, bestFrontier := -1, -1
		for i, r := range w.Regions {
			if r.Owner >= 0 || reserved[i] {
				continue
			}
			second, frontier := -1, -1
			for _, j := range r.Adj {
				if w.Regions[j].Owner >= 0 || reserved[j] {
					continue
				}
				for _, k := range append(append([]int(nil), r.Adj...), w.Regions[j].Adj...) {
					if k != i && k != j && w.Regions[k].Owner < 0 && !reserved[k] {
						second, frontier = j, k
						break
					}
				}
				if frontier >= 0 {
					break
				}
			}
			if frontier < 0 {
				continue
			}
			d := rng.Float64() * .0001
			if len(homes) == 0 {
				d = rng.Float64()
			} else {
				d = 10
				for _, h := range homes {
					dx, dy := r.X-w.Regions[h].X, r.Y-w.Regions[h].Y
					d = math.Min(d, dx*dx+dy*dy)
				}
			}
			if d > score {
				best, score = i, d
				bestSecond, bestFrontier = second, frontier
			}
		}
		if best < 0 {
			return false
		}
		homes = append(homes, best)
		gx.Fac[fi].Home = best
		w.Regions[best].Owner, w.Regions[best].Capital, w.Regions[best].Value = fi, true, 3

		w.Terrain[best].Env = "e_temperate"
		w.Regions[bestSecond].Owner = fi
		w.Regions[bestSecond].Value = 2
		reserved[bestFrontier] = true
	}
	*out = homes
	return true
}
func (gx *Galaxy) continentLandAttack(f, p int) bool {
	if !gx.isContinent() || p < 0 || p >= len(gx.Continent.Regions) {
		return false
	}
	for _, j := range gx.Continent.Regions[p].Adj {
		if gx.Continent.Regions[j].Owner == f {
			return true
		}
	}
	return false
}
func (gx *Galaxy) continentCanAttack(f, p int) bool {
	w := gx.Continent
	if w == nil || f < 0 || f >= len(gx.Fac) || p < 0 || p >= len(w.Regions) || w.Regions[p].Owner == f {
		return false
	}
	if gx.continentLandAttack(f, p) {
		return true
	}
	if gx.Colony == nil || gx.Colony.Factions[f].Tech[1] < 1 {
		return false
	}
	for _, j := range w.Terrain[p].Sea {
		r := w.Regions[j]
		if r.Owner == f && colonyCityCount(r.City, cbHarbor) > 0 && r.City.Fleet >= 1 {
			return true
		}
	}
	return false
}
func (gx *Galaxy) continentTradeEdge(f, from, to int) bool {
	if !gx.isContinent() {
		return true
	}
	w := gx.Continent
	if from < 0 || to < 0 || from >= len(w.Regions) || to >= len(w.Regions) {
		return false
	}
	if gxHas(w.Regions[from].Adj, to) {
		return true
	}
	return gxHas(w.Terrain[from].Sea, to) && colonyCityCount(w.Regions[from].City, cbHarbor) > 0 && colonyCityCount(w.Regions[to].City, cbHarbor) > 0
}
func continentDir() string { return filepath.Join(filepath.Dir(configPath()), "fantasy-campaigns") }
func (gx *Galaxy) campaignDir() string {
	if gx.isContinent() {
		return continentDir()
	}
	return galaxyDir()
}
func listContinents() []GxSave {
	names, _ := storageList(continentDir())
	var out []GxSave
	for _, n := range names {
		if !strings.HasPrefix(n, "fc-") || !strings.HasSuffix(n, ".json") || strings.HasSuffix(n, ".start.json") {
			continue
		}
		gx := readGalaxy(filepath.Join(continentDir(), n))
		if gx == nil || !gx.isContinent() {
			continue
		}
		gx.ID = strings.TrimSuffix(n, ".json")
		_, err := storageRead(filepath.Join(continentDir(), gx.ID+".start.json"))
		out = append(out, GxSave{ID: gx.ID, Gx: gx, HasStart: err == nil})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Gx.Updated > out[j].Gx.Updated })
	return out
}
func restartContinent(id string) *Galaxy {
	gx := readGalaxy(filepath.Join(continentDir(), id+".start.json"))
	if gx == nil || !gx.isContinent() {
		return nil
	}
	gx.ID = ""
	if gx.begin() != nil {
		return nil
	}
	return gx
}
func deleteContinent(id string) {
	if strings.ContainsAny(id, "/\\") {
		return
	}
	storageRemove(filepath.Join(continentDir(), id+".json"))
	storageRemove(filepath.Join(continentDir(), id+".start.json"))
}

func (gx *Galaxy) campaignWritable() error {
	if gx.saveBlocked {
		return fmt.Errorf("저장을 재시도한 뒤 진행하세요.")
	}
	return nil
}
func (gx *Galaxy) nextContinentBattle(b *GxBattle) {
	if !gx.isContinent() || b.ID != 0 {
		return
	}
	gx.Continent.NextBattle++
	b.ID = gx.Continent.NextBattle
	b.Seed = gx.Seed + int64(b.ID)*104729
}
func (gx *Galaxy) validContinentBattle(b GxBattle) bool {
	if !gx.isContinent() {
		return true
	}
	return b.P >= 0 && b.P < len(gx.Planets) && b.R == 0 && b.Att >= 0 && b.Att < len(gx.Fac) && b.Def >= -1 && b.Def < len(gx.Fac) && gx.Planets[b.P].Regions[0].Owner == b.Def && (b.Defense && b.Def == 0 || !b.Defense && b.Att == 0)
}
func (gx *Galaxy) continentPrepare(b *GxBattle) error {
	if err := gx.campaignWritable(); err != nil {
		return err
	}
	if !gx.validContinentBattle(*b) || b.ID != 0 && gx.Continent.Resolved[b.ID] {
		return fmt.Errorf("이미 처리되었거나 유효하지 않은 전투입니다.")
	}
	gx.nextContinentBattle(b)
	return nil
}
func continentDefaultSeed() int64 { return time.Now().UnixNano() & 0x7fffffff }
