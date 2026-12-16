package main

import "math"

// phOn is true while a sample unit is being built, so shared helpers
// (dinosaurs, riders) switch to their high-detail versions.
var phOn bool

type phHead int

const (
	phHeadHorse phHead = iota
	phHeadLion
	phHeadEagle
	phHeadWolf
	phHeadBear
)

type phBeastSpec struct {
	L, legH, girth                   float64
	head                             phHead
	mane, hooves                     bool
	tail                             int // 0 hair, 1 tuft, 2 scorpion, 3 feather fan
	wings                            int // 0 none, 1 feather, 2 bat
	skin, belly, hair, horn, barding RGB
	plate                            bool
	extra                            bool // fighting beast: spikes, harness, plates
}

// phQuad builds a quadruped facing +X with feet on z=0 and returns the saddle point.
func phQuad(m *Mesh, c *SFCtx, b phBeastSpec) V3 {
	L, H, G := b.L, b.legH, b.girth
	w := c.Walk
	m.dtBegin(1, DtOrganic)
	back := H + G*.9
	body := dtLoft(m, []V3{v3(-.48*L, 0, back-.02), v3(-.05*L, 0, back-.06*G), v3(.42*L, 0, back+.02)}, V3{0, 0, 1}, []DtK{
		{T: 0, W: G * .55, F: G * .35, B: G * .5},
		{T: .12, W: G * .78, F: G * .6, B: G * .8},
		{T: .5, W: G * .82, F: G * .55, B: G * .95},
		{T: .85, W: G * .8, F: G * .65, B: G * .95},
		{T: 1, W: G * .5, F: G * .5, B: G * .6}}, 18, 12, b.skin)
	_ = body
	// neck and head
	var neckTop V3
	var hd V3
	switch b.head {
	case phHeadHorse:
		neckTop = v3(.62*L, 0, back+.42*L)
		phSegK(m, []V3{v3(.36*L, 0, back+.02), v3(.5*L, 0, back+.22*L), neckTop}, []float64{G * .55, G * .42, G * .3}, b.skin)
		hd = neckTop.Add(v3(.02*L, 0, -.02*L))
		dtLoft(m, []V3{hd.Add(v3(-.03*L, 0, .02*L)), hd.Add(v3(.1*L, 0, -.07*L)), hd.Add(v3(.21*L, 0, -.15*L))}, V3{0, 0, 1}, []DtK{
			{T: 0, W: G * .26, F: G * .3, B: G * .28}, {T: .5, W: G * .2, F: G * .2, B: G * .24}, {T: 1, W: G * .15, F: G * .12, B: G * .16}}, 14, 8, b.skin)
		for _, s := range []float64{-1, 1} {
			m.Cone(hd.X-.02*L, hd.Y+G*.12*s, hd.Z+G*.2, .07*L, .025*L, 6, b.skin)
			dtBlobAt(m, hd.Add(v3(.05*L, G*.21*s, -.01*L)), .012*L, .008*L, .012*L, 6, hexc(0x161210))
		}
		if b.mane {
			for k := 0; k < 10; k++ {
				t := float64(k) / 9
				p := lerp3(v3(.36*L, 0, back+.08), neckTop.Add(v3(-.03*L, 0, .05*L)), t)
				publicFin(m, p, p.Add(v3(-.09*L, 0, .04*L)), p.Add(v3(-.03*L, 0, -.05*L)), .01, b.hair)
			}
		}
	case phHeadLion, phHeadEagle, phHeadWolf, phHeadBear:
		neckTop = v3(.6*L, 0, back+.18*L)
		phSegK(m, []V3{v3(.38*L, 0, back), neckTop}, []float64{G * .6, G * .45}, b.skin)
		hd = neckTop.Add(v3(.06*L, 0, .02*L))
		hr := G * .42
		switch b.head {
		case phHeadEagle:
			dtBlobAt(m, hd, hr*.95, hr*.8, hr*.85, 14, b.hair)
			bk := hd.Add(v3(hr*.8, 0, -hr*.05))
			dtRodK(m, []V3{bk, bk.Add(v3(hr*.5, 0, -hr*.05)), bk.Add(v3(hr*.75, 0, -hr*.45))}, [][2]float64{{0, hr * .32}, {.6, hr * .18}, {1, .002}}, 10, 7, b.horn)
			for _, s := range []float64{-1, 1} {
				dtBlobAt(m, hd.Add(v3(hr*.55, hr*.55*s, hr*.25)), hr*.12, hr*.08, hr*.12, 6, hexc(0xe0a020))
			}
			for k := 0; k < 8; k++ {
				a := float64(k)/7*2 - 1
				p := hd.Add(v3(-hr*.6, a*hr*.5, hr*.3))
				publicFin(m, p, p.Add(v3(-hr*.9, a*hr*.5, hr*.2)), p.Add(v3(-hr*.3, 0, -hr*.4)), .006, b.hair.Scale(.9))
			}
		default:
			dtLoft(m, []V3{hd.Add(v3(-hr*.6, 0, 0)), hd.Add(v3(hr*.4, 0, -hr*.05)), hd.Add(v3(hr*1.3, 0, -hr*.25))}, V3{0, 0, 1}, []DtK{
				{T: 0, W: hr * .8, F: hr * .8, B: hr * .8}, {T: .5, W: hr * .78, F: hr * .7, B: hr * .75}, {T: 1, W: hr * .35, F: hr * .3, B: hr * .35}}, 14, 8, b.skin)
			for _, s := range []float64{-1, 1} {
				m.Cone(hd.X-hr*.2, hd.Y+hr*.5*s, hd.Z+hr*.6, hr*.5, hr*.25, 6, b.skin)
				dtBlobAt(m, hd.Add(v3(hr*.6, hr*.42*s, hr*.25)), hr*.1, hr*.07, hr*.1, 6, hexc(0xe0b020))
				m.Cone(hd.X+hr*1.15, hd.Y+hr*.16*s, hd.Z-hr*.45, -hr*.25, hr*.05, 5, hexc(0xf0ead8))
			}
			if b.head == phHeadLion {
				for k := 0; k < 18; k++ {
					a := float64(k) / 18 * 2 * math.Pi
					p := hd.Add(v3(-hr*.25, math.Cos(a)*hr*.75, math.Sin(a)*hr*.75))
					publicFin(m, p, p.Add(v3(-hr*.5, math.Cos(a)*hr*.6, math.Sin(a)*hr*.6)), p.Add(v3(-hr*.1, math.Cos(a+.4)*hr*.3, math.Sin(a+.4)*hr*.3)), .01, b.hair)
				}
			}
		}
	}
	// legs
	for i, x := range []float64{.3 * L, -.34 * L} {
		front := i == 0
		for j, s := range []float64{1, -1} {
			ph := w * s
			if j == 1 {
				ph = -ph
			}
			if !front {
				ph = -ph
			}
			top := v3(x, s*G*.48, back-G*.25)
			var knee, ank V3
			if front {
				knee = v3(x+.02*L+.08*L*ph, s*G*.5, H*.5)
				ank = v3(x+.01*L+.14*L*ph, s*G*.5, H*.1)
			} else {
				knee = v3(x+.1*L+.05*L*ph, s*G*.5, H*.62)
				ank = v3(x-.04*L+.12*L*ph, s*G*.5, H*.18)
			}
			r0 := G * .34
			if !front {
				r0 = G * .42
			}
			phSeg(m, top, knee, r0, r0*.85, G*.17, 1.2, b.skin)
			phBall(m, knee, G*.16, b.skin)
			foot := ank.Add(v3(.03*L, 0, -H*.1+.001))
			phSeg(m, knee, ank, G*.15, G*.13, G*.11, 1, b.skin)
			if b.hooves {
				m.Lathe(foot.X, foot.Y, 0, H*.1, [][2]float64{{0, G * .16}, {1, G * .12}}, 12, hexc(0x2a2420), true)
				phSeg(m, ank, foot.Add(v3(0, 0, H*.1)), G*.11, G*.12, G*.12, 1, b.hair.Mix(b.skin, .5))
			} else {
				dtBlobAt(m, foot.Add(v3(G*.08, 0, G*.06)), G*.2, G*.16, G*.08, 10, b.skin)
				for k := -1; k <= 1; k++ {
					tp := foot.Add(v3(G*.26, float64(k)*G*.08, G*.03))
					m.Rod(tp, tp.Add(v3(G*.08, 0, -G*.04)), G*.03, .002, 5, b.horn)
				}
			}
		}
	}
	// tail
	tb := v3(-.48*L, 0, back)
	switch b.tail {
	case 0:
		dtRodK(m, []V3{tb, tb.Add(v3(-.12*L, 0, -.08*L)), tb.Add(v3(-.18*L, 0, -.35*L)), tb.Add(v3(-.16*L, 0, -.55*L))}, [][2]float64{{0, G * .16}, {.4, G * .2}, {1, G * .06}}, 10, 10, b.hair)
	case 1, 2:
		pts := []V3{tb, tb.Add(v3(-.25*L, 0, .05*L)), tb.Add(v3(-.45*L, 0, -.05*L)), tb.Add(v3(-.55*L, 0, .1*L))}
		if b.tail == 2 {
			pts = []V3{tb, tb.Add(v3(-.2*L, 0, .2*L)), tb.Add(v3(-.2*L, 0, .5*L)), tb.Add(v3(.05*L, 0, .72*L))}
		}
		dtRodK(m, pts, [][2]float64{{0, G * .14}, {1, G * .05}}, 10, 12, b.skin)
		end := pts[3]
		if b.tail == 1 {
			dtBlobAt(m, end, G*.12, G*.1, G*.1, 8, b.hair)
		} else {
			for k := 0; k < 5; k++ {
				p := lerp3(pts[1], pts[3], float64(k)/4)
				dtBlobAt(m, p, G*.13, G*.13, G*.1, 8, b.horn)
			}
			m.Rod(end, end.Add(v3(.12*L, 0, -.05*L)), G*.06, .002, 8, hexc(0x201818))
		}
	case 3:
		for k := 0; k < 7; k++ {
			a := (float64(k)/6 - .5) * 1.2
			publicFin(m, tb, tb.Add(v3(-.35*L, math.Sin(a)*.2*L, -.05*L)), tb.Add(v3(-.3*L, math.Sin(a)*.2*L+.03*L, .02*L)), .008, b.hair.Scale(.9+.1*float64(k%2)))
		}
	}
	saddle := v3(-.02*L, 0, back+G*.55)
	if b.wings > 0 {
		for _, s := range []float64{-1, 1} {
			phWing(m, v3(.12*L, s*G*.55, back+G*.4), s, .9*L, b.wings == 2, b.hair, b.skin, c.Walk)
		}
	}
	// tack: saddle blanket and saddle
	m.dtBegin(2, DtArmor)
	dtShell(m, body, .3, .62, DtFront-1.6, DtFront+1.6, 3, 12, 0, .012, .4, b.barding, b.barding.Scale(.8))
	if b.plate {
		dtShell(m, body, .72, 1, DtFront-1.9, DtFront+1.9, 4, 14, .01, .015, .3, hexc(0xb8bcc4), b.barding)
		dtShell(m, body, 0, .28, DtFront-1.9, DtFront+1.9, 4, 14, .01, .015, .3, hexc(0xb8bcc4), b.barding)
	}
	dtBlobAt(m, saddle.Add(v3(0, 0, -G*.05)), G*.5, G*.45, G*.12, 12, hexc(0x5a3a22))
	phTack(m, body, b, saddle)
	if !b.hooves {
		phFurCoat(m, c, body, b)
	}
	if b.extra {
		phBeastExtra(m, c, b, body, back)
	}
	return saddle
}

// phTack: saddle horn, stirrups, girth strap, bags and bridle studs.
func phTack(m *Mesh, body *DtSurf, b phBeastSpec, saddle V3) {
	G := b.girth
	m.dtBegin(2, DtArmor)
	leather := hexc(0x5a3a22)
	m.Rod(saddle.Add(v3(G*.4, 0, 0)), saddle.Add(v3(G*.45, 0, G*.2)), G*.05, G*.04, 8, leather.Scale(1.2))
	m.Rod(saddle.Add(v3(-G*.4, -G*.3, G*.02)), saddle.Add(v3(-G*.4, G*.3, G*.02)), G*.05, G*.05, 8, leather.Scale(1.1))
	dtShell(m, body, .5, .53, 0, 2*math.Pi, 1, 16, .004, .006, 0, leather, leather)
	for _, sd := range []float64{-1, 1} {
		st := saddle.Add(v3(0, G*.62*sd, -G*1.1))
		m.Rod(saddle.Add(v3(0, G*.5*sd, -G*.05)), st, .004, .004, 4, leather)
		m.Torus(st, v3(0, 1, 0), G*.08, G*.015, 8, 3, hexc(0x8a8e94))
		bag := saddle.Add(v3(-G*.55, G*.7*sd, -G*.45))
		m.BevelBox(Frame{bag, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, G*.22, G*.08, G*.18, G*.04, leather.Scale(.9), leather)
		m.Stud(bag.Add(v3(0, G*.085*sd, G*.05)), v3(0, sd, 0), G*.025, G*.01, hexc(0xc89a40))
		for k := 0; k < 4; k++ {
			m.Stud(body.P(.3+.1*float64(k), DtLeft+(1-sd)*math.Pi/2+.6*sd, .01), body.N(.3+.1*float64(k), DtLeft+(1-sd)*math.Pi/2), G*.03, G*.015, hexc(0xc89a40))
		}
	}
	dtBlobAt(m, saddle.Add(v3(-G*.6, 0, G*.05)), G*.15, G*.5, G*.12, 10, hexc(0xb8a888))
}

// phFurCoat: shaggy tufts along the back and flanks, plus claws.
func phFurCoat(m *Mesh, c *SFCtx, body *DtSurf, b phBeastSpec) {
	m.dtBegin(2, DtOrganic)
	for i := 0; i < 16; i++ {
		t := .04 + .92*float64(i)/15
		for j := 0; j < 7; j++ {
			a := DtFront + (float64(j)-3)*.55
			if dtHash(i, j) < .25 {
				continue
			}
			p := body.P(t, a, -.004)
			n := body.N(t, a)
			d := n.Mul(.5).Add(v3(-.8, 0, -.6)).Norm()
			col := b.hair.Mix(b.skin, .4).Scale(.8 + .25*dtHash(j, i+7))
			m.LatheAxis(p, d, b.girth*(.13+.07*dtHash(i+3, j)), [][2]float64{{0, b.girth * .08}, {1, 0}}, 5, col, false)
		}
	}
	for i := 0; i < 8; i++ {
		t := .25 + .06*float64(i)
		for _, a := range []float64{DtLeft + .9, DtRight - .9} {
			p := body.P(t, a, -.004)
			m.LatheAxis(p, v3(0, 0, -1), b.girth*.35, [][2]float64{{0, b.girth * .06}, {1, 0}}, 5, b.hair.Scale(.9), false)
		}
	}
}

func phSegK(m *Mesh, path []V3, rs []float64, col RGB) {
	ks := make([]DtK, len(rs))
	for i, r := range rs {
		ks[i] = DtK{T: float64(i) / float64(len(rs)-1), W: r * .85, F: r, B: r}
	}
	up := V3{0, 0, 1}
	if math.Abs(path[len(path)-1].Sub(path[0]).Norm().Z) > .8 {
		up = V3{1, 0, 0}
	}
	dtLoft(m, path, up, ks, 14, 10, col)
}

// phWing draws a feathered (or membrane) wing rooted at root, spreading to side s.
func phWing(m *Mesh, root V3, s, span float64, bat bool, feather, skin RGB, flap float64) {
	m.dtBegin(2, DtOrganic)
	lift := .35 + .25*flap
	el := root.Add(v3(-.05*span, s*.35*span, lift*.5*span))
	tip := root.Add(v3(-.25*span, s*.85*span, lift*span))
	phSegK(m, []V3{root, el, tip}, []float64{.05 * span, .03 * span, .008 * span}, skin)
	if bat {
		fingers := []V3{tip, root.Add(v3(-.45*span, s*.7*span, lift*.6*span)), root.Add(v3(-.55*span, s*.45*span, lift*.3*span))}
		prev := tip
		for _, f := range fingers[1:] {
			m.Rod(el, f, .01*span, .003*span, 6, skin)
			m.Face(skin.Scale(.75), el, prev, f)
			m.Face(skin.Scale(.75), el, f, prev)
			prev = f
		}
		m.Face(skin.Scale(.7), el, prev, root.Add(v3(-.25*span, 0, 0)))
		m.Face(skin.Scale(.7), el, root.Add(v3(-.25*span, 0, 0)), prev)
		return
	}
	n := 16
	var lead, trail []V3
	for k := 0; k < n; k++ {
		t := float64(k) / float64(n-1)
		var a V3
		if t < .5 {
			a = lerp3(root, el, t*2)
		} else {
			a = lerp3(el, tip, t*2-1)
		}
		L := (.2 + .3*t) * span
		dir := v3(-1, s*.25*t, -.08).Norm()
		lead = append(lead, a)
		trail = append(trail, a.Add(dir.Mul(L*.55)))
		e := a.Add(dir.Mul(L))
		side := v3(.02*span, s*.075*span, 0)
		col := feather.Scale(.84 + .16*float64(k%2))
		m.Face(col, a, a.Add(side), e.Add(side.Mul(.6)), e)
		m.Face(col.Scale(.8), a, e, e.Add(side.Mul(.6)), a.Add(side))
	}
	// coverts: a continuous plate over the feather roots
	for k := 0; k+1 < n; k++ {
		up := v3(0, 0, .006)
		m.Face(feather.Scale(1.06), lead[k].Add(up), lead[k+1].Add(up), trail[k+1].Add(up), trail[k].Add(up))
		m.Face(feather.Scale(.85), lead[k], trail[k], trail[k+1], lead[k+1])
	}
}

// phRiderOn builds a seated public figure of the given style and places its
// pelvis on seat, scaled by k.
func phRiderOn(m *Mesh, c *SFCtx, u publicUniform, st phStyle, r Role, seat V3, k float64) {
	rm := NewMesh()
	rm.SetMat(MatMetal)
	publicHDHumanoid(rm, c, u, r, st, true)
	rm.Transform(func(p V3) V3 { return seat.Add(p.Sub(v3(0, 0, .5)).Mul(k)) })
	m.Append(rm)
}

// phSerpent sweeps a long scaled body along path (dragons, imugi).
func phSerpent(m *Mesh, path []V3, r float64, skin, belly, spine, horn RGB, horns bool) {
	m.dtBegin(1, DtOrganic)
	s := dtLoft(m, path, V3{0, 0, 1}, []DtK{
		{T: 0, W: r * .7, F: r * .7, B: r * .7},
		{T: .15, W: r, F: r, B: r},
		{T: .7, W: r * .8, F: r * .8, B: r * .8},
		{T: 1, W: r * .1, F: r * .1, B: r * .1}}, 16, 40, skin)
	m.dtBegin(2, DtArmor)
	for k := 0; k < 18; k++ {
		t0 := .05 + float64(k)*.05
		dtShell(m, s, t0, t0+.04, DtBack-.9, DtBack+.9, 1, 6, 0, .006, 0, belly, belly)
		p := s.P(t0+.02, DtFront, 0)
		n := s.N(t0+.02, DtFront)
		h := r * (.5 - .4*t0)
		if h > .005 {
			m.LatheAxis(p, n, h, [][2]float64{{0, h * .45}, {1, 0}}, 6, spine, false)
		}
	}
	// head
	h0 := path[0]
	d := path[0].Sub(path[1]).Norm()
	hd := h0.Add(d.Mul(r * .6))
	f := FrameAlong(hd, hd.Add(d), V3{0, 0, 1})
	m.dtBegin(1, DtOrganic)
	dtLoft(m, []V3{hd.Sub(d.Mul(r * .3)), hd.Add(d.Mul(r * 1.2)), hd.Add(d.Mul(r * 2.2))}, V3{0, 0, 1}, []DtK{
		{T: 0, W: r * .95, F: r * .9, B: r * .8}, {T: .5, W: r * .75, F: r * .6, B: r * .7}, {T: 1, W: r * .45, F: r * .35, B: r * .4}}, 14, 9, skin)
	for _, sd := range []float64{-1, 1} {
		dtBlobAt(m, hd.Add(d.Mul(r*.9)).Add(f.Y.Mul(r*.6*sd)).Add(f.Z.Mul(r*.35)), r*.14, r*.1, r*.1, 6, hexc(0xf0c020))
		if horns {
			b := hd.Add(f.Y.Mul(r * .45 * sd)).Add(f.Z.Mul(r * .6))
			dtRodK(m, []V3{b, b.Sub(d.Mul(r * .9)).Add(f.Z.Mul(r * .6)), b.Sub(d.Mul(r * 1.8)).Add(f.Z.Mul(r * .7)).Add(f.Y.Mul(r * .3 * sd))}, [][2]float64{{0, r * .16}, {1, .003}}, 8, 8, horn)
		}
		w0 := hd.Add(d.Mul(r * 2.0)).Add(f.Y.Mul(r * .3 * sd))
		m.Rod(w0, w0.Add(d.Mul(-r*.3)).Add(f.Y.Mul(r*1.2*sd)).Add(f.Z.Mul(-r*.4)), r*.04, .002, 5, horn)
	}
	for k := 0; k < 6; k++ {
		p := hd.Add(d.Mul(r * (1.3 + .15*float64(k))))
		m.Cone(p.X, p.Y, p.Z-r*.3, -r*.18, r*.04, 5, hexc(0xf4eedc))
	}
}

// phDino is the high-detail dinosaur used by the sample set.
func phDino(m *Mesh, c *SFCtx, kind publicDinoKind, pt publicDinoPaint) publicSeat {
	w := c.Walk
	m.dtBegin(1, DtOrganic)
	stripe := func(s *DtSurf, n int, t0, t1 float64) {
		m.dtBegin(2, DtOrganic)
		for k := 0; k < n; k++ {
			t := t0 + (t1-t0)*float64(k)/float64(max(1, n-1))
			dtShell(m, s, t, t+.025, DtFront-.8, DtFront+.8, 1, 6, 0, .003, 0, pt.dark, pt.dark)
		}
		m.dtBegin(1, DtOrganic)
	}
	armorBack := func(s *DtSurf, t0, t1 float64) {
		m.dtBegin(2, DtArmor)
		dtShell(m, s, t0, t1, DtFront-1.3, DtFront+1.3, 4, 10, .005, .02, .35, pt.armor, pt.accent)
		m.dtBegin(1, DtOrganic)
	}
	leg := func(hip, knee, ank, foot V3, r float64, claws int) {
		if c.kkrLegs {
			kkrLeg(m, c, kind, hip, hip.X, 0, hip.Z, false, math.Copysign(1, hip.Y), pt.skin, pt.dark)
			return
		}
		phSeg(m, hip, knee, r, r*1.05, r*.55, 1.1, pt.skin)
		phBall(m, knee, r*.5, pt.skin)
		phSeg(m, knee, ank, r*.5, r*.45, r*.32, 1, pt.skin)
		phSeg(m, ank, foot, r*.32, r*.3, r*.26, 1, pt.skin)
		for k := 0; k < claws; k++ {
			a := (float64(k) - float64(claws-1)/2) * .45
			tp := foot.Add(v3(r*.55*math.Cos(a), r*.55*math.Sin(a), -foot.Z+.01))
			m.Rod(foot, tp, r*.12, r*.08, 6, pt.skin)
			m.Rod(tp, tp.Add(v3(r*.25*math.Cos(a), r*.25*math.Sin(a), -.005)), r*.08, .002, 5, hexc(0x2a2420))
		}
	}
	switch kind {
	case publicRaptor, publicTheropod:
		s := 1.
		if kind == publicTheropod {
			s = 1.25
		}
		body := dtLoft(m, []V3{v3(-1.0*s, 0, .5*s), v3(-.55*s, 0, .6*s), v3(-.15*s, 0, .62*s), v3(.25*s, 0, .66*s), v3(.42*s, 0, .86*s)}, V3{0, 0, 1}, []DtK{
			{T: 0, W: .012 * s, F: .012 * s, B: .012 * s},
			{T: .3, W: .06 * s, F: .065 * s, B: .06 * s},
			{T: .52, W: .14 * s, F: .13 * s, B: .15 * s},
			{T: .72, W: .13 * s, F: .12 * s, B: .16 * s},
			{T: .88, W: .075 * s, F: .07 * s, B: .08 * s},
			{T: 1, W: .06 * s, F: .06 * s, B: .06 * s}}, 16, 26, pt.skin)
		stripe(body, 7, .3, .7)
		hd := v3(.46*s, 0, .9*s)
		dtLoft(m, []V3{hd.Add(v3(-.06*s, 0, .01*s)), hd.Add(v3(.1*s, 0, -.01*s)), hd.Add(v3(.26*s, 0, -.04*s))}, V3{0, 0, 1}, []DtK{
			{T: 0, W: .07 * s, F: .075 * s, B: .06 * s}, {T: .45, W: .062 * s, F: .055 * s, B: .06 * s}, {T: 1, W: .03 * s, F: .025 * s, B: .03 * s}}, 14, 9, pt.skin)
		dtLoft(m, []V3{hd.Add(v3(-.02*s, 0, -.04*s)), hd.Add(v3(.22*s, 0, -.08*s-.04*s*c.Atk))}, V3{0, 0, 1}, []DtK{
			{T: 0, W: .05 * s, F: .02 * s, B: .03 * s}, {T: 1, W: .022 * s, F: .01 * s, B: .015 * s}}, 12, 6, pt.belly)
		for k := 0; k < 7; k++ {
			x := .02 + .032*float64(k)
			for _, sd := range []float64{-1, 1} {
				p := hd.Add(v3(x*s, sd*(.045-.0035*float64(k))*s, -.035*s))
				m.Cone(p.X, p.Y, p.Z, -.022*s, .006*s, 5, hexc(0xf4eedc))
			}
		}
		for _, sd := range []float64{-1, 1} {
			dtBlobAt(m, hd.Add(v3(.06*s, .055*sd*s, .035*s)), .016*s, .01*s, .013*s, 6, hexc(0xe8b020))
			dtBlobAt(m, hd.Add(v3(.068*s, .062*sd*s, .036*s)), .007*s, .004*s, .009*s, 5, hexc(0x101010))
			// hind leg
			ph := w * sd
			hip := v3(-.18*s, .1*sd*s, .58*s)
			leg(hip, v3((-.05+.12*ph)*s, .12*sd*s, .38*s), v3((-.2+.1*ph)*s, .12*sd*s, .14*s), v3((-.12+.16*ph)*s, .12*sd*s, .035*s), .1*s, 3)
			// arms
			sh := v3(.3*s, .09*sd*s, .64*s)
			el := sh.Add(v3(.06*s, .03*sd*s, -.1*s))
			hand := el.Add(v3(.1*s, 0, -.02*s))
			phSeg(m, sh, el, .03*s, .03*s, .02*s, 1, pt.skin)
			phSeg(m, el, hand, .02*s, .02*s, .015*s, 1, pt.skin)
			if kind == publicRaptor {
				for k := 0; k < 5; k++ {
					a := lerp3(sh, hand, float64(k)/4)
					publicFin(m, a, a.Add(v3(-.12*s, .02*sd*s, -.06*s)), a.Add(v3(-.04*s, .01*sd*s, -.02*s)), .004, pt.accent.Scale(.9+.1*float64(k%2)))
				}
			}
		}
		if kind == publicRaptor {
			for k := 0; k < 8; k++ {
				p := hd.Add(v3(-.07*s-.03*float64(k)*s, 0, .06*s-.012*float64(k)*s))
				publicFin(m, p, p.Add(v3(-.07*s, 0, .07*s)), p.Add(v3(-.03*s, 0, 0)), .004, pt.accent)
			}
		} else {
			armorBack(body, .5, .74)
		}
		phDinoSkin(m, body, pt, .3, .95, kind == publicTheropod)
		return publicSeat{v3(-.02*s, 0, .76*s), s}
	case publicCeratops, publicStego:
		cer := kind == publicCeratops
		body := dtLoft(m, []V3{v3(-1.0, 0, .45), v3(-.55, 0, .62), v3(-.1, 0, .66), v3(.35, 0, .56), v3(.5, 0, .5)}, V3{0, 0, 1}, []DtK{
			{T: 0, W: .02, F: .02, B: .02},
			{T: .25, W: .12, F: .1, B: .12},
			{T: .5, W: .26, F: .2, B: .26},
			{T: .78, W: .24, F: .17, B: .25},
			{T: 1, W: .13, F: .12, B: .13}}, 18, 24, pt.skin)
		stripe(body, 6, .35, .75)
		for i, x := range []float64{.28, -.32} {
			for _, sd := range []float64{-1, 1} {
				ph := w * sd
				if i == 1 {
					ph = -ph
				}
				if c.kkrLegs {
					kkrLeg(m, c, kind, v3(x, .188*sd, .593), x, 0, .593, i == 0, sd, pt.skin, pt.dark)
					continue
				}
				top := v3(x, .2*sd, .5)
				knee := v3(x+.04+.06*ph, .24*sd, .27)
				foot := v3(x+.02+.1*ph, .24*sd, .04)
				phSeg(m, top, knee, .11, .11, .075, 1.1, pt.skin)
				phBall(m, knee, .07, pt.skin)
				phSeg(m, knee, foot, .075, .07, .07, 1, pt.skin)
				m.Lathe(foot.X, foot.Y, 0, .05, [][2]float64{{0, .085}, {1, .07}}, 12, pt.skin.Scale(.85), true)
				for k := -1; k <= 1; k++ {
					m.Stud(foot.Add(v3(.075, float64(k)*.035, -.02)), v3(1, 0, -.3), .014, .02, hexc(0x2a2420))
				}
			}
		}
		if cer {
			hd := v3(.62, 0, .5)
			dtLoft(m, []V3{hd.Add(v3(-.12, 0, .02)), hd.Add(v3(.08, 0, -.04)), hd.Add(v3(.26, 0, -.12))}, V3{0, 0, 1}, []DtK{
				{T: 0, W: .13, F: .12, B: .12}, {T: .5, W: .1, F: .1, B: .1}, {T: 1, W: .04, F: .05, B: .05}}, 14, 9, pt.skin)
			m.Rod(hd.Add(v3(.24, 0, -.08)), hd.Add(v3(.32, 0, -.18)), .035, .002, 8, pt.dark)
			// frill fan with spikes
			fc := hd.Add(v3(-.12, 0, .06))
			n := 14
			for k := 0; k < n; k++ {
				a0 := -1.5 + 3*float64(k)/float64(n)
				a1 := -1.5 + 3*float64(k+1)/float64(n)
				p0 := fc.Add(v3(-.1, .3*math.Sin(a0), .3*math.Cos(a0)))
				p1 := fc.Add(v3(-.1, .3*math.Sin(a1), .3*math.Cos(a1)))
				m.Face(pt.accent, fc, p0, p1)
				m.Face(pt.skin, fc.Add(v3(-.015, 0, 0)), p1.Add(v3(-.015, 0, 0)), p0.Add(v3(-.015, 0, 0)))
				m.Cone(p0.X, p0.Y, p0.Z, .06, .015, 5, pt.belly)
			}
			for _, sd := range []float64{-1, 1} {
				b := hd.Add(v3(-.02, .07*sd, .1))
				dtRodK(m, []V3{b, b.Add(v3(.12, .03*sd, .12)), b.Add(v3(.3, .04*sd, .14))}, [][2]float64{{0, .03}, {1, .002}}, 8, 8, hexc(0xefe6d0))
				dtBlobAt(m, hd.Add(v3(.04, .1*sd, .05)), .02, .012, .016, 6, hexc(0xe8b020))
			}
			b := hd.Add(v3(.17, 0, -.02))
			m.LatheAxis(b, v3(.4, 0, 1), .1, [][2]float64{{0, .026}, {1, 0}}, 8, hexc(0xefe6d0), false)
			armorBack(body, .4, .8)
			phDinoSkin(m, body, pt, .1, .95, true)
			phFrillStuds(m, fc, pt)
			return publicSeat{v3(-.06, 0, .82), 1}
		}
		// stegosaur: head, plates and tail spikes
		hd := v3(.6, 0, .42)
		dtLoft(m, []V3{hd.Add(v3(-.1, 0, .03)), hd.Add(v3(.16, 0, -.06))}, V3{0, 0, 1}, []DtK{
			{T: 0, W: .065, F: .06, B: .06}, {T: 1, W: .035, F: .03, B: .035}}, 12, 6, pt.skin)
		for k := 0; k < 9; k++ {
			t := .12 + .08*float64(k)
			p := body.P(t, DtFront, 0)
			hgt := .1 + .1*math.Sin(math.Pi*float64(k)/8)
			for _, sd := range []float64{-1, 1} {
				q := p.Add(v3(0, .03*sd, 0))
				if (k%2 == 0) != (sd > 0) {
					q = q.Add(v3(.03, 0, 0))
				}
				m.Extrude(Frame{q, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, [][2]float64{{-hgt * .55, 0}, {hgt * .55, 0}, {hgt * .1, hgt}, {-hgt * .25, hgt * .8}}, -.008, .008, .004, pt.accent, pt.accent)
			}
		}
		tail := body.P(.04, DtFront, 0)
		for _, sd := range []float64{-1, 1} {
			for k := 0; k < 2; k++ {
				b := tail.Add(v3(.06*float64(k), 0, -.02))
				m.Rod(b, b.Add(v3(-.08, .16*sd, .1)), .018, .002, 6, hexc(0xefe6d0))
			}
		}
		armorBack(body, .45, .7)
		phDinoSkin(m, body, pt, .1, .95, true)
		return publicSeat{v3(-.08, 0, .84), 1}
	case publicSauropod:
		body := dtLoft(m, []V3{v3(-1.6, 0, .9), v3(-.9, 0, 1.15), v3(-.2, 0, 1.25), v3(.45, 0, 1.2), v3(.8, 0, 1.6), v3(1.05, 0, 2.2), v3(1.2, 0, 2.4)}, V3{0, 0, 1}, []DtK{
			{T: 0, W: .02, F: .02, B: .02},
			{T: .22, W: .18, F: .16, B: .18},
			{T: .4, W: .4, F: .3, B: .42},
			{T: .55, W: .38, F: .28, B: .4},
			{T: .72, W: .14, F: .13, B: .15},
			{T: 1, W: .08, F: .08, B: .08}}, 18, 32, pt.skin)
		stripe(body, 8, .25, .55)
		hd := v3(1.24, 0, 2.42)
		dtLoft(m, []V3{hd.Add(v3(-.06, 0, .02)), hd.Add(v3(.16, 0, -.04))}, V3{0, 0, 1}, []DtK{
			{T: 0, W: .08, F: .08, B: .07}, {T: 1, W: .05, F: .04, B: .05}}, 12, 6, pt.skin)
		for _, sd := range []float64{-1, 1} {
			dtBlobAt(m, hd.Add(v3(.03, .07*sd, .04)), .015, .01, .014, 6, hexc(0xe8b020))
		}
		for i, x := range []float64{.3, -.55} {
			for _, sd := range []float64{-1, 1} {
				ph := w * sd
				if i == 1 {
					ph = -ph
				}
				if c.kkrLegs {
					kkrLeg(m, c, kind, v3(x, .29*sd, 1.06), x, 0, 1.06, i == 0, sd, pt.skin, pt.dark)
					continue
				}
				top := v3(x, .3*sd, 1.0)
				knee := v3(x+.03+.05*ph, .33*sd, .55)
				foot := v3(x+.02+.08*ph, .33*sd, .06)
				phSeg(m, top, knee, .17, .17, .12, 1, pt.skin)
				phBall(m, knee, .12, pt.skin)
				phSeg(m, knee, foot, .12, .115, .12, 1, pt.skin)
				m.Lathe(foot.X, foot.Y, 0, .07, [][2]float64{{0, .15}, {1, .13}}, 14, pt.skin.Scale(.85), true)
			}
		}
		armorBack(body, .36, .6)
		phDinoSkin(m, body, pt, .05, .98, true)
		phSauropodKit(m, c, body, hd, pt)
		return publicSeat{v3(-.12, 0, 1.6), 1.25}
	}
	return publicSeat{v3(0, 0, .7), 1}
}

// phCrew places a standing figure of the given style at pos, scaled by k.
func phCrew(m *Mesh, c *SFCtx, u publicUniform, st phStyle, r Role, pos V3, k, yaw float64) {
	cm := NewMesh()
	cm.SetMat(MatMetal)
	publicHDHumanoid(cm, c, u, r, st, false)
	cm.Transform(func(p V3) V3 { return pos.Add(rotZ(p, yaw).Mul(k)) })
	m.Append(cm)
}

// phHowdah: detailed war platform for dinosaurs (railings, canopy, weapon).
func phHowdah(m *Mesh, seat publicSeat, body, trim, dark RGB, weapon int, atk float64) {
	s := seat.scale
	o := seat.at
	F := func(x, y, z float64) V3 { return o.Add(v3(x*s, y*s, z*s)) }
	wood := hexc(0x7a5434)
	m.dtBegin(2, DtArmor)
	m.BevelBox(Frame{F(0, 0, .02), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .24*s, .2*s, .025*s, .008*s, wood, wood.Scale(1.1))
	for i := 0; i < 6; i++ {
		m.Groove(F(-.22+.088*float64(i), -.2, .046), F(-.22+.088*float64(i), .2, .046), v3(0, 0, 1), .006*s, wood.Scale(.7))
	}
	// railing posts and rails
	for _, y := range []float64{-.19, .19} {
		for i := 0; i < 5; i++ {
			x := -.22 + .11*float64(i)
			m.Rod(F(x, y, .045), F(x, y, .16), .008*s, .007*s, 6, wood.Scale(.85))
			dtBlobAt(m, F(x, y, .165), .011*s, .011*s, .011*s, 6, trim)
		}
		m.Rod(F(-.23, y, .15), F(.23, y, .15), .007*s, .007*s, 6, wood.Scale(.9))
		m.Rod(F(-.23, y, .1), F(.23, y, .1), .005*s, .005*s, 6, wood.Scale(.9))
		for i := 0; i < 4; i++ {
			x := -.17 + .11*float64(i)
			m.Face(body, F(x, y, .1), F(x+.09, y, .1), F(x+.08, y, .045), F(x+.01, y, .045))
			m.Face(body.Scale(.8), F(x+.09, y, .1), F(x, y, .1), F(x+.01, y, .045), F(x+.08, y, .045))
		}
	}
	// straps around the beast
	for _, x := range []float64{-.12, .12} {
		m.Rod(F(x, -.2, .02), F(x, -.2, -.3), .008*s, .008*s, 5, dark)
		m.Rod(F(x, .2, .02), F(x, .2, -.3), .008*s, .008*s, 5, dark)
	}
	switch weapon {
	case 1: // ballista
		b := F(.05, 0, .1)
		m.BevelBox(Frame{b, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .16*s, .02*s, .02*s, .005*s, wood, wood)
		for _, sd := range []float64{-1, 1} {
			dtRodK(m, []V3{F(.12, 0, .1), F(.1, .12*sd, .12), F(.04, .2*sd, .1)}, [][2]float64{{0, .012 * s}, {1, .006 * s}}, 8, 8, wood.Scale(.8))
			m.Rod(F(.04, .2*sd, .1), F(-.06+.05*atk, 0, .1), .002*s, .002*s, 4, hexc(0xe0d8c0))
		}
		m.Rod(F(-.05+.05*atk, 0, .11), F(.25, 0, .11), .006*s, .006*s, 6, wood.Scale(.7))
		m.LatheAxis(F(.25, 0, .11), v3(1, 0, 0), .05*s, [][2]float64{{0, .012 * s}, {1, 0}}, 6, hexc(0x8a8e94), false)
	case 2, 3: // cannon(s)
		n := weapon - 1
		for i := 0; i < n; i++ {
			y := 0.0
			if n == 2 {
				y = -.06 + .12*float64(i)
			}
			el := .1 + .3*float64(weapon-2) + .05*atk
			b := F(-.02, y, .12)
			d := v3(math.Cos(el), 0, math.Sin(el))
			m.LatheAxis(b, d, .3*s, [][2]float64{{0, .04 * s}, {.1, .045 * s}, {.15, .036 * s}, {.85, .03 * s}, {.92, .038 * s}, {1, .034 * s}}, 14, hexc(0xb8863a), true)
		}
		m.BevelBox(Frame{F(-.06, 0, .09), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .08*s, .1*s, .04*s, .01*s, wood.Scale(.9), wood)
		// shot pyramid, powder kegs and rammer
		for i, q := range [][3]float64{{-.16, -.12, .065}, {-.12, -.12, .065}, {-.14, -.085, .065}, {-.14, -.105, .1}, {-.16, -.06, .065}, {-.12, -.06, .065}} {
			_ = i
			dtBlobAt(m, F(q[0], q[1], q[2]), .022*s, .022*s, .022*s, 10, hexc(0x2a2624))
		}
		for j := 0; j < 2; j++ {
			kp := F(-.15, .1+.0*float64(j), .045)
			if j == 1 {
				kp = F(-.08, .13, .045)
			}
			m.LatheAxis(kp, v3(0, 0, 1), .06*s, [][2]float64{{0, .022 * s}, {.5, .027 * s}, {1, .022 * s}}, 12, wood.Scale(.75), true)
			m.Torus(kp.Add(v3(0, 0, .015*s)), v3(0, 0, 1), .024*s, .003*s, 12, 3, hexc(0x5a5a5a))
			m.Torus(kp.Add(v3(0, 0, .045*s)), v3(0, 0, 1), .024*s, .003*s, 12, 3, hexc(0x5a5a5a))
		}
		m.Rod(F(-.2, .16, .06), F(.15, .17, .06), .005*s, .005*s, 6, wood.Scale(.8))
		dtBlobAt(m, F(.16, .17, .06), .016*s, .016*s, .016*s, 8, hexc(0xb8a888))
		for _, sd := range []float64{-1, 1} {
			m.Wheel(Frame{F(-.02, .1*sd, .1), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, F(-.02, .1*sd, .1), .035*s, .012*s, 12, wood.Scale(.8), hexc(0x5a5a5a))
		}
	case 4: // rocket rack
		m.BevelBox(Frame{F(0, 0, .14), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .1*s, .14*s, .08*s, .01*s, wood, trim)
		for i := 0; i < 4; i++ {
			for j := 0; j < 3; j++ {
				p := F(.1, -.1+.067*float64(i), .09+.05*float64(j))
				m.LatheAxis(p, v3(1, 0, .3), .03*s, [][2]float64{{0, .014 * s}, {1, .014 * s}}, 8, hexc(0x2a2624), true)
			}
		}
	case 5: // war tower
		for t := 0; t < 2; t++ {
			z := .05 + .17*float64(t)
			w := .17 - .04*float64(t)
			m.BevelBox(Frame{F(-.02, 0, z+.07), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, w*s, w*s, .07*s, .01*s, wood, wood.Scale(1.1))
			for i := 0; i < 3; i++ {
				m.Face(hexc(0x1a1612), F(w+.0-.02+.001, -.05+.05*float64(i), z+.06), F(w-.02+.001, -.03+.05*float64(i), z+.06), F(w-.02+.001, -.03+.05*float64(i), z+.1), F(w-.02+.001, -.05+.05*float64(i), z+.1))
			}
		}
		m.CurvedHip(o.X-.17*s, o.Y-.15*s, o.X+.13*s, o.Y+.15*s, o.Z+.36*s, .1*s, .04*s, hexc(0xb83a2a))
		m.Rod(F(-.02, 0, .46), F(-.02, 0, .62), .005*s, .004*s, 5, wood)
		m.Face(trim, F(-.02, 0, .62), F(-.02, .12, .58), F(-.02, 0, .54))
	case 6: // shield dome
		m.Dome(o.X, o.Y, o.Z+.05*s, .2*s, .18*s, 18, body.Mix(hexc(0x8ad8ff), .3))
		for k := 0; k < 8; k++ {
			a := float64(k) / 8 * 2 * math.Pi
			m.Glow(hexc(0x8ad8ff), F(.19*math.Cos(a), .19*math.Sin(a), .06), F(.19*math.Cos(a+.2), .19*math.Sin(a+.2), .06), F(.19*math.Cos(a+.2), .19*math.Sin(a+.2), .09), F(.19*math.Cos(a), .19*math.Sin(a), .09))
		}
	case 7: // cargo
		for i := 0; i < 4; i++ {
			x, y := -.12+.16*float64(i%2), -.08+.16*float64(i/2)
			m.BevelBox(Frame{F(x, y, .1), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .06*s, .06*s, .05*s, .008*s, wood.Scale(1.1), wood)
		}
		dtBlobAt(m, F(.02, 0, .2), .07*s, .06*s, .05*s, 10, hexc(0xd8c8a0))
	}
	m.Flag(o.X-.2*s, o.Y+.17*s, o.Z+.05*s, .3*s, trim)
}

// phDinoSkin: scale rows, dorsal scutes, belly folds and harness bands.
func phDinoSkin(m *Mesh, body *DtSurf, pt publicDinoPaint, t0, t1 float64, harness bool) {
	m.dtBegin(2, DtOrganic)
	n := 22
	for i := 0; i < n; i++ {
		t := t0 + (t1-t0)*float64(i)/float64(n-1)
		p := body.P(t, DtFront, 0)
		nr := body.N(t, DtFront)
		m.LatheAxis(p.Sub(nr.Mul(.004)), nr, .03+.02*math.Sin(math.Pi*float64(i)/float64(n-1)), [][2]float64{{0, .018}, {1, 0}}, 6, pt.dark.Mix(pt.accent, .4), false)
		for _, a := range []float64{DtFront - .7, DtFront + .7, DtLeft + .2, DtRight - .2} {
			m.Stud(body.P(t+.01, a, 0), body.N(t+.01, a), .012, .006, pt.skin.Scale(.86))
		}
		if i%2 == 0 {
			m.Groove(body.P(t, DtBack-.7, .002), body.P(t, DtBack+.7, .002), body.N(t, DtBack), .006, pt.belly.Scale(.8))
		}
	}
	if !harness {
		return
	}
	m.dtBegin(2, DtArmor)
	leather := hexc(0x5a3a22)
	for _, t := range []float64{t0 + (t1-t0)*.42, t0 + (t1-t0)*.62} {
		dtShell(m, body, t, t+.018, 0, 2*math.Pi, 1, 18, .004, .006, 0, leather, leather)
		for _, a := range []float64{DtLeft + .3, DtRight - .3} {
			p := body.P(t+.009, a, .012)
			m.BevelBox(Frame{p, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .012, .012, .016, .004, hexc(0xc89a40), hexc(0xc89a40))
			for k := 0; k < 4; k++ {
				q := p.Add(v3(0, 0, -.03-.025*float64(k)))
				m.Torus(q, v3(1, 0, 0), .009, .003, 8, 3, hexc(0x8a8e94))
			}
		}
	}
}

// phFrillStuds: bony studs and painted rim on a ceratopsian frill.
func phFrillStuds(m *Mesh, fc V3, pt publicDinoPaint) {
	for k := 0; k < 12; k++ {
		a := -1.3 + 2.6*float64(k)/11
		for j, r := range []float64{.13, .21} {
			p := fc.Add(v3(-.04-.03*float64(j), r*math.Sin(a), r*math.Cos(a)))
			m.Stud(p, v3(1, 0, .2), .012, .01, pt.belly)
		}
	}
	m.Torus(fc.Add(v3(-.02, 0, 0)), v3(1, 0, .3).Norm(), .06, .012, 14, 5, pt.dark)
}

// phSauropodKit: neck folds, head detail, toenails, war harness and banners.
func phSauropodKit(m *Mesh, c *SFCtx, body *DtSurf, hd V3, pt publicDinoPaint) {
	m.dtBegin(2, DtOrganic)
	for i := 0; i < 10; i++ {
		t := .72 + .026*float64(i)
		dtShell(m, body, t, t+.008, DtBack-1.4, DtBack+1.4, 1, 8, 0, .004, 0, pt.belly.Scale(.85), pt.belly.Scale(.85))
	}
	for _, sd := range []float64{-1, 1} {
		dtBlobAt(m, hd.Add(v3(.04, .06*sd, .065)), .03, .012, .01, 6, pt.skin.Scale(.8))
		m.Stud(hd.Add(v3(.17, .025*sd, .0)), v3(1, sd*.3, .3), .008, .004, hexc(0x1a1612))
		m.Groove(hd.Add(v3(.02, .06*sd, -.035)), hd.Add(v3(.18, .03*sd, -.05)), v3(0, sd, 0), .004, pt.dark)
		dtBlobAt(m, hd.Add(v3(.035, .072*sd, .04)), .006, .004, .007, 5, hexc(0x101010))
	}
	for i, x := range []float64{.3, -.55} {
		for _, sd := range []float64{-1, 1} {
			if c.kkrLegs {
				continue // the new pad includes its own toes
			}
			ph := c.Walk * sd
			if i == 1 {
				ph = -ph
			}
			foot := v3(x+.02+.08*ph, .33*sd, .06)
			for k := -2; k <= 2; k++ {
				a := float64(k) * .4
				m.Stud(foot.Add(v3(.14*math.Cos(a), .14*math.Sin(a), -.04)), v3(math.Cos(a), math.Sin(a), -.2), .022, .018, hexc(0x2a2420))
			}
			m.Torus(foot.Add(v3(0, 0, .25)), v3(0, 0, 1), .125, .012, 14, 4, hexc(0xc89a40))
		}
	}
	m.dtBegin(2, DtArmor)
	// side war banners
	for _, sd := range []float64{-1, 1} {
		for k := 0; k < 2; k++ {
			t := .42 + .1*float64(k)
			p := body.P(t, DtLeft+(1-sd)*math.Pi/2, .02)
			q := p.Add(v3(0, .02*sd, -.35))
			m.Face(pt.accent, p.Add(v3(-.1, 0, 0)), p.Add(v3(.1, 0, 0)), q.Add(v3(.1, 0, 0)), q.Add(v3(0, 0, -.06)), q.Add(v3(-.1, 0, 0)))
			m.Face(pt.accent.Scale(.8), q.Add(v3(-.1, 0, 0)), q.Add(v3(0, 0, -.06)), q.Add(v3(.1, 0, 0)), p.Add(v3(.1, 0, 0)), p.Add(v3(-.1, 0, 0)))
			m.Rod(p.Add(v3(-.11, 0, 0)), p.Add(v3(.11, 0, 0)), .008, .008, 6, hexc(0xc89a40))
			dtBlobAt(m, lerp3(p, q, .5).Add(v3(0, .004*sd, 0)), .035, .004, .035, 8, hexc(0xe8d8a0))
		}
	}
	// neck armour plates
	for i := 0; i < 5; i++ {
		t := .68 + .055*float64(i)
		dtShell(m, body, t, t+.04, DtFront-1.1, DtFront+1.1, 2, 8, .006, .012, .3, pt.armor, pt.accent)
	}
}
