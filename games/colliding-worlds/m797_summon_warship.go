package main

import "math"

// Detailed models of the summoned units. Facing +X, z up; the caller scales each to its listed size.

func saHash(n int) float64 {
	x := math.Sin(float64(n)*127.1+311.7) * 43758.5453
	return x - math.Floor(x)
}

func saLerp(a, b V3, t float64) V3 { return a.Add(b.Sub(a).Mul(t)) }

// saSlab: a tapered armour beam from a to b with a chamfered section (w: half width, h: half height).
func saSlab(m *Mesh, a, b, up V3, w0, h0, w1, h1 float64, col, top RGB) {
	d := b.Sub(a).Norm()
	s := up.Cross(d).Norm()
	u := d.Cross(s).Norm()
	ring := func(p V3, w, h float64) [8]V3 {
		c := .55
		q := [8][2]float64{{-w, -h * c}, {-w * c, -h}, {w * c, -h}, {w, -h * c}, {w, h * c}, {w * c, h}, {-w * c, h}, {-w, h * c}}
		var o [8]V3
		for i, v := range q {
			o[i] = p.Add(s.Mul(v[0])).Add(u.Mul(v[1]))
		}
		return o
	}
	p, q := ring(a, w0, h0), ring(b, w1, h1)
	for i := 0; i < 8; i++ {
		k := (i + 1) % 8
		c := col
		if i >= 4 && i <= 6 {
			c = top
		}
		m.Face(c, p[i], p[k], q[k], q[i])
	}
	m.Face(col, q[0], q[1], q[2], q[3], q[4], q[5], q[6], q[7])
	m.Face(col, p[7], p[6], p[5], p[4], p[3], p[2], p[1], p[0])
}

// saTurret: a gun turret with n barrels standing on p (normal +n), barrels along +X.
func saTurret(m *Mesh, p V3, side, k, lift float64, n int, col, gun, gold RGB) {
	z := v3(0, side*math.Sin(lift), math.Cos(lift))
	x := v3(1, 0, 0)
	y := z.Cross(x)
	f := Frame{p.Add(z.Mul(.05 * k)), x, y, z}
	m.LatheAxis(p.Sub(z.Mul(.03*k)), z, .07*k, [][2]float64{{0, .2 * k}, {.7, .2 * k}, {1, .16 * k}}, 12, gold, true)
	f.O = p.Add(z.Mul(.1 * k))
	m.BevelBox(f, .17*k, .15*k, .06*k, .03*k, col, col.Scale(1.12))
	for i := 0; i < n; i++ {
		o := (float64(i) - float64(n-1)/2) * .085 * k
		a := f.O.Add(y.Mul(o)).Add(x.Mul(.12 * k))
		m.Rod(a, a.Add(x.Mul(.36*k)), .02*k, .016*k, 6, gun)
		m.Rod(a.Add(x.Mul(.33*k)), a.Add(x.Mul(.39*k)), .027*k, .027*k, 6, gold)
	}
}

// ---- 성왕: a royal line battleship ----
// A long armoured spindle with a golden ram bow and spinal gun, terraced decks and a tall bridge
// aft, a segmented power ring amidships and two pairs of swept claws carrying broadside batteries.
func summonWarship(m *Mesh, c *SFCtx) {
	ivory, slate, dark := hexc(0xcfccc2), hexc(0x737c88), hexc(0x262b33)
	gold, cyan, warm := hexc(0xc99a3e), hexc(0x74e4ff), hexc(0xffdf9a)
	pc := c.PC
	m.Begin(1)
	// hull sections: x, half width, top, bottom
	st := [][4]float64{{-4.6, .5, .42, -.42}, {-4.3, .78, .62, -.6}, {-3.5, .95, .78, -.78}, {-2.4, 1.02, .84, -.92}, {-1.1, 1.05, .82, -.98},
		{.3, .98, .74, -.94}, {1.6, .82, .6, -.8}, {2.8, .6, .43, -.6}, {3.8, .38, .26, -.38}, {4.5, .2, .13, -.2}}
	at := func(x float64) (w, t, b float64) {
		for i := 0; i+1 < len(st); i++ {
			if x <= st[i+1][0] {
				k := (x - st[i][0]) / (st[i+1][0] - st[i][0])
				return st[i][1] + (st[i+1][1]-st[i][1])*k, st[i][2] + (st[i+1][2]-st[i][2])*k, st[i][3] + (st[i+1][3]-st[i][3])*k
			}
		}
		l := st[len(st)-1]
		return l[1], l[2], l[3]
	}
	// section: flat deck, sloped shoulder, vertical belt, sloped bilge, keel
	sec := func(x float64) []V3 {
		w, t, b := at(x)
		q := [][2]float64{{0, t}, {.3 * w, t}, {.58 * w, t * .97}, {.82 * w, t * .55}, {w, t * .14}, {w, b * .22}, {.86 * w, b * .55}, {.52 * w, b * .86}, {.16 * w, b}, {0, b}}
		var o []V3
		for _, v := range q {
			o = append(o, v3(x, v[0], v[1]))
		}
		return o
	}
	m.SetMat(MatPanel)
	const N = 46
	for i := 0; i < N; i++ {
		x0, x1 := -4.6+9.1*float64(i)/N, -4.6+9.1*float64(i+1)/N
		a, b := sec(x0), sec(x1)
		for j := 0; j+1 < len(a); j++ {
			h := saHash(i*17 + j*5)
			col := ivory
			if j >= 5 {
				col = slate
			}
			if j == 4 { // armour belt with the player's colour in long bays
				col = dark.Mix(slate, .35)
				if i%6 >= 1 && i%6 <= 3 {
					col = pc.Mix(dark, .2)
				}
			}
			col = col.Scale(.9 + .14*h)
			if saHash(i*31+j*3+9) < .07 {
				col = col.Scale(.8)
			}
			for _, s := range []float64{-1, 1} {
				p, q, r, u := a[j], a[j+1], b[j+1], b[j]
				p.Y, q.Y, r.Y, u.Y = p.Y*s, q.Y*s, r.Y*s, u.Y*s
				if s > 0 {
					m.Face(col, p, q, r, u)
				} else {
					m.Face(col, u, r, q, p)
				}
			}
		}
	}
	m.Face(dark, func() []V3 {
		a := sec(-4.6)
		var o []V3
		for i := range a {
			o = append(o, a[i])
		}
		for i := len(a) - 2; i > 0; i-- {
			o = append(o, v3(a[i].X, -a[i].Y, a[i].Z))
		}
		for i, j := 0, len(o)-1; i < j; i, j = i+1, j-1 {
			o[i], o[j] = o[j], o[i]
		}
		return o
	}()...)
	// belt trims, window rows and ribs
	for _, s := range []float64{-1, 1} {
		for i := 0; i < N; i++ {
			x0, x1 := -4.6+9.1*float64(i)/N, -4.6+9.1*float64(i+1)/N
			w0, t0, b0 := at(x0)
			w1, t1, b1 := at(x1)
			m.SetMat(MatMetal)
			m.Rod(v3(x0, s*w0*1.01, t0*.14), v3(x1, s*w1*1.01, t1*.14), .022, .022, 5, gold)
			m.Rod(v3(x0, s*w0*1.01, b0*.22), v3(x1, s*w1*1.01, b1*.22), .022, .022, 5, gold)
			if x1 < 3.6 {
				for k := 0; k < 3; k++ {
					if saHash(i*7+k*3+int(s)) < .22 {
						continue
					}
					x := x0 + (x1-x0)*(.2+.3*float64(k))
					w, t, _ := at(x)
					y, z := s*w*.915, t*.34
					m.Glow(warm.Scale(.85+.2*saHash(i+k*9)), v3(x, y+s*.012, z-.02), v3(x+.035, y+s*.012, z-.02), v3(x+.035, y, z+.02), v3(x, y, z+.02))
				}
			}
			if i%4 == 0 && x0 < 3.6 { // vertical ribs over belt and bilge
				a := sec(x0)
				for j := 3; j < 8; j++ {
					p, q := a[j], a[j+1]
					p.Y, q.Y = p.Y*s*1.02, q.Y*s*1.02
					m.Rod(p, q, .035, .035, 5, slate.Scale(.8))
				}
			}
		}
	}
	// ram bow and spinal gun
	m.SetMat(MatMetal)
	m.LatheAxis(v3(4.42, 0, -.02), v3(1, 0, 0), .5, [][2]float64{{0, .24}, {.25, .25}, {.3, .19}, {.8, .15}, {1, .15}}, 16, gold, false)
	m.LatheAxis(v3(4.9, 0, -.02), v3(-1, 0, 0), .16, [][2]float64{{0, .15}, {.05, .11}, {1, .08}}, 16, dark, true)
	m.GlowDot(cyan, v3(4.93, 0, -.02), .09+.05*c.Atk)
	for _, s := range []float64{-1, 1} {
		publicFin(m, v3(3.2, .42*s, .12), v3(5, .3*s, .02), v3(3.3, .56*s, -.18), .06, gold)
		publicFin(m, v3(3, .12*s, -.5), v3(4.9, .04*s, -.36), v3(2.6, .1*s, -.98), .05, gold)
		m.Rod(v3(2.2, .3*s, .56), v3(4.35, .1*s, .2), .03, .02, 6, gold)
	}
	// terraced superstructure along the spine
	type deck struct{ x0, x1, w, z, h float64 }
	decks := []deck{{-3.9, 1.5, .52, .72, .24}, {-3.6, .5, .42, .94, .22}, {-3.35, -.5, .33, 1.14, .22}, {-3.1, -1.4, .25, 1.34, .24}}
	for di, d := range decks {
		m.SetMat(MatPanel)
		prof := [][2]float64{{d.x0, -d.w * .7}, {d.x0 + .2, -d.w}, {d.x1 - .5, -d.w}, {d.x1, -d.w * .3}, {d.x1, d.w * .3}, {d.x1 - .5, d.w}, {d.x0 + .2, d.w}, {d.x0, d.w * .7}}
		m.ExtrudeZ(Frame{v3(0, 0, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, prof, d.z, d.z+d.h, .035, ivory.Scale(.88), ivory.Scale(1.02))
		n := int((d.x1 - d.x0 - .8) / .11)
		for i := 0; i < n; i++ {
			for _, s := range []float64{-1, 1} {
				if saHash(di*91+i*5+int(s)) < .25 {
					continue
				}
				x, y := d.x0+.25+.11*float64(i), s*(d.w+.004)
				m.Glow(warm, v3(x, y, d.z+.1), v3(x+.05, y, d.z+.1), v3(x+.05, y, d.z+.145), v3(x, y, d.z+.145))
			}
		}
		m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(d.x0+.2, s*d.w, d.z+d.h), v3(d.x1-.5, s*d.w, d.z+d.h), .016, .016, 5, gold)
		}
		for i := 0; i < 16; i++ { // deck fittings
			x := d.x0 + .3 + (d.x1-d.x0-1)*saHash(di*51+i*3)
			y := d.w * (.55 + .35*saHash(di*37+i*7)) * float64(1-2*(i%2))
			b := .03 + .04*saHash(i*13+di)
			m.BevelBox(Frame{v3(x, y, d.z+d.h+b*.5), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, b*1.6, b, b*.5, .008, slate, slate.Scale(1.2))
		}
	}
	// bridge tower: a keep with a crown of spires
	m.SetMat(MatPanel)
	m.BevelBox(Frame{v3(-2.55, 0, 1.86), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, .3, .2, .3, .06, ivory.Scale(.9), ivory)
	m.BevelBox(Frame{v3(-2.5, 0, 2.2), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, .36, .5, .1, .05, ivory, ivory.Scale(1.08))
	for i := 0; i < 11; i++ {
		y := -.42 + .084*float64(i)
		m.Glow(cyan, v3(-2.136, y-.03, 2.17), v3(-2.136, y+.03, 2.17), v3(-2.136, y+.03, 2.235), v3(-2.136, y-.03, 2.235))
	}
	m.SetMat(MatMetal)
	m.Frustum(-2.6, 0, 2.29, .5, .13, .02, 8, gold)
	m.Rod(v3(-2.6, 0, 2.7), v3(-2.6, 0, 3.15), .018, .006, 5, gold)
	for _, s := range []float64{-1, 1} {
		m.Frustum(-2.65, .3*s, 2.29, .3, .07, .012, 6, gold)
		m.Rod(v3(-2.8, .46*s, 2.2), v3(-2.95, .5*s, 2.85), .014, .006, 5, dark)
		m.LatheAxis(v3(-2.2, .4*s, 2.3), v3(.5, 0, .9), .08, [][2]float64{{0, .02}, {.5, .09}, {1, .13}}, 12, slate, false)
	}
	m.GlowDot(cyan, v3(-2.6, 0, 3.16), .05)
	// power ring round the hull
	const rx, rr = -.55, 1.72
	m.Torus(v3(rx, 0, -.05), v3(1, 0, 0), rr, .1, 48, 8, slate)
	for i := 0; i < 24; i++ {
		a := 2 * math.Pi * (float64(i) + .5) / 24
		y, z := v3(0, math.Cos(a), math.Sin(a)), v3(0, -math.Sin(a), math.Cos(a))
		o := v3(rx, 0, -.05).Add(y.Mul(rr))
		m.SetMat(MatPanel)
		col := ivory
		if i%6 == 2 {
			col = pc
		}
		m.BevelBox(Frame{o, v3(1, 0, 0), z, y}, .22, .17, .13, .035, col.Scale(.9), col)
		p := o.Sub(y.Mul(.137))
		m.Glow(cyan, p.Add(v3(-.13, 0, 0)).Sub(z.Mul(.12)), p.Add(v3(-.13, 0, 0)).Add(z.Mul(.12)), p.Add(v3(.13, 0, 0)).Add(z.Mul(.12)), p.Add(v3(.13, 0, 0)).Sub(z.Mul(.12)))
		q := o.Add(v3(.224, 0, 0))
		m.Glow(cyan, q.Sub(z.Mul(.1)).Sub(y.Mul(.02)), q.Add(z.Mul(.1)).Sub(y.Mul(.02)), q.Add(z.Mul(.1)).Add(y.Mul(.02)), q.Sub(z.Mul(.1)).Add(y.Mul(.02)))
	}
	m.SetMat(MatMetal)
	for _, a := range []float64{.5, 2.64, -.62, -2.52} {
		d := v3(0, math.Cos(a), math.Sin(a))
		o := v3(rx, 0, -.05)
		saSlab(m, o.Add(d.Mul(.75)), o.Add(d.Mul(1.62)), v3(1, 0, 0), .06, .2, .05, .12, slate, slate.Scale(1.15))
	}
	// swept claws
	for _, s := range []float64{-1, 1} {
		for w := 0; w < 2; w++ {
			up := w == 0
			k, z := 1., .02
			if !up {
				k, z = .74, -.52
			}
			root, elbow, tip := v3(-2.3+.3*float64(w), .85*s, z), v3(-1.95, (.85+2.0*k)*s, z+ternF(up, .34, -.4)), v3(1.9*k+.1, (.85+1.95*k)*s, z+ternF(up, .22, -.36))
			mid := saLerp(elbow, tip, .45).Add(v3(0, .22*k*s, 0))
			zup := v3(0, 0, 1)
			m.SetMat(MatPanel)
			saSlab(m, root, elbow, zup, .62*k, .17*k, .46*k, .13*k, slate.Scale(.95), ivory)
			knee := elbow.Add(v3(.42*k, .3*k*s, 0))
			saSlab(m, saLerp(root, elbow, .93), knee, zup, .44*k, .135*k, .32*k, .14*k, slate.Scale(.95), ivory)
			saSlab(m, knee.Sub(v3(.12*k, .04*k*s, 0)), mid, zup, .3*k, .14*k, .22*k, .115*k, slate.Scale(.95), ivory)
			m.LatheAxis(knee.Add(v3(-.04, 0, .1*k)), v3(0, 0, 1), .1*k, [][2]float64{{0, .24 * k}, {.7, .24 * k}, {1, .17 * k}}, 16, gold, true)
			saSlab(m, mid.Sub(v3(.1, 0, 0)), tip, zup, .22*k, .12*k, .04*k, .035*k, gold.Scale(.9), gold)
			m.SetMat(MatMetal)
			m.Rod(root.Add(v3(.6*k, 0, .1*k)), elbow.Add(v3(.42*k, -.06*s, .08*k)), .03*k, .03*k, 6, gold)
			m.Rod(root.Add(v3(-.6*k, 0, .1*k)), elbow.Add(v3(-.44*k, 0, .08*k)), .03*k, .03*k, 6, gold)
			for i := 0; i < 5; i++ { // plating seams and lamps across the wing
				t := .12 + .18*float64(i)
				p := saLerp(root, elbow, t)
				ww := (.62 + (.46-.62)*t) * k
				h := (.17 + (.13-.17)*t) * k
				m.Groove(p.Add(v3(-ww*.5, 0, h+.004)), p.Add(v3(ww*.5, 0, h+.004)), v3(0, 0, 1), .02, dark)
				m.GlowDot(warm, p.Add(v3(ww*.97, 0, 0)), .022)
			}
			pp := saLerp(root, elbow, .82)
			h := .15 * k
			m.SetMat(MatPanel)
			m.Face(pc, pp.Add(v3(-.25*k, -.16*s, h)), pp.Add(v3(.25*k, -.16*s, h)), pp.Add(v3(.25*k, .12*s, h)), pp.Add(v3(-.25*k, .12*s, h)))
			m.Face(pc, pp.Add(v3(-.25*k, .12*s, h)), pp.Add(v3(.25*k, .12*s, h)), pp.Add(v3(.25*k, -.16*s, h)), pp.Add(v3(-.25*k, -.16*s, h)))
			if up {
				for i := 0; i < 3; i++ {
					p := saLerp(root, elbow, .2+.24*float64(i))
					saTurret(m, p.Add(v3(.22, 0, .15)), 0, .72, 0, 2, slate, dark, gold)
				}
				for i := 0; i < 3; i++ {
					p := saLerp(elbow.Add(v3(.42*k, .3*k*s, 0)), mid, .34+.27*float64(i))
					saTurret(m, p.Add(v3(0, 0, .13)), 0, .55, 0, 2, slate, dark, gold)
				}
			}
			m.GlowDot(cyan, tip, .05*k+.05*c.Atk)
		}
		// broadside casemates
		for i := 0; i < 9; i++ {
			x := -3.4 + .62*float64(i)
			if math.Abs(x-rx) < .4 {
				continue
			}
			w, t, _ := at(x)
			saTurret(m, v3(x, s*w*.76, t*.68), s, .5, .75, 2, slate, dark, gold)
		}
	}
	// main battery on the centre line
	for i, x := range []float64{2.55, 1.85, .95} {
		_, t, _ := at(x)
		z := t
		if i == 2 {
			z = .97
		}
		saTurret(m, v3(x, 0, z), 0, 1.25-.12*float64(i), 0, 3, ivory.Scale(.85), dark, gold)
	}
	// keel fin and ventral lance
	publicFin(m, v3(-3.6, 0, -.7), v3(-3.2, 0, -1.9), v3(-1.6, 0, -.9), .08, slate)
	publicFin(m, v3(-3.75, 0, -.7), v3(-3.3, 0, -1.98), v3(-3.3, 0, -.8), .1, gold)
	m.Rod(v3(-1.4, 0, -1.12), v3(2.5, 0, -.92), .09, .06, 10, slate)
	for i := 0; i < 6; i++ {
		x := -1.2 + .6*float64(i)
		m.Rod(v3(x, 0, -1.11+.031*float64(i)), v3(x+.09, 0, -1.11+.031*float64(i)), .13, .13, 10, gold)
	}
	// engines
	for _, e := range [][3]float64{{0, .02, .3}, {.5, .22, .2}, {-.5, .22, .2}, {.42, -.3, .19}, {-.42, -.3, .19}} {
		o := v3(-4.5, e[0], e[1])
		m.LatheAxis(o, v3(-1, 0, 0), .45, [][2]float64{{0, e[2] * .75}, {.4, e[2] * .85}, {.45, e[2] * 1.02}, {1, e[2] * 1.12}}, 18, slate, false)
		m.LatheAxis(o.Add(v3(-.45, 0, 0)), v3(1, 0, 0), .3, [][2]float64{{0, e[2] * 1.1}, {.1, e[2] * .92}, {1, e[2] * .6}}, 18, dark, false)
		for q := 0; q < 3; q++ {
			m.GlowDot(cyan.Mix(hexc(0xffffff), .3*float64(q)), o.Add(v3(-.3-.05*float64(q), 0, 0)), e[2]*(.8-.24*float64(q)))
		}
		m.Torus(o.Add(v3(-.44, 0, 0)), v3(1, 0, 0), e[2]*1.11, .025, 20, 5, gold)
	}
	m.Begin(1)
}
