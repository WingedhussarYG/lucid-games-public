package main

import (
	"math"
	"sort"
)

// 전술 전투 2차: 사기, 엄폐, 측후방 피해, 진형(방패벽·쐐기).
// 모두 분대(Ent.tacSq)가 있는 유닛에만 듣는다. 기존 모드의 유닛은 분대가 없으므로 아무 영향도 받지 않는다.
// 저장되는 값은 TacSquad.MorLoss(잃은 사기), Broken, Form 셋뿐이고, 0이면 1차 저장 파일과 같은 상태(사기 가득, 진형 없음)다.

// 진형(TacSquad.Form)
const (
	tacFormNone = iota
	tacFormWall
	tacFormWedge
)

var tacFormNames = [3]string{"진형 없음", "방패벽", "쐐기"}

// 엄폐 단계
const (
	tacCoverNone = iota
	tacCoverLight
	tacCoverHeavy
)

var tacCoverNames = [3]string{"엄폐 없음", "가벼운 엄폐", "든든한 엄폐"}

func tacCoverMul(c int) float64 {
	switch c {
	case tacCoverLight:
		return tacCoverLightMul
	case tacCoverHeavy:
		return tacCoverHeavyMul
	}
	return 1
}

// ---- 사기 ----

// morale: 분대의 사기(0~100). 지휘관은 늘 100이다.
func (sq *TacSquad) morale() float64 {
	if sq.Hero {
		return 100
	}
	return math.Max(0, 100-sq.MorLoss)
}

// shaken: 동요 정도(0 멀쩡 ~ 1 붕괴 직전).
func (sq *TacSquad) shaken() float64 {
	if sq.Hero {
		return 0
	}
	return clamp01((tacMoraleShaken - sq.morale()) / (tacMoraleShaken - tacMoraleBreak))
}

// loseMorale: 사기를 깎는다. 퇴각 중인 분대와 지휘관은 깎이지 않고, 숙련 분대와 지휘관 곁의 분대는 덜 깎인다.
func (sq *TacSquad) loseMorale(v float64) {
	if sq.Hero || sq.Retreat || v <= 0 {
		return
	}
	v *= math.Max(0.4, 1-tacMoraleVetShield*float64(sq.Rank))
	if sq.cmdNear {
		v *= tacMoraleCmdShield
	}
	sq.MorLoss = math.Min(100, sq.MorLoss+v)
}

// rateMul: 사기가 낮으면 공격 간격이 길어진다(sim.go 의 공격 대기 시간 줄에서 쓴다).
func (sq *TacSquad) rateMul() float64 { return 1 - tacShakenRate*sq.shaken() }

// speedMul: 방패벽을 친 분대는 느리다(퇴각 중에는 진형을 푼다).
func (sq *TacSquad) speedMul() float64 {
	if sq.Form == tacFormWall && sq.formOn() {
		return tacWallSpeed
	}
	return 1
}

// tacMiss: 사기가 낮은 분대의 원거리 공격은 더 자주 빗나간다(sim.go 의 명중 판정 다음에 부른다).
func (g *Game) tacMiss(src int, miss bool) bool {
	if miss {
		return true
	}
	a := g.byID[src]
	if a == nil || a.tacSq == nil {
		return false
	}
	if f := a.tacSq.shaken(); f > 0 {
		return g.rng.Float64() < tacShakenMiss*f
	}
	return false
}

func (sq *TacSquad) nAlive() int {
	n := 0
	for _, e := range sq.members {
		if e.Alive() {
			n++
		}
	}
	return n
}

// fullHP: 정원이 모두 멀쩡할 때의 체력 합.
func (sq *TacSquad) fullHP() float64 {
	for _, e := range sq.members {
		if e.St != nil && e.St.HP > 0 {
			return e.St.HP * float64(max(1, sq.Size))
		}
	}
	return 1
}

// facing: 분대가 보는 방향(구성원 방향의 평균). 제각각이면 ok 가 거짓이다.
func (sq *TacSquad) facing() (fx, fy float64, ok bool) {
	n := 0
	for _, e := range sq.members {
		if e.Alive() {
			fx += math.Cos(e.Dir)
			fy += math.Sin(e.Dir)
			n++
		}
	}
	if n == 0 {
		return 0, 0, false
	}
	l := math.Hypot(fx, fy)
	if l < 0.6*float64(n) {
		return 0, 0, false
	}
	return fx / l, fy / l, true
}

// tacArc: (ax,ay)에서 온 공격이 분대의 어느 쪽에 맞았는지. 0 정면, 1 측면, 2 후방.
// 분대가 한 방향을 보고 있으면 분대의 방향을, 흩어져 싸우는 중이면 맞은 유닛의 방향을 쓴다.
func tacArc(sq *TacSquad, t *Ent, ax, ay float64) int {
	fx, fy, ok := sq.facing()
	if !ok {
		fx, fy = math.Cos(t.Dir), math.Sin(t.Dir)
	}
	dx, dy := ax-t.X, ay-t.Y
	d := math.Hypot(dx, dy)
	if d < 1e-6 {
		return 0
	}
	switch c := (dx*fx + dy*fy) / d; {
	case c >= tacFlankFrontCos:
		return 0
	case c <= tacFlankRearCos:
		return 2
	}
	return 1
}

// tacCombatMods: 분대원이 받는 피해에 엄폐·방패벽·측후방·쐐기 돌격을 반영하고 사기를 깎는다(tacDamage 가 부른다).
func (g *Game) tacCombatMods(a, t *Ent, dmg float64, st *Stats) float64 {
	ranged := st != nil && st.Projectile57
	shock := 1.0
	// 공격하는 쪽: 쐐기 돌격
	if a != nil && a.tacSq != nil && !ranged && t.T == EUnit && a.Owner != t.Owner {
		if asq := a.tacSq; asq.Form == tacFormWedge && asq.formOn() {
			if g.Time-asq.meleeT >= tacWedgeRearmSec {
				asq.chargeT = g.Time + tacWedgeChargeSec
			}
			asq.meleeT = g.Time
			if g.Time < asq.chargeT {
				dmg *= tacWedgeCharge
				shock = tacWedgeShock
			}
		}
	}
	sq := t.tacSq
	if t.T != EUnit || sq == nil || sq.Retreat {
		return dmg
	}
	ax, ay, known := 0.0, 0.0, false
	if ranged {
		ax, ay, known = st.SourceX57, st.SourceY57, true
	} else if a != nil {
		ax, ay, known = a.CX(), a.CY(), true
	}
	arc := 0
	if known && (a == nil || a.Owner != t.Owner) {
		arc = tacArc(sq, t, ax, ay)
	}
	if ranged {
		if !known || math.Hypot(ax-t.X, ay-t.Y) > tacCoverPointBlank {
			dmg *= tacCoverMul(g.tacCoverAt(t.X, t.Y))
		}
		if arc == 0 && sq.Form == tacFormWall && sq.formOn() {
			dmg *= tacWallFrontRanged
		}
	}
	mor := 1.0
	if arc > 0 {
		bonus := tacFlankSideDmg
		mor = tacMoraleSideMul
		if arc == 2 {
			bonus, mor = tacFlankRearDmg, tacMoraleRearMul
		}
		if sq.Form == tacFormWedge && sq.formOn() {
			bonus *= tacWedgeFlankMul
		}
		dmg *= 1 + bonus
		sq.flankT, sq.flankK = g.Time, arc
	}
	sq.loseMorale(tacMoraleDamage * math.Min(dmg, math.Max(0, t.HP)) / sq.fullHP() * mor * shock)
	return dmg
}

// tacMoraleEvent: 플레이어의 분대들이 한꺼번에 사기를 잃는다. r>0 이면 (x,y)에서 그 거리 안의 분대만(near 만큼), 밖의 분대는 far 만큼.
func (g *Game) tacMoraleEvent(pid int, x, y, r, near, far float64) {
	for _, sq := range g.Tac.Squads {
		if sq.Owner != pid || len(sq.members) == 0 {
			continue
		}
		v := far
		if cx, cy := sq.center(); math.Hypot(cx-x, cy-y) <= r {
			v = near
		}
		sq.loseMorale(v)
	}
}

// tacSquadLost: 분대가 전멸했을 때 — 지휘관이면 모든 분대가, 아니면 가까이 있던 같은 편 분대가 사기를 잃는다.
func (g *Game) tacSquadLost(sq *TacSquad) {
	if g.Time <= 1 || sq.Owner >= len(g.P) || g.P[sq.Owner].Defeated {
		return
	}
	if sq.Hero {
		g.tacMoraleEvent(sq.Owner, sq.lx, sq.ly, tacMoraleCmdRadius, tacMoraleCmdDeathNear, tacMoraleCmdDeath)
		if sq.Owner == g.Human {
			g.msg("지휘관이 쓰러져 분대들의 사기가 떨어졌습니다.", hexc(0xff9070))
		}
		return
	}
	for _, p := range g.P {
		if p.ID == sq.Owner || g.Allied(p.ID, sq.Owner) && teamOf(p) == teamOf(g.P[sq.Owner]) {
			g.tacMoraleEvent(p.ID, sq.lx, sq.ly, tacMoraleNearRadius, tacMoraleSquadLost, 0)
		}
	}
}

// tacMoraleTick: 사상자·수적 열세로 깎고, 전투 밖에서 되돌리고, 꺾인 분대를 물린다(0.25초마다).
func (g *Game) tacMoraleTick(dt float64) {
	t := g.Tac
	type pos struct {
		x, y, str float64
		owner     int
		hero      bool
	}
	ps := make([]pos, len(t.order))
	for i, sq := range t.order {
		x, y := sq.center()
		sq.lx, sq.ly = x, y
		ps[i] = pos{x, y, sq.hpFrac(), sq.Owner, sq.Hero}
		if sq.Hero {
			ps[i].str = 1
		}
	}
	for i, sq := range t.order {
		n := sq.nAlive()
		// 사상자
		if sq.lastN > n && !sq.Hero {
			sq.loseMorale(tacMoraleDeath * float64(sq.lastN-n) / float64(max(1, sq.Size)))
		}
		sq.lastN = n
		if sq.Hero {
			sq.MorLoss, sq.cmdNear = 0, false
			continue
		}
		me := ps[i]
		p := g.P[sq.Owner]
		var ally, foe float64
		sq.cmdNear = false
		for _, o := range ps {
			d := math.Hypot(o.x-me.x, o.y-me.y)
			if o.owner == sq.Owner && o.hero && d <= tacMoraleCmdRadius {
				sq.cmdNear = true
			}
			if d > tacMoraleNearRadius {
				continue
			}
			if p.Enemy(o.owner) {
				foe += o.str
			} else if o.owner == sq.Owner || g.Allied(o.owner, sq.Owner) {
				ally += o.str
			}
		}
		sq.cover = g.tacSquadCover(sq)
		calm := g.Time-sq.hurtT >= tacMoraleCalmSec
		if !calm && foe >= tacMoraleOutnumber*math.Max(ally, 0.25) {
			sq.loseMorale(tacMoraleOutnumberLoss * dt)
		}
		if calm && sq.MorLoss > 0 {
			rec := tacMoraleRecover
			if _, bd := g.tacNearestBase(sq.Owner, me.x, me.y); bd <= tacBaseRadius {
				rec += tacMoraleBaseRecover
			}
			if sq.cmdNear {
				rec += tacMoraleCmdRecover
			}
			if g.tacNearPoint(p, tacHospital, me.x, me.y, tacHospitalRadius) {
				rec += tacHospitalMorale
			}
			sq.MorLoss = math.Max(0, sq.MorLoss-rec*dt)
		}
		// 붕괴: 스스로 물러난다
		if !sq.Retreat && sq.morale() <= tacMoraleBreak && !sq.Broken {
			if g.TacRetreat(sq) {
				sq.Broken = true
				if sq.Owner == g.Human {
					g.msg(Tf("%s 분대의 사기가 꺾여 물러납니다!", GD.Units[sq.UID].Name), hexc(0xff9070))
				}
			} else {
				// 물러날 곳이 없으면(기지 바로 옆) 그 자리에서 추스른다
				sq.MorLoss = math.Min(sq.MorLoss, 100-tacMoraleBreak-1)
			}
		}
		if !sq.Retreat && sq.Broken {
			sq.Broken = false
		}
	}
}

// tacRallied: 퇴각을 마친 분대는 사기를 얼마쯤 되찾는다.
func (sq *TacSquad) tacRallied() {
	sq.Broken = false
	sq.MorLoss = math.Min(sq.MorLoss, 100-tacMoraleRally)
}

// ---- 엄폐 ----

// tacCoverAt: 그 자리의 엄폐 단계. 새 지도 자료 없이 지형에서 읽는다 —
// 숲·바위 봉우리·다 지은 건물 바로 옆이면 든든한 엄폐, 두 칸 안이거나 굴곡진 땅이면 가벼운 엄폐.
func (g *Game) tacCoverAt(x, y float64) int {
	m := g.Map
	tx, ty := int(x), int(y)
	if !m.In(tx, ty) {
		return tacCoverNone
	}
	best := tacCoverNone
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			nx, ny := tx+dx, ty+dy
			if dx == 0 && dy == 0 || !m.In(nx, ny) {
				continue
			}
			i := m.I(nx, ny)
			solid := m.T[i] == TForest
			if id := m.Occ[i]; !solid && id != 0 {
				if e := g.byID[int(id)]; e != nil && !e.Dead {
					switch e.T {
					case ENature:
						solid = e.NK == NTree || e.NK == NPeak
					case EBuilding:
						solid = e.Built
					}
				}
			}
			if !solid {
				continue
			}
			if dx >= -1 && dx <= 1 && dy >= -1 && dy <= 1 {
				return tacCoverHeavy
			}
			best = tacCoverLight
		}
	}
	if best == tacCoverNone {
		h := m.HgtAt(tx, ty)
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if m.In(tx+d[0], ty+d[1]) && abs(m.HgtAt(tx+d[0], ty+d[1])-h) >= tacCoverSlope {
				return tacCoverLight
			}
		}
	}
	return best
}

// tacSquadCover: 분대원 절반 이상이 누리는 엄폐 단계(화면 표시와 컴퓨터 판단용. 피해 계산은 유닛마다 따로 한다).
func (g *Game) tacSquadCover(sq *TacSquad) int {
	n, light, heavy := 0, 0, 0
	for _, e := range sq.members {
		if !e.Alive() {
			continue
		}
		n++
		switch g.tacCoverAt(e.X, e.Y) {
		case tacCoverHeavy:
			heavy++
			light++
		case tacCoverLight:
			light++
		}
	}
	switch {
	case n == 0:
		return tacCoverNone
	case heavy*2 >= n:
		return tacCoverHeavy
	case light*2 >= n:
		return tacCoverLight
	}
	return tacCoverNone
}

// tacCoverSpot: (x,y) 둘레 r 칸 안에서 엄폐가 가장 좋은 빈자리. (tx,ty) 쪽에 가까운 자리를 먼저 고른다.
func (g *Game) tacCoverSpot(x, y, r, tx, ty float64) (float64, float64, int) {
	m := g.Map
	bx, by, bc, bs := x, y, tacCoverNone, math.Inf(-1)
	ir := int(math.Ceil(r))
	for dy := -ir; dy <= ir; dy++ {
		for dx := -ir; dx <= ir; dx++ {
			cx, cy := int(x)+dx, int(y)+dy
			d := math.Hypot(float64(dx), float64(dy))
			if d > r || d < 1.5 || !m.Passable(cx, cy, false) {
				continue
			}
			fx, fy := float64(cx)+0.5, float64(cy)+0.5
			c := g.tacCoverAt(fx, fy)
			s := float64(c)*10 - d - 0.15*math.Hypot(fx-tx, fy-ty)
			if s > bs {
				bx, by, bc, bs = fx, fy, c, s
			}
		}
	}
	return bx, by, bc
}

// ---- 진형 ----

// tacFormOK: 그 병종이 진형을 쓸 수 있는지. 방패벽은 근접 보병, 쐐기는 근접 보병과 기병류(둘 이상인 분대).
func tacFormOK(u *UnitData, size, form int) bool {
	if u == nil || size < tacFormMinAlive || u.Rng > 2 {
		return form == tacFormNone
	}
	switch form {
	case tacFormNone:
		return true
	case tacFormWall:
		return tacWallCats[u.Cat]
	case tacFormWedge:
		return tacWedgeCats[u.Cat]
	}
	return false
}

func (sq *TacSquad) canForm(form int) bool {
	return !sq.Hero && tacFormOK(GD.Units[sq.UID], sq.Size, form)
}

// formOn: 진형 효과가 살아 있는지(퇴각 중이거나 혼자 남으면 풀린다).
func (sq *TacSquad) formOn() bool {
	return sq.Form != tacFormNone && !sq.Retreat && !sq.Hero && sq.nAlive() >= tacFormMinAlive
}

// TacSetForm: 분대의 진형을 바꾼다. 바꾸는 동안 잠깐 공격을 쉬고, 서 있던 분대는 그 자리에서 줄을 맞춘다.
func (g *Game) TacSetForm(sq *TacSquad, form int) bool {
	if sq == nil || sq.Retreat || sq.Form == form || !sq.canForm(form) {
		return false
	}
	sq.Form = form
	idle := true
	for _, e := range sq.members {
		if !e.Alive() {
			continue
		}
		e.Cool = math.Max(e.Cool, tacFormSwitchSec)
		if e.Ord != OIdle {
			idle = false
		}
	}
	if idle && form != tacFormNone {
		ms := sq.alive()
		x, y := sq.center()
		fx, fy, ok := sq.facing()
		if !ok && len(ms) > 0 {
			fx, fy = math.Cos(ms[0].Dir), math.Sin(ms[0].Dir)
		}
		g.tacPlaceUnits(ms, tacFormSlots(ms, x, y, fx, fy, form), x, y)
	}
	return true
}

// tacFormSlots: 방패벽은 어깨를 맞댄 한 줄(여덟을 넘으면 두 줄), 쐐기는 앞이 뾰족한 ㅅ자.
func tacFormSlots(units []*Ent, tx, ty, fx, fy float64, form int) []fpt {
	n := len(units)
	out := make([]fpt, n)
	if n == 0 {
		return out
	}
	if l := math.Hypot(fx, fy); l < 1e-6 {
		fx, fy = math.Sqrt2/2, math.Sqrt2/2
	} else {
		fx, fy = fx/l, fy/l
	}
	rx, ry := -fy, fx
	maxR := 0.2
	for _, e := range units {
		maxR = math.Max(maxR, unitRadius(e))
	}
	world := func(right, fwd float64) fpt { return fpt{tx + rx*right + fx*fwd, ty + ry*right + fy*fwd} }
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	lat := func(i int) float64 { return units[i].X*rx + units[i].Y*ry }
	sort.SliceStable(idx, func(a, b int) bool { return lat(idx[a]) < lat(idx[b]) })
	switch form {
	case tacFormWedge:
		sp := maxR*2 + 0.35
		// 맨 앞에 있던 유닛이 꼭짓점에 서고, 나머지는 왼쪽·오른쪽으로 번갈아 뒤에 붙는다
		tip, tf := 0, math.Inf(-1)
		for k, i := range idx {
			if f := units[i].X*fx + units[i].Y*fy; f > tf {
				tip, tf = k, f
			}
		}
		out[idx[tip]] = world(0, sp*0.5)
		rest := append(append([]int{}, idx[:tip]...), idx[tip+1:]...)
		half := (len(rest) + 1) / 2
		for k, i := range rest {
			if k < half { // 왼쪽 날개: 바깥부터
				row := float64(half - k)
				out[i] = world(-row*sp*0.8, sp*0.5-row*sp*0.85)
			} else {
				row := float64(k - half + 1)
				out[i] = world(row*sp*0.8, sp*0.5-row*sp*0.85)
			}
		}
	default:
		sp := maxR*2 + 0.12
		width := n
		if n > 8 {
			width = (n + 1) / 2
		}
		for k, i := range idx {
			row, c := k/width, k%width
			cnt := min(width, n-row*width)
			out[i] = world((float64(c)-float64(cnt-1)/2)*sp, -float64(row)*sp)
		}
	}
	return out
}

// tacPlaceUnits: 유닛을 정해진 자리로 보낸다(자리가 막혔으면 가까운 빈칸, 함께 걷도록 가장 느린 속도에 맞춘다).
func (g *Game) tacPlaceUnits(units []*Ent, slots []fpt, tx, ty float64) {
	minSpd := math.Inf(1)
	for _, e := range units {
		minSpd = math.Min(minSpd, e.St.Spd)
	}
	for i, e := range units {
		p := slots[i]
		if !g.Map.Passable(int(p.X), int(p.Y), false) {
			if x, y, ok := g.Map.FreeNear(int(p.X), int(p.Y), false); ok {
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

// tacMove: 전술 전투의 대형 이동. 진형을 친 분대는 분대마다 제 진형으로, 나머지는 기존 대형(kind)으로 움직인다.
// 진형을 친 분대가 여럿이면 가는 방향에 가로로 나란히 서고, 진형이 없는 유닛은 그 뒤에 선다.
func (g *Game) tacMove(units []*Ent, tx, ty float64, kind int) {
	if len(units) == 0 {
		return
	}
	var plain []*Ent
	var formed []*TacSquad
	groups := map[int][]*Ent{}
	for _, e := range units {
		sq := e.tacSq
		if sq == nil || !sq.formOn() {
			plain = append(plain, e)
			continue
		}
		if groups[sq.ID] == nil {
			formed = append(formed, sq)
		}
		groups[sq.ID] = append(groups[sq.ID], e)
	}
	if len(formed) == 0 {
		g.CmdFormationMove(units, tx, ty, kind)
		return
	}
	var cx, cy float64
	for _, e := range units {
		cx += e.X
		cy += e.Y
	}
	cx /= float64(len(units))
	cy /= float64(len(units))
	fx, fy := tx-cx, ty-cy
	if l := math.Hypot(fx, fy); l < 1e-6 {
		fx, fy = math.Sqrt2/2, math.Sqrt2/2
	} else {
		fx, fy = fx/l, fy/l
	}
	rx, ry := -fy, fx
	sort.SliceStable(formed, func(a, b int) bool {
		ax, ay := formed[a].center()
		bx, by := formed[b].center()
		return ax*rx+ay*ry < bx*rx+by*ry
	})
	// 분대마다 차지하는 너비
	widths := make([]float64, len(formed))
	total := 0.0
	for i, sq := range formed {
		ms := groups[sq.ID]
		r := 0.2
		for _, e := range ms {
			r = math.Max(r, unitRadius(e))
		}
		widths[i] = float64(len(ms))*(r*2+0.3) + 1
		total += widths[i]
	}
	off := -total / 2
	for i, sq := range formed {
		ms := groups[sq.ID]
		c := off + widths[i]/2
		off += widths[i]
		px, py := tx+rx*c, ty+ry*c
		g.tacPlaceUnits(ms, tacFormSlots(ms, px, py, fx, fy, sq.Form), px, py)
	}
	if len(plain) > 0 {
		g.CmdFormationMove(plain, tx-fx*2.5, ty-fy*2.5, kind)
	}
}
