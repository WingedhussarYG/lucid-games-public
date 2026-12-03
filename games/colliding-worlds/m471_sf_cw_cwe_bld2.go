package main

import "math"

func kabuTorii(m *Mesh, p V3, w, h float64, axis int) {
	q := func(u, z float64) V3 {
		if axis == 1 {
			return p.Add(v3(0, u, z))
		}
		return p.Add(v3(u, 0, z))
	}
	m.SetMat(MatPaint)
	for _, u := range []float64{-w * 0.8, w * 0.8} {
		kabuTube(m, q(u, 0), q(u*0.95, h), 0.045, 8, kabuPillar)
	}
	ax := v3(1, 0, 0)
	if axis == 1 {
		ax = v3(0, 1, 0)
	}
	side := v3(-ax.Y, ax.X, 0)
	kabuBox(m, Frame{q(0, h*0.78), ax, side, v3(0, 0, 1)}, w*0.9, 0.035, 0.03, kabuPillar)
	kabuSlab(m, Frame{q(0, h), side, ax, v3(0, 0, 1)}.Yaw(math.Pi/2), [][2]float64{{-w * 1.15, 0.06}, {-w, -0.02}, {w, -0.02}, {w * 1.15, 0.06}, {w * 1.1, 0.1}, {-w * 1.1, 0.1}}, 0.08, hexc(0x24242a))
	kabuBox(m, Frame{q(0, h*0.95), ax, side, v3(0, 0, 1)}, w, 0.04, 0.035, kabuPillar)
}
