package main

import (
	"fmt"
	"math"
	"sort"
)

// 전술 전투 모드(스커미시 전용).
// 일꾼·채집 없이 본부(진영 기념물)와 거점을 두고 분대 단위로 싸운다.
// 상대 승리 점수를 0으로 만들거나 상대 본부를 파괴하면 이긴다.
// g.Tac 이 nil 이면 이 파일의 코드는 아무 일도 하지 않는다(기존 모드·캠페인·옛 저장 파일은 그대로).

const tacMode = "tactical"

// 건물의 전술 역할(Ent.TacRole)
const (
	tacRoleHQ      = 1 // 본부
	tacRoleHQTower = 2 // 본부 방어탑(대지·대공)
	tacRoleFwd     = 3 // 전진기지
)

// 거점 종류
const (
	tacSupply = iota
	tacStrategic
	tacVictory
	tacWatch    // 2차: 관측소(시야)
	tacHospital // 2차: 야전 구호소(치료·수리)
	tacKinds
)

var tacPointNames = [tacKinds]string{"보급 거점", "전략 거점", "승리 거점", "관측소", "야전 구호소"}

type TacPoint struct {
	X, Y  float64
	Kind  int
	Owner int     // 차지한 플레이어(-1 중립)
	CapBy int     // 점령을 진행 중인 플레이어(-1 없음)
	Prog  float64 // 점령 진행도 0~1
	EntID int     // 표식(기념비) 개체
	Fight bool    // 두 편이 함께 있어 다투는 중
}

type TacSquad struct {
	ID, Owner int
	UID       int // 구성 유닛
	Size      int // 정원
	XP        float64
	Rank      int // 숙련도 0~3
	Hero      bool
	Retreat   bool
	RetB      int     // 퇴각 목적지 건물
	RetT      float64 // 퇴각을 시작한 뒤 흐른 시간
	Pending   int     // 값을 치르고 도착을 기다리는 보충 인원
	ReB       int     // 보충을 맡은 건물
	ReT       float64
	ReCost    Cost // 보충 한 명 값(취소 시 환불)
	// 2차(1차 저장 파일에는 없어서 0으로 읽힌다: 제압 없음, 대열 없음)
	Sup     float64 // 제압 0~100
	Broken  bool    // 와해되어 스스로 퇴각하는 중
	Form    int     // 대열
	members []*Ent
	// 2차 화면·판단용(저장하지 않는다)
	lx, ly  float64 // 마지막으로 잰 분대 중심
	lastN   int     // 마지막으로 센 인원
	cmdNear bool    // 지휘관 곁
	cover   int     // 분대 엄폐 단계
	flankT  float64 // 마지막 측후방 피격 시각
	flankK  int     // 1 측면, 2 후방
	hitT    float64 // 마지막으로 적을 친 시각(돌파 쐐기)
	chargeT float64 // 돌격 효과가 끝나는 시각
	flank   int     // 컴퓨터: 우회 단계
	spotT   float64 // 컴퓨터: 엄폐 자리를 고른 시각
	// 컴퓨터 지휘
	job    int
	jobPt  int
	icpt   int // 컴퓨터 5차: 요격 중 맞서는 적 분대 번호(0 없음)
	jobT   float64
	jobX   float64
	jobY   float64
	hurtT  float64
	lastHP float64
}

// tacAIState: 컴퓨터 지휘에 쓰는 플레이어별 값(저장하지 않는다).
type tacAIState struct {
	planT  float64 // 다음 편성 시각
	saveF  float64 // 기술 단계를 위해 아끼는 보급 물자
	save   Cost    // 2차: 기술 단계를 위해 아끼는 자원 전체(전진기지·방어탑을 지을 때 남겨 둔다)
	siege  bool    // 2차: 본부를 칠 만큼 우세한데 공성 화력이 모자라다: 공성 분대를 먼저 뽑는다
	siegeT float64 // 2차: 이 시각까지는 공성 분대를 계속 모은다
	// 3차: 이긴 판 끝내기. 상대를 크게 꺾었으면(전력·거점·점수) 이 시각까지 본부를 부수러 가는 쪽으로 움직인다:
	// 점수가 먼저 닳을 것 같아도 공성 분대를 모아 친다(점수는 그동안에도 닳으므로 잃을 것이 없다).
	finishT   float64
	siegeGoal int     // 지금 모으려는 공성 분대 수
	stageT    float64 // 본부 공격조가 집결지로 모이기 시작한 시각
	launchT   float64 // 집결지에서 출발한 시각(0 = 아직 모이는 중)
	launchN   int     // 출발할 때 모여 있던(또는 이미 싸우던) 분대 수
	diag      tacAIDiag
}

// tacAIDiag: 마지막 본부 공격 판단의 근거(시험·측정용).
type tacAIDiag struct {
	worth, finish bool
	all           bool    // 4차: 내 편이 모든 거점을 가졌다(본부를 쳐도 된다)
	mine, foe     float64 // 전력
	siege         int     // 공성 분대 수
	need, limit   float64 // 본부를 부수는 데 걸릴 어림 시간, 허용 시간
	lead          float64 // 승리 점수 차(내 편 - 상대 편)
}

type TacState struct {
	icpt      map[int]*tacIcptMem // 컴퓨터 5차: 플레이어별 정찰·요격 기억(저장하지 않는다)
	Points    []TacPoint
	Squads    map[int]*TacSquad
	NextSquad int
	Score     map[int]float64 // 팀 → 승리 점수
	TierT     []float64       // 플레이어별 기술 단계 올리기 진행(초, 0이면 안 함)
	hq        []*Ent
	bases     [][]*Ent
	towers    [][]*Ent // 본부 방어탑(플레이어별)
	order     []*TacSquad
	ai        map[int]*tacAIState
	vet       map[*Stats]*[4]*Stats // 숙련도 단계별 능력치(기본 능력치마다 한 번만 계산)
}

func newTacState() *TacState {
	return &TacState{Squads: map[int]*TacSquad{}, Score: map[int]float64{}}
}

func (g *Game) tactical() bool { return g.Tac != nil }

// ---- 설정 ----

// tacMapDeny: 지도 목록의 조건(tacMapOK)은 통과하지만 본부·거점을 고르게 놓기 어려워 빼는 지도.
// 해안·섬 지도 일부는 땅이 좁고 들쭉날쭉해서, 허공 도시 지도 일부는 길이 좁아서 같은 상대 위치에 거점을 놓지 못한다.
// 시험(TestTacticalMapList)이 모든 허용 지도를 여러 조합으로 확인한다: 새 지도가 실패하면 여기에 더한다.
var tacMapDeny = map[string]bool{
	"p_bonume": true, "p_nusolov": true, "p_tapezuk": true, "p_pagumaz": true, "p_tobadar": true,
	"p_vabena": true, "p_buturov": true, "c_canyon": true, "c_rooftops": true,
	"p_dunoriv": true, "p_fepesep": true, "p_podugap": true,
}

// tacMapOK: 전술 전투는 시작 지점이 땅(또는 여울)으로 이어진 지도에서만 한다.
// 배가 있어야 하는 지도(Naval), 길이 막힌 지도(NoLink), 떠돌이 시작, 무작위 고르기 항목은 뺀다.
// 실제 지형 지도(Mask)는 시작 자리가 정해져 있어 거점을 공평하게 놓을 수 없으므로 뺀다.
func tacMapOK(key string) bool {
	d := mapDefOf(key)
	if d.Key != key || !tacListed(key) || d.Naval || d.NoLink || d.Nomad || d.Mask != nil || tacMapDeny[key] {
		return false
	}
	return !tacPickerKey(key)
}

func tacMaps() []MapType {
	var out []MapType
	for _, m := range mapTypes {
		if tacMapOK(m.Key) {
			out = append(out, m)
		}
	}
	return out
}

// tacFixSettings: 전술 전투에 맞지 않는 설정을 고친다. 캠페인에는 적용하지 않는다.
func tacFixSettings(s *Settings) {
	if s.Mode != tacMode {
		return
	}
	if s.Campaign != nil {
		s.Mode = "random"
		return
	}
	if k := tacCanonMap(s.MapType); tacMapOK(k) {
		s.MapType = k
	} else if ms := tacMaps(); len(ms) > 0 {
		i := int(s.Seed % int64(len(ms)))
		if i < 0 {
			i = -i
		}
		s.MapType = ms[i].Key
	}
	s.StartAge, s.Turbo, s.RandStart, s.Sandbox = 0, false, false, false
	s.Starts = nil
}

// ---- 시작 배치 ----

// tacClear: 둘레를 다닐 수 있는 땅으로 고른다(물·숲 제거, 자연물 제거).
func (g *Game) tacClear(cx, cy, r int) {
	m := g.Map
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			x, y := cx+dx, cy+dy
			if !m.In(x, y) || dx*dx+dy*dy > r*r+r {
				continue
			}
			i := m.I(x, y)
			if id := m.Occ[i]; id != 0 {
				if e := g.byID[int(id)]; e != nil && e.T == ENature {
					e.Dead = true
					m.Occ[i] = 0
				}
			}
			if t := m.T[i]; t == TWater || t == TShallow || t == TForest {
				m.T[i] = TGrass
			}
		}
	}
}

// tacPlaceStart: 일꾼·사령부 대신 본부(기념물)와 본부 방어 시설을 놓는다.
func (g *Game) tacPlaceStart(p *Player, s Pt) {
	m := g.Map
	sz := bldSize(p.Civ, BWonder)
	cx := clampi(s.X+2, sz/2+6, m.W-sz/2-7)
	cy := clampi(s.Y+2, sz/2+6, m.H-sz/2-7)
	g.tacClear(cx, cy, sz/2+7)
	ox, oy := cx-sz/2, cy-sz/2
	hq := g.PlaceBuilding(p.ID, BWonder, ox, oy, true)
	g.tacSetRole(hq, tacRoleHQ)
	// 대지 방어탑: 네 귀퉁이 바깥
	n := 0
	for _, o := range [][2]int{{-3, -3}, {sz + 2, -3}, {-3, sz + 2}, {sz + 2, sz + 2}} {
		if n >= tacHQTowers {
			break
		}
		if x, y := ox+o[0], oy+o[1]; g.canPlaceFree(x, y, bldSize(p.Civ, BTower)) {
			g.tacSetRole(g.PlaceBuilding(p.ID, BTower, x, y, true), tacRoleHQTower)
			n++
		}
	}
	// 대공 방어 시설: 양옆 가운데(없는 진영은 본부 사격만으로 막는다)
	if tacHasBld(p.Civ, BDefAir) {
		as := bldSize(p.Civ, BDefAir)
		n = 0
		for _, o := range [][2]int{{-as - 2, sz/2 - as/2}, {sz + 2, sz/2 - as/2}, {sz/2 - as/2, -as - 2}, {sz/2 - as/2, sz + 2}} {
			if n >= tacHQAATowers {
				break
			}
			if x, y := ox+o[0], oy+o[1]; g.canPlaceFree(x, y, as) {
				g.tacSetRole(g.PlaceBuilding(p.ID, BDefAir, x, y, true), tacRoleHQTower)
				n++
			}
		}
	}
	p.Res = [4]float64{tacStartSupply, 0, tacStartStrategic, tacStartCommand}
}

func tacHasBld(c *CivData, k BKind) bool {
	return c != nil && c.HasBuilding(bdefs[k].DataID)
}

// tacSetRole: 건물에 전술 역할을 주고 능력치를 다시 계산한다.
func (g *Game) tacSetRole(b *Ent, role uint8) {
	if b == nil {
		return
	}
	b.TacRole = role
	b.St = tacBldStats(b, buildingStats(g.P[b.Owner], b.BK))
	if b.Built {
		b.HP = b.St.HP
		b.Shield = b.St.Shield
	}
}

// tacBldStats: 본부와 본부 방어 시설은 훨씬 튼튼하고, 본부는 스스로 공격한다.
func tacBldStats(b *Ent, s *Stats) *Stats {
	if s.Attacks == nil {
		s.Attacks = map[int]float64{}
	}
	if s.Armors == nil {
		s.Armors = map[int]float64{}
	}
	switch b.TacRole {
	case tacRoleHQ:
		s.HP *= tacHQHPMul
		s.Shield *= tacHQHPMul
		s.MA += tacHQArmor
		s.PA += tacHQArmor
		s.Armors[clsMelee] += tacHQArmor
		s.Armors[clsPierce] += tacHQArmor
		s.Atk, s.Rng, s.MinR, s.Reload = tacHQAtk, tacHQRange, 0, 2
		s.Attacks = map[int]float64{clsPierce: tacHQAtk}
		s.LOS = math.Max(s.LOS, tacHQRange+2)
	case tacRoleHQTower:
		s.HP *= tacTowerHPMul
		s.Shield *= tacTowerHPMul
		s.Atk *= tacTowerAtkMul
		for k := range s.Attacks {
			s.Attacks[k] *= tacTowerAtkMul
		}
		s.MA += tacTowerArmor
		s.PA += tacTowerArmor
		s.Armors[clsMelee] += tacTowerArmor
		s.Armors[clsPierce] += tacTowerArmor
		s.Rng += tacTowerRangeAdd
		s.LOS += tacTowerRangeAdd
		s.MinR = 0
	}
	return s
}

// tacShoots: 전술 역할 때문에 사격하는 건물인가(본부). 아니면 기존 규칙을 따른다.
func tacShoots(b *Ent) bool { return b.TacRole == tacRoleHQ }

// tacShots: 한 번에 쏘는 발수(전술 역할이 없으면 0: 기존 규칙).
func tacShots(b *Ent) int {
	switch b.TacRole {
	case tacRoleHQ:
		return tacHQShots
	case tacRoleHQTower:
		return tacTowerShots
	}
	return 0
}

// tacHitsAll: 본부는 지상과 공중을 모두 쏜다.
func tacHitsAll(a *Ent) bool { return a != nil && a.T == EBuilding && a.TacRole == tacRoleHQ }

func (g *Game) tacHQ(pid int) *Ent {
	if t := g.Tac; t != nil && pid < len(t.hq) && t.hq[pid] != nil && !t.hq[pid].Dead {
		return t.hq[pid]
	}
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == pid && e.T == EBuilding && e.TacRole == tacRoleHQ {
			return e
		}
	}
	return nil
}

// homeBuilding: 화면을 처음 맞추거나 H로 돌아갈 건물.
func (g *Game) homeBuilding(pid int) *Ent {
	if g.Tac != nil {
		return g.tacHQ(pid)
	}
	return g.townCenter(pid)
}

// tacSetup: 기술 1단계, 지휘관, 시작 분대, 거점.
func (g *Game) tacSetup(starts []Pt) {
	t := g.Tac
	c := float64(g.Map.W) / 2
	t.TierT = make([]float64, len(g.P))
	for _, p := range g.P {
		g.quietAge(p, 1)
		g.tacSyncLines(p)
		t.Score[teamOf(p)] = tacScoreStart
		hq := g.tacHQ(p.ID)
		if hq == nil {
			continue
		}
		g.tacSetRole(hq, tacRoleHQ)
		dx, dy := c-hq.CX(), c-hq.CY()
		d := math.Max(1, math.Hypot(dx, dy))
		dx, dy = dx/d, dy/d
		r := float64(hq.fw())/2 + 5
		fx, fy := hq.CX()+dx*r, hq.CY()+dy*r
		hq.Rally, hq.RX, hq.RY = true, fx+dx*2, fy+dy*2
		if uid := g.tacCommanderUnit(p); uid != 0 {
			g.tacSpawnSquad(p, uid, fx, fy, true)
			p.HeroMade[uid] = true
		}
		opts := g.tacUnitOptions(p, true)
		sort.SliceStable(opts, func(i, j int) bool { return tacStartRank(opts[i]) < tacStartRank(opts[j]) })
		for i := 0; i < tacStartSquads && i < len(opts); i++ {
			a := float64(i*2-1) * 2.5
			g.tacSpawnSquad(p, opts[i].UID, fx-dy*a, fy+dx*a, false)
		}
	}
	g.tacPlacePoints()
	g.tacRefreshSquads()
}

// tacSyncLines: 기술 단계가 오르면 모든 병종 계열이 그 단계의 유닛으로 바뀐다(따로 연구하지 않는다).
func (g *Game) tacSyncLines(p *Player) {
	changed := false
	for _, l := range LinesFor(p.Civ) {
		for p.Tier[l.Key]+1 < len(l.Tiers) && l.Ages[p.Tier[l.Key]+1] <= p.Age {
			p.Tier[l.Key]++
			ti := p.Tier[l.Key]
			uid := l.Tiers[ti][0]
			if GD.Units[uid] == nil {
				continue
			}
			for _, e := range g.Kuli {
				if e.T != EUnit || e.Owner != p.ID || e.Dead {
					continue
				}
				for i, tr := range l.Tiers {
					if tr[0] == e.U.ID && i < ti {
						e.U = GD.Units[uid]
					}
				}
			}
			changed = true
		}
	}
	if changed {
		g.refreshStats(p)
	}
}

// ---- 거점 배치 ----

type tacCand struct {
	x, y float64
	kind int
}

// tacPlacePoints: 가운데 승리 거점 하나와, 플레이어마다 같은 상대 위치의 거점 묶음을 놓는다.
// 묶음 가운데 한 자리라도 걸어서 닿지 못하면 공평하도록 그 묶음 전체를 빼고 다음 자리를 써 본다.
func (g *Game) tacPlacePoints() {
	m := g.Map
	n := float64(m.W)
	c := n / 2
	var hqs []*Ent
	for _, p := range g.P {
		if hq := g.tacHQ(p.ID); hq != nil {
			hqs = append(hqs, hq)
		}
	}
	if len(hqs) == 0 {
		return
	}
	k := 2
	switch {
	case m.W >= 200:
		k = 4
	case m.W >= 144:
		k = 3
	}
	for k > 1 && 1+len(hqs)*k > tacPointsMax {
		k--
	}
	want := max(tacPointsMin, min(tacPointsMax, 1+len(hqs)*k))
	reach := g.tacReach(hqs[0])
	var placed []tacCand
	try := func(grp []tacCand, maxR int) bool {
		var got []tacCand
		for _, cd := range grp {
			x, y, found := tacNearestReach(m, reach, int(cd.x), int(cd.y), maxR)
			if !found {
				return false
			}
			cd.x, cd.y = float64(x)+0.5, float64(y)+0.5
			for _, o := range append(append([]tacCand{}, placed...), got...) {
				if math.Hypot(o.x-cd.x, o.y-cd.y) < 9 {
					return false
				}
			}
			for _, hq := range hqs {
				if math.Hypot(hq.CX()-cd.x, hq.CY()-cd.y) < float64(hq.fw())/2+9 {
					return false
				}
			}
			got = append(got, cd)
		}
		// 닿는 자리로 옮긴 뒤에도 공평한가: 묶음은 각자 본부에서 같은 거리, 가운데 거점은 모든 본부에서 같은 거리
		lo, hi := math.Inf(1), 0.0
		for i, hq := range hqs {
			cd := got[0]
			if len(got) == len(hqs) && len(hqs) > 1 {
				cd = got[i]
			}
			d := math.Hypot(hq.CX()-cd.x, hq.CY()-cd.y)
			lo, hi = math.Min(lo, d), math.Max(hi, d)
		}
		if hi-lo > tacFairTol {
			return false
		}
		placed = append(placed, got...)
		return true
	}
	// 가운데: 여러 본부의 무게중심에 가장 가까운 닿는 자리
	mx, my := 0.0, 0.0
	for _, hq := range hqs {
		mx += hq.CX() / float64(len(hqs))
		my += hq.CY() / float64(len(hqs))
	}
	// 가운데가 물이거나 막혀 있으면 가운데 거점 없이 승리 거점 묶음부터 놓는다
	hasVP := try([]tacCand{{mx, my, tacVictory}}, 5)
	// 거리 단위: 본부~가운데 거리의 평균(시작 자리가 조금 달라도 모두 같은 거리에 놓인다)
	unit := 0.0
	for _, hq := range hqs {
		unit += math.Hypot(mx-hq.CX(), my-hq.CY()) / float64(len(hqs))
	}
	if unit < 1 {
		unit = math.Hypot(c-hqs[0].CX(), c-hqs[0].CY())
	}
	slot := func(fwd, side float64, kind, maxR int) {
		var grp []tacCand
		for _, hq := range hqs {
			dx, dy := mx-hq.CX(), my-hq.CY()
			l := math.Hypot(dx, dy)
			if l < 1 {
				dx, dy = c-hq.CX(), c-hq.CY()
				l = math.Hypot(dx, dy)
			}
			if l < 1 {
				continue
			}
			dx, dy = dx/l, dy/l
			x := hq.CX() + dx*fwd*unit - dy*side*unit
			y := hq.CY() + dy*fwd*unit + dx*side*unit
			grp = append(grp, tacCand{math.Max(7, math.Min(n-8, x)), math.Max(7, math.Min(n-8, y)), kind})
		}
		if len(grp) == len(hqs) {
			try(grp, maxR)
		}
	}
	vpSlot := func(fwd, side float64) {
		n0 := len(placed)
		slot(fwd, side, tacVictory, 10)
		hasVP = hasVP || len(placed) > n0
	}
	if !hasVP {
		for _, sl := range tacSlots {
			if sl.Kind == tacVictory && !hasVP {
				vpSlot(sl.Fwd, sl.Side)
			}
		}
		for _, sl := range tacSpareSlots {
			if !hasVP {
				vpSlot(sl[0], sl[1])
			}
		}
	}
	for s := 0; s < len(tacSlots) && len(placed)+len(hqs) <= want; s++ {
		slot(tacSlots[s].Fwd, tacSlots[s].Side, tacSlots[s].Kind, 10)
	}
	// 모자라면(좁은 지도, 물가) 다른 자리를 더 써 본다: 모두에게 같은 상대 위치
	for i, sl := range tacSpareSlots {
		if len(placed) >= tacPointsMin {
			break
		}
		slot(sl[0], sl[1], []int{tacSupply, tacStrategic}[i%2], 14)
	}
	// 2차: 특수 거점(관측소, 야전 구호소)을 플레이어마다 같은 상대 위치에 하나씩. 일반 거점 자리는 바뀌지 않는다.
	for _, sl := range tacSpecialSlots {
		n0 := len(placed)
		if len(placed)+len(hqs) <= tacMaxPoints {
			slot(sl.Fwd, sl.Side, sl.Kind, 10)
		}
		for _, sp := range tacSpecialSpare {
			if len(placed) > n0 || len(placed)+len(hqs) > tacMaxPoints {
				break
			}
			slot(sp[0], sp[1], sl.Kind, 10)
		}
	}
	for _, cd := range placed {
		g.tacClear(int(cd.x), int(cd.y), 2)
		pt := TacPoint{X: cd.x, Y: cd.y, Kind: cd.kind, Owner: -1, CapBy: -1}
		if e := g.AddNature(NMonument, int(cd.x), int(cd.y), 0); e != nil {
			e.X, e.Y = cd.x, cd.y
			pt.EntID = e.ID
		}
		g.Tac.Points = append(g.Tac.Points, pt)
	}
}

// tacReach: 본부 옆에서 걸어서 닿는 칸(땅과 여울).
func (g *Game) tacReach(hq *Ent) []bool {
	m := g.Map
	reach := make([]bool, m.W*m.H)
	sx, sy, ok := m.FreeNear(int(hq.CX()), int(hq.Y)+hq.fh()+1, false)
	if !ok {
		return reach
	}
	queue := []int{m.I(sx, sy)}
	reach[queue[0]] = true
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		x, y := i%m.W, i/m.W
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := x+d[0], y+d[1]
			if !m.Passable(nx, ny, false) {
				continue
			}
			if j := m.I(nx, ny); !reach[j] {
				reach[j] = true
				queue = append(queue, j)
			}
		}
	}
	return reach
}

// tacNearestReach: (x,y)에서 가장 가까운, 둘레 5×5가 모두 닿는 칸.
func tacNearestReach(m *Map, reach []bool, x, y, maxR int) (int, int, bool) {
	ok := func(cx, cy int) bool {
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if !m.In(cx+dx, cy+dy) || !reach[m.I(cx+dx, cy+dy)] {
					return false
				}
			}
		}
		return cx >= 6 && cy >= 6 && cx < m.W-6 && cy < m.H-6
	}
	for r := 0; r <= maxR; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if abs(dx) != r && abs(dy) != r {
					continue
				}
				if ok(x+dx, y+dy) {
					return x + dx, y + dy, true
				}
			}
		}
	}
	return x, y, false
}

// ---- 주기 처리(0.25초마다) ----

func (g *Game) tacTick(dt float64) {
	t := g.Tac
	if len(t.TierT) < len(g.P) {
		t.TierT = append(t.TierT, make([]float64, len(g.P)-len(t.TierT))...)
	}
	// 본부·기지 목록
	t.hq = make([]*Ent, len(g.P))
	if len(t.bases) != len(g.P) {
		t.bases = make([][]*Ent, len(g.P))
	}
	for i := range t.bases {
		t.bases[i] = t.bases[i][:0]
	}
	if len(t.towers) != len(g.P) {
		t.towers = make([][]*Ent, len(g.P))
	}
	for i := range t.towers {
		t.towers[i] = t.towers[i][:0]
	}
	for _, e := range g.Kuli {
		if e.Dead || e.T != EBuilding || e.Owner < 0 {
			continue
		}
		if !e.Built {
			g.tacBuildStep(e, dt)
			continue
		}
		switch e.TacRole {
		case tacRoleHQ:
			t.hq[e.Owner] = e
			t.bases[e.Owner] = append(t.bases[e.Owner], e)
		case tacRoleFwd:
			t.bases[e.Owner] = append(t.bases[e.Owner], e)
		case tacRoleHQTower:
			t.towers[e.Owner] = append(t.towers[e.Owner], e)
		}
	}
	g.tacRefreshSquads()
	g.tacVisionTick()
	g.tacCaptureTick(dt)
	g.tacIncomeTick(dt)
	g.tacSupTick(dt)
	g.tacSquadTick(dt)
	g.tacTierTick(dt)
	if !g.Over {
		g.tacScoreTick(dt)
	}
}

// tacBuildStep: 일꾼이 없으므로 토대는 스스로 올라간다.
func (g *Game) tacBuildStep(b *Ent, dt float64) {
	p := g.P[b.Owner]
	sec := tacBuildSec
	switch b.BK {
	case BTower, BDefAir:
		sec = tacTowerBuildSec
	case BTownCenter:
		sec = tacFwdBuildSec
	}
	if p.Eco.Instant {
		sec = 0.5
	}
	b.Progress += dt / sec
	b.HP = math.Max(b.HP, b.St.HP*math.Min(1, b.Progress))
	if b.Progress >= 1 {
		b.Progress, b.Built = 1, true
		b.HP = b.St.HP
		b.Shield = b.St.Shield
		b.Age = p.Age
		p.Built++
		g.dirty = true
		g.sndAlert(sBuilt, b.Owner)
	}
}

func (g *Game) tacTeamRep(team int) int {
	for _, p := range g.P {
		if !p.Defeated && teamOf(p) == team {
			return p.ID
		}
	}
	return -1
}

// tacCaptures: 거점을 점령하거나 다툴 수 있는 유닛인가.
// 땅 위의 전투 유닛만 센다: 비행 유닛, 땅속에 숨은 유닛, 환영, 탑승 중이거나 퇴각 중인 유닛은 세지 않는다(호버 유닛은 센다).
func tacCaptures(o *Ent) bool {
	if o.T != EUnit || o.Owner < 0 || o.Owner >= 8 || o.In != 0 || o.tacRet || !o.IsMilitary() || !o.Alive() {
		return false
	}
	if o.Flies() || o.IsShip() || o.Ab != nil && (o.Ab.Illu || o.Ab.Bur == burDown) {
		return false
	}
	return true
}

func (g *Game) tacCaptureTick(dt float64) {
	t := g.Tac
	type side struct{ n, rep, repN int }
	for i := range t.Points {
		pt := &t.Points[i]
		if pt.Owner >= 0 && g.P[pt.Owner].Defeated {
			pt.Owner = g.tacTeamRep(teamOf(g.P[pt.Owner]))
		}
		if pt.CapBy >= 0 && g.P[pt.CapBy].Defeated {
			pt.CapBy, pt.Prog = -1, 0
		}
		var sides [8]side
		var teams [8]int
		nt := 0
		var per [8]int
		g.near(pt.X, pt.Y, tacCaptureRadius, func(o *Ent) bool {
			if !tacCaptures(o) || math.Hypot(o.X-pt.X, o.Y-pt.Y) > tacCaptureRadius {
				return false
			}
			per[o.Owner]++
			return false
		})
		for pid, n := range per {
			if n == 0 || pid >= len(g.P) {
				continue
			}
			tm := teamOf(g.P[pid])
			k := -1
			for j := 0; j < nt; j++ {
				if teams[j] == tm {
					k = j
				}
			}
			if k < 0 {
				k = nt
				teams[nt] = tm
				nt++
			}
			sides[k].n += n
			if n > sides[k].repN {
				sides[k].rep, sides[k].repN = pid, n
			}
		}
		ownerTeam := -1
		if pt.Owner >= 0 {
			ownerTeam = teamOf(g.P[pt.Owner])
		}
		capTeam := -1
		if pt.CapBy >= 0 {
			capTeam = teamOf(g.P[pt.CapBy])
		}
		pt.Fight = nt >= 2
		switch {
		case nt >= 2:
			// 다투는 동안에는 멈춘다
		case nt == 0:
			if pt.Prog > 0 {
				pt.Prog -= dt / tacDecaySec
				if pt.Prog <= 0 {
					pt.Prog, pt.CapBy = 0, -1
				}
			}
		case teams[0] == ownerTeam:
			// 주인이 지키면 상대가 쌓은 진행도가 빠르게 사라진다
			if pt.Prog > 0 {
				pt.Prog -= dt / tacCaptureSec * 2
				if pt.Prog <= 0 {
					pt.Prog, pt.CapBy = 0, -1
				}
			}
		default:
			rate := math.Min(tacCaptureMaxMul, 1+0.15*float64(sides[0].n-1)) / tacCaptureSec
			if ownerTeam >= 0 {
				rate *= tacEnemyCapMul
			}
			if capTeam >= 0 && capTeam != teams[0] {
				// 다른 편이 쌓던 진행도부터 지운다
				pt.Prog -= dt * rate * 2
				if pt.Prog <= 0 {
					pt.Prog, pt.CapBy = 0, -1
				}
				break
			}
			pt.CapBy = sides[0].rep
			pt.Prog += dt * rate
			if pt.Owner >= 0 && pt.Prog >= tacNeutralizeFrac {
				g.tacPointMsg(pt, pt.Owner, false)
				pt.Owner = -1
			}
			if pt.Prog >= 1 {
				pt.Owner, pt.CapBy, pt.Prog = sides[0].rep, -1, 0
				g.tacPointMsg(pt, pt.Owner, true)
				g.dirty = true
			}
		}
	}
}

func (g *Game) tacPointMsg(pt *TacPoint, pid int, taken bool) {
	p := g.P[pid]
	if taken {
		if g.Allied(pid, g.Human) {
			g.sndAlert(sChime, g.Human)
		}
		g.msg(fmt.Sprintf("%s이(가) %s을(를) 점령했습니다.", p.Name, tacPointNames[pt.Kind]), p.Color)
	} else if g.Allied(pid, g.Human) {
		g.msg(fmt.Sprintf("%s을(를) 빼앗겼습니다!", tacPointNames[pt.Kind]), hexc(0xff9070))
	}
}

// tacTeamPoints: 팀이 가진 거점 수(종류별).
func (g *Game) tacTeamPoints(team int) (kinds [tacKinds]int, total int) {
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		if pt.Owner >= 0 && teamOf(g.P[pt.Owner]) == team {
			kinds[pt.Kind]++
			total++
		}
	}
	return
}

// tacIncome: 플레이어의 초당 수입(보급 물자, 전략 물자, 지휘력).
func (g *Game) tacIncome(p *Player) (sup, str, cmd float64) {
	team := teamOf(p)
	mates := 0
	for _, q := range g.P {
		if !q.Defeated && teamOf(q) == team {
			mates++
		}
	}
	if mates == 0 {
		mates = 1
	}
	k, total := g.tacTeamPoints(team)
	share := 1 / float64(mates)
	sup = tacBaseSupply + (float64(k[tacSupply])*tacPointSupply+float64(k[tacVictory])*tacVPSupply)*share
	str = tacBaseStrategic + float64(k[tacStrategic])*tacPointStrategic*share
	cmd = tacBaseCommand + float64(total)*tacPointCommand*share
	if p.AI != nil && !p.Human {
		f := tacAIIncome[clampi(p.AI.Diff, 0, 3)]
		sup, str, cmd = sup*f, str*f, cmd*f
	}
	return
}

func (g *Game) tacIncomeTick(dt float64) {
	for _, p := range g.P {
		if p.Defeated {
			continue
		}
		sup, str, cmd := g.tacIncome(p)
		p.Res[0] += sup * dt
		p.Res[2] += str * dt
		p.Res[3] += cmd * dt
		p.Res[1] = 0
		p.Gathered[0] += sup * dt
		p.Gathered[2] += str * dt
		p.Gathered[3] += cmd * dt
	}
}

// tacDrain: 팀이 지금 초당 잃는 승리 점수.
func (g *Game) tacDrain(team int) float64 {
	myK, myN := g.tacTeamPoints(team)
	bestVP, bestN := 0, 0
	seen := map[int]bool{team: true}
	for _, p := range g.P {
		tm := teamOf(p)
		if p.Defeated || seen[tm] {
			continue
		}
		seen[tm] = true
		k, n := g.tacTeamPoints(tm)
		bestVP, bestN = max(bestVP, k[tacVictory]), max(bestN, n)
	}
	d := 0.0
	if bestVP > myK[tacVictory] {
		d += tacDrainPerVP * float64(bestVP-myK[tacVictory])
	}
	if bestN > myN {
		d += tacDrainMajority
	}
	return d * (1 - tacComebackDrain*g.tacComeback(team))
}

// tacScoreTick: 승리 점수 감소와 두 가지 승리 조건(점수 0, 본부 파괴).
func (g *Game) tacScoreTick(dt float64) {
	t := g.Tac
	if g.S.Treaty <= g.Time {
		seen := map[int]bool{}
		for _, p := range g.P {
			tm := teamOf(p)
			if p.Defeated || seen[tm] {
				continue
			}
			seen[tm] = true
			t.Score[tm] = math.Max(0, t.Score[tm]-g.tacDrain(tm)*dt)
		}
	}
	why := ""
	for _, p := range g.P {
		if p.Defeated {
			continue
		}
		switch {
		case t.hq[p.ID] == nil:
			why = fmt.Sprintf("%s의 본부가 파괴되었습니다.", p.Name)
			g.defeat(p, "본부가 파괴되었습니다.")
		case t.Score[teamOf(p)] <= 0:
			why = fmt.Sprintf("%s의 승리 점수가 0이 되었습니다.", p.Name)
			g.defeat(p, "승리 점수가 0이 되었습니다.")
		}
	}
	teams := map[int]bool{}
	for _, p := range g.P {
		if !p.Defeated {
			teams[teamOf(p)] = true
		}
	}
	if len(g.P) > 1 && len(teams) <= 1 {
		for tm := range teams {
			g.win(tm, why)
		}
		if len(teams) == 0 {
			g.win(-1, why)
		}
	}
}

// ---- 기술 단계 ----

func (g *Game) TacTierUp(p *Player) (bool, string) {
	t := g.Tac
	if p.Age >= 3 {
		return false, "최고 단계"
	}
	if t.TierT[p.ID] > 0 {
		return false, "이미 올리는 중"
	}
	if g.tacHQ(p.ID) == nil {
		return false, "본부 필요"
	}
	if !p.Pay(tacTierCost[clampi(p.Age-1, 0, 1)]) {
		return false, "자원 부족"
	}
	t.TierT[p.ID] = 0.001
	return true, ""
}

func tacTierSec(age int) float64 {
	if age >= 2 {
		return tacTier3Sec
	}
	return tacTier2Sec
}

func (g *Game) tacTierTick(dt float64) {
	t := g.Tac
	for _, p := range g.P {
		if p.Defeated || t.TierT[p.ID] <= 0 {
			continue
		}
		t.TierT[p.ID] += dt
		sec := tacTierSec(p.Age)
		if p.Eco.Instant {
			sec = 0.5
		}
		if t.TierT[p.ID] < sec || p.Age >= 3 {
			continue
		}
		t.TierT[p.ID] = 0
		p.Techs[ageTechs[p.Age]] = true
		p.Age++
		p.AgeT[clampi(p.Age, 0, 3)] = g.Time
		applyAgeBonuses(g, p)
		p.invalidate()
		g.refreshStats(p)
		g.tacSyncLines(p)
		g.ageBuildings(p)
		if p.ID == g.Human {
			g.sndAlert(sFanfare, p.ID)
		}
		g.msg(fmt.Sprintf("%s: 기술 %d단계에 도달했습니다.", p.Name, p.Age), p.Color)
	}
}

// ---- 건설 규칙 ----

func (g *Game) tacCanBuildKind(p *Player, k BKind) (bool, string) {
	if p == nil || p.Civ == nil {
		return false, "이 진영은 지을 수 없음"
	}
	if _, ok := tacBldCost[k]; !ok || (k != BTownCenter && !tacHasBld(p.Civ, k)) {
		return false, "이 진영은 지을 수 없음"
	}
	if tacIsProd(k) && !tacUsesProd(p.Civ, k) {
		return false, "이 진영은 지을 수 없음"
	}
	if g.tacHQ(p.ID) == nil {
		return false, "본부 필요"
	}
	if tier := tacBldTier[k]; p.Age < tier {
		return false, fmt.Sprintf("기술 %d단계 필요", tier)
	}
	isTower := func(b BKind) bool { return b == BTower || b == BDefAir }
	n := g.count(p.ID, func(e *Ent) bool {
		return e.T == EBuilding && e.TacRole != tacRoleHQTower && (e.BK == k || isTower(k) && isTower(e.BK))
	})
	limit := tacMaxPerBuilding
	switch {
	case isTower(k):
		limit = tacMaxTowers
	case k == BTownCenter:
		limit = tacMaxFwdBases
	}
	if n >= limit {
		return false, fmt.Sprintf("최대 %d개", limit)
	}
	return true, ""
}

// tacSiteOK: 생산 건물은 본부 둘레, 방어 시설은 본부나 점령한 거점 둘레, 전진기지는 점령한 거점 둘레에만.
func (g *Game) tacSiteOK(p *Player, k BKind, x, y int) bool {
	s := float64(bldSize(p.Civ, k))
	cx, cy := float64(x)+s/2, float64(y)+s/2
	nearPt := false
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		d := math.Hypot(pt.X-cx, pt.Y-cy)
		if d < s/2+2.5 {
			return false // 거점 표식 바로 옆은 비워 둔다
		}
		if pt.Owner >= 0 && teamOf(g.P[pt.Owner]) == teamOf(p) && d <= tacBuildRadiusPt {
			nearPt = true
		}
	}
	nearHQ := false
	if hq := g.tacHQ(p.ID); hq != nil {
		nearHQ = math.Hypot(hq.CX()-cx, hq.CY()-cy) <= tacBuildRadiusHQ
	}
	switch k {
	case BTownCenter:
		return nearPt
	case BTower, BDefAir:
		return nearPt || nearHQ
	}
	return nearHQ
}

func tacBuildingCost(k BKind) Cost { return tacBldCost[k] }

// tacBldName: 전술 역할이 있는 건물의 이름("" 이면 기존 이름).
func tacBldName(e *Ent) string {
	switch e.TacRole {
	case tacRoleHQ:
		if g := e.game; g != nil && e.Owner >= 0 && e.Owner < len(g.P) {
			return "본부" + " (" + g.P[e.Owner].Civ.Wonder.Name + ")"
		}
		return "본부"
	case tacRoleHQTower:
		if e.BK == BDefAir {
			return "본부 대공 방어탑"
		}
		return "본부 방어탑"
	case tacRoleFwd:
		return "전진기지"
	}
	return ""
}

// tacDamage: 본부는 피해를 덜 받고, 퇴각 중인 분대도 덜 받는다. 준 피해는 분대 경험치가 된다.
// 2차: 엄폐·대열·측후방·돌격을 반영하고 제압을 올린다(tacCombatMods). st 는 공격하는 쪽의 능력치.
func (g *Game) tacDamage(src int, t *Ent, dmg float64, st *Stats) float64 {
	switch t.TacRole {
	case tacRoleHQ:
		dmg *= g.tacHQMul(t)
	case tacRoleHQTower:
		if g.tacIsolated(t.Owner) {
			dmg *= tacTowerIsolatedMul
		}
	}
	if t.tacRet {
		dmg *= tacRetreatDamage
	}
	a := g.byID[src]
	if a != nil && a.T == EUnit && a.U != nil && (t.TacRole == tacRoleHQ || t.TacRole == tacRoleHQTower) && tacSiegeLine(a.U) {
		dmg *= tacSiegeHQMul // 3차: 포대·공성 무기는 본부와 본부 방어탑에 더 큰 피해를 준다
	}
	if a != nil && (a.TacRole == tacRoleHQ || a.TacRole == tacRoleHQTower) && g.tacIsolated(a.Owner) {
		dmg *= tacIsolatedFireMul // 3차: 고립된 본부와 그 방어탑은 사격도 약해진다
	}
	dmg = g.tacCombatMods(a, t, dmg, st)
	if a != nil && a.Squad != 0 && a.Owner != t.Owner {
		if sq := g.Tac.Squads[a.Squad]; sq != nil {
			xp := math.Min(dmg, math.Max(0, t.HP+t.Shield))
			if t.T == EBuilding {
				xp *= tacXPBldMul
			}
			sq.XP += xp
		}
	}
	if t.Squad != 0 {
		if sq := g.Tac.Squads[t.Squad]; sq != nil {
			sq.hurtT = g.Time
		}
	}
	return dmg
}

// tacIsolated: 2차 — 플레이어 편이 승리 거점을 하나도 갖지 못했는데 상대 편은 하나 이상 가졌는가(본부가 고립되었는가).
func (g *Game) tacIsolated(pid int) bool {
	if pid < 0 || pid >= len(g.P) {
		return false
	}
	team := teamOf(g.P[pid])
	mine, foe := 0, 0
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		if pt.Kind != tacVictory || pt.Owner < 0 {
			continue
		}
		if teamOf(g.P[pt.Owner]) == team {
			mine++
		} else {
			foe++
		}
	}
	return mine == 0 && foe > 0
}

// tacHQMul: 본부가 받는 피해 배율(고립되면 더 크다).
func (g *Game) tacHQMul(hq *Ent) float64 {
	if g.tacIsolated(hq.Owner) {
		return tacHQIsolatedMul
	}
	return tacHQDamageMul
}

// tacSquadCap: 분대 한도.
func (g *Game) tacSquadCap(p *Player) int {
	_, n := g.tacTeamPoints(teamOf(p))
	return min(tacSquadCapMax, tacSquadCapBase+tacSquadCapTier*max(0, p.Age-1)+n)
}

// tacPop: 인구 대신 분대 수를 센다(지휘관 제외, 생산 중인 분대 포함).
func (g *Game) tacPop() {
	for _, p := range g.P {
		p.Pop, p.PopCap = 0, g.tacSquadCap(p)
	}
	for _, sq := range g.Tac.Squads {
		if !sq.Hero && sq.Owner < len(g.P) {
			g.P[sq.Owner].Pop++
		}
	}
	for _, e := range g.Kuli {
		if e.Dead || e.T != EBuilding || e.Owner < 0 {
			continue
		}
		for _, q := range e.BQueue {
			if q.Unit != 0 && !q.Hero && q.Prog > 0 {
				g.P[e.Owner].Pop++
				break
			}
		}
	}
}

// tacQueued: 생산 예약된 분대 수.
func (g *Game) tacQueued(pid int) int {
	n := 0
	for _, e := range g.Kuli {
		if e.Dead || e.T != EBuilding || e.Owner != pid {
			continue
		}
		for _, q := range e.BQueue {
			if q.Unit != 0 && !q.Hero {
				n++
			}
		}
	}
	return n
}

func (g *Game) tacSquadCount(pid int) int {
	n := 0
	for _, sq := range g.Tac.Squads {
		if sq.Owner == pid && !sq.Hero {
			n++
		}
	}
	return n
}

// ---- 지도 목록 연결(지도 목록 구현이 다른 판은 이 세 함수만 바꾼다) ----

func tacListed(key string) bool { return !sfOnly || mapListed[key] }

func tacCanonMap(key string) string { return canonMapKey(key) }

// tacPickerKey: 다른 지도를 무작위로 고르는 목록 항목.
func tacPickerKey(key string) bool {
	switch key {
	case "randommap", "randomwater", "randomreal", "p_random", "megarandom":
		return true
	}
	return false
}

// ---- 저장·불러오기 연결(저장 코드에서 부르는 세 함수) ----

// tacLoadState: 저장된 전술 전투 상태를 되돌린다. 기존 모드·캠페인·옛 저장 파일이면 아무 일도 하지 않는다.
func (g *Game) tacLoadState(st *TacState, camp bool) {
	if st == nil || g.S.Mode != tacMode || camp {
		return
	}
	g.Tac = st
	if g.Tac.Squads == nil {
		g.Tac.Squads = map[int]*TacSquad{}
	}
	if g.Tac.Score == nil {
		g.Tac.Score = map[int]float64{}
	}
}

// tacLoadBldStats: 본부·방어탑 능력치(전술 역할이 없으면 그대로).
func (g *Game) tacLoadBldStats(e *Ent) *Stats {
	if e.TacRole != 0 && g.Tac != nil {
		return tacBldStats(e, e.St)
	}
	return e.St
}

func (g *Game) tacLoadDone() {
	if g.Tac != nil {
		g.tacRefreshSquads()
	}
}
