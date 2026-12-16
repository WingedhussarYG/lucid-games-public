package main

import "math"

// Retain the public triple-ridge temple and its fan of steps.
func quarry27Tier(m *Mesh, f Frame, z0, z1, rx0, ry0, rx1, ry1, chamfer float64, side, top RGB) {
	ring := func(rx, ry, z float64) []V3 {
		pts := orvaneOctagon(rx, ry, chamfer)
		out := make([]V3, len(pts))
		for i, p := range pts {
			out[i] = f.P(p[0], p[1], z)
		}
		return out
	}
	lower, upper := ring(rx0, ry0, z0), ring(rx1, ry1, z1)
	m.Face(side.Scale(.76), lower...)
	for i := range lower {
		j := (i + 1) % len(lower)
		col := side
		if i%2 != 0 {
			col = col.Scale(.92)
		}
		m.Face(col, lower[i], lower[j], upper[j], upper[i])
	}
	m.Face(top, upper...)
}
func quarry27Box(m *Mesh, f Frame, l, w, h float64, c RGB) {
	m.BevelBox(f, l*.5, w*.5, h*.5, math.Min(math.Min(l, w), h)*.12, c, c.Scale(1.07))
}
func quarry27Beam(m *Mesh, start, end V3, width, height float64, c RGB) {
	d := end.Sub(start)
	if d.Len() < 1e-7 {
		return
	}
	f := FrameAlong(lerp3(start, end, .5), end, v3(0, 0, 1))
	quarry27Box(m, f, d.Len(), width, height, c)
}

func quarry27Ribbon(m *Mesh, path []V3, side V3, width float64, color RGB, glow bool) {
	for i := 1; i < len(path); i++ {
		d := side.Mul(width * .5)
		q := [4]V3{path[i-1].Sub(d), path[i-1].Add(d), path[i].Add(d), path[i].Sub(d)}
		if glow {
			m.Glow(color, q[:]...)
		} else {
			m.Face(color, q[:]...)
		}
	}
}
func quarry27Temple(m *Mesh) {
	f := WorldFrame()
	basalt, metal, dark := hexc(0x41494b), hexc(0x666d6b), hexc(0x20272a)
	clad, scarlet, ember := hexc(0x643337), hexc(0xa63a3d), hexc(0xee6550)
	m.Begin(1)
	m.SetMat(MatFerro)
	quarry27Tier(m, f, 0, .047, .495, .463, .469, .435, .72, hexc(0x454443), hexc(0x635f59))
	quarry27Tier(m, f.At(-.033, 0, 0), .044, .114, .410, .404, .369, .373, .79, basalt, hexc(0x555954))

	m.Begin(2)
	m.SetMat(MatPanel)
	quarry27Tier(m, f.At(-.068, 0, 0), .109, .192, .286, .282, .246, .239, .62, dark, metal)
	quarry27Tier(m, f.At(-.092, 0, 0), .187, .302, .197, .172, .157, .124, .64, basalt, metal)
	for _, sgn := range []float64{-1, 1} {
		flank := f.At(-.018, sgn*.224, .125)
		quarry27Tier(m, flank, 0, .095, .257, .086, .218, .074, .68, clad, hexc(0x855054))
		for j := 0; j < 4; j++ {
			x := -.197 + float64(j)*.106
			quarry27Box(m, f.At(x, sgn*.237, .225), .064, .113, .020, metal)
		}
		p := [][2]float64{{-.26, .169}, {-.217, .263}, {-.131, .334}, {-.064, .586}, {.007, .419}, {.104, .340}, {.190, .213}, {.168, .179}}
		m.Extrude(f, p, sgn*.139-.039, sgn*.139+.039, .007, clad, basalt)
		quarry27Ribbon(m, []V3{f.P(.171, sgn*.139, .228), f.P(.091, sgn*.139, .347), f.P(-.008, sgn*.139, .426), f.P(-.064, sgn*.139, .587)}, f.Y, .018, scarlet, false)

		m.Extrude(f, [][2]float64{{-.287, .165}, {-.247, .254}, {-.137, .282}, {-.055, .345}, {.076, .285}, {.167, .203}, {.165, .170}}, sgn*.205-.029, sgn*.205+.029, .005, dark, metal)
		for j := 0; j < 4; j++ {
			x := -.19 + float64(j)*.076
			h := .239 + .042*math.Sin((float64(j)+.4)*.82)
			quarry27Beam(m, f.P(x, sgn*.179, h+.036), f.P(x+.042, sgn*.289, .177), .018, .018, basalt)
		}

		m.Extrude(f, [][2]float64{{.113, .113}, {.147, .290}, {.209, .278}, {.275, .169}, {.321, .123}, {.294, .107}}, sgn*.109-.036, sgn*.109+.036, .004, basalt, metal)
	}
	m.Extrude(f, [][2]float64{{-.214, .234}, {-.188, .377}, {-.098, .479}, {-.049, .668}, {.012, .497}, {.096, .407}, {.171, .274}, {.137, .229}}, -.047, .047, .008, dark, metal)
	quarry27Ribbon(m, []V3{f.P(.150, 0, .302), f.P(.083, 0, .424), f.P(.013, 0, .495), f.P(-.049, 0, .671)}, f.Y, .021, clad, false)
	m.SetMat(MatMetal)

	quarry27Box(m, f.At(.227, 0, .177), .058, .176, .111, dark)
	for j := 0; j < 7; j++ {
		x := .249 + .032*float64(j)
		zt := .151 - .015*float64(j)
		quarry27Box(m, f.At(x, 0, zt*.5+.021), .037, .190+.005*float64(j), zt, basalt)
	}
	m.Glow(ember, f.P(.258, -.004, .135), f.P(.258, .004, .135), f.P(.258, .004, .218), f.P(.258, -.004, .218))

	for _, q := range [][3]float64{{-.334, -.305, .39}, {-.334, .305, .39}, {.171, -.327, .302}, {.171, .327, .302}, {-.333, -.085, .42}, {-.333, .085, .42}} {
		t := f.At(q[0], q[1], .101)
		h := q[2] - .101
		quarry27Tier(m, t, 0, h*.40, .057, .052, .049, .043, .64, basalt, metal)
		quarry27Tier(m, t, h*.39, h*.80, .050, .044, .029, .034, .66, clad, scarlet)
		quarry27Tier(m, t, h*.78, h, .034, .036, .012, .013, .66, dark, basalt)
	}

	for _, s := range []float64{-1, 1} {
		quarry27Box(m, f.At(-.062, s*.367, .121), .49, .045, .041, basalt)
		for _, x := range []float64{-.231, -.088, .055} {
			quarry27Box(m, f.At(x, s*.379, .137), .096, .014, .015, scarlet)
		}
	}

	for _, s := range []float64{-1, 1} {
		quarry27Beam(m, f.P(.240, s*.073, .239), f.P(.198, 0, .318), .014, .012, scarlet)
	}
}
