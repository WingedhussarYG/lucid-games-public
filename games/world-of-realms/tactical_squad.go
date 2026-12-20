package main

import (
	"math"
	"sort"
)

// 전술 전투의 분대: 같은 유닛 여러 기가 한 분대로 생산되고, 함께 선택되어 움직인다.
// 전투 계산은 유닛마다 그대로 하고, 분대는 구성원·정원·숙련도·퇴각·보충만 맡는다.
// Ent.Squad 가 0이면 분대가 아니다(기존 모드의 모든 유닛).

// tacSquadSize: 유닛 데이터(역할·비용·체력)에서 분대 정원을 정한다.
func tacSquadSize(u *UnitData) int {
	if u == nil {
		return 1
	}
	switch u.Cat {
	case "siege", "ship", "monk", "villager", "other", "herdable":
		return 1
	}
	v := u.Cost.F + u.Cost.W + u.Cost.G + u.Cost.S
	if v <= 0 {
		v = 80
	}
	n := int(math.Round(tacSquadBudget / v))
	lo, hi := 3, 6 // 보병·궁병·화약 보병
	switch u.Cat {
	case "cavalry", "camel", "horsearcher":
		lo, hi = 2, 4
	case "elephant":
		lo, hi = 1, 2
	}
	if u.HP >= 220 {
		hi = min(hi, 2)
		lo = min(lo, hi)
	}
	return clampi(n, lo, hi)
}

func tacIsCommander(p *Player, u *UnitData) bool {
	return u != nil && p != nil && p.Civ != nil && tacHeroLine(p.Civ, u.ID)
}

type tacHeroInfo struct {
	commander int
	heroes    map[int]bool
}

var tacHeroCache = map[*CivData]*tacHeroInfo{}

// tacHeroes: 문명의 영웅 계열을 생산 계열 데이터에서 읽는다. 지휘관 = 성에서 나오는 첫 영웅.
func tacHeroes(c *CivData) *tacHeroInfo {
	if h := tacHeroCache[c]; h != nil {
		return h
	}
	h := &tacHeroInfo{heroes: map[int]bool{}}
	for _, l := range LinesFor(c) {
		if !l.Hero {
			continue
		}
		for _, t := range l.Tiers {
			for _, id := range t {
				h.heroes[id] = true
			}
		}
		if h.commander == 0 && l.Bld == BCastle && len(l.Tiers) > 0 && GD.Units[l.Tiers[0][0]] != nil {
			h.commander = l.Tiers[0][0]
		}
	}
	tacHeroCache[c] = h
	return h
}

func tacCommanderID(c *CivData) int {
	if c == nil {
		return 0
	}
	return tacHeroes(c).commander
}

func tacHeroLine(c *CivData, uid int) bool { return tacHeroes(c).heroes[uid] }

// tacConvert: 기존 비용(식량·나무·금·석재)을 보급·전략 물자로 바꾼다.
func tacConvert(c Cost) Cost {
	return Cost{F: c.F + c.W, G: c.G + c.S}
}

func round5(v float64) float64 { return math.Round(v/5) * 5 }

// tacSquadCost: 분대 하나의 값. c는 문명 보너스를 반영한 유닛 한 기 비용.
func tacSquadCost(p *Player, u *UnitData, c Cost) Cost {
	if tacIsCommander(p, u) {
		return tacCommanderCost
	}
	n := float64(tacSquadSize(u))
	t := tacConvert(c)
	if u.Cat == "infantry" && u.Rng <= 2 {
		t = Cost{F: t.F + t.G} // 근접 보병은 보급만 든다: 전략 물자가 없어도 병력을 뽑을 수 있다
	}
	return Cost{F: round5(t.F * n * tacSquadCostMul), G: round5(t.G * n * tacSquadCostMul)}
}

// tacMemberCost: 보충 한 명의 값.
func tacMemberCost(p *Player, u *UnitData) Cost {
	c := p.UnitCost(u) // 전술 전투에서는 분대 값
	n := float64(tacSquadSize(u))
	return Cost{F: math.Ceil(c.F / n * tacReinforceMul), G: math.Ceil(c.G / n * tacReinforceMul)}
}

func tacTrainSec(u *UnitData, hero bool) float64 {
	if hero {
		return tacCommanderSec
	}
	return tacSquadTrainBase + tacSquadTrainPer*float64(tacSquadSize(u))
}

// tacLineOK: 전술 전투에서 생산할 수 있는 계열(땅 위의 전투 유닛).
func tacLineOK(l Line) bool {
	u := GD.Units[l.Tiers[0][0]]
	if u == nil {
		return false
	}
	switch u.Cat {
	case "ship", "villager", "herdable":
		return false
	}
	switch l.Key {
	case "villager", "livestock", "tradecart", "tradecog", "fishing", "transport":
		return false
	}
	if u.ID == 1105 { // 공성탑(계열 열쇠는 판마다 다르므로 유닛 번호로 고른다)
		return false
	}
	return l.Bld != BDock && l.Bld != BMarket && l.Bld != BNursery && l.Bld != BTownCenter
}

// tacProdKind: 생산 계열을 찾을 때 쓰는 건물 종류. 본부는 지휘관을 부르고, 전진기지는 생산하지 않는다.
func tacProdKind(p *Player, b *Ent) BKind {
	if p == nil || !p.tac {
		return b.BK
	}
	switch {
	case b.TacRole == tacRoleHQ:
		return BCastle
	case b.BK == BBarracks, b.BK == BArchery, b.BK == BStable, b.BK == BSiege:
		return b.BK
	}
	return BKind(-2)
}

type tacUnitOpt struct {
	UID  int
	Line string
	Bld  BKind
	Hero bool
}

// tacUnitOptions: 지금 기술 단계에서 생산할 수 있는 분대 목록. anyBld 가 참이면 건물 보유 여부를 따지지 않는다.
func (g *Game) tacUnitOptions(p *Player, anyBld bool) []tacUnitOpt {
	have := map[BKind]bool{}
	if !anyBld {
		for _, e := range g.Ents {
			if !e.Dead && e.Owner == p.ID && e.T == EBuilding && e.Built {
				have[tacProdKind(p, e)] = true
			}
		}
	}
	var out []tacUnitOpt
	for _, l := range LinesFor(p.Civ) {
		if !tacLineOK(l) || l.Hero {
			continue
		}
		t := clampi(p.Tier[l.Key], 0, len(l.Tiers)-1)
		for _, k := range []BKind{BBarracks, BArchery, BStable, BSiege} {
			if !anyBld && !have[k] {
				continue
			}
			if k == BSiege && anyBld {
				continue
			}
			if ok, _ := productionReady551(p, l, t, k); ok {
				out = append(out, tacUnitOpt{UID: l.Tiers[t][0], Line: l.Key, Bld: k})
				break
			}
		}
	}
	return out
}

// ---- 분대 만들기 ----

func (g *Game) tacNewSquad(p *Player, u *UnitData, hero bool) *TacSquad {
	t := g.Tac
	t.NextSquad++
	sq := &TacSquad{ID: t.NextSquad, Owner: p.ID, UID: u.ID, Size: tacSquadSize(u), Hero: hero, jobPt: -1}
	if hero {
		sq.Size = 1
	}
	t.Squads[sq.ID] = sq
	return sq
}

// tacSpawnSquad: (x,y) 둘레에 분대를 만든다.
func (g *Game) tacSpawnSquad(p *Player, uid int, x, y float64, hero bool) *TacSquad {
	uid = g.ancientSpawnID(p.ID, uid, x, y)
	u := GD.Units[uid]
	if u == nil {
		return nil
	}
	sq := g.tacNewSquad(p, u, hero)
	for i := 0; i < sq.Size; i++ {
		if e := g.tacSpawnMember(sq, x+float64(i%3)-1, y+float64(i/3)-0.5); e != nil {
			e.Hero = hero
		}
	}
	return sq
}

func (g *Game) tacSpawnMember(sq *TacSquad, x, y float64) *Ent {
	fx, fy, ok := g.Map.FreeNear(int(x), int(y), false)
	if !ok {
		return nil
	}
	e := g.SpawnUnit(sq.Owner, sq.UID, float64(fx)+0.5, float64(fy)+0.5)
	if e == nil {
		return nil
	}
	e.Squad, e.Vet = sq.ID, uint8(sq.Rank)
	if sq.Rank > 0 {
		e.St = entStats(g.P[sq.Owner], e)
		e.HP = e.St.HP
	}
	sq.members = append(sq.members, e)
	return e
}

// tacTrainDone: 생산이 끝나면 유닛 한 기 대신 분대 하나가 나온다.
func (g *Game) tacTrainDone(b *Ent, q QItem) {
	p := g.P[b.Owner]
	p.Trained++
	x, y, ok := g.Map.FreeNear(int(b.X+float64(b.fw())), int(b.Y+float64(b.fh())), false)
	if !ok {
		x, y = int(b.X)+b.fw(), int(b.Y)+b.fh()
	}
	sq := g.tacSpawnSquad(p, q.Unit, float64(x)+0.5, float64(y)+0.5, q.Hero)
	if sq == nil || len(sq.members) == 0 {
		return
	}
	lead := sq.members[0]
	if b.Owner == g.Human && len(g.Snd) < 160 {
		g.Snd = append(g.Snd, SndEv{K: sVoice, X: lead.X, Y: lead.Y, Owner: b.Owner, ID: lead.ID, Line: 0, Global: true})
	}
	if b.Rally {
		g.CmdFormationMove(sq.members, b.RX, b.RY, 0)
	}
	if q.Hero {
		g.msg(Tf("%s: 지휘관이 전장에 나섰습니다.", p.Name), p.Color)
	}
}

// ---- 분대 표 갱신 ----

// tacRefreshSquads: 구성원 목록을 다시 만들고, 전멸한 분대를 지운다.
func (g *Game) tacRefreshSquads() {
	t := g.Tac
	for _, sq := range t.Squads {
		sq.members = sq.members[:0]
	}
	for _, e := range g.Ents {
		if e.Squad == 0 || e.T != EUnit {
			continue
		}
		sq := t.Squads[e.Squad]
		if sq == nil || sq.Owner != e.Owner {
			// 다른 편으로 넘어간 유닛은 분대에서 빠진다
			e.Squad, e.tacRet, e.tacSq = 0, false, nil
			continue
		}
		e.tacSq = sq
		if !e.Alive() {
			continue
		}
		e.tacRet = sq.Retreat
		sq.members = append(sq.members, e)
	}
	t.order = t.order[:0]
	for id, sq := range t.Squads {
		if len(sq.members) == 0 {
			if sq.Pending > 0 {
				g.P[sq.Owner].Refund(sq.ReCost.Scale(float64(sq.Pending)))
			}
			if sq.Owner == g.Human && !g.P[sq.Owner].Defeated && g.Time > 1 {
				g.msg(Tf("%s 분대가 전멸했습니다.", GD.Units[sq.UID].Name), hexc(0xff9070))
			}
			delete(t.Squads, id)
			g.tacSquadLost(sq)
			continue
		}
		sq.UID = sq.members[0].U.ID
		t.order = append(t.order, sq)
	}
	sort.Slice(t.order, func(i, j int) bool { return t.order[i].ID < t.order[j].ID })
}

// tacSquadsOf: 플레이어의 분대(번호 순).
func (g *Game) tacSquadsOf(pid int) []*TacSquad {
	var out []*TacSquad
	for _, sq := range g.Tac.order {
		if sq.Owner == pid {
			out = append(out, sq)
		}
	}
	return out
}

func (sq *TacSquad) alive() []*Ent {
	out := sq.members[:0:0]
	for _, e := range sq.members {
		if e.Alive() {
			out = append(out, e)
		}
	}
	return out
}

func (sq *TacSquad) center() (float64, float64) {
	var x, y float64
	n := 0
	for _, e := range sq.members {
		if e.Alive() {
			x += e.X
			y += e.Y
			n++
		}
	}
	if n == 0 {
		return 0, 0
	}
	return x / float64(n), y / float64(n)
}

// hpFrac: 정원 대비 남은 전력(쓰러진 구성원은 0).
func (sq *TacSquad) hpFrac() float64 {
	if sq.Size == 0 {
		return 0
	}
	f := 0.0
	for _, e := range sq.members {
		if e.Alive() && e.St != nil && e.St.HP > 0 {
			f += e.HP / e.St.HP
		}
	}
	return f / float64(sq.Size)
}

// tacNearestBase: 가장 가까운 내 본부·전진기지와 그 가장자리까지 거리.
func (g *Game) tacNearestBase(pid int, x, y float64) (*Ent, float64) {
	var best *Ent
	bd := math.Inf(1)
	scan := func(b *Ent) {
		dx := math.Max(0, math.Max(b.X-x, x-(b.X+float64(b.fw()))))
		dy := math.Max(0, math.Max(b.Y-y, y-(b.Y+float64(b.fh()))))
		if d := math.Hypot(dx, dy); d < bd {
			best, bd = b, d
		}
	}
	if t := g.Tac; pid < len(t.bases) && len(t.bases[pid]) > 0 {
		for _, b := range t.bases[pid] {
			if !b.Dead {
				scan(b)
			}
		}
		if best != nil {
			return best, bd
		}
	}
	for _, b := range g.Ents {
		if !b.Dead && b.Owner == pid && b.T == EBuilding && b.Built && (b.TacRole == tacRoleHQ || b.TacRole == tacRoleFwd) {
			scan(b)
		}
	}
	return best, bd
}

// ---- 퇴각 ----

// TacRetreat: 분대를 가장 가까운 본부·전진기지로 물린다. 빠르게 움직이고 피해를 덜 받지만, 도착할 때까지 명령을 받지 않는다.
func (g *Game) TacRetreat(sq *TacSquad) bool {
	if sq == nil || sq.Retreat || len(sq.members) == 0 {
		return false
	}
	x, y := sq.center()
	b, d := g.tacNearestBase(sq.Owner, x, y)
	if b == nil || d <= 2 {
		return false
	}
	sq.Retreat, sq.RetB, sq.RetT = true, b.ID, 0
	g.tacRetreatMove(sq, b)
	return true
}

func (g *Game) tacRetreatMove(sq *TacSquad, b *Ent) {
	x, y := sq.center()
	dx, dy := x-b.CX(), y-b.CY()
	d := math.Max(1, math.Hypot(dx, dy))
	r := float64(b.fw())/2 + 2.5
	tx, ty := b.CX()+dx/d*r, b.CY()+dy/d*r
	ms := sq.alive()
	for _, e := range ms {
		e.tacRet, e.Stand, e.AutoTgt = true, false, false
	}
	g.CmdFormationMove(ms, tx, ty, 0) // 퇴각 중에는 진형을 풀고 달린다
	for _, e := range ms {
		e.FormSpd = 0
	}
}

// ---- 보충 ----

// TacReinforce: 본부·전진기지 근처에서 잃은 인원을 자원으로 채운다(새 분대보다 싸다).
func (g *Game) TacReinforce(sq *TacSquad) (bool, string) {
	if sq == nil || len(sq.members) == 0 {
		return false, ""
	}
	p := g.P[sq.Owner]
	missing := sq.Size - len(sq.alive()) - sq.Pending
	if missing <= 0 {
		return false, "정원이 찼습니다"
	}
	if sq.Retreat {
		return false, "퇴각 중"
	}
	x, y := sq.center()
	b, d := g.tacNearestBase(sq.Owner, x, y)
	if b == nil || d > tacBaseRadius {
		return false, "본부나 전진기지 근처에서만 보충할 수 있습니다"
	}
	u := GD.Units[sq.UID]
	c := g.tacMemberCostNow(p, u)
	n := 0
	for n < missing && p.Pay(c) {
		n++
	}
	if n == 0 {
		return false, "자원 부족"
	}
	sq.Pending += n
	sq.ReB, sq.ReCost = b.ID, c
	return true, ""
}

// tacReinforceCost: 지금 보충하면 드는 값과 인원.
func (g *Game) tacReinforceCost(sq *TacSquad) (Cost, int) {
	missing := sq.Size - len(sq.alive()) - sq.Pending
	if missing <= 0 {
		return Cost{}, 0
	}
	return g.tacMemberCostNow(g.P[sq.Owner], GD.Units[sq.UID]).Scale(float64(missing)), missing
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

// ---- 주기 처리: 퇴각 도착, 보충 도착, 회복, 숙련도 ----

func (g *Game) tacSquadTick(dt float64) {
	t := g.Tac
	for _, sq := range t.order {
		p := g.P[sq.Owner]
		x, y := sq.center()
		base, bd := g.tacNearestBase(sq.Owner, x, y)
		if sq.Retreat {
			sq.RetT += dt
			b := g.E(sq.RetB)
			if b == nil {
				b = base
			}
			done := b == nil || sq.RetT > tacRetreatMaxSec
			if !done {
				arrived := true
				for _, e := range sq.members {
					if !e.Alive() {
						continue
					}
					if edgeDist(e, b) > 5 {
						arrived = false
						if e.Ord != OMove || len(e.Path) == 0 {
							g.tacRetreatMove(sq, b)
							break
						}
					}
				}
				done = arrived
			}
			if done {
				sq.Retreat = false
				sq.tacRallied()
				for _, e := range sq.members {
					e.tacRet = false
				}
				if sq.Owner == g.Human {
					g.msg(Tf("%s 분대가 퇴각을 마쳤습니다.", GD.Units[sq.UID].Name), hexc(0xc0e0a0))
				}
			}
		}
		// 보충 도착
		if sq.Pending > 0 {
			b := g.E(sq.ReB)
			if b == nil {
				p.Refund(sq.ReCost.Scale(float64(sq.Pending)))
				sq.Pending = 0
			} else if sq.ReT += dt; sq.ReT >= tacReinforceSec {
				sq.ReT = 0
				sq.Pending--
				if e := g.tacSpawnMember(sq, b.X+float64(b.fw()), b.Y+float64(b.fh())); e != nil {
					e.Hero = sq.Hero
					if math.Hypot(e.X-x, e.Y-y) > 3 {
						g.CmdMove(e, x, y)
					}
				}
			}
		}
		// 기지 근처에서 싸우지 않을 때 회복
		if base != nil && bd <= tacBaseRadius && g.Time-sq.hurtT > 4 {
			for _, e := range sq.members {
				if e.Alive() && e.HP < e.St.HP {
					e.HP = math.Min(e.St.HP, e.HP+e.St.HP*tacBaseHeal*dt)
				}
			}
		}
		// 치료소: 전투 밖의 분대를 치료한다(보충은 하지 않는다)
		if g.Time-sq.hurtT > 4 && g.tacNearPoint(p, tacHospital, x, y, tacHospitalRadius) {
			for _, e := range sq.members {
				if e.Alive() && e.HP < e.St.HP {
					e.HP = math.Min(e.St.HP, e.HP+e.St.HP*tacHospitalHeal*dt)
				}
			}
		}
		// 숙련도
		for sq.Rank < 3 && sq.XP >= tacVetXP[sq.Rank] {
			sq.Rank++
			for _, e := range sq.members {
				if !e.Alive() {
					continue
				}
				f := e.HP / e.St.HP
				e.Vet = uint8(sq.Rank)
				e.St = entStats(p, e)
				e.HP = e.St.HP * f
			}
			if sq.Owner == g.Human {
				g.msg(Tf("%s 분대 숙련도 상승: %s", GD.Units[sq.UID].Name, tacVetNames[sq.Rank]), hexc(0xf0d070))
				g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 0.8, Kind: 3})
			}
		}
	}
}

// vetStats: 숙련도 단계에 따른 능력치(플레이어·유닛·단계별로 한 번만 계산).
func (p *Player) vetStats(u *UnitData, rank int, s *Stats) *Stats {
	key := [2]int{u.ID, rank}
	if v, ok := p.vetCache[key]; ok {
		return v
	}
	if p.vetCache == nil {
		p.vetCache = map[[2]int]*Stats{}
	}
	c := *s
	r := float64(rank)
	c.Attacks, c.Armors = map[int]float64{}, map[int]float64{}
	for k, v := range s.Attacks {
		c.Attacks[k] = v * (1 + tacVetAtk*r)
	}
	for k, v := range s.Armors {
		c.Armors[k] = v
	}
	c.HP = math.Round(s.HP * (1 + tacVetHP*r))
	c.Atk = s.Atk * (1 + tacVetAtk*r)
	c.Reload = s.Reload * (1 - tacVetReload*r)
	p.vetCache[key] = &c
	return &c
}

// tacSelectSquads: 분대원 하나를 고르면 분대 전체가 선택된다.
func (g *Game) tacSelectSquads(sel []*Ent, owner int) []*Ent {
	ids := map[int]bool{}
	for _, e := range sel {
		if e.T == EUnit && e.Owner == owner && e.Squad != 0 {
			ids[e.Squad] = true
		}
	}
	if len(ids) == 0 {
		return sel
	}
	for _, e := range g.Ents {
		if !e.Sel && !e.Dead && e.In == 0 && e.T == EUnit && e.Owner == owner && ids[e.Squad] {
			e.Sel = true
			sel = append(sel, e)
		}
	}
	return sel
}

// tacSelectedSquads: 선택한 내 유닛이 속한 분대들.
func (g *Game) tacSelectedSquads(sel []*Ent) []*TacSquad {
	seen := map[int]bool{}
	var out []*TacSquad
	for _, e := range sel {
		if e.T != EUnit || e.Squad == 0 || seen[e.Squad] {
			continue
		}
		seen[e.Squad] = true
		if sq := g.Tac.Squads[e.Squad]; sq != nil {
			out = append(out, sq)
		}
	}
	return out
}
