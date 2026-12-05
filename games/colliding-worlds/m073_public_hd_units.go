package main

import "math"

// publicHDSample lists the representative units that use the high-detail
// models while the sample is under review. Other units keep their current art.
var publicHDSample = map[string]bool{
	"irk_ruvobe":                 true,
	"irk_undying":                true,
	"irk_flamebird":              true,
	"enf_zasekus":                true,
	"enf_priest":                 true,
	"enf_nake":                   true,
	"het_phase_mite":             true,
	"het_divanum":                true,
	"kvg_kavilastrider":          true,
	"kvg_barbstrider":            true,
	"fhb_cults_modozof":          true,
	"fhb_cults_warrior":          true,
	"fhb_cults_sorcerer":         true,
	"kkr_recruit":                true,
	"kkr_tekina":                 true,
	"kkr_badola":                 true,
	"sofi_gi":                    true,
	"sofi_bruin":                 true,
	"sofi_teforu":                true,
	"fhb_romulia_swordsman":      true,
	"fhb_romulia_outrider":       true,
	"fhb_romulia_flame_magister": true,
	"fhb_romulia_winged_knight":  true,
	"fhb_orius_matebu":           true,
	"fhb_orius_tarafa":           true,
	"fhb_orius_engine":           true,
	"fhb_orius_ripper":           true,
	"fhb_orius_vaseve":           true,
	"fhb_seonhwan_peasant_spear": true,
	"fhb_seonhwan_peasant_horse": true,
	"fhb_seonhwan_grand_cannon":  true,
	"fhb_giants_mumezu":          true,
	"fhb_giants_snowstalker":     true,
	"fhb_giants_vogivud":         true,
	"fhb_silien_flamebird":       true,
	"fva_valentine_gryphon":      true,
	"fwc_talons_eagle":           true,
	"kdc_trooper":                true,
	"kdc_destroyer":              true,
	"kdc_fighter":                true,
	"kdc_cruiser":                true,
	"sn_bt_subu":                 true,
	"sn_bt_kazo":                 true,
	"sn_bt_pobugo":               true,
	"sn_bt_zatudov":              true,
	"resonancecit":               true,
}

type phStyle int

const (
	phSF phStyle = iota
	phTrooper
	phKnight
	phDark
	phRobe
	phMeso
	phHan
	phBarb
	phMir
	phUmar
	phRock
	phIron
)

var publicHDFactionStyle = map[string]phStyle{
	"irkein": phSF, "eltha": phSF, "hetebozan": phSF, "guard": phTrooper, "cw_allies": phTrooper,
	"fhb_cults": phDark, "fhb_romulia": phKnight, "fhb_orius": phMeso, "fhb_seonhwan": phHan,
	"fhb_giants": phBarb, "amberhivers": phMir, "sn_council": phUmar, "fhb_silien": phKnight, "fva_valentine": phKnight, "fwc_talons": phTrooper, "kabilavanguard": phSF,
}

func publicHDHumanoid(m *Mesh, c *SFCtx, u publicUniform, r Role, st phStyle, seated bool) {
	bulk := 1.0
	skin := uint32(0xd2a07c)
	switch st {
	case phBarb:
		bulk, skin = 1.32, 0xc89070
	case phMeso:
		skin = 0xa86c48
	case phHan:
		skin = 0xd8ac84
	case phMir:
		skin = 0xe0c0a8
	case phUmar:
		bulk, skin = 1.08, 0x8a8a86
	case phRock:
		bulk, skin = 1.5, 0x7a746a
	case phIron:
		bulk, skin = 1.42, 0x6a6058
	}
	if r == RHero || r == RLeader || r == RElite {
		bulk *= 1.06
	}
	p := publicHDPal(c, u, skin)
	g := phPose(c, r, bulk, seated)
	defer phMaterials(m, p)
	if r == RCaster || r == RHero {
		defer phRoleRegalia(m, c, &g, p, r)
	}
	caster := r == RCaster || r == RMedic || r == RDuelist && st == phRobe
	switch {
	case caster:
		robe := p.cloth
		if st == phDark {
			robe = hexc(0x2a1420).Mix(p.cloth, .3)
		}
		phBody(m, &g, p, robe, robe, robe, p.leather)
		phSkirt(m, &g, .03, .06, robe, p.trim, true)
		phBelt(m, &g, p.leather, p.trim)
		m.dtBegin(2, DtArmor)
		dtShell(m, g.torso, .7, .98, 0, 2*math.Pi, 3, 18, 0, .02, .3, p.cloth2, p.trim)
		phHelmet(m, &g, phHelmHood, robe.Scale(.9), p.trim, p.glow)
		glow := p.glow
		if st == phDark {
			glow = hexc(0xff3a2a)
		}
		phStaff(m, g.grip(0), g.grip(0).Add(v3(.02, 0, .42)), p.leather, p.trim, glow)
		return
	case st == phBarb:
		phBody(m, &g, p, p.skin, p.skin, p.leather, p.dark)
		phSkirt(m, &g, .3, .03, p.leather, p.cloth, false)
		phBelt(m, &g, p.leather.Scale(.8), hexc(0xc8b080))
		fur := hexc(0xddd5c4)
		m.dtBegin(2, DtOrganic)
		dtShell(m, g.torso, .8, 1, 0, 2*math.Pi, 3, 20, .01, .035, 0, fur, fur)
		for k := 0; k < 14; k++ {
			a := float64(k) / 14 * 2 * math.Pi
			pt := g.torso.P(.82, a, .03)
			m.Cone(pt.X, pt.Y, pt.Z-.06, .07, .022*bulk, 6, fur.Scale(.92+.08*dtHash(k, 1)))
		}
		for _, s := range []float64{-1, 1} {
			for k := 0; k < 5; k++ {
				pt := g.torso.P(.7-.05*math.Abs(float64(k-2)), DtFront+s*.25*float64(k), .02)
				dtBlobAt(m, pt, .011, .011, .016, 6, hexc(0xe8dcc0))
			}
		}
		for i := 0; i < 2; i++ {
			phBracer(m, &g, i, p.leather, hexc(0xb89a60))
			m.dtBegin(3, DtFacet)
			for k := 0; k < 3; k++ {
				pt := lerp3(g.sh[i], g.el[i], .3+.2*float64(k))
				m.Glow(hexc(0x7ad8ff), pt.Add(v3(.05*bulk, 0, .01)), pt.Add(v3(.05*bulk, 0, -.01)), pt.Add(v3(.04*bulk, .015, -.01)))
			}
		}
		phHelmet(m, &g, phHelmHorned, p.metal, p.trim, p.glow)
		// braided beard, fur boots, pouches and a bone necklace
		beard := hexc(0xb07a40)
		m.dtBegin(2, DtOrganic)
		for k := 0; k < 14; k++ {
			a := DtFront - 1.1 + 2.2*float64(k)/13
			b0 := g.head.Add(v3(g.headR*.75*math.Sin(a), g.headR*.75*math.Cos(a)*-1, -g.headR*.4))
			tip := b0.Add(v3(.02, 0, -.09-.03*dtHash(k, 2)))
			publicFin(m, b0, tip, b0.Add(v3(0, .015, -.01)), .006, beard.Scale(.85+.2*dtHash(k, 4)))
		}
		dtRodK(m, []V3{g.head.Add(v3(g.headR*.9, 0, -g.headR*.8)), g.head.Add(v3(g.headR*1.0, 0, -g.headR*1.8)), g.head.Add(v3(g.headR*.9, 0, -g.headR*2.6))}, [][2]float64{{0, .022}, {1, .006}}, 8, 8, beard)
		for i := 0; i < 2; i++ {
			m.dtBegin(2, DtOrganic)
			phSeg(m, g.ank[i].Add(v3(0, 0, .13)), g.ank[i].Add(v3(0, 0, .02)), .06*bulk, .064*bulk, .058*bulk, 1, fur.Scale(.9))
			for k := 0; k < 10; k++ {
				a := float64(k) / 10 * 2 * math.Pi
				q := g.ank[i].Add(v3(.06*bulk*math.Cos(a), .06*bulk*math.Sin(a), .14))
				m.Cone(q.X, q.Y, q.Z-.04, .05, .014, 5, fur.Scale(.85+.1*dtHash(k, i)))
			}
		}
		for k := 0; k < 3; k++ {
			pt := g.torso.P(.12, DtFront-.8+.8*float64(k), .04)
			m.dtBegin(2, DtArmor)
			m.BevelBox(Frame{pt, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .025, .03, .035, .01, p.leather.Scale(1.15), p.leather)
			m.Stud(pt.Add(v3(.026, 0, .01)), v3(1, 0, 0), .006, .005, hexc(0xc8b080))
		}
		for k := 0; k < 9; k++ {
			pt := g.torso.P(.74-.04*math.Abs(float64(k-4))/4*4, DtFront-1.0+.25*float64(k), .045)
			m.LatheAxis(pt, v3(.3, 0, -1), .04, [][2]float64{{0, .009}, {1, 0}}, 6, hexc(0xefe6d0), false)
		}
		if r == RHero || r == RLeader {
			phCape(m, &g, .2, fur.Scale(.85))
			phWarlord(m, c, &g, p, fur, bulk)
		}
		phAxe(m, g.grip(1), v3(.35, -.1, 1), .62*bulk, p.leather, p.metal)
		return
	}
	// armoured figures
	switch st {
	case phSF:
		phBody(m, &g, p, p.cloth2, p.cloth2, p.cloth2, p.armor)
		phCuirass(m, &g, p.armor, p.trim, .3, .95, .03)
		m.dtBegin(2, DtArmor)
		for k := 0; k < 3; k++ {
			dtShell(m, g.torso, .12+.065*float64(k), .17+.065*float64(k), DtFront-1.1, DtFront+1.1, 1, 8, .02, .015, .3, p.armor.Scale(.92), p.trim)
		}
		for i := 0; i < 2; i++ {
			phPauldron(m, &g, i, 2, .9, p.armor, p.trim)
			phBracer(m, &g, i, p.armor, p.trim)
			phGreave(m, &g, i, p.armor, p.trim)
		}
		phHelmet(m, &g, phHelmSF, p.armor, p.trim, p.glow)
		// back pack with light seams
		bp := g.torso.P(.75, DtBack, .03)
		m.BevelBox(Frame{bp.Add(v3(-.03, 0, 0)), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .035, .085, .08, .015, p.dark, p.armor)
		m.Glow(p.glow, bp.Add(v3(-.066, -.06, .05)), bp.Add(v3(-.066, .06, .05)), bp.Add(v3(-.066, .06, .035)), bp.Add(v3(-.066, -.06, .035)))
		m.dtBegin(3, DtArmor)
		dtShell(m, g.torso, .55, .6, DtFront-.9, DtFront+.9, 1, 8, .05, .004, 0, p.glow, p.glow)
		publicHDGlow(m, 40)
	case phTrooper:
		phBody(m, &g, p, p.cloth, p.cloth, p.cloth, p.dark)
		phCuirass(m, &g, p.armor, p.armor.Scale(.8), .3, .9, .028)
		phBelt(m, &g, p.leather, p.metal)
		for k := 0; k < 4; k++ {
			pt := g.torso.P(.26, DtFront-.9+.6*float64(k), .03)
			m.BevelBox(Frame{pt, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .018, .02, .026, .006, p.leather, p.leather.Scale(1.1))
		}
		for _, s := range []float64{-1, 1} {
			m.Rod(g.torso.P(.95, DtFront+.5*s, .03), g.torso.P(.3, DtFront-.6*s, .03), .009, .009, 5, p.leather)
		}
		bp := g.torso.P(.7, DtBack, .03)
		m.BevelBox(Frame{bp.Add(v3(-.04, 0, 0)), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .045, .08, .09, .02, p.cloth.Scale(.8), p.cloth.Scale(.9))
		m.Cylinder(bp.X-.04, bp.Y, bp.Z+.09, .03, .05, 12, p.cloth.Scale(.75))
		for i := 0; i < 2; i++ {
			phPauldron(m, &g, i, 1, .75, p.armor, p.armor.Scale(.8))
			m.dtBegin(2, DtArmor)
			dtBlobAt(m, g.knee[i].Add(v3(.03, 0, 0)), .03, .04, .04, 10, p.dark)
		}
		phHelmet(m, &g, phHelmModern, p.armor.Mix(p.cloth, .4), p.dark, p.glow)
	case phKnight, phDark:
		cloth := p.pc.Mix(p.cloth, .35)
		steel := p.metal
		if st == phDark {
			steel = hexc(0x2a2630).Mix(p.armor, .25)
			cloth = hexc(0x5a1418).Mix(p.cloth, .25)
		}
		phBody(m, &g, p, p.cloth2, steel, p.cloth2, steel)
		phCuirass(m, &g, steel, p.trim, .28, .95, .03)
		phSkirt(m, &g, .3, .04, cloth, p.trim, true)
		phBelt(m, &g, p.leather, p.trim)
		for i := 0; i < 2; i++ {
			phPauldron(m, &g, i, 3, .88, steel, p.trim)
			phBracer(m, &g, i, steel, p.trim)
			phGreave(m, &g, i, steel, p.trim)
		}
		phCape(m, &g, .14, cloth.Scale(.75))
		if st == phDark {
			phHelmet(m, &g, phHelmHorned, steel, p.trim, p.glow)
			e := g.head.Add(v3(g.headR*1.15, 0, .0))
			m.Glow(hexc(0xff3020), e.Add(v3(0, -.03, .005)), e.Add(v3(0, .03, .005)), e.Add(v3(0, .03, -.004)), e.Add(v3(0, -.03, -.004)))
			for i := 0; i < 2; i++ {
				s := 1.0 - 2*float64(i)
				for k := 0; k < 3; k++ {
					b := g.sh[i].Add(v3(-.02+.025*float64(k), .05*s, .06))
					m.Cone(b.X, b.Y, b.Z, .06, .012, 6, steel.Scale(.8))
				}
			}
		} else {
			phHelmet(m, &g, phHelmGreat, steel, p.trim, p.glow)
		}
	case phMeso:
		cotton := hexc(0xe6dcc4).Mix(p.cloth, .2)
		phBody(m, &g, p, cotton, p.skin, p.skin, p.leather)
		m.dtBegin(2, DtOrganic)
		for k := 0; k < 6; k++ {
			dtShell(m, g.torso, .2+.12*float64(k), .3+.12*float64(k), 0, 2*math.Pi, 1, 18, .0, .016, .2, cotton, cotton.Scale(.9))
		}
		phSkirt(m, &g, .34, .03, hexc(0xc8483a).Mix(p.cloth, .3), hexc(0x2f9f8a), false)
		jade, gold := hexc(0x2f9f8a), hexc(0xd6a840)
		for k := 0; k < 9; k++ {
			pt := g.torso.P(.92, DtFront-1.2+.3*float64(k), .03)
			dtBlobAt(m, pt, .013, .013, .013, 6, []RGB{jade, gold}[k%2])
		}
		for i := 0; i < 2; i++ {
			phBracer(m, &g, i, gold, jade)
			m.dtBegin(2, DtArmor)
			m.Torus(g.knee[i].Add(v3(0, 0, -.05)), v3(0, 0, 1), .05, .01, 12, 5, gold)
		}
		// jaguar helm with feather crest
		h := g.head
		hr := g.headR
		m.dtBegin(2, DtOrganic)
		dtLoft(m, []V3{h.Add(v3(-.01, 0, -hr*.2)), h.Add(v3(0, 0, hr*1.25))}, V3{1, 0, 0}, []DtK{
			{T: 0, W: hr * 1.18, F: hr * 1.3, B: hr * 1.2}, {T: .6, W: hr * 1.1, F: hr * 1.15, B: hr * 1.1}, {T: 1, W: hr * .4, F: hr * .5, B: hr * .4}}, 16, 7, hexc(0xd8a038))
		for k := 0; k < 10; k++ {
			a := float64(k)/9*2.2 - 1.1
			base := h.Add(v3(-hr*.3, 0, hr*1.0))
			tip := base.Add(v3(-.03-.06*math.Cos(a)*0, math.Sin(a)*.16, .2*math.Cos(a)+.03))
			col := []RGB{hexc(0x2fa070), hexc(0x1f78c0), hexc(0xd23a2a), hexc(0xe8c040)}[k%4]
			publicFin(m, base.Add(v3(0, -.008, 0)), tip, base.Add(v3(0, .008, 0)), .006, col)
			publicFin(m, base, tip.Add(v3(-.02, .02, -.02)), tip, .006, col.Scale(.8))
		}
		// macuahuitl and round shield
		gp := g.grip(1)
		d := v3(.25, -.05, 1).Norm()
		m.dtBegin(3, DtArmor)
		m.BevelBox(FrameAlong(gp.Add(d.Mul(.2)), gp.Add(d.Mul(.5)), V3{0, -1, 0}), .2, .022, .008, .004, p.leather.Mix(hexc(0x8a5a30), .5), p.leather)
		f := FrameAlong(gp, gp.Add(d), V3{0, -1, 0})
		for k := 0; k < 8; k++ {
			b := gp.Add(d.Mul(.07 + .05*float64(k)))
			for _, s := range []float64{-1, 1} {
				e := f.Y.Mul(.022 * s)
				m.Face(hexc(0x141218), b.Add(e), b.Add(e.Mul(1.9)).Add(d.Mul(.02)), b.Add(e).Add(d.Mul(.035)))
			}
		}
		phShieldRound(m, g.grip(0).Add(v3(.05, .04, .02)), v3(1, .5, .1), .13, hexc(0xe6dcc4), gold, jade, hexc(0xc8483a))
		for k := 0; k < 12; k++ {
			a := float64(k)/12*math.Pi + math.Pi
			sc := g.grip(0).Add(v3(.05, .04, .02))
			fr := FrameAlong(sc, sc.Add(v3(1, .5, .1)), V3{0, 0, 1})
			p0 := sc.Add(fr.Y.Mul(.13 * math.Cos(a))).Add(fr.Z.Mul(.13 * math.Sin(a)))
			p1 := sc.Add(fr.Y.Mul(.2 * math.Cos(a))).Add(fr.Z.Mul(.2 * math.Sin(a)))
			publicFin(m, p0, p1, p0.Add(fr.Y.Mul(.02)), .004, []RGB{hexc(0x2fa070), hexc(0xd23a2a)}[k%2])
		}
		return
	case phMir:
		teal, gold, violet := hexc(0x2a8a8a).Mix(p.cloth, .25), hexc(0xd8b048), hexc(0x6a3a9a).Mix(p.cloth, .2)
		phBody(m, &g, p, teal, teal, teal.Scale(.8), violet)
		phSkirt(m, &g, .22, .05, violet, gold, true)
		phBelt(m, &g, gold, teal)
		m.dtBegin(2, DtArmor)
		for row := 0; row < 6; row++ {
			t0 := .3 + .1*float64(row)
			dtShell(m, g.torso, t0, t0+.12, 0, 2*math.Pi, 1, 22, .004, .012, .3, teal.Mix(gold, .15), violet)
		}
		for i := 0; i < 2; i++ {
			phPauldron(m, &g, i, 3, .8, gold, violet)
			phBracer(m, &g, i, violet, gold)
			phGreave(m, &g, i, teal.Scale(.85), gold)
		}
		h := g.head
		hr := g.headR
		m.dtBegin(2, DtArmor)
		m.Torus(h.Add(v3(0, 0, hr*.35)), v3(0, 0, 1), hr*1.0, .007, 16, 5, gold)
		for _, sd := range []float64{-1, 1} {
			b := h.Add(v3(-hr*.1, hr*.55*sd, hr*.6))
			dtRodK(m, []V3{b, b.Add(v3(-hr*.6, hr*.3*sd, hr*.6)), b.Add(v3(-hr*1.4, hr*.35*sd, hr*.9))}, [][2]float64{{0, hr * .2}, {1, .002}}, 8, 8, hexc(0xe8dcc0))
		}
		dtRodK(m, []V3{g.pelvis.Add(v3(-.08, 0, -.02)), g.pelvis.Add(v3(-.25, 0, -.2)), g.pelvis.Add(v3(-.35, .08, -.48))}, [][2]float64{{0, .045}, {1, .004}}, 12, 12, teal.Mix(violet, .3))
		gp := g.grip(1)
		top := gp.Add(v3(.22, 0, .55))
		phPole(m, gp.Sub(v3(.2, 0, .5)), top, .011, violet.Scale(.7))
		m.dtBegin(3, DtFacet)
		m.Extrude(FrameAlong(top, top.Add(v3(.22, 0, .55)), V3{0, -1, 0}), [][2]float64{{0, -.02}, {.16, -.03}, {.2, .02}, {.04, .025}}, -.004, .004, .002, gold, gold)
		dtBlobAt(m, top, .018, .018, .018, 8, p.glow)
		publicHDGlow(m, 40)
		return
	case phUmar, phRock, phIron:
		brass, ember := hexc(0xb8893a), hexc(0xff8a30)
		stone := p.skin
		switch st {
		case phUmar:
			phBody(m, &g, p, stone, stone, stone, brass.Scale(.7))
			phCuirass(m, &g, brass, brass.Scale(.7), .35, .95, .028)
			for i := 0; i < 2; i++ {
				phPauldron(m, &g, i, 2, .85, brass, brass.Scale(.7))
				phBracer(m, &g, i, brass.Scale(.85), brass)
				phGreave(m, &g, i, brass.Scale(.9), brass.Scale(.7))
			}
			phHelmet(m, &g, phHelmSF, brass.Scale(.9), brass.Scale(.7), ember)
		case phRock:
			phBody(m, &g, p, stone, stone, stone, stone.Scale(.8))
			m.dtBegin(2, DtFacet)
			for k := 0; k < 16; k++ {
				a := float64(k) / 16 * 2 * math.Pi
				t := .35 + .5*dtHash(k, 7)
				pt := g.torso.P(t, a, .01)
				dtBlobAt(m, pt, .05+.03*dtHash(k, 3), .045+.02*dtHash(k, 5), .04+.03*dtHash(k, 9), 5, stone.Scale(.85+.25*dtHash(k, 11)))
			}
			for i := 0; i < 2; i++ {
				dtBlobAt(m, g.sh[i].Add(v3(0, 0, .04)), .1, .09, .08, 6, stone.Scale(.9))
				dtBlobAt(m, g.grip(i), .07, .07, .07, 6, stone.Scale(.8))
				dtBlobAt(m, g.knee[i], .06, .06, .06, 5, stone.Scale(.85))
			}
			m.dtBegin(3, DtFacet)
			c0 := g.torso.P(.65, DtFront, .03)
			dtBlobAt(m, c0, .035, .035, .045, 8, ember)
			publicHDGlow(m, 40)
		case phIron:
			iron := hexc(0x5a5550).Mix(brass, .25)
			phBody(m, &g, p, iron, iron, iron, iron.Scale(.8))
			phCuirass(m, &g, brass, iron, .2, .97, .035)
			for i := 0; i < 2; i++ {
				phPauldron(m, &g, i, 3, 1.0, brass, iron)
				phBracer(m, &g, i, brass, iron)
				phGreave(m, &g, i, brass, iron)
			}
			phHelmet(m, &g, phHelmGreat, brass, iron, ember)
			bp := g.torso.P(.7, DtBack, .03)
			m.dtBegin(2, DtArmor)
			m.Lathe(bp.X-.07, bp.Y, bp.Z-.12, .26, [][2]float64{{0, .075}, {.1, .085}, {.9, .085}, {1, .06}}, 16, iron.Scale(.8), true)
			for _, sd := range []float64{-1, 1} {
				m.Lathe(bp.X-.1, bp.Y+.06*sd, bp.Z+.12, .2, [][2]float64{{0, .025}, {.85, .022}, {1, .035}}, 12, hexc(0x2a2624), true)
			}
			gp := g.grip(1)
			phPole(m, gp.Sub(v3(.05, 0, .2)), gp.Add(v3(.15, 0, .5)), .02, iron)
			m.BevelBox(FrameAlong(gp.Add(v3(.15, 0, .5)), gp.Add(v3(.15, 1, .5)), V3{0, 0, 1}), .11, .07, .07, .02, iron.Scale(.8), brass)
		}
		// glowing seams where the body was remade
		m.dtBegin(3, DtFacet)
		for i := 0; i < 2; i++ {
			for k := 0; k < 2; k++ {
				a := lerp3(g.sh[i], g.el[i], .3+.4*float64(k))
				b := lerp3(g.knee[i], g.ank[i], .2+.4*float64(k))
				for _, q := range []V3{a, b} {
					m.Glow(ember, q.Add(v3(.045*g.bulk, -.02, .01)), q.Add(v3(.045*g.bulk, .02, .01)), q.Add(v3(.045*g.bulk, .02, -.004)), q.Add(v3(.045*g.bulk, -.02, -.004)))
				}
			}
		}
		for k := 0; k < 8; k++ {
			m.Stud(g.torso.P(.4+.07*float64(k), DtFront+.7*float64(k%2*2-1), .03), g.torso.N(.5, DtFront), .006, .006, brass.Scale(1.15))
		}
		if st != phUmar {
			return
		}
	case phHan:
		coat := p.cloth.Mix(hexc(0x2a4a7a), .3)
		phBody(m, &g, p, coat, coat, hexc(0xe8e0d0).Mix(p.cloth, .2), p.dark)
		phSkirt(m, &g, .2, .05, coat, hexc(0xc83a2a), true)
		phBelt(m, &g, hexc(0xc83a2a), hexc(0xd6b050))
		// lamellar vest: rows of small plates
		m.dtBegin(2, DtArmor)
		for row := 0; row < 6; row++ {
			t0 := .3 + .1*float64(row)
			dtShell(m, g.torso, t0, t0+.11, 0, 2*math.Pi, 1, 20, .005, .014, .25, p.armor, p.armor.Scale(.75))
		}
		for k := 0; k < 12; k++ {
			pt := g.torso.P(.35+.05*float64(k%6), DtFront-.5+float64(k/6), .035)
			m.Stud(pt, g.torso.N(.35, DtFront), .006, .006, hexc(0xd6b050))
		}
		for i := 0; i < 2; i++ {
			phPauldron(m, &g, i, 3, .82, p.armor, hexc(0xc83a2a))
			phBracer(m, &g, i, p.armor.Scale(.9), hexc(0xd6b050))
		}
		phHelmet(m, &g, phHelmPlume, p.metal.Mix(p.armor, .4), hexc(0xd6b050), p.glow)
	}
	// weapons by role
	gp := g.grip(1)
	switch r {
	case RTrooper, RSniper, RHeavyInf, RAntiArmor, RAntiAir, RSuicide:
		acc := RGB{}
		if st == phSF {
			acc = p.glow
		}
		L := .42
		if r == RSniper {
			L = .62
		}
		phRifle(m, gp, g.grip(0).Sub(gp).Add(v3(.15, 0, .02)), L, p.dark, p.metal, acc)
	case RMelee, RElite, RHero, RLeader, RDuelist:
		if st == phHan {
			b := gp.Sub(v3(.25, 0, .55))
			phPole(m, b, gp.Add(v3(.2, 0, .5)), .011, hexc(0x5a3a22))
			phSpearHead(m, gp.Add(v3(.2, 0, .5)), v3(.2, 0, .5), .13, p.metal, hexc(0xc83a2a))
			m.Cone(gp.X+.18, gp.Y, gp.Z+.42, .06, .022, 8, hexc(0xc83a2a))
		} else if st == phSF {
			phSword(m, gp, v3(.4, 0, 1), .38, p.glow, p.dark, p.trim)
			publicHDGlow(m, 8)
		} else {
			phSword(m, gp, v3(.3, -.05, 1), .42, p.metal.Scale(1.15), p.leather, p.trim)
		}
		switch st {
		case phKnight:
			phShieldKite(m, g.grip(0).Add(v3(.04, .05, 0)), v3(1, .55, 0), .16, p.pc.Mix(p.cloth, .3), p.trim, p.trim)
		case phDark:
			phShieldRound(m, g.grip(0).Add(v3(.04, .05, 0)), v3(1, .55, 0), .14, hexc(0x2a2630), p.trim, p.metal, hexc(0x8a1a1a))
		}
	case RMounted, RScout:
		tip := gp.Add(v3(.75+.1*c.Atk, -.02, .12))
		phPole(m, gp.Sub(v3(.2, 0, .03)), tip, .012, p.leather)
		phSpearHead(m, tip, tip.Sub(gp), .1, p.metal, p.trim)
		m.Lathe(gp.X+.05, gp.Y, gp.Z, .06, [][2]float64{{0, .012}, {1, .045}}, 12, p.trim, true)
		if st == phKnight || st == phDark {
			phShieldKite(m, g.grip(0).Add(v3(.0, .07, .02)), v3(.4, 1, 0), .14, p.pc.Mix(p.cloth, .3), p.trim, p.trim)
		}
	default:
		phRifle(m, gp, v3(1, .1, .05), .4, p.dark, p.metal, RGB{})
	}
}

// publicHDModel builds the sample model for c.U when it is in the sample set.
func publicHDModel(m *Mesh, c *SFCtx, p publicArtProfile, u publicUniform, r Role) bool {
	if c.U == nil || c.F == nil || !(publicHDAll || publicHDSample[c.U.Key]) {
		return false
	}
	key := c.U.Key
	k := phMachPal(c, u)
	if c.F == sfCheatFac && key == "resonancecit" {
		k.body, k.armor, k.trim = hexc(0x8a8478), hexc(0xb8a888), hexc(0xd8b050)
		k.glow = hexc(0x8ad8ff)
		phFortress(m, c, k)
		m.Own = true
		return true
	}
	st, ok := phStyleOf(c.F)
	if !ok {
		return false
	}
	fly := c.U.Fly || c.U.U != nil && c.U.U.Fly
	if c.F.Key == "fhb_orius" && !fly && publicOriusMounted(m, c) {
		return true
	}
	if st == phHan && containsStr(key, "_dragon") {
		path := []V3{v3(.8, 0, .75), v3(.4, .15, .62), v3(0, -.15, .55), v3(-.45, .15, .5), v3(-.9, 0, .45)}
		phSerpent(m, path, .12, hexc(0x2a7a9a).Mix(c.Main, .2), hexc(0xe8d090), hexc(0xd8b048), hexc(0xe8dcc0), true)
		for i, x := range []float64{.45, -.35} {
			for _, sd := range []float64{-1, 1} {
				b := v3(x, .1*sd, .55-.03*float64(i))
				m.Rod(b, b.Add(v3(.05, .12*sd, -.18)), .025, .015, 8, hexc(0x2a7a9a))
			}
		}
		m.Own = true
		return true
	}
	switch {
	case st == phMir && !phHumanRole(r):
		skin, belly, spine := hexc(0x2a7a7a).Mix(c.Main, .2), hexc(0xd8c890), hexc(0x6a3a9a)
		switch {
		case fly && (r == RBomber || r == RAirTrans || r == RCapital):
			r = RNavalHeavy
		case fly:
			r = RFighter
		case r >= RNavalLight && r <= RFisher:
			r = RNavalHeavy
		default:
			r = RTank
		}
		switch r {
		case RTank:
			path := []V3{v3(.55, 0, .32), v3(.3, .1, .24), v3(0, -.1, .2), v3(-.3, .1, .18), v3(-.6, -.05, .14), v3(-.85, .1, .1)}
			phSerpent(m, path, .13, skin, belly, spine, hexc(0xe8dcc0), true)
			m.dtBegin(2, DtArmor)
			m.Lathe(-.05, 0, .3, .08, [][2]float64{{0, .1}, {.5, .095}, {1, .08}}, 18, hexc(0x8a6a2a), true)
			m.Lathe(-.05, 0, .38, .1, [][2]float64{{0, .1}, {.15, .085}, {1, 0}}, 18, hexc(0x6a3a9a), false)
			for k := 0; k < 6; k++ {
				a := float64(k) / 6 * 2 * math.Pi
				dtBlobAt(m, v3(-.05+.095*math.Cos(a), .095*math.Sin(a), .34), .012, .012, .02, 6, c.Glow)
				publicHDGlow(m, 30)
			}
			m.Tube(v3(.02, 0, .35), v3(.32-.05*c.Atk, 0, .4), .016, 10, hexc(0xd8b048))
			m.Tube(v3(.3-.05*c.Atk, 0, .395), v3(.34-.05*c.Atk, 0, .402), .024, 10, hexc(0xd8b048))
		case RFighter:
			path := []V3{v3(.6, 0, .55), v3(.3, .12, .5), v3(0, -.12, .45), v3(-.35, .12, .42), v3(-.7, 0, .4)}
			phSerpent(m, path, .09, skin, belly, spine, hexc(0xe8dcc0), true)
			for _, s := range []float64{-1, 1} {
				phWing(m, v3(.15, .07*s, .55), s, .8, true, spine, spine.Scale(.8), c.Walk)
			}
		default:
			path := []V3{v3(1.3, 0, 1.1), v3(1.05, 0, .95), v3(.7, 0, .62), v3(.25, 0, .5), v3(-.3, 0, .48), v3(-.9, .2, .38), v3(-1.6, -.15, .3)}
			skin = hexc(0x7a3a2a).Mix(c.Main, .15)
			phSerpent(m, path, .22, skin, belly, hexc(0xd8b048), hexc(0xe8dcc0), true)
			for _, s := range []float64{-1, 1} {
				phWing(m, v3(.2, .24*s, .62), s, 1.05, true, skin.Scale(.9), skin, .3)
				m.dtBegin(1, DtOrganic)
				phSeg(m, v3(.4, .2*s, .3), v3(.5, .3*s, .1), .07, .07, .05, 1, skin)
				phSeg(m, v3(-.3, .2*s, .3), v3(-.25, .3*s, .08), .08, .08, .05, 1, skin)
			}
			m.dtBegin(2, DtArmor)
			m.Lathe(-.1, 0, .62, .14, [][2]float64{{0, .2}, {.7, .18}, {1, .12}}, 18, hexc(0xd8b048), true)
			m.Cone(-.1, 0, .76, .2, .1, 14, hexc(0x6a3a9a))
		}
	case st == phUmar && (r == RSuper || r == RMelee) && (key == "sn_bt_pobugo" || key == "sn_bt_kazo"):
		if key == "sn_bt_kazo" {
			publicHDHumanoid(m, c, u, RMelee, phRock, false)
		} else {
			publicHDHumanoid(m, c, u, RHero, phIron, false)
		}
	case st == phUmar && r == RAssault:
		k.body, k.armor, k.trim, k.steam = hexc(0x6a5a48), hexc(0xb8893a), hexc(0xd8b050), true
		k.glow = hexc(0xff8a30)
		phTank(m, c, k, .55, true, false)
	case fly && (r == RGunship || r == RFighter || r == RBomber) && (st == phKnight || st == phMeso):
		var seat V3
		switch key {
		case "fhb_romulia_winged_knight":
			seat = phQuad(m, c, phBeastSpec{L: 1, legH: .42, girth: .2, head: phHeadHorse, mane: true, hooves: true, tail: 0, wings: 1,
				skin: hexc(0xeeeae2), hair: hexc(0xd8d0c0), horn: hexc(0x3a3430), barding: c.PC.Mix(c.Main, .3)})
		case "fva_valentine_gryphon":
			seat = phQuad(m, c, phBeastSpec{L: 1, legH: .36, girth: .22, head: phHeadEagle, tail: 1, wings: 1,
				skin: hexc(0xc89a5a), hair: hexc(0xe8e0d0), horn: hexc(0xe0b030), barding: c.PC.Mix(c.Main, .3)})
		case "fhb_orius_vaseve":
			seat = phQuad(m, c, phBeastSpec{L: 1, legH: .36, girth: .24, head: phHeadLion, tail: 2, wings: 2,
				skin: hexc(0xb86a3a), hair: hexc(0x5a2a1a), horn: hexc(0x3a2a20), barding: hexc(0x2f9f8a)})
		case "fhb_silien_flamebird":
			seat = phBird(m, c, hexc(0xff7a30), hexc(0xffd070), hexc(0xd8a030), true)
		default:
			if st == phKnight {
				seat = phQuad(m, c, phBeastSpec{L: 1, legH: .36, girth: .22, head: phHeadEagle, tail: 1, wings: 1,
					skin: hexc(0xc89a5a), hair: hexc(0xe8e0d0), horn: hexc(0xe0b030), barding: c.PC.Mix(c.Main, .3)})
			} else {
				seat = phBird(m, c, hexc(0x5a4030), hexc(0xe8e0d0), hexc(0xe0b030), false)
			}
		}
		phRiderOn(m, c, u, st, RMounted, seat, .62)
	case st == phHan && r == RArtillery:
		phCannonCart(m, c, hexc(0x7a5434), hexc(0xb8863a), hexc(0x3a3430))
		phCrew(m, c, u, phHan, RWorker, v3(-.62, .22, 0), .5, 0)
		phCrew(m, c, u, phHan, RMelee, v3(-.45, -.3, 0), .5, .4)
	case fly && st == phTrooper && (r == RFighter || r == RBomber):
		k.body, k.armor, k.trim = hexc(0x6a4a2a), hexc(0xa8783a), hexc(0xd8b050)
		phFighter(m, c, k, true)
	case (r == RMounted || r == RScout) && (st == phKnight || st == phDark || st == phHan):
		seat := phQuad(m, c, phBeastSpec{L: 1, legH: .46, girth: .2, head: phHeadHorse, mane: true, hooves: true, tail: 0,
			skin: hexc(0x6a4a32), hair: hexc(0x2a2018), horn: hexc(0x3a3430), barding: c.PC.Mix(c.Main, .3), plate: st == phKnight})
		phRiderOn(m, c, u, st, RMounted, seat, .62)
	case r == RBeast && st == phBarb:
		phQuad(m, c, phBeastSpec{L: 1, legH: .34, girth: .3, head: phHeadBear, tail: 1,
			skin: hexc(0xe8e4dc), hair: hexc(0xd0ccc0), horn: hexc(0x3a3430), barding: hexc(0x6a4a32), extra: true})
	case r == RTank && (st == phTrooper || st == phSF):
		k.sf = st == phSF
		phTank(m, c, k, .5, false, c.F.Key == "irkein")
	case r == RArtillery && st == phTrooper:
		phHowitzer(m, c, k)
	case (r == RWalker || r == RTank) && st == phSF:
		k.sf = true
		phWalker(m, c, k)
	case r == RFighter && st == phSF:
		k.sf = true
		phFighter(m, c, k, false)
	case c.F.Key == "kabilavanguard":
		big := 1.0
		if r == RBeast {
			big = 1.3
		}
		phCrawler(m, c, hexc(0xa83a3a).Mix(c.Main, .2), hexc(0x4a2228).Mix(c.Sec, .2), hexc(0xffb040), 3, big)
		if r == RArtillery {
			phBioMortar(m, c, hexc(0xa83a3a).Mix(c.Main, .2), hexc(0x4a2228).Mix(c.Sec, .2), hexc(0xffb040), big)
		}
	case r == RWorker || r == RTrooper || r == RHeavyInf || r == RAntiArmor || r == RAntiAir || r == RSniper || r == RMelee || r == RElite || r == RDuelist || r == RCaster || r == RMedic || r == RHero || r == RLeader || r == RSuicide:
		publicHDHumanoid(m, c, u, r, st, false)
	default:
		return phGeneric(m, c, u, k, r, st, fly)
	}
	m.Own = true
	return true
}

// phUmarBig reports the vehicle and ship roles that Umar builds about 30% larger.
func phUmarBig(r Role) bool {
	return r >= RLightVeh && r <= RMobileAA && r != RWalker && r != RSuper || r >= RFighter && r <= RFisher || r == RTrader || r == RHarvester || r == RDetector
}

// publicHDBuildings enables the sample buildings (Mir palace).
var publicHDBuildings = true

// Umar (giant) vehicles and ships are drawn 20% larger and collide 12.5% wider.
const (
	publicUmarDraw = 1.2
	publicUmarHit  = 1.125
)

func publicUmarBig(su *SFUnit) bool {
	// land traders keep the shared transport size (sfUnifyTraders)
	return su != nil && su.f != nil && su.f.Key == "sn_council" && phUmarBig(su.Role) && !sfLandTrader(su)
}

// publicHDAll applies the high-detail models to every unit.
var publicHDAll = true

func phFantasy(st phStyle) bool {
	return st == phKnight || st == phDark || st == phMeso || st == phHan || st == phBarb || st == phRobe
}

// phStyleOf picks the figure style for a faction: explicit entries first, then
// the doctrine group.
func phStyleOf(f *SFFaction) (phStyle, bool) {
	if st, ok := publicHDFactionStyle[f.Key]; ok {
		return st, true
	}
	g, ok := publicDoctrineGroup[f.Key]
	if !ok {
		return 0, false
	}
	return []phStyle{phSF, phTrooper, phSF, phSF, phDark, phTrooper, phTrooper, phKnight, phBarb}[g], true
}

// phGeneric covers the roles without a dedicated model.
func phGeneric(m *Mesh, c *SFCtx, u publicUniform, k phMachine, r Role, st phStyle, fly bool) bool {
	fan := phFantasy(st)
	kabila := publicDoctrineGroup[c.F.Key] == 3 && st != phMir
	steam := c.F.Key == "fwc_talons" || c.F.Key == "fhb_halfmen" || c.F.Key == "fwc_veinguard"
	if steam {
		k.body, k.armor, k.trim, k.steam = hexc(0x6a4a2a), hexc(0xa8783a), hexc(0xd8b050), true
	}
	if st == phUmar {
		k.body, k.armor, k.trim, k.steam, k.glow = hexc(0x6a5a48), hexc(0xb8893a), hexc(0xd8b050), true, hexc(0xff8a30)
	}
	air := fly || r >= RFighter && r <= RCapital || r == RDetector
	naval := r >= RNavalLight && r <= RFisher || r == RTrader && c.U.Bld == BDock
	switch {
	case kabila && !naval:
		big := 1.0 + .25*math.Min(2, math.Max(0, c.U.H-1))
		phCrawler(m, c, hexc(0xa83a3a).Mix(c.Main, .2), hexc(0x4a2228).Mix(c.Sec, .2), hexc(0xffb040), 3, big)
		if r == RArtillery {
			phBioMortar(m, c, hexc(0xa83a3a).Mix(c.Main, .2), hexc(0x4a2228).Mix(c.Sec, .2), hexc(0xffb040), big)
		}
		if air {
			for _, s := range []float64{-1, 1} {
				phWing(m, v3(.05, .2*s*big, .7), s, .9*big, true, hexc(0x7a2a30), hexc(0x4a2228), c.Walk)
			}
		}
	case air && fan && !steam:
		var seat V3
		switch st {
		case phDark:
			seat = phQuad(m, c, phBeastSpec{L: 1, legH: .34, girth: .22, head: phHeadWolf, tail: 2, wings: 2,
				skin: hexc(0x3a2a34), hair: hexc(0x1a1418), horn: hexc(0xd8ccb0), barding: hexc(0x5a1418)})
		case phBarb:
			seat = phBird(m, c, hexc(0x6a5a4a), hexc(0xe8e0d0), hexc(0xd8a030), false)
		case phHan:
			path := []V3{v3(.7, 0, .7), v3(.35, .12, .62), v3(0, -.12, .58), v3(-.4, .12, .55), v3(-.8, 0, .5)}
			phSerpent(m, path, .1, hexc(0x2a8a6a), hexc(0xe8d090), hexc(0xc83a2a), hexc(0xe8dcc0), true)
			seat = v3(.05, 0, .72)
		default:
			seat = phQuad(m, c, phBeastSpec{L: 1, legH: .36, girth: .22, head: phHeadEagle, tail: 1, wings: 1,
				skin: hexc(0xc89a5a), hair: hexc(0xe8e0d0), horn: hexc(0xe0b030), barding: c.PC.Mix(c.Main, .3)})
		}
		phRiderOn(m, c, u, st, RMounted, seat, .62)
	case air && (r == RFighter || r == RDetector):
		phFighter(m, c, k, steam)
	case air:
		wide, guns := 1.0, 2
		switch r {
		case RBomber:
			wide = 1.3
		case RAirTrans:
			wide, guns = 1.4, 0
		case RCapital:
			wide, guns = 1.2, 4
		}
		if steam {
			phSailShip(m, c, hexc(0x6a4a2a), hexc(0xe0d8c0), hexc(0xd8b050), 1)
			m.dtBegin(1, DtOrganic)
			dtLoft(m, []V3{v3(-.6, 0, 1.25), v3(.65, 0, 1.25)}, V3{0, 0, 1}, []DtK{{T: 0, W: .1, F: .1, B: .1}, {T: .3, W: .3, F: .28, B: .28}, {T: .8, W: .28, F: .26, B: .26}, {T: 1, W: .05, F: .05, B: .05}}, 18, 12, hexc(0xc8b890))
			break
		}
		phGunship(m, c, k, wide, guns)
	case naval && fan || naval && steam:
		masts := 2
		if r == RNavalLight || r == RFisher {
			masts = 1
		}
		phSailShip(m, c, hexc(0x6a4a2a).Mix(c.Main, .15), hexc(0xe8e0cc).Mix(c.PC, .15), u.trim, masts)
	case naval:
		t := 2
		switch r {
		case RNavalHeavy:
			t = 4
		case RFisher, RTransport, RTrader:
			t = 0
		}
		phWarship(m, c, k, t, st == phSF)
	case r == RBeast || r == RHerd:
		spec := phBeastSpec{L: 1, legH: .34, girth: .26, head: phHeadWolf, tail: 1, skin: c.Main.Mix(hexc(0x6a5a4a), .5), hair: c.Sec, horn: hexc(0xe8dcc0), barding: c.PC}
		switch st {
		case phHan:
			spec.head, spec.skin, spec.hair = phHeadLion, hexc(0x5a8a7a), hexc(0x2a4a3a)
		case phMeso:
			spec.head, spec.skin = phHeadLion, hexc(0xd8a040)
		case phBarb:
			spec.head, spec.girth = phHeadBear, .3
		case phDark:
			spec.skin, spec.hair = hexc(0x3a3036), hexc(0x1a1418)
		}
		if r == RHerd {
			spec.head, spec.hooves = phHeadHorse, true
		}
		spec.extra = r == RBeast
		phQuad(m, c, spec)
	case (r == RMounted || r == RScout) && fan:
		seat := phQuad(m, c, phBeastSpec{L: 1, legH: .46, girth: .2, head: phHeadHorse, mane: true, hooves: true, tail: 0,
			skin: hexc(0x6a4a32), hair: hexc(0x2a2018), horn: hexc(0x3a3430), barding: c.PC.Mix(c.Main, .3)})
		phRiderOn(m, c, u, st, RMounted, seat, .62)
	case r == RArtillery && fan && !steam:
		phCannonCart(m, c, hexc(0x7a5434), hexc(0xb8863a).Mix(u.trim, .3), hexc(0x3a3430))
		phCrew(m, c, u, st, RWorker, v3(-.62, .22, 0), .5, 0)
	case r == RArtillery:
		phHowitzer(m, c, k)
	case r == RTrader && fan && !steam:
		phWagon(m, c, u, st)
	case r == RMobileAA:
		phTruck(m, c, k, 3)
	case r == RTrader:
		phTruck(m, c, k, 1)
	case r == RHarvester:
		phTruck(m, c, k, 2)
	case r == RMounted:
		phBike(m, c, u, k, st)
	case r == RScout:
		phTruck(m, c, k, 0)
		phCrew(m, c, u, st, RTrooper, v3(-.15, 0, .21), .36, 0)
	case r == RLightVeh:
		phTruck(m, c, k, 0)
	case r == RWalker || r == RSuper && st == phSF:
		k.sf = st == phSF
		phWalker(m, c, k)
	case r == RTank || r == RAssault || r == RSuper:
		k.sf = st == phSF
		if fan {
			k.steam = true
		}
		phTank(m, c, k, .5, r != RTank, false)
	default:
		return false
	}
	m.Own = true
	return true
}

func phHumanRole(r Role) bool {
	switch r {
	case RWorker, RTrooper, RHeavyInf, RAntiArmor, RAntiAir, RSniper, RMelee, RElite, RDuelist, RCaster, RMedic, RHero, RLeader, RSuicide:
		return true
	}
	return false
}

// phWarlord: trophies and regalia for a barbarian hero or chieftain: fur
// mantle, bone pauldrons, arm rings, rune belt plates, a back banner and a
// horn trophy.
func phWarlord(m *Mesh, c *SFCtx, g *phRig, p phPal, fur RGB, bulk float64) {
	bone := hexc(0xefe6d0)
	m.dtBegin(2, DtOrganic)
	for k := 0; k < 26; k++ {
		a := float64(k) / 26 * 2 * math.Pi
		q := g.chest.Add(v3(.12*bulk*math.Cos(a), .15*bulk*math.Sin(a), .08))
		d := v3(.3*math.Cos(a), .3*math.Sin(a), -1).Norm()
		m.LatheAxis(q, d, .07+.03*dtHash(k, 9), [][2]float64{{0, .02}, {1, 0}}, 5, fur.Scale(.8+.25*dtHash(k, 3)), false)
	}
	for i := 0; i < 2; i++ {
		sh := g.sh[i]
		sd := float64(2*i - 1)
		m.dtBegin(2, DtArmor)
		dtBlobAt(m, sh.Add(v3(0, .02*sd, .04)), .07*bulk, .07*bulk, .045*bulk, 12, bone.Scale(.95))
		for k := 0; k < 4; k++ {
			b := sh.Add(v3(-.03+.025*float64(k), .03*sd, .07))
			dtRodK(m, []V3{b, b.Add(v3(.0, .04*sd, .05)), b.Add(v3(-.02, .06*sd, .09))}, [][2]float64{{0, .012}, {1, .002}}, 6, 6, bone)
		}
		for k := 0; k < 3; k++ {
			pt := lerp3(g.el[i], g.wr[i], .2+.25*float64(k))
			m.Torus(pt, g.wr[i].Sub(g.el[i]).Norm(), .036*bulk, .008, 12, 4, hexc(0xc89a40))
		}
		m.Torus(lerp3(g.sh[i], g.el[i], .5), g.el[i].Sub(g.sh[i]).Norm(), .045*bulk, .009, 12, 4, hexc(0xc89a40))
	}
	for k := 0; k < 5; k++ {
		pt := g.torso.P(.08, DtFront-.9+.45*float64(k), .045)
		m.BevelBox(Frame{pt, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, .012, .022, .024, .006, hexc(0x8a8e94), hexc(0x8a8e94))
		m.Glow(hexc(0x7ad8ff), pt.Add(v3(.013, -.008, -.01)), pt.Add(v3(.013, .008, -.01)), pt.Add(v3(.013, 0, .012)))
	}
	// back banner on a pole with a skull
	base := g.chest.Add(v3(-.12*bulk, 0, -.05))
	top := base.Add(v3(-.02, 0, .65))
	m.Rod(base, top, .01, .009, 6, p.leather.Scale(.8))
	m.Rod(top.Add(v3(0, -.13, -.02)), top.Add(v3(0, .13, -.02)), .008, .008, 6, p.leather.Scale(.8))
	ban := p.cloth.Mix(c.PC, .5)
	for k := 0; k < 3; k++ {
		y0 := -.12 + .08*float64(k)
		m.Face(ban.Scale(.9+.06*float64(k)), top.Add(v3(-.005, y0, -.03)), top.Add(v3(-.005, y0+.08, -.03)), top.Add(v3(-.01, y0+.08, -.3-.03*float64(k%2))), top.Add(v3(-.01, y0, -.28)))
		m.Face(ban.Scale(.7), top.Add(v3(-.015, y0, -.28)), top.Add(v3(-.015, y0+.08, -.3-.03*float64(k%2))), top.Add(v3(-.01, y0+.08, -.03)), top.Add(v3(-.01, y0, -.03)))
	}
	for k := 0; k < 4; k++ {
		m.Torus(top.Add(v3(0, -.1+.067*float64(k), -.15)), v3(1, 0, 0), .015, .004, 8, 3, bone)
	}
	sk := top.Add(v3(.01, 0, .05))
	dtBlobAt(m, sk, .035, .03, .035, 10, bone)
	for _, sd := range []float64{-1, 1} {
		dtBlobAt(m, sk.Add(v3(.03, .012*sd, .0)), .008, .007, .009, 5, hexc(0x141010))
		dtRodK(m, []V3{sk.Add(v3(0, .03*sd, .02)), sk.Add(v3(.0, .08*sd, .06)), sk.Add(v3(.04, .1*sd, .1))}, [][2]float64{{0, .012}, {1, .002}}, 6, 6, hexc(0x3a3430))
	}
	m.dtBegin(2, DtOrganic)
	h := g.pelvis.Add(v3(-.02, .1*bulk, -.02))
	dtRodK(m, []V3{h, h.Add(v3(.04, .03, -.06)), h.Add(v3(.09, .02, -.08))}, [][2]float64{{0, .02}, {1, .006}}, 8, 8, bone.Scale(.9))
	m.Torus(h.Add(v3(.0, 0, .0)), v3(1, 0, 0), .022, .005, 8, 3, hexc(0xc89a40))
}
