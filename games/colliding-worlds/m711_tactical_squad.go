package main

import (
	"fmt"
	"math"
	"sort"
)

// 전술 전투의 분대: 같은 유닛 여러 기가 한 분대로 생산되고, 함께 선택되어 움직인다.
// 전투 계산과 유닛 능력은 유닛마다 그대로 하고, 분대는 구성원·정원·숙련도·퇴각·보충만 맡는다.
// Ent.Squad 가 0이면 분대가 아니다(기존 모드의 모든 유닛).

// 분대 크기 범위를 정하는 유닛 부류
const (
	tacClsFoot  = iota // 보병: 3~6
	tacClsElite        // 정예 보병·술사·의무: 2~4
	tacClsFast         // 기병·경차량·전투기·공격기: 2~4
	tacClsHeavy        // 전차·보행 병기·포병·폭격기: 1~2
	tacClsHuge         // 초대형·영웅: 1
	tacClsNone         // 전술 전투에서 생산하지 않는다(일꾼·배·수송·교역 등)
)

// tacClass: 유닛 역할에서 부류를 정한다(역할 정보가 없는 유닛은 범주로).
func tacClass(u *UnitData) int {
	if u == nil {
		return tacClsNone
	}
	cls := tacClsFoot
	if r, ok := sfRoleOf(u); ok {
		switch r {
		case RTrooper, RHeavyInf, RAntiArmor, RAntiAir, RSniper, RMelee, RSuicide:
			cls = tacClsFoot
		case RElite, RDuelist, RCaster, RMedic:
			cls = tacClsElite
		case RScout, RMounted, RBeast, RLightVeh, RFighter, RGunship:
			cls = tacClsFast
		case RTank, RWalker, RArtillery, RMobileAA, RBomber:
			cls = tacClsHeavy
		case RAssault, RSuper, RCapital, RHero, RLeader:
			cls = tacClsHuge
		default:
			return tacClsNone
		}
	} else {
		switch u.Cat {
		case "ship", "villager", "herdable", "other":
			return tacClsNone
		case "cavalry", "camel", "horsearcher":
			cls = tacClsFast
		case "siege", "elephant", "vehicle":
			cls = tacClsHeavy
		case "monk", "medic":
			cls = tacClsElite
		}
	}
	if u.Cat == "ship" || u.Cat == "villager" || u.Cat == "herdable" {
		return tacClsNone
	}
	if u.HP >= tacHugeHP || u.Radius >= tacHugeRadius {
		return tacClsHuge
	}
	if u.HP >= tacBigHP && cls < tacClsHeavy {
		cls = tacClsHeavy
	}
	return cls
}

func tacUnitValue(u *UnitData) float64 {
	v := u.Cost.F + u.Cost.W + u.Cost.G + u.Cost.S
	if v <= 0 {
		v = 80
	}
	return v
}

// tacSquadSize: 유닛 데이터(역할·비용·체력·몸집)에서 분대 정원을 정한다.
func tacSquadSize(u *UnitData) int {
	lo, hi := 1, 1
	switch tacClass(u) {
	case tacClsFoot:
		lo, hi = 3, 6
	case tacClsElite, tacClsFast:
		lo, hi = 2, 4
	case tacClsHeavy:
		lo, hi = 1, 2
	default:
		return 1
	}
	return clampi(int(math.Round(tacSquadBudget/tacUnitValue(u))), lo, hi)
}

// tacHuge: 초대형 유닛(1기 분대, 동시 보유 한도 적용).
func tacHuge(u *UnitData) bool { return tacClass(u) == tacClsHuge }

// tacNeedsTop: 원래 고급 기술 시설이나 유물이 있어야 만드는 유닛. 전술 전투에서는 대신 높은 기술 단계가 필요하다.
func tacNeedsTop(u *UnitData) bool {
	su := sfUnitByID[u.ID]
	return su != nil && (su.NeedTech || su.NeedRelics > 0)
}

// ---- 지휘관 ----

type tacHeroInfo struct {
	line  string // 지휘관 계열
	first int    // 그 계열의 첫 유닛
	ids   map[int]bool
}

var tacHeroCache = map[*CivData]*tacHeroInfo{}

// tacHeroes: 진영의 영웅 계열에서 지휘관을 고른다.
// 요새에서 나오는 걸어 다니는 영웅을 먼저, 없으면 다른 건물의 걸어 다니는 영웅, 그래도 없으면 아무 영웅 계열.
func tacHeroes(c *CivData) *tacHeroInfo {
	if h := tacHeroCache[c]; h != nil {
		return h
	}
	h := &tacHeroInfo{ids: map[int]bool{}}
	best := 99
	for _, l := range LinesFor(c) {
		if !l.Hero || len(l.Tiers) == 0 {
			continue
		}
		u := GD.Units[l.Tiers[0][0]]
		if u == nil || u.Cat == "ship" {
			continue
		}
		rank := 4
		r, hasRole := sfRoleOf(u)
		foot := !u.Fly && u.HP < tacHugeHP && u.Radius < tacHugeRadius
		switch {
		case foot && (!hasRole || r == RHero) && l.Bld == BCastle:
			rank = 0
		case foot && (!hasRole || r == RHero):
			rank = 1
		case foot:
			rank = 2
		case !u.Fly:
			rank = 3
		}
		if rank < best {
			best, h.line, h.first = rank, l.Key, l.Tiers[0][0]
			h.ids = map[int]bool{}
			for _, t := range l.Tiers {
				for _, id := range t {
					h.ids[id] = true
				}
			}
		}
	}
	tacHeroCache[c] = h
	return h
}

// tacCommanderID: 진영 지휘관 계열의 첫 유닛(없으면 0).
func tacCommanderID(c *CivData) int {
	if c == nil {
		return 0
	}
	return tacHeroes(c).first
}

// tacCommanderUnit: 지금 기술 단계에서 부르는 지휘관 유닛.
func (g *Game) tacCommanderUnit(p *Player) int {
	h := tacHeroes(p.Civ)
	for _, l := range LinesFor(p.Civ) {
		if l.Key == h.line {
			return l.Tiers[clampi(p.Tier[l.Key], 0, len(l.Tiers)-1)][0]
		}
	}
	return 0
}

func tacIsCommander(p *Player, u *UnitData) bool {
	return u != nil && p != nil && p.Civ != nil && tacHeroes(p.Civ).ids[u.ID]
}

// tacCommanderPresent: 지휘관이 살아 있거나 소환 중인가.
func (g *Game) tacCommanderPresent(p *Player) bool {
	ids := tacHeroes(p.Civ).ids
	for _, e := range g.Kuli {
		if e.Dead || e.Owner != p.ID {
			continue
		}
		if e.T == EUnit && e.U != nil && ids[e.U.ID] {
			return true
		}
		for _, q := range e.BQueue {
			if q.Unit != 0 && ids[q.Unit] {
				return true
			}
		}
	}
	return false
}

// ---- 비용·시간 ----

// tacConvert: 기존 비용 네 가지를 보급 물자(앞의 둘)와 전략 물자(뒤의 둘)로 바꾼다.
func tacConvert(c Cost) Cost {
	return Cost{F: c.F + c.W, G: c.G + c.S}
}

func round5(v float64) float64 { return math.Round(v/5) * 5 }

// tacBasicFoot: 기본 보병(전열 사수·근접 돌입병)은 보급 물자만 든다: 전략 물자가 없어도 병력을 뽑을 수 있다.
func tacBasicFoot(u *UnitData) bool {
	if r, ok := sfRoleOf(u); ok {
		return r == RTrooper || r == RMelee
	}
	return u.Cat == "infantry" && u.Rng <= 2
}

// tacSquadCost: 분대 하나의 값. c는 진영 보너스를 반영한 유닛 한 기 비용.
func tacSquadCost(p *Player, u *UnitData, c Cost) Cost {
	if tacIsCommander(p, u) {
		return tacCommanderCost
	}
	n := float64(tacSquadSize(u))
	t := tacConvert(c)
	total := t.F + t.G
	if total <= 0 {
		// 원래 값이 없는 유닛(다른 유닛에서 변하거나 딸려 나오는 유닛)은 체력으로 값을 매긴다
		total = math.Max(tacFreeUnitMin, u.HP*tacFreeUnitPerHP)
		t = Cost{F: total * 0.6, G: total * 0.4}
	}
	if tacBasicFoot(u) {
		t = Cost{F: total}
	} else if t.F < total*tacMinSupplyFrac {
		// 모든 분대는 보급 물자를 얼마쯤 쓴다
		t = Cost{F: total * tacMinSupplyFrac, G: total * (1 - tacMinSupplyFrac)}
	}
	mul := tacSquadCostMul
	if n <= 1 {
		mul = tacSoloCostMul
	}
	return Cost{F: round5(t.F * n * mul), G: round5(t.G * n * mul)}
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
	t := tacSquadTrainBase + tacSquadTrainPer*float64(tacSquadSize(u))
	if tacHuge(u) {
		t += tacHugeTrainAdd
	}
	return t
}

// ---- 생산 계열 ----

// tacProdKinds: 전술 전투의 생산 건물(보병 / 기동 / 기갑·포병 / 항공).
var tacProdKinds = []BKind{BBarracks, BStable, BSiege, BAirbase}

func tacIsProd(k BKind) bool {
	for _, o := range tacProdKinds {
		if o == k {
			return true
		}
	}
	return false
}

// tacLineOK: 전술 전투에서 생산할 수 있는 계열(땅 위나 공중의 전투 유닛, 영웅 계열 제외).
func tacLineOK(l Line) bool {
	if l.Hero || len(l.Tiers) == 0 {
		return false
	}
	u := GD.Units[l.Tiers[0][0]]
	if u == nil || tacClass(u) == tacClsNone {
		return false
	}
	if u.Atk <= 0 && u.Heal <= 0 && u.Cat != "monk" {
		return false // 수송·탐지 전용 유닛
	}
	return l.Bld != BDock && l.Bld != BMarket && l.Bld != BNursery
}

// tacLineBld: 계열을 맡는 전술 생산 건물. 원래 건물과 상관없이 유닛 역할로 나눠서
// 건물 구성이 다른 진영 계열도 같은 네 건물만 짓는다. 진영에 없는 건물은 가까운 것으로 돌린다.
func tacLineBld(c *CivData, l Line) BKind {
	u := GD.Units[l.Tiers[0][0]]
	k := BBarracks
	switch {
	case u.Fly:
		k = BAirbase
	case tacClass(u) == tacClsFast:
		k = BStable
	case tacClass(u) == tacClsHeavy || tacClass(u) == tacClsHuge:
		k = BSiege
	}
	for _, alt := range [][]BKind{{BAirbase, BSiege, BStable, BBarracks}, {BSiege, BStable, BBarracks}, {BStable, BBarracks}} {
		if alt[0] != k {
			continue
		}
		for _, o := range alt {
			if tacHasBld(c, o) {
				return o
			}
		}
	}
	return k
}

var tacProdCache = map[*CivData]map[BKind]bool{}

// tacUsesProd: 이 진영에 그 생산 건물에서 나오는 계열이 있는가.
func tacUsesProd(c *CivData, k BKind) bool {
	m := tacProdCache[c]
	if m == nil {
		m = map[BKind]bool{}
		for _, l := range LinesFor(c) {
			if tacLineOK(l) {
				m[tacLineBld(c, l)] = true
			}
		}
		tacProdCache[c] = m
	}
	return m[k]
}

// tacUnitTier: 유닛을 생산할 수 있는 기술 단계.
func tacUnitTier(l Line, t int) int {
	age := max(1, l.Ages[clampi(t, 0, len(l.Ages)-1)])
	if u := GD.Units[l.Tiers[t][0]]; u != nil && (tacHuge(u) || tacNeedsTop(u)) {
		age = max(age, tacHugeTier)
	}
	return age
}

type tacUnitOpt struct {
	UID  int
	Line string
	Bld  BKind
	Tier int // 필요한 기술 단계
	Hero bool
}

// tacLineOpts: 진영의 모든 전술 생산 계열(지금 단계의 유닛, 필요한 단계 포함).
func (g *Game) tacLineOpts(p *Player) []tacUnitOpt {
	var out []tacUnitOpt
	seen := map[string]bool{}
	for _, l := range LinesFor(p.Civ) {
		if !tacLineOK(l) || seen[l.Key] {
			continue
		}
		seen[l.Key] = true
		t := clampi(p.Tier[l.Key], 0, len(l.Tiers)-1)
		if GD.Units[l.Tiers[t][0]] == nil {
			continue
		}
		out = append(out, tacUnitOpt{UID: l.Tiers[t][0], Line: l.Key, Bld: tacLineBld(p.Civ, l), Tier: tacUnitTier(l, t)})
	}
	return out
}

// tacUnitOptions: 지금 기술 단계에서 생산할 수 있는 분대 목록. anyBld 가 참이면 건물 보유 여부를 따지지 않고 기본 건물(보병·기동)만 본다.
func (g *Game) tacUnitOptions(p *Player, anyBld bool) []tacUnitOpt {
	have := map[BKind]bool{}
	if !anyBld {
		for _, e := range g.Kuli {
			if !e.Dead && e.Owner == p.ID && e.T == EBuilding && e.Built && e.TacRole == 0 {
				have[e.BK] = true
			}
		}
	}
	var out []tacUnitOpt
	for _, o := range g.tacLineOpts(p) {
		if o.Tier > p.Age {
			continue
		}
		if anyBld && (o.Bld == BSiege || o.Bld == BAirbase) || !anyBld && !have[o.Bld] {
			continue
		}
		out = append(out, o)
	}
	return out
}

// tacStartRank: 시작 분대는 기본 사격 보병, 근접 보병, 그 밖의 보병 순으로 고른다.
func tacStartRank(o tacUnitOpt) int {
	u := GD.Units[o.UID]
	if r, ok := sfRoleOf(u); ok {
		switch r {
		case RTrooper:
			return 0
		case RMelee:
			return 1
		}
	}
	switch tacClass(u) {
	case tacClsFoot:
		return 2
	case tacClsElite:
		return 4
	}
	return 3
}

// tacHugeCount: 초대형 분대 수(생산 예약 포함).
func (g *Game) tacHugeCount(pid int) int {
	n := 0
	for _, sq := range g.Tac.Squads {
		if sq.Owner == pid && !sq.Hero && tacHuge(GD.Units[sq.UID]) {
			n++
		}
	}
	for _, e := range g.Kuli {
		if e.Dead || e.T != EBuilding || e.Owner != pid {
			continue
		}
		for _, q := range e.BQueue {
			if q.Unit != 0 && !q.Hero && tacHuge(GD.Units[q.Unit]) {
				n++
			}
		}
	}
	return n
}

// tacTrainOK: 이 건물에서 그 유닛(분대·지휘관)을 지금 생산할 수 있는지와, 안 되면 까닭.
func (g *Game) tacTrainOK(p *Player, b *Ent, uid int) (ok bool, hero bool, why string) {
	u := GD.Units[uid]
	if u == nil || b == nil || b.Dead || !b.Built || b.T != EBuilding || b.Owner != p.ID {
		return false, false, ""
	}
	if b.TacRole == tacRoleHQ {
		if uid != g.tacCommanderUnit(p) {
			return false, false, ""
		}
		if g.tacCommanderPresent(p) {
			return false, true, "지휘관은 하나만"
		}
		return true, true, ""
	}
	if b.TacRole != 0 || !tacIsProd(b.BK) {
		return false, false, ""
	}
	for _, o := range g.tacLineOpts(p) {
		if o.UID != uid || o.Bld != b.BK {
			continue
		}
		if o.Tier > p.Age {
			return false, false, fmt.Sprintf("기술 %d단계 필요", o.Tier)
		}
		if g.tacSquadCount(p.ID)+g.tacQueued(p.ID) >= g.tacSquadCap(p) {
			return false, false, "분대 한도에 도달했습니다"
		}
		if tacHuge(u) && g.tacHugeCount(p.ID) >= tacMaxHuge {
			return false, false, fmt.Sprintf("초대형 분대는 최대 %d개", tacMaxHuge)
		}
		if ok, w := g.productionAvailable(p, uid, false, true); !ok {
			return false, false, w
		}
		return true, false, ""
	}
	return false, false, ""
}

// tacCmdTrain: 전술 전투의 생산 명령(분대 하나 또는 지휘관).
func (g *Game) tacCmdTrain(p *Player, b *Ent, uid int) bool {
	ok, hero, _ := g.tacTrainOK(p, b, uid)
	if !ok || len(b.BQueue) >= 15 {
		return false
	}
	c := p.UnitCost(GD.Units[uid])
	if !p.Pay(c) {
		return false
	}
	if hero {
		p.HeroMade[uid] = true
	}
	b.BQueue = append(b.BQueue, QItem{Unit: uid, Cost: c, Hero: hero})
	return true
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
	u := GD.Units[uid]
	if u == nil {
		return nil
	}
	sq := g.tacNewSquad(p, u, hero)
	gap := math.Max(1, math.Ceil(u.Radius*2))
	for i := 0; i < sq.Size; i++ {
		if e := g.tacSpawnMember(sq, x+(float64(i%3)-1)*gap, y+(float64(i/3)-0.5)*gap); e != nil {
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
		e.Shield = e.St.Shield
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
		g.msg(fmt.Sprintf("%s: 지휘관이 전장에 나섰습니다.", p.Name), p.Color)
	}
}

// ---- 분대 표 갱신 ----

// tacRefreshSquads: 구성원 목록을 다시 만들고, 전멸한 분대를 지운다.
func (g *Game) tacRefreshSquads() {
	t := g.Tac
	for _, sq := range t.Squads {
		sq.members = sq.members[:0]
	}
	for _, e := range g.Kuli {
		if e.Squad == 0 || e.T != EUnit {
			continue
		}
		sq := t.Squads[e.Squad]
		if sq == nil || sq.Owner != e.Owner {
			// 다른 편으로 넘어간 유닛은 분대에서 빠진다
			e.Squad, e.tacRet = 0, false
			continue
		}
		if !e.Alive() {
			continue
		}
		e.tacRet = sq.Retreat
		sq.members = append(sq.members, e)
	}
	t.order = t.order[:0]
	var lost []*TacSquad
	for id, sq := range t.Squads {
		if len(sq.members) == 0 {
			if sq.Pending > 0 {
				g.P[sq.Owner].Refund(sq.ReCost.Scale(float64(sq.Pending)))
			}
			if sq.Owner == g.Human && !g.P[sq.Owner].Defeated && g.Time > 1 && GD.Units[sq.UID] != nil {
				g.msg(fmt.Sprintf("%s 분대가 전멸했습니다.", GD.Units[sq.UID].Name), hexc(0xff9070))
			}
			delete(t.Squads, id)
			lost = append(lost, sq)
			continue
		}
		sq.UID = sq.members[0].U.ID
		t.order = append(t.order, sq)
	}
	sort.Slice(t.order, func(i, j int) bool { return t.order[i].ID < t.order[j].ID })
	sort.Slice(lost, func(i, j int) bool { return lost[i].ID < lost[j].ID })
	for _, sq := range lost {
		g.tacSquadLost(sq) // 2차: 곁의 분대가 제압을 받는다
	}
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
	for _, b := range g.Kuli {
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
	r := float64(b.fw())/2 + 3
	tx, ty := b.CX()+dx/d*r, b.CY()+dy/d*r
	ms := sq.alive()
	for _, e := range ms {
		e.tacRet, e.Stand, e.AutoTgt = true, false, false
		e.Queue = nil
	}
	g.CmdFormationMove(ms, tx, ty, 0)
	for _, e := range ms {
		e.FormSpd = 0
	}
}

// tacMoving: 이동 명령을 따르는 중인가(비행 유닛은 길 없이 곧장 난다).
func tacMoving(e *Ent) bool {
	return e.Ord == OMove && (len(e.Path) > 0 || e.Flies())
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
					if edgeDist(e, b) > 5.5 {
						arrived = false
						if !tacMoving(e) {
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
					g.msg(fmt.Sprintf("%s 분대가 퇴각을 마쳤습니다.", GD.Units[sq.UID].Name), hexc(0xc0e0a0))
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
		// 2차: 야전 구호소 둘레에서 회복
		g.tacHospitalTick(sq, x, y, base != nil && bd <= tacBaseRadius, dt)
		// 기지 근처에서 싸우지 않을 때 회복
		if base != nil && bd <= tacBaseRadius && g.Time-sq.hurtT > 4 {
			for _, e := range sq.members {
				if e.Alive() && e.HP < e.St.HP {
					e.HP = math.Min(e.St.HP, e.HP+e.St.HP*tacBaseHeal*dt)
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
				g.msg(fmt.Sprintf("%s 분대 숙련도 상승: %s", GD.Units[sq.UID].Name, tacVetNames[sq.Rank]), hexc(0xf0d070))
				g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 0.8, Kind: 3})
			}
		}
	}
}

// tacVetStats: 숙련도 단계에 따른 능력치. s는 그 유닛의 기본 능력치이고, 같은 s와 단계에는 한 번만 계산한다.
func tacVetStats(e *Ent, s *Stats) *Stats {
	rank := clampi(int(e.Vet), 0, 3)
	if rank == 0 || s == nil {
		return s
	}
	var t *TacState
	if e.game != nil {
		t = e.game.Tac
	}
	if t != nil {
		if len(t.vet) > 4096 {
			t.vet = nil
		}
		if t.vet == nil {
			t.vet = map[*Stats]*[4]*Stats{}
		}
		if v := t.vet[s]; v != nil && v[rank] != nil {
			return v[rank]
		}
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
	if t != nil {
		if t.vet[s] == nil {
			t.vet[s] = &[4]*Stats{}
		}
		t.vet[s][rank] = &c
	}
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
	for _, e := range g.Kuli {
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
