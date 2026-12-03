package main

import (
	"sort"
	"strings"
)

type civBonus58 struct {
	Personal    []string
	Team        string
	ApplyTeam   func(*Player)
	PersonalAdd func(*Player)
}

func bonusProfile58(c *CivData) civBonus58 {
	if b, ok := civBonuses58[c.Key]; ok {
		return b
	}
	return publicBonus(c)
}
func strictMilitary58(u *UnitData) bool {
	return u != nil && u.Cat != "villager" && u.Cat != "herdable" && u.Cat != "monk" && (u.Atk > 0 || len(u.Attacks) > 0)
}

func describeCiv58(c *CivData) {
	b := bonusProfile58(c)
	c.Bonuses = append([]string(nil), b.Personal...)
	c.Team = b.Team
	if t, ok := civTraits[c.Key]; ok {
		c.Type = t.Type
	}
}

func teamMul58(f float64) float64 {
	if f <= 0 {
		return 1
	}
	return f
}

func newTeamPlayer58() *Player {
	p := &Player{cache: map[int]*Stats{}}
	p.Eco = Eco{Gather: [4]float64{1, 1, 1, 1}, TrainSpeed: map[BKind]float64{}, BldCost: map[BKind]float64{}, TechCost: 1, ResearchSpd: 1, TradeSpd: 1, FishMul: 1}
	for k := BKind(0); k < NumBKinds; k++ {
		p.Eco.TrainSpeed[k] = 1
		p.Eco.BldCost[k] = 1
	}
	return p
}

// 시작 자원·연구·시대 보너스를 재실행하지 않고 팀 기여만 갱신한다.
func (g *Game) refreshTeamBonuses58() {
	for _, p := range g.P {
		seen := map[string]bool{}
		for _, q := range g.P {
			if !q.Defeated && g.Allied(p.ID, q.ID) {
				seen[q.Civ.Key] = true
			}
		}
		keys := make([]string, 0, len(seen))
		for key := range seen {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		signature := strings.Join(keys, "|")
		if p.teamReady58 && p.teamKeys58 == signature {
			continue
		}
		tmp := newTeamPlayer58()
		for _, key := range keys {
			bonusProfile58(&CivData{Key: key}).ApplyTeam(tmp)
		}
		kept := p.Mods[:0]
		for _, m := range p.Mods {
			if !m.Team58 {
				kept = append(kept, m)
			}
		}
		p.Mods = kept
		for _, m := range tmp.Mods {
			m.Team58 = true
			p.Mods = append(p.Mods, m)
		}
		p.teamEco58, p.teamKeys58, p.teamReady58 = tmp.Eco, signature, true
		g.refreshStats(p)
	}
}
