package main

import "math"

// High-detail public buildings. Each faction group has its own architecture
// built from a small kit (paved plazas, walls with lit windows, tiled roofs,
// towers, props). Designs are in a unit footprint centred on the origin and
// scaled to the building size afterwards. Only the sample factions use it
// until the designs are confirmed.

type bGroup int

const (
	bgNone bGroup = iota
	bgChronica
	bgCrystal
	bgHive
	bgKnight
	bgElf
	bgMeso
	bgHan
	bgSnow
	bgSteam
	bgUmar
	bgMir
	bgTribal
)

var bGroupOf = map[string]bGroup{
	// Chronica-style SF cities and military bases
	"guard": bgChronica, "leonard": bgChronica, "iloin": bgChronica, "ibrebel": bgChronica, "capasia": bgChronica,
	"eva": bgChronica, "velokia": bgChronica, "sn_league": bgChronica, "sn_rebels": bgChronica, "columbia": bgChronica,
	"cw_allies": bgChronica, "cw_panasia": bgChronica, "cw_soviets": bgChronica, "cw_vampires": bgChronica,
	"obsidianguild": bgChronica, "empire": bgChronica, "crownsquad": bgChronica, "gavin": bgChronica,
	"reconcorps": bgChronica, "rebels": bgChronica, "remnant": bgChronica, "republic": bgChronica,
	"resistance": bgChronica, "bronzex": bgChronica, "krasia": bgChronica, "ironcohort": bgChronica,
	"eltha": bgChronica, "spacecorp": bgChronica, "marchleague": bgChronica,
	// crystal and alien stone
	"irkein": bgCrystal, "hetebozan": bgCrystal, "fallenhet": bgCrystal, "pactguard": bgCrystal,
	"automata": bgCrystal, "synod": bgCrystal, "exilefleet": bgCrystal,
	// hives
	"kabilavanguard": bgHive, "kabilafleet": bgHive, "kabilareap": bgHive, "blightform": bgHive, "hellhost": bgHive,
	// Last Knights medieval
	"fhb_romulia": bgKnight, "fva_valentine": bgKnight, "fwc_iron": bgKnight, "fwc_atlantica": bgKnight,
	"fwc_north": bgKnight, "fwc_transylvania": bgKnight, "fhb_cults": bgKnight, "fhb_sect": bgKnight,
	"fhb_deep": bgKnight, "fva_warlords": bgKnight, "fva_infernal": bgKnight, "kdaux": bgKnight,
	// elves
	"fhb_silien": bgElf, "fva_nightwood": bgElf, "fwc_aurelian": bgElf,
	// race-specific
	"fhb_orius": bgMeso, "fhb_seonhwan": bgHan, "kakaruku": bgHan, "fhb_giants": bgSnow,
	"fwc_talons": bgSteam, "fhb_halfmen": bgSteam, "fwc_veinguard": bgSteam,
	"sn_council": bgUmar, "amberhivers": bgMir,
	// tribal camps
	"fva_tribes": bgTribal, "fhb_horned": bgTribal, "fhb_wasteland": bgTribal, "fwc_cavern": bgTribal,
	"barbarians": bgTribal, "yamin": bgTribal,
}

// bSignature groups keep their own palette; other factions tint roofs and
// trim with their colours so factions sharing a kit stay distinct.
var bSignature = map[string]bool{
	"irkein": true, "kabilavanguard": true, "fhb_romulia": true, "fhb_silien": true, "fhb_orius": true,
	"fhb_seonhwan": true, "fhb_giants": true, "fwc_talons": true, "sn_council": true, "amberhivers": true, "guard": true,
}

type bPal struct {
	pave, pave2, wall, wall2, roof, roof2, trim, win, dark, wood, pc RGB
}

func bPalOf(g bGroup, c *SFBCtx) bPal {
	p := bPal{pave: hexc(0x8a8478), pave2: hexc(0x6e6a62), dark: hexc(0x2a2624), wood: hexc(0x6a4a30), pc: c.PC, win: hexc(0xffd890)}
	switch g {
	case bgChronica:
		p.wall, p.wall2, p.roof, p.roof2, p.trim, p.win = hexc(0xdfe4ea), hexc(0x9aa4b0), hexc(0x4a5a70), hexc(0x36404e), hexc(0x3a8ad8), hexc(0x9ad8ff)
		p.pave, p.pave2 = hexc(0x7a8088), hexc(0x5a6068)
	case bgCrystal:
		p.wall, p.wall2, p.roof, p.roof2, p.trim, p.win = hexc(0xe8d8a8), hexc(0xb89a5a), hexc(0x7a4ad0), hexc(0x5a2aa8), hexc(0xd8b048), hexc(0x8ad8ff)
		p.pave, p.pave2 = hexc(0x9a8a6a), hexc(0x7a6a4a)
	case bgHive:
		p.wall, p.wall2, p.roof, p.roof2, p.trim, p.win = hexc(0x7a4a5a), hexc(0x5a3040), hexc(0x9a6a3a), hexc(0x6a4a2a), hexc(0xc8a060), hexc(0xb8ff60)
		p.pave, p.pave2 = hexc(0x5a3a3a), hexc(0x4a2a30)
	case bgKnight:
		p.wall, p.wall2, p.roof, p.roof2, p.trim = hexc(0xd8ccb0), hexc(0x9a8e7a), hexc(0x3e5a8a), hexc(0x2e4268), hexc(0xc8a050)
	case bgElf:
		p.wall, p.wall2, p.roof, p.roof2, p.trim, p.win = hexc(0xf0ece0), hexc(0xc8c4b4), hexc(0x3a8a5a), hexc(0x2a6a44), hexc(0xd8c070), hexc(0xd8ffe0)
		p.pave, p.pave2 = hexc(0x9aa08a), hexc(0x7a8a6a)
	case bgMeso:
		p.wall, p.wall2, p.roof, p.roof2, p.trim = hexc(0xc8b08a), hexc(0x9a8a6a), hexc(0x3a8a7a), hexc(0x2a6a5a), hexc(0xd8a838)
		p.pave, p.pave2 = hexc(0x8a7a5a), hexc(0x6a5a40)
	case bgHan:
		p.wall, p.wall2, p.roof, p.roof2, p.trim = hexc(0xb83a2a), hexc(0xe8dcc8), hexc(0x3a4a5a), hexc(0x2a3440), hexc(0xd8b048)
	case bgSnow:
		p.wall, p.wall2, p.roof, p.roof2, p.trim = hexc(0x8a6a4a), hexc(0x6a4a30), hexc(0xd8d0c0), hexc(0xb0a898), hexc(0x9ac8e8)
		p.pave, p.pave2 = hexc(0xe8ecf0), hexc(0xc8d0d8)
	case bgSteam:
		p.wall, p.wall2, p.roof, p.roof2, p.trim = hexc(0x9a4a34), hexc(0x6a3424), hexc(0x4a4a50), hexc(0x34343a), hexc(0xc89a40)
		p.pave, p.pave2 = hexc(0x6a645a), hexc(0x4a463e)
	case bgUmar:
		p.wall, p.wall2, p.roof, p.roof2, p.trim, p.win = hexc(0x8a8478), hexc(0x6a645a), hexc(0x5a5048), hexc(0x403830), hexc(0xc89a40), hexc(0x7ad8ff)
		p.pave, p.pave2 = hexc(0x7a7468), hexc(0x5a564c)
	case bgMir:
		p.wall, p.wall2, p.roof, p.roof2, p.trim, p.win = hexc(0xe6e0d4), hexc(0xb8b0a0), hexc(0x6a3aa8), hexc(0x4a2a80), hexc(0xd8b048), hexc(0x3aa0b0)
	case bgTribal:
		p.wall, p.wall2, p.roof, p.roof2, p.trim = hexc(0x7a5a3a), hexc(0x5a3e28), hexc(0xa8865a), hexc(0x8a6a44), hexc(0xd85a3a)
		p.pave, p.pave2 = hexc(0x8a7454), hexc(0x6a5a40)
	}
	if c.F != nil && !bSignature[c.F.Key] {
		p.roof = p.roof.Mix(c.Sec, .55)
		p.roof2 = p.roof2.Mix(c.Sec.Scale(.8), .55)
		p.trim = p.trim.Mix(c.Acc, .5)
		p.wall = p.wall.Mix(c.Main, .18)
	}
	return p
}

// publicHDBuilding builds the high-detail model for the sample factions'
// town centre, barracks, workshop and defence tower.
func publicHDBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	if !publicHDBuildings || c.F == nil {
		return false
	}
	g := bGroupOf[c.F.Key]
	base, ok := bArchetype[k]
	if g == bgNone || !ok {
		return false
	}
	if g == bgMir && base == BTownCenter {
		return false // the palace already exists
	}
	rot := 0
	if base != k {
		rot = int(k) % 4 // sibling kinds share a design but face another way
	}
	p := bPalOf(g, c)
	m.ZBuf = true
	b := &bKit{m: m, p: p, g: g, c: c}
	k0 := k
	k = base
	switch g {
	case bgChronica:
		b.chronica(k)
	case bgCrystal:
		b.crystal(k)
	case bgHive:
		b.hive(k)
	case bgKnight:
		b.knight(k)
	case bgElf:
		b.elf(k)
	case bgMeso:
		b.meso(k)
	case bgHan:
		b.han(k)
	case bgSnow, bgTribal:
		b.snow(k)
	case bgSteam:
		b.steam(k)
	case bgUmar:
		b.umar(k)
	case bgMir:
		b.mir(k)
	}
	s := c.S
	if s <= 0 {
		s = 1
	}
	_ = k0
	ca, sa := math.Cos(float64(rot)*math.Pi/2), math.Sin(float64(rot)*math.Pi/2)
	m.Transform(func(v V3) V3 {
		v = v3(v.X*ca-v.Y*sa, v.X*sa+v.Y*ca, v.Z)
		return v.Mul(s * 1.02).Add(v3(s/2, s/2, 0))
	})
	return true
}

// bArchetype maps each building kind to the design it borrows. Farms,
// pastures, fish traps, walls and gates keep their own models.
var bArchetype = map[BKind]BKind{
	BTownCenter: BTownCenter, BCastle: BTownCenter, BKrepost: BTownCenter, BWonder: BTownCenter,
	BBarracks: BBarracks, BArchery: BBarracks, BStable: BBarracks, BHouse: BBarracks, BMarket: BBarracks,
	BMonastery: BBarracks, BUniversity: BBarracks, BTech: BBarracks, BNursery: BBarracks, BCaravanserai: BBarracks,
	BFeitoria: BBarracks, BSpecA: BBarracks,
	BSiege: BSiege, BBlacksmith: BSiege, BMining: BSiege, BLumber: BSiege, BMill: BSiege, BDock: BSiege,
	BAirbase: BSiege, BPowerGen: BSiege, BShieldGen: BSiege, BRANuclear: BSiege, BRAVacuum: BSiege, BSpecB: BSiege,
	BTower: BTower, BBombard: BTower, BDefInf: BTower, BDefVeh: BTower, BDefAir: BTower,
}

type bKit struct {
	m *Mesh
	p bPal
	g bGroup
	c *SFBCtx
}

func axisFrame(o V3) Frame { return Frame{o, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}} }

// plaza: square paved ground with a curb and a tile grid.
func (b *bKit) plaza(r float64, tiles int) {
	m, p := b.m, b.p
	m.dtBegin(1, DtFacet)
	m.BevelBox(axisFrame(v3(0, 0, .02)), r, r, .02, .008, p.pave2, p.pave)
	m.dtBegin(2, DtFacet)
	for i := 1; i < tiles; i++ {
		t := -r + 2*r*float64(i)/float64(tiles)
		m.Groove(v3(t, -r+.01, .041), v3(t, r-.01, .041), v3(0, 0, 1), .003, p.pave2)
		m.Groove(v3(-r+.01, t, .041), v3(r-.01, t, .041), v3(0, 0, 1), .003, p.pave2)
	}
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		d := v3(math.Cos(a), math.Sin(a), 0)
		t := v3(-d.Y, d.X, 0)
		m.BevelBox(Frame{d.Mul(r - .008), d, t, V3{0, 0, 1}}, .008, r, .03, .004, p.pave2.Scale(.85), p.pave2)
	}
}

// block: walled volume with base course and cornice.
func (b *bKit) block(x0, y0, x1, y1, z0, z1 float64, wall, trim RGB) {
	m := b.m
	m.dtBegin(1, DtArmor)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	hx, hy, hz := (x1-x0)/2, (y1-y0)/2, (z1-z0)/2
	m.BevelBox(axisFrame(v3(cx, cy, z0+hz)), hx, hy, hz, .006, wall, wall.Scale(1.04))
	m.dtBegin(2, DtArmor)
	m.BevelBox(axisFrame(v3(cx, cy, z0+.012)), hx+.008, hy+.008, .012, .003, trim.Mix(wall, .5).Scale(.85), trim.Mix(wall, .5))
	m.BevelBox(axisFrame(v3(cx, cy, z1-.008)), hx+.01, hy+.01, .008, .003, trim, trim)
}

// windows puts a grid of lit windows with sills on the four faces of a block.
func (b *bKit) windows(x0, y0, x1, y1, z0, z1 float64, nx, ny, nz int, ww, wh float64, arch bool) {
	m, p := b.m, b.p
	m.dtBegin(2, DtArmor)
	put := func(c, u, n V3) {
		o := c.Add(n.Mul(.002))
		pts := []V3{o.Sub(u.Mul(ww / 2)), o.Add(u.Mul(ww / 2)), o.Add(u.Mul(ww / 2)).Add(v3(0, 0, wh))}
		if arch {
			pts = append(pts, o.Add(v3(0, 0, wh*1.25)))
		}
		pts = append(pts, o.Sub(u.Mul(ww/2)).Add(v3(0, 0, wh)))
		m.Glow(p.win, pts...)
		m.BevelBox(Frame{c.Add(n.Mul(.006)).Add(v3(0, 0, -.004)), u, n, V3{0, 0, 1}}, ww/2+.004, .005, .003, .001, p.trim.Mix(p.wall, .5), p.trim.Mix(p.wall, .5))
	}
	for j := 0; j < nz; j++ {
		z := z0 + (z1-z0)*(float64(j)+.25)/float64(nz)
		for i := 0; i < nx; i++ {
			x := x0 + (x1-x0)*(float64(i)+.5)/float64(nx)
			put(v3(x, y0, z), v3(1, 0, 0), v3(0, -1, 0))
			put(v3(x, y1, z), v3(-1, 0, 0), v3(0, 1, 0))
		}
		for i := 0; i < ny; i++ {
			y := y0 + (y1-y0)*(float64(i)+.5)/float64(ny)
			put(v3(x0, y, z), v3(0, -1, 0), v3(-1, 0, 0))
			put(v3(x1, y, z), v3(0, 1, 0), v3(1, 0, 0))
		}
	}
}

// gable: pitched roof along X with shingle rows and a ridge cap.
func (b *bKit) gable(x0, y0, x1, y1, z, h, o float64, roof, gableCol RGB, rows int) {
	m := b.m
	m.dtBegin(1, DtFacet)
	m.GableX(x0, y0, x1, y1, z, h, o, roof, gableCol)
	m.dtBegin(2, DtFacet)
	cy := (y0 + y1) / 2
	hw := (y1-y0)/2 + o
	for _, sd := range []float64{-1, 1} {
		for r := 1; r < rows; r++ {
			t := float64(r) / float64(rows)
			y := cy + sd*hw*(1-t)
			zz := z + h*t
			m.Rod(v3(x0-o, y, zz+.004), v3(x1+o, y, zz+.004), .004, .004, 4, roof.Scale(.82))
		}
	}
	m.Rod(v3(x0-o-.01, cy, z+h+.006), v3(x1+o+.01, cy, z+h+.006), .01, .01, 6, roof.Scale(.7))
}

// shingles adds tile rows to a hip roof.
func (b *bKit) hipRoof(x0, y0, x1, y1, z, h, o float64, roof RGB, rows int) {
	m := b.m
	m.dtBegin(1, DtFacet)
	m.Hip(x0, y0, x1, y1, z, h, o, .3, roof)
	m.dtBegin(2, DtFacet)
	for r := 1; r < rows; r++ {
		t := float64(r) / float64(rows)
		ix, iy := (x1-x0)/2+o, (y1-y0)/2+o
		cx, cy := (x0+x1)/2, (y0+y1)/2
		sx, sy := ix*(1-t*.85), iy*(1-t)
		zz := z + h*t + .004
		c := []V3{v3(cx-sx, cy-sy, zz), v3(cx+sx, cy-sy, zz), v3(cx+sx, cy+sy, zz), v3(cx-sx, cy+sy, zz)}
		for i := 0; i < 4; i++ {
			m.Rod(c[i], c[(i+1)%4], .004, .004, 4, roof.Scale(.8))
		}
	}
}

// roundTower: lathe tower with string courses, window ring, crenels and roof.
func (b *bKit) roundTower(x, y, z0, h, r float64, wall, roof RGB, cren bool, roofH float64) {
	m, p := b.m, b.p
	m.dtBegin(1, DtArmor)
	m.Lathe(x, y, z0, h, [][2]float64{{0, r * 1.12}, {.08, r}, {.92, r * .96}, {1, r * 1.06}}, 18, wall, true)
	m.dtBegin(2, DtArmor)
	for k := 1; k < 3; k++ {
		m.Torus(v3(x, y, z0+h*float64(k)/3), v3(0, 0, 1), r*.98, r*.05, 18, 4, wall.Scale(.85))
	}
	for k := 0; k < 6; k++ {
		a := float64(k)/6*2*math.Pi + .3
		ca, sa := math.Cos(a), math.Sin(a)
		for j := 0; j < 2; j++ {
			zc := z0 + h*(.42+.33*float64(j))
			o := v3(x+r*.97*ca, y+r*.97*sa, zc)
			t := v3(-sa, ca, 0).Mul(r * .16)
			m.Glow(p.win, o.Sub(t), o.Add(t), o.Add(t).Add(v3(0, 0, h*.1)), o.Add(v3(0, 0, h*.13)), o.Sub(t).Add(v3(0, 0, h*.1)))
		}
	}
	top := z0 + h
	if cren {
		for k := 0; k < 12; k++ {
			a := float64(k) / 12 * 2 * math.Pi
			m.BevelBox(Frame{v3(x+r*1.0*math.Cos(a), y+r*1.0*math.Sin(a), top+.018), V3{math.Cos(a), math.Sin(a), 0}, V3{-math.Sin(a), math.Cos(a), 0}, V3{0, 0, 1}}, r*.08, r*.16, .018, .003, wall, wall)
		}
	}
	if roofH > 0 {
		m.dtBegin(1, DtFacet)
		m.Lathe(x, y, top, roofH, [][2]float64{{0, r * 1.18}, {.1, r * 1.0}, {.6, r * .4}, {1, 0}}, 18, roof, false)
		m.Rod(v3(x, y, top+roofH), v3(x, y, top+roofH+.07), .004, .002, 5, p.trim)
		dtBlobAt(m, v3(x, y, top+roofH+.01), .01, .01, .01, 6, p.trim)
	}
}

func (b *bKit) banner(x, y, z, h float64, col RGB) {
	m := b.m
	m.dtBegin(2, DtArmor)
	m.Rod(v3(x, y, z), v3(x, y, z+h), .005, .004, 6, b.p.dark)
	dtBlobAt(m, v3(x, y, z+h+.006), .009, .009, .009, 6, b.p.trim)
	m.Face(col, v3(x, y, z+h-.01), v3(x+.002, y+.07, z+h-.015), v3(x+.002, y+.065, z+h-.11), v3(x+.002, y+.035, z+h-.09), v3(x, y, z+h-.11))
	m.Face(col.Scale(.8), v3(x-.002, y, z+h-.11), v3(x-.002, y+.035, z+h-.09), v3(x-.002, y+.065, z+h-.11), v3(x-.002, y+.07, z+h-.015), v3(x-.002, y, z+h-.01))
}

func (b *bKit) crates(x, y float64, n int) {
	m := b.m
	m.dtBegin(2, DtArmor)
	for i := 0; i < n; i++ {
		px := x + .045*float64(i%3)
		py := y + .045*float64(i/3%2)
		pz := .04 + .04*float64(i/6)
		m.BevelBox(axisFrame(v3(px, py, pz+.02)), .02, .02, .02, .003, b.p.wood, b.p.wood.Scale(1.1))
		m.Groove(v3(px-.02, py-.0205, pz+.02), v3(px+.02, py-.0205, pz+.02), v3(0, -1, 0), .003, b.p.wood.Scale(.7))
	}
}

func (b *bKit) barrels(x, y float64, n int) {
	m := b.m
	m.dtBegin(2, DtArmor)
	for i := 0; i < n; i++ {
		px := x + .035*float64(i%3)
		py := y + .035*float64(i/3)
		m.Lathe(px, py, .04, .045, [][2]float64{{0, .014}, {.5, .017}, {1, .014}}, 10, b.p.wood.Scale(.9), true)
		m.Torus(v3(px, py, .052), v3(0, 0, 1), .0155, .002, 10, 3, b.p.dark)
		m.Torus(v3(px, py, .073), v3(0, 0, 1), .0155, .002, 10, 3, b.p.dark)
	}
}

func (b *bKit) lamp(x, y float64) {
	m := b.m
	m.dtBegin(2, DtArmor)
	m.Rod(v3(x, y, .04), v3(x, y, .17), .004, .003, 6, b.p.dark)
	m.Rod(v3(x, y, .17), v3(x+.02, y, .18), .003, .003, 4, b.p.dark)
	dtBlobAt(m, v3(x+.02, y, .17), .009, .009, .011, 6, b.p.win)
	phGlowLast(m, 40)
}

func (b *bKit) fence(x0, y0, x1, y1 float64, n int, col RGB) {
	m := b.m
	m.dtBegin(2, DtArmor)
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		p := v3(x0+(x1-x0)*t, y0+(y1-y0)*t, .04)
		m.Rod(p, p.Add(v3(0, 0, .05)), .004, .003, 5, col)
	}
	m.Rod(v3(x0, y0, .08), v3(x1, y1, .08), .003, .003, 4, col)
	m.Rod(v3(x0, y0, .06), v3(x1, y1, .06), .003, .003, 4, col)
}

func (b *bKit) door(x, y, z, w, h float64, n V3) {
	m := b.m
	u := v3(-n.Y, n.X, 0)
	o := v3(x, y, z).Add(n.Mul(.003))
	m.dtBegin(2, DtArmor)
	m.Face(b.p.wood.Scale(.7), o.Sub(u.Mul(w/2)), o.Add(u.Mul(w/2)), o.Add(u.Mul(w/2)).Add(v3(0, 0, h)), o.Add(v3(0, 0, h*1.2)), o.Sub(u.Mul(w/2)).Add(v3(0, 0, h)))
	m.BevelBox(Frame{o.Add(v3(0, 0, h*1.22)).Add(n.Mul(.004)), u, n, V3{0, 0, 1}}, w/2+.01, .006, .008, .002, b.p.trim, b.p.trim)
	for _, sd := range []float64{-1, 1} {
		m.Rod(o.Add(u.Mul(sd*(w/2+.006))), o.Add(u.Mul(sd*(w/2+.006))).Add(v3(0, 0, h)), .006, .006, 6, b.p.wall2)
	}
}

// --- group designs -----------------------------------------------------------

// chronica: Chronica city style — white terraced towers with blue glass
// bands, landing pads, antenna masts and sky bridges.
func (b *bKit) chronica(k BKind) {
	m, p := b.m, b.p
	b.plaza(.48, 8)
	glassTower := func(x, y, r, h float64, tiers int) {
		m.dtBegin(1, DtArmor)
		z := .04
		for t := 0; t < tiers; t++ {
			rr := r * (1 - .14*float64(t))
			hh := h / float64(tiers)
			m.Lathe(x, y, z, hh, [][2]float64{{0, rr}, {.85, rr}, {.9, rr * 1.08}, {1, rr * 1.04}}, 8, p.wall, true)
			m.dtBegin(2, DtArmor)
			for j := 0; j < 3; j++ {
				zz := z + hh*(.15+.25*float64(j))
				m.Lathe(x, y, zz, hh*.12, [][2]float64{{0, rr * 1.01}, {1, rr * 1.01}}, 8, p.win, false)
				phGlowLast(m, 16)
			}
			for v := 0; v < 8; v++ {
				a := (float64(v) + .5) / 8 * 2 * math.Pi
				m.BevelBox(Frame{v3(x+rr*1.0*math.Cos(a), y+rr*1.0*math.Sin(a), z+hh*.45), V3{math.Cos(a), math.Sin(a), 0}, V3{-math.Sin(a), math.Cos(a), 0}, V3{0, 0, 1}}, .006, .008, hh*.45, .002, p.wall2, p.wall2)
			}
			m.dtBegin(1, DtArmor)
			z += hh
		}
		m.Rod(v3(x, y, z), v3(x, y, z+.12), .006, .002, 5, p.wall2)
		dtBlobAt(m, v3(x, y, z+.12), .008, .008, .008, 6, hexc(0xff4040))
		phGlowLast(m, 40)
	}
	pad := func(x, y, r float64) {
		m.dtBegin(2, DtArmor)
		m.Lathe(x, y, .04, .03, [][2]float64{{0, r}, {1, r * .96}}, 16, p.wall2, true)
		m.Torus(v3(x, y, .072), v3(0, 0, 1), r*.8, .004, 16, 3, hexc(0xffd040))
		m.Face(hexc(0xffd040), v3(x-r*.3, y-r*.35, .0715), v3(x-r*.18, y-r*.35, .0715), v3(x-r*.18, y+r*.35, .0715), v3(x-r*.3, y+r*.35, .0715))
		m.Face(hexc(0xffd040), v3(x+r*.18, y-r*.35, .0715), v3(x+r*.3, y-r*.35, .0715), v3(x+r*.3, y+r*.35, .0715), v3(x+r*.18, y+r*.35, .0715))
		m.Face(hexc(0xffd040), v3(x-r*.18, y-r*.06, .0715), v3(x+r*.18, y-r*.06, .0715), v3(x+r*.18, y+r*.06, .0715), v3(x-r*.18, y+r*.06, .0715))
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			dtBlobAt(m, v3(x+r*.92*math.Cos(a), y+r*.92*math.Sin(a), .072), .006, .006, .004, 5, p.trim)
		}
		phGlowLast(m, 8*30)
	}
	switch k {
	case BTownCenter:
		b.block(-.3, -.3, .3, .3, .04, .22, p.wall2, p.trim)
		b.windows(-.3, -.3, .3, .3, .04, .22, 8, 8, 2, .035, .04, false)
		glassTower(0, 0, .16, .7, 4)
		glassTower(-.3, .28, .07, .42, 3)
		glassTower(.3, -.28, .07, .36, 3)
		pad(.3, .28, .12)
		m.dtBegin(2, DtArmor)
		m.Tube(v3(-.08, .08, .5), v3(-.27, .26, .34), .02, 8, p.wall)
		m.Glow(p.win, v3(-.1, .1, .51), v3(-.25, .25, .355), v3(-.25, .25, .365), v3(-.1, .1, .52))
		b.banner(-.4, -.42, .04, .3, p.pc)
		b.banner(.42, -.4, .04, .3, p.pc)
		for i := 0; i < 4; i++ {
			b.lamp(-.4+.25*float64(i), -.44)
		}
		b.crates(-.42, .36, 6)
	case BBarracks:
		b.block(-.38, -.22, .26, .22, .04, .26, p.wall, p.trim)
		b.windows(-.38, -.22, .26, .22, .04, .26, 7, 4, 2, .03, .035, false)
		m.dtBegin(1, DtArmor)
		m.Extrude(Frame{v3(0, 0, 0), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, [][2]float64{{-.36, .26}, {.24, .26}, {.2, .33}, {-.32, .33}}, -.2, .2, .01, p.roof, p.roof)
		glassTower(.36, .26, .07, .4, 3)
		b.door(-.06, -.222, .04, .1, .1, v3(0, -1, 0))
		pad(.34, -.24, .11)
		for i := 0; i < 5; i++ {
			m.Lathe(-.36+.07*float64(i), .36, .04, .04, [][2]float64{{0, .025}, {1, .022}}, 10, p.roof2, true)
		}
		b.banner(-.4, -.3, .04, .32, p.pc)
		b.lamp(.1, -.3)
		b.lamp(-.25, -.3)
	case BSiege:
		m.dtBegin(1, DtArmor)
		m.Extrude(Frame{v3(0, 0, 0), V3{0, 1, 0}, V3{1, 0, 0}, V3{0, 0, 1}}, [][2]float64{{-.36, .04}, {.36, .04}, {.36, .2}, {.24, .3}, {-.24, .3}, {-.36, .2}}, -.38, .2, .01, p.wall2, p.roof)
		for i := 0; i < 3; i++ {
			x := -.3 + .2*float64(i)
			m.Face(p.dark, v3(x-.07, -.3601, .04), v3(x+.07, -.3601, .04), v3(x+.07, -.3601, .17), v3(x-.07, -.3601, .17))
			for j := 0; j < 5; j++ {
				m.Groove(v3(x-.07, -.362, .05+.025*float64(j)), v3(x+.07, -.362, .05+.025*float64(j)), v3(0, -1, 0), .003, p.wall2.Scale(.6))
			}
			m.Glow(hexc(0xffc040), v3(x-.07, -.362, .175), v3(x+.07, -.362, .175), v3(x+.07, -.362, .185), v3(x-.07, -.362, .185))
		}
		b.windows(-.38, -.36, .2, .36, .2, .29, 6, 7, 1, .03, .03, false)
		for i := 0; i < 3; i++ {
			x := .3
			y := -.25 + .25*float64(i)
			m.Lathe(x, y, .04, .3+.05*float64(i), [][2]float64{{0, .045}, {.9, .04}, {1, .05}}, 12, p.wall2.Scale(.8), true)
			m.Torus(v3(x, y, .2), v3(0, 0, 1), .045, .006, 12, 4, p.trim)
		}
		m.dtBegin(2, DtArmor)
		m.Rod(v3(-.3, .3, .3), v3(.1, .3, .3), .01, .01, 6, hexc(0xe0b020))
		m.Rod(v3(-.3, .3, .3), v3(-.3, .3, .5), .012, .012, 6, hexc(0xe0b020))
		m.Rod(v3(-.3, .3, .5), v3(.05, .3, .5), .01, .008, 6, hexc(0xe0b020))
		b.crates(-.44, -.44, 9)
		b.banner(.42, .42, .04, .3, p.pc)
		// roof vents, skylights and cargo containers
		m.dtBegin(2, DtArmor)
		for i := 0; i < 4; i++ {
			for j := 0; j < 2; j++ {
				x, y := -.3+.14*float64(i), -.2+.3*float64(j)
				m.Lathe(x, y, .3, .03, [][2]float64{{0, .022}, {.7, .02}, {1, .026}}, 10, p.wall2.Scale(.9), true)
				m.Torus(v3(x, y, .33), v3(0, 0, 1), .018, .003, 10, 3, p.dark)
			}
		}
		for i := 0; i < 3; i++ {
			x := -.25 + .18*float64(i)
			m.Glow(p.win, v3(x-.05, -.05, .303), v3(x+.05, -.05, .303), v3(x+.05, .05, .303), v3(x-.05, .05, .303))
			m.BevelBox(axisFrame(v3(x, 0, .305)), .055, .055, .004, .002, p.wall2, p.wall2)
		}
		for i := 0; i < 4; i++ {
			cx, cy := -.42+.0*float64(i), .1+.1*float64(i)
			col := []RGB{hexc(0xb83a2a), hexc(0x3a6ab8), hexc(0xd8a038), hexc(0x4a8a4a)}[i]
			m.BevelBox(axisFrame(v3(cx, cy, .075)), .03, .045, .035, .004, col, col.Scale(1.1))
			for q := 0; q < 5; q++ {
				m.Groove(v3(cx-.031, cy-.04+.02*float64(q), .045), v3(cx-.031, cy-.04+.02*float64(q), .105), v3(-1, 0, 0), .003, col.Scale(.7))
			}
		}
		m.Rod(v3(.42, -.42, .04), v3(.42, -.42, .45), .01, .008, 6, hexc(0xe0b020))
		m.Rod(v3(.42, -.42, .45), v3(.2, -.42, .45), .008, .006, 6, hexc(0xe0b020))
		m.Rod(v3(.24, -.42, .45), v3(.24, -.42, .3), .002, .002, 4, p.dark)
		m.BevelBox(axisFrame(v3(.24, -.42, .29)), .02, .02, .01, .003, p.dark, p.dark)
	case BTower:
		m.dtBegin(1, DtArmor)
		m.Lathe(0, 0, .04, .06, [][2]float64{{0, .2}, {1, .18}}, 8, p.wall2, true)
		m.Lathe(0, 0, .1, .36, [][2]float64{{0, .1}, {.8, .08}, {1, .1}}, 8, p.wall, true)
		b.windowsRing(0, 0, .09, .22, .4, 8, 3)
		m.Lathe(0, 0, .46, .07, [][2]float64{{0, .14}, {1, .13}}, 8, p.wall2, true)
		for _, sd := range []float64{-1, 1} {
			m.Tube(v3(.05, .05*sd, .5), v3(.3, .05*sd, .52), .014, 8, p.dark)
			m.Tube(v3(.26, .05*sd, .52), v3(.3, .05*sd, .52), .02, 8, p.dark.Scale(.7))
		}
		m.Glow(p.trim, v3(.131, -.06, .48), v3(.131, .06, .48), v3(.131, .06, .5), v3(.131, -.06, .5))
		m.Rod(v3(-.06, 0, .53), v3(-.06, 0, .7), .004, .002, 5, p.wall2)
		m.Torus(v3(-.06, 0, .62), v3(0, 0, 1), .03, .003, 10, 3, p.wall2)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			b.lamp(.32*math.Cos(a), .32*math.Sin(a))
		}
		b.windowsRing(0, 0, .19, .055, .08, 8, 1)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 16; i++ {
			a := float64(i) / 16 * 2 * math.Pi
			dtBlobAt(m, v3(.27*math.Cos(a), .27*math.Sin(a), .055), .03, .018, .014, 6, hexc(0x8a8466))
			dtBlobAt(m, v3(.27*math.Cos(a+.2), .27*math.Sin(a+.2), .08), .028, .016, .012, 6, hexc(0x9a9476))
		}
		for i := 0; i < 8; i++ {
			a := (float64(i) + .5) / 8 * 2 * math.Pi
			m.BevelBox(Frame{v3(.1*math.Cos(a), .1*math.Sin(a), .3), V3{math.Cos(a), math.Sin(a), 0}, V3{-math.Sin(a), math.Cos(a), 0}, V3{0, 0, 1}}, .006, .01, .16, .002, p.wall2, p.wall2)
		}
		m.Torus(v3(0, 0, .5), v3(0, 0, 1), .135, .006, 16, 4, p.trim)
		phGlowLast(m, 64)
	}
}

// windowsRing puts lit slit windows around a vertical axis.
func (b *bKit) windowsRing(x, y, r, z0, z1 float64, n, rows int) {
	m := b.m
	for j := 0; j < rows; j++ {
		z := z0 + (z1-z0)*float64(j)/float64(rows)
		for i := 0; i < n; i++ {
			a := (float64(i) + .5) / float64(n) * 2 * math.Pi
			o := v3(x+r*1.02*math.Cos(a), y+r*1.02*math.Sin(a), z)
			t := v3(-math.Sin(a), math.Cos(a), 0).Mul(r * .2)
			m.Glow(b.p.win, o.Sub(t), o.Add(t), o.Add(t).Add(v3(0, 0, .035)), o.Sub(t).Add(v3(0, 0, .035)))
		}
	}
}

// crystal: golden stone terraces with violet crystal spires and floating rings.
func (b *bKit) crystal(k BKind) {
	m, p := b.m, b.p
	b.plaza(.48, 6)
	shard := func(x, y, z, h, r float64) {
		m.dtBegin(3, DtFacet)
		m.Lathe(x, y, z, h, [][2]float64{{0, r * .6}, {.25, r}, {1, 0}}, 6, p.roof, false)
		m.Lathe(x, y, z+h*.1, h*.8, [][2]float64{{0, r * .5}, {1, 0}}, 6, p.win, false)
		phGlowLast(m, 12)
	}
	terrace := func(r float64, tiers int, z float64) float64 {
		for t := 0; t < tiers; t++ {
			rr := r * (1 - .2*float64(t))
			m.dtBegin(1, DtArmor)
			m.Lathe(0, 0, z, .07, [][2]float64{{0, rr}, {.8, rr * .96}, {1, rr * .9}}, 6, p.wall, true)
			m.dtBegin(2, DtArmor)
			m.Torus(v3(0, 0, z+.07), v3(0, 0, 1), rr*.9, .006, 6, 4, p.trim)
			for i := 0; i < 12; i++ {
				a := float64(i) / 12 * 2 * math.Pi
				q := v3(rr*.84*math.Cos(a), rr*.84*math.Sin(a), z+.07)
				m.Lathe(q.X, q.Y, q.Z, .03, [][2]float64{{0, .008}, {1, 0}}, 5, p.roof, false)
				m.Stud(v3(rr*.97*math.Cos(a), rr*.97*math.Sin(a), z+.05), v3(math.Cos(a), math.Sin(a), 0), .007, .004, p.trim)
			}
			for s2 := 0; s2 < 3; s2++ {
				yy := -rr - .02 + .01*float64(s2)
				m.BevelBox(axisFrame(v3(0, yy*.98+.01*float64(s2), z+.012+.023*float64(s2))), rr*.22, .012, .012, .003, p.wall2, p.wall)
			}
			for i := 0; i < 6; i++ {
				a := float64(i) / 6 * 2 * math.Pi
				o := v3(rr*.9*math.Cos(a+math.Pi/6), rr*.9*math.Sin(a+math.Pi/6), z+.02)
				t := v3(-math.Sin(a+math.Pi/6), math.Cos(a+math.Pi/6), 0).Mul(rr * .18)
				m.Glow(p.win, o.Sub(t), o.Add(t), o.Add(t.Mul(.6)).Add(v3(0, 0, .035)), o.Sub(t.Mul(.6)).Add(v3(0, 0, .035)))
			}
			z += .07
		}
		return z
	}
	switch k {
	case BTownCenter:
		z := terrace(.4, 4, .04)
		shard(0, 0, z, .55, .1)
		for i := 0; i < 6; i++ {
			a := float64(i)/6*2*math.Pi + math.Pi/6
			shard(.34*math.Cos(a), .34*math.Sin(a), .11, .25, .04)
			m.Rod(v3(.4*math.Cos(a), .4*math.Sin(a), .04), v3(.4*math.Cos(a), .4*math.Sin(a), .2), .012, .01, 6, p.wall2)
			dtBlobAt(m, v3(.4*math.Cos(a), .4*math.Sin(a), .21), .016, .016, .016, 8, p.trim)
		}
		m.Torus(v3(0, 0, z+.38), v3(0, 0, 1), .16, .008, 24, 4, p.trim)
		m.Torus(v3(0, 0, z+.48), v3(0, 0, 1), .11, .006, 20, 4, p.win)
		phGlowLast(m, 80)
		b.banner(-.44, -.44, .04, .3, p.pc)
	case BBarracks:
		b.block(-.36, -.24, .2, .24, .04, .24, p.wall, p.trim)
		b.windows(-.36, -.24, .2, .24, .06, .22, 6, 4, 2, .025, .05, true)
		m.dtBegin(1, DtArmor)
		m.Extrude(Frame{v3(0, 0, 0), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, [][2]float64{{-.38, .24}, {.22, .24}, {.12, .32}, {-.28, .32}}, -.22, .22, .01, p.wall2, p.trim)
		for i := 0; i < 4; i++ {
			shard(-.3+.14*float64(i), 0, .32, .18, .035)
		}
		for i := 0; i < 3; i++ {
			y := -.2 + .2*float64(i)
			m.Lathe(.34, y, .04, .3, [][2]float64{{0, .04}, {.9, .035}, {1, .045}}, 6, p.wall, true)
			shard(.34, y, .34, .14, .035)
		}
		b.door(-.08, -.242, .04, .1, .12, v3(0, -1, 0))
	case BSiege:
		z := terrace(.42, 2, .04)
		m.dtBegin(1, DtArmor)
		m.Dome(0, 0, z, .28, .2, 18, p.wall2)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			dtRodK(m, []V3{v3(.28*math.Cos(a), .28*math.Sin(a), z), v3(.22*math.Cos(a), .22*math.Sin(a), z+.13), v3(0, 0, z+.2)}, [][2]float64{{0, .012}, {1, .006}}, 8, 8, p.trim)
		}
		m.Torus(v3(0, 0, z+.28), v3(0, 0, 1), .14, .01, 20, 4, p.win)
		m.Torus(v3(0, 0, z+.34), v3(0, 0, 1), .09, .008, 18, 4, p.win)
		phGlowLast(m, 140)
		shard(0, 0, z+.18, .3, .05)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			shard(.4*math.Cos(a), .4*math.Sin(a), .04, .2, .04)
		}
	case BTower:
		m.dtBegin(1, DtArmor)
		m.Lathe(0, 0, .04, .1, [][2]float64{{0, .2}, {1, .16}}, 6, p.wall, true)
		m.Lathe(0, 0, .14, .22, [][2]float64{{0, .08}, {1, .06}}, 6, p.wall2, true)
		b.windowsRing(0, 0, .07, .18, .3, 6, 2)
		shard(0, 0, .36, .34, .07)
		for i := 0; i < 3; i++ {
			m.Torus(v3(0, 0, .45+.08*float64(i)), v3(0, 0, 1), .12-.02*float64(i), .006, 18, 4, p.trim)
		}
		for i := 0; i < 3; i++ {
			a := float64(i) / 3 * 2 * math.Pi
			shard(.18*math.Cos(a), .18*math.Sin(a), .14, .14, .03)
		}
		terrace(.28, 1, .04)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 6; i++ {
			a := (float64(i) + .5) / 6 * 2 * math.Pi
			q := v3(.24*math.Cos(a), .24*math.Sin(a), .11)
			m.Lathe(q.X, q.Y, q.Z, .08, [][2]float64{{0, .014}, {.9, .012}, {1, .016}}, 8, p.wall2, true)
			dtBlobAt(m, q.Add(v3(0, 0, .095)), .012, .012, .012, 8, p.win)
			phGlowLast(m, 40)
		}
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			m.BevelBox(Frame{v3(.075*math.Cos(a), .075*math.Sin(a), .25), V3{math.Cos(a), math.Sin(a), 0}, V3{-math.Sin(a), math.Cos(a), 0}, V3{0, 0, 1}}, .006, .01, .1, .002, p.trim, p.trim)
		}
	}
}

// hive: organic chitin domes and spires with glowing pores, ribs and tubes.
func (b *bKit) hive(k BKind) {
	m, p := b.m, b.p
	m.dtBegin(1, DtOrganic)
	m.Lathe(0, 0, 0, .05, [][2]float64{{0, .5}, {.6, .46}, {1, .4}}, 24, p.pave, true)
	for i := 0; i < 16; i++ {
		a := float64(i) / 16 * 2 * math.Pi
		dtBlobAt(m, v3(.42*math.Cos(a), .42*math.Sin(a), .04), .05+.02*dtHash(i, 1), .04, .03, 8, p.pave2)
	}
	dome := func(x, y, r, h float64, ribs int) {
		m.dtBegin(1, DtOrganic)
		m.Lathe(x, y, .04, h, [][2]float64{{0, r}, {.4, r * .95}, {.8, r * .6}, {1, r * .15}}, 18, p.wall, true)
		m.dtBegin(2, DtOrganic)
		for i := 0; i < ribs; i++ {
			a := float64(i) / float64(ribs) * 2 * math.Pi
			ca, sa := math.Cos(a), math.Sin(a)
			dtRodK(m, []V3{v3(x+r*1.02*ca, y+r*1.02*sa, .04), v3(x+r*.98*ca, y+r*.98*sa, .04+h*.4), v3(x+r*.62*ca, y+r*.62*sa, .04+h*.8), v3(x+r*.16*ca, y+r*.16*sa, .04+h)}, [][2]float64{{0, r * .09}, {1, r * .03}}, 6, 10, p.roof)
			for j := 0; j < 2; j++ {
				t := .3 + .3*float64(j)
				rr := r * (1 - .45*t*t)
				b2 := a + math.Pi/float64(ribs)
				dtBlobAt(m, v3(x+rr*math.Cos(b2), y+rr*math.Sin(b2), .04+h*t), r*.07, r*.07, r*.07, 6, p.win)
				phGlowLast(m, 40)
			}
		}
		dtBlobAt(m, v3(x, y, .04+h), r*.18, r*.18, r*.12, 8, p.win)
		phGlowLast(m, 60)
	}
	spire := func(x, y, h, r float64) {
		m.dtBegin(1, DtOrganic)
		dtRodK(m, []V3{v3(x, y, .04), v3(x+.02, y, .04+h*.4), v3(x-.01, y+.02, .04+h*.8), v3(x+.02, y, .04+h)}, [][2]float64{{0, r}, {.7, r * .5}, {1, .003}}, 10, 12, p.roof)
		for j := 0; j < 4; j++ {
			z := .04 + h*(.15+.18*float64(j))
			m.Torus(v3(x+.01, y+.005, z), v3(0, 0, 1), r*(1-.18*float64(j)), r*.12, 12, 4, p.roof2)
		}
	}
	tube := func(a, c V3) {
		m.dtBegin(2, DtOrganic)
		mid := lerp3(a, c, .5).Add(v3(0, 0, .08))
		dtRodK(m, []V3{a, mid, c}, [][2]float64{{0, .02}, {1, .02}}, 8, 10, p.wall2)
	}
	switch k {
	case BTownCenter:
		dome(0, 0, .22, .32, 10)
		spire(-.3, .26, .5, .05)
		spire(.32, -.2, .38, .04)
		spire(.28, .3, .3, .035)
		dome(-.28, -.24, .12, .16, 6)
		tube(v3(-.2, -.18, .1), v3(-.14, -.08, .2))
		tube(v3(.2, .2, .08), v3(.1, .1, .25))
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			dtBlobAt(m, v3(.4*math.Cos(a), .4*math.Sin(a)+.02, .06), .03, .03, .04, 8, p.wall2)
			dtBlobAt(m, v3(.4*math.Cos(a), .4*math.Sin(a)+.02, .09), .012, .012, .012, 6, p.win)
			phGlowLast(m, 40)
		}
	case BBarracks:
		for i := 0; i < 3; i++ {
			dome(-.24+.24*float64(i), -.05+.08*float64(i%2), .13, .2+.04*float64(i%2), 7)
		}
		spire(.3, .3, .32, .04)
		tube(v3(-.14, -.04, .12), v3(-.08, 0, .12))
		tube(v3(.08, .02, .12), v3(.14, -.02, .12))
		for i := 0; i < 6; i++ {
			dtBlobAt(m, v3(-.3+.12*float64(i), .3, .07), .04, .035, .05, 8, p.wall2.Mix(p.win, .2))
		}
	case BSiege:
		dome(0, .04, .25, .24, 12)
		m.dtBegin(2, DtOrganic)
		m.Lathe(0, -.3, .04, .02, [][2]float64{{0, .12}, {1, .11}}, 16, p.dark, true)
		for i := 0; i < 6; i++ {
			a := float64(i)/6*math.Pi + .0
			dtRodK(m, []V3{v3(.12*math.Cos(a), -.3+.12*math.Sin(a)*.3, .05), v3(.18*math.Cos(a), -.36, .2), v3(.08*math.Cos(a), -.32, .32)}, [][2]float64{{0, .015}, {1, .004}}, 6, 8, p.roof)
		}
		spire(-.36, .3, .26, .035)
		spire(.36, .32, .22, .03)
	case BTower:
		spire(0, 0, .55, .09)
		m.dtBegin(2, DtOrganic)
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			dtRodK(m, []V3{v3(.06*math.Cos(a), .06*math.Sin(a), .3), v3(.18*math.Cos(a), .18*math.Sin(a), .4), v3(.22*math.Cos(a), .22*math.Sin(a), .36)}, [][2]float64{{0, .02}, {1, .004}}, 6, 8, p.roof2)
		}
		dtBlobAt(m, v3(0, 0, .48), .06, .06, .05, 10, p.win)
		phGlowLast(m, 80)
		dome(.2, -.2, .08, .1, 5)
	}
}

// knight: Last Knights medieval stone and half-timber with slate roofs.
func (b *bKit) knight(k BKind) {
	m, p := b.m, b.p
	b.plaza(.48, 10)
	timber := func(x0, y0, x1, y1, z0, z1 float64) {
		m.dtBegin(2, DtArmor)
		for _, y := range []float64{y0 - .003, y1 + .003} {
			n := int((x1 - x0) / .06)
			for i := 0; i <= n; i++ {
				x := x0 + (x1-x0)*float64(i)/float64(n)
				m.Rod(v3(x, y, z0), v3(x, y, z1), .005, .005, 4, p.wood)
				if i < n {
					xn := x0 + (x1-x0)*float64(i+1)/float64(n)
					m.Rod(v3(x, y, z0), v3(xn, y, z1), .004, .004, 4, p.wood)
				}
			}
			m.Rod(v3(x0, y, (z0+z1)/2), v3(x1, y, (z0+z1)/2), .005, .005, 4, p.wood)
		}
	}
	house := func(x0, y0, x1, y1, h float64, roof RGB) {
		b.block(x0, y0, x1, y1, .04, .04+h*.45, p.wall2, p.wall2)
		b.block(x0-.01, y0-.01, x1+.01, y1+.01, .04+h*.45, .04+h, p.wall, p.wood)
		timber(x0-.01, y0-.01, x1+.01, y1+.01, .04+h*.45, .04+h)
		b.windows(x0, y0, x1, y1, .04+h*.5, .04+h*.95, int((x1-x0)/.08)+1, int((y1-y0)/.1)+1, 1, .025, .03, false)
		b.gable(x0, y0, x1, y1, .04+h, h*.7, .02, roof, p.wall, 6)
		m.dtBegin(2, DtArmor)
		m.BevelBox(axisFrame(v3(x1-.04, y1-.02, .04+h+h*.5)), .018, .018, h*.35, .004, p.wall2, p.wall2)
	}
	switch k {
	case BTownCenter:
		house(-.34, -.06, .2, .2, .26, p.roof)
		b.roundTower(-.32, -.28, .04, .42, .08, p.wall2, p.roof2, true, .22)
		b.roundTower(.3, .3, .04, .28, .06, p.wall2, p.roof2, false, .16)
		house(.06, -.38, .36, -.16, .16, p.roof.Scale(.9))
		b.door(-.08, -.062, .04, .07, .08, v3(0, -1, 0))
		m.dtBegin(2, DtArmor)
		m.Lathe(-.05, -.26, .04, .03, [][2]float64{{0, .06}, {1, .055}}, 14, p.wall2, true)
		m.Lathe(-.05, -.26, .07, .08, [][2]float64{{0, .015}, {.6, .02}, {1, .012}}, 8, p.wall2, true)
		dtBlobAt(m, v3(-.05, -.26, .17), .02, .02, .03, 8, hexc(0xb8bcc4))
		for i := 0; i < 3; i++ {
			b.banner(-.42+.12*float64(i), .38, .04, .26, p.pc)
		}
		b.barrels(.3, -.08, 4)
		b.crates(.32, .06, 4)
		b.lamp(-.2, -.36)
	case BBarracks:
		house(-.36, -.2, .16, .16, .24, p.roof)
		b.roundTower(.3, -.26, .04, .34, .07, p.wall2, p.roof2, true, .18)
		b.fence(.0, .3, .4, .3, 10, p.wood)
		b.fence(.4, .3, .4, -.1, 10, p.wood)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 3; i++ {
			x := .12 + .1*float64(i)
			m.Rod(v3(x, .16, .04), v3(x, .16, .14), .006, .006, 5, p.wood)
			dtBlobAt(m, v3(x, .16, .15), .018, .014, .025, 8, hexc(0xd8c890))
		}
		for i := 0; i < 4; i++ {
			m.Rod(v3(-.32+.05*float64(i), .26, .04), v3(-.3+.05*float64(i), .26, .22), .003, .003, 4, p.wood.Scale(.8))
			m.Cone(-.3+.05*float64(i), .26, .22, .03, .006, 5, hexc(0xb8bcc4))
		}
		b.door(-.1, -.202, .04, .07, .08, v3(0, -1, 0))
		b.banner(-.42, -.3, .04, .3, p.pc)
		b.barrels(-.42, .26, 3)
	case BSiege:
		house(-.36, .04, .1, .34, .2, p.roof)
		m.dtBegin(1, DtArmor)
		for _, x := range []float64{.1, .4} {
			for _, y := range []float64{-.4, -.04} {
				m.Rod(v3(x, y, .04), v3(x, y, .26), .01, .01, 6, p.wood)
			}
		}
		b.gable(.1, -.4, .4, -.04, .26, .1, .02, p.roof2, p.wood, 5)
		// trebuchet under construction
		m.dtBegin(2, DtArmor)
		m.Rod(v3(-.3, -.3, .04), v3(-.2, -.2, .3), .008, .008, 5, p.wood)
		m.Rod(v3(-.1, -.3, .04), v3(-.2, -.2, .3), .008, .008, 5, p.wood)
		m.Rod(v3(-.3, -.1, .04), v3(-.2, -.2, .3), .008, .008, 5, p.wood)
		m.Rod(v3(-.4, -.24, .14), v3(-.0, -.16, .44), .007, .005, 5, p.wood.Scale(.9))
		m.BevelBox(axisFrame(v3(-.38, -.24, .1)), .03, .03, .04, .005, p.dark, p.dark)
		for i := 0; i < 3; i++ {
			m.Wheel(Frame{v3(.25, -.22, .07), V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, v3(.14+.1*float64(i), -.3, .07), .03, .01, 12, p.wood, p.dark)
		}
		b.crates(.16, .2, 6)
		b.barrels(.3, .3, 3)
	case BTower:
		m.dtBegin(1, DtArmor)
		b.block(-.18, -.18, .18, .18, .04, .1, p.wall2, p.wall2)
		b.roundTower(0, 0, .1, .44, .11, p.wall2, p.roof, true, 0)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			b.roundTower(.17*math.Cos(a), .17*math.Sin(a), .04, .18, .04, p.wall2, p.roof, false, .08)
		}
		m.Lathe(0, 0, .55, .14, [][2]float64{{0, .1}, {1, 0}}, 12, p.roof, false)
		b.banner(0, 0, .69, .14, p.pc)
	}
}

// elf: white stone, slender leaf-roofed towers, arches and living trees.
func (b *bKit) elf(k BKind) {
	m, p := b.m, b.p
	b.plaza(.48, 6)
	leafTower := func(x, y, h, r float64) {
		m.dtBegin(1, DtArmor)
		m.Lathe(x, y, .04, h, [][2]float64{{0, r * 1.3}, {.1, r}, {.85, r * .8}, {.95, r * 1.2}, {1, r * 1.1}}, 14, p.wall, true)
		m.dtBegin(2, DtArmor)
		for j := 0; j < 3; j++ {
			m.Torus(v3(x, y, .04+h*(.3+.22*float64(j))), v3(0, 0, 1), r*(.95-.05*float64(j)), r*.06, 14, 4, p.trim)
		}
		b.windowsRing(x, y, r*.9, .04+h*.4, .04+h*.85, 4, 2)
		m.dtBegin(1, DtOrganic)
		for i := 0; i < 6; i++ {
			a := float64(i) / 6 * 2 * math.Pi
			top := v3(x, y, .04+h+r*3.2)
			base := v3(x+r*1.4*math.Cos(a), y+r*1.4*math.Sin(a), .04+h+r*.2)
			mid := lerp3(base, top, .5).Add(v3(r*.5*math.Cos(a), r*.5*math.Sin(a), 0))
			m.Face(p.roof, base, mid, top)
			m.Face(p.roof2, top, mid, v3(x+r*1.4*math.Cos(a+math.Pi/3), y+r*1.4*math.Sin(a+math.Pi/3), .04+h+r*.2))
		}
		m.Rod(v3(x, y, .04+h+r*3.2), v3(x, y, .04+h+r*4.2), .003, .001, 5, p.trim)
	}
	tree := func(x, y, h float64) {
		m.dtBegin(1, DtOrganic)
		dtRodK(m, []V3{v3(x, y, .04), v3(x+.01, y, .04+h*.5), v3(x-.01, y+.01, .04+h*.8)}, [][2]float64{{0, .022}, {1, .01}}, 8, 8, hexc(0x8a7a6a))
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			dtBlobAt(m, v3(x+.04*math.Cos(a), y+.04*math.Sin(a), .04+h*(.8+.1*float64(i%2))), .05, .05, .04, 8, hexc(0x4a9a5a).Scale(.9+.1*float64(i%2)))
		}
		dtBlobAt(m, v3(x, y, .04+h), .05, .05, .05, 8, hexc(0x5aaa6a))
	}
	arch := func(a, c V3, h float64) {
		m.dtBegin(2, DtArmor)
		mid := lerp3(a, c, .5).Add(v3(0, 0, h))
		dtRodK(m, []V3{a, lerp3(a, mid, .5).Add(v3(0, 0, h*.3)), mid, lerp3(mid, c, .5).Add(v3(0, 0, h*.3)), c}, [][2]float64{{0, .012}, {1, .012}}, 8, 12, p.wall)
	}
	switch k {
	case BTownCenter:
		m.dtBegin(1, DtArmor)
		m.Lathe(0, 0, .04, .08, [][2]float64{{0, .3}, {1, .27}}, 20, p.wall2, true)
		leafTower(0, 0, .5, .09)
		for i := 0; i < 5; i++ {
			a := float64(i)/5*2*math.Pi + .4
			x, y := .3*math.Cos(a), .3*math.Sin(a)
			leafTower(x, y, .2+.06*float64(i%3), .045)
			arch(v3(x*.7, y*.7, .12), v3(x*.25, y*.25, .3), .05)
		}
		tree(-.38, .38, .25)
		tree(.4, -.38, .22)
		m.dtBegin(2, DtArmor)
		m.Lathe(0, -.38, .04, .02, [][2]float64{{0, .07}, {1, .07}}, 16, p.wall2, true)
		m.Lathe(0, -.38, .06, .005, [][2]float64{{0, .06}, {1, .06}}, 16, hexc(0x6ab8d8), true)
	case BBarracks:
		b.block(-.34, -.18, .14, .18, .04, .2, p.wall, p.trim)
		b.windows(-.34, -.18, .14, .18, .06, .18, 5, 3, 1, .025, .07, true)
		m.dtBegin(1, DtOrganic)
		m.CurvedHip(-.37, -.21, .17, .21, .2, .14, .03, p.roof)
		leafTower(.3, .22, .3, .05)
		leafTower(.3, -.22, .24, .04)
		arch(v3(.3, .16, .1), v3(.3, -.16, .1), .1)
		for i := 0; i < 3; i++ {
			m.dtBegin(2, DtArmor)
			m.Rod(v3(-.3+.08*float64(i), .3, .04), v3(-.3+.08*float64(i), .3, .16), .006, .004, 6, p.wood)
			m.Lathe(-.3+.08*float64(i), .305, .1, .005, [][2]float64{{0, .03}, {1, .03}}, 14, hexc(0xd8a040), true)
		}
		tree(-.4, -.36, .2)
	case BSiege:
		b.block(-.36, -.1, .1, .3, .04, .18, p.wall, p.trim)
		b.windows(-.36, -.1, .1, .3, .06, .16, 5, 4, 1, .025, .06, true)
		m.dtBegin(1, DtOrganic)
		m.Dome(-.13, .1, .18, .18, .14, 18, p.roof)
		leafTower(.3, .3, .26, .045)
		m.dtBegin(2, DtArmor)
		m.Rod(v3(.0, -.3, .1), v3(.3, -.2, .1), .006, .004, 6, p.wood)
		dtRodK(m, []V3{v3(.15, -.42, .1), v3(.1, -.25, .14), v3(.15, -.08, .1)}, [][2]float64{{0, .008}, {1, .008}}, 8, 10, p.wood)
		m.BevelBox(axisFrame(v3(.15, -.25, .07)), .1, .03, .03, .006, p.wood, p.wood)
		tree(.38, -.38, .2)
		tree(-.4, -.38, .18)
	case BTower:
		leafTower(0, 0, .48, .08)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 3; i++ {
			a := float64(i) / 3 * 2 * math.Pi
			arch(v3(.25*math.Cos(a), .25*math.Sin(a), .04), v3(.07*math.Cos(a), .07*math.Sin(a), .3), .04)
		}
		dtBlobAt(m, v3(0, 0, .44), .03, .03, .03, 8, p.win)
		phGlowLast(m, 40)
	}
}

// meso: Orius stepped pyramids with carved friezes, stairways and braziers.
func (b *bKit) meso(k BKind) {
	m, p := b.m, b.p
	b.plaza(.48, 8)
	pyramid := func(x, y, r float64, steps int, sh float64) float64 {
		z := .04
		for s := 0; s < steps; s++ {
			rr := r * (1 - .16*float64(s))
			b.block(x-rr, y-rr, x+rr, y+rr, z, z+sh, p.wall, p.trim)
			m.dtBegin(2, DtArmor)
			n := int(rr / .03)
			for i := 0; i < n; i++ {
				t := -rr + 2*rr*(float64(i)+.5)/float64(n)
				for _, q := range [][3]float64{{t, -rr, 0}, {t, rr, 1}, {-rr, t, 2}, {rr, t, 3}} {
					nrm := []V3{v3(0, -1, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(1, 0, 0)}[int(q[2])]
					m.Stud(v3(x+q[0], y+q[1], z+sh*.5).Add(nrm.Mul(.002)), nrm, .008, .004, p.wall2)
				}
			}
			z += sh
		}
		// front stairway
		m.dtBegin(2, DtArmor)
		for s := 0; s < steps*3; s++ {
			zz := .04 + sh*float64(steps)*float64(s)/float64(steps*3)
			yy := y - r - .04 + (r*.84)*float64(s)/float64(steps*3)
			m.BevelBox(axisFrame(v3(x, yy, zz+.008)), r*.22, .02, .008, .002, p.wall2, p.wall)
		}
		return z
	}
	brazier := func(x, y, z float64) {
		m.dtBegin(2, DtArmor)
		m.Lathe(x, y, z, .04, [][2]float64{{0, .012}, {.7, .014}, {1, .028}}, 10, p.trim, true)
		dtBlobAt(m, v3(x, y, z+.05), .02, .02, .03, 8, hexc(0xff8a2a))
		phGlowLast(m, 40)
	}
	shrine := func(x, y, z, r float64) {
		b.block(x-r, y-r, x+r, y+r, z, z+r*1.4, p.wall2, p.trim)
		m.dtBegin(2, DtArmor)
		m.Face(p.dark, v3(x-r*.4, y-r-.002, z), v3(x+r*.4, y-r-.002, z), v3(x+r*.4, y-r-.002, z+r), v3(x-r*.4, y-r-.002, z+r))
		m.dtBegin(1, DtFacet)
		m.Pyramid(x-r*1.1, y-r*1.1, x+r*1.1, y+r*1.1, z+r*1.4, r*.9, p.roof)
		for i := 0; i < 5; i++ {
			m.Stud(v3(x-r+.2*r*float64(i)+.1*r, y-r*1.1, z+r*1.45), v3(0, -1, .5), r*.08, r*.06, p.trim)
		}
	}
	switch k {
	case BTownCenter:
		z := pyramid(0, .04, .32, 4, .07)
		shrine(0, .04, z, .09)
		brazier(-.12, -.12, z)
		brazier(.12, -.12, z)
		for _, sd := range []float64{-1, 1} {
			m.dtBegin(2, DtArmor)
			dtBlobAt(m, v3(.12*sd, -.36, .08), .03, .025, .04, 8, p.wall2)
			dtBlobAt(m, v3(.12*sd+.02, -.37, .11), .02, .02, .02, 8, p.wall2)
			m.Cone(.12*sd, -.38, .12, .04, .01, 5, p.wall)
			brazier(.4*sd, -.4, .04)
			b.banner(.42*sd, .4, .04, .28, p.pc)
		}
		for i := 0; i < 6; i++ {
			b.crates(-.44+.0*float64(i), .3, 1)
		}
	case BBarracks:
		z := pyramid(-.1, .08, .24, 2, .07)
		shrine(-.1, .08, z, .08)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 4; i++ {
			x := .22 + .07*float64(i%2)
			y := -.3 + .12*float64(i)
			m.Lathe(x, y, .04, .14, [][2]float64{{0, .018}, {1, .015}}, 10, p.wall2, true)
			m.Cone(x, y, .18, .03, .022, 8, p.roof)
		}
		b.fence(.16, .4, .44, .4, 8, p.wood)
		brazier(-.36, -.36, .04)
		brazier(.4, .36, .04)
	case BSiege:
		z := pyramid(.16, .16, .2, 2, .06)
		shrine(.16, .16, z, .06)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 3; i++ {
			x := -.3 + .12*float64(i)
			m.Rod(v3(x, -.3, .04), v3(x, -.3, .26), .008, .008, 6, p.wood)
			m.Rod(v3(x, -.04, .04), v3(x, -.04, .26), .008, .008, 6, p.wood)
		}
		m.Hip(-.36, -.36, -.0, .02, .26, .08, .02, .2, hexc(0xc8a860))
		dtBlobAt(m, v3(-.2, .25, .08), .08, .05, .04, 10, hexc(0x5a8a4a))
		b.crates(-.44, .32, 6)
		b.barrels(.28, -.38, 4)
	case BTower:
		z := pyramid(0, 0, .16, 3, .07)
		m.dtBegin(1, DtArmor)
		m.Lathe(0, 0, z, .2, [][2]float64{{0, .06}, {1, .05}}, 10, p.wall2, true)
		for i := 0; i < 4; i++ {
			a := float64(i) / 4 * 2 * math.Pi
			m.BevelBox(Frame{v3(.055*math.Cos(a), .055*math.Sin(a), z+.22), V3{math.Cos(a), math.Sin(a), 0}, V3{-math.Sin(a), math.Cos(a), 0}, V3{0, 0, 1}}, .01, .02, .02, .003, p.trim, p.trim)
		}
		brazier(0, 0, z+.2)
		dtBlobAt(m, v3(0, -.065, z+.12), .03, .015, .035, 8, p.trim)
	}
}

// han: Seonhwan halls with red pillars, curved tiled roofs and pagodas.
func (b *bKit) han(k BKind) {
	m, p := b.m, b.p
	b.plaza(.48, 10)
	hall := func(x0, y0, x1, y1, z, h float64, roofs int) float64 {
		b.block(x0-.02, y0-.02, x1+.02, y1+.02, z, z+.04, p.wall2, p.wall2)
		z += .04
		for r := 0; r < roofs; r++ {
			sh := float64(r) * .03
			b.block(x0+sh, y0+sh, x1-sh, y1-sh, z, z+h, p.wall2.Scale(.95), p.trim)
			m.dtBegin(2, DtArmor)
			nx := int((x1-x0-2*sh)/.05) + 1
			for i := 0; i <= nx; i++ {
				x := x0 + sh + (x1-x0-2*sh)*float64(i)/float64(nx)
				for _, y := range []float64{y0 + sh - .012, y1 - sh + .012} {
					m.Rod(v3(x, y, z), v3(x, y, z+h), .007, .007, 6, p.wall)
				}
			}
			b.windows(x0+sh, y0+sh, x1-sh, y1-sh, z+h*.2, z+h*.9, nx, 2, 1, .02, h*.5, false)
			m.dtBegin(1, DtFacet)
			m.CurvedHip(x0+sh-.06, y0+sh-.06, x1-sh+.06, y1-sh+.06, z+h, h*.7, .05, p.roof)
			m.dtBegin(2, DtFacet)
			for _, c := range [][2]float64{{x0 + sh - .06, y0 + sh - .06}, {x1 - sh + .06, y0 + sh - .06}, {x1 - sh + .06, y1 - sh + .06}, {x0 + sh - .06, y1 - sh + .06}} {
				m.Cone(c[0], c[1], z+h+.02, .03, .008, 5, p.trim)
			}
			for t := 1; t < 5; t++ {
				ff := float64(t) / 5
				m.Rod(v3(x0+sh-.06+.03*ff, (y0+y1)/2-(y1-y0)/2*(1-ff)-.06*(1-ff), z+h+h*.7*ff*.9), v3(x1-sh+.06-.03*ff, (y0+y1)/2-(y1-y0)/2*(1-ff)-.06*(1-ff), z+h+h*.7*ff*.9), .003, .003, 4, p.roof.Scale(.8))
			}
			z += h + h*.25
		}
		return z
	}
	pagoda := func(x, y, r float64, n int) {
		z := .04
		for i := 0; i < n; i++ {
			rr := r * (1 - .12*float64(i))
			b.block(x-rr, y-rr, x+rr, y+rr, z, z+.08, p.wall, p.trim)
			b.windows(x-rr, y-rr, x+rr, y+rr, z+.02, z+.07, 2, 2, 1, .015, .03, false)
			m.dtBegin(1, DtFacet)
			m.CurvedHip(x-rr-.04, y-rr-.04, x+rr+.04, y+rr+.04, z+.08, .05, .03, p.roof)
			z += .1
		}
		m.Rod(v3(x, y, z), v3(x, y, z+.12), .006, .003, 6, p.trim)
		for j := 0; j < 4; j++ {
			m.Torus(v3(x, y, z+.02+.025*float64(j)), v3(0, 0, 1), .012, .003, 8, 3, p.trim)
		}
	}
	lantern := func(x, y float64) {
		m.dtBegin(2, DtArmor)
		m.Lathe(x, y, .04, .1, [][2]float64{{0, .015}, {.5, .008}, {1, .01}}, 8, p.wall2, true)
		m.Lathe(x, y, .14, .03, [][2]float64{{0, .015}, {1, .015}}, 8, hexc(0xffc860), true)
		phGlowLast(m, 20)
		m.Cone(x, y, .17, .025, .022, 8, p.roof)
	}
	switch k {
	case BTownCenter:
		hall(-.2, -.04, .2, .22, .04, .11, 2)
		pagoda(-.34, -.32, .07, 4)
		pagoda(.34, -.32, .06, 3)
		for _, x := range []float64{-.16, .16} {
			lantern(x, -.36)
		}
		m.dtBegin(2, DtArmor)
		for _, x := range []float64{-.06, .06} {
			m.Rod(v3(x, -.42, .04), v3(x, -.42, .24), .01, .01, 6, p.wall)
		}
		m.Rod(v3(-.1, -.42, .22), v3(.1, -.42, .22), .01, .01, 6, p.wall)
		m.dtBegin(1, DtFacet)
		m.CurvedHip(-.12, -.45, .12, -.39, .24, .04, .02, p.roof)
		b.banner(.42, .36, .04, .28, p.pc)
		b.banner(-.42, .36, .04, .28, p.pc)
	case BBarracks:
		hall(-.34, -.16, .14, .16, .04, .12, 1)
		pagoda(.32, .3, .06, 3)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 5; i++ {
			m.Rod(v3(.18+.05*float64(i), -.3, .04), v3(.18+.05*float64(i), -.3, .2), .004, .003, 4, p.wood)
			m.Cone(.18+.05*float64(i), -.3, .2, .04, .01, 4, hexc(0xc0c4cc))
		}
		lantern(-.4, -.36)
		lantern(.0, -.36)
		b.banner(-.42, .36, .04, .3, p.pc)
	case BSiege:
		hall(-.36, .02, .1, .34, .04, .1, 1)
		m.dtBegin(2, DtArmor)
		for _, x := range []float64{.14, .42} {
			for _, y := range []float64{-.42, -.06} {
				m.Rod(v3(x, y, .04), v3(x, y, .22), .01, .01, 6, p.wall)
			}
		}
		m.dtBegin(1, DtFacet)
		m.CurvedHip(.1, -.46, .46, -.02, .22, .08, .03, p.roof)
		b.crates(-.42, -.42, 9)
		b.barrels(.2, .2, 6)
		phCannonCartStatic(m, v3(.28, -.24, .04), p.wood, hexc(0xb8863a))
	case BTower:
		pagoda(0, 0, .14, 5)
		lantern(.3, -.3)
		lantern(-.3, .3)
	}
}

// phCannonCartStatic: small cannon prop on a carriage.
func phCannonCartStatic(m *Mesh, o V3, wood, bronze RGB) {
	m.dtBegin(2, DtArmor)
	m.BevelBox(axisFrame(o.Add(v3(0, 0, .03))), .06, .03, .015, .004, wood, wood)
	for _, sd := range []float64{-1, 1} {
		m.Wheel(Frame{o, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}}, o.Add(v3(-.02, .035*sd, .03)), .03, .01, 12, wood, hexc(0x3a3430))
	}
	m.LatheAxis(o.Add(v3(-.05, 0, .05)), v3(1, 0, .2).Norm(), .14, [][2]float64{{0, .022}, {.15, .024}, {.2, .018}, {.9, .015}, {1, .019}}, 12, bronze, true)
}

// snow: Hargrim snowfield camp — hide tents, timber longhouses, rune stones,
// bone arches and snow drifts.
func (b *bKit) snow(k BKind) {
	m, p := b.m, b.p
	m.dtBegin(1, DtOrganic)
	m.Lathe(0, 0, 0, .04, [][2]float64{{0, .5}, {.7, .48}, {1, .44}}, 24, p.pave, true)
	for i := 0; i < 14; i++ {
		a := float64(i) / 14 * 2 * math.Pi
		dtBlobAt(m, v3(.42*math.Cos(a), .42*math.Sin(a), .04), .07, .05, .025, 8, p.pave2)
	}
	tent := func(x, y, r, h float64) {
		m.dtBegin(1, DtOrganic)
		h *= .75
		r *= 1.1
		m.Lathe(x, y, .04, h, [][2]float64{{0, r}, {.35, r * .78}, {1, r * .08}}, 14, p.roof.Mix(p.wall, .35), false)
		m.dtBegin(2, DtOrganic)
		for i := 0; i < 7; i++ {
			a := float64(i) / 7 * 2 * math.Pi
			m.Rod(v3(x+r*1.02*math.Cos(a), y+r*1.02*math.Sin(a), .04), v3(x+r*.04*math.Cos(a), y+r*.04*math.Sin(a), .04+h*1.15), .004, .003, 4, p.wood)
		}
		for j := 0; j < 3; j++ {
			z := .04 + h*(.2+.25*float64(j))
			m.Torus(v3(x, y, z), v3(0, 0, 1), r*(.86-.26*float64(j)), .004, 14, 3, p.wall2)
		}
		m.Face(p.dark, v3(x-r*.25, y-r*.97, .04), v3(x+r*.25, y-r*.97, .04), v3(x, y-r*.7, .04+h*.4))
		for i := 0; i < 3; i++ {
			a := float64(i)*.8 + .5
			m.Face(p.trim, v3(x+r*.82*math.Cos(a), y+r*.82*math.Sin(a), .04+h*.25), v3(x+r*.82*math.Cos(a+.25), y+r*.82*math.Sin(a+.25), .04+h*.25), v3(x+r*.75*math.Cos(a+.12), y+r*.75*math.Sin(a+.12), .04+h*.35))
		}
	}
	longhouse := func(x0, y0, x1, y1, h float64) {
		m.dtBegin(1, DtArmor)
		b.block(x0, y0, x1, y1, .04, .04+h, p.wall, p.wall2)
		m.dtBegin(2, DtArmor)
		for x := x0; x <= x1+.001; x += .04 {
			for _, y := range []float64{y0 - .004, y1 + .004} {
				m.Rod(v3(x, y, .04), v3(x, y, .04+h), .008, .008, 5, p.wall2)
			}
		}
		b.gable(x0, y0, x1, y1, .04+h, h*1.1, .03, p.roof, p.wall2, 5)
		for _, x := range []float64{x0 - .02, x1 + .02} {
			cy := (y0 + y1) / 2
			dtRodK(m, []V3{v3(x, cy-.03, .04+h+h*.9), v3(x, cy, .04+h+h*1.25), v3(x, cy+.04, .04+h+h*1.4)}, [][2]float64{{0, .008}, {1, .003}}, 6, 8, hexc(0xefe6d0))
		}
		b.door(x0+.002-.001, (y0+y1)/2, .04, .05, h*.7, v3(-1, 0, 0))
	}
	rune := func(x, y, h float64) {
		m.dtBegin(1, DtFacet)
		m.BevelBox(axisFrame(v3(x, y, .04+h/2)), .025, .015, h/2, .008, hexc(0x8a8a90), hexc(0x9a9aa0))
		m.Glow(p.trim, v3(x-.01, y-.016, .04+h*.4), v3(x+.01, y-.016, .04+h*.4), v3(x, y-.016, .04+h*.75))
		m.Glow(p.trim, v3(x-.008, y-.016, .04+h*.2), v3(x+.008, y-.016, .04+h*.2), v3(x+.008, y-.016, .04+h*.28), v3(x-.008, y-.016, .04+h*.28))
	}
	fire := func(x, y float64) {
		m.dtBegin(2, DtOrganic)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			dtBlobAt(m, v3(x+.04*math.Cos(a), y+.04*math.Sin(a), .045), .014, .014, .01, 6, hexc(0x6a6a70))
		}
		dtBlobAt(m, v3(x, y, .06), .025, .025, .035, 8, hexc(0xff8a2a))
		phGlowLast(m, 40)
	}
	switch k {
	case BTownCenter:
		longhouse(-.32, -.08, .18, .16, .14)
		tent(.3, -.26, .12, .26)
		tent(-.28, -.3, .1, .22)
		tent(.32, .3, .09, .2)
		fire(0, -.28)
		for i := 0; i < 5; i++ {
			a := float64(i)/5*math.Pi + .3
			rune(-.42+.06*float64(i), .4-.02*math.Sin(a), .12+.03*float64(i%2))
		}
		m.dtBegin(2, DtOrganic)
		dtRodK(m, []V3{v3(-.1, .3, .04), v3(-.06, .32, .25), v3(.06, .32, .25), v3(.1, .3, .04)}, [][2]float64{{0, .015}, {1, .015}}, 8, 14, hexc(0xefe6d0))
		b.banner(-.44, -.44, .04, .3, p.pc)
	case BBarracks:
		longhouse(-.36, -.14, .12, .14, .12)
		tent(.28, .26, .1, .22)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 4; i++ {
			x := .18 + .07*float64(i)
			m.Rod(v3(x, -.3, .04), v3(x, -.3, .16), .008, .007, 5, p.wood)
			dtBlobAt(m, v3(x, -.3, .17), .02, .02, .02, 8, hexc(0xefe6d0))
		}
		b.fence(.14, -.4, .44, -.4, 8, p.wood)
		fire(-.1, -.32)
		rune(-.42, .36, .14)
	case BSiege:
		longhouse(-.36, .06, .06, .32, .12)
		m.dtBegin(2, DtArmor)
		for i := 0; i < 3; i++ {
			m.Rod(v3(.1+.1*float64(i), -.36, .04), v3(.15+.1*float64(i), -.1, .3), .01, .009, 6, p.wood)
		}
		m.Rod(v3(.08, -.1, .3), v3(.4, -.1, .3), .009, .009, 6, p.wood)
		m.BevelBox(axisFrame(v3(.25, -.2, .08)), .05, .05, .04, .01, hexc(0x8a8a90), hexc(0x9a9aa0))
		for i := 0; i < 5; i++ {
			dtBlobAt(m, v3(-.4+.06*float64(i), -.36, .07), .03, .03, .03, 8, hexc(0x8a8a90))
		}
		fire(-.2, -.18)
	case BTower:
		m.dtBegin(1, DtArmor)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			m.Rod(v3(.18*math.Cos(a), .18*math.Sin(a), .04), v3(.08*math.Cos(a), .08*math.Sin(a), .44), .016, .012, 6, p.wood)
		}
		for j := 0; j < 3; j++ {
			z := .14 + .12*float64(j)
			r := .16 - .03*float64(j)
			for i := 0; i < 4; i++ {
				a := float64(i)/4*2*math.Pi + math.Pi/4
				c := float64(i+1)/4*2*math.Pi + math.Pi/4
				m.Rod(v3(r*math.Cos(a), r*math.Sin(a), z), v3(r*math.Cos(c), r*math.Sin(c), z), .006, .006, 4, p.wood.Scale(.9))
			}
		}
		b.block(-.11, -.11, .11, .11, .44, .5, p.wall, p.wall2)
		tent(0, 0, .13, .12)
		fire(.3, -.3)
		rune(-.3, .3, .14)
	}
}

// steam: Talon workshops — brick halls, sawtooth roofs, chimneys, gears and pipes.
func (b *bKit) steam(k BKind) {
	m, p := b.m, b.p
	b.plaza(.48, 8)
	chimney := func(x, y, h float64) {
		m.dtBegin(1, DtArmor)
		m.Lathe(x, y, .04, h, [][2]float64{{0, .04}, {.9, .03}, {.95, .04}, {1, .036}}, 10, p.wall2, true)
		m.dtBegin(2, DtArmor)
		for j := 0; j < 4; j++ {
			m.Torus(v3(x, y, .04+h*(.2+.2*float64(j))), v3(0, 0, 1), .034-.002*float64(j), .004, 10, 3, p.dark)
		}
		for j := 0; j < 3; j++ {
			dtBlobAt(m, v3(x+.02*float64(j), y, .04+h+.04+.05*float64(j)), .03+.012*float64(j), .03+.012*float64(j), .025+.01*float64(j), 8, hexc(0x9a9aa0).Scale(1-.08*float64(j)))
		}
	}
	gear := func(c, ax V3, r float64) {
		m.dtBegin(2, DtArmor)
		m.Torus(c, ax, r, r*.15, 20, 4, p.trim)
		u := ax.Cross(v3(0, 0, 1))
		if u.Len() < .1 {
			u = v3(1, 0, 0)
		}
		u = u.Norm()
		w := ax.Cross(u).Norm()
		for i := 0; i < 10; i++ {
			a := float64(i) / 10 * 2 * math.Pi
			d := u.Mul(math.Cos(a)).Add(w.Mul(math.Sin(a)))
			m.BevelBox(Frame{c.Add(d.Mul(r * 1.18)), d, ax, d.Cross(ax)}, r*.1, r*.08, r*.08, r*.02, p.trim, p.trim)
		}
		for i := 0; i < 4; i++ {
			a := float64(i) / 4 * 2 * math.Pi
			d := u.Mul(math.Cos(a)).Add(w.Mul(math.Sin(a)))
			m.Rod(c, c.Add(d.Mul(r)), r*.06, r*.06, 4, p.trim)
		}
		m.LatheAxis(c.Sub(ax.Mul(r*.1)), ax, r*.2, [][2]float64{{0, r * .2}, {1, r * .2}}, 10, p.dark, true)
	}
	pipe := func(pts ...V3) {
		m.dtBegin(2, DtArmor)
		for i := 0; i+1 < len(pts); i++ {
			m.Tube(pts[i], pts[i+1], .012, 8, hexc(0xb8863a))
			m.Torus(pts[i], pts[i+1].Sub(pts[i]).Norm(), .016, .004, 8, 3, p.dark)
		}
	}
	sawtooth := func(x0, y0, x1, y1, z float64, n int) {
		m.dtBegin(1, DtFacet)
		w := (x1 - x0) / float64(n)
		for i := 0; i < n; i++ {
			xa := x0 + w*float64(i)
			m.Face(p.roof, v3(xa, y0, z), v3(xa+w, y0, z), v3(xa+w, y0, z+.08), v3(xa+w*.2, y0, z+.08))
			m.Face(p.roof, v3(xa+w*.2, y1, z+.08), v3(xa+w, y1, z+.08), v3(xa+w, y1, z), v3(xa, y1, z))
			m.Face(p.roof, v3(xa, y1, z), v3(xa, y0, z), v3(xa+w*.2, y0, z+.08), v3(xa+w*.2, y1, z+.08))
			m.Glow(p.win.Scale(.9), v3(xa+w, y0, z), v3(xa+w, y1, z), v3(xa+w, y1, z+.08), v3(xa+w, y0, z+.08))
			m.Face(p.roof2, v3(xa+w*.2, y0, z+.08), v3(xa+w, y0, z+.08), v3(xa+w, y1, z+.08), v3(xa+w*.2, y1, z+.08))
		}
	}
	switch k {
	case BTownCenter:
		b.block(-.34, -.2, .2, .24, .04, .26, p.wall, p.trim)
		b.windows(-.34, -.2, .2, .24, .05, .25, 7, 5, 2, .03, .05, true)
		b.hipRoof(-.36, -.22, .22, .26, .26, .12, .02, p.roof, 5)
		m.dtBegin(1, DtArmor)
		m.Lathe(-.06, .02, .38, .12, [][2]float64{{0, .06}, {1, .05}}, 12, p.wall2, true)
		m.Dome(-.06, .02, .5, .06, .05, 12, hexc(0xb8863a))
		m.dtBegin(2, DtArmor)
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			m.Rod(v3(-.06, .02, .45), v3(-.06+.04*math.Cos(a), .02+.04*math.Sin(a), .45), .002, .002, 3, p.dark)
		}
		m.Lathe(-.06, -.03, .43, .005, [][2]float64{{0, .045}, {1, .045}}, 16, hexc(0xf0e8d0), true)
		chimney(.32, .3, .5)
		chimney(.36, .1, .38)
		gear(v3(.21, -.1, .18), v3(1, 0, 0), .07)
		pipe(v3(.2, .2, .2), v3(.32, .2, .2), v3(.32, .28, .2))
		b.crates(-.44, -.44, 9)
		b.barrels(.26, -.4, 6)
		b.lamp(-.1, -.3)
		b.lamp(.1, -.3)
	case BBarracks:
		b.block(-.38, -.18, .14, .18, .04, .2, p.wall, p.trim)
		b.windows(-.38, -.18, .14, .18, .05, .19, 6, 4, 1, .03, .07, true)
		b.gable(-.38, -.18, .14, .18, .2, .1, .02, p.roof, p.wall, 5)
		chimney(.0, .1, .38)
		b.door(-.12, -.182, .04, .07, .09, v3(0, -1, 0))
		m.dtBegin(2, DtArmor)
		for i := 0; i < 4; i++ {
			m.LatheAxis(v3(.24+.06*float64(i), -.3, .1), v3(0, 1, .4).Norm(), .1, [][2]float64{{0, .014}, {1, .012}}, 8, p.dark, true)
		}
		b.barrels(.24, .26, 6)
		b.banner(-.42, -.3, .04, .3, p.pc)
	case BSiege:
		b.block(-.4, -.32, .26, .32, .04, .2, p.wall, p.trim)
		sawtooth(-.4, -.32, .26, .32, .2, 5)
		for i := 0; i < 2; i++ {
			x := -.24 + .3*float64(i)
			m.Face(p.dark, v3(x-.08, -.322, .04), v3(x+.08, -.322, .04), v3(x+.08, -.322, .17), v3(x-.08, -.322, .17))
			gear(v3(x, -.33, .19), v3(0, 1, 0), .035)
		}
		chimney(.38, .3, .52)
		chimney(.38, .14, .44)
		m.dtBegin(1, DtArmor)
		m.LatheAxis(v3(.3, -.2, .1), v3(1, 0, 0), .16, [][2]float64{{0, .07}, {.1, .08}, {.9, .08}, {1, .07}}, 14, hexc(0x5a5a60), true)
		m.dtBegin(2, DtArmor)
		for j := 0; j < 5; j++ {
			m.Torus(v3(.32+.03*float64(j), -.2, .1), v3(1, 0, 0), .081, .004, 14, 3, hexc(0xb8863a))
		}
		pipe(v3(.38, -.2, .1), v3(.38, -.2, .3), v3(.38, .14, .3))
		gear(v3(.27, .2, .14), v3(1, 0, 0), .06)
	case BTower:
		m.dtBegin(1, DtArmor)
		m.Lathe(0, 0, .04, .1, [][2]float64{{0, .18}, {1, .16}}, 12, p.wall2, true)
		m.Lathe(0, 0, .14, .3, [][2]float64{{0, .1}, {1, .08}}, 12, p.wall, true)
		b.windowsRing(0, 0, .09, .2, .38, 6, 2)
		m.Lathe(0, 0, .44, .06, [][2]float64{{0, .13}, {1, .13}}, 12, hexc(0x5a5a60), true)
		m.Dome(0, 0, .5, .1, .06, 12, hexc(0xb8863a))
		for _, sd := range []float64{-1, 1} {
			m.LatheAxis(v3(.05, .05*sd, .48), v3(1, 0, .1).Norm(), .24, [][2]float64{{0, .02}, {.8, .016}, {1, .022}}, 10, p.dark, true)
		}
		gear(v3(0, -.13, .47), v3(0, 1, 0), .04)
		chimney(-.08, .06, .55)
	}
}

// umar: megalithic giant stonework bound with brass, rune glow and boilers.
func (b *bKit) umar(k BKind) {
	m, p := b.m, b.p
	b.plaza(.48, 5)
	brass := p.trim
	mega := func(x, y, w, d, h float64) {
		m.dtBegin(1, DtFacet)
		m.BevelBox(axisFrame(v3(x, y, .04+h/2)), w, d, h/2, .015, p.wall, p.wall.Scale(1.05))
		m.dtBegin(2, DtArmor)
		for j := 0; j < 2; j++ {
			z := .04 + h*(.25+.5*float64(j))
			m.BevelBox(axisFrame(v3(x, y, z)), w+.006, d+.006, .008, .002, brass, brass)
		}
		for _, q := range []float64{-1, 1} {
			for _, r := range []float64{-1, 1} {
				m.Stud(v3(x+w*q*.8, y-d-.006, .04+h*(.5+.25*r)), v3(0, -1, 0), .01, .006, brass)
			}
		}
		m.Glow(p.win, v3(x-w*.3, y-d-.004, .04+h*.4), v3(x+w*.3, y-d-.004, .04+h*.4), v3(x+w*.3, y-d-.004, .04+h*.43), v3(x-w*.3, y-d-.004, .04+h*.43))
		// coursing: horizontal joints and staggered vertical joints on all faces
		rows := int(h/.05) + 1
		for j := 1; j < rows; j++ {
			z := .04 + h*float64(j)/float64(rows)
			for _, f := range [][4]float64{{-w, -d - .002, w, -d - .002}, {-w, d + .002, w, d + .002}, {-w - .002, -d, -w - .002, d}, {w + .002, -d, w + .002, d}} {
				a, c := v3(x+f[0], y+f[1], z), v3(x+f[2], y+f[3], z)
				n := v3(f[1]+f[3], f[0]+f[2], 0).Norm()
				if f[1] == f[3] {
					n = v3(0, math.Copysign(1, f[1]), 0)
				} else {
					n = v3(math.Copysign(1, f[0]), 0, 0)
				}
				m.Groove(a, c, n, .004, p.wall2)
				L := c.Sub(a).Len()
				cols := int(L/.07) + 1
				for q := 0; q < cols; q++ {
					t := (float64(q) + .5*float64(j%2)) / float64(cols)
					if t <= 0 || t >= 1 {
						continue
					}
					pp := lerp3(a, c, t)
					m.Groove(pp, pp.Add(v3(0, 0, h/float64(rows))), n, .004, p.wall2)
				}
			}
		}
	}
	trilithon := func(x, y, w, h float64, yaw bool) {
		m.dtBegin(1, DtFacet)
		ax, ay := w, 0.0
		if yaw {
			ax, ay = 0, w
		}
		for _, sd := range []float64{-1, 1} {
			m.BevelBox(axisFrame(v3(x+ax*sd, y+ay*sd, .04+h/2)), .025, .025, h/2, .008, p.wall, p.wall)
		}
		hx, hy := w+.04, .03
		if yaw {
			hx, hy = .03, w+.04
		}
		m.BevelBox(axisFrame(v3(x, y, .04+h+.02)), hx, hy, .02, .008, p.wall2, p.wall)
		m.dtBegin(2, DtArmor)
		m.BevelBox(axisFrame(v3(x, y, .04+h+.045)), hx*.6+.01, hy*.6+.01, .006, .002, brass, brass)
	}
	boiler := func(x, y, h, r float64) {
		m.dtBegin(1, DtArmor)
		m.Lathe(x, y, .04, h, [][2]float64{{0, r}, {.1, r * 1.05}, {.85, r * 1.05}, {1, r * .6}}, 14, hexc(0x5a5048), true)
		m.dtBegin(2, DtArmor)
		for j := 0; j < 4; j++ {
			m.Torus(v3(x, y, .04+h*(.15+.22*float64(j))), v3(0, 0, 1), r*1.06, r*.07, 14, 4, brass)
		}
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			m.Stud(v3(x+r*1.06*math.Cos(a), y+r*1.06*math.Sin(a), .04+h*.5), v3(math.Cos(a), math.Sin(a), 0), .008, .006, brass)
		}
		m.Rod(v3(x, y, .04+h), v3(x, y, .04+h+.1), r*.25, r*.2, 8, hexc(0x3a3430))
		dtBlobAt(m, v3(x, y, .04+h+.15), r*.4, r*.4, r*.3, 8, hexc(0xd8d8dc))
	}
	switch k {
	case BTownCenter:
		mega(0, .06, .24, .2, .34)
		m.dtBegin(1, DtFacet)
		m.BevelBox(axisFrame(v3(0, .06, .42)), .28, .24, .04, .012, p.wall2, p.roof)
		mega(0, .06, .14, .12, .62)
		m.dtBegin(1, DtFacet)
		m.Pyramid(-.16, -.08, .16, .2, .66, .14, p.roof)
		for _, sd := range []float64{-1, 1} {
			mega(.36*sd, -.24, .05, .05, .32)
			mega(.36*sd, .32, .05, .05, .26)
			m.dtBegin(1, DtFacet)
			m.BevelBox(axisFrame(v3(.36*sd, .04, .37)), .06, .32, .02, .008, p.wall2, p.wall2)
		}
		boiler(-.2, -.34, .2, .05)
		boiler(.2, -.34, .2, .05)
		trilithon(0, -.4, .09, .18, false)
		trilithon(-.42, .1, .07, .16, true)
		trilithon(.42, .1, .07, .16, true)
		m.dtBegin(2, DtArmor)
		m.Torus(v3(0, -.15, .26), v3(0, 1, 0), .08, .012, 18, 5, brass)
		m.Face(p.dark, v3(-.07, -.141, .04), v3(.07, -.141, .04), v3(.07, -.141, .2), v3(0, -.141, .25), v3(-.07, -.141, .2))
		b.banner(-.44, -.44, .04, .3, p.pc)
	case BBarracks:
		mega(-.12, 0, .22, .16, .26)
		m.dtBegin(1, DtFacet)
		m.BevelBox(axisFrame(v3(-.12, 0, .32)), .26, .2, .03, .01, p.wall2, p.roof)
		for i := 0; i < 3; i++ {
			mega(.3, -.26+.26*float64(i), .04, .04, .22+.05*float64(i%2))
		}
		boiler(-.34, -.3, .16, .045)
		trilithon(-.12, -.36, .08, .15, false)
		m.dtBegin(2, DtArmor)
		m.Face(p.dark, v3(-.2, -.162, .04), v3(-.04, -.162, .04), v3(-.04, -.162, .2), v3(-.2, -.162, .2))
		for i := 0; i < 4; i++ {
			m.Rod(v3(-.19+.05*float64(i), -.165, .04), v3(-.19+.05*float64(i), -.165, .2), .006, .006, 5, brass)
		}
	case BSiege:
		mega(-.16, .12, .24, .22, .24)
		m.dtBegin(1, DtFacet)
		m.BevelBox(axisFrame(v3(-.16, .12, .3)), .28, .26, .03, .01, p.wall2, p.roof)
		boiler(.26, .24, .28, .08)
		boiler(.3, -.04, .22, .06)
		m.dtBegin(2, DtArmor)
		m.Tube(v3(.18, .24, .2), v3(.08, .2, .2), .02, 10, brass)
		m.Tube(v3(.24, -.04, .16), v3(.08, .0, .16), .016, 10, brass)
		m.Face(p.dark, v3(-.3, -.101, .04), v3(-.02, -.101, .04), v3(-.02, -.101, .2), v3(-.3, -.101, .2))
		m.Glow(hexc(0xff8a2a), v3(-.28, -.102, .04), v3(-.04, -.102, .04), v3(-.04, -.102, .06), v3(-.28, -.102, .06))
		for i := 0; i < 4; i++ {
			dtBlobAt(m, v3(-.38+.08*float64(i), -.34, .07), .035, .03, .03, 8, p.wall2)
		}
	case BTower:
		mega(0, 0, .1, .1, .5)
		m.dtBegin(1, DtFacet)
		m.BevelBox(axisFrame(v3(0, 0, .56)), .14, .14, .02, .008, p.wall2, p.roof)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			m.BevelBox(Frame{v3(.12*math.Cos(a), .12*math.Sin(a), .62), V3{math.Cos(a), math.Sin(a), 0}, V3{-math.Sin(a), math.Cos(a), 0}, V3{0, 0, 1}}, .025, .03, .04, .006, p.wall, p.wall)
		}
		m.dtBegin(2, DtArmor)
		m.LatheAxis(v3(.05, 0, .62), v3(1, 0, .15).Norm(), .3, [][2]float64{{0, .04}, {.2, .045}, {.9, .03}, {1, .04}}, 12, brass, true)
		boiler(-.24, .24, .16, .04)
		trilithon(.26, -.26, .06, .14, false)
	}
}

// mir: Mir dragon-court barracks, roost workshop and serpent tower.
func (b *bKit) mir(k BKind) {
	m, p := b.m, b.p
	b.plaza(.48, 8)
	switch k {
	case BBarracks:
		b.block(-.34, -.18, .16, .18, .04, .2, p.wall, p.trim)
		b.windows(-.34, -.18, .16, .18, .06, .18, 6, 4, 1, .025, .07, true)
		m.dtBegin(1, DtFacet)
		m.CurvedHip(-.38, -.22, .2, .22, .2, .12, .04, p.roof)
		phSpire(m, .3, .26, .04, .24, .05, p.wall, p.roof, p.trim, p.win)
		phSpire(m, .3, -.26, .04, .2, .045, p.wall, p.roof, p.trim, p.win)
		m.dtBegin(2, DtArmor)
		dtRodK(m, []V3{v3(-.36, -.24, .26), v3(-.2, -.26, .3), v3(0, -.24, .26), v3(.14, -.26, .3)}, [][2]float64{{0, .01}, {1, .006}}, 6, 12, p.trim)
		b.banner(-.42, .36, .04, .3, p.pc)
	case BSiege:
		m.dtBegin(1, DtArmor)
		m.Lathe(0, 0, .04, .16, [][2]float64{{0, .34}, {1, .3}}, 20, p.wall2, true)
		m.dtBegin(1, DtFacet)
		m.Dome(0, 0, .2, .3, .18, 20, p.roof)
		b.windowsRing(0, 0, .33, .07, .14, 12, 1)
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + math.Pi/4
			phSpire(m, .38*math.Cos(a), .38*math.Sin(a), .04, .18, .04, p.wall, p.roof, p.trim, p.win)
		}
		phSerpent(m, []V3{v3(-.2, -.2, .32), v3(0, -.3, .4), v3(.2, -.2, .36), v3(.26, 0, .42)}, .025, hexc(0x3a8a5a), hexc(0xd8c890), p.trim, p.trim, true)
	case BTower:
		phSpire(m, 0, 0, .04, .42, .08, p.wall, p.roof, p.trim, p.win)
		phSerpent(m, []V3{v3(.1, 0, .06), v3(0, .1, .16), v3(-.1, 0, .26), v3(0, -.1, .36), v3(.1, 0, .46)}, .02, hexc(0x3a8a5a), hexc(0xd8c890), p.trim, p.trim, true)
	}
}
