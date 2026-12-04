package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

// 전술 전투 2차 시험: 제압, 엄폐, 측후방 피해, 대열, 특수 거점, 열세 보정, 컴퓨터 지휘, 1차 저장 파일, 기존 모드.
// 진영·지도·유닛 이름을 직접 쓰지 않는다(판본마다 다르다).

// tacUnitOf: 조건에 맞는 첫 병종(둘 이상짜리 분대).
func tacUnitOf(t *testing.T, g *Game, p *Player, ok func(u *UnitData) bool) int {
	t.Helper()
	for _, o := range g.tacUnitOptions(p, true) {
		if u := GD.Units[o.UID]; ok(u) && tacSquadSize(u) >= 2 {
			return o.UID
		}
	}
	t.Skip("no matching unit")
	return 0
}

func tacWallInf(u *UnitData) bool  { return tacFormOK(u, 4, tacFormWall) }
func tacWedgeOK(u *UnitData) bool  { return tacFormOK(u, 4, tacFormWedge) }
func tacGroundOK(u *UnitData) bool { return !u.Fly && !tacHuge(u) && u.HP < tacBigHP }

// tacField: (cx,cy) 둘레를 평평한 빈 땅으로 만든다(엄폐 없음).
func tacField(g *Game, cx, cy, r int) {
	g.tacClear(cx, cy, r+3)
	m := g.Map
	for dy := -r - 3; dy <= r+3; dy++ {
		for dx := -r - 3; dx <= r+3; dx++ {
			x, y := cx+dx, cy+dy
			if !m.In(x, y) {
				continue
			}
			i := m.I(x, y)
			m.T[i] = TGrass
			if m.Occ[i] == megaOcc {
				m.Occ[i] = 0
			}
			if len(m.Relief) == (m.W+1)*(m.H+1) {
				m.Relief[y*(m.W+1)+x] = m.Relief[cy*(m.W+1)+cx]
			}
		}
	}
}

// tacOpenSpot: 본부·거점에서 떨어진 자리를 평평한 빈 들판으로 만들어 돌려준다.
func tacOpenSpot(t *testing.T, g *Game) (float64, float64) {
	t.Helper()
	m := g.Map
	best, bd := -1, 0.0
	for y := 16; y < m.H-16; y += 3 {
		for x := 16; x < m.W-16; x += 3 {
			d := math.Inf(1)
			for i := range g.Tac.Points {
				d = math.Min(d, math.Hypot(g.Tac.Points[i].X-float64(x), g.Tac.Points[i].Y-float64(y)))
			}
			for _, p := range g.P {
				if hq := g.tacHQ(p.ID); hq != nil {
					d = math.Min(d, math.Hypot(hq.CX()-float64(x), hq.CY()-float64(y))-12)
				}
			}
			if d > bd {
				best, bd = m.I(x, y), d
			}
		}
	}
	if best < 0 || bd < 12 {
		t.Fatalf("no open spot (%.1f)", bd)
	}
	x, y := best%m.W, best/m.W
	tacField(g, x, y, 10)
	g.rebuildGrid()
	return float64(x) + 0.5, float64(y) + 0.5
}

// tacPut: 분대를 (x,y) 둘레에 세로 한 줄로 세우고 모두 dir 방향을 보게 한다.
func tacPut(g *Game, sq *TacSquad, x, y, dir float64) {
	ms := sq.alive()
	for i, e := range ms {
		e.X, e.Y = x, y+float64(i)-float64(len(ms)-1)/2
		e.Dir = dir
		e.Ord, e.Path, e.Tgt, e.Moving = OIdle, nil, 0, false
	}
	g.rebuildGrid()
	g.tacRefreshSquads()
}

func tnear(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// tacHit: foe 가 (ax,ay)에서 tgt 를 dmg 만큼 친다(ranged 면 사거리 6짜리 무기로 본다). 실제로 든 피해와 오른 제압을 돌려준다.
func tacHit(g *Game, foe, tgt *Ent, ax, ay, dmg float64, ranged bool) (float64, float64) {
	sq := g.tacSq(tgt)
	sq.Sup = 0
	tgt.HP = tgt.St.HP
	foe.X, foe.Y = ax, ay
	st := *foe.St
	st.Rng = 0.8
	if ranged {
		st.Rng = 6
	}
	d := g.tacDamage(foe.ID, tgt, dmg, &st)
	return d, sq.Sup
}

// 제압: 사상자·피해·측후방·수적 열세·지휘관 전사·이웃 분대 전멸로 오르고, 전투 밖에서(기지·지휘관 곁에서 더 빨리) 내려간다.
// 높으면 공격이 느려지고 빗나가며, 와해되면 스스로 퇴각하고, 퇴각을 마치면 얼마쯤 풀린다.
func TestTacticalSuppression(t *testing.T) {
	g := tacQuiet(t)
	tacRun(g, 2)
	p := g.P[0]
	x, y := tacOpenSpot(t, g)
	inf := tacUnitOf(t, g, p, func(u *UnitData) bool { return tacWallInf(u) && tacGroundOK(u) })
	sq := g.tacSpawnSquad(p, inf, x, y, false)
	tacPut(g, sq, x, y, 0)
	if sq.sup() != 0 || sq.pinned() != 0 || g.tacRateMul(sq.alive()[0]) != 1 {
		t.Fatalf("fresh squad: suppression %.1f", sq.sup())
	}
	inCombat := func() { sq.hurtT = g.Time }
	// 사상자: 한 기를 잃으면 tacSupDeath / 정원
	inCombat()
	g.tacSupTick(0.25)
	g.kill(sq.alive()[0], -1)
	g.tacRefreshSquads()
	g.tacSupTick(0.25)
	if want := tacSupDeath / float64(sq.Size); !tnear(sq.Sup, want, 1e-6) {
		t.Errorf("casualty: %.2f, want %.2f", sq.Sup, want)
	}
	// 피해: 분대 전체 체력만큼 받으면 tacSupDamage. 측면 ×1.6, 후방 ×2.2
	tgt := sq.alive()[0]
	foe := g.SpawnUnit(1, inf, x+1, y)
	_, front := tacHit(g, foe, tgt, tgt.X+1, tgt.Y, 10, false)
	_, side := tacHit(g, foe, tgt, tgt.X, tgt.Y+1, 10, false)
	_, rear := tacHit(g, foe, tgt, tgt.X-1, tgt.Y, 10, false)
	if want := tacSupDamage * 10 / sq.fullHP(); !tnear(front, want, 1e-6) {
		t.Errorf("damage suppression: %.3f, want %.3f", front, want)
	}
	if !tnear(side/front, tacSupSideMul*(1+tacFlankSideDmg), 1e-6) || !tnear(rear/front, tacSupRearMul*(1+tacFlankRearDmg), 1e-6) {
		t.Errorf("flank suppression: front %.3f side %.3f rear %.3f", front, side, rear)
	}
	foe.Dead = true
	// 숙련 분대는 덜 오른다
	sq.Rank, sq.Sup = 2, 0
	g.addSup(sq, 10)
	if !tnear(sq.Sup, 10*(1-2*tacSupVetShield), 1e-9) {
		t.Errorf("veteran shield: %.2f", sq.Sup)
	}
	sq.Rank = 0
	// 수적 열세: 둘레의 적 전력이 1.5배 이상이면 싸우는 동안 초당 2
	var foes []*TacSquad
	for i := 0; i < 2; i++ {
		f := g.tacSpawnSquad(g.P[1], inf, x+4, y+float64(i*4)-2, false)
		tacPut(g, f, x+4, y+float64(i*4)-2, math.Pi)
		foes = append(foes, f)
	}
	sq.Sup = 0
	inCombat()
	g.tacSupTick(1)
	if !tnear(sq.Sup, tacSupOutnumberSec, 1e-6) {
		t.Errorf("outnumbered: %.2f, want %.2f", sq.Sup, tacSupOutnumberSec)
	}
	// 같은 편이 곁에 있으면 열세가 아니다
	mate := g.tacSpawnSquad(p, inf, x-3, y, false)
	tacPut(g, mate, x-3, y, 0)
	sq.Sup = 0
	inCombat()
	g.tacSupTick(1)
	if sq.Sup != 0 {
		t.Errorf("not outnumbered but got %.2f", sq.Sup)
	}
	// 가까운 아군 분대 전멸
	for _, e := range mate.alive() {
		g.kill(e, -1)
	}
	inCombat()
	g.tacRefreshSquads()
	if !tnear(sq.Sup, tacSupSquadLost, 1e-6) {
		t.Errorf("nearby squad lost: %.2f, want %.2f", sq.Sup, tacSupSquadLost)
	}
	for _, f := range foes {
		for _, e := range f.alive() {
			e.Dead = true
		}
	}
	g.tacRefreshSquads()
	// 지휘관 전사: 곁의 분대 32, 먼 분대 18
	var hero *TacSquad
	for _, s := range g.tacSquadsOf(0) {
		if s.Hero {
			hero = s
		}
	}
	if hero != nil {
		if hero.sup() != 0 {
			t.Error("commander is suppressed")
		}
		far := tacFirstSquad(t, g, 0)
		tacPut(g, hero, x-2, y, 0)
		g.tacSupTick(0.01)
		sq.Sup, far.Sup = 0, 0
		sq.cmdNear = false
		he := hero.alive()[0]
		he.HP = 0
		g.kill(he, -1)
		inCombat()
		far.hurtT = g.Time
		g.tacRefreshSquads()
		if !tnear(sq.Sup, tacSupCmdDeathNear, 1e-6) || !tnear(far.Sup, tacSupCmdDeath, 1e-6) {
			t.Errorf("commander death: near %.1f (want %.0f), far %.1f (want %.0f)", sq.Sup, tacSupCmdDeathNear, far.Sup, tacSupCmdDeath)
		}
		// 회복: 전투 밖에서 초당 2.5, 본부 곁에서는 +5
		sq.Sup, far.Sup = 40, 40
		sq.hurtT, far.hurtT = g.Time-10, g.Time-10
		fx, fy := far.center()
		if _, bd := g.tacNearestBase(0, fx, fy); bd <= tacBaseRadius {
			g.tacSupTick(1)
			if !tnear(40-sq.Sup, tacSupRecover, 1e-6) || !tnear(40-far.Sup, tacSupRecover+tacSupBaseRecover, 1e-6) {
				t.Errorf("recovery: field %.2f base %.2f", 40-sq.Sup, 40-far.Sup)
			}
		}
	} else {
		t.Log("no commander in this faction: commander checks skipped")
	}
	// 싸우는 중에는 내려가지 않는다
	sq.Sup = 40
	inCombat()
	g.tacSupTick(1)
	if sq.Sup != 40 {
		t.Errorf("recovered in combat: %.2f", sq.Sup)
	}
	// 위축: 제압 65 → 절반 → 공격 속도 -12.5%, 빗나감 +10%
	sq.Sup = 65
	e := sq.alive()[0]
	if !tnear(sq.pinned(), 0.5, 1e-9) || !tnear(g.tacRateMul(e), 1-tacPinnedRate/2, 1e-9) {
		t.Errorf("pinned %.3f rate %.3f", sq.pinned(), g.tacRateMul(e))
	}
	e.Cool = 1
	g.updateUnit(e, 0.1)
	if !tnear(1-e.Cool, 0.1*(1-tacPinnedRate/2), 1e-9) {
		t.Errorf("cooldown ran %.4f in 0.1s", 1-e.Cool)
	}
	miss := 0
	for i := 0; i < 20000; i++ {
		if g.tacMiss(e.ID, false) {
			miss++
		}
	}
	if f := float64(miss) / 20000; !tnear(f, tacPinnedMiss/2, 0.015) {
		t.Errorf("extra misses %.3f, want %.3f", f, tacPinnedMiss/2)
	}
	sq.Sup = 0
	if g.tacMiss(e.ID, false) || !g.tacMiss(e.ID, true) {
		t.Error("steady squad: miss changed")
	}
	// 초대형 분대는 덜 오른다
	big := &TacSquad{UID: -1}
	for _, o := range g.tacUnitOptions(p, true) {
		if tacHuge(GD.Units[o.UID]) {
			big.UID = o.UID
			break
		}
	}
	if big.UID > 0 {
		g.addSup(big, 10)
		if !tnear(big.Sup, 10*tacSupHugeMul, 1e-9) {
			t.Errorf("colossal squad suppression %.2f", big.Sup)
		}
	}
	// 와해: 스스로 퇴각하고, 도착하면 얼마쯤 풀린다
	sq.Sup = tacSupBroken + 1
	inCombat()
	g.tacSupTick(0.25)
	if !sq.Retreat || !sq.Broken {
		t.Fatalf("broken squad did not retreat (retreat %v broken %v)", sq.Retreat, sq.Broken)
	}
	before := sq.Sup
	g.addSup(sq, 30)
	if sq.Sup != before {
		t.Error("retreating squad gained suppression")
	}
	for i := 0; i < 2400 && sq.Retreat; i++ {
		g.Update(0.05)
	}
	if sq.Retreat || sq.Broken || len(sq.alive()) == 0 {
		t.Fatalf("retreat did not finish: %+v", sq)
	}
	if sq.sup() > tacSupRally+1e-9 {
		t.Errorf("rallied suppression %.1f, want at most %.0f", sq.sup(), tacSupRally)
	}
}

// 엄폐: 숲·바위·거대 구조물·건물 바로 옆은 든든한 엄폐, 두 칸 안은 가벼운 엄폐. 원거리 피해만 줄이고, 바짝 붙어 쏘면 듣지 않는다.
// 비행 유닛과 초대형 유닛은 엄폐를 얻지 못하고, 비행 유닛이 쏘면 한 단계 약해진다.
func TestTacticalCover(t *testing.T) {
	g := tacQuiet(t)
	tacRun(g, 1)
	p := g.P[0]
	x, y := tacOpenSpot(t, g)
	m := g.Map
	tx, ty := int(x), int(y)
	if c := g.tacCoverAt(x, y); c != tacCoverNone {
		t.Fatalf("open field has cover %d", c)
	}
	m.T[m.I(tx+1, ty)] = TForest
	if c := g.tacCoverAt(x, y); c != tacCoverHeavy {
		t.Errorf("next to forest: cover %d", c)
	}
	if c := g.tacCoverAt(x-1, y); c != tacCoverLight {
		t.Errorf("two tiles from forest: cover %d", c)
	}
	m.T[m.I(tx+1, ty)] = TGrass
	m.Occ[m.I(tx, ty+1)] = megaOcc
	if c := g.tacCoverAt(x, y); c != tacCoverHeavy {
		t.Errorf("next to a megastructure: cover %d", c)
	}
	m.Occ[m.I(tx, ty+1)] = 0
	// 거점 표식은 엄폐가 아니다
	pt := &g.Tac.Points[0]
	if mk := g.E(pt.EntID); mk != nil {
		tacField(g, int(pt.X), int(pt.Y), 3)
		m.Occ[m.I(int(pt.X), int(pt.Y))] = int32(mk.ID)
		if c := g.tacCoverAt(pt.X+1, pt.Y); c != tacCoverNone {
			t.Errorf("point marker gives cover %d", c)
		}
	}
	// 비탈: 높낮이가 있는 지도라면 비탈진 칸은 가벼운 엄폐
	if len(m.Relief) == (m.W+1)*(m.H+1) {
		s := m.W + 1
		old := m.Relief[(ty+1)*s+tx+1]
		m.Relief[(ty+1)*s+tx+1] = old + 12
		m.Relief[(ty+1)*s+tx+2] = old + 12
		if c := g.tacCoverAt(x, y); c != tacCoverLight {
			t.Errorf("slope: cover %d", c)
		}
		m.Relief[(ty+1)*s+tx+1], m.Relief[(ty+1)*s+tx+2] = old, old
	}
	// 피해: 원거리만 줄인다
	inf := tacUnitOf(t, g, p, func(u *UnitData) bool { return tacGroundOK(u) })
	sq := g.tacSpawnSquad(p, inf, x, y, false)
	tacPut(g, sq, x, y, 0)
	tgt := sq.alive()[0]
	tgt.X, tgt.Y = x, y
	foe := g.SpawnUnit(1, inf, x+6, y)
	open, _ := tacHit(g, foe, tgt, x+6, y, 10, true)
	m.T[m.I(tx, ty-1)] = TForest
	cov, _ := tacHit(g, foe, tgt, x+6, y, 10, true)
	melee, _ := tacHit(g, foe, tgt, x+1, y, 10, false)
	blank, _ := tacHit(g, foe, tgt, x+2, y, 10, true)
	if !tnear(cov, open*tacCoverHeavyMul, 1e-9) || !tnear(melee, open, 1e-9) || !tnear(blank, open, 1e-9) {
		t.Errorf("cover damage: open %.2f cover %.2f melee %.2f point blank %.2f", open, cov, melee, blank)
	}
	if g.tacSquadCover(sq) == tacCoverNone {
		g.tacSupTick(0.25)
	}
	// 비행 유닛이 쏘면 한 단계 약해진다
	var flyID int
	for _, o := range g.tacUnitOptions(p, true) {
		if u := GD.Units[o.UID]; u.Fly && !tacHuge(u) {
			flyID = o.UID
			break
		}
	}
	if flyID != 0 {
		fl := g.SpawnUnit(1, flyID, x+6, y)
		if fl != nil && fl.Flies() {
			d, _ := tacHit(g, fl, tgt, x+6, y, 10, true)
			if !tnear(d, 10*tacCoverLightMul, 1e-9) {
				t.Errorf("shot from a flyer at heavy cover: %.2f, want %.2f", d, 10*tacCoverLightMul)
			}
			fl.Dead = true
		}
		// 비행 분대는 엄폐를 얻지 못하고 측후방도 없다
		fsq := g.tacSpawnSquad(p, flyID, x, y, false)
		if f := fsq.alive(); len(f) > 0 && f[0].Flies() {
			f[0].X, f[0].Y, f[0].Dir = x, y, 0
			d, _ := tacHit(g, foe, f[0], x-6, y, 10, true)
			if !tnear(d, 10, 1e-9) {
				t.Errorf("flyer in cover from behind took %.2f, want 10", d)
			}
		}
	}
	foe.Dead = true
}

// 측후방 피해: 분대가 보는 방향을 기준으로 측면 +15%, 후방 +30%. 퇴각 중인 분대에는 붙지 않는다.
func TestTacticalFlank(t *testing.T) {
	g := tacQuiet(t)
	tacRun(g, 1)
	p := g.P[0]
	x, y := tacOpenSpot(t, g)
	inf := tacUnitOf(t, g, p, func(u *UnitData) bool { return tacGroundOK(u) })
	sq := g.tacSpawnSquad(p, inf, x, y, false)
	tacPut(g, sq, x, y, 0) // +x 쪽을 본다
	tgt := sq.alive()[0]
	foe := g.SpawnUnit(1, inf, x+1, y)
	front, _ := tacHit(g, foe, tgt, tgt.X+1, tgt.Y, 10, false)
	side, _ := tacHit(g, foe, tgt, tgt.X, tgt.Y-1, 10, false)
	rear, _ := tacHit(g, foe, tgt, tgt.X-1, tgt.Y, 10, false)
	if !tnear(front, 10, 1e-9) || !tnear(side, 10*(1+tacFlankSideDmg), 1e-9) || !tnear(rear, 10*(1+tacFlankRearDmg), 1e-9) {
		t.Errorf("front %.2f side %.2f rear %.2f", front, side, rear)
	}
	if sq.flankK != 2 || g.Time-sq.flankT > 0.01 {
		t.Errorf("rear hit not recorded: %d %.2f", sq.flankK, sq.flankT)
	}
	sq.Retreat = true
	if r, _ := tacHit(g, foe, tgt, tgt.X-1, tgt.Y, 10, false); !tnear(r, 10*tacRetreatDamage, 1e-9) && !tnear(r, 10, 1e-9) {
		t.Errorf("retreating squad took a flank bonus: %.2f", r)
	}
	sq.Retreat = false
	foe.Dead = true
}

// 대열: 방벽 대열(보병 — 느리고 정면 원거리 피해 감소), 돌파 쐐기(돌격형 보병·기동·기갑 — 돌격 피해, 측후방에 더 약함).
// 비행·초대형·지휘관·1기 분대는 쓰지 못한다. 바꾸면 잠깐 공격을 쉰다. 대열은 저장된다.
func TestTacticalFormations(t *testing.T) {
	g := tacQuiet(t)
	tacRun(g, 1)
	p := g.P[0]
	x, y := tacOpenSpot(t, g)
	nWall, nWedge, nFly := 0, 0, 0
	for _, f := range tacFamilies() {
		for _, k := range f {
			c := GD.CivByKey[k]
			for _, l := range LinesFor(c) {
				if !tacLineOK(l) {
					continue
				}
				u := GD.Units[l.Tiers[0][0]]
				if u == nil {
					continue
				}
				if tacFormOK(u, 4, tacFormWall) {
					nWall++
				}
				if tacFormOK(u, 4, tacFormWedge) {
					nWedge++
				}
				if u.Fly || tacHuge(u) {
					if tacFormOK(u, 4, tacFormWall) || tacFormOK(u, 4, tacFormWedge) {
						t.Errorf("%s (flyer or colossal) may form a line", u.Name)
					}
					nFly++
				}
				if tacFormOK(u, 1, tacFormWall) || tacFormOK(u, 1, tacFormWedge) {
					t.Errorf("%s: a one-unit squad may form a line", u.Name)
				}
			}
		}
	}
	t.Logf("first-tier lines: %d may form a bulwark line, %d a breach wedge, %d flyers/colossal (none)", nWall, nWedge, nFly)
	if nWall == 0 || nWedge == 0 {
		t.Fatal("no unit can use a formation")
	}
	inf := tacUnitOf(t, g, p, func(u *UnitData) bool { return tacWallInf(u) && tacGroundOK(u) })
	sq := g.tacSpawnSquad(p, inf, x, y, false)
	tacPut(g, sq, x, y, 0)
	e := sq.alive()[0]
	s0 := g.unitSpeed(e)
	if !g.TacSetForm(sq, tacFormWall) || sq.Form != tacFormWall {
		t.Fatal("could not form a bulwark line")
	}
	if e.Cool < tacFormSwitchSec-1e-9 {
		t.Errorf("switching did not pause attacks: %.2f", e.Cool)
	}
	if s1 := g.unitSpeed(e); !tnear(s1, s0*tacWallSpeed, 1e-9) {
		t.Errorf("wall speed %.3f, want %.3f", s1, s0*tacWallSpeed)
	}
	tacPut(g, sq, x, y, 0)
	foe := g.SpawnUnit(1, inf, x+6, y)
	tgt := sq.alive()[0]
	fr, _ := tacHit(g, foe, tgt, tgt.X+6, tgt.Y, 10, true)
	rr, _ := tacHit(g, foe, tgt, tgt.X-6, tgt.Y, 10, true)
	if !tnear(fr, 10*tacWallFrontRanged, 1e-9) || !tnear(rr, 10*(1+tacFlankRearDmg), 1e-9) {
		t.Errorf("wall: front ranged %.2f, rear ranged %.2f", fr, rr)
	}
	// 대열은 저장된다
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	g2, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	if s2 := g2.Tac.Squads[sq.ID]; s2 == nil || s2.Form != tacFormWall {
		t.Error("formation not saved")
	}
	// 퇴각하면 풀린다(효과만)
	sq.Retreat = true
	if sq.formOn() || g.tacSpeedMul(e) != 1 {
		t.Error("formation active while retreating")
	}
	sq.Retreat = false
	// 돌파 쐐기: 쉬었다가 처음 친 뒤 3초 동안 근접 +35%, 그 뒤로는 그대로. 측후방 추가 피해가 1.5배.
	wid := tacUnitOf(t, g, p, func(u *UnitData) bool { return tacWedgeOK(u) && tacGroundOK(u) })
	wq := g.tacSpawnSquad(p, wid, x-4, y, false)
	tacPut(g, wq, x-4, y, 0)
	if !g.TacSetForm(wq, tacFormWedge) {
		t.Fatal("could not form a wedge")
	}
	a := wq.alive()[0]
	victim := g.SpawnUnit(1, inf, x+3, y+3)
	vsq := g.tacSpawnSquad(g.P[1], inf, x+3, y+3, false)
	victim.Dead = true
	victim = vsq.alive()[0]
	tacPut(g, vsq, x+3, y+3, math.Pi)
	hit := func() float64 {
		victim.HP = victim.St.HP
		st := *a.St
		st.Rng = 0.8
		a.X, a.Y = victim.X-1, victim.Y // victim 이 -x 를 보므로 정면
		return g.tacDamage(a.ID, victim, 10, &st)
	}
	wq.hitT = g.Time - 100
	d1 := hit()
	g.Time += tacWedgeChargeSec + 0.5
	d2 := hit()
	if !tnear(d1, 10*tacWedgeCharge, 1e-9) || !tnear(d2, 10, 1e-9) {
		t.Errorf("wedge charge %.2f then %.2f", d1, d2)
	}
	ws := wq.alive()[1]
	side, _ := tacHit(g, foe, ws, ws.X, ws.Y-1, 10, false)
	if !tnear(side, 10*(1+tacFlankSideDmg*tacWedgeFlankMul), 1e-9) {
		t.Errorf("wedge side hit %.2f", side)
	}
	// 대열 무리 이동: 대열을 친 분대는 제 대열 자리로 간다
	g.tacMove(append(sq.alive(), wq.alive()...), x, y-6, 0)
	for _, e := range append(sq.alive(), wq.alive()...) {
		if e.Ord != OMove {
			t.Errorf("unit %d not moving after a line move", e.ID)
			break
		}
	}
	// 지휘관은 대열을 쓰지 않는다
	for _, s := range g.tacSquadsOf(0) {
		if s.Hero && (s.canForm(tacFormWall) || s.canForm(tacFormWedge)) {
			t.Error("commander may form a line")
		}
	}
	foe.Dead = true
}

// 특수 거점: 관측소는 주인 편에게 둘레 시야를 주고, 야전 구호소는 둘레의 주인 편 분대(기계·비행 포함)를 치료·수리한다.
// 플레이어마다 같은 상대 위치에 하나씩. 일반 거점은 그대로.
func TestTacticalSpecialPoints(t *testing.T) {
	for f := range tacFamilies() {
		for i, n := range []int{2, 3, 4} {
			var civs []string
			for k := 0; k < n; k++ {
				civs = append(civs, tcv(f, k+i))
			}
			size := []int{120, 144, 168}[i]
			g := tacGame(tmap(i+f), size, int64(30+i), 2, civs...)
			var kinds [tacKinds]int
			for _, pt := range g.Tac.Points {
				kinds[pt.Kind]++
			}
			t.Logf("fam %d %dp %d: points by kind %v", f, n, size, kinds)
			if kinds[tacWatch] > n || kinds[tacHospital] > n || len(g.Tac.Points) > tacMaxPoints {
				t.Errorf("too many special points: %v", kinds)
			}
			if kinds[tacWatch]%n != 0 || kinds[tacHospital]%n != 0 {
				t.Errorf("special points not one per player: %v", kinds)
			}
			tacCheckPoints(t, g, "special")
		}
	}
	g := tacQuiet(t)
	var watch, aid *TacPoint
	for i := range g.Tac.Points {
		switch g.Tac.Points[i].Kind {
		case tacWatch:
			watch = &g.Tac.Points[i]
		case tacHospital:
			aid = &g.Tac.Points[i]
		}
	}
	if watch == nil || aid == nil {
		t.Fatal("no special points on the quiet test map")
	}
	// 관측소: 주인이 되면 둘레가 보인다
	p := g.P[0]
	tacRun(g, 0.5)
	i := g.Map.I(int(watch.X)+5, int(watch.Y))
	seenBefore := p.Visible[i]
	watch.Owner = 0
	tacRun(g, 0.5)
	if !p.Visible[i] {
		t.Errorf("observation post does not reveal (before %v)", seenBefore)
	}
	if g.P[1].Visible[i] && !seenBefore {
		t.Log("enemy happens to see the spot")
	}
	// 야전 구호소: 싸우지 않는 분대를 치료한다(기계 유닛 포함)
	aid.Owner = 0
	var mech int
	for _, o := range g.tacUnitOptions(p, true) {
		if u := GD.Units[o.UID]; !u.Fly && tacSquadSize(u) >= 1 && v21MechanicalGround(u) {
			mech = o.UID
			break
		}
	}
	if mech == 0 {
		mech = tacUnitOf(t, g, p, tacGroundOK)
	}
	sq := g.tacSpawnSquad(p, mech, aid.X+2, aid.Y, false)
	g.tacRefreshSquads()
	e := sq.alive()[0]
	e.HP = e.St.HP * 0.5
	sq.hurtT = g.Time - 10
	sq.Sup = 40
	x, y := sq.center()
	if _, bd := g.tacNearestBase(0, x, y); bd <= tacBaseRadius {
		t.Skip("aid post next to the base")
	}
	h0 := e.HP
	g.tacSquadTick(1)
	if !tnear(e.HP-h0, e.St.HP*tacHospitalHeal, 1e-6) {
		t.Errorf("aid post healed %.2f, want %.2f (%s)", e.HP-h0, e.St.HP*tacHospitalHeal, e.U.Name)
	}
	g.tacSupTick(1)
	if !tnear(40-sq.Sup, tacSupRecover+tacHospitalSup, 1e-6) {
		t.Errorf("aid post suppression recovery %.2f", 40-sq.Sup)
	}
	// 싸우는 중이거나 남의 구호소면 듣지 않는다
	sq.hurtT = g.Time
	h0 = e.HP
	g.tacSquadTick(1)
	if e.HP != h0 {
		t.Error("healed in combat")
	}
	aid.Owner = 1
	sq.hurtT = g.Time - 10
	g.tacSquadTick(1)
	if e.HP != h0 {
		t.Error("healed by an enemy aid post")
	}
}

// 열세 보정: 승리 점수가 크게 뒤진 편은 점수가 조금 천천히 줄고 보충이 조금 싸다.
func TestTacticalComeback(t *testing.T) {
	g := tacQuiet(t)
	for i := range g.Tac.Points {
		if g.Tac.Points[i].Kind == tacVictory {
			g.Tac.Points[i].Owner = 1
		}
	}
	t0, t1 := teamOf(g.P[0]), teamOf(g.P[1])
	g.Tac.Score[t0], g.Tac.Score[t1] = 450, 500
	d0 := g.tacDrain(t0)
	if g.tacComeback(t0) != 0 || g.tacComeback(t1) != 0 {
		t.Fatal("comeback at a small gap")
	}
	g.Tac.Score[t0] = 500 - tacComebackFull
	if g.tacComeback(t0) != 1 {
		t.Errorf("comeback at full gap %.2f", g.tacComeback(t0))
	}
	if d := g.tacDrain(t0); !tnear(d, d0*(1-tacComebackDrain), 1e-9) {
		t.Errorf("drain %.3f, want %.3f", d, d0*(1-tacComebackDrain))
	}
	g.Tac.Score[t0] = 500 - (tacComebackGap+tacComebackFull)/2
	if !tnear(g.tacComeback(t0), 0.5, 1e-9) {
		t.Errorf("half comeback %.2f", g.tacComeback(t0))
	}
	sq := tacFirstSquad(t, g, 0)
	full := tacMemberCost(g.P[0], GD.Units[sq.UID])
	now := g.tacMemberCostNow(g.P[0], GD.Units[sq.UID])
	if now.F > full.F || now.F < math.Ceil(full.F*(1-tacComebackReinforce/2))-1e-9 || now.F > math.Ceil(full.F*(1-tacComebackReinforce/2))+1e-9 {
		t.Errorf("reinforcement cost %v → %v", full, now)
	}
	if g.tacMemberCostNow(g.P[1], GD.Units[sq.UID]) != tacMemberCost(g.P[1], GD.Units[sq.UID]) {
		t.Error("leader gets a discount")
	}
}

// 컴퓨터 지휘(2차): 제압이 높으면 미리 물리고, 지킬 때 엄폐 자리에 서고 방벽 대열을 치며, 전개해야 쏘는 포를 전개하고,
// 기술 단계를 위해 모으는 동안 방어 건물에 자원을 쓰지 않는다.
func TestTacticalAIPhase2(t *testing.T) {
	g := tacGame(tmap(0), 120, 11, 2, tcv(0, 0), tcv(0, 1))
	g.P[1].AI = nil
	a := g.P[0].AI
	tacRun(g, 3)
	p := g.P[0]
	x, y := tacOpenSpot(t, g)
	// 제압이 높은 분대는 와해 전에 물린다
	inf := tacUnitOf(t, g, p, func(u *UnitData) bool { return tacWallInf(u) && tacGroundOK(u) })
	sq := g.tacSpawnSquad(p, inf, x, y, false)
	tacPut(g, sq, x, y, 0)
	sq.Sup = tacAISupRetreat + 1
	sq.hurtT = g.Time
	a.tacRecover(g, p, g.tacSquadsOf(0))
	if !sq.Retreat || sq.Broken {
		t.Errorf("AI did not pull back a suppressed squad (retreat %v broken %v)", sq.Retreat, sq.Broken)
	}
	// 거점을 지킬 때: 엄폐 자리, 방벽 대열
	sq2 := g.tacSpawnSquad(p, inf, x, y+5, false)
	tacPut(g, sq2, x, y+5, 0)
	pt := &g.Tac.Points[0]
	tacField(g, int(pt.X), int(pt.Y), 6)
	g.Map.T[g.Map.I(int(pt.X)+2, int(pt.Y)+2)] = TForest
	tacTeleport(g, sq2, pt.X+4, pt.Y)
	g.tacRefreshSquads()
	a.tacSendPoint(g, sq2, tacJobHold, 0, pt)
	if c := g.tacCoverAt(sq2.jobX, sq2.jobY); c == tacCoverNone {
		t.Errorf("hold spot %.1f,%.1f has no cover", sq2.jobX, sq2.jobY)
	}
	if sq2.Form != tacFormWall {
		t.Errorf("holding squad formation %d, want bulwark line", sq2.Form)
	}
	// 쉬움은 대열을 쓰지 않는다
	a.Diff = 0
	g.TacSetForm(sq2, tacFormNone)
	a.tacPickForm(g, sq2, tacJobHold, pt.X, pt.Y)
	if sq2.Form != tacFormNone {
		t.Error("easy AI used a formation")
	}
	a.Diff = 2
	// 전개해야 쏘는 포: 적이 가까우면 전개, 없으면 접는다
	var cannon int
	for _, f := range tacFamilies()[:1] {
		for _, k := range f {
			for _, l := range LinesFor(GD.CivByKey[k]) {
				for _, tier := range l.Tiers {
					for _, uid := range tier {
						if u := GD.Units[uid]; u != nil && cannon == 0 {
							e := &Ent{U: u, T: EUnit}
							if v17OtherCannon(e) {
								cannon = uid
							}
						}
					}
				}
			}
		}
	}
	if cannon == 0 {
		t.Log("no deploy-to-fire unit in this edition")
		return
	}
	csq := g.tacSpawnSquad(p, cannon, x+2, y-6, false)
	g.tacRefreshSquads()
	if len(csq.alive()) == 0 {
		t.Fatal("cannon squad not spawned")
	}
	c := csq.alive()[0]
	foe := g.tacSpawnSquad(g.P[1], inf, c.X+6, c.Y, false)
	g.tacRefreshSquads()
	g.rebuildGrid()
	g.updateVisibility()
	a.tacDeploy(g, []*TacSquad{csq})
	if c.V17Other == nil || !c.V17Other.Deployed {
		t.Fatal("AI did not deploy a cannon with an enemy nearby")
	}
	if d := a.tacHQDPS(g, c, g.tacHQ(1)); d <= 0 {
		t.Errorf("deployed cannon HQ damage %.2f", d)
	}
	for _, e := range foe.alive() {
		e.Dead = true
		g.kill(e, -1)
	}
	g.tacRefreshSquads()
	g.rebuildGrid()
	for i := 0; i < 200 && c.V17Other.Deployed; i++ {
		g.Update(0.05)
		a.tacDeploy(g, []*TacSquad{csq})
	}
	if c.V17Other.Deployed {
		t.Error("AI did not pack up a cannon with no enemy around")
	}
}

// 컴퓨터끼리 한 판: 특수 거점을 차지하고, 대열을 쓰고, 제압이 일어나고, 측후방 타격이 일어난다.
func TestTacticalAIUsesPhase2(t *testing.T) {
	if testing.Short() {
		t.Skip("long game")
	}
	g := tacGame(tmap(0), 120, 314, 2, tcv(1, 1), tcv(1, 4))
	owned := [tacKinds]bool{}
	forms := [3]int{}
	broken, flanks, pinned := 0, 0, 0
	seen := map[int]bool{}
	last := 0.0
	for g.Time < 1500 && !g.Over {
		g.Update(0.05)
		if g.Time-last < 1 {
			continue
		}
		last = g.Time
		for _, pt := range g.Tac.Points {
			if pt.Owner >= 0 {
				owned[pt.Kind] = true
			}
		}
		for id, sq := range g.Tac.Squads {
			if sq.Form != tacFormNone {
				forms[sq.Form]++
			}
			if sq.Broken && !seen[id] {
				seen[id] = true
				broken++
			}
			if !sq.Broken {
				delete(seen, id)
			}
			if sq.flankK > 0 && g.Time-sq.flankT < 1 {
				flanks++
			}
			if sq.sup() >= tacSupPinned {
				pinned++
			}
		}
	}
	t.Logf("t=%.0f over=%v: special points owned watch=%v aid=%v, squad-seconds in bulwark line %d / breach wedge %d, breaks %d, squad-seconds pinned %d, flank hits %d | %s",
		g.Time, g.Over, owned[tacWatch], owned[tacHospital], forms[tacFormWall], forms[tacFormWedge], broken, pinned, flanks, tacLine(g))
	if !owned[tacWatch] && !owned[tacHospital] {
		t.Error("the AI never took a special point")
	}
	if forms[tacFormWall]+forms[tacFormWedge] == 0 {
		t.Errorf("the AI did not use formations: %v", forms)
	}
	if pinned == 0 || flanks == 0 {
		t.Errorf("no suppression (%d) or flank hits (%d) in a whole game", pinned, flanks)
	}
}

// 1차(2.5.2-public.7) 소스로 만든 전술 전투 저장 파일이 그대로 열리고 이어진다. 새 값은 기본값(제압 없음, 대열 없음)이 된다.
// 판본마다 진영이 달라 이 시험 파일은 공개판 소스로 만든 것이다. 없으면 건너뛴다.
func TestTacticalPhase1SaveLoads(t *testing.T) {
	tacNeedFiles(t)
	data, err := os.ReadFile(filepath.Join("testdata", "tactical_phase1.rsav"))
	if err != nil {
		t.Skip("fixture not available:", err)
	}
	tacLoad()
	name := "phase1-fixture-test.rsav"
	if err := storageWrite(filepath.Join(saveDir(), name), data); err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	g, err := LoadGameFrom(name)
	if err != nil {
		t.Skip("fixture made for another edition:", err)
	}
	if g.Tac == nil || g.S.Mode != tacMode || len(g.Tac.Squads) == 0 {
		t.Fatal("not a tactical save")
	}
	for _, pt := range g.Tac.Points {
		if pt.Kind > tacVictory {
			t.Errorf("phase-1 save has a special point: %+v", pt)
		}
	}
	if len(g.Tac.Points) != 5 {
		t.Errorf("%d points, the save had 5", len(g.Tac.Points))
	}
	retreating := 0
	for _, sq := range g.Tac.Squads {
		if sq.Sup != 0 || sq.Broken || sq.Form != 0 {
			t.Errorf("squad %d: phase-2 values not at their defaults: %+v", sq.ID, sq)
		}
		if len(sq.alive()) == 0 {
			t.Errorf("squad %d has no members", sq.ID)
		}
		if sq.Retreat {
			retreating++
		}
		for _, e := range sq.alive() {
			if g.tacSq(e) != sq {
				t.Errorf("unit %d not linked to squad %d", e.ID, sq.ID)
			}
		}
	}
	if retreating == 0 {
		t.Error("the fixture was saved with a squad in retreat")
	}
	if g.Time < 299 || g.Tac.Score[teamOf(g.P[0])] >= tacScoreStart && g.Tac.Score[teamOf(g.P[1])] >= tacScoreStart {
		t.Errorf("saved progress lost: t=%.0f score %v", g.Time, g.Tac.Score)
	}
	if hq := g.tacHQ(0); hq == nil || hq.St.HP < 5000 {
		t.Fatalf("headquarters not restored: %+v", hq)
	}
	t.Logf("loaded: %s", tacLine(g))
	for g.Time < 4200 && !g.Over {
		g.Update(0.05)
	}
	t.Logf("played on: over=%v %q %s", g.Over, g.WinText, tacLine(g))
	if !g.Over {
		t.Error("the loaded phase-1 game did not reach a decision")
	}
	// 다시 저장하고 열어도 그대로
	g2, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	tacRun(g2, 5)
	n2, err := SaveGameTo(g2)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(n2)
	g3, err := LoadGameFrom(n2)
	if err != nil || g3.Tac == nil || len(g3.Tac.Squads) != len(g2.Tac.Squads) || len(g3.Tac.Points) != 5 {
		t.Fatalf("re-saved phase-1 game: %v", err)
	}
}

// 기존 모드에는 2차 값이 전혀 붙지 않는다: 분대 없음, 공격 대기·이동 속도 그대로, 숲 옆·뒤에서 맞아도 피해 그대로.
func TestTacticalPhase2LeavesClassicAlone(t *testing.T) {
	g := NewGame(Settings{Mode: "random", MapType: tmap(0), MapSize: 120, Seed: 19, Difficulty: 2,
		Players: []PlayerSetup{{CivKey: tcv(0, 0), Human: true}, {CivKey: tcv(0, 1), Color: 1}}})
	for g.Time < 200 {
		g.Update(0.05)
	}
	if g.Tac != nil {
		t.Fatal("tactical state in a classic game")
	}
	var a, b *Ent
	n := 0
	for _, e := range g.Kuli {
		if e.Squad != 0 || g.tacSq(e) != nil {
			t.Fatalf("classic entity linked to a squad: %s", e.Name())
		}
		if g.tacRateMul(e) != 1 || g.tacSpeedMul(e) != 1 {
			t.Fatal("phase-2 multipliers apply in a classic game")
		}
		if e.T == EUnit && !e.Dead && e.IsMilitary() {
			n++
			if e.Owner == 1 && a == nil {
				a = e
			} else if e.Owner == 0 && b == nil {
				b = e
			}
		}
	}
	if a == nil || b == nil {
		t.Skip("no military units yet")
	}
	// 숲 옆에서 등 뒤로 맞아도 피해는 그대로
	b.X, b.Y = 30.5, 34.5
	a.X, a.Y = 30.5, 30.5
	dmg := func(dir float64, forest Terrain) float64 {
		b.Dir = dir
		b.HP = b.St.HP
		b.Shield = 0
		g.Map.T[g.Map.I(31, 34)] = forest
		st := *a.St
		st.Rng = 6
		st.Attacks = map[int]float64{}
		for c, r := range b.St.Armors {
			st.Attacks[c] = r + 7 // 방어를 넘는 피해
		}
		g.dealDamage(1, a.ID, &st, b, 1)
		return b.St.HP - b.HP
	}
	d0 := dmg(-math.Pi/2, TGrass)
	if d0 <= 0 || dmg(math.Pi/2, TGrass) != d0 || dmg(math.Pi/2, TForest) != d0 || dmg(0, TForest) != d0 {
		t.Errorf("classic damage depends on facing or cover: %.2f", d0)
	}
	t.Logf("%d military units checked; classic ranged damage %.1f whatever the facing or cover", n, d0)
}
