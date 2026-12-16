package main

import "math"

// A ring of towers on a stepped quay. The new marker is the island, not the lake.
// The curtain and lantern span about .115 and .14 of the map respectively.
func lakeFort30(m *Mesh) {
	a := publicPainter(m, megaObj{})
	a.stone, a.trim, a.slate, a.glass = hexc(0x566775), hexc(0xb6bab0), hexc(0x244261), hexc(0xfac578)
	bronze, shadow := hexc(0xb88a51), hexc(0x212934)
	m.Begin(1)
	m.SetMat(MatRock)
	m.Lathe(0, 0, 0, .192, [][2]float64{{0, .627}, {.26, .604}, {.34, .572}, {.68, .554}, {.89, .51}, {1, .49}}, 24, hexc(0x46535c), true)
	m.SetMat(MatCut)
	m.Cylinder(0, 0, .161, .035, .518, 24, a.trim)
	m.Cylinder(0, 0, .193, .018, .505, 24, a.stone)
	tower := func(x, y, z, h, r float64, floors int, roof bool) {
		capZ := z + h
		m.SetMat(MatCut)
		m.Cylinder(x, y, z, h, r*.967, 12, a.stone)
		a.turret(x, y, z, h, r, floors, 12)
		m.SetMat(MatStone)
		m.Frustum(x, y, capZ-.036, .04, r, r*1.23, 12, a.trim)
		m.Cylinder(x, y, capZ, .032, r*1.22, 12, a.stone)
		if roof {
			m.SetMat(MatSlate)
			for j := 0; j < 4; j++ {
				k := float64(j)
				m.Frustum(x, y, capZ+.03+.49*r*k, .52*r, r*(1.35-.31*k), r*(.92-.30*k), 12, a.slate.Scale(1+.09*k))
			}
			m.SetMat(MatMetal)
			m.Frustum(x, y, capZ+1.93*r, .81*r, r*.125, .001, 8, bronze)
		} else {
			for j := 0; j < 10; j++ {
				t := float64(j) * math.Pi / 5
				f := WorldFrame().At(x, y, capZ+.055).Yaw(t).At(r, 0, 0)
				m.BevelBox(f, .019, r*.175, .025, .003, a.stone, a.trim)
			}
		}
	}
	// Eight short curtains, each with its own staggered stone courses and walk.
	const radius = .409
	for j := 0; j < 8; j++ {
		t := math.Pi / 4 * float64(j)
		f := WorldFrame().Yaw(t).At(radius, 0, 0)
		gate := j == 1
		m.SetMat(MatCut)
		for k := 0; k < 6; k++ {
			n := 5 + k%2
			for i := 0; i < n; i++ {
				y := .34 * ((float64(i)+.5)/float64(n) - .5)
				if gate && k < 4 && math.Abs(y) < .077 {
					continue
				}
				m.BevelBox(f.At(0, y, .231+.045*float64(k)), .038, .169/float64(n), .0225, .002, a.stone.Scale(.92+.055*float64((j+k+i)%4)), a.trim)
			}
		}
		m.BevelBox(f.At(0, 0, .477), .053, .17, .016, .004, a.stone, a.trim)
		for i := -2; i <= 2; i++ {
			m.BevelBox(f.At(.028, float64(i)*.046, .518), .021, .013, .026, .003, a.stone, a.trim)
		}
		t += math.Pi / 8
		x, y := .438*math.Cos(t), .438*math.Sin(t)
		tower(x, y, .14, .448+.084*float64(j%2), .089, 4, j%2 == 1)
		if j%2 == 0 {
			a.pennant(x, y, .611, .162, hexc(0x287a82))
		}
	}
	m.SetMat(MatPlank)
	f := WorldFrame().Yaw(math.Pi / 4)
	m.BevelBox(f.At(.411, 0, .296), .013, .068, .091, .004, shadow, shadow)
	for i := -3; i <= 3; i++ {
		m.BevelBox(f.At(.427, .017*float64(i), .294), .004, .007, .091, .001, a.wood, bronze)
	}
	m.SetMat(MatStone)
	for j := 0; j < 11; j++ {
		t := float64(j)
		m.BevelBox(f.At(.455+.017*t, 0, .105-.0073*t), .012, .085, .106-.0073*t, .002, a.stone, a.trim)
		p, q := math.Pi*t/11, math.Pi*(t+1)/11
		arc := func(a, r float64) V3 { return f.P(.459, r*math.Cos(a), .323+r*math.Sin(a)) }
		m.Face(a.trim, arc(p, .068), arc(p, .09), arc(q, .09), arc(q, .068))
	}
	m.Begin(2)
	tower(-.042, -.042, .21, .815, .18, 6, false)
	for j := 0; j < 4; j++ {
		t := float64(j) * math.Pi / 2
		tower(-.042+.231*math.Cos(t), -.042+.231*math.Sin(t), .215, .554+.081*float64(j%2), .083, 4, true)
	}
	tower(-.042, -.042, 1.046, .217, .097, 2, true)
}
