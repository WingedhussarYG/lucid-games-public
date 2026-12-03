package main

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

func campaignStartYear(c Camp) int {
	re := regexp.MustCompile(`[0-9]+(세기)?`)
	for _, s := range []string{c.Era, c.Ms[0].Year} {
		if v := re.FindString(s); v != "" {
			n, _ := strconv.Atoi(strings.TrimSuffix(v, "세기"))
			if strings.HasSuffix(v, "세기") {
				// '9세기 전반'을 9년으로 읽으면 목록 맨 위에 올라간다. 세기는 그 세기의 첫해로 본다.
				n = (n - 1) * 100
				if strings.Contains(s, "후반") {
					n += 50
				}
			}
			if strings.Contains(s, "기원전") || strings.Contains(s, "BCE") || strings.Contains(s, "BC") {
				n = -n
			}
			return n
		}
	}
	return 99999
}

func (h *HUD) switchSandboxFaction() {
	g := h.g
	if !g.S.Sandbox || len(g.P) < 2 {
		return
	}
	for _, e := range g.Ents {
		e.Sel = false
	}
	h.sel = nil
	h.groups = [10][]int{}
	h.page = 0
	h.placing = -1
	h.cmdMode = 0
	g.Human = (g.Human + 1) % len(g.P)
	g.msg(Tf("지휘 진영: %s", g.P[g.Human].Name), g.P[g.Human].Color)
	// 시점을 강제로 옮기지 않아 같은 전장에서 양쪽의 명령을 비교할 수 있다.
}

func addRevisionUnits() {
	if u := GD.Units[1105]; u != nil {
		// 사용자가 지정한 보병 수송·이속 증가 규칙은 169123 이전 규칙이다.
		u.HP, u.Spd = 220, 0.8
		u.Desc = "공격하지 않는 공성 망루차. 보병 10기 수송, 탑승 1기마다 이동 속도 +0.05. 성벽을 오른쪽 클릭하면 반대편으로 하차합니다. 성문과 다른 건물은 넘을 수 없습니다."
	}
	unitKeys["assaulttower"] = 1105
	// 청동기 전차 궁병: 농경 정착기의 말 궁병 대체 유닛으로 잘못 열려 있던 시점을 바로잡는다.
	for i := range genericLines {
		if genericLines[i].Key == "chariotarcher" {
			genericLines[i].Ages = []int{2}
		}
	}
	if u := GD.Units[aChariotArcher]; u != nil {
		u.HP = 70
		u.Atk = 4
		u.Rng = 7
		u.Reload = 1.5
		u.Spd = 1.66
		u.MA, u.PA, u.Time, u.LOS = 0, 0, 40, 9
		u.Armors = [][2]int{{4, 0}, {3, 0}, {15, 0}, {28, 0}, {25, 0}}
		u.Cost = Cost{F: 40, W: 70}
		u.Attacks = [][2]int{{3, 4}, {25, 8}}
	}
}
func isSiegeTower(e *Ent) bool        { return e != nil && e.T == EUnit && e.U != nil && e.U.ID == 1105 }
func isCompositeBow(u *UnitData) bool { return u.ID == 1800 || u.ID == 1802 }
func straightArcher(u *UnitData) bool {
	return isCompositeBow(u) || u.ID == singiID || u.ID == singiEID
}

// 성벽 하나만 넘는다. 도착 칸을 FreeNear로 찾으면 다른 건물까지 뛰어넘을 수 있으므로
// 성벽 바로 건너의 세 칸만 조사하고, 막혀 있으면 탑 안에 남긴다.
func (g *Game) CmdCrossWall(tower, wall *Ent) bool {
	if !isSiegeTower(tower) || len(tower.Inside) == 0 || wall == nil || wall.T != EBuilding || wall.Dead || !wall.Built || (wall.BK != BWall && wall.BK != BPalisade) {
		return false
	}
	tower.Ord, tower.Tgt, tower.Path = OUnload, wall.ID, nil
	tower.chaseID = 0
	return true
}
func (g *Game) crossWallStep(tower *Ent, dt float64) {
	wall := g.E(tower.Tgt)
	if wall == nil || wall.T != EBuilding || (wall.BK != BWall && wall.BK != BPalisade) {
		tower.Ord = OIdle
		return
	}
	if edgeDist(tower, wall) > 0.75 {
		g.chase(tower, wall, dt)
		return
	}
	dx, dy := wall.CX()-tower.X, wall.CY()-tower.Y
	sx, sy := 0, 0
	if math.Abs(dx) >= math.Abs(dy) {
		if dx > 0 {
			sx = 1
		} else {
			sx = -1
		}
	} else {
		if dy > 0 {
			sy = 1
		} else {
			sy = -1
		}
	}
	x, y := int(wall.X)+sx, int(wall.Y)+sy
	remain := []int{}
	slots := []Pt{}
	for _, side := range []int{0, -1, 1} {
		tx, ty := x+sy*side, y+sx*side
		// 옆 칸도 실제 성벽을 넘어야 한다. 다른 건물을 가로지르지 않는다.
		if side != 0 {
			bx, by := int(wall.X)+sy*side, int(wall.Y)+sx*side
			if !g.Map.In(bx, by) {
				continue
			}
			b := g.byID[int(g.Map.Occ[g.Map.I(bx, by)])]
			if b == nil || b.T != EBuilding || (b.BK != BWall && b.BK != BPalisade) {
				continue
			}
		}
		if !g.Map.In(tx, ty) || !g.Map.Passable(tx, ty, false) || g.Map.Occ[g.Map.I(tx, ty)] != 0 {
			continue
		}
		slots = append(slots, Pt{tx, ty})
	}
	for i, id := range tower.Inside {
		u := g.E(id)
		if u == nil {
			continue
		}
		if len(slots) == 0 {
			remain = append(remain, id)
			continue
		}
		p := slots[i%len(slots)]
		u.In = 0
		u.X = float64(p.X) + 0.3 + 0.15*float64(i%3)
		u.Y = float64(p.Y) + 0.3 + 0.15*float64((i/3)%3)
		u.Ord, u.Tgt, u.Path = OIdle, 0, nil
	}
	tower.Inside = remain
	tower.Ord = OIdle
	tower.Path = nil
}
