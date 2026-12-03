package main

import (
	"math"
	"strconv"
	"strings"
)

const (
	kingUnitID     = 434
	testCarUnitID  = 90001
	saboteurUnitID = 90002
	runnerUnitID   = 90003
	arenaUnitID    = 90004
)

func addSpecialUnits() {
	arm := func(m, p float64) [][2]int { return [][2]int{{4, int(m)}, {3, int(p)}, {1, 0}, {8, 0}} }
	GD.Units[kingUnitID] = &UnitData{ID: kingUnitID, Name: "왕", Int: "KINGX", Cat: "other", HP: 75, Spd: 1.38, LOS: 6, Reload: 2,
		Armors: arm(0, 2), Desc: "왕 시해 모드의 왕. 죽으면 패배합니다."}
	GD.Units[testCarUnitID] = &UnitData{ID: testCarUnitID, Name: "시험 전차", Int: "TESTCAR", Cat: "other", HP: 600, Atk: 18, Rng: 7, Reload: 0.6, Spd: 3.0, LOS: 9, Acc: 100,
		Attacks: [][2]int{{3, 18}, {21, 10}}, Armors: arm(8, 8), Desc: "시험용 고속 전차"}
	GD.Units[saboteurUnitID] = &UnitData{ID: saboteurUnitID, Name: "폭파 공작원", Int: "SABOTEUR", Cat: "other", HP: 200, Atk: 1000, Rng: 0, Reload: 1, Spd: 1.5, LOS: 6, Blast: 4,
		Attacks: [][2]int{{4, 1000}, {21, 1000}, {11, 1000}}, Armors: arm(0, 2), Desc: "건물 폭파 전문 공작원"}
	GD.Units[runnerUnitID] = &UnitData{ID: runnerUnitID, Name: "야전 전령", Int: "RUNNER", Cat: "other", HP: 200, Atk: 20, Reload: 1.2, Spd: 2.0, LOS: 6,
		Attacks: [][2]int{{4, 20}}, Armors: arm(2, 2), Desc: "빠른 야전 전령"}
	GD.Units[arenaUnitID] = &UnitData{ID: arenaUnitID, Name: "투기장 용사", Int: "CHAMPION", Cat: "other", HP: 500, Atk: 40, Reload: 1.5, Spd: 2.2, LOS: 7,
		Attacks: [][2]int{{4, 40}, {21, 20}}, Armors: arm(5, 5), Desc: "투기장 최강의 용사"}
}

func isSuicide(u *UnitData) bool {
	switch u.Int {
	case "SABOTEUR", "h_powder_sapper", "h_powder_raft", "h_powder_ship", "h_great_powder_ship":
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
	case "test chariot", "demolition crew", "field runner", "arena champion":

		if titoCheatUnitsHidden {
			return "", false
		}
		switch t {
		case "test chariot":
			return spawnNear(testCarUnitID, "시험 전차"), true
		case "demolition crew":
			return spawnNear(saboteurUnitID, "폭파 공작원"), true
		case "field runner":
			return spawnNear(runnerUnitID, "야전 전령"), true
		}
		return spawnNear(arenaUnitID, "투기장 용사"), true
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
	case "TESTCAR":
		m.SetMat(MatMetal)
		red := hexc(0xc02020)
		m.Begin(1)
		for _, w := range [][2]float64{{0.22, 0.14}, {0.22, -0.14}, {-0.2, 0.14}, {-0.2, -0.14}} {
			m.LatheAxis(v3(w[0], w[1]-0.03, 0.07), v3(0, 1, 0), 0.06, [][2]float64{{0, 0.07}, {1, 0.07}}, 10, hexc(0x1a1a1a), true)
		}
		m.Begin(2)
		m.Box(-0.34, -0.14, 0.06, 0.36, 0.14, 0.17, red, red.Scale(1.1))
		m.Box(-0.08, -0.12, 0.17, 0.12, 0.12, 0.24, red.Scale(0.95), red)
		m.Begin(3)
		m.SetMat(MatFlat)
		m.Box(-0.34, -0.03, 0.171, 0.36, 0.03, 0.175, hexc(0xf8f8f8), hexc(0xf8f8f8))
		m.Face(hexc(0x9ac0e0), v3(0.12, -0.12, 0.24), v3(0.12, 0.12, 0.24), v3(0.18, 0.12, 0.18), v3(0.18, -0.12, 0.18))
		m.SetMat(MatMetal)
		m.Rod(v3(-0.05, 0, 0.24), v3(0.35, 0, 0.3), 0.02, 0.015, 6, hexc(0x404040))
		if atk > 0.4 {
			m.Glow(hexc(0xffd040), v3(0.36, -0.03, 0.3), v3(0.36, 0.03, 0.3), v3(0.44, 0, 0.31))
		}
	case "SHEEP":
		sm := natMesh(NSheep, 0)
		if walk != 0 {
			sm.Transform(func(p V3) V3 { return p.Add(v3(0, 0, math.Abs(walk)*0.02)) })
		}
		return sm
	case "SABOTEUR":
		l := Look{Weapon: WNone, Helm: HelmCap, Scale: 1}
		humanMesh(m, st, l, hexc(0x2a2a2a), v3(0, 0, 0), humanPose{walk: walk, attack: atk, fight: fight})
		m.Begin(3)
		m.SetMat(MatPlank)
		m.Cylinder(0.12, -0.05, 0.25, 0.16, 0.07, 8, hexc(0x6a4a2a))
		m.SetMat(MatFlat)
		m.Glow(hexc(0xffa020), v3(0.12, -0.05, 0.41), v3(0.14, -0.05, 0.41), v3(0.13, -0.05, 0.47))
	case "RUNNER", "CHAMPION":
		s := 1.0
		fur := hexc(0x7a5030)
		if u.Int == "CHAMPION" {
			s, fur = 1.3, hexc(0x5a3a22)
		}
		m.SetMat(MatFur)
		qs := walk * 0.1 * s
		for _, d := range []float64{-1, 1} {
			m.Begin(1)
			m.Rod(v3(0, d*0.06*s, 0.18*s), v3(qs*d, d*0.07*s, 0), 0.035*s, 0.03*s, 5, fur)
		}
		m.Begin(2)
		m.Ellipsoid(v3(-0.03*s, 0, 0.2*s), v3(0.02*s, 0, 0.36*s), 0.1*s, 8, fur)
		m.Sphere(0.03*s, 0, 0.46*s, 0.075*s, 8, fur)
		m.SetMat(MatFlat)
		m.Sphere(0.08*s, 0, 0.44*s, 0.04*s, 6, hexc(0xd8b090))
		for _, d := range []float64{-1, 1} {
			m.Begin(2)
			m.SetMat(MatFur)
			h := v3(0.12*s+atk*0.08*s, d*0.13*s, 0.2*s+atk*0.25*s)
			m.Rod(v3(0, d*0.09*s, 0.34*s), h, 0.03*s, 0.025*s, 5, fur)
			if u.Int == "CHAMPION" && d > 0 {
				m.SetMat(MatPlank)
				m.Rod(h, h.Add(v3(0.08*s, 0, 0.25*s)), 0.02*s, 0.04*s, 5, hexc(0x6a4a2a))
			}
		}
		m.Begin(0)
		m.SetMat(MatFur)
		m.Rod(v3(-0.1*s, 0, 0.2*s), v3(-0.28*s, 0, 0.35*s), 0.015*s, 0.01*s, 4, fur)
		if u.Int == "CHAMPION" {
			m.SetMat(MatCloth)
			m.Face(pc, v3(-0.06*s, 0.08*s, 0.4*s), v3(-0.06*s, -0.08*s, 0.4*s), v3(-0.15*s, -0.12*s, 0.15*s), v3(-0.15*s, 0.12*s, 0.15*s))
		}
	default:
		return nil
	}
	return m
}
