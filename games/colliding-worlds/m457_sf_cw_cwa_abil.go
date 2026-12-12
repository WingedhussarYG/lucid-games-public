package main

import (
	"fmt"
	"math"
	"sort"
)

var (
	sofiColDapina = hexc(0x70c8ff)
	sofiColCryo   = hexc(0xb0f0ff)
	sofiColGold   = hexc(0xffd070)
	sofiColRed    = hexc(0xff5a40)
)

func sofiAbilities(f *SFFaction) {
	set := func(key string, abs ...SFAbility) {
		su := f.byKey[key]
		if su == nil {
			return
		}
		for i := range abs {
			a := abs[i]
			su.Abilities = append(su.Abilities, &a)
		}
	}
	deploy := SFAbility{Key: "sofi_deploy", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 30, Dur: 25, Mul: 1.8, Spd: 0.05, Taken: 0.85, Col: sofiColGold}
	set("sofi_gi", deploy)
	gdep := deploy
	gdep.Key, gdep.Name, gdep.Mul, gdep.Orig = "sofi_momozi", "항목", 1.7, "세계관"
	set("sofi_sudaza", gdep)
	set("sofi_engineer", SFAbility{Key: "sofi_capture", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 3, Range: 1.6, Col: sofiColGold})
	set("sofi_spy",
		SFAbility{Key: "sofi_disguise", Desc: "", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 3, Col: hexc(0x9090a0), Est: true},
		SFAbility{Key: "sofi_infiltrate", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 3, Range: 1.6, Col: hexc(0xc0c0d0)})
	blink := SFAbility{Key: "sofi_sadurop", Name: "항목", Kind: AbBlink, Tgt: AtGround, Cool: 6, Range: 14, Col: sofiColDapina}
	set("sofi_dapina", blink,
		SFAbility{Key: "sofi_erase", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Cool: 12, Range: 6, Col: sofiColDapina})
	c4 := SFAbility{Key: "sofi_c4", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 10, Range: 1.6, Col: sofiColRed}
	set("sofi_gesupo", c4, SFAbility{Key: "sofi_nologib", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 45, Col: sofiColDapina, Est: true})
	set("sofi_frogman", c4)
	cblink := blink
	cblink.Key, cblink.Cool, cblink.Orig = "sofi_cc_shift", 10, "세계관"
	set("sofi_ccommando", cblink, c4)
	set("sofi_tisavav", SFAbility{Key: "sofi_mududef", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 25, Dur: 12, Taken: 0.35, Spd: 0.6, Mul: 0.7, Col: hexc(0x9ab8d8)})
	set("sofi_javelin", SFAbility{Key: "sofi_nezirak", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 25, Dur: 12, Mul: 1.8, Spd: 0.05, Col: sofiColRed})
	set("sofi_mezogi", SFAbility{Key: "sofi_zumanaz", Name: "항목", Kind: AbBlast, Tgt: AtSelf, Cool: 25, Radius: 2.5, Dmg: 20, Stun: 3, Spd: 0.5, Dur: 4, Col: sofiColCryo, Est: true})
	set("sofi_loru", SFAbility{Key: "sofi_basedeploy", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 5, Col: sofiColGold})
	set("sofi_miner", SFAbility{Key: "sofi_pabupiz", Desc: "", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 15, Col: sofiColDapina})
	set("sofi_shimmer", SFAbility{Key: "sofi_vetunoz", Desc: "", Name: "항목", Kind: AbCloak, Tgt: AtSelf, Cool: 2, Col: hexc(0x8ac070), Est: true})
	set("sofi_vozake", SFAbility{Key: "sofi_painter", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Cool: 20, Range: 7, Radius: 0.9, Taken: 1.25, Dur: 15, Col: sofiColRed})
	set("sofi_teforu", SFAbility{Key: "sofi_bastion", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 30, Dur: 8, Taken: 0.05, Mul: 0.01, Spd: 0.6, Col: sofiBeamtank})
	set("sofi_pafuguz", SFAbility{Key: "sofi_tokoten", Name: "항목", Kind: AbStorm, Tgt: AtGround, Cool: 30, Range: 14, Radius: 2, Dmg: 220, Dur: 3, Col: sofiColGold, Est: true})
	set("sofi_sovizog", SFAbility{Key: "sofi_lemuzal", Name: "항목", Kind: AbBlast, Tgt: AtGround, Cool: 25, Range: 9, Radius: 2, Dmg: 260, Stun: 1, Bld: true, Col: sofiBeamtank, Est: true})
	set("sofi_sunjet", SFAbility{Key: "sofi_afterburner", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 25, Dur: 6, Spd: 1.8, Col: sofiColGold, Est: true})
	set("sofi_fefevos",
		SFAbility{Key: "sofi_sakafib", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 15, Range: 6, Dmg: 15, Stun: 4, Col: sofiColCryo},
		SFAbility{Key: "sofi_shrink", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Cool: 25, Range: 7, Radius: 1.4, Mul: 0.6, Taken: 1.5, Spd: 1.3, Dur: 15, Col: hexc(0xffa0ff)})
	set("sofi_century", SFAbility{Key: "sofi_paradrop", Name: "항목", Kind: AbSummon, Tgt: AtSelf, Cool: 60, Unit: "sofi_tisavav", Count: 3, Col: sofiColGold, Est: true})
	set("sofi_koragon", SFAbility{Key: "sofi_kepatel", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 20, Dur: 15, Mul: 1.5, Col: sofiBeamtank})
	set("sofi_destroyer", SFAbility{Key: "sofi_osprey", Name: "항목", Kind: AbBolt, Tgt: AtEnemy, Cool: 20, Range: 9, Dmg: 140, Col: sofiColGold, Est: true})
	set("sofi_hydrofoil", SFAbility{Key: "sofi_jammer", Name: "항목", Kind: AbDebuff, Tgt: AtGround, Cool: 20, Range: 7, Radius: 1.6, Mul: 0.01, Dur: 6, Col: hexc(0xa0c0ff)})
	set("sofi_sisugos", SFAbility{Key: "sofi_satinum", Name: "항목", Kind: AbBuff, Tgt: AtSelf, Cool: 30, Dur: 12, Taken: 0.5, Col: hexc(0x9060ff)})
	for _, k := range []string{"sofi_vufa"} {
		if su := f.byKey[k]; su != nil {
			su.Tune = func(u *UnitData) { u.Garrison = 1 }
		}
	}
	for _, k := range []string{"sofi_fortress", "sofi_great_suit"} {
		if su := f.byKey[k]; su != nil {
			su.Tune = func(u *UnitData) { u.Garrison = 5 }
		}
	}

	f.Supers = []SFSuper{
		{Key: "sofi_paratroop", Name: "작전", Desc: "작전", Bld: BAirbase, Age: 1,
			Cost: Cost{F: 100}, Cool: 180, Kind: SupSummon, Unit: "sofi_gi", Count: 8, Delay: 2, Col: sofiColGold},
		{Key: "sofi_spyplane", Name: "작전", Desc: "작전", Bld: BAirbase, Age: 1,
			Cool: 120, Kind: SupSky, Radius: 9, Dur: 20, Sky: "sofi_spyplane", Col: hexc(0xc0d8ff)},
		{Key: "sofi_surgical", Name: "작전", Desc: "작전", Bld: BAirbase, Age: 2,
			Cost: Cost{G: 100}, Cool: 150, Kind: SupStrike, Dmg: 360, Radius: 2.2, Delay: 3, Count: 3, Col: hexc(0xffa040)},
		{Key: "sofi_vovego", Name: "작전", Desc: "작전", Bld: BUniversity, Age: 2,
			Cool: 240, Kind: SupSky, Dur: 30, Sky: "sofi_vovego", Col: hexc(0x80d8ff)},
		{Key: "sofi_pulove", Name: "작전", Desc: "작전", Bld: BUniversity, Age: 2,
			Cost: Cost{G: 150}, Cool: 200, Kind: SupStun, Radius: 4, Dur: 12, Col: sofiColCryo},
		{Key: "sofi_fidalut", Name: "작전", Desc: "작전", Bld: BTech, Age: 2,
			Cost: Cost{G: 150}, Cool: 180, Kind: SupBuff, Dmg: 1, Radius: 5, Dur: 15, Sky: "sofi_shield", Col: hexc(0x60d0ff)},
		{Key: "sofi_timebomb", Name: "작전", Desc: "작전", Bld: BTech, Age: 3,
			Cost: Cost{G: 200}, Cool: 240, Kind: SupStun, Radius: 3, Dur: 8, Sky: "sofi_timebomb", Col: sofiColDapina},
		{Key: "sofi_proton", Name: "작전", Desc: "작전", Bld: BTech, Age: 3,
			Cost: Cost{G: 300, S: 200}, Cool: 420, Kind: SupStrike, Dmg: 520, Radius: 5, Delay: 4, Count: 5, Col: sofiBeamtank},
		{Key: "sofi_pukuzok", Name: "작전", Desc: "작전", Bld: BSpecA, Age: 3,
			Cost: Cost{G: 200}, Cool: 300, Kind: SupSky, Radius: 3.5, Dur: 2, Sky: "sofi_dapina", Col: sofiColDapina},
		{Key: "sofi_rift", Name: "작전", Desc: "작전", Bld: BSpecA, Age: 3,
			Cost: Cost{G: 150}, Cool: 260, Kind: SupStun, Radius: 4, Dur: 15, Sky: "sofi_rift", Col: sofiColDapina},
		{Key: "sofi_storm", Name: "작전", Desc: "작전", Bld: BSpecB, Age: 3,
			Cost: Cost{G: 300, S: 300}, Cool: 420, Kind: SupStrike, Dmg: 300, Radius: 6.5, Delay: 6, Count: 16, Col: hexc(0xd8e8ff)},
	}
}

type sofiErase struct {
	Tgt, By int
	T1      float64
}

type sofiCharge struct {
	Tgt, Owner int
	T1         float64
}

type sofiSnap struct{ X, Y, HP float64 }

type sofiGS struct {
	dapinaSource map[int][]int
	g            *Game
	active       bool
	tick         float64
	seen         map[*SupFX]bool
	erase        []sofiErase
	charges      []sofiCharge
	idle         map[int]float64
	owner        map[int]int
	vufa         map[int]*Stats
	mode         map[int]string
	minerCD      map[int]float64
	hist         map[int][]sofiSnap
	histT        float64
	lastHurt     map[int]float64
}

var sofiGame *sofiGS

func sofiState(g *Game) *sofiGS {
	if sofiGame != nil && sofiGame.g == g {
		return sofiGame
	}
	s := &sofiGS{g: g, dapinaSource: map[int][]int{}, seen: map[*SupFX]bool{}, idle: map[int]float64{}, owner: map[int]int{}, vufa: map[int]*Stats{}, mode: map[int]string{},
		minerCD: map[int]float64{}, hist: map[int][]sofiSnap{}, lastHurt: map[int]float64{}}
	for _, p := range g.P {
		if p.Civ != nil && p.Civ.Key == "sf_cw_allies" {
			s.active = true
		}
	}
	sofiGame = s
	return s
}

func sofiKey(e *Ent) string {
	if e == nil || e.T != EUnit || e.U == nil || e.U.FacKey != "cw_allies" {
		return ""
	}
	if su := sfUnitByID[e.U.ID]; su != nil {
		return su.Key
	}
	return ""
}

func sofiBldAt(g *Game, x, y, r float64, ok func(b *Ent) bool) *Ent {
	var best *Ent
	bd := r
	for _, b := range g.Kuli {
		if b.Dead || b.T != EBuilding || b.Owner < 0 || !ok(b) {
			continue
		}
		hw, hh := float64(b.fw())/2, float64(b.fh())/2
		dx := math.Max(0, math.Abs(x-b.CX())-hw)
		dy := math.Max(0, math.Abs(y-b.CY())-hh)
		if d := math.Hypot(dx, dy); d <= bd {
			best, bd = b, d
		}
	}
	return best
}

func init() {
	sfTickHooks = append(sfTickHooks, func(g *Game, dt float64) { g.sofiUpdate(dt) })

	prevG := sfGarrisonRule
	sfGarrisonRule = func(g *Game, u, b *Ent) (int, bool) {
		if u != nil && b != nil && b.T == EUnit {
			switch sofiKey(b) {
			case "sofi_vufa", "sofi_fortress", "sofi_great_suit":
				switch u.U.Cat {
				case "infantry", "archer", "gunner", "villager", "monk", "medic":
					if !u.Flies() {
						return 1, true
					}
				}
				return 0, true
			}
		}
		return prevG(g, u, b)
	}

	sfAbCustom["sofi_capture"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		p := g.P[e.Owner]
		b := sofiBldAt(g, x, y, 1.6, func(b *Ent) bool {
			if b.BK == BWall || b.BK == BGate || b.BK == BWonder {
				return false
			}
			return p.Enemy(b.Owner) && b.Built || b.Owner == e.Owner && b.HP < b.St.HP
		})
		if b == nil {
			return false
		}
		if b.Owner == e.Owner {
			b.HP = b.St.HP
			g.msg("엔지니어가 건물을 고쳤습니다.", sofiColGold)
		} else {
			old := b.Owner
			g.convertOwner(b, e.Owner)
			b.BQueue = nil
			g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Z: 1, Dur: 1.5, Kind: 2, Text: "점령", Col: p.Color})
			if old == g.Human {
				g.msg("엔지니어가 건물을 점령했습니다!", hexc(0xff8080))
			}
			g.dirty = true
		}
		g.abFXAdd(afxBeve, b.CX(), b.CY(), b.CX(), b.CY(), float64(b.fw())*0.6, a.Col, 0.8)
		g.snd(sChime, b.CX(), b.CY(), e.Owner)
		g.removeQuiet(e)
		return true
	}
	sfAbCustomAI["sofi_capture"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		b := sofiBldAt(g, e.X, e.Y, 9, func(b *Ent) bool {
			return b.BK != BWall && b.BK != BGate && b.BK != BWonder && (p.Enemy(b.Owner) && b.Built && g.VisibleTo(p, b) || b.Owner == e.Owner && b.HP < b.St.HP*0.4)
		})
		return b != nil && g.CmdAbility(e, ab.Key, b.CX(), b.CY(), nil)
	}

	sfAbCustom["sofi_infiltrate"] = sofiInfiltrate
	sfAbCustomAI["sofi_infiltrate"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		b := sofiBldAt(g, e.X, e.Y, 12, func(b *Ent) bool {
			return p.Enemy(b.Owner) && b.Built && b.BK != BWall && b.BK != BGate && g.VisibleTo(p, b)
		})
		return b != nil && g.CmdAbility(e, ab.Key, b.CX(), b.CY(), nil)
	}

	sfAbCustom["sofi_erase"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		if t == nil || abBig(t) {
			return false
		}
		s := sofiState(g)
		d := math.Max(2, math.Min(12, 1.5+t.HP/120))
		t.StunT = math.Max(t.StunT, g.Time+d)
		t.Moving = false
		st := g.abSt(t)
		st.TakenT, st.TakenMul = g.Time+d, 0
		s.erase = append(s.erase, sofiErase{Tgt: t.ID, By: e.ID, T1: g.Time + d})
		g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, 0, a.Col, d)
		g.abFXAdd(afxPulse, t.X, t.Y, t.X, t.Y, 0.6, a.Col, d)
		g.snd(sPlasma, t.X, t.Y, e.Owner)
		return true
	}
	sfAbCustomAI["sofi_erase"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		var best *Ent
		bh := 0.0
		g.near(e.X, e.Y, ab.Range+1, func(o *Ent) bool {
			if o.T == EUnit && !o.Dead && o.In == 0 && p.Enemy(o.Owner) && !abBig(o) && g.VisibleTo(p, o) && o.HP > bh && o.HP < 900 {
				best, bh = o, o.HP
			}
			return false
		})
		return best != nil && g.CmdAbility(e, ab.Key, best.X, best.Y, best)
	}

	sfAbCustom["sofi_c4"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		p := g.P[e.Owner]
		tg := sofiBldAt(g, x, y, 1.6, func(b *Ent) bool { return p.Enemy(b.Owner) })
		if tg == nil {
			g.near(x, y, 2, func(o *Ent) bool {
				if o.T == EUnit && o.IsShip() && !o.Dead && p.Enemy(o.Owner) {
					tg = o
					return true
				}
				return false
			})
		}
		if tg == nil {
			return false
		}
		s := sofiState(g)
		s.charges = append(s.charges, sofiCharge{Tgt: tg.ID, Owner: e.Owner, T1: g.Time + 2.5})
		g.FX = append(g.FX, &FX{X: tg.CX(), Y: tg.CY(), Z: 1, Dur: 2.4, Kind: 2, Text: "C4", Col: a.Col})
		g.snd(sChime, tg.CX(), tg.CY(), e.Owner)
		return true
	}
	sfAbCustomAI["sofi_c4"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		b := sofiBldAt(g, e.X, e.Y, 7, func(b *Ent) bool {
			return p.Enemy(b.Owner) && b.Built && b.BK != BWall && b.BK != BGate && g.VisibleTo(p, b)
		})
		return b != nil && g.CmdAbility(e, ab.Key, b.CX(), b.CY(), nil)
	}

	sfAbCustom["sofi_nologib"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		s := sofiState(g)
		h := s.hist[e.ID]
		if len(h) == 0 {
			return false
		}
		old := h[0]
		g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.6, Kind: 5, Col: a.Col})
		if g.Map.Passable(int(old.X), int(old.Y), false) {
			e.X, e.Y = old.X, old.Y
		}
		e.HP = math.Min(e.St.HP, math.Max(e.HP, old.HP))
		e.Path, e.Ord = nil, OIdle
		g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.8, Kind: 5, Col: a.Col})
		g.snd(sPlasma, e.X, e.Y, e.Owner)
		return true
	}
	sfAbCustomAI["sofi_nologib"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		return e.HP < e.St.HP*0.35 && g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
	}

	sfAbCustom["sofi_basedeploy"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		s := bdefs[BTownCenter].Size
		bx, by := int(e.X)-s/2, int(e.Y)-s/2
		for _, d := range [][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}, {2, 0}, {0, 2}, {-2, 0}, {0, -2}} {
			if g.canPlaceFree(bx+d[0], by+d[1], s) {
				hp := e.HP / math.Max(1, e.St.HP)
				g.removeQuiet(e)
				b := g.PlaceBuilding(e.Owner, BTownCenter, bx+d[0], by+d[1], true)
				b.HP = math.Max(1, b.St.HP*math.Min(1, hp+0.2))
				g.abFXAdd(afxBeve, b.CX(), b.CY(), b.CX(), b.CY(), 2.5, a.Col, 1)
				g.snd(sChime, b.CX(), b.CY(), b.Owner)
				g.dirty = true
				return true
			}
		}
		if e.Owner == g.Human {
			g.msg("여기에는 건설소를 펼칠 자리가 없습니다.", hexc(0xff9070))
		}
		return false
	}
	sfAbCustomAI["sofi_basedeploy"] = func(ai *AI, g *Game, p *Player, e *Ent, ab *SFAbility) bool {
		if e.Ord != OIdle {
			return false
		}
		for _, b := range g.Kuli {
			if b.T == EBuilding && !b.Dead && b.Owner == e.Owner && b.BK == BTownCenter && math.Hypot(b.CX()-e.X, b.CY()-e.Y) < 14 {
				return false
			}
		}
		return g.CmdAbility(e, ab.Key, e.X, e.Y, nil)
	}

	sfAbCustom["sofi_pabupiz"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		return sofiMinerJump(g, e, a.Col)
	}

}

func sofiInfiltrate(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	p := g.P[e.Owner]
	b := sofiBldAt(g, x, y, 1.6, func(b *Ent) bool {
		return p.Enemy(b.Owner) && b.Built && b.BK != BWall && b.BK != BGate
	})
	if b == nil {
		return false
	}
	q := g.P[b.Owner]
	txt := "잠입"
	switch {
	case b.BK == BMining || b.BK == BTownCenter || b.BK == BLumber || b.BK == BMill:

		for i := range q.Res {
			v := math.Min(800, math.Floor(q.Res[i]*0.5))
			q.Res[i] -= v
			p.Res[i] += v
		}
		txt = "자원 탈취"
	case b.BK == BHouse:

		for _, o := range g.Kuli {
			if o.T == EBuilding && !o.Dead && o.Owner == b.Owner && (sfBldShoots(o.BK) || o.BK == BTower || o.BK == BCastle) {
				o.StunT = math.Max(o.StunT, g.Time+20)
			}
		}
		txt = "방어 시설 마비"
	case b.BK == BTech:

		if f := sfByKey["cw_allies"]; f != nil {
			if id := f.ID("sofi_ccommando"); id != 0 {
				if fx, fy, ok := g.Map.FreeNear(int(e.X), int(e.Y), false); ok {
					g.SpawnUnit(e.Owner, id, float64(fx)+0.5, float64(fy)+0.5)
				}
			}
		}
		txt = "특공대 합류"
	case b.BK == BUniversity || b.BK == BSpecA || b.BK == BSpecB || b.BK == BWonder || b.BK == BMarket:

		for _, s := range sfSupers(q) {
			if q.SupT != nil {
				if _, ok := q.SupT[s.Key]; ok {
					q.SupT[s.Key] = g.Time + s.Cool
				}
			}
		}
		g.abMarkVisible(e.Owner, b.CX(), b.CY(), 10)
		txt = "지원 능력 초기화"
	default:

		b.StunT = math.Max(b.StunT, g.Time+30)
		txt = "가동 정지"
	}
	g.FX = append(g.FX, &FX{X: b.CX(), Y: b.CY(), Z: 1, Dur: 1.6, Kind: 2, Text: txt, Col: p.Color})
	if b.Owner == g.Human {
		g.msg("적 스파이가 기지에 잠입했습니다!", hexc(0xff8080))
	} else if e.Owner == g.Human {
		g.msg(fmt.Sprintf("스파이 작전 성공: %s", txt), sofiColGold)
	}
	g.snd(sChime, b.CX(), b.CY(), e.Owner)
	g.removeQuiet(e)
	return true
}

func sofiMinerJump(g *Game, e *Ent, col RGB) bool {
	k := e.CarryK
	if e.Carry <= 0 {
		k = RGold
	}
	b := g.nearestDrop(e, k)
	if b == nil || math.Hypot(b.CX()-e.X, b.CY()-e.Y) < 4 {
		return false
	}
	fx, fy, ok := g.Map.FreeNear(int(b.CX())+b.fw()/2+1, int(b.CY()), false)
	if !ok {
		return false
	}
	g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.6, Kind: 5, Col: col})
	e.X, e.Y = float64(fx)+0.5, float64(fy)+0.5
	e.Path = nil
	g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.8, Kind: 5, Col: col})
	g.snd(sPlasma, e.X, e.Y, e.Owner)
	return true
}

func (g *Game) sofiUpdate(dt float64) {
	s := sofiState(g)
	if !s.active {
		return
	}
	s.superFX()

	k := 0
	for _, er := range s.erase {
		if g.Time < er.T1 {
			s.erase[k] = er
			k++
			continue
		}
		t, by := g.E(er.Tgt), g.E(er.By)
		if t != nil && !t.Dead && by != nil && !by.Dead {
			g.FX = append(g.FX, &FX{X: t.X, Y: t.Y, Dur: 0.8, Kind: 5, Col: sofiColDapina})
			g.kill(t, by.Owner)
		} else if t != nil && t.Ab != nil {
			t.Ab.TakenT = 0
		}
	}
	s.erase = s.erase[:k]

	k = 0
	for _, c := range s.charges {
		if g.Time < c.T1 {
			s.charges[k] = c
			k++
			continue
		}
		if t := g.E(c.Tgt); t != nil && !t.Dead {
			g.FX = append(g.FX, &FX{X: t.CX(), Y: t.CY(), Dur: 1.1, Kind: 4, Col: sofiColRed})
			g.addScorch(t.CX(), t.CY(), 1.2)
			g.snd(sExplode, t.CX(), t.CY(), c.Owner)
			if t.T == EBuilding && t.BK == BWonder {
				t.HP -= t.St.HP * 0.35
				if t.HP <= 0 {
					g.kill(t, c.Owner)
				}
			} else {
				g.kill(t, c.Owner)
			}
		}
	}
	s.charges = s.charges[:k]
	if g.Time < s.tick {
		return
	}
	s.tick = g.Time + 0.25
	s.quarter()
}

func (s *sofiGS) superFX() {
	g := s.g
	for _, f := range g.Sup {
		if f.Kind != SupSky || s.seen[f] || len(f.Sky) < 4 || f.Sky[:4] != "sofi_" {
			continue
		}
		s.seen[f] = true
		var sp *SFSuper
		for _, x := range sfSupers(g.P[f.Owner]) {
			if x.Sky == f.Sky {
				xx := x
				sp = &xx
			}
		}
		if sp == nil {
			continue
		}
		switch f.Sky {
		case "sofi_spyplane":
			g.ab.reveals = append(g.ab.reveals, abReveal{Owner: f.Owner, X: f.X, Y: f.Y, Rad: sp.Radius, T1: g.Time + sp.Dur})
			g.ab.detT = 0
		case "sofi_vovego":
			r := float64(max(g.Map.W, g.Map.H))
			g.ab.reveals = append(g.ab.reveals, abReveal{Owner: f.Owner, X: float64(g.Map.W) / 2, Y: float64(g.Map.H) / 2, Rad: r, T1: g.Time + sp.Dur})
			g.ab.detT = 0
		case "sofi_shield":
			x, y := f.X, f.Y
			if g.P[f.Owner].AI != nil {
				x, y = f.X, f.Y
			}
			for _, o := range g.Kuli {
				if o.Dead || o.Owner != f.Owner || o.T != EUnit && o.T != EBuilding {
					continue
				}
				if math.Hypot(o.CX()-x, o.CY()-y) > sp.Radius+float64(o.fw())*0.3 {
					continue
				}
				st := g.abSt(o)
				st.TakenT, st.TakenMul = g.Time+sp.Dur, 0
				g.abFXAdd(afxPulse, o.CX(), o.CY(), o.CX(), o.CY(), 0.7, sp.Col, sp.Dur)
			}
			g.abFXAdd(afxBeve, x, y, x, y, sp.Radius, sp.Col, 1.2)
		case "sofi_timebomb":
			g.Sup = append(g.Sup, &SupFX{Kind: SupStrike, Owner: f.Owner, X: f.X, Y: f.Y, T0: g.Time, T1: g.Time + sp.Dur, Dmg: 320, Rad: sp.Radius, Col: sp.Col})
		case "sofi_rift":
			for _, o := range g.Kuli {
				if o.Dead || o.Owner != f.Owner || o.T != EUnit || math.Hypot(o.X-f.X, o.Y-f.Y) > sp.Radius {
					continue
				}
				o.StunT = math.Max(o.StunT, g.Time+sp.Dur)
				o.Moving = false
				st := g.abSt(o)
				st.TakenT, st.TakenMul = g.Time+sp.Dur, 0
			}
		case "sofi_dapina":
			s.sadurop(f.Owner, f.X, f.Y, sp)
		}
	}
	if len(s.seen) > 64 {
		for f := range s.seen {
			if f.Done {
				delete(s.seen, f)
			}
		}
	}
}

func (s *sofiGS) sadurop(owner int, x, y float64, sp *SFSuper) {
	g := s.g
	veh := func(o *Ent) bool {
		return o.T == EUnit && !o.Dead && o.In == 0 && o.Owner == owner && !o.Flies() && !o.IsShip() && abMech(o) && !o.IsHerd()
	}
	var src []*Ent
	ids, explicit := s.dapinaSource[owner]
	delete(s.dapinaSource, owner)
	for _, id := range ids {
		if o := g.E(id); o != nil && veh(o) {
			src = append(src, o)
		}
	}
	if !explicit && owner == g.Human {
		for _, o := range g.Kuli {
			if o.Sel && veh(o) {
				src = append(src, o)
			}
		}
	}
	if !explicit && len(src) == 0 {
		var all []*Ent
		for _, o := range g.Kuli {
			if veh(o) && o.IsMilitary() {
				all = append(all, o)
			}
		}
		best, bn := (*Ent)(nil), -1
		for _, o := range all {
			n := 0
			for _, q := range all {
				if math.Hypot(q.X-o.X, q.Y-o.Y) < 5 {
					n++
				}
			}
			if n > bn {
				best, bn = o, n
			}
		}
		if best != nil {
			sort.Slice(all, func(i, j int) bool {
				return math.Hypot(all[i].X-best.X, all[i].Y-best.Y) < math.Hypot(all[j].X-best.X, all[j].Y-best.Y)
			})
			src = all
		}
	}
	if len(src) > 9 {
		src = src[:9]
	}
	for i, o := range src {
		ang := float64(i) * 2.4
		d := 1.0 * math.Sqrt(float64(i))
		nx, ny := x+math.Cos(ang)*d, y+math.Sin(ang)*d
		if !g.Map.Passable(int(nx), int(ny), false) {
			fx, fy, ok := g.Map.FreeNear(int(nx), int(ny), false)
			if !ok {
				continue
			}
			nx, ny = float64(fx)+0.5, float64(fy)+0.5
		}
		g.FX = append(g.FX, &FX{X: o.X, Y: o.Y, Dur: 0.8, Kind: 5, Col: sp.Col})
		o.X, o.Y = nx, ny
		o.Path, o.Ord, o.Tgt = nil, OIdle, 0
		g.FX = append(g.FX, &FX{X: nx, Y: ny, Dur: 1.0, Kind: 5, Col: sp.Col})
	}
	g.abFXAdd(afxBeve, x, y, x, y, sp.Radius, sp.Col, 1.2)
	g.snd(sPlasma, x, y, owner)
}

func (s *sofiGS) quarter() {
	g := s.g
	now := g.Time
	hasRCC := map[int]bool{}
	var gaps []*Ent
	for _, b := range g.Kuli {
		if b.T != EBuilding || b.Dead || !b.Built || b.Owner < 0 || b.Owner >= len(g.P) || g.P[b.Owner].Civ == nil || g.P[b.Owner].Civ.Key != "sf_cw_allies" {
			continue
		}
		switch b.BK {
		case BMarket:
			hasRCC[b.Owner] = true
		case BTower:
			if b.StunT <= now {
				gaps = append(gaps, b)
			}
		}
	}
	recordHist := now >= s.histT
	if recordHist {
		s.histT = now + 0.5
	}
	for _, e := range g.Kuli {
		if e.T != EUnit || e.Dead {
			continue
		}

		for _, b := range gaps {
			if b.Owner == e.Owner && e.Ord != OAttack && math.Hypot(e.X-b.CX(), e.Y-b.CY()) <= 5 {
				st := g.abSt(e)
				st.HideT = math.Max(st.HideT, now+0.6)
			}
		}
		key := sofiKey(e)
		if key == "" {
			continue
		}
		switch key {
		case "sofi_robot":
			if o, ok := s.owner[e.ID]; !ok {
				s.owner[e.ID] = e.Owner
			} else if o != e.Owner && o >= 0 && o < len(g.P) && !g.P[o].Defeated {
				g.abSetOwner(e, o)
				if e.Ab != nil {
					e.Ab.CtrlT = 0
				}
			}
			if g.P[e.Owner].Civ != nil && g.P[e.Owner].Civ.Key == "sf_cw_allies" && !hasRCC[e.Owner] {
				e.StunT = math.Max(e.StunT, now+0.35)
			}
		case "sofi_vufa":
			s.vufaMode(e)
		case "sofi_fortress", "sofi_great_suit":
			s.fortMode(e)
		case "sofi_miner":
			if e.Ord == OReturn && e.Carry > 0 && now >= s.minerCD[e.ID] {
				if sofiMinerJump(g, e, sofiColDapina) {
					s.minerCD[e.ID] = now + 12
				}
			}
		case "sofi_gesupo":
			if recordHist {
				h := append(s.hist[e.ID], sofiSnap{e.X, e.Y, e.HP})
				if len(h) > 12 {
					h = h[len(h)-12:]
				}
				s.hist[e.ID] = h
			}
		}
	}
}

func (s *sofiGS) vufaMode(e *Ent) {
	g := s.g
	mode := ""
	for _, id := range e.Inside {
		if o := g.E(id); o != nil {
			mode = sofiKey(o)
			if mode == "" {
				mode = "other"
			}
		}
	}
	if s.mode[e.ID] == mode && s.vufa[e.ID] == e.St {
		if mode == "sofi_engineer" || mode == "sofi_medic" {
			g.near(e.X, e.Y, 3.5, func(o *Ent) bool {
				if o.T == EUnit && !o.Dead && o.Owner == e.Owner && o.ID != e.ID && o.HP < o.St.HP && (mode == "sofi_engineer") == abMech(o) {
					o.HP = math.Min(o.St.HP, o.HP+3)
				}
				return false
			})
		}
		return
	}
	base := entStats(g.P[e.Owner], e)
	c := *base
	c.Attacks = map[int]float64{}
	for k, v := range base.Attacks {
		c.Attacks[k] = v
	}
	mul := func(m float64) {
		c.Atk *= m
		for k := range c.Attacks {
			c.Attacks[k] *= m
		}
	}
	switch mode {
	case "":
	case "sofi_gi", "sofi_tisavav", "sofi_crew", "sofi_dog":
		mul(0.85)
		c.Attacks[clsInf] += 8
		c.Reload *= 0.6
	case "sofi_engineer", "sofi_medic":
		c.Atk = 0
		c.Attacks = map[int]float64{}
	case "sofi_sniper":
		mul(1.4)
		c.Rng += 3
		c.LOS += 3
		c.Attacks[clsInf] += 25
	case "sofi_sudaza", "sofi_javelin":
		mul(1.25)
		c.Attacks[clsHeavy] += 14
	case "sofi_dapina", "sofi_ccommando":
		mul(1.7)
	case "sofi_gesupo", "sofi_frogman", "sofi_mezogi":
		mul(1.4)
		c.Attacks[clsInf] += 12
		c.Reload *= 0.7
	default:
		mul(1.1)
	}
	e.St = &c
	s.vufa[e.ID], s.mode[e.ID] = e.St, mode
}

func (s *sofiGS) fortMode(e *Ent) {
	g := s.g
	n := len(e.Inside)
	mode := string(rune('0' + n))
	if s.mode[e.ID] == mode && s.vufa[e.ID] == e.St {
		return
	}
	base := entStats(g.P[e.Owner], e)
	c := *base
	c.Attacks = map[int]float64{}
	m := 1 + 0.3*float64(n)
	for k, v := range base.Attacks {
		c.Attacks[k] = v * m
	}
	c.Atk *= m
	if n > 0 {
		c.Attacks[clsInf] += 3 * float64(n)
	}
	e.St = &c
	s.vufa[e.ID], s.mode[e.ID] = e.St, mode
}

func init() {
	supSkyMesh["sofi_spyplane"] = func() *Mesh {
		m := NewMesh()
		c := &SFCtx{PC: hexc(0x3a6ab8), Anim: 1, Main: sofiGrey, Sec: sofiSteel, Acc: sofiBlue, Metal: sofiGrey, Glow: sofiDapina, Dark: sofiNavy}
		sofiSpyPlaneM(m, c)
		m.Transform(func(p V3) V3 { return p.Mul(1.6) })
		return m
	}
}

func sofiSpyPlaneM(m *Mesh, c *SFCtx) {
	m.ZBuf = true
	paint := hexc(0x2a2e34)
	sofiFuselage(m, []float64{-0.9, -0.6, 0.2, 0.7, 0.95}, []float64{0.08, 0.16, 0.18, 0.14, 0.04}, []float64{0.08, 0.14, 0.16, 0.13, 0.04}, []float64{0.05, 0.02, 0, 0, -0.02}, paint)
	sofiCanopy(m, 0.45, 0.75, 0.1, 0.07, 0.06)
	sofiWing(m, [][2]float64{{0.2, 0.06}, {0.1, 1.5}, {-0.02, 1.5}, {-0.1, 0.06}}, 0.04, 0.025, paint, true)
	sofiFin(m, [][2]float64{{-0.6, 0.06}, {-0.85, 0.32}, {-0.95, 0.32}, {-0.9, 0.04}}, 0, 0.02, paint)
	sofiWing(m, [][2]float64{{-0.72, 0.0}, {-0.85, 0.3}, {-0.92, 0.3}, {-0.9, 0.0}}, 0.06, 0.015, paint, true)
	for _, d := range []float64{-1, 1} {
		m.Face(c.PC, v3(0.11, d*1.3, 0.054), v3(-0.01, d*1.3, 0.054), v3(-0.02, d*1.48, 0.054), v3(0.1, d*1.48, 0.054))
	}
	sofiJetGlow(m, c, v3(-0.9, 0, 0.04), 0.05, 0.06)
}
