package main

import "math"

// ---- 심연포식자: a huge living beast of the Kabila swarm ----
// A round lamprey maw ringed with hooked claws, a beaked inner head behind it, a segmented
// carapace over raw flesh, bone arches and two great tusks bent over an amber brain sac, veined
// wings, swollen flank sacs with spore chimneys, a forked tail, and tentacles everywhere: hanging
// from the belly, trailing behind and feeling round the mouth. Facing +X, z up.
func summonAbyss(m *Mesh, c *SFCtx) {
	shell, shell2, flesh := hexc(0x4a2f2b), hexc(0x2e1d1d), hexc(0x763a32)
	raw, mauve, dark := hexc(0x984c42), hexc(0x8e5a64), hexc(0x170d10)
	bone, bone2, tooth := hexc(0xc9a983), hexc(0x8a6a50), hexc(0xecdcb8)
	amber, ember, wing := hexc(0xf0a040), hexc(0xff7a30), hexc(0xa0604e)
	pc := c.PC
	ph := 2 * math.Pi * summonBeat(c)
	atk := c.Atk
	m.SetMat(MatSkin)
	// loft: a closed skin through rows of rings, front face outwards while x grows
	loft := func(rows, n int, f func(t, a float64) V3, col func(i, k int, t, a float64) RGB) {
		for i := 0; i < rows; i++ {
			t0, t1 := float64(i)/float64(rows), float64(i+1)/float64(rows)
			for k := 0; k < n; k++ {
				a0, a1 := 2*math.Pi*float64(k)/float64(n), 2*math.Pi*float64(k+1)/float64(n)
				m.Face(col(i, k, t0, a0), f(t0, a0), f(t0, a1), f(t1, a1), f(t1, a0))
			}
		}
	}
	// key: smooth interpolation through (t, value) pairs
	key := func(ks [][2]float64, t float64) float64 {
		for i := 0; i+1 < len(ks); i++ {
			if t <= ks[i+1][0] {
				u := (t - ks[i][0]) / (ks[i+1][0] - ks[i][0])
				u = u * u * (3 - 2*u)
				return ks[i][1] + (ks[i+1][1]-ks[i][1])*u
			}
		}
		return ks[len(ks)-1][1]
	}
	horn := func(p []V3, r float64, n int, col RGB) { // a ringed claw or tusk, dark at the root
		i0 := len(m.cur.F)
		rvTubeR(m, p, func(t float64) float64 { return r*math.Pow(1-t, .8) + .006 }, n, col, true)
		for q := i0; q < len(m.cur.F); q++ {
			row := (q - i0) / n
			t := float64(row) / float64(len(p)-1)
			m.cur.F[q].C = col.Mix(bone2, .55*(1-t)).Scale(.9 + .14*float64(row%2))
		}
	}
	arm := func(p []V3, r float64, n int, col, tip RGB) { // a tentacle, paler suckers below
		i0 := len(m.cur.F)
		rvTubeR(m, p, func(t float64) float64 { return r*(1-.94*t) + .006 }, n, col, true)
		for q := i0; q < len(m.cur.F); q++ {
			row, k := (q-i0)/n, (q-i0)%n
			t := float64(row) / float64(len(p)-1)
			cc := col.Mix(tip, .75*t)
			if k%n == n/2 && row%2 == 0 {
				cc = cc.Mix(bone, .5)
			}
			m.cur.F[q].C = cc.Scale(.88 + .2*saHash(q))
		}
	}

	// ---- body: from the tail (t=0) to the neck (t=1), breathing
	breath := 1 + .02*math.Sin(ph)
	cx := func(t float64) V3 {
		return v3(-3+4.5*t, .07*math.Sin(ph+4*t)*(1-t), 1.35+.42*math.Sin(math.Pi*math.Min(1, t*.95))+.06*math.Sin(ph-3*t))
	}
	bw := func(t float64) float64 {
		return breath * key([][2]float64{{0, .12}, {.2, .42}, {.45, .66}, {.7, .86}, {.88, .74}, {1, .62}}, t)
	}
	loft(46, 40, func(t, a float64) V3 {
		o, w := cx(t), bw(t)
		seg := 1 + .05*math.Abs(math.Sin(t*11*math.Pi)) // segments
		mus := 1 + .035*math.Sin(5*a+9*t) + .02*math.Sin(13*a-17*t)
		return o.Add(v3(0, w*math.Cos(a)*seg*mus, w*.86*math.Sin(a)*seg*mus))
	}, func(i, k int, t, a float64) RGB {
		cc := flesh.Mix(shell, .5+.5*math.Sin(a))
		if math.Abs(math.Sin(t*11*math.Pi)) < .3 {
			cc = raw.Mix(shell, .35+.3*math.Sin(a))
		}
		if v := math.Sin(6*a + 3*math.Sin(9*t)); v > .9 && math.Sin(a) < .3 { // veins
			cc = mauve
		}
		return cc.Scale(.88 + .2*saHash(i*61+k))
	})
	// carapace: overlapping plates down the back, each with a raised rim, spikes and a bone arch
	for i := 0; i < 11; i++ {
		t := .1 + .083*float64(i)
		o, w := cx(t), bw(t)
		L := .3 + .12*math.Sin(math.Pi*t)
		const K = 18
		pt := func(q float64, k int, lift float64) V3 {
			a := math.Pi * (.04 + .92*float64(k)/K)
			r := (w*1.05 + lift) * (1 + .05*math.Sin(math.Pi*q))
			rag := (.035*math.Sin(float64(k)*.9+float64(i)*2) + .02*math.Sin(float64(k)*2.1)) * (1 - q)
			return o.Add(v3(L*(q-.75)-rag-.12*math.Sin(a)*(1-q), r*math.Cos(a), r*.9*math.Sin(a)))
		}
		for q := 0; q < 4; q++ {
			q0, q1 := float64(q)/4, float64(q+1)/4
			l0, l1 := .1*(1-q0), .1*(1-q1)
			for k := 0; k < K; k++ {
				cc := shell.Mix(shell2, .75*q1+.08*saHash(i*31+k*3+q))
				if q == 0 {
					cc = shell.Mix(bone2, .5)
				}
				if k == K/2-1 || k == K/2 {
					cc = cc.Mix(raw, .3)
				}
				m.Face(cc, pt(q0, k, l0), pt(q0, k+1, l0), pt(q1, k+1, l1), pt(q1, k, l1))
				if q == 0 {
					m.Face(shell2, pt(0, k, 0), pt(0, k+1, 0), pt(0, k+1, .1), pt(0, k, .1))
				}
			}
		}
		for _, a := range []float64{.5, .32, .68, .16, .84} { // spines
			if a != .5 && i%2 == 1 && (a < .2 || a > .8) {
				continue
			}
			n := v3(0, math.Cos(math.Pi*a), math.Sin(math.Pi*a))
			b := o.Add(v3(-.1, n.Y*w*1.04, n.Z*w*.95))
			l := (.18 + .16*saHash(i*7+int(a*10))) * (.6 + w)
			horn(saCurve(b, n.Mul(l), b.Add(n.Mul(l)).Add(v3(-.7*l, 0, 0)), v3(-l, 0, 0), 5), .05, 6, bone)
		}
		if i%2 == 0 && i < 10 { // rib hoops standing off the flanks
			for _, s := range []float64{-1, 1} {
				horn(saCurve(o.Add(v3(.02, .1*s, w*.98)), v3(0, 1.1*w*s, .5*w), o.Add(v3(.08, 1.12*w*s, -.42*w)), v3(.1, -.2*w*s, -1.2*w), 11), .06, 7, bone)
			}
		}
	}

	// ---- maw: flesh funnel, lip ring, throat; opens in an attack
	open := 1 + .13*atk + .03*math.Sin(ph)
	hd := v3(1.35, 0, 1.45)
	prof := [][3]float64{{0, 0, .58}, {.14, .3, .74}, {.3, .62, .98}, {.42, .86, 1.22}, {.52, 1.02, 1.3}, {.6, 1.13, 1.22}, {.68, 1.1, 1.06}, {.78, .84, .86}, {.88, .5, .6}, {1, .1, .22}}
	path := func(t float64) (float64, float64) {
		var xs, rs [][2]float64
		for _, p := range prof {
			xs, rs = append(xs, [2]float64{p[0], p[1]}), append(rs, [2]float64{p[0], p[2]})
		}
		return key(xs, t), key(rs, t)
	}
	loft(40, 56, func(t, a float64) V3 {
		x, r := path(t)
		k := math.Exp(-math.Pow((t-.52)/.2, 2))
		r *= 1 + (open-1)*k + .05*k*math.Cos(9*a) + .02*math.Sin(23*a+20*t)
		return hd.Add(v3(x+.05*k*math.Cos(9*a), r*math.Cos(a), r*math.Sin(a)))
	}, func(i, k int, t, a float64) RGB {
		cc := shell.Mix(flesh, .3+.3*math.Sin(9*a+14*t))
		switch {
		case t > .9:
			return dark.Mix(ember, .35+.5*atk)
		case t > .72:
			cc = raw.Mix(dark, (t-.72)*3.4)
			if i%3 == 0 {
				cc = cc.Scale(.7)
			}
		case t > .5:
			cc = raw.Mix(mauve, .5+.4*math.Sin(18*a))
		case math.Sin(a) > .25 && t < .4:
			cc = shell2.Mix(shell, .5+.4*math.Sin(9*a+3*t))
		}
		return cc.Scale(.95 + .08*saHash(i*59+k))
	})
	for r := 0; r < 3; r++ { // rows of teeth down the throat
		n := 26 - 5*r
		x, rr := path(.66 + .085*float64(r))
		for i := 0; i < n; i++ {
			a := 2*math.Pi*(float64(i)+.5*float64(r))/float64(n) + .1
			d := v3(0, math.Cos(a), math.Sin(a))
			b := hd.Add(v3(x, 0, 0)).Add(d.Mul(rr * open * 1.01))
			l := (.3 - .05*float64(r)) * (.8 + .4*saHash(i*3+r))
			horn(saCurve(b, d.Mul(-l*.6).Add(v3(l*.6, 0, 0)), b.Add(d.Mul(-l)).Add(v3(.03, 0, 0)), d.Mul(-l).Add(v3(-l*.5, 0, 0)), 5), .05, 5, tooth)
		}
	}
	m.GlowDot(ember, hd.Add(v3(.3, 0, 0)), .2+.16*atk)
	m.GlowDot(amber, hd.Add(v3(.42, 0, 0)), .1+.12*atk)
	// the hooked claws round the lip
	for i := 0; i < 9; i++ {
		a := -math.Pi/2 + 2*math.Pi*float64(i)/9
		d := v3(0, math.Cos(a), math.Sin(a))
		g := .06 * math.Sin(ph+float64(i)*1.4)
		l := 1.2 + .25*math.Max(0, -d.Z)
		b := hd.Add(v3(.84, 0, 0)).Add(d.Mul(1.16 * open))
		m.Ellipsoid(b.Sub(d.Mul(.1)).Sub(v3(.12, 0, 0)), b.Add(d.Mul(.12)).Add(v3(.06, 0, 0)), .19, 12, flesh.Mix(shell, .5))
		p := saCurve(b, d.Mul(1.5).Add(v3(.5, 0, 0)), b.Add(d.Mul(.42-.25*atk+g)).Add(v3(l, 0, 0)), d.Mul(-1.1-.6*atk).Add(v3(1.1, 0, 0)), 16)
		horn(p, .155, 10, shell.Mix(bone, .35))
		for q := 3; q < 11; q += 3 { // barbs on the inner edge
			horn([]V3{p[q], p[q].Add(d.Mul(-.12)).Add(v3(.06, 0, 0)), p[q].Add(d.Mul(-.2)).Add(v3(.16, 0, 0))}, .04, 5, bone)
		}
		// feelers between the claws
		for s := 0; s < 2; s++ {
			a1 := a + (.22+.25*float64(s))*1.0
			e := v3(0, math.Cos(a1), math.Sin(a1))
			w := math.Sin(ph + float64(i*2+s)*1.9)
			o := hd.Add(v3(.72, 0, 0)).Add(e.Mul(1.18 * open))
			f := saCurve(o, e.Mul(1.1).Add(v3(.3, 0, 0)), o.Add(e.Mul(.55+.25*saHash(i*5+s))).Add(v3(.5+.35*saHash(i+s*9), .16*w, -.35+.14*w)), v3(.7, .5*w, -.7), 15)
			writhe(f, .13, ph+float64(i*3+s))
			arm(f, .055, 7, flesh, mauve)
		}
	}
	// beaked inner head pushed out through the maw's upper half, with a crest and amber eyes
	ih := hd.Add(v3(.52+.3*atk, 0, .42))
	loft(16, 22, func(t, a float64) V3 {
		r := key([][2]float64{{0, .26}, {.3, .4}, {.6, .3}, {.85, .15}, {1, .015}}, t)
		return ih.Add(v3(1.05*t, r*math.Cos(a)*(1-.25*math.Max(0, math.Sin(a))), r*.9*math.Sin(a)-.3*t*t))
	}, func(i, k int, t, a float64) RGB {
		return shell.Mix(flesh, .5-.4*math.Sin(a)).Mix(bone, .7*math.Max(0, t-.55)*2).Scale(.9 + .16*saHash(i*23+k))
	})
	for _, s := range []float64{-1, 1} {
		for q, e := range [][3]float64{{.34, .3, .17}, {.52, .24, .13}, {.2, .3, .27}} {
			m.GlowDot(amber, ih.Add(v3(e[0], e[1]*s, e[2])), .062-.012*float64(q))
		}
		horn(saCurve(ih.Add(v3(.72, .14*s, -.22)), v3(.3, .3*s, -.2), ih.Add(v3(1.06+.1*atk, .1*s+.12*atk*s, -.62)), v3(.1, -.3*s, -.5), 8), .06, 6, tooth)
	}
	for q := 0; q < 4; q++ {
		b := hd.Add(v3(.6-.25*float64(q), 0, 1.12-.11*float64(q)))
		horn(saCurve(b, v3(-.1, 0, .5), b.Add(v3(-.42, 0, .5-.06*float64(q))), v3(-.5, 0, .1), 8), .1-.012*float64(q), 8, bone)
	}

	// ---- the amber sac on the back, veined and held by flesh roots
	so := cx(.7).Add(v3(-.05, 0, bw(.7)*.86+.26))
	pul := 1 + .05*math.Sin(ph)
	loft(18, 28, func(t, a float64) V3 {
		th := math.Pi * t
		r := math.Sin(th) * pul * (1 + .05*math.Sin(3*a+2*th))
		return so.Add(v3(-.52*math.Cos(th)*pul, .42*r*math.Cos(a), .46*r*math.Sin(a)))
	}, func(i, k int, t, a float64) RGB {
		return amber.Mix(ember, .3+.3*math.Sin(7*a+9*t))
	})
	for i := 0; i < 7; i++ { // veins lying on it
		a0 := 2 * math.Pi * (float64(i) + .3) / 7
		var p []V3
		for q := 0; q < 13; q++ {
			t := .1 + .8*float64(q)/12
			th, a := math.Pi*t, a0+.32*math.Sin(9*t+float64(i)*1.8)
			r := 1.02 * math.Sin(th) * pul * (1 + .05*math.Sin(3*a+2*th))
			p = append(p, so.Add(v3(-.53*math.Cos(th)*pul, .42*r*math.Cos(a), .46*r*math.Sin(a))))
		}
		rvTubeR(m, p, func(t float64) float64 { return .006 + .02*math.Sin(math.Pi*t) }, 5, flesh, true)
	}
	m.GlowDot(amber, so.Add(v3(.1, 0, .3)), .22)
	m.GlowDot(amber.Mix(hexc(0xffffff), .4), so.Add(v3(.14, .06, .4)), .1)
	for i := 0; i < 9; i++ {
		a := 2 * math.Pi * float64(i) / 9
		b := so.Add(v3(.66*math.Cos(a), .56*math.Sin(a), -.42))
		arm(saCurve(b, v3(0, 0, .5), so.Add(v3(.34*math.Cos(a+.3), .3*math.Sin(a+.3), .3)), v3(-.4*math.Cos(a), -.4*math.Sin(a), .3), 8), .075, 7, flesh, raw)
	}
	// two great tusks rising from the shoulders and bending forward over the sac
	for _, s := range []float64{-1, 1} {
		o := cx(.6).Add(v3(-.1, .42*s, bw(.6)*.7))
		m.Ellipsoid(o.Add(v3(-.08, 0, -.08)), o.Add(v3(.04, .05*s, .1)), .2, 12, flesh.Mix(shell, .4))
		horn(saCurve(o, v3(-1.3, .9*s, 1.7), o.Add(v3(1.55, .5*s, 1.02)), v3(2.2, -.5*s, -.9), 20), .15, 11, bone)
	}

	// ---- flank sacs and spore chimneys
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 3; i++ {
			f := float64(i)
			t := .5 + .14*f
			o := cx(t).Add(v3(0, bw(t)*.98*s, -.2))
			r := (.34 - .05*f) * (1 + .05*math.Sin(ph+f*2))
			m.Ellipsoid(o.Add(v3(-.14, 0, -.05)), o.Add(v3(.14, .05*s, .05)), r, 20, mauve.Mix(raw, .25*f))
			for k := 0; k < 5; k++ { // boils
				a := 1.3*float64(k) + f
				m.GlowDot(ternRGB(k%2 == 0, amber, ember), o.Add(v3(.7*r*math.Cos(a)+.05, .92*r*s, .6*r*math.Sin(a))), .035)
			}
			b := o.Add(v3(.08, .18*s, .02))
			e := b.Add(v3(.42, .5*s, .05-.1*f))
			i0 := len(m.cur.F)
			rvTubeR(m, saCurve(b, v3(.1, .4*s, 0), e, v3(.4, .1*s, .06), 9), func(q float64) float64 { return .13 - .05*math.Sin(math.Pi*q) }, 11, bone, false)
			for q := i0; q < len(m.cur.F); q++ {
				m.cur.F[q].C = bone.Mix(flesh, .75*math.Max(0, 1-float64((q-i0)/11)/6)).Scale(.88 + .16*float64((q-i0)/11%2))
			}
			m.GlowDot(ember, e.Add(v3(.03, .01*s, 0)), .07+.05*atk)
		}
	}

	// ---- wings: bone fingers with a veined, ragged membrane
	flap := .16*math.Sin(ph) + .1*atk
	for _, s := range []float64{-1, 1} {
		root := cx(.68).Add(v3(-.05, bw(.68)*.8*s, .3))
		rot := func(p V3) V3 {
			d := p.Sub(root)
			ca, sa := math.Cos(flap), math.Sin(flap)*s
			return root.Add(v3(d.X, d.Y*ca-d.Z*sa, d.Y*sa+d.Z*ca))
		}
		tips := []V3{v3(.42, 2.05*s, .42), v3(-.3, 2.42*s, .5), v3(-1.06, 2.22*s, .4), v3(-1.66, 1.62*s, .16), v3(-1.9, .62*s, -.12)}
		fin := make([][]V3, len(tips))
		for i, tp := range tips {
			fin[i] = saCurve(root, v3(tp.X*.5+.3, tp.Y*.6, .8), root.Add(tp), v3(tp.X*.9-.25, tp.Y*.8, -.7), 12)
			for q := range fin[i] {
				fin[i][q] = rot(fin[i][q])
			}
			horn(fin[i], .085-.008*float64(i), 7, bone)
		}
		m.SetMat(MatFlat)
		for i := 0; i+1 < len(fin); i++ {
			const S = 6
			at := func(q, z int) V3 {
				u := float64(z) / S
				sag := 1 - .2*math.Sin(math.Pi*u)*float64(q)/12
				p := saLerp(fin[i][q], fin[i+1][q], u)
				return root.Add(p.Sub(root).Mul(sag)).Add(v3(0, 0, -.1*math.Sin(math.Pi*u)*float64(q)/12))
			}
			for q := 1; q < 12; q++ {
				for z := 0; z < S; z++ {
					cc := wing.Mix(flesh, .55-.045*float64(q)).Scale(.86 + .22*saHash(i*131+q*17+z))
					if (q*3+z*2+i)%7 == 0 {
						cc = mauve.Mix(raw, .4)
					}
					if q >= 10 {
						cc = cc.Mix(ternRGB(i%2 == 0, pc, shell2), .4)
					}
					a, b, d, e := at(q, z), at(q, z+1), at(q+1, z+1), at(q+1, z)
					if (q == 11) && (z*5+i*3)%4 == 0 { // torn edge
						continue
					}
					m.Face(cc, a, b, d, e)
					m.Face(cc.Scale(.8), e, d, b, a)
				}
			}
		}
		m.SetMat(MatSkin)
	}

	// ---- forked tail and the trailing tentacles
	for _, s := range []float64{-1, 1} {
		w := .12 * math.Sin(ph+s)
		horn(saCurve(cx(.06).Add(v3(0, .1*s, 0)), v3(-1, .5*s, .2), v3(-4.55, .5*s+w, 1.62+.1*w), v3(-1, -.2*s, .5), 18), .17, 10, shell.Mix(bone, .3))
	}
	for i := 0; i < 16; i++ {
		a := 2*math.Pi*float64(i)/16 + .2
		w := math.Sin(ph + float64(i)*1.7)
		t := .08 + .16*saHash(i*3)
		o := cx(t).Add(v3(0, bw(t)*.85*math.Cos(a), bw(t)*.75*math.Sin(a)))
		k := .7 + .55*saHash(i*7+1)
		p := saCurve(o, v3(-1, .8*math.Cos(a), .8*math.Sin(a)), o.Add(v3(-1.75*k, (.9*math.Cos(a))*k+.2*w, .75*math.Sin(a)*k-.35+.12*w)), v3(-1.2, .8*w, -.6), 20)
		writhe(p, .2, ph+float64(i)*2.1)
		arm(p, .09+.04*saHash(i), 8, flesh.Mix(shell, .4*saHash(i*5)), mauve)
	}
	// hanging from the belly: thick arms, and thin ones between them
	for i := 0; i < 26; i++ {
		s := float64(i%2*2 - 1)
		t := .2 + .72*float64(i/2)/12
		w := math.Sin(ph + float64(i)*1.3)
		o := cx(t).Add(v3(0, bw(t)*(.35+.4*saHash(i*3))*s, -bw(t)*.62))
		thick := i%4 < 2
		l := .75 + .45*saHash(i*11)
		r := .05
		if thick {
			l, r = l+.35, .115
		}
		p := saCurve(o, v3(.1, .5*s, -.8), o.Add(v3(-.75+.15*w, (.32+.18*w)*s, -l)), v3(-1, .5*w, .15), 18)
		writhe(p, .13, ph+float64(i)*1.9)
		arm(p, r, 8, flesh.Mix(shell, .25), mauve)
	}
}
