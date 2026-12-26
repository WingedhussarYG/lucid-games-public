package main

import "math"

// ---- the warships of the three Kabila swarms: sea beasts, not metal hulls ----
// Every vessel is built to the length, beam and height of the hull it replaces (tiles), so the
// sizes and collision shapes stay. The class decides the weapon, the swarm decides the animal.

func kabilaWarship(s *SFUnit, tier int, pc RGB, dir float64, anim, frame int) *Mesh {
	m := NewMesh()
	m.Unit, m.ZBuf = true, true
	kind := kabilaKind(s.f)
	c := &SFCtx{U: s, F: s.f, PC: pc, Anim: anim, Frame: frame, Fight: anim == 2}
	if anim == 2 {
		c.Atk = []float64{0, .5, 1, .5}[frame%4]
	}
	b := kabNew(m, c, kind)
	d := restoredHullExtents[s.Key]
	if d.X <= 0 {
		d = v3(5, 2, 1.5)
	}
	b.vessel(kind, s.Role, tier, d.X, d.Y, d.Z)
	if dir != 0 {
		m.Transform(func(p V3) V3 { return rotZ(p, dir) })
	}
	return m
}

// stalk: a gun mound of flesh with ribbed barrels.
func (b *kabBody) stalk(o V3, r, reach float64, n int, lift float64) {
	b.sac(o, r*1.15, r, r*.8, 8, 12, b.raw, b.shell, false)
	b.m.GlowDot(b.amber, o.Add(v3(-.35*r, 0, r*.8)), r*.3)
	for i := 0; i < n; i++ {
		y := (float64(i) - float64(n-1)/2) * r * .7
		a := o.Add(v3(r*.5, y, r*.25))
		e := o.Add(v3(reach-.14*reach*b.atk, y, r*.25+lift))
		b.tube([]V3{a, saLerp(a, e, .25), saLerp(a, e, .5), saLerp(a, e, .75), saLerp(a, e, .9), e}, func(t float64) float64 {
			return r * kabKey(t, [2]float64{0, .3}, [2]float64{.6, .16}, [2]float64{1, .24})
		}, 7, b.shell, b.shell.Mix(b.bone, .55), b.atk)
	}
}

// quills: upright spines in two rows, their amber tips ready to fly.
func (b *kabBody) quills(x0, x1, y, z, l float64, n int) {
	for _, s := range []float64{-1, 1} {
		for i := 0; i < n; i++ {
			t := float64(i) / float64(max(1, n-1))
			o := v3(x0+(x1-x0)*t, y*s*(1-.25*math.Abs(2*t-1)), z)
			k := l * (.72 + .28*math.Sin(math.Pi*t)) * (1 + .1*b.atk)
			e := o.Add(v3(-.22*k, .32*k*s, k))
			b.horn(saCurve(o, v3(.1*k, .3*k*s, .5*k), e, v3(-.35*k, .1*k*s, .6*k), 6), .11*l+.015, 6, b.bone)
			b.m.GlowDot(b.amber, saLerp(o, e, .86), .05*l+.012)
		}
	}
}

func (b *kabBody) vessel(kind int, role Role, tier int, L, W, H float64) {
	ph := b.ph
	// body(half width, height): from stern to bow, belly at the waterline
	var spine func(t float64) V3
	var w, h func(t float64) float64
	body := func(x0, x1, hw, hh float64, fat float64, segs, plates int) {
		spine = func(t float64) V3 {
			return v3(x0+(x1-x0)*t, .03*W*math.Sin(ph+4*t)*(1-t), hh*(.62+.12*math.Sin(math.Pi*t)))
		}
		w = func(t float64) float64 {
			return hw * kabKey(t, [2]float64{0, .16}, [2]float64{fat * .5, .72}, [2]float64{fat, 1}, [2]float64{.86, .7}, [2]float64{1, .3})
		}
		h = func(t float64) float64 { return hh * .62 * (.35 + .65*w(t)/hw) }
		b.torso(24, 16, segs, spine, w, h)
		b.plates(plates, 12, .08, .9, 1.25*(x1-x0)/float64(plates), .045*W, spine, w, h)
	}
	deck := func(t float64) V3 { return spine(t).Add(v3(0, 0, h(t)*1.05)) }
	claws := func(x, y, z, l, r float64) { // two pincer arms held forward
		for _, s := range []float64{-1, 1} {
			o := v3(x, y*s*.55, z)
			e := v3(x+.5*l, y*s, z)
			b.arm2([]V3{o, saLerp(o, e, .4).Add(v3(0, .12*y*s, .05*l)), e}, r*.8, b.shell)
			b.sac(e.Add(v3(.16*l, 0, 0)), .24*l, r*1.35, r*1.1, 8, 10, b.shell, b.bone, false)
			g := .05 + .16*b.atk
			for _, q := range []float64{-1, 1} {
				b.horn(saCurve(e.Add(v3(.3*l, .5*r*q, 0)), v3(.2*l, r*q*1.6, 0), e.Add(v3(.72*l, r*q*(.1+g*3), 0)), v3(.1*l, -r*q*1.6, 0), 6), r*.62, 6, b.bone)
			}
		}
	}
	legs := func(n int, x0, x1, y0, y1, z, r float64) { // rowing limbs that reach the water
		for i := 0; i < n; i++ {
			t := float64(i) / float64(max(1, n-1))
			for _, s := range []float64{-1, 1} {
				g := .08 * W * math.Sin(ph+float64(i)*1.5)
				o := v3(x0+(x1-x0)*t, y0*s, z)
				e := v3(o.X-.06*L+g+.05*L*(1-2*t), y1*s, .02)
				b.horn(saCurve(o, v3(0, .7*(y1-y0)*s, .9*z+.12*H), e, v3(0, .2*(y1-y0)*s, -1.3*z), 7), r, 6, b.shell.Mix(b.bone, .2))
			}
		}
	}
	fins := func(x, y0, y1, sweep, z, r float64) { // a pair of broad side fins
		for _, s := range []float64{-1, 1} {
			l := y1 - y0
			b.membrane(v3(x, y0*s, z), []V3{v3(.25*sweep, .82*l*s, 0), v3(-.35*sweep, l*s, -.02), v3(-.85*sweep, .7*l*s, -.03), v3(-sweep, .1*l*s, -.04)}, s, .1*math.Sin(ph), r, 7)
		}
	}
	fluke := func(x, z, l, y float64) { // tail fan
		for _, s := range []float64{-1, 1} {
			b.membrane(v3(x, .02*s, z), []V3{v3(-.45*l, y*s, 0), v3(-.9*l, .72*y*s, .02), v3(-l, .06*s, .04)}, s, .12*math.Sin(ph), .05*W, 5)
		}
	}
	hx := L / 2 // bow
	rank := float64(tier)
	switch kind*10 + map[Role]int{RNavalLight: 1, RNaval: 2, RNavalHeavy: 3, RNavalAA: 4}[role] {
	case 11: // 수확자 연안: a crayfish skimmer
		body(-.4*L, .3*L, .38*W, .62*H, .6, 11, 7)
		claws(.16*L, .34*W, .34*H, .33*L, .125*W)
		legs(3, -.14*L, .12*L, .32*W, .49*W, .34*H, .045*W)
		fluke(-.38*L, .3*H, .12*L, .4*W)
		b.stalk(deck(.62).Add(v3(0, 0, .02)), .13*W, .2*L, 1+tier/2, .05)
		b.eyes(v3(.29*L, 0, .56*H), .12*W, .08, .05, 2)
		for i := 0; i < 2+tier; i++ {
			p := deck(.12 + .11*float64(i))
			b.horn(saCurve(p, v3(0, 0, .3*H), p.Add(v3(-.12, 0, .4*H)), v3(-.2, 0, .1), 5), .05*W, 6, b.bone)
		}
	case 12: // 수확자 수상: a manta with gun mounds between its wings
		body(-.42*L, .4*L, .24*W, .5*H, .62, 10, 8)
		fins(.26*L, .1*W, .5*W, .66*L, .36*H, .035*W)
		b.jaws(v3(.4*L, 0, .26*H), .05*W, .1*L, 5)
		b.stalk(deck(.74), .1*W, .22*L, 2, .06)
		b.stalk(deck(.4), .11*W, .22*L, 1+tier, .1)
		b.sac(deck(.2), .1*L, .08*W, .14*H, 8, 12, b.amber, b.flesh, true)
		b.horn(saCurve(v3(-.36*L, 0, .26*H), v3(-.2*L, 0, .1*H), v3(-hx, 0, .12*H), v3(-.05*L, 0, -.1*H), 8), .045*W, 7, b.bone)
		for _, s := range []float64{-1, 1} {
			p := v3(-.08*L, .2*W*s, .4*H)
			b.horn(saCurve(p, v3(0, .06*W*s, .4*H), p.Add(v3(-.1*L, .04*W*s, (.3+.14*rank)*H)), v3(-.1*L, 0, .1), 6), .035*W, 6, b.bone)
		}
	case 13: // 수확자 공성: a nautilus whose shell carries a mortar chimney
		body(-.2*L, .35*L, .44*W, .42*H, .5, 9, 6)
		b.nautilus(v3(-.2*L, 0, .47*H), .27*L, .47*H, .48*W)
		b.tube(saCurve(v3(-.1*L, 0, .6*H), v3(.02*L, 0, .3*H), v3(.1*L-.02*L*b.atk, 0, .93*H), v3(.1*L, 0, .25*H), 9), func(t float64) float64 {
			return W * kabKey(t, [2]float64{0, .17}, [2]float64{.6, .11}, [2]float64{1, .16})
		}, 12, b.raw, b.raw.Mix(b.bone, .55), b.atk)
		b.stalk(deck(.72), .12*W, .17*L, 1+tier, .1)
		b.eyes(v3(.29*L, 0, .44*H), .2*W, .12, .07, 2)
		for i := 0; i < 9; i++ {
			a := math.Pi * (float64(i) + .5) / 9
			o := v3(.33*L, .1*W*math.Cos(a), .1*H+.08*H*math.Sin(a))
			p := saCurve(o, v3(.1*L, .2*W*math.Cos(a), .1*H), v3(hx-.03*L*saHash(i), .42*W*math.Cos(a), .05*H), v3(.05*L, .1*math.Sin(ph+float64(i)), -.05*H), 9)
			b.arm(p, .045*W, 6, b.flesh, b.mauve)
		}
		b.trail(v3(-.12*L, 0, .16*H), .24*W, .05*H, .36*L, .045*W, 7, 9)
	case 14: // 수확자 대공: a sea porcupine
		body(-.43*L, .39*L, .42*W, .52*H, .52, 9, 7)
		b.quills(-.28*L, .14*L, .16*W, .48*H, .47*H, 3+tier)
		legs(3, -.2*L, .16*L, .36*W, .49*W, .28*H, .04*W)
		b.jaws(v3(.37*L, 0, .26*H), .07*W, .12*L, 4)
		b.eyes(v3(.3*L, 0, .5*H), .13*W, .1, .06, 3)
		b.sac(deck(.82), .07*L, .1*W, .12*H, 8, 12, b.amber, b.flesh, true)
		fluke(-.4*L, .22*H, .1*L, .22*W)
	case 21: // 선봉군 연안: a flat water strider
		body(-.42*L, .37*L, .24*W, .7*H, .6, 10, 7)
		legs(3, -.2*L, .24*L, .2*W, .49*W, .55*H, .032*W)
		fins(.16*L, .15*W, .46*W, .5*L, .5*H, .02*W)
		b.stalk(deck(.68), .07*W, .2*L, tier, .02)
		b.jaws(v3(.36*L, 0, .4*H), .035*W, .13*L, 4)
		b.eyes(v3(.31*L, 0, .74*H), .1*W, .08, .045, 2)
		b.horn(saCurve(v3(-.36*L, 0, .3*H), v3(-.1*L, 0, 0), v3(-hx, 0, .2*H), v3(-.1*L, 0, 0), 5), .03*W, 6, b.bone)
	case 22: // 선봉군 수상: a hunchbacked whale with a sail of bone
		body(-.43*L, .41*L, .45*W, .58*H, .6, 10, 8)
		for i := 0; i < 5; i++ {
			p := deck(.16 + .1*float64(i))
			k := .44 * H * (.6 + .4*math.Sin(math.Pi*(float64(i)+1)/6))
			b.horn(saCurve(p, v3(.05, 0, .6*k), p.Add(v3(-.3*k, 0, k)), v3(-.6*k, 0, .4*k), 6), .1*W, 6, b.bone)
		}
		b.stalk(deck(.76), .2*W, .24*L, 1+tier, .05)
		fins(.12*L, .32*W, .5*W, .24*L, .22*H, .04*W)
		b.jaws(v3(.39*L, 0, .26*H), .13*W, .12*L, 5)
		b.eyes(v3(.3*L, 0, .52*H), .26*W, .1, .06, 2)
		fluke(-.4*L, .26*H, .1*L, .4*W)
	case 23: // 선봉군 공성: a horseshoe crab, two great horns and a bombard on its back
		body(-.36*L, .34*L, .46*W, .62*H, .66, 8, 6)
		legs(4, -.18*L, .2*L, .34*W, .49*W, .3*H, .04*W)
		for _, s := range []float64{-1, 1} {
			b.horn(saCurve(v3(.18*L, .28*W*s, .34*H), v3(.16*L, .3*W*s, .1*H), v3(hx, .14*W*s, .3*H), v3(.1*L, -.3*W*s, 0), 9), .075*W, 8, b.bone)
			b.sac(v3(-.12*L, .24*W*s, .62*H), .1*L, .11*W, .16*H, 9, 12, b.amber, b.flesh, true)
		}
		b.stalk(v3(-.04*L, 0, .72*H), .17*W, .3*L, tier+1, .14*H)
		b.eyes(v3(.25*L, 0, .5*H), .2*W, .1, .065, 3)
		b.horn(saCurve(v3(-.26*L, 0, .3*H), v3(-.15*L, 0, .1*H), v3(-hx, 0, .1*H), v3(-.1*L, 0, -.05), 7), .07*W, 7, b.shell.Mix(b.bone, .4))
	case 24: // 선봉군 대공: a round urchin crab
		b.dome(v3(0, 0, .18*H), .41*L, .41*W, .38*H)
		for r := 0; r < 2; r++ {
			n := 6 + 2*r + tier
			for i := 0; i < n; i++ {
				a := 2 * math.Pi * (float64(i) + .5*float64(r)) / float64(n)
				dd := v3(math.Cos(a), math.Sin(a), 0)
				o := v3(0, 0, .46*H-.1*H*float64(r)).Add(v3(dd.X*(.1+.13*float64(r))*L, dd.Y*(.1+.13*float64(r))*W, 0))
				k := (.52 - .1*float64(r)) * H * (1 + .08*b.atk)
				e := o.Add(dd.Mul(.38 * k)).Add(v3(0, 0, k))
				b.horn(saCurve(o, dd.Mul(.2*k).Add(v3(0, 0, .6*k)), e, dd.Mul(.4*k).Add(v3(0, 0, .5*k)), 5), .028*W, 6, b.bone)
				b.m.GlowDot(b.amber, saLerp(o, e, .88), .045)
			}
		}
		b.sac(v3(0, 0, .5*H), .08*L, .08*W, .16*H, 9, 14, b.amber, b.flesh, true)
		legs(4, -.24*L, .24*L, .28*W, .49*W, .24*H, .03*W)
		claws(.24*L, .2*W, .2*H, .2*L, .045*W)
		b.eyes(v3(.36*L, 0, .3*H), .08*W, .08, .055, 2)
	case 31: // 본 함대 연안: a sea serpent
		spine = func(t float64) V3 {
			return v3(-.48*L+.86*L*t, .2*W*math.Sin(9*t+ph)*(1-.75*t), H*(.26+.2*math.Pow(math.Sin(2.4*math.Pi*t), 2)*(1-.4*t)+.12*t))
		}
		w = func(t float64) float64 {
			return .29 * W * kabKey(t, [2]float64{0, .15}, [2]float64{.5, .9}, [2]float64{.8, .8}, [2]float64{.92, 1.15}, [2]float64{1, .5})
		}
		h = func(t float64) float64 { return w(t) * .95 }
		b.torso(34, 12, 17, spine, w, h)
		b.plates(13, 8, .06, .86, .1*L, .035*W, spine, w, h)
		fins(.22*L, .12*W, .48*W, .2*L, .32*H, .03*W)
		fins(-.14*L, .1*W, .4*W, .15*L, .26*H, .025*W)
		b.jaws(v3(.39*L, 0, .36*H), .07*W, .11*L, 4)
		for _, s := range []float64{-1, 1} {
			b.horn(saCurve(v3(.3*L, .13*W*s, .55*H), v3(-.05*L, .1*W*s, .2*H), v3(.17*L, .2*W*s, .92*H), v3(-.1*L, 0, .1*H), 6), .05*W, 6, b.bone)
		}
		b.eyes(v3(.35*L, 0, .54*H), .15*W, .1, .05, 2)
		for i := 0; i < tier; i++ {
			b.stalk(deck(.7-.2*float64(i)), .11*W, .15*L, 1, .04)
		}
	case 32: // 본 함대 수상: an armoured lobster with paired batteries
		body(-.4*L, .31*L, .37*W, .56*H, .66, 13, 10)
		claws(.2*L, .34*W, .28*H, .3*L, .115*W)
		legs(4, -.16*L, .14*L, .25*W, .48*W, .3*H, .035*W)
		fluke(-.36*L, .28*H, .14*L, .4*W)
		for _, s := range []float64{-1, 1} {
			b.stalk(v3(.02*L, .16*W*s, .68*H), .11*W, .18*L, tier, .04)
			b.arm(saCurve(v3(.28*L, .08*W*s, .5*H), v3(.1*L, .1*W*s, .3*H), v3(.44*L, .24*W*s, .6*H), v3(.05*L, .1*W*s, -.2*H), 9), .025*W, 5, b.bone, b.raw)
		}
		b.stalk(deck(.34), .13*W, .18*L, tier+1, .05)
		b.eyes(v3(.27*L, 0, .56*H), .12*W, .09, .055, 2)
	case 33: // 본 함대 공성: a leviathan with a cannon throat and a ribbed back
		body(-.42*L, .3*L, .45*W, .58*H, .6, 12, 9)
		b.tube(saCurve(v3(.22*L, 0, .36*H), v3(.1*L, 0, .04*H), v3(.47*L-.03*L*b.atk, 0, .42*H), v3(.1*L, 0, .02*H), 10), func(t float64) float64 {
			return W * kabKey(t, [2]float64{0, .2}, [2]float64{.6, .11}, [2]float64{1, .17})
		}, 14, b.raw, b.raw.Mix(b.bone, .55), b.atk)
		for i := 0; i < 4; i++ { // rib arches over glowing sacs
			t := .2 + .15*float64(i)
			o := deck(t)
			for _, s := range []float64{-1, 1} {
				b.horn(saCurve(spine(t).Add(v3(0, w(t)*s, 0)), v3(0, .25*W*s, .5*H), o.Add(v3(-.02*L, .03*W*s, .32*H)), v3(0, -.35*W*s, .06*H), 8), .05*W, 6, b.bone)
			}
			b.sac(o.Add(v3(.03*L, 0, .04*H)), .05*L, .13*W, .15*H, 8, 12, b.amber, b.flesh, true)
		}
		b.stalk(deck(.86), .13*W, .2*L, tier+1, .1)
		fins(.1*L, .34*W, .5*W, .22*L, .24*H, .04*W)
		for _, s := range []float64{-1, 1} {
			b.horn(saCurve(v3(.24*L, .2*W*s, .3*H), v3(.12*L, .3*W*s, 0), v3(hx, .16*W*s, .24*H), v3(.08*L, -.2*W*s, .1*H), 9), .07*W, 7, b.bone)
		}
		b.eyes(v3(.22*L, 0, .6*H), .24*W, .12, .07, 3)
		fluke(-.38*L, .3*H, .12*L, .42*W)
	case 34: // 본 함대 대공: a sailback whose spines stand like a tower battery
		body(-.42*L, .37*L, .43*W, .4*H, .56, 11, 8)
		n := 6 + tier
		var pts []V3
		for i := 0; i < n; i++ {
			t := float64(i) / float64(n-1)
			o := deck(.12 + .66*t)
			k := .62 * H * math.Pow(math.Sin(math.Pi*(.14+.76*t)), .7) * (1 + .05*b.atk)
			e := o.Add(v3(-.12*k, 0, k))
			b.horn(saCurve(o, v3(.05*k, 0, .5*k), e, v3(-.2*k, 0, .5*k), 7), .05*W, 6, b.bone)
			b.m.GlowDot(b.amber, saLerp(o, e, .92), .07)
			pts = append(pts, o, saLerp(o, e, .84))
		}
		old := b.m.SetMat(MatFlat)
		for i := 0; i+3 < len(pts); i += 2 {
			for z := 0; z < 4; z++ {
				u0, u1 := float64(z)/4, float64(z+1)/4
				p := [4]V3{saLerp(pts[i], pts[i+1], u0), saLerp(pts[i+2], pts[i+3], u0), saLerp(pts[i+2], pts[i+3], u1), saLerp(pts[i], pts[i+1], u1)}
				cc := b.wing.Mix(b.flesh, .4-.1*float64(z)).Scale(.88 + .2*saHash(i*7+z))
				if z == 3 {
					cc = cc.Mix(b.pc, .6)
				}
				b.m.Face(cc, p[0], p[1], p[2], p[3])
				b.m.Face(cc.Scale(.85), p[3], p[2], p[1], p[0])
			}
		}
		b.m.SetMat(old)
		b.quills(-.2*L, .16*L, .22*W, .26*H, .3*H, 2+tier)
		b.jaws(v3(.35*L, 0, .18*H), .09*W, .13*L, 5)
		b.eyes(v3(.28*L, 0, .34*H), .18*W, .11, .06, 3)
		fins(.04*L, .28*W, .5*W, .2*L, .16*H, .035*W)
		fluke(-.38*L, .18*H, .12*L, .34*W)
	}
}

// arm2: a jointed limb of even thickness.
func (b *kabBody) arm2(p []V3, r float64, col RGB) {
	rvTubeR(b.m, p, func(t float64) float64 { return r }, 7, col, false)
}

// dome: a round shield of shell with painted segments.
func (b *kabBody) dome(o V3, rx, ry, rz float64) {
	const R, N = 7, 28
	at := func(i, k int) V3 {
		q := float64(i) / R
		a := 2 * math.Pi * float64(k) / N
		g := 1 + .03*math.Cos(7*a)*q
		return o.Add(v3(rx*q*g*math.Cos(a), ry*q*g*math.Sin(a), rz*math.Sqrt(math.Max(0, 1-q*q))))
	}
	for i := 0; i < R; i++ {
		for k := 0; k < N; k++ {
			c := b.shell.Mix(b.shell2, .4+.4*math.Cos(7*2*math.Pi*float64(k)/N)).Scale(.9 + .17*saHash(i*31+k))
			if i == 4 && k%4 < 2 {
				c = b.pc.Mix(b.shell, .3)
			} else if i == R-1 {
				c = b.shell.Mix(b.bone, .45)
			}
			b.m.Face(c, at(i, k), at(i+1, k), at(i+1, k+1), at(i, k+1))
		}
	}
	for k := 0; k < N; k++ {
		p, q := at(R, k), at(R, k+1)
		b.m.Face(b.flesh, v3(p.X*.92, p.Y*.92, 0), v3(q.X*.92, q.Y*.92, 0), q, p)
	}
}

// nautilus: a coiled shell standing on edge, growing from its heart to the open lip.
func (b *kabBody) nautilus(o V3, rx, rz, wd float64) {
	const S, N = 52, 12
	at := func(i, k int) V3 {
		t := float64(i) / S
		a := -.5 + 2*math.Pi*1.55*(1-t) // unwinds towards the bow
		g := math.Pow(.30, 1.55*(1-t))
		r, tb := .66*g, .36*g
		q := 2 * math.Pi * float64(k) / N
		rr := r + tb*math.Cos(q)*(1+.07*math.Cos(float64(i)*math.Pi/2))
		return o.Add(v3(rx*rr*math.Cos(a), wd*g*math.Sin(q)*.98, rz*rr*math.Sin(a)))
	}
	for i := 0; i < S; i++ {
		for k := 0; k < N; k++ {
			c := b.shell.Mix(b.bone, .12+.4*float64((i/2)%2)).Scale(.88 + .18*saHash(i*13+k))
			if k == 0 || k == N-1 {
				c = c.Mix(b.pc, .55)
			}
			b.m.Face(c, at(i, k), at(i, k+1), at(i+1, k+1), at(i+1, k))
			b.m.Face(c, at(i, k), at(i+1, k), at(i+1, k+1), at(i, k+1))
		}
	}
}
