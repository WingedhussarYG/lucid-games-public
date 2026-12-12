package main

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The public source replaces scrubbed text with the placeholder "항목"; the public layers then rename
// units and abilities. TestNoPlaceholderInFactionData: nothing a player sees in the loaded faction data
// (exported fields: units, abilities, buildings, techs, supers, bonuses…) still reads "항목".
func TestNoPlaceholderInFactionData(t *testing.T) {
	tacLoad()
	hits := map[string]bool{}
	seen := map[uintptr]bool{}
	var walk func(v reflect.Value, path string, depth int)
	walk = func(v reflect.Value, path string, depth int) {
		if depth > 12 {
			return
		}
		switch v.Kind() {
		case reflect.Ptr:
			if v.IsNil() || seen[v.Pointer()] {
				return
			}
			seen[v.Pointer()] = true
			walk(v.Elem(), path, depth+1)
		case reflect.Interface:
			if !v.IsNil() {
				walk(v.Elem(), path, depth+1)
			}
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if fd := v.Type().Field(i); fd.IsExported() {
					walk(v.Field(i), path+"."+fd.Name, depth+1)
				}
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i), path+"[]", depth+1)
			}
		case reflect.Map:
			for it := v.MapRange(); it.Next(); {
				walk(it.Value(), path+"{}", depth+1)
			}
		case reflect.String:
			if strings.Contains(v.String(), "항목") {
				hits[path+" = "+v.String()] = true
			}
		}
	}
	for _, f := range sfDefs {
		walk(reflect.ValueOf(f), f.Key, 0)
		for _, u := range f.Units {
			for _, a := range u.Abilities {
				if a != nil && strings.Contains(abDesc(a), "항목") {
					hits[f.Key+" "+a.Key+" abDesc"] = true
				}
			}
		}
	}
	for k, d := range sfAbCustomDesc {
		if strings.Contains(d, "항목") {
			hits["sfAbCustomDesc "+k] = true
		}
	}
	var out []string
	for h := range hits {
		out = append(out, h)
	}
	sort.Strings(out)
	for _, h := range out {
		t.Errorf("placeholder shown to players: %s", h)
	}
}

// TestNoPlaceholderInRuntimeText: floating combat words, messages and command buttons written in code
// never use the placeholder.
func TestNoPlaceholderInRuntimeText(t *testing.T) {
	re := regexp.MustCompile(`Text: "항목"|txt :?= "항목"|msg\("항목|Cmd\{Name: "항목"|Label: "항목"|rayTakeBuilding\([^)]*"항목"\)|name, desc :?= "항목"`)
	files, _ := filepath.Glob("m*.go")
	for _, fn := range files {
		if strings.HasSuffix(fn, "_test.go") {
			continue
		}
		b, err := os.ReadFile(fn)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if re.MatchString(line) {
				t.Errorf("%s:%d: placeholder text: %s", fn, i+1, strings.TrimSpace(line))
			}
		}
	}
}
