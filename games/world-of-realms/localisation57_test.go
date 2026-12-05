package main

import (
	"sort"
	"testing"
)

// TestRuntimeLocalisation57 audits live data after all civilisation/name overrides,
// including assembled campaign messages. It avoids the sprite cache cost of UI sweeps.
func TestRuntimeLocalisation57(t *testing.T) {
	oldLang, oldMiss := curLang, missLog
	defer func() { setLang(oldLang); missLog = oldMiss }()
	for _, lang := range langs[1:] {
		t.Run(lang.Code, func(t *testing.T) {
			setLang(lang.Code)
			missLog = map[string]bool{}
			for _, line := range helpText() {
				T(line)
			}
			for _, c := range GD.Civs {
				TCiv(c.Name)
				T(c.Team)
				T(c.Wonder.Name)
				for _, b := range c.Bonuses {
					T(b)
				}
				for _, u := range c.UU {
					T(u.Name)
				}
				for _, u := range c.Units {
					if x := GD.Units[u]; x != nil {
						T(x.Name)
						T(x.Desc)
					}
				}
				for _, u := range c.UT {
					T(u.Name)
					T(u.Effect)
				}
				for _, id := range c.Techs {
					if x := GD.Techs[id]; x != nil {
						T(x.Name)
						T(x.Desc)
					}
				}
			}
			for ci, c := range campData {
				T(c.Name)
				T(c.Desc)
				T(c.Era)
				for mi := range c.Ms {
					sweepMission(buildMission(ci, mi))
				}
			}
			if len(missLog) > 0 {
				keys := make([]string, 0, len(missLog))
				for k := range missLog {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				for _, k := range keys {
					t.Errorf("untranslated: %s", k)
				}
			}
		})
	}
}
