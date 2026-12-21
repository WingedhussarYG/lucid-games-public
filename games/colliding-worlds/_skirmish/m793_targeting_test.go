package main

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
	"time"
)

func TestSkirmishSearchParity49(t *testing.T) {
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

		var orig, next time.Duration
		var samples int
		for step := 0; step < 600; step++ {
			if step%12 == 0 {
				check := make([]*Ent, 0, 420)
				for _, e := range g.Kuli {
					if !e.Dead && e.T == EUnit && e.Owner >= 0 && e.In == 0 {
						check = append(check, e)
					}
				}
				want := make([]*Ent, len(check))
				got := make([]*Ent, len(check))
				before := func() {
					a := time.Now()
					for i, e := range check {
						want[i] = g.findEnemyReference49(e, e.St.LOS+1)
					}
					orig += time.Since(a)
				}
				after := func() {
					a := time.Now()
					for i, e := range check {
						got[i] = g.findEnemy(e, e.St.LOS+1)
					}
					next += time.Since(a)
				}
				if step%24 == 0 {
					before()
					after()
				} else {
					after()
					before()
				}
				for i := range want {
					if got[i] != want[i] {
						t.Fatalf("disagreement step %d entity %d", step, check[i].ID)
					}
				}
				samples += len(want)
			}
			g.Update(.05)
		}
		fmt.Printf("PARITY %s sample=%d mismatch=0 old_ms=%.3f new_ms=%.3f ratio=%.3f\n", sk, samples, float64(orig)/1e6, float64(next)/1e6, float64(orig)/float64(next))
	}
}

func (g *Game) findEnemyReference49(e *Ent, r float64) *Ent {
	p := g.P[e.Owner]
	var best *Ent
	bd := math.Inf(1)
	g.near(e.X, e.Y, r, func(o *Ent) bool {
		if o.Owner < 0 || !p.Enemy(o.Owner) || !o.Alive() || o.IsHerd() || o.In != 0 {
			return false
		}
		if o.T == EBuilding && (isFieldK(o.BK) || wallFam(o.BK) != 0) {
			return false
		}
		if !g.VisibleTo(p, o) || zraV17Deceived(g, p, o) {
			return false
		}
		if e.IsShip() != o.IsShip() && e.St.Rng < 2 && o.T == EUnit {
			return false
		}
		if !canHit(e, o) {
			return false
		}
		d := edgeDist(e, o)

		if o.T == EBuilding {
			d += 4
		}
		if o.IsVillager() {
			d += 0.5
		}
		if d < bd {
			best, bd = o, d
		}
		return false
	})
	return best
}
