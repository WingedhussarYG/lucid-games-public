package main

import "math"

// The public harbour and coast share a small kit of scaled timber and stone pieces.
// Keep coordinates local to the marker. Only the completed mesh is scaled to map units.
type city27Art struct {
	m       *Mesh
	variant int
}

func (c *city27Art) block(x, y, z, w, d, h float64, col RGB) {
	c.m.Box(x-w*.5, y-d*.5, z, x+w*.5, y+d*.5, z+h, col, col.Scale(1.045))
}
func (c *city27Art) floor(z, h float64, side, top RGB, outline ...[2]float64) {
	c.m.ExtrudeZ(WorldFrame(), outline, z, z+h, 0, side, top)
}
func (c *city27Art) post(a, b V3, r0, r1 float64, col RGB) {
	c.m.Rod(a, b, r0, r1, 6, col)
}
func (c *city27Art) beam(a, b V3, width, depth float64, col RGB) {
	f := FrameAlong(a, b, v3(0, 0, 1))
	f.O = lerp3(a, b, .5)
	c.m.BevelBox(f, b.Sub(a).Len()*.5, width*.5, depth*.5, math.Min(width, depth)*.08, col, col)
}
func (c *city27Art) boxAt(f Frame, x, y, z, w, d, h float64, col RGB) {
	c.m.BevelBox(f.At(x, y, z+h*.5), w*.5, d*.5, h*.5, 0, col, col.Scale(1.04))
}
func (c *city27Art) tier(x, y, z, r0, r1, h float64, n int, col RGB) {
	c.m.Frustum(x, y, z, h, r0, r1, n, col)
}

func (c *city27Art) arch(f Frame, r, band, depth, spring, rise float64, col RGB) {
	for _, d := range []float64{-1, 1} {
		c.boxAt(f, d*(r+band*.5), 0, 0, band, depth, spring+.04, col)
	}
	const sides = 9
	for j := 0; j < sides; j++ {
		a := float64(j) * math.Pi / sides
		b := float64(j+1) * math.Pi / sides
		p := func(angle, extra float64) [2]float64 {
			return [2]float64{(r + extra) * math.Cos(angle), spring + (rise+extra)*math.Sin(angle)}
		}
		c.m.Extrude(f, [][2]float64{p(a, 0), p(a, band), p(b, band), p(b, 0)}, -depth*.5, depth*.5, 0, col.Scale(.92+.06*float64(j%3)), col)
	}
}
func (c *city27Art) lancet(f Frame, x, y, z, w, h float64, glass RGB) {
	p := func(dx, dz float64) V3 { return f.P(x+dx, y, z+dz) }
	c.m.Face(city27Shade, p(-w*.58, 0), p(w*.58, 0), p(w*.58, .67*h), p(0, h*1.06), p(-w*.58, .67*h))
	y += .06
	c.m.SetMat(MatGlass)
	c.m.Face(glass, p(-w*.42, .08*h), p(w*.42, .08*h), p(w*.42, h*.64), p(0, h*.88), p(-w*.42, h*.64))
	c.m.SetMat(MatCut)
}
func (c *city27Art) gable(f Frame, w, d, h float64, col, fascia RGB) {

	p := func(x, y, z float64) V3 { return f.P(x*w*.5, y*d*.5, z*h) }
	c.m.SetMat(MatSlate)
	for _, side := range []float64{-1, 1} {
		// Narrow rows overlap the slates on the slope below.
		for row := 0; row < 7; row++ {
			cells := max(6, int(w*1.64)) + row%2
			point := func(i int, v float64) V3 {
				x := (2*float64(i)/float64(cells) - 1) * (1 - v*.16)
				return p(x, side*(1-v), v)
			}
			for i := 0; i < cells; i++ {
				lo, hi := float64(row)/7, float64(row+1)/7
				c.m.Face(col.Scale(.90+.048*float64((i*7+row)%5)), point(i, lo), point(i+1, lo), point(i+1, hi), point(i, hi))
			}
			x := 1 - .16*float64(row)/7
			c.post(p(-x, side*(1-float64(row)/7), float64(row)/7), p(x, side*(1-float64(row)/7), float64(row)/7), .041, .041, col.Scale(.78))
		}
		c.beam(p(-1, side, 0), p(1, side, 0), .18, .28, fascia)
	}
	c.m.Face(col.Scale(.84), p(-1, -1, 0), p(-.84, 0, 1), p(-1, 1, 0))
	c.m.Face(col.Scale(.84), p(1, 1, 0), p(.84, 0, 1), p(1, -1, 0))
	c.beam(p(-.84, 0, 1), p(.84, 0, 1), .25, .35, fascia)
}

func (c *city27Art) wall(a, b V3, height, thick float64, steel bool) {
	f := FrameAlong(a, b, v3(0, 0, 1))
	l := b.Sub(a).Len()
	f.O = lerp3(a, b, .5)
	if steel {
		c.m.SetMat(MatLog)
		c.boxAt(f, 0, 0, 0, l, thick, height*.70, city27Oak.Scale(.85))
		n := max(2, int(l/1.8))
		for i := 0; i < n; i++ {
			x := -l*.5 + l*(float64(i)+.5)/float64(n)
			h := height * (.86 + .08*float64(i%3))
			c.post(f.P(x, 0, .15), f.P(x, 0, h), thick*.35, thick*.29, city27Oak.Scale(.86+.09*float64(i%3)))
			c.post(f.P(x, 0, h), f.P(x, 0, h+.86), thick*.30, .04, city27Plate)
		}
		c.m.SetMat(MatMetal)
		for _, side := range []float64{-1, 1} {
			c.boxAt(f, 0, side*thick*.39, height*.34, l, .24, .40, city27Iron)
		}
		return
	}
	c.m.SetMat(MatStone)
	c.boxAt(f, 0, 0, 0, l, thick, height, city27Stone)
	c.boxAt(f, 0, 0, height-.43, l+.06, thick+.48, .54, city27Trim)
	n := max(3, int(l/2.0))
	for i := 0; i < n; i++ {
		x := -l*.5 + l*(float64(i)+.5)/float64(n)
		c.boxAt(f, x, 0, height+.1, l*.53/float64(n), thick*1.03, 1.03, city27Trim)
	}
}

func (c *city27Art) banner(f Frame, w, h float64, redcoast bool) {
	col := hexc(0x244f82)
	mark := city27Gold
	if redcoast {
		col = hexc(0x9d302a)
		mark = hexc(0x342e2d)
	}
	p := func(x, z float64) V3 { return f.P(x*w, .03, -z*h) }
	c.m.SetMat(MatCloth)
	c.m.Face(col, p(-.50, 0), p(.50, 0), p(.45, .74), p(.03, 1), p(-.45, .79))
	c.m.Face(mark, p(-.50, .04), p(.50, .04), p(.49, .08), p(-.49, .08))
	f.O = f.P(0, .08, 0)
	// 적갈빛 연안의 일출과 물결문 항구의 두 물결.
	if redcoast {
		for _, d := range []float64{-1, 1} {
			c.m.Face(mark, p(.03*d, .52), p(.08*d, .35), p(.21*d, .25), p(.28*d, .37), p(.27*d, .50), p(.15*d, .52))
			c.m.Face(mark, p(.02*d, .64), p(.33*d, .54), p(.30*d, .62), p(.02*d, .72))
		}
		c.m.Face(mark, p(0, .14), p(.05, .29), p(0, .42), p(-.05, .29))
	} else {
		for i, n := range []int{10, 9} {
			wave := []V3{}
			for j := 0; j < n; j++ {
				k := min(j, n-1-j)
				x := float64(k)*.16 - .32
				z := .29 + float64(i)*.23 + .085*math.Sin(x*10)
				if j >= 5 {
					z += .075
				}
				wave = append(wave, p(x, z))
			}
			c.m.Face(mark, wave...)
		}
	}
	c.m.SetMat(MatCut)
}

func (c *city27Art) portTower(x, y, z, r, height float64, spire bool) {
	m := c.m
	m.SetMat(MatStone)
	c.tier(x, y, z, r*1.14, r*.98, height*.15, 9, city27Shade.Mix(city27Stone, .58))
	c.tier(x, y, z+height*.12, r, r*.91, height*.82, 9, city27Stone)
	c.tier(x, y, z+height*.85, r*.93, r*1.12, height*.12, 9, city27Shade.Mix(city27Trim, .60))
	c.tier(x, y, z+height*.95, r*1.14, r*1.14, .52, 9, city27Trim)
	for j := 0; j < 6; j++ {
		a := float64(j) * 2 * math.Pi / 6
		f := WorldFrame().At(x+math.Cos(a)*r*.92, y+math.Sin(a)*r*.92, z+height*.57).Yaw(a - math.Pi/2)
		c.lancet(f, 0, .02, 0, r*.30, height*.19, city27Glass)
	}
	if spire {
		m.SetMat(MatSlate)
		top := z + height
		c.tier(x, y, top, r*1.2, r*.68, r*.70, 9, city27Slate)
		c.tier(x, y, top+r*.68, r*.68, .10, r*1.55, 9, city27Slate.Scale(1.07))
		c.post(v3(x, y, top+2.18*r), v3(x, y, top+2.67*r), .13, .065, city27Gold)
		m.SetMat(MatCloth)
		m.Face(hexc(0x35669b), v3(x, y, top+2.6*r), v3(x-1.0*r, y+.18*r, top+2.48*r), v3(x-.03*r, y, top+2.31*r))
	} else {
		for j := 0; j < 9; j++ {
			a := float64(j) * 2 * math.Pi / 9
			f := WorldFrame().At(x+math.Cos(a)*r*.92, y+math.Sin(a)*r*.92, z+height).Yaw(a)
			c.boxAt(f, 0, 0, 0, r*.40, r*.40, .82, city27Trim)
		}
	}
}
func (c *city27Art) portHouse(x, y, z, angle, w, d, h float64, roof RGB) {
	f := WorldFrame().At(x, y, z).Yaw(angle)
	m := c.m
	m.SetMat(MatStone)
	c.boxAt(f, 0, 0, 0, w, d, h*.27, city27Stone.Scale(.87))
	m.SetMat(MatPlaster)
	c.boxAt(f, 0, 0, h*.24, w, d, h*.76, hexc(0xc8b78d))
	m.SetMat(MatPlank)
	for _, side := range []float64{-1, 1} {
		for _, u := range []float64{-.43, 0, .43} {
			c.boxAt(f, u*w, side*d*.5, h*.26, .34, .30, h*.74, city27Oak)
		}
		c.boxAt(f, 0, side*d*.5, h*.67, w, .32, .27, city27Oak)
		c.m.Face(city27Glass, f.P(.16*w, side*(d*.5+.05), h*.41), f.P(.29*w, side*(d*.5+.05), h*.41), f.P(.29*w, side*(d*.5+.05), h*.68), f.P(.16*w, side*(d*.5+.05), h*.68))
	}
	c.gable(f.At(0, 0, h), w+1.15, d+1.30, math.Min(w, d)*.55, roof, city27Oak)
	c.m.SetMat(MatStone)
	c.boxAt(f, -w*.24, -d*.12, h+.35, .78, .78, math.Min(w, d)*.58, city27Shade)
}
func (c *city27Art) keep() {
	m := c.m
	m.SetMat(MatStone)
	c.floor(2.2, 2.4, city27Shade, city27Stone, [2]float64{3, -38}, [2]float64{22, -42}, [2]float64{34, -35}, [2]float64{35, -20}, [2]float64{26, -15}, [2]float64{8, -17})
	c.block(18, -27, 4.5, 17, 12, 12.8, city27Stone)
	c.block(18, -27, 16.8, 17.8, 12.8, 1, city27Trim)
	c.gable(WorldFrame().At(18, -27, 17.8), 18.8, 13.8, 8.4, city27Slate, city27Gold)
	c.block(22, -29, 20, 6.5, 5.2, 6, city27Stone)
	c.gable(WorldFrame().At(22, -29, 25.9), 7.4, 6.7, 5.0, city27Slate, city27Gold)
	for _, p := range [][4]float64{{8, -34, 2.9, 11.6}, {27, -34, 2.9, 13.0}, {9, -21, 2.7, 12.2}, {28, -21, 2.8, 13.5}, {18, -36.0, 3.25, 22.3}} {
		c.portTower(p[0], p[1], 4.5, p[2], p[3], true)
	}
	f := WorldFrame().At(18, -20.75, 4.7)
	c.arch(f, 2, .65, 1.4, 3, 2.1, city27Trim)
	for _, u := range []float64{-5.8, -3.8, 3.8, 5.8} {
		c.lancet(f, u, .015, 5.2, 1.05, 4.7, city27Glass)
	}
	for _, u := range []float64{-4.1, 4.1} {
		c.banner(f.At(u, 1.1, 12.2), 1.6, 4.8, false)
	}
}
func (c *city27Art) cathedral() {
	x, y, z := -8.6, -10.8, 2.4
	m := c.m
	f := WorldFrame().At(x, y, z)
	m.SetMat(MatCut)
	c.boxAt(f, 0, -.3, 0, 8.5, 16, 11, city27Trim)
	c.gable(f.At(0, -.2, 11).Yaw(math.Pi*.5), 17.8, 9.6, 6.8, city27Slate, city27Gold)
	c.boxAt(f, 0, -2.4, 0, 13.9, 5.5, 7.4, city27Stone)
	c.gable(f.At(0, -2.4, 7.4), 15.2, 7, 3.9, city27Slate, city27Trim)
	for _, d := range []float64{-1, 1} {
		for j := 0; j < 3; j++ {
			yy := -6.7 + float64(j)*4.0
			c.beam(f.P(3.9*d, yy, 8.1), f.P(6.0*d, yy, 2), .64, 1.0, city27Trim)
		}
		q := f.At(3.1*d, 6.2, 0)
		c.boxAt(q, 0, 0, 0, 3.6, 3.9, 12, city27Stone)
		c.boxAt(q, 0, 0, 11.2, 4.0, 4.2, .8, city27Trim)
		c.lancet(q, 0, 2.01, 6.7, 1.2, 4.0, hexc(0xa19764))
		c.tier(q.O.X, q.O.Y, z+12, 2.55, .08, 6.3, 4, city27Slate)
	}
	b := f.At(0, -3.7, 10.6)
	c.boxAt(b, 0, 0, 0, 4.5, 4.5, 9.1, city27Trim)
	for _, d := range []float64{-1, 1} {
		c.lancet(b, d*.80, 2.29, 4.2, .92, 4.0, hexc(0x706e60))
	}
	c.boxAt(b, 0, 0, 8.8, 5, 5, 1, city27Gold.Mix(city27Stone, .48))
	c.tier(b.O.X, b.O.Y, b.O.Z+9.8, 3.6, .11, 10.9, 4, city27Slate)
	c.post(b.P(0, 0, 20.5), b.P(0, 0, 23.2), .19, .15, city27Gold)
	c.beam(b.P(-.72, 0, 22.3), b.P(.72, 0, 22.3), .21, .24, city27Gold)
	c.arch(f.At(0, 7.99, .1), 1.55, .52, 1.33, 2.7, 2.2, city27Trim)
	rose := f.At(0, 7.72, 8.3)
	m.SetMat(MatCut)
	m.LatheAxis(rose.O, rose.Y, .18, [][2]float64{{0, 1.38}, {1, 1.38}}, 12, city27Shade, true)
	m.SetMat(MatGlass)
	m.LatheAxis(rose.P(0, .18, 0), rose.Y, .06, [][2]float64{{0, 1.14}, {1, 1.14}}, 12, city27Glass, true)
	m.SetMat(MatCut)
	for j := 0; j < 6; j++ {
		angle := float64(j) * math.Pi / 3
		c.beam(rose.P(0, .25, 0), rose.P(1.13*math.Cos(angle), .25, 1.13*math.Sin(angle)), .09, .11, city27Trim)
	}
}
func (c *city27Art) tideGate() {
	f := WorldFrame().At(14, 25, 2.2)
	m := c.m
	m.SetMat(MatStone)
	for _, d := range []float64{-1, 1} {
		c.portTower(14+5.3*d, 25.3, 2.2, 2.47, 8.8, true)
	}
	c.arch(f, 2.7, 1.55, 3.2, 3.65, 2.9, city27Trim)
	c.boxAt(f, 0, 0, 7.15, 9.7, 3.5, 1.6, city27Stone)
	c.boxAt(f, 0, 0, 8.5, 10.4, 3.95, .62, city27Trim)
	for _, d := range []float64{-1, 1} {
		c.banner(f.At(d*3.30, 1.94, 8.45), 1.2, 3.3, false)
	}

	m.SetMat(MatStone)
	c.block(14, 36.4, 1.22, 5.0, 24, 1.55, city27Stone)
	for _, d := range []float64{-1, 1} {
		c.block(14+2.68*d, 37, 2.69, .42, 22, .42, city27Trim)
	}

	// Three pairs of lantern pylons lead ships and travellers to the tidal gate.
	for _, d := range []float64{-1, 1} {
		for _, y := range []float64{30, 37, 44} {
			x := 14 + d*3.23
			m.SetMat(MatStone)
			c.tier(x, y, 1.04, 1.04, .64, 2.35, 8, city27Trim)
			c.tier(x, y, 3.36, .64, .39, 1.71, 8, city27Stone)
			m.SetMat(MatMetal)
			c.tier(x, y, 5, .43, .82, .55, 8, city27Gold)
			m.SetMat(MatGlass)
			c.tier(x, y, 5.54, .61, .62, 1.21, 8, hexc(0xffdf8a))
			m.SetMat(MatMetal)
			for i := 0; i < 4; i++ {
				t := float64(i) * math.Pi / 2
				u, v := x+.60*math.Cos(t), y+.60*math.Sin(t)
				c.post(v3(u, v, 5.52), v3(u, v, 6.79), .083, .08, city27Iron)
			}
			c.tier(x, y, 6.75, .81, .05, 1.05, 8, hexc(0x317570))
		}
	}
}
func (c *city27Art) sailboat(x, y float64, angle float64) {
	f := WorldFrame().At(x, y, .35).Yaw(angle + float64(c.variant&3)*.021)
	m := c.m
	m.SetMat(MatPlank)
	profiles := [][][2]float64{}
	for _, w := range []float64{.12, 1.7, 2.2, 1.7, .12} {
		profiles = append(profiles, [][2]float64{{-w * .65, 0}, {w * .65, 0}, {w, 1.5}, {-w, 1.5}})
	}
	m.LoftF(f, []float64{-6.5, -4.2, -.4, 3.5, 6.4}, profiles, city27Oak, true)
	c.post(f.P(0, 0, 1.2), f.P(0, 0, 10.3), .19, .10, city27Oak.Scale(.71))
	for i := 0; i < 2; i++ {
		top := 9.1 - float64(i)*3.0
		wide := 2.00 + float64(i)*.54
		c.beam(f.P(0, -wide, top), f.P(0, wide, top), .18, .16, city27Oak)
		m.SetMat(MatCloth)
		for _, d := range []float64{-1, 1} {
			m.Face(hexc(0xe3d3a8), f.P(0, wide*d, top), f.P(0, 0, top), f.P(.89, 0, top-1.25), f.P(.53, wide*.94*d, top-1.35))
			m.Face(hexc(0xd1c39e), f.P(.53, wide*.94*d, top-1.35), f.P(.89, 0, top-1.25), f.P(.15, 0, top-2.66), f.P(0, wide*.84*d, top-2.43))
		}
	}
	m.SetMat(MatPlank)
	for _, d := range []float64{-1, 1} {
		c.post(f.P(4.9, 1.05*d, 1.6), f.P(0, 0, 9.7), .040, .035, city27Shade)
	}
}
func (c *city27Art) harbour() {
	m := c.m
	m.SetMat(MatStone)
	c.floor(.08, 1.55, city27Shade, hexc(0xa89b84), [2]float64{-30, -31}, [2]float64{-19, -36}, [2]float64{-16, -18}, [2]float64{-20, 18}, [2]float64{-27, 24}, [2]float64{-32, 15})
	m.SetMat(MatPlank)
	for _, p := range [][3]float64{{-15, 18, 3.1}, {-.3, 17.4, 3}, {14.6, 11.4, 2.6}} {
		end := -27 - p[1]
		y := p[0]
		c.block((end-25)*.5, y, .98, -25-end, p[2], .68, city27Oak)
		for x := -27.; x > end; x -= 2.5 {
			c.block(x, y, 1.64, .16, p[2], .057, hexc(0x967c5a))
			for _, d := range []float64{-1, 1} {
				c.post(v3(x, y+d*(p[2]*.41), .04), v3(x, y+d*(p[2]*.41), 2.02), .24, .19, city27Oak.Scale(.73))
			}
		}
	}
	c.sailboat(-37.6, -7.3, math.Pi/2+.132)
	m.SetMat(MatStone)
	for j := 0; j < 4; j++ {
		q := float64(j)
		c.block(-21.2+1.13*q, -20.8, 1.54, 1.36, 5.4, .40+.22*q, city27Trim)
	}
	for _, v := range []V3{v3(-27, 5, 1.54), v3(-28, -22, 1.54)} {
		m.SetMat(MatPlank)
		c.post(v, v.Add(v3(0, 0, 4.1)), .43, .32, city27Oak)
		c.beam(v.Add(v3(0, 0, 3.7)), v.Add(v3(-3.7, 0, 4.7)), .42, .43, city27Oak)
		c.post(v.Add(v3(-3.24, 0, 4.56)), v.Add(v3(-3.24, 0, 2.4)), .067, .06, city27Shade)
	}
	m.SetMat(MatRock)
	// A stone breakwater carries the seaward signal tower.
	for i := 0; i < 13; i++ {
		t := float64(i) / 12
		c.tier(-43+17*t, -31+6*t, 0, 2.1, 1.43, .82+.13*math.Cos(6*t), 7, city27Shade)
	}
	c.tier(-43, -31, .03, 3.3, 2.45, .92, 7, city27Shade)
	m.SetMat(MatCut)
	c.tier(-43, -31, .88, 1.8, 1.06, 5.8, 9, city27Trim)
	c.tier(-43, -31, 6.63, 1.54, 1.56, .52, 9, city27Shade)
	m.SetMat(MatGlass)
	c.tier(-43, -31, 7.10, 1.03, 1.06, 1.57, 8, hexc(0xefc26e))
	m.SetMat(MatSlate)
	c.tier(-43, -31, 8.65, 1.58, .08, 1.46, 8, city27Slate)
}

type city27Ring struct{ rx, ry, z float64 }

func (c *city27Art) skin(f Frame, n int, rings []city27Ring, col RGB, seams bool) {
	var prev []V3
	for i, r := range rings {
		cur := make([]V3, n)
		for j := 0; j < n; j++ {
			a := (float64(j) + .5) * 2 * math.Pi / float64(n)
			cur[j] = f.P(r.rx*math.Cos(a), r.ry*math.Sin(a), r.z)
		}
		if i > 0 {
			for j := 0; j < n; j++ {
				k := (j + 1) % n
				c.m.Face(col.Scale(.91+.046*float64((j+2*i)%4)), prev[j], prev[k], cur[k], cur[j])
				if seams {
					c.post(prev[j], cur[j], .080, .063, city27Oak.Scale(.80))
				}
			}
		}
		prev = cur
	}
	c.m.Face(col.Scale(1.04), prev...)
}
func (c *city27Art) tusk(a, b, tip V3, r float64, iron bool) {
	m := c.m
	col := city27Bone
	m.SetMat(MatSkin)
	if iron {
		col = city27Plate
		m.SetMat(MatMetal)
	}
	c.post(a, b, r, r*.59, col)
	q := lerp3(b, tip, .58).Add(v3(0, 0, r*.18))
	c.post(b, q, r*.595, r*.27, col.Scale(1.04))
	c.post(q, tip, r*.275, .045, col.Scale(1.07))
	m.SetMat(MatMetal)
	c.post(lerp3(a, b, .08), lerp3(a, b, .25), r*.99, r*.95, city27Iron)
}
func (c *city27Art) coastTent(x, y, z, angle, r, h float64, style int) {
	m := c.m
	f := WorldFrame().At(x, y, z).Yaw(angle)
	col := []RGB{city27Hide, hexc(0xba8356), hexc(0x8a6452)}[style%3]
	m.SetMat(MatPlank)
	c.skin(f, 8, []city27Ring{{r * .78, r * .62, .07}, {r * .90, r * .68, .31 * h}, {r * .85, r * .68, h * .54}}, city27Oak, false)
	m.SetMat(MatCloth)
	c.skin(f, 8, []city27Ring{{r * 1.09, r * .86, h * .43}, {r * .74, r * .57, h * .72}, {r * .48, r * .37, h * .83}, {r * .16, r * .12, h}}, col, true)

	m.SetMat(MatPlank)
	c.boxAt(f, 0, r*.673, .08, r*.48, .15, h*.36, city27Shade.Scale(.62))
	c.post(f.P(-r*.31, r*.67, .07), f.P(-r*.22, r*.79, h*.47), .13, .09, city27Bone)
	c.post(f.P(r*.31, r*.67, .07), f.P(r*.22, r*.79, h*.47), .13, .09, city27Bone)
	for j := 0; j < 4; j++ {
		a := float64(j)*math.Pi/2 + .72
		p := f.P(r*.66*math.Cos(a), r*.55*math.Sin(a), h*.38)
		top := f.P(r*.95*math.Cos(a), r*.77*math.Sin(a), h*.75)
		c.post(p, top, r*.089, r*.029, city27Oak.Scale(.76))
	}
}
func (c *city27Art) longhouse(x, y, z, angle, w, d, h float64) {
	f := WorldFrame().At(x, y, z).Yaw(angle)
	m := c.m
	m.SetMat(MatLog)
	c.boxAt(f, 0, 0, 0, w*.89, d*.80, h*.50, city27Oak)
	roof := func(s float64, z float64, col RGB) {
		m.SetMat(MatCloth)
		for _, v := range []float64{-1, 1} {
			a := f.P(-w*.49, d*.49*v, h*.48)
			b := f.P(w*.49, d*.49*v, h*.48)
			p := f.P(w*.39, 0, h*z)
			q := f.P(-w*.39, 0, h*z)
			m.Face(col, a, b, p, q)
			c.beam(a, b, .23, .26, city27Oak.Scale(s))
		}
	}
	roof(.82, 1.0, hexc(0x99523b))
	for _, dx := range []float64{-.32, .32} {
		for _, side := range []float64{-1, 1} {
			c.post(f.P(dx*w, d*.37*side, h*.14), f.P(dx*w, d*.55*side, h*.68), .49, .20, city27Bone.Scale(.91))
		}
	}
	c.beam(f.P(-w*.46, 0, h), f.P(w*.46, 0, h), .4, .46, city27Iron)
}

func (c *city27Art) hold() {
	m := c.m
	f := WorldFrame().At(2, -4, 1.5)
	m.SetMat(MatRock)
	c.skin(f, 10, []city27Ring{{14.0, 11.7, 0}, {14.4, 11.8, 1.4}, {13.3, 11.1, 2.5}}, hexc(0x796554), false)
	m.SetMat(MatMetal)
	c.skin(f, 10, []city27Ring{{13.4, 11.0, 2.3}, {14.2, 11.8, 5.1}, {13.7, 11.2, 9.6}, {12.0, 9.2, 12.5}}, city27Iron, false)

	m.SetMat(MatCloth)
	c.skin(f, 10, []city27Ring{{14.4, 11.8, 9.5}, {13.5, 11.0, 11.9}, {9.5, 7.0, 15.9}, {5.4, 4.1, 17.3}, {3.4, 2.5, 19.0}}, city27Hide, true)
	m.SetMat(MatMetal)
	c.skin(f, 10, []city27Ring{{14.7, 12.12, 9.24}, {14.6, 12.08, 10.3}, {13.8, 11.40, 11.05}}, city27Plate, false)
	c.skin(f, 8, []city27Ring{{6.6, 4.8, 16.0}, {5.8, 4.2, 17.9}, {4.9, 3.7, 18.1}}, city27Iron, false)
	for i := 0; i < 10; i++ {
		a := (float64(i) + .5) * math.Pi / 5
		if math.Sin(a) > .85 {
			continue
		}
		u, v := math.Cos(a), math.Sin(a)
		base := f.P(u*14.3, v*11.8, 1.1)
		shoulder := f.P(u*14.60, v*12.0, 10.2)
		middle := f.P(u*10.0, v*7.7, 15.8)
		c.beam(base, shoulder, 1.05, 1.28, city27Iron)
		c.beam(shoulder, middle, 1.06, 1.17, city27Plate)
		c.tusk(f.P(u*13.4, v*10.7, 9.7), f.P(u*15.3, v*12.0, 13.8), f.P(u*14.5, v*11.1, 18.1), 1.19, false)
	}
	c.tusk(f.P(-4, -1.8, 17.4), f.P(-4.4, -.8, 21.0), f.P(-3.2, -.5, 24.2), 1.10, true)
	c.tusk(f.P(4, -1.8, 17.4), f.P(4.4, -.8, 21.0), f.P(3.2, -.5, 24.2), 1.10, true)
	door := f.At(0, 10.4, .05)
	m.SetMat(MatMetal)
	c.boxAt(door, 0, .36, .0, 5.7, .69, 6.6, hexc(0x302b27))
	for _, side := range []float64{-1, 1} {
		c.beam(door.P(4.5*side, .45, .40), door.P(3.7*side, .85, 7.5), 1.42, 1.48, city27Plate)
		c.beam(door.P(3.7*side, .85, 7.4), door.P(0, 1.15, 8.9), 1.23, 1.38, city27Plate)
	}
	c.banner(door.At(0, 1.42, 11.0), 4.2, 4.6, true)
}

func (c *city27Art) gateTower(x, y, z, r, h float64) {
	m := c.m
	m.SetMat(MatMetal)
	f := WorldFrame().At(x, y, z)
	c.skin(f, 8, []city27Ring{{r * .92, r * .92, 0}, {r * 1.06, r * 1.06, h * .19}, {r * .81, r * .81, h * .70}, {r * 1.13, r * 1.14, h * .83}, {r, r, h}}, city27Iron, false)
	m.SetMat(MatPlank)
	for j := 0; j < 6; j++ {
		a := float64(j)*math.Pi/3 + .20
		u, v := math.Cos(a), math.Sin(a)
		c.post(f.P(r*.87*u, r*.87*v, .3), f.P(r*.77*u, r*.77*v, h*.60), r*.12, r*.11, city27Oak)
	}
	m.SetMat(MatMetal)
	c.skin(f, 8, []city27Ring{{r * 1.14, r * 1.14, h * .80}, {r * 1.09, r * 1.09, h * .89}}, city27Plate, false)
	m.SetMat(MatCloth)
	for j := 0; j < 8; j++ {
		t := (float64(j) + 1) * math.Pi / 4
		q := f.Yaw(t)
		c.m.SetMat(MatMetal)
		c.beam(q.P(.98*r, 0, .18*h), q.P(.764*r, 0, .665*h), r*.104, r*.14, city27Plate)
		for _, z := range []float64{.27, .46, .65, .839} {
			x := r * (1.01 - (z-.18)*.46)
			if z > .8 {
				x = 1.018 * r
			}
			c.post(q.P(x, 0, z*h), q.P(x+.1*r, 0, z*h), r*.055, r*.038, city27Bone)
		}
		c.boxAt(q, .995*r, 0, .878*h, .061*r, .38*r, .073*h, city27Shade.Scale(.35))
	}
	m.SetMat(MatCloth)
	c.skin(f, 8, []city27Ring{{r * 1.04, r * 1.04, h * .98}, {r * .72, r * .72, h * 1.115}, {r * .25, r * .25, h * 1.26}}, city27Hide, true)
	for _, d := range []float64{-1, 1} {
		c.tusk(f.P(.61*r*d, .27*r, h*.72), f.P(1.04*r*d, .36*r, h*.99), f.P(1.13*r*d, .29*r, h*1.19), r*.19, true)
	}
}
func (c *city27Art) brazier(x, y, z, r float64) {
	m := c.m
	m.SetMat(MatMetal)
	c.tier(x, y, z, r*.87, r*.61, .64*r, 6, city27Iron)
	c.tier(x, y, z+.55*r, r*.39, r*.40, 1.03*r, 6, city27Plate)
	c.tier(x, y, z+1.52*r, r*.43, r*1.0, .66*r, 7, city27Iron)
	for i := 0; i < 3; i++ {
		a := float64(i) * 2 * math.Pi / 3.0
		u, v := math.Cos(a), math.Sin(a)
		base := v3(x+.29*r*u, y+.29*r*v, z+2.13*r)
		tip := v3(base.X+.25*r*u, base.Y-.16*r, z+(3.05+.32*float64(i%2))*r)
		m.Glow(hexc(0xe58239), base.Add(v3(-r*.40, 0, 0)), base.Add(v3(0, r*.43, 0)), tip)
		m.Glow(hexc(0xf2b957), base.Add(v3(0, r*.43, 0)), base.Add(v3(r*.36, 0, 0)), tip)
	}
}

func (c *city27Art) totem(x, y, z, h float64) {
	m := c.m
	m.SetMat(MatLog)
	c.post(v3(x, y, z), v3(x, y, z+h), .52, .38, city27Oak)
	for j := 0; j < 3; j++ {
		zz := z + h*(.28+.24*float64(j))
		c.tier(x, y, zz, .71, .64, .23*h, 6, []RGB{hexc(0xa78554), hexc(0x59878a), hexc(0x9e564b)}[j])
		c.block(x, y+.56, zz+.45, .81, .32, .31, city27Bone)
	}
	for _, d := range []float64{-1, 1} {
		m.Face(hexc(0x9e7250), v3(x, y, z+h*.8), v3(x+2.1*d, y, z+h*1.03), v3(x+1.62*d, y, z+h*.78), v3(x+.24*d, y, z+h*.64))
	}
}
func tusevoCity251(c *city27Art) {
	stone, trim := city27Stone, city27Trim
	c.m.SetMat(MatStone)

	c.floor(.02, 1.28, hexc(0x596464), hexc(0x497884), [2]float64{-28, -27}, [2]float64{-14, -43}, [2]float64{21, -47}, [2]float64{41, -34}, [2]float64{46, -5}, [2]float64{40, 19}, [2]float64{23, 29}, [2]float64{-4, 28}, [2]float64{-24, 16})
	districts := [][][2]float64{
		{{-24, -25}, {-15, -38}, {-1, -40}, {1, -26}, {-5, -22}, {-19, -20}},
		{{-20, -16}, {-4, -20}, {4, -19}, {5, -10}, {-4, -2}, {-20, -1}, {-23, -7}},
		{{5, -39}, {19, -43}, {32, -37}, {39, -28}, {32, -17}, {12, -16}, {5, -23}},
		{{10, -12}, {31, -14}, {39, -18}, {41, -7}, {36, 1}, {20, 1}, {9, -3}},
		{{-20, 3}, {-6, 3}, {2, 8}, {3, 18}, {-2, 24}, {-15, 19}, {-21, 13}},
		{{0, .5}, {8, -6}, {18, 4}, {21, 16}, {18, 26}, {6, 25}, {5, 15}, {6, 5}},
		{{22, 5}, {37, 4}, {40, 12}, {34, 19}, {23, 24}, {25, 15}},
	}
	for j, p := range districts {
		c.floor(1.30, .97, hexc(0x798782), []RGB{hexc(0xa89b82), hexc(0xb8aa8d), hexc(0xac9d88)}[j%3], p...)
	}
	for _, b := range [][3]float64{{-12, 1, 0}, {2, -23, -.45}, {7, -12, -.74}, {18, 2, -.60}, {3, 6, .68}, {23, 15, 1.45}} {
		f := WorldFrame().At(b[0], b[1], 1.43).Yaw(b[2])
		c.boxAt(f, 0, 0, .91, 2.55, 5.6, .48, trim)
		for _, d := range []float64{-1, 1} {
			c.boxAt(f, d*1.27, 0, 1.35, .24, 5.75, .50, stone)
		}
	}
	c.harbour()
	c.keep()
	c.cathedral()
	c.tideGate()

	for _, h := range [][6]float64{
		{-18, -28, .27, 6.9, 5, 4.0}, {-13, -32, .11, 5.8, 4.4, 4.6}, {-5, -35, -.20, 6.1, 4.2, 4.4},
		{-15, 5, .36, 5.8, 3.6, 3.8}, {-18, 10, .1, 5.4, 3.9, 4.5}, {-10, 5, .14, 5.1, 3.7, 3.6},
		{8, 13, -.11, 4.5, 3.4, 3.8}, {16, 17, .35, 5.1, 3.8, 4.2}, {11, 21, -.15, 4.7, 3.3, 3.6},
		{30, 8, .35, 6.7, 4, 4.8}, {25, 7, -.10, 4.8, 3.7, 3.6}, {34, 10, 1.22, 5.7, 4.1, 3.8},
		{29, -4, -.23, 5.6, 3.8, 4.3}, {35, -10, 1.35, 6.7, 3.6, 4.7}, {19, -5, .08, 5.8, 3.8, 3.5},
	} {
		col := city27Slate
		switch {
		case h[1] < -20:
			col = hexc(0x78675c)
		case h[0] < 0:
			col = hexc(0x497d80)
		case h[0] > 23:
			col = hexc(0x806b62)
		}
		c.portHouse(h[0], h[1], 2.29, h[2], h[3], h[4], h[5], col)
	}

	c.portTower(-9.1, 15.4, 2.25, 3.0, 12.4, false)
	for _, p := range [][4]float64{{14.2, 3.55, 3.08, .8}, {15.0, 3.45, 1.22, 4.3}, {19.1, 1.22, .10, 2.2}} {
		c.tier(-9.1, 15.4, p[0], p[1], p[2], p[3], 10, hexc(0x297775))
	}
	c.tier(-9.1, 15.4, 15.0, 3.52, 3.43, .37, 10, city27Gold)

	c.portHouse(-1.0, -29.2, 2.3, -.18, 6.6, 5.0, 4.4, hexc(0x677379))
	for _, p := range [][2]float64{{-3, -30.6}, {1.1, -31.3}} {
		c.tier(p[0], p[1], 2.25, 1.00, .77, 9.15, 8, hexc(0x706458))
		c.tier(p[0], p[1], 10.8, 1, .94, .66, 8, city27Iron)
	}

	for j := 0; j < 4; j++ {
		f := WorldFrame().At(8.5+float64(j%2)*4.35, 6.9+float64(j/2)*2.65, 2.29)
		c.boxAt(f, 0, 0, 0, 2.8, 1.85, .50, city27Oak)
		for _, d := range []float64{-1, 1} {
			c.post(f.P(d*1.32, 0, .45), f.P(d*1.32, 0, 2.18), .10, .08, city27Oak)
		}
		c.gable(f.At(0, 0, 2.16), 3.4, 2.35, .68, []RGB{hexc(0x4a79a4), hexc(0xb8884a)}[j%2], city27Oak)
	}
	c.m.SetMat(MatStone)
	segments := [][][2]float64{
		{{-20, 15}, {-12, 23}, {-1, 28}, {8.8, 26}},
		{{19.3, 26}, {27, 26.5}, {40, 18}, {44, 1}, {41, -28}, {30, -39}, {17, -44}},
		{{-21, -25}, {-13, -38}, {1, -42}},
	}
	for _, line := range segments {
		for i := 1; i < len(line); i++ {
			a, b := line[i-1], line[i]
			c.wall(v3(a[0], a[1], 2.1), v3(b[0], b[1], 2.1), 4.8, 1.75, false)
			if i < len(line)-1 {
				c.portTower(b[0], b[1], 2.2, 1.58, 5.8, false)
			}
		}
	}
}

func redcoastSouthGate251(c *city27Art) {
	for _, d := range []float64{-1, 1} {
		c.wall(v3(45*d, -8, 0), v3(26*d, -1, 0), 12, 6, true)
		c.gateTower(22*d, 0, 0, 8.5, 25)
		c.gateTower(42*d, -7, 0, 4.7, 13)
		c.tusk(v3(18*d, 7, 3), v3(13*d, 10, 16), v3(9*d, 10, 25), 1.65, false)
		c.tusk(v3(30*d, 1, 14), v3(33*d, 3, 23), v3(34*d, 3, 30), 1.35, true)
		c.brazier(12.8*d, 8, 0, 1.6)
	}
	c.m.SetMat(MatMetal)
	top := hexc(0x7b776a)
	c.m.Extrude(WorldFrame(), [][2]float64{{-24, 19}, {-16, 17}, {-8, 20}, {0, 19}, {8, 20}, {16, 17}, {24, 19}, {23, 25}, {13, 25}, {0, 28}, {-13, 25}, {-23, 25}}, -4.2, 4.2, .40, city27Iron, top)
	f := WorldFrame().At(0, 4.45, 24)
	c.banner(f, 5, 5.4, true)
}

func portCity30(m *Mesh, v int) {
	c := city27Art{m: NewMesh(), variant: v}
	c.m.Begin(1)
	tusevoCity251(&c)
	c.m.Transform(func(p V3) V3 { return p.Mul(.01) })
	m.Append(c.m)
}

func coastFort30(m *Mesh, v int) {
	c := city27Art{m: NewMesh(), variant: v}
	c.m.Begin(1)
	scale := .01
	if v == redcoastGate251 {
		redcoastSouthGate251(&c)
		for _, d := range []float64{-1, 1} {
			c.totem(37*d, 1, 0, 14)
			c.banner(WorldFrame().At(22*d, 8.71, 21), 4, 10, true)
			c.tusk(v3(7*d, 1, 25), v3(4*d, 1, 31), v3(8*d, 1, 36), 1.6, false)
		}
	} else {
		c.hold()
		c.longhouse(-24, 5, .4, .45, 12, 9, 9)
		c.longhouse(23, 6, .4, -.42, 14, 9, 10)
		c.coastTent(-17, -19, 0, .27, 7, 9, 2)
		c.coastTent(18, -21, 0, -.35, 7, 8, 2)
		c.totem(-13, 15, 0, 11)
		c.brazier(13, 15, 0, 1.8)

		scale = .014
		// Enclose the rear yard. Leave a break opposite the separately placed south gate.
		c.m.SetMat(MatRock)
		c.tier(0, -3, 0, 32, 30, 1.68, 14, hexc(0x946e4d))
		for _, d := range []float64{-1, 1} {
			c.gateTower(d*9, -26, 0, 4.3, 18+d*1.6)
			c.gateTower(d*19, 14, 0, 3.55, 10)
			c.banner(WorldFrame().At(9*d, -22, 14), 3, 7, true)
			c.brazier(8*d, 10, 1.45, 1.34)
			c.totem(28*d, -6, 0, 15)
		}
		for i := 0; i < 64; i++ {
			t := float64(i) * math.Pi / 32
			if math.Sin(t) > .77 {
				continue
			}
			x, y := 31*math.Cos(t), 25*math.Sin(t)-3
			h := 5.25 + 1.45*float64(i%3)
			c.m.SetMat(MatLog)
			c.tier(x, y, 0, 1.43, 1.13, h, 7, city27Oak)
			c.tier(x, y, h, 1.13, .04, 2.9, 7, city27Bone)
			for _, z := range []float64{2.5, 4.8} {
				c.tier(x, y, z, 1.42, 1.44, .49, 7, city27Iron)
				for _, a := range []float64{t - .54, t + .54} {
					p := v3(x, y, z+.244)
					d := v3(math.Cos(a), math.Sin(a), 0)
					c.post(p.Add(d.Mul(1.24)), p.Add(d.Mul(1.59)), .171, .122, city27Plate)
				}
			}
		}
	}
	c.m.Transform(func(p V3) V3 { return p.Mul(scale) })
	m.Append(c.m)
}
