package main

import (
	"strings"
	"testing"
)

// Unit names carry the faction's short form, never the old flora/fauna codenames, are
// unique inside a faction and are translated in every language.
func TestUnitNamesShowAffiliation(t *testing.T) {
	factionOrderData()
	defer setLang("ko")
	var names []*SFUnit
	old := []string{"멧돼지", "철쭉", "소나무", "살쾡이", "엉겅퀴", "매화", "표범", "고래"}
	for _, c := range sfCivs() {
		if c.SF == nil || publicFactionRecords[c.SF.Key].name == "" {
			continue
		}
		short, ok := publicFactionShort[c.SF.Key]
		if !ok {
			t.Errorf("%s: no short form", c.SF.Key)
			continue
		}
		seen := map[string]bool{}
		for _, su := range c.SF.Units {
			if su.U == nil {
				continue
			}
			n := su.U.Name
			if _, special := publicChassisTitles[su.Key]; special {
				continue
			}
			if !strings.HasPrefix(n, short[0]+" ") {
				t.Errorf("%s: %q lacks the affiliation %q", su.Key, n, short[0])
			}
			for _, w := range old {
				if strings.HasPrefix(n, w+" ") {
					t.Errorf("%s: old codename in %q", su.Key, n)
				}
			}
			if seen[n] {
				t.Errorf("%s: duplicate name %q", c.SF.Key, n)
			}
			seen[n] = true
			names = append(names, su)
		}
	}
	// Changing language parses the full dictionary. Check the complete
	// roster before switching to the next dictionary.
	for _, l := range []string{"ja", "zh", "fr", "de", "es", "en"} {
		setLang(l)
		for _, su := range names {
			if v := tr(su.U.Name); hasHangul(v) {
				t.Errorf("%s %s: untranslated %q", l, su.Key, v)
			}
		}
	}
	if f := sfByKey["ironcohort"]; f != nil && !strings.HasPrefix(tr(f.Units[0].U.Name), "Hector ") {
		t.Errorf("en ironcohort name: %q", tr(f.Units[0].U.Name))
	}
}

func TestRealismScaleKeys(t *testing.T) {
	factionOrderData()
	have := map[string]bool{}
	for _, su := range sfUnitByID {
		have[su.Key] = true
	}
	for k, v := range publicRealismScaleTab {
		if !have[k] {
			t.Errorf("realism table: unknown unit %s", k)
		}
		if v < 1 || v > 3.5 {
			t.Errorf("realism table: %s factor %v", k, v)
		}
	}
}
