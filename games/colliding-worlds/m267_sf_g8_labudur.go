package main

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	g8LashKind  = 40
	g8LashFX    = 40
	g8LashDur   = 0.7
	g8LevReload = 2.2
	g8LevTipZ   = -3.75
)

func init() {
	sfAddUnits("kabilavanguard", g8LeviathanPatch)
}

func g8BCStats() (hp, ma, pa, dps, rng float64) {
	t := roleTmpls[RCapital]
	hp, ma, pa, dps, rng = t.hp, t.ma, t.pa, t.atk/t.rel, t.rng
	for _, f := range sfDefs {
		if f.Key != "leonard" {
			continue
		}
		if su := f.byKey["subu_bc"]; su != nil && su.U != nil {
			u := su.U
			hp, ma, pa, rng = u.HP, u.MA, u.PA, u.Rng
			if u.Reload > 0 {
				dps = u.Atk / u.Reload
			}
		}
	}
	return
}

func g8LeviathanPatch(f *SFFaction) {
	su := f.byKey["kvg_leviathan"]
	if su == nil {
		return
	}
	hp, ma, pa, dps, rng := g8BCStats()
	t := roleTmpls[RCapital]
	su.Bld, su.Age = BAirbase, 3
	su.HP = math.Round(hp*2000/550/10) * 10
	su.Arm = [2]float64{ma - 1 - t.ma, pa - 1 - t.pa}
	su.Atk = math.Round(dps * 36 / 50 * g8LevReload)
	su.Rng = rng
	su.AA = 1
	su.Proj, su.ProjCol = g8LashKind, hexc(0xb8f040)
	su.Alt = 0.4 - g8LevTipZ*sfH
	su.Tune = func(u *UnitData) { u.Reload = g8LevReload }
	su.Note = ""
	su.Desc = ""
	if f.BldDesc == nil {
		f.BldDesc = map[BKind]string{}
	}
	if d, ok := f.BldDesc[BSpecB]; ok {
		f.BldDesc[BSpecB] = strings.Replace(d, "궁극 진화(거수·거대 비행체)", "궁극 진화 거수", 1)
	}

}

func g8LevAirbaseDesc(f *SFFaction, d string) string {
	if f == nil || f.Key != "kabilavanguard" || strings.Contains(d, "거대 비행체 생산") {
		return d
	}
	return d + " 원시 진화 단계에는 거대 둥지탑에서 거대 비행체 생산(한 번에 하나)."
}

type g8Lash struct {
	SX, SY, SZ float64
	Air        bool
	Side       float64
}

var g8Lashes = map[*FX]g8Lash{}

func (g *Game) g8LashFire(e, t *Ent) {
	for f := range g8Lashes {
		if f.T >= f.Dur {
			delete(g8Lashes, f)
		}
	}
	su := sfUnitByID[e.U.ID]
	k := sfH
	if su != nil {
		k *= sfDisplaySize(su)
	}
	z := e.U.Alt
	ca, sa := math.Cos(e.Dir), math.Sin(e.Dir)
	head := func(side float64) (float64, float64, float64) {
		return e.X + ca*3.45*k - sa*side*k, e.Y + sa*3.45*k + ca*side*k, z - 0.25*k
	}
	hx, hy, hz := head(0)
	st := e.St
	if t.Flies() && st != nil {
		c := *st
		c.Attacks = map[int]float64{}
		for cl, a := range st.Attacks {
			c.Attacks[cl] = math.Round(a * 0.75)
		}
		st = &c
	}
	g.launch(e.Owner, e.ID, st, hx, hy, hz, t, g8LashKind, 0)
	p := g.Proj[len(g.Proj)-1]
	p.Dur, p.Arc = g8LashDur*0.35, 0
	for i, side := range []float64{0.45, -0.45} {
		sx, sy, sz := head(side)
		f := &FX{X: p.TX, Y: p.TY, Z: p.TZ, Dur: g8LashDur, T: -0.09 * float64(i), Kind: g8LashFX, Col: e.U.ProjCol}
		g.FX = append(g.FX, f)
		g8Lashes[f] = g8Lash{SX: sx, SY: sy, SZ: sz, Air: t.Flies(), Side: side}
	}
}

func (r *Renderer) g8DrawLash(dst *ebiten.Image, f *FX) {
	l, ok := g8Lashes[f]
	if !ok || f.T < 0 {
		return
	}
	u := f.T / f.Dur
	var ext float64
	switch {
	case u < 0.35:
		v := u / 0.35
		ext = 1 - (1-v)*(1-v)
	case u < 0.45:
		ext = 1
	default:
		v := (u - 0.45) / 0.55
		ext = 1 - v*v
	}
	if ext <= 0.01 {
		return
	}
	const n = 14
	x0, y0 := r.ToScreen(l.SX, l.SY, l.SZ)
	tx := l.SX + (f.X-l.SX)*ext
	ty := l.SY + (f.Y-l.SY)*ext
	tz := l.SZ + (f.Z+0.3-l.SZ)*ext
	x1, y1 := r.ToScreen(tx, ty, tz)
	dx, dy := x1-x0, y1-y0
	L := math.Hypot(dx, dy)
	if L < 1 {
		return
	}
	nx, ny := -dy/L, dx/L
	wave := (1 - ext*0.6) * math.Min(18*r.S, L*0.08)
	pts := make([][2]float64, n+1)
	for i := 0; i <= n; i++ {
		s := float64(i) / n

		bow := math.Sin(s*math.Pi) * L * 0.07 * l.Side * 2
		w := math.Sin(s*7-f.T*26) * wave * s
		pts[i] = [2]float64{x0 + dx*s + nx*(w+bow), y0 + dy*s + ny*(w+bow) - math.Sin(s*math.Pi)*L*0.05}
	}
	dark := color.NRGBA{58, 30, 56, 235}
	body := color.NRGBA{196, 120, 170, 255}
	hi := color.NRGBA{240, 190, 220, 230}
	for i := 0; i < n; i++ {
		s := float64(i) / n
		w := (13 - 9*s) * r.S
		a, b := pts[i], pts[i+1]
		vector.StrokeLine(dst, float32(a[0]), float32(a[1]), float32(b[0]), float32(b[1]), float32(w+3*r.S), dark, true)
	}
	for i := 0; i < n; i++ {
		s := float64(i) / n
		w := (13 - 9*s) * r.S
		a, b := pts[i], pts[i+1]
		vector.StrokeLine(dst, float32(a[0]), float32(a[1]), float32(b[0]), float32(b[1]), float32(w), body, true)
		vector.StrokeLine(dst, float32(a[0]), float32(a[1]-w*0.25), float32(b[0]), float32(b[1]-w*0.25), float32(math.Max(1, w*0.28)), hi, true)
		if i%2 == 1 {
			vector.FillCircle(dst, float32(b[0]), float32(b[1]), float32(w*0.5), dark, true)
		}
	}

	e := pts[n]
	pv := pts[n-1]
	ex, ey := e[0]-pv[0], e[1]-pv[1]
	el := math.Max(0.01, math.Hypot(ex, ey))
	ex, ey = ex/el, ey/el
	bone := color.NRGBA{226, 214, 170, 255}
	for _, sd := range []float64{-1, 1} {
		hx := e[0] + ex*6*r.S + -ey*sd*3.5*r.S
		hy := e[1] + ey*6*r.S + ex*sd*3.5*r.S
		vector.StrokeLine(dst, float32(e[0]), float32(e[1]), float32(hx), float32(hy), float32(2.2*r.S), bone, true)
	}
	if u > 0.3 && u < 0.5 {
		a := 1 - math.Abs(u-0.4)/0.1
		drawGlow(dst, x1, y1, 16*r.S, f.Col, 0.8*a)
	}
}
