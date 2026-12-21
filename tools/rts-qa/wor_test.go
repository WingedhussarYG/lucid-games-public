package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestWorStress48(t *testing.T) {
	for _, sea := range []bool{false, true} {
		tag := "wor"
		if sea {
			tag += "-sea"
		}
		g := wallTestGame(t)
		g.S.Speed = 1.7
		g.S.PopLimit = 250
		for _, e := range g.Ents {
			if e.Owner >= 0 {
				g.removeQuiet(e)
			}
		}
		for y := 30; y < 66; y++ {
			for x := 30; x < 66; x++ {
				i := g.Map.I(x, y)
				g.Map.Occ[i] = 0
				g.Map.Hgt[i] = 0
				g.Map.T[i] = TGrass
				if sea {
					g.Map.T[i] = TWater
				}
			}
		}
		var units [2][]*Ent
		const cols = 20
		const ranks = 9
		dx, dy := .72, .74
		if sea {
			dx, dy = 1.36, 1.39
		}
		for i := 0; i < ranks; i++ {
			for j := 0; j < cols; j++ {
				row := (j + cols/2) % cols
				for side := 0; side < 2; side++ {
					sign := float64(side*2 - 1)
					uid := 74
					if i == 2 || i == 3 {
						uid = 38
					}
					if i >= 4 {
						uid = 4
					}
					if sea {
						uid = 539
					}
					x := 48 + sign*(dx*(float64(i)+0.75))
					y := 48 + (float64(row)-9.5)*dy
					e := g.SpawnUnit(side, uid, x, y)
					if e == nil {
						t.Fatalf("bad id %d", uid)
					}
					e.Dir = float64(side) * math.Pi
					units[side] = append(units[side], e)
				}
			}
		}
		g.rebuildGrid()
		for side, group := range units {
			for idx, e := range group {
				g.CmdAttack(e, units[1-side][idx%cols])
			}
		}
		for n := 0; n < 26; n++ {
			g.Update(.05)
		}
		if g.Over {
			t.Fatalf("early over %s", g.WinText)
		}
		name, err := SaveGameTo(g)
		if err != nil {
			t.Fatal(err)
		}
		save, err := os.ReadFile(filepath.Join(saveDir(), name))
		if err != nil {
			t.Fatal(err)
		}
		l, err := LoadGameFrom(name)
		if err != nil {
			t.Fatal(err)
		}
		if err = DeleteSave(name); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(os.Getenv("QA_OUTPUT"), tag+".rsav")
		if err = os.WriteFile(file, save, 0600); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s bytes=%d map=%s seed=%d players=%s/%s", file, len(save), l.Map.Kind, l.S.Seed, l.P[0].Civ.Key, l.P[1].Civ.Key)
		var startHP, totalHP float64
		var peak int
		var losses int
		for n := 0; n <= 600; n++ {
			if n > 0 {
				l.Update(.05)
			}
			if len(l.Proj) > peak {
				peak = len(l.Proj)
			}
			if n%100 == 0 {
				var live, hurt, attacks, deaths [2]int
				var hp [2]float64
				for side, group := range units {
					for _, prior := range group {
						e := l.byID[prior.ID]
						if e == nil || e.Dead {
							deaths[side]++
							continue
						}
						live[side]++
						hp[side] += e.HP
						if e.HP < e.St.HP {
							hurt[side]++
						}
						if e.Tgt != 0 {
							attacks[side]++
						}
					}
				}
				totalHP = hp[0] + hp[1]
				if n == 0 {
					startHP = totalHP
				}
				losses = deaths[0] + deaths[1]
				t.Logf("%s +%ds live=%v hurt=%v targeted=%v deaths=%v hp=%.0f/%.0f peakProj=%d over=%v", tag, n/20, live, hurt, attacks, deaths, hp[0], hp[1], peak, l.Over)
			}
		}
		if startHP <= totalHP || losses == 0 || peak == 0 || l.Time < 31.25 {
			t.Error(fmt.Sprint("no sustained combat ", tag, " ", l.Time))
		}
	}
}
