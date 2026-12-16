package main

import "math"

// Wind Hollow. Three interleaved buttresses carry a broken, tilted lens.
// The lens is built in a local vertical plane, so the aperture stays open in isometric view.
func windGate30(m *Mesh) {
	ink, alloy, edge := hexc(0x222440), hexc(0x4b507e), hexc(0x9e9bd0)
	pulse, amber := hexc(0x58f3ed), hexc(0xffb563)
	m.Begin(1)
	m.SetMat(MatFerro)
	m.Lathe(0, 0, 0, .146, [][2]float64{{0, .416}, {.19, .45}, {.34, .39}, {.37, .349}, {.54, .342}, {.84, .287}, {1, .26}}, 18, ink, true)
	// The three roots split into a rising helix and an outward-pointing spur.
	for j := 0; j < 3; j++ {
		foot := float64(j)*2*math.Pi/3 - .29
		at := func(t, r, b, z float64) V3 { return rotZ(v3(r, b, z), foot+t) }
		for k := 0; k < 7; k++ {
			t := float64(k)*.161 - .49
			p := at(t, .399, 0, .089)
			f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(foot + t)
			m.SetMat(MatPanel)
			m.BevelBox(f, .078, .024, .053, .009, alloy, edge)
			m.Glow(pulse, f.P(-.049, -.006, .054), f.P(.055, -.006, .054), f.P(.055, .006, .054), f.P(-.049, .006, .054))
		}
		var last [6]V3
		for k := 0; k <= 24; k++ {
			u := float64(k) / 24
			angle := 1.66 * u
			r := .356 - .252*math.Sin(u*2.73)
			w := .088 - .057*u
			z := .018 + .765*u
			var row [6]V3
			for i := range row {
				a := float64(i) * math.Pi / 3
				row[i] = at(angle, r+w*math.Cos(a), w*1.21*math.Sin(a), z)
			}
			if k > 0 {
				m.SetMat(MatPanel)
				for i := range row {
					ii := (i + 1) % 6
					c := []RGB{alloy, edge, ink, ink, alloy, edge}[i]
					if k%4 == 0 {
						c = ink
					}
					m.Face(c, last[i], last[ii], row[ii], row[i])
				}
				a, b := lerp3(last[0], last[1], .24), lerp3(row[0], row[1], .24)
				m.Glow(pulse, last[0], a, b, row[0])
			}
			last = row
		}
		m.Face(edge, last[:]...)
		for k := 0; k < 4; k++ {
			t := float64(k) * .19
			a, b, c := at(t, .367, 0, .1), at(t+.18, .412-.034*float64(k), 0, .246+t*.4), at(t+.33, .475-.016*float64(k), 0, .39+.69*t)
			iceBlade251(m, a, b, c, .058, alloy)
			m.Rod(b, c, .008, .001, 6, pulse)
		}
	}
	m.Begin(2)
	m.SetMat(MatCrystal)
	m.Lathe(0, 0, .097, .861, [][2]float64{{0, .142}, {.19, .104}, {.54, .056}, {.69, .072}, {.84, .171}, {1, .004}}, 9, pulse, true)
	for j := 0; j < 12; j++ {
		z := .187 + .05*float64(j)
		r := .207 - .095*math.Sin(float64(j)*math.Pi/12)
		m.SetMat(MatMetal)
		m.Frustum(0, 0, z, .031, r*.83, r, 9, alloy)
		m.Frustum(0, 0, z+.031, .005, r, r*.98, 9, edge)
		for k := 0; k < 9; k++ {
			f := WorldFrame().At(0, 0, z).Yaw((float64(k) + .5) * 2 * math.Pi / 9)
			m.BevelBox(f.At(r*.88, 0, .016), .021, .013, .014, .003, ink, edge)
			m.Glow(pulse, f.P(r*.88+.022, -.005, .007), f.P(r*.88+.022, .005, .007), f.P(r*.88+.022, .005, .024), f.P(r*.88+.022, -.005, .024))
		}
	}
	// A fluted saddle joins the trunk to the lower rim of the aperture.
	m.SetMat(MatFerro)
	m.Lathe(0, 0, .668, .22, [][2]float64{{0, .157}, {.12, .222}, {.29, .239}, {.46, .205}, {.85, .121}, {1, .098}}, 15, ink, true)
	for i := 0; i < 15; i++ {
		f := WorldFrame().Yaw(2 * math.Pi * float64(i) / 15)
		iceBlade251(m, f.P(.169, 0, .667), f.P(.25, 0, .752), f.P(.134, 0, .918), .026, edge)
	}
	center := v3(0, 0, 1.254)
	for ring := 0; ring < 2; ring++ {
		r := float64(ring)
		angle := -math.Pi/4 - .22 + .59*r
		u := rotZ(v3(1, 0, 0), angle)
		tilt := .29 - .6*r
		v := rotZ(v3(0, math.Sin(tilt), math.Cos(tilt)), angle)
		n := v.Cross(u)
		rim := func(a, d, h float64) V3 {
			return center.Add(u.Mul((.49 - .118*r + d) * math.Cos(a))).Add(v.Mul((.578 - .132*r + d) * math.Sin(a))).Add(n.Mul(h))
		}
		const segments = 72
		for j := 0; j < segments; j++ {
			if (j+7*ring)%24 < 3 {
				continue
			}
			a := 2 * math.Pi * float64(j) / segments
			b := a + 2*math.Pi/segments - .002
			w := .027 - .008*r
			if j%6 == 0 {
				w *= 1.54
			}
			profile := [][2]float64{{-w, -.033}, {w, -.033}, {w * 1.32, .012}, {w * .62, .044}, {-w * .13, .049}, {-w * .38, .049}, {-w, .023}}
			left, right := make([]V3, len(profile)), make([]V3, len(profile))
			m.SetMat(MatMetal)
			for i, p := range profile {
				left[i] = rim(a, p[0], p[1])
				right[i] = rim(b, p[0], p[1])
			}
			for i := range profile {
				k := (i + 1) % len(profile)
				if i == 4 {
					m.Glow([]RGB{pulse, amber}[ring], left[i], right[i], right[k], left[k])
				} else {
					m.Face([]RGB{ink, alloy, edge, ink, ink, alloy, edge}[i], left[i], right[i], right[k], left[k])
				}
			}
			m.Face(edge, left...)
			m.Face(ink, right...)
			// Each voussoir carries a raised three-stroke inscription and a plated lip.
			mid := (a + b) / 2
			for glyph := 0; glyph < 3; glyph++ {
				at := mid + float64(glyph-1)*.017
				d := (.47 + .14*float64((j+glyph*glyph)%3)) * w
				m.Glow([]RGB{amber, pulse}[ring], rim(at-.006, .11*w, .05), rim(at+.006, .11*w, .05), rim(at+.003, d, .05), rim(at-.007, d, .05))
			}
			m.Rod(rim(a, w*.79, .041), rim(b, w*.79, .041), .0037, .0037, 5, edge)
			m.Rod(rim(a, -w*.99, .024), rim(b, -w*.99, .024), .003, .003, 5, ink)
			if j%6 == 0 {
				mid := (a + b) / 2
				iceBlade251(m, rim(mid, w, 0), rim(mid+.031, .072, 0), rim(mid+.149, .087, 0), .017, edge)
			}
		}
	}
	// Suspended prismatic core, with six independent facets of light.
	m.SetMat(MatCrystal)
	for i := 0; i < 6; i++ {
		f := WorldFrame().At(0, 0, center.Z).Yaw(float64(i) * math.Pi / 3)
		a, b := f.P(.138, -.078, 0), f.P(.138, .078, 0)
		top, low := f.P(0, 0, .286), f.P(0, 0, -.244)
		// A cut triangular lattice, with alternating deep and emissive facets.
		node := func(row, col int) V3 {
			t := float64(row) / 7
			p := lerp3(a, b, float64(col)/7)
			return lerp3(p, top, t).Add(f.P(.016*math.Sin(t*math.Pi), 0, 0).Sub(f.O))
		}
		for row := 0; row < 7; row++ {
			for col := 0; col < 7; col++ {
				u, v, r, s := node(row, col), node(row, col+1), node(row+1, col), node(row+1, col+1)
				k := float64((row + col*2 + i) % 4)
				m.Glow(pulse.Scale(.48+.116*k), u, v, r)
				if row != 6 {
					m.Glow(hexc(0x36bde7).Scale(1.03-.08*k), s, r, v)
				}
			}
		}
		m.Face(hexc(0x277aa8), b, a, low)
		m.Rod(a, top, .006, .002, 5, edge)
		m.Rod(a, low, .006, .002, 5, edge)
		for k := 0; k < 3; k++ {
			z := -.037 + float64(k)*.036
			m.Rod(f.P(.147, -.084, z), f.P(.147, .084, z), .005, .005, 6, []RGB{edge, ink, edge}[k])
		}
		p := f.P(.222, 0, 0)
		m.Frustum(p.X, p.Y, p.Z-.081, .081, .002, .023, 5, alloy)
		m.Frustum(p.X, p.Y, p.Z, .116, .023, .001, 5, amber)
	}
}
