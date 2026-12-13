package main

// Local coordinates run from 0 to 1 on each plot. Walls and gates keep the
// orientation-aware connection logic used by adjacent segments.
func periodBuilding41(m *Mesh, k BKind, c *SFBCtx) bool {
	if c == nil || c.F == nil || c.F.Key != "cw_allies" || isWallK(k) || isGateK(k) {
		return false
	}
	m.ZBuf = true
	glass, stone, roof, steel, brick, road, team := hexc(0x457590), hexc(0xddd9c7), hexc(0x687581), hexc(0xb4bec1), hexc(0x9f5945), hexc(0x434e56), c.PC.Mix(hexc(0x305678), .23)
	yard := yard42{fieldPainter{m: m, base: stone, shade: roof, band: team, metal: steel, dark: road, canopy: glass, ivory: stone}}
	block := func(x, y, w, d, z, h float64, col RGB) { m.Box(x, y, z, x+w, y+d, z+h, col, col.Scale(1.11)) }
	post := func(x, y, z, h, r float64, col RGB) { m.Cylinder(x, y, z, h, r, 10, col) }
	office := func(x, y, w, d float64, n int, clad RGB) {
		h := .04 + float64(n)*.108
		defer yard.windows(x, y, w, d, h, n)
		block(x, y, w, d, .04, h-.04, clad)
		for i := 0; i < n; i++ {
			z := .073 + .108*float64(i)
			block(x-.005, y-.005, w+.01, d+.01, z, .053, glass)
		}
		for _, a := range []float64{0, .5, 1} {
			block(x+w*a-.011, y+d-.003, .022, .015, .04, h-.04, stone)
			block(x+w-.003, y+d*a-.011, .015, .022, .04, h-.04, stone)
		}
		block(x-.016, y-.016, w+.032, d+.032, h, .025, roof)
		block(x+.021, y+.018, w*.32, d*.31, h+.025, .04, steel)
		block(x-.01, y-.01, w+.02, d+.02, h-.023, .023, team)
	}
	shed := func(x, y, w, d, h float64, color RGB) {
		defer yard.workshop(x, y, w, d, h)
		block(x, y, w, d, .04, h, color)
		block(x+w-.01, y+d*.12, .016, d*.76, .043, h*.69, road)
		z := .04 + h
		for _, a := range []float64{0, 1} {
			m.Rod(v3(x, y+a*d, z), v3(x+w, y+a*d, z), .012, .012, 5, team)
		}
		for i := 0; i < 2; i++ {
			q := float64(i)
			b := y + d*q/2
			e := b + d/2
			m.Face(roof, v3(x, b, z+q*.093), v3(x+w, b, z+q*.093), v3(x+w, e, z+(1-q)*.093), v3(x, e, z+(1-q)*.093))
		}
		m.Face(color, v3(x+w, y, z), v3(x+w, y+d/2, z+.093), v3(x+w, y+d, z))
	}
	mast := func(x, y, h float64) { post(x, y, .04, h, .017, road); block(x, y-.01, .165, .02, h-.095, .097, team) }
	block(.025, .025, .95, .95, 0, .04, steel)
	switch k {
	case BTownCenter:
		office(.095, .1, .35, .49, 7+c.Age, stone)
		office(.47, .11, .395, .31, 4, stone)
		office(.19, .58, .58, .235, 2, stone)
		mast(.83, .81, .52)
	case BHouse:
		shed(.13, .1, .53, .42, .224, brick)
		shed(.12, .54, .74, .31, .164, stone)
		block(.2, .155, .082, .084, .28, .163, brick)
	case BLumber:
		shed(.08, .11, .36, .76, .205, brick)
		for i := 0; i < 4; i++ {
			y := .23 + float64(i)*.142
			m.Rod(v3(.49, y, .112), v3(.89, y, .112), .064, .064, 8, hexc(0x996634))
		}
	case BMining:
		block(.115, .12, .69, .35, .04, .153, road)
		for _, x := range []float64{.25, .65} {
			post(x, .26, .19, .46, .038, steel)
		}
		block(.136, .18, .64, .16, .635, .097, team)
		m.Rod(v3(.47, .22, .51), v3(.89, .84, .105), .068, .068, 6, roof)
	case BMill:
		for i := 0; i < 3; i++ {
			y := .18 + .288*float64(i)
			post(.24, y, .04, .53, .129, stone)
			m.Frustum(.24, y, .57, .083, .13, .02, 12, team)
		}
		shed(.415, .33, .455, .43, .265, brick)
	case BFarm:
		for i := 0; i < 6; i++ {
			block(.09, .09+.14*float64(i), .82, .104, .04, .044, hexc(0x829548))
		}
		shed(.08, .09, .32, .31, .156, brick)
	case BNursery:
		for _, y := range []float64{.27, .68} {
			m.Rod(v3(.1, y, .09), v3(.82, y, .09), .176, .176, 12, glass)
			for i := 0; i < 4; i++ {
				x := .11 + float64(i)*.205
				m.Rod(v3(x, y, .09), v3(x+.017, y, .09), .18, .18, 12, stone)
			}
		}
	case BDock:
		for _, y := range []float64{.09, .77} {
			block(.055, y, .9, .147, .04, .072, road)
			post(.3, y+.06, .105, .55, .055, team)
			block(.155, y+.008, .202, .122, .109, .078, steel)
			post(.30, y+.06, .58, .115, .046, team)
			block(.51, y+.026, .108, .097, .109, .075, brick)
			block(.39, y+.026, .108, .097, .109, .068, steel)
		}
		office(.1, .315, .209, .309, 2, brick)
		// Slipway cut between the piers. The launch rails meet the shore.
		block(.343, .25, .629, .503, .041, .009, hexc(0x3f6e82))
		for _, v := range []float64{.277, .727} {
			block(.307, v, .605, .026, .049, .017, steel)
			for i := 0; i < 5; i++ {
				block(.359+.12*float64(i), v, .063, .039, .034, .019, road)
			}
		}
	case BBarracks:
		for i := 0; i < 3; i++ {
			shed(.101, .077+.291*float64(i), .531, .23, .14, brick)
		}
		mast(.811, .485, .57)
	case BArchery:
		office(.095, .12, .258, .7, 1, brick)
		for i := 0; i < 4; i++ {
			block(.37, .166+.198*float64(i), .526, .026, .04, .117, roof)
		}
	case BStable:
		for i := 0; i < 3; i++ {
			shed(.23, .08+.282*float64(i), .63, .265, .286, stone)
			yard.panel(.52, .213+.282*float64(i), .419, .43, .054, .023, glass)
		}
		office(.081, .174, .167, .532, 5, stone)
		yard.beacon(.159, .421, .612)
	case BBlacksmith:
		shed(.088, .36, .754, .51, .267, brick)
		for _, x := range []float64{.19, .42} {
			post(x, .214, .04, .61, .073, brick)
			post(x, .214, .531, .072, .074, stone)
		}
	case BMarket:
		office(.1, .1, .772, .307, 3, stone)
		block(.23, .46, .502, .415, .234, .042, team)
		for _, x := range []float64{.268, .7} {
			for _, y := range []float64{.5, .83} {
				post(x, y, .04, .2, .018, brick)
			}
		}
	case BMonastery:
		shed(.105, .225, .715, .53, .407, stone)
		block(.156, .164, .216, .2, .04, .763, brick)
		m.Frustum(.264, .264, .8, .367, .156, .005, 4, roof)
	case BUniversity:
		block(.152, .108, .552, .784, .04, .303, brick)
		m.Dome(.42, .505, .337, .231, .199, 14, roof)
		for i := 0; i < 6; i++ {
			post(.79, .168+.132*float64(i), .04, .305, .031, stone)
		}
		block(.661, .084, .212, .81, .345, .035, stone)
	case BSiege:
		for i := 0; i < 3; i++ {
			x := .065 + float64(i)*.283
			block(x, .12, .277, .75, .04, .26, brick)
			m.Rod(v3(x, .5, .3), v3(x+.24, .5, .462), .034, .034, 6, steel)
			block(x+.214, .12, .039, .75, .29, .182, glass)
		}
		block(.075, .259, .818, .048, .475, .034, team)
	case BCastle:
		block(.09, .09, .82, .82, .04, .22, roof)
		office(.279, .275, .45, .45, 5, stone)
		for _, x := range []float64{.17, .829} {
			for _, y := range []float64{.17, .829} {
				post(x, y, .04, .385, .113, stone)
				post(x, y, .405, .069, .12, team)
			}
		}
	case BTower:
		post(.5, .5, .04, .69, .131, stone)
		post(.5, .5, .711, .145, .245, glass)
		post(.5, .5, .856, .042, .287, team)
		mast(.5, .5, 1.18)
	case BWonder:
		office(.185, .19, .57, .57, 4, stone)
		office(.251, .253, .435, .44, 8, steel)
		office(.341, .33, .26, .26, 12, stone)
		m.Frustum(.466, .459, 1.357, .388, .121, .009, 8, roof)
	case BAirbase:
		block(.115, .062, .811, .244, .04, .015, road)
		for i := 0; i < 6; i++ {
			block(.15+.13*float64(i), .179, .072, .02, .055, .005, stone)
		}
		shed(.091, .361, .461, .526, .239, steel)
		post(.721, .736, .04, .487, .09, stone)
		post(.721, .736, .526, .115, .15, glass)
		post(.721, .736, .64, .033, .161, team)
	case BDefInf:
		post(.5, .5, .04, .173, .402, roof)
		post(.5, .5, .212, .121, .317, road)
		post(.5, .5, .331, .072, .351, stone)
		mast(.283, .55, .61)
	case BDefVeh:
		block(.102, .2, .79, .6, .04, .153, roof)
		block(.262, .294, .445, .412, .19, .21, team)
		m.Rod(v3(.51, .5, .331), v3(.976, .5, .44), .056, .056, 8, road)
	case BDefAir:
		post(.5, .5, .04, .298, .329, steel)
		for _, y := range []float64{.31, .69} {
			m.Rod(v3(.298, y, .296), v3(.72, y, .645), .096, .096, 8, team)
		}
	case BSpecA:
		office(.088, .192, .374, .571, 3, brick)
		post(.688, .434, .04, .383, .105, steel)
		m.Dome(.688, .434, .411, .244, .267, 14, stone)
	case BSpecB:
		for _, x := range []float64{.151, .641} {
			office(x, .218, .213, .547, 6, steel)
		}
		block(.353, .35, .316, .26, .506, .125, glass)
	case BTech:
		post(.441, .457, .04, .373, .361, glass)
		post(.441, .457, .409, .064, .38, stone)
		m.Dome(.441, .457, .47, .305, .199, 14, glass)
		office(.655, .661, .233, .239, 2, steel)
	case BShieldGen:
		for _, y := range []float64{.22, .75} {
			post(.4, y, .04, .39, .174, steel)
			m.Frustum(.4, y, .427, .153, .077, .227, 14, stone)
		}
		office(.674, .279, .207, .441, 2, brick)
	case BPowerGen:
		for _, y := range []float64{.266, .715} {
			m.Frustum(.298, y, .04, .402, .211, .118, 12, stone)
			m.Frustum(.298, y, .442, .153, .118, .156, 12, stone)
			post(.298, y, .594, .005, .127, road)
		}
		shed(.559, .198, .319, .629, .184, brick)
	default:
		return false
	}
	yard.trimLot(k, c.Age, false)
	m.Transform(func(p V3) V3 { return p.Mul(c.S) })
	return true
}
