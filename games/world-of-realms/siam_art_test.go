package main

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// 색만 달라진 모형도 같은 값이 되게 꼭짓점만 비교한다.
func geometryDigest(m *Mesh) [32]byte {
	h := sha256.New()
	var b [8]byte
	for _, p := range m.Parts {
		for _, f := range p.F {
			for _, v := range f.P {
				for _, x := range []float64{v.X, v.Y, v.Z} {
					binary.LittleEndian.PutUint64(b[:], math.Float64bits(x))
					h.Write(b[:])
				}
			}
		}
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum
}

func TestSiamBuildingAgeGeometry(t *testing.T) {
	c := GD.CivByKey["siam_realm"]
	original := *sampleKits[c.Key]
	roof := *original.roof
	original.roof = &roof
	for _, k := range []BKind{BTownCenter, BHouse, BBarracks, BArchery, BStable, BBlacksmith, BMarket, BMonastery, BCastle, BUniversity, BSiege, BLumber, BMining, BMill, BDock, BTower} {
		first := bdefs[k].Age
		if k == BTownCenter {
			first = 0 // 시작 중심 회당
		}
		before := geometryDigest(buildingMesh(k, c, playerColors[0], first))
		for age := first + 1; age < 4; age++ {
			after := geometryDigest(buildingMesh(k, c, playerColors[0], age))
			if before == after {
				t.Errorf("siam_realm building %d geometry unchanged at age %d", k, age)
			}
			before = after
		}
	}
	if !reflect.DeepEqual(original, *sampleKits[c.Key]) {
		t.Fatal("age variants mutated shared architectural kit")
	}
}

func TestSiamExistingUnitsChangeOnUpgrade(t *testing.T) {
	g := NewGame(Settings{Mode: "random", MapType: "aruen_plain", MapSize: 96, Seed: 3,
		Players: []PlayerSetup{{CivKey: "siam_realm", Human: true}, {CivKey: "francia", Color: 1}}})
	p := g.P[0]
	g.quietAge(p, 3)
	for _, line := range LinesFor(p.Civ) {
		if len(line.Tiers) < 2 {
			continue
		}
		id := line.Tiers[0][0]
		e := g.SpawnUnit(0, id, 30, 30)
		p.Tier[line.Key] = 0
		before := geometryDigest(unitMesh(e.U, p.Civ, playerColors[0], .6, 0, 0))
		for tier := 1; tier < len(line.Tiers); tier++ {
			id = line.Tiers[tier][0]
			g.researchDone(p, QItem{Tech: -id, Line: line.Key})
			if e.U.ID != id {
				t.Fatalf("%s: existing unit not upgraded to %d", line.Key, id)
			}
			after := geometryDigest(unitMesh(e.U, p.Civ, playerColors[0], .6, 0, 0))
			if after == before {
				t.Errorf("%s: geometry unchanged at tier %d", line.Key, tier)
			}
			before = after
		}
	}
	base, elite := baseLook(GD.Units[krabiID], styleOf(p.Civ)), baseLook(GD.Units[krabiEliteID], styleOf(p.Civ))
	if elite.Helm == base.Helm || elite.Armor <= base.Armor {
		t.Fatal("Krabi elite equipment overwritten by base appearance")
	}
}

func TestResearchButtonsKeepIconsAndTooltips(t *testing.T) {
	initFonts()
	g := wallTestGame(t)
	p := g.P[0]
	g.quietAge(p, 3)
	p.Res = [4]float64{10000, 10000, 10000, 10000}
	u := &UI{Sc: 1, icons: map[iconKey]*ebiten.Image{}}
	h := &HUD{g: g}
	checked, upgrades := 0, 0
	for _, k := range []BKind{BTownCenter, BBarracks, BArchery, BStable, BBlacksmith, BMonastery, BUniversity, BCastle} {
		b := g.PlaceBuilding(0, k, 44, 44, true)
		h.sel = []*Ent{b}
		cmds := h.commands(u)
		for _, opt := range g.TechOptions(p, b) {
			found := false
			for _, cmd := range cmds {
				if cmd.Name != opt.Name {
					continue
				}
				found = true
				if cmd.Label != "" || cmd.Icon == nil || cmd.Desc != opt.Desc || cmd.Cost != opt.Cost || cmd.Do == nil {
					t.Errorf("research %d lost its icon/tooltip/action or retained overlaid name", opt.ID)
				}
				checked++
				if opt.ID < 0 {
					upgrades++
				}
			}
			if !found {
				t.Errorf("missing research command %d", opt.ID)
			}
		}
		g.removeQuiet(b)
	}
	if checked == 0 || upgrades == 0 {
		t.Fatal("research button check did not cover technology and unit upgrades")
	}
}
