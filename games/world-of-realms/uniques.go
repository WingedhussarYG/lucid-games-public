package main

import "math"

// 역사 문명별 전용 병종, 건물 및 생산 기능
//
// 고유 건물
//   일반 건물을 대신하는 것(같은 종류로 다루되 능력치·이름·모습·기능이 다르다):
//     장원 농가(폴란드, 방앗간 대신), 정착지(잉카·마푸체·무이스카·투피, 방앗간·제재목·채굴장 대신),
//     주탑(시칠리아, 망루 대신 — 창병 계열·사전트 생산), 성벽 교회(아르메니아·조지아, 수도원 대신 — 화살),
//     항구(말레이, 선착장 대신 — 화살)
//   따로 짓는 것: 해외 상관(포르투갈), 대상 숙소(힌두스탄·페르시아), 변경 보루(불가리아)
//   이동하는 하차 장소: 짐수레(아르메니아·조지아, 제재목·채굴장 대신 — 유닛)
//   목장(요나라)은 pasture.go
//
// 고유 유닛
//   신기전 궁병(조선): 전투 마차 대신. 로켓 화살은 100% 명중하고 방어와 상관없이 3초 동안 불태운다. 빠른 보병.
//   라타 전차(벵골): 근접·원거리 모드 전환
//   콘니크(불가리아): 말이 쓰러지면 도보 콘니크로 다시 일어선다
//   사석포(사석포 이름 변경)

const (
	bFolwark    = 1734
	bSettlement = 2556
	bDonjon     = 1665
	bFortChurch = 1806
	bHarbor     = 1189
	bFeitoria   = 1021
	bCaravan    = 1754
	bKrepost    = 1251

	singiID    = 9601
	singiEID   = 9602
	muleCartID = 9605
)

// 일반 건물을 대신하는 고유 건물 → 대신하는 종류
var variantOf = map[int]BKind{bFolwark: BMill, bSettlement: BMill, bDonjon: BTower, bFortChurch: BMonastery, bHarbor: BDock}

// 다른 문명이 '모든 기술'로도 얻지 못하는 고유 건물
var uniqueBlds = map[int]bool{bFolwark: true, bSettlement: true, bDonjon: true, bFortChurch: true, bHarbor: true,
	bFeitoria: true, bCaravan: true, bKrepost: true, 1889: true, pastureDataID: true}

// civVariant: 이 문명에서 종류 k를 대신하는 고유 건물 ID(없으면 0)
func civVariant(c *CivData, k BKind) int {
	if c == nil {
		return 0
	}
	for _, id := range []int{bFolwark, bSettlement, bDonjon, bFortChurch, bHarbor} {
		if variantOf[id] == k && c.bldSet[id] {
			return id
		}
	}
	return 0
}

func bdataFor(c *CivData, k BKind) *BuildingData {
	d := k.Data()
	if id := civVariant(c, k); id != 0 {
		if v := GD.Blds[id]; v != nil {
			d = v
		}
	}
	if m := modBData(c, k, d); m != nil {
		return m
	}
	return d
}

func (p *Player) bdata(k BKind) *BuildingData {
	if p == nil {
		return k.Data()
	}
	return bdataFor(p.Civ, k)
}

// bldSize: 문명별 차지 칸(주탑은 2칸)
func bldSize(c *CivData, k BKind) int {
	if civVariant(c, k) == bDonjon {
		return 2
	}
	return bdefs[k].Size
}

// bldPop: 건물이 주는 인구
func bldPop(c *CivData, k BKind) int {
	if n, ok := modBldPop(c, k); ok {
		return n
	}
	switch civVariant(c, k) {
	case bFolwark:
		return 5
	case bSettlement:
		return 5
	}
	return bdefs[k].Pop
}

// variantName: 문명 고유 건물 이름(없으면 "")
func variantName(c *CivData, k BKind) string {
	if id := civVariant(c, k); id != 0 {
		switch id {
		case bFortChurch:
			return "성벽 교회"
		}
		if d := GD.Blds[id]; d != nil {
			return d.Name
		}
	}
	return ""
}

// dropOKFor: 이 문명의 이 건물에 자원 r을 내릴 수 있는가(정착지는 모든 자원)
func dropOKFor(c *CivData, k BKind, r ResKind) bool {
	if k == BMill && civVariant(c, k) == bSettlement {
		return true
	}
	return bdefs[k].Drop[r]
}

// techAt: 이 문명에서 기술(본래 건물 tb)을 건물 k에서 연구할 수 있는가
func techAt(c *CivData, tb, k BKind) bool {
	if tb == k {
		return true
	}
	if (tb == BLumber || tb == BMining) && k == BMill && civVariant(c, BMill) == bSettlement {
		return true // 정착지: 제재목·채광 기술도
	}
	if (tb == BLumber || tb == BMining) && k == BTownCenter && c.HasUnit(muleCartID) {
		return true // 짐수레 문명: 중심 회당에서
	}
	return false
}

// lineAt: 계열 l을 건물 k에서 생산할 수 있는가
func lineAtB(c *CivData, l Line, k BKind) bool {
	_, ok := productionAge551(c, l, 0, k)
	return ok
}

func addUniques() {
	// 사석포
	if u := GD.Units[36]; u != nil {
		u.Name = "사석포"
		u.Desc = "큰 돌·쇠 포탄을 쏘는 대포. 건물·공성 무기에 강하고, 사거리가 깁니다."
	}
	// 라타·콘니크 설명
	for id, d := range map[int]string{
		1738: "벵골의 고유 유닛. 근접 모드: 창으로 싸웁니다. '원거리 모드'로 바꾸면 활을 쏩니다(바꾸는 데 잠깐 걸림).",
		1740: "숙련 팔라 왕실 근위 전차. 근접 모드: 창으로 싸웁니다. '원거리 모드'로 바꾸면 활을 쏩니다.",
		1759: "벵골의 고유 유닛. 원거리 모드: 활을 쏩니다. '근접 모드'로 바꾸면 창으로 싸웁니다.",
		1761: "숙련 팔라 왕실 근위 전차. 원거리 모드: 활을 쏩니다. '근접 모드'로 바꾸면 창으로 싸웁니다.",
		1225: "불가리아의 고유 기병. 말이 쓰러지면 도보 콘니크로 다시 일어서 싸웁니다.",
		1227: "숙련 콘니크. 말이 쓰러지면 숙련 도보 콘니크로 다시 일어서 싸웁니다.",
		1254: "불가리아의 고유 기병(변경 보루). 말이 쓰러지면 도보 콘니크로 다시 일어서 싸웁니다.",
		1255: "숙련 콘니크(변경 보루). 말이 쓰러지면 숙련 도보 콘니크로 다시 일어서 싸웁니다.",
	} {
		if u := GD.Units[id]; u != nil {
			u.Desc = d
		}
	}
	// 신기전 궁병
	if a := GD.Units[4]; a != nil {
		s := *a
		s.ID, s.Name, s.Int = singiID, "신기전 궁병", "SINGIJEON"
		s.Cat = "archer"
		s.HP, s.Atk, s.MA, s.PA, s.Rng, s.Reload, s.Spd, s.Acc, s.LOS = 40, 5, 0, 0, 5, 2.4, 1.2, 100, 7
		s.Cost = Cost{W: 50, G: 40}
		s.Attacks = [][2]int{{3, 5}}
		s.Armors = [][2]int{{4, 0}, {15, 0}, {3, 0}, {31, 0}}
		s.Desc = "조선의 고유 유닛. 화약을 단 로켓 화살(신기전)을 손으로 쏘는 날랜 보병. 화살은 원거리 방어를 적용하며, 명중 후 화염만 방어와 상관없이 3초 동안 지속됩니다(초당 2). 갈로글러만큼 빠릅니다."
		e := s
		e.ID, e.Name, e.Int = singiEID, "숙련 신기전 궁병", "ESINGIJEON"
		e.HP, e.Atk, e.MA, e.PA, e.Rng, e.Spd = 50, 6, 1, 1, 6, 1.25
		e.Attacks = [][2]int{{3, 6}}
		e.Armors = [][2]int{{4, 1}, {15, 0}, {3, 1}, {31, 0}}
		e.Desc = "숙련 신기전 궁병. 더 멀리 쏘고, 3초 동안 초당 3의 화염 피해를 입힙니다."
		GD.Units[singiID], GD.Units[singiEID] = &s, &e
		if up := GD.Upgrades[829]; up != nil {
			c := *up
			GD.Upgrades[singiEID] = &c
		} else {
			GD.Upgrades[singiEID] = &UpgradeData{Cost: Cost{F: 900, G: 600}, Time: 60}
		}
	}
	if k := GD.CivByKey["haedong"]; k != nil {
		delete(k.unitSet, 827)
		delete(k.unitSet, 829)
		k.unitSet[singiID], k.unitSet[singiEID] = true, true
		for i := range k.UU {
			if k.UU[i].ID == 827 {
				k.UU[i] = CivUU{ID: singiID, Elite: singiEID, Name: "신기전 궁병", Kind: "보병 궁병"}
			}
		}
		k.Units = nil
		for id := range k.unitSet {
			k.Units = append(k.Units, id)
		}
	}
	// 짐수레(아르메니아·조지아): 움직이는 하차 장소
	if d := GD.Blds[1808]; d != nil {
		GD.Units[muleCartID] = &UnitData{ID: muleCartID, Name: "짐수레", Int: "MULECART", Cat: "other", HP: d.HP, MA: d.MA, PA: d.PA,
			Spd: 0.9, LOS: d.LOS, Reload: 2, Cost: d.Cost, Time: d.Time, Armors: append([][2]int(nil), d.Armors...),
			Desc: "아르메니아·조지아의 움직이는 하차 장소. 나무·금·석재를 받습니다(제재목·채굴장 대신). 제재목·채광 기술은 중심 회당에서 연구합니다."}
	}
	for _, key := range []string{"armenia", "georgia"} {
		if c := GD.CivByKey[key]; c != nil && c.bldSet[1808] {
			c.unitSet[muleCartID] = true
			c.Units = append(c.Units, muleCartID)
		}
	}
	genericLines = append(genericLines, Line{Key: "mulecart", Bld: BTownCenter, Tiers: [][]int{{muleCartID}}, Ages: []int{0}})
	// 대신하는 일반 건물 자리를 연다(폴란드 방앗간=장원 농가 등)
	for _, c := range GD.Civs {
		for id, k := range variantOf {
			if c.bldSet[id] {
				c.bldSet[bdefs[k].DataID] = true
			}
		}
	}
	// 건물 설명 보강
	if d := GD.Blds[bDonjon]; d != nil {
		d.Desc = "망루 대신 짓는 2칸 주탑. 화살을 쏘고, 창병 계열과 사전트를 생산합니다. 주둔한 궁수·주민만큼 화살이 늘어납니다."
	}
	if d := GD.Blds[bFolwark]; d != nil {
		d.Desc = "방앗간 대신 짓는 농가. 식량을 받고 농업 기술을 연구합니다. 둘레 8칸 안에 다 지은 경작지는 식량량이 15% 많습니다. 인구 5."
	}
	if d := GD.Blds[bSettlement]; d != nil {
		d.Desc = "방앗간·벌목장·채굴장을 하나로 합친 건물. 모든 자원을 받고 세 건물의 기술을 연구합니다. 인구 5."
	}
	if d := GD.Blds[bFeitoria]; d != nil {
		d.Desc = "바다 건너 세운 교역 거점. 식량 1.0, 나무 0.8, 금 1.2를 매초 만들어 냅니다. 인구 15를 차지합니다."
	}
	if d := GD.Blds[bCaravan]; d != nil {
		d.Desc = "대상 숙소. 둘레 8칸 안의 상단 수레가 30% 빨라집니다."
	}
	if d := GD.Blds[bKrepost]; d != nil {
		d.Desc = "변경에 세우는 작은 성. 화살을 쏘고 콘니크를 생산합니다. 유닛 20을 주둔시킬 수 있습니다."
	}
}

// ---- 효과 ----

// buildingTweaks: 고유 건물 능력치 보정(buildingStats에서)
func buildingTweaks(p *Player, k BKind, s *Stats) {
	switch civVariant(p.Civ, k) {
	case bDonjon:
		s.Atk, s.Rng, s.MinR, s.Reload = 5, 7, 1, 2
		s.Attacks[3] = 5
		if p.Age == 0 {
			s.Atk, s.Attacks[3] = 0, 0
		}
	case bHarbor:
		s.Atk = math.Max(s.Atk, 3)
	}
}

// shootsArrows: 화살을 쏘는 건물인가
func shootsArrows(p *Player, b *Ent) bool {
	if b.TacRole == tacRoleHQ {
		return true
	}
	switch b.BK {
	case BTownCenter, BTower, BCastle, BBombard, BKrepost:
		return true
	case BDock, BMonastery:
		return civVariant(p.Civ, b.BK) != 0
	}
	return false
}

// uniqueBuildingTick: 해외 상관 생산
func (g *Game) uniqueBuildingTick(b *Ent, p *Player, dt float64) {
	if !b.Built {
		return
	}
	switch b.BK {
	case BFeitoria:
		r := [4]float64{1.0, 0.8, 1.2, 0}
		for i := range r {
			p.Res[i] += r[i] * dt
			p.Gathered[i] += r[i] * dt
		}
	}
}

// caravanBoost: 대상 숙소 둘레의 상단 수레 속도
func (g *Game) caravanBoost(e *Ent) float64 {
	if !e.IsTrader() || e.IsShip() {
		return 1
	}
	for _, b := range g.specB {
		if b.BK == BCaravanserai && !b.Dead && b.Owner == e.Owner && math.Hypot(b.CX()-e.X, b.CY()-e.Y) <= 9.5 {
			return 1.3
		}
	}
	return 1
}

// folwarkBonus: 장원 농가 둘레 8칸 안에 다 지은 경작지는 식량량이 15% 많다
func (g *Game) folwarkBonus(f *Ent) {
	p := g.P[f.Owner]
	if f.BK != BFarm || civVariant(p.Civ, BMill) != bFolwark {
		return
	}
	for _, b := range g.Ents {
		if b.T == EBuilding && b.BK == BMill && b.Built && !b.Dead && b.Owner == f.Owner && math.Hypot(b.CX()-f.CX(), b.CY()-f.CY()) <= 8.5 {
			bonus := f.FoodLeft * 0.15
			f.FoodLeft += bonus
			if f.Owner == g.Human {
				g.FX = append(g.FX, &FX{X: f.CX(), Y: f.CY(), Z: 0.5, Dur: 1.2, Kind: 2, Text: Tf("+%d 식량", int(bonus)), Col: hexc(0xe0d070)})
			}
			return
		}
	}
}

// feitoriaPop: 해외 상관이 차지하는 인구
const feitoriaPop = 15

// ---- 유닛 ----

// muleCartDrop: 이 유닛이 하차 장소인가(짐수레: 나무·금·석재·식량)
func isMuleCart(e *Ent) bool { return e.T == EUnit && e.U != nil && e.U.Int == "MULECART" }

// konnikDismount: 기마 콘니크가 쓰러지면 도보 콘니크로 일어선다
func (g *Game) konnikDismount(e *Ent) {
	if e.T != EUnit || e.U == nil {
		return
	}
	foot := 0
	switch e.U.Int {
	case "tsars_horse_guard":
		foot = 1252
	case "tsars_horse_guard_v":
		foot = 1253
	}
	if foot == 0 || GD.Units[foot] == nil {
		return
	}
	n := g.SpawnUnit(e.Owner, foot, e.X, e.Y)
	if n == nil {
		return
	}
	n.Dir = e.Dir
	n.Label = e.Label
	if e.Ord == OAttack {
		if t := g.E(e.Tgt); t != nil && t.Alive() {
			n.Ord, n.Tgt = OAttack, t.ID
		}
	}
	g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.6, Kind: 3})
}

// sideUpgrade: 정예 업그레이드(키 유닛 → [업그레이드 유닛, 바뀔 유닛]) — 계열 밖의 다른 모드
var sideUpgrade = map[int][2]int{1738: {1761, 1740}, 1252: {1227, 1253}}

// rathaPair: 라타 전차의 다른 모드
var rathaPair = map[int]int{1738: 1759, 1759: 1738, 1740: 1761, 1761: 1740}

// switchRatha: 라타 전차 모드를 바꾼다(체력 비율 유지)
func (g *Game) switchRatha(e *Ent) bool {
	to, ok := rathaPair[e.U.ID]
	if !ok || GD.Units[to] == nil {
		return false
	}
	p := g.P[e.Owner]
	ratio := e.HP / math.Max(1, e.St.HP)
	e.U = GD.Units[to]
	e.St = entStats(p, e)
	e.HP = math.Max(1, e.St.HP*ratio)
	e.Cool = 1.5 // 바꾸는 동안 잠깐 쉰다
	if e.Ord == OAttack {
		e.Path = nil
	}
	return true
}

// ---- 화염(신기전) ----

// burnStats: 신기전 궁병의 화염 피해(초당, 지속 시간)
func burnOf(u *UnitData) (float64, float64) {
	if u == nil {
		return 0, 0
	}
	switch u.Int {
	case "SINGIJEON":
		return 2, 3
	case "ESINGIJEON":
		return 3, 3
	}
	return 0, 0
}

// ignite: 맞은 대상에 불을 붙인다(화살을 쏜 유닛이 죽은 뒤에도)
func (g *Game) ignite(t *Ent, owner int, dps, dur float64) {
	if t == nil || t.T == ENature || dps <= 0 || t.Dead {
		return
	}
	if dps >= t.BurnDPS || t.BurnT <= 0 {
		t.BurnDPS = dps
	}
	t.BurnT = dur
	t.BurnBy = owner
}

// burnTick: 방어와 상관없이 불 피해를 준다
func (g *Game) burnTick(e *Ent, dt float64) {
	if e.BurnT <= 0 {
		return
	}
	step := math.Min(dt, e.BurnT)
	e.BurnT -= dt
	if e.Owner >= 0 && g.P[e.Owner].Eco.Invincible {
		return
	}
	e.HP -= e.BurnDPS * step
	if e.HP <= 0 && !e.Dead {
		g.kill(e, e.BurnBy)
	}
	if e.BurnT <= 0 {
		e.BurnDPS = 0
	}
}

// ---- 컴퓨터: 짐수레 ----

func (a *AI) muleCarts(g *Game, p *Player) []*Ent {
	var out []*Ent
	for _, e := range g.Ents {
		if !e.Dead && e.Owner == p.ID && isMuleCart(e) && e.In == 0 {
			out = append(out, e)
		}
	}
	return out
}

// sendMuleCart: 자원 r 옆으로 짐수레를 보낸다(쉬는 수레가 없으면 중심 회당에서 만든다)
func (a *AI) sendMuleCart(g *Game, p *Player, s *aiState, r *Ent) {
	if a.carts == nil {
		a.carts = map[int]NatKind{}
	}
	carts := a.muleCarts(g, p)
	for _, c := range carts {
		if math.Hypot(c.X-r.X, c.Y-r.Y) < 6 || c.Ord == OMove && math.Hypot(c.TgtX-r.X, c.TgtY-r.Y) < 6 {
			return // 이미 있거나 가는 중
		}
	}
	// 맡은 자원이 없거나, 같은 자원을 맡았는데 둘레가 바닥난 수레를 옮긴다
	for _, c := range carts {
		if c.Ord == OMove {
			continue
		}
		k, ok := a.carts[c.ID]
		if !ok || k == r.NK && g.nearestRes(c.X, c.Y, []NatKind{r.NK}, 8, 0) == nil {
			a.carts[c.ID] = r.NK
			a.parkCart(g, c, r)
			return
		}
	}
	if len(carts) >= 8 || s.tc == nil || !s.tc.Built {
		return
	}
	for _, q := range s.tc.BQueue {
		if q.Unit == muleCartID {
			return
		}
	}
	g.CmdTrain(p, s.tc, muleCartID, false)
}

func (a *AI) parkCart(g *Game, c, r *Ent) {
	dx, dy := c.X-r.X, c.Y-r.Y
	d := math.Max(0.01, math.Hypot(dx, dy))
	x, y := r.X+dx/d*2.2, r.Y+dy/d*2.2
	g.CmdMove(c, x, y)
	c.TgtX, c.TgtY = r.X, r.Y
}

// ---- 컴퓨터: 라타 전차 모드 ----

// rathaWantMelee: 이 상대에게는 근접 모드가 낫다(건물·공성 무기·궁수·총병·성직자는 달려들어 벤다)
func rathaWantMelee(t *Ent) bool {
	if t == nil {
		return false
	}
	if t.T == EBuilding {
		return true
	}
	if t.T != EUnit || t.U == nil {
		return false
	}
	switch t.U.Cat {
	case "archer", "gunner", "siege", "monk", "horsearcher":
		return true
	}
	return false
}

func isRathaMelee(e *Ent) bool {
	return e.U.Int == "pala_royal_guard_chariot" || e.U.Int == "pala_royal_guard_chariot_v"
}

// rathaMicro: 컴퓨터는 라타 전차의 모드를 상대에 맞춰 바꾼다
func (a *AI) rathaMicro(g *Game, p *Player) {
	if a.rathaT == nil {
		a.rathaT = map[int]float64{}
	}
	if len(a.rathaT) > 200 {
		for id := range a.rathaT {
			if e := g.byID[id]; e == nil || e.Dead {
				delete(a.rathaT, id)
			}
		}
	}
	for _, e := range g.Ents {
		if e.Dead || e.T != EUnit || e.Owner != p.ID || e.In != 0 || e.U == nil {
			continue
		}
		if _, ok := rathaPair[e.U.ID]; !ok {
			continue
		}
		if last, ok := a.rathaT[e.ID]; ok && g.Time-last < 6 || e.Cool > 0.5 {
			continue // 너무 자주 바꾸지 않는다
		}
		var t *Ent
		if e.Ord == OAttack || e.Ord == OAttackMove {
			t = g.E(e.Tgt)
		}
		if t == nil || !t.Alive() {
			// 가까운 적 유닛
			bd := 8.0
			g.near(e.X, e.Y, bd, func(o *Ent) bool {
				if o.T == EUnit && o.Alive() && p.Enemy(o.Owner) {
					if d := math.Hypot(o.X-e.X, o.Y-e.Y); d < bd {
						t, bd = o, d
					}
				}
				return false
			})
		}
		if t == nil {
			if isRathaMelee(e) && e.Ord != OAttack {
				a.rathaT[e.ID] = g.Time
				g.switchRatha(e) // 싸움이 끝나면 원거리 모드로 돌아간다
			}
			continue
		}
		if want := rathaWantMelee(t); want != isRathaMelee(e) {
			a.rathaT[e.ID] = g.Time
			g.switchRatha(e)
		}
	}
}
