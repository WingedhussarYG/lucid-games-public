package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// The cheat-summoned creatures 청룡 (a long serpentine eastern dragon) and 심연포식자 (a massive
// abyssal beast) are living creatures, not vessels: they get their own models, no thruster glow
// (a creature aura and a breath attack instead) and boss scale, larger than the biggest regular
// unit, with the display size, selection ring, collision radius and shadow all following one value.

// publicBossSFH: the displayed height (SFH) of the summoned creatures. The largest regular unit
// (a flagship) is 16 and the summoned citadels are 12-13.5.
const publicBossSFH = 17.0

// publicBossRadius: the selection ring, scaled from the 2.4 ring of SFH-12 super units.
const publicBossRadius = 3.4

func publicSummonCreature(su *SFUnit) bool {
	return su != nil && su.f == sfCheatFac && (su.Key == "azuredragon" || su.Key == "abyssdev")
}

// publicBossSummons gives the summoned creatures boss scale. It runs after the display size and
// collision radius tables (sfInitDisplaySizes, g9InitRadii) have been filled.
func publicBossSummons() {
	for _, su := range sfCheatUnits {
		if !publicSummonCreature(su) || su.U == nil || su.H <= 0 {
			continue
		}
		su.displaySize = publicBossSFH / su.H
		su.U.SFH = publicBossSFH
		su.U.Radius = publicBossRadius
		if g9RadByUID != nil {
			g9RadByUID[su.ID] = g9RadMaxG
		}
	}
}

// publicSummonModel draws a summoned creature (normalised by the caller).
func publicSummonModel(m *Mesh, c *SFCtx) {
	if c.U.Key == "azuredragon" {
		publicAzureDragon(m, c)
	} else {
		publicAbyssBeast(m, c)
	}
}

// publicAzureDragon: a long, wingless eastern dragon that swims through the air in S-curves, with
// a pale belly, a white mane along the spine, antler horns, whiskers and four small clawed legs.
// The body undulates with the move cycle; attacking opens the jaw and lights the breath.
func publicAzureDragon(m *Mesh, c *SFCtx) {
	body, body2 := hexc(0x2b74ba), hexc(0x3d91d4)
	belly, mane := hexc(0xe3d59c), hexc(0xeef6ff)
	horn, claw := hexc(0xe6d6a4), hexc(0xd6cdb4)
	eye, breath := hexc(0xffd24a), hexc(0xb4f2ff)
	ph := .9 * c.Walk
	rear := .1 * c.Atk
	const n = 26
	spine := func(t float64) V3 {
		amp := .17 * (1 - .55*t)
		return v3(-1+1.9*t, amp*math.Sin(2*math.Pi*1.6*t+ph), .5+.13*math.Sin(2*math.Pi*1.1*t+.7*ph)+rear*t*t)
	}
	radius := func(t float64) float64 {
		return .025 + .095*math.Pow(math.Sin(math.Pi*math.Min(1, .18+t*.95)), .6)
	}
	m.SetMat(MatSkin)
	pts := make([]V3, n+1)
	for i := range pts {
		pts[i] = spine(float64(i) / n)
	}
	for i := 1; i < n; i++ {
		t := float64(i) / n
		r := radius(t)
		col := body
		if i%2 == 1 {
			col = body2
		}
		m.Ellipsoid(pts[i-1], pts[i+1], r, 8, col)
		m.Ellipsoid(pts[i-1].Add(v3(0, 0, -r*.45)), pts[i+1].Add(v3(0, 0, -r*.45)), r*.72, 7, belly)
		if i%2 == 0 && i < n-1 {
			top := pts[i].Add(v3(0, 0, r*.85))
			publicFin(m, top.Add(v3(-.04, 0, 0)), top.Add(v3(-.07, 0, .07+.03*math.Sin(float64(i)+ph))), top.Add(v3(.04, 0, 0)), .008, mane)
		}
	}
	// tail tuft
	tail := pts[0]
	for _, s := range []float64{-1, 0, 1} {
		publicBeam(m, tail, tail.Add(v3(-.16, .07*s, .05+.03*s*s)), .03, .004, mane)
	}
	// four clawed legs
	for _, t := range []float64{.36, .74} {
		i := int(t * n)
		p := pts[i]
		for _, s := range []float64{-1, 1} {
			sw := .05 * s * c.Walk
			knee := p.Add(v3(.02+sw, .14*s, -.1))
			foot := p.Add(v3(.08+sw, .17*s, -.22))
			publicBeam(m, p.Add(v3(0, .04*s, -.03)), knee, .035, .026, body)
			publicBeam(m, knee, foot, .026, .02, body2)
			for k := -1; k <= 1; k++ {
				publicBeam(m, foot, foot.Add(v3(.06, .03*float64(k)+.02*s, -.03)), .012, .002, claw)
			}
		}
	}
	// head
	h := pts[n]
	m.SetMat(MatSkin)
	m.Ellipsoid(h.Add(v3(-.08, 0, .01)), h.Add(v3(.16, 0, .03)), .085, 8, body)
	m.Ellipsoid(h.Add(v3(.08, 0, 0)), h.Add(v3(.31, 0, -.02)), .052, 8, body2)
	m.Ellipsoid(h.Add(v3(.1, 0, .04)), h.Add(v3(.29, 0, .03)), .03, 6, belly)
	jaw := .06 + .1*c.Atk
	publicBeam(m, h.Add(v3(.02, 0, -.04)), h.Add(v3(.27, 0, -.04-jaw)), .04, .022, belly)
	for _, s := range []float64{-1, 1} {
		// teeth
		publicBeam(m, h.Add(v3(.22, .025*s, -.03)), h.Add(v3(.23, .025*s, -.06)), .008, .001, mane)
		// antler horns with a branch
		base := h.Add(v3(.02, .04*s, .07))
		tip := h.Add(v3(-.22, .12*s, .22))
		publicBeam(m, base, tip, .018, .004, horn)
		mid := base.Add(tip.Sub(base).Mul(.5))
		publicBeam(m, mid, mid.Add(v3(.02, .04*s, .08)), .01, .002, horn)
		// whiskers sweeping back
		publicBeam(m, h.Add(v3(.27, .035*s, -.01)), h.Add(v3(.1, .26*s, -.1+.04*c.Walk)), .007, .001, mane)
		publicBeam(m, h.Add(v3(.1, .26*s, -.1+.04*c.Walk)), h.Add(v3(-.1, .3*s, -.06)), .004, .001, mane)
		// cheek mane
		publicFin(m, h.Add(v3(-.04, .06*s, .02)), h.Add(v3(-.2, .17*s, .05)), h.Add(v3(-.08, .07*s, -.05)), .008, mane)
		m.GlowDot(eye, h.Add(v3(.11, .06*s, .06)), .015)
	}
	if c.Atk > 0 {
		m.GlowDot(breath, h.Add(v3(.37, 0, -.06-jaw*.5)), .04+.07*c.Atk)
		m.GlowDot(hexc(0xffffff), h.Add(v3(.35, 0, -.06-jaw*.5)), .02+.03*c.Atk)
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
