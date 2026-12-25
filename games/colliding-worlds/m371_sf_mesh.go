package main

import "math"

type SFCtx struct {
	F                           *SFFaction
	U                           *SFUnit
	PC                          RGB
	Walk, Atk                   float64
	Fight                       bool
	Anim, Frame                 int
	Main, Sec, Acc, Metal, Glow RGB
	Dark                        RGB
	Tier                        int
	kkrLegs                     bool // display-only fallback, never used to size the baked models
}

var inSFUnit bool

var sfKitHit func(name string)

func sfKit(name string) {
	if sfKitHit != nil {
		sfKitHit(name)
	}
}

func sfUnitMesh(u *UnitData, civ *CivData, pc RGB, dir float64, anim, frame int) *Mesh {
	su := sfUnitByID[u.ID]
	inSFUnit = true
	defer func() { inSFUnit = false }()
	m := NewMesh()
	m.Unit = true
	m.SetMat(MatMetal)
	var f *SFFaction
	if su != nil {
		f = su.f
	} else if civ != nil {
		f = civ.SF
	}
	c := &SFCtx{U: su, F: f, PC: pc, Anim: anim, Frame: frame, Fight: anim == 2}
	switch anim {
	case 1:
		c.Walk = math.Sin(float64(frame) / float64(walkFrames) * 2 * math.Pi)
	case 2:
		c.Atk = []float64{0, 0.5, 1, 0.5}[frame%4]
	}
	if f != nil {
		p := f.Pal
		c.Main, c.Sec, c.Acc, c.Metal, c.Glow, c.Dark = p.Main, p.Sec, p.Acc, p.Metal, p.Glow, p.Dark
	} else {
		c.Main, c.Sec, c.Acc, c.Metal = hexc(0xb0b0b0), hexc(0x606060), pc, hexc(0x909090)
	}
	if c.Glow == (RGB{}) {
		c.Glow = hexc(0x90d8ff)
	}
	if c.Dark == (RGB{}) {
		c.Dark = c.Main.Scale(0.35)
	}
	if su != nil && f != nil {
		for _, l := range f.lines {
			for i, t := range l.Tiers {
				if t[0] == u.ID {
					c.Tier = i
				}
			}
		}
	}
	phOn = su != nil && (publicHDAll || publicHDSample[su.Key])
	defer func() { phOn = false }()
	trader := sfLandTrader(su) || publicSummonCreature(su)
	baked := false
	if bu := bakedLookup(u.ID); bu != nil && su != nil && !(su.f == sfCheatFac && su.Key == "azuredragon") && !publicSernia(su) && !sfLandTrader(su) {
		// the winged 청룡 is drawn in code only (m731); land traders keep the hover trader body at the
		// common armoured-transport size (2026-12-05 instruction, m730)
		// v2 concept model (m750_baked_mesh.go), fitted to the bounds of the code-built model
		ft, ok := bakedFitFor(u.ID, func() *Mesh {
			t := NewMesh()
			t.Unit = true
			t.SetMat(MatMetal)
			c0 := *c
			c0.Anim, c0.Frame, c0.Walk, c0.Atk, c0.Fight = 0, 0, 0, 0, false
			if trader || !publicKakarukuGround(t, &c0) {
				publicUnitModel(t, &c0)
			}
			return t
		})
		if ok {
			bakedEmit(m, bu, c, ft)
			if su.f == sfCheatFac {
				publicSummonFitBaked(m, bu, c, ft)
				if su.Key == "starking" {
					publicSummonLevel(m)
				}
			}
			m.Own = ft.own
			baked = true
		}
	}
	if !baked && !trader && f != nil && f.Key == "kakaruku" && su != nil {
		_, c.kkrLegs = kkrDinoKind(u.ID)
		phOn = phOn || c.kkrLegs
	}
	if !baked && (trader || !publicKakarukuGround(m, c)) {
		publicUnitModel(m, c)
	}
	k := sfH
	if su != nil {
		k *= sfDisplaySize(su) * fantasyShipDisplayMul(u)
		if publicUmarBig(su) {
			k *= publicUmarDraw
		}
	}
	scale := v3(1, 1, 1)
	if dim, ok := publicForms[publicFormKey{'u', u.ID, 0}]; ok && !m.Own && !trader && !publicSernia(su) && !(su != nil && su.f == sfCheatFac) {
		scale = dim.factor
	}
	if publicUmarBig(su) {
		scale.X, scale.Y = scale.X*publicUmarChunk, scale.Y*publicUmarChunk
	}
	if sfLandTrader(su) { // match the standard transport's body box (m730_trade_hover.go)
		m.Transform(func(p V3) V3 { return publicScalePoint(p, scale).Mul(k) })
		tradeFitRef(m)
		if dir != 0 {
			m.Transform(func(p V3) V3 { return rotZ(p, dir) })
		}
		return m
	}
	m.Transform(func(p V3) V3 { return rotZ(publicScalePoint(p, scale).Mul(k), dir) })
	return m
}

func (m *Mesh) OBox(c V3, fx V3, hx, hy, hz float64, side, top RGB) {
	fx = v3(fx.X, fx.Y, 0).Norm()
	fy := v3(-fx.Y, fx.X, 0)
	P := func(a, b, z float64) V3 { return c.Add(fx.Mul(a * hx)).Add(fy.Mul(b * hy)).Add(v3(0, 0, z*hz)) }
	m.Face(top, P(-1, -1, 1), P(1, -1, 1), P(1, 1, 1), P(-1, 1, 1))
	m.Face(side, P(-1, 1, -1), P(1, 1, -1), P(1, 1, 1), P(-1, 1, 1))
	m.Face(side, P(1, -1, -1), P(1, 1, -1), P(1, 1, 1), P(1, -1, 1))
	m.Face(side, P(-1, -1, -1), P(1, -1, -1), P(1, -1, 1), P(-1, -1, 1))
	m.Face(side, P(-1, -1, -1), P(-1, 1, -1), P(-1, 1, 1), P(-1, -1, 1))
	m.Face(side.Scale(0.8), P(-1, -1, -1), P(1, -1, -1), P(1, 1, -1), P(-1, 1, -1))
}

func (m *Mesh) Loft(xs []float64, secs [][][2]float64, c RGB, capEnds bool) {
	for i := 1; i < len(xs); i++ {
		a, b := secs[i-1], secs[i]
		n := len(a)
		for j := 0; j < n; j++ {
			k := (j + 1) % n
			m.Face(c, v3(xs[i-1], a[j][0], a[j][1]), v3(xs[i-1], a[k][0], a[k][1]), v3(xs[i], b[k][0], b[k][1]), v3(xs[i], b[j][0], b[j][1]))
		}
	}
	if capEnds {
		for _, i := range []int{0, len(xs) - 1} {
			pts := make([]V3, len(secs[i]))
			for j, q := range secs[i] {
				pts[j] = v3(xs[i], q[0], q[1])
			}
			m.Face(c.Scale(0.92), pts...)
		}
	}
}

func secRect(w, h, z0 float64) [][2]float64 {
	return [][2]float64{{-w / 2, z0}, {w / 2, z0}, {w / 2, z0 + h}, {-w / 2, z0 + h}}
}

func secOct(w, h, z0, ch float64) [][2]float64 {
	x, c := w/2, ch
	return [][2]float64{{-x + c, z0}, {x - c, z0}, {x, z0 + c}, {x, z0 + h - c}, {x - c, z0 + h}, {-x + c, z0 + h}, {-x, z0 + h - c}, {-x, z0 + c}}
}

func secEll(w, h, zc float64, n int) [][2]float64 {
	out := make([][2]float64, n)
	for i := 0; i < n; i++ {
		a := -math.Pi/2 + 2*math.Pi*float64(i)/float64(n)
		out[i] = [2]float64{math.Cos(a) * w / 2, zc + math.Sin(a)*h/2}
	}
	return out
}

func (m *Mesh) Wedge(x0, x1, w, h, z0 float64, c RGB) {
	m.Loft([]float64{x0, x1}, [][][2]float64{secRect(w, h, z0), secRect(w*0.15, h*0.2, z0+h*0.3)}, c, true)
}

func (m *Mesh) Plate(c RGB, pts ...V3) { m.Face(c, pts...) }

func (m *Mesh) GlowDot(c RGB, p V3, r float64) {
	m.Glow(c, p.Add(v3(-r, 0, 0)), p.Add(v3(0, -r, 0)), p.Add(v3(r, 0, 0)), p.Add(v3(0, r, 0)))
	m.Glow(c, p.Add(v3(0, 0, -r)), p.Add(v3(0, -r, 0)), p.Add(v3(0, 0, r)), p.Add(v3(0, r, 0)))
}

func (m *Mesh) Engine(a, b V3, r float64, body, glow RGB) {
	m.Rod(a, b, r, r*0.9, 10, body)
	d := b.Sub(a).Norm()
	m.Ellipsoid(b, b.Add(d.Mul(r*0.25)), r*0.75, 8, glow)
	m.cur.F[len(m.cur.F)-1].Glow = true
}

type HelmK int

const (
	HkClosed HelmK = iota
	HkVisor
	HkOpen
	HkHood
	HkSkull
	HkDome
	HkFin
	HkNone
	HkBucket
	HkCrest
)

type GunK int

const (
	GkRifle GunK = iota
	GkPistol
	GkLauncher
	GkHeavy
	GkSaber
	GkBlade
	GkStaff
	GkFlamer
	GkSniper
	GkNone
	GkTool
	GkClaws
	GkGauntlet
)
