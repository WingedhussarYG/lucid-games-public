package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

// 실제 문명 자료의 승급 연결을 전수 검사한다. 정예는 장식·방어구가 달라도
// 같은 무기·탈것·공성 틀을 유지해야 한다. 이름 접두어로 짝을 추정하지 않는다.
func TestUniqueModelFamilies58(t *testing.T) {
	n := 0
	for _, c := range GD.Civs {
		for _, uu := range c.UU {
			if uu.Elite == 0 {
				continue
			}
			a, b := GD.Units[uu.ID], GD.Units[uu.Elite]
			if a == nil || b == nil {
				t.Fatalf("%s: missing unique pair %d/%d", c.Key, uu.ID, uu.Elite)
			}
			x, y := baseLook(a, styleOf(c)), baseLook(b, styleOf(c))
			family := func(l Look) string {
				return fmt.Sprintf("%d/%d/%d/%s/%s/%s/%t/%t", l.Mount, l.Weapon, l.Howdah, l.Cart, l.Siege, l.Ship, l.Rockets, l.Repeater)
			}
			if family(x) != family(y) {
				t.Errorf("%s %s(%d,%s) -> %s(%d,%s): model family %s -> %s", c.Key, a.Name, a.ID, a.Int, b.Name, b.ID, b.Int, family(x), family(y))
			}
			n++
		}
	}
	t.Logf("checked %d civilization unique upgrade pairs", n)
}

func TestNewCivilizationModelUpgrade58(t *testing.T) {
	// 새 문명의 내부 이름이 기존 E/U 접두어 규칙을 전혀 쓰지 않아도
	// 실제 ID 연결로 같은 공성 틀을 유지하고, 원본 자료는 바뀌지 않는다.
	old := GD
	defer func() { GD = old }()
	copyGD := *old
	copyGD.Units = make(map[int]*UnitData, len(old.Units)+2)
	for id, u := range old.Units {
		copyGD.Units[id] = u
	}
	base, elite := *old.Units[1001], *old.Units[1003]
	base.ID, elite.ID, elite.Int = 990000, 990001, "FUTURE_ARTILLERY_MARK_II"
	copyGD.Units[base.ID], copyGD.Units[elite.ID] = &base, &elite
	c := &CivData{Key: "FutureCivilization58", UU: []CivUU{{ID: base.ID, Elite: elite.ID}}}
	copyGD.Civs = append(append([]*CivData(nil), old.Civs...), c)
	GD = &copyGD
	l := baseLook(&elite, styleOf(old.CivByKey["portugal"]))
	if l.Siege != "organ" || !l.Elite || l.Tier != 1 {
		t.Errorf("new civilization lost its artillery family or elite tier: %+v", l)
	}
	if elite.Int != "FUTURE_ARTILLERY_MARK_II" || base.Int != "volley_gun_cart" {
		t.Fatal("model lookup changed gameplay data")
	}
}

// 공성 범주가 모형 분기 누락 때문에 충차로 떨어지는 회귀를 막는다.
func TestSiegeModelRoles58(t *testing.T) {
	for _, it := range []struct {
		ids   []int
		civ   string
		siege string
		mount Mount
		cart  string
	}{
		{[]int{1001, 1003}, "portugal", "organ", MFoot, ""},
		{[]int{1120, 1122}, "angkor_realm", "", MElephant, ""},
		{[]int{1744, 1746}, "hindsultan", "", MElephant, ""},
		{[]int{1904, 1907, hwachaID, heavyHwachaID}, "zhongyuan", "hwacha", MFoot, ""},
		{[]int{1942}, "caowei", "pullrope", MFoot, ""},
		{[]int{1923}, "khitan_liao", "", MCamel, ""},
		{[]int{1704, 1706}, "bohemia", "", MFoot, "hussite"},
		{[]int{1962, 1980}, "shuhan", "", MFoot, "warchariot"},
	} {
		for _, id := range it.ids {
			u := GD.Units[id]
			if u == nil {
				t.Fatalf("missing unit %d", id)
			}
			l := baseLook(u, styleOf(GD.CivByKey[it.civ]))
			if l.Siege != it.siege || l.Mount != it.mount || l.Cart != it.cart {
				t.Errorf("%d %s: siege=%q mount=%d cart=%q, want %q/%d/%q", id, u.Name, l.Siege, l.Mount, l.Cart, it.siege, it.mount, it.cart)
			}
		}
	}
	for id, u := range GD.Units {
		if u.Cat != "siege" {
			continue
		}
		l := baseLook(u, styleOf(GD.CivByKey["england"]))
		if l.Siege == "ram" && !strings2(u.Int, "ram_wagon", "plated_ram_wagon", "great_ram_wagon") {
			t.Errorf("siege unit %d (%s) silently falls back to the ram model", id, u.Int)
		}
	}
}

func TestAllUnitMeshes58(t *testing.T) {
	count, unique := 0, map[int]bool{}
	for _, c := range GD.Civs {
		cc := c
		if c.Ancient == AncientOnly {
			cc = playerCiv(c, false, true)
		}
		seen := map[int]bool{}
		for _, line := range LinesFor(cc) {
			for _, tier := range line.Tiers {
				for _, id := range tier {
					if seen[id] {
						continue
					}
					seen[id], unique[id] = true, true
					u := GD.Units[id]
					if u == nil {
						t.Fatalf("%s/%s: missing unit %d", c.Key, line.Key, id)
					}
					for _, anim := range []int{0, 1, 2} {
						label := fmt.Sprintf("%s/%d/anim%d", c.Key, id, anim)
						_, lo, hi := checkMesh58(t, label, unitMesh(u, cc, playerColors[0], .4, anim, 2))
						if hi.Sub(lo).Len() > 30 {
							t.Errorf("%s: model scale exceeds ordinary unit bounds: %+v -> %+v", label, lo, hi)
						}
						count++
					}
				}
			}
		}
	}
	// 생산 계열 밖의 영웅·변환형·치트도 최소한 한 번씩 실제 모형을 만든다.
	for id, u := range GD.Units {
		if unique[id] {
			continue
		}
		checkMesh58(t, fmt.Sprintf("unlisted/%d", id), unitMesh(u, GD.CivByKey["england"], playerColors[0], .4, 0, 0))
		unique[id] = true
		count++
	}
	t.Logf("checked %d model poses across %d civilizations and all %d unit IDs", count, len(GD.Civs), len(unique))
}

func TestNurseryModels58(t *testing.T) {
	if bdefs[BNursery].Size != 3 || bdefs[BHouse].Size != 2 {
		t.Fatal("nursery must keep its 3x3 footprint next to a 2x2 house")
	}
	old := archV2
	defer func() { archV2 = old }()
	stylesSeen := map[[32]byte]bool{}
	count := 0
	for _, sample := range []bool{true, false} {
		archV2 = sample
		for _, c := range GD.Civs {
			for age := 0; age < 4; age++ {
				label := fmt.Sprintf("%s/age%d/sample%t", c.Key, age, sample)
				m := buildingMesh(BNursery, c, playerColors[0], age)
				_, lo, hi := checkMesh58(t, label, m)
				// 공통 흙 토대의 흐린 가장자리는 0.36칸까지 나온다.
				if lo.X < -.4 || lo.Y < -.4 || hi.X > 3.4 || hi.Y > 3.4 || hi.Z > 3 || hi.Z < .6 {
					t.Errorf("%s: nursery exceeds its footprint or has no roof: %+v -> %+v", label, lo, hi)
				}
				for _, p := range m.Parts {
					for _, f := range p.F {
						for _, v := range f.P {
							if v.Z > .10 && (v.X < -.12 || v.Y < -.12 || v.X > 3.12 || v.Y > 3.12) {
								t.Fatalf("%s: structural model exceeds 3x3 footprint: %+v", label, v)
							}
						}
					}
				}
				if sample && age == 2 {
					sig := modelDigest58(m)
					stylesSeen[sig] = true
					// 다른 문명이나 시대를 먼저 구워도 공유 양식이 오염되지 않는다.
					_ = nurseryMesh58(GD.CivByKey["siam_realm"], 0, playerColors[1])
					if sig != modelDigest58(buildingMesh(BNursery, c, playerColors[0], age)) {
						t.Errorf("%s: building sprite depends on prior cache requests", label)
					}
				}
				count++
			}
		}
	}
	if len(stylesSeen) != len(GD.Civs) {
		t.Errorf("only %d distinct nursery models for %d civilizations", len(stylesSeen), len(GD.Civs))
	}
	t.Logf("checked %d nursery meshes with %d distinct civilization styles", count, len(stylesSeen))
}

func modelDigest58(m *Mesh) [32]byte {
	h := sha256.New()
	var b [8]byte
	put := func(v float64) {
		binary.LittleEndian.PutUint64(b[:], math.Float64bits(v))
		h.Write(b[:])
	}
	for _, p := range m.Parts {
		for _, f := range p.F {
			put(float64(f.M))
			put(f.C.R)
			put(f.C.G)
			put(f.C.B)
			for _, v := range f.P {
				put(v.X)
				put(v.Y)
				put(v.Z)
			}
		}
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func checkMesh58(t *testing.T, label string, m *Mesh) (int, V3, V3) {
	t.Helper()
	n := 0
	lo, hi := v3(math.Inf(1), math.Inf(1), math.Inf(1)), v3(math.Inf(-1), math.Inf(-1), math.Inf(-1))
	for _, p := range m.Parts {
		for _, f := range p.F {
			for _, v := range f.P {
				if math.IsNaN(v.X+v.Y+v.Z) || math.IsInf(v.X+v.Y+v.Z, 0) {
					t.Fatalf("%s: non-finite model vertex %+v", label, v)
				}
				lo = v3(math.Min(lo.X, v.X), math.Min(lo.Y, v.Y), math.Min(lo.Z, v.Z))
				hi = v3(math.Max(hi.X, v.X), math.Max(hi.Y, v.Y), math.Max(hi.Z, v.Z))
			}
			n++
		}
	}
	if n == 0 || hi.Sub(lo).Len() <= .05 {
		t.Fatalf("%s: empty model (%d faces, %+v -> %+v)", label, n, lo, hi)
	}
	return n, lo, hi
}
