package main

import (
	"sort"
	"testing"
)

// TestAbilityAndMonumentDescsTranslated: every SF unit ability description (abDesc) and every
// continent-campaign building description, as shown in game and on the wiki, has no Korean left
// in the six foreign languages.
func TestAbilityAndMonumentDescsTranslated(t *testing.T) {
	tacLoad()
	defer setLang(curLang)
	for _, l := range []string{"en", "ja", "zh", "fr", "de", "es"} {
		setLang(l)
		miss := map[string]bool{}
		for _, f := range sfDefs {
			for _, u := range f.Units {
				for _, a := range u.Abilities {
					if a == nil {
						continue
					}
					if s := tr(abDesc(a)); hasHangul(s) {
						miss[s] = true
					}
				}
			}
		}
		for _, c := range GD.Civs {
			if c.SF == nil {
				continue
			}
			for k := 0; k < cbCount; k++ {
				if s := tr(fantasyCityBuildDef(c, k).Desc); hasHangul(s) {
					miss[s] = true
				}
			}
		}
		var out []string
		for s := range miss {
			out = append(out, s)
		}
		sort.Strings(out)
		for i, s := range out {
			if i == 10 {
				t.Errorf("%s: … %d more", l, len(out)-10)
				break
			}
			t.Errorf("%s: untranslated %q", l, s)
		}
	}
}
