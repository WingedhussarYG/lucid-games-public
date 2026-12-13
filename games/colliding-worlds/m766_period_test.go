package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

func TestPeriod41(t *testing.T) {
	tacLoad()
	factions := map[string]*SFFaction{}
	pictures := map[string][]Face{}
	hashes := map[[32]byte]string{}
	inspect := func(name string, m *Mesh, bld bool) {
		if m == nil || meshFaces(m) < 5 {
			t.Fatal("missing", name)
		}
		lo, hi := meshBounds(m)
		if !(hi.X > lo.X && hi.Y > lo.Y && hi.Z > lo.Z) || math.IsInf(hi.Sub(lo).Len(), 0) {
			t.Fatal(name, lo, hi)
		}
		h := sha256.New()
		for _, p := range m.Parts {
			for _, f := range p.F {
				for _, q := range f.P {
					fmt.Fprintf(h, "%.4f,%.4f,%.4f;", (q.X-lo.X)/(hi.X-lo.X), (q.Y-lo.Y)/(hi.Y-lo.Y), (q.Z-lo.Z)/(hi.Z-lo.Z))
				}
				pictures[name] = append(pictures[name], f)
			}
		}
		if bld {
			var a [32]byte
			copy(a[:], h.Sum(nil))
			if prev := hashes[a]; prev != "" {
				t.Error("duplicate", prev, name)
			}
			hashes[a] = name
		}
	}
	for _, s := range sfUnitByID {
		if s.f == nil || s.U == nil || s.f.Key != "cw_allies" && s.f.Key != "cw_soviets" {
			continue
		}
		factions[s.f.Key] = s.f
		pc := hexc(0x447bc0)
		if s.f.Key == "cw_soviets" {
			pc = hexc(0xb9493d)
		}
		inspect(s.Key, periodUnit41(s.U, s.f.civ, pc, .1, 1, 1), false)
	}
	units := len(pictures)
	if units < 90 || len(factions) != 2 {
		t.Fatal("coverage", units)
	}
	for _, k := range append(append([]BKind{}, sfEcoMenu...), sfMilMenu...) {
		f := factions["cw_allies"]
		if isWallK(k) || isGateK(k) || !sfBldOK(f, k) {
			continue
		}
		m := NewMesh()
		if !periodBuilding41(m, k, sfBCtx(f, k, hexc(0x447bc0), 3, 0)) {
			t.Fatal("fallback", k)
		}
		inspect(fmt.Sprintf("allied-%02d", k), m, true)
	}
	t.Log("DESIGN41", units, len(hashes))
	if dest := os.Getenv("PERIOD_SHEET"); dest != "" {
		b, err := json.Marshal(pictures)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(dest, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
}
