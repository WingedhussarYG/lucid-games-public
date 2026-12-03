package main

import "math"

const orvanePeak = 8.385

type orvaneTier struct{ z, r float64 }

var orvaneTiers = [...]orvaneTier{
	{.23, 3.17}, {.92, 3.07}, {1.42, 2.83}, {1.52, 2.91}, {3.18, 2.38}, {3.30, 2.39},
	{5.48, 1.68}, {5.59, 1.68}, {7.10, 1.01}, {7.22, 1.02}, {8.16, .49}, {orvanePeak, .28},
}

func orvaneOctagon(rx, ry, bevel float64) [8][2]float64 {
	return [8][2]float64{{rx, -ry * bevel}, {rx, ry * bevel}, {rx * bevel, ry}, {-rx * bevel, ry},
		{-rx, ry * bevel}, {-rx, -ry * bevel}, {-rx * bevel, -ry}, {rx * bevel, -ry}}
}

func orvaneRing(f Frame, z, x, rx, ry, bevel float64) [8]V3 {
	var ring [8]V3
	for i, p := range orvaneOctagon(rx, ry, bevel) {
		ring[i] = f.P(x+p[0], p[1], z)
	}
	return ring
}

func orvaneWalls(m *Mesh, a, b [8]V3, stone, facet RGB) {
	for i := range a {
		j := (i + 1) % len(a)
		col := stone
		if i%2 == 1 {
			col = facet
		}
		m.Face(col, a[i], a[j], b[j], b[i])
	}
}

func orvaneLine(m *Mesh, points []V3, normal V3, width float64, col RGB, glow bool) {
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		side := normal.Cross(b.Sub(a)).Norm().Mul(width / 2)
		if glow {
			m.Glow(col, a.Sub(side), b.Sub(side), b.Add(side), a.Add(side))
		} else {
			m.Face(col, a.Sub(side), b.Sub(side), b.Add(side), a.Add(side))
		}
	}
}

func orvaneCoreRadius(z float64) float64 {
	for i := 1; i < len(orvaneTiers); i++ {
		a, b := orvaneTiers[i-1], orvaneTiers[i]
		if z <= b.z {
			return a.r + (b.r-a.r)*(z-a.z)/(b.z-a.z)
		}
	}
	return orvaneTiers[len(orvaneTiers)-1].r
}

func orvaneTemple(m *Mesh, o megaObj) {
	w := WorldFrame()
	dark, rock, facet := hexc(0x17212a), hexc(0x303b44), hexc(0x43505a)
	lip, shade, current := hexc(0x54616a), hexc(0x0b131a), hexc(0x21b9b4)
	m.Begin(1)
	m.SetMat(MatCeramic)
	floor := orvaneOctagon(4.05, 4.05, .61)
	m.ExtrudeZ(w, floor[:], 0, .24, .06, dark, facet)
	floor = orvaneOctagon(3.89, 3.89, .61)
	m.ExtrudeZ(w, floor[:], .23, .33, .03, dark, rock)
	m.Begin(2)
	for i := 1; i < len(orvaneTiers); i++ {
		a, b := orvaneTiers[i-1], orvaneTiers[i]
		front, bevel := rock, facet
		if b.z-a.z < .15 {
			front, bevel = lip, rock
		}
		lower, upper := orvaneRing(w, a.z, 0, a.r, a.r, .68), orvaneRing(w, b.z, 0, b.r, b.r, .68)
		orvaneWalls(m, lower, upper, front, bevel)
		if i == len(orvaneTiers)-1 {
			m.Face(facet, upper[:]...)
		}
	}
	for i := 0; i < 4; i++ {
		f := w.Yaw(float64(i) * math.Pi / 2)

		panel := func(u, z, out float64) V3 {
			r := orvaneCoreRadius(z)
			return f.P(r+out, u*r*.68, z)
		}
		for _, s := range []float64{-1, 1} {
			for _, course := range [][2]float64{{1.65, 3.12}, {3.4, 5.43}, {5.70, 7.08}, {7.31, 8.10}} {
				lo, hi := course[0], course[1]
				mid := lo + (hi-lo)*.68
				a := panel(s*.91, hi, .025)
				b := panel(s*.18, mid, .03)
				c := panel(s*.28, lo, .04)
				d := panel(s*.90, lo+.22*(hi-lo), .025)
				m.Face(shade, a, b, c, d)
				a, b = panel(s*.81, hi-.09, .059), panel(s*.28, mid-.015, .072)
				c, d = panel(s*.35, lo+.14, .056), panel(s*.80, lo+.31*(hi-lo), .053)
				m.Face(facet, a, b, d)
				m.Face(rock, b, c, d)
				orvaneLine(m, []V3{a, b, c}, f.X, .038, lip, false)
			}
			path := []V3{panel(s*.95, 5.22, .065), panel(s*.95, 4.63, .065), panel(s*.73, 4.44, .065), panel(s*.73, 3.80, .065)}
			orvaneLine(m, path, f.X, .060, current, true)
		}

		lo, hi := panel(0, 2.46, .13), panel(0, 4.20, .13)
		left, right, ridge := panel(-.27, 3.39, .14), panel(.27, 3.39, .14), panel(0, 3.39, .35)
		m.Face(dark, left, lo, ridge)
		m.Face(rock, ridge, lo, right)
		m.Face(lip, left, ridge, hi)
		m.Face(facet, ridge, right, hi)
		orvanePorch(m, f)
		orvaneSagepe(m, w.Yaw((float64(i)+.5)*math.Pi/2).At(4.00, 0, 0))
	}
	scale := float64(o.H) / 16
	m.Transform(func(q V3) V3 { return q.Mul(scale) })
}

func orvanePorch(m *Mesh, f Frame) {
	stone, bevel, dark := hexc(0x35424b), hexc(0x53616b), hexc(0x152029)
	water, seam := hexc(0x1c7377), hexc(0x2eb7af)
	m.SetMat(MatCeramic)

	apron := [][2]float64{{2.70, -1.26}, {3.61, -1.48}, {4.82, -.82}, {4.82, .82}, {3.61, 1.48}, {2.7, 1.26}}
	m.ExtrudeZ(f, apron, .04, .19, .04, dark, stone)
	plan := [][2]float64{{3.22, -.63}, {3.88, -.70}, {4.64, -.37}, {4.64, .37}, {3.88, .70}, {3.22, .63}}
	m.ExtrudeZ(f, plan, .18, .27, .025, dark, bevel)
	canal := [][2]float64{{3.26, -.45}, {3.87, -.51}, {4.54, -.29}, {4.54, .29}, {3.87, .51}, {3.26, .45}}
	var pool []V3
	for _, p := range canal {
		pool = append(pool, f.P(p[0], p[1], .347))
	}
	m.Glow(water, pool...)
	for _, s := range []float64{-1, 1} {
		path := []V3{f.P(3.36, s*.29, .35), f.P(3.81, s*.36, .35), f.P(4.38, s*.19, .35)}
		orvaneLine(m, path, f.Z, .042, seam, true)
		for i := 0; i < 3; i++ {
			x := 3.33 + .24*float64(i)
			orvaneLine(m, []V3{f.P(x, s*1.29, .345), f.P(x+.26, s*.97, .345), f.P(x+.17, s*.81, .345)}, f.Z, .055, bevel, false)
		}
	}

	gate := Frame{f.P(3.34, 0, 0), f.Y, f.X.Mul(-1), f.Z}
	for _, s := range []float64{-1, 1} {
		prof := [][2]float64{{s * 1.50, .32}, {s * 1.06, .30}, {s * .71, .72}, {0, 2.02}, {0, 2.76}, {s * .28, 2.73}, {s * 1.13, 1.41}}
		m.Extrude(gate, prof, -.18, .54, .075, dark, stone)
		orvaneLine(m, []V3{gate.P(s*1.23, -.19, .51), gate.P(s*.91, -.19, 1.08), gate.P(s*.25, -.19, 2.28)}, f.X, .075, bevel, false)
		orvaneLine(m, []V3{gate.P(s*.89, -.184, .66), gate.P(s*.12, -.184, 2.05)}, f.X, .045, seam, true)
	}
	a, b, tip := f.P(3.13, -.85, .34), f.P(3.13, .85, .34), f.P(3.13, 0, 2.12)
	m.Face(hexc(0x0b191e), a, b, tip)
	for i := -2; i <= 2; i++ {
		y := float64(i) * .19
		h := 1.73 - math.Abs(y)*1.56
		m.Glow(ternRGB(i%2 == 0, water, seam), f.P(3.145, y-.035, .35), f.P(3.15, y+.035, .35), f.P(3.15, y*.62+.025, h), f.P(3.145, y*.62-.025, h+.15))
	}
}

func orvaneSagepe(m *Mesh, f Frame) {
	stone, rim, dark := hexc(0x36454e), hexc(0x596971), hexc(0x1b2831)
	glow := hexc(0x26cbc2)
	m.SetMat(MatCeramic)
	base := orvaneOctagon(.66, .61, .62)
	m.ExtrudeZ(f, base[:], .25, .60, .07, dark, stone)
	foot := orvaneRing(f, .58, 0, .42, .39, .65)
	shoe := orvaneRing(f, 1.16, -.04, .21, .23, .60)
	orvaneWalls(m, foot, shoe, dark, stone)
	m.Face(rim, shoe[:]...)

	levels := [][4]float64{{1.44, 0, .16, .19}, {2.02, 0, .40, .52}, {2.18, .025, .47, .61}, {3.91, -.105, .47, .61}, {4.08, -.13, .43, .56}, {5.49, -.39, .43, .54}, {5.84, -.52, .30, .43}}
	point := func(u, z, out float64) V3 {
		for i := 1; i < len(levels); i++ {
			a, b := levels[i-1], levels[i]
			if z <= b[0] {
				t := (z - a[0]) / (b[0] - a[0])
				return f.P(a[1]+a[2]+t*(b[1]+b[2]-a[1]-a[2])+out, u*(a[3]+t*(b[3]-a[3]))*.7, z)
			}
		}
		return f.P(-.22+out, u*.30, z)
	}
	for i := 1; i < len(levels); i++ {
		a, b := levels[i-1], levels[i]
		lo, hi := orvaneRing(f, a[0], a[1], a[2], a[3], .70), orvaneRing(f, b[0], b[1], b[2], b[3], .70)
		col := stone
		if i == 2 || i == 4 {
			col = dark
		}
		orvaneWalls(m, lo, hi, col, rim)
		if i == len(levels)-1 {
			m.Face(rim, hi[:]...)
		}
	}
	for _, s := range []float64{-1, 1} {
		path := []V3{point(s*.94, 5.44, .018), point(s*.94, 4.62, .018), point(s*.67, 4.52, .018), point(s*.67, 4.02, .018), point(s*.86, 3.80, .018), point(s*.86, 2.36, .018), point(s*.32, 2.16, .018), point(s*.32, 1.87, .018)}
		orvaneLine(m, path, f.X, .10, dark, false)
		for i := range path {
			path[i] = path[i].Add(f.X.Mul(.012))
		}
		orvaneLine(m, path, f.X, .048, glow, true)
	}

	for _, z := range []float64{2.47, 3.87, 5.30} {
		orvaneLine(m, []V3{point(-.96, z+.12, .026), point(-.52, z-.08, .026), point(.52, z-.08, .026), point(.96, z+.12, .026)}, f.X, .071, rim, false)
	}
}
