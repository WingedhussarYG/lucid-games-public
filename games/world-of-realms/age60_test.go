package main

import (
	"math"
	"os"
	"sort"
	"testing"
)

// meshArea60: 땅 위에 선 면의 겉넓이(바닥 장식·깃발 제외). 시대 변화량의 잣대
func meshArea60(m *Mesh) float64 {
	a := 0.0
	for _, pt := range m.Parts {
		if pt.Layer == 5 {
			continue
		}
		for _, f := range pt.F {
			top := 0.0
			for _, q := range f.P {
				top = math.Max(top, q.Z)
			}
			if top < .06 || len(f.P) < 3 {
				continue
			}
			for i := 1; i+1 < len(f.P); i++ {
				u, v := f.P[i].Sub(f.P[0]), f.P[i+1].Sub(f.P[0])
				cx, cy, cz := u.Y*v.Z-u.Z*v.Y, u.Z*v.X-u.X*v.Z, u.X*v.Y-u.Y*v.X
				a += math.Sqrt(cx*cx+cy*cy+cz*cz) / 2
			}
		}
	}
	return a
}

// 시대 변화량: 통치 개혁기 건물의 겉넓이가 개척기의 1.5배 이상이어야 한다(견본 건축을 쓰는 모든 문명)
func TestAgeChange60(t *testing.T) {
	type row struct {
		civ string
		k   BKind
		r   float64
	}
	var rows []row
	for _, c := range GD.Civs {
		for _, k := range []BKind{BTownCenter, BHouse, BBarracks, BArchery, BStable, BBlacksmith, BMarket, BMonastery} {
			a0 := meshArea60(buildingMeshV(k, c, playerColors[0], 0, 0))
			a3 := meshArea60(buildingMeshV(k, c, playerColors[0], 3, 0))
			if a0 <= 0 {
				continue
			}
			rows = append(rows, row{c.Key, k, a3 / a0})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].r < rows[j].r })
	if os.Getenv("AGE60_PRINT") != "" {
		for i, r := range rows {
			if i < 40 {
				t.Logf("%-12s %-10s %.2f", r.civ, r.k.Name(), r.r)
			}
		}
	}
	if rows[0].r < 1.5 {
		t.Errorf("시대 변화량 최소 %.2f (%s %s) — 1.5 이상이어야 함", rows[0].r, rows[0].civ, rows[0].k.Name())
	}
}

// 대기념물 80종: 모두 세밀화 모형(또는 새 조리법)을 쓰고, 면 수가 굽기 부담 한도 안이다
func TestWonderFine60(t *testing.T) {
	for _, c := range GD.Civs {
		if wonderFine60[c.Key] == nil && c.Wonder.Recipe != "tupinamba60" {
			t.Errorf("%s: 세밀화한 대기념물 없음(%s)", c.Key, c.Wonder.Name)
		}
		m := NewMesh()
		wonderMesh(m, c, playerColors[0])
		n := 0
		for _, p := range m.Parts {
			n += len(p.F)
			for _, f := range p.F {
				for _, q := range f.P {
					if math.IsNaN(q.X+q.Y+q.Z) || q.X < -.3 || q.X > 5.3 || q.Y < -.3 || q.Y > 5.3 || q.Z < -.3 || q.Z > 6 { // 천문대 육분의 도랑처럼 땅 밑으로 조금 파인 것은 허용
						t.Fatalf("%s: 대기념물 꼭짓점이 터 밖 %v", c.Key, q)
					}
				}
			}
		}
		if n < 1000 || n > 7000 {
			t.Errorf("%s: 대기념물 면 수 %d(1000~7000)", c.Key, n)
		}
	}
}
