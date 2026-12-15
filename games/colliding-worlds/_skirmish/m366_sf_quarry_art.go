package main

import "math"

func sfMap27QuarryArt(m *Mesh, kind string, variant int) {
	m.ZBuf = true
	old := m.M
	defer m.SetMat(old)
	switch kind {
	case "rim_temple":
		quarry27Temple(m)
	case "industrial_ruin":
		quarry27IbrebelRuin(m, quarry27Variant(variant, 4))
	case "ruined_block":
		quarry27Stuttgart(m, quarry27Variant(variant, 6))
	case "wind_tower":
		quarry27Threshold(m)
	case "quartz_spire":
		quarry27Outcrop(m, quarry27Variant(variant, 4))
	case "quartz_cluster":
		quarry27Field(m, quarry27Variant(variant, 6))
	}
}
func quarry27Variant(v, n int) int { return (v%n + n) % n }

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

type thresholdCollar27 struct {
	z, width, depth    float64
	offset, tilt, fold float64
}

func (ring thresholdCollar27) point(angle, radius, lift float64) V3 {
	sine, cosine := math.Sincos(angle)
	turn := .48 * ring.z
	lobe := math.Cos(3 * (angle - math.Pi/6 - turn))
	crease := math.Pow(math.Max(0, math.Sin(angle-turn)), 8)
	flute := 1 + ring.fold*(lobe-1.36*crease)
	u := ring.offset + ring.width*radius*flute*cosine
	v := -.050*ring.z + ring.depth*radius*flute*sine
	sag := ring.fold * (.050*(1+lobe) + .150*crease)
	z := ring.z + radius*(ring.tilt*(.77*cosine-.32*sine)+sag) + lift
	return v3((v+u)*math.Sqrt(.5), (v-u)*math.Sqrt(.5), z)
}

const thresholdTeeth27 = 32

func (ring thresholdCollar27) angle(tooth int) float64 {
	return 2*math.Pi*float64(tooth)/thresholdTeeth27 + .60*ring.z + .041*math.Cos(49*ring.z)
}

func quarry27Threshold(m *Mesh) {
	rings := [...]thresholdCollar27{
		{.018, .415, .320, -.034, .000, .205},
		{.072, .495, .376, -.036, .001, .224},
		{.134, .524, .393, -.046, .004, .242},
		{.198, .526, .397, -.049, .007, .245},
		{.261, .503, .381, -.052, .009, .251},
		{.322, .476, .361, -.054, .014, .244},
		{.383, .442, .335, -.049, .020, .237},
		{.444, .412, .310, -.043, .022, .220},
		{.505, .381, .286, -.036, .024, .193},
		{.568, .348, .264, -.021, .029, .173},
		{.631, .323, .248, -.008, .034, .135},
		{.694, .283, .228, .001, .043, .105},
		{.757, .261, .217, .014, .052, .073},
		{.821, .249, .204, .032, .072, .047},
		{.886, .254, .207, .046, .095, .027},
		{.951, .273, .216, .060, .124, .015},
		{1.012, .298, .228, .081, .148, .010},
		{1.072, .321, .243, .106, .174, .008},
		{1.133, .339, .248, .130, .202, .000},
		{1.192, .351, .249, .154, .224, .000},
	}

	m.Begin(1)
	m.SetMat(MatFerro)
	bore, socket := hexc(0x181a28), hexc(0x293541)
	var floor []V3
	for tooth := 0; tooth < thresholdTeeth27; tooth++ {
		floor = append(floor, rings[0].point(rings[0].angle(tooth), .64, .004))
	}
	m.Face(bore, floor...)

	for i := 1; i < len(rings); i++ {
		prev, next := rings[i-1], rings[i]
		for j := 0; j < thresholdTeeth27; j++ {
			shade := .75 + .20*math.Cos(3*next.angle(j)+.8)
			m.Face(socket.Scale(shade), prev.point(prev.angle(j), .64, .004),
				prev.point(prev.angle(j+1), .64, .004),
				next.point(next.angle(j+1), .64, .004), next.point(next.angle(j), .64, .004))
		}
	}
	m.Begin(2)
	m.SetMat(MatMetal)
	for row, ring := range rings {
		thresholdBlades27(m, ring, row)
	}
}

func thresholdBlades27(m *Mesh, ring thresholdCollar27, row int) {
	plate, steel := hexc(0x36484e), hexc(0x637a82)
	edge, reverse, joint := hexc(0x9eafbf), hexc(0x202433), hexc(0x3d4e62)
	lamp := hexc(0xbadbf4)
	const interval = math.Pi * 2 / thresholdTeeth27

	for j := 0; j < thresholdTeeth27; j++ {
		a := ring.angle(j)
		inner0, inner1 := ring.point(a, .64, .025), ring.point(a+interval, .64, .025)
		innerPeak := lerp3(inner0, inner1, .68)
		innerPeak.Z += .004
		corner0, corner1 := ring.point(a-.13*interval, .963, .004), ring.point(a+.87*interval, .963, .004)
		tip := ring.point(a+.30*interval, 1.004, .014)
		down := v3(0, 0, -.018)
		bottom0, bottom1, lowTip := corner0.Add(down), corner1.Add(down), tip.Add(down)
		m.Face(plate, inner0, corner0, tip, innerPeak)
		m.Face(steel, innerPeak, tip, corner1, inner1)
		m.Face(reverse, inner1.Add(down), bottom1, lowTip, bottom0, inner0.Add(down))
		m.Face(joint, corner0, bottom0, lowTip, tip)
		m.Face(edge, tip, lowTip, bottom1, corner1)
		m.Face(reverse, inner0, innerPeak, inner1, inner1.Add(down), inner0.Add(down))

		p := lerp3(innerPeak, tip, .16)
		q := lerp3(tip, corner1, .24)
		p.Z += .001
		q.Z += .001
		m.Face(edge, p, tip.Add(v3(0, 0, .001)), q)
		if (j+row)%3 == 0 {

			a0, a1 := lerp3(corner0, tip, .20), lerp3(corner0, tip, .74)
			p0, p1 := lerp3(inner0, innerPeak, .20), lerp3(inner0, innerPeak, .74)
			up := v3(0, 0, .0015)
			m.Glow(lamp, a0.Add(up), a1.Add(up), lerp3(a1, p1, .16).Add(up), lerp3(a0, p0, .15).Add(up))
		}
	}
}
