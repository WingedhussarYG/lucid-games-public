package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

// 전술 전투 2차 시험: 사기, 엄폐, 측후방 피해, 진형, 특수 거점, 열세 보정, 컴퓨터 지휘, 1차 저장 파일.

// tacUnitOf: 조건에 맞는 첫 생산 병종(문명·판본 이름을 쓰지 않는다).
func tacUnitOf(t *testing.T, g *Game, p *Player, ok func(u *UnitData) bool) int {
	t.Helper()
	for _, o := range g.tacUnitOptions(p, true) {
		if u := GD.Units[o.UID]; ok(u) && tacSquadSize(u) >= 2 {
			return o.UID
		}
	}
	t.Fatal("no matching unit")
	return 0
}

func tacMeleeInf(u *UnitData) bool { return u.Cat == "infantry" && u.Rng <= 2 }
func tacCav(u *UnitData) bool      { return u.Cat == "cavalry" && u.Rng <= 2 }
func tacArcher(u *UnitData) bool   { return u.Cat == "archer" && u.Rng > 2 }

// tacField: (cx,cy) 둘레를 평평한 빈 땅으로 만든다(엄폐 없음).
func tacField(g *Game, cx, cy, r int) {
	g.tacClear(cx, cy, r)
	m := g.Map
	for dy := -r - 2; dy <= r+2; dy++ {
		for dx := -r - 2; dx <= r+2; dx++ {
			if m.In(cx+dx, cy+dy) && len(m.Hgt) == m.W*m.H {
				m.Hgt[m.I(cx+dx, cy+dy)] = 60
			}
		}
	}
}

// tacOpenSpot: 본부·거점에서 떨어진 빈 들판 한가운데(평평하게 고른 뒤 돌려준다).
func tacOpenSpot(t *testing.T, g *Game) (float64, float64) {
	t.Helper()
	m := g.Map
	best, bd := -1, 0.0
	for y := 14; y < m.H-14; y += 3 {
		for x := 14; x < m.W-14; x += 3 {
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

// tacPut: 분대를 (x,y) 둘레에 한 줄로 세우고 모두 dir 방향을 보게 한다.
func tacPut(g *Game, sq *TacSquad, x, y, dir float64) {
	for i, e := range sq.alive() {
		e.X, e.Y = x, y+float64(i)-float64(len(sq.alive())-1)/2
		e.Dir = dir
		e.Ord, e.Path, e.Tgt, e.Moving = OIdle, nil, 0, false
	}
	g.rebuildGrid()
	g.tacRefreshSquads()
}

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// 사기: 사상자·피해·측후방·수적 열세·지휘관 전사·이웃 분대 전멸로 떨어지고, 전투 밖에서(기지·지휘관 곁에서 더 빨리) 돌아온다.
// 낮으면 공격이 느려지고 빗나가며, 꺾이면 스스로 퇴각하고, 퇴각을 마치면 얼마쯤 되찾는다.
func TestTacticalMorale(t *testing.T) {
	g := tacQuiet(t)
	tacRun(g, 2)
	p := g.P[0]
	x, y := tacOpenSpot(t, g)
	inf := tacUnitOf(t, g, p, tacMeleeInf)
	sq := g.tacSpawnSquad(p, inf, x, y, false)
	tacPut(g, sq, x, y, 0)
	if sq.morale() != 100 || sq.shaken() != 0 || sq.rateMul() != 1 {
		t.Fatalf("fresh squad: morale %.1f", sq.morale())
	}
	inCombat := func() { sq.hurtT = g.Time }
	// 사상자: 한 명을 잃으면 tacMoraleDeath / 정원
	inCombat()
	g.tacMoraleTick(0.25)
	g.kill(sq.members[0], -1)
	g.tacRefreshSquads()
	g.tacMoraleTick(0.25)
	if want := tacMoraleDeath / float64(sq.Size); !near(sq.MorLoss, want, 1e-6) {
		t.Errorf("casualty: lost %.2f, want %.2f", sq.MorLoss, want)
	}
	// 피해: 분대 전체 체력만큼 받으면 tacMoraleDamage. 측면 ×1.6, 후방 ×2.2
	tgt := sq.alive()[0]
	loss := func(ax, ay float64) (float64, float64) {
		sq.MorLoss = 0
		tgt.HP = tgt.St.HP
		foe := g.SpawnUnit(1, inf, ax, ay)
		d := g.tacDamage(foe.ID, tgt, 10, foe.St)
		foe.Dead = true
		return d, sq.MorLoss
	}
	_, front := loss(tgt.X+1, tgt.Y)
	_, side := loss(tgt.X, tgt.Y+1)
	_, rear := loss(tgt.X-1, tgt.Y)
	if want := tacMoraleDamage * 10 / sq.fullHP(); !near(front, want, 1e-6) {
		t.Errorf("damage morale: %.3f, want %.3f", front, want)
	}
	if !near(side/front, tacMoraleSideMul*(1+tacFlankSideDmg), 1e-6) || !near(rear/front, tacMoraleRearMul*(1+tacFlankRearDmg), 1e-6) {
		t.Errorf("flank morale: front %.3f side %.3f rear %.3f", front, side, rear)
	}
	// 숙련 분대는 덜 깎인다
	sq.Rank = 2
	sq.MorLoss = 0
	sq.loseMorale(10)
	if !near(sq.MorLoss, 10*(1-2*tacMoraleVetShield), 1e-9) {
		t.Errorf("veteran shield: %.2f", sq.MorLoss)
	}
	sq.Rank = 0
	// 수적 열세: 둘레의 적 전력이 1.5배 이상이면 싸우는 동안 초당 2
	var foes []*TacSquad
	for i := 0; i < 2; i++ {
		f := g.tacSpawnSquad(g.P[1], inf, x+4, y+float64(i*3)-2, false)
		tacPut(g, f, x+4, y+float64(i*4)-2, math.Pi)
		foes = append(foes, f)
	}
	sq.MorLoss = 0
	inCombat()
	g.tacMoraleTick(1)
	if !near(sq.MorLoss, tacMoraleOutnumberLoss, 1e-6) {
		t.Errorf("outnumbered: lost %.2f, want %.2f", sq.MorLoss, tacMoraleOutnumberLoss)
	}
	// 같은 편이 곁에 있으면 열세가 아니다
	mate := g.tacSpawnSquad(p, inf, x-3, y, false)
	tacPut(g, mate, x-3, y, 0)
	sq.MorLoss = 0
	inCombat()
	g.tacMoraleTick(1)
	if sq.MorLoss != 0 {
		t.Errorf("not outnumbered but lost %.2f", sq.MorLoss)
	}
	// 가까운 아군 분대 전멸
	for _, e := range mate.alive() {
		g.kill(e, -1)
	}
	inCombat()
	g.tacRefreshSquads()
	if !near(sq.MorLoss, tacMoraleSquadLost, 1e-6) {
		t.Errorf("nearby squad lost: %.2f, want %.2f", sq.MorLoss, tacMoraleSquadLost)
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
	if hero == nil {
		t.Fatal("no commander")
	}
	if hero.morale() != 100 {
		t.Error("commander has morale loss")
	}
	far := tacFirstSquad(t, g, 0)
	if far == sq {
		t.Fatal("first squad is the test squad")
	}
	tacPut(g, hero, x-2, y, 0)
	g.tacMoraleTick(0.01) // 지휘관 위치를 적는다
	sq.MorLoss, far.MorLoss = 0, 0
	sq.cmdNear = false
	hero.members[0].HP = 0
	g.kill(hero.members[0], -1)
	inCombat()
	far.hurtT = g.Time
	g.tacRefreshSquads()
	if !near(sq.MorLoss, tacMoraleCmdDeathNear, 1e-6) || !near(far.MorLoss, tacMoraleCmdDeath, 1e-6) {
		t.Errorf("commander death: near %.1f (want %.0f), far %.1f (want %.0f)", sq.MorLoss, tacMoraleCmdDeathNear, far.MorLoss, tacMoraleCmdDeath)
	}
	// 회복: 전투 밖에서 초당 2.5, 본부 곁에서는 +5
	sq.MorLoss, far.MorLoss = 40, 40
	sq.hurtT, far.hurtT = g.Time-10, g.Time-10
	fx, fy := far.center()
	if _, bd := g.tacNearestBase(0, fx, fy); bd > tacBaseRadius {
		t.Fatalf("starting squad is %.1f from base", bd)
	}
	g.tacMoraleTick(1)
	if !near(40-sq.MorLoss, tacMoraleRecover, 1e-6) || !near(40-far.MorLoss, tacMoraleRecover+tacMoraleBaseRecover, 1e-6) {
		t.Errorf("recovery: field %.2f base %.2f", 40-sq.MorLoss, 40-far.MorLoss)
	}
	// 싸우는 중에는 돌아오지 않는다
	sq.MorLoss = 40
	inCombat()
	g.tacMoraleTick(1)
	if sq.MorLoss != 40 {
		t.Errorf("recovered in combat: %.2f", sq.MorLoss)
	}
	// 동요: 사기 35 → 절반만큼 동요 → 공격 속도 -12.5%, 빗나감 +10%
	sq.MorLoss = 65
	if !near(sq.shaken(), 0.5, 1e-9) || !near(sq.rateMul(), 1-tacShakenRate/2, 1e-9) {
		t.Errorf("shaken %.3f rate %.3f", sq.shaken(), sq.rateMul())
	}
	e := sq.alive()[0]
	e.Cool = 1
	g.updateUnit(e, 0.1)
	if !near(1-e.Cool, 0.1*sq.rateMul(), 1e-9) {
		t.Errorf("cooldown ran %.4f in 0.1s, want %.4f", 1-e.Cool, 0.1*sq.rateMul())
	}
	miss := 0
	for i := 0; i < 20000; i++ {
		if g.tacMiss(e.ID, false) {
			miss++
		}
	}
	if f := float64(miss) / 20000; !near(f, tacShakenMiss/2, 0.015) {
		t.Errorf("extra misses %.3f, want %.3f", f, tacShakenMiss/2)
	}
	sq.MorLoss = 0
	if g.tacMiss(e.ID, false) || !g.tacMiss(e.ID, true) {
		t.Error("steady squad: miss changed")
	}
	// 붕괴: 스스로 퇴각하고, 도착하면 사기를 얼마쯤 되찾는다
	sq.MorLoss = 100 - tacMoraleBreak + 1
	inCombat()
	g.tacMoraleTick(0.25)
	if !sq.Retreat || !sq.Broken {
		t.Fatalf("broken squad did not retreat (retreat %v broken %v)", sq.Retreat, sq.Broken)
	}
	before := sq.MorLoss
	sq.loseMorale(30)
	if sq.MorLoss != before {
		t.Error("retreating squad lost morale")
	}
	for i := 0; i < 2400 && sq.Retreat; i++ {
		g.Update(0.05)
	}
	if sq.Retreat || sq.Broken || len(sq.alive()) == 0 {
		t.Fatalf("retreat did not finish: %+v", sq)
	}
	if sq.morale() < tacMoraleRally-1e-9 {
		t.Errorf("rallied morale %.1f, want at least %.0f", sq.morale(), tacMoraleRally)
	}
	// 지휘관 곁: 덜 깎이고 더 빨리 돌아온다
	p.Res = [4]float64{1000, 0, 1000, 1000}
	h2 := g.tacSpawnSquad(p, tacCommanderID(p.Civ), 0, 0, true)
	cx, cy := sq.center()
	tacPut(g, h2, cx+1, cy, 0)
	sq.hurtT = g.Time
	g.tacMoraleTick(0.01)
	if !sq.cmdNear {
		t.Fatal("commander not noticed")
	}
	sq.MorLoss = 0
	sq.loseMorale(10)
	if !near(sq.MorLoss, 10*tacMoraleCmdShield, 1e-9) {
		t.Errorf("commander shield: %.2f", sq.MorLoss)
	}
}

// 엄폐: 숲·건물 바로 옆은 든든한 엄폐, 두 칸 안이거나 굴곡진 땅은 가벼운 엄폐. 원거리 피해만 줄이고, 바짝 붙어 쏘면 듣지 않는다.
func TestTacticalCover(t *testing.T) {
	g := tacQuiet(t)
	x, y := tacOpenSpot(t, g)
	m := g.Map
	ix, iy := int(x), int(y)
	if c := g.tacCoverAt(x, y); c != tacCoverNone {
		t.Fatalf("open field has cover %d", c)
	}
	m.T[m.I(ix+3, iy)] = TForest
	for d, want := range map[int]int{2: tacCoverHeavy, 1: tacCoverLight, 0: tacCoverNone} {
		if c := g.tacCoverAt(x+float64(d), y); c != want {
			t.Errorf("%d tiles from forest: cover %d, want %d", 3-d, c, want)
		}
	}
	m.T[m.I(ix+3, iy)] = TGrass
	// 건물
	b := g.PlaceBuilding(0, BTower, ix-4, iy, true)
	if c := g.tacCoverAt(b.CX()+1, b.CY()); c != tacCoverHeavy {
		t.Errorf("next to a building: cover %d", c)
	}
	if c := g.tacCoverAt(b.CX()+2, b.CY()); c != tacCoverLight {
		t.Errorf("two tiles from a building: cover %d", c)
	}
	// 굴곡진 땅
	m.Hgt[m.I(ix, iy+5)] = uint8(60 + tacCoverSlope)
	if c := g.tacCoverAt(x, y+4); c != tacCoverLight {
		t.Errorf("broken ground: cover %d", c)
	}
	// 피해
	p := g.P[0]
	inf := tacUnitOf(t, g, p, tacMeleeInf)
	sq := g.tacSpawnSquad(p, inf, x, y, false)
	shot := func(cover Terrain, dist float64, ranged bool) float64 {
		m.T[m.I(ix-1, iy)] = TGrass
		m.T[m.I(ix-2, iy)] = TGrass
		tacPut(g, sq, x, y, 0)
		tgt := sq.alive()[0]
		tgt.X, tgt.Y = x, y
		switch cover {
		case TForest:
			m.T[m.I(ix-1, iy)] = TForest
		case TDirt: // 가벼운 엄폐: 두 칸 떨어진 숲
			m.T[m.I(ix-2, iy)] = TForest
		}
		st := &Stats{}
		if ranged {
			st = &Stats{Projectile57: true, SourceX57: x + dist, SourceY57: y}
		}
		sq.MorLoss = 0
		return g.tacDamage(0, tgt, 10, st)
	}
	for _, c := range []struct {
		name   string
		cover  Terrain
		dist   float64
		ranged bool
		want   float64
	}{
		{"open, ranged", TGrass, 6, true, 10},
		{"heavy cover, ranged", TForest, 6, true, 10 * tacCoverHeavyMul},
		{"light cover, ranged", TDirt, 6, true, 10 * tacCoverLightMul},
		{"heavy cover, point blank", TForest, 2, true, 10},
		{"heavy cover, melee", TForest, 1, false, 10},
	} {
		if d := shot(c.cover, c.dist, c.ranged); !near(d, c.want, 1e-9) {
			t.Errorf("%s: damage %.2f, want %.2f", c.name, d, c.want)
		}
	}
	// 분대 표시: 절반 이상이 엄폐에 있으면 분대도 엄폐
	m.T[m.I(ix-1, iy)] = TGrass
	m.T[m.I(ix-2, iy)] = TGrass
	for dy := -3; dy <= 3; dy++ {
		m.T[m.I(ix-1, iy+dy)] = TForest
	}
	tacPut(g, sq, x, y, 0)
	g.tacMoraleTick(0.25)
	if sq.cover != tacCoverHeavy {
		t.Errorf("squad cover %d, want heavy", sq.cover)
	}
	// 실제 사격: 같은 궁병이 같은 거리에서 쏠 때 엄폐한 분대가 덜 맞는다
	arch := tacUnitOf(t, g, g.P[1], tacArcher)
	total := func() float64 {
		var foes []*Ent
		for i := 0; i < 4; i++ {
			a := g.SpawnUnit(1, arch, x+5, y+float64(i)-1.5)
			foes = append(foes, a)
		}
		for _, e := range sq.alive() {
			e.HP, e.Stand = e.St.HP, true
		}
		g.rebuildGrid()
		hp0 := sq.hpFrac()
		for i := 0; i < 20*8; i++ {
			for _, e := range sq.alive() {
				e.HP = math.Max(e.HP, 5)
				e.Ord, e.Tgt = OIdle, 0
			}
			sq.MorLoss = 0
			g.Update(0.05)
		}
		for _, a := range foes {
			a.Dead = true
		}
		g.Proj = nil
		return hp0 - sq.hpFrac()
	}
	covered := total()
	for dy := -3; dy <= 3; dy++ {
		m.T[m.I(ix-1, iy+dy)] = TGrass
	}
	tacPut(g, sq, x, y, 0)
	open := total()
	t.Logf("archers for 8s: %.3f of the squad's strength lost in the open, %.3f in heavy cover", open, covered)
	if open <= 0 || covered >= open*0.85 {
		t.Errorf("cover did not reduce ranged damage: open %.3f covered %.3f", open, covered)
	}
}

// 측후방 피해: 분대가 보는 방향을 기준으로 측면 +15%, 후방 +30%. 퇴각 중인 분대에는 붙지 않는다.
func TestTacticalFlank(t *testing.T) {
	g := tacQuiet(t)
	x, y := tacOpenSpot(t, g)
	p := g.P[0]
	inf := tacUnitOf(t, g, p, tacMeleeInf)
	sq := g.tacSpawnSquad(p, inf, x, y, false)
	tacPut(g, sq, x, y, 0) // 모두 +x 를 본다
	tgt := sq.alive()[0]
	foe := g.SpawnUnit(1, inf, x+8, y)
	hit := func(ax, ay float64, ranged bool) float64 {
		sq.MorLoss, sq.flankK, sq.flankT = 0, 0, 0
		foe.X, foe.Y = ax, ay
		st := &Stats{}
		if ranged {
			st = &Stats{Projectile57: true, SourceX57: ax, SourceY57: ay}
		}
		return g.tacDamage(foe.ID, tgt, 100, st)
	}
	g.Time = 50
	for _, c := range []struct {
		name   string
		dx, dy float64
		want   float64
		arc    int
	}{
		{"front", 5, 0, 100, 0},
		{"front, oblique", 5, 4, 100, 0},
		{"side", 0, 5, 100 * (1 + tacFlankSideDmg), 1},
		{"side, slightly behind", -1, 5, 100 * (1 + tacFlankSideDmg), 1},
		{"rear", -5, 0, 100 * (1 + tacFlankRearDmg), 2},
		{"rear, oblique", -5, 2, 100 * (1 + tacFlankRearDmg), 2},
	} {
		for _, ranged := range []bool{false, true} {
			if d := hit(tgt.X+c.dx, tgt.Y+c.dy, ranged); !near(d, c.want, 1e-9) {
				t.Errorf("%s (ranged %v): damage %.1f, want %.1f", c.name, ranged, d, c.want)
			}
			if sq.flankK != c.arc || c.arc > 0 && sq.flankT != g.Time {
				t.Errorf("%s: flank mark %d at %.0f", c.name, sq.flankK, sq.flankT)
			}
		}
	}
	// 분대가 돌아서면 정면이 바뀐다
	tacPut(g, sq, x, y, math.Pi)
	if d := hit(tgt.X-5, tgt.Y, false); d != 100 {
		t.Errorf("after turning round: %.1f", d)
	}
	// 흩어져 싸우는 분대는 맞은 유닛의 방향으로 따진다
	for i, e := range sq.alive() {
		e.Dir = float64(i) * 2 * math.Pi / float64(len(sq.alive()))
	}
	if _, _, ok := sq.facing(); ok {
		t.Error("scattered squad reports one facing")
	}
	tgt.Dir = math.Pi / 2
	if d := hit(tgt.X, tgt.Y-5, false); !near(d, 100*(1+tacFlankRearDmg), 1e-9) {
		t.Errorf("unit facing: %.1f", d)
	}
	// 퇴각 중에는 측후방 피해 없이 퇴각 감소만
	tacPut(g, sq, x, y, 0)
	sq.Retreat = true
	g.tacRefreshSquads()
	if d := hit(tgt.X-5, tgt.Y, false); !near(d, 100*tacRetreatDamage, 1e-9) {
		t.Errorf("retreating: %.1f", d)
	}
	sq.Retreat = false
	g.tacRefreshSquads()
	// 실제 전투: 뒤에서 덮친 쪽이 같은 시간에 더 큰 피해를 준다
	fight := func(behind bool) float64 {
		a := g.tacSpawnSquad(g.P[1], inf, x+3, y, false)
		tacPut(g, sq, x, y, 0)
		for _, e := range sq.alive() {
			e.HP, e.Stand = e.St.HP, true
		}
		if behind {
			tacPut(g, a, x-1.2, y, 0)
		} else {
			tacPut(g, a, x+1.2, y, math.Pi)
		}
		for i, e := range a.alive() {
			g.CmdAttack(e, sq.alive()[i%len(sq.alive())])
		}
		hp := sq.hpFrac()
		for i := 0; i < 20*3; i++ {
			for _, e := range sq.alive() {
				e.HP = math.Max(e.HP, 5)
				e.Ord, e.Tgt, e.Dir = OIdle, 0, 0 // 돌아서지 못하게 붙든다
			}
			g.Update(0.05)
		}
		for _, e := range a.alive() {
			e.Dead = true
		}
		g.tacRefreshSquads()
		return hp - sq.hpFrac()
	}
	front, rear := fight(false), fight(true)
	t.Logf("3s of melee: %.3f of strength lost from the front, %.3f from the rear", front, rear)
	if front <= 0 || rear < front*1.15 {
		t.Errorf("rear attack not stronger: front %.3f rear %.3f", front, rear)
	}
}

// 진형: 방패벽(근접 보병 — 느리고 정면 원거리 피해 감소), 쐐기(근접 보병·기병 — 돌격 피해, 측후방에 더 약함).
func TestTacticalFormations(t *testing.T) {
	g := tacQuiet(t)
	x, y := tacOpenSpot(t, g)
	p := g.P[0]
	inf := tacUnitOf(t, g, p, tacMeleeInf)
	sq := g.tacSpawnSquad(p, inf, x, y, false)
	tacPut(g, sq, x, y, 0)
	// 쓸 수 있는 병종
	for _, o := range g.tacUnitOptions(p, true) {
		u := GD.Units[o.UID]
		n := tacSquadSize(u)
		wall, wedge := tacFormOK(u, n, tacFormWall), tacFormOK(u, n, tacFormWedge)
		switch {
		case u.Rng > 2 || n < 2:
			if wall || wedge {
				t.Errorf("%s (%s, range %.0f, %d): formation allowed", u.Name, u.Cat, u.Rng, n)
			}
		case u.Cat == "infantry":
			if !wall || !wedge {
				t.Errorf("%s: melee infantry should have both formations", u.Name)
			}
		case u.Cat == "cavalry":
			if wall || !wedge {
				t.Errorf("%s: cavalry should have the wedge only", u.Name)
			}
		}
	}
	for _, s := range g.tacSquadsOf(0) {
		if s.Hero && (s.canForm(tacFormWall) || s.canForm(tacFormWedge) || g.TacSetForm(s, tacFormWedge)) {
			t.Error("commander can take a formation")
		}
	}
	// 방패벽
	e := sq.alive()[0]
	v0 := g.unitSpeed(e)
	if !g.TacSetForm(sq, tacFormWall) || sq.Form != tacFormWall || g.TacSetForm(sq, tacFormWall) {
		t.Fatal("shield wall not set")
	}
	if e.Cool < tacFormSwitchSec {
		t.Errorf("no pause after changing formation: %.2f", e.Cool)
	}
	if v := g.unitSpeed(e); !near(v/v0, tacWallSpeed, 1e-9) {
		t.Errorf("shield wall speed ×%.3f, want ×%.2f", v/v0, tacWallSpeed)
	}
	tacPut(g, sq, x, y, 0)
	shot := func(dx float64) float64 {
		sq.MorLoss = 0
		return g.tacDamage(0, e, 100, &Stats{Projectile57: true, SourceX57: e.X + dx, SourceY57: e.Y})
	}
	if d := shot(7); !near(d, 100*tacWallFrontRanged, 1e-9) {
		t.Errorf("shield wall, arrows from the front: %.1f, want %.1f", d, 100*tacWallFrontRanged)
	}
	if d := shot(-7); !near(d, 100*(1+tacFlankRearDmg), 1e-9) {
		t.Errorf("shield wall, arrows from behind: %.1f", d)
	}
	sq.MorLoss = 0
	if d := g.tacDamage(0, e, 100, &Stats{}); d != 100 {
		t.Errorf("shield wall, melee: %.1f", d)
	}
	// 줄: 모두 같은 앞뒤 위치, 좌우로 나란히
	slots := tacFormSlots(sq.alive(), x, y, 1, 0, tacFormWall)
	for _, s := range slots {
		if !near(s.X, x, 1e-9) {
			t.Errorf("wall slot off the line: %+v", s)
		}
	}
	if w := math.Abs(slots[0].Y - slots[len(slots)-1].Y); w < 0.5 {
		t.Errorf("wall has no width: %v", slots)
	}
	// 혼자 남으면 진형이 풀린다
	for _, o := range sq.alive()[1:] {
		o.HP = 0
	}
	if sq.formOn() || g.unitSpeed(e) != v0 || shot(7) != 100 {
		t.Error("a lone survivor still has the shield wall")
	}
	for _, o := range sq.members {
		o.HP = o.St.HP
	}
	// 쐐기
	if !g.TacSetForm(sq, tacFormWedge) || g.unitSpeed(e) != v0 {
		t.Fatal("wedge not set or slowed")
	}
	slots = tacFormSlots(sq.alive(), x, y, 1, 0, tacFormWedge)
	tip, tipN := math.Inf(-1), 0
	for _, s := range slots {
		if s.X > tip+1e-9 {
			tip, tipN = s.X, 1
		} else if near(s.X, tip, 1e-9) {
			tipN++
		}
	}
	var left, right int
	for _, s := range slots {
		if s.Y < y-1e-9 {
			left++
		} else if s.Y > y+1e-9 {
			right++
		}
	}
	if tipN != 1 || abs(left-right) > 1 || left == 0 {
		t.Errorf("wedge shape: %v (tip %d, left %d, right %d)", slots, tipN, left, right)
	}
	// 측후방에 더 약하다
	tacPut(g, sq, x, y, 0)
	if d := shot(-7); !near(d, 100*(1+tacFlankRearDmg*tacWedgeFlankMul), 1e-9) {
		t.Errorf("wedge hit from behind: %.1f", d)
	}
	// 돌격: 첫 근접 타격부터 3초 동안 +35%, 8초 쉬어야 다시
	foe := g.tacSpawnSquad(g.P[1], inf, x+1, y, false)
	tacPut(g, foe, x+1, y, math.Pi)
	ft := foe.alive()[0]
	strike := func() float64 {
		foe.MorLoss = 0
		return g.tacDamage(e.ID, ft, 100, e.St)
	}
	g.Time = 100
	sq.meleeT = g.Time - tacWedgeRearmSec
	if d := strike(); !near(d, 100*tacWedgeCharge, 1e-9) {
		t.Errorf("charge: %.1f", d)
	}
	g.Time += tacWedgeChargeSec - 0.5
	if d := strike(); !near(d, 100*tacWedgeCharge, 1e-9) {
		t.Errorf("charge, second strike: %.1f", d)
	}
	g.Time += 1
	if d := strike(); d != 100 {
		t.Errorf("after the charge: %.1f", d)
	}
	g.Time += tacWedgeRearmSec - 1
	if d := strike(); d != 100 {
		t.Errorf("charge came back too early: %.1f", d)
	}
	g.Time += tacWedgeRearmSec
	foe.MorLoss = 0
	d := g.tacDamage(e.ID, ft, 100, e.St)
	if !near(d, 100*tacWedgeCharge, 1e-9) {
		t.Errorf("charge after resting: %.1f", d)
	}
	if want := tacMoraleDamage * math.Min(d, ft.HP) / foe.fullHP() * tacWedgeShock; !near(foe.MorLoss, want, 1e-6) {
		t.Errorf("charge shock: morale -%.2f, want -%.2f", foe.MorLoss, want)
	}
	// 원거리 공격이나 진형이 없는 분대는 돌격하지 않는다
	g.Time += 20
	if d := g.tacDamage(e.ID, ft, 100, &Stats{Projectile57: true, SourceX57: e.X, SourceY57: e.Y}); d != 100 {
		t.Errorf("ranged charge: %.1f", d)
	}
	g.TacSetForm(sq, tacFormNone)
	g.Time += 20
	if d := strike(); d != 100 {
		t.Errorf("no formation, charge: %.1f", d)
	}
	for _, o := range foe.alive() {
		o.Dead = true
	}
	g.tacRefreshSquads()
	// 이동: 방패벽을 친 분대는 줄을 지어 도착한다. 진형이 없는 분대는 기존 대형 이동 그대로.
	g.TacSetForm(sq, tacFormWall)
	tacPut(g, sq, x-4, y, 0)
	g.tacMove(sq.alive(), x+4, y, 0)
	for i := 0; i < 20*40; i++ {
		g.Update(0.05)
		idle := true
		for _, o := range sq.alive() {
			idle = idle && o.Ord == OIdle
		}
		if idle {
			break
		}
	}
	minX, maxX, minY, maxY := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, o := range sq.alive() {
		minX, maxX = math.Min(minX, o.X), math.Max(maxX, o.X)
		minY, maxY = math.Min(minY, o.Y), math.Max(maxY, o.Y)
	}
	if maxX-minX > 0.9 || maxY-minY < 1 || !near((minX+maxX)/2, x+4, 1.2) {
		t.Errorf("shield wall after moving: x %.2f..%.2f y %.2f..%.2f", minX, maxX, minY, maxY)
	}
	if fx, _, ok := sq.facing(); !ok || fx < 0.7 {
		t.Errorf("shield wall not facing the way it moved")
	}
	// 저장·불러오기: 진형과 사기가 남는다
	sq.MorLoss = 37.5
	name, err := SaveGameTo(g)
	if err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	l, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
	}
	ls := l.Tac.Squads[sq.ID]
	if ls == nil || ls.Form != tacFormWall || ls.MorLoss != 37.5 || len(ls.alive()) != len(sq.alive()) {
		t.Fatalf("formation or morale not saved: %+v", ls)
	}
	if le := ls.alive()[0]; le.tacSq != ls || !near(l.unitSpeed(le)/le.St.Spd, tacWallSpeed, 1e-9) {
		t.Error("loaded squad lost its shield wall")
	}
}

// 특수 거점: 감시탑은 주인 편에게 둘레 시야를 주고, 치료소는 둘레의 주인 편 분대를 치료한다. 플레이어마다 같은 상대 위치.
func TestTacticalSpecialPoints(t *testing.T) {
	for mi := 0; mi < 4; mi++ {
		for _, size := range []int{96, 144} {
			g := tacGame(tmap(mi), size, int64(300+mi*7+size), 1, tcv(mi), tcv(mi+2))
			h0, h1 := g.tacHQ(0), g.tacHQ(1)
			for _, kind := range []int{tacWatch, tacHospital} {
				var d0, d1 []float64
				for _, pt := range g.Tac.Points {
					if pt.Kind == kind {
						d0 = append(d0, math.Hypot(pt.X-h0.CX(), pt.Y-h0.CY()))
						d1 = append(d1, math.Hypot(pt.X-h1.CX(), pt.Y-h1.CY()))
					}
				}
				if len(d0) != 2 {
					t.Errorf("%s %d: %d points of kind %d", tmap(mi), size, len(d0), kind)
					continue
				}
				// 한쪽에게 가까운 거점이 다른 쪽에게도 같은 거리에 하나 있다
				n0, f0 := math.Min(d0[0], d0[1]), math.Max(d0[0], d0[1])
				n1, f1 := math.Min(d1[0], d1[1]), math.Max(d1[0], d1[1])
				if math.Abs(n0-n1) > 6 || math.Abs(f0-f1) > 6 {
					t.Errorf("%s %d kind %d: distances %.1f/%.1f vs %.1f/%.1f", tmap(mi), size, kind, n0, f0, n1, f1)
				}
			}
		}
	}
	g := tacQuiet(t)
	tacRun(g, 1)
	find := func(kind, near int) *TacPoint {
		var best *TacPoint
		bd := math.Inf(1)
		hq := g.tacHQ(near)
		for i := range g.Tac.Points {
			pt := &g.Tac.Points[i]
			if d := math.Hypot(pt.X-hq.CX(), pt.Y-hq.CY()); pt.Kind == kind && d < bd {
				best, bd = pt, d
			}
		}
		if best == nil {
			t.Fatalf("no point of kind %d", kind)
		}
		return best
	}
	// 감시탑
	w := find(tacWatch, 1)
	seen := func(pid int) int {
		n := 0
		r := int(tacWatchVision) - 1
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if dx*dx+dy*dy <= r*r && g.Map.In(int(w.X)+dx, int(w.Y)+dy) && g.P[pid].Visible[g.Map.I(int(w.X)+dx, int(w.Y)+dy)] {
					n++
				}
			}
		}
		return n
	}
	if n := seen(0); n != 0 {
		t.Fatalf("player 0 already sees %d tiles round the far watch post", n)
	}
	w.Owner = 0
	tacRun(g, 0.5)
	full := 0
	r := int(tacWatchVision) - 1
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r && g.Map.In(int(w.X)+dx, int(w.Y)+dy) {
				full++
			}
		}
	}
	if n := seen(0); n != full {
		t.Errorf("watch post shows %d of %d tiles", n, full)
	}
	if !g.P[0].Explored[g.Map.I(int(w.X), int(w.Y))] {
		t.Error("watch post area not explored")
	}
	w.Owner = 1
	tacRun(g, 0.5)
	if n := seen(0); n != 0 {
		t.Errorf("lost watch post still shows %d tiles", n)
	}
	// 치료소
	hpt := find(tacHospital, 0)
	sq := tacFirstSquad(t, g, 0)
	foe := tacFirstSquad(t, g, 1)
	tacTeleport(g, sq, hpt.X+3, hpt.Y)
	tacTeleport(g, foe, hpt.X-3, hpt.Y+12)
	hurt := func(s *TacSquad) {
		for _, e := range s.alive() {
			e.HP = e.St.HP * 0.5
			e.Stand = true
		}
		s.hurtT = g.Time - 10
	}
	hurt(sq)
	hurt(foe)
	g.tacRefreshSquads()
	g.tacSquadTick(10)
	if sq.hpFrac() != 0.5 {
		t.Errorf("neutral field hospital healed: %.3f", sq.hpFrac())
	}
	hpt.Owner = 0
	sq.MorLoss = 40
	g.tacSquadTick(10)
	g.tacMoraleTick(1)
	if want := 0.5 + tacHospitalHeal*10; !near(sq.hpFrac(), want, 1e-9) {
		t.Errorf("field hospital: strength %.3f, want %.3f", sq.hpFrac(), want)
	}
	if !near(40-sq.MorLoss, tacMoraleRecover+tacHospitalMorale, 1e-6) {
		t.Errorf("field hospital morale: +%.2f", 40-sq.MorLoss)
	}
	if foe.hpFrac() != 0.5 {
		t.Errorf("field hospital healed the enemy: %.3f", foe.hpFrac())
	}
	// 싸우는 중에는 치료하지 않고, 인원을 채워 주지도 않는다
	hurt(sq)
	sq.hurtT = g.Time
	g.tacSquadTick(10)
	if sq.hpFrac() != 0.5 {
		t.Errorf("field hospital healed in combat: %.3f", sq.hpFrac())
	}
	g.kill(sq.alive()[0], -1)
	g.tacRefreshSquads()
	g.P[0].Res = [4]float64{1000, 0, 1000, 0}
	if ok, _ := g.TacReinforce(sq); ok {
		t.Error("reinforced at a field hospital")
	}
	// 점령·수입·분대 한도: 다른 거점처럼 센다
	k, n := g.tacTeamPoints(teamOf(g.P[0]))
	if k[tacHospital] != 1 || n < 1 {
		t.Errorf("special point not counted: %v %d", k, n)
	}
	for kind := tacWatch; kind <= tacHospital; kind++ {
		if tacPointNames[kind] == "" || tacPointDesc(kind) == "" || tacKindWeight[kind] <= 0 {
			t.Errorf("kind %d: missing name, description or AI weight", kind)
		}
	}
}

// 열세 보정: 승리 점수가 크게 뒤진 편은 점수가 조금 천천히 줄고 보충이 조금 싸다.
func TestTacticalComeback(t *testing.T) {
	g := tacQuiet(t)
	tacRun(g, 0.5)
	t0, t1 := teamOf(g.P[0]), teamOf(g.P[1])
	for i := range g.Tac.Points {
		if g.Tac.Points[i].Kind == tacVictory {
			g.Tac.Points[i].Owner = 1
		}
	}
	g.Tac.Score[t0], g.Tac.Score[t1] = 400, 450
	base := g.tacDrain(t0)
	sq := tacFirstSquad(t, g, 0)
	u := GD.Units[sq.UID]
	c0 := g.tacMemberCostNow(g.P[0], u)
	if base <= 0 || g.tacComeback(t0) != 0 || c0 != tacMemberCost(g.P[0], u) {
		t.Fatalf("small gap: drain %.3f comeback %.2f", base, g.tacComeback(t0))
	}
	g.Tac.Score[t0] = 450 - (tacComebackGap+tacComebackFull)/2
	if f := g.tacComeback(t0); !near(f, 0.5, 1e-9) {
		t.Errorf("half way: %.3f", f)
	}
	if d := g.tacDrain(t0); !near(d, base*(1-tacComebackDrain/2), 1e-9) {
		t.Errorf("drain %.4f, want %.4f", d, base*(1-tacComebackDrain/2))
	}
	g.Tac.Score[t0] = 450 - tacComebackFull - 50
	if f := g.tacComeback(t0); f != 1 || g.tacComeback(t1) != 0 {
		t.Errorf("full: %.3f / leader %.3f", f, g.tacComeback(t1))
	}
	if d := g.tacDrain(t0); !near(d, base*(1-tacComebackDrain), 1e-9) {
		t.Errorf("drain %.4f, want %.4f", d, base*(1-tacComebackDrain))
	}
	c1 := g.tacMemberCostNow(g.P[0], u)
	if want := math.Ceil(c0.F * (1 - tacComebackReinforce)); c1.F != want || c1.F >= c0.F {
		t.Errorf("reinforcement %v, want supply %.0f (was %v)", c1, want, c0)
	}
	if g.tacMemberCostNow(g.P[1], u) != tacMemberCost(g.P[1], u) {
		t.Error("the leader got a discount")
	}
	// 실제 보충과 점수 감소에 쓰인다
	g.kill(sq.alive()[0], -1)
	g.tacRefreshSquads()
	g.P[0].Res = [4]float64{500, 0, 500, 0}
	if ok, why := g.TacReinforce(sq); !ok {
		t.Fatal(why)
	}
	if paid := 500 - g.P[0].Res[0]; paid != c1.F {
		t.Errorf("paid %.0f, want %.0f", paid, c1.F)
	}
	s0 := g.Tac.Score[t0]
	g.tacScoreTick(1)
	if !near(s0-g.Tac.Score[t0], base*(1-tacComebackDrain), 1e-9) {
		t.Errorf("score fell %.4f in 1s", s0-g.Tac.Score[t0])
	}
	if tacComebackDrain > 0.25 || tacComebackReinforce > 0.35 {
		t.Error("the comeback help is meant to be modest")
	}
}

// 컴퓨터 지휘(2차): 엄폐 자리에서 지키고, 진형을 고르고, 옆으로 돌아 치고, 사기가 낮으면 물리고,
// 우세하면 거점이 남아 있어도 본부를 치고, 기술 단계를 위해 모으는 동안 전진기지에 자원을 쓰지 않는다.
func TestTacticalAIPhase2(t *testing.T) {
	newGame := func(seed int64) (*Game, *AI) {
		g := tacGame(tmap(1), 120, seed, 2, tcv(0), tcv(1))
		g.P[1].AI = nil
		tacRun(g, 1)
		// 상대의 시작 분대는 치운다(본부 옆 거점을 위협하는 것으로 보이지 않게)
		for _, e := range g.Ents {
			if e.T == EUnit && e.Owner == 1 {
				e.Dead = true
			}
		}
		tacRun(g, 0.5)
		return g, g.P[0].AI
	}
	// (1) 지키기: 엄폐 자리 + 방패벽
	g, a := newGame(21)
	p := g.P[0]
	inf := tacUnitOf(t, g, p, tacMeleeInf)
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		pt.Owner = 0
		// 거점마다 옆에 작은 숲을 둔다(엄폐 자리)
		for d := -1; d <= 1; d++ {
			g.Map.T[g.Map.I(int(pt.X)+3, int(pt.Y)+d)] = TForest
		}
	}
	hq := g.tacHQ(0)
	for i := 0; i < 2; i++ {
		g.tacSpawnSquad(p, inf, hq.CX()+float64(hq.fw())/2+4, hq.CY()+float64(i*3), false)
	}
	p.Res = [4]float64{}
	for i := 0; i < 20*120; i++ {
		p.Res = [4]float64{} // 생산 없이 지키기만
		g.Update(0.05)
	}
	// 한 순간만 보면 거점을 바꿔 걸어가는 중인 분대가 걸려 결과가 흔들린다(예전 판의 간헐 실패).
	// 그래서 30초 더 지켜보며, 같은 거점을 20초 넘게 맡고 자리에 도착한 분대(자리 잡은 분대)만 따진다.
	type holdSeen struct {
		pt    int
		since float64
	}
	seen := map[int]*holdSeen{}
	for i := 0; i < 20*30; i++ {
		p.Res = [4]float64{}
		g.Update(0.05)
		for _, sq := range g.tacSquadsOf(0) {
			h := seen[sq.ID]
			cur := -1
			if sq.job == tacJobHold {
				cur = sq.jobPt
			}
			if h == nil || h.pt != cur {
				seen[sq.ID] = &holdSeen{cur, g.Time}
			}
		}
	}
	holders, settled, covered, possible, walls := 0, 0, 0, 0, 0
	for _, sq := range g.tacSquadsOf(0) {
		if sq.job != tacJobHold || sq.Hero {
			continue
		}
		holders++
		pt := &g.Tac.Points[sq.jobPt]
		x, y := sq.center()
		if math.Hypot(x-pt.X, y-pt.Y) > tacCaptureRadius {
			t.Errorf("holding squad is %.1f from its point", math.Hypot(x-pt.X, y-pt.Y))
		}
		if h := seen[sq.ID]; h == nil || g.Time-h.since < 20 || math.Hypot(x-sq.jobX, y-sq.jobY) > 2.5 {
			continue
		}
		settled++
		if _, _, c := g.tacCoverSpot(pt.X, pt.Y, tacAICoverRadius, 0, 0); c > tacCoverNone {
			possible++
			if sq.cover > tacCoverNone {
				covered++
			}
		}
		if sq.canForm(tacFormWall) && sq.Form == tacFormWall {
			walls++
		}
	}
	t.Logf("holding: %d squads, %d settled, %d at points with cover, %d of them in cover, %d shield walls", holders, settled, possible, covered, walls)
	if settled == 0 || possible != settled || covered != settled || walls == 0 {
		t.Errorf("hold: holders %d, settled %d, cover %d/%d, shield walls %d", holders, settled, covered, possible, walls)
	}
	// (2) 사기가 낮은 분대를 붕괴 전에 물린다
	sq := tacFirstSquad(t, g, 0)
	ctr := &g.Tac.Points[0]
	tacTeleport(g, sq, ctr.X+2, ctr.Y+2)
	sq.MorLoss, sq.hurtT, sq.job = 100-tacAIMoraleRetreat+2, g.Time, tacJobHold
	g.tacRefreshSquads()
	a.tacRecover(g, p, g.tacSquadsOf(0))
	if !sq.Retreat || sq.Broken || sq.job != tacJobRecover {
		t.Errorf("low morale: retreat %v broken %v job %d", sq.Retreat, sq.Broken, sq.job)
	}
	// (3) 우회와 쐐기: 적이 지키는 거점을 두 분대가 칠 때 하나는 옆으로 돌아간다
	g, a = newGame(22)
	p = g.P[0]
	cav := tacUnitOf(t, g, p, tacCav)
	inf = tacUnitOf(t, g, p, tacMeleeInf)
	var target *TacPoint
	ti := -1
	for i := range g.Tac.Points {
		g.Tac.Points[i].Owner = 0
	}
	hq = g.tacHQ(0)
	for i := range g.Tac.Points {
		pt := &g.Tac.Points[i]
		if d := math.Hypot(pt.X-hq.CX(), pt.Y-hq.CY()); d > 30 && (target == nil || d < math.Hypot(target.X-hq.CX(), target.Y-hq.CY())) {
			target, ti = pt, i
		}
	}
	if target == nil {
		t.Fatal("no distant point")
	}
	target.Owner = 1
	def := g.tacSpawnSquad(g.P[1], inf, target.X+1, target.Y, false)
	for _, e := range def.alive() {
		e.Stand = true
	}
	g.tacSpawnSquad(p, cav, hq.CX()+float64(hq.fw())/2+4, hq.CY(), false)
	flanked, wedge, sawFlank := false, false, false
	var flanker *TacSquad
	maxOff := 0.0
	for i := 0; i < 20*150 && len(def.alive()) > 0; i++ {
		p.Res = [4]float64{}
		for _, e := range def.alive() {
			e.HP = math.Max(e.HP, e.St.HP*0.3)
		}
		g.Update(0.05)
		for _, s := range g.tacSquadsOf(0) {
			if s.flank != 0 && s.jobPt == ti {
				sawFlank, flanker = true, s
				// 본부→거점 직선에서 벗어난 거리
				x, y := s.center()
				dx, dy := target.X-hq.CX(), target.Y-hq.CY()
				l := math.Hypot(dx, dy)
				maxOff = math.Max(maxOff, math.Abs((x-hq.CX())*dy-(y-hq.CY())*dx)/l)
				if s.Form == tacFormWedge {
					wedge = true
				}
			}
		}
		if def.flankK > 0 && def.flankT > 0 {
			flanked = true
		}
	}
	t.Logf("flank: seen %v, flanker %v, %.1f tiles off the direct line, wedge %v, defender hit in the flank %v", sawFlank, flanker != nil, maxOff, wedge, flanked)
	if !sawFlank || maxOff < 4 || !wedge || !flanked {
		t.Errorf("flanking: seen %v off-line %.1f wedge %v defender flanked %v", sawFlank, maxOff, wedge, flanked)
	}
	// (4) 본부 공격: 전력이 크게 앞서고 내 편이 모든 거점을 가졌으면 본부를 친다(4차: 거점이 남아 있으면 치지 않는다)
	g, a = newGame(23)
	p = g.P[0]
	inf = tacUnitOf(t, g, p, tacMeleeInf)
	hq = g.tacHQ(0)
	g.quietAge(p, 2)
	for i := 0; i < 7; i++ {
		g.tacSpawnSquad(p, inf, hq.CX()+float64(hq.fw())/2+5+float64(i%3)*2, hq.CY()+float64(i/3)*3, false)
	}
	for i := range g.Tac.Points {
		g.Tac.Points[i].Owner = 0
	}
	g.tacRefreshSquads()
	a.tacPlanT = 0
	a.tacOrders(g, p, hq, g.tacSquadsOf(0))
	// 공성 무기 없이는 본부를 부술 수 없다: 달려들지 않고 공성 분대를 모으기로 한다
	if a.attacking || !a.tac.siege {
		t.Errorf("without siege: attacking %v, wants siege %v", a.attacking, a.tac.siege)
	}
	ehq := g.tacHQ(1)
	siege := 0
	for id, u := range GD.Units {
		if u.Cat == "siege" {
			st := p.Stats(u)
			if d := calcDamage(st, ehq.St) * tacHQDamageMul / math.Max(0.5, st.Reload); d >= tacAISiegeDPS && (siege == 0 || id < siege) {
				siege = id
			}
		}
	}
	if siege == 0 {
		t.Fatal("no siege unit")
	}
	for i := 0; i < 10; i++ {
		g.tacSpawnSquad(p, siege, hq.CX()+float64(hq.fw())/2+11+float64(i%3)*2, hq.CY()+float64(i/3)*3, false)
	}
	g.tacRefreshSquads()
	a.tacOrders(g, p, hq, g.tacSquadsOf(0))
	atHQ := 0
	for _, s := range g.tacSquadsOf(0) {
		// 3차: 공격조는 먼저 집결지에 모였다가 함께 출발한다(모이는 중도 본부 공격에 붙은 것으로 센다)
		if ms := s.alive(); len(ms) > 0 && s.UID == siege && s.job == tacJobAssault && (s.jobPt == ehq.ID || s.jobPt == tacPtStage) {
			atHQ++
		}
	}
	if atHQ < 8 {
		t.Errorf("siege squads committed to the headquarters assault: %d", atHQ)
	}
	assault := 0
	for _, s := range g.tacSquadsOf(0) {
		if s.job == tacJobAssault {
			assault++
		}
	}
	if !a.attacking || assault < 5 {
		t.Errorf("dominant side did not go for the headquarters: attacking %v, %d squads", a.attacking, assault)
	}
	// 승리 거점에서 밀리면 본부보다 거점이 먼저다
	for i := range g.Tac.Points {
		if g.Tac.Points[i].Kind == tacVictory {
			g.Tac.Points[i].Owner = 1
		}
	}
	a.tacOrders(g, p, hq, g.tacSquadsOf(0))
	if a.attacking {
		t.Error("assaulting the headquarters while behind on victory points")
	}
	// 전력이 비슷하면 치지 않는다(1~3차와 같은 상황: 승리 거점만 가졌고 나머지는 중립. 4차에서는 거점이 남았으므로 더더욱 치지 않는다)
	for i := range g.Tac.Points {
		g.Tac.Points[i].Owner = -1
		if g.Tac.Points[i].Kind == tacVictory {
			g.Tac.Points[i].Owner = 0
		}
	}
	e1 := g.tacHQ(1)
	for i := 0; i < 15; i++ {
		g.tacSpawnSquad(g.P[1], inf, e1.CX()+float64(e1.fw())/2+5+float64(i%3)*2, e1.CY()+float64(i/3)*3, false)
	}
	g.tacRefreshSquads()
	a.attacking = false
	a.tacOrders(g, p, hq, g.tacSquadsOf(0))
	if a.attacking {
		t.Error("assaulting the headquarters against an equal force")
	}
	// (5) 기술 단계를 위해 모으는 동안에는 전진기지·방어탑에 자원을 쓰지 않는다(1차의 약점)
	g, a = newGame(24)
	p = g.P[0]
	inf = tacUnitOf(t, g, p, tacMeleeInf)
	hq = g.tacHQ(0)
	for i := 0; i < 3; i++ {
		g.tacSpawnSquad(p, inf, hq.CX()+float64(hq.fw())/2+5, hq.CY()+float64(i)*3, false)
	}
	for i := range g.Tac.Points {
		g.Tac.Points[i].Owner = 0
	}
	g.tacRefreshSquads()
	bases := func() int {
		return g.count(0, func(e *Ent) bool { return e.T == EBuilding && e.TacRole == tacRoleFwd })
	}
	tier := tacTierCost[0]
	fwd := tacBldCost[BTownCenter]
	// 단계 비용에는 전략 물자가 모자라고, 전진기지 값은 낼 수 있는 상태
	for i := 0; i < 40; i++ {
		p.Res = [4]float64{fwd.F + 20, 0, tier.G - 10, tier.S + fwd.S}
		a.tick = i * 8
		a.tacEconomy(g, p, hq, g.tacSquadsOf(0))
	}
	if a.tac.save != tier {
		t.Errorf("not saving for the tier: %+v", a.tac.save)
	}
	if n := bases(); n != 0 {
		t.Errorf("built %d forward bases while saving for the next tier", n)
	}
	if p.Age != 1 || g.Tac.TierT[0] != 0 {
		t.Fatal("tier started without the resources")
	}
	// 넉넉하면 단계를 올리고, 그 뒤에는 전진기지도 짓는다
	for i := 0; i < 20*240 && bases() == 0; i++ {
		p.Res = [4]float64{2000, 0, 2000, 500}
		g.Update(0.05)
	}
	if g.Tac.TierT[0] == 0 && p.Age == 1 {
		t.Error("tier not started with resources to spare")
	}
	if bases() == 0 {
		t.Error("no forward base even with resources to spare")
	}
}

// 컴퓨터끼리 한 판: 특수 거점을 차지하고, 진형을 쓰고, 사기가 꺾여 물러나는 분대가 나오고, 측후방 타격이 일어난다.
func TestTacticalAIUsesPhase2(t *testing.T) {
	g := tacGame(tmap(0), 120, 314, 2, tcv(1), tcv(4))
	owned := [tacKinds]bool{}
	forms := [3]int{}
	broken, flanks, shaken, minTier := 0, 0, 0, 0
	seenBroken := map[int]bool{}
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
			if sq.Broken && !seenBroken[id] {
				seenBroken[id] = true
				broken++
			}
			if !sq.Broken {
				delete(seenBroken, id)
			}
			if sq.flankK > 0 && g.Time-sq.flankT < 1 {
				flanks++
			}
			if sq.morale() < tacMoraleShaken {
				shaken++
			}
		}
	}
	minTier = min(g.P[0].Age, g.P[1].Age)
	t.Logf("t=%.0f over=%v: special points owned watch=%v hospital=%v, squad-seconds in shield wall %d / wedge %d, morale breaks %d, squad-seconds shaken %d, flank hits seen %d, lowest tier %d | %s",
		g.Time, g.Over, owned[tacWatch], owned[tacHospital], forms[tacFormWall], forms[tacFormWedge], broken, shaken, flanks, minTier, tacLine(g))
	if !owned[tacWatch] || !owned[tacHospital] {
		t.Error("the AI never took a special point")
	}
	if forms[tacFormWall] == 0 || forms[tacFormWedge] == 0 {
		t.Errorf("the AI did not use both formations: %v", forms)
	}
	if shaken == 0 || flanks == 0 {
		t.Errorf("no morale loss (%d) or flank hits (%d) in a whole game", shaken, flanks)
	}
}

// 1차 때의 소스로 만든 전술 전투 저장 파일이 그대로 열리고 이어진다. 새 값은 기본값(사기 가득, 진형 없음)이 된다.
func TestTacticalPhase1SaveLoads(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "tactical_phase1.rsav"))
	if err != nil {
		t.Skip("fixture not available:", err)
	}
	name := "phase1-fixture-test.rsav"
	if err := storageWrite(filepath.Join(saveDir(), name), data); err != nil {
		t.Fatal(err)
	}
	defer DeleteSave(name)
	g, err := LoadGameFrom(name)
	if err != nil {
		t.Fatal(err)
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
		if sq.MorLoss != 0 || sq.Broken || sq.Form != 0 || sq.morale() != 100 {
			t.Errorf("squad %d: phase-2 values not at their defaults: %+v", sq.ID, sq)
		}
		if len(sq.alive()) == 0 {
			t.Errorf("squad %d has no members", sq.ID)
		}
		if sq.Retreat {
			retreating++
		}
		for _, e := range sq.alive() {
			if e.tacSq != sq || e.Squad != sq.ID {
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
	hq := g.tacHQ(0)
	if hq == nil || hq.St.HP < 5000 {
		t.Fatalf("headquarters not restored: %+v", hq)
	}
	t.Logf("loaded: %s", tacLine(g))
	for g.Time < 3900 && !g.Over {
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

// 기존 모드에는 2차 값이 전혀 붙지 않는다: 분대 연결 없음, 이동 속도·공격 대기·명중 판정 그대로.
func TestTacticalPhase2LeavesClassicAlone(t *testing.T) {
	g := NewGame(Settings{Mode: "random", MapType: tmap(0), MapSize: 120, Seed: 19, Difficulty: 2, Players: []PlayerSetup{{CivKey: tcv(0), Human: true}, {CivKey: tcv(1), Color: 1}}})
	for g.Time < 300 {
		g.Update(0.05)
	}
	if g.Tac != nil {
		t.Fatal("tactical state in a classic game")
	}
	n := 0
	for _, e := range g.Ents {
		if e.tacSq != nil || e.Squad != 0 {
			t.Fatalf("classic entity linked to a squad: %s", e.Name())
		}
		if e.T != EUnit || e.Dead || e.In != 0 || !e.IsMilitary() || e.Ord != OIdle {
			continue
		}
		n++
		e.Cool = 1
		rate := g.krabiDebuff(e) * g.attackRate57(e)
		g.updateUnit(e, 0.1)
		if e.Alive() && e.Ord == OIdle && !near(1-e.Cool, 0.1*rate, 1e-12) {
			t.Errorf("%s: cooldown ran %.6f, want %.6f", e.Name(), 1-e.Cool, 0.1*rate)
		}
	}
	// 숲 옆에 선 유닛도 원거리 피해를 그대로 받는다(엄폐·측후방은 전술 전투에만 있다)
	a := g.SpawnUnit(1, 4, 30, 30)
	b := g.SpawnUnit(0, 74, 30, 34)
	if a == nil || b == nil {
		t.Skip("units not available")
	}
	g.Map.Hgt[g.Map.I(30, 30)] = g.Map.Hgt[g.Map.I(30, 34)]
	dmg := func(dir float64, forest Terrain) float64 {
		b.Dir = dir
		b.HP = b.St.HP
		g.Map.T[g.Map.I(31, 34)] = forest
		st := *a.St
		st.Projectile57, st.SourceX57, st.SourceY57 = true, a.X, a.Y
		g.dealDamage(1, a.ID, &st, b, 1)
		return b.St.HP - b.HP
	}
	d0 := dmg(-math.Pi/2, TGrass)
	if d0 <= 0 || dmg(math.Pi/2, TGrass) != d0 || dmg(math.Pi/2, TForest) != d0 || dmg(0, TForest) != d0 {
		t.Errorf("classic damage depends on facing or cover: %.2f", d0)
	}
	t.Logf("%d idle military units checked; classic ranged damage %.1f whatever the facing or cover", n, d0)
}

// 컴퓨터가 공성 분대를 갖추고 크게 우세하며 본부를 부술 수 있는 형편이면, 점수가 다 닳기 전에 본부를 부숴 판을 끝낸다.
func TestTacticalAIFinishesByHQ(t *testing.T) {
	g := tacGame(tmap(0), 120, 31, 2, tcv(0), tcv(1))
	g.P[1].AI = nil
	tacRun(g, 1)
	for _, e := range g.Ents {
		if e.T == EUnit && e.Owner == 1 {
			e.Dead = true
		}
	}
	p := g.P[0]
	g.quietAge(p, 2)
	hq, ehq := g.tacHQ(0), g.tacHQ(1)
	inf := tacUnitOf(t, g, p, tacMeleeInf)
	siege := 0
	for id, u := range GD.Units {
		if u.Cat == "siege" {
			st := p.Stats(u)
			if d := calcDamage(st, ehq.St) * tacHQDamageMul / math.Max(0.5, st.Reload); d >= tacAISiegeDPS && (siege == 0 || id < siege) {
				siege = id
			}
		}
	}
	for i := 0; i < 16; i++ {
		uid := inf
		if i < 10 {
			uid = siege
		}
		g.tacSpawnSquad(p, uid, hq.CX()+float64(hq.fw())/2+5+float64(i%4)*2, hq.CY()+float64(i/4)*3-4, false)
	}
	g.tacRefreshSquads()
	// 방어탑이 무너지고 본부가 많이 부서진 상태: 지금 병력으로 점수가 닳기 전에 끝낼 수 있다
	for _, e := range g.Ents {
		if e.Owner == 1 && e.T == EBuilding && e.TacRole == tacRoleHQTower {
			e.HP = 0
		}
	}
	ehq.HP = ehq.St.HP * 0.45
	hp0 := ehq.HP
	next := 60.0
	for g.Time < 1200 && !g.Over {
		g.Update(0.05)
		if g.Time >= next {
			next += 60
			ns := 0
			for _, sq := range g.tacSquadsOf(0) {
				if sq.UID == siege {
					ns++
				}
			}
			t.Logf("t=%.0f attacking %v siege squads %d HQ %.0f score %.0f", g.Time, p.AI.attacking, ns, ehq.HP, g.Tac.Score[teamOf(g.P[1])])
		}
	}
	t.Logf("t=%.0f over %v winner %d, enemy score %.0f, enemy HQ %.0f -> %.0f", g.Time, g.Over, g.Winner, g.Tac.Score[teamOf(g.P[1])], hp0, ehq.HP)
	if !g.Over || ehq.HP > 0 || g.Tac.Score[teamOf(g.P[1])] <= 0 {
		t.Errorf("the computer did not finish through the headquarters")
	}
}
