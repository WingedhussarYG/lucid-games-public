package main

import (
	"math"
	"sort"
)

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
	fx, fy := dirx/l, diry/l
	rx, ry := -fy, fx
	world := func(right, fwd float64) fpt { return fpt{tx + rx*right + fx*fwd, ty + ry*right + fy*fwd} }
	maxR := 0.2
	for _, e := range units {
		maxR = math.Max(maxR, unitRadius(e))
	}
	sp := maxR*2 + 0.3
	if kind == fmStagger {
		sp *= 1.9
	}

	var roles [3][]int
	for i, e := range units {
		r := unitRole(e)
		roles[r] = append(roles[r], i)
	}

	proj := func(i int) float64 { return units[i].X*rx + units[i].Y*ry }
	for r := range roles {
		sort.Slice(roles[r], func(a, b int) bool { return proj(roles[r][a]) < proj(roles[r][b]) })
	}
	width := int(math.Max(4, math.Ceil(math.Sqrt(float64(n))*1.6)))
	switch kind {
	case fmBox:
		inner := append(append([]int{}, roles[1]...), roles[2]...)

		ic := int(math.Max(1, math.Ceil(math.Sqrt(float64(len(inner))))))
		for k, i := range inner {
			c, rw := k%ic, k/ic
			rows := (len(inner) + ic - 1) / ic
			out[i] = world((float64(c)-float64(ic-1)/2)*sp, (float64(rows-1)/2-float64(rw))*sp)
		}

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
			case t < 2*half:
				a, b = -half+t, half
			case t < 4*half:
				a, b = half, half-(t-2*half)
			case t < 6*half:
				a, b = half-(t-4*half), -half
			default:
				a, b = -half, -half+(t-6*half)
			}
			out[i] = world(a, b)
		}

		reassign(units, roles[0], out, rx, ry)
		return out
	}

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

func reassign(units []*Ent, idx []int, out []fpt, rx, ry float64) {
	if len(idx) < 2 {
		return
	}
	pts := make([]fpt, len(idx))
	for k, i := range idx {
		pts[k] = out[i]
	}
	sort.Slice(pts, func(a, b int) bool { return pts[a].X*rx+pts[a].Y*ry < pts[b].X*rx+pts[b].Y*ry })

	for k, i := range idx {
		out[i] = pts[k]
	}
}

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
		p := g.g8FormSlot(e, slots[i], tx, ty)
		g.CmdMove(e, p.X, p.Y)
		if len(units) > 1 {
			e.FormSpd = minSpd
		}
	}
}
