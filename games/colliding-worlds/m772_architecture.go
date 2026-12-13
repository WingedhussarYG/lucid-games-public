package main

import "math"

// All positions are local to the lot. Keep the shared gate and wall connectors.
type yard42 struct{ fieldPainter }

func (y yard42) windows(x, b, w, d, h float64, n int) {
	m := y.m
	old := m.SetMat(MatGlass)
	for i := 0; i < n; i++ {
		z := .074 + .108*float64(i)
		for j := 0; j < 5; j++ {
			a := float64(j) + .5
			tint := y.canopy.Scale(.7 + .22*float64((i+j)%3))
			if (i*5+j)%9 == 0 {
				tint = hexc(0xe7c68d)
			}
			y.panel(x+w*a/5, b+d+.007, z, w*.153, .008, .049, tint)
			y.panel(x+w+.007, b+d*a/5, z, .008, d*.154, .049, tint)
		}
		y.panel(x+w*.5, b+d+.009, z-.009, w+.013, .014, .01, y.base)
		y.panel(x+w+.009, b+d*.5, z-.009, .014, d+.012, .01, y.base)
	}
	m.SetMat(old)
	for i := 0; i < 4; i++ {
		y.panel(x+.034+w*.07*float64(i), b+.034+d*.15, h+.065, .008, d*.21, .008, y.dark)
	}
	for j := 0; j < 2; j++ {
		y.panel(x+w*(.68+.128*float64(j)), b+d*.29, h+.026, w*.085, d*.33, .017, y.canopy)
	}
	y.panel(x+w*.5, b+d+.016, .04, w*.26, .021, .104, y.dark)
	y.panel(x+w*.5, b+d+.036, .145, w*.37, .085, .016, y.band)
	for i := 0; i < 3; i++ {
		y.panel(x+w*.5, b+d+.026+.015*float64(i), .04, w*.37, .018, .026-.008*float64(i), y.base)
	}
}
func (y yard42) workshop(x, b, w, d, h float64) {
	for i := 0; i < 6; i++ {
		z := .053 + float64(i)*h*.103
		y.panel(x+w+.01, b+d*.5, z, .011, d*.689, .069*h, y.metal)
		t := x + w*(.08+.164*float64(i))
		y.panel(t, b+d+.006, .04+h*.48, .097*w, .01, h*.223, y.canopy)
		y.rod(v3(t, b, h+.048), v3(t, b+d*.5, h+.141), .005, y.base)
		y.rod(v3(t, b+d*.5, h+.141), v3(t, b+d, h+.048), .005, y.base)
	}
	y.panel(x+w*.5, b+d+.008, .041, w, .02, .037, y.shade)
	y.panel(x+w+.012, b+d*.5, .041+h*.72, .023, .789*d, .025, y.band)
	y.light(x+w+.032, b+d*.174, .052+h*.72, .013, hexc(0xffaf4b))
}
func (y yard42) column(x, b, z, h, w float64, cap RGB) {
	y.bevel(x, b, z, w, w, h, .012, y.base)
	y.panel(x, b, z+h, w+.016, w+.016, .017, cap)
}
func (y yard42) beacon(x, b, z float64) {
	y.rod(v3(x, b, z), v3(x, b, z+.176), .009, y.metal)
	y.panel(x, b, z+.119, .135, .024, .019, y.band)
	y.light(x, b, z+.18, .018, hexc(0xf98053))
}
func (y yard42) pipe(x, b, z, x2, b2, z2 float64) {
	a, c := v3(x, b, z), v3(x2, b2, z2)
	y.rod(a, c, .021, y.metal)
	for i := 0; i < 4; i++ {
		t := .045 + .288*float64(i)
		y.rod(lerp3(a, c, t), lerp3(a, c, t+.035), .026, y.band)
	}
}
func (y yard42) trimLot(k BKind, age int, east bool) {
	m := y.m
	for _, q := range []float64{.056, .94} {
		y.panel(.497, q, .04, .887, .011, .009, y.shade)
		y.panel(q, .498, .04, .011, .877, .009, y.shade)
	}
	for i := 0; i < 7; i++ {
		x := .153 + .108*float64(i)
		y.panel(x, .912, .041, .044, .008, .009, y.ivory)
	}
	for _, x := range []float64{.087, .907} {
		y.rod(v3(x, .92, .04), v3(x, .92, .18), .009, y.shade)
		y.panel(x, .919, .18, .042, .028, .014, y.metal)
		y.light(x, .929, .183, .016, hexc(0xffd689))
	}
	// Streetscape, signal cabinets, bollards and marked access lane.
	if k != BFarm && k != BDock && k != BNursery {
		for i := 0; i < 3; i++ {
			x := .703 + .052*float64(i)
			y.column(x, .872, .04, .061, .036, y.band)
		}
		y.bevel(.14, .871, .04, .092, .079, .067, .01, y.metal)
		y.panel(.14, .915, .061, .072, .008, .028, y.dark)
	}
	if east {
		return
	}
	switch k {
	case BTownCenter:
		y.beacon(.315, .383, .067+.108*float64(7+age))
		y.panel(.278, .343, .073+.108*float64(7+age), .217, .026, .033, y.metal)
		y.panel(.836, .531, .041, .092, .241, .01, y.dark)
		for i := 0; i < 3; i++ {
			y.panel(.836, .465+.06*float64(i), .052, .071, .012, .006, y.ivory)
		}
	case BHouse:
		y.column(.551, .32, .265, .162, .069, y.shade)
		y.panel(.826, .297, .04, .116, .341, .021, y.band)
	case BLumber:
		for i := 0; i < 4; i++ {
			b := .23 + .142*float64(i)
			m.Rod(v3(.888, b, .112), v3(.898, b, .112), .047, .048, 10, hexc(0xd3a771))
		}
		y.pipe(.615, .16, .05, .615, .16, .235)
		y.pipe(.615, .16, .235, .615, .744, .235)
	case BMining:
		for _, q := range []float64{.245, .597} {
			for i := 0; i < 5; i++ {
				y.panel(q, .21, .165+.092*float64(i), .146, .038, .019, y.band)
			}
		}
	case BMill:
		for _, q := range []float64{.18, .468, .756} {
			for j := 0; j < 4; j++ {
				m.Cylinder(.24, q, .144+.124*float64(j), .014, .135, 12, y.metal)
			}
		}
		y.pipe(.24, .179, .682, .24, .762, .682)
	case BFarm:
		for i := 0; i < 6; i++ {
			for j := 0; j < 6; j++ {
				y.panel(.463+.078*float64(i), .147+float64(j)*.14, .084, .061, .051, .023, hexc(0xabb84f))
			}
		}
	case BNursery:
		y.pipe(.093, .083, .061, .093, .915, .061)
	case BDock:
		for _, b := range []float64{.143, .827} {
			y.rod(v3(.288, b, .611), v3(.646, b, .844), .017, y.band)
			y.rod(v3(.646, b, .844), v3(.742, b, .682), .01, y.dark)
			y.rod(v3(.742, b, .682), v3(.735, b, .206), .005, y.dark)
		}
	case BBarracks:
		for i := 0; i < 3; i++ {
			y.column(.692, .161+.295*float64(i), .041, .085, .078, y.band)
		}
	case BArchery:
		for i := 0; i < 4; i++ {
			b := .23 + float64(i)*.183
			y.column(.771, b, .04, .139, .035, y.dark)
			m.Rod(v3(.77, b, .219), v3(.789, b, .219), .052, .052, 10, y.band)
		}
	case BStable:
		for i := 0; i < 3; i++ {
			y.panel(.138, .218+.273*float64(i), .042, .124, .043, .009, y.shade)
		}
	case BBlacksmith:
		for _, x := range []float64{.19, .42} {
			m.Cylinder(x, .214, .631, .024, .083, 12, y.shade)
			m.Cylinder(x, .214, .654, .003, .055, 12, y.dark)
		}
		y.pipe(.184, .214, .407, .434, .214, .407)
	case BMarket:
		for i := 0; i < 7; i++ {
			y.panel(.266+.069*float64(i), .671, .278, .033, .419, .007, y.ivory)
		}
	case BUniversity:
		m.Cylinder(.42, .505, .521, .043, .064, 10, y.metal)
		y.beacon(.42, .505, .559)
	case BMonastery:
		y.panel(.264, .264, 1.12, .019, .127, .017, y.band)
	case BSiege:
		for i := 0; i < 3; i++ {
			x := .065 + .283*float64(i)
			for j := 0; j < 4; j++ {
				b := .167 + .19*float64(j)
				y.rod(v3(x, b, .301), v3(x+.217, b, .467), .013, y.shade)
				y.panel(x+.218, b, .431, .049, .021, .039, y.metal)
			}
			y.panel(x+.127, .874, .058, .144, .029, .175, y.dark)
		}
	case BCastle:
		for _, x := range []float64{.17, .829} {
			for _, b := range []float64{.17, .829} {
				m.Dome(x, b, .472, .091, .065, 10, y.metal)
				y.beacon(x, b, .525)
			}
		}
	case BTower:
		y.beacon(.648, .501, .9)
	case BWonder:
		for i := 0; i < 4; i++ {
			x := .224 + .176*float64(i)
			y.column(x, .801, .041, .206, .06, y.band)
		}
	case BAirbase:
		y.beacon(.721, .736, .675)
		for i := 0; i < 7; i++ {
			for _, b := range []float64{.08, .291} {
				y.light(.163+.117*float64(i), b, .064, .01, hexc(0x97e4fb))
			}
		}
	case BDefInf, BDefVeh, BDefAir:
		for i := 0; i < 12; i++ {
			a := math.Pi * float64(i) / 6
			y.bevel(.5+.394*math.Cos(a), .5+.391*math.Sin(a), .043, .107, .109, .069, .023, y.metal)
		}
		if k == BDefAir {
			y.beacon(.5, .5, .329)
		}
	case BSpecA, BTech:
		x, b, z, r := .688, .434, .414, .246
		if k == BTech {
			x, b, z, r = .441, .457, .473, .302
		}
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			y.rod(v3(x+r*math.Cos(a), b+r*math.Sin(a), z), v3(x, b, z+r*.84), .009, y.base)
		}
	case BSpecB:
		y.beacon(.756, .46, .716)
	case BShieldGen:
		y.pipe(.4, .218, .312, .4, .747, .312)
		for _, b := range []float64{.22, .75} {
			m.Cylinder(.4, b, .578, .019, .229, 16, y.band)
			m.Cylinder(.4, b, .598, .01, .178, 16, y.canopy)
		}
	case BPowerGen:
		for _, b := range []float64{.266, .715} {
			for i := 0; i < 9; i++ {
				a := float64(i) * math.Pi * 2 / 9
				y.rod(v3(.298+.211*math.Cos(a), b+.211*math.Sin(a), .047), v3(.298+.119*math.Cos(a), b+.119*math.Sin(a), .444), .008, y.metal)
			}
		}
		y.pipe(.481, .267, .104, .481, .712, .104)
	}
}

// Retain the eastern industrial compounds and their existing variation system;
// silhouettes are augmented in plot space before the standard footprint fit.
func easternWorks42(m *Mesh, c *SFBCtx) {
	if c.F.Key != "cw_soviets" || isGateK(c.K) || isWallK(c.K) {
		return
	}
	steel, stone, red, ink := hexc(0x657078), hexc(0xb4aa94), c.PC.Mix(hexc(0xb52824), .74), hexc(0x383b3b)
	part := NewMesh()
	part.SetMat(MatMetal)
	y := yard42{fieldPainter{m: part, base: stone, metal: steel, band: red, shade: ink, dark: ink, ivory: hexc(0xe0d7be), canopy: hexc(0x4a6272)}}
	y.trimLot(c.K, c.Age, true)
	stack := func(x, b, h float64) {
		part.Frustum(x, b, .04, h, .053, .034, 10, stone)
		for i := 0; i < 3; i++ {
			part.Cylinder(x, b, h-.158+.076*float64(i), .034, .043, 10, red)
		}
		part.Cylinder(x, b, h+.035, .009, .034, 9, ink)
	}
	star := func(x, b, h, r float64) {
		for i := 0; i < 10; i++ {
			at := func(n int) V3 {
				a := float64(n) * math.Pi / 5
				w := r
				if n%2 == 1 {
					w *= .436
				}
				return v3(x+w*math.Sin(a), b, h+w*math.Cos(a))
			}
			part.Face(red, v3(x, b+.033, h), at(i), at(i+1))
		}
	}
	switch c.K {
	case BTownCenter, BCastle, BWonder:
		h := .89 + .063*float64(c.Age)
		if c.K == BWonder {
			h += .422
		}
		if c.K == BCastle {
			h -= .216
		}
		y.bevel(.5, .435, .04, .29, .279, h*.77, .046, stone)
		y.bevel(.5, .435, h*.77, .231, .221, h*.156, .019, red)
		part.Frustum(.5, .435, h*.926, h*.192, .153, .016, 4, steel)
		y.rod(v3(.5, .435, h), v3(.5, .435, h*1.266), .014, steel)
		star(.5, .466, h*1.257, .096)
		for _, x := range []float64{.119, .881} {
			y.column(x, .857, .03, .419, .125, red)
			star(x, .927, .37, .054)
		}
	case BHouse, BBarracks, BMonastery:
		for i := 0; i < 3; i++ {
			x := .141 + .113*float64(i)
			y.column(x, .855, .04, .225, .101, ink)
			y.panel(x, .907, .141, .069, .016, .071, y.canopy)
		}
		if c.K == BBarracks {
			star(.253, .92, .28, .081)
		}
	case BAirbase:
		y.column(.137, .774, .041, .61, .169, red)
		y.bevel(.137, .774, .651, .206, .211, .131, .039, y.canopy)
		y.beacon(.139, .772, .784)
	case BMining, BPowerGen, BBlacksmith, BSiege, BRANuclear, BRAVacuum:
		h := .61 + .043*float64(int(c.K)%5)
		stack(.129, .189, h)
		stack(.129, .422, h*.85)
		y.pipe(.129, .189, h*.53, .129, .422, h*.53)
		if c.K == BSiege {
			y.pipe(.184, .83, .468, .828, .83, .468)
		}
	case BStable, BDock, BLumber:
		for j := 0; j < 3; j++ {
			x := .166 + .137*float64(j)
			y.bevel(x, .861, .045, .127, .111, .12, .009, steel)
			y.panel(x, .919, .09, .093, .009, .038, red)
		}
		y.column(.821, .147, .04, .574, .065, steel)
		y.rod(v3(.817, .147, .59), v3(.826, .764, .573), .023, red)
	case BTower, BDefVeh, BDefAir, BDefInf:
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			y.bevel(.5+.406*math.Cos(a), .5+.406*math.Sin(a), .031, .114, .122, .09, .018, ink)
		}
		y.beacon(.793, .803, .133)
	case BTech, BSpecA, BSpecB, BUniversity, BShieldGen:
		y.column(.177, .788, .042, .418, .168, steel)
		part.Rod(v3(.177, .788, .457), v3(.245, .733, .577), .024, .149, 12, stone)
		y.rod(v3(.177, .788, .457), v3(.321, .684, .699), .011, ink)
	default:
		for _, x := range []float64{.174, .804} {
			y.column(x, .82, .04, .24, .077, red)
		}
		y.rod(v3(.174, .82, .253), v3(.804, .82, .253), .018, red)
	}
	part.Transform(func(pt V3) V3 { return pt.Mul(c.S) })
	m.Append(part)
}
