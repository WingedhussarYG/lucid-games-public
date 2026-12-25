package main

import "math"

// saCurve: n points along a cubic from p, leaving along d0 and arriving at q along d1.
func saCurve(p, d0, q, d1 V3, n int) []V3 {
	var o []V3
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		t2, t3 := t*t, t*t*t
		o = append(o, p.Mul(2*t3-3*t2+1).Add(d0.Mul(t3-2*t2+t)).Add(q.Mul(-2*t3+3*t2)).Add(d1.Mul(t3-t2)))
	}
	return o
}

// saVeil: a ribbon of dark energy along pts, opaque in the middle and fading out at both edges and ends.
func saVeil(m *Mesh, pts []V3, w, alpha float64, c RGB, up V3) {
	n := len(pts) - 1
	type row struct {
		p [3]V3
		a float64
	}
	var rs []row
	for i, p := range pts {
		d := pts[min(i+1, n)].Sub(pts[max(i-1, 0)]).Norm()
		s := d.Cross(up).Norm()
		t := float64(i) / float64(n)
		ww := w * (.35 + 1.1*math.Sin(math.Pi*math.Min(1, t*1.05)))
		rs = append(rs, row{[3]V3{p.Sub(s.Mul(ww)), p, p.Add(s.Mul(ww))}, alpha * math.Sin(math.Pi*math.Min(1, .12+.88*t))})
	}
	old := m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		a, b := rs[i], rs[i+1]
		for k := 0; k < 2; k++ {
			p := []V3{a.p[k], a.p[k+1], b.p[k+1], b.p[k]}
			va := []float64{0, a.a, b.a, 0}
			if k == 1 {
				va = []float64{a.a, 0, 0, b.a}
			}
			for f := 0; f < 2; f++ {
				if f == 1 {
					p = []V3{p[3], p[2], p[1], p[0]}
					va = []float64{va[3], va[2], va[1], va[0]}
				}
				m.cur.F = append(m.cur.F, Face{P: append([]V3{}, p...), C: c, Alpha: .98, VA: append([]float64{}, va...), Glow: true, M: MatFlat})
			}
		}
	}
	m.SetMat(old)
}

// writhe bends a tentacle into a travelling wave that grows towards its tip.
func writhe(p []V3, amp, ph float64) {
	n := float64(len(p) - 1)
	for i := range p {
		t := float64(i) / n
		k := amp * t * (.5 + t)
		p[i] = p[i].Add(v3(0, k*math.Sin(9*t-ph), k*math.Cos(8*t-ph*1.0+1)))
	}
}

// ---- 보이드: a half-ghostly black alien ----
// An eyeless cowl over a split maw, clusters of violet eyes, a mane of countless tentacles
// streaming back from the skull, a root-like tail, and black energy flowing out between them.
func summonVoid(m *Mesh, c *SFCtx) {
	skin, deep, ridge := hexc(0x1b1922), hexc(0x0b0a10), hexc(0x34303d)
	sheen, vio, ember := hexc(0x4a2a5e), hexc(0xb060ff), hexc(0xff7a48)
	ph := 2 * math.Pi * summonBeat(c)
	lurch := .12 * c.Atk
	m.Begin(1)
	m.SetMat(MatSkin)
	// skull: rings swept from the crown at the back over the brow to the muzzle
	type ring struct{ x, z, w, h float64 }
	sk := []ring{{-1.05, .6, .05, .05}, {-1, .6, .4, .4}, {-.78, .62, .58, .58}, {-.42, .6, .7, .68}, {0, .5, .72, .66}, {.38, .32, .6, .56}, {.68, .1, .42, .46}, {.9, -.1, .27, .34}, {1.04, -.28, .17, .22}, {1.1, -.36, .04, .06}}
	const K = 44
	pt := func(r ring, k int) V3 {
		a := 2 * math.Pi * float64(k) / K
		cy, sz := math.Cos(a), math.Sin(a)
		w := r.w * (1 - .16*math.Max(0, sz)) // the cowl narrows into a keel
		keel := 0.
		if d := math.Abs(math.Mod(a+2*math.Pi, 2*math.Pi) - math.Pi/2); d < .32 {
			keel = .1 * (1 - d/.32)
		}
		dent := 1 + .05*math.Sin(3*a+r.x*5) + .025*math.Sin(9*a+r.x*13)
		return v3(r.x+lurch, w*cy*dent, r.z+(r.h*sz)*dent+keel)
	}
	for i := 0; i+1 < len(sk); i++ {
		for q := 0; q < 5; q++ {
			l := func(t float64) ring {
				a, b := sk[i], sk[i+1]
				return ring{a.x + (b.x-a.x)*t, a.z + (b.z-a.z)*t, a.w + (b.w-a.w)*t, a.h + (b.h-a.h)*t}
			}
			a, b := l(float64(q)/5), l(float64(q+1)/5)
			for k := 0; k < K; k++ {
				col := skin.Mix(ridge, .3+.25*math.Sin(float64(i*5+q)*.55+math.Sin(float64(k)*.7)*2)+.05*saHash(i*97+q*31+k*7))
				if k >= K/2 {
					col = deep.Mix(skin, .5)
				}
				if d := k - K/4; d >= -1 && d <= 0 {
					col = ridge.Scale(1.15)
				}
				m.Face(col, pt(a, k), pt(a, k+1), pt(b, k+1), pt(b, k))
			}
		}
	}
	// tube: a tapering tentacle; a lobe (bulge) swells at t=at and shows a violet membrane.
	tube := func(p []V3, r0, bulge, at float64, n int, col, vein RGB) {
		i0 := len(m.cur.F)
		rvTubeR(m, p, func(t float64) float64 {
			r := r0 * (1 - .93*t)
			if bulge > 0 {
				r += bulge * math.Exp(-math.Pow((t-at)/.13, 2))
			}
			return r + .004
		}, n, col, true)
		for q := i0; q < len(m.cur.F); q++ {
			t := float64((q-i0)/n) / float64(len(p)-1)
			k := math.Exp(-math.Pow((t-at)/.17, 2)) * .85
			if bulge == 0 {
				k = .75 * t * t
			}
			if (q-i0)%n%3 == 0 { // darker sinews along the tentacle
				k *= .45
			}
			m.cur.F[q].C = col.Mix(vein, k)
		}
	}
	// brow folds
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 5; i++ {
			f := float64(i)
			p := saCurve(v3(.98-.05*f+lurch, .1*s, -.2+.1*f), v3(-.2, .5*s, .2), v3(-.35-.1*f+lurch, (.74+.03*f)*s, -.12+.1*f), v3(-.6, .1*s, .1), 9)
			rvTubeR(m, p, func(t float64) float64 { return .055 * (1.1 - .5*t) }, 7, ridge.Mix(sheen, .15*f), true)
		}
		// eyes: one great eye and a cluster of smaller ones on the front flank of the skull
		for i, e := range [][4]float64{{.62, .47, .2, .17}, {.8, .36, .06, .11}, {.44, .58, .1, .1}, {.6, .55, .0, .09}, {.42, .55, .38, .075}, {.76, .33, .3, .065}, {.92, .26, -.06, .06}} {
			o := v3(e[0]+lurch, e[1]*s, e[2])
			n := v3(.55, .7*s, .55).Norm()
			m.Sphere(o.X, o.Y, o.Z, e[3], 14, sheen)
			m.Torus(o.Add(n.Mul(e[3]*.35)), n, e[3]*.98, e[3]*.22, 14, 5, deep)
			g := NewMesh()
			g.Sphere(0, 0, 0, e[3]*.74, 14, vio.Scale(.7+.1*float64(i%3)+.3*c.Atk))
			for _, pp := range g.Parts {
				for _, f := range pp.F {
					var q []V3
					for _, x := range f.P {
						q = append(q, x.Add(o).Add(n.Mul(e[3]*.4)))
					}
					m.Glow(f.C, q...)
				}
			}
			m.GlowDot(hexc(0xf0d8ff), o.Add(n.Mul(e[3]*1.16)), e[3]*.3)
		}
		// split jaw: curved mandibles
		for i := 0; i < 6; i++ {
			f := float64(i)
			o := v3(.9-.17*f+lurch, (.16+.075*f)*s, -.36-.05*f)
			p := saCurve(o, v3(.7, .5*s, -.2), v3(1.62-.3*f+lurch+.08*c.Atk, (.05+.1*f+.12*c.Atk)*s, -.98-.09*math.Sin(f*1.7)), v3(-.25, -.5*s, -.5), 10)
			rvTubeR(m, p, func(t float64) float64 { return .1*(1-t) + .008 }, 8, ridge.Mix(sheen, .25), true)
		}
		// cheek roots hanging from the jaw
		for i := 0; i < 5; i++ {
			f := float64(i)
			w := .1 * math.Sin(ph+f*1.3)
			tube(saCurve(v3(.4-.22*f, .5*s, -.35), v3(0, .3*s, -.5), v3(.2-.42*f, (.62+.1*f+w)*s, -1.35-.24*saHash(i*3)), v3(-.2, .1*s+w, -.4), 10), .05, 0, 0, 6, deep.Mix(sheen, .3), sheen)
		}
	}
	// ember in the throat with sparks
	m.GlowDot(ember, v3(1.2+lurch, 0, -.42), .13+.1*c.Atk)
	m.GlowDot(hexc(0xffe0b0), v3(1.26+lurch, 0, -.41), .06+.05*c.Atk)
	for i := 0; i < 7; i++ {
		a := float64(i)*2.4 + ph
		o := v3(1.12+lurch, .1*math.Sin(a), -.42+.08*math.Cos(a))
		m.Rod(o, o.Add(v3(.1+.2*saHash(i), .16*math.Sin(a+float64(i)), .12*math.Cos(a-float64(i)))), .01, .003, 4, ember)
	}
	// throat and body: a narrowing trunk that breaks up into roots
	body := saCurve(v3(-.5, 0, .1), v3(-.4, 0, -1.4), v3(-1.5, .05*math.Sin(ph), -1.95), v3(-.9, 0, -.7), 16)
	rvTubeR(m, body, func(t float64) float64 { return .5 - .33*math.Pow(t, .7) }, 18, skin, true)
	for i := 1; i < 15; i += 2 { // ribs
		t := float64(i) / 16
		r := (.5 - .33*math.Pow(t, .7)) * 1.02
		d := body[i+1].Sub(body[i-1]).Norm()
		m.Torus(body[i], d, r*.95, .04, 18, 5, ridge.Mix(sheen, .3))
	}
	end := body[16]
	for i := 0; i < 16; i++ {
		a := 2 * math.Pi * float64(i) / 16
		k := .8 + .6*saHash(i*7)
		w := .22 * math.Sin(ph+float64(i)*.9)
		q := end.Add(v3(-1.25*k+.35*math.Cos(a), 1.05*math.Cos(a)*k+w, -.9*k+.7*math.Sin(a)))
		tube(saCurve(end.Add(v3(.05, .1*math.Cos(a), .1*math.Sin(a))), v3(-.7, .5*math.Cos(a), .5*math.Sin(a)-.4), q, v3(-.6, .5*w, -.5), 12), .085, 0, 0, 6, deep.Mix(sheen, .2+.3*saHash(i)), sheen)
	}
	// the great mane: thick lobed tentacles streaming back from the crown
	for i := 0; i < 14; i++ {
		a := math.Pi * (-.18 + 1.36*float64(i)/13)
		cy, sz := math.Cos(a), math.Sin(a)
		k := .85 + .35*saHash(i*5+2)
		w := math.Sin(ph + float64(i)*1.7)
		o := v3(-.45, .6*cy, .5+.55*sz)
		q := v3(-3.5*k, 2.1*cy*k+.24*w, .55+1.75*sz*k+.22*math.Cos(ph+float64(i)*2.3))
		p := saCurve(o, v3(-.7, 1.5*cy, 1.5*sz+.3), q, v3(-1.5, .7*w, -.5*w-.4), 26)
		writhe(p, .2, ph+float64(i)*1.9)
		b := 0.
		if i%2 == 0 {
			b = .085 + .04*saHash(i)
		}
		tube(p, .15, b, .56+.16*saHash(i*3), 9, skin.Mix(ridge, .35), sheen)
	}
	// between them, countless thin ones
	for i := 0; i < 72; i++ {
		a := math.Pi * (-.42 + 1.84*saHash(i*3+1))
		cy, sz := math.Cos(a), math.Sin(a)
		k := .55 + .75*saHash(i*3+2)
		w := math.Sin(ph + float64(i)*2.1)
		u := .35 + .3*saHash(i*3+4)
		o := v3(-.62-.25*saHash(i), u*cy, .45+u*sz)
		q := v3(-3*k-.3, 1.75*cy*k+.3*w, .3+1.45*sz*k+.28*math.Cos(ph*1+float64(i)))
		p := saCurve(o, v3(-1.2, 1.1*cy, 1.1*sz), q, v3(-1.1, 1.3*w, 1.1*math.Cos(ph+float64(i)*1.4)), 26)
		writhe(p, .24, ph+float64(i)*2.7)
		tube(p, .042+.03*saHash(i*7), 0, 0, 5, deep.Mix(sheen, .15+.35*saHash(i*11)), sheen)
	}
	// black energy pouring out between the tentacles, edged with violet
	for i := 0; i < 18; i++ {
		a := math.Pi * (-.4 + 1.8*float64(i)/17)
		cy, sz := math.Cos(a), math.Sin(a)
		k := .7 + .55*saHash(i*19)
		w := math.Sin(ph + float64(i)*1.1)
		p := saCurve(v3(-.6, .45*cy, .4+.45*sz), v3(-1.6, 1.3*cy, 1.3*sz), v3(-3.6*k, 1.55*cy*k+.35*w, .35+1.3*sz*k+.3*w), v3(-1.6, 1.4*w, .9*math.Cos(ph+float64(i))), 9)
		up := v3(0, -sz, cy)
		saVeil(m, p, .46+.3*saHash(i*23), .9, hexc(0x050308), up)
		if i%2 == 0 {
			saVeil(m, p, .62+.28*saHash(i*29), .42, hexc(0x5a1f96), v3(.3, cy, sz))
		}
		if i%3 == 0 {
			saVeil(m, p, .07, .85, hexc(0x9a50ff), up)
		}
	}
	for i := 0; i < 9; i++ { // and falling from the body like a torn shroud
		a := 2 * math.Pi * float64(i) / 9
		w := math.Sin(ph + float64(i)*1.9)
		p := saCurve(v3(-.6, .35*math.Cos(a), -.5), v3(-.3, .7*math.Cos(a), -1), v3(-1.9-.9*saHash(i), 1.1*math.Cos(a)+.25*w, -2.3-.8*saHash(i*5)), v3(-1.1, .8*w, -.8), 8)
		saVeil(m, p, .4, .72, hexc(0x050308), v3(.2, -math.Sin(a), math.Cos(a)))
		if i%3 == 0 {
			saVeil(m, p, .55, .26, hexc(0x5a1f96), v3(.8, math.Cos(a), 0))
		}
	}
	m.Begin(1)
}

// ---- 벨라토르: the Krasian artificial world ----
// A planet-sized machine: hexagon-plated shell in white ceramic and dark steel, split by a glowing
// meridian canyon, two gyroscopic belts with docks, and a six-petal iris gun on the forward face.
func summonPlanet(m *Mesh, c *SFCtx) {
	white, steel, dark := hexc(0xaab2ba), hexc(0x59626d), hexc(0x1d2229)
	glow, amber, copper := hexc(0x7cc6ff), hexc(0xffd890), hexc(0xc9a850)
	red := hexc(0xa01c26)
	pc := c.PC
	const R = 3.2
	m.Begin(1)
	el := .42
	d := v3(math.Cos(el), 0, math.Sin(el))
	iris := .42 // angular radius of the gun mouth
	// shell cells: the Voronoi cells of evenly spread points, so the plates close without gaps
	basis := func(n V3) (V3, V3) {
		e := v3(0, 0, 1).Cross(n)
		if e.Len() < 1e-6 {
			e = v3(1, 0, 0)
		}
		e = e.Norm()
		return e, n.Cross(e).Norm()
	}
	const N = 460
	ga := math.Pi * (3 - math.Sqrt(5))
	var ns [N]V3
	for i := range ns {
		z := 1 - 2*(float64(i)+.5)/N
		r := math.Sqrt(1 - z*z)
		ns[i] = v3(r*math.Cos(ga*float64(i)), r*math.Sin(ga*float64(i)), z)
	}
	for i, n := range ns {
		if n.Dot(d) > math.Cos(iris-.02) {
			continue
		}
		e, f := basis(n)
		cell := [][2]float64{{-.2, -.2}, {.2, -.2}, {.2, .2}, {-.2, .2}}
		for j, o := range ns {
			if j == i || o.Dot(n) < .92 {
				continue
			}
			bx, by := o.Dot(e)/2, o.Dot(f)/2
			q := bx*bx + by*by
			var nc [][2]float64
			for k := range cell {
				u, v := cell[k], cell[(k+1)%len(cell)]
				du, dv := q-u[0]*bx-u[1]*by, q-v[0]*bx-v[1]*by
				if du >= 0 {
					nc = append(nc, u)
				}
				if du*dv < 0 {
					t := du / (du - dv)
					nc = append(nc, [2]float64{u[0] + (v[0]-u[0])*t, u[1] + (v[1]-u[1])*t})
				}
			}
			cell = nc
		}
		poly := func(r, k float64) []V3 {
			var o []V3
			for _, c := range cell {
				o = append(o, n.Add(e.Mul(c[0]*k)).Add(f.Mul(c[1]*k)).Mul(r))
			}
			return o
		}
		m.SetMat(MatFlat)
		m.Face(dark, poly(R*.955, 1.04)...)
		// the meridian canyon and the belt seat stay open
		if math.Abs(n.Y) < .07 && n.X < .2 || math.Abs(n.Z+.12*n.X) < .06 {
			continue
		}
		h := saHash(i * 7)
		hh := R * (.985 + .014*h)
		col := white.Scale(.8 + .22*h)
		m.SetMat(MatPanel)
		// broad districts like seas and continents, a crimson belt of armour above the equator
		zone := math.Sin(2.3*n.X+1.1) + math.Sin(2.9*n.Y-.6*n.Z) + math.Sin(3.1*n.Z+1.7*n.X+2)
		switch {
		case n.Z+.12*n.X > .3 && n.Z+.12*n.X < .42 || n.Z+.12*n.X < -.62 && n.Z+.12*n.X > -.72:
			col = red.Scale(.8 + .3*h)
		case zone > .75:
			col = steel.Scale(.8 + .35*h)
		case i%31 == 4:
			col = copper.Scale(.9)
		}
		m.Face(col.Scale(.92), poly(hh, .95)...)
		m.Face(col, poly(hh*1.004, .74)...)
		top, bot := poly(hh, .95), poly(R*.95, .97)
		for k := range top {
			j := (k + 1) % len(top)
			m.Face(col.Scale(.6), bot[k], bot[j], top[j], top[k])
		}
		switch {
		case i%5 == 0: // windows
			for q := 0; q < 3; q++ {
				o := n.Mul(hh*1.004 + .006).Add(e.Mul(-.1 + .1*float64(q))).Add(f.Mul(.05 * float64(q%2)))
				m.Glow(ternRGB(q == 1, amber, glow), o.Add(e.Mul(-.03)).Add(f.Mul(-.01)), o.Add(e.Mul(.03)).Add(f.Mul(-.01)), o.Add(e.Mul(.03)).Add(f.Mul(.01)), o.Add(e.Mul(-.03)).Add(f.Mul(.01)))
			}
		case i%5 == 2: // city block
			for q := 0; q < 3; q++ {
				a := 2.1*float64(q) + h*5
				b := .035 + .04*saHash(i+q)
				o := n.Mul(hh + b*.6).Add(e.Mul(.1 * math.Cos(a))).Add(f.Mul(.1 * math.Sin(a)))
				m.BevelBox(Frame{o, e, f, n}, .035, .025, b, .008, steel, white)
			}
		case i%17 == 3: // comm mast
			o := n.Mul(hh)
			m.Rod(o, o.Add(n.Mul(.16)), .014, .005, 5, steel)
			m.GlowDot(glow, o.Add(n.Mul(.17)), .02)
		case i%9 == 1: // recessed vent ring
			m.Torus(n.Mul(hh*1.004+.004), n, .1, .018, 12, 4, dark)
		}
	}
	// meridian canyon: glowing seams between bulkheads
	m.SetMat(MatMetal)
	for i := 0; i < 60; i++ {
		a := math.Pi/2 - .15 + (math.Pi+.3)*float64(i)/60
		a1 := math.Pi/2 - .15 + (math.Pi+.3)*float64(i+1)/60
		p, q := v3(math.Cos(a), 0, math.Sin(a)), v3(math.Cos(a1), 0, math.Sin(a1))
		for _, s := range []float64{-1, 1} {
			y := v3(0, .06*s, 0)
			y2 := v3(0, .1*s, 0)
			g := []V3{p.Mul(R * .962).Add(y), q.Mul(R * .962).Add(y), q.Mul(R * .962).Add(y2), p.Mul(R * .962).Add(y2)}
			m.Glow(glow.Scale(.75+.25*math.Sin(float64(i)*.6+float64(c.Frame))), g...)
			m.Glow(glow.Scale(.75+.25*math.Sin(float64(i)*.6+float64(c.Frame))), g[3], g[2], g[1], g[0])
			m.Rod(p.Mul(R*.99).Add(v3(0, .2*s, 0)), q.Mul(R*.99).Add(v3(0, .2*s, 0)), .035, .035, 6, copper)
		}
		if i%3 == 0 {
			m.Rod(p.Mul(R*.985).Add(v3(0, -.2, 0)), p.Mul(R*.985).Add(v3(0, .2, 0)), .04, .04, 6, steel)
		}
	}
	// belts: one tilted equatorial dock ring standing off the shell, one narrower crossing it
	belt := func(ax V3, r, w, th float64, n int, phase float64, col RGB) {
		u, v := basis(ax)
		for i := 0; i < n; i++ {
			a0, a1 := 2*math.Pi*(float64(i)+phase)/float64(n), 2*math.Pi*(float64(i)+phase+.94)/float64(n)
			dir0, dir1 := u.Mul(math.Cos(a0)).Add(v.Mul(math.Sin(a0))), u.Mul(math.Cos(a1)).Add(v.Mul(math.Sin(a1)))
			am := (a0 + a1) / 2
			dm := u.Mul(math.Cos(am)).Add(v.Mul(math.Sin(am)))
			if dm.Dot(d) > math.Cos(iris+.13) {
				continue
			}
			cc := col.Scale(.9 + .15*saHash(i*5))
			if i%8 == 3 {
				cc = pc
			}
			m.SetMat(MatPanel)
			saSlab(m, dir0.Mul(r), dir1.Mul(r), dm, w, th, w, th, cc.Scale(.8), cc)
			o := dm.Mul(r + th*1.02)
			t := ax.Cross(dm).Norm()
			for _, s := range []float64{-1, 1} { // running lights on both rims
				q := o.Add(ax.Mul(s * w * .42))
				m.Glow(ternRGB(i%4 == 0, amber, glow), q.Sub(t.Mul(.05)).Sub(ax.Mul(.012)), q.Add(t.Mul(.05)).Sub(ax.Mul(.012)), q.Add(t.Mul(.05)).Add(ax.Mul(.012)), q.Sub(t.Mul(.05)).Add(ax.Mul(.012)))
			}
			if i%4 == 0 { // pylon down to the shell
				m.SetMat(MatMetal)
				m.Rod(dm.Mul(R*.95), dm.Mul(r), .05, .05, 6, steel)
			}
			if i%6 == 2 { // docks
				m.SetMat(MatMetal)
				m.BevelBox(Frame{dm.Mul(r + th + .03), t, ax, dm}, .1, w*.5, .04, .02, steel, white)
				m.GlowDot(amber, dm.Mul(r+th+.075), .03)
			}
		}
	}
	ax1 := v3(.12, 0, 1).Norm()
	belt(ax1, R*1.02, .15, .05, 64, 0, white)
	// iris gun
	m.SetMat(MatMetal)
	rim := R * math.Sin(iris)
	base := d.Mul(R * math.Cos(iris))
	m.LatheAxis(base.Sub(d.Mul(.14)), d, .24, [][2]float64{{0, rim * 1.17}, {.6, rim * 1.17}, {1, rim * 1.08}, {1, rim * .98}, {.3, rim * .94}}, 48, steel, false)
	m.LatheAxis(base.Add(d.Mul(.14)), d.Mul(-1), .95, [][2]float64{{0, rim * .97}, {.3, rim * .9}, {.62, rim * .66}, {.9, rim * .36}, {1, .01}}, 48, dark, false)
	e, f := basis(d)
	at := func(a, r, h float64) V3 {
		return base.Add(e.Mul(r * math.Cos(a))).Add(f.Mul(r * math.Sin(a))).Add(d.Mul(h))
	}
	open := .1 * c.Atk
	for k := 0; k < 6; k++ {
		a := math.Pi / 3 * float64(k)
		in, out := .47+open, 1.
		p0, p1, p2, p3 := at(a-.44, rim*out, .13), at(a+.44, rim*out, .13), at(a+.62, rim*in, -.16), at(a+.02, rim*in, -.16)
		m.SetMat(MatPanel)
		m.Face(white.Scale(.95), p0, p1, p2, p3)
		m.Face(steel, p3, p2, p1, p0)
		m.SetMat(MatMetal)
		m.Rod(p1, p2, .035, .025, 6, copper)
		m.Rod(p0, p3, .02, .02, 5, dark)
		m.Rod(p3, p2, .022, .022, 5, glow)
		g0, g1 := at(a+.12, rim*.9, .1), at(a+.28, rim*.62, -.05)
		m.Rod(g0, g1, .02, .02, 5, glow)
		o := at(a+math.Pi/6, rim*1.12, .17) // focusing prongs
		m.Rod(o, at(a+math.Pi/6, rim*.97, .4), .08, .03, 6, copper)
		m.GlowDot(glow, at(a+math.Pi/6, rim*.96, .42), .05+.06*c.Atk)
	}
	disc := func(r, h float64, col RGB) {
		var o []V3
		for k := 0; k < 28; k++ {
			o = append(o, at(2*math.Pi*float64(k)/28, r, h))
		}
		m.Glow(col, o...)
	}
	for q := 0; q < 6; q++ { // the core lens, white hot in the middle
		disc(rim*(.5-.08*float64(q))*(1+.25*c.Atk), -.52+.012*float64(q), hexc(0x1f5fae).Mix(glow, math.Min(1, .3*float64(q))).Mix(hexc(0xffffff), math.Max(0, .3*float64(q-2))))
	}
	for k := 0; k < 12; k++ { // conduits running from the lens to the petals
		a := math.Pi / 6 * float64(k)
		m.Rod(at(a, rim*.55, -.5), at(a, rim*.86, -.12), .022, .022, 5, ternRGB(k%2 == 0, glow, copper))
	}
	for i := 0; i < 36; i++ {
		a := 2 * math.Pi * float64(i) / 36
		m.BevelBox(Frame{at(a, rim*1.13, .13), e.Mul(-math.Sin(a)).Add(f.Mul(math.Cos(a))), e.Mul(math.Cos(a)).Add(f.Mul(math.Sin(a))), d}, .045, .05, .04, .01, ternRGB(i%6 == 0, pc, steel), white)
	}
	// polar spires
	for _, s := range []float64{-1, 1} {
		z := v3(0, 0, s)
		m.LatheAxis(z.Mul(R*.95), z, .3, [][2]float64{{0, .5}, {.5, .46}, {.55, .3}, {1, .24}}, 18, steel, true)
		m.Rod(z.Mul(R*1.03), z.Mul(R*1.16), .08, .015, 8, copper)
		m.GlowDot(glow, z.Mul(R*1.165), .04)
	}
	// a down of short electronic aerials on the shell plates: sockets, whips, yagi arms, small dishes
	m.SetMat(MatMetal)
	// a plate-thin blade or a four-sided pin is enough at this size, and there are over a thousand
	pin := func(a, b V3, r float64, col RGB) {
		n := b.Sub(a).Norm()
		x, y := basis(n)
		p := [3]V3{x.Mul(r), x.Mul(-.5 * r).Add(y.Mul(.87 * r)), x.Mul(-.5 * r).Sub(y.Mul(.87 * r))}
		for k := range p {
			q := p[(k+1)%3]
			m.Face(col, a.Add(p[k]), a.Add(q), b.Add(q.Mul(.6)), b.Add(p[k].Mul(.6)))
		}
	}
	for i, n := range ns {
		if n.Dot(d) > math.Cos(iris+.1) || math.Abs(n.Y) < .09 && n.X < .2 || math.Abs(n.Z+.12*n.X) < .1 || i%7 == 5 {
			continue
		}
		e, f := basis(n)
		h := saHash(i*13 + 5)
		for q := 0; q < 2+i%3; q++ {
			a := h*6.3 + 2.4*float64(q)
			hq := saHash(i*5 + q*11)
			b := e.Mul(math.Cos(a)).Add(f.Mul(math.Sin(a)))
			o := n.Add(b.Mul(.035 + .05*hq)).Norm().Mul(R * .99)
			l := .13 + .17*hq
			tip := o.Add(n.Mul(l))
			pin(o, o.Add(n.Mul(.045)), .03, dark)
			pin(o, tip, .0125, ternRGB(q%3 == 1, copper, white))
			switch (i + q) % 4 {
			case 0: // yagi arms, shorter towards the tip
				for k := 0; k < 3; k++ {
					w := .058 - .013*float64(k)
					x := o.Add(n.Mul(l * (.5 + .2*float64(k))))
					pin(x.Sub(b.Mul(w)), x.Add(b.Mul(w)), .0075, steel)
				}
			case 1: // status light
				m.GlowDot(ternRGB(i%5 == 0, hexc(0xff5a4a), glow), tip, .02)
			case 2: // small dish looking away from the plate
				ax := n.Add(b.Mul(.7)).Norm()
				if i%3 == 0 {
					m.LatheAxis(tip, ax, .05, [][2]float64{{0, .012}, {1, .078}, {.3, .01}}, 8, white, false)
					pin(tip, tip.Add(ax.Mul(.075)), .006, copper)
				}
			}
		}
	}
	// the outer ring: a circular station standing off the equator, piped to the dock belt
	const ringR, beltR = R * 1.3, R * 1.02
	u, v := basis(ax1)
	at2 := func(a, r, z float64) V3 {
		return u.Mul(r * math.Cos(a)).Add(v.Mul(r * math.Sin(a))).Add(ax1.Mul(z))
	}
	const mods = 72
	for i := 0; i < mods; i++ {
		a0, a1 := 2*math.Pi*float64(i)/mods, 2*math.Pi*(float64(i)+.93)/mods
		am := (a0 + a1) / 2
		out := at2(am, 1, 0)
		side := ax1.Cross(out).Norm()
		w, th := .13, .085
		cc := white.Scale(.82 + .2*saHash(i*3+1))
		switch {
		case i%12 == 6: // habitat hubs
			w, th, cc = .2, .14, steel.Scale(1.1)
		case i%12 == 0: // collars where the pipes arrive
			w, th, cc = .19, .13, copper.Scale(.95)
		case i%9 == 4:
			cc = pc
		}
		m.SetMat(MatPanel)
		saSlab(m, at2(a0, ringR, 0), at2(a1, ringR, 0), out, w, th, w, th, cc.Scale(.8), cc)
		for _, z := range []float64{-1, 1} { // windows on the outer wall and a lit seam above
			o := at2(am, ringR+th*1.03, z*w*.38)
			lit := ternRGB((i+int(z))%5 == 0, amber, glow)
			m.Glow(lit, o.Sub(side.Mul(.075)).Sub(ax1.Mul(.014)), o.Add(side.Mul(.075)).Sub(ax1.Mul(.014)), o.Add(side.Mul(.075)).Add(ax1.Mul(.014)), o.Sub(side.Mul(.075)).Add(ax1.Mul(.014)))
			m.SetMat(MatMetal) // supply lines running round the station
			m.Rod(at2(a0, ringR, z*(.17+.0)), at2(2*math.Pi*float64(i+1)/mods, ringR, z*.17), .022, .022, 5, ternRGB(z > 0, copper, steel))
		}
		m.SetMat(MatMetal)
		switch i % 12 {
		case 6: // dome, mast and docking arm
			o := at2(am, ringR, .2)
			m.LatheAxis(o, ax1, .11, [][2]float64{{0, .11}, {.5, .095}, {.85, .055}, {1, .01}}, 12, glow.Mix(white, .5), true)
			m.Rod(o, o.Add(ax1.Mul(.3)), .012, .004, 5, steel)
			g := at2(am, ringR+th, 0)
			m.Rod(g, g.Add(out.Mul(.2)), .04, .03, 7, steel)
			m.BevelBox(Frame{g.Add(out.Mul(.22)), side, ax1, out}, .1, .05, .03, .012, steel, white)
			m.GlowDot(amber, g.Add(out.Mul(.26)), .026)
		case 3, 9: // tanks and coolers
			for _, z := range []float64{-1, 1} {
				o := at2(am, ringR, z*.19)
				m.Rod(o.Sub(side.Mul(.1)), o.Add(side.Mul(.1)), .05, .05, 8, ternRGB(z > 0, white, copper))
			}
		}
	}
	for k := 0; k < 12; k++ { // pipes: a trunk line with flanges and two thinner ones beside it
		a := 2 * math.Pi * (float64(k) + .04) / 12
		if at2(a, 1, 0).Dot(d) > math.Cos(iris+.05) {
			continue
		}
		side := ax1.Cross(at2(a, 1, 0)).Norm()
		p, q := at2(a, beltR*.97, 0), at2(a, ringR-.05, 0)
		m.Rod(p, q, .06, .06, 9, steel)
		for t := 0; t < 4; t++ {
			x := saLerp(p, q, .1+.27*float64(t))
			m.Rod(x, x.Add(q.Sub(p).Norm().Mul(.035)), .088, .088, 9, copper)
		}
		for _, s := range []float64{-1, 1} {
			o := side.Mul(.115 * s)
			m.Rod(p.Add(o), q.Add(o), .024, .024, 6, ternRGB(s > 0, white, copper))
			m.Rod(at2(a, beltR, .1*s), at2(a, ringR, .13*s), .018, .018, 5, steel) // braces
			m.GlowDot(glow, saLerp(p, q, .5).Add(o).Add(ax1.Mul(.03)), .02)
		}
	}
	m.Begin(1)
}

// summonPlanetSpan: from pole spire to pole spire, in model units. The outer ring reaches further.
const summonPlanetSpan = 2 * (3.2*1.165 + .04)
