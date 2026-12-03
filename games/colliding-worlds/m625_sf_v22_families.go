package main

import "fmt"

const (
	v22Science = "sf"
	v22Fantasy = "fantasy"
)

func v22FantasyFaction(f *SFFaction) bool {
	return f != nil && (f.Franchise == "badamaz" || f.Franchise == "fhb" || f.Franchise == "fwc")
}

func v22FamilyAllowed(c *CivData, family string) bool {
	f := sfOf(c)
	if f == nil {
		return false
	}
	if f.Key == "hellhost" {
		return true
	}
	return v22FantasyFaction(f) == (family == v22Fantasy)
}

func v22FamilyCivs(family string) []*CivData {
	var out []*CivData
	for _, c := range sfCivs() {
		if v22FamilyAllowed(c, family) {
			out = append(out, c)
		}
	}
	return out
}

func v22FamilyName(family string) string {
	if family == v22Fantasy {
		return "판타지"
	}
	return "SF"
}

func v22InferFamily(players []PlayerSetup) string {
	for _, humanOnly := range []bool{true, false} {
		for _, p := range players {
			if humanOnly && !p.Human {
				continue
			}
			f := sfOf(GD.CivByKey[p.CivKey])
			if f == nil || f.Key == "hellhost" {
				continue
			}
			if v22FantasyFaction(f) {
				return v22Fantasy
			}
			return v22Science
		}
	}
	return v22Science
}

func v22NormalizeConfig(c *Config) {
	if c.FactionFamily != v22Science && c.FactionFamily != v22Fantasy {
		c.FactionFamily = v22InferFamily(c.Players)
	}
	for i := range c.Players {
		p := &c.Players[i]
		if p.CivKey != "" && !v22FamilyAllowed(GD.CivByKey[p.CivKey], c.FactionFamily) {
			p.CivKey = ""
		}
	}
}

func v22PrepareSettings(s Settings) Settings {

	hasSF := false
	for _, p := range s.Players {
		hasSF = hasSF || sfOf(GD.CivByKey[p.CivKey]) != nil
	}
	if s.Campaign != nil || (!hasSF && s.FactionFamily == "" && len(s.Players) > 0 && s.Players[0].CivKey != "") {
		return s
	}
	if s.FactionFamily != v22Science && s.FactionFamily != v22Fantasy {
		s.FactionFamily = v22InferFamily(s.Players)
	}
	s.Players = append([]PlayerSetup(nil), s.Players...)
	for i := range s.Players {
		if !v22FamilyAllowed(GD.CivByKey[s.Players[i].CivKey], s.FactionFamily) {
			s.Players[i].CivKey = ""
		}
	}
	return s
}

func v22ValidatePlayers(family string, players []PlayerSetup) error {
	if family != "" && family != v22Science && family != v22Fantasy {
		return fmt.Errorf("알 수 없는 진영 계열입니다: %s", family)
	}
	hasSF := false
	for _, p := range players {
		hasSF = hasSF || sfOf(GD.CivByKey[p.CivKey]) != nil
	}
	if family == "" && !hasSF {
		return nil
	}
	if family == "" {
		family = v22InferFamily(players)
	}
	for _, p := range players {
		if !v22FamilyAllowed(GD.CivByKey[p.CivKey], family) {
			return fmt.Errorf("SF와 판타지 진영이 섞인 이전 전투는 이어 할 수 없습니다. 저장 파일은 유지됩니다.")
		}
	}
	return nil
}
