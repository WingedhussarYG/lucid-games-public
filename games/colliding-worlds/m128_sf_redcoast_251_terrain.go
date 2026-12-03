package main

import "math"

type redcoastXY251 struct{ x, y float64 }
type redcoastSpine251 struct {
	points        []redcoastXY251
	width, height float64
}
type redcoastIsle251 struct{ x, y, rx, ry, turn float64 }

var redcoastEast251 = []redcoastXY251{
	{0.706, 0},
	{0.675, 0.06},
	{0.653, 0.13},
	{0.689, 0.19},
	{0.733, 0.24},
	{0.699, 0.32},
	{0.706, 0.41},
	{0.657, 0.48},
	{0.692, 0.55},
	{0.728, 0.62},
	{0.674, 0.7},
	{0.637, 0.76},
	{0.555, 0.8},
	{0.46, 0.82},
	{0.358, 0.845},
}
var redcoastWest251 = []redcoastXY251{
	{.141, 0}, {.177, .065}, {.180, .119}, {.189, .170}, {.177, .214}, {.146, .254}, {.140, .298}, {.131, .366},
	{.121, .421}, {.125, .476}, {.141, .542}, {.152, .588}, {.169, .643}, {.185, .697}, {.208, .737},
	{.236, .769}, {.264, .792}, {.300, .816}, {.344, .839}, {.358, .845},
}
var redcoastBarrens251 = []redcoastXY251{
	{.104, 0}, {.131, .066}, {.144, .119}, {.146, .168}, {.135, .207}, {.110, .251}, {.110, .298}, {.103, .364},
	{.088, .426}, {.082, .485}, {.101, .539}, {.118, .599}, {.136, .650}, {.155, .703}, {.171, .743},
	{.161, .775}, {.103, .793}, {.084, .821}, {.131, .858}, {.151, .899}, {.246, .936}, {.269, .975}, {.244, 1},
}
var redcoastIsles251 = [...]redcoastIsle251{
	{0.805, 0.77, 0.066, 0.052, 0.74},
	{0.891, 0.87, 0.05, 0.065, 0.26},
	{0.647, 0.864, 0.045, 0.031, 0.86},
	{0.732, 0.92, 0.034, 0.04, 0.54},
	{0.8, 0.943, 0.032, 0.022, 0.73},
	{0.87, 0.692, 0.027, 0.031, 0.52},
	{0.961, 0.777, 0.022, 0.017, 0.21},
	{0.703, 0.82, 0.024, 0.017, 0.04},
}
var redcoastDelta251 = [][]redcoastXY251{
	{{.126, .420}, {.167, .428}, {.190, .405}, {.244, .409}, {.273, .383}, {.294, .375}},
	{{.131, .465}, {.181, .461}, {.208, .432}, {.256, .433}, {.291, .453}, {.325, .451}, {.358, .433}, {.380, .441}},
	{{.143, .522}, {.168, .526}, {.181, .487}, {.208, .477}, {.240, .466}},
}
var redcoastRoads251 = [][]redcoastXY251{

	{{.387, .086}, {.394, .155}, {.409, .199}, {.420, .237}, {.433, .294}, {.469, .343}, {.523, .372}, {.555, .419},
		{.548, .466}, {.551, .529}, {.552, .588}, {.566, .630}, {.575, .675}, {.565, .708}, {.574, .759}},

	{{.028, .473}, {.097, .473}, {.140, .473}, {.171, .463}, {.188, .458}, {.244, .477}, {.287, .497},
		{.368, .501}, {.436, .486}, {.482, .466}, {.548, .466}},
	{{.236, .284}, {.271, .286}, {.318, .315}, {.377, .328}, {.416, .352}, {.469, .343}},
	{{.412, .347}, {.399, .378}, {.375, .402}, {.363, .426}, {.359, .452}, {.368, .501}},

	{{.333, .631}, {.327, .662}, {.356, .691}, {.402, .697}, {.443, .682}, {.503, .677}, {.535, .694}, {.565, .708}},
	{{.551, .529}, {.591, .548}, {.612, .583}, {.635, .608}},
	{{.520, .261}, {.481, .278}, {.433, .294}},
	{{.410, .198}, {.457, .183}, {.503, .170}, {.540, .145}, {.554, .120}},
}
var redcoastRanges251 = []redcoastSpine251{

	{[]redcoastXY251{{.183, .008}, {.218, .046}, {.241, .122}, {.297, .171}, {.340, .200}}, .041, .060},
	{[]redcoastXY251{{.388, .000}, {.425, .045}, {.460, .079}, {.464, .128}}, .037, .066},
	{[]redcoastXY251{{.635, .006}, {.600, .060}, {.599, .106}, {.568, .150}}, .032, .060},
	{[]redcoastXY251{{.176, .226}, {.224, .220}, {.279, .244}, {.298, .266}}, .033, .058},
	{[]redcoastXY251{{.180, .334}, {.236, .322}, {.281, .346}, {.305, .369}}, .033, .047},
	{[]redcoastXY251{{.506, .183}, {.551, .196}, {.574, .237}, {.559, .260}}, .030, .064},
	{[]redcoastXY251{{.464, .220}, {.485, .253}, {.515, .280}, {.527, .310}, {.508, .330}}, .027, .051},
	{[]redcoastXY251{{.656, .320}, {.616, .351}, {.619, .386}, {.637, .414}}, .039, .064},

	{[]redcoastXY251{{.202, .601}, {.238, .564}, {.297, .546}, {.356, .539}, {.409, .553}, {.441, .593}, {.431, .638}}, .037, .059},
	{[]redcoastXY251{{.220, .612}, {.211, .659}, {.236, .699}, {.285, .729}, {.339, .731}, {.373, .715}}, .030, .057},
	{[]redcoastXY251{{.450, .718}, {.448, .749}, {.417, .775}, {.365, .789}, {.317, .781}}, .032, .044},
	{[]redcoastXY251{{.658, .647}, {.626, .671}, {.610, .697}}, .023, .035},
	{[]redcoastXY251{{.018, .100}, {.064, .149}, {.061, .217}, {.045, .269}}, .043, .061},
	{[]redcoastXY251{{.006, .554}, {.044, .596}, {.065, .662}, {.059, .738}}, .048, .052},
}

func redcoastBorder251(profile []redcoastXY251, y float64) float64 {
	if y <= profile[0].y {
		return profile[0].x
	}
	for i := 1; i < len(profile); i++ {
		a, b := profile[i-1], profile[i]
		if y <= b.y {
			return a.x + (b.x-a.x)*(y-a.y)/(b.y-a.y)
		}
	}
	return profile[len(profile)-1].x
}
func redcoastDist251(x, y float64, path []redcoastXY251) float64 {
	best := math.Inf(1)
	for i := 1; i < len(path); i++ {
		a, b := path[i-1], path[i]
		dx, dy := b.x-a.x, b.y-a.y
		t := math.Max(0, math.Min(1, ((x-a.x)*dx+(y-a.y)*dy)/(dx*dx+dy*dy)))
		u, v := x-a.x-dx*t, y-a.y-dy*t
		best = math.Min(best, u*u+v*v)
	}
	return math.Sqrt(best)
}
func redcoastRoad251(x, y float64) float64 {
	d := math.Inf(1)
	for _, path := range redcoastRoads251 {
		d = math.Min(d, redcoastDist251(x, y, path))
	}
	return d
}

func redcoastLand251(x, y float64) (float64, int) {
	bank := redcoastBorder251(redcoastWest251, y)
	coast := redcoastBorder251(redcoastEast251, y) + .003*math.Sin(97*y) + .0018*math.Sin(167*y)
	main := math.Min(x-bank, math.Min(coast-x, (.847-y)*1.8))
	west := redcoastBorder251(redcoastBarrens251, y) - x

	if y > .458 && y < .488 && x < .172 {
		main = math.Max(main, .010-math.Abs(y-.473))
	}
	if x > .115 && x < .407 && y > .35 && y < .541 {
		channel := math.Inf(1)
		for _, split := range redcoastDelta251 {
			channel = math.Min(channel, redcoastDist251(x, y, split)-.009)
		}

		if math.Abs(y-.473) < .011 && x < .18 {
			channel = math.Max(channel, .010-math.Abs(y-.473))
		}
		if x < .247 && math.Abs(y-(.452+.18*(x-.165))) < .012 {
			channel = math.Max(channel, .006)
		}
		main = math.Min(main, channel)
	}
	d, k := main, 1
	if west > d {
		d, k = west, 2
	}
	for i, isle := range redcoastIsles251 {
		u, v := (x-isle.x)/isle.rx, (y-isle.y)/isle.ry
		a := math.Atan2(v, u)
		mask := (1 + .092*math.Sin(3*a+isle.turn) + .060*math.Cos(5*a-isle.turn) - math.Hypot(u, v)) * math.Min(isle.rx, isle.ry)
		if mask > d {
			d, k = mask, i+3
		}
	}
	return d, k
}
func redcoastGround251(x, y float64) (float64, Terrain) {
	d, k := redcoastLand251(x, y)
	if d < 0 {
		if d > -.012 {
			return 0, TShallow
		}
		return 0, TWater
	}
	if d < .009 {
		return .001, TSand
	}
	coastal := reliefClamp((d - .006) / .047)
	if k >= 3 {
		return .001 + coastal*(.013+.004*math.Sin(57*x+18*y)), TGrass
	}
	road := redcoastRoad251(x, y)
	ridge := 0.
	for _, sp := range redcoastRanges251 {
		a := redcoastDist251(x, y, sp.points) / sp.width
		if a < 2.4 {
			ridge = math.Max(ridge, sp.height*math.Exp(-.87*a*a))
		}
	}
	wave := .5 + .27*math.Sin(18*x+9*y) + .15*math.Sin(27*y-14*x) + .08*math.Cos(46*x+21*y)
	h := (.003 + .008*wave + ridge) * coastal
	t := TGrass
	switch {
	case road < .012:
		h *= .64
		t = TGrass2
	case ridge > .024:
		t = TDirt
	case x < .36 && y > .355 && y < .533 && d < .038:
		t = TGrass2
	case wave > .78:
		t = TDirt
	}
	return h, t
}
func redcoastPalette251(p *Planet) {
	p.Pal[TGrass] = [2]RGB{hexc(0xb5864d), hexc(0x8e673b)}
	p.Pal[TGrass2] = [2]RGB{hexc(0xd1ac75), hexc(0xb08c5f)}
	p.Pal[TDirt] = [2]RGB{hexc(0xad6040), hexc(0x84452f)}
	p.Pal[TSand] = [2]RGB{hexc(0xdfc38b), hexc(0xbea174)}
	p.Pal[TForest] = [2]RGB{hexc(0x89804a), hexc(0x625e38)}
	p.Pal[TWater] = [2]RGB{hexc(0x3d8394), hexc(0x296073)}
	p.Pal[TShallow] = [2]RGB{hexc(0x75a8a3), hexc(0x528e93)}
	p.Water = [2]RGB{p.Pal[TShallow][0], p.Pal[TWater][1]}
}
