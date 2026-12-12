package main

import (
	"math"
	"sync"
)

// 세르니아 연방 (faction key "synod"): every unit is an octopus-like cephalopod or a living
// shell craft flown by one (2026-12 instruction). Infantry stand upright on four leg
// tentacles under a tall mantle with two large slit-pupil eyes, two arm tentacles holding the
// weapon; vehicles are cuttlefish sleds, nautilus-shell tanks and tentacle walkers; aircraft
// are squids flying mantle first with trailing tentacles; capitals are ribbed nautilus-squid
// hulls. Drawn in code (no baked pack) in the faction palette; publicUnitModel normalises the
// size from the resting pose, so the walk/attack sway does not make a unit pulse.

func publicSernia(su *SFUnit) bool {
	return su != nil && su.f != nil && su.f.Key == "synod"
}

type serniaKit struct {
	skin, belly, shell, dark, glow, eye, pupil, metal, band RGB
	walk, atk                                               float64
}

func serniaKitFor(c *SFCtx) serniaKit {
	skin := c.Main.Mix(hexc(0xc0607f), .35)
	return serniaKit{
		skin:  skin,
		belly: skin.Mix(hexc(0xf2d6e0), .45),
		shell: c.Sec.Mix(hexc(0xd8b98c), .45),
		dark:  c.Dark,
		glow:  c.Glow,
		eye:   hexc(0xffcf5a),
		pupil: hexc(0x1a1020),
		metal: c.Metal.Mix(hexc(0x7a8a96), .3),
		band:  c.PC.Mix(c.Acc, .25),
		walk:  c.Walk,
		atk:   c.Atk,
	}
}

var (
	serniaRest   = map[string][2]V3{}
	serniaRestMu sync.Mutex
)

var serniaFit = map[string][2]V3{}

// serniaDraw draws the cephalopod model and fits it, with one uniform scale, into the bounds of
// the faction's previous model of the same unit, so sizes, rings and footprints stay as they were.
func serniaDraw(m *Mesh, c *SFCtx) {
	serniaRestMu.Lock()
	old, ok := serniaFit[c.U.Key]
	serniaRestMu.Unlock()
	if !ok {
		c0 := *c
		c0.Anim, c0.Frame, c0.Walk, c0.Atk, c0.Fight = 0, 0, 0, 0, false
		t := NewMesh()
		publicUnitModelStd(t, &c0)
		lo, hi := meshBounds(t)
		if dim, ok := publicForms[publicFormKey{'u', c.U.ID, 0}]; ok { // the old model was drawn stretched by its form
			lo, hi = publicScalePoint(lo, dim.factor), publicScalePoint(hi, dim.factor)
		}
		old = [2]V3{lo, hi}
		serniaRestMu.Lock()
		serniaFit[c.U.Key] = old
		serniaRestMu.Unlock()
	}
	publicSerniaModel(m, c)
	lo, hi := serniaRestBounds(c)
	od, nd := old[1].Sub(old[0]), hi.Sub(lo)
	if nd.X <= 0 || nd.Y <= 0 || nd.Z <= 0 || od.X <= 0 || od.Y <= 0 || od.Z <= 0 {
		return
	}
	s := math.Cbrt(od.X / nd.X * od.Y / nd.Y * od.Z / nd.Z)
	s = math.Min(s, 1.3*math.Min(od.X/nd.X, math.Min(od.Y/nd.Y, od.Z/nd.Z)))
	ocx, ocy := (old[0].X+old[1].X)/2, (old[0].Y+old[1].Y)/2
	ncx, ncy := (lo.X+hi.X)/2, (lo.Y+hi.Y)/2
	m.Transform(func(a V3) V3 {
		return v3(ocx+(a.X-ncx)*s, ocy+(a.Y-ncy)*s, old[0].Z+(a.Z-lo.Z)*s)
	})
}

// serniaRestBounds: the bounds of the resting pose, used to size the unit.
func serniaRestBounds(c *SFCtx) (V3, V3) {
	serniaRestMu.Lock()
	defer serniaRestMu.Unlock()
	if b, ok := serniaRest[c.U.Key]; ok {
		return b[0], b[1]
	}
	c0 := *c
	c0.Anim, c0.Frame, c0.Walk, c0.Atk, c0.Fight = 0, 0, 0, 0, false
	t := NewMesh()
	publicSerniaModel(t, &c0)
	lo, hi := meshBounds(t)
	serniaRest[c.U.Key] = [2]V3{lo, hi}
	return lo, hi
}

// serniaCurve: a smooth path through the control points (Catmull-Rom).
func serniaCurve(ctrl []V3, per int) []V3 {
	var pts []V3
	for i := 0; i+1 < len(ctrl); i++ {
		p0, p1, p2, p3 := ctrl[max(i-1, 0)], ctrl[i], ctrl[i+1], ctrl[min(i+2, len(ctrl)-1)]
		for k := 0; k < per; k++ {
			t := float64(k) / float64(per)
			t2, t3 := t*t, t*t*t
			pts = append(pts, p0.Mul(-.5*t3+t2-.5*t).Add(p1.Mul(1.5*t3-2.5*t2+1)).Add(p2.Mul(-1.5*t3+2*t2+.5*t)).Add(p3.Mul(.5*t3-.5*t2)))
		}
	}
	return append(pts, ctrl[len(ctrl)-1])
}

// serniaTentacle draws a tapering tentacle through ctrl with a row of pale suckers.
func serniaTentacle(m *Mesh, k serniaKit, ctrl []V3, r0 float64) {
	pts := serniaCurve(ctrl, 3)
	rvTubeR(m, pts, func(t float64) float64 { return r0 * (1 - .82*t) }, 7, k.skin, true)
	for i := 2; i < len(pts)-2; i += 2 {
		t := float64(i) / float64(len(pts)-1)
		p := pts[i].Add(v3(0, 0, -r0*(1-.82*t)*.7))
		m.Sphere(p.X, p.Y, p.Z, r0*(1-.82*t)*.32, 5, k.belly)
	}
}

// serniaEyes: two large golden eyes with dark horizontal slit pupils, looking along +X.
func serniaEyes(m *Mesh, k serniaKit, x, y, z, r float64) {
	for _, s := range []float64{-1, 1} {
		m.Sphere(x, s*y, z, r, 8, k.eye)
		m.Box(x+r*.78, s*y-r*.55, z-r*.16, x+r*1.02, s*y+r*.55, z+r*.16, k.pupil, k.pupil)
	}
}

// serniaMantle: the tall head-and-mantle of an octopoid, from the neck at base to the crown.
func serniaMantle(m *Mesh, k serniaKit, base, crown V3, r float64) {
	m.Ellipsoid(base, crown, r, 12, k.skin)
	// darker mottled crown and a pale throat
	d := crown.Sub(base)
	m.Ellipsoid(base.Add(d.Mul(.55)).Add(v3(-r*.12, 0, 0)), crown.Add(v3(-r*.05, 0, r*.02)), r*.86, 10, k.skin.Mix(k.dark, .28))
	m.Ellipsoid(base.Add(v3(r*.3, 0, -r*.1)), base.Add(d.Mul(.35)).Add(v3(r*.32, 0, 0)), r*.62, 8, k.belly)
}

func publicSerniaModel(m *Mesh, c *SFCtx) {
	m.ZBuf = true
	m.Begin(1)
	m.SetMat(MatSkin)
	k := serniaKitFor(c)
	r := RTrooper
	fly, ship := false, false
	if c.U != nil {
		r = c.U.Role
		fly = c.U.Fly || c.U.U != nil && c.U.U.Fly
		ship = c.U.U != nil && c.U.U.Cat == "ship"
	}
	switch {
	case ship:
		serniaBoat(m, k, r)
	case r == RCapital || r == RSuper && fly:
		serniaCapital(m, k, c)
	case r == RAirTrans || r == RTrader:
		serniaCarrier(m, k, fly)
	case fly && r != RMedic:
		serniaSquid(m, k, r)
	case r == RHerd:
		serniaCritter(m, k)
	case r == RSuper:
		serniaKraken(m, k)
	case r == RTank || r == RAssault || r == RArtillery || r == RMobileAA:
		serniaNautilusTank(m, k, r)
	case r == RWalker:
		serniaWalker(m, k)
	case r == RLightVeh || r == RMounted || r == RScout && c.U != nil && c.U.U != nil && c.U.U.Cat != "infantry" && c.U.U.Cat != "archer":
		serniaSled(m, k, r)
	default:
		serniaTrooper(m, k, c, r, fly)
	}
}

// serniaTrooper: an upright octopoid soldier.
func serniaTrooper(m *Mesh, k serniaKit, c *SFCtx, r Role, floating bool) {
	lift := 0.
	if floating {
		lift = .18
	}
	heavy := r == RHeavyInf || r == RAntiArmor || r == RLeader
	bulk := 1.
	if heavy {
		bulk = 1.18
	}
	hip := .40 + lift
	// four leg tentacles, stepping in two pairs
	for i, a := range []float64{.75, 2.35, 3.95, 5.5} {
		ca, sa := math.Cos(a), math.Sin(a)
		step := .07 * k.walk
		if i%2 == 1 {
			step = -step
		}
		lift2 := math.Max(0, step) * .6
		foot := v3(ca*.27+step, sa*.27, lift+lift2)
		serniaTentacle(m, k, []V3{
			v3(ca*.06, sa*.06, hip),
			v3(ca*.16+step*.5, sa*.16, hip-.17),
			foot.Add(v3(0, 0, .03)),
			foot.Add(v3(ca*.1, sa*.1, .07)),
		}, .045*bulk)
	}
	// mantle leans back a little; eyes at the front of the head
	base := v3(0, 0, hip+.02)
	crown := v3(-.12, 0, hip+.66*bulk)
	serniaMantle(m, k, base, crown, .17*bulk)
	serniaEyes(m, k, .12*bulk, .075*bulk, hip+.25, .052*bulk)
	// harness band in the player colour
	m.SetMat(MatMetal)
	m.Torus(v3(0, 0, hip+.06), v3(0, 0, 1), .15*bulk, .022, 12, 5, k.band)
	if heavy { // shell plates over the mantle
		m.Ellipsoid(v3(-.04, 0, hip+.12), v3(-.16, 0, hip+.62*bulk), .155*bulk, 10, k.shell)
		for _, s := range []float64{-1, 1} {
			m.Ellipsoid(v3(.02, s*.15, hip+.1), v3(-.02, s*.17, hip+.24), .07, 8, k.shell)
		}
	}
	m.SetMat(MatSkin)
	// two arm tentacles curl forward around the weapon
	recoil := -.04 * k.atk
	gunZ := hip + .12
	for _, s := range []float64{-1, 1} {
		serniaTentacle(m, k, []V3{
			v3(.05, s*.11, hip+.12), v3(.14, s*.15, hip+.06), v3(.22+recoil, s*.07, gunZ), v3(.27+recoil, s*.02, gunZ+.02),
		}, .035*bulk)
	}
	m.SetMat(MatMetal)
	switch r {
	case RWorker: // a claw tool and a tank on the back
		m.Rod(v3(.18, 0, gunZ), v3(.34, 0, gunZ-.04), .02, .015, 6, k.metal)
		m.Cone(.34, 0, gunZ-.08, .08, .035, 6, k.band)
		m.Cylinder(-.24, 0, hip+.1, .26, .06, 8, k.metal)
	case RMedic: // a floating healer: halo ring and a glowing bulb
		m.Torus(v3(-.06, 0, hip+.8), v3(0, 0, 1), .11, .015, 12, 4, k.glow)
		m.GlowDot(k.glow, v3(.3, 0, gunZ), .05+.02*k.atk)
	case RAntiArmor, RSniper: // a long tube launcher over the shoulder
		m.Rod(v3(-.12, .14, gunZ+.16), v3(.46+recoil, .12, gunZ+.2), .045, .04, 8, k.metal)
		m.GlowDot(k.glow, v3(.48+recoil, .12, gunZ+.2), .035+.03*k.atk)
	case RSuicide: // a glowing sac on the back
		m.Sphere(-.2, 0, hip+.3, .12, 8, k.glow.Mix(k.skin, .3))
		m.GlowDot(k.glow, v3(-.22, 0, hip+.32), .08)
	default: // a coral-shaped energy rifle
		m.Rod(v3(.12+recoil, 0, gunZ), v3(.44+recoil, 0, gunZ+.03), .028, .022, 7, k.metal)
		m.Ellipsoid(v3(.16+recoil, 0, gunZ-.01), v3(.28+recoil, 0, gunZ+.01), .04, 7, k.shell)
		m.GlowDot(k.glow, v3(.46+recoil, 0, gunZ+.03), .025+.03*k.atk)
	}
	m.SetMat(MatSkin)
	switch r {
	case RElite, RCaster, RHero, RDuelist: // a crest of fins on the crown
		for i := 0; i < 3; i++ {
			x := -.06 - .06*float64(i)
			publicFin(m, v3(x, 0, hip+.6*bulk-.04*float64(i)), v3(x-.06, 0, hip+.78*bulk-.04*float64(i)), v3(x+.04, 0, hip+.58*bulk), .01, k.band)
		}
	case RLeader: // a fin cape and a glowing diadem
		m.Face(k.band, v3(-.12, -.16, hip+.4), v3(-.32, -.22, hip), v3(-.32, .22, hip), v3(-.12, .16, hip+.4))
		m.Face(k.band, v3(-.12, .16, hip+.4), v3(-.32, .22, hip), v3(-.32, -.22, hip), v3(-.12, -.16, hip+.4))
		m.Torus(v3(-.1, 0, hip+.5*bulk), v3(.3, 0, 1), .12*bulk, .018, 12, 4, k.glow)
	}
}

// serniaSled: a cuttlefish hover sled with a rippling fin skirt and a pilot under a dome.
func serniaSled(m *Mesh, k serniaKit, r Role) {
	L := 1.
	if r == RMounted || r == RScout {
		L = .8
	}
	z := .3
	m.Ellipsoid(v3(-.6*L, 0, z), v3(.6*L, 0, z), .26*L, 12, k.shell)
	m.Ellipsoid(v3(-.5*L, 0, z+.06), v3(.5*L, 0, z+.1), .2*L, 10, k.skin)
	// rippling side fins
	n := 8
	for _, s := range []float64{-1, 1} {
		for i := 0; i < n; i++ {
			x0, x1 := -.5*L+L*float64(i)/float64(n), -.5*L+L*float64(i+1)/float64(n)
			w0 := .05 * math.Sin(float64(i)*1.3+k.walk*2)
			w1 := .05 * math.Sin(float64(i+1)*1.3+k.walk*2)
			p := []V3{v3(x0, s*.22*L, z), v3(x1, s*.22*L, z), v3(x1, s*.38*L, z+w1), v3(x0, s*.38*L, z+w0)}
			m.Face(k.belly, p...)
			m.Face(k.belly, p[3], p[2], p[1], p[0])
		}
	}
	// pilot head in a glass dome
	serniaEyes(m, k, .2*L, .05, z+.28, .04)
	m.Sphere(.12*L, 0, z+.26, .1, 8, k.skin)
	m.SetMat(MatGlass)
	m.Dome(.12*L, 0, z+.18, .16, .2, 10, k.glow.Mix(hexc(0xffffff), .5))
	m.SetMat(MatSkin)
	// trailing tentacles under the stern
	for _, y := range []float64{-.12, -.04, .04, .12} {
		sw := .05 * math.Sin(k.walk*2+y*20)
		serniaTentacle(m, k, []V3{v3(-.5*L, y, z-.05), v3(-.7*L, y*1.3+sw, z-.15), v3(-.9*L, y*1.5-sw, z-.18)}, .035)
	}
	m.SetMat(MatMetal)
	m.Rod(v3(.25*L, .18, z+.1), v3(.7*L, .18, z+.12), .03, .025, 7, k.metal)
	m.Rod(v3(.25*L, -.18, z+.1), v3(.7*L, -.18, z+.12), .03, .025, 7, k.metal)
	m.GlowDot(k.glow, v3(.72*L, .18, z+.12), .03+.03*k.atk)
	m.GlowDot(k.glow, v3(.72*L, -.18, z+.12), .03+.03*k.atk)
	for _, x := range []float64{-.3, 0, .3} {
		m.GlowDot(k.glow, v3(x*L, 0, z-.24*L), .05)
	}
}

// serniaShell: a coiled nautilus shell in the XZ plane (centre cx, cz, outer radius R), its
// opening at the bottom front: a tube winding inward along a shrinking spiral, with ribs.
func serniaShell(m *Mesh, k serniaKit, cx, cz, R float64, n int) {
	var pts []V3
	steps := n * 3
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		a := t * 2.3 * math.Pi
		rho := R * .62 * math.Pow(1-t, 1.15)
		pts = append(pts, v3(cx-rho*math.Sin(a)+R*.12*(1-t), 0, cz-rho*math.Cos(a)))
	}
	rad := func(t float64) float64 { return R * (.42*math.Pow(1-t, 1.1) + .03) }
	rvTubeR(m, pts, rad, 12, k.shell, true)
	for i := 2; i < len(pts)-3; i += 3 { // growth ribs
		t := float64(i) / float64(len(pts)-1)
		d := pts[i+1].Sub(pts[i-1]).Norm()
		m.Torus(pts[i], d, rad(t)*1.02, rad(t)*.08+.004, 12, 3, k.shell.Mix(k.dark, .3))
		if R > .8 { // glowing pores along the big shells
			m.GlowDot(k.glow, pts[i].Add(v3(0, rad(t)*.98, 0)), .04)
			m.GlowDot(k.glow, pts[i].Add(v3(0, -rad(t)*.98, 0)), .04)
		}
	}
	m.Sphere(pts[0].X+R*.05, 0, pts[0].Z, rad(0)*.8, 10, k.dark)
}

// serniaNautilusTank: a nautilus shell on curling tentacle treads with a pilot in the opening.
func serniaNautilusTank(m *Mesh, k serniaKit, r Role) {
	serniaShell(m, k, -.15, .55, .5, 9)
	// hood and eyes in the opening
	m.Ellipsoid(v3(.05, 0, .28), v3(.4, 0, .42), .2, 10, k.skin)
	serniaEyes(m, k, .3, .11, .48, .06)
	// eight tentacles reach forward and down as treads
	for i := 0; i < 8; i++ {
		s := 1.
		if i%2 == 1 {
			s = -1
		}
		j := float64(i / 2)
		y := s * (.08 + .07*j)
		ph := k.walk * .08 * s
		serniaTentacle(m, k, []V3{v3(.25, y, .25), v3(.45+ph, y*1.6, .1), v3(.6-.06*j+ph, y*1.9, .02), v3(.66-.06*j, y*2.1, .07)}, .05)
	}
	m.SetMat(MatMetal)
	recoil := -.08 * k.atk
	switch r {
	case RMobileAA: // twin upward-angled spines
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(-.05, s*.12, .9), v3(.25+recoil, s*.12, 1.35), .04, .03, 7, k.metal)
			m.GlowDot(k.glow, v3(.26+recoil, s*.12, 1.37), .04+.03*k.atk)
		}
	case RArtillery: // a long coral barrel on top of the shell
		m.Rod(v3(-.3, 0, 1.0), v3(.6+recoil, 0, 1.3), .07, .05, 8, k.metal)
		m.GlowDot(k.glow, v3(.62+recoil, 0, 1.31), .05+.04*k.atk)
	default: // a heavy bio-cannon
		m.Rod(v3(-.1, 0, .95), v3(.7+recoil, 0, 1.0), .08, .06, 8, k.metal)
		m.Torus(v3(.35+recoil, 0, .98), v3(1, 0, 0), .09, .02, 10, 4, k.band)
		m.GlowDot(k.glow, v3(.72+recoil, 0, 1.0), .06+.04*k.atk)
	}
	m.Torus(v3(-.15, 0, .55), v3(0, 1, 0), .46, .025, 18, 4, k.band)
}

// serniaWalker: a bulbous octopoid body high on six long stepping legs.
func serniaWalker(m *Mesh, k serniaKit) {
	z := 1.0
	for i := 0; i < 6; i++ {
		a := float64(i)/6*2*math.Pi + .5
		ca, sa := math.Cos(a), math.Sin(a)
		step := .12 * k.walk
		if i%2 == 1 {
			step = -step
		}
		foot := v3(ca*.75+step, sa*.75, math.Max(0, step)*.5)
		serniaTentacle(m, k, []V3{v3(ca*.15, sa*.15, z-.1), v3(ca*.45+step*.5, sa*.45, z+.1), v3(ca*.68+step, sa*.68, .4), foot, foot.Add(v3(ca*.08, sa*.08, .05))}, .07)
	}
	serniaMantle(m, k, v3(0, 0, z-.15), v3(-.25, 0, z+.75), .32)
	serniaEyes(m, k, .25, .14, z+.25, .08)
	m.SetMat(MatMetal)
	m.Torus(v3(0, 0, z-.02), v3(0, 0, 1), .3, .035, 14, 5, k.band)
	recoil := -.06 * k.atk
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(.0, s*.3, z+.05), v3(.55+recoil, s*.3, z+.08), .05, .04, 7, k.metal)
		m.GlowDot(k.glow, v3(.57+recoil, s*.3, z+.08), .04+.03*k.atk)
	}
}

// serniaKraken: the super unit: a huge nautilus with a crown of ten tentacles and glowing ridges.
func serniaKraken(m *Mesh, k serniaKit) {
	serniaShell(m, k, -.3, 1.0, .95, 11)
	m.Ellipsoid(v3(.0, 0, .45), v3(.7, 0, .75), .38, 12, k.skin)
	serniaEyes(m, k, .55, .22, .85, .11)
	for i := 0; i < 10; i++ {
		s := 1.
		if i%2 == 1 {
			s = -1
		}
		j := float64(i / 2)
		y := s * (.1 + .1*j)
		ph := .1 * math.Sin(k.walk*2+j)
		serniaTentacle(m, k, []V3{v3(.5, y, .4), v3(.85+ph, y*1.7, .2), v3(1.1-.08*j, y*2.2+ph, .03), v3(1.25-.1*j, y*2.5, .15)}, .09)
	}
	m.SetMat(MatMetal)
	recoil := -.1 * k.atk
	for _, s := range []float64{-1, 0, 1} {
		m.Rod(v3(-.5, s*.3, 1.95-.25*math.Abs(s)), v3(.55+recoil, s*.3, 2.0-.25*math.Abs(s)), .1, .08, 8, k.metal)
		m.GlowDot(k.glow, v3(.57+recoil, s*.3, 2.0-.25*math.Abs(s)), .08+.05*k.atk)
	}
}

// serniaSquid: a squid flying mantle first: fins at the nose, eyes at the head, tentacles trailing.
func serniaSquid(m *Mesh, k serniaKit, r Role) {
	L, R := 1.0, .17
	switch r {
	case RGunship, RBomber:
		L, R = 1.1, .22
	}
	m.Ellipsoid(v3(-.15*L, 0, 0), v3(.75*L, 0, 0), R, 12, k.skin)
	m.Ellipsoid(v3(.2*L, 0, R*.4), v3(.7*L, 0, R*.35), R*.7, 10, k.skin.Mix(k.dark, .25))
	// arrow fins at the nose
	for _, s := range []float64{-1, 1} {
		p := []V3{v3(.45*L, s*R*.8, 0), v3(.8*L, s*R*.3, 0), v3(.62*L, s*(R+.3*L), .02*k.walk)}
		m.Face(k.belly, p...)
		m.Face(k.belly, p[2], p[1], p[0])
	}
	// head with eyes, behind the mantle
	m.Ellipsoid(v3(-.32*L, 0, 0), v3(-.1*L, 0, 0), R*.85, 10, k.skin)
	for _, s := range []float64{-1, 1} {
		m.Sphere(-.2*L, s*R*.72, R*.15, R*.38, 8, k.eye)
		m.Sphere(-.2*L, s*R*1.02, R*.15, R*.16, 6, k.pupil)
	}
	// trailing tentacles
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		y, z := math.Cos(a)*R*.5, math.Sin(a)*R*.5
		sw := .05 * math.Sin(k.walk*2+float64(i))
		serniaTentacle(m, k, []V3{v3(-.3*L, y, z), v3(-.55*L, y*1.4+sw, z*1.4), v3(-.8*L, y*1.6-sw, z*1.5+sw), v3(-1.0*L, y*1.5, z*1.4)}, .04)
	}
	m.SetMat(MatMetal)
	m.Torus(v3(.05*L, 0, 0), v3(1, 0, 0), R*1.02, .02, 12, 4, k.band)
	for _, s := range []float64{-1, 1} {
		y := s * R * 1.15
		m.Rod(v3(.0, y, -R*.4), v3(.5*L, y, -R*.4), .035, .03, 7, k.metal)
		m.GlowDot(k.glow, v3(.52*L, y, -R*.4), .03+.03*k.atk)
	}
	if r == RGunship || r == RBomber {
		m.Ellipsoid(v3(.0, 0, -R*.9), v3(.4*L, 0, -R*.9), R*.45, 8, k.shell)
		m.GlowDot(k.glow, v3(.2*L, 0, -R*1.3), .05)
	}
}

// serniaCarrier: a broad cuttlefish with a cargo pouch, tentacles hanging below.
func serniaCarrier(m *Mesh, k serniaKit, fly bool) {
	z := .5
	if !fly {
		z = .35
	}
	m.Ellipsoid(v3(-.7, 0, z), v3(.7, 0, z), .3, 12, k.skin)
	m.Ellipsoid(v3(-.5, 0, z-.15), v3(.5, 0, z-.15), .26, 10, k.shell)
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 6; i++ {
			x0, x1 := -.6+1.2*float64(i)/6, -.6+1.2*float64(i+1)/6
			w0, w1 := .05*math.Sin(float64(i)+k.walk*2), .05*math.Sin(float64(i+1)+k.walk*2)
			p := []V3{v3(x0, s*.26, z), v3(x1, s*.26, z), v3(x1, s*.48, z+w1), v3(x0, s*.48, z+w0)}
			m.Face(k.belly, p...)
			m.Face(k.belly, p[3], p[2], p[1], p[0])
		}
	}
	serniaEyes(m, k, .62, .14, z+.08, .07)
	for i := 0; i < 6; i++ {
		y := -.2 + .08*float64(i)
		sw := .04 * math.Sin(k.walk*2+float64(i))
		serniaTentacle(m, k, []V3{v3(.5, y, z-.2), v3(.6+sw, y*1.2, z-.4), v3(.55, y*1.3+sw, z-.5)}, .035)
	}
	m.SetMat(MatMetal)
	m.Torus(v3(0, 0, z-.15), v3(1, 0, 0), .27, .025, 12, 4, k.band)
	for _, x := range []float64{-.35, 0, .35} {
		m.GlowDot(k.glow, v3(x, .27, z-.1), .035)
		m.GlowDot(k.glow, v3(x, -.27, z-.1), .035)
	}
}

// serniaCapital: a ribbed nautilus-squid hull with rows of glowing ports and trailing tentacles.
func serniaCapital(m *Mesh, k serniaKit, c *SFCtx) {
	L := 2.0
	m.Ellipsoid(v3(-.6*L, 0, 0), v3(.6*L, 0, 0), .42, 14, k.shell)
	m.Ellipsoid(v3(-.3*L, 0, .2), v3(.55*L, 0, .25), .3, 12, k.skin)
	m.SetMat(MatMetal)
	for i := 0; i < 7; i++ {
		x := -.5*L + L*float64(i)/7
		rad := .43 * math.Sqrt(math.Max(.05, 1-math.Pow(x/(.6*L), 2)))
		m.Torus(v3(x, 0, 0), v3(1, 0, 0), rad, .03, 14, 4, k.band.Mix(k.shell, .4))
		m.GlowDot(k.glow, v3(x, rad*.9, .05), .035)
		m.GlowDot(k.glow, v3(x, -rad*.9, .05), .035)
	}
	m.SetMat(MatSkin)
	// coiled shell crest on top
	serniaShell(m, k, -.25*L, .55, .32, 7)
	// fins and tentacles
	for _, s := range []float64{-1, 1} {
		p := []V3{v3(.3*L, s*.35, 0), v3(.62*L, s*.15, 0), v3(.45*L, s*.85, .04*k.walk)}
		m.Face(k.belly, p...)
		m.Face(k.belly, p[2], p[1], p[0])
	}
	serniaEyes(m, k, -.62*L, .2, .05, .09)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		y, z := math.Cos(a)*.22, math.Sin(a)*.22
		sw := .06 * math.Sin(k.walk*2+float64(i))
		serniaTentacle(m, k, []V3{v3(-.6*L, y, z), v3(-.8*L, y*1.4+sw, z*1.3), v3(-1.0*L, y*1.6-sw, z*1.4), v3(-1.2*L, y*1.5, z*1.3)}, .07)
	}
	m.SetMat(MatMetal)
	recoil := -.06 * k.atk
	for _, x := range []float64{-.1 * L, .25 * L} {
		m.Rod(v3(x, 0, .5), v3(x+.35+recoil, 0, .55), .05, .04, 7, k.metal)
		m.GlowDot(k.glow, v3(x+.36+recoil, 0, .55), .04+.03*k.atk)
	}
	_ = c
}

// serniaBoat: a nautilus shell riding the water, tentacles paddling beside it.
func serniaBoat(m *Mesh, k serniaKit, r Role) {
	L := 1.0
	if r == RTransport {
		L = 1.4
	}
	m.Ellipsoid(v3(-.55*L, 0, .12), v3(.55*L, 0, .12), .26, 12, k.shell)
	serniaShell(m, k, -.25*L, .42, .22*L, 7)
	serniaEyes(m, k, .45*L, .1, .26, .05)
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 2; i++ {
			x := .15*L - .3*L*float64(i)
			sw := .06 * math.Sin(k.walk*2+float64(i)*2)
			serniaTentacle(m, k, []V3{v3(x, s*.2, .12), v3(x+sw, s*.4, .05), v3(x-sw, s*.5, .0)}, .04)
		}
	}
	m.SetMat(MatMetal)
	m.Torus(v3(0, 0, .14), v3(0, 0, 1), .3*L, .02, 14, 4, k.band)
}

// serniaCritter: the grazing livestock: a small eight-armed octopus creature.
func serniaCritter(m *Mesh, k serniaKit) {
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		w := .04 * math.Sin(k.walk*2+float64(i))
		serniaTentacle(m, k, []V3{v3(ca*.08, sa*.08, .18), v3(ca*.22+w, sa*.22, .05), v3(ca*.34, sa*.34+w, .02), v3(ca*.4, sa*.4, .07)}, .04)
	}
	m.Ellipsoid(v3(.0, 0, .12), v3(-.18, 0, .48), .17, 10, k.skin.Mix(hexc(0xd9826a), .3))
	serniaEyes(m, k, .1, .07, .26, .045)
}
