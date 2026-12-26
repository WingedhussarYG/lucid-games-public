package main

import "math"

// ---- land traders: one hovering trade vehicle or beast of its own for every faction ----
// All of them glide on a glowing lift field and share one size (m730_trade_hover.go), but hull,
// cargo, cab and stern differ. Swarms and beast peoples use living carriers instead of vehicles.

type tradeLook struct {
	hull, cargo, nose, tail string
	n                       int     // how many cargo pieces
	w                       float64 // half width of the hull
}

var tradeLooks = map[string]tradeLook{
	// star nations
	"iloin":         {"barge", "crates", "cab", "mast", 3, .27},
	"ibrebel":       {"sled", "hoops", "slope", "stacks", 4, .27},
	"columbia":      {"gantry", "sling", "cab", "engines", 2, .28},
	"eva":           {"wedge", "vault", "needle", "fins", 2, .28},
	"capasia":       {"twin", "tanks", "bubble", "fins", 2, .28},
	"velokia":       {"wedge", "crates", "slope", "stacks", 2, .3},
	"crownsquad":    {"petal", "vault", "bubble", "mast", 3, .27},
	"guard":         {"barge", "tanks", "slope", "engines", 1, .3},
	"krasia":        {"train", "crates", "cab", "ring", 2, .25},
	"ironcohort":    {"train", "drums", "slope", "stacks", 3, .27},
	"leonard":       {"twin", "vault", "needle", "ring", 1, .29},
	"empire":        {"petal", "drums", "needle", "engines", 4, .27},
	"gavin":         {"petal", "orbs", "needle", "fins", 1, .28},
	"republic":      {"disc", "orbs", "bubble", "mast", 3, .3},
	"marchleague":   {"disc", "crates", "bubble", "engines", 2, .3},
	"reconcorps":    {"gantry", "drums", "bubble", "mast", 3, .28},
	"rebels":        {"petal", "hoops", "bubble", "fins", 3, .28},
	"remnant":       {"barge", "hoops", "cab", "fins", 2, .29},
	"resistance":    {"twin", "crates", "cab", "engines", 4, .28},
	"irkein":        {"petal", "crystals", "needle", "ring", 5, .27},
	"eltha":         {"disc", "vault", "needle", "ring", 1, .29},
	"sn_league":     {"twin", "orbs", "slope", "mast", 2, .29},
	"sn_rebels":     {"gantry", "tanks", "slope", "fins", 2, .28},
	"sn_council":    {"wedge", "drums", "horned", "stacks", 4, .3},
	"automata":      {"train", "orbs", "eye", "engines", 3, .25},
	"bronzex":       {"barge", "drums", "horned", "stacks", 5, .28},
	"obsidianguild": {"wedge", "tanks", "eye", "engines", 3, .28},
	"spacecorp":     {"train", "tanks", "bubble", "mast", 2, .26},
	"yamin":         {"sled", "bales", "horned", "banner", 5, .28},
	"barbarians":    {"sled", "scrap", "horned", "stacks", 6, .3},
	"kdaux":         {"wedge", "crystals", "horned", "ring", 4, .28},
	"hellhost":      {"petal", "crystals", "horned", "fins", 7, .28},
	"hetebozan":     {"twin", "crystals", "needle", "fins", 6, .28},
	"fallenhet":     {"twin", "hoops", "horned", "ring", 3, .27},
	"pactguard":     {"petal", "crates", "slope", "engines", 3, .29},
	"exilefleet":    {"disc", "hoops", "needle", "engines", 3, .29},
	"cw_vampires":   {"wedge", "casks", "bubble", "fins", 3, .27},
	"cw_panasia":    {"barge", "sling", "bubble", "ring", 2, .28},
	"cw_allies":     {"barge", "hoops", "slope", "mast", 3, .28},
	"cw_soviets":    {"barge", "tanks", "cab", "stacks", 2, .29},
	// kingdoms and peoples of the old age
	"fva_valentine":    {"wain", "canvas", "lantern", "banner", 1, .27},
	"fhb_romulia":      {"galley", "canvas", "ram", "banner", 1, .27},
	"fwc_transylvania": {"coach", "chests", "lantern", "none", 3, .26},
	"fwc_atlantica":    {"galley", "chests", "prow", "sail", 4, .27},
	"fhb_seonhwan":     {"coach", "pagoda", "dragon", "banner", 2, .28},
	"fhb_silien":       {"leaf", "crystals", "lantern", "none", 5, .27},
	"fwc_aurelian":     {"leaf", "bower", "prow", "banner", 1, .28},
	"fva_nightwood":    {"leaf", "casks", "prow", "sail", 4, .26},
	"fhb_orius":        {"wain", "steps", "beast", "tusks", 3, .29},
	"fhb_halfmen":      {"cart", "casks", "ram", "flue", 5, .29},
	"fwc_veinguard":    {"gantry", "ore", "ram", "flue", 5, 0.29},
	"fhb_giants":       {"skids", "hides", "beast", "tusks", 4, .29},
	"fva_tribes":       {"skids", "scrap", "totem", "banner", 6, 0.29},
	"fhb_horned":       {"coach", "casks", "totem", "banner", 4, 0.27},
	"fhb_wasteland":    {"cart", "scrap", "totem", "tusks", 6, .29},
	"fwc_cavern":       {"cart", "hides", "skull", "none", 4, .28},
	"fwc_talons":       {"skids", "canvas", "beast", "banner", 1, .28},
	"fhb_sect":         {"bonewain", "coffins", "skull", "none", 3, .28},
	"fva_warlords":     {"bonewain", "chests", "skull", "banner", 4, .29},
	"fwc_north":        {"skids", "coffins", "skull", "sail", 3, .27},
	"fhb_cults":        {"wain", "coffins", "skull", "banner", 2, .27},
	"fhb_deep":         {"galley", "urns", "skull", "none", 5, .28},
	"fwc_iron":         {"wedge", "coffins", "skull", "flue", 3, 0.3},
	// living carriers
	"kabilareap": {hull: "bladder"}, "kabilavanguard": {hull: "beetle"}, "kabilafleet": {hull: "ray"},
	"blightform": {hull: "grub"}, "fva_infernal": {hull: "fiend"}, "kakaruku": {hull: "saurian"},
	"amberhivers": {"wain", "canvas", "dragon", "sail", 1, .27},
}

type trader struct {
	m                 *Mesh
	c                 *SFCtx
	u                 publicUniform
	glow, metal, wood RGB
	l                 tradeLook
	deck              float64 // height the cargo stands on
	x0, x1            float64 // cargo bay
}

// publicHoverTrader draws a faction's land trader facing +X, about 1.25 long, in its palette.
func publicHoverTrader(m *Mesh, c *SFCtx, p publicArtProfile, u publicUniform, fantasy bool) {
	l := tradeLook{"barge", "crates", "cab", "fins", 2, .28}
	if c.F != nil {
		if q, ok := tradeLooks[c.F.Key]; ok {
			l = q
		} else if fantasy {
			l = tradeLook{"wain", "canvas", "lantern", "none", 1, .27}
		}
	}
	t := &trader{m: m, c: c, u: u, glow: c.Glow, metal: c.Metal.Mix(hexc(0x707c84), .5), wood: hexc(0x7a5634).Mix(u.cloth, .18), l: l, deck: .3, x0: -.55, x1: .2}
	if l.w == 0 {
		t.living()
		return
	}
	t.hull()
	t.cargo()
	t.nose()
	t.tail()
}

// field: the lift field, a glowing patch on the ground and strips along the lower edge; nothing under
// the hull is round or dark, so it never reads as wheels.
func (t *trader) field(x0, x1, w float64, skirt RGB) {
	const zb, zt = .035, .15
	oct := func(g, z float64) []V3 {
		a, b, h := x0+g, x1-g, w-g
		c := math.Min(.09, h*.6)
		return []V3{v3(a+c, -h, z), v3(b-c, -h, z), v3(b, -h+c, z), v3(b, h-c, z), v3(b-c, h, z), v3(a+c, h, z), v3(a, h-c, z), v3(a, -h+c, z)}
	}
	t.m.Glow(t.glow.Mix(hexc(0xffffff), .15), oct(-.05, .004)...)
	lo, hi := oct(.03, zb), oct(0, zt)
	for i := range lo {
		k := (i + 1) % len(lo)
		t.m.Face(skirt, lo[i], lo[k], hi[k], hi[i])
	}
	t.m.Face(skirt.Scale(1.1), hi...)
	for _, s := range []float64{-1, 1} {
		y := (w - .02) * s
		t.m.Glow(t.glow, v3(x0+.1, y, zb+.012), v3(x1-.1, y, zb+.012), v3(x1-.1, y+.006*s, zb+.05), v3(x0+.1, y+.006*s, zb+.05))
	}
}

func (t *trader) hull() {
	m, u, w := t.m, t.u, t.l.w
	bx := func(x0, x1, y, hw, z0, z1 float64, c RGB) { m.Box(x0, y-hw, z0, x1, y+hw, z1, c, c.Scale(1.1)) }
	switch t.l.hull {
	case "barge": // a flat box barge with stake sides
		t.field(-.6, .6, w, u.trim)
		m.Loft([]float64{-.62, -.5, .4, .62}, [][][2]float64{secOct(w*1.7, .18, .16, .05), secOct(w*2, .22, .16, .06), secOct(w*2, .22, .16, .06), secOct(w*1.4, .14, .17, .04)}, u.cloth, true)
		for _, s := range []float64{-1, 1} {
			bx(-.58, .2, w*.95*s, .015, .27, .37, u.trim)
		}
	case "twin": // a catamaran: two long floats joined by a slim deck
		for _, s := range []float64{-1, 1} {
			fl := func(q [][2]float64) [][2]float64 {
				for k := range q {
					q[k][0] += .8 * w * s
				}
				return q
			}
			m.Loft([]float64{-.6, -.45, .3, .66}, [][][2]float64{fl(secOct(.1, .12, .1, .03)), fl(secOct(.17, .19, .1, .04)), fl(secOct(.17, .19, .1, .04)), fl(secOct(.03, .05, .14, .01))}, u.cloth, true)
			m.Glow(t.glow, v3(-.5, (.8*w-.05)*s, .1), v3(.4, (.8*w-.05)*s, .1), v3(.4, (.8*w+.05)*s, .1), v3(-.5, (.8*w+.05)*s, .1))
			m.Glow(t.glow.Mix(hexc(0xffffff), .15), v3(-.6, (.8*w-.1)*s, .004), v3(.6, (.8*w-.1)*s, .004), v3(.6, (.8*w+.1)*s, .004), v3(-.6, (.8*w+.1)*s, .004))
		}
		for _, x := range []float64{-.44, -.12, .22} {
			bx(x, x+.1, 0, w*.8, .2, .27, t.metal)
		}
		bx(-.56, .34, 0, w*.5, .24, .3, u.shell)
	case "petal": // a smooth almond hull with a rolled rim
		t.field(-.52, .5, w*.75, u.dark.Mix(u.trim, .4))
		m.Loft([]float64{-.62, -.5, -.2, .15, .45, .68}, [][][2]float64{secEll(.05, .05, .22, 12), secEll(w*1.4, .15, .22, 12), secEll(w*2, .2, .22, 12), secEll(w*1.95, .2, .22, 12), secEll(w*1.2, .14, .22, 12), secEll(.03, .03, .24, 12)}, u.shell, true)
		m.Loft([]float64{-.56, -.3, .1, .5}, [][][2]float64{secEll(w*.7, .06, .3, 10), secEll(w*1.6, .07, .31, 10), secEll(w*1.55, .07, .31, 10), secEll(w*.6, .05, .3, 10)}, u.cloth, true)
	case "wedge": // sloped armour, low nose and high stern
		t.field(-.58, .58, w*.95, u.dark.Mix(u.trim, .5))
		m.Extrude(sideFrame(), [][2]float64{{-.62, .13}, {.66, .13}, {.66, .17}, {.26, .3}, {-.52, .34}, {-.64, .26}}, -w*.78, w*.78, .015, u.cloth, u.cloth.Scale(.9))
		for _, s := range []float64{-1, 1} {
			m.Face(u.shell, v3(-.6, w*1.05*s, .14), v3(.5, w*1.05*s, .14), v3(.24, w*.74*s, .33), v3(-.5, w*.74*s, .37))
			m.Face(u.shell, v3(-.5, w*.74*s, .37), v3(.24, w*.74*s, .33), v3(.5, w*1.05*s, .14), v3(-.6, w*1.05*s, .14))
		}
	case "train": // two linked wagons
		for i, x := range []float64{-.34, .3} {
			l := .28
			if i == 1 {
				l = .3
			}
			for _, s := range []float64{-1, 1} { // four short lift pads
				bx(x-l*.8, x+l*.8, w*.72*s, .06, .05, .14, t.metal)
				m.Glow(t.glow, v3(x-l*.7, w*.72*s-.05, .045), v3(x+l*.7, w*.72*s-.05, .045), v3(x+l*.7, w*.72*s+.05, .045), v3(x-l*.7, w*.72*s+.05, .045))
			}
			m.Glow(t.glow.Mix(hexc(0xffffff), .15), v3(x-l, -w, .004), v3(x+l, -w, .004), v3(x+l, w, .004), v3(x-l, w, .004))
			m.Loft([]float64{x - l, x - l*.8, x + l*.8, x + l}, [][][2]float64{secOct(w*1.6, .1, .14, .03), secOct(w*2, .15, .14, .04), secOct(w*2, .15, .14, .04), secOct(w*1.6, .1, .14, .03)}, u.cloth, true)
		}
		m.Rod(v3(-.1, 0, .2), v3(.04, 0, .2), .05, .05, 8, t.metal)
		t.x0, t.x1 = -.6, -.08
	case "gantry": // an open frame with bright beams over the bay
		t.field(-.58, .6, w*.8, u.trim)
		bx(-.6, .62, 0, w*.55, .15, .24, u.cloth)
		for _, s := range []float64{-1, 1} {
			for _, x := range []float64{-.54, -.18, .16} {
				bx(x-.025, x+.025, w*.95*s, .025, .1, .6, u.shell)
			}
			bx(-.58, .2, w*.95*s, .03, .58, .63, u.shell)
			bx(-.58, .2, w*.95*s, .03, .12, .17, u.shell)
		}
		for _, x := range []float64{-.54, -.18, .16} {
			bx(x-.025, x+.025, 0, w*.95, .59, .63, u.trim)
		}
		t.deck = .24
	case "disc": // an oval lens with a bright rim
		m.Glow(t.glow.Mix(hexc(0xffffff), .15), ring2(0, 0, .5, w*.95, .004, 18)...)
		for i, q := range [][4]float64{{.5, .06, .8, .12}, {.8, .12, 1, .2}, {1, .2, .98, .24}, {.98, .24, .6, .31}} {
			a, b := ring2(0, 0, .62*q[0], w*1.12*q[0], q[1], 24), ring2(0, 0, .62*q[2], w*1.12*q[2], q[3], 24)
			for k := range a {
				j := (k + 1) % len(a)
				c := []RGB{u.dark, u.cloth, u.trim, u.shell}[i]
				m.Face(c, a[k], a[j], b[j], b[k])
			}
		}
		m.Face(u.shell.Scale(1.06), ring2(0, 0, .372, w*.672, .31, 24)...)
		for i := 0; i < 10; i++ {
			a := 2 * math.Pi * float64(i) / 10
			m.GlowDot(t.glow, v3(.6*math.Cos(a), w*1.09*math.Sin(a), .17), .022)
		}
		t.deck, t.x0, t.x1 = .31, -.42, .16
	case "sled": // two upswept runners under a rack
		t.field(-.54, .5, w*.7, u.trim)
		for _, s := range []float64{-1, 1} {
			p := saCurve(v3(-.62, w*.9*s, .2), v3(.2, 0, -.2), v3(.66, w*.8*s, .34), v3(.3, 0, .5), 9)
			rvTubeR(m, p, func(q float64) float64 { return .04 - .015*q }, 6, t.metal, true)
		}
		bx(-.6, .42, 0, w*.85, .2, .27, u.cloth)
		for i := 0; i < 5; i++ {
			bx(-.56+.22*float64(i), -.5+.22*float64(i), 0, w*1.02, .25, .29, u.shell)
		}
		t.deck = .29
	// ---- old age
	case "wain", "coach": // a plank wagon body with painted rails; the coach stands taller and narrower
		m.SetMat(MatPlank)
		t.field(-.56, .54, w*.9, u.trim.Mix(t.wood, .45))
		z := .3
		if t.l.hull == "coach" {
			z = .36
		}
		m.Loft([]float64{-.58, -.54, .44, .5}, [][][2]float64{secTrap(w*1.6, w*2.1, .16, z), secTrap(w*1.7, w*2.2, .15, z), secTrap(w*1.7, w*2.2, .15, z), secTrap(w*1.5, w*2, .17, z)}, t.wood, true)
		for _, s := range []float64{-1, 1} {
			bx(-.58, .46, w*1.08*s, .02, z-.02, z+.05, u.trim)
			for i := 0; i < 5; i++ {
				bx(-.52+.22*float64(i), -.49+.22*float64(i), w*1.06*s, .025, .18, z+.03, t.wood.Scale(.7))
			}
		}
		t.deck = z
	case "galley": // a clinker boat with a keel line
		m.SetMat(MatPlank)
		t.field(-.46, .42, w*.6, u.trim.Mix(t.wood, .4))
		for i := 0; i < 3; i++ {
			f := float64(i)
			ww := w * (1.35 + .38*f)
			z := .13 + .075*f
			m.Loft([]float64{-.6 - .015*f, -.4, .25, .5, .68 + .02*f}, [][][2]float64{secTrap(ww*.6, ww*.75, z+.05, z+.13), secTrap(ww*.9, ww, z, z+.085), secTrap(ww*.9, ww, z, z+.085), secTrap(ww*.5, ww*.6, z+.03, z+.12), secTrap(.02, .03, z+.1, z+.19)}, t.wood.Scale(.85+.12*f), true)
		}
		for _, s := range []float64{-1, 1} {
			for i := 0; i < 4; i++ {
				m.Ellipsoid(v3(-.4+.2*float64(i), w*1.0*s, .3), v3(-.4+.2*float64(i), w*1.05*s, .3), .07, 10, ternRGB(i%2 == 0, u.trim, u.shell))
			}
		}
		t.deck = .34
	case "leaf": // one great curled leaf with a rib
		t.field(-.4, .36, w*.5, u.trim)
		at := func(q, a float64) V3 {
			x := -.62 + 1.3*q
			r := w * 1.15 * math.Pow(math.Sin(math.Pi*math.Min(.98, .05+q*.93)), .75)
			return v3(x, r*a, .17+.2*a*a+.32*math.Pow(math.Abs(2*q-1), 4))
		}
		for i := 0; i < 14; i++ {
			for k := 0; k < 8; k++ {
				q0, q1, a0, a1 := float64(i)/14, float64(i+1)/14, float64(k)/4-1, float64(k+1)/4-1
				c := u.cloth.Mix(u.shell, .25*float64((i+k)%2))
				if k == 0 || k == 7 {
					c = u.trim
				}
				m.Face(c, at(q0, a0), at(q1, a0), at(q1, a1), at(q0, a1))
				m.Face(c.Scale(.75), at(q0, a1), at(q1, a1), at(q1, a0), at(q0, a0))
			}
		}
		rvTubeR(m, saCurve(at(.02, 0), v3(.4, 0, -.2), at(.98, 0), v3(.4, 0, .4), 9), func(q float64) float64 { return .03 }, 6, u.trim, true)
		t.deck = .22
	case "cart": // squat, stone-block and iron-band freight cart
		t.field(-.56, .54, w*.96, t.metal)
		m.SetMat(MatMetal)
		for i := 0; i < 2; i++ {
			for k := 0; k < 5; k++ {
				o := .11 * float64(i)
				bx(-.57+.22*float64(k)+o*.4, -.37+.22*float64(k)+o*.4, 0, w*(1-.05*float64(i)), .15+.09*float64(i), .235+.09*float64(i), u.shell.Mix(hexc(0x77736c), .4).Scale(.9+.08*float64((i+k)%3)))
			}
		}
		for _, x := range []float64{-.46, -.05, .36} {
			bx(x, x+.05, 0, w*1.05, .13, .345, t.metal.Scale(.7))
		}
		t.deck = .33
	case "skids": // log runners with rawhide lashings
		m.SetMat(MatPlank)
		t.field(-.5, .46, w*.6, u.trim.Mix(t.wood, .5))
		for i := -1; i <= 1; i += 2 {
			s := float64(i)
			p := saCurve(v3(-.62, w*.8*s, .16), v3(.4, 0, 0), v3(.62, w*.72*s, .42), v3(.2, 0, .7), 9)
			rvTubeR(m, p, func(q float64) float64 { return .055 - .02*q }, 7, t.wood, true)
		}
		for i := 0; i < 7; i++ {
			x := -.54 + .145*float64(i)
			m.Rod(v3(x, -w*1.05, .24), v3(x+.01, w*1.05, .24), .04, .036, 7, t.wood.Scale(.8+.1*float64(i%3)))
		}
		t.deck = .27
	case "bonewain": // a wagon of ribs and spine
		bone := hexc(0xcfc3a4)
		m.SetMat(MatPlank)
		t.field(-.54, .5, w*.75, u.trim)
		bx(-.56, .46, 0, w*.7, .16, .25, t.wood.Scale(.6))
		m.SetMat(MatSkin)
		for i := 0; i < 8; i++ {
			m.Ellipsoid(v3(-.6+.155*float64(i), 0, .24), v3(-.53+.155*float64(i), 0, .24), .065, 7, bone.Scale(.86))
		}
		for i := 0; i < 6; i++ {
			for _, s := range []float64{-1, 1} {
				x := -.5 + .16*float64(i)
				rvTubeR(m, saCurve(v3(x, .05*s, .22), v3(0, w*2*s, -.1), v3(x-.04, w*.75*s, .62), v3(-.05, -w*.9*s, .25), 7), func(q float64) float64 { return .032 * (1 - .7*q) }, 5, bone, true)
			}
		}
		t.deck = .27
	}
	m.SetMat(MatMetal)
}

// sideFrame: extrusion frame whose profile lies in X/Z and whose depth runs along Y.
func sideFrame() Frame { return Frame{O: v3(0, 0, 0), X: v3(1, 0, 0), Y: v3(0, 1, 0), Z: v3(0, 0, 1)} }

func ring2(cx, cy, rx, ry, z float64, n int) []V3 {
	var o []V3
	for i := 0; i < n; i++ {
		a := 2 * math.Pi * float64(i) / float64(n)
		o = append(o, v3(cx+rx*math.Cos(a), cy+ry*math.Sin(a), z))
	}
	return o
}

func secTrap(w0, w1, z0, z1 float64) [][2]float64 {
	return [][2]float64{{-w0 / 2, z0}, {w0 / 2, z0}, {w1 / 2, z1}, {-w1 / 2, z1}}
}

func (t *trader) cargo() {
	m, u, w, d, n := t.m, t.u, t.l.w, t.deck, t.l.n
	L := t.x1 - t.x0
	st := L / float64(max(1, n))
	alt := func(i int) RGB { return ternRGB(i%2 == 0, u.shell, u.shell.Mix(u.trim, .35)) }
	switch t.l.cargo {
	case "crates": // containers with ribs and a painted band
		for i := 0; i < n; i++ {
			x := t.x0 + st*float64(i)
			h := .24 + .05*float64((i+n)%2)
			m.Box(x+.012, -w*.8, d, x+st-.012, w*.8, d+h, alt(i), alt(i).Scale(1.1))
			for k := 1; k < 4; k++ {
				q := x + st*float64(k)/4
				m.Box(q-.008, -w*.83, d, q+.008, w*.83, d+h+.012, alt(i).Scale(.78), alt(i).Scale(.85))
			}
			m.Box(x+.02, -w*.84, d+h*.42, x+st-.02, w*.84, d+h*.6, u.trim, u.trim)
		}
	case "tanks": // lying pressure tanks
		k := n
		r := w * .85 / float64(min(2, k))
		for i := 0; i < k; i++ {
			y, z := 0., d+r
			if k > 1 {
				y = (float64(i%2)*2 - 1) * r
				if k == 3 && i == 2 {
					y, z = 0, d+r*2.7
				}
			}
			rr := math.Min(r, .2)
			m.Loft([]float64{t.x0, t.x0 + .07, t.x1 - .07, t.x1}, [][][2]float64{offSec(rr*.9, y, z), offSec(rr*2, y, z), offSec(rr*2, y, z), offSec(rr*.9, y, z)}, alt(i), true)
			for _, q := range []float64{.2, .5, .8} {
				m.Torus(v3(t.x0+L*q, y, z), v3(1, 0, 0), rr*1.02, .014, 14, 4, u.trim)
			}
		}
	case "orbs": // glowing spheres in cradles
		r := math.Min(.2, st*.5)
		for i := 0; i < n; i++ {
			x := t.x0 + st*(float64(i)+.5)
			m.Sphere(x, 0, d+r*.95, r, 14, alt(i).Mix(t.glow, .25))
			m.Torus(v3(x, 0, d+r*.95), v3(0, .5, 1), r*1.08, .02, 18, 5, u.trim)
			m.GlowDot(t.glow, v3(x, 0, d+r*1.95), .035)
		}
	case "hoops": // cloth stretched over hoops
		m.SetMat(MatCloth)
		k := n * 2
		for i := 0; i < k; i++ {
			x0, x1 := t.x0+L*float64(i)/float64(k), t.x0+L*float64(i+1)/float64(k)
			arch(m, x0, x1, w*.86, d, .3, 8, ternRGB(i%2 == 0, u.shell, u.trim.Mix(u.shell, .35)))
		}
		m.SetMat(MatMetal)
	case "sling": // one or two big containers hanging in the frame
		for i := 0; i < n; i++ {
			x := t.x0 + st*(float64(i)+.5)
			c := []RGB{u.trim, u.cloth.Mix(hexc(0xc8782c), .5)}[i%2]
			m.Box(x-st*.42, -w*.62, d+.05, x+st*.42, w*.62, d+.29, c, c.Scale(1.1))
			m.Box(x-.03, -w*.64, d+.04, x+.03, w*.64, d+.3, u.dark, u.dark)
			if t.l.hull != "gantry" {
				for _, s := range []float64{-1, 1} {
					m.Rod(v3(x, w*.9*s, d-.05), v3(x, 0, d+.4), .018, .018, 5, t.metal)
				}
			}
			m.Rod(v3(x, 0, d+.29), v3(x, 0, d+.38), .02, .02, 6, t.metal)
		}
	case "drums": // standing cylinders, two abreast
		r := math.Min(st*.46, w*.42)
		for i := 0; i < n; i++ {
			for _, s := range []float64{-1, 1} {
				x := t.x0 + st*(float64(i)+.5)
				m.Cylinder(x, w*.42*s, d, .24, r, 12, alt(i))
				m.Cylinder(x, w*.42*s, d+.07, .03, r*1.07, 12, u.trim)
				m.Cylinder(x, w*.42*s, d+.24, .02, r*.7, 10, u.dark)
			}
		}
	case "vault": // ribbed armoured cupolas
		r := math.Min(st*.52, w*.86)
		for i := 0; i < n; i++ {
			x := t.x0 + st*(float64(i)+.5)
			m.Cylinder(x, 0, d, .06, r, 16, u.trim)
			m.Dome(x, 0, d+.06, r*.94, .23, 16, u.shell)
			for k := 0; k < 4; k++ {
				a := math.Pi * float64(k) / 4
				p := []V3{}
				for q := 0; q <= 8; q++ {
					b := math.Pi * float64(q) / 8
					p = append(p, v3(x+r*.96*math.Cos(b)*math.Cos(a), r*.96*math.Cos(b)*math.Sin(a), d+.06+.24*math.Sin(b)))
				}
				rvTubeR(m, p, func(float64) float64 { return .014 }, 5, u.trim, false)
			}
			m.GlowDot(t.glow, v3(x, 0, d+.31), .035)
		}
	case "crystals": // upright faceted crystals
		for i := 0; i < n; i++ {
			x := t.x0 + st*(float64(i)+.5)
			y := .3 * w * float64(i%2*2-1)
			h := .24 + .1*saHash(i*7+n)
			c := t.glow.Mix(u.shell, .4)
			m.Frustum(x, y, d, h*.75, .075, .085, 6, c)
			m.Cone(x, y, d+h*.75, .085, h*.45, 6, c.Mix(hexc(0xffffff), .2))
			m.Frustum(x, y, d-.01, .05, .11, .09, 6, u.trim)
		}
	case "bales", "hides": // soft bundles, tied
		m.SetMat(MatCloth)
		if t.l.cargo == "hides" {
			m.SetMat(MatFur)
		}
		for i := 0; i < n; i++ {
			for lv := 0; lv < 2; lv++ {
				if lv == 1 && i == n-1 {
					continue
				}
				x := t.x0 + st*(float64(i)+.5+.5*float64(lv))
				z := d + .085 + .15*float64(lv)
				hw := w * (.86 - .22*float64(lv))
				c := []RGB{u.shell, u.cloth, u.trim.Mix(u.shell, .5)}[(i+lv)%3]
				m.Rod(v3(x, -hw, z), v3(x+.01, hw, z), .1, .1, 9, c)
				for _, s := range []float64{-.5, .5} {
					m.Torus(v3(x, hw*s, z), v3(0, 1, 0), .103, .012, 10, 4, u.dark)
				}
			}
		}
	case "scrap": // a heap of odd salvage
		for i := 0; i < n*2; i++ {
			x := t.x0 + L*(.08+.84*saHash(i*3+n))
			y := w * 1.2 * (saHash(i*5+1) - .5)
			z := d + .16*saHash(i*7+2)
			a := .5 * (saHash(i*11) - .5)
			c := []RGB{u.shell, u.cloth, t.metal, u.trim}[i%4]
			m.OBox(v3(x, y, z+.06), v3(math.Cos(a*4), math.Sin(a*4), a), .07+.05*saHash(i), .06, .06, c, c.Scale(1.12))
		}
		m.Rod(v3(t.x0+.1, -w*.3, d+.1), v3(t.x1-.05, w*.2, d+.34), .03, .03, 7, t.metal)
	case "casks", "urns":
		m.SetMat(MatPlank)
		for i := 0; i < n; i++ {
			for k, s := range []float64{-1, 1} {
				x := t.x0 + st*(float64(i)+.5)
				r := math.Min(.105, st*.48)
				if t.l.cargo == "urns" {
					m.SetMat(MatPaint)
					m.Lathe(x, w*.45*s, d, .3, [][2]float64{{0, .06}, {.35, .11}, {.6, .1}, {.8, .05}, {1, .07}}, 10, []RGB{u.shell, u.trim, u.cloth}[(i+k)%3], true)
					continue
				}
				m.Lathe(x, w*.45*s, d, .25, [][2]float64{{0, r * .8}, {.3, r}, {.7, r}, {1, r * .8}}, 10, t.wood.Scale(1.15), true)
				m.Cylinder(x, w*.45*s, d+.05, .025, r*1.03, 10, t.metal)
				m.Cylinder(x, w*.45*s, d+.175, .025, r*1.03, 10, t.metal)
			}
		}
	case "canvas": // the classic tilt, high at both ends
		m.SetMat(MatCloth)
		const K = 7
		for i := 0; i < K; i++ {
			x0, x1 := t.x0+(L+.12)*float64(i)/K, t.x0+(L+.12)*float64(i+1)/K
			g := func(q int) float64 { return .27 + .07*math.Pow(math.Abs(2*float64(q)/K-1), 2) }
			arch2(m, x0, x1, w*1.0, d, g(i), g(i+1), 9, ternRGB(i == 1 || i == K-2, u.trim, u.shell.Mix(hexc(0xe8dcc0), .45)))
		}
	case "pagoda": // two swept roofs on a lacquered cabin
		m.Box(t.x0+.05, -w*.7, d, t.x1, w*.7, d+.16, u.trim, u.trim)
		for i := 0; i < 5; i++ {
			x := t.x0 + .09 + (L-.12)*float64(i)/4
			m.Box(x-.012, -w*.74, d, x+.012, w*.74, d+.17, u.dark, u.dark)
		}
		m.CurvedHip(t.x0-.02, -w*.95, t.x1+.07, w*.95, d+.16, .13, .03, u.cloth)
		m.Box(t.x0+.2, -w*.35, d+.24, t.x1-.15, w*.35, d+.31, u.trim, u.trim)
		m.CurvedHip(t.x0+.13, -w*.6, t.x1-.08, w*.6, d+.3, .13, .02, u.cloth)
	case "bower": // a small tree arched over the deck
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			rvTubeR(m, saCurve(v3(-.3, w*.4*s, d), v3(0, .1*s, .4), v3(-.1, 0, d+.3), v3(.3, -.2*s, 0), 7), func(q float64) float64 { return .035 * (1 - .4*q) }, 6, t.wood, true)
		}
		m.SetMat(MatCloth)
		for i := 0; i < 9; i++ {
			a := 2.4 * float64(i)
			r := .2 * math.Sqrt(float64(i)/9)
			x, y := -.16+1.5*r*math.Cos(a), r*math.Sin(a)
			m.Ellipsoid(v3(x-.05, y, d+.3), v3(x+.05, y, d+.32), .1, 8, ternRGB(i%3 == 0, u.trim, u.cloth.Mix(hexc(0x5a8a4a), .35)))
		}
	case "steps": // a small stepped shrine of cut stone
		for i := 0; i < 3; i++ {
			f := float64(i)
			g := .1 * f
			m.Box(t.x0+g, -w*(.9-.24*f), d+.1*f, t.x1-g, w*(.9-.24*f), d+.1*(f+1), u.shell, u.shell.Scale(1.12))
			m.Box(t.x0+g-.01, -w*(.92-.24*f), d+.1*f+.07, t.x1-g+.01, w*(.92-.24*f), d+.1*(f+1)-.012, u.trim, u.trim)
		}
		m.GlowDot(t.glow, v3((t.x0+t.x1)/2, 0, d+.36), .06)
	case "ore":
		for i := 0; i < 11; i++ {
			x := t.x0 + L*(.1+.8*saHash(i*3))
			y := w * 1.3 * (saHash(i*5) - .5)
			c := u.shell.Mix(hexc(0x6a665e), .6)
			if i%3 == 0 {
				c = u.trim.Mix(hexc(0xe0b050), .5)
			}
			m.rock(x, y, d+.1*saHash(i*9), .1, .15, float64(i), 7, c, i)
		}
	case "chests":
		m.SetMat(MatPlank)
		for i := 0; i < n; i++ {
			x := t.x0 + st*(float64(i)+.5)
			h := .15 + .05*float64(i%2)
			m.Box(x-st*.42, -w*.66, d, x+st*.42, w*.66, d+h, t.wood.Scale(1.1), t.wood)
			arch(m, x-st*.42, x+st*.42, w*.66, d+h, .09, 6, u.cloth)
			m.Box(x-.02, -w*.7, d, x+.02, w*.7, d+h+.03, u.trim, u.trim)
		}
	case "coffins":
		m.SetMat(MatPlank)
		for i := 0; i < n; i++ {
			y := w * .62 * (float64(i) - float64(n-1)/2)
			z := d + .02
			if n == 3 && i == 1 {
				z += .15
			}
			hw := w * .3
			if n == 3 && i == 1 {
				y = 0
			}
			for lv, c := range []RGB{t.wood.Scale(.7), u.cloth} {
				zz := z + .1*float64(lv)
				pts := [][2]float64{{t.x0 + .02, -.6}, {t.x1 - .18, -1}, {t.x1, -.55}, {t.x1, .55}, {t.x1 - .18, 1}, {t.x0 + .02, .6}}
				var lo, hi []V3
				g := 1 - .12*float64(lv)
				for _, p := range pts {
					lo = append(lo, v3(p[0], y+p[1]*hw*g, zz))
					hi = append(hi, v3(p[0], y+p[1]*hw*g*.9, zz+.1-.04*float64(lv)))
				}
				for k := range lo {
					j := (k + 1) % len(lo)
					m.Face(c, lo[k], lo[j], hi[j], hi[k])
				}
				m.Face(c.Scale(1.12), hi...)
			}
			m.Box(t.x0+.1, y-.012, z+.16, t.x1-.08, y+.012, z+.17, u.trim, u.trim)
			m.Box(t.x1-.22, y-hw*.6, z+.16, t.x1-.19, y+hw*.6, z+.17, u.trim, u.trim)
		}
	}
	m.SetMat(MatMetal)
}

// offSec: an eight-sided ring round (y, z).
func offSec(d, y, z float64) [][2]float64 {
	var o [][2]float64
	for i := 0; i < 12; i++ {
		a := 2 * math.Pi * float64(i) / 12
		o = append(o, [2]float64{y + d/2*math.Cos(a), z + d/2*math.Sin(a)})
	}
	return o
}

// arch: a half-round roof between x0 and x1.
func arch(m *Mesh, x0, x1, hw, z, h float64, n int, c RGB) { arch2(m, x0, x1, hw, z, h, h, n, c) }

func arch2(m *Mesh, x0, x1, hw, z, h0, h1 float64, n int, c RGB) {
	at := func(x, h float64, k int) V3 {
		a := math.Pi * float64(k) / float64(n)
		return v3(x, hw*math.Cos(a), z+h*math.Pow(math.Sin(a), .8))
	}
	var e0, e1 []V3
	for k := 0; k < n; k++ {
		m.Face(c, at(x0, h0, k), at(x0, h0, k+1), at(x1, h1, k+1), at(x1, h1, k))
	}
	for k := 0; k <= n; k++ {
		e1 = append(e1, at(x1, h1, k))
		e0 = append(e0, at(x0, h0, n-k))
	}
	m.Face(c.Scale(.8), e1...)
	m.Face(c.Scale(.8), e0...)
}

func (t *trader) nose() {
	m, u, w := t.m, t.u, t.l.w
	win := t.glow.Mix(hexc(0xffffff), .3)
	bone := hexc(0xd6c9a8)
	switch t.l.nose {
	case "cab": // an upright box cab with a visor window
		m.Box(.26, -w*.72, .24, .5, w*.72, .52, u.shell, u.shell.Scale(1.12))
		m.Glow(win, v3(.503, -w*.6, .37), v3(.503, w*.6, .37), v3(.503, w*.6, .47), v3(.503, -w*.6, .47))
		m.Box(.24, -w*.78, .52, .56, w*.78, .55, u.trim, u.trim)
		for _, s := range []float64{-1, 1} {
			m.GlowDot(hexc(0xfff0c0), v3(.52, w*.55*s, .29), .025)
		}
	case "slope": // an angular armoured cab
		m.Extrude(sideFrame(), [][2]float64{{.2, .22}, {.62, .22}, {.6, .28}, {.4, .52}, {.22, .52}}, -w*.62, w*.62, .012, u.shell, u.shell)
		m.Glow(win, v3(.575, -w*.5, .32), v3(.575, w*.5, .32), v3(.47, w*.5, .45), v3(.47, -w*.5, .45))
		m.Box(.2, -w*.66, .5, .38, w*.66, .54, u.trim, u.trim)
	case "bubble": // a glass dome on a collar
		m.Cylinder(.38, 0, .22, .1, w*.62, 16, u.trim)
		m.Dome(.38, 0, .32, w*.56, .2, 14, win.Mix(u.shell, .25))
		m.Torus(v3(.38, 0, .33), v3(0, 0, 1), w*.58, .02, 18, 5, u.shell)
	case "needle": // a long canopy that runs out into a beak
		m.Loft([]float64{.12, .3, .5, .82}, [][][2]float64{secEll(w*.6, .1, .3, 10), secEll(w*1.0, .2, .32, 10), secEll(w*.7, .14, .31, 10), secEll(.015, .015, .26, 10)}, u.shell, true)
		m.Loft([]float64{.26, .36, .54}, [][][2]float64{secEll(w*.5, .1, .4, 8), secEll(w*.6, .12, .41, 8), secEll(w*.2, .04, .37, 8)}, win.Mix(u.dark, .3), true)
	case "horned": // a low brow between two curved horns
		m.Extrude(sideFrame(), [][2]float64{{.2, .2}, {.6, .2}, {.62, .3}, {.46, .46}, {.22, .46}}, -w*.6, w*.6, .012, u.shell, u.shell)
		for _, s := range []float64{-1, 1} {
			rvTubeR(m, saCurve(v3(.34, w*.55*s, .42), v3(0, .3*s, .1), v3(.66, w*.85*s, .66), v3(.3, -.1*s, .3), 8), func(q float64) float64 { return .05*(1-q) + .004 }, 7, bone.Mix(u.trim, .25), true)
			m.Glow(t.glow, v3(.6, w*.15*s, .33), v3(.6, w*.45*s, .33), v3(.55, w*.45*s, .39), v3(.55, w*.15*s, .37))
		}
	case "eye": // no crew: one great lens
		m.Box(.24, -w*.5, .22, .44, w*.5, .46, u.shell, u.shell.Scale(1.1))
		m.LatheAxis(v3(.44, 0, .34), v3(1, 0, 0), .12, [][2]float64{{0, .12}, {.5, .13}, {1, .09}}, 14, u.trim, true)
		m.GlowDot(t.glow, v3(.57, 0, .34), .085)
	case "lantern":
		m.SetMat(MatPlank)
		m.Box(.34, -w*.7, t.deck, .46, w*.7, t.deck+.05, t.wood, t.wood)
		for _, s := range []float64{-1, 1} {
			p := saCurve(v3(.46, w*.6*s, t.deck-.05), v3(.1, 0, .35), v3(.64, w*.6*s, t.deck+.26), v3(.2, 0, -.1), 6)
			rvTubeR(m, p, func(float64) float64 { return .016 }, 5, t.metal, false)
			m.GlowDot(t.glow.Mix(hexc(0xffe0a0), .5), v3(.65, w*.6*s, t.deck+.2), .045)
		}
	case "ram": // a bronze beak
		m.Loft([]float64{.42, .58, .76}, [][][2]float64{secOct(w*1.2, .2, .17, .04), secOct(w*.7, .14, .18, .03), secOct(.03, .03, .22, .005)}, u.trim, true)
		m.SetMat(MatPlank)
		m.Box(.28, -w*.7, t.deck, .4, w*.7, t.deck+.12, t.wood, u.shell)
	case "prow": // a tall curled prow
		m.SetMat(MatPlank)
		rvTubeR(m, saCurve(v3(.5, 0, .26), v3(.35, 0, .1), v3(.52, 0, .66), v3(-.35, 0, -.05), 12), func(q float64) float64 { return .045 - .025*q }, 7, u.trim, true)
		m.GlowDot(t.glow, v3(.58, 0, .56), .04)
	case "dragon", "beast", "skull", "totem": // carved or real heads on a neck
		col, r := u.trim, .085
		switch t.l.nose {
		case "skull":
			col = bone
		case "beast":
			col = u.cloth.Mix(hexc(0x6b5138), .4)
			m.SetMat(MatFur)
		case "totem":
			col = t.wood.Scale(1.1)
			m.SetMat(MatPlank)
		}
		h := v3(.62, 0, t.deck+.18)
		rvTubeR(m, saCurve(v3(.4, 0, t.deck-.06), v3(.2, 0, .1), h.Sub(v3(.05, 0, 0)), v3(.2, 0, .02), 6), func(q float64) float64 { return .075 - .02*q }, 8, col.Scale(.9), true)
		m.Ellipsoid(h.Sub(v3(.03, 0, 0)), h.Add(v3(.04, 0, 0)), r, 10, col)
		m.Ellipsoid(h.Add(v3(.06, 0, -.02)), h.Add(v3(.14, 0, -.035)), r*.62, 8, col.Scale(.94))
		for _, s := range []float64{-1, 1} {
			m.GlowDot(t.glow, h.Add(v3(.055, .06*s, .03)), .024)
			if t.l.nose == "skull" {
				continue
			}
			l := .16
			if t.l.nose == "totem" {
				l = .24
			}
			rvTubeR(m, saCurve(h.Add(v3(-.03, .05*s, .05)), v3(-.05, .12*s, .1), h.Add(v3(-.12, .13*s, l)), v3(-.15, -.05*s, .1), 6), func(q float64) float64 { return .028*(1-q) + .003 }, 6, bone, true)
		}
	}
	m.SetMat(MatMetal)
}

func (t *trader) tail() {
	m, u, w := t.m, t.u, t.l.w
	bone := hexc(0xd6c9a8)
	switch t.l.tail {
	case "fins":
		for _, s := range []float64{-1, 1} {
			publicFin(m, v3(-.62, w*.8*s, .3), v3(-.36, w*.8*s, .3), v3(-.68, w*1.0*s, .64), .025, u.trim)
			publicFin(m, v3(-.36, w*.8*s, .3), v3(-.62, w*.8*s, .3), v3(-.68, w*1.0*s, .64), .025, u.trim)
		}
	case "engines":
		for _, s := range []float64{-1, 1} {
			m.Engine(v3(-.46, w*.62*s, .25), v3(-.7, w*.62*s, .25), .085, t.metal, t.glow)
		}
	case "mast":
		m.Rod(v3(-.57, w*.5, .3), v3(-.57, w*.5, .68), .014, .01, 6, t.metal)
		m.LatheAxis(v3(-.57, w*.5, .62), v3(.6, 0, .6), .06, [][2]float64{{0, .02}, {.7, .09}, {1, .11}}, 12, u.trim, true)
		m.GlowDot(t.glow, v3(-.57, w*.5, .7), .025)
	case "stacks":
		for _, s := range []float64{-1, 1} {
			m.Cylinder(-.59, w*.5*s, .22, .42, .045, 10, t.metal.Scale(.8))
			m.Cylinder(-.59, w*.5*s, .58, .05, .056, 10, u.trim)
			m.Cylinder(-.59, w*.5*s, .625, .012, .034, 8, u.dark)
		}
	case "ring":
		m.Torus(v3(-.64, 0, .38), v3(1, 0, 0), w*.78, .045, 22, 7, u.trim)
		m.Torus(v3(-.62, 0, .38), v3(1, 0, 0), w*.62, .02, 20, 5, t.glow.Mix(u.shell, .15))
		m.GlowDot(t.glow, v3(-.64, 0, .38), .06)
	case "banner", "sail":
		m.SetMat(MatPlank)
		x, h := -.6, .72
		if t.l.tail == "sail" {
			x, h = -.02, .8
		}
		m.Rod(v3(x, 0, t.deck-.05), v3(x, 0, h), .018, .014, 6, t.wood)
		m.SetMat(MatCloth)
		if t.l.tail == "sail" {
			m.Rod(v3(x, -w*.9, h-.03), v3(x, w*.9, h-.03), .013, .013, 5, t.wood)
			const K = 6
			at := func(i, k int) V3 {
				a, b := float64(i)/K, float64(k)/4
				return v3(x+.09*math.Sin(math.Pi*b)*math.Sin(math.Pi*a*.9+.2), w*.85*(2*a-1), h-.03-.3*b)
			}
			for i := 0; i < K; i++ {
				for k := 0; k < 4; k++ {
					c := ternRGB(i%2 == 0, u.shell.Mix(hexc(0xe8dcc0), .4), u.trim)
					m.Face(c, at(i, k), at(i, k+1), at(i+1, k+1), at(i+1, k))
					m.Face(c.Scale(.85), at(i+1, k), at(i+1, k+1), at(i, k+1), at(i, k))
				}
			}
		} else {
			for i := 0; i < 4; i++ {
				f := float64(i)
				y := func(q float64) float64 { return .03 * math.Sin(q*1.7+1) }
				a := []V3{v3(x-.06*f, y(f), h-.02-.012*f), v3(x-.06*f, y(f), h-.2+.012*f), v3(x-.06*(f+1), y(f+1), h-.2+.012*(f+1)), v3(x-.06*(f+1), y(f+1), h-.02-.012*(f+1))}
				m.Face(u.trim, a...)
				m.Face(u.trim.Scale(.85), a[3], a[2], a[1], a[0])
			}
		}
	case "flue":
		m.Frustum(-.5, 0, .3, .1, .11, .08, 10, t.metal.Scale(.8))
		m.Cylinder(-.5, 0, .4, .26, .062, 10, t.metal)
		m.Cylinder(-.5, 0, .62, .05, .08, 10, u.trim)
		m.GlowDot(hexc(0xff9a40), v3(-.5, 0, .68), .035)
	case "tusks":
		for _, s := range []float64{-1, 1} {
			rvTubeR(m, saCurve(v3(-.54, w*.7*s, .24), v3(-.2, .2*s, .1), v3(-.56, w*.8*s, .68), v3(.2, -.1*s, .3), 8), func(q float64) float64 { return .045*(1-q) + .004 }, 7, bone, true)
		}
	}
	m.SetMat(MatMetal)
}

// living: carriers that are animals. They glide over the same lift field, legs drawn in.
func (t *trader) living() {
	m, u := t.m, t.u
	kind := kabilaKind(t.c.F)
	b := kabNew(m, t.c, kind)
	b.pc = u.trim
	lift := func(c RGB, rx, ry float64) {
		m.Glow(c, ring2(0, 0, rx, ry, .004, 18)...)
		m.Glow(c.Mix(hexc(0xffffff), .35), ring2(0, 0, rx*.6, ry*.6, .008, 14)...)
	}
	sp := func(x0, x1, z, arch float64) func(float64) V3 {
		return func(q float64) V3 { return v3(x0+(x1-x0)*q, 0, z+arch*math.Sin(math.Pi*q)) }
	}
	prof := func(k ...[2]float64) func(float64) float64 { return func(q float64) float64 { return kabKey(q, k...) } }
	switch t.l.hull {
	case "bladder": // 수확자: a gas-bag beast with cocoons slung along its flanks
		lift(b.amber.Mix(b.flesh, .25), .5, .24)
		w := prof([2]float64{0, .04}, [2]float64{.3, .21}, [2]float64{.65, .22}, [2]float64{.9, .13}, [2]float64{1, .05})
		s := sp(-.55, .5, .44, .05)
		b.torso(20, 16, 8, s, w, w)
		b.plates(6, 10, .15, .85, .2, .03, s, w, w)
		for _, sd := range []float64{-1, 1} {
			for i := 0; i < 3; i++ {
				o := v3(-.3+.25*float64(i), .24*sd, .22)
				b.sac(o, .11, .08, .12, 8, 10, b.amber.Mix(b.raw, .25), b.flesh, true)
				b.arm(saCurve(o.Add(v3(0, -.05*sd, .28)), v3(0, .15*sd, 0), o.Add(v3(0, .02*sd, -.1)), v3(0, 0, -.3), 5), .03, 5, b.shell, b.shell2)
			}
		}
		b.eyes(v3(.45, 0, .5), .09, .06, .03, 2)
		b.jaws(v3(.48, 0, .4), .05, .16, 4)
		b.trail(v3(-.45, 0, .36), .1, .08, .22, .025, 7, 6)
	case "beetle": // 선봉군: a broad beetle, its back open over a clutch of egg sacs
		lift(b.amber.Mix(b.flesh, .25), .52, .27)
		w := prof([2]float64{0, .1}, [2]float64{.35, .27}, [2]float64{.7, .25}, [2]float64{1, .1})
		h := prof([2]float64{0, .06}, [2]float64{.4, .15}, [2]float64{.75, .14}, [2]float64{1, .07})
		s := sp(-.55, .42, .22, .03)
		b.torso(18, 16, 8, s, w, h)
		b.plates(3, 12, .72, .95, .22, .03, s, w, h)
		for _, sd := range []float64{-1, 1} { // raised wing cases
			for i := 0; i < 5; i++ {
				for k := 0; k < 4; k++ {
					at := func(i, k int) V3 {
						q, a := float64(i)/5, float64(k)/4
						return v3(-.6+.75*q, (.13+.2*a)*sd*math.Sin(math.Pi*(.2+.7*q)), .4+.17*math.Sin(math.Pi*(.35*a+.2))-.1*a*a)
					}
					c := b.shell.Mix(b.shell2, .5*float64(k%2)).Scale(.9 + .16*saHash(i*7+k))
					if k == 0 {
						c = b.pc
					}
					m.Face(c, at(i, k), at(i+1, k), at(i+1, k+1), at(i, k+1))
					m.Face(c.Scale(.75), at(i, k+1), at(i+1, k+1), at(i+1, k), at(i, k))
				}
			}
			for i := 0; i < 3; i++ {
				o := v3(.2-.22*float64(i), .22*sd, .2)
				b.horn(saCurve(o, v3(0, .15*sd, .05), o.Add(v3(-.12, .08*sd, -.12)), v3(-.15, -.05*sd, -.05), 5), .03, 5, b.shell)
			}
		}
		for i := 0; i < 5; i++ {
			b.sac(v3(-.45+.14*float64(i), .07*float64(i%2*2-1), .42+.03*float64(i%2)), .085, .085, .12, 7, 10, b.amber, b.flesh, i%2 == 0)
		}
		b.horn(saCurve(v3(.4, 0, .28), v3(.1, 0, .05), v3(.68, 0, .5), v3(.05, 0, .25), 7), .06, 7, b.bone)
		b.jaws(v3(.44, 0, .2), .07, .16, 4)
		b.eyes(v3(.4, 0, .29), .09, .06, .03, 2)
	case "ray": // 본 함대: a ray with a ribbed hold on its back
		lift(b.ember.Mix(b.flesh, .3), .46, .22)
		w := prof([2]float64{0, .05}, [2]float64{.45, .17}, [2]float64{.8, .14}, [2]float64{1, .06})
		s := sp(-.5, .48, .22, .02)
		b.torso(18, 14, 8, s, w, prof([2]float64{0, .04}, [2]float64{.5, .13}, [2]float64{1, .06}))
		for _, sd := range []float64{-1, 1} {
			b.membrane(v3(.22, .1*sd, .22), []V3{v3(.1, .22*sd, -.02), v3(-.25, .25*sd, -.04), v3(-.55, .18*sd, -.05), v3(-.62, .02*sd, -.03)}, sd, .08*math.Sin(b.ph), .025, 6)
			for i := 0; i < 5; i++ {
				x := -.4 + .15*float64(i)
				b.horn(saCurve(v3(x, .13*sd, .26), v3(0, .12*sd, .2), v3(x-.02, .01*sd, .62), v3(0, -.2*sd, .04), 7), .032, 6, b.bone)
			}
			b.horn(saCurve(v3(.4, .06*sd, .24), v3(.15, .1*sd, 0), v3(.68, .03*sd, .2), v3(.1, -.1*sd, 0), 6), .03, 6, b.bone)
		}
		for i := 0; i < 3; i++ {
			b.sac(v3(-.34+.21*float64(i), 0, .43), .11, .11, .13, 9, 12, ternRGB(i%2 == 0, b.ember, b.amber), b.mauve, true)
		}
		b.horn(saCurve(v3(-.48, 0, .22), v3(-.15, 0, 0), v3(-.7, .04*math.Sin(b.ph), .3), v3(-.1, 0, .1), 6), .035, 5, b.shell)
		b.eyes(v3(.42, 0, .29), .07, .06, .028, 2)
	case "grub": // 돌연변이 군단: a swollen grub, lumps and mismatched growths, chained crates on top
		b.shell, b.shell2 = u.shell.Mix(hexc(0x6b5a35), .5), u.dark
		b.flesh, b.raw, b.mauve = hexc(0x8a7a48), hexc(0x9a8a3c), hexc(0x6f7a3a)
		b.amber = t.glow
		lift(t.glow.Mix(b.flesh, .25), .52, .25)
		w := prof([2]float64{0, .12}, [2]float64{.2, .24}, [2]float64{.4, .2}, [2]float64{.6, .26}, [2]float64{.8, .18}, [2]float64{1, .1})
		b.torso(24, 14, 6, sp(-.55, .5, .26, .03), w, prof([2]float64{0, .1}, [2]float64{.3, .2}, [2]float64{.45, .16}, [2]float64{.65, .21}, [2]float64{1, .1}))
		for i := 0; i < 9; i++ {
			a := .4 + 2.3*saHash(i*3)
			o := v3(-.42+.1*float64(i), .22*math.Cos(a), .27+.19*math.Sin(a))
			b.sac(o, .06+.04*saHash(i), .06, .06, 6, 8, ternRGB(i%3 == 0, b.amber, b.raw), b.mauve, i%3 == 0)
		}
		for i := 0; i < 2; i++ {
			x := -.3 + .32*float64(i)
			m.OBox(v3(x, .02, .53), v3(1, .15*float64(i*2-1), .06), .12, .13, .08, u.trim.Mix(hexc(0x70522e), .5), u.trim)
			m.Torus(v3(x, 0, .4), v3(1, 0, 0), .24, .016, 14, 4, t.metal)
		}
		b.jaws(v3(.48, 0, .28), .08, .17, 6)
		b.horn(saCurve(v3(-.1, .2, .4), v3(0, .1, .1), v3(-.2, .3, .68), v3(-.1, 0, .1), 5), .04, 6, b.bone)
	case "fiend": // 지옥 군단: a horned hell-hound of burden with a rack of cages
		b.shell, b.shell2 = hexc(0x4a2030), hexc(0x24121c)
		b.flesh, b.raw, b.mauve, b.amber = hexc(0x70283a), hexc(0x9a3040), hexc(0x4c2438), t.glow
		lift(t.glow, .5, .22)
		w := prof([2]float64{0, .08}, [2]float64{.3, .17}, [2]float64{.7, .2}, [2]float64{.88, .12}, [2]float64{1, .1})
		s := sp(-.5, .42, .26, .04)
		b.torso(18, 14, 7, s, w, w)
		b.plates(4, 10, .3, .8, .22, .03, s, w, w)
		hd := v3(.52, 0, .34)
		b.sac(hd, .14, .1, .1, 8, 12, b.flesh, b.shell2, false)
		b.jaws(hd.Add(v3(.1, 0, -.03)), .05, .15, 4)
		b.eyes(hd.Add(v3(.06, 0, .06)), .07, .04, .028, 2)
		for _, sd := range []float64{-1, 1} {
			b.horn(saCurve(hd.Add(v3(-.05, .06*sd, .07)), v3(-.2, .3*sd, .1), hd.Add(v3(.1, .22*sd, .34)), v3(.3, -.1*sd, .1), 9), .045, 7, b.bone)
			for i := 0; i < 2; i++ {
				o := v3(.2-.5*float64(i), .16*sd, .24)
				b.arm2([]V3{o, o.Add(v3(.1, .08*sd, -.06)), o.Add(v3(-.03, .1*sd, -.16))}, .045, b.flesh)
			}
			b.membrane(v3(.08, .1*sd, .44), []V3{v3(-.12, .2*sd, .2), v3(-.4, .22*sd, .1), v3(-.5, .1*sd, 0)}, sd, .1*math.Sin(b.ph), .025, 5)
		}
		for i := 0; i < 2; i++ { // cages of light
			x := -.32 + .27*float64(i)
			m.GlowDot(t.glow, v3(x, 0, .55), .08)
			for k := 0; k < 6; k++ {
				a := math.Pi * float64(k) / 3
				p := v3(x+.1*math.Cos(a), .1*math.Sin(a), .44)
				m.Rod(p, p.Add(v3(-.03*math.Cos(a), -.03*math.Sin(a), .22)), .013, .01, 5, u.trim)
			}
			m.Torus(v3(x, 0, .44), v3(0, 0, 1), .1, .02, 12, 5, u.trim)
			m.Cone(x, 0, .65, .075, .07, 8, u.trim)
		}
		b.horn(saCurve(v3(-.46, 0, .28), v3(-.2, 0, 0), v3(-.68, 0, .5), v3(.05, 0, .3), 7), .04, 6, b.shell)
	case "saurian": // 카카루쿠: a frilled saurian lying on a woven raft, panniers on both sides
		hide := u.cloth.Mix(hexc(0x9a7648), .45)
		b.shell, b.shell2, b.flesh, b.raw, b.mauve = hide.Scale(.8), hide.Scale(.55), hide, hide.Scale(1.1), hide.Scale(.7)
		m.SetMat(MatPlank)
		t.field(-.52, .44, .26, u.trim.Mix(t.wood, .4))
		for i := 0; i < 6; i++ {
			x := -.48 + .16*float64(i)
			m.Rod(v3(x, -.28, .17), v3(x, .28, .17), .032, .032, 6, t.wood.Scale(.85+.1*float64(i%2)))
		}
		m.SetMat(MatSkin)
		w := prof([2]float64{0, .03}, [2]float64{.25, .13}, [2]float64{.55, .17}, [2]float64{.8, .1}, [2]float64{1, .08})
		s := func(q float64) V3 { return v3(-.68+1.16*q, 0, .24+.12*math.Sin(math.Pi*q)+.16*q*q) }
		b.torso(20, 14, 9, s, w, w)
		b.plates(6, 8, .3, .8, .12, .02, s, w, w)
		hd := v3(.52, 0, .5)
		b.sac(hd, .13, .085, .08, 8, 12, b.flesh, b.shell, false)
		b.sac(hd.Add(v3(.11, 0, -.03)), .08, .055, .05, 7, 10, b.flesh, b.shell, false)
		for i := 0; i < 9; i++ { // frill
			a := math.Pi * (-.08 + 1.16*float64(i)/8)
			d := v3(-.05, math.Cos(a), math.Sin(a))
			b.horn([]V3{hd.Add(v3(-.1, 0, 0)).Add(d.Mul(.05)), hd.Add(v3(-.12, 0, 0)).Add(d.Mul(.13)), hd.Add(v3(-.16, 0, 0)).Add(d.Mul(.2))}, .05, 5, ternRGB(i%2 == 0, u.trim, b.flesh))
		}
		for _, sd := range []float64{-1, 1} {
			b.eyes(hd.Add(v3(.05, 0, .04)), .06, .01, .02, 1)
			b.horn(saCurve(hd.Add(v3(.02, .05*sd, .06)), v3(.05, .05*sd, .1), hd.Add(v3(.17, .06*sd, .2)), v3(.1, 0, .05), 5), .025, 5, b.bone)
			for i := 0; i < 2; i++ {
				o := v3(-.26+.3*float64(i), .21*sd, .33)
				m.OBox(o, v3(1, 0, 0), .12, .06, .1, u.shell.Mix(t.wood, .4), u.trim)
				m.OBox(o.Add(v3(0, 0, .1)), v3(1, 0, 0), .13, .068, .015, u.trim, u.trim)
			}
		}
	}
	m.SetMat(MatMetal)
}
