package main

import "math"

// 세르니아 연방 buildings in the "흑요 함대" style (m760_public_sernia.go): obsidian-gloss shells
// built from swept blade sections and pointed mantle domes, titanium ribs and trims, violet seam
// light, fin buttresses, nautilus spirals, segmented cable tentacles as cranes and pipe runs,
// glass float cells and egg pods. Each design is drawn with its front to +X, centred on the
// origin, then fitted with one uniform scale into the footprint the faction's buildings had
// before (assets/public-proportions.tsv), so placement and selection stay as they were.

// serniaBuilding draws the synod building of kind k; false for walls, gates and other factions.
func serniaBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	if c == nil || c.F == nil || c.F.Key != "synod" || isWallK(k) || isGateK(k) {
		return false
	}
	m.ZBuf = true
	kit := serniaPalette(c.PC)
	b := &serniaB{m: m, k: kit, age: c.Age}
	round := false
	switch k {
	case BTownCenter:
		b.citadel(false)
		round = true
	case BCastle, BKrepost:
		b.citadel(true)
		round = true
	case BWonder:
		b.wonder()
		round = true
	case BHouse:
		b.dwelling()
		round = true
	case BBarracks, BArchery:
		b.hatchery()
	case BStable, BSiege, BSpecA, BSpecB:
		b.works(k == BSpecB || k == BSpecA)
	case BBlacksmith:
		b.forge()
	case BPowerGen, BShieldGen:
		b.reactor(k == BShieldGen)
		round = true
	case BAirbase:
		b.airbase()
		round = true
	case BTower, BDefInf, BDefVeh, BDefAir, BBombard:
		b.tower(k)
		round = true
	case BMining, BLumber, BMill:
		b.depot(k)
	case BFarm, BPasture, BNursery, BFishTrap:
		b.pool(k)
		round = true
	case BDock:
		b.dock()
	case BMarket, BFeitoria, BCaravanserai:
		b.exchange()
		round = true
	case BUniversity, BMonastery, BTech, BRANuclear, BRAVacuum:
		b.archive(k)
		round = true
	default:
		b.dwelling()
		round = true
	}
	if round { // round designs turn their entrance towards the camera
		m.Transform(func(p V3) V3 { return rotZ(p, math.Pi/4) })
	}
	serniaFitBuilding(m, k, c, !round)
	return true
}

// serniaFitBuilding scales the design uniformly so its plan fills the building's square plot
// (S, with a small margin) and stands it on the ground at (S/2, S/2).
//
// Long designs (the hatchery, works and forge) leave a strip of an elongated plot empty and stand
// low after a uniform fit, so they looked small next to other factions' buildings of the same
// footprint: for designs that are not round the short side is stretched to fill the plot (at most
// serniaBldStretchXY) and a low design is raised towards serniaBldMinH of the plot width (at most
// serniaBldStretchZ). Only the drawing changes; the plot, placement and selection stay as they were.
const (
	serniaBldStretchXY = 1.3
	serniaBldStretchZ  = 1.7
	serniaBldMinH      = .62
)

func serniaFitBuilding(m *Mesh, k BKind, c *SFBCtx, stretch bool) {
	lo, hi := meshBounds(m)
	d := hi.Sub(lo)
	if d.X <= 0 || d.Y <= 0 {
		return
	}
	S := c.S
	if S <= 0 {
		S = 1
	}
	// fill the building's square plot like other factions' buildings do (the old crystal
	// forms' extents were smaller than the plot)
	tx, ty := S*.94, S*.94
	if len(c.F.Units) > 0 {
		if dim, ok := publicForms[publicFormKey{'b', c.F.Units[0].ID, int(k)}]; ok {
			tx, ty = math.Max(tx, dim.extent.X), math.Max(ty, dim.extent.Y)
		}
	}
	tx, ty = math.Min(tx, S), math.Min(ty, S)
	s := math.Min(tx/d.X, ty/d.Y)
	sx, sy, sz := s, s, s
	z0 := math.Max(lo.Z, -.05) // docks reach below the water line
	// The circular rampart makes the keep wider than the town centre.
	// Give the keep its own height target without altering the footprint.
	if h := (hi.Z - z0) * s; (k == BCastle || k == BKrepost) && h > 0 {
		sz *= math.Min(1.4, math.Max(1, 1.02*S/h))
	}
	if stretch && k != BDock {
		sx = s * math.Min(tx/(d.X*s), serniaBldStretchXY)
		sy = s * math.Min(ty/(d.Y*s), serniaBldStretchXY)
		if h := (hi.Z - z0) * s; h > 0 {
			sz = s * math.Min(math.Max(1, serniaBldMinH*S/h), serniaBldStretchZ)
		}
	}
	cx, cy := (lo.X+hi.X)/2, (lo.Y+hi.Y)/2
	m.Transform(func(p V3) V3 { return v3(S/2+(p.X-cx)*sx, S/2+(p.Y-cy)*sy, (p.Z-z0)*sz) })
}

type serniaB struct {
	m   *Mesh
	k   serniaKit
	age int
}

// plinth: a stepped round base with a glowing seam, segment joints, lamps and a paved apron.
// Returns the height of its top.
func (b *serniaB) plinth(r, h float64) float64 {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	m.Lathe(0, 0, 0, h, [][2]float64{{0, r * 1.06}, {.35, r * 1.04}, {.6, r}, {1, r * .95}}, 40, k.armor2, true)
	m.Lathe(0, 0, h, h*.7, [][2]float64{{0, r * .9}, {.5, r * .88}, {1, r * .84}}, 40, k.armor, true)
	n := 40
	for i := 0; i < n; i++ { // glowing seam on the step, titanium edge and segment joints
		a0, a1 := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(i+1)/float64(n)
		p := func(a, rr, z float64) V3 { return v3(rr*math.Cos(a), rr*math.Sin(a), z) }
		m.Glow(k.glow, p(a0, r*.92, h+.002), p(a1, r*.92, h+.002), p(a1, r*.9, h+.002), p(a0, r*.9, h+.002))
		m.Face(k.trim, p(a0, r*1.061, h*.36), p(a1, r*1.061, h*.36), p(a1, r*1.051, h*.5), p(a0, r*1.051, h*.5))
		if i%4 == 0 {
			m.Face(k.line, p(a0, r*1.065, 0), p(a0+.01, r*1.065, 0), p(a0+.01, r*1.045, h*.6), p(a0, r*1.045, h*.6))
		}
		if i%5 == 0 {
			m.GlowDot(k.glow, p(a0, r*1.0, h*.75), r*.012)
		}
	}
	return h * 1.7
}

// dome: a pointed mantle-shaped dome with titanium meridian ribs, panel courses, rows of
// photophore lights and chromatophore-like recess panels. Returns the surface sampler.
func (b *serniaB) dome(c V3, r, hgt float64, ribs int) func(t, a float64) (V3, V3) {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	surf := serniaRev(m, c, v3(0, 0, hgt), v3(1, 0, 0), func(t float64) (float64, float64) {
		rr := r * math.Pow(math.Max(0, 1-t), .55) * (1 + .12*math.Sin(math.Pi*t))
		if t > .99 {
			rr = 0
		}
		return rr, rr
	}, 18, 32, k.armor)
	for j := 0; j < ribs; j++ { // meridian ribs
		a := 2*math.Pi*float64(j)/float64(ribs) + math.Pi/float64(ribs)
		var pts []V3
		for i := 0; i <= 12; i++ {
			q, nr := surf(.02+.9*float64(i)/12, a)
			pts = append(pts, q.Add(nr.Mul(r*.012)))
		}
		m.SweepF(pts, v3(0, 0, 1), func(_ int, t float64) [][2]float64 { w := r * (.03 - .015*t); return secCirc(w, w*.7, 5) }, k.trim.Mix(k.armor2, .35), false)
	}
	for _, t := range []float64{.18, .36, .54, .7} { // panel courses
		var pts []V3
		for j := 0; j <= 32; j++ {
			q, nr := surf(t, 2*math.Pi*float64(j)/32)
			pts = append(pts, q.Add(nr.Mul(r*.004)))
		}
		for j := 0; j+1 < len(pts); j++ {
			m.Face(k.line, pts[j], pts[j+1], pts[j+1].Add(v3(0, 0, r*.012)), pts[j].Add(v3(0, 0, r*.012)))
		}
	}
	for j := 0; j < ribs; j++ { // photophore lights between the ribs, raised plates
		a := 2 * math.Pi * float64(j) / float64(ribs)
		for i := 0; i < 8; i++ {
			q, nr := surf(.08+.1*float64(i), a)
			m.GlowDot(k.glow, q.Add(nr.Mul(r*.01)), r*(.022-.0015*float64(i)))
		}
		for _, t := range []float64{.27, .45} {
			q, nr := surf(t, a+math.Pi/float64(ribs)*.5)
			f := FrameAlong(q, q.Add(nr), v3(0, 0, 1))
			serniaEll(m, q, f, r*.02, r*.08, r*.11, 8, k.armor2)
		}
	}
	return surf
}

// door: an arched blade hood with a titanium frame and a glowing membrane, facing +X at x.
func (b *serniaB) door(x, z, w, hgt float64) {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(x-hgt*.6, 0, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{0, hgt * .35, hgt * .65}, W: []float64{w * .95, w * .85, w * .6}, T: []float64{hgt, hgt * .85, hgt * .5}, B: []float64{.01, .01, .01}, Z: []float64{0, 0, 0}, E: .5}
	h.draw(m, k.armor2, k.armor2, 8, 10)
	h.detail(m, k, hgt*.05, hgt*.6, 1)
	fx := x + hgt*.05
	m.Glow(k.glow, v3(fx, -w*.4, z), v3(fx, w*.4, z), v3(fx, w*.28, z+hgt*.42), v3(fx, -w*.28, z+hgt*.42))
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(fx, s*w*.46, z), v3(fx, s*w*.32, z+hgt*.48), w*.04, w*.04, 6, k.trim)
	}
	m.Rod(v3(fx, -w*.32, z+hgt*.48), v3(fx, w*.32, z+hgt*.48), w*.04, w*.04, 6, k.trim)
}

// buttress: a swept machine fin leaning against a wall from root outward along d.
func (b *serniaB) buttress(root, d V3, chord, thick float64) {
	serniaMachFin(b.m, b.k, root, d, v3(0, 0, 1).Add(v3(d.X, d.Y, 0).Norm().Mul(-.25)), chord, thick)
	b.m.SetMat(MatMetal)
}

// pylon: a curling cable-tentacle pylon with a glowing tip.
func (b *serniaB) pylon(base V3, d V3, h, r float64) {
	ctrl := []V3{base, base.Add(v3(0, 0, h*.55)).Add(d.Mul(h * .08)), base.Add(v3(0, 0, h*.9)).Sub(d.Mul(h * .12)), base.Add(v3(0, 0, h)).Sub(d.Mul(h * .35))}
	serniaCable(b.m, b.k, ctrl, r, true)
	b.m.Cylinder(base.X, base.Y, base.Z, r*.8, r*1.5, 10, b.k.armor2)
	b.m.GlowDot(b.k.glow, ctrl[3], r*.8)
}

// pipes: a pipe run on low supports between two points (roof and yard plant).
func (b *serniaB) pipes(a, c V3, r float64) {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	for _, o := range []float64{-r * 1.4, r * 1.4} {
		side := v3(-(c.Y - a.Y), c.X-a.X, 0).Norm().Mul(o)
		m.Rod(a.Add(side), c.Add(side), r, r, 6, k.armor2)
	}
	n := int(c.Sub(a).Len()/(r*12)) + 1
	for i := 0; i <= n; i++ {
		p := a.Add(c.Sub(a).Mul(float64(i) / float64(n)))
		m.Box(p.X-r*.8, p.Y-r*2.4, p.Z-r*2.5, p.X+r*.8, p.Y+r*2.4, p.Z+r*1.2, k.armor, k.trim)
		if i%2 == 1 {
			m.GlowDot(k.glow, p.Add(v3(0, 0, r*1.4)), r*.5)
		}
	}
}

// pod: a glass egg/float pod in a titanium cradle.
func (b *serniaB) pod(c V3, r float64) {
	m, k := b.m, b.k
	m.SetMat(MatGlass)
	serniaEll(m, c, serniaAxes, r*.8, r*.8, r, 10, k.glow.Mix(k.belly, .55))
	m.SetMat(MatMetal)
	m.GlowDot(k.glow, c, r*.35)
	m.Torus(c.Add(v3(0, 0, -r*.5)), v3(0, 0, 1), r*.72, r*.08, 10, 3, k.trim)
	m.Cylinder(c.X, c.Y, c.Z-r*1.1, r*.6, r*.4, 8, k.armor2)
}

// ---------------------------------------------------------------- designs

// citadel: the town centre (a mantle dome over a stepped plinth, fin buttresses, an entrance
// hood, a nautilus crown and curling tentacle pylons); the fortress adds a ring wall with lance
// bastions.
func (b *serniaB) citadel(fort bool) {
	m, k := b.m, b.k
	top := b.plinth(2.6, .22)
	surf := b.dome(v3(0, 0, top), 1.55, 3.4, 8)
	for j := 0; j < 4; j++ {
		a := math.Pi/4 + math.Pi/2*float64(j)
		d := v3(math.Cos(a), math.Sin(a), 0)
		root, _ := surf(.25, a)
		b.buttress(root.Sub(d.Mul(.1)), d.Mul(1.0).Add(v3(0, 0, -.55)), 1.4, .07)
		p := d.Mul(1.85).Add(v3(0, 0, top))
		b.pod(p.Add(v3(0, 0, .25)), .16)
	}
	b.door(1.15, top, 1.0, .95)
	m.SetMat(MatMetal)
	serniaSpiral(m, v3(-.05, 0, top+3.55), Frame{V3{}, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, .38, .82, k.armor2, k.trim, true, k.glow)
	m.Torus(v3(0, 0, top+3.2), v3(0, 0, 1), .32, .025, 18, 3, k.trim)
	m.Torus(v3(0, 0, top+3.0), v3(0, 0, 1), .46, .02, 18, 3, k.pc)
	for j := 0; j < 6; j++ {
		a := 2*math.Pi*float64(j)/6 + .3
		d := v3(math.Cos(a), math.Sin(a), 0)
		b.pylon(d.Mul(2.35).Add(v3(0, 0, top*.6)), d, 1.15, .09)
	}
	for j := 0; j < 3; j++ { // sensor clusters on the dome shoulders
		a := math.Pi*.75 + float64(j)*.75
		q, nr := surf(.62, a)
		serniaSensor(m, k, q.Add(nr.Mul(.05)), nr, .08)
	}
	b.pipes(v3(-1.2, 1.3, top+.06), v3(-1.9, .2, top+.06), .035)
	b.pipes(v3(-1.2, -1.3, top+.06), v3(-1.9, -.2, top+.06), .035)
	b.domeWindows(surf, []float64{.34, .5, .64}, 8, -3*math.Pi/16, 2*math.Pi-3*math.Pi/16, .17, .2)
	for _, sy := range []float64{-1, 1} {
		a := sy * math.Pi * .62
		b.annex(v3(1.25*math.Cos(a), 1.25*math.Sin(a), top), a, 1.0, .32, .55)
		b.canisters(v3(1.95*math.Cos(sy*1.3), 1.95*math.Sin(sy*1.3), top), .1, 3)
		b.crates(v3(1.7, sy*.95, top), .14, sy*.3, 5)
		b.lamp(v3(1.95, sy*.6, top), v3(-1, 0, 0), .6)
		b.lamp(v3(2.0*math.Cos(sy*2.2), 2.0*math.Sin(sy*2.2), top), v3(-math.Cos(sy*2.2), -math.Sin(sy*2.2), 0), .6)
	}
	if !fort {
		return
	}
	// ring wall of blade segments with four lance bastions
	m.SetMat(MatMetal)
	for j := 0; j < 8; j++ {
		a0 := 2*math.Pi*float64(j)/8 + .2
		a1 := a0 + 2*math.Pi/8 - .4
		if j == 0 {
			continue // the gate side stays open
		}
		p0, p1 := v3(3.1*math.Cos(a0), 3.1*math.Sin(a0), 0), v3(3.1*math.Cos(a1), 3.1*math.Sin(a1), 0)
		h := serniaHull{F: FrameAlong(p0, p1, v3(0, 0, 1)), X: []float64{0, .2, p1.Sub(p0).Len() - .2, p1.Sub(p0).Len()},
			W: []float64{.12, .2, .2, .12}, T: []float64{.5, .7, .7, .5}, B: []float64{.01, .01, .01, .01}, Z: []float64{0, 0, 0, 0}, E: .35}
		h.draw(m, k.armor, k.armor2, 8, 8)
		h.detail(m, k, .1, p1.Sub(p0).Len()-.1, 1)
		h.seam(m, 0, .1, p1.Sub(p0).Len()-.1, .015, k.glow)
	}
	for j := 0; j < 4; j++ {
		a := math.Pi/4 + math.Pi/2*float64(j)
		d := v3(math.Cos(a), math.Sin(a), 0)
		c := d.Mul(3.1)
		m.Lathe(c.X, c.Y, 0, 1.6, [][2]float64{{0, .42}, {.3, .36}, {.8, .26}, {1, .1}}, 16, k.armor, true)
		m.Torus(c.Add(v3(0, 0, .5)), v3(0, 0, 1), .37, .03, 16, 3, k.trim)
		m.Torus(c.Add(v3(0, 0, 1.0)), v3(0, 0, 1), .3, .025, 16, 3, k.pc)
		m.Rod(c.Add(v3(0, 0, 1.3)), c.Add(d.Mul(.9)).Add(v3(0, 0, 1.6)), .06, .03, 8, k.armor2)
		m.GlowDot(k.glow, c.Add(d.Mul(.92)).Add(v3(0, 0, 1.61)), .07)
	}
}

// wonder: the Sernian monument: a towering obsidian nautilus spiral standing on a three-tier
// plinth, ringed with halo rings, a spiral lance rising through it, four mantle obelisks.
func (b *serniaB) wonder() {
	m, k := b.m, b.k
	top := b.plinth(3.4, .3)
	m.Lathe(0, 0, top, .35, [][2]float64{{0, 2.6}, {.5, 2.5}, {1, 2.4}}, 40, k.armor2, true)
	top += .35
	m.Lathe(0, 0, top, .3, [][2]float64{{0, 1.9}, {.5, 1.85}, {1, 1.8}}, 40, k.armor, true)
	top += .3
	for i := 0; i < 32; i++ {
		a := 2 * math.Pi * float64(i) / 32
		m.GlowDot(k.glow, v3(2.45*math.Cos(a), 2.45*math.Sin(a), top-.4), .04)
		m.GlowDot(k.glow, v3(1.86*math.Cos(a), 1.86*math.Sin(a), top-.1), .035)
	}
	m.SetMat(MatMetal)
	serniaSpiral(m, v3(0, 0, top+2.1), Frame{V3{}, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 3.3, .45, k.armor, k.trim, true, k.glow)
	base, tip := v3(.2, 0, top), v3(.5, 0, top+5.4)
	m.Rod(base, tip, .2, .06, 14, k.armor2)
	for j := 0; j < 30; j++ {
		t := float64(j) / 30
		a := t * 7 * math.Pi
		c := base.Add(tip.Sub(base).Mul(t))
		r := .2 - .12*t + .06
		m.GlowDot(k.glow, c.Add(v3(math.Cos(a)*r, math.Sin(a)*r, 0)), .04)
	}
	for j := 0; j < 4; j++ {
		c := base.Add(tip.Sub(base).Mul(.55 + .12*float64(j)))
		m.Torus(c, tip.Sub(base), .7-.12*float64(j), .035, 26, 3, k.trim.Mix(k.glow, .25*float64(j%2)))
	}
	m.GlowDot(k.glow, tip, .25)
	m.SetMat(MatGlass)
	m.Sphere(tip.X, tip.Y, tip.Z, .16, 12, k.glow.Mix(hexc(0xffffff), .4))
	m.SetMat(MatMetal)
	for j := 0; j < 4; j++ {
		a := math.Pi/4 + math.Pi/2*float64(j)
		d := v3(math.Cos(a), math.Sin(a), 0)
		c := d.Mul(2.9)
		b.obelisk(c, 1.9)
	}
	b.door(2.0, top-.65, .9, .8)
	for j := 0; j < 8; j++ {
		a := 2*math.Pi*float64(j)/8 + .4
		d := v3(math.Cos(a), math.Sin(a), 0)
		b.buttress(d.Mul(1.85).Add(v3(0, 0, top)), d.Mul(.7).Add(v3(0, 0, -.6)), 1.0, .05)
	}
	for j := 0; j < 12; j++ { // lamps round the outer terrace, skipping the obelisk corners
		if j%3 == 1 {
			continue
		}
		a := math.Pi/12 + math.Pi/6*float64(j)
		d := v3(math.Cos(a), math.Sin(a), 0)
		b.lamp(d.Mul(3.05).Add(v3(0, 0, .51)), d.Mul(-1), .75)
	}
	for _, sy := range []float64{-1, 1} {
		b.crates(v3(2.95, sy*1.05, .51), .16, sy*.4, 5)
		b.canisters(v3(-.4, sy*2.95, .51), .12, 3)
	}
}

// obelisk: a small pointed mantle spire with rings and lights.
func (b *serniaB) obelisk(c V3, h float64) {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	m.Lathe(c.X, c.Y, c.Z, h*.12, [][2]float64{{0, h * .2}, {1, h * .17}}, 14, k.armor2, true)
	surf := serniaRev(m, c.Add(v3(0, 0, h*.12)), v3(0, 0, h*.88), v3(1, 0, 0), func(t float64) (float64, float64) {
		r := h * .13 * math.Pow(math.Max(0, 1-t), .6)
		return r, r
	}, 10, 14, k.armor)
	for _, t := range []float64{.2, .45, .7} {
		q, _ := surf(t, 0)
		m.Torus(v3(c.X, c.Y, q.Z), v3(0, 0, 1), q.Sub(v3(c.X, c.Y, q.Z)).Len()*1.02, h*.008, 14, 3, k.trim)
	}
	for i := 0; i < 4; i++ {
		q, nr := surf(.1+.2*float64(i), math.Pi/4)
		m.GlowDot(k.glow, q.Add(nr.Mul(.01)), h*.012)
	}
	m.GlowDot(k.glow, c.Add(v3(0, 0, h)), h*.03)
}

// dwelling: a small mantle-dome habitat with fin vanes, ring windows, a siphon vent and a pipe.
func (b *serniaB) dwelling() {
	m, k := b.m, b.k
	top := b.plinth(1.25, .12)
	surf := b.dome(v3(0, 0, top), .85, 1.6, 6)
	for _, t := range []float64{.28} { // a ring of lit windows
		for j := 0; j < 10; j++ {
			q, nr := surf(t, 2*math.Pi*float64(j)/10)
			f := FrameAlong(q, q.Add(nr), v3(0, 0, 1))
			m.SetMat(MatFlat)
			serniaEll(m, q.Add(nr.Mul(.01)), f, .01, .06, .045, 8, k.glow.Mix(k.belly, .3))
			m.SetMat(MatMetal)
		}
	}
	for _, a := range []float64{math.Pi * .8, math.Pi * 1.2} {
		d := v3(math.Cos(a), math.Sin(a), 0)
		root, _ := surf(.15, a)
		b.buttress(root, d.Mul(.5).Add(v3(0, 0, -.25)), .7, .035)
	}
	b.door(.68, top, .45, .5)
	m.Rod(v3(-.3, .3, top+1.0), v3(-.55, .55, top+1.45), .06, .045, 10, k.armor2)
	m.Torus(v3(-.55, .55, top+1.45), v3(-.5, .5, .7), .05, .015, 10, 3, k.trim)
	m.GlowDot(k.glow, v3(-.56, .56, top+1.47), .03)
	serniaSpiral(m, v3(0, 0, top+1.72), Frame{V3{}, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, .18, .82, k.armor2, k.trim, true, k.glow)
	b.pipes(v3(-.5, -.75, .1), v3(.3, -1.05, .1), .025)
	b.pod(v3(.6, -.8, .28), .12)
	serniaSensor(m, k, v3(.3, .55, top+.8), v3(1, 1, 0), .05)
	b.domeWindows(surf, []float64{.5}, 6, .3, 2*math.Pi+.3, .1, .12)
	b.canisters(v3(-.15, -1.0, top*.6), .07, 3)
	b.crates(v3(.6, .8, top*.6), .1, .5, 3)
	b.lamp(v3(1.05, -.25, top*.6), v3(-1, 0, 0), .45)
	b.lamp(v3(-.75, .85, top*.6), v3(.6, -.6, 0), .45)
}

// hatchery: the infantry hall: a long blade shell with cuttlebone ribs over the roof, glowing
// egg pods in clusters along the flanks, a membrane door and a siphon vent at the stern.
func (b *serniaB) hatchery() {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	// a paved deck under the hall fills the plot like other factions' training grounds
	m.Box(-2.05, -1.85, 0, 2.0, 1.85, .06, k.armor2, k.armor2.Mix(k.armor, .5))
	for _, x := range []float64{-1.5, -.75, 0, .75, 1.5} {
		for _, sy := range []float64{-1, 1} {
			m.Glow(k.glow.Scale(.8), v3(x-.25, sy*1.8, .065), v3(x+.25, sy*1.8, .065), v3(x+.25, sy*1.75, .065), v3(x-.25, sy*1.75, .065))
		}
	}
	h := serniaHull{F: Frame{v3(0, 0, .06), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-1.9, -1.4, 0, 1.2, 1.7}, W: []float64{.5, 1.2, 1.45, 1.2, .45}, T: []float64{.4, 1.15, 1.55, 1.25, .45}, B: []float64{.01, .01, .01, .01, .01}, Z: []float64{0, 0, 0, 0, 0}, E: .55}
	h.draw(m, k.armor, k.armor2, 24, 16)
	h.detail(m, k, -1.6, 1.5, 2)
	for _, u := range []float64{-.45, 0, .45} {
		h.seam(m, u, -1.6, 1.4, .02, k.glow)
	}
	h.stripe(m, .75, -1.2, 1.1, .04, k.pc)
	h.stripe(m, -.75, -1.2, 1.1, .04, k.pc)
	for j := 0; j < 7; j++ { // cuttlebone ribs
		x := -1.3 + .42*float64(j)
		var pts []V3
		for i := 0; i <= 12; i++ {
			pts = append(pts, h.at(x, -1+2*float64(i)/12, true).Add(v3(0, 0, .03)))
		}
		m.SweepF(pts, v3(1, 0, 0), func(int, float64) [][2]float64 { return secCirc(.06, .04, 6) }, k.trim.Mix(k.armor2, .4), false)
	}
	for _, sy := range []float64{-1, 1} {
		for j := 0; j < 5; j++ {
			x := -1.2 + .55*float64(j)
			for i := 0; i < 3; i++ {
				b.pod(v3(x+.16*float64(i%2), sy*(1.5+.1*float64(i)), .3+.02*float64(i)), .15-.022*float64(i))
			}
		}
		b.pipes(v3(-1.5, sy*1.27, .14), v3(1.2, sy*1.27, .14), .03)
		serniaSensor(m, k, h.at(.6, sy*.5, true), v3(1, sy*.5, .2), .07)
	}
	b.door(1.75, 0, .8, .65)
	m.Rod(v3(-1.6, 0, .4), v3(-2.1, 0, .9), .18, .1, 14, k.armor2)
	for _, t := range []float64{.3, .6, 1} {
		m.Torus(v3(-1.6-.5*t, 0, .4+.5*t), v3(-1, 0, 1), .18-.08*t, .025, 14, 3, k.trim)
	}
	m.GlowDot(k.glow, v3(-2.12, 0, .92), .06)
	for _, u := range []float64{-.9, .9} {
		b.hullWindows(h, u, -1.3, 1.3, .03, 8)
	}
	for _, sy := range []float64{-1, 1} {
		b.crates(v3(1.6, sy*1.45, .06), .13, sy*.3, 5)
		b.lamp(v3(1.88, sy*.6, .06), v3(-1, 0, 0), .6)
	}
	b.canisters(v3(-1.8, -1.2, .06), .09, 3)
	b.canisters(v3(-1.8, 1.2, .06), .09, 3)
}

// works: the vehicle and special works: a long blade hangar with an open bay under an arched
// hood, gantry crane tentacles over the yard, roof vents and a pipe run. The special works add a
// spiral lance mast.
func (b *serniaB) works(lance bool) {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	m.Box(-1.9, -1.5, 0, 1.9, 1.5, .08, k.armor2, k.armor2.Mix(k.armor, .5))
	for _, x := range []float64{-1.4, -.7, 0, .7, 1.4} {
		m.Glow(k.glow.Scale(.8), v3(x-.3, -1.45, .085), v3(x+.3, -1.45, .085), v3(x+.3, -1.4, .085), v3(x-.3, -1.4, .085))
	}
	h := serniaHull{F: Frame{v3(0, .35, .08), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-1.8, -1.4, 0, 1.2, 1.6}, W: []float64{.5, .95, 1.05, .95, .8}, T: []float64{.4, 1.0, 1.2, 1.05, .9}, B: []float64{.01, .01, .01, .01, .01}, Z: []float64{0, 0, 0, 0, 0}, E: .4}
	h.draw(m, k.armor, k.armor2, 22, 14)
	h.detail(m, k, -1.5, 1.4, 2)
	h.seam(m, 0, -1.5, 1.5, .02, k.glow)
	h.stripe(m, .7, -1.3, 1.2, .04, k.pc)
	h.stripe(m, -.7, -1.3, 1.2, .04, k.pc)
	// the open bay at the front: a dark recess with a glowing lift pad
	m.Face(k.line, v3(1.61, -.35, .09), v3(1.61, 1.05, .09), v3(1.61, .9, .95), v3(1.61, -.2, .95))
	m.Glow(k.glow.Mix(k.belly, .3), v3(1.1, -.2, .09), v3(1.9, -.2, .09), v3(1.9, .9, .09), v3(1.1, .9, .09))
	for _, y := range []float64{-.38, 1.08} {
		m.Rod(v3(1.62, y, .08), v3(1.62, y, 1.0), .05, .05, 8, k.trim)
	}
	for _, x := range []float64{-1.0, 0, 1.0} { // gantry crane tentacles over the yard
		base := v3(x, -1.2, .08)
		m.Cylinder(base.X, base.Y, base.Z, .9, .07, 10, k.armor2)
		serniaCable(m, k, []V3{base.Add(v3(0, 0, .9)), base.Add(v3(.15, .1, 1.3)), base.Add(v3(.3, .45, 1.35)), base.Add(v3(.35, .65, 1.1))}, .06, true)
	}
	b.pipes(v3(-1.7, -.9, .14), v3(1.4, -.9, .14), .03)
	for _, x := range []float64{-.9, .3} {
		m.Lathe(x, 1.6, .08, .55, [][2]float64{{0, .18}, {.7, .16}, {1, .12}}, 14, k.armor2, true)
		m.Torus(v3(x, 1.6, .4), v3(0, 0, 1), .17, .02, 14, 3, k.trim)
		m.GlowDot(k.glow, v3(x, 1.6, .66), .05)
	}
	serniaSensor(m, k, h.at(.8, .4, true), v3(1, 0, .2), .08)
	for _, u := range []float64{-.9, .9} {
		b.hullWindows(h, u, -1.3, 1.0, .03, 7)
	}
	b.crates(v3(1.45, -1.05, .08), .13, .2, 5)
	b.canisters(v3(-1.55, -1.0, .08), .09, 3)
	b.lamp(v3(1.8, 1.35, .08), v3(-1, -1, 0), .6)
	b.lamp(v3(-1.75, 1.35, .08), v3(1, -1, 0), .6)
	if lance {
		base, tip := v3(-1.0, .35, 1.0), v3(-.8, .35, 3.0)
		m.Rod(base, tip, .1, .04, 12, k.armor2)
		for j := 0; j < 16; j++ {
			t := float64(j) / 16
			a := t * 5 * math.Pi
			c := base.Add(tip.Sub(base).Mul(t))
			m.GlowDot(k.glow, c.Add(v3(math.Cos(a)*.1, math.Sin(a)*.1, 0)), .025)
		}
		for j := 0; j < 2; j++ {
			m.Torus(base.Add(tip.Sub(base).Mul(.6+.2*float64(j))), tip.Sub(base), .25-.07*float64(j), .018, 18, 3, k.trim)
		}
		m.GlowDot(k.glow, tip, .1)
	}
}

// forge: the armoury: a low blade hall with three siphon stacks glowing at their mouths, an
// anvil-like press arm and coolant pods.
func (b *serniaB) forge() {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	m.Box(-1.5, -1.4, 0, 1.6, 1.4, .05, k.armor2, k.armor2.Mix(k.armor, .5)) // yard deck over the plot
	for _, x := range []float64{-1.0, 0, 1.0} {
		m.Glow(k.glow.Scale(.8), v3(x-.25, -1.37, .055), v3(x+.25, -1.37, .055), v3(x+.25, -1.32, .055), v3(x-.25, -1.32, .055))
	}
	h := serniaHull{F: Frame{v3(0, 0, .05), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-1.3, -1.0, 0, .9, 1.2}, W: []float64{.4, .85, .95, .85, .5}, T: []float64{.3, .75, .85, .7, .4}, B: []float64{.01, .01, .01, .01, .01}, Z: []float64{0, 0, 0, 0, 0}, E: .45}
	h.draw(m, k.armor, k.armor2, 18, 12)
	h.detail(m, k, -1.1, 1.05, 2)
	h.seam(m, 0, -1.1, 1.1, .015, k.glow)
	h.stripe(m, .7, -.9, .9, .035, k.pc)
	for i, x := range []float64{-.6, -.1, .4} {
		hh := .9 + .25*float64(i%2)
		m.Lathe(x, -.15, .5, hh, [][2]float64{{0, .2}, {.6, .15}, {.9, .13}, {1, .17}}, 14, k.armor2, true)
		for _, t := range []float64{.3, .6} {
			m.Torus(v3(x, -.15, .5+hh*t), v3(0, 0, 1), .16, .018, 14, 3, k.trim)
		}
		serniaGlowDisc(m, k.glow, v3(x, -.15, .5+hh+.002), .13)
	}
	b.door(1.2, 0, .6, .5)
	for _, sy := range []float64{-1, 1} {
		b.pod(v3(.2, sy*1.15, .3), .18)
		b.pod(v3(-.5, sy*1.15, .3), .18)
		b.pipes(v3(-1.0, sy*.98, .1), v3(.9, sy*.98, .1), .025)
	}
	serniaCable(m, k, []V3{v3(.9, .5, .6), v3(1.2, .7, .9), v3(1.5, .6, .7), v3(1.55, .5, .35)}, .07, true)
	for _, u := range []float64{-.9, .9} {
		b.hullWindows(h, u, -.9, .85, .025, 5)
	}
	b.crates(v3(1.05, -1.05, 0), .12, .3, 5)
	b.canisters(v3(-1.1, 1.1, 0), .09, 3)
	b.lamp(v3(1.35, -.5, 0), v3(-1, 0, 0), .5)
}

// reactor: the power and shield plants: a glass sphere core caged by titanium rings on a plinth,
// fin vanes and conduit pipes; the shield plant has a halo emitter above.
func (b *serniaB) reactor(shield bool) {
	m, k := b.m, b.k
	top := b.plinth(1.4, .16)
	m.SetMat(MatGlass)
	m.Sphere(0, 0, top+.9, .7, 16, k.glow.Mix(k.armor2, .35))
	m.SetMat(MatMetal)
	m.GlowDot(k.glow, v3(0, 0, top+.9), .35)
	for j := 0; j < 3; j++ {
		ax := []V3{v3(0, 0, 1), v3(1, 0, .3), v3(-.5, .85, .3)}[j]
		m.Torus(v3(0, 0, top+.9), ax, .78, .04, 28, 4, k.trim)
	}
	for j := 0; j < 4; j++ {
		a := math.Pi/4 + math.Pi/2*float64(j)
		d := v3(math.Cos(a), math.Sin(a), 0)
		b.buttress(d.Mul(.55).Add(v3(0, 0, top)), d.Mul(.6).Add(v3(0, 0, -.2)), 1.0, .04)
		b.pipes(d.Mul(.8).Add(v3(0, 0, .12)), d.Mul(1.35).Add(v3(0, 0, .12)), .025)
	}
	if shield {
		m.Rod(v3(0, 0, top+1.6), v3(0, 0, top+2.4), .05, .03, 8, k.armor2)
		for j := 0; j < 3; j++ {
			m.Torus(v3(0, 0, top+2.0+.2*float64(j)), v3(0, 0, 1), .55-.15*float64(j), .025, 22, 3, k.trim.Mix(k.glow, .3))
		}
		m.GlowDot(k.glow, v3(0, 0, top+2.45), .09)
	}
	for _, a := range []float64{0, math.Pi / 2, -math.Pi / 2} {
		d := v3(math.Cos(a), math.Sin(a), 0)
		b.canisters(d.Mul(1.08).Add(v3(0, 0, top*.6)), .08, 3)
	}
	for _, a := range []float64{.4, -.4, math.Pi - .4, math.Pi + .4} {
		d := v3(math.Cos(a), math.Sin(a), 0)
		b.lamp(d.Mul(1.2).Add(v3(0, 0, top*.6)), d.Mul(-1), .45)
	}
}

// airbase: a slender curved stem with a wide lens landing disc, hanging cable tentacles and a
// docked interceptor.
func (b *serniaB) airbase() {
	m, k := b.m, b.k
	top := b.plinth(1.3, .18)
	m.SetMat(MatMetal)
	stem := Spline([]V3{v3(0, 0, top), v3(.15, 0, 1.4), v3(-.05, 0, 2.6), v3(0, 0, 3.4)}, 6)
	m.SweepF(stem, v3(1, 0, 0), func(_ int, t float64) [][2]float64 { r := .32 - .17*t; return secCirc(r, r, 14) }, k.armor2, false)
	for i := 2; i < len(stem)-1; i += 2 {
		t := float64(i) / float64(len(stem)-1)
		d := stem[min(i+1, len(stem)-1)].Sub(stem[i-1]).Norm()
		m.Torus(stem[i], d, .33-.17*t, .02, 14, 3, k.trim.Mix(k.armor2, .3))
		m.GlowDot(k.glow, stem[i].Add(v3(.2, .1, 0)), .04)
	}
	h := serniaHull{F: Frame{v3(0, 0, 3.45), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-1.6, -1.1, 0, 1.1, 1.6}, W: []float64{.4, 1.15, 1.6, 1.15, .4}, T: []float64{.04, .12, .16, .12, .04}, B: []float64{.05, .2, .32, .2, .05}, Z: []float64{0, 0, 0, 0, 0}, E: .5}
	h.draw(m, k.armor, k.armor2, 22, 18)
	h.detail(m, k, -1.3, 1.3, 2)
	for _, u := range []float64{-.7, -.35, 0, .35, .7} {
		h.seam(m, u, -1.2, 1.2, .012, k.glow)
	}
	h.stripe(m, .9, -.9, .9, .03, k.pc)
	h.stripe(m, -.9, -.9, .9, .03, k.pc)
	for j := 0; j < 10; j++ {
		a := 2 * math.Pi * float64(j) / 10
		p := v3(1.1*math.Cos(a), 1.1*math.Sin(a), 3.3)
		L := 1.1 + .4*math.Sin(float64(j)*1.7)
		serniaCable(m, k, []V3{p, p.Add(v3(.05, 0, -.4*L)), p.Add(v3(-.05, .05, -.8*L)), p.Add(v3(0, 0, -L))}, .03, j%2 == 0)
	}
	for j := 0; j < 4; j++ { // landing lights round the rim
		a := math.Pi/4 + math.Pi/2*float64(j)
		p := v3(1.25*math.Cos(a), 1.25*math.Sin(a)*.9, 3.6)
		serniaSensor(m, k, p, v3(math.Cos(a), math.Sin(a), 0), .07)
	}
	d := NewMesh()
	serniaInterceptor(d, k)
	d.Transform(func(a V3) V3 { return rotZ(a, .5).Mul(.75).Add(v3(-.1, .1, 2.85)) })
	m.Append(d)
	b.crates(v3(.85, -.45, top), .12, .2, 5)
	b.canisters(v3(.35, .9, top), .08, 3)
	b.annex(v3(-.3, -.3, top), -math.Pi*.75, .7, .22, .38)
	for _, a := range []float64{.2, 1.4, -1.4} {
		d := v3(math.Cos(a), math.Sin(a), 0)
		b.lamp(d.Mul(1.08).Add(v3(0, 0, top)), d.Mul(-1), .45)
	}
}

// tower: the defence towers: a horn-like spire curving forward like a raised arm, plated in
// segments, with a glowing orb held in a ring at the tip. Anti-vehicle towers carry a heavier
// lance; anti-air towers a pair of upward spines; the bombard a short mortar.
func (b *serniaB) tower(kind BKind) {
	m, k := b.m, b.k
	top := b.plinth(.75, .14)
	m.SetMat(MatMetal)
	cd := v3(1, 0, 0)
	cp := func(a, z float64) V3 { return cd.Mul(a).Add(v3(0, 0, z)) }
	H := 3.4
	if kind == BBombard {
		H = 2.2
	}
	ctrl := []V3{cp(0, top), cp(-.1, H*.41), cp(.15, H*.76), cp(.65, H*.97), cp(1.0, H)}
	path := Spline(ctrl, 6)
	m.SweepF(path, v3(0, 1, 0), func(_ int, t float64) [][2]float64 { r := .42 - .32*t; return secCirc(r*.9, r, 14) }, k.armor, false)
	for i := 2; i < len(path)-2; i += 2 {
		t := float64(i) / float64(len(path)-1)
		d := path[i+1].Sub(path[i-1]).Norm()
		m.Torus(path[i], d, .43-.32*t, .03, 14, 3, k.trim.Mix(k.armor2, .4))
		if i%4 == 0 {
			m.GlowDot(k.glow, path[i].Add(v3(0, .4-.3*t, 0)), .04)
			m.GlowDot(k.glow, path[i].Add(v3(0, -(.4-.3*t), 0)), .04)
		}
		if i%4 == 2 { // overlapping armour scales on the outer curve
			q := path[i].Add(v3(-(.4 - .3*t), 0, 0))
			serniaEll(m, q, FrameAlong(q, q.Add(v3(-1, 0, 0)), v3(0, 0, 1)), .04, .25-.15*t, .18, 8, k.armor2)
		}
	}
	for _, sy := range []float64{-1, 1} {
		b.buttress(v3(-.05, sy*.3, top+.1), v3(-.4, sy*.55, -.05), 1.1, .05)
		b.pipes(v3(-.6, sy*.55, .1), v3(.5, sy*.6, .1), .02)
	}
	serniaSensor(m, k, path[len(path)/2].Add(v3(-.2, 0, .3)), v3(1, 0, .3), .08)
	tip := path[len(path)-1]
	o := tip.Add(cd.Mul(.16))
	switch kind {
	case BDefVeh:
		m.Rod(tip, tip.Add(v3(.9, 0, -.15)), .12, .07, 12, k.armor2)
		for j := 0; j < 3; j++ {
			m.Torus(tip.Add(v3(.4+.15*float64(j), 0, -.07-.025*float64(j))), v3(1, 0, -.17), .13, .02, 12, 3, k.trim)
		}
		m.GlowDot(k.glow, tip.Add(v3(.92, 0, -.15)), .1)
	case BDefAir:
		for _, sy := range []float64{-1, 1} {
			m.Rod(tip, tip.Add(v3(.3, sy*.25, .8)), .06, .035, 10, k.armor2)
			m.GlowDot(k.glow, tip.Add(v3(.3, sy*.25, .82)), .07)
		}
		m.Torus(tip, v3(0, 0, 1), .25, .025, 16, 3, k.trim)
	default:
		m.Torus(o, cd.Add(v3(0, 0, .2)), .2, .03, 16, 4, k.trim)
		m.Torus(o, v3(0, 1, 0), .17, .015, 16, 3, k.glow.Mix(k.trim, .4))
		m.GlowDot(k.glow, o, .16)
		m.SetMat(MatGlass)
		m.Sphere(o.X, o.Y, o.Z, .11, 12, k.glow.Mix(hexc(0xffffff), .4))
	}
	m.SetMat(MatMetal)
	m.Torus(v3(0, 0, top+.3), v3(0, 0, 1), .46, .025, 16, 3, k.pc)
}

// depot: the gathering depots: a low lens-dome store, a crane tentacle over a loading pad and
// glass storage cells; the mill (food) has three cells, the lumber store a fibre spool rack, the
// mine an ore hopper.
func (b *serniaB) depot(kind BKind) {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	m.Box(-1.0, -1.0, 0, 1.0, 1.0, .07, k.armor2, k.armor2.Mix(k.armor, .5))
	h := serniaHull{F: Frame{v3(-.2, .2, .07), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-.8, -.55, 0, .55, .8}, W: []float64{.25, .6, .7, .6, .25}, T: []float64{.15, .55, .7, .55, .15}, B: []float64{.01, .01, .01, .01, .01}, Z: []float64{0, 0, 0, 0, 0}, E: .5}
	h.draw(m, k.armor, k.armor2, 14, 12)
	h.detail(m, k, -.6, .6, 1)
	h.seam(m, 0, -.6, .6, .012, k.glow)
	h.stripe(m, .7, -.5, .5, .025, k.pc)
	b.door(.62, .07, .45, .4)
	base := v3(.6, -.65, .07)
	m.Cylinder(base.X, base.Y, base.Z, .7, .07, 10, k.armor2)
	serniaCable(m, k, []V3{base.Add(v3(0, 0, .7)), base.Add(v3(-.15, .2, 1.05)), base.Add(v3(-.5, .3, 1.0)), base.Add(v3(-.6, .25, .75))}, .05, true)
	m.Glow(k.glow.Mix(k.belly, .3), v3(.0, -.95, .075), v3(.4, -.95, .075), v3(.4, -.55, .075), v3(.0, -.55, .075))
	switch kind {
	case BMill:
		for i := 0; i < 3; i++ {
			b.pod(v3(-.75+.35*float64(i), -.7, .35), .17)
		}
	case BLumber:
		for i := 0; i < 3; i++ {
			y := -.85 + .22*float64(i)
			m.Rod(v3(-.85, y, .2), v3(-.2, y, .2), .09, .09, 10, k.skin.Mix(k.belly, .3))
			m.Torus(v3(-.85, y, .2), v3(1, 0, 0), .095, .015, 10, 3, k.trim)
			m.Torus(v3(-.2, y, .2), v3(1, 0, 0), .095, .015, 10, 3, k.trim)
		}
	default:
		m.Lathe(-.5, -.65, .07, .55, [][2]float64{{0, .12}, {.5, .3}, {1, .34}}, 14, k.armor2, true)
		m.Torus(v3(-.5, -.65, .6), v3(0, 0, 1), .34, .025, 14, 3, k.trim)
		serniaGlowDisc(m, k.glow.Mix(k.belly, .4), v3(-.5, -.65, .61), .28)
	}
	b.pipes(v3(-.95, .85, .1), v3(.6, .85, .1), .02)
	serniaSensor(m, k, h.at(.2, .3, true), v3(1, 0, .3), .05)
	for _, u := range []float64{-.9, .9} {
		b.hullWindows(h, u, -.5, .5, .02, 4)
	}
	b.crates(v3(.25, -.78, .075), .1, .1, 5)
	b.lamp(v3(.9, .9, .07), v3(-1, -1, 0), .5)
	b.lamp(v3(.9, -.3, .07), v3(-1, 0, 0), .5)
}

// pool: farms and pens: a rimmed culture basin of glowing water with kelp fronds or egg pods,
// tended by a cable tentacle crane and float cells.
func (b *serniaB) pool(kind BKind) {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	R := 1.5
	m.Lathe(0, 0, 0, .18, [][2]float64{{0, R * 1.02}, {.6, R}, {1, R * .97}}, 36, k.armor2, true)
	m.Torus(v3(0, 0, .18), v3(0, 0, 1), R*.97, .04, 36, 3, k.trim)
	m.SetMat(MatGlass)
	ring := make([]V3, 28)
	for i := range ring {
		a := 2 * math.Pi * float64(i) / 28
		ring[i] = v3(R*.93*math.Cos(a), R*.93*math.Sin(a), .19)
	}
	m.Face(k.glow.Mix(k.skin, .55), ring...)
	m.SetMat(MatMetal)
	for i := 0; i < 6; i++ { // dividing spokes
		a := math.Pi / 3 * float64(i)
		m.Rod(v3(.2*math.Cos(a), .2*math.Sin(a), .2), v3(R*.93*math.Cos(a), R*.93*math.Sin(a), .2), .025, .025, 6, k.armor)
	}
	s := uint32(17)
	rnd := func() float64 { s = s*1664525 + 1013904223; return float64(s>>8) / float64(1<<24) }
	switch kind {
	case BNursery, BPasture:
		for i := 0; i < 14; i++ {
			a, r := 2*math.Pi*rnd(), .35+.95*rnd()
			b.pod(v3(r*math.Cos(a), r*math.Sin(a), .36), .1+.05*rnd())
		}
	default: // kelp fronds swaying in the basin
		m.SetMat(MatSkin)
		for i := 0; i < 26; i++ {
			a, r := 2*math.Pi*rnd(), .3+1.05*rnd()
			p := v3(r*math.Cos(a), r*math.Sin(a), .19)
			hgt := .35 + .35*rnd()
			serniaFin(m, p, v3(.05*rnd(), .05, hgt), v3(1, 0, .2), .12, .01, k.skin.Mix(hexc(0x4a8a6a), .5))
			if i%3 == 0 {
				m.GlowDot(k.glow, p.Add(v3(0, 0, hgt)), .03)
			}
		}
		m.SetMat(MatMetal)
	}
	m.Cylinder(0, 0, .18, 1.1, .1, 12, k.armor2)
	serniaCable(m, k, []V3{v3(0, 0, 1.25), v3(.3, .2, 1.5), v3(.8, .4, 1.4), v3(1.0, .45, 1.0)}, .05, true)
	m.Torus(v3(0, 0, 1.0), v3(0, 0, 1), .14, .02, 12, 3, k.pc)
	serniaSensor(m, k, v3(0, 0, 1.35), v3(1, 1, 0), .06)
	b.pipes(v3(-R*.98, -.4, .1), v3(-R*.98, .4, .1), .02)
	for j := 0; j < 6; j++ { // rim lamps and service canisters
		a := math.Pi/6 + math.Pi/3*float64(j)
		d := v3(math.Cos(a), math.Sin(a), 0)
		b.lamp(d.Mul(R*.97).Add(v3(0, 0, .2)), d.Mul(-1), .45)
	}
	b.canisters(v3(R*.7, -R*.7, .2), .06, 3)
}

// dock: a blade-hulled pier over the water with crane tentacles and mooring float cells.
func (b *serniaB) dock() {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	h := serniaHull{F: Frame{v3(0, 0, .05), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-1.3, -1.0, 0, 1.0, 1.3}, W: []float64{.6, 1.0, 1.1, 1.0, .6}, T: []float64{.1, .2, .22, .2, .1}, B: []float64{.1, .15, .15, .15, .1}, Z: []float64{0, 0, 0, 0, 0}, E: .3}
	h.draw(m, k.armor, k.armor2, 16, 12)
	h.detail(m, k, -1.1, 1.1, 2)
	h.seam(m, 0, -1.1, 1.1, .015, k.glow)
	h.stripe(m, .8, -1.0, 1.0, .03, k.pc)
	h.stripe(m, -.8, -1.0, 1.0, .03, k.pc)
	for _, sy := range []float64{-1, 1} {
		for _, x := range []float64{-.8, 0, .8} {
			b.pod(v3(x, sy*1.15, .2), .14)
		}
		base := v3(.5, sy*.6, .27)
		m.Cylinder(base.X, base.Y, base.Z, .7, .07, 10, k.armor2)
		serniaCable(m, k, []V3{base.Add(v3(0, 0, .7)), base.Add(v3(.2, sy*.1, 1.0)), base.Add(v3(.6, sy*.2, .95)), base.Add(v3(.75, sy*.25, .6))}, .05, true)
	}
	small := serniaHull{F: Frame{v3(-.5, 0, .27), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-.5, -.3, .2, .45}, W: []float64{.15, .35, .35, .15}, T: []float64{.1, .4, .35, .1}, B: []float64{.01, .01, .01, .01}, Z: []float64{0, 0, 0, 0}, E: .5}
	small.draw(m, k.armor, k.armor2, 10, 8)
	small.detail(m, k, -.35, .35, 1)
	small.seam(m, 0, -.35, .35, .01, k.glow)
	serniaSensor(m, k, v3(-.5, 0, .7), v3(1, 0, 0), .06)
	for _, u := range []float64{-.9, .9} {
		b.hullWindows(small, u, -.3, .3, .02, 4)
	}
	b.crates(v3(.95, -.1, .27), .1, .3, 5)
	b.canisters(v3(-1.0, .45, .27), .06, 3)
	b.lamp(v3(1.15, .5, .27), v3(-1, 0, 0), .45)
	b.lamp(v3(-1.1, -.5, .27), v3(1, 0, 0), .45)
}

// exchange: the market: a lens disc on a central column ringed by three small mantle domes,
// joined by pipe bridges, with hanging cargo cells.
func (b *serniaB) exchange() {
	m, k := b.m, b.k
	top := b.plinth(1.9, .14)
	m.SetMat(MatMetal)
	m.Lathe(0, 0, top, 1.6, [][2]float64{{0, .35}, {.5, .28}, {1, .32}}, 18, k.armor2, true)
	for _, t := range []float64{.25, .5, .75} {
		m.Torus(v3(0, 0, top+1.6*t), v3(0, 0, 1), .3, .02, 16, 3, k.trim)
	}
	h := serniaHull{F: Frame{v3(0, 0, top+1.7), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
		X: []float64{-1.0, -.7, 0, .7, 1.0}, W: []float64{.25, .75, 1.0, .75, .25}, T: []float64{.03, .1, .14, .1, .03}, B: []float64{.04, .14, .22, .14, .04}, Z: []float64{0, 0, 0, 0, 0}, E: .5}
	h.draw(m, k.armor, k.armor2, 16, 14)
	h.detail(m, k, -.8, .8, 1)
	for _, u := range []float64{-.5, 0, .5} {
		h.seam(m, u, -.8, .8, .01, k.glow)
	}
	h.stripe(m, .85, -.6, .6, .025, k.pc)
	for j := 0; j < 3; j++ {
		a := 2*math.Pi*float64(j)/3 + math.Pi/3
		d := v3(math.Cos(a), math.Sin(a), 0)
		c := d.Mul(1.15).Add(v3(0, 0, top))
		b.domeAt(c, .45, .9)
		b.pipes(d.Mul(.35).Add(v3(0, 0, top+.5)), d.Mul(.8).Add(v3(0, 0, top+.5)), .025)
	}
	for j := 0; j < 6; j++ {
		a := 2 * math.Pi * float64(j) / 6
		p := v3(.8*math.Cos(a), .8*math.Sin(a), top+1.55)
		m.Rod(p, p.Add(v3(0, 0, -.3)), .01, .01, 5, k.trim)
		b.pod(p.Add(v3(0, 0, -.45)), .1)
	}
	b.door(1.55, top, .5, .45)
	for _, sy := range []float64{-1, 1} {
		b.crates(v3(1.3*math.Cos(sy*.55), 1.3*math.Sin(sy*.55), top), .12, sy*.5, 5)
		b.lamp(v3(1.65*math.Cos(sy*.25), 1.65*math.Sin(sy*.25), top), v3(-1, 0, 0), .55)
	}
	b.canisters(v3(1.35*math.Cos(2.2), 1.35*math.Sin(2.2), top), .08, 3)
}

// domeAt: a small mantle dome at c (radius r, height hgt) with a glowing entrance ring.
func (b *serniaB) domeAt(c V3, r, hgt float64) {
	surf := b.dome(c, r, hgt, 5)
	q, nr := surf(.1, 0)
	b.m.Torus(q.Add(nr.Mul(.02)), nr, r*.25, r*.03, 12, 3, b.k.trim)
	serniaGlowDisc(b.m, b.k.glow.Mix(b.k.belly, .3), q.Add(nr.Mul(.025)), r*.2)
}

// archive: research halls: an obsidian nautilus shell set upright on a plinth with halo rings,
// flanked by two mantle obelisks and fin vanes; the university adds a lens observatory.
func (b *serniaB) archive(kind BKind) {
	m, k := b.m, b.k
	top := b.plinth(1.7, .16)
	m.SetMat(MatMetal)
	serniaSpiral(m, v3(0, 0, top+1.15), Frame{V3{}, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 1.85, .55, k.armor, k.trim, true, k.glow)
	m.Torus(v3(0, 0, top+1.15), v3(0, 1, 0), 1.2, .03, 28, 3, k.trim.Mix(k.glow, .3))
	for _, sy := range []float64{-1, 1} {
		b.obelisk(v3(.4, sy*1.25, top-.1), 1.6)
		b.buttress(v3(-.3, sy*.4, top), v3(-.5, sy*.6, -.1), 1.1, .045)
	}
	b.door(1.05, top, .6, .55)
	if kind == BUniversity || kind == BTech {
		m.Rod(v3(-.6, 0, top+2.0), v3(-.6, 0, top+2.6), .06, .05, 8, k.armor2)
		h := serniaHull{F: Frame{v3(-.6, 0, top+2.65), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)},
			X: []float64{-.5, -.3, 0, .3, .5}, W: []float64{.1, .35, .45, .35, .1}, T: []float64{.02, .06, .08, .06, .02}, B: []float64{.02, .08, .12, .08, .02}, Z: []float64{0, 0, 0, 0, 0}, E: .5}
		h.draw(m, k.armor, k.armor2, 10, 10)
		h.seam(m, 0, -.4, .4, .008, k.glow)
		m.SetMat(MatGlass)
		m.Dome(-.6, 0, top+2.72, .22, .2, 12, k.glow.Mix(hexc(0xffffff), .5))
		m.SetMat(MatMetal)
	}
	b.pipes(v3(-1.4, -.9, .1), v3(-1.4, .9, .1), .025)
	serniaSensor(m, k, v3(.9, .6, top+.5), v3(1, .5, 0), .06)
	for _, sy := range []float64{-1, 1} {
		b.lamp(v3(1.45, sy*.45, top), v3(-1, 0, 0), .55)
		b.crates(v3(1.0, sy*.95, top), .11, sy*.4, 3)
	}
	b.canisters(v3(-.9, -1.1, top), .08, 3)
}

// ---------------------------------------------------------------- dressing

// domeWindows: rows of lit slit windows in titanium frames on a dome surface, n per row,
// between the angles a0 and a1, at the heights ts.
func (b *serniaB) domeWindows(surf func(t, a float64) (V3, V3), ts []float64, n int, a0, a1, w, h float64) {
	m, k := b.m, b.k
	lit := k.glow.Mix(k.belly, .45)
	for ri, t := range ts {
		for j := 0; j < n; j++ {
			a := a0 + (a1-a0)*(float64(j)+.5)/float64(n)
			q, nr := surf(t, a)
			f := FrameAlong(q, q.Add(nr), v3(0, 0, 1))
			c := q.Add(nr.Mul(.012))
			ww, hh := w*(1-.18*float64(ri)), h*(1-.12*float64(ri))
			m.Face(k.trim.Mix(k.armor2, .3), c.Sub(f.Y.Mul(ww*.62)).Sub(f.Z.Mul(hh*.6)), c.Add(f.Y.Mul(ww*.62)).Sub(f.Z.Mul(hh*.6)),
				c.Add(f.Y.Mul(ww*.5)).Add(f.Z.Mul(hh*.66)), c.Sub(f.Y.Mul(ww*.5)).Add(f.Z.Mul(hh*.66)))
			c = c.Add(nr.Mul(.006))
			col := lit
			if (j+ri)%3 == 2 {
				col = k.line.Mix(k.glow, .25) // an unlit window here and there
			}
			m.Glow(col, c.Sub(f.Y.Mul(ww*.5)).Sub(f.Z.Mul(hh*.5)), c.Add(f.Y.Mul(ww*.5)).Sub(f.Z.Mul(hh*.5)),
				c.Add(f.Y.Mul(ww*.4)).Add(f.Z.Mul(hh*.55)), c.Sub(f.Y.Mul(ww*.4)).Add(f.Z.Mul(hh*.55)))
		}
	}
}

// hullWindows: a row of n lit slit windows along a hull side at section u, between xa and xb.
func (b *serniaB) hullWindows(h serniaHull, u, xa, xb, w float64, n int) {
	lit := b.k.glow.Mix(b.k.belly, .45)
	for i := 0; i < n; i++ {
		x := xa + (xb-xa)*(float64(i)+.5)/float64(n)
		d := (xb - xa) / float64(n) * .3
		h.band(b.m, u, x-d*1.25, x+d*1.25, w*1.5, .004, b.k.trim.Mix(b.k.armor2, .3), false, 1)
		col := lit
		if i%4 == 3 {
			col = b.k.line.Mix(b.k.glow, .25)
		}
		h.band(b.m, u, x-d, x+d, w, .008, col, true, 1)
	}
}

// canisters: a cluster of upright storage canisters with titanium bands and lit caps.
func (b *serniaB) canisters(c V3, r float64, n int) {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		a := 2*math.Pi*float64(i)/float64(n) + .4
		p := c.Add(v3(r*1.3*math.Cos(a), r*1.3*math.Sin(a), 0))
		if n == 1 {
			p = c
		}
		hh := r * (2.4 + .5*float64(i%2))
		m.Lathe(p.X, p.Y, p.Z, hh, [][2]float64{{0, r * .9}, {.08, r}, {.9, r}, {1, r * .7}}, 12, k.armor2, true)
		m.Torus(p.Add(v3(0, 0, hh*.3)), v3(0, 0, 1), r*1.01, r*.08, 12, 3, k.trim)
		m.Torus(p.Add(v3(0, 0, hh*.7)), v3(0, 0, 1), r*1.01, r*.08, 12, 3, k.pc)
		serniaGlowDisc(m, k.glow.Mix(k.belly, .3), p.Add(v3(0, 0, hh+.002)), r*.5)
	}
}

// crates: a stack of obsidian cargo cases with glowing seals and titanium corner trims.
func (b *serniaB) crates(c V3, s, ang float64, n int) {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	d := NewMesh()
	d.ZBuf = true
	d.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		x := float64(i%2) * s * 1.1
		y := float64(i/2%2) * s * 1.1
		z := 0.0
		if i >= 4 {
			x, y, z = s*.55, s*.55, s*.8
		}
		d.Box(x, y, z, x+s, y+s, z+s*.8, k.armor, k.armor2)
		d.Face(k.trim, v3(x+s+.002, y, z+s*.35), v3(x+s+.002, y+s, z+s*.35), v3(x+s+.002, y+s, z+s*.45), v3(x+s+.002, y, z+s*.45))
		d.Glow(k.glow, v3(x+s*.35, y+s+.002, z+s*.15), v3(x+s*.65, y+s+.002, z+s*.15), v3(x+s*.65, y+s+.002, z+s*.6), v3(x+s*.35, y+s+.002, z+s*.6))
		d.Glow(k.glow.Scale(.8), v3(x+s*.3, y+s*.45, z+s*.8+.002), v3(x+s*.7, y+s*.45, z+s*.8+.002), v3(x+s*.7, y+s*.55, z+s*.8+.002), v3(x+s*.3, y+s*.55, z+s*.8+.002))
	}
	d.Transform(func(p V3) V3 { return rotZ(p.Sub(v3(s*.55, s*.55, 0)), ang).Add(c) })
	m.Append(d)
}

// lamp: a slender curved lamp post with a hooded glowing head.
func (b *serniaB) lamp(base V3, d V3, h float64) {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	pts := Spline([]V3{base, base.Add(v3(0, 0, h*.6)), base.Add(v3(0, 0, h*.95)).Add(d.Mul(h * .12)), base.Add(v3(0, 0, h)).Add(d.Mul(h * .3))}, 4)
	m.SweepF(pts, v3(1, 0, 0), func(_ int, t float64) [][2]float64 { r := h * (.035 - .015*t); return secCirc(r, r, 6) }, k.armor2, false)
	m.Cylinder(base.X, base.Y, base.Z, h*.06, h*.07, 8, k.armor)
	tip := pts[len(pts)-1]
	serniaEll(m, tip.Add(v3(0, 0, h*.03)), serniaAxes, h*.07, h*.07, h*.035, 8, k.armor2)
	m.GlowDot(k.glow.Mix(k.belly, .3), tip.Add(v3(0, 0, -h*.02)), h*.045)
}

// annex: a low blade-hulled side wing along direction ang from o (length L, width W, height T)
// with lit windows, panel detail, a roof vent pod, a player stripe and a door at its outer end.
func (b *serniaB) annex(o V3, ang, L, W, T float64) {
	m, k := b.m, b.k
	m.SetMat(MatMetal)
	dx, dy := math.Cos(ang), math.Sin(ang)
	h := serniaHull{F: Frame{o, v3(dx, dy, 0), v3(-dy, dx, 0), v3(0, 0, 1)},
		X: []float64{0, L * .15, L * .6, L * .92, L}, W: []float64{W * .9, W, W, W * .8, W * .45}, T: []float64{T, T, T * .95, T * .75, T * .35},
		B: []float64{.01, .01, .01, .01, .01}, Z: []float64{0, 0, 0, 0, 0}, E: .25}
	h.draw(m, k.armor, k.armor2, 14, 10)
	h.detail(m, k, L*.08, L*.9, 1)
	h.seam(m, 0, L*.1, L*.85, W*.025, k.glow)
	h.stripe(m, .45, L*.15, L*.75, W*.03, k.pc)
	for _, u := range []float64{-.93, .93} {
		b.hullWindows(h, u, L*.15, L*.85, T*.12, 5)
	}
	top := h.at(L*.45, 0, true)
	m.Lathe(top.X, top.Y, top.Z-.01, T*.35, [][2]float64{{0, W * .28}, {.7, W * .24}, {1, W * .16}}, 10, k.armor2, true)
	m.Torus(top.Add(v3(0, 0, T*.25)), v3(0, 0, 1), W*.25, W*.025, 10, 3, k.trim)
	serniaGlowDisc(m, k.glow, top.Add(v3(0, 0, T*.35+.002)), W*.12)
	serniaSensor(m, k, h.at(L*.75, .3, true), v3(dx, dy, .4), W*.12)
}
