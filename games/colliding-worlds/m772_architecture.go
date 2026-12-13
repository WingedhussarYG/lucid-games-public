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
	y.landmarks(k, east)
	y.roofline42(k, east)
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

func (y yard42) landmarks(k BKind, east bool) {
	m := y.m
	ring := func(x, b, z, r float64, col RGB) { m.Torus(v3(x, b, z), v3(0, 0, 1), r, .012, 18, 5, col) }
	if east {
		switch k {
		case BRANuclear:
			for _, x := range []float64{.334, .706} {
				m.Frustum(x, .352, .32, .77, .114, .064, 12, y.metal)
				m.Dome(x, .352, 1.074, .074, .097, 10, y.band)
				for i := 0; i < 4; i++ {
					ring(x, .352, .592+.128*float64(i), .097-.008*float64(i), y.band)
				}
			}
			y.panel(.512, .349, .855, .415, .083, .045, y.band)
		case BRAVacuum:
			for i := 0; i < 3; i++ {
				ring(.503, .497, .69+.105*float64(i), .307-.053*float64(i), y.band)
			}
			for _, x := range flank42 {
				y.rod(v3(.505+x*.284, .5, .37), v3(.505+x*.206, .5, .909), .021, y.metal)
			}
			m.Dome(.504, .497, .645, .194, .27, 13, y.canopy)
		case BDefAir:
			for _, x := range flank42 {
				y.rod(v3(.491, .5+.137*x, .63), v3(.673, .5+.165*x, .996), .076, y.band)
				y.rod(v3(.654, .5+.162*x, .959), v3(.695, .5+.165*x, 1.042), .057, y.metal)
			}
		case BDefVeh:
			y.bevel(.502, .5, .674, .259, .272, .224, .031, y.metal)
			y.rod(v3(.505, .5, .841), v3(.939, .5, .937), .059, y.band)
		case BDefInf:
			ring(.5, .5, .79, .208, y.band)
			m.Dome(.5, .5, .785, .171, .13, 12, y.metal)
		case BWonder:
			for _, x := range []float64{.211, .789} {
				y.bevel(x, .53, .14, .19, .183, .86, .027, y.base)
				m.Frustum(x, .53, .99, .368, .138, .009, 5, y.band)
				for i := 0; i < 5; i++ {
					y.panel(x, .629, .488+.121*float64(i), .144, .018, .053, y.canopy)
				}
			}
		case BMonastery:
			m.Dome(.512, .497, .516, .204, .294, 10, hexc(0xbb9149))
			y.beacon(.512, .497, .806)
		}
		return
	}
	switch k {
	case BMining:
		for _, x := range []float64{.259, .655} {
			for _, t := range flank42 {
				y.rod(v3(x+t*.112, .397, .048), v3(x, .26, .669), .022, y.metal)
			}
			m.Rod(v3(x, .151, .622), v3(x, .362, .622), .107, .107, 12, y.shade)
			m.Torus(v3(x, .365, .622), v3(0, 1, 0), .084, .012, 16, 5, y.base)
		}
		for i := 0; i < 6; i++ {
			f := float64(i) * .06
			y.bevel(.493+f, .27+1.48*f, .495-.96*f, .142, .134, .021, .01, y.metal)
		}
		y.workshop(.097, .475, .294, .274, .139)
		y.panel(.244, .612, .042, .293, .274, .138, y.shade)
	case BDock:
		for _, b := range []float64{.144, .828} {
			y.bevel(.311, b, .464, .174, .129, .119, .014, y.canopy)
			for j := 0; j < 5; j++ {
				x := .295 + .065*float64(j)
				z := .598 + .042*float64(j)
				y.rod(v3(x, b, z), v3(x+.05, b, z+.129), .009, y.metal)
			}
			y.rod(v3(.263, b, .695), v3(.646, b, .935), .012, y.band)
			y.panel(.743, b, .116, .109, .144, .098, y.shade)
			y.rod(v3(.646, b, .844), v3(.646, b, .935), .012, y.metal)
			y.rod(v3(.293, b, .63), v3(.263, b, .695), .018, y.band)
			y.panel(.746, b, .214, .098, .127, .015, y.band)
			for j := 0; j < 6; j++ {
				x := .125 + .143*float64(j)
				y.panel(x, b+.049, .114, .082, .014, .015, y.ivory)
			}
			y.light(.645, b, .935, .02, hexc(0xffb16b))
		}
	case BUniversity:
		for j := 0; j < 6; j++ {
			x := .124 + .083*float64(j)
			y.panel(x, .873, .109, .054, .015, .156, y.canopy)
			y.panel(x, .872, .269, .063, .019, .026, y.base)
		}
		y.panel(.434, .494, .348, .685, .814, .016, y.metal)
	case BTower, BAirbase:
		x, b, r, z := .5, .5, .244, .71
		if k == BAirbase {
			x, b, r, z = .721, .736, .15, .526
		}
		ring(x, b, z, r+.011, y.base)
		for i := 0; i < 10; i++ {
			a := math.Pi * .2 * float64(i)
			q, t := x+r*math.Cos(a), b+r*math.Sin(a)
			y.rod(v3(q, t, z), v3(q, t, z+.131), .011, y.metal)
		}
		for i := 0; i < 4; i++ {
			ring(x, b, z*(.23+.175*float64(i)), r*.557, y.shade)
		}
	case BDefVeh:
		y.bevel(.491, .5, .394, .38, .377, .056, .052, y.metal)
		m.Cylinder(.381, .566, .45, .035, .085, 9, y.shade)
		for _, b := range []float64{.243, .755} {
			for i := 0; i < 5; i++ {
				y.bevel(.265+.111*float64(i), b, .193, .092, .116, .134, .023, y.metal)
			}
		}
	case BDefInf:
		ring(.5, .5, .213, .374, y.band)
		for j := 0; j < 10; j++ {
			a := math.Pi * .2 * float64(j)
			x, b := .5+.325*math.Cos(a), .5+.325*math.Sin(a)
			y.column(x, b, .203, .123, .043, y.base)
		}
		y.bevel(.546, .508, .405, .219, .127, .074, .018, y.shade)
		for _, b := range []float64{.472, .538} {
			y.rod(v3(.502, b, .456), v3(.865, b, .502), .023, y.dark)
		}
	case BDefAir:
		ring(.5, .5, .271, .328, y.band)
		for _, b := range []float64{.31, .69} {
			y.rod(v3(.72, b, .645), v3(.741, b, .666), .079, y.dark)
			for j := 0; j < 3; j++ {
				f := float64(j) * .125
				y.rod(v3(.338+f, b, .329+f*.83), v3(.365+f, b, .352+f*.83), .107, y.metal)
			}
		}
	case BTech:
		for i := 0; i < 14; i++ {
			a := float64(i) * math.Pi / 7
			y.column(.441+.355*math.Cos(a), .457+.355*math.Sin(a), .062, .341, .023, y.band)
		}
	case BPowerGen:
		for _, b := range []float64{.266, .715} {
			ring(.298, b, .594, .151, y.metal)
			ring(.298, b, .489, .132, y.band)
		}
	}
}

// Distinct roof lines and yard furniture in overhead and oblique views.
func (y yard42) roofline42(k BKind, east bool) {
	m := y.m
	// Walkways have a contrasting lower lip and narrow handrails.
	walk := func(x, b, z, l float64) {
		y.panel(x, b, z, l, .065, .021, y.shade)
		for _, s := range flank42 {
			y.rod(v3(x-l*.5, b+s*.031, z+.083), v3(x+l*.5, b+s*.031, z+.083), .007, y.metal)
			for i := 0; i < 5; i++ {
				u := x + l*(float64(i)/4-.5)
				y.rod(v3(u, b+s*.031, z+.018), v3(u, b+s*.031, z+.082), .006, y.metal)
			}
		}
	}
	tank := func(x, b, z, r float64) {
		for _, s := range flank42 {
			for _, d := range flank42 {
				a := v3(x+s*r*.68, b+d*r*.68, .035)
				h := v3(x+s*r*.49, b+d*r*.49, z)
				y.rod(a, h, .012, y.shade)
				y.rod(a, v3(x-s*r*.49, h.Y, z), .007, y.metal)
			}
		}
		m.Cylinder(x, b, z, .184, r, 12, y.band)
		m.Frustum(x, b, z+.181, .059, r+.017, .021, 12, y.shade)
		for j := 0; j < 2; j++ {
			m.Cylinder(x, b, z+.017+.124*float64(j), .015, r+.007, 12, y.metal)
		}
		y.beacon(x, b, z+.239)
	}
	if east {
		switch k {
		case BMill:
			tank(.212, .21, .798, .142)
		case BStable:
			for i := 0; i < 3; i++ {
				x := .253 + .213*float64(i)
				y.bevel(x, .832, .161, .184, .145, .248, .02, y.shade)
				y.panel(x, .904, .206, .128, .014, .128, y.metal)
			}
			walk(.474, .842, .424, .642)
		case BBlacksmith:
			walk(.39, .216, .497, .597)
			for i := 0; i < 3; i++ {
				m.Cylinder(.742, .172+float64(i)*.173, .045, .352, .078, 9, y.metal)
			}
		case BHouse:
			// A low, grounded brick annex beside the gable.
			y.bevel(.79, .266, .04, .168, .247, .224, .022, y.shade)
			y.panel(.79, .266, .258, .187, .26, .024, y.band)
			for i := 0; i < 3; i++ {
				y.panel(.876, .183+.074*float64(i), .146, .009, .044, .088, y.canopy)
			}
			y.column(.747, .202, .28, .139, .057, y.metal)
		case BLumber:
			for i := 0; i < 4; i++ {
				u := .294 + .109*float64(i)
				m.Rod(v3(.173, u, .097), v3(.638, u, .097), .052, .052, 8, hexc(0x916847))
			}
		case BMarket:
			m.Cylinder(.767, .766, .042, .331, .133, 9, y.shade)
			m.Frustum(.767, .766, .372, .165, .162, .012, 9, y.band)
			m.Cylinder(.767, .766, .259, .079, .139, 9, y.canopy)
		}
		return
	}
	switch k {
	case BTownCenter:
		y.bevel(.481, .85, .047, .374, .123, .044, .019, y.shade)
		y.bevel(.481, .83, .208, .357, .149, .024, .019, y.band)
		for i := 0; i < 4; i++ {
			y.column(.326+.105*float64(i), .877, .081, .136, .019, y.metal)
		}
	case BHouse:
		tank(.778, .252, .302, .107)
	case BBlacksmith:
		walk(.321, .263, .45, .357)
		for _, x := range []float64{.19, .42} {
			for i := 0; i < 6; i++ {
				y.panel(x, .289, .069+.063*float64(i), .055, .018, .012, y.metal)
			}
		}
		y.bevel(.714, .202, .04, .262, .184, .173, .012, y.shade)
		for j := 0; j < 4; j++ {
			y.panel(.617+.062*float64(j), .2, .213, .028, .143, .013, y.metal)
		}
	case BMill:
		for i := 0; i < 3; i++ {
			b := .18 + .288*float64(i)
			for j := 0; j < 4; j++ {
				m.Cylinder(.24, b, .124+float64(j)*.116, .014, .131, 14, y.metal)
			}
		}
		y.bevel(.409, .172, .042, .152, .143, .754, .017, y.shade)
		y.panel(.407, .172, .793, .183, .171, .028, y.band)
		y.panel(.292, .461, .683, .055, .644, .033, y.metal)
		y.pipe(.42, .195, .753, .29, .195, .706)
	case BBarracks:
		for i := 0; i < 3; i++ {
			y.bevel(.178, .189+.291*float64(i), .211, .071, .063, .112, .007, y.shade)
		}
	case BDefInf:
		for i := 0; i < 9; i++ {
			a := float64(i) * math.Pi * 2 / 9
			m.Cylinder(.5+.304*math.Cos(a), .5+.304*math.Sin(a), .398, .054, .045, 7, y.metal)
		}
		m.Cylinder(.48, .482, .403, .012, .177, 13, y.shade)
		m.Cylinder(.48, .482, .413, .025, .16, 13, y.metal)
		for j := 0; j < 4; j++ {
			y.panel(.421+.04*float64(j), .483, .438, .016, .196, .008, y.shade)
		}
	case BDefVeh:
		for _, b := range []float64{.347, .655} {
			y.bevel(.366, b, .397, .184, .069, .053, .022, y.metal)
		}
		y.bevel(.524, .501, .406, .094, .147, .053, .026, y.shade)
		y.panel(.573, .501, .425, .018, .104, .027, y.canopy)
	case BStable:
		for j := 0; j < 3; j++ {
			y.panel(.855, .213+.282*float64(j), .301, .023, .214, .025, y.band)
		}
	case BCastle:
		walk(.50, .817, .354, .516)
	case BTech:
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			y.rod(v3(.441+.368*math.Cos(a), .457+.368*math.Sin(a), .058), v3(.441+.353*math.Cos(a), .457+.353*math.Sin(a), .413), .017, y.metal)
		}
	}
}
