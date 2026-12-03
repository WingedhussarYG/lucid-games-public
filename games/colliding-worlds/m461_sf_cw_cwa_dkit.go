package main

var (
	sofiSteelL = hexc(0x7e8c9e)
	sofiSteelD = hexc(0x4e5a6a)
	sofiSeam   = hexc(0x2e343c)
)

func sofiLamps(m *Mesh, x, y, z, s float64) {
	for _, d := range []float64{-1, 1} {
		m.SetMat(MatPaint)
		m.BevelBox(sofiFr(x, d*y, z), 0.03*s, 0.035*s, 0.028*s, 0.008*s, sofiSteelD, sofiSteelD)
		n0 := len(m.cur.F)
		m.SetMat(MatGlass)
		m.Face(sofiLamp, v3(x+0.031*s, d*y-0.026*s, z-0.02*s), v3(x+0.031*s, d*y+0.026*s, z-0.02*s), v3(x+0.031*s, d*y+0.026*s, z+0.02*s), v3(x+0.031*s, d*y-0.026*s, z+0.02*s))
		sofiGlowFrom(m, n0)
	}
}

func sofiAntenna(m *Mesh, p V3, h float64) {
	m.SetMat(MatMetal)
	m.BevelBox(sofiFr(p.X, p.Y, p.Z+0.012), 0.014, 0.014, 0.012, 0.004, sofiGun, sofiGun)
	m.Tube(p, p.Add(v3(-h*0.15, 0, h)), 0.004, 4, sofiBlack)
}

func sofiExhaust(m *Mesh, x, y, z, s float64) {
	m.SetMat(MatGrate)
	m.BevelBox(sofiFr(x, y, z), 0.06*s, 0.09*s, 0.015*s, 0.005*s, sofiBlack, hexc(0x3a3e44))
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.LatheAxis(v3(x-0.02*s, y+d*0.06*s, z+0.005*s), v3(-0.5, 0, 1).Norm(), 0.07*s, [][2]float64{{0, 0.016 * s}, {1, 0.014 * s}}, 6, sofiGun, true)
	}
}

func sofiTow(m *Mesh, x, y, z float64) {
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.Torus(v3(x, d*y, z), v3(0, 1, 0), 0.025, 0.007, 6, 4, sofiGun)
	}
}

func sofiPanelPC(m *Mesh, c *SFCtx, f Frame, w, h float64) {
	m.Face(sofiSeam, f.P(-w-0.01, 0.002, -h-0.01), f.P(w+0.01, 0.002, -h-0.01), f.P(w+0.01, 0.002, h+0.01), f.P(-w-0.01, 0.002, h+0.01))
	m.Face(c.PC, f.P(-w, 0.004, -h), f.P(w, 0.004, -h), f.P(w, 0.004, h), f.P(-w, 0.004, h))
}
