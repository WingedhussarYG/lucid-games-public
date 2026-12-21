package main

import (
	"math"
	"sort"
)

// 전술 전투 모드(스커미시 전용).
// 주민·채집 없이 본부(문명 기념물)와 거점을 두고 분대 단위로 싸운다.
// 상대 승리 점수를 0으로 만들거나 상대 본부를 파괴하면 이긴다.
// g.Tac 이 nil 이면 이 파일의 코드는 아무 일도 하지 않는다(기존 모드·캠페인·옛 저장 파일은 그대로).

const tacMode = "tactical"

// 건물의 전술 역할(Ent.TacRole)
const (
	tacRoleHQ      = 1 // 본부
	tacRoleHQTower = 2 // 본부 방어탑
	tacRoleFwd     = 3 // 전진기지
)

// 거점 종류
const (
	tacSupply = iota
	tacStrategic
	tacVictory
	tacWatch    // 감시탑: 주인 편에게 둘레 시야를 준다(2차)
	tacHospital // 치료소: 둘레의 주인 편 분대를 치료한다(2차)
	tacKinds
)

var tacPointNames = [tacKinds]string{"보급 거점", "전략 거점", "승리 거점", "감시탑", "치료소"}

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
	// 2차(저장 파일에 없으면 0: 사기 가득, 진형 없음 — 1차 저장 파일과 같다)
	MorLoss float64 // 잃은 사기(사기 = 100 - MorLoss)
	Broken  bool    // 사기가 꺾여 스스로 퇴각하는 중
	Form    int     // 진형: 0 없음, 1 방패벽, 2 쐐기
	members []*Ent
	// 그때그때 다시 계산하는 값
	lx, ly  float64 // 마지막 위치
	lastN   int     // 지난번에 센 인원(사상자 계산)
	cmdNear bool    // 지휘관이 곁에 있음
	cover   int     // 분대의 엄폐 단계
	flankT  float64 // 마지막으로 측후방을 맞은 시각
	flankK  int     // 1 측면, 2 후방
	meleeT  float64 // 마지막 근접 타격 시각(쐐기 돌격)
	chargeT float64 // 돌격 효과가 끝나는 시각
	// 컴퓨터 지휘
	job    int
	jobPt  int
	icpt   int // 컴퓨터 5차: 요격 중 맞서는 적 분대 번호(0 없음)
	jobT   float64
	jobX   float64
	jobY   float64
	hurtT  float64
	lastHP float64
	flank  int     // 우회 중: 0 아님, 1 옆으로 도는 중, 2 뒤에서 들이치는 중
	spotT  float64 // 엄폐 자리를 고른 시각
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
	order     []*TacSquad
}

func newTacState() *TacState {
	return &TacState{Squads: map[int]*TacSquad{}, Score: map[int]float64{}}
}

func (g *Game) tactical() bool { return g.Tac != nil }

// ---- 설정 ----

// tacMapOK: 전술 전투는 육지 위주의 지도에서만 한다.
func tacMapOK(key string) bool {
	d := mapDefOf(key)
	if d.Key != key || d.Mask != nil || d.Naval || d.Island || d.Nomad || d.NoLink {
		return false
	}
	return d.Cat == "표준" || d.Cat == "숲·닫힌 지형"
}

func tacMaps() []MapType {
	var out []MapType
	for _, m := range mapPickTypes {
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
	if !tacMapOK(s.MapType) {
		ms := tacMaps()
		i := int(s.Seed % int64(len(ms)))
		if i < 0 {
			i = -i
		}
		s.MapType = ms[i].Key
	}
	s.StartAge, s.Turbo, s.RandStart = 0, false, false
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

func (g *Game) tacPlaceStart(p *Player, s Pt) {
	m := g.Map
	sz := bldSize(p.Civ, BWonder)
	cx := clampi(s.X+2, sz/2+5, m.W-sz/2-6)
	cy := clampi(s.Y+2, sz/2+5, m.H-sz/2-6)
	g.tacClear(cx, cy, sz/2+6)
	ox, oy := cx-sz/2, cy-sz/2
	hq := g.PlaceBuilding(p.ID, BWonder, ox, oy, true)
	g.tacSetRole(hq, tacRoleHQ)
	// 본부 방어탑: 네 귀퉁이 바깥
	n := 0
	for _, o := range [][2]int{{-3, -3}, {sz + 2, -3}, {-3, sz + 2}, {sz + 2, sz + 2}} {
		if n >= tacHQTowers {
			break
		}
		x, y := ox+o[0], oy+o[1]
		if g.canPlaceFree(x, y, 1) {
			g.tacSetRole(g.PlaceBuilding(p.ID, BTower, x, y, true), tacRoleHQTower)
			n++
		}
	}
	p.Res = [4]float64{tacStartSupply, 0, tacStartStrategic, tacStartCommand}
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
	}
}

// tacBldStats: 본부와 본부 방어탑은 훨씬 튼튼하고 스스로 공격한다.
func tacBldStats(b *Ent, s *Stats) *Stats {
	switch b.TacRole {
	case tacRoleHQ:
		s.HP *= tacHQHPMul
		s.MA += tacHQArmor
		s.PA += tacHQArmor
		s.Armors[4] += tacHQArmor
		s.Armors[3] += tacHQArmor
		s.Atk, s.Rng, s.MinR, s.Reload = tacHQAtk, tacHQRange, 0, 2
		s.Attacks = map[int]float64{3: tacHQAtk}
		s.LOS = math.Max(s.LOS, tacHQRange+2)
	case tacRoleHQTower:
		s.HP *= tacTowerHPMul
		s.Atk *= tacTowerAtkMul
		for k := range s.Attacks {
			s.Attacks[k] *= tacTowerAtkMul
		}
		s.MA += tacTowerArmor
		s.PA += tacTowerArmor
		s.Armors[4] += tacTowerArmor
		s.Armors[3] += tacTowerArmor
		s.Rng += tacTowerRangeAdd
		s.LOS += tacTowerRangeAdd
		s.MinR = 0
	}
	return s
}

func (g *Game) tacHQ(pid int) *Ent {
	if t := g.Tac; t != nil && pid < len(t.hq) && t.hq[pid] != nil && !t.hq[pid].Dead {
		return t.hq[pid]
	}
	for _, e := range g.Ents {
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

// tacSetup: 시대(기술 1단계), 지휘관, 시작 분대, 거점.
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
		dx, dy := c-hq.CX(), c-hq.CY()
		d := math.Max(1, math.Hypot(dx, dy))
		dx, dy = dx/d, dy/d
		r := float64(hq.fw())/2 + 4
		fx, fy := hq.CX()+dx*r, hq.CY()+dy*r
		hq.Rally, hq.RX, hq.RY = true, fx+dx*2, fy+dy*2
		if uid := tacCommanderID(p.Civ); uid != 0 {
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

// tacStartRank: 시작 분대는 보병, 궁병 순으로 고른다.
func tacStartRank(o tacUnitOpt) int {
	switch GD.Units[o.UID].Cat {
	case "infantry":
		return 0
	case "archer":
		return 1
	}
	return 2
}

// tacSyncLines: 기술 단계가 오르면 모든 병종 계열이 그 단계의 유닛으로 바뀐다(따로 연구하지 않는다).
func (g *Game) tacSyncLines(p *Player) {
	changed := false
	for _, l := range LinesFor(p.Civ) {
		for p.Tier[l.Key]+1 < len(l.Tiers) && l.Ages[p.Tier[l.Key]+1] <= p.Age {
			p.Tier[l.Key]++
			ti := p.Tier[l.Key]
			uid := l.Tiers[ti][0]
			for _, e := range g.Ents {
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
	// 단계에 묶인 선행 연구(바퀴, 화약)
	if !g.loading {
		if p.Age >= 2 && p.Civ.HasTech(96028) && !p.Techs[96028] {
			g.researchDone(p, QItem{Tech: 96028})
		}
		id := 47
		if p.Civ.ancientArms() {
			id = techArrowheads
		}
		if p.Age >= 3 && p.Civ.HasTech(id) && !p.Techs[id] {
			g.researchDone(p, QItem{Tech: id})
		}
	}
	if changed {
		g.refreshStats(p)
	}
}

// ---- 거점 배치 ----

// 플레이어마다 같은 상대 위치에 놓는 거점: 본부→지도 가운데 방향(앞)과 그 왼쪽(옆) 거리, 본부~가운데 거리에 대한 비율.
var tacSlots = []struct {
	Fwd, Side float64
	Kind      int
}{
	{0.34, 0.26, tacSupply},
	{0.80, -0.50, tacStrategic},
	{0.62, 0.62, tacVictory},
	{0.12, -0.42, tacSupply},
}

// 특수 거점(2차)도 같은 방식으로 플레이어마다 하나씩 놓는다. 거점 수 한도(tacMaxPoints)를 넘으면 놓지 않는다.
var tacSpecialSlots = []struct {
	Fwd, Side float64
	Kind      int
}{
	{0.66, 0.12, tacWatch},
	{0.42, -0.24, tacHospital},
}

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
	for k > 1 && 1+len(hqs)*k > 9 {
		k--
	}
	type cand struct {
		x, y float64
		kind int
	}
	groups := [][]cand{{{c, c, tacVictory}}}
	slots := append(tacSlots[:k:k], tacSpecialSlots...)
	for s, sl := range slots {
		if s >= k && 1+len(hqs)*(s+1) > tacMaxPoints {
			break
		}
		var grp []cand
		for _, hq := range hqs {
			dx, dy := c-hq.CX(), c-hq.CY()
			l := math.Hypot(dx, dy)
			if l < 1 {
				continue
			}
			dx, dy = dx/l, dy/l
			x := hq.CX() + dx*sl.Fwd*l - dy*sl.Side*l
			y := hq.CY() + dy*sl.Fwd*l + dx*sl.Side*l
			grp = append(grp, cand{math.Max(7, math.Min(n-8, x)), math.Max(7, math.Min(n-8, y)), sl.Kind})
		}
		groups = append(groups, grp)
	}
	// 자리 고르기 → 통행 검사. 한 플레이어의 거점을 놓지 못하면 공평하도록 그 묶음 전체를 뺀다.
	for _, grp := range groups {
		for _, cd := range grp {
			g.tacClear(int(cd.x), int(cd.y), 3)
		}
	}
	reach := g.tacReach(hqs[0])
	var placed []cand
	for _, grp := range groups {
		ok := true
		var got []cand
		for _, cd := range grp {
			x, y, found := tacNearestReach(m, reach, int(cd.x), int(cd.y), 12)
			if !found {
				ok = false
				break
			}
			cd.x, cd.y = float64(x)+0.5, float64(y)+0.5
			for _, o := range append(append([]cand{}, placed...), got...) {
				if math.Hypot(o.x-cd.x, o.y-cd.y) < 9 {
					ok = false
				}
			}
			for _, hq := range hqs {
				if math.Hypot(hq.CX()-cd.x, hq.CY()-cd.y) < float64(hq.fw())/2+8 {
					ok = false
				}
			}
			got = append(got, cd)
		}
		if ok {
			placed = append(placed, got...)
		}
	}
	for _, cd := range placed {
		pt := TacPoint{X: cd.x, Y: cd.y, Kind: cd.kind, Owner: -1, CapBy: -1}
		if e := g.AddNature(NMonument, int(cd.x), int(cd.y), 0); e != nil {
			pt.EntID = e.ID
		}
		g.Tac.Points = append(g.Tac.Points, pt)
	}
}

// tacReach: 본부 옆에서 걸어서 닿는 칸.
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

// tacNearestReach: (x,y)에서 가장 가까운, 둘레 3×3이 모두 닿는 칸.
func tacNearestReach(m *Map, reach []bool, x, y, maxR int) (int, int, bool) {
	ok := func(cx, cy int) bool {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if !m.In(cx+dx, cy+dy) || !reach[m.I(cx+dx, cy+dy)] {
					return false
				}
			}
		}
		return cx >= 5 && cy >= 5 && cx < m.W-5 && cy < m.H-5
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
	for _, e := range g.Ents {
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
		}
	}
	g.tacRefreshSquads()
	g.tacCaptureTick(dt)
	g.tacVisionTick()
	g.tacIncomeTick(dt)
	g.tacSquadTick(dt)
	g.tacMoraleTick(dt)
	g.tacTierTick(dt)
	if !g.S.Sandbox && !g.Over {
		g.tacScoreTick(dt)
	}
}

// tacBuildStep: 일꾼이 없으므로 토대는 스스로 올라간다.
func (g *Game) tacBuildStep(b *Ent, dt float64) {
	p := g.P[b.Owner]
	sec := tacBuildSec
	switch b.BK {
	case BTower:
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
			if o.T != EUnit || o.Owner < 0 || o.Owner >= 8 || o.In != 0 || o.tacRet || !o.IsMilitary() || !o.Alive() {
				return false
			}
			if math.Hypot(o.X-pt.X, o.Y-pt.Y) > tacCaptureRadius {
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
		g.msg(Tf("%s이(가) %s을(를) 점령했습니다.", p.Name, tacPointNames[pt.Kind]), p.Color)
	} else if g.Allied(pid, g.Human) {
		g.msg(Tf("%s을(를) 빼앗겼습니다!", tacPointNames[pt.Kind]), hexc(0xff9070))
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

// tacIncome: 플레이어의 초당 수입(보급, 전략 물자, 지휘력).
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

// tacComeback: 열세 보정 정도(0~1). 선두 팀과 승리 점수 차가 크게 벌어진 편은 점수가 조금 천천히 줄고 보충이 조금 싸진다.
func (g *Game) tacComeback(team int) float64 {
	t := g.Tac
	best := t.Score[team]
	for _, p := range g.P {
		if !p.Defeated {
			best = math.Max(best, t.Score[teamOf(p)])
		}
	}
	return clamp01((best - t.Score[team] - tacComebackGap) / (tacComebackFull - tacComebackGap))
}

// tacNearPoint: 플레이어 편이 가진 그 종류의 거점이 (x,y)에서 r 칸 안에 있는지.
func (g *Game) tacNearPoint(p *Player, kind int, x, y, r float64) bool {
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		if pt.Kind == kind && pt.Owner >= 0 && teamOf(g.P[pt.Owner]) == teamOf(p) && math.Hypot(pt.X-x, pt.Y-y) <= r {
			return true
		}
	}
	return false
}

// tacVisionTick: 감시탑을 가진 편은 그 둘레를 본다. 시야 갱신(updateVisibility) 바로 뒤에 불린다.
func (g *Game) tacVisionTick() {
	g.fast.sight++
	m := g.Map
	r := int(math.Ceil(tacWatchVision))
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		if pt.Kind != tacWatch || pt.Owner < 0 {
			continue
		}
		owner := g.P[pt.Owner]
		for _, q := range g.P {
			if q.Visible == nil || q.ID != owner.ID && !(q.Team == owner.Team && owner.Team != 0) {
				continue
			}
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					x, y := int(pt.X)+dx, int(pt.Y)+dy
					if float64(dx*dx+dy*dy) > tacWatchVision*tacWatchVision+0.5 || !m.In(x, y) {
						continue
					}
					q.Visible[m.I(x, y)] = true
					q.Explored[m.I(x, y)] = true
				}
			}
		}
	}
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
			why = Tf("%s의 본부가 파괴되었습니다.", p.Name)
			g.defeat(p, "본부가 파괴되었습니다.")
		case t.Score[teamOf(p)] <= 0:
			why = Tf("%s의 승리 점수가 0이 되었습니다.", p.Name)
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
		p.invalidate()
		g.refreshStats(p)
		g.tacSyncLines(p)
		g.ageBuildings(p)
		if p.ID == g.Human {
			g.sndAlert(sFanfare, p.ID)
		}
		g.msg(Tf("%s: 기술 %d단계에 도달했습니다.", p.Name, p.Age), p.Color)
	}
}

// ---- 건설 규칙 ----

func (g *Game) tacCanBuildKind(p *Player, k BKind) (bool, string) {
	if p == nil || p.Civ == nil {
		return false, "이 문명은 지을 수 없음"
	}
	c, ok := tacBldCost[k]
	_ = c
	if !ok || (k != BTownCenter && !p.Civ.HasBuilding(bdefs[k].DataID)) {
		return false, "이 문명은 지을 수 없음"
	}
	if g.tacHQ(p.ID) == nil {
		return false, "본부 필요"
	}
	if tier := tacBldTier[k]; p.Age < tier {
		return false, Tf("기술 %d단계 필요", tier)
	}
	n := g.count(p.ID, func(e *Ent) bool { return e.T == EBuilding && e.BK == k && e.TacRole != tacRoleHQTower })
	limit := tacMaxPerBuilding
	switch k {
	case BTower:
		limit = tacMaxTowers
	case BTownCenter:
		limit = tacMaxFwdBases
	}
	if n >= limit {
		return false, Tf("최대 %d개", limit)
	}
	return true, ""
}

// tacSiteOK: 생산 건물은 본부 둘레, 방어탑은 본부나 점령한 거점 둘레, 전진기지는 점령한 거점 둘레에만.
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
		if pt.Owner >= 0 && g.Allied(pt.Owner, p.ID) && teamOf(g.P[pt.Owner]) == teamOf(p) && d <= tacBuildRadiusPt {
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
	case BTower:
		return nearPt || nearHQ
	}
	return nearHQ
}

func tacBuildingCost(k BKind) Cost { return tacBldCost[k] }

// tacBldName: 전술 역할이 있는 건물의 이름.
func tacBldName(e *Ent) string {
	switch e.TacRole {
	case tacRoleHQ:
		if g := nameGame; g != nil && e.Owner >= 0 && e.Owner < len(g.P) {
			return "본부" + " (" + g.P[e.Owner].Civ.Wonder.Name + ")"
		}
		return "본부"
	case tacRoleHQTower:
		return "본부 방어탑"
	case tacRoleFwd:
		return "전진기지"
	}
	return ""
}

// tacDamage: 본부는 피해를 덜 받고, 퇴각 중인 분대도 덜 받는다. 준 피해는 분대 경험치가 된다.
// 2차: 엄폐·방패벽·측후방·쐐기 돌격과 사기(tacCombatMods). st 는 공격 능력치(날아온 공격인지 가린다).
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
	if a != nil && (a.TacRole == tacRoleHQ || a.TacRole == tacRoleHQTower) && g.tacIsolated(a.Owner) {
		dmg *= tacIsolatedFireMul // 고립된 본부와 그 방어탑은 사격도 약해진다
	}
	dmg = g.tacCombatMods(a, t, dmg, st)
	if a != nil && a.Squad != 0 && a.Owner != t.Owner {
		if sq := g.Tac.Squads[a.Squad]; sq != nil {
			xp := math.Min(dmg, math.Max(0, t.HP))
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
	for _, e := range g.Ents {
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
	for _, e := range g.Ents {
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

// ---- 저장·불러오기 연결(save.go에서 부르는 세 함수) ----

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

func (g *Game) tacLoadBldStats(e *Ent) *Stats {
	if e.TacRole != 0 && g.Tac != nil {
		return tacBldStats(e, e.St)
	}
	return e.St
}

func (g *Game) tacLoadDone() {
	if g.Tac != nil {
		g.restoreAncientSquads()
		g.tacRefreshSquads()
	}
}

// tacIsolated: 3차 — 플레이어 편이 승리 거점을 하나도 갖지 못했는데 상대 편은 하나 이상 가졌는가(본부가 고립되었는가).
// 고립된 본부는 피해를 더 받고, 그 방어탑도 더 잘 무너지며, 둘 다 사격이 약해진다(이긴 판을 본부 파괴로 끝낼 수 있게).
func (g *Game) tacIsolated(pid int) bool {
	if g.Tac == nil || pid < 0 || pid >= len(g.P) {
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
