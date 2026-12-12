package main

import (
	"fmt"
	"math"
)

type g9World struct {
	ffs      []*g9FF
	shrouds  []*g9Shroud
	attach   []*g9Attach
	missiles []*g9Missile
	contam   map[int]float64
}

type g9FF struct {
	Owner     int
	X, Y, Rad float64
	T0, T1    float64
	tiles     []int32
}

type g9Shroud struct {
	Owner     int
	X, Y, Rad float64
	T0, T1    float64
}

const (
	ffRad   = 1.7
	ffDur   = 11.0
	illuDur = 43.0
	// 2.5.2-public.10: the field slows enemy ground units instead of blocking the ground
	g9SnareSpd = 0.35
)

var g9AllCast = map[string]bool{"dig": true, "explode": true}

var g9MassiveUID = map[int]bool{}

var g9MassiveKeys = map[string]bool{
	"kvg_armourback": true, "kvg_noxious_boferi": true, "kvg_mecha_boferi": true, "kvg_primal_boferi": true, "kvg_kubogem": true, "kvg_samulom": true,
	"kvg_migonuv": true, "kvg_timomik": true,
	"irk_labudur": true, "irk_bavoru": true, "irk_dedonul": true,
	"subu_vobi": true, "subu_votisel": true, "subu_kopi": true, "subu_bagurig": true, "subu_pederim": true,
}

func g9Massive(e *Ent) bool {
	return e.T == EUnit && e.U != nil && g9MassiveUID[e.U.ID]
}

var (
	g9GravSnare = SFAbility{Key: "grav_snare", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 50, Cool: 0.5, Range: 9, Radius: ffRad, Dur: ffDur,
		Col: hexc(0x7ab8ff)}
	g9ZuvereSentry = SFAbility{Key: "decoy", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 75, Cool: 1, Range: 9, Dur: illuDur,
		Col: hexc(0x9ad0ff), Est: true}
	g9ZuvereHT = SFAbility{Key: "decoy", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 100, Cool: 1, Range: 9, Dur: illuDur, Count: 2,
		Col: hexc(0x9ad0ff), Est: true}
	g9ShroudAb = SFAbility{Key: "spore_veil", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 75, Cool: 1, Range: 9, Radius: 3, Dur: 11, Mul: 0.5,
		Col: hexc(0x9ab070), Est: true}
	g9Sapwell = SFAbility{Key: "sapwell", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 1, Range: 7, Dmg: 200, Dur: 14, Drain: 50,
		Col: hexc(0xb0ff60)}
)

func sfG9Assign() {
	g9InitRadii()
	g9MassiveUID, g9BurUID = map[int]bool{}, map[int]*SFDig{}
	for _, f := range sfDefs {
		for _, su := range f.Units {
			if su.U == nil {
				continue
			}
			if g9MassiveKeys[su.Key] || !su.U.Fly && su.U.Cat != "ship" && su.H >= 3.5 {
				g9MassiveUID[su.ID] = true
			}
			var add []SFAbility
			switch su.Key {
			case "irk_warder":
				add = append(add, g9GravSnare, g9ZuvereSentry)
			case "irk_sage_warden":
				add = append(add, g9ZuvereHT)
			case "kvg_rumemon":
				add = append(add, g9ShroudAb)
			case "kvg_lasher":
				add = append(add, g9Sapwell)
			}
			add = append(add, g9MoreFor(su)...)
			add = append(add, g9DigAssign(su)...)
			for i := range add {
				if g9HasAb(su, add[i].Key) {
					continue
				}
				a := add[i]
				su.Abilities = append(su.Abilities, &a)
			}
			for _, a := range su.Abilities {
				g9Rework(a)
			}
			if len(su.Abilities) > 0 {
				abByUID[su.ID] = su.Abilities
			}
		}
	}
}

func init() {
	sfAbCustom["grav_snare"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool { return g.g9PlaceFF(e.Owner, x, y) }
	sfAbCustom["decoy"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool { return g.g9Hallucinate(e, a, x, y, t) }
	sfAbCustom["spore_veil"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		g.ab.g9.shrouds = append(g.ab.g9.shrouds, &g9Shroud{Owner: e.Owner, X: x, Y: y, Rad: a.Radius, T0: g.Time, T1: g.Time + a.Dur})
		g.abFXAdd(afxBeve, x, y, x, y, a.Radius, a.Col, 0.8)
		g.snd(sPlasma, x, y, e.Owner)
		return true
	}
	sfAbCustom["sapwell"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool { return g.g9StartSapwell(e, a, x, y) }
}

func g9Desc(a *SFAbility) []string {
	switch a.Key {
	case "grav_snare":
		return []string{fmt.Sprintf("반경 %.1f칸에 %.0f초 동안 중력 함정을 펼침", a.Radius, a.Dur), fmt.Sprintf("안에 든 적 지상 유닛의 이동 속도 %d%% 감소(길은 막지 않음)", int(math.Round((1-g9SnareSpd)*100)))}
	case "decoy":
		// two whole sentences, so each translates as one template (a "%s" count read "(2기)" abroad)
		head := fmt.Sprintf("고른 유닛을 본뜬 미끼 투영체를 %.0f초 동안 띄움", a.Dur)
		if a.Count > 0 {
			head = fmt.Sprintf("고른 유닛을 본뜬 미끼 투영체 %d기를 %.0f초 동안 띄움", a.Count, a.Dur)
		}
		return []string{head, "미끼는 피해를 주지 못하고 쉽게 흩어짐"}
	case "spore_veil":
		return []string{fmt.Sprintf("반경 %.1f칸에 %.0f초 동안 포자 안개를 깖", a.Radius, a.Dur), fmt.Sprintf("안개 속 아군 지상 유닛은 하늘에서 오는 공격에 피해를 %d%%만 받음", int(math.Round(a.Mul*100)))}
	case "sapwell":
		return []string{fmt.Sprintf("가까운 자연 자원(나무·광맥)에서 %.0f초 동안 양분 %.0f을 빨아들여 에너지 %.0f", a.Dur, a.Dmg, a.Drain)}
	case "dig":
		return g9DigDesc(a)
	case "explode":
		return []string{"", ""}
	}
	return g9MoreDesc(a)
}

func (g *Game) g9Update(dt float64) {
	w := &g.ab.g9
	if len(w.ffs) > 0 {
		g.g9UpdateFF()
	}
	if len(w.shrouds) > 0 {
		k := 0
		for _, s := range w.shrouds {
			if g.Time < s.T1 {
				w.shrouds[k] = s
				k++
			}
		}
		w.shrouds = w.shrouds[:k]
	}
	if len(w.attach) > 0 || len(w.missiles) > 0 || len(w.contam) > 0 {
		g.g9UpdateMore(dt)
	}
	for _, e := range g.Kuli {
		s := e.Ab
		if s == nil || e.Dead || e.T != EUnit {
			continue
		}
		if s.Illu && e.Ord != OIdle && e.Ord != OMove && e.Ord != OAttack && e.Ord != OAttackMove {
			e.Ord, e.Path = OIdle, nil
		}
		if s.Bur != burUp {
			g.g9DigStep(e, s, dt)
		}
		if s.ConsT > 0 {
			g.g9SapwellStep(e, s, dt)
		}
	}
}

func (g *Game) g9PlaceFF(owner int, x, y float64) bool {
	if !g.Map.In(int(x), int(y)) {
		return false
	}
	f := &g9FF{Owner: owner, X: x, Y: y, Rad: ffRad, T0: g.Time, T1: g.Time + ffDur}
	g.ab.g9.ffs = append(g.ab.g9.ffs, f)
	g.g9SnareTick(f)
	g.snd(sChime, x, y, owner)
	return true
}

// g9SnareTick slows the enemy ground units inside a gravity snare.
func (g *Game) g9SnareTick(f *g9FF) {
	if f.Owner < 0 || f.Owner >= len(g.P) {
		return
	}
	p := g.P[f.Owner]
	g.near(f.X, f.Y, f.Rad+1, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.In == 0 && !o.Flies() && !o.IsShip() && o.Owner >= 0 && p.Enemy(o.Owner) &&
			math.Hypot(o.X-f.X, o.Y-f.Y) <= f.Rad+unitRadius(o)*0.3 {
			g.abMods(o, &SFAbility{Spd: g9SnareSpd, Dur: 0.5})
		}
		return false
	})
}

func (g *Game) g9PushOut(o *Ent, cx, cy float64) {
	m := g.Map
	dx, dy := o.X-cx, o.Y-cy
	l := math.Hypot(dx, dy)
	if l < 0.05 {
		a := float64(o.ID%16) * math.Pi / 8
		dx, dy, l = math.Cos(a), math.Sin(a), 1
	}
	dx, dy = dx/l, dy/l
	for _, turn := range []float64{0, 0.6, -0.6, 1.3, -1.3, 2.2, -2.2, math.Pi} {
		ux, uy := dx*math.Cos(turn)-dy*math.Sin(turn), dx*math.Sin(turn)+dy*math.Cos(turn)
		for s := 0.2; s < 4.5; s += 0.2 {
			nx, ny := o.X+ux*s, o.Y+uy*s
			if !m.In(int(nx), int(ny)) {
				break
			}
			if m.Passable(int(nx), int(ny), false) && math.Hypot(nx-cx, ny-cy) >= ffRad*0.95 {
				o.X, o.Y = nx, ny
				o.Path = nil
				if o.Ord == OMove {
					g.pathTo(o, o.GoalX, o.GoalY)
				}
				return
			}
		}
	}
	if fx, fy, ok := m.FreeNear(int(o.X), int(o.Y), false); ok {
		o.X, o.Y, o.Path = float64(fx)+0.5, float64(fy)+0.5, nil
	}
}

func (g *Game) g9UpdateFF() {
	w := &g.ab.g9
	k := 0
	for _, f := range w.ffs {
		if g.Time < f.T1 {
			g.g9SnareTick(f)
			w.ffs[k] = f
			k++
			continue
		}
		g.g9RemoveFF(f)
	}
	for i := k; i < len(w.ffs); i++ {
		w.ffs[i] = nil
	}
	w.ffs = w.ffs[:k]
}

func (g *Game) g9RemoveFF(f *g9FF) {
	m := g.Map
	if m.ff == nil {
		return
	}
	for _, i := range f.tiles {
		if int(i) < len(m.ff) && m.ff[i] > 0 {
			m.ff[i]--
		}
	}
	f.tiles = nil
}

func (g *Game) g9PickUnit(e *Ent, x, y float64) *Ent {
	p := g.P[e.Owner]
	var best *Ent
	bd := 1.3
	g.near(x, y, 2, func(o *Ent) bool {
		if o.T != EUnit || o.Dead || o.In != 0 || o.Owner < 0 || o.IsHerd() || !g.VisibleTo(p, o) {
			return false
		}
		if d := math.Hypot(o.X-x, o.Y-y) - unitRadius(o)*0.5; d < bd {
			best, bd = o, d
		}
		return false
	})
	return best
}

func (g *Game) g9Hallucinate(e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
	src := t
	if src == nil || src.Dead {
		src = g.g9PickUnit(e, x, y)
	}
	if src == nil || src.U == nil || abBig(src) || src.Ab != nil && src.Ab.Illu || src.IsShip() {
		if e.Owner == g.Human {
			g.msg("미끼로 본뜰 유닛을 고르세요(영웅·초대형·배 제외).", hexc(0xff9070))
		}
		return false
	}
	n := a.Count
	if n == 0 {
		n = 2
		if unitRadius(src) > 0.45 {
			n = 1
		}
	}
	bx, by := src.X, src.Y
	if g.P[e.Owner].Enemy(src.Owner) {
		bx, by = e.X, e.Y
	}
	for i := 0; i < n; i++ {
		ang := src.Dir + math.Pi/2 + float64(i)*math.Pi
		d := unitRadius(src)*2 + 0.35
		sx, sy := bx+math.Cos(ang)*d, by+math.Sin(ang)*d
		if !src.U.Fly && !g.Map.Passable(int(sx), int(sy), false) {
			if fx, fy, ok := g.Map.FreeNear(int(bx), int(by), false); ok {
				sx, sy = float64(fx)+0.5, float64(fy)+0.5
			}
		}
		o := g.SpawnUnit(e.Owner, src.U.ID, sx, sy)
		if o == nil {
			continue
		}
		so := g.abSt(o)
		so.Illu, so.Energy = true, 0
		o.Expire = g.Time + a.Dur
		o.Dir = src.Dir
		g.FX = append(g.FX, &FX{X: o.X, Y: o.Y, Dur: 0.6, Kind: 5, Col: a.Col})
	}
	g.abFXAdd(afxBeam, e.X, e.Y, src.X, src.Y, 0, a.Col, 0.5)
	g.snd(sChime, e.X, e.Y, e.Owner)
	return true
}

func (g *Game) g9IlluPop(e *Ent) {
	z := 0.4
	if e.Flies() {
		z = airAltitude(e, 0)
	}
	g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Z: z, Dur: 0.5, Kind: 5, Col: hexc(0x9ad0ff)})
	g.removeQuiet(e)
}

func (g *Game) g9DmgMul(a, t *Ent) float64 {
	if a.Ab != nil && a.Ab.Illu {
		return 0
	}
	if t.T != EUnit || t.Flies() || a.T != EUnit || !a.Flies() || t.Owner < 0 {
		return 1
	}
	for _, s := range g.ab.g9.shrouds {
		if g.Allied(s.Owner, t.Owner) && math.Hypot(t.X-s.X, t.Y-s.Y) <= s.Rad {
			return g9ShroudAb.Mul
		}
	}
	return 1
}

// g9SapwellSource: 2.5.2-public.10 draws from a nearby natural resource (tree, deposit) instead of an own building.
func g9SapwellSource(o *Ent) bool {
	return o.T == ENature && !o.Dead && o.Amount >= 1 && o.NK != NRelic && o.NK != NSheep && o.NK != NDeer && o.NK != NBoar && o.NK != NCarcass && o.NK != NMonument && o.NK != NFish
}

func (g *Game) g9StartSapwell(e *Ent, a *SFAbility, x, y float64) bool {
	var b *Ent
	bd := 2.0
	g.near(x, y, 4, func(o *Ent) bool {
		if !g9SapwellSource(o) || o.Amount < a.Dmg*0.25 {
			return false
		}
		if d := math.Hypot(o.X-x, o.Y-y); d < bd {
			b, bd = o, d
		}
		return false
	})
	if b == nil {
		if e.Owner == g.Human {
			g.msg("양분을 빨아들일 자원(나무·광맥)을 고르세요.", hexc(0xff9070))
		}
		return false
	}
	s := g.abSt(e)
	s.ConsB, s.ConsT = b.ID, g.Time+a.Dur
	g.snd(sConvert, b.X, b.Y, e.Owner)
	return true
}

func (g *Game) g9SapwellStep(e *Ent, s *AbState, dt float64) {
	a := abFind(e, "sapwell")
	b := g.E(s.ConsB)
	if a == nil || b == nil || b.Dead || b.T != ENature || b.Amount < 1 || g.Time >= s.ConsT || math.Hypot(b.X-e.X, b.Y-e.Y) > a.Range+4 {
		s.ConsT, s.ConsB = 0, 0
		return
	}
	b.Amount = math.Max(0, b.Amount-a.Dmg/a.Dur*dt)
	s.Energy = math.Min(abEMax, s.Energy+a.Drain/a.Dur*dt)
}

func g9HasAb(su *SFUnit, key string) bool {
	for _, a := range su.Abilities {
		if a.Key == key {
			return true
		}
	}
	return false
}
