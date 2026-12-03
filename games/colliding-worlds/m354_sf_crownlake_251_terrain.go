package main

import "math"

const (
	mkDeremevPorubul251 int8 = 41 + iota
	mkDeremevCrag251
	mkDeremevCliff251
	mkDeremevShrine251
	mkDeremevCinders251
)

const (
	deremevLavaX       = .547
	deremevLavaY       = .759
	deremevLavaRX      = .122
	deremevLavaRY      = .095
	deremevPorubulSpan = .092
)

type deremevPoint251 struct{ x, y float64 }

var deremevTracks251 = [][]deremevPoint251{
	{{.065, .342}, {.157, .374}, {.212, .354}, {.270, .281}, {.337, .225}, {.435, .246}, {.503, .284}, {.572, .242}, {.637, .254}, {.697, .247}, {.716, .186}},
	{{.155, .374}, {.134, .436}, {.112, .503}, {.152, .606}, {.231, .632}, {.295, .625}, {.341, .564}, {.399, .512}, {.454, .427}, {.492, .352}, {.503, .284}},
	{{.212, .354}, {.258, .390}, {.328, .400}, {.390, .431}, {.454, .427}, {.525, .466}, {.609, .472}, {.678, .436}, {.721, .387}, {.739, .316}, {.697, .247}},
	{{.161, .610}, {.180, .710}, {.242, .772}, {.284, .850}, {.331, .905}},
	{{.295, .625}, {.318, .692}, {.359, .726}, {.373, .668}, {.401, .625}, {.459, .583}, {.510, .566}, {.595, .577}, {.654, .617}, {.693, .687}, {.740, .761}, {.788, .834}, {.876, .873}},
	{{.595, .577}, {.610, .519}, {.609, .472}},
	{{.740, .761}, {.800, .715}, {.842, .645}, {.867, .580}, {.898, .513}, {.924, .443}},
	{{.678, .436}, {.742, .452}, {.800, .487}, {.854, .538}, {.867, .580}},
	{{.231, .632}, {.290, .567}, {.311, .503}, {.328, .400}},
	{{.331, .905}, {.388, .934}, {.464, .948}, {.548, .949}, {.626, .915}, {.693, .861}, {.740, .761}},
	{{.356, .723}, {.344, .783}, {.356, .846}, {.388, .934}},
	{{.800, .487}, {.806, .396}, {.839, .351}, {.909, .328}},
	{{.637, .254}, {.617, .276}, {.579, .304}, {.560, .332}},
}

func deremevTrackDistance251(x, y float64) float64 {
	best := 2.
	for _, path := range deremevTracks251 {
		for j := 1; j < len(path); j++ {
			a, b := path[j-1], path[j]
			dx, dy := b.x-a.x, b.y-a.y
			t := clamp01(((x-a.x)*dx + (y-a.y)*dy) / (dx*dx + dy*dy))
			s, v := x-a.x-t*dx, y-a.y-t*dy
			best = math.Min(best, s*s+v*v)
		}
	}
	return math.Sqrt(best)
}

func deremevSmooth251(t float64) float64 { t = clamp01(t); return t * t * (3 - 2*t) }
func deremevLakeRim251(a float64) float64 {
	return 1 + .12*math.Sin(2*a-.41) + .064*math.Sin(3*a+.6) + .027*math.Cos(7*a-1.2)
}
func deremevLavaDistance251(x, y float64) float64 {
	dx, dy := (x-deremevLavaX)/deremevLavaRX, (y-deremevLavaY)/deremevLavaRY
	return math.Hypot(dx, dy) / deremevLakeRim251(math.Atan2(dy, dx))
}
func deremevShelf251(tier int, x float64) float64 {
	switch tier {
	case 0:
		return .707 + .055*math.Sin(x*8.8+.2) + .020*math.Cos(x*19)
	case 1:
		return .531 + .055*math.Sin(x*8-1.45) + .021*math.Cos(x*16+.6)
	case 2:
		return .368 + .048*math.Sin(x*8.1+.35) + .016*math.Cos(x*20+.3)
	default:
		return .216 + .038*math.Sin(x*8.7-1.8) + .023*math.Cos(x*14-.7)
	}
}
func deremevWater251(x, y float64) (float64, float64) {

	dx, dy := (x-.209)/.061, (y-.522)/.076
	west := math.Hypot(dx+.22*dy, dy)
	bite := math.Hypot((x-.233)/.036, (y-.485)/.061)
	west = math.Max(west, 1.42-.53*bite)
	nx, ny := (x-.390)/.027, (y-.294)/.047
	north := math.Hypot(nx+.26*ny, ny)
	if north < west {
		return north, .123
	}
	return west, .073
}

type deremevTerrain251 struct {
	z            float64
	t            Terrain
	cliff, route bool
	woods        float64
}

func deremevSurface251(x, y float64) deremevTerrain251 {
	d := deremevTrackDistance251(x, y)
	lava := deremevLavaDistance251(x, y)
	water, waterZ := deremevWater251(x, y)
	v := deremevTerrain251{t: TGrass, route: d < .019, woods: .69}
	v.z = .006 + .027*(1-y) + .003*math.Sin(17*x+9*y)*math.Cos(12*y)
	for j := 0; j < 4; j++ {
		delta := deremevShelf251(j, x) - y
		ramp := 1 - deremevSmooth251((d-.018)/.069)
		half := .022 + .079*ramp
		v.z += (.026 + .002*float64(j)) * deremevSmooth251(.5+delta/(2*half))

		rockbreak := .52 + .33*math.Sin(9*x+float64(j)*1.72) + .24*math.Cos(17*x-.85*float64(j))
		if math.Abs(delta) < .012+.005*float64(j%2) && d > .036 && rockbreak > .16 {
			v.cliff = true
		}
	}
	v.z += .031*hill27(x, y, .625, .115, .245, .155) + .010*hill27(x, y, .03, .33, .13, .40)
	if water < 1.42 {
		v.z = waterZ + (v.z-waterZ)*deremevSmooth251((water-.91)/.51)
		if water < 1 {
			v.t = TWater
			v.route = false
			v.cliff = false
			return v
		}
	}
	if lava < 1.43 {
		v.z = .005 + (v.z-.005)*deremevSmooth251((lava-.98)/.45)
		if lava < 1 {
			v.t = TWater
			if lava < .26 {
				v.t = TGrass2
				v.z = .021
			}
			v.route = false
			v.cliff = false
			return v
		}
		v.t = TDirt
		v.woods = 1.15
	}
	if v.cliff {
		v.t = TGrass2
		v.woods = 1.15
	}
	if !v.cliff && (y > .455 && x > .63 || lava < 1.60) {
		v.t = TDirt
		v.woods = .88
	}
	if x < .38 && y < .70 || x > .46 && x < .77 && y < .38 {
		v.woods = .57
	}
	if y > .67 && x > .43 || lava < 1.35 {
		v.woods = 1.15
	}
	if d < .010 {
		v.t = TDirt
	}
	return v
}

func deremevGround251(x, y float64) (float64, Terrain) {
	s := deremevSurface251(x, y)
	return s.z, s.t
}

func (c *mapCtx) buildDeremev251() {
	m, n := c.m, c.n
	s := float64(n)
	m.Relief = make([]uint8, (n+1)*(n+1))
	c.lanes = make([]bool, n*n)

	zScale := math.Min(s, 113) * 12
	for y := 0; y <= n; y++ {
		for x := 0; x <= n; x++ {
			z, _ := deremevGround251(float64(x)/s, float64(y)/s)
			m.Relief[y*(n+1)+x] = uint8(math.Round(math.Min(248, z*zScale)))
		}
	}
	noise := newNoise(c.r, 41, 4.8)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			h := deremevSurface251((float64(x)+.5)/s, (float64(y)+.5)/s)
			i := m.I(x, y)
			if h.cliff || h.t == TSand {
				m.Occ[i] = megaOcc
			}
			c.lanes[i] = h.route && m.Occ[i] == 0 && isLandT(h.t)
			if m.Occ[i] == 0 && !c.lanes[i] && h.t != TWater && noise.at(float64(x), float64(y)) > h.woods {
				h.t = TForest
			}
			m.T[i] = h.t
		}
	}
	c.landmark(.646, .169, .142, mkDeremevCrag251, 0, .33)
	c.landmark(deremevLavaX, deremevLavaY, deremevPorubulSpan, mkDeremevPorubul251, 0, 0)

	c.landmark(.279, .257, .061, mkDeremevShrine251, 0, .56)
	c.landmark(.442, .397, .069, mkDeremevShrine251, 1, .54)
	c.landmark(.272, .654, .064, mkDeremevShrine251, 2, .51)
	c.landmark(.442, .214, .053, mkDeremevCinders251, 0, .46)
	c.namedStarts()
	c.deremevRidges251()

	starts := c.starts
	c.starts = append([]Pt(nil), starts...)
	for _, p := range []deremevPoint251{{.716, .186}, {.157, .374}, {.454, .427}, {.295, .625}, {.356, .723}, {.740, .761}, {.800, .487}, {.331, .905}} {
		x, y := int(p.x*s), int(p.y*s)
		q := m.I(x, y)
		if m.Occ[q] == 0 && isLandT(m.T[q]) {
			c.starts = append(c.starts, Pt{x - 2, y - 2})
		}
	}
	c.namedLanes()
	c.starts = starts
	c.smoothRelief()
}

type deremevPeak251 struct {
	x, y, w float64
	level   int8
}

func (c *mapCtx) deremevRidges251() {
	prior := len(c.g.megas)
	peaks := []deremevPeak251{
		{.055, .19, .106, 2}, {.113, .140, .130, 3}, {.181, .105, .123, 2}, {.245, .075, .119, 2}, {.317, .080, .110, 1}, {.391, .069, .100, 1}, {.467, .058, .099, 2},
		{.769, .066, .107, 2}, {.811, .113, .121, 3}, {.843, .175, .129, 3}, {.871, .236, .121, 2}, {.899, .280, .096, 1},
		{.065, .551, .097, 1}, {.084, .631, .116, 2}, {.125, .698, .105, 1}, {.181, .825, .115, 2}, {.223, .878, .098, 1},
		{.343, .112, .080, 1}, {.534, .119, .083, 1}, {.555, .384, .088, 2}, {.599, .362, .095, 2}, {.649, .340, .094, 2}, {.871, .778, .111, 2}, {.840, .829, .091, 1},
	}
	for i, p := range peaks {
		c.deremevPlaceRock251(prior, p.x, p.y, p.w, mkDeremevCrag251, i%4, p.level)
	}
	for tier := 0; tier < 4; tier++ {
		for j := 0; j < 12; j++ {
			x := .044 + float64(j)*.081 + .012*float64(tier%2)
			y := deremevShelf251(tier, x)
			hy := deremevSurface251(x, y)
			if !hy.cliff {
				continue
			}
			a := math.Atan2(deremevShelf251(tier, x+.006)-deremevShelf251(tier, x-.006), .012)
			dir := (int(math.Round(a/(2*math.Pi)*24)) + 24) % 24
			c.deremevPlaceRock251(prior, x, y, .081+.009*float64((j+tier)%3), mkDeremevCliff251, dir, int8((j+tier)%3))
		}
	}
}
func (c *mapCtx) deremevPlaceRock251(prior int, x, y, span float64, kind int8, dir int, level int8) {
	m, n := c.m, c.n
	fp := clampi(int(math.Round(span*float64(n))), 4, 26)
	r := float64(fp) / 2
	x0 := clampi(int(math.Round(x*float64(n)-r)), 0, n-fp)
	y0 := clampi(int(math.Round(y*float64(n)-r)), 0, n-fp)
	cx, cy := float64(x0)+r, float64(y0)+r
	for _, o := range c.g.megas[:prior] {
		or := float64(o.FP) / 2
		if o.K == mkDeremevPorubul251 {
			continue
		}
		if math.Hypot(cx-float64(o.X)-or, cy-float64(o.Y)-or) < or*.76+r*.86 {
			return
		}
	}
	angle := 2 * math.Pi * float64(dir) / 24
	sa, co := math.Sincos(angle)
	var cells []int
	for j := y0; j < y0+fp; j++ {
		for i := x0; i < x0+fp; i++ {
			dx, dy := (float64(i)+.5-cx)/r, (float64(j)+.5-cy)/r
			u, v := dx*co+dy*sa, -dx*sa+dy*co
			edge := dx*dx + dy*dy
			if kind == mkDeremevCliff251 {
				edge = u*u + v*v/(.25*.25)
			}
			if edge > 1.09 {
				continue
			}
			q := m.I(i, j)
			if c.lanes[q] || m.T[q] == TWater || m.T[q] == TSand {
				return
			}
			if edge <= .90 {
				cells = append(cells, q)
			}
		}
	}
	if len(cells) == 0 {
		return
	}
	for _, q := range cells {
		m.Occ[q] = megaOcc
		m.T[q] = TGrass2
	}
	c.g.megas = append(c.g.megas, megaObj{X: int16(x0), Y: int16(y0), FP: int8(fp), K: kind, V: int8(dir), H: level})
}
