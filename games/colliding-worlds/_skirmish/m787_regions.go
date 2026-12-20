package main

import "math"

func (a sitePainter) pilings35(kind int8) {
	m := a.m
	for j := -1; j <= 1; j++ {
		x := .251 * float64(j)
		y := .14 * math.Sin(float64(int(kind)+j)*2)
		m.SetMat(MatPlank)
		for _, side := range []float64{-1, 1} {
			// Cross-braces meet the four feet beneath each stilt house.
			for _, d := range []float64{-1, 1} {
				m.Rod(v3(x+.083*d, y+.087*side, .013), v3(x-.083*d, y+.087*side, .108), .005, .005, 6, a.wood)
				m.Rod(v3(x+.083*side, y+.087*d, .013), v3(x+.083*side, y-.087*d, .108), .005, .005, 6, a.wood)
				m.Cylinder(x+.083*d, y+.087*side, .089, .014, .014, 9, a.trim)
			}
			m.Box(x-.092, y+.081*side-.005, .211, x+.094, y+.081*side+.007, .228, a.wood, a.trim)
		}
		for i := -2; i <= 2; i++ {
			u := x + .038*float64(i)
			m.Box(u-.003, y+.084, .125, u+.003, y+.097, .235, a.wood, a.trim)
			m.Rod(v3(u, y+.086, .207), v3(u, y+.108, .24), .004, .004, 6, a.wood)
		}
		if kind == redcoastCamp251 || kind == redcoastTotems251 {
			m.SetMat(MatCloth)
			for i := 0; i < 6; i++ {
				u := x - .073 + float64(i)*.024
				col := a.wood
				if i%2 == 0 {
					col = a.trim
				}
				m.Face(col, v3(u, y+.096, .227), v3(u+.024, y+.096, .227), v3(u+.024, y+.116, .189), v3(u, y+.116, .189))
			}
		}
	}
}

func (a sitePainter) palmFruit35() {
	m := a.m
	for _, v := range [][3]float64{{-.167, .067, .55}, {.137, -.17, .433}} {
		x, y, h := v[0], v[1], v[2]
		at := func(t float64) V3 { return v3(x+.13*h*t*t, y+.08*h*math.Sin(t*3.2), t*h) }
		m.SetMat(MatBark)
		for j := 1; j < 10; j++ {
			t := .091 * float64(j)
			r := h * (.075 - .027*t)
			m.Rod(at(t), at(t+.024), r, r*.90, 9, a.wood.Scale(1.29))
		}
		for i := 0; i < 7; i++ {
			t := float64(i) * 2.399
			d := v3(math.Cos(t), math.Sin(t), 0)
			base := at(.955).Add(d.Mul(.044 * h))
			m.Ellipsoid(base, base.Add(d.Mul(.029*h)).Sub(v3(0, 0, .077*h)), .034*h, 7, hexc(0x887238).Scale(.79+.4*xteH(i, 7)))
		}
	}
}

func (a sitePainter) plant35(kind int8) {
	m := a.m
	for j := 0; j < 2; j++ {
		y := -.22 + .4*float64(j)
		h := .14 + .07*float64((j+a.variant)%3)
		m.SetMat(MatMetal)
		// Service ladders, rest platforms, and a flanged chimney collar.
		for _, x := range []float64{.282, .318} {
			m.Rod(v3(x, y+.135, .012), v3(x, y+.135, h+.138), .0036, .0036, 7, a.trim)
		}
		for z := .019; z < h+.138; z += .019 {
			m.Rod(v3(.282, y+.135, z), v3(.318, y+.135, z), .0024, .0024, 6, a.trim)
		}
		m.Lathe(.30, y+.09, h+.131, .033, [][2]float64{{0, .046}, {.34, .046}, {.83, .046}, {1, .043}}, 16, a.slate, false)
		m.Cylinder(.30, y+.09, h+.161, .005, .0455, 16, a.glass)
		m.Box(.257, y+.129, h-.004, .333, y+.15, h+.005, a.slate, a.trim)
		for i := 0; i < 3; i++ {
			x := -.253 + .139*float64(i)
			if kind == mkStuttgartPower {
				// Cooler manifold with ceramic feedthroughs between fan housings.
				m.Lathe(x+.060, y+.119, h+.023, .088, [][2]float64{{0, .017}, {.33, .013}, {1, .008}}, 8, a.slate, true)
				for k := 0; k < 5; k++ {
					m.Cylinder(x+.06, y+.119, h+.05+.011*float64(k), .006, .017, 9, a.trim)
				}
				if i > 0 {
					m.Rod(v3(x-.079, y+.119, h+.108), v3(x+.06, y+.119, h+.108), .004, .004, 7, a.glass)
				}
			} else {
				// Rusted motor and a sheared conduit on the derelict roof.
				for k := 0; k < 3; k++ {
					u := x - .038 + .033*float64(k)
					m.Rod(v3(u, y+.155, h+.003), v3(u+.011, y+.134, h+.039+.036*xteH(i, k)), .006, .004, 6, hexc(0x904b33))
				}
			}
		}
	}
}

func (a sitePainter) sanctuary35(o megaObj) {
	m := a.m
	// Carved radial paving follows the stone footing around the statue or brazier.
	m.SetMat(MatCut)
	r, z, n := .294, .094, 20
	if o.K == mkDeremevCinders251 {
		r, z, n = .255, .032, 18
	}
	for j := 0; j < n; j++ {
		f := WorldFrame().Yaw(2 * math.Pi * float64(j) / float64(n))
		c := a.stone.Scale(.89 + .09*float64(j%3))
		m.BevelBox(f.At(r-.022, 0, z+.003), .022, .035, .008, .003, c, a.trim)
		m.Face(a.slate, f.P(r-.032, 0, z+.012), f.P(r-.021, .022, z+.012), f.P(r-.012, 0, z+.012), f.P(r-.021, -.022, z+.012))
	}
	if o.K == mkDeremevCinders251 {
		for i := 0; i < 13; i++ {
			t := float64(i) * .4833
			m.Rod(deremevRadial251(t, .104, .043), deremevRadial251(t+.15, .109, .062), .018, .015, 7, hexc(0x865541))
		}
		return
	}
	if o.V == 1 {
		m.SetMat(MatPlank)
		for _, y := range []float64{-.184, .184} {
			m.Rod(v3(-.149, y, .122), v3(.115, y, .285), .009, .009, 7, a.wood)
			m.Rod(v3(.114, y, .122), v3(-.149, y, .285), .009, .009, 7, a.wood)
			for i := 0; i < 6; i++ {
				x := -.159 + .055*float64(i)
				m.Box(x, y-.011, .226, x+.008, y+.011, .282, a.wood, a.trim)
			}
		}
	} else {
		// The two animal sculptures have different muzzles and eye placements.
		eye := v3(.226, .041, .467)
		if o.V == 2 {
			eye = v3(.220, .031, .509)
		}
		for _, k := range []float64{-1, 1} {
			y := k * eye.Y
			m.Sphere(eye.X, y, eye.Z, .011, 7, a.glass)
			m.Sphere(eye.X+.004, y+.007*k, eye.Z+.003, .004, 6, a.trim)
		}
	}
}

// Fit projecting ledges to individual triangles. Keep each base fully embedded
// in its parent face so the stone never bridges unrelated heights or floats.
func rockStrata35(m *Mesh, o megaObj) {
	lo, hi := meshBounds(m)
	add := NewMesh()
	add.SetMat(MatRock)
	seed := int(o.K)*231 + int(o.H)*683 + int(o.V)
	count := 0
	for _, part := range m.Parts {
		for i, f := range part.F {
			if f.Glow || (len(f.P) != 3 && len(f.P) != 4) {
				continue
			}
			if o.K != mkTifelit && len(f.P) == 4 && f.M != MatRock {
				continue
			}
			if (o.K == mkMount || o.K == mkDeremevCrag251) && (f.M != MatRock || xteH(seed, i) > .46) {
				continue
			}
			for j := 2; j < len(f.P); j++ {
				a, b, c := f.P[0], f.P[j-1], f.P[j]
				n := b.Sub(a).Cross(c.Sub(a)).Norm()
				if n.Z < 0 {
					n = n.Mul(-1)
				}
				if math.Abs(n.Z) < .09 && n.X+n.Y < 0 {
					n = n.Mul(-1)
				}
				if n.X+n.Y+.816*n.Z < .29 || n.Z > .985 {
					continue
				}
				area := b.Sub(a).Cross(c.Sub(a)).Len()
				d := math.Sqrt(area) * (.126 + .134*xteH(seed+i, j))
				if d < .0018*float64(o.FP) {
					continue
				}
				if b.Z > a.Z && b.Z >= c.Z {
					a, b, c = b, c, a
				} else if c.Z > a.Z && c.Z > b.Z {
					a, b, c = c, a, b
				}
				mid := lerp3(b, c, .29+.36*xteH(seed+j, i))
				upper := lerp3(mid, a, .80)
				left, right := lerp3(lerp3(b, mid, .13), a, .12), lerp3(lerp3(c, mid, .11), a, .19)
				ridge := lerp3(mid, a, .51).Add(n.Mul(d))
				toe := lerp3(mid, a, .12).Add(n.Mul(.4 * d))
				inside := func(v V3) bool {
					return v.X >= lo.X && v.Y >= lo.Y && v.Z >= math.Max(lo.Z, 0) && v.X <= hi.X && v.Y <= hi.Y && v.Z <= hi.Z
				}
				if !inside(ridge) || !inside(toe) || !inside(upper) || !inside(left) || !inside(right) {
					continue
				}
				stone, top := f.C, f.C.Scale(1.23)
				if o.K == mkIceCliff251 {
					top = stone.Mix(hexc(0xe2f4f9), .76)
				}
				add.Face(top, left, ridge, upper)
				add.Face(stone.Scale(.89), ridge, right, upper)
				add.Face(stone, left, toe, ridge)
				add.Face(stone.Scale(.74), toe, right, ridge)
				add.Face(stone.Scale(.56), right, toe, left)
				count++
				if count >= 152 {
					m.Append(add)
					return
				}
			}
		}
	}
	if count != 0 {
		m.Append(add)
	}
}

// Other strongholds are built at many orientations. Place bracing and coping
// relative to the existing wall plane instead of a fixed world coordinate.
func fortification35(m *Mesh, o megaObj) {
	lo, hi := meshBounds(m)
	add := NewMesh()
	count := 0
	for _, part := range m.Parts {
		if part.NoShad {
			continue
		}
		for _, face := range part.F {
			if face.M == MatLeaf || face.M == MatBark || face.M == MatGlass || face.M == MatCloth || face.M == MatGround {
				continue
			}
			s, ok := wall35(add, face, lo, hi, hexc(0x345065))
			if !ok || s.w < .027*float64(o.FP) || s.h < .028*float64(o.FP) || s.h > s.w*7 || s.w > s.h*7.5 {
				continue
			}
			center := centroid(face.P)
			if center.Dot(s.out.Norm()) < -.022*float64(o.FP) {
				continue
			}
			switch o.K {
			case mkSeoulBlock:
				s.spire(spSleek, count)
			case mkRuin:
				// Split masonry on the broken walls, never illuminated.
				add.SetMat(MatCut)
				p := s.at
				u := .21 + .43*xteH(count, int(o.FP))
				add.Face(s.dark, p(u, .975, .22), p(u+.063, .975, .22), p(u+.189, .566, .22))
				add.Face(s.dark, p(u+.153, .616, .22), p(u+.184, .587, .22), p(u-.13, .152, .22))
				s.trim(.06, .089, .94, .155, .5, s.body.Scale(.88))
			case mkThresholdTower, mkFrostward, mkWolfKeep:
				s.lancet(.5, .235, .175, .704)
			default:
				add.SetMat(MatCut)
				for _, x := range []float64{.103, .897} {
					s.trim(x-.051, .035, x+.051, .882, .58, s.body.Scale(1.09))
					s.trim(x-.078, .044, x+.078, .192, .89, s.rim)
					s.trim(x-.069, .787, x+.069, .92, .79, s.rim)
				}
				s.trim(.017, .91, .983, .966, .88, s.body.Scale(1.26))
			}
			count++
			if count >= 24 {
				m.Append(add)
				return
			}
		}
	}
	if count != 0 {
		m.Append(add)
	}
}
