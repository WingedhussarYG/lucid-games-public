package main

import "math"

// High-detail public figures. Everything here is built from lofted,
// smooth-shaded sections (dtLoft / dtShell) so that silhouettes read as
// rounded bodies instead of stacked boxes.

type phPal struct {
	skin, cloth, cloth2, armor, trim, dark, leather, metal, glow, pc RGB
}

func publicHDPal(c *SFCtx, u publicUniform, skin uint32) phPal {
	return phPal{
		skin:    hexc(skin),
		cloth:   u.cloth,
		cloth2:  u.cloth.Mix(c.Sec, .45).Scale(.86),
		armor:   u.shell,
		trim:    u.trim,
		dark:    u.dark,
		leather: hexc(0x5a3e2a).Mix(u.dark, .3),
		metal:   c.Metal.Mix(hexc(0xa8adb4), .5),
		glow:    c.Glow,
		pc:      c.PC,
	}
}

type phRig struct {
	pelvis, chest, neck, head       V3
	hip, knee, ank, toe, sh, el, wr [2]V3
	bulk, headR                     float64
	seated                          bool
	torso                           *DtSurf
}

// phPose builds the joint layout for a standing figure 1 unit tall facing +X.
// side index 0 = +Y (left hand side when looking along +X), 1 = -Y.
func phPose(c *SFCtx, r Role, bulk float64, seated bool) phRig {
	var g phRig
	g.seated = seated
	g.bulk = bulk
	g.headR = .066
	g.pelvis = v3(0, 0, .53)
	g.chest = v3(.004, 0, .73)
	g.neck = v3(.012, 0, .852)
	g.head = v3(.02, 0, .938)
	for i, s := range []float64{1, -1} {
		sw := c.Walk * s
		g.hip[i] = v3(0, .078*s*bulk, .515)
		g.knee[i] = v3(.035+.10*sw, .084*s*bulk, .28)
		g.ank[i] = v3(-.02+.15*sw, .082*s*bulk, .062)
		g.toe[i] = g.ank[i].Add(v3(.11, 0, -.03))
		g.sh[i] = v3(0, .136*s*bulk, .8)
		g.el[i] = v3(-.03-.05*sw, .165*s*bulk, .62)
		g.wr[i] = v3(.05-.05*sw, .16*s*bulk, .475)
	}
	if seated {
		for i, s := range []float64{1, -1} {
			g.hip[i] = v3(0, .08*s*bulk, .51)
			g.knee[i] = v3(.15, .17*s*bulk, .42)
			g.ank[i] = v3(.08, .18*s*bulk, .2)
			g.toe[i] = g.ank[i].Add(v3(.11, 0, -.01))
		}
	}
	// weapon arm (side 1) raised forward
	g.el[1] = v3(.05+.04*c.Atk, -.2*bulk, .64+.03*c.Atk)
	g.wr[1] = v3(.2+.1*c.Atk, -.16*bulk, .62+.1*c.Atk)
	switch r {
	case RCaster, RDuelist, RMedic:
		g.el[0] = v3(.05, .2*bulk, .64)
		g.wr[0] = v3(.18, .17*bulk, .66+.1*c.Atk)
	case RTrooper, RSniper, RAntiArmor, RAntiAir, RHeavyInf:
		g.el[0] = v3(.08, .14*bulk, .63)
		g.wr[0] = v3(.24, .05*bulk, .67)
		g.el[1] = v3(-.02, -.19*bulk, .64)
		g.wr[1] = v3(.1, -.11*bulk, .63)
	case RMelee, RElite, RHero, RLeader:
		g.el[0] = v3(.06, .22*bulk, .64)
		g.wr[0] = v3(.16, .2*bulk, .62)
	}
	return g
}

// phSeg lofts a limb segment between a and b with a mid bulge.
func phSeg(m *Mesh, a, b V3, r0, rm, r1, flat float64, col RGB) *DtSurf {
	up := V3{1, 0, 0}
	if math.Abs(b.Sub(a).Norm().X) > .8 {
		up = V3{0, 0, 1}
	}
	return dtLoft(m, []V3{a, b}, up, []DtK{
		{T: 0, W: r0, F: r0 * flat, B: r0 * flat},
		{T: .4, W: rm, F: rm * flat, B: rm * flat},
		{T: 1, W: r1, F: r1 * flat, B: r1 * flat}}, 12, 7, col)
}

func phBall(m *Mesh, p V3, r float64, col RGB) { dtBlobAt(m, p, r, r, r, 10, col) }

// phBody draws the anatomy. torsoCol/legCol/armCol choose cloth or skin.
func phBody(m *Mesh, g *phRig, p phPal, torsoCol, armCol, legCol, bootCol RGB) {
	b := g.bulk
	m.dtBegin(1, DtOrganic)
	g.torso = dtLoft(m, []V3{g.pelvis.Add(v3(0, 0, -.05)), g.chest, g.neck}, V3{1, 0, 0}, []DtK{
		{T: 0, W: .102 * b, F: .066 * b, B: .074 * b, Sq: .2},
		{T: .3, W: .09 * b, F: .062 * b, B: .06 * b, Sq: .2},
		{T: .62, W: .122 * b, F: .082 * b, B: .068 * b, Sq: .3},
		{T: .86, W: .134 * b, F: .066 * b, B: .066 * b, Sq: .35},
		{T: 1, W: .06 * b, F: .045, B: .045}}, 16, 12, torsoCol)
	// neck and head
	phSeg(m, g.neck.Add(v3(0, 0, -.02)), g.head.Add(v3(-.01, 0, -.045)), .04*b, .036*b, .036, 1, p.skin)
	hr := g.headR
	dtLoft(m, []V3{g.head.Add(v3(.006, 0, -hr*1.05)), g.head.Add(v3(0, 0, hr*1.0))}, V3{1, 0, 0}, []DtK{
		{T: 0, W: hr * .35, F: hr * .45, B: hr * .2},
		{T: .22, W: hr * .78, F: hr * .9, B: hr * .55},
		{T: .55, W: hr * .92, F: hr * 1.0, B: hr * .98},
		{T: .85, W: hr * .8, F: hr * .82, B: hr * .9},
		{T: 1, W: hr * .2, F: hr * .2, B: hr * .25}}, 14, 9, p.skin)
	// nose, brow and ears
	nz := g.head.Add(v3(hr*.95, 0, -hr*.05))
	m.Face(p.skin.Scale(.9), nz.Add(v3(0, 0, hr*.3)), nz.Add(v3(hr*.22, 0, -hr*.18)), nz.Add(v3(0, hr*.14, -hr*.22)))
	m.Face(p.skin.Scale(.82), nz.Add(v3(0, 0, hr*.3)), nz.Add(v3(0, -hr*.14, -hr*.22)), nz.Add(v3(hr*.22, 0, -hr*.18)))
	for _, s := range []float64{-1, 1} {
		dtBlobAt(m, g.head.Add(v3(hr*.78, hr*.36*s, hr*.12)), hr*.12, hr*.1, hr*.07, 6, hexc(0x1c1814))
		dtBlobAt(m, g.head.Add(v3(-hr*.05, hr*.93*s, 0)), hr*.12, hr*.1, hr*.25, 6, p.skin.Scale(.92))
	}
	// pelvis block
	dtBlobAt(m, g.pelvis.Add(v3(0, 0, -.025)), .078*b, .104*b, .055, 12, legCol)
	for i := 0; i < 2; i++ {
		// legs
		phSeg(m, g.hip[i], g.knee[i], .058*b, .062*b, .042*b, 1.05, legCol)
		phBall(m, g.knee[i], .043*b, legCol)
		dtLoft(m, []V3{g.knee[i], g.ank[i]}, V3{1, 0, 0}, []DtK{
			{T: 0, W: .041 * b, F: .041 * b, B: .042 * b},
			{T: .3, W: .043 * b, F: .04 * b, B: .056 * b},
			{T: 1, W: .029 * b, F: .031 * b, B: .029 * b}}, 12, 7, legCol)
		// boot: shaft + foot
		phSeg(m, g.ank[i].Add(v3(0, 0, .085)), g.ank[i].Add(v3(0, 0, -.03)), .044*b, .046*b, .048*b, 1.1, bootCol)
		dtLoft(m, []V3{g.ank[i].Add(v3(-.055, 0, -.025)), g.toe[i].Add(v3(.005, 0, .005))}, V3{0, 0, 1}, []DtK{
			{T: 0, W: .04 * b, F: .04, B: .03, Sq: .5},
			{T: .45, W: .043 * b, F: .036, B: .03, Sq: .5},
			{T: 1, W: .03 * b, F: .018, B: .03, Sq: .4}}, 12, 6, bootCol)
		// arms
		phBall(m, g.sh[i], .05*b, armCol)
		phSeg(m, g.sh[i], g.el[i], .046*b, .05*b, .035*b, .95, armCol)
		phBall(m, g.el[i], .035*b, armCol)
		phSeg(m, g.el[i], g.wr[i], .036*b, .04*b, .027*b, .9, armCol)
		phHand(m, g, i, p.skin)
	}
}

func phHand(m *Mesh, g *phRig, i int, col RGB) {
	d := g.wr[i].Sub(g.el[i]).Norm()
	b := g.bulk
	palm := g.wr[i].Add(d.Mul(.035 * b))
	dtBlobAt(m, palm, .03*b, .028*b, .034*b, 8, col)
	side := 1.0
	if i == 1 {
		side = -1
	}
	m.Rod(palm, palm.Add(v3(.02, -.018*side, .02).Mul(b)), .011*b, .008*b, 6, col)
}

// phHandPos is the grip point for side i.
func (g *phRig) grip(i int) V3 {
	d := g.wr[i].Sub(g.el[i]).Norm()
	return g.wr[i].Add(d.Mul(.04 * g.bulk))
}

// --- armour and clothing pieces ---------------------------------------------

func phCuirass(m *Mesh, g *phRig, col, rim RGB, t0, t1, th float64) {
	m.dtBegin(2, DtArmor)
	dtShell(m, g.torso, t0, t1, 0, 2*math.Pi, 8, 20, 0, th, .35, col, rim)
}

func phBelt(m *Mesh, g *phRig, col, buckle RGB) {
	m.dtBegin(2, DtArmor)
	dtShell(m, g.torso, .17, .26, 0, 2*math.Pi, 1, 20, 0, .012, 0, col, col)
	bc := g.torso.P(.215, DtFront, .016)
	m.BevelBox(Frame{bc, V3{0, 0, 1}, V3{0, 1, 0}, V3{1, 0, 0}}, .022, .03, .006, .004, buckle, buckle)
}

// phSkirt hangs a flared skirt from the waist down to z1.
func phSkirt(m *Mesh, g *phRig, z1, flare float64, col, hem RGB, open bool) *DtSurf {
	b := g.bulk
	if g.seated {
		z1 = math.Max(z1, .4)
	}
	m.dtBegin(1, DtOrganic)
	top := g.pelvis.Add(v3(0, 0, .04))
	bot := v3(-.01, 0, z1)
	s := dtLoft(m, []V3{top, bot}, V3{1, 0, 0}, []DtK{
		{T: 0, W: .118 * b, F: .078 * b, B: .084 * b, Sq: .25},
		{T: .45, W: (.13 + flare*.4) * b, F: (.09 + flare*.35) * b, B: (.1 + flare*.4) * b, Sq: .2},
		{T: 1, W: (.13 + flare) * b, F: (.095 + flare*.8) * b, B: (.11 + flare) * b, Sq: .15}}, 18, 8, col)
	m.dtBegin(2, DtArmor)
	dtShell(m, s, .9, 1, 0, 2*math.Pi, 1, 18, 0, .008, 0, hem, hem)
	if open {
		// front split shown as darker panel
		dtShell(m, s, .35, 1, DtFront-.18, DtFront+.18, 4, 2, 0, .004, 0, col.Scale(.7), col.Scale(.7))
	}
	return s
}

// phPauldron stacks curved lames over the shoulder.
func phPauldron(m *Mesh, g *phRig, i, lames int, size float64, col, rim RGB) {
	s := 1.0
	if i == 1 {
		s = -1
	}
	b := g.bulk * size
	m.dtBegin(2, DtArmor)
	for k := 0; k < lames; k++ {
		z := g.sh[i].Z + .03*b - float64(k)*.032*b
		y := g.sh[i].Y + s*(.006+.01*float64(k))*b
		c := v3(g.sh[i].X, y, z)
		col2 := col
		if k == lames-1 {
			col2 = rim
		}
		dtLoft(m, []V3{c.Add(v3(0, -s*.03*b, .026*b)), c.Add(v3(0, s*.05*b, -.03*b))}, V3{1, 0, 0}, []DtK{
			{T: 0, W: .052 * b, F: .07 * b, B: .02 * b, Sq: .1},
			{T: .5, W: .072 * b, F: .075 * b, B: .02 * b, Sq: .15},
			{T: 1, W: .07 * b, F: .05 * b, B: .02 * b, Sq: .2}}, 14, 6, col2)
	}
	m.Stud(g.sh[i].Add(v3(.0, s*.06*b, .05*b)), v3(0, s, 1), .009, .01, rim)
}

func phBracer(m *Mesh, g *phRig, i int, col, rim RGB) {
	m.dtBegin(2, DtArmor)
	el, wr := g.el[i], g.wr[i]
	b := g.bulk
	phSeg(m, lerp3(el, wr, .2), lerp3(el, wr, 1.05), .046*b, .05*b, .04*b, 1, col)
	m.Torus(lerp3(el, wr, 1.04), wr.Sub(el), .041*b, .008, 12, 5, rim)
}

func phGreave(m *Mesh, g *phRig, i int, col, rim RGB) {
	m.dtBegin(2, DtArmor)
	b := g.bulk
	kn, an := g.knee[i], g.ank[i]
	dtLoft(m, []V3{lerp3(kn, an, .08), lerp3(an, kn, .05)}, V3{1, 0, 0}, []DtK{
		{T: 0, W: .047 * b, F: .05 * b, B: .046 * b},
		{T: .3, W: .049 * b, F: .047 * b, B: .06 * b},
		{T: 1, W: .037 * b, F: .039 * b, B: .036 * b}}, 12, 6, col)
	dtBlobAt(m, kn.Add(v3(.02*b, 0, 0)), .04*b, .045*b, .045*b, 10, rim)
}

// phCape sweeps a cloth sheet from the shoulders with soft folds.
func phCape(m *Mesh, g *phRig, z1 float64, col RGB) {
	b := g.bulk
	if g.seated {
		z1 = math.Max(z1, .4)
	}
	m.dtBegin(1, DtOrganic)
	cols := 9
	rows := 7
	pt := func(i, j int) V3 {
		u := float64(i)/float64(cols-1)*2 - 1
		v := float64(j) / float64(rows-1)
		z := g.sh[0].Z + .02 - v*(g.sh[0].Z+.02-z1)
		w := (.15 + .07*v) * b
		x := -.08*b - .06*v*b - .025*math.Cos(u*math.Pi*2.5)*v*b - .04*(1-u*u)*b
		return v3(x, u*w, z)
	}
	for j := 0; j+1 < rows; j++ {
		for i := 0; i+1 < cols; i++ {
			m.Face(col, pt(i, j), pt(i+1, j), pt(i+1, j+1), pt(i, j+1))
		}
	}
	for _, s := range []float64{-1, 1} {
		m.Stud(v3(.06*b, .1*s*b, g.sh[0].Z+.01), v3(1, 0, .3), .014, .01, hexc(0xc8a24a))
	}
}

// --- headgear ---------------------------------------------------------------

type phHelm int

const (
	phHelmNone phHelm = iota
	phHelmGreat
	phHelmSallet
	phHelmHorned
	phHelmSF
	phHelmModern
	phHelmHood
	phHelmPlume
	phHelmGat
)

func phHelmet(m *Mesh, g *phRig, kind phHelm, col, rim, glow RGB) {
	h := g.head
	r := g.headR * 1.18
	m.dtBegin(2, DtArmor)
	switch kind {
	case phHelmGreat:
		dtLoft(m, []V3{h.Add(v3(0, 0, -r*.95)), h.Add(v3(0, 0, r*1.02))}, V3{1, 0, 0}, []DtK{
			{T: 0, W: r * .82, F: r * .95, B: r * .85, Sq: .25},
			{T: .7, W: r * .92, F: r, B: r * .95, Sq: .2},
			{T: .92, W: r * .75, F: r * .8, B: r * .8},
			{T: 1, W: r * .3, F: r * .3, B: r * .3}}, 16, 8, col)
		for _, z := range []float64{.18, .26} {
			a := h.Add(v3(r*.98, -r*.55, r*z))
			m.Face(hexc(0x101010), a, a.Add(v3(0, r*1.1, 0)), a.Add(v3(0, r*1.1, r*.05)), a.Add(v3(0, 0, r*.05)))
		}
		m.Rod(h.Add(v3(r*.98, 0, r*.4)), h.Add(v3(r*1.0, 0, -r*.9)), .006, .006, 6, rim)
		for k := 0; k < 4; k++ {
			m.Stud(h.Add(v3(r*.9, -r*.35+float64(k%2)*r*.7, -r*.3-float64(k/2)*r*.2)), v3(1, 0, 0), .004, .004, hexc(0x101010))
		}
	case phHelmSallet, phHelmHorned:
		dtLoft(m, []V3{h.Add(v3(.004, 0, -r*.15)), h.Add(v3(-.004, 0, r*.95))}, V3{1, 0, 0}, []DtK{
			{T: 0, W: r * .95, F: r * .95, B: r * 1.15},
			{T: .5, W: r * .92, F: r * .92, B: r},
			{T: 1, W: r * .25, F: r * .25, B: r * .25}}, 16, 7, col)
		m.Torus(h.Add(v3(0, 0, -r*.12)), v3(0, 0, 1), r*.97, .007, 16, 5, rim)
		m.Rod(h.Add(v3(r*.85, 0, -r*.1)), h.Add(v3(r*1.0, 0, -r*.75)), .008, .006, 6, col)
		m.Rod(h.Add(v3(-r*.3, 0, r*.95)), h.Add(v3(r*.7, 0, r*.7)), .009, .003, 6, rim)
		if kind == phHelmHorned {
			for _, s := range []float64{-1, 1} {
				pts := []V3{h.Add(v3(0, r*.8*s, r*.3)), h.Add(v3(.01, r*1.5*s, r*.7)), h.Add(v3(.04, r*1.7*s, r*1.5)), h.Add(v3(.08, r*1.5*s, r*2.0))}
				dtRodK(m, pts, [][2]float64{{0, .018}, {.5, .013}, {1, .002}}, 8, 8, hexc(0xe6dcc0))
			}
		}
	case phHelmSF:
		dtLoft(m, []V3{h.Add(v3(0, 0, -r*1.0)), h.Add(v3(-.004, 0, r*.98))}, V3{1, 0, 0}, []DtK{
			{T: 0, W: r * .7, F: r * 1.05, B: r * .7, Sq: .1},
			{T: .35, W: r * .88, F: r * 1.05, B: r * .95},
			{T: .7, W: r * .9, F: r * .95, B: r},
			{T: 1, W: r * .3, F: r * .35, B: r * .35}}, 16, 9, col)
		v := h.Add(v3(r*.92, 0, r*.15))
		dtBlobAt(m, v, r*.18, r*.62, r*.16, 10, glow)
		m.cur.F[len(m.cur.F)-1].Glow = true
		for _, s := range []float64{-1, 1} {
			dtBlobAt(m, h.Add(v3(0, r*.92*s, -r*.15)), r*.2, r*.12, r*.3, 8, rim)
		}
		m.Rod(h.Add(v3(-r*.4, 0, r*.9)), h.Add(v3(r*.4, 0, r*1.0)), .01, .006, 6, rim)
	case phHelmModern:
		dtLoft(m, []V3{h.Add(v3(-.002, 0, r*.05)), h.Add(v3(-.004, 0, r*.98))}, V3{1, 0, 0}, []DtK{
			{T: 0, W: r * 1.12, F: r * 1.18, B: r * 1.2},
			{T: .2, W: r * 1.0, F: r * 1.02, B: r * 1.06},
			{T: .7, W: r * .78, F: r * .8, B: r * .82},
			{T: 1, W: r * .2, F: r * .2, B: r * .2}}, 16, 7, col)
		m.Rod(h.Add(v3(.0, r*.85, -r*.1)), h.Add(v3(r*.7, 0, -r*.95)), .004, .004, 5, hexc(0x3a3226))
		m.Rod(h.Add(v3(.0, -r*.85, -r*.1)), h.Add(v3(r*.7, 0, -r*.95)), .004, .004, 5, hexc(0x3a3226))
	case phHelmHood:
		dtLoft(m, []V3{h.Add(v3(-.03, 0, -r*1.2)), h.Add(v3(-.01, 0, r*.4)), h.Add(v3(.012, 0, r*1.05))}, V3{1, 0, 0}, []DtK{
			{T: 0, W: r * 1.35, F: r * .6, B: r * 1.3},
			{T: .5, W: r * 1.0, F: r * 1.1, B: r * 1.1},
			{T: .85, W: r * .8, F: r * 1.0, B: r},
			{T: 1, W: r * .25, F: r * .5, B: r * .2}}, 16, 9, col)
		dtBlobAt(m, h.Add(v3(r*.95, 0, -r*.05)), r*.1, r*.62, r*.6, 10, hexc(0x14100e))
	case phHelmPlume:
		dtLoft(m, []V3{h.Add(v3(0, 0, -r*.1)), h.Add(v3(0, 0, r*1.05))}, V3{1, 0, 0}, []DtK{
			{T: 0, W: r * 1.0, F: r, B: r * 1.02},
			{T: .6, W: r * .9, F: r * .9, B: r * .92},
			{T: 1, W: r * .25, F: r * .25, B: r * .25}}, 16, 7, col)
		m.Torus(h.Add(v3(0, 0, -r*.06)), v3(0, 0, 1), r*1.0, .009, 16, 5, rim)
		m.Cone(h.X, h.Y, h.Z+r*1.0, r*.55, r*.12, 10, rim)
		m.Rod(h.Add(v3(0, 0, r*1.5)), h.Add(v3(-r*.4, 0, r*2.1)), .004, .004, 5, rim)
		for k := 0; k < 9; k++ {
			a := float64(k)/8*2*math.Pi + .3
			m.Rod(h.Add(v3(0, 0, r*1.45)), h.Add(v3(r*.55*math.Cos(a), r*.55*math.Sin(a), r*1.05)), .012, .004, 6, hexc(0xc0262a))
		}
		for _, s := range []float64{-1, 1} {
			dtLoft(m, []V3{h.Add(v3(0, r*.9*s, -r*.1)), h.Add(v3(-.005, r*1.0*s, -r*1.1))}, V3{1, 0, 0}, []DtK{
				{T: 0, W: r * .08, F: r * .45, B: r * .5}, {T: 1, W: r * .08, F: r * .35, B: r * .6}}, 10, 4, col)
		}
	case phHelmGat:
		m.Lathe(h.X, h.Y, h.Z+r*.45, r*.9, [][2]float64{{0, r * 2.1}, {.04, r * 2.12}, {.08, r * .95}, {.9, r * .78}, {1, r * .75}}, 22, hexc(0x1a1816), true)
		m.Rod(h.Add(v3(r*.3, r*.9, r*.5)), h.Add(v3(r*.85, 0, -r*1.1)), .004, .004, 5, hexc(0x8a6a3a))
		m.Rod(h.Add(v3(r*.3, -r*.9, r*.5)), h.Add(v3(r*.85, 0, -r*1.1)), .004, .004, 5, hexc(0x8a6a3a))
	}
}

// --- weapons ---------------------------------------------------------------

func phSword(m *Mesh, grip, dir V3, L float64, blade, hilt, pom RGB) {
	d := dir.Norm()
	f := FrameAlong(grip, grip.Add(d), V3{0, 0, 1})
	m.dtBegin(3, DtFacet)
	m.Rod(grip.Sub(d.Mul(.05)), grip.Add(d.Mul(.035)), .011, .011, 8, hilt)
	phBall(m, grip.Sub(d.Mul(.058)), .016, pom)
	g := grip.Add(d.Mul(.04))
	m.BevelBox(Frame{g, f.Y, f.X, f.Z}, .07, .012, .012, .005, pom, pom)
	tip := grip.Add(d.Mul(.05 + L))
	w := .022
	b0, b1 := g.Add(d.Mul(.01)), tip.Sub(d.Mul(L*.12))
	for _, s := range []float64{-1, 1} {
		e := f.Y.Mul(w * s)
		m.Face(blade, b0.Add(f.Z.Mul(.004)), b0.Add(e), b1.Add(e.Mul(.8)), b1.Add(f.Z.Mul(.004)))
		m.Face(blade.Scale(.86), b0.Sub(f.Z.Mul(.004)), b1.Sub(f.Z.Mul(.004)), b1.Add(e.Mul(.8)), b0.Add(e))
		m.Face(blade, b1.Add(f.Z.Mul(.004)), b1.Add(e.Mul(.8)), tip)
		m.Face(blade.Scale(.86), b1.Sub(f.Z.Mul(.004)), tip, b1.Add(e.Mul(.8)))
	}
	m.Groove(b0.Add(f.Z.Mul(.0045)), b1.Add(f.Z.Mul(.0045)).Sub(d.Mul(L*.15)), f.Z, .007, blade.Scale(.7))
}

func phPole(m *Mesh, a, b V3, r float64, col RGB) {
	m.dtBegin(3, DtOrganic)
	m.Rod(a, b, r, r*.85, 8, col)
}

func phSpearHead(m *Mesh, base, dir V3, L float64, col, bind RGB) {
	d := dir.Norm()
	f := FrameAlong(base, base.Add(d), V3{0, 0, 1})
	m.dtBegin(3, DtFacet)
	m.Rod(base.Sub(d.Mul(.03)), base.Add(d.Mul(.02)), .014, .011, 8, bind)
	tip := base.Add(d.Mul(L))
	mid := base.Add(d.Mul(L * .3))
	for _, s := range []float64{-1, 1} {
		e := f.Y.Mul(.026 * s)
		m.Face(col, base, mid.Add(e), tip)
		m.Face(col.Scale(.8), base.Add(f.Z.Mul(.006)), tip, mid.Add(e))
	}
}

func phShieldRound(m *Mesh, c, n V3, r float64, face, rim, boss RGB, emblem RGB) {
	nn := n.Norm()
	m.dtBegin(3, DtArmor)
	prof := [][2]float64{{0, r}, {.12, r * 1.0}, {.25, r * .97}, {.55, r * .82}, {1, 0}}
	m.LatheAxis(c, nn, .04, prof, 22, face, false)
	m.LatheAxis(c.Sub(nn.Mul(.012)), nn, .012, [][2]float64{{0, r}, {1, r}}, 22, face.Scale(.7), true)
	m.Torus(c.Add(nn.Mul(.005)), nn, r, .009, 22, 5, rim)
	m.LatheAxis(c.Add(nn.Mul(.026)), nn, .03, [][2]float64{{0, r * .24}, {.5, r * .2}, {1, 0}}, 12, boss, false)
	if emblem != (RGB{}) {
		f := FrameAlong(c, c.Add(nn), V3{0, 0, 1})
		for k := 0; k < 4; k++ {
			a := float64(k) * math.Pi / 2
			p0 := c.Add(nn.Mul(.03)).Add(f.Y.Mul(math.Cos(a) * r * .3)).Add(f.Z.Mul(math.Sin(a) * r * .3))
			p1 := c.Add(nn.Mul(.018)).Add(f.Y.Mul(math.Cos(a) * r * .85)).Add(f.Z.Mul(math.Sin(a) * r * .85))
			e := f.Y.Mul(-math.Sin(a) * r * .1).Add(f.Z.Mul(math.Cos(a) * r * .1))
			m.Face(emblem, p0.Add(e.Mul(.5)), p1.Add(e), p1.Sub(e), p0.Sub(e.Mul(.5)))
		}
	}
	for k := 0; k < 8; k++ {
		a := float64(k) / 8 * 2 * math.Pi
		f := FrameAlong(c, c.Add(nn), V3{0, 0, 1})
		p := c.Add(nn.Mul(.012)).Add(f.Y.Mul(math.Cos(a) * r * .9)).Add(f.Z.Mul(math.Sin(a) * r * .9))
		m.Stud(p, nn, .007, .006, rim)
	}
}

func phShieldKite(m *Mesh, c, n V3, r float64, face, rim, emblem RGB) {
	nn := n.Norm()
	f := FrameAlong(c, c.Add(nn), V3{0, 0, 1})
	m.dtBegin(3, DtArmor)
	var prof [][2]float64
	for k := 0; k <= 12; k++ {
		a := math.Pi * float64(k) / 12
		prof = append(prof, [2]float64{r * .62 * math.Cos(a), r*.35 + r*.38*math.Sin(a)})
	}
	prof = append(prof, [2]float64{0, -r * 1.25})
	// prof is (y,z) on the shield plane; build curved plate by bending along y
	bend := func(q [2]float64, off float64) V3 {
		return c.Add(f.Y.Mul(q[0])).Add(f.Z.Mul(q[1])).Add(nn.Mul(off - .25*q[0]*q[0]/r))
	}
	ctr := [2]float64{0, r * .1}
	n0 := len(prof)
	for k := 0; k < n0; k++ {
		a, b := prof[k], prof[(k+1)%n0]
		m.Face(face, bend(ctr, .03), bend(a, .02), bend(b, .02))
		m.Face(face.Scale(.7), bend(ctr, 0), bend(b, 0), bend(a, 0))
		m.Face(rim, bend(a, .02), bend(a, 0), bend(b, 0), bend(b, .02))
		mid := [2]float64{(a[0]*.85 + ctr[0]*.15), (a[1]*.85 + ctr[1]*.15)}
		mid2 := [2]float64{(b[0]*.85 + ctr[0]*.15), (b[1]*.85 + ctr[1]*.15)}
		m.Face(rim, bend(a, .022), bend(b, .022), bend(mid2, .026), bend(mid, .026))
	}
	if emblem != (RGB{}) {
		m.Face(emblem, bend([2]float64{0, r * .55}, .035), bend([2]float64{r * .22, r * .1}, .035), bend([2]float64{0, -r * .6}, .035), bend([2]float64{-r * .22, r * .1}, .035))
		m.Face(emblem, bend([2]float64{-r * .4, r * .25}, .034), bend([2]float64{r * .4, r * .25}, .034), bend([2]float64{r * .4, r * .12}, .034), bend([2]float64{-r * .4, r * .12}, .034))
	}
}

func phRifle(m *Mesh, grip, dir V3, L float64, body, metal, accent RGB) {
	d := dir.Norm()
	f := FrameAlong(grip, grip.Add(d), V3{0, 0, 1})
	m.dtBegin(3, DtArmor)
	rc := grip.Add(d.Mul(.04)).Add(f.Z.Mul(.03))
	m.BevelBox(Frame{rc, f.X, f.Y, f.Z}, .085, .018, .025, .006, metal, metal)
	m.Extrude(Frame{grip.Sub(d.Mul(.05)).Add(f.Z.Mul(.03)), f.X, f.Y, f.Z}, [][2]float64{{-.17, -.02}, {-.01, .01}, {-.01, .03}, {-.17, .015}}, -.014, .014, .004, body, body)
	m.Extrude(Frame{grip, f.X, f.Y, f.Z}, [][2]float64{{-.012, .012}, {.018, .012}, {.008, -.05}, {-.02, -.046}}, -.011, .011, .003, body, body)
	m.Extrude(Frame{grip.Add(d.Mul(.07)), f.X, f.Y, f.Z}, [][2]float64{{-.012, .012}, {.018, .012}, {.03, -.06}, {.0, -.062}}, -.01, .01, .003, metal.Scale(.7), metal.Scale(.7))
	m.BevelBox(Frame{rc.Add(d.Mul(.13)), f.X, f.Y, f.Z}, .06, .016, .016, .005, body, body)
	m.Tube(rc.Add(d.Mul(.08)), rc.Add(d.Mul(L)), .007, 8, metal.Scale(.6))
	m.Tube(rc.Add(d.Mul(L-.03)), rc.Add(d.Mul(L+.01)), .011, 8, metal.Scale(.5))
	m.Tube(rc.Add(f.Z.Mul(.035)).Sub(d.Mul(.03)), rc.Add(f.Z.Mul(.035)).Add(d.Mul(.06)), .012, 10, metal.Scale(.5))
	if accent != (RGB{}) {
		m.Glow(accent, rc.Add(f.Z.Mul(.026)).Add(f.Y.Mul(.0185)).Sub(d.Mul(.06)), rc.Add(f.Z.Mul(.026)).Add(f.Y.Mul(.0185)).Add(d.Mul(.06)), rc.Add(f.Z.Mul(.016)).Add(f.Y.Mul(.0185)).Add(d.Mul(.06)), rc.Add(f.Z.Mul(.016)).Add(f.Y.Mul(.0185)).Sub(d.Mul(.06)))
	}
}

func phStaff(m *Mesh, grip V3, top V3, wood, cap, glow RGB) {
	phPole(m, v3(grip.X+.01, grip.Y, .02), top, .012, wood)
	m.dtBegin(3, DtArmor)
	for k := 0; k < 4; k++ {
		a := float64(k) * math.Pi / 2
		m.Rod(top.Add(v3(0, 0, -.02)), top.Add(v3(.035*math.Cos(a), .035*math.Sin(a), .06)), .006, .004, 6, cap)
	}
	dtBlobAt(m, top.Add(v3(0, 0, .055)), .03, .03, .03, 12, glow)
	p := m.cur
	for i := len(p.F) - 1; i >= 0 && i >= len(p.F)-80; i-- {
		if p.F[i].C == glow {
			p.F[i].Glow = true
		}
	}
}

func phAxe(m *Mesh, grip, dir V3, L float64, haft, head RGB) {
	d := dir.Norm()
	f := FrameAlong(grip, grip.Add(d), V3{0, 0, 1})
	phPole(m, grip.Sub(d.Mul(.08)), grip.Add(d.Mul(L)), .014, haft)
	h := grip.Add(d.Mul(L - .05))
	m.dtBegin(3, DtFacet)
	var prof [][2]float64
	for k := 0; k <= 8; k++ {
		a := -.9 + 1.8*float64(k)/8
		prof = append(prof, [2]float64{.05 + .1*math.Cos(a), .12 * math.Sin(a)})
	}
	prof = append(prof, [2]float64{.02, .03}, [2]float64{.02, -.03})
	fr := Frame{h, f.Z, f.Y, f.X}
	m.Extrude(Frame{fr.O, f.Y.Mul(-1), f.Z, f.X}, prof, -.008, .008, .003, head, head.Scale(1.1))
}

func publicHDGlow(m *Mesh, n int) {
	p := m.cur
	for i := len(p.F) - 1; i >= 0 && i >= len(p.F)-n; i-- {
		p.F[i].Glow = true
	}
}

// phMaterials assigns surface materials from the part kind: organic parts are
// cloth (skin stays flat), armour and facet parts are metal.
func phMaterials(m *Mesh, p phPal) {
	fur := hexc(0xddd5c4)
	for _, pt := range m.Parts {
		for i := range pt.F {
			f := &pt.F[i]
			if f.Glow {
				continue
			}
			switch {
			case f.C == p.skin || f.C == p.skin.Scale(.9) || f.C == p.skin.Scale(.82) || f.C == p.skin.Scale(.92):
				f.M = MatFlat
			case pt.Crease == DtOrganic && (f.C == fur || f.C.R > .8 && f.C.G > .78 && f.C.B > .7):
				f.M = MatFur
			case pt.Crease == DtOrganic:
				f.M = MatCloth
			default:
				f.M = MatMetal
			}
		}
	}
}
