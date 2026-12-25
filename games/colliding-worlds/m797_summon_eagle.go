package main

import "math"

// ---- 검독수리: commander of the Death Knights ----
// A lean crimson-and-black predator: a long armoured skull with a hooked beak crest, white slanted
// eyes, a gaping fanged maw framed by mandibles, a mane of tendrils, an exposed rib cage,
// digitigrade legs, a segmented blade tail, living strands crawling over the body, and two great
// wings of bare jointed bone. It glides above the ground (or water) on a dark red haze.
// Facing +X, z up; the body stands about 2 units high without the wings.
func summonEagle(m *Mesh, c *SFCtx) {
	hide, wine, black := hexc(0x25222a), hexc(0x4a0a14), hexc(0x0d0b10)
	blood, chalk := hexc(0xb01a28), hexc(0xe6e2dc)
	bone, dbone, horn := hexc(0xbfae92), hexc(0x5b4a40), hexc(0x2b2227)
	white, glow, tooth := hexc(0xfff6ea), hexc(0xff3140), hexc(0xeadfc6)
	pc := c.PC
	ph := 2 * math.Pi * summonBeat(c)
	bob := .03 * math.Sin(ph)
	atk := c.Atk
	m.Begin(1)
	m.SetMat(MatSkin)
	// limb: a muscle tube swelling at t=at, striped with black sinew
	limb := func(p []V3, r0, r1, bulge, at float64, col RGB) {
		if len(p) == 3 { // bend smoothly through the middle joint
			a, k, b := p[0], p[1].Mul(2).Sub(p[0].Add(p[2]).Mul(.5)), p[2]
			p = nil
			for i := 0; i <= 18; i++ {
				t := float64(i) / 18
				p = append(p, a.Mul((1-t)*(1-t)).Add(k.Mul(2*t*(1-t))).Add(b.Mul(t*t)))
			}
		}
		i0, n := len(m.cur.F), 26
		rvTubeR(m, p, func(t float64) float64 {
			return r0 + (r1-r0)*t + bulge*math.Exp(-math.Pow((t-at)/.24, 2))
		}, n, col, true)
		for q := i0; q < len(m.cur.F); q++ {
			k, row := (q-i0)%n, (q-i0)/n
			w := math.Sin(float64(k)*.483 + 1.5*math.Sin(float64(row)*.37) + .24*float64(row))
			switch { // markings: thin white slashes running beside red veins on black
			case w > .93:
				m.cur.F[q].C = chalk
			case w > .7:
				m.cur.F[q].C = blood
			case w < -.6:
				m.cur.F[q].C = black
			default:
				m.cur.F[q].C = col.Scale(.94 + .1*saHash(q))
			}
		}
	}
	strand := func(p []V3, r float64, col RGB) {
		rvTubeR(m, p, func(t float64) float64 { return r*(1-.9*t) + .002 }, 5, col, true)
	}
	hip, chest := v3(-.04, 0, 1.02+bob), v3(.1, 0, 1.52+bob)
	neck := v3(.2, 0, 1.78+bob)

	// torso: waist to chest, then neck
	limb(saCurve(hip.Add(v3(0, 0, -.08)), v3(-.02, 0, .25), chest.Add(v3(0, 0, .1)), v3(.12, 0, .3), 14), .135, .15, .1, .72, hide)
	for _, s := range []float64{-1, 1} {
		// chest, trapezius and latissimus masses
		m.Ellipsoid(chest.Add(v3(.1, .03*s, .03)), chest.Add(v3(.05, .2*s, .1)), .105, 12, hide.Scale(1.06))
		m.Ellipsoid(chest.Add(v3(-.08, .05*s, .16)), chest.Add(v3(-.06, .23*s, .15)), .09, 12, wine.Mix(hide, .45))
		m.Ellipsoid(chest.Add(v3(-.03, .15*s, -.18)), chest.Add(v3(-.05, .2*s, .05)), .08, 10, wine.Mix(hide, .3))
		// exposed ribs: bone hoops from spine to breastbone
		for i := 0; i < 6; i++ {
			f := float64(i)
			z := 1.2 + .062*f + bob
			w := .165 + .017*f
			p := saCurve(v3(-.13+.012*f, .02*s, z+.03), v3(-.02, .3*s, .02), v3(.205+.016*f-.02*math.Abs(f-3), .035*s, z-.035), v3(.03, -.32*s, -.03), 11)
			for q := range p {
				if y := p[q].Y * s; y > w {
					p[q].Y = w * s
				}
			}
			rvTubeR(m, p, func(t float64) float64 { return .021 - .006*t }, 6, dbone.Mix(bone, .35+.1*f), true)
		}
		// abdominal cords
		for i := 0; i < 4; i++ {
			m.Ellipsoid(v3(.095+.01*float64(i), .035*s, 1.03+.055*float64(i)+bob), v3(.09+.01*float64(i), .07*s, 1.035+.055*float64(i)+bob), .034, 8, hide.Scale(.9))
		}
	}
	// breastbone with a burning seam in the player's colour below the throat
	limb([]V3{v3(.2, 0, 1.14+bob), v3(.25, 0, 1.36+bob), v3(.24, 0, 1.6+bob)}, .02, .035, 0, .5, dbone)
	m.Glow(pc, v3(.262, -.018, 1.49+bob), v3(.262, .018, 1.49+bob), v3(.272, 0, 1.57+bob))
	// spine crest
	for i := 0; i < 11; i++ {
		t := float64(i) / 10
		o := saLerp(v3(-.14, 0, 1.0+bob), v3(-.02, 0, 1.78+bob), t)
		publicFin(m, o, o.Add(v3(-.13-.05*math.Sin(math.Pi*t), 0, .07)), o.Add(v3(0, 0, .075)), .016, dbone)
	}

	// head: a long smooth skull swept back, hooked beak crest in front, thrust forward and down
	limb([]V3{chest.Add(v3(.02, 0, .16)), neck, neck.Add(v3(.09, 0, .1))}, .085, .07, 0, .5, wine.Mix(hide, .4))
	hd := neck.Add(v3(.16, 0, .16))
	type hr struct{ x, z, w, h float64 }
	sk := []hr{{-.52, .2, .02, .02}, {-.46, .2, .075, .065}, {-.3, .17, .115, .1}, {-.12, .12, .13, .125}, {.04, .06, .125, .125}, {.15, .015, .1, .1}, {.24, -.02, .06, .07}, {.29, -.05, .015, .03}}
	i0 := len(m.cur.F)
	const K = 24
	ringAt := func(r hr, k int) V3 {
		a := 2 * math.Pi * float64(k) / K
		return hd.Add(v3(r.x, r.w*math.Cos(a), r.z+r.h*math.Sin(a)*(1-.35*math.Max(0, -math.Sin(a)))))
	}
	for i := 0; i+1 < len(sk); i++ {
		for q := 0; q < 3; q++ {
			at := func(t float64) hr {
				a, b := sk[i], sk[i+1]
				t = t / 3
				return hr{a.x + (b.x-a.x)*t, a.z + (b.z-a.z)*t, a.w + (b.w-a.w)*t, a.h + (b.h-a.h)*t}
			}
			a, b := at(float64(q)), at(float64(q+1))
			for k := 0; k < K; k++ {
				m.Face(hide, ringAt(a, k), ringAt(a, k+1), ringAt(b, k+1), ringAt(b, k))
				up := math.Sin(2 * math.Pi * (float64(k) + .5) / K)
				col := horn.Mix(hide, .22+.1*math.Sin(float64(i*3+q)*1.2+float64(k)))
				side := math.Abs(math.Cos(2 * math.Pi * (float64(k) + .5) / K))
				fi := float64(i*3 + q)
				if band := up - .34 - .035*fi/2; side > .3 && fi > 4 && band > -.12 && band < .14 {
					col = chalk
				} else if side > .3 && fi > 4 && band >= .14 && band < .34 {
					col = blood
				}
				if up < .1 {
					col = hide.Scale(.85 + .2*saHash(i*31+q*7+k))
				}
				if up < -.4 {
					col = black
				}
				m.cur.F[len(m.cur.F)-1].C = col
			}
		}
	}
	_ = i0
	m.SetMat(MatChitin)
	// beak crest: a bone ridge along the skull ending in a hook over the maw
	rvTubeR(m, []V3{hd.Add(v3(-.42, 0, .27)), hd.Add(v3(-.2, 0, .285)), hd.Add(v3(.02, 0, .2)), hd.Add(v3(.17, 0, .115)), hd.Add(v3(.29, 0, .045)), hd.Add(v3(.355, 0, -.045)), hd.Add(v3(.345, 0, -.125))},
		func(t float64) float64 { return .042 * (1.15 - t) * (1 - .3*t) }, 8, bone, true)
	for i := 0; i < 7; i++ {
		t := float64(i) / 6
		o := hd.Add(v3(-.42+.5*t, 0, .3-.09*t*t))
		publicFin(m, o, o.Add(v3(-.09, 0, .085-.03*t)), o.Add(v3(.05, 0, 0)), .014, dbone)
	}
	open := .055 + .07*atk
	for _, s := range []float64{-1, 1} {
		// white slanted eyes, blank and burning at the rim
		e0, e1, e2, e3 := hd.Add(v3(.215, .062*s, .045)), hd.Add(v3(.13, .118*s, .095)), hd.Add(v3(.05, .137*s, .125)), hd.Add(v3(.12, .125*s, .04))
		n := v3(.55, .8*s, .35).Norm().Mul(.012)
		for k := 0; k < 2; k++ {
			g, col := 1.35, glow
			if k == 1 {
				g, col = 1., white
			}
			o := e0.Add(e1).Add(e2).Add(e3).Mul(.25)
			p := []V3{e0, e1, e2, e3}
			for i := range p {
				p[i] = o.Add(p[i].Sub(o).Mul(g)).Add(n.Mul(1 + .6*float64(k)))
			}
			m.Glow(col, p...)
			m.Glow(col, p[3], p[2], p[1], p[0])
		}
		// mandibles spreading beside the maw
		for i := 0; i < 2; i++ {
			f := float64(i)
			p := saCurve(hd.Add(v3(.13-.05*f, .085*s, -.07-.05*f)), v3(.08, .22*s, -.05), hd.Add(v3(.31-.05*f, (.06+open*.9)*s, -.13-.1*f-open*.6)), v3(.08, -.18*s, -.08), 8)
			rvTubeR(m, p, func(t float64) float64 { return .024 * (1.05 - t) }, 6, dbone.Mix(hide, .25), true)
		}
		// lower jaw side
		jaw := []V3{hd.Add(v3(.0, .09*s, -.06)), hd.Add(v3(.14, .075*s, -.13-open)), hd.Add(v3(.27, .02*s, -.145-open))}
		rvTubeR(m, jaw, func(t float64) float64 { return .035 - .012*t }, 7, hide, true)
		for i := 0; i < 6; i++ {
			t := float64(i) / 5
			o := saLerp(hd.Add(v3(.09, .078*s, -.03)), hd.Add(v3(.28, .018*s, -.05)), t)
			m.Rod(o, o.Add(v3(.012, 0, -.055-.02*float64(i%2))), .0105, .001, 5, tooth)
			o = saLerp(jaw[1], jaw[2], t).Add(v3(0, 0, .018))
			m.Rod(o, o.Add(v3(.01, 0, .05+.018*float64((i+1)%2))), .0095, .001, 5, tooth)
		}
	}
	m.GlowDot(glow, hd.Add(v3(.16, 0, -.075)), .035+.04*atk)
	strand(saCurve(hd.Add(v3(.15, 0, -.1)), v3(.25, 0, -.05), hd.Add(v3(.44, .06*math.Sin(ph), -.22)), v3(.05, .1, -.25), 8), .02, blood) // tongue
	m.SetMat(MatSkin)
	// mane of heavy tendrils from the back of the skull
	for i := 0; i < 22; i++ {
		a := math.Pi * (-.15 + 1.3*float64(i)/21)
		cy, sz := math.Cos(a), math.Sin(a)
		w := math.Sin(ph + float64(i)*1.7)
		o := hd.Add(v3(-.3-.1*saHash(i), .1*cy, .16+.07*sz))
		q := hd.Add(v3(-.62-.18*saHash(i*3), .34*cy+.05*w, -.28-.22*saHash(i*5)+.1*sz))
		p := saCurve(o, v3(-.35, .2*cy, .15*sz+.05), q, v3(-.05, .1*w, -.4), 12)
		strand(p, .03, ternRGB(i%5 == 2, blood.Scale(.8), black.Mix(hide, saHash(i*7))))
		if i%3 == 0 { // bone rings on some
			d := p[5].Sub(p[4]).Norm()
			m.Torus(p[5], d, .024, .01, 8, 4, bone)
		}
	}

	for _, s := range []float64{-1, 1} {
		// arms: reaching claws; the attack throws them forward
		sh := chest.Add(v3(-.01, .27*s, .13))
		el := sh.Add(v3(-.08+.2*atk, .17*s, -.32+.12*atk))
		wr := el.Add(v3(.3+.08*atk, .02*s, -.13+.2*atk+.02*math.Sin(ph+s)))
		m.Ellipsoid(sh.Add(v3(0, -.02*s, .02)), sh.Add(v3(-.01, .05*s, -.03)), .1, 12, hide)
		limb([]V3{sh, saLerp(sh, el, .5).Add(v3(-.02, .02*s, 0)), el}, .07, .048, .025, .45, hide)
		limb([]V3{el, saLerp(el, wr, .4).Add(v3(0, .015*s, .015)), wr}, .05, .034, .028, .3, hide)
		// black pauldron like folded feathers, with a rim in the player's colour
		m.SetMat(MatChitin)
		for i := 0; i < 4; i++ {
			f := float64(i)
			a, b, d := sh.Add(v3(.1-.03*f, -.04*s, .13-.012*f)), sh.Add(v3(-.02-.05*f, (.21+.035*f)*s, .1-.095*f)), sh.Add(v3(-.14-.02*f, -.04*s, .14-.012*f))
			publicFin(m, a, b, d, .022, ternRGB(i == 2, chalk.Scale(.9), ternRGB(i == 3, blood.Scale(.85), horn)))
			if i == 0 {
				m.Rod(a, b, .012, .006, 5, pc)
				m.Rod(b, d, .006, .012, 5, pc)
			}
		}
		publicFin(m, el.Add(v3(.02, 0, .02)), el.Add(v3(-.2, .03*s, .07)), el.Add(v3(.05, 0, -.05)), .018, dbone) // elbow blade
		for i := 0; i < 5; i++ {                                                                                  // claws
			f := float64(i) - 2
			o := wr.Add(v3(.03, .022*f, .005))
			k := o.Add(v3(.085, .028*f-.02*s, .02))
			if i == 0 && s > 0 || i == 4 && s < 0 {
				k = o.Add(v3(.05, .05*f, -.03))
			}
			m.Rod(o, k, .017, .013, 6, wine)
			m.Rod(k, k.Add(v3(.075, .008*f, -.03)), .013, .009, 6, horn)
			m.Rod(k.Add(v3(.075, .008*f, -.03)), k.Add(v3(.15, .004*f, -.105)), .01, .001, 6, bone)
		}
		m.SetMat(MatSkin)
		// digitigrade legs hanging in the glide, one drawn up
		up := ternF(s > 0, .1, 0)
		hj := hip.Add(v3(0, .11*s, -.05))
		kn := hj.Add(v3(.26+up*.6, .06*s, -.3+up))
		an := kn.Add(v3(-.27, .01*s, -.24+.02*math.Sin(ph+s)))
		ft := an.Add(v3(.12, 0, -.22))
		limb([]V3{hj, saLerp(hj, kn, .45).Add(v3(-.03, .02*s, 0)), kn}, .1, .06, .04, .35, hide)
		limb([]V3{kn, saLerp(kn, an, .4).Add(v3(-.02, 0, -.01)), an}, .058, .034, .03, .3, hide)
		limb([]V3{an, ft}, .034, .026, 0, .5, wine)
		m.SetMat(MatChitin)
		publicFin(m, kn.Add(v3(-.03, 0, .07)), kn.Add(v3(.15, 0, .07)), kn.Add(v3(.03, 0, -.07)), .03, dbone)
		m.Rod(an, an.Add(v3(-.13, 0, .06)), .02, .002, 6, bone)
		for i := -1; i <= 1; i++ {
			f := float64(i)
			k := ft.Add(v3(.09, .045*f, -.035))
			m.Rod(ft, k, .02, .014, 6, wine)
			m.Rod(k, k.Add(v3(.08, .015*f, -.075)), .014, .001, 6, bone)
		}
		m.SetMat(MatSkin)
	}

	// tail: segmented vertebrae in a long S, ending in a blade
	tl := saCurve(hip.Add(v3(-.08, 0, -.02)), v3(-.9, .1*math.Sin(ph), -.9), v3(-1.5, .3*math.Sin(ph+.6), .95+.1*math.Cos(ph)), v3(-.1, .25*math.Sin(ph+1.2), 1.5), 30)
	for i := 0; i+1 < len(tl); i++ {
		t := float64(i) / 29
		r := .07*(1-t) + .018
		d := tl[i+1].Sub(tl[i])
		m.LatheAxis(tl[i], d.Norm(), d.Len()*1.05, [][2]float64{{0, r * .7}, {.35, r * 1.08}, {1, r * .72}}, 9, ternRGB(i%6 == 3, chalk, ternRGB(i%2 == 0, horn, ternRGB(i%6 == 5, blood, hide))), false)
		if i%2 == 1 && i < 27 {
			u := v3(-d.Z, 0, d.X).Norm().Mul(-1)
			if u.X > 0 {
				u = u.Mul(-1)
			}
			publicFin(m, tl[i], tl[i].Add(u.Mul(r*2)).Add(d.Mul(.8)), tl[i+1], .01, dbone)
		}
	}
	m.SetMat(MatChitin)
	end := tl[30]
	publicFin(m, end.Add(v3(-.07, 0, -.02)), end.Add(v3(.09, 0, .5)), end.Add(v3(.05, 0, -.03)), .02, bone)
	publicFin(m, end.Add(v3(-.05, 0, .0)), end.Add(v3(-.13, 0, .2)), end.Add(v3(.0, 0, .08)), .015, dbone)

	// wings of bare bone: three jointed limbs a side, arching high over the shoulders and
	// falling to blade points, spread wide like an eagle about to stoop
	beat := .1 * math.Sin(ph)
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 3; i++ {
			f := float64(i)
			rt := chest.Add(v3(-.13, .09*s, .14-.09*f))
			sp := 1 + .25*atk
			a := rt.Add(v3(-.28-.1*f, (.3+.13*f)*s*sp, .62-.17*f+beat*.5))
			b := a.Add(v3(-.12-.03*f, (.42+.2*f)*s*sp, .5-.22*f+beat))
			d := b.Add(v3(.06-.08*f, (.62+.06*f)*s*sp, -.14-.12*f+beat))
			e := d.Add(v3(.04-.1*f, (.3+.02*f)*s*sp, -.88+.06*f))
			seg := func(p, q V3, r0, r1 float64, col RGB) { // a long bone: knobbed ends, waisted shaft
				dd := q.Sub(p)
				m.LatheAxis(p, dd.Norm(), dd.Len(), [][2]float64{{0, r0 * .9}, {.06, r0 * 1.35}, {.16, r0}, {.5, (r0 + r1) * .42}, {.84, r1}, {.95, r1 * 1.4}, {1, r1 * .9}}, 10, col, true)
				for k := 1; k < 4; k++ { // sinew bands
					o := saLerp(p, q, float64(k)/4)
					m.Torus(o, dd.Norm(), (r0+r1)*.46, .008, 9, 4, blood.Scale(.8))
				}
			}
			k := 1 - .12*f
			seg(rt, a, .06*k, .05*k, horn)
			seg(a, b, .052*k, .044*k, horn.Mix(dbone, .5))
			seg(b, d, .046*k, .036*k, dbone.Mix(bone, .35))
			p := saCurve(d, e.Sub(d).Mul(.7).Add(v3(0, .16*s, .1)), e, v3(.05, -.35*s, -.5), 10) // last bone curves into a blade
			rvTubeR(m, p, func(t float64) float64 { return .042*k*(1-t) + .003 }, 8, bone, true)
			for j := 2; j < 9; j += 2 {
				publicFin(m, p[j-1], p[j].Add(v3(-.1*(1-float64(j)/11), .05*s, 0)), p[j+1], .008, dbone)
			}
			for _, o := range []V3{a, b, d} { // knuckles with a hooked spur
				m.Sphere(o.X, o.Y, o.Z, .062*k, 10, horn)
				m.Rod(o, o.Add(v3(.03, .05*s, .19*k)), .034*k, .002, 6, bone)
				m.GlowDot(glow, o.Add(v3(.055*k, 0, .02)), .018)
			}
			if i < 2 { // strands of living tissue strung between the bones like a torn web
				for j := 0; j < 5; j++ {
					t := .15 + .17*float64(j)
					q0 := saLerp(b, d, t)
					q1 := q0.Add(v3(-.12, (.05+.03*float64(j))*s, -.36-.18*saHash(i*5+j)))
					strand(saCurve(q0, v3(0, .1*s, -.3), q1, v3(-.05, .1*s*math.Sin(ph+float64(j)), -.2), 8), .014, blood.Scale(.7))
				}
			}
		}
	}
	// living strands crawling off the body
	for i := 0; i < 30; i++ {
		a := 2 * math.Pi * saHash(i*3)
		z := 1.0 + .75*saHash(i*3+1)
		o := v3(.04+.13*math.Cos(a), .2*math.Sin(a), z+bob)
		w := math.Sin(ph + float64(i)*2.2)
		k := .3 + .45*saHash(i*3+2)
		q := o.Add(v3(k*math.Cos(a)-.25*k, k*math.Sin(a)*1.3+.08*w, .12*w+.18*math.Sin(float64(i))))
		strand(saCurve(o, v3(.3*math.Cos(a), .5*math.Sin(a), .2), q, v3(-.2, .3*w, .3*math.Cos(ph+float64(i))), 11), .013, ternRGB(i%3 == 0, blood, black.Mix(hide, .6)))
	}
	// the haze it glides on
	for i := 0; i < 16; i++ {
		a := 2 * math.Pi * float64(i) / 16
		w := math.Sin(ph + float64(i)*1.9)
		p := saCurve(v3(.1*math.Cos(a), .1*math.Sin(a), .62), v3(.2*math.Cos(a), .2*math.Sin(a), -.5), v3((.6+.12*w)*math.Cos(a)-.15, (.6+.12*w)*math.Sin(a), .04), v3(.6*math.Cos(a+.5), .6*math.Sin(a+.5), .02), 10)
		saVeil(m, p, .17, .6, hexc(0x12040a), v3(math.Cos(a), math.Sin(a), .4))
		if i%2 == 0 {
			saVeil(m, p, .16, .2, hexc(0x8a1020), v3(math.Cos(a), math.Sin(a), .4))
		}
	}
	m.Begin(1)
}
