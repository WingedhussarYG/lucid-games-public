package main

import "math"

// 지휘관의 지휘 효과(일반 게임 전용, 캠페인·전술 전투 제외).
// 문명마다 지휘관 한 명(생산 건물은 판마다 다름), 배 지휘관이 있는 문명은 한 명 더. 지휘관이 살아 있고 밖에 나와 있으면
// 그 주인의 군사 유닛(지휘관 자신 제외)에 문명별 효과 하나가 붙는다: 반경 commandAuraRadius 칸 안은 강하게, 맵 전체는 약하게.
// 지상 지휘관은 배가 아닌 군사 유닛에, 배 지휘관은 배에 준다. 지휘관이 쓰러지면 효과가 사라지고
// commandLossTime 초 동안 그 주인의 군사 유닛 공격력이 commandLossPenalty 만큼 준다.
// 상태는 매 틱 유닛 목록에서 다시 계산한다(저장 파일에 새 값 없음, 전사 벌칙 시각만 저장하지 않는다).

type auraKind int

const (
	auraAttack auraKind = iota // 공격력
	auraGuard                  // 받는 피해 감소
	auraMarch                  // 이동 속도
	auraDrums                  // 공격 속도
	auraSupply                 // 체력 회복
	numAuraKinds
)

const (
	commandAuraRadius  = 8.0
	commandAuraNear    = .10  // 반경 안: 공격력·받는 피해·이동 속도·공격 속도
	commandAuraFar     = .03  // 맵 전체
	commandRegenNear   = .006 // 반경 안: 초당 최대 체력 비율
	commandRegenFar    = .002 // 맵 전체
	commandLossPenalty = .10  // 지휘관 전사: 공격력 감소
	commandLossTime    = 20.0 // 초
)

// auraNames: 효과 이름. auraLand·auraSea: 설명(지상 지휘관·배 지휘관).
var auraNames = [numAuraKinds]string{"돌격 명령", "철벽 지휘", "신속 행군", "북소리 독전", "군수와 치료"}
var auraLand = [numAuraKinds]string{
	"반경 8칸 안 아군 군사 유닛 공격력 +10%, 맵 전체 +3%",
	"반경 8칸 안 아군 군사 유닛이 받는 피해 -10%, 맵 전체 -3%",
	"반경 8칸 안 아군 군사 유닛 이동 속도 +10%, 맵 전체 +3%",
	"반경 8칸 안 아군 군사 유닛 공격 속도 +10%, 맵 전체 +3%",
	"반경 8칸 안 아군 군사 유닛이 초당 최대 체력의 0.6% 회복, 맵 전체 0.2%",
}
var auraSea = [numAuraKinds]string{
	"반경 8칸 안 아군 배 공격력 +10%, 맵 전체 +3%",
	"반경 8칸 안 아군 배가 받는 피해 -10%, 맵 전체 -3%",
	"반경 8칸 안 아군 배 이동 속도 +10%, 맵 전체 +3%",
	"반경 8칸 안 아군 배 공격 속도 +10%, 맵 전체 +3%",
	"반경 8칸 안 아군 배가 초당 최대 체력의 0.6% 회복, 맵 전체 0.2%",
}

const commandLossText = "지휘관이 쓰러지면 효과가 사라지고 20초 동안 아군 군사 유닛 공격력 -10%."

// commandAura: 한 주인의 지휘관 하나(지상 또는 배).
type commandAura struct {
	ID   int
	X, Y float64
}

// commandAuraActive: 지휘 효과를 쓰는 게임인가(일반 게임만).
func (g *Game) commandAuraActive() bool {
	return g != nil && g.Tac == nil && g.S.Campaign == nil
}

// updateCommandAura: 틱마다 주인별 지휘관 위치를 다시 찾는다(유닛 목록 한 번 훑기).
func (g *Game) updateCommandAura() {
	if len(g.cmdLand) != len(g.P) {
		g.cmdLand, g.cmdSea, g.cmdLossUntil = make([]commandAura, len(g.P)), make([]commandAura, len(g.P)), make([]float64, len(g.P))
	}
	for i := range g.P {
		g.cmdLand[i], g.cmdSea[i] = commandAura{}, commandAura{}
	}
	if !g.commandAuraActive() {
		return
	}
	for _, e := range g.Ents {
		if e.T != EUnit || e.U == nil || e.Dead || e.HP <= 0 || e.In != 0 || e.Owner < 0 || e.Owner >= len(g.P) {
			continue
		}
		land, sea := commanderIDs(g.P[e.Owner].Civ)
		switch {
		case land != 0 && e.U.ID == land && g.cmdLand[e.Owner].ID == 0:
			g.cmdLand[e.Owner] = commandAura{e.ID, e.X, e.Y}
		case sea != 0 && e.U.ID == sea && g.cmdSea[e.Owner].ID == 0:
			g.cmdSea[e.Owner] = commandAura{e.ID, e.X, e.Y}
		}
	}
}

// isCommanderUnit: 이 유닛이 주인 문명의 지휘관(지상·배)인가.
func (g *Game) isCommanderUnit(e *Ent) bool {
	if e == nil || e.T != EUnit || e.U == nil || e.Owner < 0 || e.Owner >= len(g.P) {
		return false
	}
	land, sea := commanderIDs(g.P[e.Owner].Civ)
	return e.U.ID != 0 && (e.U.ID == land || e.U.ID == sea)
}

// commanderFell: kill 에서 부른다. 일반 게임에서 지휘관이 쓰러지면 전사 벌칙을 건다.
func (g *Game) commanderFell(e *Ent) {
	if !g.commandAuraActive() || !g.isCommanderUnit(e) || len(g.cmdLossUntil) != len(g.P) {
		return
	}
	g.cmdLossUntil[e.Owner] = g.Time + commandLossTime
	if e.Owner == g.Human {
		g.msg("지휘관이 쓰러졌습니다! 20초 동안 군사 유닛 공격력 -10%", hexc(0xff9070))
	}
}

// commandAuraOn: 유닛이 받는 지휘 효과. near: 반경 안인가. ok 가 거짓이면 효과 없음.
func (g *Game) commandAuraOn(e *Ent) (kind auraKind, near, ok bool) {
	if !g.commandAuraActive() || e == nil || e.T != EUnit || e.U == nil || e.In != 0 || e.Owner < 0 || e.Owner >= len(g.cmdLand) || !e.IsMilitary() {
		return 0, false, false
	}
	a := g.cmdLand[e.Owner]
	if e.IsShip() {
		a = g.cmdSea[e.Owner]
	}
	if a.ID == 0 || a.ID == e.ID {
		return 0, false, false
	}
	return commanderAuraKind(g.P[e.Owner].Civ), math.Hypot(e.X-a.X, e.Y-a.Y) <= commandAuraRadius, true
}

// commandAuraValue: 효과가 kind 이면 그 크기(반경 안·맵 전체), 아니면 0.
func (g *Game) commandAuraValue(e *Ent, kind auraKind) float64 {
	k, near, ok := g.commandAuraOn(e)
	if !ok || k != kind {
		return 0
	}
	if kind == auraSupply {
		if near {
			return commandRegenNear
		}
		return commandRegenFar
	}
	if near {
		return commandAuraNear
	}
	return commandAuraFar
}

// commandLossOn: 지휘관 전사 벌칙을 받는 중인가.
func (g *Game) commandLossOn(e *Ent) bool {
	return g.commandAuraActive() && e != nil && e.T == EUnit && e.U != nil && e.Owner >= 0 && e.Owner < len(g.cmdLossUntil) &&
		g.cmdLossUntil[e.Owner] > g.Time && e.IsMilitary()
}

// commandAttackMul: 공격력 배율(돌격 명령, 전사 벌칙).
func (g *Game) commandAttackMul(e *Ent) float64 {
	f := 1 + g.commandAuraValue(e, auraAttack)
	if g.commandLossOn(e) {
		f -= commandLossPenalty
	}
	return f
}

// commandRegen: 군수와 치료(초당 최대 체력 비율만큼 회복).
func (g *Game) commandRegen(e *Ent, dt float64) {
	if v := g.commandAuraValue(e, auraSupply); v > 0 && e.St != nil && e.HP < e.St.HP {
		e.HP = math.Min(e.St.HP, e.HP+e.St.HP*v*dt)
	}
}

// commanderTipLines: 생산 단추 설명에 덧붙이는 줄(효과 이름, 효과, 전사 벌칙). 일반 게임에서 지휘관일 때만.
func (g *Game) commanderTipLines(c *CivData, uid int) []string {
	if !g.commandAuraActive() || c == nil || uid == 0 {
		return nil
	}
	land, sea := commanderIDs(c)
	if uid != land && uid != sea {
		return nil
	}
	k := commanderAuraKind(c)
	desc := auraLand[k]
	if uid == sea {
		desc = auraSea[k]
	}
	return []string{Tf("지휘 효과 — %s", auraNames[k]), desc, commandLossText}
}

// commandInfoLine: 고른 유닛 정보 칸의 한 줄(지휘관이면 효과 이름, 효과를 받으면 어디서 받는지, 전사 벌칙).
func (g *Game) commandInfoLine(e *Ent) string {
	if !g.commandAuraActive() || e == nil || e.T != EUnit || e.Owner < 0 || e.Owner >= len(g.P) {
		return ""
	}
	if g.isCommanderUnit(e) {
		return Tf("지휘 효과 — %s", auraNames[commanderAuraKind(g.P[e.Owner].Civ)])
	}
	if g.commandLossOn(e) {
		return Tf("지휘관 전사 — 공격력 -10%% (%d초)", int(math.Ceil(g.cmdLossUntil[e.Owner]-g.Time)))
	}
	if k, near, ok := g.commandAuraOn(e); ok {
		if near {
			return Tf("지휘 효과 — %s (반경 안)", auraNames[k])
		}
		return Tf("지휘 효과 — %s (맵 전체)", auraNames[k])
	}
	return ""
}

// commanderDesc: 생산 단추의 지휘관 설명. 캠페인 영웅을 지휘관으로 쓰는 문명도 일반 게임에서는
// 「캠페인 전용 영웅…」 대신 지휘관 설명을 보인다(전승 속 인물이면 그 출처를 밝힌 설명).
func (g *Game) commanderDesc(c *CivData, uid int, desc string) string {
	if !g.commandAuraActive() || c == nil || uid == 0 {
		return desc
	}
	land, sea := commanderIDs(c)
	if uid != land && uid != sea {
		return desc
	}
	if d, ok := commanderLegend[c.Key]; ok {
		return d
	}
	return "문명 원정군을 지휘합니다."
}
