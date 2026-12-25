package main

import "math"

// saBone: a long bone from a to b: two knuckled ends and a waisted shaft.
func saBone(m *Mesh, a, b V3, r float64, col RGB) {
	d := b.Sub(a)
	m.LatheAxis(a, d.Norm(), d.Len(), [][2]float64{{0, r * .8}, {.07, r * 1.55}, {.5, r * .75}, {.93, r * 1.5}, {1, r * .8}}, 5, col, false)
}

// saSkull: a small skull at o looking along n.
func saSkull(m *Mesh, o, n V3, r float64, col, eye RGB) {
	n = n.Norm()
	s := n.Cross(v3(0, 0, 1)).Norm()
	u := s.Cross(n).Norm()
	m.Ellipsoid(o.Sub(n.Mul(r*.35)), o.Add(n.Mul(r*.1)), r, 9, col)
	m.BevelBox(Frame{o.Add(n.Mul(r * .55)).Sub(u.Mul(r * .75)), n, s, u}, r*.4, r*.5, r*.42, r*.12, col.Scale(.85), col)
	for _, k := range []float64{-1, 1} {
		m.GlowDot(eye, o.Add(n.Mul(r*.93)).Add(s.Mul(k*r*.38)).Sub(u.Mul(r*.05)), r*.27)
	}
	m.GlowDot(hexc(0x120d0a), o.Add(n.Mul(r*1.02)).Sub(u.Mul(r*.42)), r*.12)
}

// ---- 나글파르: a derelict ship of the line that sails the sky ----
// The hull is woven from bones over a rotten black core: strakes of long bones, cross-lashed
// diagonals and ribs, skulls over the gun ports. A screaming face leads her under a thorned
// bowsprit; the sails are rawhide scraps stitched together; the dead of many races hang on
// chains from her keel.
func summonShip(m *Mesh, c *SFCtx) {
	bone, old, brown := hexc(0xa8977a), hexc(0x736449), hexc(0x3f3225)
	core, rope, iron := hexc(0x17110d), hexc(0x3a2e22), hexc(0x2c2a2b)
	ember := hexc(0xff9a3c)
	pc := c.PC
	ph := 2 * math.Pi * summonBeat(c)
	kf := func(x float64, k [][2]float64) float64 { // smooth key frames
		for i := 0; i+1 < len(k); i++ {
			if x <= k[i+1][0] {
				t := math.Max(0, (x-k[i][0])/(k[i+1][0]-k[i][0]))
				t = t * t * (3 - 2*t)
				return k[i][1] + (k[i+1][1]-k[i][1])*t
			}
		}
		return k[len(k)-1][1]
	}
	beam := func(x float64) float64 {
		return kf(x, [][2]float64{{-4, .72}, {-2.6, .98}, {-.4, 1.08}, {1.6, .95}, {3, .5}, {3.7, .1}})
	}
	rail := func(x float64) float64 {
		return kf(x, [][2]float64{{-4, 1.5}, {-2.7, 1.22}, {-2.2, .82}, {-.2, .66}, {1.7, .74}, {2.4, 1.02}, {3.7, 1.28}})
	}
	keel := func(x float64) float64 {
		return kf(x, [][2]float64{{-4, -.55}, {-3, -1.02}, {0, -1.12}, {2, -.98}, {3.1, -.4}, {3.7, .35}})
	}
	// P: a point of the hull skin, t from keel (0) to rail (1); k scales it off the core
	P := func(x, t, s, k float64) V3 {
		t = math.Max(0, t)
		f := math.Pow(math.Sin(math.Pi*.5*math.Min(1, t*1.45)), .75) * (1 - .22*math.Max(0, t-.62)/.38)
		return v3(x, s*beam(x)*f*k, keel(x)+(rail(x)-keel(x))*t)
	}
	// rotten core with the deck
	m.SetMat(MatPlank)
	for i := 0; i < 30; i++ {
		x0, x1 := -4+7.7*float64(i)/30, -4+7.7*float64(i+1)/30
		for _, s := range []float64{-1, 1} {
			for j := 0; j < 10; j++ {
				t0, t1 := float64(j)/10, float64(j+1)/10
				a, b, cc, d := P(x0, t0, s, .93), P(x0, t1, s, .93), P(x1, t1, s, .93), P(x1, t0, s, .93)
				col := core.Mix(brown, .25*saHash(i*13+j*5))
				if s > 0 {
					m.Face(col, d, cc, b, a)
				} else {
					m.Face(col, a, b, cc, d)
				}
			}
			a, b := P(x0, .93, s, .95), P(x1, .93, s, .95)
			n := 5
			for j := 0; j < n; j++ { // deck planks, some rotted away
				if saHash(i*7+j*3+int(s)) < .12 {
					continue
				}
				y0, y1 := float64(j)/float64(n), float64(j+1)/float64(n)
				q := []V3{v3(x0, a.Y*y0, a.Z), v3(x1, b.Y*y0, b.Z), v3(x1, b.Y*y1, b.Z), v3(x0, a.Y*y1, a.Z)}
				if s < 0 {
					q[0], q[1], q[2], q[3] = q[3], q[2], q[1], q[0]
				}
				m.Face(brown.Scale(.75+.4*saHash(i*11+j)), q...)
			}
		}
	}
	m.SetMat(MatChitin)
	tone := func(h float64) RGB {
		switch {
		case h < .5:
			return old.Scale(.75 + .5*h)
		case h < .86:
			return bone.Scale(.7 + .3*h)
		}
		return brown.Mix(old, .4)
	}
	ports := func(x, t float64) bool { // keep the gun ports clear of bones
		for _, r := range []float64{.56, .74} {
			if math.Abs(t-r) < .05 {
				u := (x + 3.3 + ternF(r > .6, .27, 0)) / .55
				if x > -3.4 && x < 2.3 && math.Abs(u-math.Round(u)) < .2 {
					return true
				}
			}
		}
		return false
	}
	for _, s := range []float64{-1, 1} {
		// strakes of long bones
		for j := 0; j < 18; j++ {
			t := .03 + .97*float64(j)/17
			for x := -4 + .3*saHash(j*3); x < 3.55; {
				h := saHash(int(x*97) + j*31 + int(s)*7)
				l := .38 + .34*h
				if h > .06 && !ports(x+l/2, t) {
					e := math.Min(3.68, x+l+.05)
					saBone(m, P(x, t+.012*(h-.5), s, .985), P(e, math.Min(1, t+.11*(saHash(int(e*71)+j)-.5)), s, .99), .036+.014*h, tone(h))
				}
				x += l
			}
		}
		// cross-lashed diagonals over them
		for i := 0; i < 130; i++ {
			x := -3.9 + 7.3*saHash(i*5+int(s)+2)
			t := .08 + .8*saHash(i*5+1)
			dx, dt := .16+.34*saHash(i*5+3), .16+.14*saHash(i*5+4)
			if i%2 == 0 {
				dx = -dx
			}
			x1 := math.Max(-4, math.Min(3.6, x+dx))
			if ports((x+x1)/2, t+dt/2) || ports(x, t) || ports(x1, t+dt) {
				continue
			}
			saBone(m, P(x, t, s, 1.035), P(x1, math.Min(1, t+dt), s, 1.045), .034, tone(saHash(i*9)).Scale(1.06))
		}
		// great ribs outside, a few snapped
		for i := 0; i < 13; i++ {
			x := -3.75 + .55*float64(i)
			top := ternF(i%5 == 3, .45, 1.06)
			var p []V3
			for q := 0; q <= 12; q++ {
				p = append(p, P(x+.06*math.Sin(float64(q)), top*float64(q)/12, s, 1.05))
			}
			rvTubeR(m, p, func(t float64) float64 { return .058 - .025*t }, 6, bone.Scale(.88+.2*saHash(i)), true)
			tip := p[12]
			m.Rod(tip, tip.Add(v3(.03, .1*s, .2)), .032, .003, 5, bone)
		}
		// two gun decks: black ports with rusty muzzles, a skull over every other one
		for r, t := range []float64{.56, .74} {
			for i := 0; i < 11; i++ {
				x := -3.3 + .55*float64(i) - ternF(r == 1, .27, 0)
				if x < -3.4 || x > 2.3 {
					continue
				}
				o := P(x, t, s, .99)
				n := v3(0, s, .1).Norm()
				f := Frame{o, v3(1, 0, 0), v3(0, 0, 1), n}
				m.SetMat(MatFlat)
				m.BevelBox(f, .1, .085, .03, .01, core, hexc(0x060404))
				m.SetMat(MatMetal)
				if saHash(i*3+r) > .14 {
					m.Rod(o, o.Add(n.Mul(.26)), .046, .04, 8, iron)
					m.Torus(o.Add(n.Mul(.26)), n, .042, .013, 8, 4, hexc(0x5a4030))
					m.GlowDot(ember.Scale(.5+.5*c.Atk), o.Add(n.Mul(.262)), .022+.05*c.Atk)
				}
				m.SetMat(MatChitin)
				for _, q := range [][4]float64{{-.13, -.11, -.13, .11}, {.13, -.11, .13, .11}, {-.15, .11, .15, .11}, {-.15, -.11, .15, -.11}} {
					saBone(m, o.Add(v3(q[0], .03*s, q[1])), o.Add(v3(q[2], .03*s, q[3])), .02, bone.Scale(.9))
				}
				if (i+r)%2 == 0 {
					saSkull(m, o.Add(v3(0, .05*s, .17)), v3(0, s, -.1), .062, bone.Scale(1.05), core)
				}
			}
		}
		// rail: bone posts, a spiked cap, scraps of the owner's banner
		for i := 0; i < 34; i++ {
			x := -3.95 + .215*float64(i)
			a := P(x, 1, s, 1)
			h := saHash(i*3 + int(s))
			if h < .15 {
				continue
			}
			m.Rod(a, a.Add(v3(.02, 0, .17)), .022, .016, 5, old)
			if i%2 == 0 {
				b := P(math.Min(3.6, x+.43), 1, s, 1)
				saBone(m, a.Add(v3(0, 0, .17)), b.Add(v3(0, 0, .17)), .026, tone(h))
			}
			if i%4 == 1 {
				m.Rod(a.Add(v3(0, 0, .15)), a.Add(v3(0, .16*s, .36)), .022, .002, 5, bone)
			}
			if i%9 == 5 {
				m.SetMat(MatCloth)
				q := []V3{a.Add(v3(-.12, .06*s, .1)), a.Add(v3(.14, .06*s, .1)), a.Add(v3(.1, .1*s, -.42)), a.Add(v3(0, .1*s, -.3)), a.Add(v3(-.09, .1*s, -.5))}
				m.Face(pc.Scale(.7), q...)
				m.Face(pc.Scale(.7), q[4], q[3], q[2], q[1], q[0])
				m.SetMat(MatChitin)
			}
		}
	}
	// keel: one long spine
	for i := 0; i < 40; i++ {
		x0, x1 := -4+7.6*float64(i)/40, -4+7.6*float64(i+1)/40
		a, b := v3(x0, 0, keel(x0)-.02), v3(x1, 0, keel(x1)-.02)
		m.LatheAxis(a, b.Sub(a).Norm(), b.Sub(a).Len()*.95, [][2]float64{{0, .05}, {.3, .085}, {.7, .085}, {1, .05}}, 7, old, true)
		m.Rod(a, a.Add(v3(-.05, 0, -.17-.1*saHash(i))), .03, .003, 4, tone(saHash(i*3)))
	}
	// stern gallery: lit broken windows in a frame of bones, three lanterns
	for r := 0; r < 3; r++ {
		z := .02 + .42*float64(r)
		w := .62 - .05*math.Abs(float64(r)-1)
		saBone(m, v3(-4.04, -w, z), v3(-4.04, w, z), .045, bone)
		for i := -2; i <= 2; i++ {
			y := float64(i) * w / 2.6
			q := []V3{v3(-4.03, y-.085, z+.09), v3(-4.03, y+.085, z+.09), v3(-4.03, y+.085, z+.33), v3(-4.03, y-.085, z+.33)}
			col := ember.Scale(.35 + .5*saHash(i+r*7+20))
			if saHash(i*5+r+9) < .3 {
				col = core
			}
			m.Glow(col, q[3], q[2], q[1], q[0])
			saBone(m, v3(-4.05, y-w/5.2, z), v3(-4.05, y-w/5.2, z+.42), .026, old)
		}
	}
	saBone(m, v3(-4.04, -.55, 1.3), v3(-4.04, .55, 1.3), .05, bone)
	saSkull(m, v3(-4.1, 0, 1.42), v3(-1, 0, .1), .2, bone, ember)
	for _, y := range []float64{-.5, 0, .5} {
		o := v3(-4.15, y, 1.72+.14*(1-math.Abs(y)*2))
		m.Rod(v3(-3.95, y, 1.45), o, .02, .015, 5, iron)
		m.LatheAxis(o, v3(0, 0, 1), .2, [][2]float64{{0, .04}, {.2, .075}, {.8, .075}, {1, .01}}, 6, iron, true)
		m.GlowDot(ember, o.Add(v3(-.07, 0, .1)), .055)
		m.GlowDot(ember, o.Add(v3(.07, 0, .1)), .055)
	}
	// bowsprit: thorned lance of bundled bones
	bs, be := v3(3.05, 0, 1.12), v3(6, 0, 2.25)
	for k := 0; k < 5; k++ {
		a := 2 * math.Pi * float64(k) / 5
		o := v3(0, .075*math.Cos(a), .075*math.Sin(a))
		m.Rod(bs.Add(o.Mul(1.8)), saLerp(bs, be, .9).Add(o.Mul(.45)), .06, .022, 6, tone(saHash(k*3)))
	}
	m.Rod(bs, be, .09, .008, 7, old)
	for i := 0; i < 13; i++ {
		t := .1 + .068*float64(i)
		o := saLerp(bs, be, t)
		m.Torus(o, be.Sub(bs).Norm(), .125*(1-.65*t), .02, 9, 4, rope)
		for _, s := range []float64{-1, 0, 1} {
			q := o.Add(v3(.02, .12*s*(1-.5*t), .1*(1-.4*t)))
			p := []V3{q, q.Add(v3(-.03, .07*s, .12)), q.Add(v3(-.14, .1*s, .18*(1.1-.5*t)))}
			rvTubeR(m, p, func(u float64) float64 { return .028*(1-u) + .002 }, 5, bone, true)
		}
	}
	// figurehead: a great screaming face in a nest of roots
	fo := v3(3.5, 0, .42)
	flesh := hexc(0x8a7256)
	m.SetMat(MatSkin)
	m.Ellipsoid(fo.Add(v3(-.25, 0, .05)), fo.Add(v3(.06, 0, .06)), .42, 16, flesh)
	m.Ellipsoid(fo.Add(v3(.16, 0, -.42)), fo.Add(v3(.05, 0, -.45)), .19, 12, flesh.Scale(.9)) // chin
	m.Glow(hexc(0x0a0505), func() []V3 {
		var o []V3
		for k := 0; k < 14; k++ {
			a := 2 * math.Pi * float64(k) / 14
			o = append(o, fo.Add(v3(.47-.12*math.Cos(a)*0+.05*math.Sin(a), .17*math.Cos(a), -.16+(.2+.05*c.Atk)*math.Sin(a))))
		}
		return o
	}()...)
	rvTubeR(m, []V3{fo.Add(v3(.4, 0, .3)), fo.Add(v3(.55, 0, .1)), fo.Add(v3(.47, 0, .05))}, func(t float64) float64 { return .05 + .04*t }, 8, flesh.Scale(1.05), true) // nose
	for _, s := range []float64{-1, 1} {
		rvTubeR(m, saCurve(fo.Add(v3(.47, .03*s, .24)), v3(0, .2*s, .12), fo.Add(v3(.25, .36*s, .22)), v3(-.2, .1*s, -.1), 7), func(t float64) float64 { return .06 }, 7, flesh.Scale(.8), true) // brow
		m.Sphere(fo.X+.38, .16*s, fo.Z+.15, .075, 10, core)
		m.GlowDot(ember, fo.Add(v3(.46, .165*s, .16)), .034+.03*c.Atk)
		rvTubeR(m, saCurve(fo.Add(v3(.46, .2*s, .05)), v3(.05, .08*s, -.3), fo.Add(v3(.28, .13*s, -.46)), v3(-.1, -.1*s, -.1), 7), func(t float64) float64 { return .05 }, 6, flesh.Scale(.85), true) // cheek
		for k := 0; k < 4; k++ {
			o := fo.Add(v3(.5, (.03+.042*float64(k))*s, .035-.02*float64(k)))
			m.Rod(o, o.Add(v3(0, 0, -.09)), .017, .004, 5, bone)
			o = o.Add(v3(-.03, 0, -.4+.035*float64(k)))
			m.Rod(o, o.Add(v3(0, 0, .08)), .015, .004, 5, bone)
		}
	}
	for i := 0; i < 30; i++ { // a neck of twisted roots growing out of the bow planks
		s := float64(1 - 2*(i%2))
		t := .3 + .65*saHash(i*3)
		a := 2 * math.Pi * saHash(i*7)
		rvTubeR(m, saCurve(P(2.3+.5*saHash(i), t, s, 1.05), v3(.9, .15*s, .2*math.Sin(a)), fo.Add(v3(-.15, .4*math.Cos(a), .05+.4*math.Sin(a))), v3(.6, -.3*math.Sin(a), .3*math.Cos(a)), 9), func(u float64) float64 { return .045 }, 6, tone(.3+.6*saHash(i*5)).Mix(brown, .35), true)
	}
	for i := 0; i < 34; i++ { // root hair and beard
		a := 2 * math.Pi * float64(i) / 34
		w := .05 * math.Sin(ph+float64(i)*1.7)
		o := fo.Add(v3(.05, .36*math.Cos(a), .05+.38*math.Sin(a)))
		k := .28 + .4*saHash(i*3)
		q := o.Add(v3(.12-.3*saHash(i*7), k*math.Cos(a)+w, k*math.Sin(a)*.8-.12+w))
		rvTubeR(m, saCurve(o, v3(.4, .3*math.Cos(a), .3*math.Sin(a)), q, v3(-.1, .3*math.Sin(a*3), .3*math.Cos(a*2)), 8), func(t float64) float64 { return .03*(1-t) + .004 }, 5, tone(.3+.6*saHash(i)).Mix(brown, .4), true)
	}
	// masts, yards, rawhide sails
	hides := []RGB{hexc(0x6d5a45), hexc(0x85705a), hexc(0x4f3f33), hexc(0x9a876c), hexc(0x5f2f25), hexc(0x6b6258), hexc(0x3f342c)}
	type mast struct {
		x, h, rake float64
		w          []float64
	}
	for mi, ms := range []mast{{2.05, 4.1, .22, []float64{1.5, 1.25, .8}}, {-.35, 4.9, -.05, []float64{1.8, 1.5, 1}}, {-2.75, 3.5, -.32, []float64{1.25, .95}}} {
		base := v3(ms.x, 0, rail(ms.x)-.15)
		at := func(z float64) V3 { return base.Add(v3(ms.rake*z/2, 0, z)) }
		m.SetMat(MatChitin)
		n := int(ms.h / .16)
		for i := 0; i < n; i++ { // a spine for a mast
			a, b := at(ms.h*float64(i)/float64(n)), at(ms.h*float64(i+1)/float64(n))
			r := .1 - .065*float64(i)/float64(n)
			m.LatheAxis(a, b.Sub(a).Norm(), b.Sub(a).Len(), [][2]float64{{0, r * .75}, {.3, r * 1.15}, {.7, r * 1.15}, {1, r * .75}}, 7, tone(.35+.4*saHash(i+mi*40)), false)
		}
		m.Rod(at(ms.h), at(ms.h+.5), .03, .004, 5, old)
		if mi < 2 { // crow's nest of ribs
			o := at(ms.h * .72)
			for k := 0; k < 10; k++ {
				a := 2 * math.Pi * float64(k) / 10
				u := v3(math.Cos(a), math.Sin(a), 0)
				rvTubeR(m, []V3{o, o.Add(u.Mul(.2)).Add(v3(0, 0, .02)), o.Add(u.Mul(.2)).Add(v3(0, 0, .24))}, func(t float64) float64 { return .02 - .01*t }, 4, bone, true)
			}
		}
		z := .55
		for si, w := range ms.w {
			hh := (ms.h - .75) / float64(len(ms.w)) * (1.12 - .12*float64(si))
			top := at(z + hh)
			low := at(z + .1)
			skew := .16 * float64(1-2*((si+mi)%2)) // broken yards hang askew
			ya, yb := top.Add(v3(.1, -w*1.08, skew*.6)), top.Add(v3(.1, w*1.08, -skew*.6))
			m.SetMat(MatChitin)
			saBone(m, ya, saLerp(ya, yb, .52), .05, old)
			saBone(m, saLerp(ya, yb, .48), yb, .05, bone.Scale(.85))
			// the sail: a grid of scraps bellying forward, holes and a ragged foot
			const U, V = 11, 8
			g := func(u, v float64) V3 { // u -1..1, v 0 (yard)..1 (foot)
				ww := w * (1 + .12*v)
				sag := math.Sin(math.Pi*math.Min(1, .15+v*.8)) * (1 - .7*u*u)
				flut := .05 * math.Sin(ph+4*u+3*v) * v
				rag := 0.
				if v > .99 {
					rag = .26 * saHash(int((u+1)*50)+si*7+mi*31)
				}
				y := u * ww
				tz := top.Z - .03 - skew*.6*u*(1-v) + (low.Z-top.Z)*v + rag + .1*u*u*v
				tx := top.X + .12 + (low.X-top.X)*v + .55*sag + flut
				return v3(tx, y, tz)
			}
			m.SetMat(MatCloth)
			for i := 0; i < U; i++ {
				for j := 0; j < V; j++ {
					h := saHash(i*17 + j*29 + si*101 + mi*211)
					if h < .055 || j == V-1 && saHash(i*3+si+mi*5) < .22 {
						continue
					}
					u0, u1 := -1+2*float64(i)/U, -1+2*float64(i+1)/U
					v0, v1 := float64(j)/V, float64(j+1)/V
					a, b, cc, d := g(u0, v0), g(u1, v0), g(u1, v1), g(u0, v1)
					// scraps cover one to four cells, so colours come in uneven patches
					col := hides[int(saHash((i+j%2)/2*13+(j+i/5%2)/2*37+si*7+mi*3)*float64(len(hides)))%len(hides)].Scale(.85 + .3*h)
					m.Face(col, a, b, cc, d)
					m.Face(col.Scale(.72), d, cc, b, a)
				}
			}
			m.SetMat(MatFlat)
			for i := 0; i < U; i++ { // stitches along the seams and a net of cords
				for j := 1; j < V; j++ {
					if saHash(i*7+j*3+si) < .35 {
						continue
					}
					for q := 0; q < 3; q++ {
						u := -1 + 2*(float64(i)+.2+.3*float64(q))/U
						o := g(u, float64(j)/V).Add(v3(.012, 0, 0))
						m.Face(hexc(0xc8b58e), o.Add(v3(.012, -.022, .032)), o.Add(v3(.012, -.006, .038)), o.Add(v3(.012, .022, -.032)), o.Add(v3(.012, .006, -.038)))
					}
				}
			}
			for i := 1; i < U; i += 3 {
				u := -1 + 2*float64(i)/U
				for j := 0; j < V-1; j++ {
					m.Rod(g(u, float64(j)/V).Add(v3(.02, 0, 0)), g(u, float64(j+1)/V).Add(v3(.02, 0, 0)), .009, .009, 3, rope)
				}
			}
			for _, u := range []float64{-1, 1} { // sheets down to the rail
				m.Rod(g(u, 1), P(ms.x-.5, 1, u, 1).Add(v3(0, 0, .15)), .01, .01, 3, rope)
			}
			z += hh + .06
		}
		for _, s := range []float64{-1, 1} { // shrouds with ratlines
			o := at(ms.h * .72)
			var f [4]V3
			for k := range f {
				f[k] = P(ms.x-.55+.3*float64(k), 1, s, 1.03).Add(v3(0, 0, .12))
				m.Rod(o, f[k], .012, .012, 3, rope)
			}
			for q := 1; q < 9; q++ {
				t := float64(q) / 9
				if saHash(q+mi*9+int(s)) > .2 {
					m.Rod(saLerp(f[0], o, t), saLerp(f[3], o, t), .008, .008, 3, rope)
				}
			}
		}
	}
	m.SetMat(MatFlat)
	for _, l := range [][2]V3{{v3(2.5, 0, 4.7), v3(5.7, 0, 2.12)}, {v3(2.3, 0, 3.6), v3(4.7, 0, 1.75)}, {v3(-.42, 0, 5.3), v3(2.4, 0, 4)}, {v3(-3.2, 0, 4.1), v3(-.4, 0, 4)}, {v3(-3.2, 0, 4.1), v3(-4, 0, 1.6)}} {
		m.Rod(l[0], l[1], .012, .012, 3, rope)
	}

	// the hanged: chains from the bilge, each with the remains of a different people
	chain := func(o V3, l, sway float64) V3 {
		n := int(l / .085)
		p := o
		for i := 0; i < n; i++ {
			t := float64(i+1) / float64(n)
			q := o.Add(v3(sway*t*t*.5, sway*t*t, -l*t))
			d := q.Sub(p).Norm()
			side := v3(1, 0, 0)
			if i%2 == 0 {
				side = v3(0, 1, 0)
			}
			m.Torus(saLerp(p, q, .5), side.Cross(d).Cross(d).Norm(), .036, .012, 6, 3, hexc(0x5a5048))
			p = q
		}
		return p
	}
	for i := 0; i < 14; i++ {
		s := float64(1 - 2*(i%2))
		x := -3.35 + .47*float64(i)
		sway := .1 * math.Sin(ph+float64(i)*1.3)
		o := chain(P(x, .13+.06*saHash(i), s, .98), .55+.75*saHash(i*3+1), sway)
		summonHanged(m, o, i%7, 1+.2*saHash(i*5), .9*s+float64(i), sway)
	}
	for i := 0; i < 16; i++ { // empty chains and roots trailing from the hull
		s := float64(1 - 2*(i%2))
		x := -3.7 + .44*float64(i)
		if i%3 == 0 {
			chain(P(x, .2, s, .98), .3+.5*saHash(i*7), .06*math.Sin(ph+float64(i)))
			continue
		}
		q := P(x, .1, s, .98)
		rvTubeR(m, saCurve(q, v3(0, .1*s, -.3), q.Add(v3(-.1, .12*s, -.45-.4*saHash(i))), v3(-.1, .1*math.Sin(ph+float64(i)), -.3), 7), func(t float64) float64 { return .028*(1-t) + .003 }, 5, brown, true)
	}
	// cold murk trailing under the keel
	for i := 0; i < 14; i++ {
		x := 2.6 - .5*float64(i)
		s := float64(1 - 2*(i%2))
		w := math.Sin(ph + float64(i)*1.3)
		saVeil(m, saCurve(v3(x, .3*s, keel(x)+.1), v3(-.5, .4*s, -.4), v3(x-1.7, (.5+.2*w)*s, keel(x)-.35-.2*w), v3(-1, .3*w, .1), 10), .26, .42, hexc(0x0f0c0a), v3(0, 1, .2))
	}
}

// summonHanged: withered remains hanging limp from p, one of seven peoples.
func summonHanged(m *Mesh, p V3, kind int, k, yaw, sway float64) {
	t := NewMesh()
	t.SetMat(MatSkin)
	rag, iron := hexc(0x3b3027), hexc(0x4a4642)
	skin := []RGB{hexc(0x655640), hexc(0x4c4e35), hexc(0x7b7364), hexc(0x5e4636), hexc(0x54585c), hexc(0x43323a), hexc(0x4c5038)}[kind]
	if kind == 6 { // a young dragon, curled
		c := saCurve(v3(0, 0, 0), v3(-.75, 0, -.35), v3(.12, 0, -1.02), v3(1, 0, .35), 22)
		rvTubeR(t, c, func(u float64) float64 { return .06*(1-u) + .012 + .03*math.Exp(-math.Pow((u-.4)/.16, 2)) }, 8, skin, true)
		t.Ellipsoid(v3(.03, 0, .0), v3(.12, 0, -.05), .07, 9, skin)
		t.Ellipsoid(v3(.12, 0, -.06), v3(.26, 0, -.14), .04, 8, skin.Scale(1.1))
		for i := 2; i < 21; i++ {
			d := c[i].Sub(c[i-1]).Norm()
			publicFin(t, c[i-1], c[i].Add(v3(-d.Z, 0, d.X).Mul(-.11)), c[i+1], .008, rag)
		}
		for _, s := range []float64{-1, 1} {
			t.Rod(v3(.0, .03*s, .02), v3(-.13, .07*s, .12), .018, .002, 5, hexc(0xb0a080))
			publicFin(t, v3(-.12, .05*s, -.25), v3(-.3, .3*s, -.8), v3(-.1, .05*s, -.45), .008, rag)
		}
	} else {
		w, h := 1., 1.
		switch kind {
		case 1: // horned brute
			w, h = 1.45, 1.1
		case 2: // elf
			w, h = .8, 1.1
		case 3: // dwarf
			w, h = 1.35, .7
		}
		t.Ellipsoid(v3(0, 0, -.16*h), v3(.02, 0, -.36*h), .088*w, 9, skin)
		t.Ellipsoid(v3(.01, 0, -.4*h), v3(0, 0, -.46*h), .075*w, 8, rag)
		t.Ellipsoid(v3(.07, 0, -.05), v3(.1, 0, -.1), .062, 9, skin.Scale(1.25)) // bowed head
		for i := 0; i < 3; i++ {                                                 // ribs showing
			t.Torus(v3(.012, 0, (-.2-.055*float64(i))*h), v3(0, 0, 1), .086*w, .01, 10, 4, hexc(0xa8987a))
		}
		for _, s := range []float64{-1, 1} {
			t.Rod(v3(0, .1*w*s, -.14*h), v3(.03, .125*w*s, -.34*h), .032*w, .024*w, 6, skin)
			t.Rod(v3(.03, .125*w*s, -.34*h), v3(.05, .1*w*s, -.54*h), .023*w, .016*w, 6, skin.Scale(.9))
			t.Rod(v3(0, .045*w*s, -.44*h), v3(.03, .055*w*s, -.68*h), .042*w, .03*w, 6, rag)
			t.Rod(v3(.03, .055*w*s, -.68*h), v3(-.01, .05*w*s, -.92*h), .028*w, .018*w, 6, skin.Scale(.85))
			t.Rod(v3(-.01, .05*w*s, -.92*h), v3(.05, .05*w*s, -1*h), .02*w, .012*w, 5, skin.Scale(.8))
			switch kind {
			case 1:
				t.Rod(v3(.08, .05*s, -.03), v3(.06, .17*s, .08), .024, .003, 5, hexc(0xb0a080))
			case 2: // long ears and torn wings
				t.Rod(v3(.06, .05*s, -.05), v3(-.03, .15*s, .0), .014, .002, 4, skin)
				publicFin(t, v3(-.07, .04*s, -.16), v3(-.2, .3*s, -.75), v3(-.08, .04*s, -.38), .006, hexc(0x9a968a))
			case 4: // machine: plates and a dead cable
				t.SetMat(MatMetal)
				t.BevelBox(Frame{v3(.03, .06*s, -.23), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, .07, .055, .1, .015, skin, skin.Scale(1.2))
				t.Rod(v3(-.05, .05*s, -.4), v3(-.12, .1*s, -.8), .012, .006, 4, iron)
				t.SetMat(MatSkin)
			case 5: // insect folk: scythe limbs
				t.Rod(v3(.02, .1*s, -.2), v3(.16, .2*s, -.36), .02, .014, 5, skin)
				t.Rod(v3(.16, .2*s, -.36), v3(.12, .16*s, -.62), .016, .001, 5, hexc(0xb0a080))
			}
		}
		switch kind {
		case 3:
			t.Ellipsoid(v3(.1, 0, -.12), v3(.09, 0, -.28), .05, 7, hexc(0x8a7a66))
		case 0, 1:
			publicFin(t, v3(-.09, -.08, -.14), v3(-.12, .02, -.8), v3(-.09, .09, -.14), .008, rag)
		}
	}
	cy, sy := math.Cos(yaw), math.Sin(yaw)
	t.Transform(func(q V3) V3 {
		q = q.Mul(k)
		return p.Add(v3(q.X*cy-q.Y*sy, q.X*sy+q.Y*cy-sway*.4*q.Z, q.Z))
	})
	m.Append(t)
}
