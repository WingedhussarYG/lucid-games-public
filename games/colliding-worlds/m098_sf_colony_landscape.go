package main

import (
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const colonySceneryLimit = 180

type colonyLandscape struct {
	planet *Planet
	style  string
}

func colonyLandscapeFor(env string) colonyLandscape {
	p := sfPlanetByKey[env]
	if p == nil {
		p = sfPlanetByKey["e_temperate"]
	}
	style := "temperate"
	switch env {
	case "e_forge":
		style = "forge"
	case "e_city":
		style = "city"
	case "e_ice":
		style = "ice"
	case "e_desert":
		style = "desert"
	case "e_agri":
		style = "agri"
	case "e_ocean":
		style = "ocean"
	case "e_hulk":
		style = "hulk"
	case "e_mining":
		style = "mining"
	case "e_ruins":
		style = "ruins"
	case "e_senike":
		style = "senike"
	case "e_zikikar":
		style = "zikikar"
	case "e_jungle":
		style = "jungle"
	default:
		switch {
		case p.Void:
			style = "city"
		case p.Lava:
			style = "forge"
		case p.Biome == bSnow:
			style = "ice"
		case p.Biome == bDesert:
			style = "desert"
		case p.Biome == bArid:
			style = "mining"
		case p.Biome == bTropical:
			style = "jungle"
		}
	}
	return colonyLandscape{p, style}
}

func (s colonyLandscape) ground(x, y, n float64) RGB {
	p := s.planet
	base := p.Pal[0][0].Mix(p.Pal[2][0], .22)
	r := .5 + .25*math.Sin(x*.38+y*.19) + .25*math.Cos(y*.41-x*.13)
	c := base.Scale(.88 + .22*r)
	switch s.style {
	case "ocean":
		d := math.Max(math.Max(-x, x-n), math.Max(-y, y-n))
		shore := 2.3 + .8*math.Sin(x*.6) + .7*math.Cos(y*.5)
		if d > shore+1.8 {
			return p.Water[0].Mix(p.Water[1], .25+.25*r)
		}
		if d > shore {
			return p.Water[0].Mix(hexc(0x73cfbd), .5)
		}
		if d > shore-1.2 {
			return hexc(0xd5c698).Mix(base, .18)
		}
	case "agri":
		if (int(math.Floor(x/4))+int(math.Floor(y/5)))&1 == 0 {
			c = c.Mix(hexc(0xb7a356), .42)
		}
	case "ice":
		c = c.Mix(hexc(0xc8e0e4), .24*r)
	case "desert":
		c = c.Mix(hexc(0xe1bd7c), .16+.17*r)
	case "hulk":
		c = c.Mix(hexc(0x66747b), .25)
	case "senike":
		c = c.Mix(hexc(0x756082), .28)
	}
	return c
}

func colonyWorldPolygon(dst *ebiten.Image, p colonyProjection, col RGB, pts ...[2]float64) {
	for i, v := range pts {
		pts[i][0], pts[i][1] = p.project(v[0], v[1], 0)
	}
	colonyPolygon(dst, rgba(col, 255), pts...)
}

func colonySceneryMesh(env string, kind, variant int) *Mesh {
	s := colonyLandscapeFor(env)
	p := s.planet
	switch kind {
	case -5:
		w, h := 1.1, 1.9
		if s.style == "zikikar" {
			w, h = 2.0, 3.6
		}
		if s.style == "jungle" {
			w, h = 1.5, 2.1
		}
		return colonyFitMesh(sfPlantMesh(p.Plant, p.PlantA, p.PlantB, variant), w, h)
	case -6:
		ore := p.Ore.Mix(p.Pal[2][0], .68)
		if s.style == "ice" {
			ore = hexc(0xafd2df)
		}
		return colonyFitMesh(sfOreMesh(ore, variant), 1.9, .65+.3*float64(variant))
	default:
		copy := *p
		if kind == -8 {
			copy.Spire = spRuin
		}
		if s.style == "senike" {
			copy.Spire = spGothic
		}
		if copy.Spire == spNone {
			copy.Spire = spBlock
		}
		return colonyFitMesh(sfSpireMesh(&copy, 2+variant%2, 4+variant, variant), 1.7, 1.8+.55*float64(variant))
	}
}

type colonySceneryItem struct {
	x, y          float64
	kind, variant int
}

func (s colonyLandscape) scenery(n int, x0, y0, x1, y1 int, seed int) []colonySceneryItem {
	items := make([]colonySceneryItem, 0, colonySceneryLimit)
	for y := y0; y <= y1; y += 3 {
		for x := x0; x <= x1; x += 3 {
			fx, fy := float64(x)+fxHash(x, y, seed)*1.8, float64(y)+fxHash(y, x, seed+4)*1.8
			if fx > -3 && fy > -3 && fx < float64(n)+3 && fy < float64(n)+3 {
				continue
			}
			if s.style == "temperate" || s.style == "jungle" || s.style == "zikikar" || s.style == "forge" || s.style == "senike" {
				left := -5.4 + 1.25*math.Sin(fy*.23)
				bottom := float64(n) + 5.4 - 1.25*math.Sin((float64(n)-fx)*.23)
				if math.Abs(fx-left) < 1.6 || math.Abs(fy-bottom) < 1.6 {
					continue
				}
			}
			density, kind := .55, -5
			switch s.style {
			case "desert", "ice", "mining":
				density, kind = .42, -6
			case "city", "forge":
				density, kind = .8, -7
			case "ruins", "hulk", "senike":
				density, kind = .6, -8
			case "zikikar", "jungle":
				density = .92
			case "agri":
				density = .28
			case "ocean":

				density, kind = .12, -6
			}
			if fxHash(x, y, seed+19) > density {
				continue
			}
			if len(items) < colonySceneryLimit {
				items = append(items, colonySceneryItem{fx, fy, kind, int(fxHash(x, y, 13) * 3)})
			}
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].x+items[i].y < items[j].x+items[j].y })
	return items
}

func (v *ColonyView) drawLandscape(env string, seed int, p colonyProjection, gates []r24cGate, roads func()) {
	dst, s := v.ground, colonyLandscapeFor(env)
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	n := float64(p.n)
	dst.Fill(rgba(s.ground(-8, -8, n), 255))

	x0, y0, x1, y1 := 0, 0, p.n, p.n
	for _, corner := range [][2]float64{{0, 0}, {float64(w), 0}, {0, float64(h)}, {float64(w), float64(h)}} {
		a, b := (corner[0]-p.ox)/p.hx, (corner[1]-p.oy)/p.hy
		x, y := (a+b)/2, (b-a)/2
		x0, y0 = min(x0, int(math.Floor(x))-6), min(y0, int(math.Floor(y))-6)
		x1, y1 = max(x1, int(math.Ceil(x))+6), max(y1, int(math.Ceil(y))+6)
	}
	vertex := func(x, y int) [2]float64 {
		return [2]float64{float64(x) + .48*(fxHash(x, y, seed)-.5), float64(y) + .48*(fxHash(y, x, seed+7)-.5)}
	}
	for y := y0; y < y1; y += 2 {
		for x := x0; x < x1; x += 2 {
			a, b, c, d := vertex(x, y), vertex(x+2, y), vertex(x+2, y+2), vertex(x, y+2)
			base := s.ground(float64(x)+1, float64(y)+1, n)
			colonyWorldPolygon(dst, p, base, a, b, c)
			colonyWorldPolygon(dst, p, base.Scale(.975), a, c, d)
		}
	}

	switch s.style {
	case "temperate", "jungle", "zikikar", "forge", "senike":
		water := s.planet.Water[0]
		for y := y0; y < y1; y++ {
			f := func(t float64) float64 { return -5.4 + 1.25*math.Sin(t*.23) }
			yf := float64(y)
			for _, axis := range []bool{false, true} {
				pts := [][2]float64{{f(yf) - 1.0, yf}, {f(yf) + 1.0, yf}, {f(yf+1) + 1.0, yf + 1}, {f(yf+1) - 1.0, yf + 1}}
				if axis {
					for i := range pts {
						pts[i][0], pts[i][1] = n-pts[i][1], n-pts[i][0]
					}
				}
				colonyWorldPolygon(dst, p, water, pts...)
			}
		}
	case "city", "hulk":
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if x >= -2 && y >= -2 && x <= p.n+2 && y <= p.n+2 {
					continue
				}
				if x%6 == 0 || y%6 == 0 {
					colonyDiamond(dst, p, float64(x), float64(y), rgba(s.planet.Pal[2][0].Scale(.65), 255))
					cx, cy := p.project(float64(x)+.5, float64(y)+.5, 0)
					vector.FillCircle(dst, float32(cx), float32(cy), .7, rgba(s.planet.Lights, 190), false)
				}
			}
		}
	case "desert", "ice", "mining", "agri":
		for y := y0; y < y1; y += 4 {
			for x := x0; x < x1; x += 4 {
				if x >= -4 && y >= -4 && x <= p.n+3 && y <= p.n+3 {
					continue
				}
				base := s.ground(float64(x), float64(y), n)
				xf, yf := float64(x), float64(y)
				switch s.style {
				case "desert":

					for j := 0; j < 6; j++ {
						a, b := float64(j)/6, float64(j+1)/6
						xa, xb := xf+a*3.5, xf+b*3.5
						ya, yb := yf+.4*math.Sin(a*math.Pi), yf+.4*math.Sin(b*math.Pi)
						zra, sa := p.project(xa, ya, .25*math.Sin(a*math.Pi))
						rb, sb := p.project(xb, yb, .25*math.Sin(b*math.Pi))
						for _, side := range []float64{-1, 1} {
							fa, ga := p.project(xa, ya+side*.9, 0)
							fb, gb := p.project(xb, yb+side*.9, 0)
							shade := 1.12
							if side > 0 {
								shade = .91
							}
							colonyPolygon(dst, rgba(base.Scale(shade), 255), [2]float64{zra, sa}, [2]float64{rb, sb}, [2]float64{fb, gb}, [2]float64{fa, ga})
						}
					}
				case "ice":
					pts := [][2]float64{{xf, yf}, {xf + .7, yf + .3}, {xf + 1.0, yf + 1.2}, {xf + 2.2, yf + 1.4}, {xf + 2.6, yf + 2.4}}
					for j := 1; j < len(pts); j++ {
						ax, ay := p.project(pts[j-1][0], pts[j-1][1], 0)
						bx, by := p.project(pts[j][0], pts[j][1], 0)
						vector.StrokeLine(dst, float32(ax), float32(ay), float32(bx), float32(by), 1.4, rgba(hexc(0x9abdc9), 190), true)
					}
				case "mining":
					if (x-x0+y-y0)%8 != 0 {
						continue
					}
					for ring := 0; ring < 4; ring++ {
						radius := 1.65 - float64(ring)*.3
						pts := make([][2]float64, 10)
						for j := range pts {
							a := float64(j) * 2 * math.Pi / 10
							pts[j] = [2]float64{xf + radius*math.Cos(a), yf + radius*.7*math.Sin(a)}
						}
						colonyWorldPolygon(dst, p, base.Scale(1-float64(ring)*.13), pts...)
					}
				case "agri":
					for j := 0; j < 7; j++ {
						sx, sy := p.project(xf+float64(j)*.45, yf, 0)
						ex, ey := p.project(xf+float64(j)*.45, yf+3.3, 0)
						vector.StrokeLine(dst, float32(sx), float32(sy), float32(ex), float32(ey), 1.2, rgba(base.Scale(1.2), 190), true)
					}
				}
			}
		}

	}

	if roads != nil {
		roads()
	}
	items := s.scenery(p.n, x0, y0, x1, y1, seed)
	scale := p.hx / (isoHX * colonySpriteScale)
	for _, it := range items {
		if r24cNearGateRoad(gates, it.x, it.y) {
			continue
		}
		x, y := p.project(it.x, it.y, 0)
		if x < -120 || y < -20 || x > float64(w)+120 || y > float64(h)+180 {
			continue
		}
		sprite := v.sprite(colonySpriteKey{env: env, kind: it.kind, variant: it.variant}, nil, RGB{})
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(x-sprite.AX*scale, y-sprite.AY*scale)
		op.Filter = ebiten.FilterLinear
		dst.DrawImage(sprite.Img, op)
	}
}
