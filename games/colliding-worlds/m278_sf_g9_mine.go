package main

import "math"

type SFMine struct {
	Range     float64
	Lock      float64
	Dmg       float64
	DmgSh     float64
	Splash    float64
	SplashDmg float64
	SplashSh  float64
	Cool      float64
}

var g9TapikeMine = SFMine{Range: 5, Lock: 1.07, Dmg: 125, DmgSh: 35, Splash: 1.75, SplashDmg: 40, SplashSh: 25, Cool: 28.57}

var g9Explode = SFAbility{Key: "explode", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Cool: 0.5, Col: hexc(0x9ad040)}

func init() {
	sfAbCustom["explode"] = func(g *Game, e *Ent, a *SFAbility, x, y float64, t *Ent) bool { return g.g9Explode(e) }
}

func (g *Game) g9Explode(e *Ent) bool {
	if e.Dead || e.St == nil {
		return false
	}
	p := g.P[e.Owner]
	rad := math.Max(e.St.Blast, 1) + 0.2
	var hit []*Ent
	g.near(e.X, e.Y, rad+3, func(o *Ent) bool {
		if o.Dead || o.Owner < 0 || !p.Enemy(o.Owner) || o.In != 0 || o.T == ENature {
			return false
		}
		if o.T == EUnit && (o.Flies() || math.Hypot(o.X-e.X, o.Y-e.Y) > rad+unitRadius(o)) {
			return false
		}
		if o.T == EBuilding {
			x0, y0, x1, y1 := bounds(o)
			if math.Hypot(math.Max(0, math.Max(x0-e.X, e.X-x1)), math.Max(0, math.Max(y0-e.Y, e.Y-y1))) > rad {
				return false
			}
		}
		hit = append(hit, o)
		return false
	})
	for _, o := range hit {
		g.dealDamage(e.Owner, e.ID, e.St, o, 1)
	}
	g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.8, Kind: 1})
	g.abFXAdd(afxBeve, e.X, e.Y, e.X, e.Y, rad, hexc(0x9ad040), 0.6)
	g.snd(sExplode, e.X, e.Y, e.Owner)
	g.kill(e, -1)
	return true
}

func (g *Game) g9MineStep(e *Ent, s *AbState, m *SFMine) {
	if s.MineT > g.Time {
		return
	}
	if s.MineT > 0 {
		s.MineT = 0
		g.ab.detT = 0
	}
	p := g.P[e.Owner]
	ok := func(o *Ent) bool {
		return o != nil && !o.Dead && o.T == EUnit && o.In == 0 && o.Owner >= 0 && p.Enemy(o.Owner) && !o.IsHerd() && g.VisibleTo(p, o) &&
			edgeDist(e, o) <= m.Range
	}
	t := g.E(s.MineTgt)
	if s.MineTgt != 0 && ok(t) {
		if g.Time >= s.MineLockT {
			g.g9MineFire(e, s, m, t)
		}
		return
	}

	s.MineTgt = 0
	var best *Ent
	bd := math.Inf(1)
	g.near(e.X, e.Y, m.Range+2, func(o *Ent) bool {
		if ok(o) {
			if d := edgeDist(e, o); d < bd {
				best, bd = o, d
			}
		}
		return false
	})
	if best != nil {
		s.MineTgt, s.MineLockT = best.ID, g.Time+m.Lock
	}
}

func (g *Game) g9MineFire(e *Ent, s *AbState, m *SFMine, t *Ent) {
	dmg := m.Dmg
	if t.Shield > 0 {
		dmg += m.DmgSh
	}
	g.abHurt(e.Owner, e.ID, t, dmg)
	var splash []*Ent
	g.near(t.X, t.Y, m.Splash+2, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.In == 0 && o.ID != t.ID && o.ID != e.ID && o.Owner >= 0 && !o.IsHerd() &&
			math.Hypot(o.X-t.X, o.Y-t.Y) <= m.Splash+unitRadius(o)*0.5 {
			splash = append(splash, o)
		}
		return false
	})
	for _, o := range splash {
		d := m.SplashDmg
		if o.Shield > 0 {
			d += m.SplashSh
		}
		if g.P[e.Owner].Enemy(o.Owner) {
			g.abHurt(e.Owner, e.ID, o, d)
		} else {
			g.g9RawHurt(e.Owner, o, d)
		}
	}
	tz := 0.4
	if t.Flies() {
		tz = airAltitude(t, 0)
	}
	g.ab.fx = append(g.ab.fx, abFX{Kind: afxBeam, X0: e.X, Y0: e.Y, X1: t.X, Y1: t.Y, Z0: 0.2, Z1: tz, T0: g.Time, T1: g.Time + 0.35, Col: hexc(0xffb050)})
	g.FX = append(g.FX, &FX{X: t.X, Y: t.Y, Z: tz, Dur: 0.7, Kind: 1})
	g.abFXAdd(afxBeve, t.X, t.Y, t.X, t.Y, m.Splash, hexc(0xffb050), 0.5)
	g.snd(sExplode, t.X, t.Y, e.Owner)
	s.MineT, s.MineTgt = g.Time+m.Cool, 0
	g.ab.detT = 0
}

func (g *Game) g9RawHurt(owner int, t *Ent, dmg float64) {
	if t.Dead || t.Owner < 0 || t.St == nil || g.P[t.Owner].Eco.Invincible {
		return
	}
	t.HP -= g.shieldAbsorb(t, dmg*g.abTakenMul(t))
	if t.HP <= 0 {
		g.kill(t, owner)
	}
}
