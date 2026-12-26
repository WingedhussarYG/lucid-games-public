package main

import (
	"math"
	"strings"
	"testing"
)

// Art tables are keyed by a faction's key: names change, and a missed key silently drops a design.
func TestArtTablesUseFactionKeys(t *testing.T) {
	keys := map[string]bool{}
	for _, f := range sfDefs {
		keys[f.Key] = true
		if f == sfCheatFac {
			continue
		}
		if _, ok := publicArtProfiles[f.Key]; !ok {
			t.Errorf("%s has no art profile", f.Key)
		}
		if _, ok := tradeLooks[f.Key]; !ok && f.Key != "synod" {
			t.Errorf("%s has no trader design", f.Key)
		}
	}
	for k := range publicArtProfiles {
		if !keys[k] {
			t.Errorf("art profile for unknown faction %q", k)
		}
	}
	for k := range publicCityOf {
		if !keys[k] {
			t.Errorf("city style for unknown faction %q", k)
		}
	}
	seen := map[tradeLook]string{}
	for k, l := range tradeLooks {
		if !keys[k] {
			t.Errorf("trader for unknown faction %q", k)
		}
		l.n, l.w = 0, 0
		if o := seen[l]; o != "" {
			t.Errorf("%s and %s share a trader", k, o)
		}
		seen[l] = k
	}
}

// meshVoxels: the cells of a 24-cell cube round the model that its faces touch.
func meshVoxels(m *Mesh) map[int]bool {
	const N = 24
	lo, hi := meshBounds(m)
	d := hi.Sub(lo)
	s := math.Max(d.X, math.Max(d.Y, d.Z))
	v := map[int]bool{}
	at := func(a, l, w float64) int { return int(math.Min(N-1, math.Max(0, (a-l+(s-w)/2)/s*N))) }
	for _, pt := range m.Parts {
		for _, f := range pt.F {
			for i := 1; i+1 < len(f.P); i++ {
				a, b, c := f.P[0], f.P[i].Sub(f.P[0]), f.P[i+1].Sub(f.P[0])
				n := min(40, int(math.Max(b.Len(), math.Max(c.Len(), c.Sub(b).Len()))/s*N*1.5)+1)
				for j := 0; j <= n; j++ {
					for k := 0; k+j <= n; k++ {
						p := a.Add(b.Mul(float64(j) / float64(n))).Add(c.Mul(float64(k) / float64(n)))
						v[at(p.X, lo.X, d.X)*N*N+at(p.Y, lo.Y, d.Y)*N+at(p.Z, lo.Z, d.Z)] = true
					}
				}
			}
		}
	}
	return v
}

func overlap(a, b map[int]bool) float64 {
	n := 0
	for k := range a {
		if b[k] {
			n++
		}
	}
	return float64(n) / float64(len(a)+len(b)-n)
}

// Every faction's trader, and every Kabila ship and warship class, has a shape of its own.
func TestDesignsDiffer(t *testing.T) {
	tacLoad()
	type one struct {
		k string
		v map[int]bool
	}
	check := func(what string, l []one, limit float64) {
		worst, pair := 0., ""
		for i := range l {
			for j := i + 1; j < len(l); j++ {
				o := overlap(l[i].v, l[j].v)
				if o > worst {
					worst, pair = o, l[i].k+" and "+l[j].k
				}
			}
		}
		t.Logf("%s: %d models, closest pair %.0f%% (%s)", what, len(l), 100*worst, pair)
		if worst > limit {
			t.Errorf("%s: %s overlap by %.0f%%", what, pair, 100*worst)
		}
	}
	var trade, ships []one
	fleet := map[string][]one{}
	for _, f := range sfDefs {
		for _, u := range f.Units {
			if u.U == nil {
				continue
			}
			if sfLandTrader(u) && !strings.HasPrefix(f.Key, "cw_allies") && !strings.HasPrefix(f.Key, "cw_soviets") {
				trade = append(trade, one{f.Key, meshVoxels(unitMesh(u.U, f.civ, RGB{}, 0, 0, 0))})
			}
			if kabilaKind(f) > 0 && (publicFleetTier(u) == 1 || kabShipSpan[u.Key] > 0) {
				e := one{u.Key, meshVoxels(unitMesh(u.U, f.civ, RGB{}, 0, 0, 0))}
				if kabShipSpan[u.Key] > 0 {
					ships = append(ships, e)
				} else {
					fleet[f.Key] = append(fleet[f.Key], e)
				}
			}
		}
	}
	if len(trade) != 69 || len(ships) != 4 || len(fleet) != 3 {
		t.Fatal("counts", len(trade), len(ships), len(fleet))
	}
	check("traders", trade, .78) // they share one body box, so solid hulls overlap
	check("harvester ships", ships, .5)
	for k, l := range fleet {
		if len(l) != 4 {
			t.Error(k, len(l))
		}
		check(k, l, .55)
	}
}

// The living ships keep the listed spans, stand on the ground plane and stay sound in every pose.
func TestKabilaFleetSizes(t *testing.T) {
	tacLoad()
	n := 0
	for _, f := range sfDefs {
		if kabilaKind(f) == 0 {
			continue
		}
		for _, u := range f.Units {
			war := publicFleetTier(u) > 0
			if u.U == nil || !war && (kabShipSpan[u.Key] == 0 || kabilaKind(f) != 1) {
				continue
			}
			n++
			for _, p := range [][2]int{{0, 0}, {1, 1}, {1, 3}, {2, 0}, {2, 2}} {
				lo, hi := meshBounds(unitMesh(u.U, f.civ, RGB{}, 0, p[0], p[1]))
				d := hi.Sub(lo)
				if math.IsNaN(d.X + d.Y + d.Z) {
					t.Fatal(u.Key, p)
				}
				if war {
					w := restoredHullExtents[u.Key]
					if math.Abs(d.X-w.X) > .12*w.X || math.Abs(d.Y-w.Y) > .12*w.Y || math.Abs(d.Z-w.Z) > .2*w.Z {
						t.Errorf("%s pose %v: %v, want %v", u.Key, p, d, w)
					}
				} else if w := kabShipSpan[u.Key]; math.Abs(math.Max(d.X, d.Y)-w) > .08*w || lo.Z < -.25 {
					t.Errorf("%s pose %v: %v from %.2f, want %.2f", u.Key, p, d, lo.Z, w)
				}
			}
		}
	}
	if n != 31 {
		t.Error("ships checked:", n)
	}
}
