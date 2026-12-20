package main

import "math"

// A bay follows both edges of a wall, including the leaning and tapering towers.
// The available projection is measured against the old mesh, not the footprint.
type bay35 struct {
	m                      *Mesh
	a, b, c, d, out        V3
	w, h                   float64
	body, rim, dark, glass RGB
}

func wall35(m *Mesh, f Face, lo, hi V3, glass RGB) (bay35, bool) {
	var s bay35
	if f.Glow || len(f.P) != 4 || f.M == MatFlat || f.Alpha < .99 {
		return s, false
	}
	a, b, c, d := f.P[0], f.P[1], f.P[2], f.P[3]
	if c.Z < a.Z {
		a, b, c, d = d, c, b, a
	}
	h, w := d.Z-a.Z, b.Sub(a).Len()
	if h < .055 || w < .105 || math.Abs(a.Z-b.Z)+math.Abs(c.Z-d.Z) > 1e-6 || a.Z < 0 {
		return s, false
	}
	n := v3(b.Y-a.Y, a.X-b.X, 0).Norm()
	if n.X+n.Y < 0 {
		n = n.Mul(-1)
	}
	if n.X+n.Y < .33 || math.Abs(n.Dot(c.Sub(d))) > .0001 || math.Abs(n.Dot(d.Sub(a))) > 1.25*h {
		return s, false
	}
	depth := math.Min(.095*w, .12*h)
	for _, v := range f.P {
		for _, lim := range [][2]float64{{n.X, hi.X - v.X}, {n.Y, hi.Y - v.Y}, {-n.X, v.X - lo.X}, {-n.Y, v.Y - lo.Y}} {
			if lim[0] > .0001 {
				depth = math.Min(depth, .996*lim[1]/lim[0])
			}
		}
	}
	if depth < .001 {
		return s, false
	}
	s = bay35{m, a, b, c, d, n.Mul(depth), w, h, f.C, f.C.Mix(hexc(0xcbd3cb), .44), f.C.Scale(.36), glass}
	return s, true
}

func (s bay35) at(u, v, t float64) V3 {
	return lerp3(lerp3(s.a, s.b, u), lerp3(s.d, s.c, u), v).Add(s.out.Mul(t))
}

// Projecting members have a top and two returns down to the actual cladding.
func (s bay35) trim(x0, z0, x1, z1, depth float64, col RGB) {
	p := s.at
	a, b, c, d := p(x0, z0, depth), p(x1, z0, depth), p(x1, z1, depth), p(x0, z1, depth)
	s.m.Face(col, a, b, c, d)
	s.m.Face(col.Scale(1.16), d, c, p(x1, z1, 0), p(x0, z1, 0))
	s.m.Face(col.Scale(.74), a, d, p(x0, z1, 0), p(x0, z0, 0))
	s.m.Face(col.Scale(.78), b, c, p(x1, z1, 0), p(x1, z0, 0))
}

// A recessed lancet with paired jambs, a sill, sloping voussoirs and a mullion.
func (s bay35) lancet(u, w, base, h float64) {
	m, p := s.m, s.at
	m.SetMat(MatCut)
	left, right, shoulder, peak := u-w, u+w, base+h*.71, base+h
	m.Face(s.dark, p(left, base, .29), p(right, base, .29), p(right, shoulder, .29), p(u, peak, .29), p(left, shoulder, .29))
	for _, x := range []float64{left, right} {
		s.trim(x-.076*w, base, x+.076*w, shoulder, .86, s.rim)
		m.Face(s.rim, p(x, shoulder, .86), p(u, peak, .86), p(u, peak-.10*h, .86), p(x, shoulder-.09*h, .86))
		m.Face(s.body, p(x, shoulder, 0), p(u, peak, 0), p(u, peak, .86), p(x, shoulder, .86))
	}
	s.trim(left-.18*w, base-.043*h, right+.18*w, base+.034*h, 1, s.rim)
	m.SetMat(MatGlass)
	for _, k := range []float64{-1, 1} {
		x, y := u+.074*w*k, u+.67*w*k
		m.Face(s.glass, p(x, base+.105*h, .46), p(y, base+.105*h, .46), p(y, base+.615*h, .46), p(x, base+.805*h, .46))
	}
	s.trim(u-.05*w, base+.04*h, u+.05*w, peak-.1*h, .66, s.body)
}

func (s bay35) spire(style, seed int) {
	m, p := s.m, s.at
	m.SetMat(MatMetal)
	switch style {
	case spGothic:
		n := min(3, max(1, int(s.w/s.h*1.45)))
		for k := 0; k < n; k++ {
			s.lancet((float64(k)+.5)/float64(n), .24/float64(n), .18, .71)
		}
	case spDark, qhmSpRotemak:
		// Twin blade ridges frame the original luminous seam.
		for _, k := range []float64{-1, 1} {
			a, b, c, d := p(.5+k*.35, .044, 0), p(.5+k*.13, .177, 0), p(.5+k*.26, .868, 0), p(.5+k*.225, .286, .99)
			m.Face(s.rim, a, c, d)
			m.Face(s.body.Scale(.71), d, c, b)
			m.Face(s.dark, a, b, d)
			m.Glow(s.glass, lerp3(d, b, .14), lerp3(d, b, .44), lerp3(d, c, .67))
		}
	case spRuin:
		m.SetMat(MatFerro)
		// A row of heat-blackened bays with broken floor edges and bent bracing.
		for j := 0; j < 3; j++ {
			u := .09 + .294*float64(j)
			z := .52 + .37*xteH(seed, j)
			m.Face(s.dark, p(u, .22, .57), p(u+.242, .22, .57), p(u+.242, z-.092, .57), p(u+.098, z, .57), p(u, z-.063, .57))
			s.trim(u-.023, .13, u+.013, z, .95, s.body)
			m.Face(s.rim, p(u, .228, .91), p(u+.042, .228, .91), p(u+.219, z-.10, .91), p(u+.18, z-.10, .91))
			s.trim(u, .156, u+.221, .21, .95, s.body)
		}
	case spSleek:
		// Narrow vertical fins span several floors. The lit ribbons remain visible.
		for _, x := range []float64{.11, .5, .89} {
			s.trim(x-.024, .045, x+.024, .966, .97, s.rim)
		}
		m.SetMat(MatGlass)
		for _, z := range []float64{.26, .65} {
			m.Face(s.glass.Scale(.75), p(.136, z, .79), p(.475, z+.085, .79), p(.475, z+.141, .79), p(.136, z+.052, .79))
		}
	default:
		// Intake louvers under a projecting hood and twin maintenance risers.
		x := .18
		if seed%2 == 0 {
			x = .40
		}
		s.trim(x, .34, x+.418, .76, .68, s.dark)
		for i := 0; i < 4; i++ {
			z := .386 + float64(i)*.09
			m.Face(s.rim, p(x+.035, z, .99), p(x+.385, z, .99), p(x+.385, z+.051, .69), p(x+.035, z+.051, .69))
		}
		s.trim(x-.029, .744, x+.442, .798, 1, s.rim)
		for _, u := range []float64{.075, .925} {
			s.trim(u-.021, .045, u+.021, .937, .92, s.body.Scale(1.19))
		}
	}
}

func refineSpire35(m *Mesh, p *Planet, fp, hb, v int) {
	if xteOld || p == nil || !m.ZBuf {
		return
	}
	lo, hi := meshBounds(m)
	lit := p.Lights
	if lit == (RGB{}) {
		lit = hexc(0xbcd8e4)
	}
	add := NewMesh()
	seed := fp*607 + hb*31 + v*89
	n := 0
	for _, part := range m.Parts {
		if part.NoShad {
			continue
		}
		for _, f := range part.F {
			s, ok := wall35(add, f, lo, hi, lit)
			if !ok || s.w < .108*float64(fp) || s.h < math.Min(.105, .083*spireHs[hb]) {
				continue
			}
			// Exclude the far face of each perimeter block. Facets of the two
			// offset companion towers may lie on either side of the origin.
			if centroid(f.P).Dot(s.out.Norm()) < -.073*float64(fp) {
				continue
			}
			s.spire(p.Spire, seed+n)
			n++
			if n >= 14 {
				break
			}
		}
		if n >= 14 {
			break
		}
	}
	if n > 0 {
		m.Append(add)
	}
}

// Only the map renderer requests facade relief. Player buildings also use the
// base spire, then rotate it and fit it into a different footprint.
func mapSpire35(p *Planet, fp, hb, v int) *Mesh {
	m := sfSpireMesh(p, fp, hb, v)
	if !xteOld && p != nil {
		refineSpire35(m, p, fp, hb, v)
	}
	return m
}
