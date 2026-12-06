package main

import (
	"math"
	"sort"
)

// 전술 전투 컴퓨터 지휘 5차: 정찰·요격·견제(거점 줄다리기).
//
// 컴퓨터는 자기 시야(VisibleTo, 지도 전체를 보지 않는다)에 든 적 분대를 편성 때마다 기억해 두고, 지난 편성과의 위치 차이로
// 움직이는 방향을 어림해 어느 거점으로 가는지 고른다(가는 방향과 거점 방향이 거의 같고 가까운 곳, 이미 점령 반경 안이면 그 거점).
// 위협의 무게는 분대 전력 × 거점 값어치(내 거점이면 더, 점령 중이면 더) ÷ 도착까지 남은 시간이다.
//
//   - 정찰: 빠른 분대 하나(거점 3~4개에 하나, 병력이 적으면 그보다 적게)가 내 거점 앞, 적이 올 길목을 돌며 시야를 넓힌다.
//   - 요격: 내 거점으로 가는 적 분대에는 가까운 빈 분대를 보내 점령을 시작하기 전에 길목에서 맞선다.
//     전력이 엇비슷하거나 앞설 만큼만 보낸다(모자라면 보내지 않는다). 다만 내 거점이 점령당하는 중이면 조금 모자라도 지킨다.
//     원거리 분대는 맞서다 수가 크게 밀리면 거점 쪽으로 물러나며 쏜다. 요격에는 병력의 3분의 1까지만 쓴다.
//   - 견제: 적 분대가 거점으로 밀고 오면, 빠른 분대(보통 1, 어려움 이상 2)를 적이 약하게 지키는 적 거점으로 보내 주의를 나눈다.
//   - 탈환: 잃은 지 얼마 안 된 거점에 적이 보이지 않으면(지키던 적이 떠났으면) 다시 빼앗는 값어치를 크게 높이고,
//     보통 이상은 적이 비워 둔 적 거점도 더 노린다.
//
// 본부 공격 규칙(모든 거점을 가졌을 때만, 하나라도 잃으면 그만둔다), 공성 ×2, 플레이어 규칙은 그대로다.
// 난이도: 쉬움은 내 거점을 점령하는 적만 하나씩 막고 정찰·견제를 하지 않는다. 보통은 정찰 하나, 견제 하나.
// 어려움 이상은 정찰을 더 두고, 더 멀리서 더 적은 우세로도 요격하며, 견제 분대를 둘까지 보낸다.

const (
	tacJobScout     = 100 + iota // 정찰(jobPt: 순찰 지점 번호)
	tacJobIntercept              // 요격(jobPt: 지키려는 거점, sq.icpt: 맞서는 적 분대)
)

const (
	tacIcptSeenSec   = 8.0  // 이보다 오래된 위치 기억으로는 움직임을 어림하지 않는다
	tacIcptHeadCos   = 0.75 // 가는 방향과 거점 방향의 코사인이 이 이상이면 그 거점으로 간다고 본다
	tacIcptRange     = 45.0 // 이보다 먼 거점으로 가는 것은 아직 위협으로 보지 않는다(칸)
	tacIcptLurk      = 8.0  // 서 있는 적 분대는 점령 반경 + 이 거리 안이면 그 거점을 노린다고 본다
	tacIcptSlack     = 20.0 // 적보다 이만큼(초) 늦게 닿는 분대까지 요격에 보낸다
	tacIcptFallback  = 1.4  // 원거리 요격 분대는 둘레 적이 제 인원의 이 배를 넘으면 거점 쪽으로 물러난다
	tacIcptRetakeSec = 90.0 // 잃은 지 이 시간 안의 거점은 탈환 값어치를 높인다
	tacIcptScoutWP   = 9.0  // 정찰 순찰 지점: 거점에서 적 본부 쪽으로 이만큼 나간 길목
	tacIcptShare     = 0.34 // 병력의 이 몫 넘게는 요격에 쓰지 않는다(거점을 빼앗을 힘을 남긴다)
	tacIcptRecount   = 30.0 // 같은 적 분대를 이 시간 안에 다시 맞으면 새 요격으로 세지 않는다(측정용)
	tacIcptWeakMul   = 1.6  // 적이 비워 둔 적 거점의 값어치(보통 이상)
)

// tacIcptMem: 컴퓨터 한 명이 편성 사이에 기억하는 값(저장하지 않는다).
type tacIcptMem struct {
	seen    map[int]tacSeen // 적 분대 → 마지막으로 본 위치
	engaged map[int]float64 // 요격을 맡긴 적 분대 → 마지막으로 맡긴 시각
	owner   []int           // 거점마다 지난 편성 때 주인 팀(-1 중립)
	lostT   []float64       // 거점마다 내 편이 잃은 시각
	raiders map[int]int     // 견제 분대 → 맡은 적 거점
	started int             // 시작한 요격 수(측정용)
	raids   int             // 보낸 견제 수(측정용)
}

type tacSeen struct{ x, y, t float64 }

// tacThreat: 거점으로 가는(또는 이미 점령 반경 안에 있는) 보이는 적 분대.
type tacThreat struct {
	foe        *TacSquad
	pt         int
	x, y       float64 // 보이는 인원의 가운데
	vx, vy     float64 // 어림한 속도(칸/초)
	str        float64 // 보이는 인원의 전력(분대 하나 = 1)
	eta        float64 // 거점까지 어림 시간(초)
	cap, owned bool    // 점령 반경 안인가, 거점이 내 편 것인가
	w          float64
}

func (g *Game) tacIcptOf(pid int) *tacIcptMem {
	if g.Tac.icpt == nil {
		g.Tac.icpt = map[int]*tacIcptMem{}
	}
	m := g.Tac.icpt[pid]
	if m == nil {
		m = &tacIcptMem{seen: map[int]tacSeen{}, engaged: map[int]float64{}}
		g.Tac.icpt[pid] = m
	}
	if len(m.owner) != len(g.Tac.Points) {
		m.owner, m.lostT = make([]int, len(g.Tac.Points)), make([]float64, len(g.Tac.Points))
		for i := range g.Tac.Points {
			m.owner[i], m.lostT[i] = g.tacPointTeam(i), -1e9
		}
	}
	return m
}

func (g *Game) tacPointTeam(i int) int {
	if o := g.Tac.Points[i].Owner; o >= 0 {
		return teamOf(g.P[o])
	}
	return -1
}

// tacSqStr: 분대 전력(분대 하나 = 1, 지휘관 1). 적 분대는 보이는 인원만 센다(vis 가 nil 이면 모두).
func tacSqStr(g *Game, sq *TacSquad, vis *Player) float64 {
	if sq.Hero {
		return 1
	}
	hp, full := 0.0, 0.0
	for _, e := range sq.alive() {
		if e.St == nil || e.St.HP <= 0 {
			continue
		}
		if full == 0 {
			full = e.St.HP * float64(max(sq.Size, 1))
		}
		if vis == nil || g.VisibleTo(vis, e) {
			hp += e.HP
		}
	}
	if full == 0 {
		return 0
	}
	return math.Min(1, hp/full)
}

func tacSqSpeed(sq *TacSquad) float64 {
	if ms := sq.alive(); len(ms) > 0 && ms[0].St != nil && ms[0].St.Spd > 0 {
		return ms[0].St.Spd
	}
	return 1
}

func tacSqRanged(sq *TacSquad) bool {
	ms := sq.alive()
	return !sq.Hero && len(ms) > 0 && ms[0].St != nil && ms[0].St.Rng > 2.5
}

// tacThreats: 보이는 적 분대 가운데 거점을 노리는 것(무게가 큰 것부터). 위치 기억(m.seen)도 고친다.
func (a *AI) tacThreats(g *Game, p *Player, m *tacIcptMem) []tacThreat {
	team := teamOf(p)
	var out []tacThreat
	live := map[int]bool{}
	for _, sq := range g.Tac.order {
		if sq.Owner < 0 || !p.Enemy(sq.Owner) || sq.Retreat {
			continue
		}
		sx, sy, n := 0.0, 0.0, 0
		for _, e := range sq.alive() {
			if e.In == 0 && g.VisibleTo(p, e) {
				sx, sy, n = sx+e.X, sy+e.Y, n+1
			}
		}
		if n == 0 {
			continue
		}
		live[sq.ID] = true
		x, y := sx/float64(n), sy/float64(n)
		vx, vy := 0.0, 0.0
		if s, ok := m.seen[sq.ID]; ok && g.Time > s.t && g.Time-s.t <= tacIcptSeenSec {
			vx, vy = (x-s.x)/(g.Time-s.t), (y-s.y)/(g.Time-s.t)
		}
		m.seen[sq.ID] = tacSeen{x, y, g.Time}
		foeTeam := teamOf(g.P[sq.Owner])
		spd := math.Hypot(vx, vy)
		best, beta, bcap := -1, math.Inf(1), false
		for i := range g.Tac.Points {
			pt := &g.Tac.Points[i]
			if g.tacPointTeam(i) == foeTeam {
				continue // 제 편 거점으로 가는 것은 위협이 아니다
			}
			d := math.Hypot(pt.X-x, pt.Y-y)
			eta, cp := math.Inf(1), false
			switch {
			case d <= tacCaptureRadius+1:
				eta, cp = 0, true
			case spd > 0.3 && d <= tacIcptRange:
				if c := (vx*(pt.X-x) + vy*(pt.Y-y)) / (spd * d); c >= tacIcptHeadCos {
					eta = d / spd / c
				}
			case spd <= 0.3 && d <= tacCaptureRadius+tacIcptLurk:
				eta = d / math.Max(0.5, tacSqSpeed(sq))
			}
			if eta < beta {
				best, beta, bcap = i, eta, cp
			}
		}
		if best < 0 {
			continue
		}
		pt := &g.Tac.Points[best]
		th := tacThreat{foe: sq, pt: best, x: x, y: y, vx: vx, vy: vy, str: tacSqStr(g, sq, p), eta: beta, cap: bcap,
			owned: g.tacPointTeam(best) == team}
		th.w = math.Max(0.2, th.str) * tacKindWeight[pt.Kind] / (1 + th.eta/20)
		if th.owned {
			th.w *= 1.6
		}
		if th.cap {
			th.w *= 2
		}
		out = append(out, th)
	}
	for id := range m.seen {
		if !live[id] {
			delete(m.seen, id)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].w > out[j].w })
	return out
}

// tacIcptParams: 난이도별 요격 성향. parity: 맞서려면 필요한 전력 비, maxN: 위협 하나에 보내는 분대 수,
// eta: 이 시간 안에 닿을 위협만(내 거점으로 오는 적만 막는다. 중립 거점 다툼은 보통 편성에 맡긴다),
// scouts: 정찰 분대 상한, raiders: 적이 거점 하나에 몰릴 때 약한 적 거점을 치러 보내는 견제 분대 수(0 안 함).
func (a *AI) tacIcptParams() (parity float64, maxN int, eta float64, scouts, raiders int) {
	switch clampi(a.Diff, 0, 3) {
	case 0:
		return 1.2, 1, 0, 0, 0
	case 1:
		return 1.0, 2, 30, 1, 1
	case 2:
		return 0.9, 3, 45, 3, 2
	}
	return 0.85, 3, 60, 4, 2
}

// tacIcptSpot: 요격 분대가 적을 맞을 자리. 점령 중이면 적 자리, 아니면 거점에서 적 쪽 길목(점령 반경 밖).
// 적보다 늦게 닿을 분대는 거점 가장자리에서 맞는다.
func tacIcptSpot(g *Game, sq *TacSquad, th *tacThreat) (float64, float64) {
	if th.cap {
		return th.x, th.y
	}
	pt := &g.Tac.Points[th.pt]
	dx, dy := th.x-pt.X, th.y-pt.Y
	d := math.Max(0.01, math.Hypot(dx, dy))
	r := math.Min(d, math.Max(tacCaptureRadius+3, 0.45*d))
	cx, cy := sq.center()
	if math.Hypot(cx-(pt.X+dx/d*r), cy-(pt.Y+dy/d*r))/tacSqSpeed(sq) > th.eta {
		r = math.Min(d, tacCaptureRadius+1)
	}
	return pt.X + dx/d*r, pt.Y + dy/d*r
}

// tacPlanIntercepts: 위협마다 맞설 분대를 고른다(결과: 분대 → 위협 번호). 이미 그 적을 맡은 분대는 그대로 둔다.
// 순수 계산(명령은 내리지 않는다): 시험에서 직접 부른다.
func (a *AI) tacPlanIntercepts(g *Game, threats []tacThreat, pool []*TacSquad) map[*TacSquad]int {
	parity, maxN, maxEta, _, _ := a.tacIcptParams()
	out := map[*TacSquad]int{}
	limit := max(1, int(math.Ceil(float64(len(pool))*tacIcptShare)))
	if a.Diff <= 0 {
		limit = 1
	}
	used := 0
	for k := range threats {
		th := &threats[k]
		if used >= limit {
			break
		}
		if !th.owned || a.Diff <= 0 && !th.cap || !th.cap && th.eta > maxEta {
			continue
		}
		need := math.Max(0.35, th.str) * parity
		var grp []*TacSquad
		have := 0.0
		// 이미 맡은 분대부터
		for _, sq := range pool {
			if _, ok := out[sq]; !ok && sq.job == tacJobIntercept && sq.icpt == th.foe.ID {
				grp, have = append(grp, sq), have+tacSqStr(g, sq, nil)
			}
		}
		pt := &g.Tac.Points[th.pt]
		type cand struct {
			sq *TacSquad
			t  float64
		}
		var cs []cand
		for _, sq := range pool {
			if _, ok := out[sq]; ok || sq.job == tacJobIntercept && sq.icpt == th.foe.ID {
				continue
			}
			if sq.job == tacJobIntercept && sq.icpt != 0 && sq.icpt != th.foe.ID {
				continue // 다른 적을 맡은 분대는 빼앗지 않는다(그 위협이 더 무겁다)
			}
			x, y := tacIcptSpot(g, sq, th)
			cx, cy := sq.center()
			t := math.Hypot(cx-x, cy-y) / tacSqSpeed(sq)
			if !th.cap && t > th.eta+tacIcptSlack || th.cap && math.Hypot(cx-pt.X, cy-pt.Y) > tacIcptRange {
				continue
			}
			cs = append(cs, cand{sq, t})
		}
		sort.SliceStable(cs, func(i, j int) bool { return cs[i].t < cs[j].t })
		for _, c := range cs {
			if have >= need || len(grp) >= maxN || used+len(grp) >= limit {
				break
			}
			grp, have = append(grp, c.sq), have+tacSqStr(g, c.sq, nil)
		}
		// 모자라면 보내지 않는다. 내 거점이 점령당하는 중이면 절반만 되어도 지킨다(거점 방어가 먼 거점 공격보다 먼저다).
		if len(grp) == 0 || have < need*0.75 && !(th.cap && th.owned && have >= need*0.5) {
			continue
		}
		for _, sq := range grp {
			out[sq] = k
		}
		used += len(grp)
	}
	return out
}

// tacIntercept: 편성 단계(수비조를 뺀 뒤, 거점 고르기 전)에 부른다. 정찰·요격·견제 분대를 정하고 명령한 뒤 남은 분대를 돌려준다.
// launched: 끝내기에서 이미 본부로 들이쳤다(이때는 분대를 끌어내지 않는다. 기존 규칙과 같다).
func (a *AI) tacIntercept(g *Game, p *Player, hq *Ent, att []*TacSquad, launched bool) []*TacSquad {
	m := g.tacIcptOf(p.ID)
	team := teamOf(p)
	for i := range g.Tac.Points {
		now := g.tacPointTeam(i)
		if m.owner[i] == team && now != team {
			m.lostT[i] = g.Time
		}
		m.owner[i] = now
	}
	threats := a.tacThreats(g, p, m)
	live := map[int]int{}
	for k := range threats {
		live[threats[k].foe.ID] = k
	}
	// 맡은 적이 사라졌거나(죽음·퇴각·시야 밖) 더는 거점을 노리지 않으면 요격을 그만둔다
	for _, sq := range att {
		if sq.job == tacJobIntercept {
			if _, ok := live[sq.icpt]; !ok {
				sq.job, sq.icpt = tacJobNone, 0
			}
		}
	}
	for id, t := range m.engaged {
		if _, ok := live[id]; !ok && g.Time-t > tacIcptRecount {
			delete(m.engaged, id)
		}
	}
	if launched {
		return att
	}
	plan := a.tacPlanIntercepts(g, threats, att)
	var rest []*TacSquad
	for _, sq := range att {
		k, ok := plan[sq]
		if !ok {
			if sq.job == tacJobIntercept {
				sq.job, sq.icpt = tacJobNone, 0
			}
			rest = append(rest, sq)
			continue
		}
		th := &threats[k]
		if _, ok := m.engaged[th.foe.ID]; !ok {
			m.started++
		}
		m.engaged[th.foe.ID] = g.Time
		sq.icpt = th.foe.ID
		pt := &g.Tac.Points[th.pt]
		if tacSqRanged(sq) {
			cx, cy := sq.center()
			if n, _ := a.tacFoes(g, sq, cx, cy, 7); float64(n) > tacIcptFallback*float64(len(sq.alive())) {
				// 수가 크게 밀리면 거점 쪽으로 물러나며 쏜다(다음 편성에서 다시 맞선다)
				dx, dy := cx-pt.X, cy-pt.Y
				d := math.Max(1, math.Hypot(dx, dy))
				x, y := pt.X+dx/d*2, pt.Y+dy/d*2
				sq.job, sq.jobPt, sq.jobX, sq.jobY, sq.jobT, sq.flank = tacJobIntercept, th.pt, x, y, g.Time, 0
				g.tacMove(sq.alive(), x, y, 0)
				continue
			}
		}
		x, y := tacIcptSpot(g, sq, th)
		a.tacSend(g, sq, tacJobIntercept, th.pt, x, y, false)
	}
	rest = a.tacRaid(g, p, m, threats, rest)
	return a.tacScout(g, p, hq, rest)
}

// tacRaid: 적이 거점으로 밀고 오면(가장 많이 몰린 거점을 뺀) 빠른 분대 몇으로 적이 약하게 지키는 다른 거점을 친다.
// 견제 분대는 몰이가 이어지는 동안 그 거점을 맡는다. 몰이가 끝나면 보통 편성으로 돌아간다(하던 점령은 보통 편성이 이어 간다).
func (a *AI) tacRaid(g *Game, p *Player, m *tacIcptMem, threats []tacThreat, rest []*TacSquad) []*TacSquad {
	_, _, _, _, maxR := a.tacIcptParams()
	commit := map[int]int{}
	foeTeam := -1
	for _, th := range threats {
		commit[th.pt]++
		foeTeam = teamOf(g.P[th.foe.Owner])
	}
	busy := -1
	for i, n := range commit {
		if maxR > 0 && (busy < 0 || n > commit[busy] || n == commit[busy] && i < busy) {
			busy = i
		}
	}
	if busy < 0 || foeTeam < 0 || len(rest) < 3 {
		m.raiders = map[int]int{}
		return rest
	}
	if m.raiders == nil {
		m.raiders = map[int]int{}
	}
	// 적 편 거점마다 보이는 지킴이 수
	guards := map[int]int{}
	var cands []int
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		if i == busy || g.tacPointTeam(i) != foeTeam {
			continue
		}
		n := 0
		g.near(pt.X, pt.Y, tacCaptureRadius+4, func(o *Ent) bool {
			if o.T == EUnit && o.Owner >= 0 && p.Enemy(o.Owner) && o.Alive() && o.In == 0 && o.IsMilitary() && g.VisibleTo(p, o) {
				n++
			}
			return false
		})
		if n <= 6 {
			guards[i] = n
			cands = append(cands, i)
		}
	}
	keep := map[int]int{}
	var out []*TacSquad
	used := map[int]bool{}
	for _, sq := range rest {
		if pt, ok := m.raiders[sq.ID]; ok && len(keep) < maxR {
			if _, still := guards[pt]; still {
				keep[sq.ID], used[pt] = pt, true
				a.tacSendPoint(g, sq, tacJobCapture, pt, &g.Tac.Points[pt])
				continue
			}
		}
		out = append(out, sq)
	}
	for len(keep) < maxR && len(out) >= 3 {
		// 아직 맡지 않은 거점 가운데 지킴이가 가장 적은 곳(같으면 가까운 곳)으로 가장 빠른 분대(지휘관 제외)
		k := -1
		fs := 0.0
		for i, sq := range out {
			if !sq.Hero && tacSqSpeed(sq) > fs {
				k, fs = i, tacSqSpeed(sq)
			}
		}
		if k < 0 {
			break
		}
		sq := out[k]
		cx, cy := sq.center()
		best, bd := -1, math.Inf(1)
		for _, i := range cands {
			if used[i] {
				continue
			}
			pt := &g.Tac.Points[i]
			d := math.Hypot(pt.X-cx, pt.Y-cy) + float64(guards[i])*20
			if d < bd {
				best, bd = i, d
			}
		}
		if best < 0 {
			break
		}
		keep[sq.ID], used[best] = best, true
		m.raids++
		a.tacSendPoint(g, sq, tacJobCapture, best, &g.Tac.Points[best])
		out = append(out[:k:k], out[k+1:]...)
	}
	m.raiders = keep
	return out
}

// tacScout: 빠른 분대가 내 거점 앞 길목(적 본부 쪽)을 돌며 시야를 넓힌다. 거점 3~4개에 하나, 병력 5분대에 하나까지.
func (a *AI) tacScout(g *Game, p *Player, hq *Ent, rest []*TacSquad) []*TacSquad {
	_, _, _, cap, _ := a.tacIcptParams()
	n := min(cap, int(math.Round(float64(len(g.Tac.Points))/3.5)), len(rest)/5)
	if n <= 0 {
		for _, sq := range rest {
			if sq.job == tacJobScout {
				sq.job = tacJobNone
			}
		}
		return rest
	}
	team := teamOf(p)
	// 순찰 지점: 내 거점마다 가장 가까운 적 본부 쪽으로 나간 길목. 내 거점이 없으면 중립 거점.
	var wps [][2]float64
	for pass := 0; pass < 2 && len(wps) == 0; pass++ {
		for i := range g.Tac.Points {
			pt := &g.Tac.Points[i]
			if tm := g.tacPointTeam(i); pass == 0 && tm != team || pass == 1 && tm >= 0 {
				continue
			}
			var ehq *Ent
			bd := math.Inf(1)
			for _, q := range g.P {
				if q.Defeated || !p.Enemy(q.ID) {
					continue
				}
				if e := g.tacHQ(q.ID); e != nil {
					if d := math.Hypot(e.CX()-pt.X, e.CY()-pt.Y); d < bd {
						ehq, bd = e, d
					}
				}
			}
			x, y := pt.X, pt.Y
			if ehq != nil && bd > 1 {
				x += (ehq.CX() - pt.X) / bd * math.Min(tacIcptScoutWP, bd/2)
				y += (ehq.CY() - pt.Y) / bd * math.Min(tacIcptScoutWP, bd/2)
			}
			if fx, fy, ok := g.Map.FreeNear(int(x), int(y), false); ok {
				x, y = float64(fx)+0.5, float64(fy)+0.5
			}
			wps = append(wps, [2]float64{x, y})
		}
	}
	if len(wps) == 0 {
		return rest
	}
	// 지금 정찰 중인 분대를 먼저, 모자라면 가장 빠른 분대(지휘관·원거리 제외)
	var scouts []*TacSquad
	for _, sq := range rest {
		if sq.job == tacJobScout && len(scouts) < n {
			scouts = append(scouts, sq)
		}
	}
	for len(scouts) < n {
		var pick *TacSquad
		for _, sq := range rest {
			if sq.Hero || sq.job == tacJobScout || tacSqRanged(sq) {
				continue
			}
			taken := false
			for _, s := range scouts {
				taken = taken || s == sq
			}
			if !taken && (pick == nil || tacSqSpeed(sq) > tacSqSpeed(pick)) {
				pick = sq
			}
		}
		if pick == nil {
			break
		}
		pick.job, pick.jobPt, pick.jobT = tacJobScout, -1, g.Time
		scouts = append(scouts, pick)
	}
	for k, sq := range scouts {
		wp := sq.jobPt
		cx, cy := sq.center()
		if wp < 0 || wp >= len(wps) {
			wp = (k * len(wps)) / max(1, len(scouts)) // 정찰 분대마다 다른 지점에서 시작
		} else if math.Hypot(cx-wps[wp][0], cy-wps[wp][1]) < 3 || g.Time-sq.jobT > 30 {
			wp = (wp + 1) % len(wps)
		}
		if wp != sq.jobPt {
			sq.jobT = g.Time
		}
		t := sq.jobT
		a.tacSend(g, sq, tacJobScout, wp, wps[wp][0], wps[wp][1], false)
		sq.jobT = t
	}
	var out []*TacSquad
	for _, sq := range rest {
		if sq.job != tacJobScout {
			out = append(out, sq)
			continue
		}
		in := false
		for _, s := range scouts {
			in = in || s == sq
		}
		if !in {
			sq.job = tacJobNone
			out = append(out, sq)
		}
	}
	return out
}

// tacRetakeMul: 거점 고르기에서 탈환 값어치. 잃은 지 얼마 안 됐고 둘레에 보이는 적이 없으면(지키던 적이 떠났으면) 높인다.
func (a *AI) tacRetakeMul(g *Game, p *Player, i int) float64 {
	m := g.tacIcptOf(p.ID)
	team := g.tacPointTeam(i)
	recent := g.Time-m.lostT[i] <= tacIcptRetakeSec
	if team == teamOf(p) || !recent && (team < 0 || a.Diff < 1) {
		return 1
	}
	pt := &g.Tac.Points[i]
	n := 0
	g.near(pt.X, pt.Y, tacCaptureRadius+4, func(o *Ent) bool {
		if o.T == EUnit && o.Owner >= 0 && p.Enemy(o.Owner) && o.Alive() && o.In == 0 && o.IsMilitary() && g.VisibleTo(p, o) {
			n++
		}
		return false
	})
	if n > 0 {
		return 1
	}
	if !recent {
		return tacIcptWeakMul // 적이 비워 둔 적 거점
	}
	return []float64{2.4, 3.2, 3.6, 4.0}[clampi(a.Diff, 0, 3)]
}
