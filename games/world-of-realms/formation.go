package main

import (
	"math"
	"sort"
)

// 대형 이동(네 가지 대형)
//   횡대: 근접 병력이 앞줄, 원거리가 뒷줄, 공성·지원이 맨 뒤
//   엇갈린 대형: 횡대와 같지만 간격이 넓고 줄마다 반 칸씩 엇갈려 범위 공격에 강하다
//   방진: 근접 병력이 바깥을 두르고 원거리·공성·지원을 가운데 둔다
//   측면 대형: 횡대를 좌우 두 무리로 나눠 가운데를 비운다

const (
	fmLine = iota
	fmStagger
	fmBox
	fmFlank
)

var formationNames = []string{"횡대", "엇갈린 대형", "방진", "측면 대형"}
var formationDesc = []string{
	"근접 병력이 앞줄, 원거리 병력이 뒷줄, 공성 무기가 맨 뒤에 서는 기본 대형입니다.",
	"간격을 넓히고 줄마다 엇갈려 서서 투석기 같은 범위 공격의 피해를 줄입니다.",
	"근접 병력이 바깥을 두르고 원거리 병력과 공성 무기를 가운데에서 보호합니다.",
	"병력을 좌우 두 무리로 나눠 적을 양옆에서 감쌉니다.",
}

// unitRole: 0 근접(앞), 1 원거리, 2 공성·성직자·주민 등 지원(뒤·가운데)
func unitRole(e *Ent) int {
	switch e.U.Cat {
	case "siege", "monk", "villager", "other":
		return 2
	case "archer", "gunner", "horsearcher":
		return 1
	}
	if e.IsMonk() || e.IsVillager() {
		return 2
	}
	if e.St.Rng >= 2 {
		return 1
	}
	return 0
}

// formationSlots: 목표점(tx,ty)에서 dir 방향을 바라보는 대형 자리. 돌려주는 순서는 units 순서와 같다.
func formationSlots(units []*Ent, tx, ty, dirx, diry float64, kind int) []fpt {
	n := len(units)
	out := make([]fpt, n)
	if n == 0 {
		return out
	}
	l := math.Hypot(dirx, diry)
	if l < 1e-6 {
		dirx, diry, l = 1, 1, math.Sqrt2
	}
	fx, fy := dirx/l, diry/l // 앞
	rx, ry := -fy, fx        // 오른쪽
	world := func(right, fwd float64) fpt { return fpt{tx + rx*right + fx*fwd, ty + ry*right + fy*fwd} }
	maxR := 0.2
	for _, e := range units {
		maxR = math.Max(maxR, unitRadius(e))
	}
	sp := maxR*2 + 0.3
	if kind == fmStagger {
		sp *= 1.9
	}
	defer placeFront57(units, out, fx, fy, sp)
	// 역할별 무리
	var roles [3][]int
	for i, e := range units {
		r := unitRole(e)
		roles[r] = append(roles[r], i)
	}
	// 같은 무리 안에서는 지금 오른쪽에 있는 유닛이 오른쪽 자리로(서로 엇갈려 지나가지 않게)
	proj := func(i int) float64 { return units[i].X*rx + units[i].Y*ry }
	for r := range roles {
		sort.Slice(roles[r], func(a, b int) bool { return proj(roles[r][a]) < proj(roles[r][b]) })
	}
	width := int(math.Max(4, math.Ceil(math.Sqrt(float64(n))*1.6)))
	switch kind {
	case fmBox:
		inner := append(append([]int{}, roles[1]...), roles[2]...)
		// 가운데 네모(원거리·지원)
		ic := int(math.Max(1, math.Ceil(math.Sqrt(float64(len(inner))))))
		for k, i := range inner {
			c, rw := k%ic, k/ic
			rows := (len(inner) + ic - 1) / ic
			out[i] = world((float64(c)-float64(ic-1)/2)*sp, (float64(rows-1)/2-float64(rw))*sp)
		}
		// 바깥 고리(근접): 안쪽 네모를 둘러싼 둘레에 고르게
		half := (float64(ic)/2 + 0.8) * sp
		if len(inner) == 0 {
			half = math.Max(sp, math.Sqrt(float64(len(roles[0])))*sp/2)
		}
		perim := 8 * half
		m := len(roles[0])
		for k, i := range roles[0] {
			t := (float64(k) + 0.5) / float64(m) * perim
			var a, b float64
			switch {
			case t < 2*half: // 앞변(왼→오)
				a, b = -half+t, half
			case t < 4*half: // 오른변(앞→뒤)
				a, b = half, half-(t-2*half)
			case t < 6*half: // 뒷변(오→왼)
				a, b = half-(t-4*half), -half
			default: // 왼변(뒤→앞)
				a, b = -half, -half+(t-6*half)
			}
			out[i] = world(a, b)
		}
		// 둘레 자리도 오른쪽 순서로 다시 짝지어 엇갈림을 줄인다
		reassign(units, roles[0], out, rx, ry)
		return out
	}
	// 횡대·엇갈린 대형·측면 대형: 역할 순서대로 줄을 쌓는다(앞줄이 fwd=0)
	row := 0
	for r := 0; r < 3; r++ {
		list := roles[r]
		for s := 0; s < len(list); s += width {
			e := s + width
			if e > len(list) {
				e = len(list)
			}
			cnt := e - s
			for k := 0; k < cnt; k++ {
				right := (float64(k) - float64(cnt-1)/2) * sp
				if kind == fmStagger && row%2 == 1 {
					right += sp / 2
				}
				if kind == fmFlank {
					// 가운데를 비우고 좌우로 벌린다
					gap := math.Max(3, float64(width)*sp*0.35)
					if right < 0 || right == 0 && k%2 == 0 {
						right -= gap
					} else {
						right += gap
					}
				}
				out[list[s+k]] = world(right, -float64(row)*sp)
			}
			row++
		}
	}
	return out
}

// reassign: 정해진 자리 묶음 안에서 오른쪽 순서가 같도록 다시 짝짓는다.
func reassign(units []*Ent, idx []int, out []fpt, rx, ry float64) {
	if len(idx) < 2 {
		return
	}
	pts := make([]fpt, len(idx))
	for k, i := range idx {
		pts[k] = out[i]
	}
	sort.Slice(pts, func(a, b int) bool { return pts[a].X*rx+pts[a].Y*ry < pts[b].X*rx+pts[b].Y*ry })
	// idx는 이미 오른쪽 순서로 정렬되어 있다
	for k, i := range idx {
		out[i] = pts[k]
	}
}

// CmdFormationMove: 여러 유닛을 대형으로 옮긴다(가장 느린 유닛의 속도에 맞춰 함께 걷는다).
func (g *Game) CmdFormationMove(units []*Ent, tx, ty float64, kind int) {
	if len(units) == 0 {
		return
	}
	var cx, cy float64
	minSpd := math.Inf(1)
	for _, e := range units {
		cx += e.X
		cy += e.Y
		minSpd = math.Min(minSpd, e.St.Spd)
	}
	cx /= float64(len(units))
	cy /= float64(len(units))
	slots := formationSlots(units, tx, ty, tx-cx, ty-cy, kind)
	for i, e := range units {
		p := slots[i]
		if !g.Map.Passable(int(p.X), int(p.Y), e.IsShip()) {
			x, y, ok := g.Map.FreeNear(int(p.X), int(p.Y), e.IsShip())
			if ok {
				p = fpt{float64(x) + 0.5, float64(y) + 0.5}
			} else {
				p = fpt{tx, ty}
			}
		}
		g.CmdMove(e, p.X, p.Y)
		if len(units) > 1 {
			e.FormSpd = minSpd
		}
	}
}
