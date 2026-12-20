package main

import (
	"math"
	"testing"
)

// 창날 아래 묶음의 실제 형상을 검사한다. 화창 고정 끈의 색은
// 별도 무기 모형에서만 찾으므로, 갑옷의 붉은 끈을 오인하지 않는다.
func TestFieldFireLance(t *testing.T) {
	for _, row := range []struct {
		civ  string
		id   int
		tube bool
	}{
		{"goguryeo", gaemaID60, false}, {"goguryeo", gaemaEID60, false},
		{"caowei", 1949, false}, {"caowei", 1951, false}, {"zhongyuan", 38, false},
		{"zhongyuan", 1901, true}, {"zhongyuan", 1903, true},
	} {
		st := styleOf(GD.CivByKey[row.civ])
		l := baseLook(GD.Units[row.id], st)
		if l.FireTube != row.tube {
			t.Errorf("%d FireTube=%v", row.id, l.FireTube)
		}
		if isGaema60(GD.Units[row.id]) && (l.Weapon != WLance || l.WLen != 1.25 || !l.Barding || l.Mount != MHorse) {
			t.Errorf("gaema lance or armour changed: %+v", l)
		}
		for _, rest := range []bool{true, false} {
			m := NewMesh()
			weaponMesh(m, st, l, v3(.1, -.1, .65), V3{}, 1, 1, playerColors[0], rest, .36)
			found := false
			for _, p := range m.Parts {
				for _, f := range p.F {
					if f.C == hexc(0xa82a24) {
						found = true
					}
				}
			}
			if found != row.tube {
				t.Errorf("%d tube=%v in rest=%v", row.id, found, rest)
			}
		}
	}
}

func TestFieldEquipment(t *testing.T) {
	for _, row := range []struct {
		civ string
		id  int
		kit fieldEquipment
	}{
		{"gaels", 232, kitLongAxe}, {"gaels", 534, kitLongAxe},
		{"denmark", 2711, 0}, {"denmark", 2712, kitDaneAxe},
		{"makedon", aPhalanx, kitSarissa}, {"athens", aPhalanx, 0},
		{"thracia", aRhomphaia, kitRhomphaia}, {"thracia", aRhomphaiaE, kitRhomphaia},
		{"caowei", 1949, kitEarlyTiger}, {"caowei", 1951, 0},
		{"jurchen_jin", 1911, kitBomb}, {"khitan_liao", 1923, kitSling},
		{"mexica", 725, 0}, {"mexica", 726, kitJaguar},
		{"tawantin", 879, 0}, {"tawantin", 881, kitUnku},
		{"tupinamba", 2582, kitPaddle}, {"tupinamba", 2584, kitPaddle},
		{"angkor_realm", 1120, 0}, {"angkor_realm", 1122, 0},
		{"osman", 46, 0}, {"osman", 557, 0},
	} {
		c := GD.CivByKey[row.civ]
		u := GD.Units[row.id]
		l := baseLook(u, styleOf(c))
		if l.Equipment != row.kit || l.Offhand != WNone {
			t.Errorf("%s/%d: %+v", row.civ, row.id, l)
		}
		if row.civ == "osman" && (l.Helm != HelmBork || l.Weapon != WGun) {
			t.Errorf("Janissary kit: %+v", l)
		}
		if row.civ == "caowei" && l.Barding != (row.id == 1951) {
			t.Errorf("tiger cavalry barding: %+v", l)
		}
		for _, anim := range []int{0, 2} {
			checkMesh58(t, u.Name, unitMesh(u, c, playerColors[0], .7, anim, 2))
		}
	}
	for _, id := range []int{2708, 2709} {
		if s := revision57UnitStyle(GD.Units[id], styleOf(GD.CivByKey["gothia"])); s.Civ != "gothia" {
			t.Errorf("Gothic cavalry uses %s", s.Civ)
		}
	}
}

func TestFieldVariants(t *testing.T) {
	zipa := &Player{Civ: GD.CivByKey["zipa"]}
	g := &Game{Script: &Mission{Civ: "zipa"}}
	e := &Ent{U: GD.Units[4]}
	if fieldVariantFor(g, e, zipa) != fieldDart {
		t.Error("Muisca dart thrower missing")
	}
	zipa.Name = "판체족"
	if fieldVariantFor(g, e, zipa) != 0 {
		t.Error("Panche lost their bows")
	}
	p := &Player{Civ: GD.CivByKey["silla"], Techs: map[int]bool{}}
	e.U = GD.Units[nodangEID60]
	if fieldVariantFor(g, e, p) != 0 {
		t.Error("unresearched band")
	}
	p.Techs[utCheonbo60] = true
	if fieldVariantFor(g, e, p) != fieldCheonbo {
		t.Error("researched band missing")
	}
	for _, row := range []struct {
		civ      string
		id, year int
		want     fieldVariant
	}{
		{"maghreb", 1012, 711, fieldRoundShield}, {"maghreb", 1010, 1450, fieldAdarga},
		{"lithuania", 1707, 1360, fieldEarlyRider}, {"poland", 1707, 1630, 0},
		{"francia", 281, 734, 0}, {"francia", 281, 1429, fieldRoyalAxe},
		{"maya_cities", 4, 710, fieldDart}, {"maya_cities", 4, 0, 0},
	} {
		c := *GD.CivByKey[row.civ]
		c.heritageYear = row.year
		if got := fieldPeriod(GD.Units[row.id], &c); got != row.want {
			t.Errorf("%s %d got %d", row.civ, row.year, got)
		}
	}
}

func TestFieldChakram(t *testing.T) {
	// 검사할 원판은 손과 분리하여 중심 구멍을 덮는 면을 찾는다.
	st := styleOf(GD.CivByKey["rajput"])
	m := NewMesh()
	weaponMesh(m, st, Look{Weapon: WChakram}, V3{}, V3{}, 1, 0, playerColors[0], true, 0)
	axis := v3(0, 1, .18).Norm()
	center := v3(1, 0, 0).Cross(axis).Mul(.047)
	n := 0
	for _, part := range m.Parts {
		for _, f := range part.F {
			var sum V3
			for _, p := range f.P {
				sum = sum.Add(p)
			}
			q := sum.Mul(1 / float64(len(f.P))).Sub(center)
			if math.Abs(q.Cross(axis).Len()) < .038 {
				t.Fatal("solid face covers ring opening")
			}
			n++
		}
	}
	if n < 36 {
		t.Errorf("incomplete throwing ring (%d faces)", n)
	}
}
