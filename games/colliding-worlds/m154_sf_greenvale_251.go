package main

import "math"

type tusevoPoint251 struct{ u, v float64 }

func tusevoX251(u float64) float64 { return .325 + .84*(u-.19) }
func tusevoU251(x float64) float64 { return .19 + (x-.325)/.84 }

var tusevoRoads251 = [][]tusevoPoint251{

	{{.299, .454}, {.316, .477}, {.323, .513}, {.354, .538}, {.368, .576}, {.405, .610}, {.425, .651}, {.460, .694}, {.505, .724}, {.546, .722}, {.589, .707}, {.634, .719}, {.688, .716}, {.731, .732}, {.766, .728}, {.805, .712}, {.854, .738}, {.885, .753}, {.928, .735}, {.978, .732}},

	{{.425, .651}, {.398, .676}, {.364, .693}, {.321, .698}, {.287, .721}, {.252, .748}, {.217, .757}, {.195, .782}, {.178, .812}},

	{{.425, .651}, {.426, .614}, {.440, .585}, {.448, .545}, {.459, .507}, {.472, .472}, {.486, .440}, {.495, .414}},
	{{.467, .486}, {.496, .491}, {.525, .498}, {.548, .503}},

	{{.731, .732}, {.751, .707}, {.766, .682}, {.793, .664}, {.819, .651}, {.844, .638}},
	{{.819, .651}, {.809, .614}, {.799, .584}, {.778, .557}},

	{{.366, .694}, {.365, .735}, {.383, .776}, {.376, .802}, {.349, .831}, {.337, .850}},
	{{.437, .664}, {.439, .716}, {.452, .749}, {.447, .796}, {.423, .858}},
	{{.546, .722}, {.541, .755}, {.522, .792}, {.518, .843}, {.534, .908}, {.519, .968}},
	{{.691, .716}, {.691, .750}, {.704, .797}},
	{{.841, .733}, {.845, .770}, {.848, .811}},
}
var tusevoSouthRiver251 = []tusevoPoint251{
	{.126, .866}, {.183, .900}, {.235, .919}, {.293, .902}, {.358, .926}, {.420, .932}, {.472, .904}, {.525, .892}, {.568, .863}, {.621, .848}, {.678, .858}, {.730, .872}, {.779, .876}, {.835, .892}, {.874, .896}, {.920, .867}, {.957, .850}, {1.02, .859},
}
var tusevoEastRiver251 = []tusevoPoint251{
	{.744, .556}, {.747, .594}, {.761, .637}, {.754, .679}, {.741, .709}, {.741, .733}, {.751, .761}, {.765, .792}, {.768, .830}, {.786, .877},
}
var tusevoNorthRiver251 = []tusevoPoint251{
	{.559, .282}, {.573, .319}, {.571, .355}, {.555, .391}, {.550, .428}, {.536, .470}, {.515, .510}, {.495, .540}, {.478, .581}, {.472, .616}, {.485, .650},
}
var tusevoCrystal251 = []tusevoPoint251{
	{.471, .618}, {.478, .643}, {.484, .655}, {.504, .666}, {.529, .667}, {.547, .661}, {.556, .655},
}
var tusevoMirrorRun251 = []tusevoPoint251{
	{.337, .555}, {.344, .575}, {.338, .589}, {.331, .609}, {.321, .622},
}
var tusevoNorthRim251 = []tusevoPoint251{
	{.301, .175}, {.350, .121}, {.418, .117}, {.477, .132}, {.522, .133}, {.557, .122}, {.611, .149}, {.635, .189}, {.656, .241}, {.688, .259}, {.739, .272}, {.791, .266}, {.837, .272}, {.883, .297}, {.925, .309}, {.980, .328},
}
var tusevoAbbeyRim251 = []tusevoPoint251{
	{.418, .474}, {.424, .421}, {.442, .359}, {.474, .305}, {.498, .282}, {.537, .267}, {.574, .283}, {.598, .327}, {.609, .385}, {.602, .420}, {.585, .454},
}

func tusevoDistance251(u, v float64, line []tusevoPoint251) float64 {
	best := math.Inf(1)
	for i, b := range line[1:] {
		a := line[i]
		dx, dy := .84*(b.u-a.u), b.v-a.v
		px, py := .84*(u-a.u), v-a.v
		f := math.Max(0, math.Min(1, (px*dx+py*dy)/(dx*dx+dy*dy)))
		x, y := px-f*dx, py-f*dy
		best = math.Min(best, x*x+y*y)
	}
	return math.Sqrt(best)
}
func tusevoRoadDistance251(u, v float64) float64 {
	nearest := math.Inf(1)
	for _, line := range tusevoRoads251 {
		nearest = math.Min(nearest, tusevoDistance251(u, v, line))
	}
	return nearest
}
func tusevoCoast251(v float64) float64 {

	return .323 + .013*math.Sin(11*v+.5) + .009*math.Sin(24*v-.4) + .018*math.Exp(-math.Pow((v-.320)/.060, 2)) - .035*math.Exp(-math.Pow((v-.134)/.068, 2))
}
func tusevoPool251(u, v, cx, cy, rx, ry float64) float64 {
	return (math.Hypot((u-cx)/rx, (v-cy)/ry) - 1) * math.Min(.84*rx, ry)
}

func tusevoGround251(x, y float64) (float64, Terrain) {
	u := tusevoU251(x)
	sea := x - tusevoCoast251(y)
	if sea < 0 {
		return 0, TWater
	}

	a := math.Atan2((y-.498)/.085, (u-.744)/.058)
	r := math.Hypot((u-.744)/.058, (y-.498)/.085)
	outer := 1 + .061*math.Sin(3*a+.55) + .042*math.Cos(5*a)
	island := math.Hypot((u-.743)/.032, (y-.502)/.046)
	stone := math.Max((r-outer)*.051, (1-island)*.027)
	crystal := math.Min(tusevoDistance251(u, y, tusevoCrystal251)-.010, tusevoPool251(u, y, .549, .655, .027, .019))
	mirror := tusevoPool251(u, y, .318, .619, .026, .021)
	lake := math.Min(stone, math.Min(mirror, crystal))
	east := tusevoDistance251(u, y, tusevoEastRiver251) - .0075
	south := tusevoDistance251(u, y, tusevoSouthRiver251) - .011
	north := math.Min(tusevoDistance251(u, y, tusevoNorthRiver251)-.006, tusevoDistance251(u, y, tusevoMirrorRun251)-.005)
	stream := math.Min(south, math.Min(east, north))
	if lake < 0 || stream < 0 {
		return .0015, TWater
	}
	shore := math.Min(sea, math.Min(lake, stream))
	if shore < .009 || sea < .016 {
		return .001 + shore*.12, TSand
	}
	hill := func(distance, width, height float64) float64 { return height * math.Exp(-math.Pow(distance/width, 2)) }
	ridge := hill(tusevoDistance251(u, y, tusevoNorthRim251), .072, .055) + hill(tusevoDistance251(u, y, tusevoAbbeyRim251), .035, .033)
	meadow := .009 + .0038*math.Cos(21*u+10*y) + .0033*math.Sin(30*y-6*u) + .0022*math.Cos(33*u-24*y)
	z := meadow + ridge + .011*hill27(u, y, .55, .83, .23, .13) + .014*hill27(u, y, .93, .56, .13, .23)
	z *= reliefClamp(shore / .045)
	t := TGrass
	if ridge > .040 || math.Sin(u*23+y*16)+math.Cos(y*22-u*8) > .54 {
		t = TGrass2
	}
	return math.Max(.0015, z), t
}

func tusevoWoodland251(u, v, noise float64) bool {

	bias := .065*math.Sin(18*u+11*v) + .047*math.Sin(27*v-9*u)
	for _, clump := range [][2]float64{{.38, .48}, {.53, .55}, {.64, .62}, {.86, .58}, {.79, .39}, {.26, .84}, {.92, .76}} {
		bias += .12 * hill27(u, v, clump[0], clump[1], .105, .090)
	}
	for _, field := range [][2]float64{{.425, .650}, {.39, .83}, {.524, .826}, {.694, .803}, {.497, .429}, {.83, .661}} {
		bias -= .25 * hill27(u, v, field[0], field[1], .061, .050)
	}
	return noise+bias > .60
}

const (
	mkTusevoVillage251 int8 = 49 + iota
	mkTusevoAbbey251
	mkTusevoLogging251
	mkTusevoTower251
	mkTusevoFarm251
	mkTusevoCairn251
	mkTusevoBridge251
	mkTusevoRock251
	mkTusevoMine251
	mkTusevoGarrison251
)

func (c *mapCtx) buildTusevo251() {
	m, n := c.m, c.n
	s := float64(n)
	m.Relief = make([]uint8, (n+1)*(n+1))
	c.lanes = make([]bool, n*n)
	for v := 0; v <= n; v++ {
		for u := 0; u <= n; u++ {
			z, _ := tusevoGround251(float64(u)/s, float64(v)/s)
			m.Relief[v*(n+1)+u] = uint8(math.Min(248, math.Round(z*s*12)))
		}
	}
	noise := newNoise(c.r, 41, 4.8)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			wx, v := (float64(x)+.5)/s, (float64(y)+.5)/s
			u := tusevoU251(wx)
			_, t := tusevoGround251(wx, v)
			i := m.I(x, y)
			rd := tusevoRoadDistance251(u, v)
			if rd < .012 && wx > tusevoCoast251(v)+.012 && (t != TWater || tusevoRoadFord251(u, v)) {
				t = TDirt
				c.lanes[i] = true
			} else if (t == TGrass || t == TGrass2) && rd > .016 && tusevoWoodland251(u, v, noise.at(float64(x), float64(y))) {
				t = TForest
			}
			m.T[i] = t
		}
	}
	c.g.shoreline()
	c.tusevoLandmarks251()
	c.tusevoStarts251()
	c.namedLanes()
	c.tusevoDetails251()
	c.smoothRelief()
}

func tusevoRoadFord251(u, v float64) bool {
	for _, ford := range [][2]float64{{.741, .731}, {.533, .883}, {.512, .501}} {
		if math.Hypot(.84*(u-ford[0]), v-ford[1]) < .034 {
			return true
		}
	}
	return false
}

func (c *mapCtx) tusevoLandmarks251() {
	const cityU, cityV, citySpan = .267, .329, .282
	cityX := tusevoX251(cityU)
	c.landmark(cityX, cityV, citySpan, mkRainkeep, 1, 0)
	city := c.g.megas[len(c.g.megas)-1]
	fp := int(city.FP)

	for y := 0; y < fp; y++ {
		for x := 0; x < fp; x++ {
			px, py := (float64(x)+.5)/float64(fp)-.5, (float64(y)+.5)/float64(fp)-.5
			edge := math.Pow(math.Abs((px-.075)/.344), 3) + math.Pow(math.Abs((py+.075)/.315), 3)
			if edge <= 1 || (px > -.46 && px < -.19 && (math.Abs(py+.15) < .024 || math.Abs(py) < .023 || math.Abs(py-.145) < .020)) {
				c.m.Occ[c.m.I(int(city.X)+x, int(city.Y)+y)] = megaOcc
			}
		}
	}

	for _, p := range []tusevoSite251{
		{.424, .625, .080, .60, mkTusevoVillage251, 0},
		{.488, .402, .079, .62, mkTusevoAbbey251, 0},
		{.832, .638, .078, .57, mkTusevoLogging251, 0},
		{.743, .506, .037, .63, mkTusevoCairn251, 0},
		{.741, .731, .051, 0, mkTusevoBridge251, 0},
		{.533, .884, .052, 0, mkTusevoBridge251, 1},
		{.513, .499, .039, 0, mkTusevoBridge251, 2},
	} {
		c.landmark(tusevoX251(p.u), p.v, p.span, p.kind, p.variant, p.solid)
	}
}

type tusevoSite251 struct {
	u, v, span, solid float64
	kind              int8
	variant           int
}

func (c *mapCtx) tusevoDetails251() {

	for _, p := range []tusevoSite251{
		{.650, .685, .048, .51, mkTusevoTower251, 0},
		{.852, .810, .046, .54, mkTusevoTower251, 1},
		{.248, .733, .060, .55, mkTusevoGarrison251, 0},
		{.333, .846, .061, .48, mkTusevoFarm251, 0},
		{.423, .853, .057, .46, mkTusevoFarm251, 1},
		{.694, .798, .062, .46, mkTusevoFarm251, 2},
		{.548, .484, .052, .44, mkTusevoFarm251, 1},
		{.373, .801, .040, .54, mkTusevoMine251, 0},
		{.613, .534, .050, .53, mkTusevoMine251, 1},
	} {
		c.tusevoFitSite251(p)
	}
	for j, p := range [][3]float64{{.38, .162, .071}, {.473, .113, .080}, {.565, .158, .076}, {.635, .239, .064}, {.833, .277, .063}, {.948, .322, .067}, {.448, .347, .052}, {.604, .350, .062}} {
		c.tusevoFitSite251(tusevoSite251{p[0], p[1], p[2], .46, mkTusevoRock251, j % 4})
	}
}
func (c *mapCtx) tusevoFitSite251(site tusevoSite251) {
	n := c.n
	centerX, centerY := int(math.Round(tusevoX251(site.u)*float64(n))), int(math.Round(site.v*float64(n)))
	span := max(3, int(math.Round(site.span*float64(n))))
	for _, fp := range []int{span, max(3, span*3/4)} {
		limit := max(4, int(math.Round(.067*float64(n))))
		for r := 0; r <= limit; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					if max(abs(dx), abs(dy)) != r {
						continue
					}
					x, y := centerX+dx-fp/2, centerY+dy-fp/2
					if x < 1 || y < 1 || x+fp >= n || y+fp >= n {
						continue
					}
					free := true
					for j := y; j < y+fp && free; j++ {
						for i := x; i < x+fp; i++ {
							k := c.m.I(i, j)
							if c.m.Occ[k] != 0 || c.lanes[k] || !isLandT(c.m.T[k]) {
								free = false
								break
							}
						}
					}
					if !free {
						continue
					}
					c.marker(float64(x)+float64(fp)/2, float64(y)+float64(fp)/2, fp, site.kind, site.variant, site.solid)
					return
				}
			}
		}
	}
}

func (c *mapCtx) tusevoStarts251() {
	m := c.m
	labels := make([]int, len(m.T))
	group, largest, count := 0, 0, 0
	queue := make([]int, 0, len(m.T))
	for idx, t := range m.T {
		if labels[idx] != 0 || m.Occ[idx] != 0 || !isLandT(t) {
			continue
		}
		group++
		labels[idx] = group
		queue = append(queue[:0], idx)
		for j := 0; j < len(queue); j++ {
			p := queue[j]
			for _, d := range dirs8[:4] {
				x, y := p%m.W+d[0], p/m.W+d[1]
				if !m.In(x, y) {
					continue
				}
				i := m.I(x, y)
				if labels[i] == 0 && m.Occ[i] == 0 && isLandT(m.T[i]) {
					labels[i] = group
					queue = append(queue, i)
				}
			}
		}
		if len(queue) > count {
			largest = group
			count = len(queue)
		}
	}
	for i, group := range labels {
		if group != 0 && group != largest {
			m.Occ[i] = megaOcc
		}
	}
	if c.n <= 100 && len(c.order) >= 6 {
		c.tusevoSpread251()
	}
	c.namedStarts()
	for i, group := range labels {
		if group != 0 && group != largest {
			m.Occ[i] = 0
		}
	}
}

func (c *mapCtx) tusevoSpread251() {
	n := c.n
	const pad = 7
	stride := n + 1
	sums := make([]int, stride*stride)
	for y := 0; y < n; y++ {
		row := 0
		for x := 0; x < n; x++ {
			i := c.m.I(x, y)
			if c.m.Occ[i] != 0 || !isLandT(c.m.T[i]) {
				row++
			}
			sums[(y+1)*stride+x+1] = sums[y*stride+x+1] + row
		}
	}
	sites := make([]Pt, 0)
	for y := pad + 1; y < n-pad-1; y++ {
		for x := pad + 1; x < n-pad-1; x++ {
			a, b, u, v := x-pad, y-pad, x+pad+1, y+pad+1
			if sums[v*stride+u]-sums[b*stride+u]-sums[v*stride+a]+sums[b*stride+a] == 0 {
				sites = append(sites, Pt{x, y})
			}
		}
	}
	count := len(c.order)
	if len(sites) < count {
		return
	}
	bestGap := -1
	var best []Pt
	near := make([]int, len(sites))
	for start := 0; start < len(sites); start += max(1, len(sites)/24) {
		for i := range near {
			near[i] = n
		}
		last := sites[start]
		set := []Pt{last}
		gap := n
		for len(set) < count {
			next, spread := 0, -1
			for i, p := range sites {
				near[i] = min(near[i], max(abs(p.X-last.X), abs(p.Y-last.Y)))
				if near[i] > spread {
					next, spread = i, near[i]
				}
			}
			gap = min(gap, spread)
			last = sites[next]
			set = append(set, last)
		}
		if gap > bestGap {
			bestGap, best = gap, set
		}
	}
	for _, id := range c.order {
		want := c.starts[id]
		nearest, score := 0, math.Inf(1)
		for i, p := range best {
			d := math.Hypot(float64(p.X-want.X-2), float64(p.Y-want.Y-2))
			if d < score {
				nearest, score = i, d
			}
		}
		spot := best[nearest]
		c.starts[id] = Pt{spot.X - 2, spot.Y - 2}
		best = append(best[:nearest], best[nearest+1:]...)
	}
}
