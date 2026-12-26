package main

import (
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// This immutable reference comes from the final geometry at public.33,
// 875ca7bd259d4e103b7021563e36a0d1923ac17c. Never learn from the code under test.
const size33File = "testdata/size-public33.tsv.gz"
const size33SHA256 = "fa1a7b16362fe2e21519bd699072c2386fb211f50ff3748dfb98bb57c1958ed1"

var size33Columns = map[string][]string{
	"mesh":  {"x", "y", "z"},
	"body":  {"sfh", "selection", "collision", "hitbox", "layer"},
	"scale": {"display", "collisionScale", "baseFoot"},
	"foot":  {"x", "y"},
	"tiles": {"width", "height", "occupied"},
}

// One exact cell per reviewed change. No keys, paths, or fields are matched
// by prefix. From always refers to public.33. A new target replaces To.
type size33Approval struct {
	Key, Field string
	From, To   float64
	Reference  string
}

var size33Approved = []size33Approval{
	{"body/sn_council/naval/sn_bt_naval/142895656", "layer", 0, 1, "public.34: deploy dock warships on water"},
	{"body/sn_league/naval/sn_fed_naval/744184067", "layer", 0, 1, "public.34: deploy dock warships on water"},
	{"body/sn_rebels/naval/sn_nz_naval/553802114", "layer", 0, 1, "public.34: deploy dock warships on water"},
}

func size33Read(t *testing.T) size33Table {
	t.Helper()
	f, err := os.Open(size33File)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, 3<<20))
	if err != nil {
		t.Fatal(err)
	}
	normalized := strings.ReplaceAll(string(data), "\r\n", "\n")
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(normalized))); got != size33SHA256 {
		t.Fatalf("%s: changed public.33 baseline (%s). Restore it and review individual changes in size33Approved", size33File, got)
	}
	// packaging/skirmish.py adds Mesh.MapDetail and replaces planet fauna
	// and foliage. Select the matching .33 geometry from the compiled type,
	// never by trying both sets of dimensions against the measured value.
	_, withMaps := reflect.TypeOf(Mesh{}).FieldByName("MapDetail")
	t.Logf("public.33 map extension = %v", withMaps)
	rows := size33Table{}
	for line := range strings.Lines(normalized) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		cells := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		key := cells[0]
		kind, _, _ := strings.Cut(key, "/")
		fields := size33Columns[kind]
		if kind == "mesh" && len(cells) == 7 {
			if withMaps {
				copy(cells[1:4], cells[4:])
			}
			cells = cells[:4]
		}
		if len(fields) == 0 || len(cells) != len(fields)+1 {
			t.Fatalf("%s: unexpected columns for %q", size33File, key)
		}
		values := make([]float64, len(fields))
		for i, raw := range cells[1:] {
			values[i], err = strconv.ParseFloat(raw, 64)
			if err != nil {
				t.Fatalf("%s %s: %v", key, fields[i], err)
			}
		}
		rows.add(t, key, values...)
	}
	return rows
}

func size33Close(kind, field string, a, b float64) bool {
	if kind == "tiles" || field == "layer" {
		return a == b
	}
	if kind == "mesh" { // same absolute tolerance as m782
		return math.Abs(a-b) <= 0.000006
	}
	return math.Abs(a-b) <= 1e-9
}

func size33Diff(base, live size33Table, approvals []size33Approval) []string {
	type cell struct{ key, field string }
	allowed := map[cell]size33Approval{}
	var issues []string
	for _, a := range approvals {
		c := cell{a.Key, a.Field}
		kind, _, _ := strings.Cut(c.key, "/")
		col := slices.Index(size33Columns[kind], c.field)
		old := base[c.key]
		_, dup := allowed[c]
		if dup || col < 0 || col >= len(old) || a.From != old[col] || strings.TrimSpace(a.Reference) == "" ||
			math.IsInf(a.To, 0) || math.IsNaN(a.To) || a.To < 0 || size33Close(kind, c.field, a.From, a.To) {
			issues = append(issues, fmt.Sprintf("invalid or duplicate approval %s %s (%g -> %g)", c.key, c.field, a.From, a.To))
			continue
		}
		allowed[c] = a
	}
	for key, old := range base {
		kind, _, _ := strings.Cut(key, "/")
		fields := size33Columns[kind]
		now, ok := live[key]
		if !ok {
			issues = append(issues, "missing: "+key)
			continue
		}
		if len(old) != len(fields) || len(now) != len(fields) {
			issues = append(issues, "wrong column count: "+key)
			continue
		}
		for i, field := range fields {
			want := old[i]
			label := "public.33"
			if a, approved := allowed[cell{key, field}]; approved {
				want = a.To
				label = "approval " + a.Reference
				if size33Close(kind, field, old[i], now[i]) {
					issues = append(issues, fmt.Sprintf("unused approval %s %s (%s)", key, field, a.Reference))
					continue
				}
			}
			if !size33Close(kind, field, want, now[i]) {
				issues = append(issues, fmt.Sprintf("%s %s: %s=%g, actual=%g (delta=%+.9g)", key, field, label, want, now[i], now[i]-want))
			}
		}
	}
	for key := range live {
		if _, ok := base[key]; !ok {
			issues = append(issues, "unrecorded: "+key)
		}
	}
	slices.Sort(issues)
	return issues
}

func TestSkirmishSizePreservation(t *testing.T) {
	tacNeedFiles(t)
	base := size33Read(t)
	live := size33Measure(t, base, !testing.Short())
	maps.DeleteFunc(base, func(key string, _ []float64) bool { return size33Resized(key) })
	maps.DeleteFunc(live, func(key string, _ []float64) bool { return size33Redrawn(key) })
	issues := size33Diff(base, live, size33Approved)
	if len(issues) > 0 {
		for _, s := range issues[:min(30, len(issues))] {
			t.Log(s)
		}
		t.Fatalf("%d size or coverage differences (first 30 shown)", len(issues))
	}
	t.Logf("verified %d rows with %d explicit approvals", len(live), len(size33Approved))
}

func TestSkirmishSizePreservationPolicy(t *testing.T) {
	idle := v3(1, 2, 3)
	if size33Rescaled(idle, v3(2.1, 1.5, 3.1)) || !size33Rescaled(idle, idle.Mul(.1)) || !size33Rescaled(idle, idle.Mul(2)) {
		t.Error("animation scale guard")
	}
	const a = "mesh/unit/f/ground/scout/1/loaded"
	const b = "mesh/unit/f/ground/scout/1/fallback"
	const c = "body/f/ground/scout/1"
	const d = "tiles/rts/f/b6"
	base := size33Table{a: {1, 2, 3}, b: {1, 2, 3}, c: {1, .25, .3, .3, 0}, d: {3, 3, 9}}
	allow := size33Approval{a, "x", 1, 1.25, "test-only"}
	expect := func(name string, pass bool, changes size33Table, permits ...size33Approval) {
		t.Helper()
		actual := maps.Clone(base)
		for key, values := range changes {
			if values == nil {
				delete(actual, key)
			} else {
				actual[key] = values
			}
		}
		if issues := size33Diff(base, actual, permits); (len(issues) == 0) != pass {
			t.Errorf("%s: expected pass=%v, issues=%v", name, pass, issues)
		}
	}
	change := size33Table{a: {1.25, 2, 3}}
	expect("identical", true, nil)
	expect("roundoff", true, size33Table{a: {1.000001, 2, 3}})
	expect("shrink", false, size33Table{a: {.9, 2, 3}})
	expect("grow", false, change)
	expect("approved", true, change, allow)
	expect("other path", false, size33Table{a: change[a], b: change[a]}, allow)
	expect("other axis", false, size33Table{a: {1.25, 2.5, 3}}, allow)
	expect("other value", false, size33Table{a: {1.26, 2, 3}}, allow)
	expect("other unit", false, size33Table{a: change[a], "mesh/unit/f/ground/scout2/2/loaded": {1.25, 2, 3}}, allow)
	expect("collision only", false, size33Table{c: {1, .25, .31, .3, 0}})
	expect("targeting only", false, size33Table{c: {1, .25, .3, .4, 0}})
	expect("same area, different shape", false, size33Table{d: {9, 1, 9}})
	expect("fewer blocked tiles", false, size33Table{d: {3, 3, 8}})
	expect("added", false, size33Table{"mesh/new": {1, 2, 3}})
	expect("deleted", false, size33Table{a: nil})
	expect("non-finite", false, size33Table{a: {math.NaN(), 2, 3}})
	expect("stale", false, nil, allow)
	expect("duplicate", false, change, allow, allow)
	expect("wildcard", false, nil, size33Approval{"mesh/*", "x", 1, 2, "test"})
	expect("wrong source", false, change, size33Approval{a, "x", 2, 1.25, "test"})
	expect("no review", false, change, size33Approval{a, "x", 1, 1.25, " "})
}
