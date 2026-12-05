package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var r24zMorphSec = map[string]float64{
	"kvg_vigaboz": 20, "kvg_donoze": 12, "kvg_luguri": 25, "kvg_dekudom": 34, "kvg_tomogeg": 17, "kvg_bombardwing": 40, "kvg_seduvag": 40,
}

const (
	r24zDurKey    = "_r24z_morph_dur"
	r24zPulseN    = 6
	r24zSprBase   = 7724000
	r24zSizeStep  = 0.15
	r24zSizeSteps = 24
)

func r24zMorphDur(p *Player, a *SFAbility, target *SFUnit, dur float64) float64 {
	if a == nil || target == nil || target.U == nil || !strings.HasPrefix(a.Key, "ith17_evolve_") {
		return dur
	}
	sec, ok := r24zMorphSec[target.Key]
	if !ok {
		return dur
	}
	if p != nil && target.U.Time > 0 {
		bld := target.Bld
		if b, has := ith17MorphBuildings[target.Key]; has {
			bld = b
		}
		sec *= p.TrainTime(target.U, bld) / target.U.Time
	}
	return math.Max(1, sec)
}

func r24zCocooned(g *Game, e *Ent) bool {
	return g != nil && e != nil && e.T == EUnit && !e.Dead && e.U != nil && e.U.FacKey == "kabilavanguard" && e.Ab != nil && e.Ab.Cool[ith17MorphDue] > g.Time
}

func r24zProgress(g *Game, e *Ent) (float64, bool) {
	if !r24zCocooned(g, e) {
		return 0, false
	}
	left := e.Ab.Cool[ith17MorphDue] - g.Time
	dur := e.Ab.Cool[r24zDurKey]
	if dur < left {
		dur = left
		e.Ab.Cool[r24zDurKey] = dur
	}
	if dur <= 0 {
		return 1, true
	}
	return clamp01(1 - left/dur), true
}

func r24zTarget(e *Ent) *SFUnit {
	if e == nil || e.Ab == nil {
		return nil
	}
	return sfUnitByID[int(e.Ab.Cool[ith17MorphUID])]
}

func init() {

	ith17Set("kvg_tomogeg kvg_mecha_tomogeg", SFAbility{Key: "r24z_detector", Name: "항목", Kind: AbCustom, Tgt: AtSelf, Passive: true, Radius: 11, Col: abcCloak,
		Desc: ""})
	sfTickHooks = append(sfTickHooks, func(g *Game, dt float64) {
		for _, e := range g.Kuli {
			if e.T != EUnit || e.Dead || e.Ab == nil || e.Ab.Cool == nil {
				continue
			}
			if _, ok := e.Ab.Cool[r24zDurKey]; !ok {
				if r24zCocooned(g, e) {
					e.Ab.Cool[r24zDurKey] = e.Ab.Cool[ith17MorphDue] - g.Time + dt
					e.Anim, e.Moving = 0, false
				}
			} else if !r24zCocooned(g, e) {
				delete(e.Ab.Cool, r24zDurKey)
			}
		}
	})
}

var r24zSpanCache = map[int]float64{}

func r24zSpan(su *SFUnit) float64 {
	if su == nil {
		return 0
	}
	if v, ok := r24zSpanCache[su.ID]; ok {
		return v
	}
	v := sfR24Span(su) * sfDisplaySize(su)
	r24zSpanCache[su.ID] = v
	return v
}

func r24zCocoonSize(e *Ent) (float64, int) {
	s := 0.75
	if ith17Key(e) != ith17Grub {
		a, b := r24zSpan(sfUnitByID[e.U.ID]), r24zSpan(r24zTarget(e))
		if b == 0 {
			b = a
		}
		s = 0.62 * (a + b) / 2
		if e.Flies() {
			s = 0.4 * (a + b) / 2
		}
	}
	i := int(math.Round(s / r24zSizeStep))
	i = max(4, min(r24zSizeSteps, i))
	return float64(i) * r24zSizeStep, i
}

func r24zCocoonTop(e *Ent, size float64) float64 {
	if e.Flies() {
		return size * 0.56
	}
	return size * 1.02
}

func r24zCocoonMesh(pc RGB, air bool, size float64, fr int) *Mesh {
	m := NewMesh()
	m.Unit = true
	f := sfByKey["kabilavanguard"]
	c := &SFCtx{F: f, PC: pc, Frame: fr}
	if f != nil {
		p := f.Pal
		c.Main, c.Sec, c.Acc, c.Metal, c.Glow, c.Dark = p.Main, p.Sec, p.Acc, p.Metal, p.Glow, p.Dark
	}
	ph := float64(fr) / r24zPulseN
	if air {
		r24zCocoonAir(m, c, ph)
	} else {
		r24zCocoonGround(m, c, ph)
	}
	m.Transform(func(p V3) V3 { return p.Mul(size) })
	return m
}

func (r *Renderer) r24zCocoonSprite(g *Game, e *Ent, zb int) *Sprite {
	p := g.P[e.Owner]
	size, si := r24zCocoonSize(e)
	air := e.Flies()
	fr := int(math.Mod(r.clock*3.2+float64(e.ID)*0.37, r24zPulseN))
	id := r24zSprBase + si*2 + ternI(air, 1, 0)
	k := sprKey{k: 0, id: -int32(id), civ: int16(p.Civ.Index), col: int8(p.ColorIdx), fr: int8(fr), zb: int8(zb)}
	s := r.sprite(k, func() *Mesh { return r24zCocoonMesh(p.Color, air, size, fr) }, false)
	if s == nil {
		for i := 0; i < r24zPulseN; i++ {
			k.fr = int8(i)
			if s2, ok := r.sprites[k]; ok {
				return s2
			}
		}
	}
	return s
}

func (r *Renderer) r24zGauge(dst *ebiten.Image, g *Game, e *Ent, dark bool) {
	if dark {
		return
	}
	if e.Sel && e.T == EUnit && e.Owner >= 0 && g.Allied(e.Owner, g.Human) {
		if dr := abDetectR(e); dr > 0 {
			r.drawWorldCircle(dst, e.X, e.Y, dr, color.NRGBA{255, 214, 110, 150}, 1.4)
		}
	}
	frac, ok := r24zProgress(g, e)
	if !ok {
		return
	}
	size, _ := r24zCocoonSize(e)
	z := 0.0
	if e.Flies() {
		z = airAltitude(e, r.clock)
	}
	sx, sy := r.ToScreen(e.X, e.Y, z+r24zCocoonTop(e, size)+0.16)
	w := (22 + 16*size) * r.S
	bh := 4 * r.S
	vector.FillRect(dst, float32(sx-w/2-1), float32(sy-1), float32(w+2), float32(bh+2), color.NRGBA{0, 0, 0, 190}, false)
	vector.FillRect(dst, float32(sx-w/2), float32(sy), float32(w*frac), float32(bh), color.NRGBA{240, 220, 120, 255}, false)
}

func r24zInfo(dst *ebiten.Image, u *UI, g *Game, e *Ent, x, y float64) float64 {
	frac, ok := r24zProgress(g, e)
	if !ok {
		return y
	}
	name := "?"
	if t := r24zTarget(e); t != nil {
		name = tr(t.Name)
	}
	u.text(dst, fmt.Sprintf("고치: %s 변태 중 (%d%%)", name, int(frac*100)), x, y, 13, colGold, alignLeft)
	w := 160 * u.Sc
	vector.FillRect(dst, float32(x), float32(y+19*u.Sc), float32(w), float32(5*u.Sc), color.NRGBA{0, 0, 0, 200}, false)
	vector.FillRect(dst, float32(x), float32(y+19*u.Sc), float32(w*frac), float32(5*u.Sc), color.NRGBA{240, 220, 120, 255}, false)
	if e.Owner == g.Human {
		br := rect{x + w + 10*u.Sc, y + 1*u.Sc, 92 * u.Sc, 24 * u.Sc}
		if u.button(dst, br, "변태 취소", true) {
			g.r24zCancel(e)
		} else if u.hover(br) {
			u.tooltip = append(u.tooltip[:0], "")
		}
	}
	return y + 28*u.Sc
}

func r24zRefund(g *Game, e *Ent) Cost {
	t := r24zTarget(e)
	if t == nil || t.U == nil || e.U == nil {
		return Cost{}
	}
	p := g.P[e.Owner]
	cost := p.UnitCost(t.U)
	if ith17Key(e) == ith17Grub {
		return cost
	}
	if abFind(e, "ith17_evolve_"+t.Key) == nil {
		return Cost{}
	}
	c := p.UnitCost(e.U)
	return Cost{F: math.Max(0, cost.F-c.F), W: math.Max(0, cost.W-c.W), G: math.Max(0, cost.G-c.G), S: math.Max(0, cost.S-c.S)}
}

func (g *Game) r24zCancel(e *Ent) bool {
	if !r24zCocooned(g, e) {
		return false
	}
	g.P[e.Owner].Refund(r24zRefund(g, e))
	due := e.Ab.Cool[ith17MorphDue]
	delete(e.Ab.Cool, ith17MorphDue)
	delete(e.Ab.Cool, ith17MorphUID)
	delete(e.Ab.Cool, r24zDurKey)
	if e.StunT <= due+0.01 {
		e.StunT = g.Time
	}
	for i := range g.ab.fx {
		if f := &g.ab.fx[i]; f.Kind == afxPulse && f.T1 > g.Time && math.Abs(f.T1-due) < 0.01 && f.X0 == e.X && f.Y0 == e.Y {
			f.T1 = g.Time
		}
	}
	e.Ord, e.Moving = OIdle, false
	g.updatePop()
	if e.Owner == g.Human {
		g.msg("변태를 취소했습니다: 원래 유닛으로 돌아오고 자원을 돌려받습니다.", hexc(0xc8e0a0))
	}
	return true
}

func r24zDetectLabel(e *Ent) string {
	if e == nil || e.T != EUnit || e.Dead {
		return ""
	}
	if r := abDetectR(e); r > 0 {
		return fmt.Sprintf("탐지기 · 반경 %.0f칸", r)
	}
	return ""
}

func r24zNameBadge(dst *ebiten.Image, u *UI, e *Ent, x, y float64) {
	s := r24zDetectLabel(e)
	if s == "" {
		return
	}
	nw, _ := u.measure(e.Name(), 17, true)
	w, _ := u.measure(s, 13, true)
	bx := x + nw + 14*u.Sc
	vector.FillRect(dst, float32(bx), float32(y+1*u.Sc), float32(w+14*u.Sc), float32(21*u.Sc), color.NRGBA{70, 52, 12, 235}, false)
	vector.StrokeRect(dst, float32(bx), float32(y+1*u.Sc), float32(w+14*u.Sc), float32(21*u.Sc), float32(1.2*u.Sc), color.NRGBA{255, 214, 110, 255}, false)
	u.textB(dst, s, bx+7*u.Sc, y+3*u.Sc, 13, colGold, alignLeft)
}
