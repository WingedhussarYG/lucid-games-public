package main

import (
	"math"
	"strings"
)

// 컴퓨터 상대. 주민을 늘리고, 자원 비율을 맞추고, 시대를 올리며, 문명 특성에 맞는 군대로 공격한다.
// 난이도: 0 쉬움, 1 보통, 2 어려움, 3 매우 어려움.

type AI struct {
	carts       map[int]NatKind // 짐수레가 맡은 자원
	rathaT      map[int]float64 // 라타 전차를 마지막으로 바꾼 시각
	Diff        int
	Passive     float64 // 이 시각(초) 전에는 먼저 공격하지 않는다
	UnderAttack float64
	threatX     float64
	threatY     float64
	threatT     float64
	tick        int
	waveT       float64
	attacking   bool
	prefs       []string
	scoutWP     int
	wonderMode  bool
	pushT       float64
	saving      bool     // 시대 발전 자원을 모으는 중(주민 생산 중지)
	tacPlanT    float64  // 전술 전투: 다음 편성 시각
	tacSaveF    float64  // 전술 전투: 기술 단계를 위해 아끼는 보급
	tac         tacAIMem // 전술 전투 2차: 컴퓨터 지휘가 기억해 두는 값(tactical_ai.go)
}

func newAI(g *Game, p *Player, d int) *AI {
	a := &AI{Diff: d}
	a.prefs = civPrefs(p.Civ)
	a.wonderMode = g.S.Mode == "wonderrace"
	a.Passive = []float64{900, 600, 420, 300}[clampi(d, 0, 3)]
	if g.S.Mode == "deathmatch" || g.S.Mode == "battleroyale" || g.S.Mode == "defendwonder" {
		a.Passive = 60
	}
	p.RevealAll = true // 지형은 안다(적 유닛은 시야로만)
	return a
}

// civPrefs는 문명 유형 설명에서 주력 병종 계열을 고른다.
func civPrefs(c *CivData) []string {
	t := c.Type
	var out []string
	add := func(k ...string) {
		for _, x := range k {
			dup := false
			for _, o := range out {
				if o == x {
					dup = true
				}
			}
			if !dup {
				out = append(out, x)
			}
		}
	}
	for _, uu := range c.UU {
		if !integratedUU[uu.ID] && GD.Units[uu.ID].Cat != "ship" && !strings.Contains(uu.Kind, "영웅") {
			add("uu:" + GD.Units[uu.ID].Int)
			break
		}
	}
	if strings.Contains(t, "기마 궁병") {
		add("mountedbow")
	}
	if strings.Contains(t, "궁") {
		add("archer", "javelin")
	}
	if strings.Contains(t, "낙타") {
		add("camel")
	}
	if strings.Contains(t, "전차") {
		add("chariot", "chariotarcher")
	}
	if strings.Contains(t, "코끼리") {
		add("battleele", "elearcher")
	}
	if strings.Contains(t, "기병") && !strings.Contains(t, "기마 궁병") {
		add("knight", "scout", "lancer")
	}
	if strings.Contains(t, "보병") || strings.Contains(t, "카운터") {
		add("levy", "spear", "runner")
	}
	if !c.ancientArms() && strings.Contains(t, "화약") {
		add("matchlock", "siegegun")
	}
	if strings.Contains(t, "공성") {
		add("stonecart")
	}
	add("spear", "archer", "scout", "ram", "stonecart", "counterweight")
	return out
}

func (a *AI) notifyAttack(g *Game, t *Ent, src int) {
	x, y := t.CX(), t.CY()
	if s := g.E(src); s != nil {
		x, y = s.X, s.Y
	}
	a.threatX, a.threatY, a.threatT = x, y, g.Time
}

type aiState struct {
	vils, idle, mil, monks, fishers, ships []*Ent
	traders                                []*Ent
	bld                                    map[BKind][]*Ent
	unbuilt                                []*Ent
	tc                                     *Ent
	gath                                   [4]int
	builders                               map[int]int
	king                                   *Ent
	herds                                  []*Ent
}

func (a *AI) scan(g *Game, p *Player) *aiState {
	s := &aiState{bld: map[BKind][]*Ent{}, builders: map[int]int{}}
	for _, e := range g.Ents {
		if e.Dead || e.Owner != p.ID || e.In != 0 {
			continue
		}
		if e.IsHerd() {
			s.herds = append(s.herds, e)
			continue
		}
		switch e.T {
		case EUnit:
			switch {
			case e.King:
				s.king = e
			case e.IsVillager():
				s.vils = append(s.vils, e)
				switch e.Ord {
				case OIdle:
					s.idle = append(s.idle, e)
				case OGather, OReturn:
					s.gath[e.Task]++
				case OBuild:
					s.builders[e.Tgt]++
				}
			case e.Fisher():
				s.fishers = append(s.fishers, e)
				if e.Ord == OIdle {
					if f := g.nearestRes(e.X, e.Y, []NatKind{NFish}, 40, 0); f != nil {
						g.CmdGather(e, f)
					} else {
						a.useFishTrap(g, p, e)
					}
				}
			case e.IsTrader():
				s.traders = append(s.traders, e)
			case e.IsMonk():
				s.monks = append(s.monks, e)
			case e.IsShip():
				s.ships = append(s.ships, e)
				s.mil = append(s.mil, e)
			case e.IsMilitary():
				s.mil = append(s.mil, e)
			}
		case EBuilding:
			s.bld[e.BK] = append(s.bld[e.BK], e)
			if !e.Built {
				s.unbuilt = append(s.unbuilt, e)
			} else if e.BK == BTownCenter && s.tc == nil {
				s.tc = e
			}
		}
	}
	if s.tc == nil {
		for _, b := range s.bld[BTownCenter] {
			s.tc = b
		}
	}
	return s
}

func (a *AI) Think(g *Game, p *Player) {
	a.tick++
	switch a.Diff {
	case 0:
		if a.tick%3 != 0 {
			return
		}
	case 1:
		if a.tick%2 != 0 {
			return
		}
	}
	if g.Tac != nil {
		a.tacThink(g, p)
		return
	}
	s := a.scan(g, p)
	if s.tc == nil && len(s.vils) > 0 {
		// 유목민 맵·중심 회당 잃음: 중심 회당부터 세운다
		if len(s.bld[BTownCenter]) == 0 {
			v := s.vils[0]
			a.place(g, p, BTownCenter, int(v.X)-2, int(v.Y)-2, 0, 8, s.vils)
		}
	}
	a.research(g, p, s)
	a.economy(g, p, s)
	a.trade(g, p, s)
	a.buildings(g, p, s)
	a.military(g, p, s)
	a.rathaMicro(g, p)
}

// ---- 경제 ----

func (a *AI) vilTarget(g *Game, p *Player) int {
	t := []int{28, 50, 75, 95}[clampi(a.Diff, 0, 3)]
	if p.PopMax < 200 {
		t = t * p.PopMax / 200
	}
	return t
}

var ageVils = [3]int{19, 27, 38}

func (a *AI) ratios(p *Player) [4]float64 {
	if a.wonderMode && p.Age >= 2 {
		return [4]float64{0.25, 0.3, 0.2, 0.25}
	}
	switch p.Age {
	case 0:
		return [4]float64{0.6, 0.4, 0, 0}
	case 1:
		return [4]float64{0.42, 0.4, 0.13, 0.05}
	case 2:
		return [4]float64{0.38, 0.36, 0.19, 0.07}
	}
	return [4]float64{0.35, 0.33, 0.25, 0.07}
}

func (a *AI) economy(g *Game, p *Player, s *aiState) {
	// 주민 생산
	nv := len(s.vils)
	for _, tc := range s.bld[BTownCenter] {
		if tc.Built && len(tc.BQueue) == 0 && nv < a.vilTarget(g, p) && p.Pop < p.PopCap && !(a.saving && !p.Busy[ageTechs[p.Age]]) {
			if g.CmdTrain(p, tc, 83, false) {
				nv++
			}
		}
	}
	// 고깃배
	for _, d := range s.bld[BDock] {
		if d.Built && len(d.BQueue) == 0 && len(s.fishers) < 4+2*p.Age && p.Pop < p.PopCap {
			if g.nearestRes(d.CX(), d.CY(), []NatKind{NFish}, 25, 0) != nil || p.Age >= 2 && p.Res[RWood] > 400 && len(s.fishers) < 3+p.Age {
				g.CmdTrain(p, d, 13, false)
			}
		}
	}
	// 빈 축사는 가까운 가축 한 마리로 채운다. 가축이 없으면 여유 식량으로 직접 생산한다.
	for _, b := range s.bld[BNursery] {
		if !b.Built || len(b.Inside) > 0 || len(b.BQueue) > 0 {
			continue
		}
		assigned := false
		for _, h := range s.herds {
			if h.In == 0 && math.Hypot(h.X-b.CX(), h.Y-b.CY()) < 16 && g.CmdGarrison(h, b) {
				assigned = true
				break
			}
		}
		if !assigned && !a.saving && p.Res[RFood] > 350 {
			g.CmdTrain(p, b, sheepUnitID, false)
		}
	}
	// 멀리 있는 자기 양은 중심 회당 곁으로 몰고 온다
	if s.tc != nil && a.tick%6 == 0 {
		for _, h := range s.herds {
			if h.Ord == OIdle && math.Hypot(h.X-s.tc.CX(), h.Y-s.tc.CY()) > 7 {
				g.CmdMove(h, s.tc.CX()+3+float64(h.ID%3), s.tc.CY()+3+float64(h.ID%2))
			}
		}
	}
	// 지을 건물에 일꾼 배정
	for _, b := range s.unbuilt {
		want := 1
		switch b.BK {
		case BTownCenter, BCastle, BWonder:
			want = 3 + a.Diff
		case BHouse, BFarm, BPasture:
			want = 1
		default:
			want = 2
		}
		if b.BK == BWonder {
			want = 8
		}
		for s.builders[b.ID] < want {
			v := a.pickVil(s, b.CX(), b.CY(), true)
			if v == nil {
				break
			}
			g.CmdBuild(v, b)
			s.builders[b.ID]++
		}
	}
	// 노는 주민 배정
	r := a.ratios(p)
	// 많이 쌓인 자원은 덜 모은다
	for k := range r {
		r[k] /= 1 + math.Max(0, p.Res[k]-300)/500
	}
	for _, v := range s.idle {
		if v.Ord != OIdle {
			continue
		}
		best, bd := -1, -1e9
		for k := 0; k < 4; k++ {
			d := r[k]*float64(len(s.vils)) - float64(s.gath[k])
			if d > bd {
				best, bd = k, d
			}
		}
		if a.assign(g, p, s, v, ResKind(best)) {
			s.gath[best]++
			continue
		}
		for k := 0; k < 4; k++ {
			if k != best && a.assign(g, p, s, v, ResKind(k)) {
				s.gath[k]++
				break
			}
		}
	}
	// 너무 몰린 자원에서 모자란 자원으로 한 명씩 옮긴다
	if a.tick%20 == 0 && len(s.vils) > 8 {
		over, under := -1, -1
		ov, un := 0.0, 0.0
		for k := 0; k < 4; k++ {
			d := r[k]*float64(len(s.vils)) - float64(s.gath[k])
			if d < -2.5 && -d > ov {
				over, ov = k, -d
			}
			if d > 2.5 && d > un {
				under, un = k, d
			}
		}
		if over >= 0 && under >= 0 {
			for _, v := range s.vils {
				if (v.Ord == OGather || v.Ord == OReturn) && int(v.Task) == over && v.Carry < 1 {
					if t := g.E(v.Tgt); t != nil && t.T == EBuilding && isFarmK(t.BK) {
						if t.Farmer2 == v.ID {
							t.Farmer2 = 0
						} else {
							t.FarmerID = 0
						}
					}
					a.assign(g, p, s, v, ResKind(under))
					break
				}
			}
		}
	}
}

// pickVil은 일을 맡길 주민을 고른다(노는 주민 → 나무꾼 → 아무나).
func (a *AI) pickVil(s *aiState, x, y float64, build bool) *Ent {
	var best *Ent
	bd := math.Inf(1)
	for pass := 0; pass < 3 && best == nil; pass++ {
		for _, v := range s.vils {
			ok := false
			switch pass {
			case 0:
				ok = v.Ord == OIdle
			case 1:
				ok = (v.Ord == OGather || v.Ord == OReturn) && v.Task == RWood
			case 2:
				ok = v.Ord == OGather && v.Task != RFood
			}
			if !ok {
				continue
			}
			if d := math.Hypot(v.X-x, v.Y-y); d < bd {
				best, bd = v, d
			}
		}
	}
	if best != nil {
		if best.Ord == OGather || best.Ord == OReturn {
			s.gath[best.Task]--
		}
		best.Ord = OIdle
	}
	return best
}

func (a *AI) drops(g *Game, p *Player, s *aiState, r ResKind) []*Ent {
	var out []*Ent
	for k, list := range s.bld {
		if k == BDock || !dropOKFor(p.Civ, k, r) {
			continue
		}
		for _, b := range list {
			if b.Built {
				out = append(out, b)
			}
		}
	}
	if r != RFood {
		for _, c := range a.muleCarts(g, p) {
			out = append(out, c)
		}
	}
	return out
}

func (a *AI) assign(g *Game, p *Player, s *aiState, v *Ent, r ResKind) bool {
	if r == RFood {
		// 1) 일손이 빈 경작지(목장은 두 명)
		fk := farmKindOf(p)
		for _, f := range s.bld[fk] {
			if f.Built && f.FoodLeft > 0 && g.fieldFree(f, v) {
				g.CmdGather(v, f)
				return true
			}
		}
		// 2) 자기 양: 중심 회당 가까이에서 잡는다
		if s.tc != nil {
			for _, h := range s.herds {
				if !h.Dead && math.Hypot(h.X-s.tc.CX(), h.Y-s.tc.CY()) < 9 {
					if c := g.slaughter(h); c != nil {
						g.CmdGather(v, c)
						return true
					}
				}
			}
		}
		// 3) 양·사냥감·열매(중심 회당 근처)
		if s.tc != nil {
			if n := g.nearestRes(s.tc.CX(), s.tc.CY(), []NatKind{NCarcass, NSheep, NBerry, NDeer}, 18, 0); n != nil {
				if n.NK == NBerry && len(s.bld[BMill]) == 0 && p.Res[1] >= 100 {
					a.dropNear(g, p, s, BMill, n)
				}
				g.CmdGather(v, n)
				return true
			}
		}
		// 3) 새 경작지
		fc := p.BldCost(fk).W
		if p.Res[1] >= fc && len(s.bld[BMill]) > 0 || p.Res[1] >= fc && s.tc != nil {
			center := s.tc
			if center == nil {
				return false
			}
			// 목장은 4칸이라 조금 더 멀리
			if b := a.place(g, p, fk, int(center.X)-3, int(center.Y)-3, 0, ternF(fk == BPasture, 11, 9), nil); b != nil {
				g.CmdBuild(v, b)
				s.builders[b.ID]++
				return true
			}
		}
		return false
	}
	kind := map[ResKind]NatKind{RWood: NTree, RGold: NGold, RStone: NStone}[r]
	drops := a.drops(g, p, s, r)
	var best *Ent
	bd := math.Inf(1)
	for _, d := range drops {
		if n := g.nearestRes(d.CX(), d.CY(), []NatKind{kind}, 10, 0); n != nil {
			if dd := math.Hypot(n.X-d.CX(), n.Y-d.CY()); dd < bd {
				best, bd = n, dd
			}
		}
	}
	if best != nil && bd > 4 && p.Civ.HasUnit(muleCartID) {
		a.sendMuleCart(g, p, s, best) // 짐수레를 자원 옆으로
	}
	if best == nil {
		// 하차 건물 근처에 자원이 없으면 가장 가까운 자원 옆에 새 하차 건물
		cx, cy := v.X, v.Y
		if s.tc != nil {
			cx, cy = s.tc.CX(), s.tc.CY()
		}
		best = g.nearestRes(cx, cy, []NatKind{kind}, 60, 0)
		if best == nil {
			return false
		}
		bk := BLumber
		if r != RWood {
			bk = BMining
		}
		if ok, _ := g.CanBuildKind(p, bk); !ok {
			switch {
			case civVariant(p.Civ, BMill) == bSettlement:
				bk = BMill // 정착지: 모든 자원을 받는다
			case p.Civ.HasUnit(muleCartID):
				a.sendMuleCart(g, p, s, best)
				g.CmdGather(v, best)
				return true
			}
		}
		a.dropNear(g, p, s, bk, best)
	}
	g.CmdGather(v, best)
	return true
}

// dropNear는 자원 옆에 채집 건물을 짓는다(이미 짓는 중이면 생략).
func (a *AI) dropNear(g *Game, p *Player, s *aiState, k BKind, r *Ent) {
	for _, b := range s.unbuilt {
		if b.BK == k {
			return
		}
	}
	if ok, _ := g.CanBuildKind(p, k); !ok || !p.CanAfford(p.BldCost(k)) {
		return
	}
	if b := a.place(g, p, k, int(r.X)-1, int(r.Y)-1, 1, 4, nil); b != nil {
		s.unbuilt = append(s.unbuilt, b)
		s.bld[k] = append(s.bld[k], b)
	}
}

// place는 (cx,cy) 주변 r0~r1 거리에서 건물 자리를 찾아 토대를 놓는다.
func (a *AI) place(g *Game, p *Player, k BKind, cx, cy int, r0, r1 float64, builders []*Ent) *Ent {
	sz := bldSize(p.Civ, k)
	for try := 0; try < 70; try++ {
		ang := g.rng.Float64() * 2 * math.Pi
		d := r0 + g.rng.Float64()*(r1-r0) + float64(try)*0.08
		x := cx + int(math.Round(math.Cos(ang)*d))
		y := cy + int(math.Round(math.Sin(ang)*d))
		if !g.CanPlace(p, k, x, y) {
			continue
		}
		if !isFarmK(k) && !a.gapOK(g, x, y, sz) {
			continue
		}
		if isFarmK(k) && !a.farmGapOK(g, x, y, sz) {
			continue
		}
		var bl []*Ent
		if len(builders) > 0 {
			bl = builders[:1]
		}
		if b := g.PlaceOrder(p, k, x, y, bl); b != nil {
			return b
		}
		return nil
	}
	return nil
}

// gapOK: 건물 둘레 한 칸에 다른 건물이 없어야 길이 막히지 않는다.
func (a *AI) gapOK(g *Game, x, y, sz int) bool {
	m := g.Map
	for ty := y - 1; ty <= y+sz; ty++ {
		for tx := x - 1; tx <= x+sz; tx++ {
			if !m.In(tx, ty) {
				return false
			}
			if id := m.Occ[m.I(tx, ty)]; id != 0 {
				if e := g.byID[int(id)]; e != nil && e.T == EBuilding {
					return false
				}
			}
		}
	}
	return true
}

func (a *AI) farmGapOK(g *Game, x, y, sz int) bool {
	m := g.Map
	for ty := y - 1; ty <= y+sz; ty++ {
		for tx := x - 1; tx <= x+sz; tx++ {
			if !m.In(tx, ty) {
				return false
			}
			if id := m.Occ[m.I(tx, ty)]; id != 0 {
				if e := g.byID[int(id)]; e != nil && e.T == EBuilding && e.BK != BTownCenter && e.BK != BMill {
					return false
				}
			}
		}
	}
	return true
}

// ---- 건물 ----

func (a *AI) buildings(g *Game, p *Player, s *aiState) {
	if s.tc == nil {
		return
	}
	cx, cy := int(s.tc.X)+2, int(s.tc.Y)+2
	have := func(k BKind) int { return len(s.bld[k]) }
	pending := 0
	for _, b := range s.unbuilt {
		if !isFarmK(b.BK) {
			pending++
		}
	}
	// 집
	if !p.Eco.NoHouses && p.PopCap < p.PopMax {
		unbuiltH := 0
		for _, b := range s.unbuilt {
			if b.BK == BHouse {
				unbuiltH++
			}
		}
		prod := len(s.bld[BTownCenter]) + len(s.bld[BBarracks]) + len(s.bld[BArchery]) + len(s.bld[BStable]) + len(s.bld[BCastle])
		if p.PopCap-p.Pop <= 2+prod && unbuiltH < 1+p.Age/2 {
			a.place(g, p, BHouse, cx-1, cy-1, 5, 12, a.oneVil(s, float64(cx), float64(cy)))
		}
	}
	if pending >= 1+a.Diff/2+p.Age/2 {
		return
	}
	nv := len(s.vils)
	try := func(k BKind, n int, cond bool) bool {
		if !cond || have(k) >= n {
			return false
		}
		if ok, _ := g.CanBuildKind(p, k); !ok {
			return false
		}
		c := p.BldCost(k)
		if !p.CanAfford(c) {
			return true // 우선순위를 지키려고 기다린다
		}
		r0, r1 := 6.0, 13.0
		if k == BCastle || k == BTower || k == BBombard || k == BKrepost {
			r0, r1 = 9, 16
		}
		if k == BDock {
			a.placeDock(g, p, s)
			return true
		}
		a.place(g, p, k, cx-bdefs[k].Size/2, cy-bdefs[k].Size/2, r0, r1, a.oneVil(s, float64(cx), float64(cy)))
		return true
	}
	water := a.waterNear(g, s.tc)
	prodN := 1 + p.Age/2 + a.Diff/2
	if a.wonderMode {
		prodN = 1
	}
	steps := []struct {
		k    BKind
		n    int
		cond bool
	}{
		{BMill, 1, nv >= 9},
		{BNursery, 1, nv >= 18 && p.Res[RWood] >= 250},
		{BBarracks, 1, nv >= 13},
		{BDock, 1, water && nv >= 15},
		{BBlacksmith, 1, p.Age >= 1},
		{a.prefBld(1), 1, p.Age >= 1},
		{a.prefBld(2), 1, p.Age >= 1 && nv >= 24},
		{BMarket, 1, p.Age >= 1 && nv >= 26},
		{BTownCenter, 1 + a.Diff/2, p.Age >= 2 && nv >= 30},
		{BMonastery, 1, p.Age >= 2},
		{BUniversity, 1, p.Age >= 2 && nv >= 34},
		{BSiege, 1, p.Age >= 2 && !a.wonderMode},
		{BCastle, 1, p.Age >= 2 && a.Diff >= 1 && !a.wonderMode},
		{BWonder, 1, p.Age >= 3 && (a.wonderMode || (a.Diff >= 2 && p.Res[3] > 1200 && p.Res[2] > 1500))},
		{a.prefBld(1), prodN, p.Age >= 2},
		{a.prefBld(2), prodN, p.Age >= 2},
		{BBarracks, prodN, p.Age >= 3},
		{BCastle, 2, p.Age >= 3 && a.Diff >= 2 && p.Res[3] > 800},
		{BTower, 2 + a.Diff, p.Age >= 2 && p.Res[3] > 400},
		{BBombard, 1 + a.Diff, p.Age >= 3 && p.Res[3] > 500 && p.Res[2] > 300},
		{BKrepost, 1 + a.Diff/2, p.Age >= 2 && !a.wonderMode && p.Res[3] > 450},
		{BCaravanserai, 1, p.Age >= 3 && len(s.bld[BMarket]) > 0},
		{BFeitoria, 1 + a.Diff/2, p.Age >= 3 && p.PopCap >= p.PopMax-5},
	}
	for _, st := range steps {
		if try(st.k, st.n, st.cond) {
			return
		}
	}
}

func (a *AI) oneVil(s *aiState, x, y float64) []*Ent {
	if v := a.pickVil(s, x, y, true); v != nil {
		return []*Ent{v}
	}
	return nil
}

// prefBld: 선호 병종을 만드는 건물(1순위, 2순위)
func (a *AI) prefBld(rank int) BKind {
	seen := 0
	last := BArchery
	for _, k := range a.prefs {
		var b BKind = -1
		for _, l := range genericLines {
			if l.Key == k {
				b = l.Bld
			}
		}
		if b == BArchery || b == BStable {
			if b == last && seen > 0 {
				continue
			}
			seen++
			last = b
			if seen == rank {
				return b
			}
		}
	}
	if rank == 1 {
		return BArchery
	}
	return BStable
}

func (a *AI) waterNear(g *Game, tc *Ent) bool {
	if tc == nil {
		return false
	}
	m := g.Map
	for dy := -18; dy <= 18; dy += 2 {
		for dx := -18; dx <= 18; dx += 2 {
			x, y := int(tc.CX())+dx, int(tc.CY())+dy
			if m.In(x, y) && m.T[m.I(x, y)] == TWater {
				return true
			}
		}
	}
	return false
}

func (a *AI) placeDock(g *Game, p *Player, s *aiState) {
	m := g.Map
	cx, cy := int(s.tc.CX()), int(s.tc.CY())
	best := Pt{-1, -1}
	bd := math.Inf(1)
	for dy := -22; dy <= 22; dy++ {
		for dx := -22; dx <= 22; dx++ {
			x, y := cx+dx, cy+dy
			if !m.In(x, y) || m.T[m.I(x, y)] != TWater {
				continue
			}
			d := math.Hypot(float64(dx), float64(dy))
			if d < bd && g.CanPlace(p, BDock, x, y) {
				best, bd = Pt{x, y}, d
			}
		}
	}
	if best.X >= 0 {
		g.PlaceOrder(p, BDock, best.X, best.Y, a.oneVil(s, float64(best.X), float64(best.Y)))
	}
}

// ---- 연구 ----

// 기술 우선순위(낮을수록 먼저). 목록에 없는 일반 기술은 연구하지 않는다.
var aiTechPrio = func() map[int]int {
	priority := map[int]int{47: 15, 64: 18, techArrowheads: 15}
	for _, study := range publicStudies {
		rank := 2 + study.stage*2
		if study.field == fieldFortress || study.field == fieldSupply {
			rank += 8
		}
		priority[study.id] = rank
	}
	return priority
}()

func (a *AI) research(g *Game, p *Player, s *aiState) {
	// 시대 발전
	a.saving = false
	if p.Age < 3 && s.tc != nil {
		need := ageVils[p.Age] - 3*a.Diff/2
		if a.wonderMode {
			need -= 4
		}
		if len(s.vils) >= need && !p.Busy[ageTechs[p.Age]] {
			if ok, _ := g.AgeReady(p); ok {
				a.saving = true
				for _, tc := range s.bld[BTownCenter] {
					if tc.Built && len(tc.BQueue) <= 1 {
						for _, o := range g.TechOptions(p, tc) {
							if o.ID == ageTechs[p.Age] && o.OK {
								g.CmdResearch(p, tc, o)
							}
						}
						break
					}
				}
			}
		}
	}
	reserve := a.reserve(g, p, s)
	for k, list := range s.bld {
		if isFarmK(k) || k == BHouse {
			continue
		}
		for _, b := range list {
			if !b.Built || len(b.BQueue) > 0 {
				continue
			}
			var pick *TechOpt
			bp := 1 << 30
			opts := g.TechOptions(p, b)
			for i := range opts {
				o := &opts[i]
				if !o.OK || (o.ID >= 101 && o.ID <= 103) {
					continue
				}
				pr, ok := aiTechPrio[o.ID]
				if o.ID < 0 {
					ok, pr = a.usesLine(o.Line), 20
				} else if a.isUT(p, o.ID) {
					ok, pr = true, 19
				}
				if !ok || pr >= bp {
					continue
				}
				if pr >= 10 && len(s.mil) < 6 {
					continue // 군대가 없으면 군사 연구는 미룬다
				}
				pick, bp = o, pr
			}
			if pick == nil {
				continue
			}
			c := pick.Cost
			if p.Res[0]-c.F >= reserve[0] && p.Res[1]-c.W >= reserve[1] && p.Res[2]-c.G >= reserve[2] && p.Res[3]-c.S >= reserve[3] {
				g.CmdResearch(p, b, *pick)
			}
		}
	}
}

func (a *AI) isUT(p *Player, id int) bool {
	for _, u := range p.Civ.UT {
		if u.ID == id {
			return true
		}
	}
	return false
}

func (a *AI) usesLine(key string) bool {
	if key == "villager" || key == "fishing" {
		return false
	}
	for i, k := range a.prefs {
		if k == key && i < 5 {
			return true
		}
	}
	return key == "galley"
}

// reserve: 시대 발전 비용을 모으는 중이면 그만큼 남긴다.
func (a *AI) reserve(g *Game, p *Player, s *aiState) [4]float64 {
	var r [4]float64
	if p.Age < 3 && len(s.vils) >= ageVils[p.Age]-6-3*a.Diff/2 && !p.Busy[ageTechs[p.Age]] {
		c := p.TechCost(ageTechs[p.Age])
		r = [4]float64{c.F, c.W, c.G, c.S}
	}
	if a.wonderMode && p.Age == 3 {
		c := p.BldCost(BWonder)
		r = [4]float64{c.F, c.W, c.G, c.S}
	}
	return r
}

// ---- 군사 ----

func (a *AI) military(g *Game, p *Player, s *aiState) {
	reserve := a.reserve(g, p, s)
	maxMil := p.PopMax - a.vilTarget(g, p)
	if maxMil < 20 {
		maxMil = 20
	}
	lines := LinesFor(p.Civ)
	if !g.Flags["supplycutpid:"+itoa(p.ID)] && len(s.mil) < maxMil && !(a.wonderMode && p.Age < 3) {
		for _, k := range []BKind{BBarracks, BArchery, BStable, BCastle, BSiege, BDock, BMonastery} {
			for _, b := range s.bld[k] {
				if !b.Built || len(b.BQueue) >= 2 || p.Pop >= p.PopCap {
					continue
				}
				uid, hero := a.chooseUnit(g, p, s, b, lines)
				if uid == 0 {
					continue
				}
				c := p.UnitCost(GD.Units[uid])
				if p.Res[0]-c.F >= reserve[0] && p.Res[1]-c.W >= reserve[1] && p.Res[2]-c.G >= reserve[2] && p.Res[3]-c.S >= reserve[3] {
					g.CmdTrain(p, b, uid, hero)
				}
			}
		}
	}
	// 정찰
	if len(s.mil) > 0 && a.scoutWP < 8 && g.Time < 600 {
		for _, e := range s.mil {
			if e.U.Int == "outrider" || e.U.Int == "feathered_runner" {
				if e.Ord == OIdle {
					n := float64(g.Map.W)
					ang := float64(a.scoutWP) / 8 * 2 * math.Pi
					rr := n * (0.2 + 0.1*float64(a.scoutWP%3))
					g.CmdMove(e, n/2+math.Cos(ang)*rr, n/2+math.Sin(ang)*rr)
					a.scoutWP++
				}
				break
			}
		}
	}
	// 성직자: 유물 줍기
	for _, m := range s.monks {
		if m.Ord == OIdle && !m.HasRelic && len(s.bld[BMonastery]) > 0 {
			if r := g.nearestRes(m.X, m.Y, []NatKind{NRelic}, 400, 0); r != nil {
				m.Ord, m.Tgt, m.Path = OPickRelic, r.ID, nil
			}
		}
	}
	// 수비
	if s.tc != nil && g.Time-a.threatT < 8 && math.Hypot(a.threatX-s.tc.CX(), a.threatY-s.tc.CY()) < 30 {
		for _, e := range s.mil {
			if e.Ord == OIdle || (e.Ord == OAttackMove && !a.attacking) {
				g.CmdAttackMove(e, a.threatX, a.threatY)
			}
		}
		return
	}
	// 공격
	wave := []int{8, 12, 18, 22}[clampi(a.Diff, 0, 3)] + p.Age*2
	if g.S.Mode == "deathmatch" || g.S.Mode == "battleroyale" {
		wave = 8
	}
	if g.Time < a.Passive || g.Time < g.S.Treaty || a.wonderMode {
		return
	}
	if !a.attacking && len(s.mil) >= wave {
		a.attacking = true
		a.waveT = g.Time
		a.pushT = 0
	}
	if a.attacking {
		if len(s.mil) < wave/3 {
			a.attacking = false
			return
		}
		if g.Time-a.pushT < 6 {
			return
		}
		a.pushT = g.Time
		tx, ty, ok := a.target(g, p, s)
		if !ok {
			return
		}
		for _, e := range s.mil {
			if e.Ord == OIdle || e.Ord == OMove || (e.Ord == OAttackMove && e.Path == nil) {
				if e.U.Int == "outrider" && len(s.mil) > 4 {
					continue
				}
				g.CmdAttackMove(e, tx, ty)
			}
		}
	}
}

func (a *AI) chooseUnit(g *Game, p *Player, s *aiState, b *Ent, lines []Line) (int, bool) {
	if b.BK == BCastle {
		if uid := a.aiCommander(g, p, b, lines); uid != 0 {
			return uid, true // 요새에서 지휘관(public_commanders.go)
		}
	}
	if b.BK == BMonastery {
		if len(s.monks) < 1+a.Diff/2+boolInt(g.relics > 0) && p.Res[2] > 300 {
			return 125, false
		}
		return 0, false
	}
	if b.BK == BDock {
		if !a.waterNear(g, s.tc) {
			return 0, false
		}
		if uid := a.aiCommander(g, p, b, lines); uid != 0 {
			return uid, true // 선착장에서 배 지휘관
		}
		for _, l := range lines {
			if l.Bld == BDock && (l.Key == "galley" || strings.HasPrefix(l.Key, "uu:")) && p.Age >= l.Ages[0] {
				if len(s.ships) < 4+3*p.Age {
					return p.LineUnit(l), false
				}
			}
		}
		return 0, false
	}
	// 선호 계열 순서로, 이 건물에서 지금 만들 수 있는 것
	count := map[string]int{}
	for _, e := range s.mil {
		for _, l := range lines {
			for _, t := range l.Tiers {
				if t[0] == e.U.ID {
					count[l.Key]++
				}
			}
		}
	}
	best := ""
	var bl Line
	bestScore := math.Inf(1)
	for i, k := range a.prefs {
		for _, l := range lines {
			if l.Key != k || !lineAtB(p.Civ, l, b.BK) {
				continue
			}
			t := p.Tier[l.Key]
			if ready, _ := productionReady551(p, l, t, b.BK); !ready {
				continue
			}
			if l.Hero {
				if p.HeroMade[l.Tiers[0][0]] {
					continue
				}
			}
			if (k == "ram" || k == "stonecart" || k == "counterweight" || k == "siegegun") && count[k] >= 2+p.Age/3 {
				continue
			}
			// 앞 순위일수록, 이미 많을수록 덜 뽑는다
			sc := float64(count[k]) + float64(i)*1.5
			if sc < bestScore {
				best, bl, bestScore = k, l, sc
			}
		}
	}
	if best == "" {
		return 0, false
	}
	return p.LineUnit(bl), bl.Hero
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// target: 공격 목표 위치(언덕의 왕 기념비 → 적 대기념물 → 가까운 적 건물 → 적 유닛)
func (a *AI) target(g *Game, p *Player, s *aiState) (float64, float64, bool) {
	if g.S.Mode == "koth" && g.Hill != nil && (g.HillOwner < 0 || !g.Allied(g.HillOwner, p.ID)) {
		return g.Hill.X, g.Hill.Y, true
	}
	if g.S.Mode == "battleroyale" {
		c := float64(g.Map.W) / 2
		return c, c, true
	}
	ox, oy := float64(g.Map.W)/2, float64(g.Map.H)/2
	if s.tc != nil {
		ox, oy = s.tc.CX(), s.tc.CY()
	}
	var best *Ent
	bd := math.Inf(1)
	for _, e := range g.Ents {
		if e.Dead || e.Owner < 0 || !p.Enemy(e.Owner) {
			continue
		}
		d := math.Hypot(e.CX()-ox, e.CY()-oy)
		switch {
		case e.T == EBuilding && e.BK == BWonder:
			d -= 1000
		case e.T == EBuilding && isFarmK(e.BK):
			d += 20
		case e.T == EBuilding:
		default:
			d += 30
		}
		if d < bd {
			best, bd = e, d
		}
	}
	if best == nil {
		return 0, 0, false
	}
	return best.CX(), best.CY(), true
}

// useFishTrap: 물고기가 떨어진 고깃배는 빈 어살을 맡거나, 고갈된 것을 고치거나, 선착장 곁에 새로 짓는다.
func (a *AI) useFishTrap(g *Game, p *Player, e *Ent) {
	var free, dry *Ent
	fd, dd := 1e9, 1e9
	traps := 0
	for _, t := range g.Ents {
		if t.Dead || t.T != EBuilding || t.BK != BFishTrap || t.Owner != p.ID {
			continue
		}
		traps++
		d := math.Hypot(t.CX()-e.X, t.CY()-e.Y)
		if !t.Built {
			if d < dd {
				dry, dd = t, d
			}
			continue
		}
		if t.FoodLeft <= 0 {
			if d < dd {
				dry, dd = t, d
			}
			continue
		}
		if f := g.E(t.FarmerID); f != nil && f.ID != e.ID && f.Tgt == t.ID && f.Ord != OIdle {
			continue
		}
		if d < fd {
			free, fd = t, d
		}
	}
	if free != nil {
		t := free
		t.AutoRe = true
		g.CmdGather(e, t)
		return
	}
	if dry != nil {
		if !dry.Built || g.RepairTrap(p, dry) {
			dry.AutoRe = true
			g.CmdBuild(e, dry)
			return
		}
	}
	if traps >= 8 || p.Res[RWood] < 200 {
		return
	}
	if ok, _ := g.CanBuildKind(p, BFishTrap); !ok {
		return
	}
	// 가장 가까운 선착장 둘레의 물에서 자리를 찾는다
	var dock *Ent
	bd := 1e9
	for _, d := range g.Ents {
		if !d.Dead && d.T == EBuilding && d.BK == BDock && d.Built && d.Owner == p.ID {
			if dd := math.Hypot(d.CX()-e.X, d.CY()-e.Y); dd < bd {
				dock, bd = d, dd
			}
		}
	}
	if dock == nil {
		return
	}
	cx, cy := int(dock.CX()), int(dock.CY())
	for r := 3; r <= 10; r++ {
		for k := 0; k < 8*r; k++ {
			ang := float64(k) / float64(8*r) * 2 * math.Pi
			x, y := cx+int(math.Round(math.Cos(ang)*float64(r)))-1, cy+int(math.Round(math.Sin(ang)*float64(r)))-1
			if g.CanPlace(p, BFishTrap, x, y) {
				if b := g.PlaceOrder(p, BFishTrap, x, y, []*Ent{e}); b != nil {
					b.AutoRe = true
				}
				return
			}
		}
	}
}

// trade: 동맹·중립 플레이어의 시장(선착장)이 있으면 상단 수레·무역 범선을 만들어 가장 먼 곳과 교역한다.
func (a *AI) trade(g *Game, p *Player, s *aiState) {
	if p.Age < 1 || a.tick%4 != 0 {
		return
	}
	// 동맹·중립 시장 중 가장 먼 곳, 없으면 적 시장 중 가장 가까운 곳(위험이 적은 쪽)
	partner := func(k BKind, from *Ent) *Ent {
		var best, foe *Ent
		bd, fd := 0.0, math.Inf(1)
		for _, t := range g.Ents {
			if t.Dead || t.T != EBuilding || t.BK != k || !t.Built || t.Owner < 0 || t.Owner == p.ID {
				continue
			}
			d := math.Hypot(t.CX()-from.CX(), t.CY()-from.CY())
			if p.Enemy(t.Owner) {
				if d < fd {
					foe, fd = t, d
				}
			} else if d > bd {
				best, bd = t, d
			}
		}
		if best == nil {
			return foe
		}
		return best
	}
	carts, cogs := 0, 0
	for _, e := range s.traders {
		if e.IsShip() {
			cogs++
		} else {
			carts++
		}
	}
	want := []int{0, 3, 6, 10}[min(p.Age, 3)] + a.Diff
	for _, k := range []BKind{BMarket, BDock} {
		for _, b := range s.bld[k] {
			if !b.Built {
				continue
			}
			t := partner(k, b)
			if t == nil {
				continue
			}
			n, uid := carts, 128
			if k == BDock {
				n, uid = cogs, 17
			}
			if n < want && len(b.BQueue) == 0 && p.Pop < p.PopCap && p.Res[RGold] > 120 {
				if g.CmdTrain(p, b, uid, false) {
					b.Rally, b.RX, b.RY = true, t.CX(), t.CY()
				}
			}
		}
	}
	for _, e := range s.traders {
		if e.Ord == OTrade {
			continue
		}
		home := g.nearestOwnBld(e, tradeBld(e))
		if home == nil {
			continue
		}
		if t := partner(tradeBld(e), home); t != nil {
			e.THome = home.ID
			g.CmdTrade(e, t)
		}
	}
}
