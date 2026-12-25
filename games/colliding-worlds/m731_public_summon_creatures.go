package main

import (
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// The cheat-summoned creatures 청룡 (a winged Western dragon in azure) and 심연포식자 (a massive
// abyssal beast) are living creatures, not vessels: they get their own models and no thruster glow
// (a creature aura and a breath attack instead).

func publicSummonCreature(su *SFUnit) bool {
	return su != nil && su.f == sfCheatFac && (su.Key == "azuredragon" || su.Key == "abyssdev")
}

const (
	publicSummonRing = .35 // selection ring radius per tile of length, about that of the regular flagships
	publicSummonHit  = .2  // collision radius per tile of length, up to the largest ground unit's
)

// publicSummonSizes sizes every summoned unit from its one Span value (m070): the longest side of
// the drawn model, the selection ring and the collision radius. It runs after the display size and
// collision radius tables (sfInitDisplaySizes, g9InitRadii) have been filled.
func publicSummonSizes() {
	for i := range publicSummons {
		su, span := &publicSummons[i].unit, publicSummons[i].span
		su.U.SFH = span / sfH
		su.displaySize = su.U.SFH / su.H
		su.U.Radius = span * publicSummonRing
		if g9RadByUID != nil {
			g9RadByUID[su.ID] = math.Min(g9RadMaxG, span*publicSummonHit)
		}
	}
}

// publicSummonRestBounds: the bounds of a creature in its resting pose (no move, no attack).
func publicSummonRestBounds(c *SFCtx) (V3, V3) {
	publicSummonRestMu.Lock()
	defer publicSummonRestMu.Unlock()
	if b, ok := publicSummonRest[c.U.Key]; ok {
		return b[0], b[1]
	}
	c0 := *c
	c0.Anim, c0.Frame, c0.Walk, c0.Atk, c0.Fight = 0, 0, 0, 0, false
	t := NewMesh()
	publicSummonModel(t, &c0)
	lo, hi := meshBounds(t)
	publicSummonRest[c.U.Key] = [2]V3{lo, hi}
	return lo, hi
}

var (
	publicSummonRest   = map[string][2]V3{}
	publicSummonRestMu sync.Mutex
)

// publicSummonModel draws a summoned creature (normalised by the caller).
func publicSummonModel(m *Mesh, c *SFCtx) {
	if c.U.Key == "azuredragon" {
		publicAzureDragon(m, c)
	} else {
		publicAbyssBeast(m, c)
	}
}

// publicAzureDragon: a Western dragon in the azure colours: a deep-chested body on four clawed
// legs (tucked under it in flight), a long neck rising to the V2 dragon head (m754), a long
// tapering tail ending in a spade, a row of spines along the back, and two huge bat wings, each
// an arm with four long finger bones and a scalloped membrane stretched to the flank. The wings
// flap with the move cycle; attacking opens the jaw and lights the breath. Facing +X, z up.
func publicAzureDragon(m *Mesh, c *SFCtx) {
	body, dark := hexc(0x2b74ba), hexc(0x1d4f86)
	belly, spine := hexc(0xd9d2a4), hexc(0xcfe6f6)
	membrane, bone := hexc(0x3f86c8), hexc(0x24609e)
	claw, breath := hexc(0xe6dcc4), hexc(0xb4f2ff)
	flap := .55 * c.Walk
	sway := .06 * c.Walk

	// one continuous spine: tail tip -> hips -> chest -> neck end
	ctrl := []V3{
		v3(-1.55, .10*math.Sin(1.3+2*sway), .44), v3(-1.25, .07, .43), v3(-.95, .03+sway*.5, .47), v3(-.65, 0, .53),
		v3(-.35, 0, .58), v3(-.05, 0, .60), v3(.25, 0, .62), v3(.45, 0, .70),
		v3(.60, 0, .84), v3(.70, 0, .99), v3(.80, 0, 1.10), v3(.90, 0, 1.16),
	}
	var pts []V3
	for i := 0; i+1 < len(ctrl); i++ { // Catmull-Rom so the tube bends smoothly
		p0, p1, p2, p3 := ctrl[max(i-1, 0)], ctrl[i], ctrl[i+1], ctrl[min(i+2, len(ctrl)-1)]
		for k := 0; k < 4; k++ {
			t := float64(k) / 4
			t2, t3 := t*t, t*t*t
			pts = append(pts, p0.Mul(-.5*t3+t2-.5*t).Add(p1.Mul(1.5*t3-2.5*t2+1)).Add(p2.Mul(-1.5*t3+2*t2+.5*t)).Add(p3.Mul(.5*t3-.5*t2)))
		}
	}
	pts = append(pts, ctrl[len(ctrl)-1])
	// radius along the spine (0 = tail tip, 1 = neck end)
	rad := func(t float64) float64 {
		switch {
		case t < .36: // tail
			return .012 + .1*math.Pow(t/.36, 1.4)
		case t < .62: // body: belly bulge
			u := (t - .36) / .26
			return .112 + .062*math.Sin(math.Pi*u)
		default: // neck, thinning to the head
			u := (t - .62) / .38
			return .112 - .058*math.Pow(u, .7)
		}
	}
	m.Begin(1)
	m.SetMat(MatSkin)
	rvTubeR(m, pts, rad, 14, body, false)
	n := len(pts) - 1
	// pale belly plates under body and neck, dark scale bands on the back
	for i := 6; i < n-1; i += 2 {
		t := float64(i) / float64(n)
		r := rad(t)
		a, b := pts[i-1], pts[i+1]
		m.Ellipsoid(a.Add(v3(0, 0, -r*.5)), b.Add(v3(0, 0, -r*.5)), r*.62, 10, belly)
		m.Ellipsoid(a.Add(v3(0, 0, r*.42)), b.Add(v3(0, 0, r*.42)), r*.6, 10, dark)
	}
	// spines down the back and tail
	for i := 3; i < n-2; i += 2 {
		t := float64(i) / float64(n)
		r := rad(t)
		top := pts[i].Add(v3(0, 0, r*.92))
		h := .035 + .06*math.Sin(math.Pi*math.Min(1, t*1.25))
		publicFin(m, top.Add(v3(-.045, 0, 0)), top.Add(v3(-.06, 0, h)), top.Add(v3(.03, 0, 0)), .01, spine)
	}
	// spade at the tail tip (both faces)
	tip := pts[0]
	sp := []V3{tip.Add(v3(.06, 0, 0)), tip.Add(v3(-.02, .09, .01)), tip.Add(v3(-.16, 0, .02)), tip.Add(v3(-.02, -.09, .01))}
	m.Face(dark, sp...)
	m.Face(dark, sp[3], sp[2], sp[1], sp[0])

	// four legs; the hind pair is the stronger one. In flight they hang folded under the body.
	leg := func(hip V3, s, k float64, fore bool) {
		swing := .05 * c.Walk * s
		knee := hip.Add(v3(ternF(fore, .1, .12)+swing, .06*s, -.15*k))
		ankle := knee.Add(v3(ternF(fore, .02, -.2)-swing, .01*s, ternF(fore, -.12, -.06)*k))
		foot := ankle.Add(v3(ternF(fore, .06, -.04), 0, -.05*k))
		rvTubeR(m, []V3{hip.Add(v3(0, 0, .03)), knee}, func(t float64) float64 { return (.075 - .03*t) * k }, 10, body, false)
		m.Ellipsoid(hip.Add(v3(-.05, 0, .02)), hip.Add(v3(.06, 0, -.04)), .08*k, 10, body)
		rvTubeR(m, []V3{knee, ankle}, func(t float64) float64 { return (.045 - .015*t) * k }, 8, body, false)
		m.Ellipsoid(ankle, foot, .03*k, 8, dark)
		for j := -1; j <= 1; j++ {
			publicBeam(m, foot, foot.Add(v3(ternF(fore, .07, -.03), .03*float64(j), -.05)), .012*k, .002, claw)
		}
	}
	for _, s := range []float64{-1, 1} {
		leg(v3(-.33, .12*s, .52), s, 1.15, false)
		leg(v3(.27, .11*s, .52), s, .95, true)
	}

	// bat wings: arm (humerus, forearm) to the wrist, a thumb claw, four finger bones and a
	// scalloped membrane between them and back to the flank.
	for _, s := range []float64{-1, 1} {
		root := v3(.18, .1*s, .72)
		fold := .12 * math.Max(0, -c.Walk) // wings fold in a little on the down stroke
		rot := func(p V3) V3 {
			d := p.Sub(root)
			a := flap * s
			ca, sa := math.Cos(a), math.Sin(a)
			return root.Add(v3(d.X, d.Y*ca-d.Z*sa, d.Y*sa+d.Z*ca))
		}
		elbow := rot(v3(.02, .5*s, .86))
		wrist := rot(v3(.24, (.98-fold)*s, .95))
		fingers := []V3{
			rot(v3(-.02, (1.5-fold)*s, .84)),
			rot(v3(-.42, (1.38-fold)*s, .74)),
			rot(v3(-.70, (1.05-fold*.6)*s, .66)),
			rot(v3(-.80, .62*s, .60)),
		}
		flank := v3(-.55, .1*s, .6)
		m.SetMat(MatSkin)
		rvTubeR(m, []V3{root, elbow}, func(t float64) float64 { return .05 - .015*t }, 10, bone, false)
		rvTubeR(m, []V3{elbow, wrist}, func(t float64) float64 { return .035 - .012*t }, 8, bone, false)
		m.Ellipsoid(elbow.Add(v3(-.02, 0, 0)), elbow.Add(v3(.02, 0, 0)), .04, 8, bone)
		publicBeam(m, wrist, wrist.Add(rot(v3(.34, (1.02-fold)*s, 1.02)).Sub(rot(v3(.24, (.98-fold)*s, .95)))), .02, .003, claw)
		for _, f := range fingers {
			mid := wrist.Add(f.Sub(wrist).Mul(.5)).Add(v3(0, 0, .03))
			rvTubeR(m, []V3{wrist, mid, f}, func(t float64) float64 { return .02 - .016*t }, 6, bone, false)
		}
		// membrane panels: wrist -> finger i -> scallop -> finger i+1, then the last finger back to
		// the flank and along the arm to the shoulder. Both windings, the membrane is thin.
		panel := func(col RGB, ps ...V3) {
			m.Face(col, ps...)
			rev := make([]V3, len(ps))
			for i := range ps {
				rev[len(ps)-1-i] = ps[i]
			}
			m.Face(col.Scale(.82), rev...)
		}
		m.SetMat(MatFlat)
		scallop := func(a, b V3) V3 {
			mid := a.Add(b).Mul(.5)
			return mid.Add(wrist.Sub(mid).Mul(.2))
		}
		for i := 0; i+1 < len(fingers); i++ {
			col := membrane
			if i%2 == 1 {
				col = membrane.Scale(.92)
			}
			panel(col, wrist, fingers[i], scallop(fingers[i], fingers[i+1]), fingers[i+1])
		}
		last := fingers[len(fingers)-1]
		panel(membrane.Scale(.9), wrist, last, scallop(last, flank), flank, root.Add(v3(-.12, 0, -.06)), elbow)
		panel(membrane.Scale(.95), wrist, elbow, root)
	}

	// the V2 head at the end of the neck
	m.SetMat(MatSkin)
	const hs = 2.0
	open := .25 + .6*c.Atk
	neckEnd := ctrl[len(ctrl)-1]
	rvDragonHead(m, neckEnd, hs, .5, body, hexc(0xe6d6a4), open, .22)
	if c.Atk > 0 {
		mouth := neckEnd.Add(v3(.1*hs*.5+.02*hs+.15*hs*.95, 0, .1*hs*.5-.07))
		m.GlowDot(breath, mouth, .05+.08*c.Atk)
		m.GlowDot(hexc(0xffffff), mouth, .025+.035*c.Atk)
	}
	m.SetMat(MatMetal)
}

// publicAbyssBeast: a massive armoured abyssal beast drifting over the ground: a heavy plated
// body, a ring of glowing eyes, a split maw of tusks around a burning gullet, frilled side fins
// and hanging tentacles. The fins and tentacles sway with the move cycle; attacking spreads the
// mandibles and brightens the gullet.
func publicAbyssBeast(m *Mesh, c *SFCtx) {
	dark, flesh, plate := hexc(0x21171f), hexc(0x4b2a3b), hexc(0x6e4b5c)
	bone, ember, eye := hexc(0xd9cbb0), hexc(0xff6f36), hexc(0xffb54a)
	m.SetMat(MatSkin)
	m.Ellipsoid(v3(-.75, 0, .58), v3(.55, 0, .62), .42, 10, flesh)
	m.Ellipsoid(v3(-1, 0, .52), v3(-.45, 0, .56), .24, 9, flesh.Scale(.9))
	m.Ellipsoid(v3(.35, 0, .58), v3(.92, 0, .55), .3, 10, flesh)
	m.Ellipsoid(v3(-.6, 0, .36), v3(.6, 0, .36), .3, 9, dark)
	// overlapping carapace plates with a spine ridge
	m.SetMat(MatRock)
	for i := 0; i < 6; i++ {
		x := -.82 + .3*float64(i)
		r := .3 - .025*math.Abs(float64(i)-2.5)
		m.Ellipsoid(v3(x-.2, 0, .74), v3(x+.2, 0, .76), r, 9, plate.Scale(1-.05*float64(i%2)))
		m.Cone(x, 0, .9+.02*float64(i%2), .2+.05*float64((i+1)%3), .06, 5, bone)
		for _, s := range []float64{-1, 1} {
			m.Cone(x, .22*s, .8, .12, .045, 5, bone.Scale(.9))
		}
	}
	m.SetMat(MatSkin)
	// maw: glowing gullet ring and tusk mandibles
	open := .08 + .12*c.Atk
	ring := make([]V3, 10)
	for i := range ring {
		a := 2 * math.Pi * float64(i) / 10
		ring[i] = v3(.95, math.Cos(a)*(.13+open*.4), .55+math.Sin(a)*(.1+open*.5))
	}
	m.Glow(ember.Scale(.75+.25*c.Atk), ring...)
	for _, s := range []float64{-1, 1} {
		for _, z := range []float64{-1, 1} {
			base := v3(.86, .16*s, .55+.14*z)
			tip := v3(1.18, (.2+open)*s, .55+(.18+open)*z)
			publicBeam(m, base, tip, .05, .01, bone)
			publicBeam(m, tip, tip.Add(v3(.04, -.06*s, -.07*z)), .012, .002, bone)
		}
		for k := 0; k < 4; k++ {
			x := .88 + .02*float64(k)
			publicBeam(m, v3(x, (.08+.03*float64(k))*s, .47-open*.3), v3(x+.02, (.08+.03*float64(k))*s, .54-open*.3), .012, .001, bone)
		}
		// eyes
		for k := 0; k < 3; k++ {
			m.GlowDot(eye, v3(.62+.1*float64(k), .26*s-.03*float64(k)*s, .74-.03*float64(k)), .03-.005*float64(k))
		}
		// frilled side fins
		sway := .08 * c.Walk * s
		for k := 0; k < 3; k++ {
			x := -.55 + .35*float64(k)
			root := v3(x, .38*s, .6)
			publicFin(m, root.Add(v3(-.12, 0, 0)), v3(x-.2, (.78+.05*float64(k%2))*s, .58+sway+.04*float64(k)), root.Add(v3(.14, 0, 0)), .02, dark.Mix(ember, .12))
			m.GlowDot(ember, v3(x-.08, .6*s, .6+sway*.6), .02)
		}
		// glowing vents along the flank
		for k := 0; k < 4; k++ {
			m.GlowDot(ember, v3(-.7+.32*float64(k), .4*s, .45), .022)
		}
	}
	// hanging tentacles
	for i := 0; i < 6; i++ {
		x := -.7 + .26*float64(i)
		for _, s := range []float64{-1, 1} {
			sw := .07 * math.Sin(float64(i)*1.3+2*c.Walk*s)
			a := v3(x, .18*s, .26)
			b := v3(x-.06+sw, .24*s, .14)
			d := v3(x-.14+sw*1.6, .2*s, .02)
			publicBeam(m, a, b, .05, .035, flesh.Scale(.85))
			publicBeam(m, b, d, .035, .008, dark)
		}
	}
	m.SetMat(MatMetal)
}

// publicDrawSummonAura replaces the engine glow of the summoned creatures: a slow, breathing
// aura round the body (azure mist for the dragon, abyssal embers for the beast) and, while
// attacking, a glow at the mouth where the breath leaves.
func (r *Renderer) publicDrawSummonAura(dst *ebiten.Image, e *Ent, su *SFUnit, z float64) {
	col, mouth := hexc(0x8fd8ff), hexc(0xc8f6ff)
	if su.Key == "abyssdev" {
		col, mouth = hexc(0xff6a30), hexc(0xffb050)
	}
	h := e.U.SFH
	pulse := .5 + .5*math.Sin(r.clock*1.7+float64(e.ID))
	sx, sy := r.ToScreen(e.X, e.Y, z+.25*h*sfH)
	drawGlow(dst, sx, sy, (10+2.2*h)*r.S, col, .14+.08*pulse)
	for i := 0; i < 3; i++ {
		a := r.clock*.6 + float64(i)*2.1 + float64(e.ID)
		ox, oy := math.Cos(a)*.3*h*sfH, math.Sin(a)*.3*h*sfH
		px, py := r.ToScreen(e.X+ox, e.Y+oy, z+(.15+.1*math.Sin(a*1.3))*h*sfH)
		drawGlow(dst, px, py, (3+.4*h)*r.S, col, .25+.15*pulse)
	}
	if e.Anim == 2 {
		reach := .5 * h * sfH
		mx, my := r.ToScreen(e.X+math.Cos(e.Dir)*reach, e.Y+math.Sin(e.Dir)*reach, z+.3*h*sfH)
		drawGlow(dst, mx, my, (6+.8*h)*r.S, mouth, .5+.3*pulse)
	}
}

var (
	publicSummonBakedK   = map[string]float64{}
	publicSummonBakedKMu sync.Mutex
)

// publicSummonFitBaked: a baked concept model is fitted to the code-built bounds with the geometric
// mean of the three size ratios, so its largest side can come out longer than the code-built one.
// A summoned unit's largest side is its size on the map (the ring and shadow follow it), so
// the baked model is rescaled, by its resting pose, to the code-built model's largest side.
func publicSummonFitBaked(m *Mesh, bu *bakedUnit, c *SFCtx, ft bakedFit) {
	publicSummonBakedKMu.Lock()
	k, ok := publicSummonBakedK[c.U.Key]
	publicSummonBakedKMu.Unlock()
	if !ok {
		c0 := *c
		c0.Anim, c0.Frame, c0.Walk, c0.Atk, c0.Fight = 0, 0, 0, 0, false
		t := NewMesh()
		bakedEmit(t, bu, &c0, ft)
		lo, hi := meshBounds(t)
		span := func(lo, hi V3) float64 { return math.Max(hi.Z-lo.Z, math.Max(hi.X-lo.X, hi.Y-lo.Y)) }
		k = 1
		if s := span(lo, hi); s > 0 {
			k = span(ft.lo, ft.hi) / s
		}
		publicSummonBakedKMu.Lock()
		publicSummonBakedK[c.U.Key] = k
		publicSummonBakedKMu.Unlock()
	}
	if math.Abs(k-1) < 1e-9 {
		return
	}
	cx, cy := (ft.lo.X+ft.hi.X)/2, (ft.lo.Y+ft.hi.Y)/2
	m.Transform(func(a V3) V3 { return v3(cx+(a.X-cx)*k, cy+(a.Y-cy)*k, ft.lo.Z+(a.Z-ft.lo.Z)*k) })
}

// publicSummonLevel lays the warship 성왕 level: its baked model stands on its bow, which made the
// flying ship look like a tower on the ground. The bow turns to the front (+X), the keel stays at
// the model's lowest point.
func publicSummonLevel(m *Mesh) {
	lo, hi := meshBounds(m)
	cx, cz := (lo.X+hi.X)/2, (lo.Z+hi.Z)/2
	m.Transform(func(a V3) V3 { return v3(cx-(a.Z-cz), a.Y, lo.Z+a.X-lo.X) })
}
