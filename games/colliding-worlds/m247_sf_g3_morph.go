package main

import (
	"fmt"
	"math"
)

var sfMorphFacs = map[string]bool{"kabilavanguard": true, "kabilafleet": true, "fva_nightwood": true}

var sfPopKeys = map[string]bool{"kvg_nabofez": true, "kvg_tomogeg": true, "kvg_mecha_tomogeg": true}

func init() {
	sfAddUnits("kabilavanguard", func(f *SFFaction) {
		sfNoHouse(f)
		for _, su := range f.Units {
			switch su.Key {
			case "kvg_nabofez":
				su.Age, su.Cost, su.Time = 0, &Cost{W: 75}, 25
				su.Desc = ""
			case "kvg_tomogeg":
				su.Cost = &Cost{F: 150, G: 50}
				su.Desc = ""
			}
		}
	})
	sfAddUnits("kabilafleet", func(f *SFFaction) { sfNoHouse(f) })
}

func sfNoHouse(f *SFFaction) {
	if f.NoBld == nil {
		f.NoBld = map[BKind]bool{}
	}
	f.NoBld[BHouse] = true
}

func sfEcoExtra(p *Player) {
	if p.Civ.SF != nil && p.Civ.SF.Key == "kabilafleet" {
		p.Eco.NoHouses = true
	}
}

func sfPopGive(u *UnitData) int {
	if u == nil || u.FacKey != "kabilavanguard" {
		return 0
	}
	if su := sfUnitByID[u.ID]; su != nil && sfPopKeys[su.Key] {
		return bdefs[BHouse].Pop
	}
	return 0
}

func sfPopWhy(p *Player) string {
	if p.Civ.SF != nil && p.Civ.SF.Key == "kabilavanguard" {
		return "인구 한도: 감독 개체를 더 만드세요"
	}
	if p.Civ.SF != nil {
		return fmt.Sprintf("인구 한도: %s을(를) 더 지으세요", bldNameFor(p, BHouse))
	}
	return "인구 한도: 집을 더 지으세요"
}

func sfMorphs(p *Player) bool { return p != nil && p.Civ.SF != nil && sfMorphFacs[p.Civ.SF.Key] }

func sfMorphKind(p *Player, k BKind) bool {
	if isFieldK(k) || wallFam(k) != 0 {
		return false
	}
	return !(k == BTower && sfBiomatFac(p))
}

func (g *Game) morphBld(b *Ent) bool {
	return b.T == EBuilding && b.Owner >= 0 && b.Owner < len(g.P) && sfMorphs(g.P[b.Owner]) && sfMorphKind(g.P[b.Owner], b.BK)
}

func (g *Game) sfMorphArrive(e *Ent, b *Ent) bool {
	if !g.v21SelfBuilding(b) {
		return false
	}
	if b.Progress > 0 {
		g.afterBuild(e, b)
		return true
	}
	b.Progress = 0.002
	b.HP = math.Max(b.HP, b.St.HP*0.1)
	g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.6, Kind: 5})
	g.snd(sHammer, b.CX(), b.CY(), b.Owner)
	if v21Summons(g.P[b.Owner]) {
		g.afterBuild(e, b)
		return true
	}
	if e.HasRelic {
		g.AddNature(NRelic, int(e.X), int(e.Y), 0)
		e.HasRelic = false
	}
	g.removeQuiet(e)
	return true
}

func (g *Game) sfMorphGrow(b *Ent, dt float64) {
	if b.Progress <= 0 || !g.v21SelfBuilding(b) {
		return
	}
	p := g.P[b.Owner]
	rate := 1 / math.Max(1, p.bdata(b.BK).Time)
	rate *= 1 + p.Eco.BuildSpeed
	if p.Eco.Instant {
		rate *= 100
	}
	if g.S.Turbo {
		rate *= 2
	}
	b.Progress += rate * dt
	b.HP = math.Max(b.HP, b.St.HP*b.Progress)
	if b.Progress < 1 {
		return
	}
	b.Progress = 1
	b.Built = true
	p.Built++
	g.sndAlert(sBuilt, b.Owner)
	b.HP = b.St.HP
	b.Age = p.Age
	g.dirty = true
	g.folwarkBonus(b)
	g.churchRelic(b)
	if b.BK == BWonder {
		g.msg(fmt.Sprintf("%s이(가) 기념물 「%s」을(를) 완성했습니다!", p.Name, p.Civ.Wonder.Name), hexc(0xf0d070))
	}
}

func (g *Game) sfMorphBuilders(p *Player, k BKind, x, y int, vs []*Ent) []*Ent {
	if len(vs) <= 1 || !v21SelfBuildingKind(p, k) {
		return vs
	}
	s := float64(bldSize(p.Civ, k))
	cx, cy := float64(x)+s/2, float64(y)+s/2
	var best *Ent
	for pass := 0; pass < 2 && best == nil; pass++ {
		bd := math.Inf(1)
		for _, v := range vs {
			if pass == 0 && v.Ord == OBuild {
				if t := g.E(v.Tgt); t != nil && !t.Built && t.Progress == 0 && g.v21SelfBuilding(t) {
					continue
				}
			}
			if d := math.Hypot(v.X-cx, v.Y-cy); d < bd {
				best, bd = v, d
			}
		}
	}
	return []*Ent{best}
}

func (g *Game) sfMorphWant(b *Ent) (int, bool) {
	if !g.v21SelfBuilding(b) {
		return 0, false
	}
	if b.Progress > 0 {
		return 0, true
	}
	return 1, true
}

func sfSupplyUnit(p *Player) int {
	if p.Civ.SF == nil || p.Civ.SF.Key != "kabilavanguard" {
		return 0
	}
	return p.Civ.SF.ID("kvg_nabofez")
}

func (a *AI) sfSupply(g *Game, p *Player, s *aiState) bool {
	uid := sfSupplyUnit(p)
	if uid == 0 {
		return false
	}
	if p.PopCap >= p.PopMax {
		return true
	}
	making := 0
	var tc *Ent
	for _, b := range s.bld[BTownCenter] {
		if !b.Built {
			continue
		}
		for _, q := range b.BQueue {
			if q.Unit == uid {
				making++
			}
		}
		if len(b.BQueue) < 2 && (tc == nil || len(b.BQueue) < len(tc.BQueue)) {
			tc = b
		}
	}
	prod := len(s.bld[BTownCenter]) + len(s.bld[BBarracks]) + len(s.bld[BArchery]) + len(s.bld[BStable]) + len(s.bld[BCastle])
	if tc != nil && p.PopCap-p.Pop <= 2+prod && making < 1+p.Age/2 {
		g.CmdTrain(p, tc, uid, false)
	}
	return true
}

func (a *AI) sfBiomatAI(g *Game, p *Player, s *aiState) {
	if !sfBiomatFac(p) || s.tc == nil || p.Age < 1 || a.tick%30 != 0 {
		return
	}
	if len(s.bld[BTower]) >= 1+p.Age+a.Diff/2 || !p.CanAfford(p.BldCost(BTower)) {
		return
	}
	for _, b := range s.unbuilt {
		if b.BK == BTower {
			return
		}
	}
	if ok, _ := g.CanBuildKind(p, BTower); !ok {
		return
	}
	cx, cy := int(s.tc.CX()), int(s.tc.CY())
	if b := a.place(g, p, BTower, cx, cy, biomatTC-3.5, biomatTC+1, a.oneVil(s, float64(cx), float64(cy))); b != nil {
		s.unbuilt = append(s.unbuilt, b)
		s.bld[BTower] = append(s.bld[BTower], b)
	}
}
