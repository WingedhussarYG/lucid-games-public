package main

import "math"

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
	goliCartID = 9605
)

var variantOf = map[int]BKind{bFolwark: BMill, bSettlement: BMill, bDonjon: BTower, bFortChurch: BMonastery, bHarbor: BDock}

var uniqueBlds = map[int]bool{bFolwark: true, bSettlement: true, bDonjon: true, bFortChurch: true, bHarbor: true,
	bFeitoria: true, bCaravan: true, bKrepost: true, 1889: true, pastureDataID: true}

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
	if modRT != nil { // a user mod's building (m734_mods.go)
		if m := modBData(c, k, bdataStock(c, k)); m != nil {
			return m
		}
	}
	return bdataStock(c, k)
}

func bdataStock(c *CivData, k BKind) *BuildingData {
	if c != nil && c.SF != nil {
		return sfBdata(c.SF, k)
	}
	if id := civVariant(c, k); id != 0 {
		if d := GD.Blds[id]; d != nil {
			return d
		}
	}
	return k.Data()
}

func (p *Player) bdata(k BKind) *BuildingData {
	if p == nil {
		return k.Data()
	}
	return bdataFor(p.Civ, k)
}

func bldSize(c *CivData, k BKind) int {
	if civVariant(c, k) == bDonjon {
		return 2
	}
	return bdefs[k].Size
}

func bldPop(c *CivData, k BKind) int {
	if n, ok := modBldPop(c, k); ok {
		return n
	}
	if g8NoPopK(c, k) {
		return 0
	}
	switch civVariant(c, k) {
	case bFolwark:
		return 5
	case bSettlement:
		if c.Key == "Incas" {
			return 10
		}
		return 5
	}
	return bdefs[k].Pop
}

func variantName(c *CivData, k BKind) string {
	if c != nil && c.SF != nil {
		return sfBldName(c.SF, k)
	}
	if id := civVariant(c, k); id != 0 {
		switch id {
		case bFortChurch:
			return "요새화된 교회"
		}
		if d := GD.Blds[id]; d != nil {
			return d.Name
		}
	}
	return ""
}

func dropOKFor(c *CivData, k BKind, r ResKind) bool {
	if k == BMill && civVariant(c, k) == bSettlement {
		return true
	}
	return bdefs[k].Drop[r]
}

func techAt(c *CivData, tb, k BKind) bool {
	if tb == k {
		return true
	}
	if sfTechAtMerged(c, tb, k) {
		return true
	}
	if (tb == BLumber || tb == BMining) && k == BMill && civVariant(c, BMill) == bSettlement {
		return true
	}
	if (tb == BLumber || tb == BMining) && k == BTownCenter && c.HasUnit(goliCartID) {
		return true
	}
	return false
}

func lineAtB(c *CivData, l Line, k BKind) bool {
	if l.Bld == k {
		return true
	}
	if sfLegacyLineAt(c, l, k) {
		return true
	}
	switch {
	case k == BTower && civVariant(c, BTower) == bDonjon:
		return l.Key == "spear" || l.Key == "uu:SERJEANT"
	case k == BKrepost:
		return l.Key == "uu:KONNIK"
	case k == BMill && civVariant(c, BMill) == bSettlement && c.Key == "Mapuche":
		return l.Key == "spear" || l.Key == "skirm"
	}
	return false
}

func addUniques() {

	if u := GD.Units[36]; u != nil {
		u.Name = "사석포"
		u.Desc = "큰 돌·쇠 포탄을 쏘는 대포. 건물·공성 무기에 강하고, 사거리가 깁니다."
	}

	for id, d := range map[int]string{
		1738: "벵골의 고유 유닛. 근접 모드: 창으로 싸웁니다. '원거리 모드'로 바꾸면 활을 쏩니다(바꾸는 데 잠깐 걸림).",
		1740: "숙련 팔라 왕실 근위 전차. 근접 모드: 창으로 싸웁니다. '원거리 모드'로 바꾸면 활을 쏩니다.",
		1759: "벵골의 고유 유닛. 원거리 모드: 활을 쏩니다. '근접 모드'로 바꾸면 창으로 싸웁니다.",
		1761: "숙련 팔라 왕실 근위 전차. 원거리 모드: 활을 쏩니다. '근접 모드'로 바꾸면 창으로 싸웁니다.",
		1225: "불가리아의 고유 기병. 말이 쓰러지면 도보 차르 근위대로 다시 일어서 싸웁니다.",
		1227: "숙련 차르 기마 근위대. 말이 쓰러지면 숙련 도보 차르 근위대로 다시 일어서 싸웁니다.",
		1254: "불가리아의 고유 기병(변경 보루). 말이 쓰러지면 도보 차르 근위대로 다시 일어서 싸웁니다.",
		1255: "숙련 차르 기마 근위대(변경 보루). 말이 쓰러지면 숙련 도보 차르 근위대로 다시 일어서 싸웁니다.",
	} {
		if u := GD.Units[id]; u != nil {
			u.Desc = d
		}
	}

	if a := GD.Units[4]; a != nil {
		s := *a
		s.ID, s.Name, s.Int = singiID, "신기전 궁병", "SINGIJEON"
		s.Cat = "archer"
		s.HP, s.Atk, s.MA, s.PA, s.Rng, s.Reload, s.Spd, s.Acc, s.LOS = 40, 5, 0, 0, 5, 2.4, 1.2, 100, 7
		s.Cost = Cost{W: 50, G: 40}
		s.Attacks = [][2]int{{3, 5}}
		s.Armors = [][2]int{{4, 0}, {15, 0}, {3, 0}, {31, 0}}
		s.Desc = "조선의 고유 유닛. 화약을 단 로켓 화살(신기전)을 손으로 쏘는 날랜 보병. 화살은 반드시 맞고, 방어와 상관없이 3초 동안 불태웁니다(초당 2). 대청 특공대만큼 빠릅니다."
		e := s
		e.ID, e.Name, e.Int = singiEID, "정예 신기전 궁병", "ESINGIJEON"
		e.HP, e.Atk, e.MA, e.PA, e.Rng, e.Spd = 50, 6, 1, 1, 6, 1.25
		e.Attacks = [][2]int{{3, 6}}
		e.Armors = [][2]int{{4, 1}, {15, 0}, {3, 1}, {31, 0}}
		e.Desc = "정예 신기전 궁병. 더 멀리 쏘고, 3초 동안 초당 3의 화염 피해를 입힙니다."
		GD.Units[singiID], GD.Units[singiEID] = &s, &e
		if up := GD.Upgrades[829]; up != nil {
			c := *up
			GD.Upgrades[singiEID] = &c
		} else {
			GD.Upgrades[singiEID] = &UpgradeData{Cost: Cost{F: 900, G: 600}, Time: 60}
		}
	}
	if k := GD.CivByKey["Koreans"]; k != nil {
		delete(k.unitSet, 827)
		delete(k.unitSet, 829)
		k.unitSet[singiID], k.unitSet[singiEID] = true, true
		for i := range k.UU {
			if k.UU[i].ID == 827 {
				k.UU[i] = CivUU{ID: singiID, Elite: singiEID, Name: "신기전 궁병", Kind: "보병 궁사"}
			}
		}
		k.Units = nil
		for id := range k.unitSet {
			k.Units = append(k.Units, id)
		}
	}

	if d := GD.Blds[1808]; d != nil {
		GD.Units[goliCartID] = &UnitData{ID: goliCartID, Name: "짐수레", Int: "h_supply_cart", Cat: "other", HP: d.HP, MA: d.MA, PA: d.PA,
			Spd: 0.9, LOS: d.LOS, Reload: 2, Cost: d.Cost, Time: d.Time, Armors: append([][2]int(nil), d.Armors...),
			Desc: "아르메니아·조지아의 움직이는 하차 장소. 나무·금·석재를 받습니다(제재목·채광 캠프 대신). 제재목·채광 기술은 마을 회관에서 연구합니다."}
	}
	for _, key := range []string{"Armenians", "Georgians"} {
		if c := GD.CivByKey[key]; c != nil && c.bldSet[1808] {
			c.unitSet[goliCartID] = true
			c.Units = append(c.Units, goliCartID)
		}
	}
	genericLines = append(genericLines, Line{Key: "mulecart", Bld: BTownCenter, Tiers: [][]int{{goliCartID}}, Ages: []int{0}})

	for _, c := range GD.Civs {
		for id, k := range variantOf {
			if c.bldSet[id] {
				c.bldSet[bdefs[k].DataID] = true
			}
		}
	}

	if d := GD.Blds[bDonjon]; d != nil {
		d.Desc = "시칠리아의 고유 탑(감시탑 대신). 화살을 쏘고, 창병 계열과 사전트를 생산합니다. 주둔한 궁수·주민만큼 화살이 늘어납니다."
	}
	if d := GD.Blds[bFolwark]; d != nil {
		d.Desc = "폴란드의 제분소. 식량을 받고 농업 기술을 연구합니다. 둘레 8칸 안에 농장을 다 지으면 그 농장 식량의 10%를 곧바로 얻습니다. 인구 5."
	}
	if d := GD.Blds[bSettlement]; d != nil {
		d.Desc = "제분소·제재목 캠프·채광 캠프를 하나로 합친 건물. 모든 자원을 받고 세 건물의 기술을 연구합니다. 인구 5."
	}
	if d := GD.Blds[bFeitoria]; d != nil {
		d.Desc = "포르투갈의 교역소. 식량 1.6, 나무 1.0, 금 0.7, 석재 0.3을 매초 만들어 냅니다. 인구 20을 차지합니다."
	}
	if d := GD.Blds[bCaravan]; d != nil {
		d.Desc = "여행자 쉼터. 둘레 8칸 안의 교역 마차가 50% 빨라지고 체력을 회복합니다."
	}
	if d := GD.Blds[bKrepost]; d != nil {
		d.Desc = "불가리아의 작은 성. 화살을 쏘고 차르 기마 근위대를 생산합니다. 유닛 20을 주둔시킬 수 있습니다."
	}
}

func buildingTweaks(p *Player, k BKind, s *Stats) {
	switch civVariant(p.Civ, k) {
	case bDonjon:
		s.Atk, s.Rng, s.MinR, s.Reload = 5, 7, 1, 2
		s.Attacks[3] = 5
	case bHarbor:
		s.Atk = math.Max(s.Atk, 3)
	}
}

func shootsArrows(p *Player, b *Ent) bool {
	switch b.BK {
	case BTownCenter, BTower, BCastle, BBombard, BKrepost, BDefInf, BDefVeh, BDefAir:
		return true
	case BDock, BMonastery:
		return civVariant(p.Civ, b.BK) != 0
	}
	return false
}

func (g *Game) uniqueBuildingTick(b *Ent, p *Player, dt float64) {
	if !b.Built {
		return
	}
	switch b.BK {
	case BFeitoria:
		r := [4]float64{1.6, 1.0, 0.7, 0.3}
		for i := range r {
			p.Res[i] += r[i] * dt
			p.Gathered[i] += r[i] * dt
		}
	case BMill:
		if p.Civ.Key == "Muisca" && civVariant(p.Civ, BMill) == bSettlement {

			g.near(b.CX(), b.CY(), 6, func(o *Ent) bool {
				if o.T == EUnit && o.Owner == b.Owner && !o.Dead && o.HP < o.St.HP {
					o.HP = math.Min(o.St.HP, o.HP+dt*0.5)
				}
				return false
			})
		}
	case BCaravanserai:
		g.near(b.CX(), b.CY(), 8+1.5, func(o *Ent) bool {
			if o.T == EUnit && o.Owner == b.Owner && o.IsTrader() && o.HP < o.St.HP {
				o.HP = math.Min(o.St.HP, o.HP+dt*1.5)
			}
			return false
		})
	}
}

func (g *Game) caravanBoost(e *Ent) float64 {
	if !e.IsTrader() || e.IsShip() {
		return 1
	}
	for _, b := range g.specB {
		if b.BK == BCaravanserai && !b.Dead && b.Owner == e.Owner && math.Hypot(b.CX()-e.X, b.CY()-e.Y) <= 9.5 {
			return 1.5
		}
	}
	return 1
}

func (g *Game) folwarkBonus(f *Ent) {
	p := g.P[f.Owner]
	if f.BK != BFarm || civVariant(p.Civ, BMill) != bFolwark {
		return
	}
	for _, b := range g.Kuli {
		if b.T == EBuilding && b.BK == BMill && b.Built && !b.Dead && b.Owner == f.Owner && math.Hypot(b.CX()-f.CX(), b.CY()-f.CY()) <= 8.5 {
			bonus := f.FoodLeft * 0.1
			p.Res[RFood] += bonus
			p.Gathered[RFood] += bonus
			if f.Owner == g.Human {
				g.FX = append(g.FX, &FX{X: f.CX(), Y: f.CY(), Z: 0.5, Dur: 1.2, Kind: 2, Text: "+" + itoa(int(bonus)) + " 식량", Col: hexc(0xe0d070)})
			}
			return
		}
	}
}

const feitoriaPop = 20

func isGoliCart(e *Ent) bool { return e.T == EUnit && e.U != nil && e.U.Int == "h_supply_cart" }

func (g *Game) konnikDismount(e *Ent) {
	if e.T != EUnit || e.U == nil {
		return
	}
	foot := 0
	switch e.U.Int {
	case "h_tsars_horse_guard":
		foot = 1252
	case "Eh_tsars_horse_guard":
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

var sideUpgrade = map[int][2]int{1738: {1761, 1740}, 1252: {1227, 1253}}

var rathaPair = map[int]int{1738: 1759, 1759: 1738, 1740: 1761, 1761: 1740}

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
	e.Cool = 1.5
	if e.Ord == OAttack {
		e.Path = nil
	}
	return true
}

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

func (a *AI) goliCarts(g *Game, p *Player) []*Ent {
	var out []*Ent
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == p.ID && isGoliCart(e) && e.In == 0 {
			out = append(out, e)
		}
	}
	return out
}

func (a *AI) sendGoliCart(g *Game, p *Player, s *aiState, r *Ent) {
	if a.carts == nil {
		a.carts = map[int]NatKind{}
	}
	carts := a.goliCarts(g, p)
	for _, c := range carts {
		if math.Hypot(c.X-r.X, c.Y-r.Y) < 6 || c.Ord == OMove && math.Hypot(c.TgtX-r.X, c.TgtY-r.Y) < 6 {
			return
		}
	}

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
		if q.Unit == goliCartID {
			return
		}
	}
	g.CmdTrain(p, s.tc, goliCartID, false)
}

func (a *AI) parkCart(g *Game, c, r *Ent) {
	dx, dy := c.X-r.X, c.Y-r.Y
	d := math.Max(0.01, math.Hypot(dx, dy))
	x, y := r.X+dx/d*2.2, r.Y+dy/d*2.2
	g.CmdMove(c, x, y)
	c.TgtX, c.TgtY = r.X, r.Y
}

func (g *Game) churchWork(e *Ent) float64 {
	p := g.P[e.Owner]
	if p.Civ.Key != "Georgians" || civVariant(p.Civ, BMonastery) != bFortChurch {
		return 1
	}
	for _, b := range g.specB {
		if b.BK == BMonastery && !b.Dead && b.Owner == e.Owner && math.Hypot(b.CX()-e.X, b.CY()-e.Y) <= 9+1.5 {
			return 1.1
		}
	}
	return 1
}

func (g *Game) churchRelic(b *Ent) {
	if b.T != EBuilding || b.BK != BMonastery || b.Owner < 0 || !b.Built {
		return
	}
	p := g.P[b.Owner]
	if p.ChurchRelic || p.Civ.Key != "Armenians" || civVariant(p.Civ, BMonastery) != bFortChurch {
		return
	}
	p.ChurchRelic = true
	b.Garrison = append(b.Garrison, -1)
	if b.Owner == g.Human {
		g.msg("첫 요새화된 교회에 유물이 안치되었습니다.", hexc(0xf0d070))
	}
}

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
	return e.U.Int == "h_pala_royal_guard_chariot" || e.U.Int == "Eh_pala_royal_guard_chariot"
}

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
	for _, e := range g.Kuli {
		if e.Dead || e.T != EUnit || e.Owner != p.ID || e.In != 0 || e.U == nil {
			continue
		}
		if _, ok := rathaPair[e.U.ID]; !ok {
			continue
		}
		if last, ok := a.rathaT[e.ID]; ok && g.Time-last < 6 || e.Cool > 0.5 {
			continue
		}
		var t *Ent
		if e.Ord == OAttack || e.Ord == OAttackMove {
			t = g.E(e.Tgt)
		}
		if t == nil || !t.Alive() {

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
				g.switchRatha(e)
			}
			continue
		}
		if want := rathaWantMelee(t); want != isRathaMelee(e) {
			a.rathaT[e.ID] = g.Time
			g.switchRatha(e)
		}
	}
}
