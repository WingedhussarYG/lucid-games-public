package main

import "math"

// Fit surface detail to the existing mesh. Nothing here creates a map object,
// draws a new offset for one, or changes the terrain grid.
func refineHighland(m *Mesh, p *Planet, o megaObj) {
	switch p.Key {
	case "p_foburor", "e_ice", "p_pebivo":
		switch o.K {
		case mkMount:
			highlandLedges(m, o, p.Biome == bSnow)
		case mkOrvane:
			// Add inset lights following the taper of the original upper terraces.
			scale := float64(o.H) / 16
			m.SetMat(MatCeramic)
			for i := 0; i < 4; i++ {
				f := WorldFrame().Yaw(float64(i) * math.Pi / 2)
				for _, z := range []float64{5.76, 6.94, 7.39} {
					r := orvaneCoreRadius(z)
					for j := -2; j <= 2; j++ {
						y := float64(j) * r * .224
						at := func(dx, dy, dz float64) V3 { return f.P(orvaneCoreRadius(z+dz)+dx, y+dy, z+dz).Mul(scale) }
						m.Face(hexc(0x17202b), at(.048, -.11, 0), at(.048, .11, 0), at(.048, .11, .113), at(.048, -.11, .113))
						m.Glow(hexc(0x49cec4), at(.061, -.085, .028), at(.061, .085, .028), at(.061, .085, .076), at(.061, -.085, .076))
						m.Rod(at(.062, -.12, .121), at(.062, .12, .121), .017*scale, .017*scale, 5, hexc(0x728187))
					}
				}
			}
		}
	case "e_senike":
		if o.K != mkTemple {
			return
		}
		// Recessed stone courses frame the original stairs and luminous frieze.
		s := float64(o.FP) / 8
		n := 5
		if o.Big {
			n = 7
		}
		m.SetMat(MatCut)
		for j := 0; j < 4; j++ {
			f := WorldFrame().Yaw(float64(j) * math.Pi / 2)
			for i := 0; i < n; i++ {
				w := float64(o.FP) * .485 * (1 - .70*float64(i)/float64(n-1))
				count := max(3, int(3*w/s))
				pitch := w / float64(count)
				for k := -count; k < count; k++ {
					y := (float64(k) + .5) * pitch
					if math.Abs(y) < .97*s {
						continue
					}
					tint := hexc(0x524660).Scale(.85 + .2*xteH(223+i, k+21))
					z := (.62*float64(i) + .15) * s
					reliefBlock(m, f.At(w+.006*s, y, z), .029*s, .46*pitch, .097*s, tint, tint.Scale(1.12))
				}
			}
		}
	}
}

// Small broken ledges originate at barycentric points of the actual rock face.
// The summit, boundary ring and all walkable cells stay as they were.
func highlandLedges(m *Mesh, o megaObj, snow bool) {
	size := float64(o.FP)
	_, hi := meshBounds(m)
	original := m.Parts
	m.Begin(1)
	m.SetMat(MatRock)
	seed := 1009*int(o.H) + 71*int(o.V) + 17*int(o.FP)
	for _, part := range original {
		for i, f := range part.F {
			if len(f.P) != 3 || f.M != MatRock || xteH(seed, i) > .18 {
				continue
			}
			c := centroid(f.P)
			if c.Z < hi.Z*.13 || c.Z > .84*hi.Z || math.Hypot(c.X, c.Y) > .42*size {
				continue
			}
			n := faceNormal(f.P)
			if n.Z < .17 {
				continue
			}
			u := n.Cross(v3(0, 0, 1)).Norm()
			if u.Len() < .9 {
				continue
			}
			down := n.Cross(u)
			r := size * (.008 + .021*xteH(seed, i+674))
			c = c.Sub(n.Mul(r * .19))
			a, b := c.Sub(u.Mul(r)), c.Add(u.Mul(r))
			l := c.Add(down.Mul(r * .88))
			h := c.Sub(down.Mul(r * .66))
			top := c.Add(n.Mul(r * .85))
			col := f.C
			m.Face(col.Scale(.64), a, l, top)
			m.Face(col.Scale(.84), l, b, top)
			if snow && c.Z > hi.Z*.27 {
				col = hexc(0xe7f2f7)
			}
			m.Face(col.Scale(1.06), b, h, top)
			m.Face(col.Scale(.96), h, a, top)
		}
	}
}

func canyonFacade(m *Mesh, w, h float64, v int, body, lit RGB) {
	// Size changes with the existing facade. Brace each tower where it already
	// stands, including the two overlapping blocks of the stepped variant.
	m.SetMat(MatMetal)
	trim, shadow := body.Scale(1.31), body.Scale(.59)
	if v == 2 {
		for i := 0; i < 12; i++ {
			d := radialXY(float64(i) * math.Pi / 6)
			p := d.Mul(.951 * w)
			m.Rod(p.Add(v3(0, 0, .051)), p.Add(v3(0, 0, h)), .019, .018, 5, trim)
		}
		for z := .37; z < h-.07; z += .68 {
			m.Lathe(0, 0, z, .029, [][2]float64{{0, .972 * w}, {1, .972 * w}}, 12, shadow, false)
		}
		return
	}
	wall := func(f Frame, length, ht float64) {
		n := max(2, int(length/.35))
		pitch := length / float64(n)
		for i := 0; i <= n; i++ {
			y := -length*.5 + float64(i)*pitch
			reliefBlock(m, f.At(.013, y, ht*.5), .02, .016, ht*.494, shadow, trim)
		}
		for z := .41; z < ht-.06; z += .6 {
			reliefBlock(m, f.At(.027, 0, z), .017, length*.5, .015, trim, trim.Scale(1.18))
		}
		reliefBlock(m, f.At(.018, 0, ht-.039), .026, length*.5, .031, shadow, trim)
		reliefBlock(m, f.At(.024, 0, .147), .023, math.Min(.174, length*.27), .145, body.Scale(.46), shadow)
		reliefBlock(m, f.At(.056, 0, .3), .068, math.Min(.209, length*.31), .018, trim, lit)
	}
	W := WorldFrame()
	if v == 1 {
		wall(W.At(w, -.35*w, 0), 1.3*w, h*.7)
		wall(W.At(.7*w, .65*w, 0), .7*w, h)
		wall(W.At(.05*w, w, 0).Yaw(math.Pi/2), 1.3*w, h)
	} else {
		wall(W.At(w, 0, 0), 2*w, h)
		wall(W.At(0, w, 0).Yaw(math.Pi/2), 2*w, h)
	}
}
func reliefBlock(m *Mesh, f Frame, x, y, z float64, col, top RGB) {
	// Axis aligned, possibly rotated by a quarter turn and offset in the facade.
	a, b := f.P(-x, -y, -z), f.P(x, y, z)
	m.Box(math.Min(a.X, b.X), math.Min(a.Y, b.Y), a.Z, math.Max(a.X, b.X), math.Max(a.Y, b.Y), b.Z, col, top)
}
