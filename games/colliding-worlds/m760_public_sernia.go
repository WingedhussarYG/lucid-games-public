package main

import (
	"math"
	"sync"
)

// 세르니아 연방 (faction key "synod"), style "흑요 함대" (Obsidian Armada, chosen 2026-12-12):
// a cool, precise cephalopod armada, living tissue 3 : machine 7. Blue-grey skin, obsidian-gloss
// hulls with titanium trims and violet seam light. Infantry are sapient squibbon-like
// cephalopods (forward binocular eyes with heavy lids, a tall mantle rising up and back, two long
// arms with finger-like sucker tips, short arms to stand on) in layered armour plates; heavy
// walkers are megasquid-like (columnar legs, plated skin, long grasping tentacles); armour and
// aircraft are mostly sleek squid/cuttlefish-hulled machines with tentacle manipulators and
// cable tentacles; the super weapon is a squid-shaped floating platform with a spiral lance.
// The hulls use swept blade sections with glowing seams as an original Sernian style.
// Drawn in code (no baked pack); serniaDraw fits each model into the bounds of the faction's
// previous model of the same unit, so footprints, rings and flight heights stay as they were.
// Buildings: m760_public_sernia_bld.go.

func publicSernia(su *SFUnit) bool {
	return su != nil && su.f != nil && su.f.Key == "synod"
}

type serniaKit struct {
	skin, spot, belly, iris, pupil RGB
	armor, armor2, trim, glow, pc  RGB
	line                           RGB // panel lines and recesses
	walk, atk                      float64
}

func serniaPalette(pc RGB) serniaKit {
	if pc == (RGB{}) {
		pc = hexc(0x3a7bd5)
	}
	return serniaKit{
		skin: hexc(0x4a6f7a), spot: hexc(0x132e38), belly: hexc(0xa6bec2),
		iris: hexc(0xa9b9bd), pupil: hexc(0x05080a),
		armor: hexc(0x23272e), armor2: hexc(0x3a424c), trim: hexc(0x9aa6b4), glow: hexc(0xb466ff),
		line: hexc(0x111317), pc: pc,
	}
}

func serniaKitFor(c *SFCtx) serniaKit {
	k := serniaPalette(c.PC)
	k.walk, k.atk = c.Walk, c.Atk
	return k
}

var (
	serniaRest   = map[string][2]V3{}
	serniaFit    = map[string][2]V3{}
	serniaRestMu sync.Mutex
)

// serniaInfantryH: infantry are sized by height from the unit's nominal height H (not from the
// old model, whose heights varied by role): a line squibbon (H .75) stands about 1.1 times as tall
// as other factions' riflemen, as its mantle makes up the upper third of its height; heavier
// squibbons grow with the square root of H, so they stay in one family.
func serniaInfantryH(su *SFUnit) float64 {
	h := .75
	if su != nil && su.H > 0 {
		h = su.H
	}
	return 1.0 * math.Sqrt(math.Max(h, .5)/.75)
}

func serniaInfantry(c *SFCtx) bool {
	if c.U == nil || c.U.U == nil {
		return true
	}
	switch c.U.Role {
	case RWorker, RTrooper, RHeavyInf, RAntiArmor, RSniper, RElite, RSuicide, RLeader, RHero, RMedic:
		return c.U.U.Cat != "vehicle" && c.U.U.Cat != "ship"
	}
	return false
}

// serniaDraw draws the unit and fits it, with one uniform scale, into the bounds of the
// faction's previous model of the same unit, so sizes, rings and footprints stay as they were.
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
	var s float64
	if serniaInfantry(c) {
		s = serniaInfantryH(c.U) / nd.Z
	} else {
		// machines keep the plan size of the old model (its longest horizontal span), so a
		// flat squid hull is not shrunk to match a taller old silhouette; the height may grow
		// by at most a third over the old model's.
		s = math.Max(od.X, od.Y) / math.Max(nd.X, nd.Y)
		s = math.Min(s, 1.35*od.Z/nd.Z)
		s = math.Max(s, math.Cbrt(od.X/nd.X*od.Y/nd.Y*od.Z/nd.Z)*.8)
	}
	pr := serniaProportions(c)
	ocx, ocy := (old[0].X+old[1].X)/2, (old[0].Y+old[1].Y)/2
	ncx, ncy := (lo.X+hi.X)/2, (lo.Y+hi.Y)/2
	m.Transform(func(a V3) V3 {
		return v3(ocx+(a.X-ncx)*s*pr.X, ocy+(a.Y-ncy)*s*pr.Y, old[0].Z+(a.Z-lo.Z)*s*pr.Z)
	})
}

// serniaProportions: per-design corrections after the fit, measured against the same roles of
// the other factions (2026-12-12). The interceptor and the skiff kept the old model's length,
// which already matches other factions' fighters and light vehicles, but their slender hulls
// were much narrower and lower, so they read as smaller units: they are widened and raised
// (length kept; the lowest point stays where it was, so flight heights do not change).
func serniaProportions(c *SFCtx) V3 {
	if c.U == nil {
		return v3(1, 1, 1)
	}
	r := c.U.Role
	fly := c.U.Fly || c.U.U != nil && c.U.U.Fly
	ship := c.U.U != nil && c.U.U.Cat == "ship"
	switch {
	case ship || r == RCapital || r == RSuper || r == RAirTrans || r == RTrader:
	case fly && r == RFighter:
		return v3(1, 1.3, 1.4) // 요격 편대: span of the fins and hull depth
	case !fly && (r == RLightVeh || r == RScout && c.U.U != nil && c.U.U.Cat != "infantry" && c.U.U.Cat != "archer"):
		return v3(1.08, 1.45, 1.55) // 경기동대: hull beam and height
	}
	return v3(1, 1, 1)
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

func publicSerniaModel(m *Mesh, c *SFCtx) {
	m.ZBuf = true
	m.Begin(1)
	m.SetMat(MatSkin)
	k := serniaKitFor(c)
	r := RTrooper
	key := ""
	fly, ship := false, false
	if c.U != nil {
		r, key = c.U.Role, c.U.Key
		fly = c.U.Fly || c.U.U != nil && c.U.U.Fly
		ship = c.U.U != nil && c.U.U.Cat == "ship"
	}
	alt := pubKeySeed(key)%2 == 1 // a second look for a second unit of the same role
	switch {
	case ship:
		serniaBoat(m, k, r == RTransport || r == RNavalHeavy || r == RNaval)
	case r == RCapital:
		serniaArmada(m, k, key == "has_zogu" || alt && key != "has_lize")
	case r == RSuper:
		serniaLancePlatform(m, k)
	case r == RAirTrans:
		serniaPhantom(m, k, true)
	case r == RTrader:
		serniaHauler(m, k, fly)
	case fly && (r == RFighter || r == RBomber && alt):
		serniaInterceptor(m, k)
	case fly && r != RMedic:
		serniaCuttleShip(m, k)
	case r == RHerd:
		serniaGrazer(m, k)
	case r == RWalker:
		serniaMegasquid(m, k)
	case r == RTank || r == RAssault || r == RArtillery || r == RMobileAA:
		serniaHoverTank(m, k, r)
	case r == RMounted:
		serniaJetRider(m, k)
	case r == RLightVeh || r == RScout && c.U != nil && c.U.U != nil && c.U.U.Cat != "infantry" && c.U.U.Cat != "archer":
		serniaSkiff(m, k)
	case r == RLeader:
		serniaSage(m, k, false)
	case r == RHero && (c.U != nil && c.U.Hover || !alt):
		serniaSage(m, k, true)
	case r == RHero:
		serniaHeavy(m, k, 2)
	case r == RAntiArmor:
		serniaHeavy(m, k, 0)
	case r == RHeavyInf:
		serniaHeavy(m, k, 1)
	case r == RMedic:
		serniaMedic(m, k)
	default:
		serniaTrooper(m, k, r, key)
	}
}

// ---------------------------------------------------------------- geometry helpers

func serniaFrame(x, y, z V3) Frame { return Frame{V3{}, x.Norm(), y.Norm(), z.Norm()} }

var serniaAxes = Frame{V3{}, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}

// serniaEll: a tri-axial ellipsoid centred at c with axes f.X/f.Y/f.Z and radii rx, ry, rz.
func serniaEll(m *Mesh, c V3, f Frame, rx, ry, rz float64, n int, col RGB) {
	nl := max(4, n/2)
	P := func(i, j int) V3 {
		lat := -math.Pi/2 + math.Pi*float64(i)/float64(nl)
		lon := 2 * math.Pi * float64(j) / float64(n)
		return c.Add(f.X.Mul(rx * math.Cos(lat) * math.Cos(lon))).Add(f.Y.Mul(ry * math.Cos(lat) * math.Sin(lon))).Add(f.Z.Mul(rz * math.Sin(lat)))
	}
	for i := 0; i < nl; i++ {
		for j := 0; j < n; j++ {
			m.Face(col, P(i, j), P(i, j+1), P(i+1, j+1), P(i+1, j))
		}
	}
}

// serniaRev: a body along base→base+axis with elliptical sections (prof gives the two radii at
// t). It returns a surface sampler (point and outward normal at t, angle a) for decoration.
func serniaRev(m *Mesh, base, axis, up V3, prof func(t float64) (float64, float64), nl, nr int, col RGB) func(t, a float64) (V3, V3) {
	f := FrameAlong(base, base.Add(axis), up)
	L := axis.Len()
	P := func(t, a float64) V3 {
		ry, rz := prof(t)
		return base.Add(f.X.Mul(L * t)).Add(f.Y.Mul(ry * math.Cos(a))).Add(f.Z.Mul(rz * math.Sin(a)))
	}
	for i := 0; i < nl; i++ {
		t0, t1 := float64(i)/float64(nl), float64(i+1)/float64(nl)
		for j := 0; j < nr; j++ {
			a0, a1 := 2*math.Pi*float64(j)/float64(nr), 2*math.Pi*float64(j+1)/float64(nr)
			m.Face(col, P(t0, a0), P(t0, a1), P(t1, a1), P(t1, a0))
		}
	}
	return func(t, a float64) (V3, V3) {
		ry, rz := prof(t)
		n := f.Y.Mul(math.Cos(a) / math.Max(ry, 1e-4)).Add(f.Z.Mul(math.Sin(a) / math.Max(rz, 1e-4))).Norm()
		return P(t, a), n
	}
}

// serniaHermite: smooth interpolation through station values.
func serniaHermite(xs, vs []float64, x float64) float64 {
	n := len(xs)
	if x <= xs[0] {
		return vs[0]
	}
	if x >= xs[n-1] {
		return vs[n-1]
	}
	i := 0
	for i < n-2 && x > xs[i+1] {
		i++
	}
	h := xs[i+1] - xs[i]
	t := (x - xs[i]) / h
	d := func(k int) float64 {
		a, b := max(0, k-1), min(n-1, k+1)
		return (vs[b] - vs[a]) / (xs[b] - xs[a])
	}
	m0, m1 := d(i)*h, d(i+1)*h
	t2, t3 := t*t, t*t*t
	return (2*t3-3*t2+1)*vs[i] + (t3-2*t2+t)*m0 + (-2*t3+3*t2)*vs[i+1] + (t3-t2)*m1
}

// serniaHull: a smooth blade-section hull along F.X: at station x the section is half-width W,
// a crown T above and a keel B below the centre height Z; the sides close to a soft edge
// ((1-u²)^E). Top and bottom take their own colours.
type serniaHull struct {
	F             Frame
	X, W, T, B, Z []float64
	E             float64
}

func (h serniaHull) sec(x float64) (w, t, b, z float64) {
	return math.Max(.002, serniaHermite(h.X, h.W, x)), math.Max(.001, serniaHermite(h.X, h.T, x)), math.Max(.001, serniaHermite(h.X, h.B, x)), serniaHermite(h.X, h.Z, x)
}

func (h serniaHull) at(x, u float64, top bool) V3 {
	w, t, b, z := h.sec(x)
	k := math.Pow(math.Max(0, 1-u*u), h.E)
	if top {
		return h.F.P(x, u*w, z+t*k)
	}
	return h.F.P(x, u*w, z-b*k)
}

func (h serniaHull) draw(m *Mesh, top, bot RGB, nx, nu int) {
	x0, x1 := h.X[0], h.X[len(h.X)-1]
	for i := 0; i < nx; i++ {
		xa, xb := x0+(x1-x0)*float64(i)/float64(nx), x0+(x1-x0)*float64(i+1)/float64(nx)
		for j := 0; j < nu; j++ {
			ua, ub := -1+2*float64(j)/float64(nu), -1+2*float64(j+1)/float64(nu)
			m.Face(top, h.at(xa, ua, true), h.at(xa, ub, true), h.at(xb, ub, true), h.at(xb, ua, true))
			m.Face(bot, h.at(xa, ua, false), h.at(xa, ub, false), h.at(xb, ub, false), h.at(xb, ua, false))
		}
	}
	for _, x := range []float64{x0, x1} { // end caps
		var ring []V3
		for j := 0; j <= nu; j++ {
			ring = append(ring, h.at(x, -1+2*float64(j)/float64(nu), true))
		}
		for j := nu; j >= 0; j-- {
			ring = append(ring, h.at(x, -1+2*float64(j)/float64(nu), false))
		}
		m.Face(bot, ring...)
	}
}

// band: a strip lying on top of the hull along x at section position u (lifted by lift).
func (h serniaHull) band(m *Mesh, u, xa, xb, w, lift float64, col RGB, glow bool, n int) {
	for i := 0; i < n; i++ {
		x0, x1 := xa+(xb-xa)*float64(i)/float64(n), xa+(xb-xa)*float64(i+1)/float64(n)
		a, b := h.at(x0, u, true), h.at(x1, u, true)
		up := h.F.Z.Mul(lift)
		side := h.F.Y.Mul(w)
		p := []V3{a.Add(up).Sub(side), b.Add(up).Sub(side), b.Add(up).Add(side), a.Add(up).Add(side)}
		if glow {
			m.Glow(col, p...)
		} else {
			m.Face(col, p...)
		}
	}
}

// seam: a glowing line along the top of the hull at section position u.
func (h serniaHull) seam(m *Mesh, u, xa, xb, w float64, col RGB) {
	h.band(m, u, xa, xb, w, .004, col, true, 10)
}

// stripe: a painted band (player colour) along the top of the hull at section position u.
func (h serniaHull) stripe(m *Mesh, u, xa, xb, w float64, col RGB) {
	h.band(m, u, xa, xb, w, .003, col, false, 8)
}

// cross: a panel line across the top of the hull at station x, from section ua to ub.
func (h serniaHull) cross(m *Mesh, x, ua, ub, w float64, col RGB) {
	n := 6
	up := h.F.Z.Mul(.0035)
	dx := h.F.X.Mul(w)
	for i := 0; i < n; i++ {
		u0, u1 := ua+(ub-ua)*float64(i)/float64(n), ua+(ub-ua)*float64(i+1)/float64(n)
		a, b := h.at(x, u0, true).Add(up), h.at(x, u1, true).Add(up)
		m.Face(col, a.Sub(dx), b.Sub(dx), b.Add(dx), a.Add(dx))
	}
}

// plate: a raised armour plate following the top of the hull over [xa,xb]×[ua,ub], thickness
// th, with bevelled sides in the edge colour.
func (h serniaHull) plate(m *Mesh, xa, xb, ua, ub, th float64, top, edge RGB) {
	nx, nu := 4, 3
	P := func(i, j int, up bool) V3 {
		x := xa + (xb-xa)*float64(i)/float64(nx)
		u := ua + (ub-ua)*float64(j)/float64(nu)
		p := h.at(x, u, true)
		if up {
			// a slight inset on the top face makes the bevel
			ci, cj := float64(i)/float64(nx)-.5, float64(j)/float64(nu)-.5
			p = p.Add(h.F.X.Mul(-ci * th * .6)).Add(h.F.Y.Mul(-cj * th * .6)).Add(h.F.Z.Mul(th))
		}
		return p
	}
	for i := 0; i < nx; i++ {
		for j := 0; j < nu; j++ {
			m.Face(top, P(i, j, true), P(i, j+1, true), P(i+1, j+1, true), P(i+1, j, true))
		}
	}
	for i := 0; i < nx; i++ {
		m.Face(edge, P(i, 0, false), P(i+1, 0, false), P(i+1, 0, true), P(i, 0, true))
		m.Face(edge, P(i, nu, false), P(i+1, nu, false), P(i+1, nu, true), P(i, nu, true))
	}
	for j := 0; j < nu; j++ {
		m.Face(edge, P(0, j, false), P(0, j+1, false), P(0, j+1, true), P(0, j, true))
		m.Face(edge, P(nx, j, false), P(nx, j+1, false), P(nx, j+1, true), P(nx, j, true))
	}
}

// vents: a row of n intake slots on the hull top at section u between xa and xb, every other
// one lit from inside.
func (h serniaHull) vents(m *Mesh, k serniaKit, u, xa, xb, w float64, n int) {
	for i := 0; i < n; i++ {
		x := xa + (xb-xa)*(float64(i)+.5)/float64(n)
		d := (xb - xa) / float64(n) * .32
		a, b := h.at(x-d, u, true), h.at(x+d, u, true)
		up := h.F.Z.Mul(.004)
		side := h.F.Y.Mul(w)
		col := k.line
		if i%2 == 0 {
			m.Glow(k.glow.Scale(.8), a.Add(up).Sub(side), b.Add(up).Sub(side), b.Add(up).Add(side), a.Add(up).Add(side))
			continue
		}
		m.Face(col, a.Add(up).Sub(side), b.Add(up).Sub(side), b.Add(up).Add(side), a.Add(up).Add(side))
	}
}

// detail dresses a hull: panel lines across it, raised armour plates in rows, intake vents and
// trims, scaled to the hull length.
func (h serniaHull) detail(m *Mesh, k serniaKit, xa, xb float64, rows int) {
	L := xb - xa
	n := max(3, int(L*6))
	for i := 1; i < n; i++ {
		x := xa + L*float64(i)/float64(n)
		h.cross(m, x, -.85, .85, .004*L, k.line)
	}
	for i := 0; i < n-1; i += 2 {
		x0 := xa + L*float64(i)/float64(n)
		x1 := x0 + L/float64(n)*.88
		w, _, _, _ := h.sec((x0 + x1) / 2)
		th := math.Min(.018, w*.06)
		for r := 0; r < rows; r++ {
			u0 := .25 + .2*float64(r)
			h.plate(m, x0+.01, x1, u0, u0+.16, th, k.armor.Mix(k.armor2, .25), k.line)
			h.plate(m, x0+.01, x1, -u0-.16, -u0, th, k.armor.Mix(k.armor2, .25), k.line)
		}
	}
	h.vents(m, k, .5, xa+L*.15, xa+L*.4, .01*L, 4)
	h.vents(m, k, -.5, xa+L*.15, xa+L*.4, .01*L, 4)
	h.band(m, .95, xa+L*.05, xb-L*.05, .006*L, .003, k.trim, false, 10)
	h.band(m, -.95, xa+L*.05, xb-L*.05, .006*L, .003, k.trim, false, 10)
}

// serniaSensor: a sensor cluster: a titanium mount, three glass lenses and a short aerial.
func serniaSensor(m *Mesh, k serniaKit, p, look V3, r float64) {
	old := m.SetMat(MatMetal)
	fw := look.Norm()
	rt := v3(0, 0, 1).Cross(fw)
	if rt.Len() < 1e-6 {
		rt = v3(0, 1, 0)
	}
	rt = rt.Norm()
	serniaEll(m, p, FrameAlong(p, p.Add(fw), v3(0, 0, 1)), r*1.1, r*1.3, r*.8, 8, k.armor2)
	m.SetMat(MatGlass)
	for i, s := range []float64{-1, 0, 1} {
		q := p.Add(fw.Mul(r * .8)).Add(rt.Mul(s * r * .6)).Add(v3(0, 0, r*.15*float64(1-i%2)))
		m.Sphere(q.X, q.Y, q.Z, r*(.32+.1*float64(i%2)), 6, k.glow.Mix(k.iris, .45))
	}
	m.SetMat(MatMetal)
	m.Rod(p.Add(v3(0, 0, r*.6)), p.Add(v3(-r*.4, 0, r*2.6)), r*.08, r*.05, 5, k.trim)
	m.GlowDot(k.glow, p.Add(v3(-r*.4, 0, r*2.6)), r*.14)
	m.SetMat(old)
}

// serniaTent: a tapering tentacle along the control points; suckers on the side facing inner.
func serniaTent(m *Mesh, ctrl []V3, r0, r1 float64, col, suck RGB, suckers bool, inner V3) {
	path := Spline(ctrl, 4)
	n := len(path)
	rad := func(t float64) float64 { return r0 + (r1-r0)*math.Pow(t, .85) }
	m.SweepF(path, v3(0, 0, 1), func(i int, t float64) [][2]float64 { r := rad(t); return secCirc(r, r, 8) }, col, false)
	tip := path[n-1]
	m.Sphere(tip.X, tip.Y, tip.Z, r1*1.05, 5, col)
	if !suckers {
		return
	}
	for i := 2; i < n-1; i += 2 {
		t := float64(i) / float64(n-1)
		if t > .92 {
			break
		}
		tg := path[min(n-1, i+1)].Sub(path[max(0, i-1)]).Norm()
		in := inner.Sub(tg.Mul(inner.Dot(tg)))
		if in.Len() < 1e-6 {
			continue
		}
		in = in.Norm()
		r := rad(t)
		p := path[i].Add(in.Mul(r * .78))
		m.Sphere(p.X, p.Y, p.Z, r*.34, 4, suck)
	}
}

// serniaCable: a segmented machine tentacle: obsidian segments with titanium collars and
// glowing joints.
func serniaCable(m *Mesh, k serniaKit, ctrl []V3, r0 float64, joints bool) {
	pts := Spline(ctrl, 4)
	for i := 0; i+1 < len(pts); i++ {
		r := r0 * (1 - .65*float64(i)/float64(len(pts)))
		m.Rod(pts[i], pts[i+1], r, r*.92, 7, k.armor2)
		if i%2 == 0 {
			d := pts[i+1].Sub(pts[i]).Norm()
			m.Torus(pts[i], d, r*1.05, r*.18, 8, 3, k.trim.Mix(k.armor2, .3))
		}
		if joints && i%3 == 0 {
			m.GlowDot(k.glow, pts[i], r*.55)
		}
	}
	tip := pts[len(pts)-1]
	d := tip.Sub(pts[len(pts)-2]).Norm()
	rt := v3(0, 0, 1).Cross(d)
	if rt.Len() < 1e-6 {
		rt = v3(0, 1, 0)
	}
	rt = rt.Norm()
	r := r0 * .4
	for _, s := range []float64{-1, 1} { // a two-fingered gripper at the tip
		a := tip.Add(rt.Mul(s * r))
		m.Rod(a, a.Add(d.Mul(r*3)).Add(rt.Mul(s*r*.8)), r*.4, r*.25, 5, k.trim)
	}
}

// serniaEye: a calm, realistic cephalopod eye: a glossy silver iris with a dark W-shaped pupil,
// a heavy upper lid and a lower lid in skin colour, set deep so only a band of the eye shows.
func serniaEye(m *Mesh, k serniaKit, c, look V3, r float64) {
	fw := look.Norm()
	rt := v3(0, 0, 1).Cross(fw).Norm()
	up := fw.Cross(rt).Norm()
	old := m.SetMat(MatGlass)
	m.Sphere(c.X, c.Y, c.Z, r, 8, k.iris)
	m.SetMat(MatFlat)
	w := [][2]float64{{-.58, .07}, {-.3, -.09}, {0, .03}, {.3, -.09}, {.58, .07}}
	at := func(u, v float64) V3 {
		d := math.Sqrt(math.Max(0, 1-u*u-v*v))
		return c.Add(fw.Mul(r * (d + .02))).Add(rt.Mul(u * r)).Add(up.Mul(v * r))
	}
	th := .17
	for i := 0; i+1 < len(w); i++ {
		a, b := w[i], w[i+1]
		m.Face(k.pupil, at(a[0], a[1]-th), at(b[0], b[1]-th), at(b[0], b[1]+th), at(a[0], a[1]+th))
	}
	m.SetMat(MatSkin)
	lf := Frame{V3{}, fw, rt, up}
	serniaEll(m, c.Add(up.Mul(r*.7)).Sub(fw.Mul(r*.16)), lf, r*.95, r*1.1, r*.42, 8, k.skin)
	serniaEll(m, c.Sub(up.Mul(r*.6)).Sub(fw.Mul(r*.16)), lf, r*.92, r*1.06, r*.42, 8, k.skin.Mix(k.belly, .25))
	m.SetMat(old)
}

// serniaFin: a lens-section fin from root along span, its chord along chordDir, swept back.
func serniaFin(m *Mesh, root, span, chordDir V3, chord, thick float64, col RGB) {
	cd := chordDir.Norm()
	nrm := span.Cross(cd).Norm()
	ns, nk := 7, 6
	P := func(i, k int) V3 {
		t := float64(i) / float64(ns)
		c := chord * math.Sqrt(math.Max(0, 1-t*t)) * (1 - .2*t)
		if i == ns {
			c = chord * .02
		}
		ctr := root.Add(span.Mul(t)).Sub(cd.Mul(chord * .35 * t * t))
		a := 2 * math.Pi * float64(k) / float64(nk)
		return ctr.Add(cd.Mul(math.Cos(a) * c / 2)).Add(nrm.Mul(math.Sin(a) * thick * (c/chord + .15)))
	}
	for i := 0; i < ns; i++ {
		for k := 0; k < nk; k++ {
			m.Face(col, P(i, k), P(i, k+1), P(i+1, k+1), P(i+1, k))
		}
	}
}

// serniaMachFin: a machine fin: a lens fin with a titanium leading-edge trim and glowing ribs.
func serniaMachFin(m *Mesh, k serniaKit, root, span, chordDir V3, chord, thick float64) {
	serniaFin(m, root, span, chordDir, chord, thick, k.armor2)
	cd := chordDir.Norm()
	n := 6
	for i := 0; i < n; i++ { // leading edge trim
		t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
		c0 := chord * math.Sqrt(math.Max(0, 1-t0*t0)) * (1 - .2*t0)
		c1 := chord * math.Sqrt(math.Max(0, 1-t1*t1)) * (1 - .2*t1)
		a := root.Add(span.Mul(t0)).Sub(cd.Mul(chord * .35 * t0 * t0)).Add(cd.Mul(c0 / 2))
		b := root.Add(span.Mul(t1)).Sub(cd.Mul(chord * .35 * t1 * t1)).Add(cd.Mul(c1 / 2))
		m.Rod(a, b, thick*.9, thick*.9, 5, k.trim)
	}
	for _, t := range []float64{.3, .55, .8} { // light ribs
		c := chord * math.Sqrt(math.Max(0, 1-t*t)) * (1 - .2*t)
		ctr := root.Add(span.Mul(t)).Sub(cd.Mul(chord * .35 * t * t))
		up := span.Cross(cd).Norm().Mul(thick * 1.1)
		a, b := ctr.Add(cd.Mul(c*.35)).Add(up), ctr.Sub(cd.Mul(c*.35)).Add(up)
		s := span.Norm().Mul(thick * .8)
		m.Glow(k.glow, a.Sub(s), b.Sub(s), b.Add(s), a.Add(s))
	}
}

// serniaSpots: chromatophore dots scattered on a sampled surface.
func serniaSpots(m *Mesh, surf func(t, a float64) (V3, V3), n int, seed uint32, t0, t1, r float64, col RGB) {
	s := seed
	rnd := func() float64 { s = s*1664525 + 1013904223; return float64(s>>8) / float64(1<<24) }
	for i := 0; i < n; i++ {
		t := t0 + (t1-t0)*rnd()
		a := 2 * math.Pi * rnd()
		p, nr := surf(t, a)
		rr := r * (.6 + .8*rnd())
		f := FrameAlong(p, p.Add(nr), v3(0, 0, 1))
		serniaEll(m, p.Sub(nr.Mul(rr*.12)), f, rr*.22, rr, rr*.8, 6, col)
	}
}

// serniaLiftField: the oval lift glow a hover machine throws on the ground under it.
func serniaLiftField(m *Mesh, c V3, rx, ry float64, col RGB) {
	n := 28
	P := func(a, s float64) V3 { return c.Add(v3(rx*s*math.Cos(a), ry*s*math.Sin(a), .02)) }
	for i := 0; i < n; i++ { // a flat ring band on the ground, broken into dashes
		if i%4 == 3 {
			continue
		}
		a0, a1 := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(i+1)/float64(n)
		m.Glow(col, P(a0, .72), P(a0, .82), P(a1, .82), P(a1, .72))
	}
}

// serniaEmitters: hover emitter pods under a hull: titanium rings with a violet core.
func serniaEmitters(m *Mesh, k serniaKit, pts []V3, r float64) {
	old := m.SetMat(MatMetal)
	for _, p := range pts {
		m.Cylinder(p.X, p.Y, p.Z-r*.5, r*.5, r, 10, k.armor2)
		m.Torus(p.Add(v3(0, 0, -r*.5)), v3(0, 0, 1), r*1.02, r*.18, 10, 3, k.trim)
		serniaGlowDisc(m, k.glow, p.Add(v3(0, 0, -r*.52)), r*.7)
	}
	m.SetMat(old)
}

// serniaGlowDisc: a flat glowing disc (facing down and up) at c.
func serniaGlowDisc(m *Mesh, col RGB, c V3, r float64) {
	ring := make([]V3, 10)
	for i := range ring {
		a := 2 * math.Pi * float64(i) / 10
		ring[i] = c.Add(v3(r*math.Cos(a), r*math.Sin(a), 0))
	}
	m.Glow(col, ring...)
}

// serniaSpiral: a nautilus spiral shell in the plane of f.X (forward) and f.Z (up), centred at
// c with outer radius R and side width wk; ribbed, with an optional keel row of knobs.
func serniaSpiral(m *Mesh, c V3, f Frame, R, wk float64, col, rib RGB, keel bool, glow RGB) {
	var pts []V3
	steps := 48
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		a := t * 2.4 * math.Pi
		rho := R * .62 * math.Pow(1-t, 1.2)
		pts = append(pts, c.Add(f.X.Mul(-rho*math.Sin(a)+R*.1*(1-t))).Add(f.Z.Mul(-rho*math.Cos(a))))
	}
	rad := func(t float64) float64 { return R * (.4*math.Pow(1-t, 1.15) + .025) }
	m.SweepF(pts, f.Y, func(i int, t float64) [][2]float64 { r := rad(t); return secCirc(r*wk, r, 10) }, col, true)
	for i := 2; i < len(pts)-4; i += 3 {
		t := float64(i) / float64(len(pts)-1)
		d := pts[i+1].Sub(pts[i-1]).Norm()
		m.Torus(pts[i], d, rad(t)*1.0, rad(t)*.07+.003, 10, 3, rib)
		if keel {
			out := pts[i].Sub(c).Norm()
			q := pts[i].Add(out.Mul(rad(t) * .98))
			m.Sphere(q.X, q.Y, q.Z, rad(t)*.12, 4, rib)
		}
		if glow != (RGB{}) && i%2 == 0 {
			for _, s := range []float64{-1, 1} {
				m.GlowDot(glow, pts[i].Add(f.Y.Mul(s*rad(t)*.8*wk)), rad(t)*.1)
			}
		}
	}
}

// ---------------------------------------------------------------- squibbon infantry

type serniaSqOpt struct {
	mantleH, mantleR, bulk float64
	finLong                bool // an undulating fin skirt along the whole mantle (sages)
	heavyLegs              bool // megasquid-like columns
	noLegs                 bool // seated in a machine
	armL, armR             []V3 // the two long arms (from the shoulder outward)
}

// serniaSquibbon: the sapient squibbon: short grasping arms as a stance, a compact head with
// forward binocular eyes, a tall mantle rising up and back to fins at its tip, two long arms
// with finger-like sucker tips. About 1.0 tall at bulk 1. Returns the mantle surface sampler.
func serniaSquibbon(m *Mesh, k serniaKit, o serniaSqOpt) (surf func(t, a float64) (V3, V3)) {
	b := o.bulk
	m.SetMat(MatSkin)
	switch {
	case o.noLegs:
	case o.heavyLegs:
		for i, a := range []float64{.7, 2.3, 3.95, 5.55} {
			ca, sa := math.Cos(a), math.Sin(a)
			step := .05 * k.walk * b
			if i%2 == 1 {
				step = -step
			}
			top := v3(ca*.1*b, sa*.1*b, .42*b)
			foot := v3(ca*.2*b+step, sa*.19*b, math.Max(0, step)*.6)
			m.SweepF([]V3{top, top.Add(foot).Mul(.5).Add(v3(0, 0, .02)), foot}, v3(1, 0, 0), func(_ int, t float64) [][2]float64 {
				r := (.085 - .015*t) * b
				return secCirc(r, r, 8)
			}, k.skin.Mix(k.spot, .15), false)
			m.Cylinder(foot.X, foot.Y, foot.Z, .03*b, .095*b, 8, k.skin.Mix(k.belly, .25))
			for j := 0; j < 3; j++ { // wrinkle rings on the columns
				z := .1*b + .09*b*float64(j)
				f := (z - foot.Z) / (top.Z - foot.Z)
				c := top.Mul(f).Add(foot.Mul(1 - f))
				m.Torus(v3(c.X, c.Y, z), v3(0, 0, 1), .086*b, .008*b, 8, 3, k.skin.Mix(k.spot, .3))
			}
			// armoured greave plates over the columns
			m.SetMat(MatMetal)
			c := top.Mul(.55).Add(foot.Mul(.45))
			out := v3(ca, sa, 0)
			serniaEll(m, c.Add(out.Mul(.07*b)), FrameAlong(c, c.Add(out), v3(0, 0, 1)), .025*b, .07*b, .11*b, 8, k.armor)
			m.GlowDot(k.glow, c.Add(out.Mul(.1*b)).Add(v3(0, 0, .05*b)), .008*b)
			m.SetMat(MatSkin)
		}
	default:
		for i, a := range []float64{.5, 1.55, 2.6, 3.65, 4.7, 5.75} {
			ca, sa := math.Cos(a), math.Sin(a)
			l := 1.
			if i == 0 || i == 5 {
				l = .85
			}
			step := .05 * k.walk
			if i%2 == 1 {
				step = -step
			}
			lift := math.Max(0, step) * .8
			serniaTent(m, []V3{
				v3(ca*.05, sa*.05, .36*b), v3(ca*.13*l+step*.4, sa*.11*l, .22*b), v3(ca*.19*l+step, sa*.16*l, .06*b+lift),
				v3(ca*.25*l+step, sa*.21*l, .012+lift), v3(ca*.3*l+step, sa*.25*l, .05*b+lift)}, .042*b, .008, k.skin, k.belly, true, v3(0, 0, -1))
			// a titanium band on each standing arm
			p := v3(ca*.13*l+step*.4, sa*.11*l, .22*b)
			m.SetMat(MatMetal)
			m.Torus(p, v3(ca*.08, sa*.06, -.14).Norm(), .036*b, .007*b, 8, 3, k.trim.Mix(k.armor2, .3))
			m.SetMat(MatSkin)
		}
	}
	// head: compact, with forward binocular eyes and small feeding arms below
	hz := .47 * b
	if o.heavyLegs {
		hz = .5 * b
	}
	serniaEll(m, v3(.04*b, 0, hz), serniaAxes, .12*b, .105*b, .1*b, 12, k.skin)
	serniaEll(m, v3(.07*b, 0, hz-.05*b), serniaAxes, .08*b, .075*b, .05*b, 8, k.belly)
	for _, sy := range []float64{-1, 1} {
		serniaEye(m, k, v3(.112*b, sy*.048*b, hz+.025*b), v3(1, sy*.32, .05), .03*b)
		serniaTent(m, []V3{v3(.1*b, sy*.03*b, hz-.07*b), v3(.15*b, sy*.04*b, hz-.13*b), v3(.13*b, sy*.03*b, hz-.18*b)}, .016*b, .004, k.skin, k.belly, false, V3{})
		for j := 0; j < 3; j++ { // photophores under the eyes
			m.GlowDot(k.glow, v3(.1*b-.025*b*float64(j), sy*(.085*b+.01*float64(j)*b), hz-.03*b), .007*b)
		}
		// a titanium sensor plate at the temple
		m.SetMat(MatMetal)
		q := v3(.02*b, sy*.1*b, hz+.03*b)
		serniaEll(m, q, serniaFrame(v3(1, 0, 0), v3(0, sy, 0), v3(0, -sy*.3, 1)), .04*b, .012*b, .028*b, 8, k.armor2)
		m.GlowDot(k.glow, q.Add(v3(.03*b, sy*.008*b, 0)), .006*b)
		m.SetMat(MatSkin)
	}
	// mantle: rises up and back from the neck to a fine point
	base := v3(-.01*b, 0, hz+.03*b)
	axis := v3(-.16*b, 0, o.mantleH*b)
	R := o.mantleR * b
	surf = serniaRev(m, base, axis, v3(1, 0, 0), func(t float64) (float64, float64) {
		r := R * math.Pow(math.Sin(math.Pi*math.Min(1, .12+t*.88)), .7) * (1 - .35*t)
		if t > .985 {
			r = 0
		}
		return r, r * .9
	}, 18, 16, k.skin)
	serniaSpots(m, surf, 30, 7, .08, .9, .011*b, k.spot)
	for _, sy := range []float64{-1, 1} { // a line of photophores along each flank
		for j := 0; j < 5; j++ {
			q, nr := surf(.15+.14*float64(j), sy*math.Pi/2)
			m.GlowDot(k.glow, q.Add(nr.Mul(.004)), .008*b)
		}
	}
	if o.finLong {
		for _, sy := range []float64{-1, 1} {
			for j := 0; j < 6; j++ {
				q, _ := surf(.22+.12*float64(j), sy*math.Pi/2)
				span := v3(-.02, sy*(.09+.03*math.Sin(float64(j)*1.3+k.walk)), .01).Mul(b)
				serniaFin(m, q, span, axis, .13*b, .008*b, k.skin.Mix(k.glow, .12))
			}
		}
	} else {
		for _, sy := range []float64{-1, 1} {
			q, _ := surf(.8, sy*math.Pi/2)
			serniaFin(m, q.Sub(axis.Norm().Mul(.03*b)), v3(-.02, sy*.11, .0).Mul(b), axis, .26*b, .01*b, k.skin.Mix(k.spot, .2))
		}
	}
	// long arms with finger-like sucker tips and armoured bracers
	for j, arm := range [][]V3{o.armL, o.armR} {
		if len(arm) < 2 {
			continue
		}
		sy := []float64{1, -1}[j]
		ctrl := append([]V3{v3(.0, sy*.07*b, hz-.04*b)}, arm...)
		serniaTent(m, ctrl, .034*b, .011*b, k.skin, k.belly, true, v3(0, -sy, -.4))
		tip := arm[len(arm)-1]
		for f := 0; f < 3; f++ {
			a := float64(f-1) * .7
			q := tip.Add(v3(math.Cos(a)*.018, sy*.006+math.Sin(a)*.018, -.008).Mul(b))
			m.Sphere(q.X, q.Y, q.Z, .008*b, 4, k.belly)
		}
		m.SetMat(MatMetal)
		a, c := ctrl[1], ctrl[2]
		d := c.Sub(a)
		for s := 0; s < 3; s++ { // overlapping bracer rings
			p := a.Add(d.Mul(.2 + .25*float64(s)))
			m.Torus(p, d.Norm(), (.034-.003*float64(s))*b, .008*b, 8, 3, k.armor.Mix(k.armor2, .4))
		}
		m.SetMat(MatSkin)
	}
	return surf
}

// serniaRifle: a slim blade-section energy rifle along +X from x0, at height z, with a sight,
// cooling fins, a power cell and an emitter ring.
func serniaRifle(m *Mesh, k serniaKit, x0, y, z, L, w float64) {
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(x0, y, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{0, .15 * L, .55 * L, .85 * L, L}, W: []float64{.4 * w, w, .8 * w, .55 * w, .35 * w},
		T: []float64{.5 * w, 1.1 * w, .8 * w, .5 * w, .35 * w}, B: []float64{.6 * w, 1.3 * w, .6 * w, .4 * w, .3 * w},
		Z: []float64{0, 0, .1 * w, .1 * w, .1 * w}, E: .6}
	h.draw(m, k.armor, k.armor2, 10, 6)
	h.seam(m, 0, .1*L, .9*L, w*.12, k.glow)
	for i := 0; i < 4; i++ { // cooling fins
		x := x0 + L*(.45+.08*float64(i))
		m.Box(x, y-w*.9, z+w*.3, x+L*.025, y+w*.9, z+w*1.05, k.armor2, k.trim)
	}
	m.Rod(v3(x0+L*.18, y, z+w*1.25), v3(x0+L*.38, y, z+w*1.25), w*.28, w*.28, 6, k.armor2) // sight
	m.SetMat(MatGlass)
	m.Sphere(x0+L*.38, y, z+w*1.25, w*.3, 5, k.glow.Mix(k.iris, .5))
	m.Sphere(x0+L*.22, y, z-w*1.1, w*.55, 6, k.glow.Mix(k.armor2, .45)) // power cell
	m.SetMat(MatMetal)
	m.Torus(v3(x0+L*.93, y, z+.1*w), v3(1, 0, 0), w*.55, w*.12, 8, 3, k.trim)
	m.GlowDot(k.glow, v3(x0+L+.01, y, z+.1*w), w*(.6+.8*k.atk))
}

// serniaBackPlates: overlapping obsidian plates down the back of the mantle, each with a
// titanium rim and a glowing stud.
func serniaBackPlates(m *Mesh, k serniaKit, surf func(t, a float64) (V3, V3), n int, b float64) {
	m.SetMat(MatMetal)
	for j := 0; j < n; j++ {
		for _, a := range []float64{math.Pi, math.Pi - .9, math.Pi + .9} {
			q, nr := surf(.1+.15*float64(j), a)
			f := FrameAlong(q, q.Add(nr), v3(0, 0, 1))
			serniaEll(m, q.Add(nr.Mul(.004)), f, .012*b, (.055-.006*float64(j))*b, .07*b, 10, k.armor)
			serniaEll(m, q.Add(nr.Mul(.001)).Sub(v3(0, 0, .03*b)), f, .008*b, (.058-.006*float64(j))*b, .02*b, 8, k.trim.Mix(k.armor2, .5))
			m.GlowDot(k.glow, q.Add(nr.Mul(.018*b)), .006*b)
		}
	}
}

func serniaCollar(m *Mesh, k serniaKit, z, r, t float64) {
	m.SetMat(MatMetal)
	m.Torus(v3(-.01, 0, z), v3(-.25, 0, 1), r, t, 14, 4, k.trim.Mix(k.armor2, .35))
	m.Torus(v3(-.012, 0, z-t*1.6), v3(-.25, 0, 1), r*.97, t*.8, 14, 3, k.pc)
	for i := 0; i < 6; i++ { // gorget segments
		a := math.Pi/2 + math.Pi*float64(i)/5
		p := v3(-.01+r*math.Cos(a)*.95, r*math.Sin(a)*.95, z-t*2.5)
		serniaEll(m, p, FrameAlong(p, p.Add(v3(math.Cos(a), math.Sin(a), 0)), v3(0, 0, 1)), t*.8, r*.3, t*2.2, 6, k.armor)
	}
}

// serniaPack: a blade-section back pack on the mantle with a glowing cell and an aerial.
func serniaPack(m *Mesh, k serniaKit, surf func(t, a float64) (V3, V3), b float64) {
	q, _ := surf(.32, math.Pi)
	h := serniaHull{F: FrameAlong(q.Add(v3(-.03, 0, -.08).Mul(b)), q.Add(v3(-.05, 0, .2).Mul(b)), v3(-1, 0, 0)),
		X: []float64{0, .05 * b, .2 * b, .27 * b}, W: []float64{.03 * b, .07 * b, .06 * b, .02 * b}, T: []float64{.02 * b, .045 * b, .04 * b, .01 * b}, B: []float64{.01 * b, .02 * b, .02 * b, .01 * b}, Z: []float64{0, 0, 0, 0}, E: .7}
	m.SetMat(MatMetal)
	h.draw(m, k.armor, k.armor2, 8, 6)
	h.seam(m, 0, .04*b, .24*b, .006*b, k.glow)
	h.cross(m, .1*b, -.8, .8, .003*b, k.line)
	h.cross(m, .16*b, -.8, .8, .003*b, k.line)
	top := h.F.P(.22*b, .03*b, .03*b)
	m.Rod(top, top.Add(v3(-.05, .01, .14).Mul(b)), .004*b, .003*b, 5, k.trim)
	m.GlowDot(k.glow, top.Add(v3(-.05, .01, .14).Mul(b)), .006*b)
}

// serniaTrooper: the squibbon line infantry and its variants (worker, second rifle pattern,
// elite marksman, expendable assault).
func serniaTrooper(m *Mesh, k serniaKit, r Role, key string) {
	gz := .4
	rec := -.04 * k.atk
	sw := .03 * k.walk
	armL := []V3{v3(.04, .15, .42), v3(.12, .17, .38), v3(.24+rec, .1, gz-.01), v3(.3+rec, .055, gz)}
	armR := []V3{v3(.03, -.15, .43), v3(.06, -.19, .36), v3(.12+rec, -.13, gz-.06), v3(.14+rec, -.07, gz-.03)}
	mk2 := r == RTrooper && pubKeySeed(key)%2 == 1
	switch r {
	case RWorker: // one arm swings, the other holds a manipulator tool
		armL = []V3{v3(.03, .16, .42), v3(.06, .22, .32), v3(.04+sw, .24, .2), v3(.06+sw, .22, .14)}
		armR = []V3{v3(.04, -.14, .43), v3(.12, -.18, .38), v3(.22, -.12, .34+rec), v3(.27, -.08, .33+rec)}
	case RSuicide: // both arms clutch the charge to the chest
		armL = []V3{v3(.04, .15, .42), v3(.12, .14, .36), v3(.14, .06, .3), v3(.12, .02, .29)}
		armR = []V3{v3(.04, -.15, .42), v3(.12, -.14, .36), v3(.14, -.06, .3), v3(.12, -.02, .29)}
	}
	mantle := .5
	if mk2 || r == RElite {
		mantle = .54
	}
	surf := serniaSquibbon(m, k, serniaSqOpt{mantleH: mantle, mantleR: .125, bulk: 1, armL: armL, armR: armR})
	serniaCollar(m, k, .515, .1, .01)
	plates := 4
	if r == RWorker || r == RSuicide {
		plates = 2
	}
	serniaBackPlates(m, k, surf, plates, 1)
	if r != RWorker {
		serniaPack(m, k, surf, 1)
	}
	m.SetMat(MatMetal)
	switch r {
	case RWorker: // a jointed manipulator tool and a tank pod on the back
		tip := v3(.27, -.08, .33+rec)
		m.Rod(tip, tip.Add(v3(.14, .02, -.04)), .014, .011, 7, k.trim)
		for _, s := range []float64{-1, 1} {
			m.Rod(tip.Add(v3(.14, .02, -.04)), tip.Add(v3(.2, .02+s*.025, -.02)), .008, .005, 6, k.trim)
		}
		m.GlowDot(k.glow, tip.Add(v3(.2, .02, -.03)), .012+.02*k.atk)
		q, nr := surf(.3, math.Pi)
		f := FrameAlong(q, q.Add(v3(-.02, 0, .2)), v3(-1, 0, 0))
		c := q.Add(nr.Mul(.06))
		serniaEll(m, c, f, .12, .05, .045, 10, k.armor2)
		for _, t := range []float64{-.06, 0, .06} {
			m.Torus(c.Add(f.X.Mul(t)), f.X, .048, .006, 10, 3, k.trim)
		}
		m.GlowDot(k.glow, q.Add(nr.Mul(.1)), .012)
		serniaSensor(m, k, v3(.05, .1, .6), v3(1, .3, 0), .02)
	case RSuicide: // a glass charge pod pulsing with light
		m.SetMat(MatGlass)
		m.Sphere(.16, 0, .29, .055, 10, k.glow.Mix(k.belly, .35))
		m.GlowDot(k.glow, v3(.17, 0, .29), .035+.02*k.atk)
		m.SetMat(MatMetal)
		for _, ax := range []V3{v3(0, 0, 1), v3(1, 0, 0), v3(0, 1, 0)} {
			m.Torus(v3(.16, 0, .29), ax, .057, .006, 12, 3, k.trim)
		}
	case RElite, RSniper: // a long beam rifle and a hood plate
		serniaRifle(m, k, .02+rec, -.05, gz, .68, .028)
		m.Torus(v3(.42+rec, -.05, gz+.004), v3(1, 0, 0), .026, .006, 10, 3, k.trim)
		q, nr := surf(.55, math.Pi)
		f := FrameAlong(q, q.Add(nr), v3(0, 0, 1))
		serniaEll(m, q, f, .015, .09, .12, 12, k.armor2)
		serniaSensor(m, k, v3(.04, .11, .62), v3(1, .2, 0), .02)
	default:
		L := .48
		if mk2 {
			L = .56
		}
		serniaRifle(m, k, .1+rec, -.05, gz, L, .03)
		if mk2 { // a shoulder plate and a second, under-slung emitter
			serniaEll(m, v3(.0, .15, .5), serniaFrame(v3(1, 0, 0), v3(0, 1, 0), v3(0, .4, 1)), .08, .06, .03, 10, k.armor)
			m.Torus(v3(.0, .15, .49), v3(0, .4, 1), .07, .006, 12, 3, k.pc)
			m.Rod(v3(.2+rec, -.05, gz-.04), v3(.46+rec, -.05, gz-.04), .012, .01, 6, k.armor2)
		}
	}
	// a thin visor band of light across the brow
	m.SetMat(MatFlat)
	m.Glow(k.glow, v3(.155, -.05, .53), v3(.155, .05, .53), v3(.15, .05, .54), v3(.15, -.05, .54))
}

// serniaSage: commanders: a tall squibbon with an undulating fin skirt, a slender staff with a
// floating orb, a circlet and two long filaments; heroes float above a lift disc.
func serniaSage(m *Mesh, k serniaKit, float bool) {
	t := NewMesh()
	t.Unit, t.ZBuf = true, true
	t.SetMat(MatSkin)
	sw := .03 * k.walk
	surf := serniaSquibbon(t, k, serniaSqOpt{mantleH: .66, mantleR: .13, bulk: 1, finLong: true, noLegs: float,
		armL: []V3{v3(.03, .16, .42), v3(.1, .2, .5), v3(.14, .18, .62), v3(.15, .15, .72)},
		armR: []V3{v3(.03, -.15, .4), v3(.08+sw, -.18, .3), v3(.16+sw, -.14, .24+.06*k.atk), v3(.2+sw, -.1, .27+.08*k.atk)}})
	serniaBackPlates(t, k, surf, 3, 1)
	t.SetMat(MatMetal)
	t.Rod(v3(.15, .15, .05), v3(.16, .15, .95), .01, .008, 7, k.trim)
	for _, z := range []float64{.3, .55, .8} {
		t.Torus(v3(.153, .15, z), v3(0, 0, 1), .014, .004, 8, 3, k.armor2)
	}
	t.Torus(v3(.16, .15, .98), v3(.2, -.2, 1), .05, .006, 14, 3, k.trim)
	t.Torus(v3(.16, .15, .98), v3(-.2, .3, 1), .04, .004, 14, 3, k.glow.Mix(k.trim, .4))
	t.GlowDot(k.glow, v3(.16, .15, .98), .028+.02*k.atk)
	t.SetMat(MatGlass)
	t.Sphere(.16, .15, .98, .022, 8, k.glow.Mix(hexc(0xffffff), .4))
	serniaCollar(t, k, .515, .1, .012)
	t.SetMat(MatSkin)
	tip := v3(-.17, 0, 1.16)
	for _, sy := range []float64{-1, 1} {
		serniaTent(t, []V3{tip.Add(v3(.02, 0, -.04)), tip.Add(v3(-.12, sy*.05, -.12)), tip.Add(v3(-.2, sy*.08, -.4)), tip.Add(v3(-.22, sy*.06, -.75))}, .01, .003, k.skin.Mix(k.glow, .25), RGB{}, false, V3{})
	}
	// an obsidian argonaut shell worn on the back as rank
	t.SetMat(MatMetal)
	serniaSpiral(t, v3(-.17, 0, .58), Frame{V3{}, v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, .11, .82, k.armor2, k.trim, true, k.glow)
	if float {
		// the floating hero: the short arms trail beneath it as filaments over a lift disc
		for _, a := range []float64{.6, 1.8, 3.0, 4.3, 5.5} {
			ca, sa := math.Cos(a), math.Sin(a)
			t.SetMat(MatSkin)
			serniaTent(t, []V3{v3(ca*.05, sa*.05, .38), v3(ca*.1, sa*.1, .26), v3(ca*.12+sw, sa*.12, .14), v3(ca*.1, sa*.1, .06)}, .03, .006, k.skin, k.belly, false, V3{})
		}
		t.SetMat(MatMetal)
		h := serniaHull{F: Frame{v3(0, 0, .0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
			X: []float64{-.22, -.12, .12, .22}, W: []float64{.05, .2, .2, .05}, T: []float64{.005, .02, .02, .005}, B: []float64{.005, .02, .02, .005}, Z: []float64{0, 0, 0, 0}, E: .5}
		h.draw(t, k.armor, k.armor2, 10, 10)
		h.seam(t, 0, -.18, .18, .006, k.glow)
		h.stripe(t, .7, -.15, .15, .01, k.pc)
		h.stripe(t, -.7, -.15, .15, .01, k.pc)
		serniaEmitters(t, k, []V3{v3(-.1, .08, -.02), v3(-.1, -.08, -.02), v3(.1, .08, -.02), v3(.1, -.08, -.02)}, .03)
		t.Transform(func(a V3) V3 { return a.Add(v3(0, 0, .12)) })
		serniaLiftField(t, v3(0, 0, 0), .26, .26, k.glow.Mix(hexc(0xffffff), .25))
	} else {
		serniaSensor(t, k, v3(.03, -.11, .62), v3(1, -.2, 0), .02)
	}
	m.Append(t)
}

// serniaHeavy: heavy squibbons on megasquid-like column legs with rhino-like plates. kind 0:
// lance cannon (anti-armour), 1: blade shield and short cannon (vanguard), 2: spiral mortar
// lance on the back (artillery commander).
func serniaHeavy(m *Mesh, k serniaKit, kind int) {
	b := 1.18
	gz := .5
	rec := -.05 * k.atk
	armL := []V3{v3(.06, .24, .55), v3(.2, .27, .5), v3(.3+rec, .2, gz+.02), v3(.36+rec, .14, gz+.03)}
	armR := []V3{v3(.0, -.24, .62), v3(-.02, -.3, .76), v3(.06, -.27, .86), v3(.12, -.22, .9)}
	if kind == 1 {
		armR = []V3{v3(.06, -.24, .55), v3(.16, -.3, .5), v3(.24, -.28, .48), v3(.28, -.24, .5)}
	}
	surf := serniaSquibbon(m, k, serniaSqOpt{mantleH: .46, mantleR: .19, bulk: b, heavyLegs: true, armL: armL, armR: armR})
	m.SetMat(MatChitin)
	for j := 0; j < 4; j++ {
		q, nr := surf(.12+.17*float64(j), math.Pi)
		f := FrameAlong(q, q.Add(nr), v3(0, 0, 1))
		serniaEll(m, q.Add(nr.Mul(-.01)), f, .05, .16-.02*float64(j), .1, 10, k.armor.Mix(k.armor2, .3))
	}
	serniaBackPlates(m, k, surf, 2, b)
	serniaPack(m, k, surf, b)
	m.SetMat(MatMetal)
	for _, sy := range []float64{-1, 1} { // layered obsidian shoulder plates over the arm roots
		for j := 0; j < 3; j++ {
			o := float64(j)
			serniaEll(m, v3(.0-.02*o, sy*(.17+.025*o), .66-.05*o), serniaFrame(v3(1, 0, 0), v3(0, 1, 0), v3(0, sy*(.4+.2*o), 1)), .12-.015*o, .09-.01*o, .045, 10, k.armor.Mix(k.armor2, .2*o))
		}
		m.Torus(v3(.0, sy*.17, .64), v3(0, sy*.4, 1), .1, .008, 12, 3, k.pc)
		m.GlowDot(k.glow, v3(.08, sy*.2, .66), .01)
	}
	m.Torus(v3(-.01*b, 0, .55*b), v3(-.25, 0, 1), .14*b, .02, 14, 4, k.trim)
	serniaSensor(m, k, v3(.05, .15, .82), v3(1, .3, 0), .025)
	switch kind {
	case 0, 2: // lance cannon carried along the left arm
		h := serniaHull{F: Frame{v3(.0+rec, .18, gz+.05), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
			X: []float64{-.12, .02, .3, .55, .66}, W: []float64{.04, .08, .065, .045, .03}, T: []float64{.04, .08, .06, .04, .03}, B: []float64{.04, .07, .05, .035, .03}, Z: []float64{0, 0, 0, 0, 0}, E: .55}
		h.draw(m, k.armor, k.armor2, 12, 8)
		h.seam(m, 0, -.05, .6, .007, k.glow)
		h.vents(m, k, .55, -.05, .25, .008, 4)
		h.cross(m, .05, -.9, .9, .004, k.line)
		h.cross(m, .28, -.9, .9, .004, k.line)
		for j := 0; j < 3; j++ {
			m.Torus(v3(.36+.08*float64(j)+rec, .18, gz+.05), v3(1, 0, 0), .05-.004*float64(j), .007, 10, 3, k.trim)
		}
		m.SetMat(MatGlass)
		m.Sphere(.05+rec, .18, gz-.04, .03, 6, k.glow.Mix(k.armor2, .45))
		m.SetMat(MatMetal)
		m.GlowDot(k.glow, v3(.68+rec, .18, gz+.05), .03+.03*k.atk)
	case 1: // a curved blade shield on the right arm and a short twin emitter on the left
		h := serniaHull{F: Frame{v3(.26, -.27, .22), v3(0, 0, 1), v3(1, .35, 0).Norm(), v3(.35, -1, 0).Norm()},
			X: []float64{0, .12, .4, .58}, W: []float64{.05, .15, .14, .04}, T: []float64{.012, .03, .03, .01}, B: []float64{.01, .02, .02, .01}, Z: []float64{0, .02, .03, .02}, E: .5}
		h.draw(m, k.armor, k.armor2, 10, 8)
		h.seam(m, 0, .05, .55, .006, k.glow)
		h.stripe(m, .7, .1, .5, .01, k.pc)
		h.plate(m, .15, .35, -.5, .2, .01, k.armor2, k.line)
		h.cross(m, .12, -.9, .9, .004, k.trim)
		h.cross(m, .42, -.9, .9, .004, k.trim)
		for _, dz := range []float64{-.02, .02} {
			m.Rod(v3(.18+rec, .16, gz+.05+dz), v3(.5+rec, .15, gz+.05+dz), .02, .016, 7, k.armor2)
			m.Torus(v3(.42+rec, .15, gz+.05+dz), v3(1, 0, 0), .022, .005, 8, 3, k.trim)
			m.GlowDot(k.glow, v3(.51+rec, .15, gz+.05+dz), .02+.02*k.atk)
		}
	}
	if kind == 2 { // a spiral mortar lance angled up from the back, with halo rings
		base := v3(-.25, 0, .85)
		top := v3(.15, 0, 1.55)
		m.Rod(base, top, .05, .025, 10, k.armor2)
		for j := 0; j < 12; j++ {
			t := float64(j) / 12
			a := t * 5 * math.Pi
			c := base.Add(top.Sub(base).Mul(t))
			m.GlowDot(k.glow, c.Add(v3(math.Cos(a)*.04, math.Sin(a)*.06, math.Cos(a)*.03)), .01)
		}
		for j := 0; j < 2; j++ {
			c := base.Add(top.Sub(base).Mul(.55 + .2*float64(j)))
			m.Torus(c, top.Sub(base), .09-.025*float64(j), .008, 14, 3, k.trim)
		}
		m.GlowDot(k.glow, top, .04+.04*k.atk)
	}
}

// serniaMedic: a floating squibbon healer with a fin skirt, a halo ring round the mantle and a
// glowing orb held in a ring between its arms; its short arms trail as filaments.
func serniaMedic(m *Mesh, k serniaKit) {
	t := NewMesh()
	t.Unit, t.ZBuf = true, true
	t.SetMat(MatSkin)
	surf := serniaSquibbon(t, k, serniaSqOpt{mantleH: .55, mantleR: .12, bulk: 1, finLong: true, noLegs: true,
		armL: []V3{v3(.04, .15, .42), v3(.13, .16, .4), v3(.2, .08, .36), v3(.22, .04, .38)},
		armR: []V3{v3(.04, -.15, .42), v3(.13, -.16, .4), v3(.2, -.08, .36), v3(.22, -.04, .38)}})
	sw := .03 * k.walk
	for _, a := range []float64{.6, 1.8, 3.0, 4.3, 5.5} {
		ca, sa := math.Cos(a), math.Sin(a)
		serniaTent(t, []V3{v3(ca*.05, sa*.05, .38), v3(ca*.1, sa*.1, .24), v3(ca*.12+sw, sa*.12, .1), v3(ca*.1-sw, sa*.1, -.02)}, .028, .005, k.skin, k.belly, false, V3{})
	}
	serniaCollar(t, k, .515, .1, .01)
	serniaBackPlates(t, k, surf, 2, 1)
	serniaPack(t, k, surf, 1)
	t.SetMat(MatMetal)
	q, _ := surf(.55, 0)
	t.Torus(q.Add(v3(-.04, 0, 0)), v3(-.3, 0, 1), .15, .008, 18, 3, k.trim)
	for i := 0; i < 4; i++ {
		a := math.Pi / 2 * float64(i)
		t.GlowDot(k.glow, q.Add(v3(-.04+.15*math.Cos(a), .15*math.Sin(a), .045*math.Cos(a))), .01)
	}
	t.Torus(v3(.25, 0, .37), v3(1, 0, .2), .045, .006, 14, 3, k.trim)
	t.Torus(v3(.25, 0, .37), v3(.2, 1, 0), .038, .004, 14, 3, k.glow.Mix(k.trim, .5))
	t.GlowDot(k.glow, v3(.25, 0, .37), .03+.025*k.atk)
	t.SetMat(MatGlass)
	t.Sphere(.25, 0, .37, .022, 8, k.glow.Mix(hexc(0xffffff), .45))
	m.Append(t)
}

// ---------------------------------------------------------------- living walker

// serniaMegasquid: the walker: a megasquid on six columnar legs with long grasping tentacles,
// plated skin and an obsidian saddle with a squibbon rider and a blade turret.
func serniaMegasquid(m *Mesh, k serniaKit) {
	m.SetMat(MatSkin)
	z := 1.05
	for i := 0; i < 6; i++ {
		a := float64(i)/6*2*math.Pi + math.Pi/6
		ca, sa := math.Cos(a), math.Sin(a)
		step := .1 * k.walk
		if i%2 == 1 {
			step = -step
		}
		top := v3(ca*.28, sa*.24, z-.05)
		knee := v3(ca*.5+step*.5, sa*.42, .55+math.Max(0, step)*.4)
		foot := v3(ca*.58+step, sa*.5, math.Max(0, step)*.6)
		m.SweepF([]V3{top, knee, foot}, v3(1, 0, 0), func(_ int, t float64) [][2]float64 {
			r := .14 - .03*t
			return secCirc(r, r, 10)
		}, k.skin.Mix(k.spot, .15), false)
		m.Cylinder(foot.X, foot.Y, foot.Z, .05, .16, 10, k.skin.Mix(k.belly, .2))
		for j := 0; j < 4; j++ {
			q := knee.Add(foot.Sub(knee).Mul(.15 + .2*float64(j)))
			m.Torus(q, foot.Sub(knee).Norm(), .135, .012, 10, 3, k.skin.Mix(k.spot, .35))
		}
		m.SetMat(MatMetal) // armoured knee caps
		out := v3(ca, sa, 0)
		serniaEll(m, knee.Add(out.Mul(.1)), FrameAlong(knee, knee.Add(out), v3(0, 0, 1)), .05, .13, .16, 10, k.armor)
		m.Torus(knee.Add(out.Mul(.11)), out, .1, .01, 10, 3, k.trim)
		m.GlowDot(k.glow, knee.Add(out.Mul(.16)), .015)
		m.SetMat(MatSkin)
	}
	serniaEll(m, v3(.35, 0, z+.12), serniaAxes, .32, .3, .28, 14, k.skin)
	for _, sy := range []float64{-1, 1} {
		serniaEye(m, k, v3(.55, sy*.17, z+.2), v3(1, sy*.6, .05), .055)
	}
	surf := serniaRev(m, v3(.1, 0, z+.05), v3(-1.05, 0, .5), v3(0, 0, 1), func(t float64) (float64, float64) {
		r := .42 * math.Pow(math.Sin(math.Pi*math.Min(1, .1+t*.9)), .6) * (1 - .3*t)
		if t > .985 {
			r = 0
		}
		return r, r * .95
	}, 16, 16, k.skin)
	serniaSpots(m, surf, 44, 11, .05, .9, .03, k.spot)
	m.SetMat(MatMetal)
	for j := 0; j < 5; j++ { // obsidian plates down the back, each rimmed in titanium
		for _, a := range []float64{math.Pi * .62, math.Pi * .38, math.Pi * .82, math.Pi * .18} {
			q, nr := surf(.12+.16*float64(j), a)
			f := FrameAlong(q, q.Add(nr), v3(-1, 0, 1))
			s := 1.
			if a < math.Pi*.3 || a > math.Pi*.7 {
				s = .7
			}
			serniaEll(m, q, f, .06, (.16-.02*float64(j))*s, (.13-.015*float64(j))*s, 10, k.armor)
			serniaEll(m, q.Sub(nr.Mul(.01)), f, .05, (.17-.02*float64(j))*s, (.04)*s, 8, k.trim.Mix(k.armor2, .5))
			m.GlowDot(k.glow, q.Add(nr.Mul(.06)), .012)
		}
	}
	m.SetMat(MatSkin)
	for _, sy := range []float64{-1, 1} {
		q, _ := surf(.82, sy*math.Pi/2)
		serniaFin(m, q, v3(-.1, sy*.32, .05), v3(-1.05, 0, .5), .36, .02, k.skin.Mix(k.spot, .2))
	}
	reach := .1 * k.atk
	for _, sy := range []float64{-1, 1} {
		serniaTent(m, []V3{v3(.6, sy*.1, z-.05), v3(.95+reach, sy*.22, z+.0), v3(1.25+reach, sy*.25, z+.35), v3(1.35+reach, sy*.12, z+.7), v3(1.28+reach, sy*.02, z+.8)}, .07, .02, k.skin, k.belly, true, v3(0, -sy, -1))
		serniaTent(m, []V3{v3(.62, sy*.05, z-.12), v3(.8, sy*.1, z-.4), v3(.86, sy*.08, z-.62), v3(.95, sy*.06, z-.7)}, .045, .012, k.skin, k.belly, true, v3(0, 0, -1))
		m.SetMat(MatMetal) // titanium bands on the grasping tentacles
		for _, p := range []V3{v3(.85+reach, sy*.2, z-.01), v3(1.18+reach, sy*.25, z+.25)} {
			m.Torus(p, v3(1, 0, .4), .065, .01, 10, 3, k.trim)
		}
		m.SetMat(MatSkin)
	}
	// head harness: a titanium band and sensor pods over the brow
	m.SetMat(MatMetal)
	m.Torus(v3(.38, 0, z+.12), v3(1, 0, .15), .31, .015, 18, 3, k.trim)
	serniaSensor(m, k, v3(.55, .1, z+.36), v3(1, .2, 0), .035)
	serniaSensor(m, k, v3(.55, -.1, z+.36), v3(1, -.2, 0), .035)
	sx, sz := .0, z+.5
	h := serniaHull{F: Frame{v3(sx-.3, 0, sz), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{0, .15, .45, .65}, W: []float64{.1, .26, .24, .12}, T: []float64{.04, .1, .09, .04}, B: []float64{.05, .1, .1, .05}, Z: []float64{0, .02, .03, .02}, E: .6}
	h.draw(m, k.armor, k.armor2, 10, 8)
	h.detail(m, k, .02, .63, 1)
	h.seam(m, .7, .1, .55, .008, k.glow)
	h.seam(m, -.7, .1, .55, .008, k.glow)
	h.stripe(m, 0, .05, .6, .02, k.pc)
	for _, sy := range []float64{-1, 1} { // saddle straps
		m.Rod(h.at(.3, sy*.95, false), v3(sx, sy*.3, z+.1), .012, .012, 5, k.armor2)
	}
	rec := -.06 * k.atk
	tu := serniaHull{F: Frame{v3(sx-.15+rec, 0, sz+.12), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{0, .12, .3, .9}, W: []float64{.06, .12, .08, .03}, T: []float64{.04, .08, .05, .025}, B: []float64{.02, .04, .03, .02}, Z: []float64{0, 0, 0, 0}, E: .6}
	tu.draw(m, k.armor, k.armor2, 10, 6)
	tu.seam(m, 0, .2, .85, .006, k.glow)
	tu.vents(m, k, .5, .05, .25, .006, 3)
	for j := 0; j < 3; j++ {
		m.Torus(v3(sx+.45+.1*float64(j)+rec, 0, sz+.12), v3(1, 0, 0), .035-.004*float64(j), .006, 10, 3, k.trim)
	}
	m.GlowDot(k.glow, v3(sx+.76+rec, 0, sz+.12), .03+.04*k.atk)
	// rider: a small squibbon head and mantle in the saddle
	m.SetMat(MatSkin)
	serniaEll(m, v3(sx+.25, 0, sz+.14), serniaAxes, .07, .065, .06, 10, k.skin.Mix(k.belly, .1))
	for _, sy := range []float64{-1, 1} {
		serniaEye(m, k, v3(sx+.31, sy*.03, sz+.155), v3(1, sy*.3, 0), .018)
	}
	serniaRev(m, v3(sx+.24, 0, sz+.17), v3(-.1, 0, .3), v3(1, 0, 0), func(t float64) (float64, float64) {
		r := .07 * math.Sin(math.Pi*math.Min(1, .12+t*.88))
		return r, r
	}, 8, 8, k.skin)
}

// ---------------------------------------------------------------- machines

// serniaHoverTank: a squid-shaped hover tank: a blade hull with a rounded head at the bow and the
// mantle tip with broad fins at the stern, segmented manipulator arms under the bow, a low blade
// turret with twin lances (artillery: one long lance raised; anti-air: twin spines pointing up),
// a glass blister with the pilot, glowing seams and a lift field.
func serniaHoverTank(m *Mesh, k serniaKit, r Role) {
	z := .38 + .015*k.walk
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(0, 0, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-1.15, -.85, -.3, .3, .7, .95}, W: []float64{.03, .22, .42, .44, .34, .12},
		T: []float64{.02, .1, .22, .24, .18, .06}, B: []float64{.02, .08, .14, .14, .12, .05}, Z: []float64{.05, .04, 0, 0, -.01, -.02}, E: .55}
	h.draw(m, k.armor, k.armor2, 22, 12)
	h.detail(m, k, -.85, .8, 2)
	for _, u := range []float64{-.55, .55} {
		h.seam(m, u, -.8, .8, .008, k.glow)
	}
	h.seam(m, 0, -1.05, -.35, .01, k.glow)
	h.stripe(m, .8, -.6, .5, .025, k.pc)
	h.stripe(m, -.8, -.6, .5, .025, k.pc)
	for _, sy := range []float64{-1, 1} {
		serniaMachFin(m, k, v3(-.78, sy*.16, z+.04), v3(-.12, sy*.42, .0), v3(1, 0, 0), .42, .022)
		m.SetMat(MatMetal)
		a, b := h.at(.62, sy*.25, true), h.at(.8, sy*.45, true) // sensor slits on the bow
		up := v3(0, 0, .006)
		m.Glow(k.glow.Mix(k.iris, .3), a.Add(up), b.Add(up), b.Add(up).Add(v3(-.02, 0, .018)), a.Add(up).Add(v3(-.03, 0, .02)))
		for j := 0; j < 2; j++ { // manipulators under the bow
			y := sy * (.1 + .12*float64(j))
			reach := .06 * k.atk * float64(1-j)
			serniaCable(m, k, []V3{v3(.55, y, z-.1), v3(.8+reach, y*1.15, z-.24), v3(1.02+reach, y*1.05, z-.32), v3(1.12+reach, y*.85, z-.3)}, .026, true)
		}
		// side skirt with emitter pods
		serniaEmitters(m, k, []V3{v3(-.45, sy*.3, z-.1), v3(.1, sy*.34, z-.1), v3(.55, sy*.26, z-.09)}, .06)
		serniaSensor(m, k, h.at(.45, sy*.6, true), v3(1, sy*.5, 0), .03)
	}
	rec := -.08 * k.atk
	t := serniaHull{F: Frame{v3(-.2, 0, z+.22), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-.2, 0, .25, .42}, W: []float64{.06, .2, .18, .06}, T: []float64{.03, .1, .08, .03}, B: []float64{.01, .02, .02, .01}, Z: []float64{0, 0, 0, 0}, E: .6}
	t.draw(m, k.armor, k.armor2, 10, 8)
	t.seam(m, 0, -.15, .38, .008, k.glow)
	t.vents(m, k, .55, -.15, .15, .008, 4)
	t.vents(m, k, -.55, -.15, .15, .008, 4)
	t.plate(m, .02, .3, .3, .8, .012, k.armor.Mix(k.armor2, .3), k.line)
	t.plate(m, .02, .3, -.8, -.3, .012, k.armor.Mix(k.armor2, .3), k.line)
	switch r {
	case RArtillery:
		a, b := v3(-.25, 0, z+.3), v3(.75+rec, 0, z+.78+rec*.5)
		m.Rod(a, b, .06, .035, 10, k.armor2)
		for j := 0; j < 3; j++ {
			m.Torus(a.Add(b.Sub(a).Mul(.55+.14*float64(j))), b.Sub(a), .06-.008*float64(j), .009, 10, 3, k.trim)
		}
		m.GlowDot(k.glow, b, .04+.04*k.atk)
	case RMobileAA:
		for _, sy := range []float64{-1, 1} {
			a, b := v3(-.05, sy*.09, z+.3), v3(.3+rec, sy*.12, z+.95)
			m.Rod(a, b, .03, .02, 8, k.armor2)
			m.Torus(a.Add(b.Sub(a).Mul(.7)), b.Sub(a), .035, .007, 8, 3, k.trim)
			m.GlowDot(k.glow, b, .03+.03*k.atk)
		}
	default:
		for _, sy := range []float64{-1, 1} {
			m.Rod(v3(.2+rec, sy*.08, z+.27), v3(.95+rec, sy*.08, z+.3), .028, .02, 8, k.armor2)
			for j := 0; j < 3; j++ {
				m.Torus(v3(.55+.06*float64(j)+rec, sy*.08, z+.285), v3(1, 0, .04), .032, .006, 8, 3, k.armor.Mix(k.trim, .3))
			}
			m.Torus(v3(.88+rec, sy*.08, z+.3), v3(1, 0, .04), .03, .007, 10, 3, k.trim)
			m.GlowDot(k.glow, v3(.97+rec, sy*.08, z+.3), .025+.03*k.atk)
		}
	}
	serniaPilot(m, k, v3(.38, 0, z+.18), .12)
	serniaLiftField(m, v3(0, 0, .01), .95, .45, k.glow.Mix(hexc(0xffffff), .25))
}

// serniaPilot: a squibbon head in a glass blister on a titanium ring.
func serniaPilot(m *Mesh, k serniaKit, c V3, r float64) {
	m.SetMat(MatSkin)
	s := r / .12
	serniaEll(m, c.Add(v3(0, 0, .07*s)), serniaAxes, .07*s, .06*s, .055*s, 10, k.skin)
	for _, sy := range []float64{-1, 1} {
		serniaEye(m, k, c.Add(v3(.05*s, sy*.028*s, .09*s)), v3(1, sy*.3, 0), .016*s)
	}
	m.SetMat(MatMetal)
	m.Torus(c, v3(0, 0, 1), r*1.02, r*.08, 14, 3, k.trim)
	m.Rod(c.Add(v3(-r*.95, 0, r*.1)), c.Add(v3(-r*.2, 0, r*1.3)), r*.06, r*.06, 5, k.trim)
	m.SetMat(MatGlass)
	m.Dome(c.X, c.Y, c.Z, r, r*1.33, 12, k.glow.Mix(hexc(0xffffff), .55))
	m.SetMat(MatMetal)
}

// serniaSkiff: the light hover scout: a slim squid hull, no turret, two lances along the bow,
// a long pilot canopy and swept stern fins.
func serniaSkiff(m *Mesh, k serniaKit) {
	z := .3 + .015*k.walk
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(0, 0, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-1.0, -.7, -.2, .4, .8, 1.0}, W: []float64{.02, .16, .26, .25, .16, .04},
		T: []float64{.02, .08, .15, .14, .08, .02}, B: []float64{.02, .05, .08, .08, .05, .02}, Z: []float64{.04, .03, 0, 0, -.01, -.02}, E: .5}
	h.draw(m, k.armor, k.armor2, 18, 10)
	h.detail(m, k, -.7, .75, 1)
	h.seam(m, 0, -.9, -.25, .008, k.glow)
	for _, u := range []float64{-.6, .6} {
		h.seam(m, u, -.6, .8, .006, k.glow)
		h.stripe(m, u*1.35, -.4, .5, .018, k.pc)
	}
	for _, sy := range []float64{-1, 1} {
		serniaMachFin(m, k, v3(-.62, sy*.1, z+.03), v3(-.16, sy*.36, .02*k.walk), v3(1, 0, 0), .36, .018)
		m.SetMat(MatMetal)
		rec := -.05 * k.atk
		m.Rod(v3(.1+rec, sy*.2, z+.02), v3(.95+rec, sy*.16, z+.02), .022, .016, 8, k.armor2)
		m.Torus(v3(.85+rec, sy*.165, z+.02), v3(1, 0, 0), .024, .005, 8, 3, k.trim)
		m.GlowDot(k.glow, v3(.96+rec, sy*.16, z+.02), .02+.03*k.atk)
		serniaCable(m, k, []V3{v3(.6, sy*.06, z-.06), v3(.8, sy*.08, z-.16), v3(.95, sy*.06, z-.2)}, .018, true)
		serniaEmitters(m, k, []V3{v3(-.35, sy*.17, z-.07), v3(.3, sy*.17, z-.07)}, .045)
	}
	serniaSensor(m, k, v3(.55, 0, z+.1), v3(1, 0, 0), .028)
	serniaPilot(m, k, v3(.18, 0, z+.1), .1)
	serniaLiftField(m, v3(0, 0, .01), .8, .32, k.glow.Mix(hexc(0xffffff), .25))
}

// serniaJetRider: a squibbon riding a slim cuttlefish jet-sled, its long arm on the gun.
func serniaJetRider(m *Mesh, k serniaKit) {
	z := .28 + .015*k.walk
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(0, 0, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-.75, -.5, -.1, .35, .65, .8}, W: []float64{.03, .13, .19, .17, .1, .03},
		T: []float64{.02, .06, .1, .09, .05, .02}, B: []float64{.02, .05, .07, .07, .04, .02}, Z: []float64{.02, .02, 0, 0, -.01, -.02}, E: .5}
	h.draw(m, k.armor, k.armor2, 16, 10)
	h.detail(m, k, -.55, .65, 1)
	h.seam(m, 0, .1, .7, .006, k.glow)
	h.stripe(m, .75, -.4, .4, .014, k.pc)
	h.stripe(m, -.75, -.4, .4, .014, k.pc)
	for _, sy := range []float64{-1, 1} {
		serniaMachFin(m, k, v3(-.45, sy*.08, z+.02), v3(-.1, sy*.3, .02*k.walk), v3(1, 0, 0), .3, .015)
		m.SetMat(MatMetal)
		m.GlowDot(k.glow, v3(-.7, sy*.04, z), .03)
		serniaEmitters(m, k, []V3{v3(-.3, sy*.1, z-.05), v3(.3, sy*.1, z-.05)}, .035)
	}
	rec := -.05 * k.atk
	m.Rod(v3(.25+rec, 0, z+.06), v3(.82+rec, 0, z+.06), .02, .016, 8, k.armor2)
	m.Torus(v3(.7+rec, 0, z+.06), v3(1, 0, 0), .024, .005, 8, 3, k.trim)
	m.GlowDot(k.glow, v3(.83+rec, 0, z+.06), .02+.03*k.atk)
	serniaSensor(m, k, v3(.5, 0, z+.1), v3(1, 0, 0), .022)
	// the rider sits in a saddle, short arms gripping the hull
	t := NewMesh()
	t.Unit, t.ZBuf = true, true
	surf := serniaSquibbon(t, k, serniaSqOpt{mantleH: .46, mantleR: .12, bulk: .8, noLegs: true,
		armL: []V3{v3(.04, .12, .35), v3(.12, .14, .3), v3(.22+rec, .06, .27), v3(.28+rec, .02, .27)},
		armR: []V3{v3(.03, -.12, .35), v3(.1, -.16, .28), v3(.12, -.14, .2), v3(.1, -.12, .17)}})
	for _, a := range []float64{1.2, 2.4, 3.9, 5.1} {
		ca, sa := math.Cos(a), math.Sin(a)
		serniaTent(t, []V3{v3(ca*.04, sa*.04, .3), v3(ca*.1, sa*.12, .22), v3(ca*.12, sa*.16, .18)}, .028, .006, k.skin, k.belly, false, V3{})
	}
	serniaCollar(t, k, .42, .08, .008)
	serniaBackPlates(t, k, surf, 2, .8)
	t.Transform(func(a V3) V3 { return a.Add(v3(-.12, 0, z-.1)) })
	m.Append(t)
	serniaLiftField(m, v3(0, 0, .01), .62, .24, k.glow.Mix(hexc(0xffffff), .25))
}

// serniaCuttleShip: a sleek cuttlefish gunship: a broad flat blade hull with an undulating
// fin wing along its flanks, a bundle of cable tentacles trailing, glowing photophore seams.
func serniaCuttleShip(m *Mesh, k serniaKit) {
	z := 1.1
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(0, 0, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-.9, -.6, 0, .5, .8, .95}, W: []float64{.06, .24, .34, .3, .2, .06},
		T: []float64{.03, .1, .16, .15, .1, .03}, B: []float64{.03, .07, .1, .1, .07, .03}, Z: []float64{0, 0, 0, 0, 0, 0}, E: .5}
	h.draw(m, k.armor, k.armor2, 20, 12)
	h.detail(m, k, -.7, .8, 2)
	h.seam(m, 0, -.75, .85, .01, k.glow)
	h.stripe(m, .55, -.5, .6, .02, k.pc)
	h.stripe(m, -.55, -.5, .6, .02, k.pc)
	for _, sy := range []float64{-1, 1} {
		n := 13
		for j := 0; j < n; j++ {
			x := -.72 + 1.5*float64(j)/float64(n-1)
			w, _, _, _ := h.sec(x)
			span := .12 + .16*math.Sin(math.Pi*float64(j)/float64(n-1))
			wave := .04 * math.Sin(float64(j)*.8+k.walk*2)
			serniaFin(m, v3(x, sy*w*.9, z+.01), v3(-.01, sy*span, wave), v3(1, 0, 0), .2, .01, k.armor2)
			m.Rod(v3(x+.07, sy*w*.88, z+.012), v3(x+.06, sy*(w*.9+span*.9), z+wave+.012), .006, .004, 4, k.trim)
			if j%2 == 0 {
				m.GlowDot(k.glow, v3(x-.03, sy*(w*.9+span*.85), z+wave+.012), .011)
			}
		}
		serniaSensor(m, k, v3(.7, sy*.12, z+.08), v3(1, sy*.3, 0), .035)
		m.SetMat(MatMetal)
	}
	// a dorsal blade with a glass canopy
	b := serniaHull{F: Frame{v3(-.15, 0, z+.13), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{0, .15, .45, .6}, W: []float64{.03, .09, .07, .02}, T: []float64{.02, .08, .05, .01}, B: []float64{.01, .01, .01, .01}, Z: []float64{0, 0, 0, 0}, E: .6}
	b.draw(m, k.armor, k.armor2, 10, 6)
	b.seam(m, 0, .05, .55, .005, k.glow)
	m.SetMat(MatGlass)
	serniaEll(m, v3(.45, 0, z+.15), serniaAxes, .12, .06, .045, 10, k.glow.Mix(hexc(0xffffff), .55))
	m.SetMat(MatMetal)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		y, zz := math.Cos(a)*.08, math.Sin(a)*.05
		sw := .04 * math.Sin(k.walk*2+float64(i))
		ctrl := []V3{v3(-.85, y, z+zz), v3(-1.15, y*1.6+sw, z+zz-.08), v3(-1.45, y*1.9-sw, z+zz-.2), v3(-1.7, y*1.6, z+zz-.38)}
		serniaCable(m, k, ctrl, .025, i%2 == 0)
	}
	rec := -.05 * k.atk
	for _, sy := range []float64{-1, 1} {
		m.Rod(v3(-.1+rec, sy*.16, z-.1), v3(.75+rec, sy*.16, z-.1), .04, .025, 8, k.armor2)
		for j := 0; j < 3; j++ {
			m.Torus(v3(.35+.08*float64(j)+rec, sy*.16, z-.1), v3(1, 0, 0), .038-.003*float64(j), .006, 8, 3, k.trim)
		}
		m.GlowDot(k.glow, v3(.77+rec, sy*.16, z-.1), .025+.03*k.atk)
	}
	serniaEmitters(m, k, []V3{v3(-.4, 0, z-.08), v3(.2, 0, z-.09)}, .06)
}

// serniaInterceptor: a fast squid interceptor flying mantle first: a long narrow blade hull,
// arrow fins at the nose, a pilot canopy behind them, short cable tentacles streaming behind.
func serniaInterceptor(m *Mesh, k serniaKit) {
	z := 1.1
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(0, 0, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-.95, -.7, -.2, .45, .85, 1.05}, W: []float64{.08, .16, .2, .17, .09, .015},
		T: []float64{.04, .08, .12, .1, .05, .01}, B: []float64{.04, .06, .08, .07, .04, .01}, Z: []float64{0, 0, 0, 0, 0, 0}, E: .5}
	h.draw(m, k.armor, k.armor2, 20, 10)
	h.detail(m, k, -.75, .9, 1)
	h.seam(m, 0, -.6, .95, .008, k.glow)
	for _, sy := range []float64{-1, 1} {
		h.stripe(m, sy*.6, -.6, .3, .015, k.pc)
		// arrow fins near the nose, swept back
		serniaMachFin(m, k, v3(.55, sy*.1, z), v3(-.25, sy*.55, .03*k.walk), v3(1, 0, 0), .5, .016)
		// small stabiliser fins at the head end
		serniaMachFin(m, k, v3(-.75, sy*.08, z), v3(-.08, sy*.2, .04), v3(1, 0, 0), .2, .01)
		m.SetMat(MatMetal)
		rec := -.05 * k.atk
		m.Rod(v3(-.2+rec, sy*.2, z-.06), v3(.6+rec, sy*.2, z-.06), .025, .018, 8, k.armor2)
		m.Torus(v3(.45+rec, sy*.2, z-.06), v3(1, 0, 0), .028, .005, 8, 3, k.trim)
		m.GlowDot(k.glow, v3(.61+rec, sy*.2, z-.06), .02+.03*k.atk)
		m.Rod(v3(-.82, sy*.06, z-.02), v3(-.98, sy*.06, z-.02), .035, .03, 8, k.armor2) // jet nozzles at the head end
		m.GlowDot(k.glow, v3(-.99, sy*.06, z-.02), .025)
	}
	m.SetMat(MatGlass)
	serniaEll(m, v3(.05, 0, z+.1), serniaAxes, .22, .08, .06, 12, k.glow.Mix(hexc(0xffffff), .55))
	m.SetMat(MatMetal)
	m.Torus(v3(.05, 0, z+.08), v3(0, 0, 1), .2, .008, 16, 3, k.trim)
	serniaSensor(m, k, v3(.75, 0, z+.05), v3(1, 0, 0), .025)
	for i := 0; i < 4; i++ {
		y := -.06 + .04*float64(i)
		sw := .04 * math.Sin(k.walk*2+float64(i))
		serniaCable(m, k, []V3{v3(-.9, y, z), v3(-1.15, y*1.6+sw, z-.03), v3(-1.4, y*1.8-sw, z-.08)}, .02, false)
		m.GlowDot(k.glow, v3(-1.4, y*1.8, z-.08), .015)
	}
}

// serniaPhantom: a drifting ocean-phantom colony harnessed as a transport: a crested gas float
// with chromatophore skin and glowing nodes, titanium harness rings, an obsidian gondola pod
// and long trailing tendrils.
func serniaPhantom(m *Mesh, k serniaKit, gondola bool) {
	z := 1.55
	m.SetMat(MatPaint)
	surf := serniaRev(m, v3(-.7, 0, z), v3(1.4, 0, .12), v3(0, 0, 1), func(t float64) (float64, float64) {
		r := math.Pow(math.Sin(math.Pi*t), .6) * (1 - .15*t)
		return .27 * r, .22 * r
	}, 18, 16, k.belly.Mix(k.glow, .25))
	m.SetMat(MatSkin)
	serniaSpots(m, surf, 30, 3, .1, .9, .02, k.skin)
	n := 9
	for j := 0; j < n; j++ {
		t := .12 + .76*float64(j)/float64(n-1)
		q, _ := surf(t, math.Pi/2)
		hgt := .14 * math.Sin(math.Pi*float64(j)/float64(n-1))
		serniaFin(m, q.Sub(v3(0, 0, .02)), v3(-.02, 0, hgt+.04), v3(1, 0, .1), .2, .008, k.skin.Mix(k.glow, .15))
	}
	for j := 0; j < 6; j++ {
		for _, a := range []float64{-math.Pi/2 + .6, -math.Pi/2 - .6} {
			q, nr := surf(.15+.14*float64(j), a)
			m.GlowDot(k.glow, q.Add(nr.Mul(.005)), .022)
		}
	}
	for i := 0; i < 8; i++ {
		x := -.38 + .1*float64(i)
		y := .08 * math.Sin(float64(i)*2.1)
		top := v3(x, y, z-.2)
		m.Sphere(top.X, top.Y, top.Z-.03, .04, 6, k.skin.Mix(k.glow, .15))
		L := .9 + .35*math.Sin(float64(i)*1.7)
		sw := .05 * math.Sin(k.walk*2+float64(i))
		serniaTent(m, []V3{top, top.Add(v3(-.05+sw, y, -.35*L)), top.Add(v3(-.12-sw, -y, -.7*L)), top.Add(v3(-.16+sw, y*.5, -1.05*L)), top.Add(v3(-.2, 0, -1.3*L))}, .016, .004, k.skin.Mix(k.glow, .2), RGB{}, false, V3{})
		m.GlowDot(k.glow, top.Add(v3(-.2, 0, -1.3*L)), .014)
	}
	m.SetMat(MatMetal)
	for _, x := range []float64{-.42, -.14, .14, .42} {
		r := .28*math.Pow(math.Sin(math.Pi*(x+.7)/1.4), .6) + .015
		m.Torus(v3(x, 0, z), v3(1, 0, .05), r, .016, 16, 4, k.trim)
		for _, sy := range []float64{-1, 1} {
			m.Sphere(x, sy*r, z, .022, 6, k.armor2)
		}
	}
	m.Torus(v3(0, 0, z+.006), v3(1, 0, .05), .29, .012, 16, 3, k.pc)
	for _, sy := range []float64{-1, 1} { // harness spars
		m.Rod(v3(-.42, sy*.22, z), v3(.42, sy*.22, z), .01, .01, 5, k.armor2)
	}
	if gondola {
		g := serniaHull{F: Frame{v3(-.25, 0, z-.4), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
			X: []float64{0, .1, .4, .55}, W: []float64{.03, .1, .09, .03}, T: []float64{.02, .06, .05, .02}, B: []float64{.02, .08, .06, .02}, Z: []float64{0, 0, 0, 0}, E: .6}
		g.draw(m, k.armor, k.armor2, 10, 8)
		g.detail(m, k, .05, .5, 1)
		g.seam(m, 0, .05, .5, .006, k.glow)
		g.stripe(m, .6, .08, .45, .008, k.pc)
		m.Rod(v3(-.1, 0, z-.25), v3(-.05, 0, z-.36), .012, .012, 6, k.trim)
		m.Rod(v3(.15, 0, z-.25), v3(.12, 0, z-.36), .012, .012, 6, k.trim)
		m.GlowDot(k.glow, v3(.32, 0, z-.4), .03)
		serniaSensor(m, k, v3(.28, 0, z-.46), v3(1, 0, -.3), .02)
	}
}

// serniaArmada: the capital ships: a long squid hull flying mantle first, broad fins at the bow,
// a swept blade bridge, glass float cells along the flanks, a sensor head at the stern with eight
// cable tentacles trailing. The command flagship adds an obsidian nautilus crest with halo rings
// and two more lances.
func serniaArmada(m *Mesh, k serniaKit, command bool) {
	z := 1.0
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(0, 0, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-1.25, -1.0, -.3, .5, 1.1, 1.45}, W: []float64{.18, .3, .42, .4, .24, .03},
		T: []float64{.12, .18, .28, .26, .14, .02}, B: []float64{.1, .14, .2, .2, .12, .02}, Z: []float64{0, 0, 0, 0, 0, 0}, E: .5}
	h.draw(m, k.armor, k.armor2, 26, 14)
	h.detail(m, k, -1.1, 1.25, 3)
	for _, u := range []float64{-.62, -.3, .3, .62} {
		h.seam(m, u, -1.1, 1.3, .009, k.glow)
	}
	h.stripe(m, .85, -1.0, .9, .03, k.pc)
	h.stripe(m, -.85, -1.0, .9, .03, k.pc)
	for _, sy := range []float64{-1, 1} {
		serniaMachFin(m, k, v3(.95, sy*.18, z+.02), v3(-.35, sy*.75, .04*k.walk), v3(1, 0, 0), .7, .03)
		for j := 0; j < 3; j++ { // float cells
			x := -.7 + .5*float64(j)
			m.SetMat(MatGlass)
			serniaEll(m, v3(x, sy*.44, z-.04), serniaAxes, .17, .07, .08, 10, k.glow.Mix(k.armor2, .5))
			m.SetMat(MatMetal)
			for _, dx := range []float64{-.1, 0, .1} {
				m.Torus(v3(x+dx, sy*.44, z-.04), v3(1, 0, 0), .08*math.Sqrt(1-dx*dx/.03), .01, 10, 3, k.trim)
			}
			m.Rod(v3(x, sy*.3, z-.02), v3(x, sy*.39, z-.03), .02, .02, 6, k.armor2)
		}
		rec := -.05 * k.atk
		lances := []float64{-.15}
		if command {
			lances = append(lances, .35)
		}
		for _, x := range lances {
			m.Rod(v3(x-.3+rec, sy*.3, z-.18), v3(x+.55+rec, sy*.3, z-.18), .05, .03, 8, k.armor2)
			for j := 0; j < 3; j++ {
				m.Torus(v3(x+.25+.07*float64(j)+rec, sy*.3, z-.18), v3(1, 0, 0), .045, .008, 8, 3, k.trim)
			}
			m.GlowDot(k.glow, v3(x+.56+rec, sy*.3, z-.18), .03+.04*k.atk)
		}
		serniaSensor(m, k, v3(-1.18, sy*.12, z+.08), v3(-1, sy*.3, 0), .05)
		m.SetMat(MatMetal)
		for j := 0; j < 4; j++ { // point-defence blisters along the flanks
			x := -.8 + .5*float64(j)
			p := h.at(x, sy*.75, true)
			m.Dome(p.X, p.Y, p.Z, .05, .05, 8, k.armor2)
			m.Rod(p.Add(v3(0, 0, .04)), p.Add(v3(.12, sy*.02, .05)), .008, .006, 5, k.trim)
		}
	}
	serniaEmitters(m, k, []V3{v3(-.8, .15, z-.14), v3(-.8, -.15, z-.14), v3(.0, .2, z-.18), v3(.0, -.2, z-.18), v3(.7, 0, z-.12)}, .07)
	// bridge: a swept blade fin on the back
	b := serniaHull{F: Frame{v3(-.55, 0, z+.22), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{0, .2, .6, .9}, W: []float64{.05, .14, .1, .02}, T: []float64{.05, .22, .14, .02}, B: []float64{.01, .02, .02, .01}, Z: []float64{0, 0, 0, 0}, E: .6}
	b.draw(m, k.armor, k.armor2, 12, 8)
	b.detail(m, k, .05, .85, 1)
	b.seam(m, 0, .1, .8, .007, k.glow)
	m.SetMat(MatGlass)
	serniaEll(m, v3(-.22, 0, z+.4), serniaAxes, .1, .07, .04, 10, k.glow.Mix(hexc(0xffffff), .5))
	m.SetMat(MatMetal)
	for j := 0; j < 3; j++ {
		m.Rod(v3(-.42+.05*float64(j), 0, z+.42), v3(-.5+.05*float64(j), 0, z+.62-.04*float64(j)), .008, .005, 5, k.trim)
	}
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		y, zz := math.Cos(a)*.13, math.Sin(a)*.09
		sw := .05 * math.Sin(k.walk*2+float64(i))
		ctrl := []V3{v3(-1.2, y, z+zz), v3(-1.5, y*1.5+sw, z+zz-.06), v3(-1.85, y*1.8-sw, z+zz-.16), v3(-2.15, y*1.5, z+zz-.3)}
		serniaCable(m, k, ctrl, .035, i%2 == 0)
	}
	if command {
		serniaSpiral(m, v3(.15, 0, z+.62), Frame{V3{}, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, .55, .55, k.armor2, k.trim, true, k.glow)
		for j := 0; j < 2; j++ {
			m.Torus(v3(.15, 0, z+.62), v3(.3, 0, 1), .44+.1*float64(j), .012, 22, 3, k.trim.Mix(k.glow, .3))
		}
	}
}

// serniaLancePlatform: the super weapon: a long sleek hover platform shaped like a squid, a tall
// spiral-wrapped lance with halo rings, siphon float cells along the sides, manipulators at the
// bow and a wide lift field.
func serniaLancePlatform(m *Mesh, k serniaKit) {
	z := .5 + .02*k.walk
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(0, 0, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-1.9, -1.4, -.4, .6, 1.4, 1.75}, W: []float64{.05, .4, .75, .75, .5, .12},
		T: []float64{.04, .2, .35, .35, .22, .06}, B: []float64{.04, .14, .22, .22, .16, .05}, Z: []float64{.06, .04, 0, 0, -.02, -.03}, E: .5}
	h.draw(m, k.armor, k.armor2, 28, 14)
	h.detail(m, k, -1.5, 1.55, 3)
	for _, u := range []float64{-.6, -.3, .3, .6} {
		h.seam(m, u, -1.5, 1.5, .012, k.glow)
	}
	h.stripe(m, .82, -1.2, 1.2, .035, k.pc)
	h.stripe(m, -.82, -1.2, 1.2, .035, k.pc)
	for _, sy := range []float64{-1, 1} {
		serniaMachFin(m, k, v3(-1.35, sy*.3, z+.05), v3(-.3, sy*1.15, .05), v3(1, 0, 0), .9, .045)
		// float cells on swept outrigger arms
		for j := 0; j < 4; j++ {
			x := -.9 + .55*float64(j)
			y := 1.0 - .08*math.Abs(float64(j)-1.5)
			m.SetMat(MatGlass)
			serniaEll(m, v3(x, sy*y, z+.05), serniaAxes, .2, .11, .13, 10, k.glow.Mix(k.armor2, .5))
			m.SetMat(MatMetal)
			for _, dx := range []float64{-.12, 0, .12} {
				m.Torus(v3(x+dx, sy*y, z+.05), v3(1, 0, 0), .12*math.Sqrt(1-dx*dx/.045), .013, 10, 3, k.trim)
			}
			serniaFin(m, v3(x, sy*.55, z+.06), v3(-.05, sy*(y-.62), 0), v3(1, 0, 0), .22, .03, k.armor)
			m.Rod(v3(x, sy*.55, z+.02), v3(x, sy*(y-.1), z+.02), .025, .025, 6, k.armor2)
		}
		pts := []V3{v3(1.4, sy*.2, z-.1), v3(1.8, sy*.32, z-.3), v3(2.1, sy*.25, z-.4), v3(2.25, sy*.15, z-.3)}
		serniaCable(m, k, pts, .06, true)
		serniaSensor(m, k, h.at(1.2, sy*.45, true), v3(1, sy*.4, 0), .06)
		for j := 0; j < 3; j++ { // secondary lance turrets
			p := h.at(-.6+.6*float64(j), sy*.62, true)
			m.Dome(p.X, p.Y, p.Z, .08, .07, 10, k.armor2)
			m.Rod(p.Add(v3(0, 0, .05)), p.Add(v3(.25, sy*.04, .08)), .015, .01, 6, k.trim)
			m.GlowDot(k.glow, p.Add(v3(.26, sy*.04, .08)), .015+.02*k.atk)
		}
	}
	serniaEmitters(m, k, []V3{v3(-1.0, .35, z-.16), v3(-1.0, -.35, z-.16), v3(.0, .45, z-.2), v3(.0, -.45, z-.2), v3(1.0, .3, z-.16), v3(1.0, -.3, z-.16)}, .1)
	base := v3(.1, 0, z+.35)
	top := v3(.9, 0, z+2.6)
	// the lance mount: a ring of buttress fins round its foot
	for j := 0; j < 5; j++ {
		a := 2 * math.Pi * float64(j) / 5
		d := v3(math.Cos(a), math.Sin(a), 0)
		serniaFin(m, base.Add(d.Mul(.12)), d.Mul(.3).Add(v3(0, 0, -.12)), v3(0, 0, 1).Add(d.Mul(-.2)), .5, .025, k.armor)
	}
	m.Rod(base, top, .14, .05, 12, k.armor2)
	for j := 0; j < 8; j++ {
		c := base.Add(top.Sub(base).Mul(.05 + .1*float64(j)))
		m.Torus(c, top.Sub(base), .14-.085*(.05+.1*float64(j))+.01, .01, 12, 3, k.armor.Mix(k.trim, .3))
	}
	for j := 0; j < 26; j++ { // the glowing spiral wrap
		t := float64(j) / 26
		a := t*6*math.Pi + k.atk*1.5
		c := base.Add(top.Sub(base).Mul(t))
		r := .14 - .09*t + .04
		m.GlowDot(k.glow, c.Add(v3(math.Cos(a)*r*.3, math.Sin(a)*r, math.Cos(a)*r*.8)), .022)
	}
	for j := 0; j < 3; j++ {
		c := base.Add(top.Sub(base).Mul(.45 + .2*float64(j)))
		m.Torus(c, top.Sub(base), .32-.07*float64(j), .02, 20, 3, k.trim)
	}
	m.GlowDot(k.glow, top, .14+.08*k.atk)
	m.SetMat(MatGlass)
	m.Sphere(top.X, top.Y, top.Z, .1, 10, k.glow.Mix(hexc(0xffffff), .4))
	serniaLiftField(m, v3(0, 0, .01), 1.8, .75, k.glow.Mix(hexc(0xffffff), .25))
}

// serniaHauler: the trade unit: a broad cuttlefish cargo hull hovering over its lift field
// (every land trader hovers, m730), glass cargo cells on the back, manipulators folded under the
// bow and glowing vent strips along the skirt.
func serniaHauler(m *Mesh, k serniaKit, fly bool) {
	z := .32
	if fly {
		z = .6
	}
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(0, 0, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-1.0, -.8, -.2, .5, .85, 1.0}, W: []float64{.1, .3, .4, .4, .3, .1},
		T: []float64{.05, .14, .2, .2, .14, .05}, B: []float64{.04, .1, .13, .13, .1, .04}, Z: []float64{.02, .01, 0, 0, -.01, -.02}, E: .45}
	h.draw(m, k.armor, k.armor2, 18, 12)
	h.detail(m, k, -.8, .85, 1)
	h.seam(m, 0, -.8, .9, .008, k.glow)
	h.stripe(m, .82, -.7, .7, .025, k.pc)
	h.stripe(m, -.82, -.7, .7, .025, k.pc)
	for j := 0; j < 3; j++ { // cargo cells
		x := -.55 + .42*float64(j)
		m.SetMat(MatGlass)
		serniaEll(m, v3(x, 0, z+.26), serniaAxes, .17, .2, .1, 10, k.glow.Mix(k.belly, .55))
		m.SetMat(MatMetal)
		for _, dx := range []float64{-.09, 0, .09} {
			m.Torus(v3(x+dx, 0, z+.26), v3(1, 0, 0), .19*math.Sqrt(1-dx*dx/.03), .012, 12, 3, k.trim)
		}
		m.Rod(v3(x, 0, z+.17), v3(x, 0, z+.2), .06, .06, 8, k.armor2)
	}
	for _, sy := range []float64{-1, 1} {
		serniaMachFin(m, k, v3(-.7, sy*.2, z+.02), v3(-.12, sy*.3, .0), v3(1, 0, 0), .3, .016)
		m.SetMat(MatMetal)
		for _, x := range []float64{-.5, 0, .5} { // vent strips just above the skirt edge
			w, _, b, zz := h.sec(x)
			p := v3(x, sy*w*.92, z+zz-b*.3)
			m.Glow(k.glow, p.Add(v3(-.15, 0, 0)), p.Add(v3(.15, 0, 0)), p.Add(v3(.15, 0, .03)), p.Add(v3(-.15, 0, .03)))
		}
		serniaCable(m, k, []V3{v3(.75, sy*.12, z-.06), v3(.9, sy*.14, z-.14), v3(.98, sy*.1, z-.14)}, .022, true)
		serniaEmitters(m, k, []V3{v3(-.5, sy*.2, z-.1), v3(.4, sy*.22, z-.1)}, .05)
	}
	serniaSensor(m, k, v3(.85, 0, z+.08), v3(1, 0, 0), .03)
	serniaPilot(m, k, v3(.62, 0, z+.12), .09)
	if !fly { // the lift field on the ground, wider than the hull so the glow shows round it
		serniaLiftField(m, v3(0, 0, .004), 1.12, .5, k.glow.Mix(hexc(0xffffff), .2))
		ring := make([]V3, 16)
		for i := range ring {
			a := 2 * math.Pi * float64(i) / 16
			ring[i] = v3(1.05*math.Cos(a), .48*math.Sin(a), .004)
		}
		m.Glow(k.glow.Mix(hexc(0xffffff), .15), ring...)
	}
}

// serniaBoat: a low blade hull riding the water: the fishing boat has two manipulator net arms,
// the landing craft is longer with a glass cargo dome and a bow ramp.
func serniaBoat(m *Mesh, k serniaKit, big bool) {
	L := 1.0
	if big {
		L = 1.4
	}
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(0, 0, .1), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-.6 * L, -.45 * L, 0, .4 * L, .62 * L}, W: []float64{.12, .26, .3, .24, .03},
		T: []float64{.05, .1, .12, .1, .06}, B: []float64{.05, .12, .14, .12, .04}, Z: []float64{.02, 0, 0, .01, .04}, E: .4}
	h.draw(m, k.armor, k.armor2, 16, 10)
	h.detail(m, k, -.5*L, .5*L, 1)
	h.seam(m, 0, -.5*L, .55*L, .008, k.glow)
	h.stripe(m, .78, -.45*L, .4*L, .02, k.pc)
	h.stripe(m, -.78, -.45*L, .4*L, .02, k.pc)
	for _, sy := range []float64{-1, 1} {
		serniaMachFin(m, k, v3(-.45*L, sy*.2, .12), v3(-.06, sy*.18, .03), v3(1, 0, 0), .24, .012)
		m.SetMat(MatMetal)
	}
	serniaSensor(m, k, v3(.0, 0, .26), v3(1, 0, 0), .025)
	if big {
		m.SetMat(MatGlass)
		serniaEll(m, v3(-.12*L, 0, .24), serniaAxes, .32*L, .2, .14, 12, k.glow.Mix(k.belly, .55))
		m.SetMat(MatMetal)
		for _, x := range []float64{-.3, -.12, .06} {
			m.Torus(v3(x*L, 0, .24), v3(1, 0, 0), .2, .012, 12, 3, k.trim)
		}
		serniaPilot(m, k, v3(.3*L, 0, .2), .08)
		h.plate(m, .45*L, .6*L, -.6, .6, .015, k.armor2, k.line) // bow ramp
	} else {
		serniaPilot(m, k, v3(-.15, 0, .2), .08)
		for _, sy := range []float64{-1, 1} {
			sw := .05 * math.Sin(k.walk*2)
			serniaCable(m, k, []V3{v3(.15, sy*.2, .22), v3(.35, sy*.4, .32), v3(.55+sw, sy*.48, .2), v3(.6, sy*.45, .04)}, .022, true)
		}
		m.SetMat(MatFlat)
		m.Glow(k.glow.Mix(k.belly, .4), v3(.55, -.45, .03), v3(.55, .45, .03), v3(.75, .4, .02), v3(.75, -.4, .02))
	}
}

// serniaGrazer: the grazing livestock: a small land cuttlefish with a rippling fin skirt, mottled
// skin, calm side eyes and eight short arms it browses with.
func serniaGrazer(m *Mesh, k serniaKit) {
	skin := k.skin.Mix(hexc(0x8a6a5a), .35)
	m.SetMat(MatSkin)
	surf := serniaRev(m, v3(-.32, 0, .16), v3(.5, 0, .02), v3(0, 0, 1), func(t float64) (float64, float64) {
		r := math.Pow(math.Sin(math.Pi*math.Min(1, .05+t*.95)), .6)
		return .13 * r, .1 * r
	}, 12, 12, skin)
	serniaSpots(m, surf, 18, 5, .1, .9, .015, k.spot)
	for _, sy := range []float64{-1, 1} {
		for j := 0; j < 6; j++ {
			q, _ := surf(.12+.13*float64(j), sy*math.Pi/2)
			serniaFin(m, q, v3(0, sy*.05, .012*math.Sin(float64(j)+k.walk*2)), v3(1, 0, 0), .1, .005, skin.Mix(k.belly, .3))
		}
		serniaEye(m, k, v3(.14, sy*.07, .2), v3(.4, sy, .1), .025)
	}
	for i := 0; i < 8; i++ {
		y := -.06 + .12*float64(i)/7
		w := .03 * math.Sin(k.walk*2+float64(i))
		serniaTent(m, []V3{v3(.18, y*.6, .14), v3(.26, y, .08), v3(.32+w, y*1.2, .02), v3(.36, y*1.1, .03)}, .018, .004, skin, k.belly, false, V3{})
	}
}
