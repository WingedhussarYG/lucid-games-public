package main

import "math"

type icePoint251 struct{ x, y float64 }

type iceRidge251 struct {
	width, rise, crest float64
	line               []icePoint251
}

var iceRidges251 = []iceRidge251{
	{.045, .085, .007, []icePoint251{{.125, .623}, {.177, .568}, {.207, .511}, {.244, .458}, {.257, .399}, {.304, .339}, {.336, .286}, {.388, .255}, {.433, .239}}},
	{.046, .097, .008, []icePoint251{{.433, .239}, {.483, .235}, {.522, .248}, {.562, .222}, {.620, .240}, {.665, .271}, {.683, .307}}},
	{.048, .105, .009, []icePoint251{{.706, .351}, {.760, .315}, {.815, .337}, {.859, .373}, {.892, .437}, {.870, .514}, {.890, .579}, {.916, .655}, {.891, .714}}},
	{.050, .089, .008, []icePoint251{{.871, .747}, {.821, .709}, {.786, .692}, {.746, .720}, {.728, .778}, {.697, .811}}},
	{.045, .091, .007, []icePoint251{{.112, .617}, {.155, .662}, {.231, .685}, {.260, .732}, {.288, .766}, {.289, .823}, {.343, .899}, {.414, .936}}},
	{.046, .100, .008, []icePoint251{{.400, .760}, {.421, .809}, {.445, .849}, {.475, .901}, {.544, .922}, {.611, .894}, {.628, .837}, {.651, .797}}},
	{.033, .082, .007, []icePoint251{{.502, .500}, {.514, .463}, {.548, .444}, {.577, .464}, {.588, .503}, {.580, .523}}},
}

var iceFjord251 = []icePoint251{{.347, .124}, {.310, .169}, {.270, .204}, {.233, .222}, {.218, .263}, {.198, .293}, {.196, .335}, {.213, .376}, {.211, .406}, {.182, .436}, {.155, .444}, {.141, .474}, {.112, .492}, {.083, .505}, {.066, .527}}
var iceWesternSea251 = []icePoint251{{.000, .188}, {.059, .205}, {.118, .174}, {.168, .183}, {.238, .158}, {.293, .169}, {.343, .126}, {.404, .119}, {.464, .148}, {.507, .180}, {.545, .183}, {.580, .163}, {.613, .147}, {.665, .171}, {.712, .182}, {.757, .167}, {.818, .184}, {.886, .193}, {.942, .208}, {1.000, .227}}
var iceGlacier251 = [][]icePoint251{
	{{.440, .304}, {.473, .319}, {.530, .320}, {.582, .334}, {.625, .369}, {.654, .405}, {.673, .462}, {.681, .513}, {.713, .552}, {.751, .586}, {.755, .627}},
	{{.450, .325}, {.435, .381}, {.405, .427}, {.387, .474}, {.380, .530}, {.396, .586}, {.435, .633}, {.462, .660}},
	{{.467, .650}, {.460, .691}, {.481, .730}, {.490, .780}, {.523, .821}, {.546, .850}},
}

var iceRoads251 = [][]icePoint251{
	{{.101, .473}, {.146, .499}, {.179, .503}, {.219, .462}, {.245, .403}, {.274, .388}, {.326, .348}, {.388, .326}, {.423, .283}},
	{{.426, .282}, {.466, .284}, {.502, .300}, {.529, .342}, {.539, .382}, {.530, .408}, {.484, .430}, {.452, .468}, {.433, .508}, {.433, .557}, {.455, .584}, {.495, .578}, {.528, .550}, {.529, .580}},
	{{.453, .468}, {.403, .461}, {.355, .460}, {.301, .431}, {.275, .387}},
	{{.431, .507}, {.397, .557}, {.370, .604}, {.329, .637}, {.302, .667}, {.320, .704}, {.361, .735}, {.410, .755}, {.455, .729}, {.469, .690}, {.487, .665}},
	{{.533, .410}, {.584, .398}, {.623, .402}, {.663, .378}, {.710, .368}, {.747, .393}, {.797, .410}, {.842, .396}},
	{{.707, .366}, {.702, .333}, {.724, .302}, {.762, .281}, {.790, .247}},

	{{.797, .410}, {.816, .383}, {.839, .359}, {.858, .353}, {.884, .331}, {.919, .307}},
	{{.624, .402}, {.641, .445}, {.664, .481}, {.683, .514}, {.693, .555}, {.661, .586}, {.659, .632}, {.685, .665}, {.739, .683}, {.797, .680}, {.852, .722}, {.882, .767}},
	{{.692, .555}, {.642, .554}, {.609, .534}, {.578, .542}, {.549, .550}, {.528, .550}},
	{{.655, .633}, {.638, .674}, {.612, .700}, {.595, .735}, {.555, .770}, {.537, .808}, {.545, .843}, {.587, .877}},
	{{.740, .683}, {.731, .724}, {.748, .775}, {.789, .824}, {.842, .857}},
	{{.328, .636}, {.282, .603}, {.242, .611}, {.199, .655}, {.173, .701}, {.157, .756}},
	{{.408, .752}, {.395, .797}, {.351, .829}, {.313, .869}, {.264, .904}},
}

type iceCell251 struct {
	z           float64
	terrain     Terrain
	road, cliff bool
}

func iceDistance251(x, y float64, line []icePoint251) float64 {
	best := math.Inf(1)
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		dx, dy := b.x-a.x, b.y-a.y
		t := reliefClamp(((x-a.x)*dx + (y-a.y)*dy) / (dx*dx + dy*dy))
		px, py := x-a.x-t*dx, y-a.y-t*dy
		best = math.Min(best, px*px+py*py)
	}
	return math.Sqrt(best)
}

func iceShore251(x float64) float64 {
	for i := 1; i < len(iceWesternSea251); i++ {
		b := iceWesternSea251[i]
		if x <= b.x {
			a := iceWesternSea251[i-1]
			t := reliefClamp((x - a.x) / (b.x - a.x))
			shelf := .018 * reliefClamp((x-.13)/.12) * reliefClamp((.81-x)/.12)
			return a.y + (b.y-a.y)*t*t*(3-2*t) + .0025*math.Sin(121*x) + shelf
		}
	}
	return iceWesternSea251[len(iceWesternSea251)-1].y
}

func frostwardCell251(x, y float64) iceCell251 {
	shore := y - iceShore251(x)

	fjord := iceDistance251(x, y, iceFjord251) - (.012 + .006*hill27(x, y, .20, .398, .043, .052))
	shore = math.Min(shore, fjord)
	if shore < 0 {
		return iceCell251{terrain: TWater}
	}

	p := iceCell251{terrain: TSnow}
	road := math.Inf(1)
	for _, line := range iceRoads251 {
		road = math.Min(road, iceDistance251(x, y, line))
	}
	p.road = road < .0115
	g := math.Inf(1)
	for _, line := range iceGlacier251 {
		g = math.Min(g, iceDistance251(x, y, line))
	}

	vane := .006*math.Sin(x*37+y*21) + .004*math.Cos(39*x-19*y)
	if g < .057+vane {
		p.terrain = TGrass
	}
	vein := math.Sin(x*70 + y*32 + 1.8*math.Sin(12*y-8*x))
	if g < .066+vane && (g > .048+vane || vein > .954) {
		p.terrain = TGrass2
	}

	face := 0.
	rough := .86 + .12*math.Sin(64*x+28*y) + .09*math.Sin(51*y-17*x)
	for _, r := range iceRidges251 {
		d := iceDistance251(x, y, r.line)
		crossing := .47 + .53*reliefClamp((road-.015)/.037)
		face = math.Max(face, r.rise*rough*math.Exp(-math.Pow(d/r.width, 2))*crossing)
		if d < r.crest*rough && road > .023 {
			p.cliff = true
		}
	}
	background := .011 + .004*math.Sin(x*22+y*15) + .003*math.Cos(y*23-x*16)
	basin := .007 * math.Exp(-math.Pow(g/.058, 2))
	p.z = (background - basin + face) * reliefClamp(shore/.031)
	if face > .030 {
		p.terrain = TSnow
	}
	if face > .053 && rough < .904 {
		p.terrain = TGrass2
	}
	if p.road && face < .056 {
		p.terrain = TDirt
	}
	if shore < .009 {
		p.terrain = TSand
	}
	p.z = math.Max(.0009, p.z)
	return p
}

func frostwardGround251(x, y float64) (float64, Terrain) {
	c := frostwardCell251(x, y)
	return c.z, c.terrain
}

func frostwardPalette251(p *Planet) {
	p.Pal[TGrass] = [2]RGB{hexc(0x81afc2), hexc(0x5b899f)}
	p.Pal[TGrass2] = [2]RGB{hexc(0xa9bcc9), hexc(0x889caa)}
	p.Pal[TDirt] = [2]RGB{hexc(0x82949f), hexc(0x637888)}
	p.Pal[TSand] = [2]RGB{hexc(0xc2d4dc), hexc(0xa4bbc7)}
	p.Pal[TSnow] = [2]RGB{hexc(0xe1edf0), hexc(0xc9d8e0)}
}

func (c *mapCtx) buildFrostward251() {
	m, n := c.m, c.n
	s := float64(n)
	m.Relief = make([]uint8, (n+1)*(n+1))
	c.lanes = make([]bool, n*n)
	for y := 0; y <= n; y++ {
		for x := 0; x <= n; x++ {
			z, _ := frostwardGround251(float64(x)/s, float64(y)/s)
			m.Relief[y*(n+1)+x] = uint8(math.Min(245, math.Round(z*s*12)))
		}
	}
	noise := newNoise(c.r, 41, 4.8)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			u, v := (float64(x)+.5)/s, (float64(y)+.5)/s
			p := frostwardCell251(u, v)
			i := m.I(x, y)
			m.T[i] = p.terrain
			if p.cliff {
				m.Occ[i] = megaOcc
			} else if isLandT(p.terrain) {
				c.lanes[i] = p.road
				woods := .84 - .14*hill27(u, v, .15, .69, .15, .20) - .14*hill27(u, v, .83, .78, .16, .12) - .09*hill27(u, v, .383, .304, .14, .083)
				if !p.road && (p.terrain == TSnow || p.terrain == TGrass2) && noise.at(float64(x), float64(y)) > woods {
					m.T[i] = TForest
				}
			}
		}
	}
	c.g.shoreline()
	c.frostwardSites251()
	c.frostwardWorks251()

	for i := range c.lanes {
		c.lanes[i] = c.lanes[i] && m.Occ[i] == 0 && isLandT(m.T[i])
	}
	c.frostwardBases251()
	c.namedLanes()
	c.smoothRelief()
}
