package main

import "math"

// Identity vocabularies for factions that must not share a look:
//   hive (amber resin, honeycomb cells, wax and chitin columns, amber pods),
//   giant (giant-scale stone plinths, huge doors, rune stones, snow and fur),
//   cottage (squat stone cottages with turf roofs, windmills, workshops),
//   jungle (stilt platforms, bone and hide, beast pens with saurians),
//   steam industry (red brick, smokestacks, propellers, steam).

const (
	oStacks = 1 << (iota + 24)
	oProp
	oPods
)

// ---------------------------------------------------------------- hive

func (g *bg) hiveWing(x0, y0, x1, y1, h float64, rk bRoof) float64 {
	m, st := g.m, g.st
	z0 := .04 + g.z0
	cx, cy := (x0+x1)/2, (y0+y1)/2
	r := math.Min(x1-x0, y1-y0) / 2
	rc := r * .62
	m.dtBegin(1, DtArmor)
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, rc}, {.92, rc * .94}, {1, rc * .9}}, 6, st.wall, true)
	// honeycomb cells on the six faces
	m.dtBegin(2, DtArmor)
	rows := maxI(2, int(h/.05))
	for f := 0; f < 6; f++ {
		a0, a1 := float64(f)/6*2*math.Pi, float64(f+1)/6*2*math.Pi
		p0 := v3(cx+rc*math.Cos(a0), cy+rc*math.Sin(a0), 0)
		p1 := v3(cx+rc*math.Cos(a1), cy+rc*math.Sin(a1), 0)
		u := p1.Sub(p0).Norm()
		n := v3(math.Cos((a0+a1)/2), math.Sin((a0+a1)/2), 0)
		for j := 0; j < rows; j++ {
			z := z0 + h*(float64(j)+.5)/float64(rows)
			off := .25 * float64(j%2)
			for i := 0; i < 2; i++ {
				t := (float64(i)+.5+off)/2.5*.96 + .02
				c := lerp3(p0, p1, t).Add(n.Mul(.003))
				c.Z = z
				cr := math.Min(.016, h/float64(rows)*.38)
				var pts []V3
				for k := 0; k < 6; k++ {
					a := float64(k) / 6 * 2 * math.Pi
					pts = append(pts, c.Add(u.Mul(cr*math.Cos(a))).Add(v3(0, 0, cr*math.Sin(a))))
				}
				if (i+j+f)%3 == 0 {
					m.Glow(st.win2, pts...)
				} else {
					m.Face(st.wall.Scale(.78), pts...)
				}
			}
		}
		// wax/chitin column at each edge
		m.Lathe(p0.X, p0.Y, z0, h*1.02, [][2]float64{{0, .012}, {.1, .009}, {.9, .009}, {1, .013}}, 6, st.wall2, true)
	}
	// surrounding wax cells
	for i := 0; i < 6; i++ {
		a := float64(i)/6*2*math.Pi + math.Pi/6
		px, py := cx+r*.86*math.Cos(a), cy+r*.86*math.Sin(a)
		if px < x0-.02 || px > x1+.02 || py < y0-.02 || py > y1+.02 {
			continue
		}
		hh := h * (.32 + .12*float64(i%3))
		m.dtBegin(1, DtArmor)
		m.Lathe(px, py, z0, hh, [][2]float64{{0, r * .3}, {1, r * .28}}, 6, st.wall2, true)
		m.dtBegin(2, DtArmor)
		m.Lathe(px, py, z0+hh, .006, [][2]float64{{0, r * .24}, {1, r * .24}}, 6, st.glow, true)
		phGlowLast(m, 35)
	}
	g.door(cx, cy-rc*.86, z0, math.Min(.06, rc*.7), math.Min(.08, h*.4), v3(0, -1, 0))
	return g.hiveRoof(cx, cy, z0+h, rc, rk)
}

func (g *bg) hiveRoof(cx, cy, z, r float64, rk bRoof) float64 {
	m, st := g.m, g.st
	m.dtBegin(1, DtFacet)
	if rk == rPyramid {
		m.Lathe(cx, cy, z, r*1.2, [][2]float64{{0, r * 1.05}, {1, 0}}, 6, st.roofC, false)
		m.GlowDot(st.glow, v3(cx, cy, z+r*1.22), .01)
		return z + r*1.2
	}
	m.Lathe(cx, cy, z, r*.75, [][2]float64{{0, r * 1.02}, {.4, r * .9}, {.8, r * .5}, {1, 0}}, 6, st.roofC, false)
	m.dtBegin(2, DtFacet)
	for i := 0; i < 3; i++ {
		a := float64(i) / 3 * 2 * math.Pi
		dtBlobAt(m, v3(cx+r*.45*math.Cos(a), cy+r*.45*math.Sin(a), z+r*.5), .016, .016, .02, 6, st.glow)
		phGlowLast(m, 40)
	}
	return z + r*.75
}

// pods: glowing amber pod cluster
func (g *bg) pods(x, y, z float64) {
	m, st := g.m, g.st
	m.dtBegin(2, DtFacet)
	for i := 0; i < 4; i++ {
		a := float64(i) * 1.7
		px, py := x+.025*math.Cos(a), y+.025*math.Sin(a)
		m.Rod(v3(px, py, z), v3(px, py, z+.03+.01*float64(i%2)), .003, .003, 4, st.wall2)
		dtBlobAt(m, v3(px, py, z+.045+.01*float64(i%2)), .013, .013, .018, 6, st.glow)
		phGlowLast(m, 45)
	}
}

func (g *bg) hexFarm() {
	m, st := g.m, g.st
	g.farmBase()
	r := .055
	for j := 0; j < 9; j++ {
		for i := 0; i < 9; i++ {
			x := -.42 + float64(i)*r*1.75 + float64(j%2)*r*.87
			y := -.42 + float64(j)*r*1.5
			if x > .46 || (x > .14 && y > .06) {
				continue
			}
			m.dtBegin(2, DtArmor)
			m.Lathe(x, y, .04, .02, [][2]float64{{0, r * .95}, {1, r * .95}}, 6, st.wall2, true)
			fill := st.glow.Mix(st.wall, .35)
			if (i+j)%3 == 0 {
				fill = hx(0x8aa040)
			}
			m.Lathe(x, y, .06, .004, [][2]float64{{0, r * .8}, {1, r * .8}}, 6, fill, true)
			if (i+j)%3 != 0 {
				phGlowLast(m, 25)
			}
		}
	}
	g.hiveWing(.2, .12, .46, .44, .2, rDome)
	for _, p := range [][2]float64{{-.05, .2}, {.0, .4}, {-.25, .44}, {.44, -.44}, {-.44, -.05}} {
		g.pods(p[0], p[1], .04)
	}
	g.forecourt(-.47, 7)
	g.emblem(v3(.33, .08, .14), v3(0, -1, 0), .03)
}

func (g *bg) hiveHall() {
	g.hiveWing(-.46, -.1, -.06, .3, .34, rDome)
	g.hiveWing(.04, -.04, .46, .44, .42, rPyramid)
	g.hiveWing(-.36, .24, -.02, .48, .24, rDome)
	g.hangarDoor(.25, -.02, .14, .14)
	g.pods(-.3, -.36, .04)
	g.pods(.0, -.4, .04)
	g.bigVehicle(.2, -.32)
	g.heavyTail()
}

// ---------------------------------------------------------------- giant

// giantWing: stone plinth of huge blocks under a log hall, giant door
func (g *bg) giantWing(x0, y0, x1, y1, h float64, rk bRoof) float64 {
	m, st := g.m, g.st
	b := &g.bKit
	z0 := .04 + g.z0
	stone := st.wall2
	hp := h * .38
	m.dtBegin(1, DtArmor)
	m.BevelBox(axisFrame(v3((x0+x1)/2, (y0+y1)/2, z0+hp/2)), (x1-x0)/2+.012, (y1-y0)/2+.012, hp/2, .008, stone.Scale(.85), stone)
	m.dtBegin(2, DtArmor)
	for zz := z0 + .04; zz < z0+hp; zz += .045 {
		m.Groove(v3(x0-.013, y0-.013, zz), v3(x1+.013, y0-.013, zz), v3(0, -1, 0), .004, stone.Scale(.6))
		m.Groove(v3(x0-.013, y0-.013, zz), v3(x0-.013, y1+.013, zz), v3(-1, 0, 0), .004, stone.Scale(.6))
		for x := x0 + .05*float64(int(zz*100)%2); x < x1; x += .1 {
			m.Groove(v3(x, y0-.013, zz-.045), v3(x, y0-.013, zz), v3(0, -1, 0), .004, stone.Scale(.6))
		}
	}
	// log hall above
	b.block(x0, y0, x1, y1, z0+hp, z0+h, st.wall, st.trim)
	m.dtBegin(2, DtArmor)
	for z := z0 + hp + .03; z < z0+h-.01; z += .035 {
		m.Rod(v3(x0-.006, y0-.006, z), v3(x1+.006, y0-.006, z), .011, .011, 6, st.wall.Scale(.85))
		m.Rod(v3(x0-.006, y0-.006, z), v3(x0-.006, y1+.006, z), .011, .011, 6, st.wall.Scale(.85))
	}
	// giant door with iron bands
	dw, dh := math.Min(.16, (x1-x0)*.5), math.Min(.24, h*.7)
	cx := (x0 + x1) / 2
	m.Face(hx(0x3a2a1c), v3(cx-dw/2, y0-.014, z0), v3(cx+dw/2, y0-.014, z0), v3(cx+dw/2, y0-.014, z0+dh), v3(cx, y0-.014, z0+dh*1.12), v3(cx-dw/2, y0-.014, z0+dh))
	for i := 1; i < 4; i++ {
		z := z0 + dh*float64(i)/4
		m.Box(cx-dw/2, y0-.02, z-.005, cx+dw/2, y0-.014, z+.005, hx(0x4a4a50), hx(0x6a6a70))
	}
	m.Box(cx-dw/2-.02, y0-.03, z0, cx-dw/2, y0, z0+dh+.02, stone, stone)
	m.Box(cx+dw/2, y0-.03, z0, cx+dw/2+.02, y0, z0+dh+.02, stone, stone)
	m.Box(cx-dw/2-.03, y0-.035, z0+dh, cx+dw/2+.03, y0, z0+dh+.035, stone, stone.Scale(1.1))
	top := g.roofOn(x0-.01, y0-.01, x1+.01, y1+.01, z0+h, rk)
	// snow on the roof ridge and fur hangings
	m.dtBegin(2, DtFacet)
	for i := 0; i < 4; i++ {
		x := x0 + (x1-x0)*(float64(i)+.5)/4
		dtBlobAt(m, v3(x, (y0+y1)/2, top-.01), .04, .03, .015, 6, hx(0xf4f6fa))
	}
	m.Face(hx(0xb8a88a), v3(x1-.06, y0-.016, z0+hp+.02), v3(x1-.02, y0-.016, z0+hp+.02), v3(x1-.025, y0-.016, z0+h-.03), v3(x1-.055, y0-.016, z0+h-.03))
	return top
}

func (g *bg) standingStone(x, y, h float64) {
	m, st := g.m, g.st
	m.dtBegin(1, DtArmor)
	m.Lathe(x, y, .04, h, [][2]float64{{0, .026}, {.8, .022}, {1, .012}}, 5, hx(0x7a7e84), true)
	m.dtBegin(2, DtArmor)
	for i := 0; i < 3; i++ {
		m.GlowDot(st.glow, v3(x, y-.024, .07+h*float64(i)/3.8), .006)
	}
	dtBlobAt(m, v3(x, y, .045), .03, .03, .01, 6, hx(0xf0f4f8))
}

func (g *bg) longhall() {
	m, st := g.m, g.st
	g.ground(.48)
	big := g.k == BWonder || g.k == BCastle
	h := .36 + .04*float64(g.age)
	if big {
		h += .08
	}
	top := g.giantWing(-.32, -.12, .32, .34, h, rGable)
	g.giantWing(-.47, .14, -.33, .44, h*.55, rTent)
	g.giantWing(.33, .14, .47, .44, h*.55, rTent)
	// rune circle in the forecourt
	for i := 0; i < 9; i++ {
		a := float64(i)/8*math.Pi + math.Pi
		g.standingStone(.3*math.Cos(a), -.32+.12*math.Sin(a), .1+.03*float64(i%2))
	}
	m.dtBegin(2, DtArmor)
	m.Lathe(0, -.33, .04, .05, [][2]float64{{0, .04}, {.6, .03}, {1, .045}}, 9, st.wall2, true)
	dtBlobAt(m, v3(0, -.33, .1), .03, .03, .04, 7, st.glow)
	phGlowLast(m, 50)
	// mammoth tusk arch over the hall door
	for _, sd := range []float64{-1, 1} {
		m.TubePath([]V3{v3(sd*.11, -.15, .04), v3(sd*.13, -.2, .16), v3(sd*.06, -.18, .28), v3(sd*.01, -.15, .3)}, .016, .004, 7, hx(0xeee4cc))
	}
	g.bannerPair(-.42, -.44, .04, .22)
	// fur drying racks
	m.dtBegin(2, DtArmor)
	for _, x := range []float64{.36, .44} {
		m.Rod(v3(x, -.1, .04), v3(x, -.1, .16), .005, .005, 4, hx(0x6a4a30))
		m.Rod(v3(x, -.22, .04), v3(x, -.22, .16), .005, .005, 4, hx(0x6a4a30))
		m.Rod(v3(x, -.22, .155), v3(x, -.1, .155), .004, .004, 4, hx(0x6a4a30))
		m.Face(hx(0xb8a88a), v3(x+.003, -.21, .15), v3(x+.003, -.11, .15), v3(x+.003, -.12, .07), v3(x+.003, -.2, .07))
	}
	g.antenna(.1, .1, top)
	g.emblem(v3(0, -.15, .04+h*.85), v3(0, -1, 0), .04)
	g.props(.46, 3)
}

// ---------------------------------------------------------------- cottage

func (g *bg) cottageWing(x0, y0, x1, y1, h float64, rk bRoof) float64 {
	m, st := g.m, g.st
	b := &g.bKit
	z0 := .04 + g.z0
	b.block(x0, y0, x1, y1, z0, z0+h, st.wall, st.trim)
	// field-stone texture: random stones on the front and side
	m.dtBegin(2, DtArmor)
	for i := 0; i < int((x1-x0)*h*900)+4; i++ {
		x, z := x0+.01+(x1-x0-.02)*g.rnd(), z0+.01+(h-.02)*g.rnd()
		dtBlobAt(m, v3(x, y0-.002, z), .012, .004, .008, 5, st.wall.Scale(.85+.25*g.rnd()))
	}
	// timber lintel windows with flower boxes
	n := maxI(1, int((x1-x0)/.09))
	for i := 0; i < n; i++ {
		x := x0 + (x1-x0)*(float64(i)+.5)/float64(n)
		if math.Abs(x-(x0+x1)/2) < .04 {
			continue
		}
		m.Glow(st.win2, v3(x-.016, y0-.004, z0+h*.4), v3(x+.016, y0-.004, z0+h*.4), v3(x+.016, y0-.004, z0+h*.75), v3(x-.016, y0-.004, z0+h*.75))
		m.Box(x-.022, y0-.01, z0+h*.75, x+.022, y0, z0+h*.8, hx(0x6a4a30), hx(0x7a5a38))
		m.Box(x-.02, y0-.016, z0+h*.34, x+.02, y0, z0+h*.4, hx(0x6a4a30), hx(0x7a5a38))
		for k := 0; k < 3; k++ {
			m.GlowDot([]RGB{hx(0xe84a6a), hx(0xf0d040), hx(0xffffff)}[k], v3(x-.012+.012*float64(k), y0-.012, z0+h*.42), .004)
		}
	}
	// plank door (square, not round)
	m.Face(hx(0x6a4a2c), v3((x0+x1)/2-.022, y0-.004, z0), v3((x0+x1)/2+.022, y0-.004, z0), v3((x0+x1)/2+.022, y0-.004, z0+h*.7), v3((x0+x1)/2-.022, y0-.004, z0+h*.7))
	// turf roof: low hip with grass tufts
	top := g.roofOn(x0-.01, y0-.01, x1+.01, y1+.01, z0+h, rHip)
	m.dtBegin(2, DtFacet)
	for i := 0; i < 5; i++ {
		x := x0 + (x1-x0)*g.rnd()
		dtBlobAt(m, v3(x, (y0+y1)/2-(y1-y0)*.2, z0+h+(top-z0-h)*.5), .02, .014, .01, 5, hx(0x5a8a3a))
	}
	// stone chimney
	m.dtBegin(2, DtArmor)
	m.Box(x1-.05, y1-.05, z0+h, x1-.02, y1-.02, top+.03, st.wall2, st.wall2)
	dtBlobAt(m, v3(x1-.035, y1-.035, top+.05), .014, .014, .012, 5, hx(0xa0a0a0))
	_ = rk
	return top
}

func (g *bg) windmill(x, y, h float64) {
	m, st := g.m, g.st
	m.dtBegin(1, DtArmor)
	m.Lathe(x, y, .04, h, [][2]float64{{0, .06}, {1, .038}}, 8, st.wall, true)
	m.Lathe(x, y, .04+h, .05, [][2]float64{{0, .045}, {.6, .035}, {1, 0}}, 8, st.roofC, false)
	m.dtBegin(2, DtArmor)
	m.Glow(st.win2, v3(x-.01, y-.055, .04+h*.4), v3(x+.01, y-.055, .04+h*.4), v3(x+.01, y-.05, .04+h*.6), v3(x-.01, y-.05, .04+h*.6))
	hub := v3(x, y-.05, .04+h*.95)
	m.Cylinder(x, y-.06, .04+h*.93, .02, .008, 6, hx(0x5a4028))
	for i := 0; i < 4; i++ {
		a := float64(i)/4*2*math.Pi + .3
		d := v3(math.Cos(a), 0, math.Sin(a))
		e := v3(-math.Sin(a), 0, math.Cos(a))
		p0 := hub.Add(d.Mul(.015))
		p1 := hub.Add(d.Mul(.14))
		m.Rod(hub, p1, .003, .003, 3, hx(0x5a4028))
		m.Face(hx(0xe8e0cc), p0.Add(v3(0, -.004, 0)), p1.Add(v3(0, -.004, 0)), p1.Add(e.Mul(.03)).Add(v3(0, -.004, 0)), p0.Add(e.Mul(.03)).Add(v3(0, -.004, 0)))
		for k := 1; k < 4; k++ {
			q := lerp3(p0, p1, float64(k)/4).Add(v3(0, -.005, 0))
			m.Rod(q, q.Add(e.Mul(.03)), .0015, .0015, 3, hx(0x5a4028))
		}
	}
	_ = st
}

func (g *bg) village() {
	m, st := g.m, g.st
	g.ground(.48)
	big := g.k == BWonder || g.k == BCastle
	h := .17 + .02*float64(g.age)
	top := g.cottageWing(-.22, .02, .22, .32, h*1.3, rHip)
	g.cottageWing(-.46, -.3, -.24, -.08, h, rHip)
	g.cottageWing(.24, -.3, .46, -.06, h, rHip)
	g.cottageWing(-.46, .1, -.28, .34, h*.9, rHip)
	g.windmill(.38, .3, .3+.05*float64(g.age))
	if big {
		g.windmill(-.38, .42, .28)
	}
	// workshop lean-to with tools
	m.dtBegin(2, DtArmor)
	for _, x := range []float64{-.12, .12} {
		m.Rod(v3(x, -.22, .04), v3(x, -.22, .14), .005, .005, 4, hx(0x6a4a30))
	}
	m.Face(st.roofC, v3(-.14, -.26, .14), v3(.14, -.26, .14), v3(.14, -.15, .18), v3(-.14, -.15, .18))
	g.anvil(-.05, -.2)
	g.barrels(.05, -.2, 2)
	g.garden(-.2, -.46, .4, .08)
	g.emblem(v3(0, .015, .04+h*1.3*.6), v3(0, -1, 0), .035)
	g.antenna(0, .17, top)
	g.props(.46, 2)
}

// ---------------------------------------------------------------- jungle

func (g *bg) stilts(x0, y0, x1, y1, dh float64) {
	m := g.m
	wood := hx(0x6a5034)
	m.dtBegin(2, DtArmor)
	for _, x := range []float64{x0 + .015, (x0 + x1) / 2, x1 - .015} {
		for _, y := range []float64{y0 + .015, y1 - .015} {
			m.Rod(v3(x, y, .04), v3(x, y, .04+dh), .009, .008, 5, wood)
		}
	}
	m.Rod(v3(x0+.015, y0+.015, .06), v3(x1-.015, y0+.015, .04+dh*.9), .004, .004, 3, wood.Scale(.85))
	m.Box(x0-.02, y0-.02, .04+dh, x1+.02, y1+.02, .04+dh+.014, wood.Scale(.8), hx(0x8a6a44))
	// ladder
	for z := .05; z < .04+dh; z += .025 {
		m.Rod(v3((x0+x1)/2-.02, y0-.03, z), v3((x0+x1)/2+.02, y0-.03, z), .002, .002, 3, wood)
	}
}

func (g *bg) jungleWing(x0, y0, x1, y1, h float64, rk bRoof) float64 {
	dh := .08
	if g.z0 > 0 {
		dh = 0
	}
	if dh > 0 {
		g.stilts(x0, y0, x1, y1, dh)
	}
	sv := g.z0
	g.z0 += dh + .014
	st := g.st
	era := st.era
	st.era = eWood // reuse timber courses on the hut body
	top := g.wing(x0, y0, x1, y1, h/st.tall, rk)
	st.era = era
	g.z0 = sv
	// hide hangings and bone horns
	m := g.m
	m.dtBegin(2, DtArmor)
	z := .04 + dh + .014
	m.Face(hx(0xb89a6a), v3(x0+.02, y0-.006, z+h*.2), v3(x0+.07, y0-.006, z+h*.2), v3(x0+.065, y0-.006, z+h*.8), v3(x0+.025, y0-.006, z+h*.8))
	for _, sd := range []float64{-1, 1} {
		cx := (x0 + x1) / 2
		m.TubePath([]V3{v3(cx+sd*.03, y0-.004, top-.02), v3(cx+sd*.06, y0-.01, top+.02), v3(cx+sd*.05, y0-.006, top+.06)}, .008, .002, 5, hx(0xeee4cc))
	}
	return top
}

func (g *bg) dino(x, y, s float64) {
	m := g.m
	c := hx(0x6a8a4a)
	m.dtBegin(2, DtArmor)
	dtBlobAt(m, v3(x, y, .04+.07*s), .07*s, .035*s, .04*s, 8, c)
	for _, p := range [][2]float64{{-.04, -.02}, {-.04, .02}, {.035, -.02}, {.035, .02}} {
		m.Rod(v3(x+p[0]*s, y+p[1]*s, .04), v3(x+p[0]*s, y+p[1]*s, .04+.06*s), .011*s, .009*s, 5, c.Scale(.85))
	}
	m.TubePath([]V3{v3(x+.06*s, y, .04+.08*s), v3(x+.09*s, y, .04+.15*s), v3(x+.11*s, y, .04+.2*s), v3(x+.135*s, y, .04+.2*s)}, .016*s, .009*s, 6, c)
	m.TubePath([]V3{v3(x-.06*s, y, .04+.07*s), v3(x-.11*s, y, .04+.06*s), v3(x-.16*s, y, .04+.04*s)}, .014*s, .002, 6, c)
	for i := 0; i < 4; i++ {
		m.Cone(x-.04*s+.025*s*float64(i), y, .04+.105*s, .025*s, .008*s, 4, hx(0xc86a3a))
	}
}

func (g *bg) palm(x, y, h float64) {
	m := g.m
	m.dtBegin(2, DtFacet)
	m.TubePath([]V3{v3(x, y, .04), v3(x+.01, y, .04+h*.5), v3(x+.025, y, .04+h)}, .008, .005, 5, hx(0x7a5a3a))
	top := v3(x+.025, y, .04+h)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * 2 * math.Pi
		d := v3(math.Cos(a), math.Sin(a), 0)
		e := v3(-math.Sin(a), math.Cos(a), 0)
		tip := top.Add(d.Mul(.07)).Add(v3(0, 0, -.03))
		m.Face(hx(0x4a8a3a), top, top.Add(d.Mul(.035)).Add(e.Mul(.012)).Add(v3(0, 0, .008)), tip, top.Add(d.Mul(.035)).Add(e.Mul(-.012)).Add(v3(0, 0, .008)))
	}
}

func (g *bg) ribArch(x, y float64) {
	m := g.m
	m.dtBegin(2, DtArmor)
	bone := hx(0xeee4cc)
	for i := 0; i < 4; i++ {
		yy := y + float64(i)*.03
		for _, sd := range []float64{-1, 1} {
			m.TubePath([]V3{v3(x+sd*.09, yy, .04), v3(x+sd*.1, yy, .14), v3(x+sd*.04, yy, .22), v3(x, yy, .23)}, .009, .005, 5, bone)
		}
	}
	m.Rod(v3(x, y, .23), v3(x, y+.09, .23), .012, .012, 6, bone)
	dtBlobAt(m, v3(x, y-.02, .22), .03, .025, .022, 7, bone)
}

func (g *bg) beastPen(x0, y0, x1, y1 float64) {
	b, m := &g.bKit, g.m
	b.fence(x0, y0, x1, y0, 12, hx(0x6a5034))
	b.fence(x0, y0, x0, y1, 8, hx(0x6a5034))
	b.fence(x1, y0, x1, y1, 8, hx(0x6a5034))
	m.dtBegin(2, DtFacet)
	m.Box(x0+.02, y1-.05, .04, x0+.14, y1-.02, .06, hx(0x6a4a30), hx(0x4a7aa0))
	g.dino((x0+x1)/2, (y0+y1)/2, 1.1)
}

func (g *bg) jungleKeep() {
	m, st := g.m, g.st
	g.ground(.48)
	big := g.k == BWonder || g.k == BCastle
	h := .26 + .04*float64(g.age)
	if big {
		h += .06
	}
	top := g.jungleWing(-.2, .0, .2, .34, h, st.roof)
	g.jungleWing(-.46, .12, -.26, .4, h*.7, st.roof2)
	g.jungleWing(.26, .16, .46, .44, h*.75, st.roof)
	// rope bridges between platforms
	m.dtBegin(2, DtArmor)
	m.Rod(v3(-.26, .25, .135), v3(-.2, .2, .135), .004, .004, 3, hx(0x8a7050))
	m.Rod(v3(.2, .22, .135), v3(.26, .28, .135), .004, .004, 3, hx(0x8a7050))
	g.ribArch(0, -.2)
	g.beastPen(-.46, -.46, -.1, -.14)
	g.totem(.3, -.3, .26)
	g.palm(.42, -.05, .22)
	g.palm(-.05, .44, .2)
	g.emblem(v3(0, -.005, .04+.094+h*.6), v3(0, -1, 0), .035)
	g.antenna(.0, .15, top)
	g.props(.46, 2)
}

// ---------------------------------------------------------------- steam industry

func (g *bg) steamDetails(x0, y0, x1, y1, z0, z1 float64) {
	m, st := g.m, g.st
	if st.orn&oStacks != 0 && x1-x0 > .14 {
		g.chimney(x1-.04, y1-.04, z1, .14+.04*g.rnd())
	}
	if st.orn&oProp != 0 && y1-y0 > .12 {
		// propeller fan on the side wall
		m.dtBegin(2, DtArmor)
		c := v3(x0-.012, (y0+y1)/2, (z0+z1)/2+.01)
		m.LatheAxis(c, v3(1, 0, 0), .012, [][2]float64{{0, .045}, {1, .045}}, 12, st.wall2, true)
		m.Cylinder(c.X-.008, c.Y, c.Z-.008, .016, .009, 6, st.trim)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + .4
			d := v3(0, math.Cos(a), math.Sin(a))
			e := v3(0, -math.Sin(a), math.Cos(a))
			p := c.Add(v3(-.003, 0, 0))
			m.Face(hx(0x8a8a90), p.Add(d.Mul(.008)), p.Add(d.Mul(.04)).Add(e.Mul(.012)), p.Add(d.Mul(.04)).Add(e.Mul(-.006)))
		}
	}
}
