package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	shDelay = 5.0
	shBase  = 1.5
	shPct   = 0.025
	bioPct  = 0.004
	bioMin  = 0.27
	g6Step  = 0.2
)

const (
	g6Guard uint8 = 1 << iota
	g6Boost
)

const (
	g6FShield uint8 = 1 << iota
	g6FBio
	g6FGuard
	g6FPower
)

type sfG6State struct {
	acc  float64
	gens map[int][]*Ent
	pows map[int][]*Ent
	fac  map[*Player]uint8
	powK map[*Player]BKind
}

func sfShieldFac(p *Player) bool {
	return p != nil && p.Civ != nil && p.Civ.SF != nil && p.Civ.SF.Key == "irkein"
}

func sfBioFac(p *Player) bool {
	return p != nil && p.Civ != nil && p.Civ.SF != nil && (p.Civ.SF.Key == "kabilavanguard" || p.Civ.SF.Key == "kabilafleet")
}

func g6FacFlags(p *Player) uint8 {
	var f uint8
	if sfShieldFac(p) {
		f |= g6FShield
	}
	if sfBioFac(p) {
		f |= g6FBio
	}
	if sfGuardFac(p) {
		f |= g6FGuard
	}
	if sfPowerGenFac(p) {
		f |= g6FPower
	}
	return f
}

func sfShieldSplit(p *Player, s *Stats) {
	if s == nil || s.HP <= 1 || !sfShieldFac(p) {
		return
	}
	s.Shield = math.Floor(s.HP / 2)
	s.HP -= s.Shield
}

func (g *Game) shieldMax(e *Ent) (float64, int) {
	if e == nil || e.St == nil || e.T == ENature {
		return 0, 0
	}
	if e.St.Shield > 0 {
		return e.St.Shield, 1
	}
	if e.g6&g6Guard != 0 || e.Shield > 0 {
		return e.St.HP * genShFrac, 2
	}
	return 0, 0
}

func (g *Game) shieldAbsorb(t *Ent, dmg float64) float64 {
	if t == nil || dmg <= 0 {
		return dmg
	}
	t.HitT = g.Time
	if t.Shield <= 0 || t.St == nil {
		return dmg
	}
	part := 0.0
	switch {
	case t.St.Shield > 0:
		part = dmg
	case t.g6&g6Guard != 0:
		part = dmg * genAbsorb
	default:
		return dmg
	}
	a := math.Min(t.Shield, part)
	t.Shield -= a
	t.shT = g.Time
	return dmg - a
}

func (g *Game) updateG6(dt float64) {
	x := &g.g6
	x.acc += dt
	if x.acc < g6Step {
		return
	}
	dt, x.acc = x.acc, 0
	if x.fac == nil {
		x.fac, x.gens, x.pows, x.powK = map[*Player]uint8{}, map[int][]*Ent{}, map[int][]*Ent{}, map[*Player]BKind{}
	}
	any := uint8(0)
	for _, p := range g.P {
		f := g6FacFlags(p)
		x.fac[p] = f
		any |= f
		x.powK[p] = sfPowerGenKind(p)
	}
	if any == 0 {
		return
	}
	for k := range x.gens {
		x.gens[k] = x.gens[k][:0]
	}
	for k := range x.pows {
		x.pows[k] = x.pows[k][:0]
	}
	if any&(g6FGuard|g6FPower) != 0 {
		for _, e := range g.Kuli {
			if e.Dead || e.Owner < 0 || e.Owner >= len(g.P) {
				continue
			}
			p := g.P[e.Owner]
			if e.T == EUnit {
				shield, power := v17OtherMobileSource(e)
				if shield {
					x.gens[e.Owner] = append(x.gens[e.Owner], e)
				}
				if power {
					x.pows[e.Owner] = append(x.pows[e.Owner], e)
				}
				continue
			}
			if e.T != EBuilding || !e.Built {
				continue
			}
			if x.fac[p]&g6FGuard != 0 && e.BK == sfGuardKind(p) {
				x.gens[e.Owner] = append(x.gens[e.Owner], e)
			}
			if x.fac[p]&g6FPower != 0 && (e.BK == x.powK[p] || e.BK == BRANuclear) {
				x.pows[e.Owner] = append(x.pows[e.Owner], e)
			}
		}
	}
	for _, e := range g.Kuli {
		if e.Dead || e.T == ENature || e.St == nil || e.Owner < 0 || e.Owner >= len(g.P) || e.HP <= 0 {
			continue
		}
		f := x.fac[g.P[e.Owner]]
		e.g6 = 0
		if f == 0 {
			e.Shield = 0
			continue
		}
		cx, cy := e.CX(), e.CY()
		if e.In != 0 {
			if b := g.byID[e.In]; b != nil {
				cx, cy = b.CX(), b.CY()
			}
		}
		if f&g6FGuard != 0 && inRadius(x.gens[e.Owner], cx, cy) {
			e.g6 |= g6Guard
		}
		if f&g6FPower != 0 && e.T == EBuilding && powerBoostK(e.BK) && inRadius(x.pows[e.Owner], cx, cy) {
			e.g6 |= g6Boost
		}

		if mx := e.St.Shield; mx > 0 {
			switch {
			case e.T == EBuilding && !e.Built:
				e.Shield = math.Max(e.Shield, mx*e.Progress)
			case g.Time-e.HitT >= shDelay && e.Shield < mx:
				e.Shield += (shBase + mx*shPct) * dt
			}
			e.Shield = math.Min(e.Shield, mx)
			e.HP = math.Min(e.HP, e.St.HP)
		} else if e.g6&g6Guard != 0 {

			mx := e.St.HP * genShFrac
			if g.Time-e.HitT >= genDelay && e.Shield < mx {
				e.Shield += (genBase + mx*genPct) * dt
			}
			e.Shield = math.Min(e.Shield, mx)
		} else if e.Shield > 0 {

			e.Shield = math.Max(0, e.Shield-e.St.HP*genShFrac*genFade*dt)
		}

		if f&g6FBio != 0 && e.HP < e.St.HP && (e.T == EUnit || e.Built) {
			e.HP = math.Min(e.St.HP, e.HP+math.Max(bioMin, e.St.HP*bioPct)*dt)
		}
	}
}

func inRadius(bs []*Ent, x, y float64) bool {
	for _, b := range bs {
		if math.Hypot(b.CX()-x, b.CY()-y) <= generatorRadius {
			return true
		}
	}
	return false
}

var (
	colShieldP = color.NRGBA{70, 150, 255, 255}
	colShieldG = color.NRGBA{120, 225, 255, 255}
)

func (r *Renderer) drawShieldBar(dst *ebiten.Image, g *Game, e *Ent, sx, sy, w, bh float64) {
	mx, kind := g.shieldMax(e)
	if mx <= 0 {
		return
	}
	h := math.Max(2, bh*0.7)
	y := sy - h - 2
	c := colShieldP
	if kind == 2 {
		c = colShieldG
	}
	vector.FillRect(dst, float32(sx-w/2-1), float32(y-1), float32(w+2), float32(h+2), color.NRGBA{0, 0, 0, 180}, false)
	vector.FillRect(dst, float32(sx-w/2), float32(y), float32(w*clamp01(e.Shield/mx)), float32(h), c, false)
}

func (g *Game) g6Info(dst *ebiten.Image, u *UI, e *Ent, tx, y float64) float64 {
	if mx, kind := g.shieldMax(e); mx > 0 {
		w := 160 * u.Sc
		c := colShieldP
		label := fmt.Sprintf("보호막 %d/%d", int(math.Ceil(e.Shield)), int(mx))
		if kind == 2 {
			c = colShieldG
			label = fmt.Sprintf("방어막 %d/%d", int(math.Ceil(e.Shield)), int(mx))
		}
		vector.FillRect(dst, float32(tx), float32(y-4*u.Sc), float32(w), float32(7*u.Sc), color.NRGBA{10, 20, 50, 255}, false)
		vector.FillRect(dst, float32(tx), float32(y-4*u.Sc), float32(w*clamp01(e.Shield/mx)), float32(7*u.Sc), c, false)
		u.text(dst, label, tx+w+8*u.Sc, y-9*u.Sc, 13, c, alignLeft)
		y += 16 * u.Sc
	}
	if e.T == EBuilding && e.g6&g6Boost != 0 {
		u.text(dst, "발전기 효과 +10%", tx, y-4*u.Sc, 13, colGold, alignLeft)
		y += 18 * u.Sc
	}
	y = g.g6BlightInfo(dst, u, e, tx, y)
	return y
}

func (r *Renderer) drawG6Shields(dst *ebiten.Image, g *Game, items []drawItem) {
	for _, it := range items {
		e := it.e
		if it.dark || e.Dead || e.T == ENature {
			continue
		}
		if e.T == EBuilding && e.Built && e.Owner >= 0 && e.Owner < len(g.P) && sfGuardFac(g.P[e.Owner]) && e.BK == sfGuardKind(g.P[e.Owner]) {
			r.drawGenDome(dst, g, e)
		}
		if e.shT <= 0 || (g.Time-e.shT > 0.45 && !g6ShotGlow) || e.In != 0 {
			continue
		}
		al := 1 - (g.Time-e.shT)/0.45
		if g6ShotGlow {
			al = 0.85
		}
		c := colShieldP
		if e.St != nil && e.St.Shield <= 0 {
			c = colShieldG
		}
		if e.T == EUnit {
			hgt := math.Max(0.8, e.U.SFH) * sfH
			rad := math.Max(0.4, math.Max(e.U.Radius*1.5, hgt*0.6))
			z := hgt * 0.45
			if e.Flies() {
				z += airAltitude(e, r.clock)
			}
			sx, sy := r.ToScreen(e.X, e.Y, z)
			pr := rad * isoHX * math.Sqrt2 * r.S
			vector.FillCircle(dst, float32(sx), float32(sy), float32(pr), color.NRGBA{c.R, c.G, c.B, uint8(55 * al)}, true)
			vector.StrokeCircle(dst, float32(sx), float32(sy), float32(pr), float32(1.6*r.S), color.NRGBA{c.R, c.G, c.B, uint8(210 * al)}, true)
			vector.StrokeCircle(dst, float32(sx-pr*0.2), float32(sy-pr*0.25), float32(pr*0.55), float32(1*r.S), color.NRGBA{255, 255, 255, uint8(90 * al)}, true)
		} else {
			rad := float64(e.fw()) * 0.62
			hk := math.Min(1.1, (0.6+float64(e.Size)*0.55)/rad)
			r.drawDome(dst, e.CX(), e.CY(), rad, hk, color.NRGBA{c.R, c.G, c.B, uint8(45 * al)}, color.NRGBA{c.R, c.G, c.B, uint8(200 * al)}, 1.6)
		}
	}
}

func (r *Renderer) drawDome(dst *ebiten.Image, cx, cy, rad, hk float64, fill, line color.NRGBA, width float64) {
	sx, sy := r.ToScreen(cx, cy, 0)
	a := rad * isoHX * math.Sqrt2 * r.S
	bu := rad * math.Sqrt(2*isoHY*isoHY+isoZ*isoZ*hk*hk) * r.S
	bg := rad * isoHY * math.Sqrt2 * r.S
	var path vector.Path
	const n = 40
	for i := 0; i <= n; i++ {
		t := math.Pi * float64(i) / n
		x, y := sx+a*math.Cos(t), sy-bu*math.Sin(t)
		if i == 0 {
			path.MoveTo(float32(x), float32(y))
		} else {
			path.LineTo(float32(x), float32(y))
		}
	}
	for i := 1; i < n; i++ {
		t := math.Pi + math.Pi*float64(i)/n
		path.LineTo(float32(sx+a*math.Cos(t)), float32(sy-bg*math.Sin(t)))
	}
	path.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	if fill.A > 0 {
		op.ColorScale.ScaleWithColor(fill)
		vector.FillPath(dst, &path, &vector.FillOptions{}, op)
	}
	if line.A > 0 {
		op = &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(line)
		vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: float32(width * r.S)}, op)
	}
}
