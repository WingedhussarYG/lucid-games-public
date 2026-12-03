package main

import (
	"math"
	"os"
)

var hdModels = os.Getenv("CW_LOWDETAIL") == ""

var rigTops []V3

var walkFrames = 8

var inUnitMesh bool

func hdBootCuff(m *Mesh, knee, ankle V3, s float64, c RGB) {

	a := lerp3(ankle, knee, 0.72)
	b := lerp3(ankle, knee, 0.86)
	m.SetMat(MatFlat)
	m.Rod(a, b, 0.034*s, 0.036*s, 8, c.Scale(1.25))
}

func hdBracer(m *Mesh, el, hand V3, s float64, c RGB) {
	a := lerp3(el, hand, 0.45)
	b := lerp3(el, hand, 0.85)
	m.SetMat(MatFlat)
	m.Rod(a, b, 0.024*s, 0.022*s, 6, c)
}

func hdTorso(m *Mesh, st *ArtStyle, l Look, pc RGB, base V3, s, hipZ, chestZ float64, armored, bare bool, cos costume) {
	m.Begin(1)
	trim := st.Tunic
	if trim == (RGB{}) {
		trim = st.Trim.Mix(hexc(0xd8b040), 0.35)
	}
	leather := hexc(0x5a3c22)

	if !bare && !armored && l.Armor <= 0.2 && (cos == cNone || cos == cSurcoat) {
		m.SetMat(MatCloth)
		z := base.Z + (hipZ-0.11)*s
		m.Lathe(base.X, base.Y, z, 0.026*s, [][2]float64{{0, 0.0758 * s}, {1, 0.0743 * s}}, 12, trim, false)
	}

	if !bare {
		m.SetMat(MatFlat)
		bz := base.Z + (chestZ+0.0)*s
		m.Box(base.X+0.02*s, base.Y+0.06*s, bz-0.035*s, base.X+0.05*s, base.Y+0.078*s, bz+0.01*s, leather.Scale(1.15), leather.Scale(1.3))
	}

	if !bare && l.Weapon != WTool && l.EA == eaNone {
		m.SetMat(MatFlat)
		a := base.Add(v3(0.078*s, -0.06*s, (chestZ+0.22)*s))
		b := base.Add(v3(0.08*s, 0.065*s, (chestZ+0.04)*s))
		m.Face(leather, a, a.Add(v3(0, 0, -0.025*s)), b.Add(v3(0, 0, -0.025*s)), b)
		m.Box(b.X-0.004*s, b.Y-0.012*s, b.Z-0.03*s, b.X+0.008*s, b.Y+0.012*s, b.Z-0.005*s, hexc(0xc8a040), hexc(0xd8b050))
	}

	if !bare && !armored {
		m.SetMat(MatCloth)
		nk := base.Add(v3(0, 0, (chestZ+0.225)*s))
		m.Lathe(nk.X, nk.Y, nk.Z, 0.02*s, [][2]float64{{0, 0.064 * s}, {1, 0.046 * s}}, 10, pc.Mix(trim, 0.25), false)
	}
}

func hdHorse(m *Mesh, s, h float64, hd V3, bc, mane, pc RGB, barding bool) {
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	m.Begin(1)
	m.SetMat(MatFur)

	m.Sphere(0.23*s, 0, (h+0.12)*s, 0.085*s, 9, bc.Scale(1.04))
	m.Rod(P(0.22, 0, h+0.15), P(0.31, 0, h+0.3), 0.066*s, 0.048*s, 8, bc)

	for i := 0; i < 6; i++ {
		t := float64(i) / 6
		p := lerp3(P(0.22, 0, h+0.22), P(0.34, 0, h+0.4), t)
		m.Rod(p, p.Add(v3(-0.05*s, 0, -0.045*s)), 0.016*s, 0.004*s, 4, mane)
	}

	m.Rod(P(-0.28, 0, h+0.15), P(-0.4, 0, h-0.1), 0.03*s, 0.012*s, 6, mane)

	m.SetMat(MatFlat)
	strap := hexc(0x3a2414)
	m.Rod(hd.Add(v3(-0.02*s, -0.037*s, 0.02*s)), hd.Add(v3(-0.02*s, 0.037*s, 0.02*s)), 0.005*s, 0.005*s, 4, strap)
	m.Rod(hd.Add(v3(0.09*s, -0.03*s, -0.04*s)), hd.Add(v3(0.09*s, 0.03*s, -0.04*s)), 0.005*s, 0.005*s, 4, strap)
	m.Face(pc, hd.Add(v3(0.0, 0, 0.045*s)), hd.Add(v3(0.04*s, 0, 0.03*s)), hd.Add(v3(0.03*s, 0, 0.0)))
	if !barding {

		m.Lathe(-0.01*s, 0, (h+0.09)*s, 0.012*s, [][2]float64{{0, 0.118 * s}, {1, 0.118 * s}}, 12, hexc(0xc8a040), false)
		for _, d := range []float64{-1, 1} {
			m.Rod(P(-0.01, d*0.1, h+0.2), P(0.0, d*0.12, h+0.02), 0.004*s, 0.004*s, 3, strap)
			m.Box(-0.015*s, d*0.12*s-0.012*s, (h+0.0)*s, 0.015*s, d*0.12*s+0.012*s, (h+0.02)*s, hexc(0x8a8a8a), hexc(0x9a9a9a))
		}
	}
}

func hdShip(m *Mesh, h *hull, wood RGB) {
	rope := hexc(0x3a2c1e)
	m.Begin(2)
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	for _, top := range rigTops {
		t := top.X / math.Max(0.01, h.L)

		m.Rod(top, h.pt(math.Min(0.98, t+0.55), 0, 0).Add(v3(0, 0, 0.02)), 0.004, 0.004, 3, rope)
		m.Rod(top, h.pt(math.Max(-0.98, t-0.5), 0, 0).Add(v3(0, 0, 0.02)), 0.004, 0.004, 3, rope)

		for _, side := range []float64{-1, 1} {
			for k := 0; k < 3; k++ {
				dt := (float64(k) - 1) * 0.06
				m.Rod(top.Add(v3(0, 0, -0.02)), h.pt(t+dt, side, 0), 0.003, 0.003, 3, rope)
			}
		}
	}

	m.Begin(1)
	m.SetMat(MatPlank)
	for _, side := range []float64{-1, 1} {
		var prev V3
		for i := 0; i <= 10; i++ {
			t := -0.85 + 1.7*float64(i)/10
			p := h.pt(t, side, 0)
			q := p.Add(v3(0, 0, 0.045))
			m.Rod(p, q, 0.005, 0.005, 3, wood.Scale(0.8))
			if i > 0 {
				m.Rod(prev, q, 0.005, 0.005, 3, wood.Scale(0.9))
			}
			prev = q
		}
	}
}
