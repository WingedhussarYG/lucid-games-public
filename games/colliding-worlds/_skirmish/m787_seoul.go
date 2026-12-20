package main

import "math"

// Add horizontal lattice to the existing paper windows and tiered wooden
// brackets at the pillar heads. Open pavilions have no window lattice.
func brackets35(m *Mesh, x, y, z, w, d, h float64, bays int, open bool) {
	m.SetMat(MatPlank)
	step := 1.84 * w / float64(bays)
	for j := 0; j <= bays; j++ {
		px := x - .92*w + step*float64(j)
		py := y + .92*d
		for i := 0; i < 3; i++ {
			r := float64(i)
			q := step * (.092 + .054*r)
			front := py + d*(.09+.074*r)
			base := z + h*(.676+.072*r)
			col := seoulJade
			if i == 1 {
				col = seoulTimber
			}
			m.Box(px-q, py-.06*d, base, px+q, front, base+.065*h, col, seoulGold)
			m.Box(px-.044*step, front, base, px+.044*step, front+.024*d, base+.058*h, seoulIvory, seoulIvory)
		}
		if open || j == bays {
			continue
		}
		for _, t := range []float64{.26, .43, .62} {
			u := z + t*h
			m.Box(px+.14*step, y+.908*d, u, px+.86*step, y+.943*d, u+.028*h, seoulTimber, seoulTimber)
		}
	}
}

func palace35(m *Mesh) {
	brackets35(m, 0, -.038, .049, .099, .051, .058, 5, false)
	brackets35(m, 0, -.038, .049+.058*1.22, .099*.78, .051*.72, .058*.73, 5, false)
	brackets35(m, 0, .416, .080, .108, .031, .033, 5, true)
	brackets35(m, 0, -.303, .015, .092, .036, .039, 7, false)
	brackets35(m, 0, -.198, .015, .105, .034, .037, 7, false)
	brackets35(m, -.317, -.083, .056, .068, .047, .039, 6, true)
	// Paired stepped stair rails on the stone terrace.
	m.SetMat(MatCut)
	for _, x := range []float64{-.079, 0, .079} {
		for _, sign := range seoulSides {
			u := x + .014*sign
			for i := 0; i < 7; i++ {
				z := .016 + float64(i)*.0046
				y := .058 - float64(i)*.0047
				m.Box(u-.0017, y-.0048, z-.003, u+.0017, y, z+.008, seoulGranite, seoulIvory)
			}
			m.Rod(v3(u, .058, .024), v3(u, .029, .052), .0018, .0018, 7, seoulIvory)
		}
	}
}

func hanok35(m *Mesh, v int8) {
	switch v {
	case 15:
		brackets35(m, 0, 0, .075, .306, .239, .201, 5, true)
		brackets35(m, 0, 0, .075+.201*1.22, .306*.78, .239*.72, .201*.73, 5, true)
		// Cast bands, relief bosses and the suspended wooden striker.
		m.SetMat(MatMetal)
		bronze := hexc(0xb19560)
		for _, r := range [][2]float64{{.104, .081}, {.118, .067}, {.195, .060}, {.213, .058}} {
			m.Cylinder(0, 0, r[0], .004, r[1], 22, bronze)
		}
		for j := 0; j < 8; j++ {
			f := WorldFrame().Yaw(float64(j) * math.Pi / 4)
			m.Rod(f.P(.055, 0, .154), f.P(.069, 0, .154), .012, .009, 9, bronze)
		}
		m.SetMat(MatPlank)
		m.Rod(v3(.085, 0, .153), v3(.235, 0, .153), .014, .017, 12, hexc(0x6f4032))
		for _, x := range []float64{.107, .209} {
			m.Rod(v3(x, 0, .153), v3(x, 0, .251), .0027, .0027, 6, seoulTile)
		}
	case 17, 18:
		for j := -1; j <= 1; j++ {
			w := .151
			if (j+int(v))%2 == 0 {
				w = .132
			}
			for _, s := range seoulSides {
				brackets35(m, .202*s, .264*float64(j)-.041, .018, w, .059, .077, 4, false)
			}
		}
	case 19:
		brackets35(m, 0, -.145, .036, .329, .072, .082, 19, false)
		brackets35(m, 0, .248, .026, .09, .04, .06, 3, true)
	}
}

func plaza35(m *Mesh) {
	// Stone coping and short pedestrian rails frame each canal crossing.
	m.SetMat(MatCut)
	for _, x := range []float64{-.225, -.197} {
		for i := 0; i < 29; i++ {
			y := -.44 + .03*float64(i)
			m.Box(x-.002, y, .001, x+.002, y+.029, .0038, seoulGranite, seoulIvory)
		}
	}
	for i := 0; i < 5; i++ {
		for _, d := range []float64{.001, .027} {
			y := -.44 + .20*float64(i) + d
			for _, x := range []float64{-.228, -.211, -.194} {
				m.Cylinder(x, y, .004, .009, .0015, 7, seoulTile)
			}
			m.Rod(v3(-.228, y, .012), v3(-.194, y, .012), .0012, .0012, 6, seoulTimber)
		}
	}
	m.SetMat(MatPlank)
	for _, x := range []float64{-.265, -.159, .124} {
		for i := 0; i < 6; i++ {
			y := -.39 + .139*float64(i)
			for _, dy := range []float64{.024, .063} {
				m.Box(x+.018, y+dy-.001, .009, x+.020, y+dy+.001, .021, seoulTile, seoulTile)
			}
			for _, z := range []float64{.013, .017} {
				m.Box(x+.017, y+.021, z, x+.020, y+.066, z+.003, hexc(0x865338), hexc(0xad7847))
			}
		}
	}
}

func plinth35(m *Mesh, v int8) {
	m.SetMat(MatCut)
	w, d, z := .145, .121, .219
	trim, base := seoulGold, seoulGranite
	if v != 0 {
		w, d, z = .103, .093, .414
		trim, base = hexc(0x609186), hexc(0x41494b)
	}
	for _, h := range []float64{.116, z - .019} {
		m.Box(-w-.009, -d-.009, h, w+.009, d+.009, h+.01, base, seoulIvory)
		m.Box(-w-.004, -d-.004, h+.01, w+.004, d+.004, h+.015, trim, base)
	}
	// Side relief panels leave the inscription and sculpture intact.
	m.SetMat(MatMetal)
	for _, s := range seoulSides {
		x := s * w * .71
		for _, u := range []float64{-.011, .011} {
			m.Box(x+u-.003, d-.019, .131, x+u+.003, d+.006, z-.018, trim, trim)
		}
		for j := 0; j < 3; j++ {
			h := .14 + (z-.178)*float64(j)*.5
			m.Rod(v3(x, d-.015, h), v3(x, d+.004, h), .008, .006, 8, trim)
		}
	}
}

// The road mesh already clips every polygon to the grid of large city tiles.
// Locate the ironwork inside each clipped asphalt strip. No extra geometry is
// created for terrain cells without a road, and markings remain above the lids.
func road35(m *Mesh, scale float64) {
	_, hi := meshBounds(m)
	depth := math.Min(scale, (hi.Z-.002*scale)/.00055)
	if depth <= 0 {
		return
	}
	add := NewMesh()
	add.SetMat(MatMetal)
	for _, part := range m.Parts {
		for _, f := range part.F {
			if len(f.P) < 3 || f.C != hexc(0x464f59) || math.Abs(f.P[0].Z-.002*scale) > .00001 {
				continue
			}
			c := centroid(f.P)
			longest := 0.
			var axis V3
			for j, v := range f.P {
				u := f.P[(j+1)%len(f.P)].Sub(v)
				if u.Len() > longest {
					longest = u.Len()
					axis = u.Norm()
				}
			}
			side := v3(-axis.Y, axis.X, 0)
			clearance := func(point V3) float64 {
				r := scale
				for j, v := range f.P {
					e := f.P[(j+1)%len(f.P)].Sub(v)
					if e.Len() < 1e-8 {
						continue
					}
					r = math.Min(r, e.Norm().Cross(point.Sub(v)).Len())
				}
				return r
			}
			w := clearance(c)
			if w < scale*.0005 {
				continue
			}
			n := min(5, 1+int(longest/(scale*.21)))
			for j := 0; j < n; j++ {
				t := .74 * ((float64(j)+.5)/float64(n) - .5)
				q := c.Add(axis.Mul(t * longest)).Add(side.Mul(.62 * w))
				// Keep proposed centers within the convex clipped polygon.
				in := true
				for k, v := range f.P {
					u := f.P[(k+1)%len(f.P)].Sub(v)
					if u.Cross(q.Sub(v)).Z*u.Cross(c.Sub(v)).Z < 0 {
						in = false
						break
					}
				}
				if !in {
					continue
				}
				r := math.Min(scale*.0085, clearance(q)*.78)
				if r < .00015*scale {
					continue
				}
				add.Cylinder(q.X, q.Y, q.Z, .00022*depth, r, 12, seoulGranite.Scale(.56))
				add.Cylinder(q.X, q.Y, q.Z+.00022*depth, .00015*depth, r*.78, 12, hexc(0x25343c))
				for k := -2; k <= 2; k++ {
					x := .24 * float64(k)
					lenY := math.Sqrt(.52 - x*x)
					at := func(u, v float64) V3 { return q.Add(axis.Mul(u * r)).Add(side.Mul(v * r)).Add(v3(0, 0, .00053*depth)) }
					add.Face(seoulGranite.Scale(.7), at(x-.058, -lenY), at(x+.058, -lenY), at(x+.058, lenY), at(x-.058, lenY))
				}
			}
		}
	}
	if meshFaces(add) > 0 {
		m.Append(add)
	}
}

// This ordinary giant tree has a low, broad crown. Fold small leaf clusters
// along the visible canopy while retaining the original rim and peak.
func canopy35(m *Mesh, o megaObj) {
	lo, hi := meshBounds(m)
	add := NewMesh()
	add.SetMat(MatLeaf)
	for _, part := range m.Parts {
		for i, f := range part.F {
			if f.M != MatLeaf || f.Glow || len(f.P) < 3 || xteH(int(o.V)+417, i) > .22 {
				continue
			}
			a, b, c := f.P[0], f.P[1], f.P[2]
			n := b.Sub(a).Cross(c.Sub(a)).Norm()
			if n.Dot(viewDir) < .18 {
				continue
			}
			center := a.Add(b).Add(c).Mul(1. / 3)
			r := math.Min(float64(o.FP)*.018, b.Sub(a).Len()*.41)
			if r < .012 || center.Z < hi.Z*.54 || center.Z+r >= hi.Z || center.X-r <= lo.X || center.X+r >= hi.X || center.Y-r <= lo.Y || center.Y+r >= hi.Y {
				continue
			}
			u := b.Sub(a).Norm()
			v := n.Cross(u)
			for _, sg := range []float64{-1, 1} {
				tip := center.Add(u.Mul(sg * .77 * r)).Add(n.Mul(.39 * r))
				spine := lerp3(center, tip, .52).Add(n.Mul(.32 * r))
				for _, side := range []float64{-1, 1} {
					edge := lerp3(center, tip, .45).Add(v.Mul(.27 * r * side))
					col := f.C.Mix(hexc(0x468d77), .22+.09*side)
					add.Face(col.Scale(.94), center, edge, spine)
					add.Face(col.Scale(1.15), edge, tip, spine)
				}
			}
		}
	}
	if meshFaces(add) > 0 {
		m.Append(add)
	}
}
