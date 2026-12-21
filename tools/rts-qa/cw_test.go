package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func battleStats48(g *Game) (n, targeting int, totalHP float64) {
	for _, e := range g.Kuli {
		if e.T == EUnit && !e.Dead {
			n++
			totalHP += e.HP + e.Shield
			if e.Tgt > 0 {
				targeting++
			}
		}
	}
	return
}
func TestBattleCapture48(t *testing.T) {
	tacLoad()
	for _, sea := range []bool{false, true} {
		sk := "cw"
		cols, rows := 20, 10
		spacing := .68
		start := 1.85
		if sea {
			sk += "-sea"
			cols, rows = 12, 8
			spacing = 2.2
			start = 2.4
		}
		var use []*SFUnit
		var civ *CivData
		for _, cv := range v22FamilyCivs(v22Science) {
			var units []*SFUnit
			for _, su := range cv.SF.Units {
				if su.U == nil || su.U.ID == 0 || su.Fly || su.AA == 2 || su.Atk < 0 {
					continue
				}
				if (!sea && (su.Role == RTrooper || su.Role == RHeavyInf || su.Role == RSniper)) || (sea && (su.Role == RNavalLight || su.Role == RNaval)) {
					units = append(units, su)
				}
			}
			if len(units) > len(use) {
				use = units
				civ = cv
			}
			if len(use) >= 2 {
				break
			}
		}
		if len(use) == 0 {
			t.Errorf("%s no units", sk)
			continue
		}
		use = use[:min(3, len(use))]
		for _, su := range use {
			fmt.Printf("%s %s type=%s uid=%d role=%d\n", sk, civ.Key, su.Key, su.ID, su.Role)
		}
		const n = 96
		s := Settings{Mode: "random", MapType: tmap(0), FactionFamily: v22Science, MapSize: n, Difficulty: 1, PopLimit: 500, Speed: 1.7, Seed: 1021048}
		for i := 0; i < 2; i++ {
			s.Players = append(s.Players, PlayerSetup{CivKey: civ.Key, Color: i, Team: i + 1, Human: i == 0})
		}
		g := &Game{S: s, byID: map[int]*Ent{}, rng: rand.New(rand.NewSource(s.Seed)), Flags: map[string]bool{}, HillOwner: -1, Human: 0}
		g.Map = NewMap(n, n)
		g.Map.Friend = g.Allied
		g.Map.Kind = s.MapType
		setPlanet(s.MapType)
		g.grid = make([][]int32, n*n)
		for i := range g.Map.T {
			if sea {
				g.Map.T[i] = TWater
			} else {
				g.Map.T[i] = TGrass
				if (i/n+i%7)%5 == 0 {
					g.Map.T[i] = TGrass2
				}
			}
		}
		for i, ps := range s.Players {
			p := g.newPlayer(i, ps)
			p.AI = nil
			g.P = append(g.P, p)
		}
		g.setupDiplomacy()
		g.refreshTeamUnits()
		for owner := 0; owner < 2; owner++ {
			sign := float64(2*owner - 1)
			for row := 0; row < rows; row++ {
				for j := 0; j < cols; j++ {
					c := (j + cols/2) % cols
					x := 48 + sign*(start+float64(row)*spacing)
					y := 48 + spacing*(float64(c)-.5*float64(cols-1))
					e := g.SpawnUnit(owner, use[(j+row)%len(use)].ID, x, y)
					if e == nil {
						t.Fatal("spawn failed")
					}
					g.CmdAttackMove(e, 48-sign*8, y)
				}
			}
		}
		g.rebuildGrid()
		g.updatePop()
		g.updateVisibility()
		for i := 0; i < 10; i++ {
			g.Update(.05)
		}
		filename, err := SaveGameTo(g)
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(saveDir(), filename))
		if err != nil {
			t.Fatal(err)
		}
		g, err = LoadGameFrom(filename)
		if err != nil {
			t.Fatal(err)
		}
		a, b, h := battleStats48(g)
		fmt.Printf("NEW %s map=%s n=%d attacking=%d hp=%.1f t=%.2f bytes=%d\n", sk, g.Map.Kind, a, b, h, g.Time, len(data))
		if err = os.WriteFile(filepath.Join(os.Getenv("QA_OUTPUT"), sk+".rsav"), data, 0600); err != nil {
			t.Fatal(err)
		}
		peak := 0
		var dt []time.Duration
		for i := 1; i <= 600; i++ {
			st := time.Now()
			g.Update(.05)
			dt = append(dt, time.Since(st))
			peak = max(peak, len(g.Proj))
			if i%200 == 0 {
				u, v, w := battleStats48(g)
				fmt.Printf("%s ticks=%d elapsed=%.1f alive=%d attacking=%d hp=%.1f kills=%d/%d maxprojectiles=%d over=%v\n", sk, i, g.Time, u, v, w, g.P[0].Kills, g.P[1].Kills, peak, g.Over)
			}
		}
		sort.Slice(dt, func(i, j int) bool { return dt[i] < dt[j] })
		fmt.Printf("%s step p50=%s p95=%s\n", sk, dt[300], dt[570])
		u, _, w := battleStats48(g)
		if u >= a || w >= h || g.Time < 30 {
			t.Errorf("not enough combat: %s", sk)
		}
	}
}
