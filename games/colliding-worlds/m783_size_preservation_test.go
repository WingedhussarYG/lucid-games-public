package main

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Native, serial test: the sprite paths share caches and some are keyed only
// by ID. A previous test may already have measured a different render path.
func size33ResetFits() {
	periodSpans.Clear()
	orbitalSpans.Clear()
	shipFits.Clear()
	tradeRefBodyOnce = sync.Once{}
	tradeRefBodyV = V3{}
	bakedFits = map[int]bakedFit{}
}

type size33Table map[string][]float64

func (rows size33Table) add(t *testing.T, key string, values ...float64) {
	if _, exists := rows[key]; exists {
		t.Fatalf("duplicate size key %q", key)
	}
	for _, v := range values {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("%s: invalid measurement %v", key, values)
		}
	}
	rows[key] = values
}

func size33Extent(t *testing.T, key string, m *Mesh) V3 {
	if m == nil {
		t.Fatalf("%s: missing mesh", key)
	}
	lo, hi := meshBounds(m)
	d := hi.Sub(lo)
	if !(d.X > 0 && d.Y > 0 && d.Z > 0) || math.IsInf(d.Len(), 0) {
		t.Fatalf("%s: invalid bounds %v..%v", key, lo, hi)
	}
	return d
}

func (rows size33Table) mesh(t *testing.T, key string, m *Mesh) {
	d := size33Extent(t, key, m)
	rows.add(t, "mesh/"+key, d.X, d.Y, d.Z)
}

// Radius is the selection/landing radius. Collision response and targeting
// use two different APIs; neither can be inferred from a unit's mesh.
func size33Body(t *testing.T, e *Ent) [5]float64 {
	x0, y0, x1, y1 := bounds(e)
	if !(x1 > 0 && x1 == y1 && x0 == -x1 && y0 == -y1) {
		t.Fatalf("unit %d: off-centre hit box %v,%v..%v,%v", e.U.ID, x0, y0, x1, y1)
	}
	return [5]float64{e.U.SFH, e.U.Radius, unitRadius(e), x1, float64(layerOf(e))}
}

// size33Summon: a unit called by a chat code. Its size was set in public.43 and
// is checked by TestSummonSizes; range and splash of the older ones stay pinned.
func size33Summon(s *SFUnit) bool { return s != nil && publicSummonSpan(s) > 0 }

// size33Redrawn: units given a new shape or display size in public.44. Traders keep the common
// body box (TestTradeHoverLooks), flagships outsize their fighters (TestCapitalsOutsizeFighters)
// and the harvester ships have listed spans (TestKabilaFleetSizes). Only the drawn mesh may differ.
func size33Redrawn(key string) bool {
	f := strings.Split(key, "/")
	if len(f) < 6 || f[0] != "mesh" || f[1] != "unit" {
		return false
	}
	k := f[4]
	if capitalScale44[k] > 0 || kabShipSpan[k] > 0 && f[2] == "kabilareap" {
		return true
	}
	for _, s := range sfUnitByID {
		if s.Key == k && s.f != nil && s.f.Key == f[2] && sfLandTrader(s) {
			return true
		}
	}
	return false
}

// size33Resized reports whether a baseline row describes one of those units.
func size33Resized(key string) bool {
	if size33Redrawn(key) {
		return true
	}
	f := strings.Split(key, "/")
	for i, part := range f {
		if part == "cheat" && i+2 < len(f) && summonSpans()[f[i+2]] > 0 {
			return true
		}
	}
	return len(f) > 1 && f[0] == "foot" && summonSpans()[f[len(f)-1]] > 0
}

func (rows size33Table) units(t *testing.T, civ0 *CivData, base size33Table, animate bool) {
	ids := slices.Sorted(maps.Keys(sfUnitByID))
	pc := hexc(0x3c84c0)
	bakedIndexLoad()
	counts := map[string]int{}
	// Base attack stats measured independently from 875ca7bd (sorted by ID).
	// New ships have a separate identity pin. An arbitrary new, renamed or
	// reclassified unit cannot disappear into the ship exception.
	attack, restored := sha256.New(), sha256.New()
	added := 0
	for _, path := range []string{"loaded", "fallback"} {
		bakedOff = path == "fallback"
		size33ResetFits()
		for _, id := range ids {
			s := sfUnitByID[id]
			if s == nil || s.U == nil || s.Key == "" || s.ID != id || s.U.ID != id {
				t.Fatalf("bad unit registry entry for %d", id)
			}
			fac, civ := "common", civ0
			if s.f != nil {
				fac = s.f.Key
				if s.f.civ != nil {
					civ = s.f.civ
				}
			}
			_, naval := publicShipDimensions(s)
			class := "ground"
			if s.U.Fly {
				class = "air"
			} else if naval {
				class = "naval"
			}
			unit := fmt.Sprintf("%s/%s/%s/%d", fac, class, s.Key, id)
			key := "unit/" + unit + "/" + path
			_, legacy := base["body/"+unit]
			summon := size33Summon(s)
			if !legacy && !summon && (!naval || class != "naval" || s.Bld != BDock || s.Role < RNavalLight || s.Role > RNavalAA) {
				t.Fatalf("unexpected unit outside public.33: %s", unit)
			}
			e := &Ent{T: EUnit, U: s.U}
			before := size33Body(t, e)
			if !bakedOff {
				counts[class]++
				size33Contact(t, unit, s.U)
				pack := bakedPackOf[id]
				// In .33 only the 25 hand-drawn Sernian units lacked model packs.
				// The .34 combat ships are procedurally drawn as well.
				if (pack == "") != (fac == "synod" || !legacy) && !summon {
					t.Fatalf("%s: unexpected model pack binding %q", unit, pack)
				}
				if pack != "" && bakedLookup(id) == nil {
					t.Fatalf("%s: indexed pack %q missing or unreadable (check web/game/meshes or CW_MESH_DIR)", unit, pack)
				}
				if legacy && summon {
					fmt.Fprintf(attack, "%d\t%s\t%g\t%g\t%g\n", id, s.Key, s.U.Rng, s.U.MinR, s.U.Blast)
				} else if summon {
					// new in public.43
				} else if legacy {
					fmt.Fprintf(attack, "%d\t%s\t%g\t%g\t%g\n", id, s.Key, s.U.Rng, s.U.MinR, s.U.Blast)
					rows.add(t, "body/"+unit, before[:]...)
					rows.add(t, "scale/"+unit, sfDisplaySize(s), sfV21CollisionSize(s), g9FootOf(s))
					// m585 checks the raw animation envelope against the game's own
					// lookup table. Pin that input independently, including late morphs.
					if foot, ok := unitFootLookup(s.Key); ok {
						rows.add(t, "foot/"+unit, foot.X, foot.Y)
					}
				} else {
					added++
					fmt.Fprintf(restored, "%d\t%s\t%s\n", id, fac, s.Key)
				}
			}
			// m781 already exercises every dinosaur pose. m782 covers turning
			// and motion-first calibration of vessels. Do not freeze a moving
			// silhouette: only the neutral pose is a size reference.
			var poses []V3
			if _, dino := kkrDinoKind(id); animate && !dino {
				if !naval {
					poses = append(poses, size33Extent(t, key+"/walk", unitMesh(s.U, civ, pc, 0, 1, walkFrames/4)))
				}
				poses = append(poses, size33Extent(t, key+"/attack", unitMesh(s.U, civ, pc, 0, 2, 2)))
			}
			idle := size33Extent(t, key, unitMesh(s.U, civ, pc, 0, 0, 0))
			if summon {
				// TestSummonSizes
			} else if legacy {
				rows.add(t, "mesh/"+key, idle.X, idle.Y, idle.Z)
			} else {
				// Compare both paths for all 225 additions even in a standalone run.
				// The complete fleet and the projected size are tested separately.
				target, valid := publicShipDimensions(s)
				if !valid || !size33Close("mesh", "x", target.X, idle.X) || !size33Close("mesh", "y", target.Y, idle.Y) || !size33Close("mesh", "z", target.Z, idle.Z) {
					t.Fatalf("%s: expected restored ship dimensions %v, measured %v", key, target, idle)
				}
			}
			for _, pose := range poses {
				if size33Rescaled(idle, pose) {
					t.Errorf("%s: animated model appears rescaled on all axes, idle %v posed %v", key, idle, pose)
				}
			}
			switch s.Key {
			case "sofi_vufa":
				for mode := int8(1); mode <= 7; mode++ {
					rows.mesh(t, fmt.Sprintf("%s/turret%d", key, mode), v17VUFAMesh(s.U, civ, pc, 0, 0, 0, mode))
				}
			case "ibrebel_shadow":
				rows.mesh(t, key+"/glider", v19GliderMesh(s.U, civ, pc, 0))
			}
			if after := size33Body(t, e); before != after {
				t.Fatalf("%s: rendering mutated gameplay size %v -> %v", key, before, after)
			}
		}
	}
	if got := fmt.Sprintf("%x", attack.Sum(nil)); got != "b43eae348541c54f71bc6a4467cdf71bc59e5854a4ac8b933b1e92eb2806dde2" {
		t.Fatalf("public.33 registry, base weapon range, minimum range or splash radius changed: %s", got)
	}
	if got := fmt.Sprintf("%x", restored.Sum(nil)); added != 225 || got != "a01e44ee0c49f606d938ac7999748338acec7d6249277170bf42eb5142ecdee5" {
		t.Fatalf("restored dock roster changed: %d (%s)", added, got)
	}
	t.Logf("%d registered units %v, loaded + fallback; %d restored ships", len(ids), counts, added)
}

func (rows size33Table) placement(t *testing.T, key string, c *CivData, k BKind, axis int) {
	const side = 16
	g := &Game{Map: NewMap(side, side), byID: map[int]*Ent{}, P: []*Player{{Civ: c, Age: 3}}}
	e := g.PlaceBuildingA(0, k, 2, 2, true, axis)
	w, h := e.fw(), e.fh()
	x0, y0, x1, y1 := bounds(e)
	if w <= 0 || h <= 0 || w+2 > side || h+2 > side || x0 != 2 || y0 != 2 || x1 != float64(2+w) || y1 != float64(2+h) {
		t.Fatalf("%s: placement %dx%d disagrees with bounds %v,%v..%v,%v", key, w, h, x0, y0, x1, y1)
	}
	blocked := 0
	for i, occ := range g.Map.Occ {
		x, y := i%side-2, i/side-2
		inside := x >= 0 && x < w && y >= 0 && y < h
		want := int32(0)
		if inside && !isFieldK(k) {
			want = int32(e.ID)
			blocked++
		}
		if occ != want {
			t.Fatalf("%s: occupied tile (%d,%d) = %d, want %d", key, x+2, y+2, occ, want)
		}
	}
	rows.add(t, "tiles/"+key, float64(w), float64(h), float64(blocked))
}

func (rows size33Table) buildings(t *testing.T, c *CivData) {
	pc := hexc(0x3c84c0)
	for k := BKind(0); k < NumBKinds; k++ {
		if !sfBldOK(c.SF, k) {
			continue
		}
		key := fmt.Sprintf("rts/%s/b%d", c.SF.Key, k)
		rows.placement(t, key, c, k, 0)
		if isGateK(k) {
			rows.placement(t, key+"/vertical", c, k, 1)
		}
		for age := 0; age <= 3; age++ {
			model := fmt.Sprintf("%s/age%d", key, age)
			rows.mesh(t, model, buildingMesh(k, c, pc, age))
			if isGateK(k) {
				rows.mesh(t, model+"/vertical", buildingMeshV(k, c, pc, age, vGateY))
			}
		}
	}
	for k := cbHome; k < cbCount; k++ {
		if k == cbPart || k == cbHarbor && qfCityFaction(c) == nil {
			continue
		}
		levels := 3
		if r24cWide(k) {
			family := v22Science
			if r24cMonument(k) {
				family = v22Fantasy
			}
			if !v22FamilyAllowed(c, family) {
				continue
			}
			levels = 1
		}
		key := fmt.Sprintf("city/%s/c%d", c.SF.Key, k)
		n := colonyFootprint(k)
		rows.add(t, "tiles/"+key, float64(n), float64(n), float64(n*n))
		for level := 1; level <= levels; level++ {
			rows.mesh(t, fmt.Sprintf("%s/level%d", key, level), colonyBuildingMesh(c, pc, "", k, level))
		}
	}
}

func size33Measure(t *testing.T, base size33Table, animate bool) size33Table {
	if !hdModels || bldV1Off || dtPlainAll || os.Getenv("CW_SASEDO") != "" || bakedOff {
		t.Fatal("run public.33 size checks with default model and collision settings (unset CW_LOWDETAIL, CW_BLDV1_OFF, CW_SFPLAIN, CW_SASEDO, CW_BAKED_OFF)")
	}
	tacLoad()
	civs := sfCivs()
	if len(civs) == 0 || len(sfUnitByID) == 0 {
		t.Fatal("empty public roster")
	}
	oldOff, oldStat, oldPlanet := bakedOff, bldV1Stat, curPlanet
	defer func() { size33ResetFits(); bakedOff, bldV1Stat, curPlanet = oldOff, oldStat, oldPlanet }()
	curPlanet = nil
	rows := size33Table{}
	rows.units(t, civs[0], base, animate)
	bakedOff = false
	rows.capturedHerd(t, civs[0])
	for _, c := range civs {
		rows.buildings(t, c)
	}
	t.Logf("%d factions, %d measurement rows", len(civs), len(rows))
	return rows
}

// A captured map animal is a real EUnit outside sfUnitByID. m756 checks
// that capture preserves its identity. Here we pin each planet's size.
func (rows size33Table) capturedHerd(t *testing.T, c *CivData) {
	u := GD.Units[sheepUnitID]
	if u == nil {
		t.Fatal("missing captured herd unit")
	}
	old := curPlanet
	defer func() { curPlanet = old }()
	key := fmt.Sprintf("captured/herd/%d", u.ID)
	size33Contact(t, key, u)
	body := size33Body(t, &Ent{T: EUnit, U: u})
	rows.add(t, "body/"+key, body[:]...)
	for _, p := range append([]*Planet{nil}, sfPlanets...) {
		curPlanet = p
		name := "default"
		if p != nil {
			name = p.Key
		}
		rows.mesh(t, key+"/"+name, unitMesh(u, c, hexc(0x3c84c0), 0, 0, 0))
	}
}

// Check the radius at the point where it is consumed. Two stationary
// peers on passable terrain should separate to tangency only when they
// overlap. Probe beyond the simulation's 0.01 dead band in both directions.
func size33Contact(t *testing.T, key string, u *UnitData) {
	g := &Game{Map: NewMap(16, 16), byID: map[int]*Ent{}}
	a, b := g.newEnt(EUnit, 0), g.newEnt(EUnit, 0)
	a.U, b.U = u, u
	if a.IsShip() {
		for i := range g.Map.T {
			g.Map.T[i] = TWater
		}
	}
	diameter := 2 * unitRadius(a)
	for _, gap := range []float64{-.02, .02} {
		a.X, a.Y, b.X, b.Y = 4.5, 4.5, 4.5+diameter+gap, 4.5
		g.rebuildGrid()
		g.resolveOverlaps(.1)
		got, want := math.Hypot(a.X-b.X, a.Y-b.Y), diameter+max(0.0, gap)
		if !(math.Abs(got-want) <= 1e-9) {
			t.Fatalf("%s: separation at gap %g = %g, want %g", key, gap, got, want)
		}
	}
}

// A wing, weapon or leg can extend past the idle bounds. Only reject a
// large, simultaneous change along all three axes in the same direction.
// Both inputs are in model coordinates, before a facing rotation.
func size33Rescaled(idle, posed V3) bool {
	x, y, z := posed.X/idle.X, posed.Y/idle.Y, posed.Z/idle.Z
	return max(x, y, z) < .75 || min(x, y, z) > 1.25
}
