package main

import "math"

// ---- living bodies of the Kabila swarm ----
// Shared parts for the ships, warships and traders that are beasts rather than machines: skins
// through rings of flesh, overlapping carapace plates, horns, tentacles, membrane wings and sacs.

type kabBody struct {
	m                         *Mesh
	ph, atk                   float64 // phase of the breath and writhing; how far an attack has come
	shell, shell2, flesh, raw RGB
	mauve, bone, tooth, wing  RGB
	amber, ember, pc          RGB
}

// kabilaKind: 1 수확자, 2 선봉군, 3 본 함대; 0 for everyone else.
func kabilaKind(f *SFFaction) int {
	if f != nil {
		switch f.Key {
		case "kabilareap":
			return 1
		case "kabilavanguard":
			return 2
		case "kabilafleet":
			return 3
		}
	}
	return 0
}

func kabNew(m *Mesh, c *SFCtx, kind int) *kabBody {
	b := &kabBody{m: m, atk: c.Atk, ph: 2 * math.Pi * summonBeat(c), pc: c.PC,
		shell: hexc(0x553630), shell2: hexc(0x33211f), flesh: hexc(0x80433a), raw: hexc(0xa3564a), mauve: hexc(0x94626a),
		bone: hexc(0xccae88), tooth: hexc(0xecdcb8), wing: hexc(0xa5604c), amber: hexc(0xf0a040), ember: hexc(0xff7a30)}
	switch kind {
	case 2:
		b.shell, b.shell2, b.flesh, b.raw = hexc(0x6a2f26), hexc(0x3e1a18), hexc(0x964636), hexc(0xb65c40)
		b.wing, b.amber = hexc(0xb4583a), hexc(0xf4b43c)
	case 3:
		b.shell, b.shell2, b.flesh, b.raw = hexc(0x572937), hexc(0x331822), hexc(0x8b3d50), hexc(0xa84f5e)
		b.wing, b.mauve = hexc(0x9c4a5c), hexc(0x9a6488)
	}
	m.SetMat(MatSkin)
	return b
}

// kabKey: smooth interpolation through (t, value) pairs.
func kabKey(t float64, ks ...[2]float64) float64 {
	for i := 0; i+1 < len(ks); i++ {
		if t <= ks[i+1][0] {
			u := math.Max(0, (t-ks[i][0])/(ks[i+1][0]-ks[i][0]))
			u = u * u * (3 - 2*u)
			return ks[i][1] + (ks[i+1][1]-ks[i][1])*u
		}
	}
	return ks[len(ks)-1][1]
}

// skin: a closed surface through rows of rings, facing outwards while x grows with t.
func (b *kabBody) skin(rows, n int, f func(t, a float64) V3, col func(i, k int, t, a float64) RGB) {
	for i := 0; i < rows; i++ {
		t0, t1 := float64(i)/float64(rows), float64(i+1)/float64(rows)
		for k := 0; k < n; k++ {
			a0, a1 := 2*math.Pi*float64(k)/float64(n), 2*math.Pi*float64(k+1)/float64(n)
			b.m.Face(col(i, k, t0, a0), f(t0, a0), f(t0, a1), f(t1, a1), f(t1, a0))
		}
	}
}

// hide: mottled flesh, darker shell towards the back.
func (b *kabBody) hide(i, k int, t, a float64) RGB {
	c := b.flesh.Mix(b.shell, .5+.45*math.Sin(a))
	if v := math.Sin(5*a + 3*math.Sin(8*t)); v > .9 && math.Sin(a) < .4 {
		c = b.mauve
	}
	return c.Scale(.88 + .2*saHash(i*61+k))
}

// torso: a segmented body along a spine, half width w and half height h.
func (b *kabBody) torso(rows, n, segs int, spine func(t float64) V3, w, h func(t float64) float64) {
	b.skin(rows, n, func(t, a float64) V3 {
		k := 1 + .045*math.Abs(math.Sin(t*float64(segs)*math.Pi)) + .025*math.Sin(5*a+9*t)
		return spine(t).Add(v3(0, w(t)*math.Cos(a)*k, h(t)*math.Sin(a)*k))
	}, b.hide)
}

// plates: overlapping carapace plates down a spine, each with a pale raised rim and a painted ridge.
func (b *kabBody) plates(n, K int, t0, t1, L, lift float64, spine func(t float64) V3, w, h func(t float64) float64) {
	for i := 0; i < n; i++ {
		t := t0 + (t1-t0)*float64(i)/float64(max(1, n-1))
		o, ww, hh := spine(t), w(t), h(t)
		pt := func(q float64, k int, up float64) V3 {
			a := math.Pi * (.03 + .94*float64(k)/float64(K))
			rag := .1 * L * math.Sin(float64(k)*1.9+float64(i)*2) * (1 - q)
			return o.Add(v3(L*(q-.7)-rag-.3*L*math.Sin(a)*(1-q), (ww*1.05+up)*math.Cos(a), (hh*1.05+up)*math.Sin(a)))
		}
		const Q = 3
		for q := 0; q < Q; q++ {
			q0, q1 := float64(q)/Q, float64(q+1)/Q
			l0, l1 := lift*(1-q0), lift*(1-q1)
			for k := 0; k < K; k++ {
				c := b.shell.Mix(b.shell2, .7*q1).Scale(.92 + .16*saHash(i*31+k*3+q))
				if q == 0 {
					c = b.shell.Mix(b.bone, .42)
				} else if k == K/2 || k == K/2-1 {
					c = c.Mix(b.pc, .55)
				}
				b.m.Face(c, pt(q0, k, l0), pt(q0, k+1, l0), pt(q1, k+1, l1), pt(q1, k, l1))
				if q == 0 {
					b.m.Face(b.shell2, pt(0, k, 0), pt(0, k+1, 0), pt(0, k+1, lift), pt(0, k, lift))
				}
			}
		}
	}
}

// horn: a ringed claw or tusk, dark at the root.
func (b *kabBody) horn(p []V3, r float64, n int, col RGB) {
	i0 := len(b.m.cur.F)
	rvTubeR(b.m, p, func(t float64) float64 { return r*math.Pow(1-t, .8) + .04*r }, n, col, true)
	for q := i0; q < len(b.m.cur.F); q++ {
		row := (q - i0) / n
		t := float64(row) / float64(len(p)-1)
		b.m.cur.F[q].C = col.Mix(b.shell2, .6*math.Max(0, .7-t)).Scale(.9 + .14*float64(row%2))
	}
}

// arm: a tentacle, or any soft tube that thins towards its tip.
func (b *kabBody) arm(p []V3, r float64, n int, col, tip RGB) {
	i0 := len(b.m.cur.F)
	rvTubeR(b.m, p, func(t float64) float64 { return r * (1 - .92*t) }, n, col, true)
	for q := i0; q < len(b.m.cur.F); q++ {
		t := float64((q-i0)/n) / float64(len(p)-1)
		b.m.cur.F[q].C = col.Mix(tip, .75*t).Scale(.88 + .2*saHash(q))
	}
}

// tube: a ribbed gun organ or siphon with its own profile, open at the far end.
func (b *kabBody) tube(p []V3, r func(t float64) float64, n int, col, rib RGB, glow float64) {
	i0 := len(b.m.cur.F)
	rvTubeR(b.m, p, r, n, col, false)
	for q := i0; q < len(b.m.cur.F); q++ {
		row := (q - i0) / n
		c := col
		if row%2 == 1 {
			c = rib
		}
		b.m.cur.F[q].C = c.Scale(.9 + .16*saHash(q))
	}
	e := p[len(p)-1]
	b.m.GlowDot(b.ember, e, r(1)*(.8+.5*glow))
}

// sac: a swollen bladder; vein colours run over it and it glows from within.
func (b *kabBody) sac(o V3, rx, ry, rz float64, rows, n int, col, vein RGB, glow bool) {
	p := 1 + .04*math.Sin(b.ph+o.X*3)
	b.skin(rows, n, func(t, a float64) V3 {
		th := math.Pi * t
		r := math.Sin(th) * p * (1 + .04*math.Sin(3*a+2*th))
		return o.Add(v3(-rx*p*math.Cos(th), ry*r*math.Cos(a), rz*r*math.Sin(a)))
	}, func(i, k int, t, a float64) RGB {
		v := math.Max(0, math.Sin(4*a+5*math.Sin(6*t))) // soft veins, and darker towards the root
		return col.Mix(vein, .1+.3*v*v+.28*math.Max(0, -math.Sin(a))).Scale(.94 + .1*saHash(i*17+k))
	})
	if glow {
		b.m.GlowDot(col.Mix(hexc(0xffffff), .25), o.Add(v3(.15*rx, 0, rz*.86)), .3*math.Min(rx, ry))
	}
}

// membrane: bone fingers from a root with a veined skin between them, tips painted in the team colour.
func (b *kabBody) membrane(root V3, tips []V3, side, flap, r float64, steps int) {
	rot := func(p V3) V3 {
		d := p.Sub(root)
		ca, sa := math.Cos(flap), math.Sin(flap)*side
		return root.Add(v3(d.X, d.Y*ca-d.Z*sa, d.Y*sa+d.Z*ca))
	}
	fin := make([][]V3, len(tips))
	for i, tp := range tips {
		l := tp.Len()
		fin[i] = saCurve(root, v3(tp.X*.5+.15*l, tp.Y*.6, .3*l), root.Add(tp), v3(tp.X*.9-.1*l, tp.Y*.8, -.28*l), steps)
		for q := range fin[i] {
			fin[i][q] = rot(fin[i][q])
		}
		if r > 0 {
			b.horn(fin[i], r*(1-.09*float64(i)), 5, b.bone)
		}
	}
	old := b.m.SetMat(MatFlat)
	const S = 4
	for i := 0; i+1 < len(fin); i++ {
		at := func(q, z int) V3 {
			u, v := float64(z)/S, float64(q)/float64(steps)
			p := saLerp(fin[i][q], fin[i+1][q], u)
			return root.Add(p.Sub(root).Mul(1 - .2*math.Sin(math.Pi*u)*v))
		}
		for q := 1; q < steps; q++ {
			for z := 0; z < S; z++ {
				v := float64(q) / float64(steps)
				c := b.wing.Mix(b.flesh, .5*(1-v)).Scale(.86 + .22*saHash(i*131+q*17+z))
				if (q*3+z*2+i)%6 == 0 {
					c = c.Mix(b.shell2, .35)
				}
				if v > .8 {
					c = c.Mix(b.pc, .5)
				}
				p := [4]V3{at(q, z), at(q, z+1), at(q+1, z+1), at(q+1, z)}
				b.m.Face(c, p[0], p[1], p[2], p[3])
				b.m.Face(c.Scale(.8), p[3], p[2], p[1], p[0])
			}
		}
	}
	b.m.SetMat(old)
}

// jaws: hooked mandibles round a mouth at o, opening in an attack.
func (b *kabBody) jaws(o V3, r, l float64, n int) {
	b.m.GlowDot(b.ember, o.Add(v3(.05*l, 0, 0)), r*(.5+.35*b.atk))
	for i := 0; i < n; i++ {
		a := math.Pi*2*(float64(i)+.5)/float64(n) - math.Pi/2
		d := v3(0, math.Cos(a), math.Sin(a))
		p := o.Add(d.Mul(r))
		b.horn(saCurve(p, d.Mul(1.1*l).Add(v3(.4*l, 0, 0)), p.Add(d.Mul(r*(.1+.8*b.atk))).Add(v3(l, 0, 0)), d.Mul(-.9*l).Add(v3(.7*l, 0, 0)), 6), .2*l, 6, b.shell.Mix(b.bone, .55))
	}
}

// eyes: a row of amber eyes on both sides of a head.
func (b *kabBody) eyes(o V3, y, dx, r float64, n int) {
	for _, s := range []float64{-1, 1} {
		for i := 0; i < n; i++ {
			b.m.GlowDot(b.amber, o.Add(v3(-dx*float64(i), s*(y+.25*dx*float64(i)), .3*dx*float64(i))), r*(1-.18*float64(i)))
		}
	}
}

// trail: tentacles streaming back from a ring round o.
func (b *kabBody) trail(o V3, w, h, l, r float64, n, steps int) {
	for i := 0; i < n; i++ {
		a := 2*math.Pi*float64(i)/float64(n) + .3
		k := .65 + .5*saHash(i*7+n)
		q := o.Add(v3(0, w*math.Cos(a), h*math.Sin(a)))
		p := saCurve(q, v3(-.6*l, .6*w*math.Cos(a), .5*h*math.Sin(a)), q.Add(v3(-l*k, .8*w*math.Cos(a), .5*h*math.Sin(a)-.2*l)), v3(-.7*l, 0, -.3*l), steps)
		writhe(p, .12*l, b.ph+float64(i)*2.1)
		b.arm(p, r*(.75+.5*saHash(i)), 6, b.flesh.Mix(b.shell, .4*saHash(i*5)), b.mauve)
	}
}
