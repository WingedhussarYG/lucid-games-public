package main

func xteHorn(m *Mesh, pts []V3, r0 float64, col RGB) {
	o := m.SetMat(MatFlat)
	xteTube(m, pts, 3, r0, r0*0.1, 6, 0, col)
	m.SetMat(o)
}
