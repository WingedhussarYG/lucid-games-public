package main

import (
	"fmt"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	SupStrike = iota
	SupBeam
	SupSummon
	SupBuff
	SupStun
	SupSky
)

var supSkyMesh = map[string]func() *Mesh{}

var supSkySpr = map[string]*Sprite{}

const supSkyS = 1.25

type SFSuper struct {
	Key, Name, Desc string
	Bld             BKind
	Age             int
	Cost            Cost
	Cool            float64
	Kind            int
	Dmg             float64
	Radius          float64
	Delay           float64
	Dur             float64
	Count           int
	Unit            string
	Col             RGB
	Sky             string
}

type SupFX struct {
	Kind     int
	Owner    int
	X, Y     float64
	T0, T1   float64
	Dmg, Rad float64
	DX, DY   float64
	Col      RGB
	Done     bool
	Sky      string
}

func sfSupers(p *Player) []SFSuper {
	if p == nil || p.Civ == nil || p.Civ.SF == nil || p.tac {
		return nil // 전술 전투에는 초무기가 없다
	}
	return p.Civ.SF.Supers
}

func supOnMonument(p *Player, s *SFSuper) bool {
	ss := sfSupers(p)
	if s.Bld == BWonder || len(ss) == 0 {
		return false
	}
	top := 0
	for i := range ss {
		top = max(top, ss[i].Age)
	}
	return s.Age >= top
}

func (g *Game) supBld(p *Player, s *SFSuper) *Ent {
	mon := supOnMonument(p, s)
	var alt *Ent
	for _, e := range g.Kuli {
		if e.T != EBuilding || e.Owner != p.ID || !e.Built || e.Dead {
			continue
		}
		if e.BK == s.Bld {
			return e
		}
		if mon && alt == nil && e.BK == BWonder {
			alt = e
		}
	}
	return alt
}

func (g *Game) SuperState(p *Player, s *SFSuper) (ok bool, why string, left float64) {
	if p.Age < s.Age {
		return false, p.AgeName(s.Age) + " 필요", 0
	}
	if g.supBld(p, s) == nil {
		if supOnMonument(p, s) {
			return false, fmt.Sprintf("%s 또는 %s 필요", bldNameFor(p, s.Bld), bldNameFor(p, BWonder)), 0
		}
		return false, bldNameFor(p, s.Bld) + " 필요", 0
	}
	t, has := p.SupT[s.Key]
	if !has {
		return false, "충전 중", s.Cool
	}
	if left = t - g.Time; left > 0 {
		return false, "충전 중", left
	}
	if !p.CanAfford(s.Cost) {
		return false, "자원 부족", 0
	}
	return true, "", 0
}

func (g *Game) updateSupers(dt float64) {
	for _, p := range g.P {
		ss := sfSupers(p)
		if len(ss) == 0 {
			continue
		}
		for i := range ss {
			s := &ss[i]
			if _, ok := p.SupT[s.Key]; ok || g.supBld(p, s) == nil {
				continue
			}
			if p.SupT == nil {
				p.SupT = map[string]float64{}
			}
			p.SupT[s.Key] = g.Time + s.Cool
		}
	}
	k := 0
	for _, f := range g.Sup {
		g.stepSupFX(f, dt)
		if !f.Done {
			g.Sup[k] = f
			k++
		}
	}
	g.Sup = g.Sup[:k]
}

func (g *Game) stepSupFX(f *SupFX, dt float64) {
	switch f.Kind {
	case SupStrike:
		if g.Time >= f.T1 {
			g.supHit(f.Owner, f.X, f.Y, f.Rad, f.Dmg, 1)
			g.FX = append(g.FX, &FX{X: f.X, Y: f.Y, Dur: 1.1, Kind: 4, Col: f.Col})
			g.addScorch(f.X, f.Y, f.Rad*0.8)
			g.snd(sExplode, f.X, f.Y, f.Owner)
			f.Done = true
		}
	case SupBeam:
		if g.Time < f.T0 {
			return
		}
		f.X += f.DX * dt
		f.Y += f.DY * dt
		g.supHit(f.Owner, f.X, f.Y, f.Rad, f.Dmg*dt, 0)
		if int(g.Time*4) != int((g.Time-dt)*4) {
			g.addScorch(f.X, f.Y, f.Rad*0.6)
		}
		if g.Time >= f.T1 {
			f.Done = true
		}
	case SupSky:
		if g.Time >= f.T1 {
			f.Done = true
		}
	default:
		f.Done = true
	}
}

func (g *Game) supHit(owner int, x, y, rad, dmg float64, fall float64) {
	p := g.P[owner]
	for _, e := range g.Kuli {
		if e.Dead || e.T == ENature || e.Owner < 0 || !p.Enemy(e.Owner) || e.In != 0 {
			continue
		}
		d := math.Hypot(e.CX()-x, e.CY()-y) - float64(e.fw())*0.35
		if d > rad {
			continue
		}
		f := 1.0
		if fall > 0 && rad > 0 {
			f = 1 - 0.5*math.Max(0, d)/rad
		}
		if g.P[e.Owner].Eco.Invincible {
			continue
		}
		e.HP -= g.shieldAbsorb(e, dmg*f)
		if e.HP <= 0 {
			g.kill(e, owner)
		}
	}
}

func (g *Game) FireSuper(p *Player, key string, x, y float64) bool {
	ss := sfSupers(p)
	var s *SFSuper
	for i := range ss {
		if ss[i].Key == key {
			s = &ss[i]
		}
	}
	if s == nil {
		return false
	}
	if ok, _, _ := g.SuperState(p, s); !ok || !p.Pay(s.Cost) {
		return false
	}
	p.SupT[s.Key] = g.Time + s.Cool
	n := max(1, s.Count)
	col := s.Col
	if col == (RGB{}) {
		col = hexc(0xffc060)
	}
	switch s.Kind {
	case SupStrike:
		rad := s.Radius
		if n > 1 {
			rad = math.Max(1.2, s.Radius*0.45)
		}
		for i := 0; i < n; i++ {
			hx, hy := x, y
			if n > 1 {
				a, d := g.rng.Float64()*2*math.Pi, math.Sqrt(g.rng.Float64())*s.Radius*0.75
				hx, hy = x+math.Cos(a)*d, y+math.Sin(a)*d
			}
			g.Sup = append(g.Sup, &SupFX{Kind: SupStrike, Owner: p.ID, X: hx, Y: hy, T0: g.Time, T1: g.Time + s.Delay + float64(i)*0.18, Dmg: s.Dmg, Rad: rad, Col: col})
		}
	case SupBeam:

		dx, dy := 1.0, 0.0
		if b := g.supBld(p, s); b != nil {
			if d := math.Hypot(x-b.CX(), y-b.CY()); d > 0.1 {
				dx, dy = (x-b.CX())/d, (y-b.CY())/d
			}
		}
		dur := math.Max(1, s.Dur)
		sp := s.Radius * 2.2 / dur * 2
		g.Sup = append(g.Sup, &SupFX{Kind: SupBeam, Owner: p.ID, X: x - dx*sp*dur/2, Y: y - dy*sp*dur/2, T0: g.Time + s.Delay, T1: g.Time + s.Delay + dur,
			Dmg: s.Dmg, Rad: s.Radius, DX: dx * sp, DY: dy * sp, Col: col})
	case SupSummon:
		uid := 0
		for _, su := range p.Civ.SF.Units {
			if su.Key == s.Unit && su.U != nil {
				uid = su.ID
			}
		}
		if uid == 0 {
			return false
		}
		for i := 0; i < n; i++ {
			a := float64(i) * 2.4
			d := 0.6 * math.Sqrt(float64(i))
			e := g.SpawnUnit(p.ID, uid, x+math.Cos(a)*d, y+math.Sin(a)*d)
			if e == nil {
				continue
			}
			if s.Dur > 0 {
				e.Expire = g.Time + s.Delay + s.Dur
			}
			g.FX = append(g.FX, &FX{X: e.X, Y: e.Y, Dur: 0.6, Kind: 5, Col: col})
		}
	case SupStun:
		for _, e := range g.Kuli {
			if e.Dead || e.T == ENature || e.Owner < 0 || !p.Enemy(e.Owner) {
				continue
			}
			if s.Radius > 0 && math.Hypot(e.CX()-x, e.CY()-y) > s.Radius {
				continue
			}
			e.StunT = g.Time + s.Delay + s.Dur
			e.Moving = false
		}
		g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 1.2, Kind: 5, Col: col})
	case SupBuff:
		mul := s.Dmg
		if mul <= 0 {
			mul = 1.3
		}
		for _, e := range g.Kuli {
			if e.T == EUnit && !e.Dead && e.Owner == p.ID && math.Hypot(e.CX()-x, e.CY()-y) <= s.Radius {
				e.BuffT, e.BuffMul = g.Time+s.Dur, mul
			}
		}
		g.FX = append(g.FX, &FX{X: x, Y: y, Dur: 0.8, Kind: 5, Col: col})
	}
	if s.Sky != "" {
		end := s.Delay + math.Min(math.Max(s.Dur, 2), 8) + 2.5
		if s.Kind == SupStrike {
			end = s.Delay + 0.18*float64(n) + 3
		}
		g.Sup = append(g.Sup, &SupFX{Kind: SupSky, Owner: p.ID, X: x, Y: y, T0: g.Time, T1: g.Time + end, Col: col, Sky: s.Sky})
	}
	if p.ID == g.Human {
		g.msg(fmt.Sprintf("%s 발동!", s.Name), col.Mix(hexc(0xffffff), 0.4))
	} else {
		for _, q := range g.P {
			if q.ID == g.Human && q.Enemy(p.ID) {
				g.msg(fmt.Sprintf("적이 %s을(를) 사용했습니다!", s.Name), hexc(0xff9070))
			}
		}
	}
	return true
}

func (a *AI) aiSupers(g *Game, p *Player, s *aiState) {
	ss := sfSupers(p)
	if len(ss) == 0 || a.tick%10 != 0 {
		return
	}
	for i := range ss {
		sp := &ss[i]
		if ok, _, _ := g.SuperState(p, sp); !ok {
			continue
		}
		var x, y float64
		found := false
		switch sp.Kind {
		case SupSummon, SupBuff:

			best := 0
			for _, e := range s.mil {
				if e.Ord != OAttack && e.Ord != OAttackMove {
					continue
				}
				n := 0
				for _, o := range s.mil {
					if math.Hypot(o.X-e.X, o.Y-e.Y) < 5 {
						n++
					}
				}
				if n > best {
					best, x, y = n, e.X, e.Y
				}
			}
			found = best >= 4
		default:
			x, y, found = g.enemyCluster(p, math.Max(2, sp.Radius))
		}
		if found {
			g.FireSuper(p, sp.Key, x, y)
		}
	}
}

func (g *Game) enemyCluster(p *Player, rad float64) (float64, float64, bool) {
	var cand []*Ent
	for _, e := range g.Kuli {
		if e.Dead || e.T == ENature || e.Owner < 0 || !p.Enemy(e.Owner) || e.In != 0 {
			continue
		}
		if p.Visible != nil && !p.NoFog && !p.RevealAll {
			if i := g.Map.I(int(e.CX()), int(e.CY())); i >= 0 && i < len(p.Visible) && !p.Visible[i] {
				continue
			}
		}
		cand = append(cand, e)
	}
	if len(cand) == 0 {
		return 0, 0, false
	}
	sort.Slice(cand, func(i, j int) bool { return cand[i].ID < cand[j].ID })
	step := max(1, len(cand)/80)
	bx, by, bs := 0.0, 0.0, 0.0
	for i := 0; i < len(cand); i += step {
		c := cand[i]
		sc := 0.0
		for _, o := range cand {
			if math.Hypot(o.CX()-c.CX(), o.CY()-c.CY()) <= rad {
				sc += ternF(o.T == EBuilding, 3, 1)
			}
		}
		if sc > bs {
			bx, by, bs = c.CX(), c.CY(), sc
		}
	}
	return bx, by, bs >= 4
}

func (r *Renderer) drawRingAt(dst *ebiten.Image, x, y, R float64, c RGB, a float64) {
	initSFFX()
	rx, ry := r.isoEllipse(x, y, R)
	sx, sy := r.ToScreen(x, y, 0)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-32, -32)
	op.GeoM.Scale(rx*2/64, ry*2/64)
	op.GeoM.Translate(sx, sy)
	op.ColorScale.Scale(float32(c.R*a), float32(c.G*a), float32(c.B*a), float32(a))
	dst.DrawImage(ringImg, op)
}

func (r *Renderer) drawSkyBeam(dst *ebiten.Image, x, y, w float64, c RGB, a float64) {
	sx, sy := r.ToScreen(x, y, 0)
	h := 420 * r.S
	step := math.Max(3, 10*r.S)
	for d := 0.0; d < h; d += step {
		drawSpark(dst, sx, sy-d, w*r.S*(1-0.4*d/h), c, a*(1-0.6*d/h))
	}
	drawSpark(dst, sx, sy, w*2.2*r.S, c, a)
}

func (r *Renderer) drawSupers(dst *ebiten.Image, g *Game) {
	for _, f := range g.Sup {
		switch f.Kind {
		case SupStrike:
			left := f.T1 - g.Time
			pulse := 0.5 + 0.5*math.Sin(g.Time*10)
			r.drawRingAt(dst, f.X, f.Y, f.Rad, f.Col, 0.35+0.4*pulse)
			if left < 0.45 {
				r.drawSkyBeam(dst, f.X, f.Y, 6+10*(0.45-left), f.Col, 0.9)
			}
		case SupBeam:
			if g.Time < f.T0 {
				r.drawRingAt(dst, f.X, f.Y, f.Rad, f.Col, 0.5)
				continue
			}
			r.drawSkyBeam(dst, f.X, f.Y, 10+f.Rad*6, f.Col, 1)
			r.drawRingAt(dst, f.X, f.Y, f.Rad, f.Col, 0.8)
		case SupSky:
			r.drawSupSky(dst, g, f)
		}
	}

	for _, e := range g.Kuli {
		if e.T == EUnit && !e.Dead && e.BuffT > g.Time && e.In == 0 {
			r.drawRingAt(dst, e.X, e.Y, 0.45, hexc(0xffd060), 0.6)
		}
		if e.T == EUnit && !e.Dead && e.StunT > g.Time && e.In == 0 {
			r.drawRingAt(dst, e.X, e.Y, 0.5, hexc(0x80c8ff), 0.5+0.3*math.Sin(g.Time*4))
		}
	}
}

func sfWantsRelics(p *Player) bool {
	if p.Civ.SF == nil {
		return false
	}
	for _, su := range p.Civ.SF.Units {
		if su.NeedRelics > 0 {
			return true
		}
	}
	return false
}

func (r *Renderer) drawSupSky(dst *ebiten.Image, g *Game, f *SupFX) {
	if f.Sky == "kabu_febukav" {
		r.drawV17NanoDome(dst, g, f)
		return
	}
	mk := supSkyMesh[f.Sky]
	if mk == nil {
		return
	}
	s := supSkySpr[f.Sky]
	if s == nil {
		s = RenderMesh(mk(), supSkyS, false, 0)
		supSkySpr[f.Sky] = s
	}
	a := math.Min(1, math.Min(g.Time-f.T0, f.T1-g.Time))
	if a <= 0 {
		return
	}
	const alt = 6.5
	bob := 0.12 * math.Sin(g.Time*0.9)
	k := r.S / supSkyS
	gx, gy := r.ToScreen(f.X, f.Y, 0)
	off := alt * isoZ * r.S * 0.35
	drawShadowBlob(dst, gx+off, gy+off*0.15, float64(s.W)*k*0.42, float64(s.H)*k*0.2, 0.3*a)

	sx, sy := r.ToScreen(f.X, f.Y, alt+bob)
	for t := 0.0; t <= 1; t += 0.08 {
		drawSpark(dst, sx, sy+(gy-sy)*t, (6+6*t)*r.S, f.Col, 0.32*a)
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-s.AX, -s.AY)
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(sx, sy)
	op.ColorScale.ScaleAlpha(float32(a * 0.92))
	dst.DrawImage(s.Img, op)
}
