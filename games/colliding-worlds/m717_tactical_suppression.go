package main

import (
	"fmt"
	"math"
	"sort"
)

// 전술 전투 2차: 제압, 엄폐, 측후방 피해, 대열(방벽 대열·돌파 쐐기).
// 모두 분대(Ent.Squad)에 든 유닛에만 듣는다. 다른 모드의 유닛은 분대가 없으므로 아무 영향도 받지 않는다.
// 저장되는 값은 TacSquad.Sup(제압), Broken, Form 셋뿐이고, 0이면 1차 저장 파일과 같은 상태(제압 없음, 대열 없음)다.
//
// 용어: 이 게임의 분대에는 로봇·기계·드론·되살아난 시체처럼 '사기'가 어울리지 않는 유닛이 많아서,
// 쏟아지는 화력에 눌려 제대로 싸우지 못하는 정도를 '제압'(0 멀쩡 ~ 100 와해)으로 센다.

// 대열(TacSquad.Form)
const (
	tacFormNone = iota
	tacFormWall
	tacFormWedge
)

var tacFormNames = [3]string{"대열 없음", "방벽 대열", "돌파 쐐기"}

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

// tacSq: 유닛이 든 분대(없으면 nil).
func (g *Game) tacSq(e *Ent) *TacSquad {
	if e == nil || e.Squad == 0 || g.Tac == nil {
		return nil
	}
	if sq := g.Tac.Squads[e.Squad]; sq != nil && sq.Owner == e.Owner {
		return sq
	}
	return nil
}

// ---- 제압 ----

// sup: 분대의 제압(0~100). 지휘관은 늘 0이다.
func (sq *TacSquad) sup() float64 {
	if sq.Hero {
		return 0
	}
	return math.Max(0, math.Min(100, sq.Sup))
}

// pinned: 위축 정도(0 멀쩡 ~ 1 와해 직전).
func (sq *TacSquad) pinned() float64 {
	if sq.Hero {
		return 0
	}
	return clamp01((sq.sup() - tacSupPinned) / (tacSupBroken - tacSupPinned))
}

// addSup: 제압을 올린다. 퇴각 중인 분대와 지휘관은 오르지 않고, 숙련 분대·지휘관 곁의 분대·초대형 분대는 덜 오른다.
func (g *Game) addSup(sq *TacSquad, v float64) {
	if sq.Hero || sq.Retreat || v <= 0 {
		return
	}
	v *= math.Max(0.4, 1-tacSupVetShield*float64(sq.Rank))
	if sq.cmdNear {
		v *= tacSupCmdShield
	}
	if tacHuge(GD.Units[sq.UID]) {
		v *= tacSupHugeMul
	}
	sq.Sup = math.Min(100, sq.Sup+v)
}

// tacRateMul: 위축된 분대는 공격 간격이 길어진다(m682_sim.go 의 공격 대기 시간 줄에서 쓴다). 분대가 아니면 1.
func (g *Game) tacRateMul(e *Ent) float64 {
	if sq := g.tacSq(e); sq != nil {
		return 1 - tacPinnedRate*sq.pinned()
	}
	return 1
}

// tacSpeedMul: 방벽 대열을 친 분대는 느리다(퇴각 중에는 대열을 푼다).
func (g *Game) tacSpeedMul(e *Ent) float64 {
	if sq := g.tacSq(e); sq != nil && sq.Form == tacFormWall && sq.formOn() {
		return tacWallSpeed
	}
	return 1
}

// tacMiss: 위축된 분대의 원거리 공격은 더 자주 빗나간다(m682_sim.go 의 명중 판정 다음에 부른다).
func (g *Game) tacMiss(src int, miss bool) bool {
	if miss {
		return true
	}
	sq := g.tacSq(g.byID[src])
	if sq == nil {
		return false
	}
	if f := sq.pinned(); f > 0 {
		return g.rng.Float64() < tacPinnedMiss*f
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

// fullHP: 정원이 모두 멀쩡할 때의 체력(보호막 포함) 합.
func (sq *TacSquad) fullHP() float64 {
	for _, e := range sq.members {
		if e.St != nil && e.St.HP > 0 {
			return (e.St.HP + e.St.Shield) * float64(max(1, sq.Size))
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

// tacRangedHit: 이 공격을 원거리로 보는가(사거리가 긴 무기, 또는 건물의 사격).
func tacRangedHit(a *Ent, st *Stats) bool {
	return st != nil && st.Rng >= tacCoverRange || a != nil && a.T == EBuilding
}

// tacAAHit: 대공 무기의 공격인가(대공 방어 시설, 공중 전용 무기, 대공 역할).
func tacAAHit(a *Ent) bool {
	if a == nil {
		return false
	}
	if a.T == EBuilding {
		return a.BK == BDefAir
	}
	if a.U == nil {
		return false
	}
	if a.U.AA == 2 {
		return true
	}
	r, ok := sfRoleOf(a.U)
	return ok && (r == RAntiAir || r == RMobileAA)
}

// tacCombatMods: 분대원이 받는 피해에 엄폐·방벽 대열·측후방·돌파 쐐기 돌격을 반영하고 제압을 올린다(tacDamage 가 부른다).
// 비행 유닛은 엄폐를 얻지 못하고 측후방도 없다(제압은 받는다). 호버 유닛은 땅 위 유닛으로 본다.
// 초대형 유닛은 엄폐 뒤에 숨지 못한다. 비행 유닛이 내려다보고 쏘면 엄폐가 한 단계 약해진다.
func (g *Game) tacCombatMods(a, t *Ent, dmg float64, st *Stats) float64 {
	ranged := tacRangedHit(a, st)
	shock := 1.0
	// 공격하는 쪽: 돌파 쐐기 돌격
	if asq := g.tacSq(a); asq != nil && t.T == EUnit && a.Owner != t.Owner && asq.Form == tacFormWedge && asq.formOn() {
		if g.Time-asq.hitT >= tacWedgeRearmSec {
			asq.chargeT = g.Time + tacWedgeChargeSec
		}
		asq.hitT = g.Time
		if g.Time < asq.chargeT {
			if ranged {
				dmg *= tacWedgeChargeShot
			} else {
				dmg *= tacWedgeCharge
			}
			shock = tacWedgeShock
		}
	}
	sq := g.tacSq(t)
	if t.T != EUnit || sq == nil || sq.Retreat {
		return dmg
	}
	flier := t.Flies()
	known := a != nil && a.Owner != t.Owner
	ax, ay := 0.0, 0.0
	if known {
		ax, ay = a.CX(), a.CY()
	}
	arc := 0
	if known && !flier {
		arc = tacArc(sq, t, ax, ay)
	}
	if ranged && !flier && !tacHuge(t.U) {
		if !known || math.Hypot(ax-t.X, ay-t.Y) > tacCoverPointBlank {
			c := g.tacCoverAt(t.X, t.Y)
			if known && a.T == EUnit && a.Flies() && c > tacCoverNone {
				c--
			}
			dmg *= tacCoverMul(c)
		}
		if arc == 0 && sq.Form == tacFormWall && sq.formOn() {
			dmg *= tacWallFrontRanged
		}
	}
	mul := 1.0
	if arc > 0 {
		bonus := tacFlankSideDmg
		mul = tacSupSideMul
		if arc == 2 {
			bonus, mul = tacFlankRearDmg, tacSupRearMul
		}
		if sq.Form == tacFormWedge && sq.formOn() {
			bonus *= tacWedgeFlankMul
		}
		dmg *= 1 + bonus
		sq.flankT, sq.flankK = g.Time, arc
	}
	if flier && known && tacAAHit(a) {
		mul *= tacSupAAMul
	}
	g.addSup(sq, tacSupDamage*math.Min(dmg, math.Max(0, t.HP+t.Shield))/sq.fullHP()*mul*shock)
	return dmg
}

// tacSupEvent: 플레이어의 분대들이 한꺼번에 제압을 받는다. (x,y)에서 r 칸 안의 분대는 near 만큼, 밖의 분대는 far 만큼.
func (g *Game) tacSupEvent(pid int, x, y, r, near, far float64) {
	for _, sq := range g.Tac.order {
		if sq.Owner != pid || len(sq.members) == 0 {
			continue
		}
		v := far
		if cx, cy := sq.center(); math.Hypot(cx-x, cy-y) <= r {
			v = near
		}
		g.addSup(sq, v)
	}
}

// tacSquadLost: 분대가 전멸했을 때 — 지휘관이면 모든 분대가, 아니면 가까이 있던 같은 편 분대가 제압을 받는다.
func (g *Game) tacSquadLost(sq *TacSquad) {
	if g.Time <= 1 || sq.Owner >= len(g.P) || g.P[sq.Owner].Defeated || sq.lx == 0 && sq.ly == 0 {
		return
	}
	if sq.Hero {
		g.tacSupEvent(sq.Owner, sq.lx, sq.ly, tacSupCmdRadius, tacSupCmdDeathNear, tacSupCmdDeath)
		if sq.Owner == g.Human {
			g.msg("지휘관이 쓰러져 분대들이 흔들립니다.", hexc(0xff9070))
		}
		return
	}
	team := teamOf(g.P[sq.Owner])
	for _, p := range g.P {
		if !p.Defeated && teamOf(p) == team {
			g.tacSupEvent(p.ID, sq.lx, sq.ly, tacSupNearRadius, tacSupSquadLost, 0)
		}
	}
}

// tacSupTick: 사상자·수적 열세로 올리고, 전투 밖에서 내리고, 와해된 분대를 물린다(0.25초마다).
func (g *Game) tacSupTick(dt float64) {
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
			g.addSup(sq, tacSupDeath*float64(sq.lastN-n)/float64(max(1, sq.Size)))
		}
		sq.lastN = n
		if sq.Hero {
			sq.Sup, sq.cmdNear = 0, false
			continue
		}
		me := ps[i]
		p := g.P[sq.Owner]
		var ally, foe float64
		sq.cmdNear = false
		for _, o := range ps {
			d := math.Hypot(o.x-me.x, o.y-me.y)
			if o.owner == sq.Owner && o.hero && d <= tacSupCmdRadius {
				sq.cmdNear = true
			}
			if d > tacSupNearRadius {
				continue
			}
			if p.Enemy(o.owner) {
				foe += o.str
			} else if o.owner == sq.Owner || g.Allied(o.owner, sq.Owner) {
				ally += o.str
			}
		}
		sq.cover = g.tacSquadCover(sq)
		calm := g.Time-sq.hurtT >= tacSupCalmSec
		if !calm && foe >= tacSupOutnumber*math.Max(ally, 0.25) {
			g.addSup(sq, tacSupOutnumberSec*dt)
		}
		if calm && sq.Sup > 0 {
			rec := tacSupRecover
			if _, bd := g.tacNearestBase(sq.Owner, me.x, me.y); bd <= tacBaseRadius {
				rec += tacSupBaseRecover
			}
			if sq.cmdNear {
				rec += tacSupCmdRecover
			}
			if g.tacNearPoint(p, tacHospital, me.x, me.y, tacHospitalRadius) {
				rec += tacHospitalSup
			}
			sq.Sup = math.Max(0, sq.Sup-rec*dt)
		}
		// 와해: 스스로 물러난다
		if !sq.Retreat && !sq.Broken && sq.sup() >= tacSupBroken {
			if g.TacRetreat(sq) {
				sq.Broken = true
				if sq.Owner == g.Human {
					g.msg(fmt.Sprintf("%s 분대가 와해되어 물러납니다!", GD.Units[sq.UID].Name), hexc(0xff9070))
				}
			} else {
				// 물러날 곳이 없으면(기지 바로 옆) 그 자리에서 추스른다
				sq.Sup = math.Min(sq.Sup, tacSupBroken-1)
			}
		}
		if !sq.Retreat && sq.Broken {
			sq.Broken = false
		}
	}
}

// tacRallied: 퇴각을 마친 분대는 제압이 얼마쯤 풀린다.
func (sq *TacSquad) tacRallied() {
	sq.Broken = false
	sq.Sup = math.Min(sq.Sup, tacSupRally)
}

// ---- 엄폐 ----

// tacCoverAt: 그 자리의 엄폐 단계. 새 지도 자료 없이 지금 지형에서 읽는다 —
// 숲(숲 지형·나무), 광맥 바위, 거대 구조물·도시 구획(통행 불가 칸), 다 지은 건물 바로 옆이면 든든한 엄폐,
// 두 칸 안이거나 비탈(높낮이가 있는 지도)이면 가벼운 엄폐. 거점 표식은 엄폐가 되지 않는다.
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
			solid := m.T[i] == TForest || m.Occ[i] == megaOcc
			if id := m.Occ[i]; !solid && id > 0 {
				if e := g.byID[int(id)]; e != nil && !e.Dead {
					switch e.T {
					case ENature:
						solid = e.NK == NTree || e.NK == NGold || e.NK == NStone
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
	if best == tacCoverNone && len(m.Relief) == (m.W+1)*(m.H+1) {
		cx, cy := float64(tx)+0.5, float64(ty)+0.5
		h := m.groundZ(cx, cy)
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if m.In(tx+d[0], ty+d[1]) && math.Abs(m.groundZ(cx+float64(d[0]), cy+float64(d[1]))-h) >= tacCoverSlope {
				return tacCoverLight
			}
		}
	}
	return best
}

// tacSquadCover: 분대원 절반 이상이 누리는 엄폐 단계(화면 표시와 컴퓨터 판단용. 피해 계산은 유닛마다 따로 한다).
// 비행·초대형 분대는 엄폐를 얻지 못한다.
func (g *Game) tacSquadCover(sq *TacSquad) int {
	if u := GD.Units[sq.UID]; u == nil || u.Fly || tacHuge(u) {
		return tacCoverNone
	}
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

// ---- 대열 ----

// tacFormOK: 그 병종이 대열을 쓸 수 있는지(둘 이상인 분대만. 비행·초대형·지휘관은 쓰지 않는다).
//
//	방벽 대열: 걸어 다니는 보병(소총·중보병·대전차·대공·근접 보병, 판타지 계열의 보병).
//	돌파 쐐기: 돌격형 보병(소총·중보병·근접·결투가), 기동 병력(정찰·기병·짐승·경차량), 기갑(전차·보행 병기),
//	           판타지 계열의 보병·기병·낙타·코끼리·전차.
func tacFormOK(u *UnitData, size, form int) bool {
	if form == tacFormNone {
		return true
	}
	if u == nil || size < tacFormMinAlive || u.Fly || tacHuge(u) {
		return false
	}
	if r, ok := sfRoleOf(u); ok {
		switch form {
		case tacFormWall:
			switch r {
			case RTrooper, RHeavyInf, RAntiArmor, RAntiAir, RMelee:
				return true
			}
		case tacFormWedge:
			switch r {
			case RTrooper, RHeavyInf, RMelee, RDuelist, RScout, RMounted, RBeast, RLightVeh, RTank, RWalker:
				return true
			}
		}
		return false
	}
	switch form {
	case tacFormWall:
		return u.Cat == "infantry"
	case tacFormWedge:
		switch u.Cat {
		case "infantry", "cavalry", "camel", "elephant", "vehicle":
			return true
		}
	}
	return false
}

func (sq *TacSquad) canForm(form int) bool {
	return !sq.Hero && tacFormOK(GD.Units[sq.UID], sq.Size, form)
}

// formOn: 대열 효과가 살아 있는지(퇴각 중이거나 혼자 남으면 풀린다).
func (sq *TacSquad) formOn() bool {
	return sq.Form != tacFormNone && !sq.Retreat && !sq.Hero && sq.nAlive() >= tacFormMinAlive
}

// TacSetForm: 분대의 대열을 바꾼다. 바꾸는 동안 잠깐 공격을 쉬고, 서 있던 분대는 그 자리에서 줄을 맞춘다.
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

// tacFormSlots: 방벽 대열은 어깨를 맞댄 한 줄(여덟을 넘으면 두 줄), 돌파 쐐기는 앞이 뾰족한 ㅅ자.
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

// tacMove: 전술 전투의 무리 이동. 대열을 친 분대는 분대마다 제 대열로, 나머지는 기존 대형(kind)으로 움직인다.
// 대열을 친 분대가 여럿이면 가는 방향에 가로로 나란히 서고, 대열이 없는 유닛은 그 뒤에 선다.
func (g *Game) tacMove(units []*Ent, tx, ty float64, kind int) {
	if len(units) == 0 {
		return
	}
	var plain []*Ent
	var formed []*TacSquad
	groups := map[int][]*Ent{}
	for _, e := range units {
		sq := g.tacSq(e)
		if sq == nil || !sq.formOn() || e.Flies() {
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

// ---- 특수 거점 ----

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

// tacVisionTick: 관측소를 가진 편은 그 둘레를 본다. 시야 갱신(updateVisibility) 바로 뒤의 tacTick 에서 불린다.
func (g *Game) tacVisionTick() {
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

// tacHospitalTick: 야전 구호소 둘레에서 싸우지 않는 분대는 체력을 되찾는다(생체 유닛은 치료, 기계·비행 유닛은 수리).
// 기지 근처 회복과 겹치지 않는다(기지 근처면 기지 회복만).
func (g *Game) tacHospitalTick(sq *TacSquad, x, y float64, nearBase bool, dt float64) {
	if nearBase || g.Time-sq.hurtT <= 4 || !g.tacNearPoint(g.P[sq.Owner], tacHospital, x, y, tacHospitalRadius) {
		return
	}
	for _, e := range sq.members {
		if e.Alive() && e.HP < e.St.HP {
			e.HP = math.Min(e.St.HP, e.HP+e.St.HP*tacHospitalHeal*dt)
		}
	}
}

// ---- 열세 보정 ----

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

// tacMemberCostNow: 지금 보충 한 명의 값(열세 보정을 받는 편은 조금 싸다).
func (g *Game) tacMemberCostNow(p *Player, u *UnitData) Cost {
	c := tacMemberCost(p, u)
	if f := g.tacComeback(teamOf(p)); f > 0 {
		k := 1 - tacComebackReinforce*f
		c = Cost{F: math.Ceil(c.F * k), G: math.Ceil(c.G * k)}
	}
	return c
}
