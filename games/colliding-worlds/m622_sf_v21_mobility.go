package main

import (
	"fmt"
	"math"
)

type V21MobileBldState struct {
	Kind    BKind
	Faction string
	Proxy   bool
}
type v21MobileForm struct {
	Fac  string
	Kind BKind
	Age  int
	Fly  bool
}

var v21MobileForms = map[string]v21MobileForm{}

var v21LeonardBuildings = []BKind{BTownCenter, BBarracks, BStable, BSiege, BAirbase, BBlacksmith}
var v21AncientBuildings = []BKind{BTownCenter, BBarracks, BStable, BAirbase, BMarket, BTower, BDefInf, BDefVeh, BDefAir}

func v21MobileKey(fac string, k BKind, age int) string {
	return fmt.Sprintf("v21_mobile_%s_%d_%d", fac, k, clampi(age, 0, 3))
}
func init() {
	for _, fac := range []string{"leonard", "fva_nightwood"} {
		fac := fac
		sfAddUnits(fac, func(f *SFFaction) {
			kinds, fly := v21LeonardBuildings, true
			if fac == "fva_nightwood" {
				kinds, fly = v21AncientBuildings, false
			}
			for _, k := range kinds {
				for age := 0; age <= 3; age++ {
					k, age := k, age
					key := v21MobileKey(fac, k, age)
					ith17MorphOnly[key] = true
					v21MobileForms[key] = v21MobileForm{fac, k, age, fly}
					action, name, orig := "v21_root", "항목", ""
					desc := ""
					if fly {
						action, name, orig = "v21_land", "항목", ""
						desc = ""
					}
					f.U(SFUnit{Key: key, Name: fmt.Sprintf("%s (%s)", f.BldName[k], ternS(fly, "항목", "항목")), Desc: desc, Role: RWalker, Bld: NumBKinds, Age: age, H: 2.5, R: math.Max(.7, float64(bdefs[k].Size)*.3), Size: 1, Spd: .5, Fly: fly, Alt: ternF(fly, 1.8, 0), Src: "base", Note: "", Cost: &Cost{}, Time: 1, AA: 0,
						Abilities: []*SFAbility{{Key: action, Name: name, Desc: desc, Kind: AbCustom, Tgt: AtSelf, Cool: 1, Orig: orig, Col: f.Pal.Glow}},
						Tune: func(u *UnitData) {
							u.Cat = "other"
							u.Rng = .65
							if fly {
								u.Atk = 0
								u.Attacks = nil
							}
						},
					})
				}
			}
		})
	}
	for _, key := range []string{"v21_land", "v21_root"} {
		sfAbCustom[key] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool { return g.v21Land(e) }
		sfAbCustomAI[key] = func(ai *AI, g *Game, p *Player, e *Ent, a *SFAbility) bool {
			return e.Ord == OIdle && !e.Moving && g.CmdAbility(e, a.Key, e.X, e.Y, nil)
		}
	}
	for _, key := range []string{"sofi_basedeploy", "poza_basedeploy", "kabu_deploy", "cwv_deploy_loru"} {
		sfAbCustom[key] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
			s := bldSize(g.P[e.Owner].Civ, BTownCenter)
			return g.v21DeployLORU(e, int(math.Round(e.X-float64(s)/2)), int(math.Round(e.Y-float64(s)/2)), true)
		}
	}
}
func v21IsMobileProxy(e *Ent) bool {
	return e != nil && e.T == EUnit && e.MobileBld != nil && e.MobileBld.Proxy
}
func v21MobileStats(p *Player, e *Ent) *Stats {
	if e.U == nil {
		return nil
	}
	form, ok := v21MobileForms[ith17Key(e)]
	if !ok {
		return nil
	}
	s := buildingStats(p, form.Kind)
	s.Spd = .55
	s.Rng = .65
	s.MinR = 0
	s.Atk = 18
	s.Reload = 2.5
	s.Attacks = map[int]float64{clsMelee: 18}
	s.Armors = map[int]float64{clsMelee: s.MA, clsPierce: s.PA, clsBld2: 0}
	if form.Fly {
		s.Atk = 0
		s.Rng = 0
		s.Attacks = map[int]float64{}
		s.Armors[clsAir] = 0
		s.Spd = .45
		if f := sfByKey["kabilavanguard"]; f != nil {
			if su := f.byKey["kvg_nabofez"]; su != nil && su.U != nil {
				s.Spd = su.U.Spd
			}
		}
	}
	return s
}
func v21BuildingMoves(p *Player, k BKind) bool {
	if p == nil || p.Civ.SF == nil {
		return false
	}
	kinds := v21LeonardBuildings
	switch p.Civ.SF.Key {
	case "leonard":
	case "fva_nightwood":
		kinds = v21AncientBuildings
	default:
		return false
	}
	for _, v := range kinds {
		if v == k {
			return true
		}
	}
	return false
}
func (g *Game) v21MobileAge(e *Ent) {
	if !v21IsMobileProxy(e) {
		return
	}
	f := sfByKey[e.MobileBld.Faction]
	if f == nil {
		return
	}
	if u := GD.Units[f.ID(v21MobileKey(f.Key, e.MobileBld.Kind, e.Age))]; u != nil {
		e.U = u
	}
}
func v21Stop(e *Ent) {
	e.Ord, e.Tgt = OIdle, 0
	e.Path = nil
	e.PathI = 0
	e.Moving = false
	e.Stand = false
	e.AutoTgt = false
	e.FormSpd = 0
	if e.Ab != nil {
		e.Ab.PKey = ""
		e.Ab.PTgt = 0
	}
}
func (g *Game) v21Mobilize(e *Ent) bool {
	if e == nil || !e.Alive() || e.T != EBuilding || !e.Built || e.StunT > g.Time {
		return false
	}
	p := g.P[e.Owner]
	if !v21BuildingMoves(p, e.BK) {
		return false
	}
	f := p.Civ.SF
	u := GD.Units[f.ID(v21MobileKey(f.Key, e.BK, e.Age))]
	if u == nil {
		return false
	}
	hp, shield := e.HP/math.Max(1, e.St.HP), e.Shield
	x, y := e.CX(), e.CY()
	g.occupy(e, false)
	e.MobileBld = &V21MobileBldState{e.BK, f.Key, true}
	e.T, e.U, e.X, e.Y = EUnit, u, x, y
	v21Stop(e)
	e.St = entStats(p, e)
	e.HP = math.Max(1, e.St.HP*math.Min(1, hp))
	e.Shield = math.Min(shield, e.St.Shield)
	g.dirty = true
	g.rebuildGrid()
	g.updatePop()
	return true
}

func (g *Game) v21LandingSite(e *Ent, k BKind, x, y int) bool {
	p := g.P[e.Owner]
	if !g.CanPlace(p, k, x, y) {
		return false
	}
	s := float64(bldSize(p.Civ, k))
	for _, o := range g.Kuli {
		if o == e || !o.Alive() || o.T != EUnit || o.In != 0 || o.Flies() {
			continue
		}
		r := .2
		if o.U != nil {
			r = math.Min(.7, o.U.Radius)
		}
		if o.X+r > float64(x) && o.X-r < float64(x)+s && o.Y+r > float64(y) && o.Y-r < float64(y)+s {
			return false
		}
	}
	return true
}
func (g *Game) v21NearLanding(e *Ent, k BKind, x, y, radius int) (int, int, bool) {
	for r := 0; r <= radius; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if max(abs(dx), abs(dy)) != r {
					continue
				}
				if g.v21LandingSite(e, k, x+dx, y+dy) {
					return x + dx, y + dy, true
				}
			}
		}
	}
	return x, y, false
}
func (g *Game) v21Land(e *Ent) bool {
	if !v21IsMobileProxy(e) || !e.Alive() || e.StunT > g.Time {
		return false
	}
	p := g.P[e.Owner]
	k := e.MobileBld.Kind
	s := bldSize(p.Civ, k)
	x, y, ok := g.v21NearLanding(e, k, int(math.Round(e.X-float64(s)/2)), int(math.Round(e.Y-float64(s)/2)), 1)
	if !ok {
		if e.Owner == g.Human {
			g.msg("건물을 설치할 빈 땅이 필요합니다.", hexc(0xff9070))
		}
		return false
	}
	hp, shield := e.HP/math.Max(1, e.St.HP), e.Shield
	e.T, e.U, e.BK, e.X, e.Y = EBuilding, nil, k, float64(x), float64(y)
	e.Size, e.FW, e.FH = s, s, s
	e.MobileBld = nil
	v21Stop(e)
	e.St = buildingStats(p, k)
	e.HP = math.Max(1, e.St.HP*math.Min(1, hp))
	e.Shield = math.Min(shield, e.St.Shield)
	e.Built, e.Progress = true, 1
	g.occupy(e, true)
	g.dirty = true
	g.rebuildGrid()
	g.updatePop()
	return true
}
func v21LORUKey(p *Player) string {
	if p == nil || p.Civ.SF == nil {
		return ""
	}
	switch p.Civ.SF.Key {
	case "iloin":
		return "iloin_loru"
	case "ibrebel":
		return "ibrebel_loru"
	case "kabilareap":
		return "khv_droneship"
	case "cw_allies":
		return "sofi_loru"
	case "cw_soviets":
		return "poza_loru"
	case "cw_panasia":
		return "kabu_loru"
	case "cw_vampires":
		return "cwv_loru"
	}
	return ""
}
func (g *Game) v21TransferBuilding(from, to *Ent) {
	to.BQueue, from.BQueue = from.BQueue, nil
	to.Inside, from.Inside = from.Inside, nil
	to.Garrison, from.Garrison = from.Garrison, nil
	to.Rally, to.RX, to.RY = from.Rally, from.RX, from.RY
	to.Age, to.Sel = from.Age, from.Sel
	for _, id := range to.Inside {
		if o := g.E(id); o != nil {
			o.In = to.ID
		}
	}
	to.Ab, to.StunT, to.BuffT, to.BuffMul = from.Ab, from.StunT, from.BuffT, from.BuffMul
	to.BurnT, to.BurnDPS, to.BurnBy = from.BurnT, from.BurnDPS, from.BurnBy
}
func (g *Game) v21PackLORU(b *Ent) bool {
	if b == nil || !b.Alive() || b.T != EBuilding || b.BK != BTownCenter || !b.Built || b.StunT > g.Time {
		return false
	}
	p := g.P[b.Owner]
	key := v21LORUKey(p)
	if key == "" {
		return false
	}
	uid := p.Civ.SF.ID(key)
	if uid == 0 {
		return false
	}
	hp := b.HP / math.Max(1, b.St.HP)
	e := g.SpawnUnit(b.Owner, uid, b.CX(), b.CY())
	if e == nil {
		return false
	}
	e.MobileBld = &V21MobileBldState{BTownCenter, p.Civ.SF.Key, false}
	g.v21TransferBuilding(b, e)
	e.HP = math.Max(1, e.St.HP*math.Min(1, hp))
	e.Shield = math.Min(b.Shield, e.St.Shield)
	g.removeQuiet(b)
	g.dirty = true
	g.rebuildGrid()
	g.updatePop()
	return true
}
func (g *Game) v21DeployLORU(e *Ent, x, y int, near bool) bool {
	if e == nil || !e.Alive() || e.T != EUnit || e.StunT > g.Time {
		return false
	}
	p := g.P[e.Owner]
	key := v21LORUKey(p)
	if key == "" || ith17Key(e) != key {
		return false
	}
	r := 0
	if near {
		r = 3
	}
	x, y, ok := g.v21NearLanding(e, BTownCenter, x, y, r)
	if !ok {
		if e.Owner == g.Human {
			g.msg("여기에는 건설소를 펼칠 자리가 없습니다.", hexc(0xff9070))
		}
		return false
	}
	hp := e.HP / math.Max(1, e.St.HP)
	b := g.PlaceBuilding(e.Owner, BTownCenter, x, y, true)
	if b == nil {
		return false
	}
	g.v21TransferBuilding(e, b)
	if e.MobileBld == nil {
		b.Age = p.Age
	}
	b.HP = math.Max(1, b.St.HP*math.Min(1, hp))
	b.Shield = math.Min(e.Shield, b.St.Shield)
	g.removeQuiet(e)
	g.dirty = true
	g.rebuildGrid()
	g.updatePop()
	return true
}
func (g *Game) v21MobileLost(e *Ent) {
	if e.T != EUnit || e.MobileBld == nil || e.Owner < 0 {
		return
	}
	p := g.P[e.Owner]
	for _, q := range e.BQueue {
		if q.Unit != 0 || q.Tech != 0 {
			p.Refund(q.Cost)
		}
		if q.Tech != 0 {
			delete(p.Busy, q.Tech)
		}
	}
	e.BQueue = nil
	for range e.Garrison {
		x, y, ok := g.Map.FreeNear(int(e.X), int(e.Y), false)
		if ok {
			g.AddNature(NRelic, x, y, 0)
		}
	}
	e.Garrison = nil
}
func (h *HUD) v21BuildingCommands(b *Ent, add func(Cmd)) {
	g := h.g
	p := g.P[b.Owner]
	if v21BuildingMoves(p, b.BK) {
		name, desc := "건물 이동", "건물을 걸어 다니는 형태로 바꿔 다른 곳으로 옮깁니다."
		if p.Civ.SF.Key == "fva_nightwood" {
			name = "뿌리 걷기"
			desc = "뿌리를 걷어 올려 건물을 걸어 다니는 형태로 바꿉니다."
		}
		add(Cmd{Name: name, Label: name, Desc: desc, OK: b.StunT <= g.Time, Pos: -1, Top: true, Do: func() {
			for _, e := range h.ownSel() {
				g.v21Mobilize(e)
			}
		}})
	} else if b.BK == BTownCenter && v21LORUKey(p) != "" {
		add(Cmd{Name: "본부 접기", Label: "본부 접기", Desc: "본부를 이동 형태로 접어 다른 곳에 다시 펼칠 수 있게 합니다.", OK: b.StunT <= g.Time, Pos: -1, Top: true, Do: func() {
			for _, e := range h.ownSel() {
				g.v21PackLORU(e)
			}
		}})
	}
}
