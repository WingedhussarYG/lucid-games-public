package main

import (
	"math"
	"testing"
)

func overlaps(g *Game, units []*Ent) (int, float64) {
	n, worst := 0, 0.0
	for i, a := range units {
		for _, b := range units[i+1:] {
			ov := unitRadius(a) + unitRadius(b) - math.Hypot(a.X-b.X, a.Y-b.Y)
			if ov > 0.08 {
				n++
			}
			worst = math.Max(worst, ov)
		}
	}
	return n, worst
}

func TestCollisionSpread(t *testing.T) {
	g := wallTestGame(t)
	var us []*Ent
	for i := 0; i < 12; i++ {
		id := 74
		if i%3 == 0 {
			id = 38
		}
		u := g.SpawnUnit(0, id, 48.5, 48.5)
		u.Ord = OIdle
		us = append(us, u)
	}
	n0, _ := overlaps(g, us)
	runUntil(g, 3, func() bool { return false })
	n1, w := overlaps(g, us)
	t.Logf("overlapping pairs %d → %d (worst %.2f)", n0, n1, w)
	if n1 > 0 {
		t.Errorf("units still overlap after 3s: %d pairs, worst %.2f", n1, w)
	}
}

func TestFormations(t *testing.T) {
	for kind, name := range formationNames {
		g := wallTestGame(t)
		var us, melee, ranged []*Ent
		for i := 0; i < 24; i++ {
			id := 74
			if i%3 == 1 {
				id = 4
			}
			if i == 23 {
				id = 280 // 맹고넬
			}
			u := g.SpawnUnit(0, id, 34.5+float64(i%6), 34.5+float64(i/6))
			us = append(us, u)
			switch unitRole(u) {
			case 0:
				melee = append(melee, u)
			case 1:
				ranged = append(ranged, u)
			}
		}
		tx, ty := 52.0, 52.0
		g.CmdFormationMove(us, tx, ty, kind)
		runUntil(g, 60, func() bool {
			for _, u := range us {
				if u.Ord == OMove {
					return false
				}
			}
			return true
		})
		moving := 0
		for _, u := range us {
			if u.Ord == OMove {
				moving++
			}
		}
		n, w := overlaps(g, us)
		// 진행 방향(앞) 기준 평균 위치: 횡대는 근접이 원거리보다 앞
		fx, fy := (tx-37)/math.Hypot(tx-37, ty-36), (ty-36)/math.Hypot(tx-37, ty-36)
		avg := func(l []*Ent) float64 {
			s := 0.0
			for _, u := range l {
				s += u.X*fx + u.Y*fy
			}
			return s / float64(len(l))
		}
		t.Logf("%s: still moving %d, overlaps %d (worst %.2f), melee front %.2f ranged %.2f", name, moving, n, w, avg(melee), avg(ranged))
		if moving > 0 {
			t.Errorf("%s: %d units never arrived", name, moving)
		}
		if n > 2 {
			t.Errorf("%s: %d overlapping pairs", name, n)
		}
		if (kind == fmLine || kind == fmStagger) && avg(melee) <= avg(ranged) {
			t.Errorf("%s: melee not in front of ranged", name)
		}
	}
}
