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
)

var g9AllCast = map[string]bool{"burrow": true, "explode": true}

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
	g9ForceField = SFAbility{Key: "force_field", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 50, Cool: 0.5, Range: 9, Radius: ffRad, Dur: ffDur,
		Col: hexc(0x7ab8ff)}
	g9ZuvereSentry = SFAbility{Key: "hallucination", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 75, Cool: 1, Range: 9, Dur: illuDur,
		Col: hexc(0x9ad0ff), Est: true}
	g9ZuvereHT = SFAbility{Key: "hallucination", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 100, Cool: 1, Range: 9, Dur: illuDur, Count: 2,
		Col: hexc(0x9ad0ff), Est: true}
	g9ShroudAb = SFAbility{Key: "microbial_shroud", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 75, Cool: 1, Range: 9, Radius: 3, Dur: 11, Mul: 0.5,
		Col: hexc(0x9ab070), Est: true}
	g9Consume = SFAbility{Key: "consume", Name: "항목", Kind: AbCustom, Tgt: AtGround, Cool: 1, Range: 7, Dmg: 200, Dur: 14, Drain: 50,
		Col: hexc(0xb0ff60)}
)

func sfG9Assign() {
	g9InitRadii()
	g9MassiveUID, g9BurUID = map[int]bool{}, map[int]*SFBurrow{}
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
			case "irk_sentry":
				add = append(add, g9ForceField, g9ZuvereSentry)
			case "irk_sage_warden":
				add = append(add, g9ZuvereHT)
			case "kvg_rumemon":
				add = append(add, g9ShroudAb)
			case "kvg_viper":
				add = append(add, g9Consume)
			}
			add = append(add, g9MoreFor(su)...)
			add = append(add, g9BurrowAssign(su)...)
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
	sfAbCustom["force_field"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool { return g.g9PlaceFF(e.Owner, x, y) }
	sfAbCustom["hallucination"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool { return g.g9Hallucinate(e, a, x, y, t) }
	sfAbCustom["microbial_shroud"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		g.ab.g9.shrouds = append(g.ab.g9.shrouds, &g9Shroud{Owner: e.Owner, X: x, Y: y, Rad: a.Radius, T0: g.Time, T1: g.Time + a.Dur})
		g.abFXAdd(afxBeve, x, y, x, y, a.Radius, a.Col, 0.8)
		g.snd(sPlasma, x, y, e.Owner)
		return true
	}
	sfAbCustom["consume"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool { return g.g9StartConsume(e, a, x, y) }
}

func g9Desc(a *SFAbility) []string {
	switch a.Key {
	case "force_field":
		return []string{fmt.Sprintf("땅에 반경 %.1f칸 역장을 %.0f초 동안 세움(땅 유닛이 지나가지 못함)", a.Radius, a.Dur), "항목"}
	case "hallucination":
		n := ""
		if a.Count > 0 {
			n = fmt.Sprintf("%d기", a.Count)
		}
		return []string{fmt.Sprintf("고른 유닛과 똑같은 환상 %s를 %.0f초 동안", n, a.Dur), "", ""}
	case "microbial_shroud":
		return []string{fmt.Sprintf("반경 %.1f칸 장막을 %.0f초 동안", a.Radius, a.Dur), fmt.Sprintf("안의 아군 땅 유닛이 공중 공격에 받는 피해 %d%%", int(math.Round(a.Mul*100)))}
	case "consume":
		return []string{fmt.Sprintf("아군 건물 체력 %.0f을 %.0f초 동안 빨아들여 에너지 %.0f", a.Dmg, a.Dur, a.Drain), "항목"}
	case "burrow":
		return g9BurrowDesc(a)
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
			g.g9BurrowStep(e, s, dt)
		}
		if s.ConsT > 0 {
			g.g9ConsumeStep(e, s, dt)
		}
	}
}

func (g *Game) g9PlaceFF(owner int, x, y float64) bool {
	m := g.Map
	var tiles []int32
	for ty := int(y - ffRad - 1); ty <= int(y+ffRad+1); ty++ {
		for tx := int(x - ffRad - 1); tx <= int(x+ffRad+1); tx++ {
			if !m.In(tx, ty) || math.Hypot(float64(tx)+0.5-x, float64(ty)+0.5-y) > ffRad {
				continue
			}
			i := m.I(tx, ty)
			if m.T[i] == TWater || m.Occ[i] != 0 {
				continue
			}
			tiles = append(tiles, int32(i))
		}
	}
	if len(tiles) == 0 {
		return false
	}
	if m.ff == nil {
		m.ff = make([]uint8, m.W*m.H)
	}
	for _, i := range tiles {
		if m.ff[i] < 255 {
			m.ff[i]++
		}
	}
	f := &g9FF{Owner: owner, X: x, Y: y, Rad: ffRad, T0: g.Time, T1: g.Time + ffDur, tiles: tiles}
	g.ab.g9.ffs = append(g.ab.g9.ffs, f)

	g.near(x, y, ffRad+2, func(o *Ent) bool {
		if o.T != EUnit || o.Dead || o.In != 0 || o.Flies() || o.IsShip() || g9Massive(o) || o.Ab != nil && o.Ab.Bur == burDown {
			return false
		}
		if m.ff[m.I(int(o.X), int(o.Y))] == 0 && math.Hypot(o.X-x, o.Y-y) > ffRad+unitRadius(o)*0.3 {
			return false
		}
		g.g9PushOut(o, x, y)
		return false
	})
	g.snd(sChime, x, y, owner)
	return true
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
		broken := false
		if g.Time < f.T1 {
			g.near(f.X, f.Y, f.Rad+2.5, func(o *Ent) bool {
				if o.T == EUnit && !o.Dead && o.In == 0 && !o.Flies() && g9Massive(o) && math.Hypot(o.X-f.X, o.Y-f.Y) < f.Rad+unitRadius(o)*0.6 {
					broken = true
					return true
				}
				return false
			})
		}
		if g.Time < f.T1 && !broken {
			w.ffs[k] = f
			k++
			continue
		}
		g.g9RemoveFF(f)
		if broken {
			g.FX = append(g.FX, &FX{X: f.X, Y: f.Y, Dur: 0.5, Kind: 5, Col: hexc(0x9ad0ff)})
			g.snd(sPlasma, f.X, f.Y, f.Owner)
		}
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
			g.msg("환상을 만들 유닛을 고르세요(영웅·초대형·배 제외).", hexc(0xff9070))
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

func (g *Game) g9StartConsume(e *Ent, a *SFAbility, x, y float64) bool {
	var b *Ent
	bd := 2.0
	g.near(x, y, 4, func(o *Ent) bool {
		if o.T != EBuilding || o.Dead || !o.Built || o.Owner != e.Owner || isFieldK(o.BK) || wallFam(o.BK) != 0 {
			return false
		}
		x0, y0, x1, y1 := bounds(o)
		d := math.Hypot(math.Max(0, math.Max(x0-x, x-x1)), math.Max(0, math.Max(y0-y, y-y1)))
		if d < bd {
			b, bd = o, d
		}
		return false
	})
	if b == nil || b.HP < a.Dmg+b.St.HP*0.1 {
		if e.Owner == g.Human {
			g.msg("체력이 넉넉한 아군 건물을 고르세요.", hexc(0xff9070))
		}
		return false
	}
	s := g.abSt(e)
	s.ConsB, s.ConsT = b.ID, g.Time+a.Dur
	g.snd(sConvert, b.CX(), b.CY(), e.Owner)
	return true
}

func (g *Game) g9ConsumeStep(e *Ent, s *AbState, dt float64) {
	a := abFind(e, "consume")
	b := g.E(s.ConsB)
	if a == nil || b == nil || b.Dead || g.Time >= s.ConsT || math.Hypot(b.CX()-e.X, b.CY()-e.Y) > a.Range+4 {
		s.ConsT, s.ConsB = 0, 0
		return
	}
	drain := math.Min(a.Dmg/a.Dur*dt, math.Max(0, b.HP-b.St.HP*0.05))
	b.HP -= drain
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
