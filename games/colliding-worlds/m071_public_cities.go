package main

import "math"

// Seat-of-power silhouettes for the Chronica factions, after the web game's city illustrations:
// human needle towers on ring podiums, ELTHA gold domes and orb minarets, Irkein curved crystal
// petals, Supernova dark stepped blocks with light seams, Kabila flesh arches, Hetebozan white
// needle spires, Kingdom black jagged spires, barbarian smoke forges and Brena horned lodges.
type publicCity int

const (
	publicCityNone publicCity = iota
	publicCityHuman
	publicCityEltha
	publicCityIrkein
	publicCitySupernova
	publicCityKabila
	publicCityHetebozan
	publicCityKingdom
	publicCityBarbarian
	publicCityBrena
)

var publicCityOf = map[string]publicCity{
	"Eva Empire": publicCityHuman, "Kingdom of Capasia": publicCityHuman, "Kingdom of Bellokia": publicCityHuman,
	"Legion of Enforcement": publicCityHuman, "Iron Cohort of Enforcement": publicCityHuman, "Krasian Republic": publicCityHuman,
	"Kingdom of Leonard": publicCityHuman,
	"ELTHA Alliance":     publicCityEltha, "Dimensional Council": publicCityEltha, "Frontier League of the Dimensional Council": publicCityEltha,
	"Dimensional Reconstruction Corps": publicCityEltha, "Dimensional Free Squadron": publicCityEltha, "Etrurian Empire": publicCityEltha,
	"Etrurian Crown Squadron": publicCityEltha, "Etrurian Liberation Front": publicCityEltha, "Etrurian March Guard": publicCityEltha,
	"Gabin Theocratic Kingdom": publicCityEltha,
	"Irkein":                   publicCityIrkein,
	"Supernova League":         publicCitySupernova, "Supernova Rebels": publicCitySupernova, "Umar Old Kingdom": publicCitySupernova,
	"Supernova Automaton Corps": publicCitySupernova,
	"Kabila Vanguard":           publicCityKabila, "Kabila Main Fleet": publicCityKabila, "Kabila Harvesters": publicCityKabila,
	"Mir Dragon Empire": publicCityKabila,
	"Hetebozan Empire":  publicCityHetebozan, "Fallen Hetebozan Rebels": publicCityHetebozan, "Hetebozan Pact Guard": publicCityHetebozan,
	"Hetebozan Astral Synod": publicCityHetebozan, "Hetebozan Exile Fleet": publicCityHetebozan,
	"Kingdom Main Fleet": publicCityKingdom, "Kingdom Auxiliaries": publicCityKingdom,
	"Space Barbarians":           publicCityBarbarian,
	"Yamin Tribal Confederation": publicCityBrena,
}

func publicCityCenter(m *Mesh, k BKind, c *SFBCtx) bool {
	if c.F == nil || k != BTownCenter {
		return false
	}
	if c.F.Key == "amberhivers" && publicHDBuildings {
		m.ZBuf = true
		publicMirCenter(m, c)
		m.Transform(func(v V3) V3 { return v.Mul(c.S * 1.05).Add(v3(c.S/2, c.S/2, 0)) })
		return true
	}
	style := publicCityOf[c.F.NameEn]
	if style == publicCityNone {
		return false
	}
	m.ZBuf = true
	pc := c.PC
	pat := publicStyle(c.F).pattern
	switch style {
	case publicCityHuman:
		white, glass, steel := hexc(0xd6dade), hexc(0x5aa8d8), hexc(0x8a929a)
		m.Cylinder(0, 0, 0, .08, .44, 16, steel)
		m.Torus(v3(0, 0, .13), v3(0, 0, 1), .38, .025, 18, 4, white)
		spire := .70 + .05*float64(pat%4)
		m.Frustum(0, 0, .08, spire, .11, .055, 10, white)
		m.Frustum(0, 0, .08+spire, .44, .05, .006, 8, steel)
		m.Torus(v3(0, 0, .62), v3(0, 0, 1), .16, .03, 14, 4, glass)
		m.Cylinder(0, 0, .60, .04, .17, 12, white)
		n := 4 + pat%3
		for i := 0; i < n; i++ {
			a := publicCircle(i, n, .30, 0)
			h := .30 + .10*float64((i+pat)%3)
			m.Box(a.X-.055, a.Y-.04, .08, a.X+.055, a.Y+.04, .08+h, glass, white)
			m.Box(a.X-.06, a.Y-.045, .08+h, a.X+.06, a.Y+.045, .11+h, white, pc)
		}
		publicBeam(m, v3(0, 0, .40), v3(.30, 0, .30), .02, .02, white)
	case publicCityEltha:
		gold, stone, teal := hexc(0xd8b04a), hexc(0xe8dcc0), hexc(0x4fa8a0)
		m.Box(-.40, -.34, 0, .40, .34, .10, stone, stone)
		m.Cylinder(0, 0, .10, .28, .22, 14, stone)
		m.Dome(0, 0, .38, .22, .24, 14, gold)
		m.Rod(v3(0, 0, .60), v3(0, 0, .74), .012, .012, 4, gold)
		m.Sphere(0, 0, .76, .03, 6, teal)
		towers := [][2]float64{{-.32, -.26}, {.32, -.26}, {-.32, .26}, {.32, .26}}
		if pat%2 == 1 {
			towers = append(towers, [2]float64{0, -.30}, [2]float64{0, .30})
		}
		for i, p := range towers {
			th := .58 - .08*float64((i+pat)%2)
			m.Cylinder(p[0], p[1], .10, th, .045, 10, stone)
			m.Frustum(p[0], p[1], .10+th, .06, .05, .03, 10, gold)
			m.Sphere(p[0], p[1], .20+th, .055, 8, gold)
			m.Cone(p[0], p[1], .24+th, .10, .02, 6, pc.Mix(gold, .5))
		}
		for i := 0; i < 8; i++ {
			a := publicCircle(i, 8, .24, .10)
			m.Box(a.X-.02, a.Y-.02, .10, a.X+.02, a.Y+.02, .30, stone.Scale(.92), gold)
		}
	case publicCityIrkein:
		white, violet, glow := hexc(0xe4e2ee), hexc(0x9a7ad8), hexc(0xc0a8ff)
		m.Cylinder(0, 0, 0, .06, .40, 16, white)
		for i := 0; i < 6; i++ {
			a := 2 * math.Pi * float64(i) / 6
			var path []V3
			for j := 0; j <= 6; j++ {
				t := float64(j) / 6
				r := .34 - .26*t + .08*math.Sin(t*math.Pi)
				path = append(path, v3(math.Cos(a)*r, math.Sin(a)*r, .06+.82*t))
			}
			m.TubePath(path, .05, .008, 7, white)
			p := path[3]
			m.Sphere(p.X, p.Y, p.Z, .025, 5, glow)
		}
		m.Frustum(0, 0, .06, .70, .10, .02, 8, violet)
		m.Rod(v3(0, 0, .76), v3(0, 0, 1.02), .02, .002, 6, glow)
		m.Torus(v3(0, 0, .42), v3(0, 0, 1), .20, .015, 16, 4, glow)
	case publicCitySupernova:
		dark, steel, glow := hexc(0x2c3036), hexc(0x5a6068), hexc(0x58b8f0)
		m.Box(-.40, -.36, 0, .40, .36, .10, dark, steel)
		steps := [][4]float64{{.30, .26, .10, .30}, {.22, .18, .30, .56}, {.14, .11, .56, .86}, {.07, .06, .86, 1.04}}
		for _, st := range steps {
			m.Box(-st[0], -st[1], st[2], st[0], st[1], st[3], dark, steel)
			m.Glow(glow, v3(st[0]+.003, -st[1]*.8, st[2]+.02), v3(st[0]+.003, st[1]*.8, st[2]+.02), v3(st[0]+.003, st[1]*.8, st[2]+.035), v3(st[0]+.003, -st[1]*.8, st[2]+.035))
			m.Glow(glow, v3(-st[0]*.8, st[1]+.003, st[3]-.04), v3(st[0]*.8, st[1]+.003, st[3]-.04), v3(st[0]*.8, st[1]+.003, st[3]-.025), v3(-st[0]*.8, st[1]+.003, st[3]-.025))
		}
		m.Rod(v3(0, 0, 1.04), v3(0, 0, 1.30), .015, .004, 5, steel)
		for _, p := range [][2]float64{{-.30, .26}, {.30, -.26}} {
			m.Box(p[0]-.06, p[1]-.06, .10, p[0]+.06, p[1]+.06, .62, dark, glow)
		}
	case publicCityKabila:
		flesh, dark, glow := hexc(0x9a4a3a), hexc(0x5a2a26), hexc(0xff9a5a)
		m.Dome(0, 0, 0, .30, .34, 12, flesh)
		m.Dome(0, 0, .30, .12, .14, 10, glow.Mix(flesh, .5))
		for i := 0; i < 5; i++ {
			a := 2 * math.Pi * float64(i) / 5
			b := a + 1.1
			p0 := v3(math.Cos(a)*.42, math.Sin(a)*.42, 0)
			p1 := v3(math.Cos(a)*.36, math.Sin(a)*.36, .55+.08*float64(i%2))
			p2 := v3(math.Cos(b)*.30, math.Sin(b)*.30, .62)
			p3 := v3(math.Cos(b)*.40, math.Sin(b)*.40, .02)
			m.TubePath([]V3{p0, p1, p2, p3}, .06, .03, 7, flesh)
			m.Sphere(p1.X, p1.Y, p1.Z, .04, 5, dark)
		}
		m.Frustum(.0, 0, .30, .40, .08, .02, 8, flesh)
	case publicCityHetebozan:
		white, gold, blue := hexc(0xeeeae0), hexc(0xd8b04a), hexc(0x6aa8e0)
		m.Box(-.38, -.32, 0, .38, .32, .12, white, white)
		m.Frustum(0, 0, .12, .62, .12, .07, 8, white)
		m.Cone(0, 0, .74, .42, .07, 8, white)
		m.Torus(v3(0, 0, .70), v3(0, 0, 1), .10, .015, 12, 4, gold)
		for i := 0; i < 8; i++ {
			a := publicCircle(i, 8, .27, 0)
			h := .34 + .14*float64(i%2)
			m.Frustum(a.X, a.Y, .12, h, .045, .03, 6, white)
			m.Cone(a.X, a.Y, .12+h, .24, .03, 6, gold)
		}
		m.Glow(blue, v3(.121, -.04, .30), v3(.121, .04, .30), v3(.111, .04, .62), v3(.111, -.04, .62))
	case publicCityKingdom:
		black, red, iron := hexc(0x221c22), hexc(0xd02a2a), hexc(0x4a3e46)
		m.Box(-.40, -.34, 0, .40, .34, .10, iron, black)
		m.Frustum(0, 0, .10, .56, .16, .09, 6, black)
		m.Cone(0, 0, .66, .50, .09, 6, black)
		for i := 0; i < 7; i++ {
			a := publicCircle(i, 7, .28+.04*float64(i%2), 0)
			h := .30 + .16*float64(i%3)
			m.Frustum(a.X, a.Y, .10, h, .05, .03, 5, black)
			m.Cone(a.X, a.Y, .10+h, .20+.06*float64(i%2), .03, 5, iron)
			publicFin(m, v3(a.X, a.Y, .10+h*.6), v3(a.X*1.25, a.Y*1.25, .10+h*.9), v3(a.X, a.Y, .10+h*.8), .01, black)
		}
		m.Glow(red, v3(.161, -.05, .20), v3(.161, .05, .20), v3(.141, .05, .52), v3(.141, -.05, .52))
		m.Sphere(0, 0, .70, .05, 6, red)
	case publicCityBarbarian:
		iron, rust, red := hexc(0x4a4440), hexc(0x7a4a30), hexc(0xb02a22)
		m.Frustum(0, 0, 0, .34, .42, .34, 8, iron)
		m.Crenel(-.30, -.30, .30, .30, .34, .06, rust)
		m.Box(-.20, -.18, .34, .20, .18, .56, iron, rust)
		for _, p := range [][2]float64{{-.22, -.20}, {.18, .22}, {.24, -.16}} {
			m.Cylinder(p[0], p[1], .34, .44, .05, 8, rust)
			m.Cylinder(p[0], p[1], .78, .03, .06, 8, iron)
		}
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(.36, .20*sd, .20), v3(.36, .20*sd, .80), .012, .012, 4, iron)
			m.Box(.36, .20*sd-.002, .52, .37, .20*sd+.11, .76, red, red)
		}
	case publicCityBrena:
		wood, hide, bone := hexc(0x7a5636), hexc(0xb8905a), hexc(0xe0d6b8)
		for i := 0; i < 14; i++ {
			a := publicCircle(i, 14, .40, 0)
			m.Cylinder(a.X, a.Y, 0, .22, .028, 5, wood)
			m.Cone(a.X, a.Y, .22, .05, .028, 5, wood)
		}
		m.Box(-.24, -.18, 0, .24, .18, .26, wood, wood)
		m.GableX(-.27, -.22, .27, .22, .26, .24, .03, hide, wood)
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(.26, 0, .48), v3(.40, .14*sd, .68), .02, .004, 5, bone)
			m.Rod(v3(-.26, 0, .48), v3(-.40, .14*sd, .68), .02, .004, 5, bone)
		}
		m.Cylinder(.30, -.26, 0, .58, .03, 6, wood)
		m.Box(.30, -.26, .40, .31, -.12, .56, c.PC, c.PC)
	}
	m.Transform(func(v V3) V3 { return v.Mul(c.S * 1.05).Add(v3(c.S/2, c.S/2, 0)) })
	return true
}

// Kakaruku palace architecture: stone terraces, red-pillared halls with doubled sweeping eaves,
// horn-shaped ridge ends and dinosaur-skull gate ornaments.
func publicKakarukuHall(m *Mesh, x, y, base, rad, h float64, body, roof, trim RGB, tiers int) {
	stone, red, bone := hexc(0xb8ae98), hexc(0xa8342a), hexc(0xe2d8bc)
	m.Box(x-rad, y-rad*.80, base, x+rad, y+rad*.80, base+h*.12, stone, stone.Scale(1.05))
	z := base + h*.12
	r := rad * .86
	for t := 0; t < tiers; t++ {
		hh := h * .30 / float64(1+t/2)
		m.Box(x-r*.82, y-r*.66, z, x+r*.82, y+r*.66, z+hh, body, body)
		for i := 0; i < 5; i++ {
			px := x - r*.78 + float64(i)*r*.39
			m.Box(px-.012, y-r*.70, z, px+.012, y-r*.66, z+hh, red, red)
		}
		m.CurvedHip(x-r*1.02, y-r*.86, x+r*1.02, y+r*.86, z+hh, h*.18, .10*rad, roof)
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(x+sd*r*.98, y-r*.82, z+hh+.01), v3(x+sd*r*1.12, y-r*.96, z+hh+h*.10), .016, .004, 5, bone)
			m.Rod(v3(x+sd*r*.98, y+r*.82, z+hh+.01), v3(x+sd*r*1.12, y+r*.96, z+hh+h*.10), .016, .004, 5, bone)
		}
		z += hh + h*.16
		r *= .72
	}
	m.Box(x-rad*.20, y-rad*.86, base, x+rad*.20, y-rad*.80, base+h*.12, trim, trim)
}

// Seonhwan architecture: Korean timber halls with pale walls, green-red painted eaves and gently
// upturned grey tile roofs, raised on Chinese-style stone platforms with balustrades.
func publicSeonhwanHall(m *Mesh, x, y, base, rad, h float64, body, roof, trim RGB) {
	stone, wall, timber := hexc(0xc8c2b4), hexc(0xece4d0), hexc(0x7a4a30)
	green, red, tile := hexc(0x2f7a5a), hexc(0xb83a2a), hexc(0x4a4e52)
	m.Box(x-rad, y-rad*.82, base, x+rad, y+rad*.82, base+h*.14, stone, stone.Scale(1.06))
	for i := 0; i < 9; i++ {
		px := x - rad*.95 + float64(i)*rad*.2375
		m.Box(px-.008, y-rad*.84, base+h*.14, px+.008, y-rad*.82, base+h*.20, stone, stone)
	}
	z := base + h*.14
	m.Box(x-rad*.74, y-rad*.56, z, x+rad*.74, y+rad*.56, z+h*.34, wall, wall)
	for i := 0; i < 6; i++ {
		px := x - rad*.74 + float64(i)*rad*.296
		m.Box(px-.014, y-rad*.58, z, px+.014, y-rad*.56, z+h*.34, timber, timber)
	}
	m.Box(x-rad*.80, y-rad*.62, z+h*.30, x+rad*.80, y+rad*.62, z+h*.36, green, red)
	m.CurvedHip(x-rad*1.0, y-rad*.84, x+rad*1.0, y+rad*.84, z+h*.36, h*.30, .14*rad, tile.Mix(roof, .25))
	m.Box(x-rad*.42, y-.012, z+h*.62, x+rad*.42, y+.012, z+h*.68, tile.Scale(.7), tile.Scale(.8))
	_ = trim
}

// Orius architecture: stepped temple-pyramids with a front stair and a crested shrine.
func publicMesoHall(m *Mesh, x, y, base, rad, h float64, body, roof, trim RGB) {
	stone, jade := hexc(0xc8b890), hexc(0x2f9a6a)
	steps := 4
	z := base
	for i := 0; i < steps; i++ {
		r := rad * (1 - .18*float64(i))
		hh := h * .16
		m.Box(x-r, y-r*.9, z, x+r, y+r*.9, z+hh, stone.Scale(1-.04*float64(i)), stone)
		m.Box(x-r-.002, y-r*.9-.002, z+hh*.7, x+r+.002, y+r*.9+.002, z+hh*.85, jade, jade)
		z += hh
	}
	m.Face(body.Scale(.9), v3(x+rad, y-rad*.16, base), v3(x+rad, y+rad*.16, base), v3(x+rad*.46, y+rad*.12, z), v3(x+rad*.46, y-rad*.12, z))
	m.Box(x-rad*.32, y-rad*.30, z, x+rad*.32, y+rad*.30, z+h*.22, body, roof)
	m.Box(x+rad*.32, y-rad*.10, z, x+rad*.33, y+rad*.10, z+h*.14, hexc(0x1a1a1e), hexc(0x1a1a1e))
	for i := -2; i <= 2; i++ {
		m.Box(x-rad*.30, y+float64(i)*rad*.11-.012, z+h*.22, x+rad*.30, y+float64(i)*rad*.11+.012, z+h*.32, trim, trim)
	}
}

func publicKakarukuPalace(m *Mesh, c *SFBCtx) {
	body, roof := hexc(0xd8ccb0), hexc(0x3f5654)
	stone, bone := hexc(0xb8ae98), hexc(0xe2d8bc)
	m.Box(-.44, -.40, 0, .44, .40, .08, stone, stone)
	m.Box(.44, -.10, 0, .52, .10, .05, stone, stone)
	publicKakarukuHall(m, -.04, 0, .08, .30, .72, body, roof, c.PC, 2)
	for _, sd := range []float64{-1, 1} {
		publicKakarukuHall(m, .26, .28*sd, .08, .11, .48, body, roof, c.PC, 1)
	}
	for _, sd := range []float64{-1, 1} {
		m.Box(.40, .12*sd-.025, .08, .45, .12*sd+.025, .30, hexc(0xa8342a), hexc(0xa8342a))
		m.Ellipsoid(v3(.43, .12*sd, .32), v3(.50, .12*sd, .30), .045, 6, bone)
		m.Rod(v3(.47, .12*sd, .34), v3(.55, .12*sd, .42), .012, .002, 4, bone)
	}
	m.Box(.40, -.15, .30, .45, .15, .34, roof, roof)
}
