package main

import "math"

// Layout programmes for the faction grammar: keep layouts per era, farm types,
// vehicle bays and heavy works, the giwa roof and the Pan-Asian palace tower.

// giwa: tiled hip roof with raised corners, dancheong band and ridge ends.
func (g *bg) giwa(x0, y0, x1, y1, z, h float64) float64 {
	m, st := g.m, g.st
	cx, cy := (x0+x1)/2, (y0+y1)/2
	w := x1 - x0
	green, red := hx(0x2e8a6e), hx(0xb83a2a)
	if st.era == eCyber {
		green = hx(0x22585a)
	}
	m.dtBegin(2, DtArmor)
	// dancheong band and beam ends under the eaves
	m.Box(x0-.004, y0-.004, z-.022, x1+.004, y1+.004, z, red, green)
	n := maxI(3, int(w/.035))
	for i := 0; i <= n; i++ {
		x := x0 + w*float64(i)/float64(n)
		m.Stud(v3(x, y0-.006, z-.011), v3(0, -1, 0), .006, .006, green.Mix(hx(0xe8e0c0), .3))
		m.Stud(v3(x, y1+.006, z-.011), v3(0, 1, 0), .006, .006, green.Mix(hx(0xe8e0c0), .3))
	}
	m.dtBegin(1, DtFacet)
	o := .025
	m.CurvedHip(x0, y0, x1, y1, z, h, o, st.roofC)
	m.dtBegin(2, DtFacet)
	// tile ribs on the upper slopes
	in := .05
	zl, zr := z+h*.3, z+h
	rib := st.roofC.Scale(.78)
	for i := 1; i < 9; i++ {
		x := cx + (float64(i)/9-.5)*(w-2*in)*.55
		m.Rod(v3(x, y0+in, zl+.003), v3(x, cy, zr+.002), .0025, .0025, 3, rib)
		m.Rod(v3(x, y1-in, zl+.003), v3(x, cy, zr+.002), .0025, .0025, 3, rib)
	}
	// ridge, ridge ends and upturned corner tips
	rl := (w - 2*in) * .45 / 2
	m.Rod(v3(cx-rl, cy, zr+.004), v3(cx+rl, cy, zr+.004), .008, .008, 6, st.roofC.Scale(.6))
	for _, sd := range []float64{-1, 1} {
		m.TubePath([]V3{v3(cx+sd*rl, cy, zr), v3(cx+sd*(rl+.006), cy, zr+.018), v3(cx+sd*(rl-.004), cy, zr+.03)}, .007, .003, 5, st.roofC.Scale(.6))
	}
	lo := o * 1.6
	for _, c := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		px := cx + c[0]*(w/2+lo)
		py := cy + c[1]*((y1-y0)/2+lo)
		m.TubePath([]V3{v3(px, py, z+h*.22), v3(px+c[0]*.012, py+c[1]*.012, z+h*.3), v3(px+c[0]*.016, py+c[1]*.016, z+h*.42)}, .006, .002, 4, st.roofC.Scale(.7))
		if st.era == eCyber {
			m.GlowDot(st.trim, v3(px+c[0]*.016, py+c[1]*.016, z+h*.44), .005)
		} else {
			m.Rod(v3(px, py, z+h*.2), v3(px, py, z+h*.2-.03), .002, .002, 3, hx(0x8a6a30))
			m.GlowDot(st.glow, v3(px, py, z+h*.2-.034), .004)
		}
	}
	return zr
}

// pavilion: red columns and a giwa roof (one or two tiers)
func (g *bg) pavilion(x0, y0, x1, y1, z, h float64, tiers int) float64 {
	m, st := g.m, g.st
	red := hx(0xa8322a)
	m.dtBegin(2, DtArmor)
	m.Box(x0, y0, z, x1, y1, z+.012, st.wall2, st.pave)
	nx := maxI(3, int((x1-x0)/.05))
	for i := 0; i <= nx; i++ {
		x := x0 + .01 + (x1-x0-.02)*float64(i)/float64(nx)
		for _, y := range []float64{y0 + .01, y1 - .01} {
			m.Rod(v3(x, y, z+.012), v3(x, y, z+h), .006, .006, 6, red)
		}
	}
	// lattice doors between the columns
	m.Box(x0+.015, y0+.02, z+.012, x1-.015, y1-.02, z+h, red.Scale(.6), red)
	for i := 0; i < nx; i++ {
		x := x0 + .01 + (x1-x0-.02)*(float64(i)+.5)/float64(nx)
		m.Glow(st.win2.Mix(hx(0xfff0c0), .5), v3(x-.012, y0+.019, z+.03), v3(x+.012, y0+.019, z+.03), v3(x+.012, y0+.019, z+h*.85), v3(x-.012, y0+.019, z+h*.85))
	}
	top := g.giwa(x0, y0, x1, y1, z+h, (y1-y0)*.45)
	if tiers > 1 {
		ix, iy := (x1-x0)*.18, (y1-y0)*.18
		zz := z + h + (y1-y0)*.22
		m.Box(x0+ix, y0+iy, zz, x1-ix, y1-iy, zz+h*.5, red.Scale(.7), red)
		top = g.giwa(x0+ix, y0+iy, x1-ix, y1-iy, zz+h*.5, (y1-y0-2*iy)*.45)
	}
	return top
}

// palaceTower: Pan-Asian League town centre — a stone gate podium carrying a
// two-tier palace hall, framed by neon towers with holo signs.
func (g *bg) palaceTower() {
	m, st := g.m, g.st
	g.ground(.48)
	stone := hx(0x8a8c90)
	m.dtBegin(1, DtArmor)
	m.BevelBox(axisFrame(v3(0, -.05, .04+.075)), .33, .17, .075, .01, stone.Scale(.8), stone)
	m.dtBegin(2, DtArmor)
	for z := .07; z < .18; z += .028 {
		m.Groove(v3(-.3, -.221, z), v3(.3, -.221, z), v3(0, -1, 0), .003, stone.Scale(.7))
	}
	for i := -1; i <= 1; i++ {
		x := float64(i) * .15
		w := .05
		if i == 0 {
			w = .065
		}
		m.Face(hx(0x1a1c20), v3(x-w/2, -.222, .04), v3(x+w/2, -.222, .04), v3(x+w/2, -.222, .1), v3(x, -.222, .125), v3(x-w/2, -.222, .1))
		m.Glow(st.glow, v3(x-w/2, -.223, .04), v3(x+w/2, -.223, .04), v3(x+w/2, -.223, .046), v3(x-w/2, -.223, .046))
	}
	g.pavilion(-.27, -.19, .27, .09, .19, .12, 2)
	// neon towers behind
	for _, p := range [][4]float64{{-.44, .12, -.22, .44}, {.2, .14, .44, .44}} {
		top := g.wing(p[0], p[1], p[2], p[3], .55+.1*(p[0]+.44), rFlat)
		g.antenna((p[0]+p[2])/2, (p[1]+p[3])/2, top)
		g.holoSign(p[0]+.02, p[1]-.004, top-.12)
	}
	g.emblem(v3(0, -.222, .145), v3(0, -1, 0), .03)
	m.dtBegin(2, DtArmor)
	for _, x := range []float64{-.38, .38} {
		// haetae guardian on a plinth with a lantern post behind
		m.Box(x-.025, -.42, .04, x+.025, -.37, .07, stone.Scale(.85), stone)
		dtBlobAt(m, v3(x, -.395, .09), .018, .024, .02, 7, stone.Scale(1.1))
		dtBlobAt(m, v3(x, -.41, .108), .012, .012, .012, 6, stone.Scale(1.1))
		m.Rod(v3(x, -.33, .04), v3(x, -.33, .16), .004, .004, 5, st.wall2)
		m.Glow(st.trim, v3(x-.01, -.334, .12), v3(x+.01, -.334, .12), v3(x+.01, -.334, .16), v3(x-.01, -.334, .16))
	}
	g.stairs(0, -.22, .08)
	g.props(.46, 4)
}

// holoSign: vertical neon sign plate with glyph bars
func (g *bg) holoSign(x, y, z float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	m.Box(x-.004, y-.02, z-.12, x+.004, y, z, st.wall2, st.wall2)
	cols := []RGB{st.trim, st.glow, hx(0xffd040)}
	for j := 0; j < 5; j++ {
		zz := z - .11 + float64(j)*.022
		c := cols[j%3]
		m.Glow(c, v3(x-.0045, y-.016, zz), v3(x-.0045, y-.004, zz), v3(x-.0045, y-.004, zz+.014), v3(x-.0045, y-.016, zz+.014))
	}
}

// courtyard: main hall at the back, flanking halls, gatehouse and court walls
func (g *bg) courtyard() {
	m, st := g.m, g.st
	g.ground(.48)
	hMain := (.36 + .05*float64(g.age)) * map[bool]float64{true: 1.2, false: 1}[g.k == BWonder || g.k == BCastle]
	top := g.wing(-.3, .08, .3, .42, hMain*.75, st.roof)
	g.wing(-.46, -.3, -.26, .06, hMain*.45, st.roof2)
	g.wing(.26, -.3, .46, .06, hMain*.45, st.roof2)
	g.wing(-.13, -.47, .13, -.33, hMain*.42, st.roof)
	// court walls
	m.dtBegin(2, DtArmor)
	wh := .04 + .07*st.tall
	for _, b := range [][4]float64{{-.46, -.47, -.13, -.44}, {.13, -.47, .46, -.44}, {-.47, -.44, -.44, -.3}, {.44, -.44, .47, -.3}} {
		m.Box(b[0], b[1], .04, b[2], b[3], wh, st.wall2, st.wall)
		m.Box(b[0]-.004, b[1]-.004, wh, b[2]+.004, b[3]+.004, wh+.01, st.roofC, st.roofC)
	}
	// court centre feature
	switch {
	case st.orn&oStatue != 0:
		m.Box(-.04, -.16, .04, .04, -.08, .07, st.wall2, st.wall)
		m.Lathe(0, -.12, .07, .1, [][2]float64{{0, .016}, {.3, .02}, {.7, .013}, {.85, .008}, {1, .01}}, 8, st.trim, true)
		dtBlobAt(m, v3(0, -.12, .18), .012, .012, .014, 6, st.trim)
	case st.orn&oBrazier != 0:
		m.Lathe(0, -.12, .04, .08, [][2]float64{{0, .03}, {.5, .015}, {.8, .035}, {1, .04}}, 10, st.wall2, true)
		dtBlobAt(m, v3(0, -.12, .13), .028, .028, .035, 7, st.glow)
		phGlowLast(m, 50)
	default:
		m.Lathe(0, -.12, .04, .02, [][2]float64{{0, .07}, {1, .07}}, 14, st.wall2, true)
		m.Lathe(0, -.12, .06, .002, [][2]float64{{0, .06}, {1, .06}}, 14, hx(0x3a7aa0), true)
		m.Lathe(0, -.12, .04, .1, [][2]float64{{0, .012}, {.8, .008}, {1, .02}}, 8, st.trim, true)
	}
	g.emblem(v3(0, .079, .04+hMain*.75*st.tall*.6), v3(0, -1, 0), .05)
	g.antenna(.18, .3, top)
	g.bannerPair(-.08, -.5, .04, .2)
	g.props(.46, 3)
	if g.k == BWonder || g.k == BCastle {
		for _, x := range []float64{-.4, .4} {
			g.roundTower(x, .38, .04, hMain*st.tall, .06, st.wall, st.roofC, st.orn&oCrenel != 0, .1)
		}
	}
}

// towerCluster: podium with a central tower and satellite spires
func (g *bg) towerCluster() {
	m, st := g.m, g.st
	g.ground(.48)
	big := g.k == BWonder || g.k == BCastle
	hMain := .55 + .06*float64(g.age)
	if big {
		hMain += .15
	}
	pod := g.wing(-.42, -.34, .42, .36, .12, rFlat)
	g.z0 = pod - .04
	top := g.wing(-.15, -.1, .15, .22, hMain, st.roof)
	g.wing(-.38, .06, -.2, .3, hMain*.55, st.roof2)
	g.wing(.2, .06, .38, .3, hMain*.62, st.roof2)
	g.wing(-.38, -.3, -.22, -.12, hMain*.35, st.roof)
	g.z0 = 0
	// sky bridges
	m.dtBegin(2, DtArmor)
	zb := pod + hMain*st.tall*.42
	m.Box(-.2, .13, zb, -.15, .19, zb+.03, st.wall2, st.wall)
	m.Box(.15, .13, zb+.02, .2, .19, zb+.05, st.wall2, st.wall)
	m.Glow(st.win2, v3(-.2, .129, zb+.01), v3(-.15, .129, zb+.01), v3(-.15, .129, zb+.02), v3(-.2, .129, zb+.02))
	g.emblem(v3(0, -.101, pod+hMain*st.tall*.7), v3(0, -1, 0), .055)
	g.antenna(.05, .1, top)
	g.bannerPair(-.1, -.36, pod, .16)
	if st.orn&oNeon != 0 {
		g.holoSign(.32, -.344, pod+.2)
	}
	// landing pad on the podium
	m.dtBegin(2, DtFacet)
	m.Lathe(.28, -.2, pod, .006, [][2]float64{{0, .08}, {1, .08}}, 16, st.wall2.Scale(.8), true)
	m.Torus(v3(.28, -.2, pod+.007), v3(0, 0, 1), .065, .004, 16, 3, st.trim)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		m.GlowDot(st.glow, v3(.28+.075*math.Cos(a), -.2+.075*math.Sin(a), pod+.008), .004)
	}
	g.stairs(0, -.35, .12)
	g.rail(-.42, -.34, .42, .36, pod)
	g.props(.47, 3)
}

// ringKeep: central dome with pods around it, linked by tubes
func (g *bg) ringKeep() {
	m, st := g.m, g.st
	g.ground(.48)
	big := g.k == BWonder || g.k == BCastle
	hMain := .4 + .05*float64(g.age)
	if big {
		hMain += .12
	}
	top := g.wing(-.19, -.19, .19, .19, hMain, st.roof)
	n := 5
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + math.Pi/2 + math.Pi/float64(n)
		x, y := .34*math.Cos(a), .34*math.Sin(a)
		r := .09 + .02*float64(i%2)
		g.wing(x-r, y-r, x+r, y+r, hMain*(.35+.12*float64(i%3)), st.roof2)
		m.dtBegin(2, DtArmor)
		if st.era == eTribal {
			m.Rod(v3(x*.55, y*.55, .06), v3(x*.8, y*.8, .06), .008, .008, 5, hx(0x8a6a40))
		} else {
			m.Tube(v3(x*.5, y*.5, .08), v3(x*.78, y*.78, .08), .02, 8, st.wall2)
			m.Torus(v3(x*.64, y*.64, .08), v3(x, y, 0).Norm(), .022, .004, 8, 3, st.trim)
		}
	}
	if st.era == eTribal {
		g.totem(0, -.4, .3)
		g.totem(-.12, -.42, .22)
	}
	g.emblem(v3(0, -.2, .04+hMain*st.tall*.55), v3(0, -1, 0), .05)
	g.antenna(.05, .05, top)
	g.bannerPair(.15, -.44, .04, .2)
	g.props(.47, 3)
}

func (g *bg) totem(x, y, h float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	m.Lathe(x, y, .04, h, [][2]float64{{0, .022}, {1, .018}}, 8, hx(0x8a5a34), true)
	for j := 0; j < 3; j++ {
		z := .07 + h*float64(j)/3.5
		dtBlobAt(m, v3(x, y-.01, z), .026, .022, .03, 7, []RGB{st.trim, hx(0xd8a040), hx(0xb83a2a)}[j])
		m.GlowDot(hx(0xf0e8d0), v3(x-.009, y-.03, z+.008), .004)
		m.GlowDot(hx(0xf0e8d0), v3(x+.009, y-.03, z+.008), .004)
	}
	for _, sd := range []float64{-1, 1} {
		m.Face(st.trim, v3(x, y, .04+h*.88), v3(x+sd*.07, y, .04+h*.95), v3(x+sd*.06, y, .04+h*.82))
	}
}

// stepped: terraced ziggurat with a shrine on top
func (g *bg) stepped() {
	m, st := g.m, g.st
	g.ground(.48)
	big := g.k == BWonder || g.k == BCastle
	n := 3
	if big {
		n = 4
	}
	z := .04
	for i := 0; i < n; i++ {
		s := .42 - float64(i)*.09
		hh := .07 * st.tall
		m.dtBegin(1, DtArmor)
		m.BevelBox(axisFrame(v3(0, .02, z+hh/2)), s, s*.9, hh/2, .006, st.wall2, st.wall)
		m.dtBegin(2, DtArmor)
		m.Box(-s-.004, .02-s*.9-.004, z+hh-.01, s+.004, .02+s*.9+.004, z+hh, st.trim, st.trim)
		for x := -s + .03; x < s; x += .06 {
			m.Groove(v3(x, .02-s*.9-.001, z+.01), v3(x, .02-s*.9-.001, z+hh-.015), v3(0, -1, 0), .004, st.wall2)
		}
		if st.orn&oRunes != 0 || st.orn&oPipes != 0 {
			for x := -s + .05; x < s; x += .1 {
				m.GlowDot(st.glow, v3(x, .02-s*.9-.002, z+hh*.5), .006)
			}
		}
		z += hh
	}
	// central stairway
	m.dtBegin(2, DtArmor)
	for i := 0; i < 8; i++ {
		zz := .04 + (z-.04)*float64(i)/8
		y := .02 - .42*.9 + float64(i)*(.42*.9-.15)/8
		m.Box(-.05, y-.02, zz, .05, y+.02, zz+(z-.04)/8, st.wall2, st.pave)
	}
	top := g.wing(-.12, -.06, .12, .14, .16, st.roof2)
	_ = top
	g.z0 = z - .04
	t := g.wing(-.1, -.05, .1, .12, .16, st.roof2)
	g.z0 = 0
	g.antenna(.0, .04, t)
	for _, x := range []float64{-.34, .34} {
		m.dtBegin(1, DtArmor)
		m.Prism(x, -.38, .04, .26*st.tall, .022, 4, st.wall2)
		m.Pyramid(x-.024, -.404, x+.024, -.356, .04+.26*st.tall, .04, st.trim)
		m.GlowDot(st.glow, v3(x, -.403, .04+.2*st.tall), .006)
	}
	g.emblem(v3(0, .02-.42*.9-.002, .04+.035), v3(0, -1, 0), .03)
	for i := 1; i < n; i++ {
		s := .42 - float64(i)*.09
		zz := .04 + float64(i)*.07*st.tall
		for _, c := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}, {-1, 0}, {1, 0}, {0, 1}} {
			g.statuette(c[0]*(s-.02), .02+c[1]*(s*.9-.02), zz)
		}
	}
	g.props(.47, 3)
}

// ---------------------------------------------------------------- farms

func (g *bg) farmBase() {
	m := g.m
	m.dtBegin(1, DtFacet)
	m.BevelBox(axisFrame(v3(0, 0, .02)), .48, .48, .02, .006, hx(0x5a4630), hx(0x6a5434))
}

func (g *bg) paddy() {
	m, st := g.m, g.st
	g.farmBase()
	water := hx(0x4a8aa0)
	for j := 0; j < 3; j++ {
		for i := 0; i < 3; i++ {
			x0, y0 := -.46+float64(i)*.2, -.46+float64(j)*.3
			m.dtBegin(2, DtFacet)
			m.Box(x0, y0, .04, x0+.19, y0+.28, .05, hx(0x6a5434), hx(0x7a6a44))
			m.Box(x0+.012, y0+.012, .05, x0+.178, y0+.268, .052, water, water.Mix(hx(0xb0e0f0), float64((i+j)%2)*.2))
			for yy := y0 + .03; yy < y0+.26; yy += .035 {
				for xx := x0 + .025; xx < x0+.17; xx += .03 {
					m.Cone(xx, yy, .052, .03, .006, 3, hx(0x7ab048))
				}
			}
		}
	}
	g.wing(.18, .14, .46, .44, .16, rCurve)
	m.dtBegin(2, DtArmor)
	for i := 0; i < 3; i++ {
		x := .22 + float64(i)*.08
		m.Lathe(x, -.3, .04, .1, [][2]float64{{0, .03}, {.6, .03}, {1, .002}}, 9, hx(0xd8c070), true)
	}
	// scarecrow and water wheel
	m.Rod(v3(-.06, -.05, .05), v3(-.06, -.05, .14), .004, .004, 4, hx(0x6a4a2a))
	m.Rod(v3(-.09, -.05, .12), v3(-.03, -.05, .12), .003, .003, 4, hx(0x6a4a2a))
	m.Cone(-.06, -.05, .14, .03, .025, 8, hx(0xd8c070))
	m.Wheel(Frame{v3(.15, -.1, .1), V3{0, 1, 0}, V3{1, 0, 0}, V3{0, 0, 1}}, v3(0, 0, 0), .06, .015, 12, hx(0x7a5a3a), hx(0x5a4028))
	g.emblem(v3(.32, .139, .14), v3(0, -1, 0), .035)
	_ = st
}

func (g *bg) hydro() {
	m, st := g.m, g.st
	g.farmBase()
	glass := st.glow.Mix(hx(0xe8f4f8), .55)
	if (g.fhash()>>3)%2 == 1 {
		// dome pods on a grid with feed pipes
		for j := 0; j < 3; j++ {
			for i := 0; i < 3; i++ {
				x, y := -.36+float64(i)*.2, -.36+float64(j)*.2
				if i == 2 && j == 2 {
					continue
				}
				m.dtBegin(1, DtArmor)
				m.Lathe(x, y, .04, .03, [][2]float64{{0, .085}, {1, .08}}, 14, st.wall2, true)
				m.Dome(x, y, .07, .078, .07, 14, glass)
				m.dtBegin(2, DtArmor)
				m.Torus(v3(x, y, .07), v3(0, 0, 1), .08, .004, 14, 3, st.trim)
				for k := 0; k < 5; k++ {
					a := float64(k) / 5 * 2 * math.Pi
					dtBlobAt(m, v3(x+.04*math.Cos(a), y+.04*math.Sin(a), .085), .016, .016, .016, 5, hx(0x6ac04a))
				}
				m.Rod(v3(x+.08, y, .05), v3(x+.12, y, .05), .006, .006, 5, st.wall2)
				m.Rod(v3(x, y+.08, .05), v3(x, y+.12, .05), .006, .006, 5, st.wall2)
			}
		}
		top := g.wing(.22, .14, .46, .44, .2, rFlat)
		g.antenna(.34, .29, top)
		g.emblem(v3(.34, .139, .17), v3(0, -1, 0), .035)
		return
	}
	for i := 0; i < 4; i++ {
		y := -.38 + float64(i)*.19
		m.dtBegin(1, DtArmor)
		m.Box(-.44, y-.07, .04, .14, y+.07, .06, st.wall2, st.wall)
		m.LatheAxis(v3(-.44, y, .06), v3(1, 0, 0), .58, [][2]float64{{0, .065}, {1, .065}}, 10, glass, true)
		m.dtBegin(2, DtArmor)
		for x := -.42; x < .14; x += .07 {
			m.Torus(v3(x, y, .06), v3(1, 0, 0), .066, .003, 10, 3, st.wall2)
		}
		for x := -.4; x < .12; x += .035 {
			dtBlobAt(m, v3(x, y-.025, .075), .012, .012, .012, 5, hx(0x6ac04a))
			dtBlobAt(m, v3(x, y+.025, .075), .012, .012, .012, 5, hx(0x6ac04a))
		}
		m.Glow(st.glow, v3(-.44, y-.071, .045), v3(.14, y-.071, .045), v3(.14, y-.071, .052), v3(-.44, y-.071, .052))
	}
	top := g.wing(.2, .08, .46, .44, .2, rFlat)
	g.antenna(.33, .26, top)
	m.dtBegin(2, DtArmor)
	for i := 0; i < 2; i++ {
		x := .26 + float64(i)*.11
		m.Lathe(x, -.28, .04, .22, [][2]float64{{0, .045}, {.9, .045}, {1, .02}}, 12, st.wall, true)
		m.Torus(v3(x, -.28, .2), v3(0, 0, 1), .046, .004, 12, 3, st.trim)
		m.Rod(v3(x, -.235, .1), v3(x, -.12, .1), .006, .006, 5, st.wall2)
	}
	g.emblem(v3(.33, .079, .17), v3(0, -1, 0), .035)
}

func (g *bg) roundField() {
	m, st := g.m, g.st
	g.farmBase()
	crop := hx(0x6aa040)
	if st.era == eOrganic {
		crop = st.wall.Mix(st.glow, .3)
	}
	m.dtBegin(2, DtFacet)
	for ring := 0; ring < 3; ring++ {
		m.Torus(v3(-.06, -.06, .042), v3(0, 0, 1), .12+float64(ring)*.11, .035, 24, 3, hx(0x4a3a24))
	}
	for ring := 0; ring < 6; ring++ {
		r0 := .1 + float64(ring)*.055
		n := 10 + ring*5
		for i := 0; i < n; i++ {
			a := (float64(i) + .5*float64(ring%2)) / float64(n) * 2 * math.Pi
			x, y := r0*math.Cos(a)-.06, r0*math.Sin(a)-.06
			m.dtBegin(2, DtFacet)
			if st.era == eOrganic {
				dtBlobAt(m, v3(x, y, .06), .025, .025, .03, 6, crop.Scale(.9+.2*float64(i%2)))
			} else {
				m.Cone(x, y, .04, .06, .02, 5, crop.Scale(.9+.2*float64(i%2)))
			}
		}
	}
	if st.era == eTribal {
		g.totem(-.06, -.06, .26)
	} else {
		m.dtBegin(1, DtFacet)
		dtBlobAt(m, v3(-.06, -.06, .08), .06, .06, .06, 9, st.roofC)
		phGlowLast(m, 20)
	}
	r := .09
	g.wing(.38-r, .38-r, .38+r*.8, .38+r*.8, .16, st.roof)
	g.farmExtras()
	if st.era == eTribal {
		g.totem(.42, .2, .2)
		g.dino(.3, -.12, .8)
		g.palm(-.42, .42, .2)
	}
	m.dtBegin(2, DtArmor)
	for i := 0; i < 3; i++ {
		x := .25 + float64(i)*.07
		m.Lathe(x, -.38, .04, .07, [][2]float64{{0, .02}, {.5, .03}, {1, .015}}, 8, hx(0xb86a3a), true)
	}
}

// ---------------------------------------------------------------- works

// vehicleBay: unit factory with garage bays and an assembly apron
func (g *bg) vehicleBay() {
	m, st := g.m, g.st
	if !g.tech() {
		// stable: long hall, paddock and hay
		g.wing(-.42, .06, .42, .38, .2, st.roof)
		g.pens(-.44, -.44, .16, -.04)
		m.dtBegin(2, DtFacet)
		for i := 0; i < 4; i++ {
			dtBlobAt(m, v3(.24+.06*float64(i%2), -.32+.06*float64(i), .07), .03, .03, .028, 7, hx(0xd8c060))
		}
		g.wing(.2, -.2, .42, .02, .14, st.roof2)
		for i := 0; i < 3; i++ {
			g.mount(-.34+float64(i)*.17, -.28+.05*float64(i%2))
		}
		m.dtBegin(2, DtArmor)
		m.Box(-.42, -.1, .04, -.2, -.07, .07, hx(0x6a4a30), hx(0x4a7aa0))
		return
	}
	top := g.wing(-.44, .0, .44, .4, .24, st.roof2)
	for i := 0; i < 3; i++ {
		g.hangarDoor(-.29+float64(i)*.29, .0, .2, .15)
	}
	g.chimney(.36, .32, top, .12)
	// apron with a finished vehicle and service gantry
	m.dtBegin(2, DtFacet)
	for x := -.4; x < .4; x += .1 {
		m.Groove(v3(x, -.2, .046), v3(x+.05, -.2, .046), v3(0, 0, 1), .005, hx(0xe8c020))
	}
	g.bigVehicle(-.12, -.3)
	m.dtBegin(2, DtArmor)
	for _, x := range []float64{-.26, .02} {
		m.Rod(v3(x, -.4, .04), v3(x, -.4, .2), .006, .006, 4, hx(0xd8a830))
		m.Rod(v3(x, -.2, .04), v3(x, -.2, .2), .006, .006, 4, hx(0xd8a830))
	}
	m.Rod(v3(-.26, -.4, .2), v3(.02, -.4, .2), .006, .006, 4, hx(0xd8a830))
	m.Rod(v3(-.26, -.2, .2), v3(.02, -.2, .2), .006, .006, 4, hx(0xd8a830))
	g.antenna(-.3, .25, top)
	m.Lathe(.32, -.3, .04, .12, [][2]float64{{0, .05}, {.9, .05}, {1, .03}}, 12, st.wall2.Mix(st.trim, .2), true)
	g.forecourt(-.47, 5)
	g.track(-.44, -.12, .44)
}

func (g *bg) bigVehicle(x, y float64) {
	m, st := g.m, g.st
	m.dtBegin(1, DtArmor)
	body := st.wall.Mix(g.c.PC, .25)
	m.BevelBox(axisFrame(v3(x, y, .075)), .08, .045, .022, .008, st.wall2, body)
	for _, sd := range []float64{-1, 1} {
		m.BevelBox(axisFrame(v3(x, y+sd*.05, .06)), .085, .012, .016, .004, hx(0x2a2a2a), hx(0x3a3a3a))
		for i := 0; i < 4; i++ {
			m.Wheel(Frame{v3(x-.06+float64(i)*.04, y+sd*.062, .058), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, v3(0, 0, 0), .014, .004, 8, hx(0x3a3a3a), hx(0x7a7a7a))
		}
	}
	m.Cylinder(x+.01, y, .097, .02, .035, 10, body)
	m.Tube(v3(x+.03, y, .108), v3(x+.13, y, .108), .007, 8, st.wall2)
	m.GlowDot(st.glow, v3(x-.04, y-.046, .08), .005)
}

// heavyWorks: big hangar with a giant door, crane and an exhibit
func (g *bg) heavyWorks() {
	m, st := g.m, g.st
	if !g.tech() {
		// timber siege workshop with a trebuchet frame
		top := g.wing(-.42, .02, .3, .42, .26, st.roof)
		g.chimney(.2, .3, top, .12)
		m.dtBegin(2, DtArmor)
		wood := hx(0x7a5634)
		x, y := .1, -.25
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(x-.08, y+sd*.05, .04), v3(x, y+sd*.05, .22), .007, .007, 5, wood)
			m.Rod(v3(x+.08, y+sd*.05, .04), v3(x, y+sd*.05, .22), .007, .007, 5, wood)
			m.Rod(v3(x-.1, y+sd*.05, .045), v3(x+.1, y+sd*.05, .045), .008, .008, 5, wood)
		}
		m.Rod(v3(x, y-.06, .22), v3(x, y+.06, .22), .006, .006, 5, wood)
		m.Rod(v3(x-.18, y, .1), v3(x+.08, y, .3), .006, .004, 5, wood)
		m.Box(x+.05, y-.025, .2, x+.1, y+.025, .25, st.wall2, hx(0x6a6a6a))
		g.crates(-.3, -.35, 4)
		g.wing(.32, .08, .46, .4, .16, st.roof2)
		for j := 0; j < 3; j++ {
			for i := 0; i < 4-j; i++ {
				yy := .02 - float64(i)*.04 - float64(j)*.02
				m.Rod(v3(-.42, yy, .06+float64(j)*.035), v3(-.18, yy, .06+float64(j)*.035), .017, .017, 7, wood)
			}
		}
		// ram on wheels
		m.Rod(v3(.22, -.42, .1), v3(.42, -.42, .1), .02, .018, 8, wood.Scale(.8))
		m.Cone(.42, -.42, .085, .03, .022, 8, hx(0x5a5a60))
		for _, xx := range []float64{.26, .38} {
			for _, sd := range []float64{-1, 1} {
				m.Wheel(Frame{v3(xx, -.42+sd*.04, .07), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, v3(0, 0, 0), .028, .008, 10, wood, wood.Scale(.7))
			}
		}
		m.Face(st.roofC, v3(.2, -.47, .14), v3(.42, -.47, .14), v3(.42, -.42, .2), v3(.2, -.42, .2))
		m.Face(st.roofC, v3(.42, -.37, .14), v3(.2, -.37, .14), v3(.2, -.42, .2), v3(.42, -.42, .2))
		g.fence(-.47, -.47, .47, -.47, 16, st.wall2)
		g.fence(-.47, -.47, -.47, .0, 9, st.wall2)
		g.forecourt(-.43, 5)
		g.barrels(-.08, -.4, 4)
		g.crates(.0, .0, 3)
		return
	}
	switch g.heavyVariant() {
	case 1:
		g.sawPlant()
		return
	case 2:
		g.gantryYard()
		return
	case 3:
		g.domeHall()
		return
	case 4:
		g.hivePit()
		return
	case 5:
		g.crystalForge()
		return
	case 6:
		g.hiveHall()
		return
	}
	// arched hangar
	m.dtBegin(1, DtArmor)
	h := .34 * st.tall
	m.Box(-.42, -.12, .04, .42, .44, .04+h*.5, st.wall2, st.wall)
	m.LatheAxis(v3(-.42, .16, .04+h*.5), v3(1, 0, 0), .84, [][2]float64{{0, .28}, {1, .28}}, 16, st.roofC, true)
	m.Box(-.43, -.13, .02, .43, .45, .04+h*.5-.001, st.wall2, st.wall)
	m.dtBegin(2, DtArmor)
	for x := -.4; x <= .41; x += .1 {
		m.Torus(v3(x, .16, .04+h*.5), v3(1, 0, 0), .282, .005, 16, 3, st.wall2)
	}
	g.hangarDoor(0, -.13, .44, h*.75/st.tall)
	g.crane(.34, -.3, .34)
	g.facade(-.42, -.12, .42, .44, .04, .04+h*.5)
	if g.c.F.Key == "cw_panasia" {
		g.robot(-.2, -.3)
		g.holoSign(.3, -.135, .3)
	} else {
		g.bigVehicle(-.18, -.32)
	}
	g.antenna(.3, .3, .04+h*.5+.28)
	g.annex()
	g.forecourt(-.47, 7)
	g.rail(-.47, -.47, .47, .47, .04)
	ct := g.wing(-.46, -.46, -.32, -.32, .34, rFlat)
	g.antenna(-.39, -.39, ct)
	g.track(-.44, -.2, .44)
	for x := -.36; x < .38; x += .12 {
		m.Box(x-.025, .1, .04+h*.5+.26, x+.025, .2, .04+h*.5+.3, st.wall2, st.wall)
		m.Glow(st.win2, v3(x-.02, .099, .04+h*.5+.265), v3(x+.02, .099, .04+h*.5+.265), v3(x+.02, .099, .04+h*.5+.295), v3(x-.02, .099, .04+h*.5+.295))
	}
}

// ---------------------------------------------------------------- barracks

// barracks: four compositions chosen per faction so halls never repeat
func (g *bg) barracks() {
	m, st := g.m, g.st
	h := uint32(0)
	for _, ch := range g.c.F.Key {
		h = h*31 + uint32(ch)
	}
	switch h % 4 {
	case 0: // L-shape with drill yard
		top := g.wing(-.36, -.08, .36, .3, .3, st.roof)
		g.wing(-.36, -.32, -.1, -.08, .2, st.roof2)
		g.yard(.08, -.3, .3)
		g.antenna(.2, .15, top)
	case 1: // U-shape around a parade court with a flag mast
		top := g.wing(-.38, .14, .38, .4, .28, st.roof)
		g.wing(-.38, -.36, -.18, .14, .2, st.roof2)
		g.wing(.18, -.36, .38, .14, .2, st.roof2)
		m.dtBegin(2, DtArmor)
		m.Rod(v3(0, -.12, .04), v3(0, -.12, .34), .005, .004, 5, st.wall2)
		g.banner(0, -.12, .2, .14, g.c.PC)
		g.antenna(-.2, .27, top)
	case 2: // twin blocks joined by a gatehouse bridge
		g.wing(-.4, -.2, -.1, .38, .32, st.roof)
		g.wing(.1, -.2, .4, .38, .32, st.roof)
		g.z0 = .16
		g.wing(-.1, -.02, .1, .2, .1, st.roof2)
		g.z0 = 0
		g.yard(0, -.34, .3)
	default: // tall drill tower with low quarters
		top := g.wing(-.38, .0, .1, .38, .22, st.roof2)
		t := g.wing(.14, .08, .36, .32, .46, st.roof)
		g.yard(-.15, -.28, .3)
		g.antenna(.25, .2, t)
		_ = top
	}
}

// ---------------------------------------------------------------- towers

func (g *bg) pagoda(h float64) {
	m, st := g.m, g.st
	n := 3 + g.age/2
	z := .04
	m.dtBegin(1, DtArmor)
	m.BevelBox(axisFrame(v3(0, 0, .07)), .16, .16, .03, .006, st.wall2, hx(0x8a8c90))
	z = .1
	for i := 0; i < n; i++ {
		s := .12 - float64(i)*.016
		hh := h * st.tall / float64(n) * .55
		m.dtBegin(1, DtArmor)
		wall := hx(0xa8322a)
		if st.era == eCyber {
			wall = st.wall
		}
		m.Box(-s, -s, z, s, s, z+hh, wall.Scale(.7), wall)
		m.dtBegin(2, DtArmor)
		for _, sd := range []float64{-1, 1} {
			m.Glow(st.win2, v3(-s*.4, sd*s*1.01, z+hh*.25), v3(s*.4, sd*s*1.01, z+hh*.25), v3(s*.4, sd*s*1.01, z+hh*.8), v3(-s*.4, sd*s*1.01, z+hh*.8))
			m.Glow(st.win2, v3(sd*s*1.01, -s*.4, z+hh*.25), v3(sd*s*1.01, s*.4, z+hh*.25), v3(sd*s*1.01, s*.4, z+hh*.8), v3(sd*s*1.01, -s*.4, z+hh*.8))
		}
		top := g.giwa(-s-.01, -s-.01, s+.01, s+.01, z+hh, s*.55)
		z = top - s*.3
	}
	m.dtBegin(2, DtArmor)
	m.Rod(v3(0, 0, z), v3(0, 0, z+.1), .005, .002, 5, st.trim)
	for j := 0; j < 4; j++ {
		m.Torus(v3(0, 0, z+.02+float64(j)*.018), v3(0, 0, 1), .012-float64(j)*.002, .003, 8, 3, st.trim)
	}
	if st.era == eCyber {
		g.holoSign(.13, -.13, .1+h*.45)
		g.turretHead(0, 0, z+.1)
	}
}

func (g *bg) stiltTower(h float64) {
	m, st := g.m, g.st
	wood := hx(0x7a5634)
	if st.era == eSnow {
		wood = hx(0x6a5038)
	}
	H := h * st.tall * .8
	m.dtBegin(2, DtArmor)
	for _, p := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Rod(v3(p[0]*.16, p[1]*.16, .04), v3(p[0]*.09, p[1]*.09, .04+H), .014, .011, 6, wood)
	}
	for k := 1; k < 4; k++ {
		z := .04 + H*float64(k)/4
		s := .16 - .07*float64(k)/4
		q := []V3{v3(-s, -s, z), v3(s, -s, z), v3(s, s, z), v3(-s, s, z)}
		for i := 0; i < 4; i++ {
			m.Rod(q[i], q[(i+1)%4], .006, .006, 4, wood.Scale(.85))
			m.Rod(q[i], q[(i+1)%4].Add(v3(0, 0, -H/4)), .004, .004, 4, wood.Scale(.8))
		}
	}
	// ladder
	for z := .06; z < .04+H; z += .03 {
		m.Rod(v3(-.03, -.16+(z/(H+.04))*.07, z), v3(.03, -.16+(z/(H+.04))*.07, z), .003, .003, 3, wood)
	}
	m.dtBegin(1, DtArmor)
	m.Box(-.13, -.13, .04+H, .13, .13, .04+H+.02, wood.Scale(.8), wood)
	g.z0 = H
	top := g.wing(-.1, -.1, .1, .1, .1, st.roof)
	g.z0 = 0
	if st.orn&oSkull != 0 {
		dtBlobAt(m, v3(0, -.13, .04+H-.01), .02, .016, .02, 6, hx(0xe8e0cc))
	}
	if st.orn&oBrazier != 0 || st.orn&oLantern != 0 {
		dtBlobAt(m, v3(.12, -.12, .04+H+.04), .014, .014, .02, 6, st.glow)
		phGlowLast(m, 50)
	}
	_ = top
}

func (g *bg) obeliskTower(h float64) {
	m, st := g.m, g.st
	H := h * st.tall
	m.dtBegin(1, DtArmor)
	m.BevelBox(axisFrame(v3(0, 0, .07)), .17, .17, .03, .008, st.wall2, st.wall)
	m.Loft([]float64{.1, .1 + H}, [][][2]float64{secRect(.24, .24, 0), secRect(.15, .15, 0)}, st.wall, true)
	m.dtBegin(2, DtArmor)
	for k := 0; k < 5; k++ {
		z := .14 + H*float64(k)/5.5
		s := .12 - .045*float64(k)/5
		m.Box(-s-.006, -s-.006, z, s+.006, s+.006, z+.01, st.trim, st.trim)
		m.GlowDot(st.glow, v3(0, -s-.007, z+.04), .007)
		m.GlowDot(st.glow, v3(-s-.007, 0, z+.04), .007)
	}
	top := .1 + H
	m.Pyramid(-.085, -.085, .085, .085, top, .1, st.roofC)
	m.dtBegin(2, DtArmor)
	for _, p := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Cone(p[0]*.08, p[1]*.08, top, .06, .012, 5, st.trim)
	}
	g.turretHead(0, 0, top+.02)
}

// ---------------------------------------------------------------- walls

// wallRun draws an era-specific wall run from the post towards (x1,y1); false
// means the default masonry run is used.
func (g *bg) wallRun(x1, y1, ox, oy, h float64) bool {
	m, st := g.m, g.st
	L := math.Hypot(x1, y1)
	dx, dy := x1/L, y1/L
	switch st.era {
	case eHive:
		m.dtBegin(1, DtArmor)
		for i := 0; i < 7; i++ {
			t := (float64(i) + .5) / 7 * L
			hh := h * (.8 + .2*float64(i%2))
			m.Lathe(dx*t+ox*.3*float64(i%2*2-1), dy*t+oy*.3*float64(i%2*2-1), 0, hh, [][2]float64{{0, .048}, {1, .045}}, 6, st.wall.Scale(.92+.08*float64(i%2)), true)
			m.Torus(v3(dx*t, dy*t, hh*.5), v3(0, 0, 1), .046, .004, 6, 3, st.trim)
			m.Lathe(dx*t, dy*t, hh, .006, [][2]float64{{0, .042}, {1, .042}}, 6, st.glow, true)
			phGlowLast(m, 30)
			m.Lathe(dx*t+ox*.55, dy*t+oy*.55, 0, hh*.95, [][2]float64{{0, .008}, {1, .008}}, 6, st.wall2, true)
		}
		return true
	case eCottage:
		m.dtBegin(1, DtArmor)
		m.OBox(v3(x1/2, y1/2, h*.3), v3(dx, dy, 0), L/2, .06, h*.3, st.wall2, st.wall)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 14; i++ {
			t := (float64(i) + .5) / 14 * L
			for _, sd := range []float64{-1, 1} {
				dtBlobAt(m, v3(dx*t+ox*.67*sd, dy*t+oy*.67*sd, .03+h*.5*g.rnd()), .014, .006, .01, 5, st.wall.Scale(.8+.3*g.rnd()))
			}
		}
		for i := 0; i < 6; i++ {
			t := (float64(i) + .5) / 6 * L
			dtBlobAt(m, v3(dx*t, dy*t, h*.66), .05, .05, .04, 7, hx(0x4a7a34))
		}
		return true
	case eTribal, eWood:
		wood := hx(0x7a5634)
		if st.era == eWood {
			wood = st.wall2.Mix(wood, .5)
		}
		m.dtBegin(1, DtArmor)
		n := 13
		for i := 0; i < n; i++ {
			t := (float64(i) + .5) / float64(n) * L
			hh := h * (.9 + .15*float64((i*7)%3)/2)
			m.Lathe(dx*t, dy*t, 0, hh, [][2]float64{{0, .02}, {.85, .019}, {1, 0}}, 7, wood.Scale(.92+.08*float64(i%2)), false)
			m.Torus(v3(dx*t, dy*t, hh*.5), v3(0, 0, 1), .021, .003, 7, 3, hx(0x5a4a3a))
		}
		m.dtBegin(2, DtArmor)
		for _, z := range []float64{h * .3, h * .7} {
			m.Rod(v3(-oy*.0+ox*.35, oy*.35, z), v3(x1+ox*.35, y1+oy*.35, z), .006, .006, 4, wood.Scale(.7))
		}
		if st.era == eSnow {
			for i := 0; i < 4; i++ {
				t := (float64(i) + .5) / 4 * L
				dtBlobAt(m, v3(dx*t, dy*t, h*.15), .05, .05, .03, 6, hx(0xf0f4f8))
			}
		}
		return true
	case eSF, eCyber, eNecro, eCrystal:
		m.dtBegin(1, DtArmor)
		m.OBox(v3(x1/2, y1/2, .03), v3(dx, dy, 0), L/2, .07, .03, st.wall2, st.wall)
		n := 4
		for i := 1; i <= n; i++ {
			t := float64(i) / float64(n) * L
			m.BevelBox(axisFrame(v3(dx*t, dy*t, h*.5)), .03, .03, h*.5, .006, st.wall2, st.wall)
			m.BevelBox(axisFrame(v3(dx*t, dy*t, h+.012)), .036, .036, .012, .004, st.trim, st.wall2)
			m.GlowDot(st.glow, v3(dx*t, dy*t, h+.03), .01)
			for _, sd := range []float64{-1, 1} {
				m.Groove(v3(dx*t+ox*.33*sd, dy*t+oy*.33*sd, .07), v3(dx*t+ox*.33*sd, dy*t+oy*.33*sd, h-.02), v3(ox*sd, oy*sd, 0), .004, st.wall2.Scale(.7))
			}
		}
		for i := 0; i < 8; i++ {
			t := (float64(i) + .5) / 8 * L
			m.Groove(v3(dx*t+ox*.78, dy*t+oy*.78, .03), v3(dx*t+ox*.78, dy*t+oy*.78, .055), v3(ox, oy, 0), .005, st.trim)
		}
		m.dtBegin(2, DtArmor)
		for i := 0; i < n; i++ {
			t0, t1 := float64(i)/float64(n)*L+.03, float64(i+1)/float64(n)*L-.03
			for _, z := range []float64{.08, h * .55, h * .9} {
				m.Glow(st.glow.Mix(st.wall, .2), v3(dx*t0, dy*t0, z), v3(dx*t1, dy*t1, z), v3(dx*t1, dy*t1, z+.012), v3(dx*t0, dy*t0, z+.012))
			}
		}
		return true
	case eIndustrial:
		m.dtBegin(1, DtArmor)
		m.OBox(v3(x1/2, y1/2, .02), v3(dx, dy, 0), L/2, .075, .02, st.wall2, st.wall2.Scale(1.1))
		m.OBox(v3(x1/2, y1/2, h*.5), v3(dx, dy, 0), L/2, .05, h*.5-.02, st.wall2, st.wall)
		m.dtBegin(2, DtArmor)
		for i := 0; i <= 4; i++ {
			t := float64(i) / 4 * L
			m.OBox(v3(dx*t, dy*t, h*.42), v3(dx, dy, 0), .014, .065, h*.42, st.wall2, st.wall2.Scale(1.1))
		}
		for z := .06; z < h-.02; z += .03 {
			for _, sd := range []float64{-1, 1} {
				m.Groove(v3(ox*.56*sd, oy*.56*sd, z), v3(x1+ox*.56*sd, y1+oy*.56*sd, z), v3(ox*sd, oy*sd, 0), .003, st.wall2.Scale(.8))
			}
		}
		// barbed wire on brackets
		for i := 0; i < 10; i++ {
			t := (float64(i) + .5) / 10 * L
			m.Rod(v3(dx*t, dy*t, h), v3(dx*t, dy*t, h+.05), .003, .003, 3, hx(0x4a4a4a))
			m.Torus(v3(dx*t, dy*t, h+.035), v3(dx, dy, 0), .022, .002, 8, 3, hx(0x6a6a6a))
		}
		m.Rod(v3(0, 0, h+.05), v3(x1, y1, h+.05), .002, .002, 3, hx(0x5a5a5a))
		return true
	case eOrganic:
		m.dtBegin(1, DtFacet)
		for i := 0; i < 7; i++ {
			t := (float64(i) + .5) / 7 * L
			dtBlobAt(m, v3(dx*t, dy*t, h*.45), .07, .07, h*.55, 8, st.wall.Scale(.9+.1*float64(i%2)))
			dtBlobAt(m, v3(dx*t+ox*.6, dy*t+oy*.6, h*.15), .03, .03, .03, 6, st.wall2)
		}
		m.dtBegin(2, DtFacet)
		for i := 0; i < 4; i++ {
			t := (float64(i) + 1) / 5 * L
			m.Cone(dx*t+ox*.5, dy*t+oy*.5, h*.7, .08, .014, 5, st.wall2)
		}
		return true
	}
	return false
}

// mount: a riding beast in the paddock
func (g *bg) mount(x, y float64) {
	m := g.m
	if g.st.era == eTribal {
		g.dino(x, y, .6)
		return
	}
	c := hx(0x7a5a3a)
	if g.st.era == eSnow {
		c = hx(0xd8d4cc)
	}
	if g.st.era == eTribal {
		c = hx(0x6a8a4a)
	}
	m.dtBegin(2, DtArmor)
	dtBlobAt(m, v3(x, y, .1), .04, .018, .02, 7, c)
	for _, p := range [][2]float64{{-.025, -.01}, {-.025, .01}, {.025, -.01}, {.025, .01}} {
		m.Rod(v3(x+p[0], y+p[1], .04), v3(x+p[0], y+p[1], .09), .005, .004, 4, c.Scale(.8))
	}
	m.TubePath([]V3{v3(x+.035, y, .1), v3(x+.05, y, .13), v3(x+.065, y, .13)}, .009, .007, 5, c)
	m.Rod(v3(x-.04, y, .1), v3(x-.055, y, .07), .004, .002, 3, c.Scale(.6))
}

// forecourt: a row of lamps, bollards and planters along the front edge
func (g *bg) forecourt(y float64, n int) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	for i := 0; i < n; i++ {
		x := -.42 + .84*float64(i)/float64(n-1)
		if math.Abs(x) < .07 {
			continue
		}
		switch {
		case i%2 == 0 && g.tech():
			m.Lathe(x, y, .04, .035, [][2]float64{{0, .009}, {.8, .008}, {1, .006}}, 6, st.wall2, true)
			m.GlowDot(st.glow, v3(x, y, .077), .005)
		case i%2 == 0:
			m.Rod(v3(x, y, .04), v3(x, y, .11), .004, .003, 5, st.wall2)
			m.Rod(v3(x, y, .11), v3(x+.015, y, .11), .002, .002, 3, st.wall2)
			dtBlobAt(m, v3(x+.015, y, .1), .007, .007, .01, 5, st.win2)
		default:
			m.Box(x-.016, y-.012, .04, x+.016, y+.012, .058, st.wall2, st.wall)
			dtBlobAt(m, v3(x, y, .07), .016, .012, .014, 6, hx(0x4a8a3a).Mix(st.roofC, .15))
		}
	}
}

// farmExtras: well, cart and hay or tool rack
func (g *bg) farmExtras() {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	wood := hx(0x7a5634)
	// well
	m.Lathe(.3, -.05, .04, .04, [][2]float64{{0, .035}, {1, .035}}, 10, st.wall2.Mix(hx(0x8a8a8a), .5), true)
	for _, sd := range []float64{-1, 1} {
		m.Rod(v3(.3+sd*.03, -.05, .08), v3(.3+sd*.03, -.05, .14), .004, .004, 4, wood)
	}
	m.Face(st.roofC, v3(.26, -.09, .13), v3(.34, -.09, .13), v3(.34, -.05, .16), v3(.26, -.05, .16))
	m.Face(st.roofC, v3(.34, -.01, .13), v3(.26, -.01, .13), v3(.26, -.05, .16), v3(.34, -.05, .16))
	// cart
	x, y := .3, -.42
	m.Box(x-.05, y-.025, .07, x+.05, y+.025, .08, wood.Scale(.8), wood)
	for _, sd := range []float64{-1, 1} {
		m.Box(x-.05, y+sd*.025-.002, .08, x+.05, y+sd*.025+.002, .1, wood, wood)
		m.Wheel(Frame{v3(x, y+sd*.03, .065), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, v3(0, 0, 0), .025, .006, 10, wood, wood.Scale(.6))
	}
	m.Rod(v3(x+.05, y, .075), v3(x+.12, y, .05), .004, .004, 4, wood)
	for i := 0; i < 3; i++ {
		dtBlobAt(m, v3(x-.03+.03*float64(i), y, .1), .016, .016, .014, 6, hx(0xd8b860))
	}
}

// annex: side block with tanks and pipework
func (g *bg) annex() {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	for i := 0; i < 3; i++ {
		x := -.4 + float64(i)*.07
		m.Lathe(x, -.2, .04, .12, [][2]float64{{0, .028}, {.1, .03}, {.9, .03}, {1, .02}}, 10, st.wall2.Mix(st.trim, .15), true)
		m.Torus(v3(x, -.2, .1), v3(0, 0, 1), .031, .003, 10, 3, st.trim)
		m.Rod(v3(x, -.17, .12), v3(x, -.12, .12), .005, .005, 5, st.wall2)
	}
	m.Rod(v3(-.42, -.12, .12), v3(-.24, -.12, .12), .006, .006, 6, st.wall2)
}

// towerBase: low ring wall around a tower
func (g *bg) towerBase() {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	n := 14
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		b := float64(i+1) / float64(n) * 2 * math.Pi
		p := v3(.25*math.Cos(a), .25*math.Sin(a), 0)
		q := v3(.25*math.Cos(b), .25*math.Sin(b), 0)
		if i == n*3/4 {
			continue
		}
		c := lerp3(p, q, .5)
		m.OBox(c.Add(v3(0, 0, .065)), q.Sub(p).Norm(), q.Sub(p).Len()/2, .012, .025, st.wall2, st.wall)
		if i%2 == 0 {
			m.OBox(c.Add(v3(0, 0, .1)), q.Sub(p).Norm(), q.Sub(p).Len()/4, .012, .01, st.wall2, st.wall)
		}
	}
}

// ---------------------------------------------------------------- materials

// era material sets: wall, secondary wall, roof, paving
var bEraMats = map[bEra][4]Mat{
	eSF:         {MatPanel, MatFerro, MatPanel, MatCut},
	eCyber:      {MatPanel, MatFerro, MatTile, MatCut},
	eIndustrial: {MatBrick, MatCut, MatSlate, MatCut},
	eGothic:     {MatCut, MatStone, MatSlate, MatStone},
	eClassic:    {MatMarble, MatCut, MatTile, MatCut},
	eOrganic:    {MatChitin, MatChitin, MatChitin, MatGround},
	eCrystal:    {MatCeramic, MatMetal, MatCrystal, MatCut},
	eWood:       {MatPlank, MatLog, MatSlate, MatGround},
	eTribal:     {MatMud, MatPlank, MatFur, MatGround},
	eHive:       {MatCeramic, MatPlaster, MatChitin, MatCut},
	eCottage:    {MatStone, MatStone, MatLeaf, MatGround},
	eAsian:      {MatPlaster, MatPlank, MatTile, MatCut},
	eMeso:       {MatStone, MatCut, MatStone, MatStone},
	eMegalith:   {MatCut, MatStone, MatStone, MatStone},
	eInfernal:   {MatRock, MatStone, MatSlate, MatRock},
	eNecro:      {MatFerro, MatMetal, MatPanel, MatCut},
	eBone:       {MatStone, MatRock, MatSlate, MatStone},
	eSnow:       {MatLog, MatStone, MatFur, MatGround},
}

// bFaceMats gives every opaque face a material from its palette role.
func bFaceMats(m *Mesh, st *bStyle) {
	ms, ok := bEraMats[st.era]
	if !ok {
		return
	}
	type role struct {
		c RGB
		m Mat
	}
	roles := []role{{st.wall, ms[0]}, {st.wall2, ms[1]}, {st.roofC, ms[2]}, {st.pave, ms[3]},
		{hx(0x7a5634), MatPlank}, {hx(0x6a4a30), MatPlank}, {hx(0x8a6a44), MatLog}, {hx(0x5a4630), MatGround}, {hx(0x6a5434), MatGround},
		{hx(0x6aa040), MatLeaf}, {hx(0x4a7a3a), MatLeaf}, {hx(0x7ab048), MatLeaf}, {hx(0xa8322a), MatPaint}, {hx(0xd8c060), MatThatch}, {hx(0xd8b860), MatThatch}}
	if st.era == eWood && st.roofC.G > st.roofC.R {
		roles[2].m = MatLeaf
	}
	for _, p := range m.Parts {
		for i := range p.F {
			fc := &p.F[i]
			if fc.Glow || fc.M != MatMetal || fc.Alpha > 0 && fc.Alpha < 1 {
				continue
			}
			best, bd := -1, .045
			for j, r := range roles {
				s := (fc.C.R + fc.C.G + fc.C.B) / math.Max(1e-3, r.c.R+r.c.G+r.c.B)
				if s < .45 || s > 1.25 {
					continue
				}
				d := math.Abs(fc.C.R-r.c.R*s) + math.Abs(fc.C.G-r.c.G*s) + math.Abs(fc.C.B-r.c.B*s)
				if d < bd {
					best, bd = j, d
				}
			}
			if best >= 0 {
				fc.M = roles[best].m
			}
		}
	}
}

// rail: railing around a podium deck
func (g *bg) rail(x0, y0, x1, y1, z float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	c := st.wall2.Mix(st.trim, .3)
	q := []V3{v3(x0+.01, y0+.01, z), v3(x1-.01, y0+.01, z), v3(x1-.01, y1-.01, z), v3(x0+.01, y1-.01, z)}
	for i := 0; i < 4; i++ {
		a, b := q[i], q[(i+1)%4]
		n := int(b.Sub(a).Len() / .05)
		for j := 0; j < n; j++ {
			p := lerp3(a, b, float64(j)/float64(n))
			m.Rod(p, p.Add(v3(0, 0, .03)), .002, .002, 3, c)
		}
		m.Rod(a.Add(v3(0, 0, .03)), b.Add(v3(0, 0, .03)), .003, .003, 4, c)
	}
}

// statuette: small figure on a plinth
func (g *bg) statuette(x, y, z float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	m.Box(x-.012, y-.012, z, x+.012, y+.012, z+.015, st.wall2, st.wall)
	m.Lathe(x, y, z+.015, .04, [][2]float64{{0, .008}, {.4, .01}, {.75, .007}, {.85, .004}, {1, .006}}, 6, st.trim, true)
}

// track: rails with sleepers and a flat car
func (g *bg) track(x0, y, x1 float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtArmor)
	for x := x0; x < x1; x += .035 {
		m.Box(x, y-.025, .04, x+.012, y+.025, .046, hx(0x5a4632), hx(0x6a5640))
	}
	for _, sd := range []float64{-1, 1} {
		m.Box(x0, y+sd*.016-.002, .046, x1, y+sd*.016+.002, .052, hx(0x5a5a60), hx(0x9a9aa0))
	}
	xc := x0 + (x1-x0)*.7
	m.BevelBox(axisFrame(v3(xc, y, .065)), .05, .024, .01, .003, st.wall2, st.wall2.Scale(1.1))
	g.crates(xc-.03, y-.012, 2)
}

func (g *bg) fhash() uint32 {
	h := uint32(2166136261)
	for _, ch := range g.c.F.Key {
		h = (h ^ uint32(ch)) * 16777619
	}
	return h
}

func (g *bg) heavyVariant() int {
	switch {
	case g.c.F.Key == "cw_panasia":
		return 0
	case g.st.era == eOrganic:
		return 4
	case g.st.era == eCrystal:
		return 5
	case g.st.era == eHive:
		return 6
	}
	return int(g.fhash()>>7) % 4
}

func (g *bg) heavyTail() {
	g.annex()
	g.forecourt(-.47, 7)
	g.rail(-.47, -.47, .47, .47, .04)
}

// sawPlant: sawtooth-roofed works with stacks and an overhead crane bridge
func (g *bg) sawPlant() {
	m, st := g.m, g.st
	top := g.wing(-.44, -.1, .44, .44, .3, rSaw)
	for i := 0; i < 3; i++ {
		g.chimney(-.3+float64(i)*.2, .36, top, .14+.04*float64(i))
	}
	g.hangarDoor(.1, -.1, .28, .22)
	m.dtBegin(2, DtArmor)
	y := -.3
	for _, x := range []float64{-.42, .42} {
		m.Box(x-.012, y-.012, .04, x+.012, y+.012, .26, hx(0xd8a830), hx(0xd8a830))
	}
	m.Box(-.43, y-.016, .24, .43, y+.016, .27, hx(0xd8a830).Scale(.8), hx(0xd8a830))
	m.Box(-.08, y-.03, .2, .0, y+.03, .24, st.wall2, st.trim)
	m.Rod(v3(-.04, y, .2), v3(-.04, y, .12), .002, .002, 3, hx(0x303030))
	g.bigVehicle(-.04, y)
	g.ct(-.46, -.46)
	g.track(-.3, -.17, .44)
	g.heavyTail()
}

// ct: control tower block
func (g *bg) ct(x, y float64) {
	t := g.wing(x, y, x+.14, y+.14, .34, rFlat)
	g.antenna(x+.07, y+.07, t)
}

// gantryYard: open steel gantry over an assembly slip with side sheds
func (g *bg) gantryYard() {
	m, st := g.m, g.st
	g.wing(-.46, .14, -.18, .46, .22, st.roof2)
	g.wing(.18, .14, .46, .46, .26, st.roof)
	m.dtBegin(1, DtFacet)
	m.Box(-.16, -.42, .04, .16, .44, .05, st.wall2, st.pave.Scale(.8))
	m.dtBegin(2, DtArmor)
	c := st.trim.Mix(hx(0x808080), .4)
	for y := -.4; y <= .42; y += .2 {
		for _, x := range []float64{-.15, .15} {
			m.Rod(v3(x, y, .05), v3(x, y, .42), .007, .007, 4, c)
		}
		m.Rod(v3(-.15, y, .42), v3(.15, y, .42), .006, .006, 4, c)
		m.Rod(v3(-.15, y, .3), v3(.15, y, .42), .003, .003, 3, c)
	}
	for _, x := range []float64{-.15, .15} {
		m.Rod(v3(x, -.4, .42), v3(x, .42, .42), .007, .007, 4, c)
	}
	m.Box(-.06, -.05, .38, .06, .05, .42, st.wall2, st.trim)
	m.Rod(v3(0, 0, .38), v3(0, 0, .2), .003, .003, 3, hx(0x303030))
	// the hull on the slip
	m.dtBegin(1, DtArmor)
	m.LatheAxis(v3(0, -.36, .14), v3(0, 1, 0), .7, [][2]float64{{0, .02}, {.15, .08}, {.8, .09}, {1, .06}}, 10, st.wall.Mix(g.c.PC, .2), true)
	m.dtBegin(2, DtArmor)
	for y := -.25; y < .3; y += .1 {
		m.Torus(v3(0, y, .14), v3(0, 1, 0), .088, .004, 10, 3, st.wall2)
	}
	for i := 0; i < 6; i++ {
		m.GlowDot(hx(0xffd080), v3(.09, -.3+float64(i)*.1, .14), .006)
	}
	g.ct(.3, -.46)
	g.wing(-.46, -.46, -.24, -.2, .16, st.roof2)
	g.chimney(.32, .32, .04+.26*st.tall, .14)
	g.forecourt(-.47, 5)
	g.rail(-.47, -.47, .47, .47, .04)
	g.annex()
}

// domeHall: domed assembly hall with radial wings
func (g *bg) domeHall() {
	m, st := g.m, g.st
	g.wing(-.46, -.12, -.24, .3, .2, st.roof2)
	g.wing(.24, -.12, .46, .3, .2, st.roof2)
	m.dtBegin(1, DtArmor)
	m.Lathe(0, .08, .04, .14*st.tall, [][2]float64{{0, .26}, {1, .25}}, 20, st.wall, true)
	m.Dome(0, .08, .04+.14*st.tall, .25, .22, 20, st.roofC)
	m.dtBegin(2, DtArmor)
	for i := 0; i < 20; i++ {
		a := float64(i) / 20 * 2 * math.Pi
		m.Rod(v3(.255*math.Cos(a), .08+.255*math.Sin(a), .04), v3(.255*math.Cos(a), .08+.255*math.Sin(a), .04+.14*st.tall), .005, .005, 4, st.wall2)
		if i%2 == 0 {
			m.Glow(st.win2, v3(.252*math.Cos(a), .08+.252*math.Sin(a), .08), v3(.252*math.Cos(a+.15), .08+.252*math.Sin(a+.15), .08), v3(.252*math.Cos(a+.15), .08+.252*math.Sin(a+.15), .14), v3(.252*math.Cos(a), .08+.252*math.Sin(a), .14))
		}
	}
	for j := 1; j < 4; j++ {
		t := float64(j) / 4
		m.Torus(v3(0, .08, .04+.14*st.tall+.22*math.Sin(t*math.Pi/2)), v3(0, 0, 1), .25*math.Cos(t*math.Pi/2), .004, 20, 3, st.trim)
	}
	g.hangarDoor(0, -.17, .16, .14)
	m.Box(-.1, -.2, .04, .1, -.17, .05, st.wall2, st.wall2)
	g.bigVehicle(.1, -.34)
	g.antenna(0, .08, .04+.14*st.tall+.22)
	g.ct(-.46, -.46)
	g.heavyTail()
}

// hivePit: organic spawning pit ringed by mounds and tendrils
func (g *bg) hivePit() {
	m, st := g.m, g.st
	m.dtBegin(1, DtFacet)
	for i := 0; i < 7; i++ {
		a := float64(i) / 7 * 2 * math.Pi
		r := .32
		dtBlobAt(m, v3(r*math.Cos(a), r*math.Sin(a), .1), .12, .1, .1+.04*float64(i%3), 10, st.wall.Scale(.9+.1*float64(i%2)))
	}
	m.Lathe(0, 0, .04, .03, [][2]float64{{0, .2}, {1, .17}}, 16, st.wall2, true)
	m.Lathe(0, 0, .07, .002, [][2]float64{{0, .16}, {1, .16}}, 16, st.glow.Mix(st.wall, .3), true)
	phGlowLast(m, 40)
	m.dtBegin(2, DtFacet)
	for i := 0; i < 6; i++ {
		a := float64(i)/6*2*math.Pi + .3
		p0 := v3(.3*math.Cos(a), .3*math.Sin(a), .18)
		p1 := v3(.12*math.Cos(a), .12*math.Sin(a), .32)
		p2 := v3(.02*math.Cos(a), .02*math.Sin(a), .26)
		m.TubePath([]V3{p0, p1, p2}, .022, .006, 7, st.wall2)
	}
	for i := 0; i < 9; i++ {
		a := float64(i) / 9 * 2 * math.Pi
		dtBlobAt(m, v3(.1*math.Cos(a), .1*math.Sin(a), .085), .03, .03, .04, 7, st.roofC)
		m.GlowDot(st.glow, v3(.1*math.Cos(a), .1*math.Sin(a), .125), .008)
	}
	g.ornaments(-.2, -.2, .2, .2, .04, .2)
	g.wing(-.48, .26, -.26, .48, .22, st.roof2)
	g.wing(.26, .26, .48, .48, .26, st.roof)
	g.wing(.3, -.48, .46, -.32, .16, st.roof2)
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		dtBlobAt(m, v3(.44*math.Cos(a)*.9, .44*math.Sin(a)*.9, .05), .025, .025, .02, 6, st.roofC.Scale(.8))
	}
	g.emblem(v3(0, -.44, .2), v3(0, -1, 0), .04)
}

// crystalForge: crystal pylons around a levitating core over a low hall
func (g *bg) crystalForge() {
	m, st := g.m, g.st
	g.wing(-.42, .16, .42, .44, .2, st.roof2)
	m.dtBegin(1, DtArmor)
	m.Lathe(0, -.12, .04, .04, [][2]float64{{0, .26}, {.5, .24}, {1, .2}}, 8, st.wall2, true)
	for i := 0; i < 6; i++ {
		a := float64(i)/6*2*math.Pi + math.Pi/6
		x, y := .3*math.Cos(a), -.12+.3*math.Sin(a)
		if y > .1 {
			continue
		}
		m.Prism(x, y, .04, .3*st.tall, .03, 5, st.wall)
		m.Pyramid(x-.03, y-.03, x+.03, y+.03, .04+.3*st.tall, .05, st.trim)
		m.GlowDot(st.glow, v3(x, y, .04+.25*st.tall), .01)
	}
	m.dtBegin(2, DtFacet)
	m.LatheAxis(v3(0, -.12, .18), v3(0, 0, 1), .2, [][2]float64{{0, 0}, {.5, .07}, {1, 0}}, 6, st.glow.Mix(st.wall, .35), false)
	phGlowLast(m, 35)
	for j := 0; j < 3; j++ {
		m.Torus(v3(0, -.12, .22+float64(j)*.05), v3(math.Sin(float64(j)), 0, 1).Norm(), .12+.02*float64(j), .005, 16, 3, st.trim)
	}
	g.wing(-.47, -.47, -.31, -.31, .3, st.roof)
	g.wing(.31, -.47, .47, -.31, .24, st.roof)
	g.wing(-.47, -.26, -.33, -.12, .2, st.roof2)
	for _, p := range [][2]float64{{-.3, .3}, {.3, .3}, {0, .32}} {
		g.antenna(p[0], p[1], .04+.2*st.tall+.02)
	}
	g.heavyTail()
}
