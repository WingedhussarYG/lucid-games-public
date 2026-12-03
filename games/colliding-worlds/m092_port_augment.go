package main

// Feature layer over inherited building sets: forecourts, railings, props,
// emblems, statues and corner equipment drawn in the faction's own palette,
// so thin inherited models reach the detail level of the rest of the roster.

var bAugment = map[string]int{
	// value: strength (1 light, 2 medium, 3 heavy)
	"barbarians": 2, "bronzex": 2, "fwc_atlantica": 1, "obsidianguild": 3, "reconcorps": 3,
	"remnant": 3, "resistance": 3, "sn_rebels": 2, "fhb_romulia": 1, "fhb_seonhwan": 1,
	"ironcohort": 2, "krasia": 2, "eltha": 1, "fwc_north": 1, "sn_league": 1,
	"fwc_transylvania": 1, "fwc_aurelian": 1, "fhb_orius": 1, "guard": 1,
}

var bAugStyles = map[string]*bStyle{}

func augStyle(c *SFBCtx) *bStyle {
	key := c.F.Key
	if st := bAugStyles[key]; st != nil {
		return st
	}
	fantasy := len(key) > 4 && (key[:4] == "fhb_" || key[:4] == "fwc_" || key[:4] == "fva_")
	st := &bStyle{era: eSF, roof: rFlat, roof2: rFlat, win: wBand, orn: oAntenna | oDish | oStripes, props: pCrates | pBarrels | pTanks | pVehicle | pCones,
		emblem: emHex, wall: c.Main, wall2: c.Main.Mix(c.Dark, .5), roofC: c.Sec, trim: c.Acc, win2: c.Glow, glow: c.Glow, pave: c.Metal.Mix(hx(0x606060), .5), tall: 1}
	if fantasy {
		st.era, st.roof, st.roof2, st.win = eGothic, rGable, rHip, wArch
		st.orn = oBanners | oLantern | oStatue
		st.props = pCrates | pBarrels | pPots | pTrees
		st.emblem = emShield
	}
	if st.trim == (RGB{}) {
		st.trim = hx(0xd8b048)
	}
	if st.wall == (RGB{}) {
		st.wall = hx(0x9a9a9a)
	}
	ems := []int{emHex, emStar, emWing, emEye, emSun, emShield, emClaw, emCrown, emGear, emTriad, emMoon}
	h := uint32(0)
	for _, ch := range key {
		h = h*131 + uint32(ch)
	}
	st.emblem = ems[h%uint32(len(ems))]
	bAugStyles[key] = st
	return st
}

// portedAugment adds the feature layer to an inherited building model.
func portedAugment(m *Mesh, k BKind, c *SFBCtx) {
	lv := bAugment[c.F.Key]
	if lv == 0 {
		return
	}
	st := augStyle(c)
	am := NewMesh()
	am.Edges = true
	am.SetMat(MatMetal)
	am.ZBuf = m.ZBuf
	p := bPal{pave: st.pave, pave2: st.pave.Scale(.82), wall: st.wall, wall2: st.wall2, roof: st.roofC, roof2: st.roofC.Scale(.8), trim: st.trim, win: st.win2, dark: st.wall2.Scale(.5), wood: hx(0x6a4a30), pc: c.PC}
	g := &bg{bKit: bKit{m: am, p: p, c: c}, st: st, k: k, seed: uint32(k)*2654435761 + 17, age: c.Age}
	switch k {
	case BWall, BPalisade, BGate, BPalGate:
		return
	case BTower, BBombard, BDefInf, BDefVeh, BDefAir:
		g.towerBase()
		for _, cc := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			g.statuette(cc[0]*.22, cc[1]*.22, .0)
		}
		if lv >= 2 {
			g.props(.3, 2)
		}
	case BFarm, BPasture, BFishTrap:
		g.farmExtras()
		g.forecourt(-.47, 7)
		g.fence(-.48, -.48, .48, -.48, 18, st.wall2)
		g.fence(-.48, -.48, -.48, .48, 18, st.wall2)
		if lv >= 2 {
			g.stall(.38, .38)
			g.stall(-.36, .4)
			am.dtBegin(2, DtFacet)
			for i := 0; i < 2; i++ {
				for y := -.42; y < .42; y += .028 {
					am.Cone(.455-float64(i)*.025, y, .0, .04, .011, 4, hx(0x6aa040).Scale(.9+.1*float64(i)))
				}
			}
			for i := 0; i < 3; i++ {
				g.mount(-.3+float64(i)*.14, .3)
			}
		}
		if lv >= 3 {
			g.pens(.1, -.44, .44, -.2)
		}
	default:
		g.forecourt(-.47, 5+2*lv)
		if g.tech() {
			g.rail(-.48, -.48, .48, .48, .0)
		} else {
			g.fence(-.48, -.48, .48, -.48, 16, st.wall2)
			g.fence(-.48, -.48, -.48, .48, 16, st.wall2)
		}
		for y := -.3; y < .35; y += .3 / float64(lv) {
			g.statuette(-.46, y, .0)
			g.statuette(.46, y, .0)
		}
		g.props(.47, 2+lv)
		if lv >= 2 || k == BTownCenter || k == BCastle || k == BWonder {
			for _, x := range []float64{-.43, .43} {
				g.post(x, .43, .22+.04*float64(lv))
			}
		}
		if lv >= 3 {
			g.post(-.43, -.43, .2)
			g.post(.43, -.43, .2)
			g.bannerPair(-.03, -.47, .0, .22)
		}
	}
	g.emblemPlate(0, -.47, .0)
	am.Transform(func(v V3) V3 { return v3(-v.X, -v.Y, v.Z) })
	bFaceMats(am, st)
	s := c.S
	if s <= 0 {
		s = 1
	}
	am.Transform(func(v V3) V3 { return v.Mul(s * 1.02).Add(v3(s/2, s/2, 0)) })
	m.Parts = append(m.Parts, am.Parts...)
}

// post: corner equipment mast (sensor post or banner tower)
func (g *bg) post(x, y, h float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	if g.tech() {
		m.BevelBox(axisFrame(v3(x, y, h*.5)), .02, .02, h*.5, .004, st.wall2, st.wall)
		m.BevelBox(axisFrame(v3(x, y, h+.012)), .03, .03, .012, .004, st.trim, st.wall2)
		m.GlowDot(st.glow, v3(x, y, h+.03), .008)
		m.Rod(v3(x, y, h+.02), v3(x, y, h+.08), .003, .002, 4, st.wall2)
		m.LatheAxis(v3(x, y, h+.05), v3(.5, -.4, .75).Norm(), .015, [][2]float64{{0, .004}, {.5, .02}, {1, .028}}, 10, st.wall, false)
	} else {
		m.Lathe(x, y, 0, h, [][2]float64{{0, .03}, {.1, .024}, {.9, .022}, {1, .03}}, 8, st.wall, true)
		m.Cone(x, y, h, .07, .034, 8, st.roofC)
		g.banner(x, y-.03, h*.4, h*.5, g.c.PC)
	}
}

// emblemPlate: faction emblem on a standing plate at the entrance
func (g *bg) emblemPlate(x, y, z float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	m.Box(x-.04, y-.006, z, x+.04, y+.006, z+.07, st.wall2, st.wall)
	g.emblem(v3(x, y-.007, z+.04), v3(0, -1, 0), .025)
}

// portedWallAugment adds posts, statues and an emblem plate around a wall post.
func portedWallAugment(w *Mesh, f *SFFaction, pc RGB) *Mesh {
	if w == nil || f == nil || bAugment[f.Key] == 0 {
		return w
	}
	c := sfBCtx(f, BWall, pc, 3, 0)
	st := augStyle(c)
	am := NewMesh()
	am.Edges = true
	am.SetMat(MatMetal)
	am.ZBuf = w.ZBuf
	p := bPal{pave: st.pave, pave2: st.pave.Scale(.82), wall: st.wall, wall2: st.wall2, roof: st.roofC, roof2: st.roofC.Scale(.8), trim: st.trim, win: st.win2, dark: st.wall2.Scale(.5), wood: hx(0x6a4a30), pc: pc}
	g := &bg{bKit: bKit{m: am, p: p, c: c}, st: st, k: BWall, seed: 11, age: 3}
	for _, cc := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		g.statuette(cc[0]*.17, cc[1]*.17, 0)
	}
	g.post(-.2, -.2, .16)
	g.post(.2, .2, .16)
	g.emblemPlate(0, -.2, 0)
	g.crates(.15, -.3, 2)
	bFaceMats(am, st)
	am.Transform(func(v V3) V3 { return v.Add(v3(.5, .5, 0)) })
	w.Parts = append(w.Parts, am.Parts...)
	return w
}
