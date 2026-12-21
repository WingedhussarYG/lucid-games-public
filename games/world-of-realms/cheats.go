package main

import (
	"math"
	"strconv"
	"strings"
)

// 예비대와 연습 경기 명령. 채팅창(Enter)에 입력한다.

const (
	kingUnitID      = 434
	lineTankID      = 90001
	breachTankID    = 90002
	scoutCarrierID  = 90003
	gunshipID       = 90004
	patrolCarrierID = 90005
)

// addSpecialUnits는 자료에 없는 왕과 치트 유닛을 만든다.
func addSpecialUnits() {
	arm := func(m, p float64) [][2]int { return [][2]int{{4, int(m)}, {3, int(p)}, {1, 0}, {8, 0}} }
	GD.Units[kingUnitID] = &UnitData{ID: kingUnitID, Name: "왕", Int: "KINGX", Cat: "other", HP: 75, Spd: 1.38, LOS: 6, Reload: 2,
		Armors: arm(0, 2), Desc: "왕 시해 모드의 왕. 죽으면 패배합니다."}
	addReserveUnits()
}

func isSuicide(u *UnitData) bool {
	switch u.Int {
	case "powder_sapper", "powder_raft", "powder_ship", "great_powder_ship":
		return true
	}
	return false
}

var resCheats = map[string]struct {
	r   int
	amt float64
}{
	"stock food": {0, 10000}, "stock grain": {0, 10000},
	"stock wood": {1, 10000}, "stock gold": {2, 10000}, "stock stone": {3, 10000},
}

// cheatHelp: 도움말에 싣는 치트 목록. 설명은 아래 Cheat 처리기가 실제로 하는 일이다(코드가 바뀌면 함께 고친다).
// 유닛 소환 코드는 예비대 목록(reserveUnits)에서 만든다.
var cheatHelp = []struct{ Code, Desc string }{
	{"stock food / stock grain", "식량 +10000 (전술 전투: 보급 물자)"},
	{"stock wood", "나무 +10000"},
	{"stock gold", "금 +10000 (전술 전투: 전략 물자)"},
	{"stock stone", "석재 +10000 (전술 전투: 지휘력)"},
	{"stock all", "모든 자원 +100000"},
	{"survey land", "지도 전체를 밝힙니다(다시 입력하면 끄고 탐색 기록도 지웁니다)"},
	{"clear mist", "전장의 안개를 없앱니다(켜기/끄기)"},
	{"swift work", "건설·채집·생산·연구가 거의 즉시 끝납니다. 전술 전투에서는 분대 생산·기술 단계·전진기지(켜기/끄기)"},
	{"invincible / 무적", "내 유닛과 건물이 피해를 받지 않습니다(켜기/끄기)"},
	{"age up / 시대 발전", "다음 시대로 바로 넘어갑니다(전술 전투: 다음 기술 단계)"},
	{"claim victory", "내 편이 즉시 승리합니다"},
	{"resign", "항복하여 패배합니다"},
	{"stand down", "스스로 무너져 패배합니다(항복과 같음)"},
	{"end opposition", "모든 적 플레이어를 패배시킵니다"},
	{"remove player N", "N번 플레이어를 패배시킵니다(자신은 안 됨)"},
}

// cheatHelpLines: 도움말의 치트 줄(고른 언어로). 코드는 입력하는 그대로 둔다.
// '무적'·'시대 발전'은 한국어로 입력하는 코드이므로 다른 언어에서는 영어 코드만 보인다.
func cheatHelpLines() []string {
	out := []string{T("[치트] Enter로 채팅창을 열고 입력합니다. 대소문자는 가리지 않습니다.")}
	for _, c := range cheatHelp {
		code := c.Code
		if curLang != "ko" {
			code = strings.TrimSuffix(strings.TrimSuffix(code, " / 무적"), " / 시대 발전")
		}
		out = append(out, code+" — "+T(c.Desc))
	}
	if theApp != nil && theApp.game != nil && theApp.game.S.Ancient {
		return append(out, T(ancientReserveMessage))
	}
	for _, r := range reserveUnits {
		out = append(out, r.code+" — "+Tf("%s 1대를 내 기지 옆에 불러옵니다", r.name))
	}
	return out
}

// helpText: 도움말 화면의 모든 줄(조작·규칙 설명과 치트 목록).
func helpText() []string {
	return append(append([]string(nil), helpLines...), cheatHelpLines()...)
}

// Cheat는 채팅 문자열을 치트로 처리한다. 치트가 아니면 false.
func (g *Game) Cheat(pid int, text string) (string, bool) {
	p := g.P[pid]
	t := strings.ToLower(strings.TrimSpace(text))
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
	if uid, ok := reserveCodes[t]; ok {
		if p.Civ.ancientArms() {
			return T(ancientReserveMessage), true
		}
		return spawnNear(uid, GD.Units[uid].Name), true
	}
	switch t {
	case "stock all":
		for i := range p.Res {
			p.Res[i] += 100000
		}
		return "모든 자원 +100000", true
	case "survey land":
		p.RevealAll = !p.RevealAll
		g.fast.sight++
		if !p.RevealAll && p.Explored != nil {
			for i := range p.Explored {
				p.Explored[i] = false
			}
		}
		return onOff("지도 밝히기", p.RevealAll), true
	case "clear mist":
		p.NoFog = !p.NoFog
		return onOff("전장의 안개 제거", p.NoFog), true
	case "swift work":
		p.Eco.Instant = !p.Eco.Instant
		return onOff("즉시 건설·채집·생산", p.Eco.Instant), true
	case "무적", "invincible":
		p.Eco.Invincible = !p.Eco.Invincible
		return onOff("무적", p.Eco.Invincible), true
	case "claim victory":
		g.win(teamOf(p), "치트로 승리했습니다.")
		return "승리!", true
	case "resign":
		g.defeat(p, "항복했습니다.")
		return "항복", true
	case "stand down":
		g.defeat(p, "스스로 무너졌습니다.")
		return "자폭!", true
	case "end opposition":
		for _, q := range g.P {
			if p.Enemy(q.ID) && !q.Defeated {
				g.defeat(q, "적 세력 해산")
			}
		}
		return "모든 적 제거", true
	case "age up", "시대 발전":
		if p.Age < 3 {
			p.Techs[ageTechs[p.Age]] = true
			g.setAge(p, p.Age+1)
			if g.Tac != nil && p.Civ.ancientArms() {
				g.tacSyncLines(p)
			}
		}
		return "시대 발전", true
	}
	if strings.HasPrefix(t, "remove player ") {
		n, err := strconv.Atoi(strings.TrimSpace(t[len("remove player "):]))
		if err == nil && n >= 1 && n <= len(g.P) && n-1 != pid {
			g.defeat(g.P[n-1], "치트로 제거됨")
			return Tf("플레이어 %d 제거", n), true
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
	if tc := g.townCenter(pid); tc != nil {
		x, y, _ := g.Map.FreeNear(int(tc.X)+5, int(tc.Y)+5, false)
		return float64(x) + 0.5, float64(y) + 0.5
	}
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == pid {
			x, y, _ := g.Map.FreeNear(int(e.CX())+1, int(e.CY())+1, false)
			return float64(x) + 0.5, float64(y) + 0.5
		}
	}
	return float64(g.Map.W) / 2, float64(g.Map.H) / 2
}

// ---- 특수 유닛 모형 ----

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
	case "SHEEP":
		sm := natMesh(NSheep, 0)
		if walk != 0 {
			sm.Transform(func(p V3) V3 { return p.Add(v3(0, 0, math.Abs(walk)*0.02)) })
		}
		return sm
	default:
		return reserveMesh(u, st, pc, walk, atk, fight)
	}
	return m
}
