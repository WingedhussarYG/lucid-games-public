package main

import (
	"fmt"
	"math"
)

type g9Attach struct {
	Owner, Caster, Tgt int
	Key                string
	Rad, DPS           float64
	Only               int
	T0, T1             float64
	Col                RGB
}

type g9Missile struct {
	Owner, Caster, Tgt int
	X, Y, Z            float64
	Dmg, Rad           float64
	T1                 float64
	Col                RGB
}

var (
	g9Restore = SFAbility{Key: "restoration", Name: "항목", Kind: AbCustom, Tgt: AtAlly, Energy: 50, Cool: 1, Range: 6,
		Col: hexc(0x90ffd0)}
	g9Seeker = SFAbility{Key: "seeker_missile", Name: "항목", Kind: AbCustom, Tgt: AtEnemy, Energy: 125, Cool: 1, Range: 9, Radius: 2, Dmg: 100, Dur: 15,
		Col: hexc(0xffb040)}
	g9Contam = SFAbility{Key: "contaminate", Name: "항목", Kind: AbCustom, Tgt: AtGround, Energy: 125, Cool: 1, Range: 3, Dur: 30,
		Col: hexc(0x9ad040)}
)

func g9MoreFor(su *SFUnit) []SFAbility {
	switch su.Key {
	case "subu_medic":
		return []SFAbility{g9Restore}
	case "subu_kapide":
		return []SFAbility{g9Seeker}
	case "kvg_tomogeg", "kvg_mecha_tomogeg":
		return []SFAbility{g9Contam}
	}
	return nil
}

func g9Rework(a *SFAbility) {
	switch a.Key {
	case "irradiate":
		a.Kind, a.Tgt = AbCustom, AtEnemy
		a.Orig = "세계관"
	case "parasitic_bomb":
		a.Kind, a.Tgt = AbCustom, AtEnemy
		a.Orig = "세계관"
	}
}

func init() {
	attach := func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		if t == nil || t.Dead {
			return false
		}
		g.ab.g9.attach = append(g.ab.g9.attach, &g9Attach{Owner: e.Owner, Caster: e.ID, Tgt: t.ID, Key: a.Key, Rad: a.Radius,
			DPS: a.Dmg / math.Max(0.1, a.Dur), Only: a.Only, T0: g.Time, T1: g.Time + a.Dur, Col: abOrC(a.Col)})
		g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, 0, a.Col, 0.5)
		g.snd(sPlasma, t.X, t.Y, e.Owner)
		return true
	}
	sfAbCustom["irradiate"] = attach
	sfAbCustom["parasitic_bomb"] = attach
	sfAbCustom["restoration"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		if t == nil || !g9HasAilment(g, t) {
			if e.Owner == g.Human {
				g.msg("걷어 낼 약화가 없습니다.", hexc(0xff9070))
			}
			return false
		}
		g.g9Cleanse(t)
		g.abFXAdd(afxBeam, e.X, e.Y, t.X, t.Y, 0, a.Col, 0.5)
		g.abFXAdd(afxPulse, t.X, t.Y, t.X, t.Y, 0.6, a.Col, 0.8)
		g.snd(sChime, t.X, t.Y, e.Owner)
		return true
	}
	sfAbCustom["seeker_missile"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		if t == nil {
			return false
		}
		z := 0.4
		if e.Flies() {
			z = airAltitude(e, 0)
		}
		g.ab.g9.missiles = append(g.ab.g9.missiles, &g9Missile{Owner: e.Owner, Caster: e.ID, Tgt: t.ID, X: e.X, Y: e.Y, Z: z, Dmg: a.Dmg, Rad: a.Radius,
			T1: g.Time + a.Dur, Col: abOrC(a.Col)})
		g.snd(sLaserH, e.X, e.Y, e.Owner)
		return true
	}
	sfAbCustom["contaminate"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool {
		p := g.P[e.Owner]
		var b *Ent
		bd := 1.5
		g.near(x, y, 4, func(o *Ent) bool {
			if o.T != EBuilding || o.Dead || o.Owner < 0 || !p.Enemy(o.Owner) || !o.Built {
				return false
			}
			x0, y0, x1, y1 := bounds(o)
			if d := math.Hypot(math.Max(0, math.Max(x0-x, x-x1)), math.Max(0, math.Max(y0-y, y-y1))); d < bd {
				b, bd = o, d
			}
			return false
		})
		if b == nil {
			if e.Owner == g.Human {
				g.msg("적 건물을 고르세요.", hexc(0xff9070))
			}
			return false
		}
		if g.ab.g9.contam == nil {
			g.ab.g9.contam = map[int]float64{}
		}
		g.ab.g9.contam[b.ID] = g.Time + a.Dur
		g.abFXAdd(afxBeve, b.CX(), b.CY(), b.CX(), b.CY(), float64(b.fw())*0.6, a.Col, 0.8)
		g.snd(sPlasma, b.CX(), b.CY(), e.Owner)
		return true
	}
}

func g9MoreDesc(a *SFAbility) []string {
	switch a.Key {
	case "irradiate":
		return []string{fmt.Sprintf("적 하나에 붙어 %.0f초 동안 둘레 %.1f칸 생체 적에게 피해 %.0f", a.Dur, a.Radius, a.Dmg)}
	case "parasitic_bomb":
		return []string{fmt.Sprintf("공중 적 하나에 붙어 %.0f초 동안 둘레 %.1f칸 공중 적에게 피해 %.0f", a.Dur, a.Radius, a.Dmg)}
	case "restoration":
		return []string{""}
	case "seeker_missile":
		return []string{fmt.Sprintf("적 하나를 %.0f초까지 쫓아가 반경 %.1f칸에 피해 %.0f", a.Dur, a.Radius, a.Dmg)}
	case "contaminate":
		return []string{fmt.Sprintf("적 건물 하나의 생산·연구를 %.0f초 동안 멈춤", a.Dur)}
	}
	return nil
}

func g9HasAilment(g *Game, t *Ent) bool {
	if s := t.Ab; s != nil {
		if s.AtkT > g.Time && s.AtkMul < 1 || s.SpdT > g.Time && s.SpdMul < 1 || s.TakenT > g.Time && s.TakenMul > 1 {
			return true
		}
	}
	if t.StunT > g.Time && !g9InStasis(g, t) {
		return true
	}
	for _, a := range g.ab.g9.attach {
		if a.Tgt == t.ID && g.Time < a.T1 {
			return true
		}
	}
	return false
}

func g9InStasis(g *Game, t *Ent) bool {
	return t.Ab != nil && t.Ab.TakenT > g.Time && t.Ab.TakenMul < 0.2
}

func (g *Game) g9Cleanse(t *Ent) {
	if s := t.Ab; s != nil {
		if s.AtkMul < 1 {
			s.AtkT = 0
		}
		if s.SpdMul < 1 {
			s.SpdT = 0
		}
		if s.TakenMul > 1 {
			s.TakenT = 0
		}
	}
	if !g9InStasis(g, t) {
		t.StunT = 0
	}
	for _, a := range g.ab.g9.attach {
		if a.Tgt == t.ID {
			a.T1 = 0
		}
	}
}

func (g *Game) g9Contaminated(b *Ent) bool {
	t, ok := g.ab.g9.contam[b.ID]
	return ok && g.Time < t
}

func (g *Game) g9UpdateMore(dt float64) {
	w := &g.ab.g9
	k := 0
	for _, a := range w.attach {
		t := g.E(a.Tgt)
		if g.Time >= a.T1 || t == nil || t.Dead {
			continue
		}
		w.attach[k] = a
		k++
		p := g.P[a.Owner]
		var hit []*Ent
		g.near(t.X, t.Y, a.Rad+1, func(o *Ent) bool {
			if o.T == EUnit && !o.Dead && o.In == 0 && o.Owner >= 0 && p.Enemy(o.Owner) && !o.IsHerd() && abOnlyOK(a.Only, o) &&
				math.Hypot(o.X-t.X, o.Y-t.Y) <= a.Rad+unitRadius(o)*0.5 {
				hit = append(hit, o)
			}
			return false
		})
		for _, o := range hit {
			g.abHurt(a.Owner, a.Caster, o, a.DPS*dt)
		}
	}
	for i := k; i < len(w.attach); i++ {
		w.attach[i] = nil
	}
	w.attach = w.attach[:k]
	k = 0
	for _, m := range w.missiles {
		t := g.E(m.Tgt)
		tx, ty, tz := m.X, m.Y, m.Z
		if t != nil && !t.Dead {
			tx, ty, tz = t.X, t.Y, 0.4
			if t.Flies() {
				tz = airAltitude(t, 0)
			}
		}
		d := math.Hypot(tx-m.X, ty-m.Y)
		step := 4.5 * dt
		if d <= math.Max(0.4, step) || t == nil || t.Dead || g.Time >= m.T1 {

			p := g.P[m.Owner]
			ex, ey := m.X, m.Y
			if d <= math.Max(0.4, step) {
				ex, ey = tx, ty
			}
			for _, o := range g.abEnemiesIn(p, ex, ey, m.Rad, OnlyAll, false) {
				g.abHurt(m.Owner, m.Caster, o, m.Dmg)
			}
			g.FX = append(g.FX, &FX{X: ex, Y: ey, Z: tz, Dur: 0.8, Kind: 1})
			g.abFXAdd(afxBeve, ex, ey, ex, ey, m.Rad, m.Col, 0.6)
			g.snd(sExplode, ex, ey, m.Owner)
			continue
		}
		m.X += (tx - m.X) / d * step
		m.Y += (ty - m.Y) / d * step
		m.Z += (tz - m.Z) * math.Min(1, 3*dt)
		w.missiles[k] = m
		k++
	}
	for i := k; i < len(w.missiles); i++ {
		w.missiles[i] = nil
	}
	w.missiles = w.missiles[:k]
	for id, t := range w.contam {
		if g.Time >= t {
			delete(w.contam, id)
		}
	}
}
