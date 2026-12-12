package main

import (
	"math"
	"strconv"
	"strings"
)

const (
	kingUnitID      = 434
	protoTankUnitID = 90001
	spgUnitID       = 90002
	reconCarUnitID  = 90003
	heavyTankUnitID = 90004
)

func addSpecialUnits() {
	arm := func(m, p float64) [][2]int { return [][2]int{{4, int(m)}, {3, int(p)}, {1, 0}, {8, 0}} }
	GD.Units[kingUnitID] = &UnitData{ID: kingUnitID, Name: "왕", Int: "KINGX", Cat: "other", HP: 75, Spd: 1.38, LOS: 6, Reload: 2,
		Armors: arm(0, 2), Desc: "국왕 수호전 모드의 왕. 죽으면 패배합니다."}
	GD.Units[protoTankUnitID] = &UnitData{ID: protoTankUnitID, Name: "시제 주력 전차", Int: "PROTOTANK", Cat: "other", HP: 900, Atk: 45, Rng: 7, Reload: 2.2, Spd: 1.7, LOS: 9, Acc: 100,
		Attacks: [][2]int{{3, 45}, {21, 30}}, Armors: arm(10, 12), Desc: "현대식 시제 주력 전차. 활강포로 멀리서 쏩니다."}
	GD.Units[spgUnitID] = &UnitData{ID: spgUnitID, Name: "시제 자주포", Int: "PROTOSPG", Cat: "other", HP: 450, Atk: 70, Rng: 11, MinR: 3, Reload: 5, Spd: 1.2, LOS: 8, Blast: 1.5, Acc: 100,
		Attacks: [][2]int{{3, 70}, {21, 70}, {11, 60}}, Armors: arm(4, 6), Desc: "현대식 자주 곡사포. 멀리 있는 건물과 밀집 부대를 포격합니다."}
	GD.Units[reconCarUnitID] = &UnitData{ID: reconCarUnitID, Name: "정찰 장갑차", Int: "RECONCAR", Cat: "other", HP: 350, Atk: 16, Rng: 5, Reload: 0.8, Spd: 2.6, LOS: 11, Acc: 100,
		Attacks: [][2]int{{3, 16}}, Armors: arm(4, 5), Desc: "기관포를 단 빠른 바퀴형 정찰 장갑차"}
	GD.Units[heavyTankUnitID] = &UnitData{ID: heavyTankUnitID, Name: "중돌파 전차", Int: "HEAVYTANK", Cat: "other", HP: 1400, Atk: 60, Rng: 6, Reload: 3, Spd: 1.2, LOS: 8, Acc: 100,
		Attacks: [][2]int{{3, 60}, {21, 45}}, Armors: arm(14, 16), Desc: "두꺼운 장갑으로 방어선을 뚫는 현대식 중전차"}
}

func isSuicide(u *UnitData) bool {
	switch u.Int {
	case "h_powder_sapper", "h_powder_raft", "h_powder_ship", "h_great_powder_ship":
		return true
	}
	return false
}

var resCheats = map[string]struct {
	r   int
	amt float64
}{
	"grant food": {0, 10000},
	"grant wood": {1, 10000}, "grant gold": {2, 10000}, "grant stone": {3, 10000},
}

const titoCheatUnitsHidden = true

func (g *Game) Cheat(pid int, text string) (string, bool) {
	p := g.P[pid]
	t := strings.ToLower(strings.TrimSpace(text))
	if s, ok := g.sfCheat(pid, t); ok {
		return s, true
	}
	if r, ok := resCheats[t]; ok {
		p.Res[r.r] += r.amt
		return resNames[r.r] + " +10000", true
	}
	spawnNear := func(uid int, label string) string {
		x, y := g.cheatSpot(pid)
		e := g.SpawnUnit(pid, uid, x, y)
		if e == nil {
			return ""
		}
		e.CheatUnit = label
		g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 1, Kind: 1})
		return label + " 등장!"
	}
	switch t {
	case "grant all":
		for i := range p.Res {
			p.Res[i] += 100000
		}
		return "모든 자원 +100000", true
	case "reveal map":
		p.RevealAll = !p.RevealAll
		if !p.RevealAll && p.Explored != nil {
			for i := range p.Explored {
				p.Explored[i] = false
			}
		}
		return onOff("지도 밝히기", p.RevealAll), true
	case "lift fog":
		p.NoFog = !p.NoFog
		return onOff("전장의 안개 제거", p.NoFog), true
	case "instant work":
		p.Eco.Instant = !p.Eco.Instant
		return onOff("즉시 건설·채집·생산", p.Eco.Instant), true
	case "무적", "invincible":
		p.Eco.Invincible = !p.Eco.Invincible
		return onOff("무적", p.Eco.Invincible), true
	case "win now":
		g.win(teamOf(p), "치트로 승리했습니다.")
		return "승리!", true
	case "resign":
		g.defeat(p, "항복했습니다.")
		return "항복", true
	case "self destruct":
		g.defeat(p, "스스로 무너졌습니다.")
		return "자폭!", true
	case "clear enemies":
		for _, q := range g.P {
			if p.Enemy(q.ID) && !q.Defeated {
				g.defeat(q, "전멸했습니다.")
			}
		}
		return "모든 적 제거", true
	case "prototype tank", "prototype artillery", "recon car", "heavy tank":

		if titoCheatUnitsHidden {
			return "", false
		}
		switch t {
		case "prototype tank":
			return spawnNear(protoTankUnitID, "시제 주력 전차"), true
		case "prototype artillery":
			return spawnNear(spgUnitID, "시제 자주포"), true
		case "recon car":
			return spawnNear(reconCarUnitID, "정찰 장갑차"), true
		}
		return spawnNear(heavyTankUnitID, "중돌파 전차"), true
	case "age up", "시대 발전":
		if p.Age < 3 {
			p.Techs[ageTechs[p.Age]] = true
			g.setAge(p, p.Age+1)
		}
		return "시대 발전", true
	}
	if strings.HasPrefix(t, "remove player") {
		n, err := strconv.Atoi(strings.TrimSpace(t[len("remove player"):]))
		if err == nil && n >= 1 && n <= len(g.P) && n-1 != pid {
			g.defeat(g.P[n-1], "제거되었습니다.")
			return "플레이어 " + strconv.Itoa(n) + " 제거", true
		}
	}
	return "", false
}

func onOff(name string, on bool) string {
	if on {
		return name + " 켜짐"
	}
	return name + " 꺼짐"
}

func (g *Game) cheatSpot(pid int) (float64, float64) {

	if v := g.cheatView; v != nil && pid == g.Human {
		cx := math.Max(1, math.Min(float64(g.Map.W)-2, v.X))
		cy := math.Max(1, math.Min(float64(g.Map.H)-2, v.Y))
		x, y, _ := g.Map.FreeNear(int(cx), int(cy), false)
		return float64(x) + 0.5, float64(y) + 0.5
	}
	if tc := g.townCenter(pid); tc != nil {
		x, y, _ := g.Map.FreeNear(int(tc.X)+5, int(tc.Y)+5, false)
		return float64(x) + 0.5, float64(y) + 0.5
	}
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == pid {
			x, y, _ := g.Map.FreeNear(int(e.CX())+1, int(e.CY())+1, false)
			return float64(x) + 0.5, float64(y) + 0.5
		}
	}
	return float64(g.Map.W) / 2, float64(g.Map.H) / 2
}

func specialMesh(u *UnitData, civ *CivData, pc RGB, walk, atk float64, fight bool) *Mesh {
	st := styleOf(civ)
	m := NewMesh()
	switch u.Int {
	case "KINGX":
		l := Look{Mount: MHorse, Weapon: WSword, Helm: HelmNone, Cape: true, Scale: 1, Armor: 0.3}
		seat := horseMesh(m, hexc(0xe8e0d0), true, pc, walk, 1)
		humanMesh(m, st, l, pc, seat, humanPose{attack: atk, sit: true, fight: fight})
		m.Begin(3)
		m.SetMat(MatMetal)
		c := seat.Add(v3(0, 0, 0.42))
		m.Frustum(c.X, c.Y, c.Z, 0.045, 0.055, 0.06, 8, hexc(0xf0c840))
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			p := c.Add(v3(math.Cos(a)*0.055, math.Sin(a)*0.055, 0.045))
			m.Cone(p.X, p.Y, p.Z, 0.03, 0.012, 4, hexc(0xf8d850))
		}
	case "PROTOTANK", "PROTOSPG", "RECONCAR", "HEAVYTANK":
		cheatVehicleMesh(m, u.Int, pc, atk)
	case "SHEEP":
		// a captured map animal (updateHerds) keeps the look it had on the map
		sm := natMesh(NSheep, 0)
		if walk != 0 {
			sm.Transform(func(p V3) V3 { return p.Add(v3(0, 0, math.Abs(walk)*0.02)) })
		}
		return sm
	default:
		return nil
	}
	return m
}

// cheatVehicleMesh: 숨겨진 치트 유닛(현대식 시제 차량)의 모양. 차체·궤도(또는 바퀴)·포탑·포신.
func cheatVehicleMesh(m *Mesh, kind string, pc RGB, atk float64) {
	olive, dark := hexc(0x56603a), hexc(0x1c1c1a)
	L, W, H := 0.36, 0.17, 0.12
	switch kind {
	case "HEAVYTANK":
		L, W, H = 0.42, 0.2, 0.14
		olive = hexc(0x4a4f3c)
	case "RECONCAR":
		L, W, H = 0.3, 0.13, 0.1
		olive = hexc(0x8a7c58)
	}
	m.SetMat(MatMetal)
	m.Begin(1)
	if kind == "RECONCAR" {
		for _, x := range []float64{0.2, 0, -0.2} {
			for _, d := range []float64{-1, 1} {
				m.LatheAxis(v3(x, d*W-0.03, 0.06), v3(0, 1, 0), 0.06, [][2]float64{{0, 0.06}, {1, 0.06}}, 10, dark, true)
			}
		}
	} else {
		for _, d := range []float64{-1, 1} {
			m.Box(-L, d*W-0.05, 0.01, L, d*W+0.05, 0.1, dark, dark.Scale(1.2))
		}
	}
	m.Begin(2)
	m.Box(-L+0.02, -W+0.02, 0.08, L-0.02, W-0.02, 0.08+H, olive, olive.Scale(1.1))
	m.Begin(3)
	tz := 0.08 + H
	switch kind {
	case "PROTOSPG":
		m.Box(-L+0.04, -W+0.04, tz, 0.06, W-0.04, tz+0.13, olive.Scale(0.95), olive)
		el := 0.35 + 0.1*atk
		m.Rod(v3(0.04, 0, tz+0.08), v3(0.04+0.5*math.Cos(el), 0, tz+0.08+0.5*math.Sin(el)), 0.03, 0.025, 8, dark)
	case "RECONCAR":
		m.Cylinder(0, 0, tz, 0.06, 0.07, 8, olive.Scale(0.95))
		m.Rod(v3(0.04, 0, tz+0.04), v3(0.3, 0, tz+0.05), 0.015, 0.012, 6, dark)
	default:
		tw := 0.12
		if kind == "HEAVYTANK" {
			tw = 0.15
		}
		m.Box(-0.16, -tw, tz, 0.1, tw, tz+0.09, olive.Scale(0.95), olive)
		m.Rod(v3(0.08, 0, tz+0.05), v3(0.08+L+0.12-0.04*atk, 0, tz+0.055), 0.026, 0.022, 8, dark)
	}
	m.SetMat(MatFlat)
	m.Box(-L+0.02, -0.03, 0.081+H, -L+0.12, 0.03, 0.085+H, pc, pc)
}
