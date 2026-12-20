package main

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

func fleetButton(h *HUD, name string) (Cmd, bool) {
	h.cmdPage = 0
	for {
		var next func()
		for _, c := range h.commands(&UI{Sc: 1}) {
			if c.Name == name {
				return c, true
			}
			if c.Pos == 13 && strings.HasPrefix(c.Name, "다음 쪽 (") {
				next = c.Do
			}
		}
		if next == nil {
			break
		}
		next()
		if h.cmdPage == 0 {
			break
		}
	}
	return Cmd{}, false
}

func TestSkirmishFleetDock(t *testing.T) {
	tacLoad()
	old := uiNoIcons
	uiNoIcons = true
	defer func() { uiNoIcons = old }()
	total, newShips, upgraded := 0, 0, 0
	expected := map[string]bool{}
	for _, key := range publicFleetYards {
		expected[key] = true
	}
	seen := map[int]bool{}
	for _, f := range sfDefs {
		g := &Game{Map: NewMap(24, 24), byID: map[int]*Ent{}, rng: rand.New(rand.NewSource(42)), Flags: map[string]bool{}}
		for i := range g.Map.T {
			g.Map.T[i] = TWater
		}
		p := g.newPlayer(0, PlayerSetup{CivKey: f.civ.Key, Human: true})
		p.Res, p.PopCap, p.PopMax, p.Age = [4]float64{1e6, 1e6, 1e6, 1e6}, 200, 200, 3
		g.P = []*Player{p}
		b := g.PlaceBuilding(0, BDock, 8, 8, true)
		h := &HUD{g: g, sel: []*Ent{b}}
		lines := LinesFor(p.Civ)
		// Run the regular AI tick in a game with a working dock. The AI can
		// queue a fishing ship or research first, but must also order a warship.
		// Some fleets have no basic attacker before their tech building is up.
		var lab *Ent
		for _, su := range f.Units {
			if su.Bld == BDock && su.NeedTech && publicWarship(su) {
				lab = g.PlaceBuilding(0, BTech, 1, 1, true)
				break
			}
		}
		p.Human = false
		p.AI = newAI(g, p, 2)
		g.setupDiplomacy()
		g.rebuildGrid()
		p.AI.Think(g, p)
		id := 0
		for _, q := range b.BQueue {
			if publicWarship(sfUnitByID[q.Unit]) {
				id = q.Unit
			}
		}
		if id == 0 {
			t.Fatalf("%s no AI combat order in dock queue %+v", f.Key, b.BQueue)
		}
		if expected[f.Key] {
			if next, _ := p.AI.chooseUnit(g, p, p.AI.scan(g, p), b, lines); next == 0 || next == id {
				t.Fatalf("%s AI ignored pending dock order", f.Key)
			}
		}
		for len(b.BQueue) > 0 {
			g.CancelQueue(p, b, 0)
		}
		p.Human, p.AI = true, nil
		if lab != nil {
			lab.Built = false
		}
		roles := map[Role]int{}
		count := 0
		for _, l := range lines {
			if l.Bld != BDock {
				continue
			}
			for tier, ids := range l.Tiers {
				su := sfUnitByID[ids[0]]
				if su == nil || su.Role < RNavalLight || su.Role > RNavalAA {
					continue
				}
				if seen[su.ID] || !publicWarship(su) || !p.Civ.HasUnit(su.ID) || GD.Units[su.ID] != su.U || su.f != f {
					t.Fatalf("invalid combat ship %s/%d", su.Key, su.ID)
				}
				seen[su.ID] = true
				count++
				total++
				restored := publicFleetTier(su) > 0
				if restored {
					roles[su.Role]++
					newShips++
					if tier+1 != publicFleetTier(su) || su.Age != l.Ages[tier] || su.Role == RNavalAA && su.U.AA != 2 {
						t.Fatalf("%s wrong tier, age or AA", su.Key)
					}
					p.Age = su.Age - 1
					if g.CmdTrain(p, b, su.ID, false) {
						t.Fatalf("%s trained early", su.Key)
					}
					if tier == 0 {
						if c, ok := fleetButton(h, su.U.Name); !ok || c.OK || c.Why == "" {
							t.Fatalf("%s missing age gate", su.Key)
						}
					}
					p.Age = su.Age
					if tier > 0 && g.CmdTrain(p, b, su.ID, false) {
						t.Fatalf("%s trained before research", su.Key)
					}
				} else {
					p.Age = 3
				}
				if tier > 0 {
					for _, o := range g.TechOptions(p, b) {
						if o.Line == l.Key && o.ID == -su.ID && o.OK && g.CmdResearch(p, b, o) {
							q := b.BQueue[0]
							b.BQueue = b.BQueue[1:]
							g.researchDone(p, q)
							upgraded++
							break
						}
					}
				}
				if su.NeedTech && lab != nil && !lab.Built {
					if c, ok := fleetButton(h, su.U.Name); !ok || c.OK || c.Why == "" || g.CmdTrain(p, b, su.ID, false) {
						t.Fatalf("%s missing technology building gate", su.Key)
					}
					lab.Built = true
				}
				if p.LineUnit(l) != su.ID {
					t.Fatalf("%s failed upgrade", su.Key)
				}
				if c, ok := fleetButton(h, su.U.Name); !ok || !c.OK || c.Do == nil {
					t.Fatalf("%s missing button at age %d (%s)", su.Key, p.Age, c.Why)
				}
				if !g.CmdTrain(p, b, su.ID, false) || len(b.BQueue) != 1 || b.BQueue[0].Unit != su.ID {
					t.Fatalf("cannot queue %s", su.Key)
				}
				q := b.BQueue[0]
				b.BQueue = b.BQueue[1:]
				g.trainDone(b, q)
				ship := g.Kuli[len(g.Kuli)-1]
				if !ship.IsShip() || ship.U.ID != su.ID || !ship.IsMilitary() || !g.Map.Passable(int(ship.X), int(ship.Y), ship.IsShip()) {
					t.Fatalf("%s failed water deployment", su.Key)
				}
			}
		}
		if count == 0 || expected[f.Key] && (roles[RNavalLight] != 3 || roles[RNaval] != 2 || roles[RNavalHeavy] != 2 || roles[RNavalAA] != 2) {
			t.Fatalf("%s missing fleet %v", f.Key, roles)
		}
	}
	t.Logf("%d factions, %d combat ships, %d restored, %d researched", len(sfDefs), total, newShips, upgraded)
	if len(sfDefs) != 71 || total != 423 || newShips != 225 {
		t.Fatal("dock roster mismatch")
	}
}

func TestSkirmishFleetMigration(t *testing.T) {
	tacLoad()
	destinations := map[string]bool{}
	for _, to := range migTable() {
		destinations[to] = true
	}
	for _, su := range sfUnitByID {
		if publicFleetTier(su) == 0 {
			continue
		}
		line := "sf:" + su.Line
		if !destinations[strconv.Itoa(su.ID)] || !destinations[line] {
			t.Fatalf("no migration target for %s", su.Key)
		}
		if after, changed := pubRenameKey(line); changed && after != line {
			t.Fatalf("save reload renamed line %s to %s", line, after)
		}
	}
	for old, id := range map[int]int{50166: 255489765, 50167: 66808116, 51103: 214643054, 51326: 135373561, 51439: 592514990, 51550: 526494105} {
		if got, ok := migUnit(old); !ok || got != id || !publicWarship(sfUnitByID[got]) {
			t.Fatalf("unit %d mapped to %d, want %d", old, got, id)
		}
	}
	s := SaveGame{Kuli: []SaveEnt{{UID: 50166}, {E: Ent{BQueue: []QItem{{Unit: 50166}, {Tech: -50167}}}}}}
	if n := migConvertSave(&SaveMeta{}, &s); n != 0 || len(s.Kuli) != 2 || s.Kuli[0].UID != 255489765 || len(s.Kuli[1].E.BQueue) != 2 || s.Kuli[1].E.BQueue[0].Unit != 255489765 || s.Kuli[1].E.BQueue[1].Tech != -66808116 {
		t.Fatal("missing ship, queued ship or queued upgrade during migration")
	}
}
