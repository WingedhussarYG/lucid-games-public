package main

import "math"

func reliefClamp(t float64) float64 { return math.Max(0, math.Min(1, t)) }
func hill27(x, y, cx, cy, sx, sy float64) float64 {
	x = (x - cx) / sx
	y = (y - cy) / sy
	return math.Exp(-(x*x + y*y))
}

func crack27(x, y float64) (float64, bool) {

	r := math.Inf(1)
	for _, s := range [][6]float64{{.12, .62, .39, .10, 9.2, .026}, {.33, .90, .70, .067, 13, .027}, {.58, .95, .25, .065, 14, .019}} {
		cy := s[2] + s[3]*math.Sin((x-s[0])*s[4])
		end := math.Max(s[0]-x, x-s[1])
		d := math.Hypot(math.Max(0, end)*1.7, y-cy) / s[5]
		r = math.Min(r, d)
	}
	return r, r < 1
}
func skirmishGround(key string, x, y float64) (z float64, t Terrain) {
	wave := .45*math.Sin(13*x+5*y) + .32*math.Cos(16*y-4*x) + .23*math.Sin(31*x+28*y)
	t = TGrass
	switch key {
	case "p_fogarof":
		return deremevGround251(x, y)
	case "p_supidar":
		dx, dy := x-.79, y-.20
		r := math.Hypot(dx, dy)
		a := math.Atan2(dy, dx)

		phase := r + .012*math.Sin(3*a) + .007*math.Sin(6*a+.6)
		gaps := .23 + .77*reliefClamp((math.Abs(math.Sin(2*a+.55))-.08)/.48)
		z = .007 + .003*wave
		for _, ring := range []float64{.145, .27, .41, .57} {
			d := (phase - ring) / .024
			z += .041 * math.Exp(-d*d) * gaps
		}
		if z > .026 {
			t = TDirt
		} else if z < .007 {
			t = TGrass2
		}
	case "p_tegokeb":
		z = .004 + .005*(wave+1)
		if wave < .2 {
			t = TGrass2
		}
	case "p_gabosil":
		r, inside := crack27(x, y)
		z = .014 + .004*wave + .013*math.Exp(-math.Pow((r-1.28)/.47, 2))
		if inside {
			t = TSand
			z = .001
		} else if r < 1.7 {
			t = TDirt
		}
	case "p_buturov":
		return tusevoGround251(x, y)
	case "p_fepesep":
		return redcoastGround251(x, y)
	case "p_kolari":
		z = .002 + .059*hill27(x, y, .12, .30, .12, .28) + .061*hill27(x, y, .49, .075, .24, .12)
		if z < .015 {
			t = TGrass2
		}
	case "p_podugap":
		return frostwardGround251(x, y)
	case wolfKey:
		return wolfGround(x, y)
	}
	return math.Max(0, z), t
}
func (c *mapCtx) buildNamedSkirmish() {
	switch c.m.Kind {
	case "p_fogarof":
		c.buildDeremev251()
		return
	case "p_buturov":
		c.buildTusevo251()
		return
	case "p_fepesep":
		c.buildRedcoast251()
		return
	case "p_podugap":
		c.buildFrostward251()
		return
	case wolfKey:
		c.buildWolfCity()
		return
	}
	m, n, key := c.m, c.n, c.m.Kind
	s := float64(n)
	m.Relief = make([]uint8, (n+1)*(n+1))
	c.lanes = make([]bool, n*n)
	for y := 0; y <= n; y++ {
		for x := 0; x <= n; x++ {
			z, _ := skirmishGround(key, float64(x)/s, float64(y)/s)
			m.Relief[y*(n+1)+x] = uint8(math.Min(248, math.Round(z*s*12)))
		}
	}
	noise := newNoise(c.r, 41, 4.8)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			u, v := (float64(x)+.5)/s, (float64(y)+.5)/s
			_, t := skirmishGround(key, u, v)
			i := m.I(x, y)
			if key == "p_gabosil" {
				if _, inside := crack27(u, v); inside {
					m.Occ[i] = megaOcc
				}
			}

			threshold := .76
			switch key {
			case "p_tegokeb", "p_gabosil":
				threshold = .63
			case "p_kolari":
				if t == TGrass2 {
					threshold = .92
				}
			}
			if t != TWater && t != TSand && m.Occ[i] == 0 && noise.at(float64(x), float64(y)) > threshold {
				t = TForest
			}
			m.T[i] = t
		}
	}
	c.namedArchitecture()
	c.namedStarts()
	c.namedDistricts()
	c.namedLanes()
	c.smoothRelief()
	if key == "p_kolari" {
		c.g.placeSeoulRidges(c.lanes)
	}
}
func (c *mapCtx) marker(cx, cy float64, fp int, kind int8, v int, solid float64) {
	fp = clampi(fp, 1, min(118, c.n))
	x := clampi(int(math.Round(cx-float64(fp)/2)), 0, c.n-fp)
	y := clampi(int(math.Round(cy-float64(fp)/2)), 0, c.n-fp)
	o := megaObj{X: int16(x), Y: int16(y), FP: int8(fp), K: kind, V: int8(v), Big: fp >= 12}
	c.g.megas = append(c.g.megas, o)
	if solid <= 0 {
		return
	}
	for j := 0; j < fp; j++ {
		for i := 0; i < fp; i++ {
			nx, ny := (float64(i)+.5)/float64(fp)-.5, (float64(j)+.5)/float64(fp)-.5
			if math.Max(math.Abs(nx), math.Abs(ny)) <= solid*.5 && (kind != mkTerovak || math.Hypot(nx, ny) < solid*.5) {
				c.m.Occ[c.m.I(x+i, y+j)] = megaOcc
			}
		}
	}
}
func (c *mapCtx) landmark(x, y, size float64, k int8, v int, solid float64) {
	n := float64(c.n)
	c.marker(x*n, y*n, max(3, int(math.Round(size*n))), k, v, solid)
}
func (c *mapCtx) namedArchitecture() {
	switch c.m.Kind {
	case "p_supidar":
		c.landmark(.79, .205, .202, mkTemplePrime, 0, .89)
		for i, p := range [][3]float64{{.64, .13, .073}, {.665, .244, .065}, {.750, .337, .080}, {.903, .30, .065}, {.90, .103, .068}} {
			c.landmark(p[0], p[1], p[2], mkIbrebelRuin, i, .80)
		}
	case "p_tegokeb":
		c.landmark(.804, .487, .107, mkStuttgartPower, 0, .86)
		c.landmark(.193, .357, .069, mkStuttgartPower, 1, .84)
	case "p_gabosil":
		c.landmark(.153, .156, .22, mkThresholdTower, 0, .75)
		for i, x := range []float64{.18, .28, .40, .52, .43, .55, .67, .79, .87, .72, .84} {
			y := .39 + .1*math.Sin((x-.12)*9.2)
			if i >= 4 {
				y = .70 + .067*math.Sin((x-.33)*13)
			}
			if i >= 9 {
				y = .25 + .065*math.Sin((x-.58)*14)
			}
			c.landmark(x, y, .049, mkLigiSpire, i%4, .7)
		}
	case "p_kolari":
		c.landmark(.456, .31, .161, mkGyeongbok, 0, .94)
	}
}
