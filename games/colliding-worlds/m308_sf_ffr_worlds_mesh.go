package main

import "math"

var (
	qhmFR    = hexc(0xb0b8c2)
	qhmGlowC = hexc(0x6ae8ff)
	qhmOlive = hexc(0x56643e)
	qhmBurnt = hexc(0x3a3430)
	qhmSive  = hexc(0x6e4ea0)
	qhmSiveG = hexc(0x78b8ff)
	qhmFlesh = hexc(0xb8a070)
)

type qhmAt func(x, y, z float64) V3

func qhmRot(v int, off float64) qhmAt {
	s, c := math.Sincos(float64(v)*1.5708 + off)
	return func(x, y, z float64) V3 { return v3(x*c-y*s, x*s+y*c, z) }
}

func qhmID(x, y, z float64) V3 { return v3(x, y, z) }

func (at qhmAt) front(nx, ny float64) bool { q := at(nx, ny, 0); return q.X+q.Y > 0.05 }

func (at qhmAt) p(q V3) V3 { return at(q.X, q.Y, q.Z) }

func qhmTaper(m *Mesh, at qhmAt, x, y, z0, z1, ax, ay, bx, by, ox, oy float64, side, top RGB) {
	b := [4]V3{at(x-ax, y-ay, z0), at(x+ax, y-ay, z0), at(x+ax, y+ay, z0), at(x-ax, y+ay, z0)}
	t := [4]V3{at(x+ox-bx, y+oy-by, z1), at(x+ox+bx, y+oy-by, z1), at(x+ox+bx, y+oy+by, z1), at(x+ox-bx, y+oy+by, z1)}
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side.Scale(0.9+0.1*float64(i%2)), b[i], b[j], t[j], t[i])
	}
	if bx > 0.002 || by > 0.002 {
		m.Face(top, t[0], t[1], t[2], t[3])
	}
}

func qhmSeam(m *Mesh, at qhmAt, nx, ny float64, a, b V3, w float64, c RGB) {
	if !at.front(nx, ny) {
		return
	}
	n := v3(nx, ny, 0)
	side := n.Cross(b.Sub(a)).Norm().Mul(w / 2)
	o := n.Mul(0.006)
	m.Glow(c, at.p(a.Sub(side).Add(o)), at.p(a.Add(side).Add(o)), at.p(b.Add(side).Add(o)), at.p(b.Sub(side).Add(o)))
}

func qhmBox8(m *Mesh, p [8]V3, side, top RGB) {
	m.Face(top, p[4], p[5], p[6], p[7])
	m.Face(side.Scale(0.8), p[0], p[1], p[2], p[3])
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side.Scale(0.9+0.1*float64(i%2)), p[i], p[j], p[j+4], p[i+4])
	}
}

func qhmTilt(at qhmAt, c V3, L, W, T, tilt float64) [8]V3 {
	s, co := math.Sincos(tilt)
	P := func(x, y, z float64) V3 { return at(c.X+x*co-z*s, c.Y+y, c.Z+x*s+z*co) }
	return [8]V3{P(-L, -W, -T), P(L, -W, -T), P(L, W, -T), P(-L, W, -T), P(-L, -W, T), P(L, -W, T), P(L, W, T), P(-L, W, T)}
}

func qhmRnd(v, i int) float64 { return math.Abs(math.Sin(float64(i*17+v*31) * 1.13)) }

func qhmFRCol() RGB {
	if p := curPlanet; p != nil {
		switch p.Key {
		case "p_zefogi":
			return hexc(0x8e9aa8)
		case "p_rekemod":
			return hexc(0x8a8a84)
		}
	}
	return qhmFR
}

func qhmDoodadMesh(kind, v int) *Mesh {
	m := NewMesh()
	m.ZBuf = !xteOld
	at := qhmRot(v, 0.35)
	rnd := func(i int) float64 { return qhmRnd(v, i) }
	fr, gl := qhmFRCol(), qhmGlowC
	switch kind {
	case qhmDSagepe:
		h := 0.5 + 0.25*rnd(1)
		qhmSagepe(m, at, 0, 0, h, fr, gl)
		if v%2 == 1 {
			qhmSagepe(m, at, -0.12, 0.14, h*0.6, fr.Scale(0.95), gl)
		}
	case qhmDBlock:
		m.SetMat(MatMetal)
		m.Begin(1)
		tilt := 0.3 + 0.25*rnd(1)
		sl := qhmTilt(at, v3(0, 0, 0.04), 0.17, 0.08, 0.025, tilt)
		qhmBox8(m, sl, fr.Scale(0.85), fr)

		qhmTaper(m, at, -0.06, 0.12, 0, 0.09, 0.07, 0.05, 0.05, 0.03, 0.01, 0, fr.Scale(0.8), fr.Scale(0.95))

		m.Face(fr.Scale(0.75), at(0.1, -0.14, 0), at(0.18, -0.08, 0), at(0.15, -0.05, 0.1), at(0.09, -0.1, 0.13))
		m.SetMat(MatFlat)
		m.Begin(2)

		s, co := math.Sincos(tilt)
		P := func(x, y float64) V3 { z := 0.025 + 0.005; return at(x*co-z*s, y, 0.04+x*s+z*co) }
		m.Glow(gl, P(-0.15, -0.012), P(0.12, -0.012), P(0.12, 0.012), P(-0.15, 0.012))
		m.Glow(gl.Scale(0.8), P(0.08, -0.06), P(0.12, -0.06), P(0.12, 0.06), P(0.08, 0.06))
	case qhmDSpire:
		m.SetMat(MatMetal)
		m.Begin(1)
		qhmTaper(m, at, 0, 0, 0, 0.07, 0.13, 0.11, 0.11, 0.09, 0, 0, fr.Scale(0.8), fr)
		qhmTaper(m, at, 0, 0, 0.07, 0.3, 0.09, 0.075, 0.05, 0.06, 0.01, 0, fr, fr.Scale(1.1))
		h := 0.55 + 0.2*rnd(2)
		for _, s := range []float64{-1, 1} {
			qhmTaper(m, at, 0.01, s*0.035, 0.3, h, 0.035, 0.025, 0.008, 0.006, 0.02, s*0.07, fr.Scale(1.05), fr.Scale(1.15))
		}
		m.SetMat(MatFlat)
		m.Begin(2)
		qhmSeam(m, at, 1, 0, v3(0.12, 0, 0.02), v3(0.1, 0, 0.065), 0.08, gl.Scale(0.85))
		qhmSeam(m, at, 1, 0, v3(0.089, 0, 0.1), v3(0.061, 0, 0.28), 0.014, gl)
		qhmSeam(m, at, 0, 1, v3(0, 0.074, 0.1), v3(0.01, 0.061, 0.28), 0.014, gl)
		m.GlowDot(gl, at(0.02, 0, 0.42), 0.035)
		m.GlowDot(gl.Mix(hexc(0xffffff), 0.5), at(0.02, 0, 0.42), 0.018)
	case qhmDPlate:
		m.SetMat(MatMetal)
		m.Begin(1)
		r := 0.17 + 0.04*rnd(1)
		m.Prism(0, 0, 0, 0.025, r, 8, fr.Scale(0.9))
		m.Prism(0, 0, 0.025, 0.012, r*0.55, 8, fr)
		m.SetMat(MatFlat)
		m.Begin(2)
		z := 0.038
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + float64(v)*0.4
			c, s := math.Cos(a), math.Sin(a)
			p0, p1 := r*0.6, r*0.92
			w := 0.01
			m.Glow(gl, v3(c*p0-s*w, s*p0+c*w, z-0.012), v3(c*p1-s*w, s*p1+c*w, z-0.012), v3(c*p1+s*w, s*p1-c*w, z-0.012), v3(c*p0+s*w, s*p0-c*w, z-0.012))
		}
		m.GlowDot(gl, v3(0, 0, z+0.004), 0.03)
	case qhmDSentinel:
		m.SetMat(MatMetal)
		m.Begin(1)

		m.Ellipsoid(at(-0.13, 0, 0.02), at(0.11, 0.01, 0.11), 0.065, 6, fr)
		m.Face(fr.Scale(0.8), at(-0.04, 0.05, 0.06), at(0.02, 0.16, 0.04), at(0.06, 0.15, 0.01), at(0.04, 0.05, 0.07))
		m.Face(fr.Scale(0.7), at(-0.02, -0.06, 0.05), at(0.0, -0.13, 0.0), at(0.05, -0.12, 0.0), at(0.04, -0.06, 0.06))
		m.Rod(at(0.06, -0.12, 0.0), at(0.16, -0.17, 0.01), 0.01, 0.005, 4, fr.Scale(0.7))
		m.SetMat(MatFlat)
		m.Begin(2)
		m.GlowDot(hexc(0xff8a40).Scale(0.7), at(0.115, 0.01, 0.115), 0.018)
		qhmScorch(m, at, 0.2, 0.15, v)
	case qhmDWreck:
		if v%2 == 0 {
			qhmGanimu(m, at, v)
		} else {
			qhmZiveziTail(m, at)
		}
	case qhmDCrate:
		m.SetMat(MatPanel)
		cols := []RGB{qhmOlive, qhmOlive.Scale(0.85), hexc(0x6a6a5a)}
		yel := hexc(0xd8b030)
		if v < 2 {
			for i := 0; i < 2+v; i++ {

				m.Begin(1)
				c := cols[i%3]
				x, y, z0 := -0.07+0.13*float64(i%2), 0.05*float64(i%2)-0.03, 0.0
				hx, hy, h := 0.06, 0.05, 0.09+0.02*rnd(i)
				if i == 2 {
					x, y, z0 = 0, 0, 0.1
				}
				z1, z2 := z0+h*0.5, z0+h*0.68
				qhmTaper(m, at, x, y, z0, z1, hx, hy, hx, hy, 0, 0, c, c)
				qhmTaper(m, at, x, y, z1, z2, hx+0.002, hy+0.002, hx+0.002, hy+0.002, 0, 0, yel, yel)
				qhmTaper(m, at, x, y, z2, z0+h, hx, hy, hx, hy, 0, 0, c, c.Scale(1.12))
			}
		} else {

			con := hexc(0x9a9a92)
			m.SetMat(MatFerro)
			m.Begin(1)
			qhmTaper(m, at, -0.02, -0.06, 0, 0.11, 0.16, 0.05, 0.16, 0.015, 0, 0, con, con.Scale(1.1))
			qhmTaper(m, at, 0.06, 0.08, 0, 0.11, 0.1, 0.05, 0.1, 0.015, 0, 0, con.Scale(0.95), con.Scale(1.05))
			m.SetMat(MatPanel)
			m.Begin(2)
			qhmTaper(m, at, -0.12, 0.1, 0, 0.09, 0.05, 0.045, 0.05, 0.045, 0, 0, qhmOlive, qhmOlive.Scale(1.15))
		}
	case qhmDPod:
		if v%2 == 0 {

			c := hexc(0x7a8270)
			m.SetMat(MatPanel)
			m.Begin(1)
			qhmBox8(m, qhmTilt(at, v3(0, 0, 0.07), 0.16, 0.085, 0.07, 0.28), c, c.Scale(1.12))
			m.Face(c.Scale(0.8), at(0.0, 0.09, 0.0), at(0.12, 0.1, 0.0), at(0.12, 0.2, 0.01), at(0.0, 0.19, 0.01))
			m.SetMat(MatFlat)
			m.Begin(2)
			m.GlowDot(hexc(0xff9a40), at(0.2, 0, 0.17), 0.016)
			qhmScorch(m, at, 0.22, 0.16, v)
		} else {

			c := hexc(0x5a6060)
			m.SetMat(MatPanel)
			m.Begin(1)
			base := at(-0.02, 0, 0)
			ax := at(0.12, 0.05, 0.4).Sub(base)
			m.LatheAxis(base, ax, ax.Len(), [][2]float64{{0, 0.08}, {0.75, 0.085}, {0.92, 0.06}, {1, 0.03}}, 6, c, true)
			m.Face(c.Scale(0.85), at(0.07, 0.08, 0.12), at(0.16, 0.16, 0.08), at(0.2, 0.17, 0.25), at(0.1, 0.1, 0.3))
			m.SetMat(MatFlat)
			m.Begin(2)
			m.GlowDot(hexc(0xff7030), at(0.1, 0.04, 0.33), 0.02)
			qhmScorch(m, at, 0.2, 0.18, v)
		}
	case qhmDSive:
		qhmSiveShard(m, at, v)
	case qhmDSivePod:
		if v%2 == 0 {

			c := qhmSiveCol()
			m.SetMat(MatMetal)
			m.Begin(1)
			base := at(0, 0, 0)
			ax := at(0.05, 0.02, 0.36).Sub(base)
			m.LatheAxis(base, ax, ax.Len(), [][2]float64{{0, 0.04}, {0.2, 0.1}, {0.55, 0.105}, {0.85, 0.065}, {1, 0}}, 8, c, true)
			for i := 0; i < 3; i++ {
				a := float64(i)*2.09 + 0.5
				dx, dy := math.Cos(a), math.Sin(a)
				m.Face(c.Scale(0.8), at(dx*0.09, dy*0.09, 0.05), at(dx*0.19, dy*0.19, 0.0), at(dx*0.15, dy*0.15, 0.17), at(dx*0.09, dy*0.09, 0.2))
			}
			m.SetMat(MatFlat)
			m.Begin(2)
			for i := 0; i < 3; i++ {
				a := float64(i)*2.09 + 1.55
				m.GlowDot(qhmSiveG, at(math.Cos(a)*0.1+0.02, math.Sin(a)*0.1, 0.2), 0.018)
			}
		} else {

			c := qhmSiveCol().Scale(0.8)
			m.SetMat(MatMetal)
			for i, o := range [][2]float64{{-0.06, -0.03}, {0.07, 0.05}} {
				m.Begin(1 + i)
				x, y := at(o[0], o[1], 0).X, at(o[0], o[1], 0).Y
				m.Lathe(x, y, 0, 0.16, [][2]float64{{0, 0.06}, {0.15, 0.07}, {0.85, 0.07}, {1, 0.05}}, 9, c, true)
			}
			m.SetMat(MatFlat)
			m.Begin(5)
			for _, o := range [][2]float64{{-0.06, -0.03}, {0.07, 0.05}} {
				q := at(o[0], o[1], 0)
				m.Lathe(q.X, q.Y, 0.07, 0.03, [][2]float64{{0, 0.073}, {1, 0.073}}, 9, hexc(0x60ffd0), false)
				for k := len(m.cur.F) - 9; k < len(m.cur.F); k++ {
					m.cur.F[k].Glow = true
				}
			}
		}
	case qhmDExilefleet:
		rust, dk := hexc(0x8a3a24), hexc(0x3e3836)
		m.SetMat(MatScrap)
		m.Begin(1)
		m.Face(dk, at(-0.18, -0.06, 0), at(0.05, -0.12, 0), at(0.02, -0.08, 0.16), at(-0.14, -0.02, 0.12))
		m.Face(rust, at(-0.05, 0.02, 0), at(0.16, 0.08, 0), at(0.12, 0.04, 0.1), at(-0.02, 0.0, 0.14))
		for i := 0; i < 4; i++ {
			x := -0.12 + 0.08*float64(i)
			b := at(x, -0.06+0.03*float64(i%2), 0.05)
			m.Rod(b, b.Add(at(0.02, -0.03+0.06*float64(i%2), 0.12+0.06*rnd(i))), 0.018, 0.002, 4, dk.Scale(1.2))
		}

		pb, pt := at(0.12, -0.1, 0), at(0.1, -0.12, 0.42)
		m.SetMat(MatMetal)
		m.Rod(pb, pt, 0.01, 0.008, 5, dk)
		m.SetMat(MatCloth)
		m.Begin(2)
		m.Face(hexc(0x9a2a1a), pt.Add(v3(0, 0, -0.02)), pt.Add(at(0.12, 0.02, -0.05)), pt.Add(at(0.1, 0.03, -0.17)), pt.Add(at(0.0, 0.0, -0.15)))
	case qhmDFarm:
		qhmFarmRuin(m, at, v)
	case qhmDHay:
		hay := hexc(0xd2b05a)
		m.SetMat(MatThatch)
		if v < 3 {
			for i := 0; i < 2+v%2; i++ {
				m.Begin(1 + i)
				x, y := -0.08+0.13*float64(i), 0.06*float64(i%2)-0.02
				r := 0.065 + 0.01*rnd(i)
				a, b := at(x, y-0.05, r), at(x, y+0.05, r)
				m.Rod(a, b, r, r, 9, hay.Scale(0.92+0.1*rnd(i+3)))
			}
		} else {
			for i := 0; i < 3; i++ {
				m.Begin(1 + i)
				x, z0 := -0.06+0.12*float64(i%2), 0.07*float64(i/2)
				if i == 2 {
					x = 0
				}
				qhmTaper(m, at, x, 0, z0, z0+0.07, 0.06, 0.04, 0.06, 0.04, 0, 0, hay.Scale(0.9), hay)
			}
		}
	case qhmDWheat:

		stalk, head := hexc(0xd8b04a), hexc(0xf2d276)
		m.SetMat(MatFlat)
		m.Begin(1)
		lean := v3(0.03*math.Cos(float64(v)), 0.03*math.Sin(float64(v)), 0)
		for i := 0; i < 14; i++ {
			a := float64(i)*2.4 + float64(v)
			d := 0.03 + 0.13*qhmRnd(v, i+2)
			x, y := math.Cos(a)*d, math.Sin(a)*d
			h := 0.17 + 0.08*qhmRnd(v, i+5)
			top := v3(x, y, h).Add(lean)
			m.Rod(v3(x, y, 0), top, 0.008, 0.005, 3, stalk.Scale(0.8+0.25*qhmRnd(v, i)))
			m.Ellipsoid(top.Add(v3(0, 0, -0.01)), top.Add(lean.Mul(0.8)).Add(v3(0, 0, 0.055)), 0.017, 4, head.Scale(0.88+0.18*qhmRnd(v, i+7)))
		}
		for i := 0; i < 4; i++ {
			a := float64(i)*1.6 + float64(v)*0.7
			m.Face(stalk.Scale(0.75), v3(0, 0, 0), v3(math.Cos(a)*0.13, math.Sin(a)*0.13, 0.08), v3(math.Cos(a+0.25)*0.11, math.Sin(a+0.25)*0.11, 0.1))
		}
	case qhmDJotun:
		qhmJotun(m, at)
	case qhmDColony:
		qhmColony(m, at, v)
	case qhmDLamp:
		pole := hexc(0x5a5e62)
		m.SetMat(MatMetal)
		m.Begin(1)
		top := at(0, 0, 0.5)
		if v%2 == 1 {
			top = at(0.18, 0.05, 0.3)
		}
		m.Rod(at(0, 0, 0), at(0, 0, 0.04), 0.03, 0.03, 6, pole.Scale(0.8))
		m.Rod(at(0, 0, 0.04), top, 0.012, 0.01, 5, pole)
		arm := top.Add(at(0.1, 0, ternF(v%2 == 1, -0.04, 0.02)))
		m.Rod(top, arm, 0.009, 0.008, 4, pole)
		m.Box(arm.X-0.03, arm.Y-0.02, arm.Z-0.025, arm.X+0.03, arm.Y+0.02, arm.Z, pole.Scale(1.1), pole.Scale(1.2))
		if v%2 == 0 {
			m.SetMat(MatFlat)
			m.Begin(2)
			m.GlowDot(hexc(0xfff0b0), arm.Add(v3(0, 0, -0.03)), 0.022)
		}
	case qhmDBlightform:
		qhmBlightformMound(m, v)
	case qhmDTendril:
		qhmBlightformTendrils(m, v)
	}
	return m
}

func qhmSagepe(m *Mesh, at qhmAt, x, y, h float64, fr, gl RGB) {
	m.SetMat(MatMetal)
	m.Begin(1)
	qhmTaper(m, at, x, y, 0, 0.045, 0.1, 0.1, 0.085, 0.085, 0, 0, fr.Scale(0.75), fr.Scale(0.95))
	qhmTaper(m, at, x, y, 0.045, h, 0.06, 0.045, 0.014, 0.022, 0.025, 0, fr, fr.Scale(1.12))
	for _, s := range []float64{-1, 1} {
		m.Face(fr.Scale(0.8), at(x+0.01, y+s*0.045, 0.1), at(x-0.03, y+s*0.13, 0.16), at(x, y+s*0.07, h*0.6), at(x+0.02, y+s*0.04, h*0.5))
	}
	m.SetMat(MatFlat)
	m.Begin(2)
	qhmSeam(m, at, 1, 0, v3(x+0.059, y, 0.07), v3(x+0.04, y, h*0.92), 0.012, gl)
	qhmSeam(m, at, 0, 1, v3(x, y+0.045, 0.07), v3(x+0.025, y+0.022, h*0.92), 0.01, gl)
	qhmSeam(m, at, 0, -1, v3(x, y-0.045, 0.07), v3(x+0.025, y-0.022, h*0.92), 0.01, gl)
	qhmSeam(m, at, -1, 0, v3(x-0.059, y, 0.07), v3(x+0.011, y, h*0.92), 0.012, gl)
	m.GlowDot(gl, at(x+0.025, y, h+0.05), 0.02)
}

func qhmScorch(m *Mesh, at qhmAt, rx, ry float64, v int) {
	m.SetMat(MatFlat)
	m.Begin(0).NoShad = true
	var pts []V3
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		k := 0.7 + 0.3*qhmRnd(v, i+11)
		pts = append(pts, at(math.Cos(a)*rx*k, math.Sin(a)*ry*k, 0.003))
	}
	m.Face(hexc(0x1e1a16), pts...)
	m.cur.F[len(m.cur.F)-1].Alpha = 0.45
}

func qhmSiveCol() RGB {
	if p := curPlanet; p != nil && p.Key == "p_rekemod" {
		return hexc(0x7a5a8a)
	}
	return qhmSive
}

func qhmSiveShard(m *Mesh, at qhmAt, v int) {
	c := qhmSiveCol()
	gold := hexc(0xc8a048)
	m.SetMat(MatMetal)
	for k := 0; k < 2; k++ {
		m.Begin(1 + k)
		R := 0.16 - 0.05*float64(k)
		L := 0.13 - 0.04*float64(k)
		ox, oy := -0.03+0.1*float64(k), -0.04+0.12*float64(k)
		tilt := 0.6 + 0.4*qhmRnd(v, k)

		pt := func(x, a float64) V3 {
			y, z := math.Cos(a)*R, math.Sin(a)*R-R*0.55
			s, co := math.Sincos(tilt * 0.4)
			return at(ox+x*co-z*s*0.3, oy+y, z+x*s)
		}
		n := 5
		for i := 0; i < n; i++ {
			a0 := 0.5 + float64(i)*0.38
			a1 := a0 + 0.38
			cc := c.Scale(0.85 + 0.25*float64(i)/float64(n))
			m.Face(cc, pt(-L, a0), pt(L, a0), pt(L, a1), pt(-L, a1))
		}
		m.SetMat(MatFlat)
		m.Begin(4 + k)
		a := 0.5 + 0.38*2.5
		edge := qhmSiveG
		if curPlanet != nil && curPlanet.Key == "p_rekemod" {
			edge = gold
		}
		m.Glow(edge, pt(-L, a-0.05), pt(L, a-0.05), pt(L, a+0.05), pt(-L, a+0.05))
		m.SetMat(MatMetal)
	}
}

func qhmGanimu(m *Mesh, at qhmAt, v int) {
	body := qhmOlive.Mix(qhmBurnt, 0.45)
	m.SetMat(MatPanel)
	m.Begin(1)
	qhmTaper(m, at, 0, 0, 0.05, 0.11, 0.17, 0.075, 0.16, 0.07, 0, 0, body, body.Scale(1.1))
	m.Face(body.Scale(1.05), at(0.04, -0.07, 0.11), at(0.2, -0.06, 0.08), at(0.2, 0.06, 0.08), at(0.04, 0.07, 0.11))
	m.Face(body.Scale(0.85), at(0.2, -0.06, 0.08), at(0.21, -0.06, 0.05), at(0.21, 0.06, 0.05), at(0.2, 0.06, 0.08))
	m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		m.Rod(at(-0.02, s*0.06, 0.11), at(0.0, s*0.05, 0.2), 0.008, 0.008, 4, qhmBurnt)
	}
	m.Rod(at(0.0, -0.05, 0.2), at(0.0, 0.05, 0.2), 0.008, 0.008, 4, qhmBurnt)
	m.Rod(at(-0.11, 0, 0.11), at(-0.11, 0, 0.19), 0.012, 0.01, 5, qhmBurnt)
	m.Rod(at(-0.11, 0, 0.19), at(-0.02, 0.04, 0.22), 0.01, 0.008, 5, qhmBurnt.Scale(1.2))
	m.SetMat(MatRock)
	m.Begin(2)
	tire := hexc(0x262422)
	for i, w := range [][2]float64{{0.11, 0.085}, {0.11, -0.085}, {-0.11, 0.085}, {-0.11, -0.085}} {
		if i == v%4 {
			continue
		}
		m.Rod(at(w[0], w[1]-0.022, 0.045), at(w[0], w[1]+0.022, 0.045), 0.045, 0.045, 8, tire)
	}
}

func qhmZiveziTail(m *Mesh, at qhmAt) {
	c := qhmOlive.Scale(1.05)
	m.SetMat(MatPanel)
	m.Begin(1)
	k := len(m.cur.F)
	m.Loft([]float64{-0.2, -0.04, 0.12, 0.22}, [][][2]float64{secOct(0.15, 0.11, 0, 0.03), secOct(0.15, 0.11, 0, 0.03), secOct(0.1, 0.08, 0.01, 0.02), secOct(0.05, 0.05, 0.03, 0.01)}, c, true)
	for i := k; i < len(m.cur.F); i++ {
		for j, q := range m.cur.F[i].P {
			m.cur.F[i].P[j] = at.p(q)
		}
	}
	m.Face(c.Scale(0.9), at(0.12, 0, 0.08), at(0.24, 0, 0.21), at(0.27, 0, 0.2), at(0.21, 0, 0.07))
	m.Face(c.Scale(0.85), at(0.15, -0.03, 0.06), at(0.24, -0.15, 0.08), at(0.27, -0.14, 0.08), at(0.22, -0.02, 0.06))
	m.Face(c.Scale(0.85), at(0.15, 0.03, 0.06), at(0.24, 0.15, 0.08), at(0.27, 0.14, 0.08), at(0.22, 0.02, 0.06))
	m.SetMat(MatFlat)
	m.Begin(2)
	m.Face(qhmBurnt.Scale(0.5), at(-0.201, -0.06, 0.02), at(-0.201, 0.06, 0.02), at(-0.201, 0.05, 0.1), at(-0.201, -0.05, 0.09))
	m.GlowDot(hexc(0xff8a30), at(-0.2, 0.02, 0.05), 0.015)
}

func qhmFarmRuin(m *Mesh, at qhmAt, v int) {
	burnt := hexc(0x2e2824)
	switch v {
	case 1:
		wood := hexc(0x7a5e40)
		m.SetMat(MatPlank)
		m.Begin(1)
		for i := 0; i < 4; i++ {
			x := -0.18 + 0.12*float64(i)
			m.Rod(at(x, 0, 0), at(x+0.01*float64(i%2), 0, 0.13-0.02*float64(i%3)), 0.012, 0.01, 4, wood.Scale(0.9+0.1*float64(i%2)))
		}
		m.Rod(at(-0.18, 0, 0.1), at(0.06, 0, 0.1), 0.008, 0.008, 4, wood)
		m.Rod(at(-0.18, 0, 0.05), at(0.18, 0, 0.05), 0.008, 0.008, 4, wood.Scale(0.9))
		m.Rod(at(0.06, 0, 0.1), at(0.17, 0.04, 0.0), 0.008, 0.008, 4, wood.Scale(0.8))
	case 2:
		red := hexc(0x8e3a2a)
		m.SetMat(MatPlank)
		m.Begin(1)

		m.Face(red, at(-0.16, -0.08, 0), at(0.16, -0.08, 0), at(0.16, -0.08, 0.17), at(0.0, -0.08, 0.28), at(-0.16, -0.08, 0.17))
		m.Face(red.Scale(0.85), at(-0.16, -0.06, 0), at(0.16, -0.06, 0), at(0.16, -0.06, 0.17), at(0.0, -0.06, 0.28), at(-0.16, -0.06, 0.17))
		m.Face(red.Scale(0.75), at(0.16, -0.08, 0), at(0.16, 0.06, 0), at(0.16, 0.04, 0.09), at(0.16, -0.08, 0.17))
		m.SetMat(MatSlate)
		m.Face(hexc(0x4a4440), at(-0.14, -0.04, 0.18), at(0.02, -0.04, 0.26), at(0.08, 0.16, 0.02), at(-0.1, 0.14, 0.0))
		m.SetMat(MatFlat)
		m.Begin(2)
		m.Face(burnt, at(-0.05, -0.085, 0), at(0.05, -0.085, 0), at(0.05, -0.085, 0.12), at(-0.05, -0.085, 0.12))
		m.Face(burnt, at(-0.05, -0.055, 0), at(0.05, -0.055, 0), at(0.05, -0.055, 0.12), at(-0.05, -0.055, 0.12))
	case 3:
		silo := hexc(0xaaa8a0)
		m.SetMat(MatMetal)
		m.Begin(1)
		m.Lathe(at(-0.02, 0, 0).X, at(-0.02, 0, 0).Y, 0, 0.34, [][2]float64{{0, 0.1}, {1, 0.1}}, 12, silo, false)
		m.SetMat(MatFlat)
		m.Begin(2)
		q := at(-0.02, 0, 0)
		m.Lathe(q.X, q.Y, 0.22, 0.12, [][2]float64{{0, 0.102}, {1, 0.102}}, 12, burnt.Scale(1.3), false)
		m.Lathe(q.X, q.Y, 0.1, 0.025, [][2]float64{{0, 0.103}, {1, 0.103}}, 12, hexc(0x8a4a2a), false)
		m.SetMat(MatMetal)
		m.Begin(3)
		m.Face(silo.Scale(0.8), at(0.08, 0.06, 0.0), at(0.2, 0.0, 0.0), at(0.19, 0.03, 0.05), at(0.08, 0.09, 0.06))
	default:
		wall := hexc(0xcfc6b4)
		m.SetMat(MatPlaster)
		m.Begin(1)
		hs := []float64{0.24, 0.17, 0.0, 0.2, 0.12}
		for i, h := range hs {
			if h == 0 {
				continue
			}
			x := -0.18 + 0.075*float64(i)
			qhmTaper(m, at, x+0.037, -0.13, 0, h, 0.037, 0.02, 0.037, 0.02, 0, 0, wall.Scale(0.95), burnt)
		}
		for i, h := range []float64{0.22, 0.14, 0.08} {
			y := -0.09 + 0.08*float64(i)
			qhmTaper(m, at, -0.18, y+0.04, 0, h, 0.02, 0.04, 0.02, 0.04, 0, 0, wall.Scale(0.85), burnt)
		}
		m.SetMat(MatBrick)
		qhmTaper(m, at, -0.16, -0.11, 0, 0.32, 0.03, 0.03, 0.025, 0.025, 0, 0, hexc(0x8a4a3a), burnt)
		m.SetMat(MatBark)
		m.Begin(2)
		m.Rod(at(-0.12, -0.08, 0.2), at(0.12, 0.1, 0.0), 0.012, 0.012, 4, burnt.Scale(1.4))
		m.Rod(at(-0.05, -0.1, 0.15), at(0.16, -0.0, 0.0), 0.01, 0.01, 4, burnt.Scale(1.2))
		m.SetMat(MatFlat)
		m.Begin(3)
		qhmScorch(m, at, 0.2, 0.17, v+2)
	}
}

func qhmJotun(m *Mesh, at qhmAt) {
	y := hexc(0xb89a3a)
	m.SetMat(MatPanel)
	m.Begin(1)
	qhmBox8(m, qhmTilt(at, v3(-0.03, 0, 0.1), 0.17, 0.12, 0.08, -0.12), y, y.Scale(1.1))
	qhmTaper(m, at, -0.1, 0.02, 0.17, 0.27, 0.06, 0.07, 0.05, 0.06, 0, 0, y.Scale(0.9), y)
	m.SetMat(MatMetal)
	m.Rod(at(0.17, -0.16, 0.08), at(0.17, 0.16, 0.08), 0.08, 0.08, 10, hexc(0x6a6460))
	for i := 0; i < 5; i++ {
		yy := -0.13 + 0.065*float64(i)
		m.Rod(at(0.17, yy, 0.08), at(0.26, yy, 0.1), 0.01, 0.004, 4, hexc(0x8a8680))
	}
	m.SetMat(MatGlass)
	m.Begin(2)
	qhmSeam(m, at, 1, 0, v3(-0.04, 0.02, 0.2), v3(-0.042, 0.02, 0.255), 0.09, hexc(0x2a3438))
	m.SetMat(MatFlat)
	m.Begin(3)
	qhmScorch(m, at, 0.27, 0.2, 1)
}

func qhmColony(m *Mesh, at qhmAt, v int) {
	wall, trim := hexc(0xd8dcd8), hexc(0x3a6a9a)
	switch v {
	case 1:
		con := hexc(0xb8b4a8)
		m.SetMat(MatFerro)
		m.Begin(1)
		qhmTaper(m, at, -0.04, -0.1, 0, 0.08, 0.17, 0.025, 0.17, 0.025, 0, 0, con, con.Scale(1.1))
		m.SetMat(MatPlank)
		m.Begin(2)
		qhmTaper(m, at, 0.02, 0.05, 0.05, 0.065, 0.12, 0.04, 0.12, 0.04, 0, 0, hexc(0x8a6a48), hexc(0x9a7a58))
		for _, x := range []float64{-0.08, 0.12} {
			m.Rod(at(x, 0.05, 0), at(x, 0.05, 0.05), 0.012, 0.012, 4, hexc(0x5a5e62))
		}
	case 2:
		pole := hexc(0x6a6e72)
		m.SetMat(MatMetal)
		m.Begin(1)
		m.Rod(at(0, 0, 0), at(0, 0, 0.3), 0.012, 0.012, 5, pole)
		qhmTaper(m, at, 0, 0, 0.24, 0.4, 0.015, 0.1, 0.015, 0.1, 0, 0, pole.Scale(1.1), pole)
		m.SetMat(MatFlat)
		m.Begin(2)
		qhmSeam(m, at, 1, 0, v3(0.015, 0, 0.26), v3(0.015, 0, 0.38), 0.17, hexc(0x60b0ff))
		qhmSeam(m, at, -1, 0, v3(-0.015, 0, 0.26), v3(-0.015, 0, 0.38), 0.17, hexc(0x60b0ff))
	default:
		m.SetMat(MatPlaster)
		m.Begin(1)
		qhmTaper(m, at, 0, -0.12, 0, 0.26, 0.19, 0.025, 0.19, 0.025, 0, 0, wall, wall.Scale(1.05))
		qhmTaper(m, at, -0.17, 0.0, 0, 0.18-0.06*float64(v/3), 0.025, 0.12, 0.025, 0.12, 0, 0, wall.Scale(0.9), wall)
		m.SetMat(MatPanel)
		m.Begin(2)
		qhmTaper(m, at, 0, -0.12, 0.2, 0.235, 0.195, 0.03, 0.195, 0.03, 0, 0, trim, trim.Scale(1.1))
		m.SetMat(MatPanel)
		m.Face(hexc(0x8a8e92), at(-0.15, -0.09, 0.26), at(0.17, -0.09, 0.26), at(0.2, 0.15, 0.03), at(-0.12, 0.16, 0.0))
		m.SetMat(MatGlass)
		m.Begin(3)
		for _, x := range []float64{-0.09, 0.08} {
			qhmSeam(m, at, 0, 1, v3(x, -0.095, 0.08), v3(x, -0.095, 0.17), 0.07, hexc(0x26343c))
			qhmSeam(m, at, 0, -1, v3(x, -0.145, 0.08), v3(x, -0.145, 0.17), 0.07, hexc(0x26343c))
		}
	}
}

func qhmBlightformMound(m *Mesh, v int) {
	fl, dk, sick := qhmFlesh, hexc(0x6a5a3a), hexc(0x8a9a50)
	m.SetMat(MatSkin)
	m.Begin(1)
	for i := 0; i < 5; i++ {
		a := float64(i)*1.4 + float64(v)
		d := 0.04 + 0.09*qhmRnd(v, i)
		r := 0.06 + 0.04*qhmRnd(v, i+3)
		c := fl.Mix(sick, 0.3*qhmRnd(v, i+6)).Scale(0.85 + 0.2*qhmRnd(v, i+9))
		x, y := math.Cos(a)*d, math.Sin(a)*d
		if xteOld {
			m.Ellipsoid(v3(x, y, -r*0.3), v3(x, y, r*1.4), r, 7, c)
		} else {
			xteBlob(m, v3(x, y, r*0.45), r, r, r*0.95, 3, 6, 0.3, v*31+i*7, c, 0.4, 0.08)
		}
	}
	for i := 0; i < 4; i++ {
		a := float64(i)*1.7 + float64(v)*0.6
		p0 := v3(math.Cos(a)*0.06, math.Sin(a)*0.06, 0.08)
		p1 := v3(math.Cos(a)*0.17, math.Sin(a)*0.17, 0.06)
		p2 := v3(math.Cos(a+0.4)*0.24, math.Sin(a+0.4)*0.24, 0.0)
		m.Rod(p0, p1, 0.016, 0.012, 5, dk)
		m.Rod(p1, p2, 0.012, 0.004, 4, dk)
	}
	m.SetMat(MatFlat)
	m.Begin(2)
	for i := 0; i < 4; i++ {
		a := float64(i)*1.6 + float64(v)
		m.GlowDot(hexc(0xd8e8a0), v3(math.Cos(a)*0.06, math.Sin(a)*0.06, 0.1+0.03*qhmRnd(v, i)), 0.014)
	}
}

func qhmBlightformTendrils(m *Mesh, v int) {
	fl, dk := qhmFlesh.Scale(0.95), hexc(0x5a4a30)
	m.SetMat(MatSkin)
	m.Begin(1)
	if xteOld {
		m.Dome(0, 0, 0, 0.12, 0.06, 8, dk)
	} else {
		xteBlob(m, v3(0, 0, 0), 0.12, 0.12, 0.06, 2, 7, 0.25, v*13+5, dk, 0.35, 0.06)
	}
	for i := 0; i < 3+v%2; i++ {
		a := float64(i)*2.1 + float64(v)*0.8
		h := 0.3 + 0.18*qhmRnd(v, i)
		p0 := v3(math.Cos(a)*0.04, math.Sin(a)*0.04, 0.03)
		p1 := p0.Add(v3(math.Cos(a)*0.06, math.Sin(a)*0.06, h*0.5))
		p2 := p1.Add(v3(-math.Cos(a)*0.05, -math.Sin(a)*0.05, h*0.5))
		m.Rod(p0, p1, 0.03, 0.022, 6, fl)
		m.Rod(p1, p2, 0.022, 0.012, 6, fl.Scale(1.05))
		if xteOld {
			m.Ellipsoid(p2.Add(v3(0, 0, -0.01)), p2.Add(v3(0, 0, 0.07)), 0.032, 6, fl.Mix(hexc(0xd8b0a0), 0.4))
		} else {
			xteBlob(m, p2.Add(v3(0, 0, 0.03)), 0.034, 0.034, 0.045, 3, 5, 0.25, v*7+i, fl.Mix(hexc(0xd8b0a0), 0.4), 0.4, 0.06)
		}
	}
}

func qhmRotemakSpire(m *Mesh, w, H float64, v, fp int, body, lit, dk RGB) {
	sq := math.Sqrt(float64(fp))
	top := body.Scale(1.22)
	at := qhmAt(qhmID)
	lw := 0.03 * sq
	switch v {
	case 1:
		hb := H * 0.5
		m.SetMat(MatPanel)
		m.Begin(1)
		qhmTaper(m, at, 0, 0, 0, hb, w, w, w*0.62, w*0.72, 0, 0, body, top)
		spFootBox(m, -w, -w, w, w, dk)
		m.SetMat(MatFlat)
		m.Begin(5)
		qhmSeam(m, at, 1, 0, v3(w, 0, 0.35), v3(w*0.62, 0, hb*0.95), lw, lit)
		qhmSeam(m, at, 0, 1, v3(0, w, 0.35), v3(0, w*0.72, hb*0.95), lw, lit)
		for i, s := range []float64{-1, 1} {
			m.SetMat(MatPanel)
			m.Begin(11 + 10*i)
			qhmTaper(m, at, w*0.05, s*w*0.4, hb, H, w*0.45, w*0.22, w*0.06, w*0.05, w*0.15, s*w*0.42, body.Scale(1.04), top)
			m.SetMat(MatFlat)
			m.Begin(15 + 10*i)
			qhmSeam(m, at, 1, 0, v3(w*0.5, s*w*0.4, hb+0.05), v3(w*0.26, s*w*0.82, H*0.96), lw*0.8, lit)
		}
		m.Begin(37)
		m.GlowDot(lit, v3(w*0.1, 0, hb+(H-hb)*0.45), 0.08*sq)
		m.GlowDot(lit.Mix(hexc(0xffffff), 0.55), v3(w*0.1, 0, hb+(H-hb)*0.45), 0.04*sq)
	case 2:
		tiers := [][3]float64{{0, 0.45, 1}, {0.45, 0.75, 0.74}, {0.75, 1, 0.5}}
		for i, t := range tiers {
			wi := w * t[2]
			z0, z1 := H*t[0], H*t[1]
			m.SetMat(MatPanel)
			m.Begin(10*i + 1)
			qhmTaper(m, at, 0, 0, z0, z1-0.06*sq, wi, wi, wi*0.86, wi*0.86, 0, 0, body.Scale(1-0.05*float64(i)), top)
			if i == 0 {
				spFootBox(m, -wi, -wi, wi, wi, dk)
			}

			m.SetMat(MatMetal)
			m.Begin(10*i + 3)
			e := wi * 0.98
			qhmTaper(m, at, 0, 0, z1-0.06*sq, z1, e, e, e, e, 0, 0, top.Scale(0.95), top)
			m.SetMat(MatFlat)
			m.Begin(10*i + 5)
			zz := z1 - 0.14*sq
			qhmSeam(m, at, 1, 0, v3(wi*0.87, -wi*0.7, zz), v3(wi*0.87, wi*0.7, zz), lw*0.7, lit)
			qhmSeam(m, at, 0, 1, v3(-wi*0.7, wi*0.87, zz), v3(wi*0.7, wi*0.87, zz), lw*0.7, lit)
			qhmSeam(m, at, 1, 0, v3(wi*0.98, 0, z0+0.3), v3(wi*0.88, 0, zz-0.1), lw, lit.Scale(0.85))
		}
		m.Begin(37)
		m.GlowDot(lit, v3(0, 0, H+0.12*sq), 0.07*sq)
	default:
		m.SetMat(MatPanel)
		m.Begin(1)
		hc := H * 0.86
		qhmTaper(m, at, 0, 0, 0, hc, w, w*0.9, w*0.16, w*0.2, w*0.12, 0, body, top)
		spFootBox(m, -w, -w*0.9, w, w*0.9, dk)
		m.Begin(11)
		qhmTaper(m, at, w*0.12, 0, hc, H, w*0.16, w*0.2, 0.002, 0.002, w*0.2, 0, body.Scale(1.1), top)

		m.Begin(13)
		cr := func(sx float64, z float64) V3 {
			f := z / hc
			if sx > 0 {
				return v3(w-0.72*w*f, -(0.9*w - 0.7*w*f), z)
			}
			return v3(-w+0.96*w*f, 0.9*w-0.7*w*f, z)
		}
		for _, sx := range []float64{1, -1} {
			o := v3(0.7*sx, -0.7*sx, 0)
			z1 := hc * 0.5
			c0 := cr(sx, 0)
			m.Face(body.Scale(0.92), c0, c0.Add(o.Mul(w*0.42)), cr(sx, z1*0.3).Add(o.Mul(w*0.3)), cr(sx, z1))
		}
		m.SetMat(MatFlat)
		m.Begin(15)
		qhmSeam(m, at, 1, 0, v3(w, 0, 0.35), v3(w*0.3, 0, hc*0.97), lw, lit)
		qhmSeam(m, at, 0, 1, v3(0, w*0.9, 0.35), v3(w*0.12, w*0.2, hc*0.97), lw, lit)
		for k := 1; k <= int(H/1.4); k++ {
			z := float64(k) * 1.4 * 0.8
			f := z / hc
			xr := w + (w*0.28-w)*f
			yr := w*0.9 + (w*0.2-w*0.9)*f
			qhmSeam(m, at, 1, 0, v3(xr, -yr*0.6, z), v3(xr, yr*0.6, z), lw*0.6, lit.Scale(0.8))
			qhmSeam(m, at, 0, 1, v3(-xr*0.6+w*0.12*f, yr, z), v3(xr*0.6+w*0.12*f, yr, z), lw*0.6, lit.Scale(0.8))
		}
		m.Begin(37)
		m.GlowDot(lit.Mix(hexc(0xffffff), 0.4), v3(w*0.32, 0, H+0.04), 0.05*sq)
	}
}
