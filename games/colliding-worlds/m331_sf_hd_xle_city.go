package main

import "math"

func xteSpireHD(m *Mesh, p *Planet, fp int, dress bool) {
	if xteOld {
		return
	}
	m.ZBuf = true
	sleek := p != nil && p.Spire == spSleek
	for _, pt := range m.Parts {
		switch pt.Layer % 10 {
		case 3, 5:
			pt.Layer = 1
		default:
			pt.Layer = 0
		}
		for i := range pt.F {
			if pt.F[i].M == MatPanel {
				if sleek {
					pt.F[i].M = MatCeramic
				} else {
					pt.F[i].M = MatFerro
				}
			}
		}
	}
	if dress {
		xteRoofDress(m, p, fp)
	}
}

func xteRoofDress(m *Mesh, p *Planet, fp int) {
	var best *Face
	bestZ, bestA := -1.0, 0.0
	top := V3{Z: -1}
	for _, pt := range m.Parts {
		for i := range pt.F {
			f := &pt.F[i]
			if f.Glow || len(f.P) < 3 {
				continue
			}
			for _, q := range f.P {
				if q.Z > top.Z {
					top = q
				}
			}
			n := faceNormal(f.P)
			if math.Abs(n.Z) < 0.97 {
				continue
			}
			c := centroid(f.P)
			a := xteArea(f.P)
			if a < 0.03*float64(fp) {
				continue
			}
			if c.Z > bestZ+0.05 || math.Abs(c.Z-bestZ) <= 0.05 && a > bestA {
				best, bestZ, bestA = f, c.Z, a
			}
		}
	}
	metal := hexc(0x6a6e74)
	if p != nil && p.Tower != (RGB{}) {
		metal = p.Tower.Mix(hexc(0x8a8e94), 0.5)
	}
	red := hexc(0xff4030)
	s := math.Sqrt(float64(fp))
	m.SetMat(MatMetal)
	m.Begin(0)
	if best == nil || bestZ < top.Z-0.6*s {
		m.LatheAxis(top.Sub(v3(0, 0, 0.02)), v3(0, 0, 1), 0.3*s, [][2]float64{{0, 0.018 * s}, {0.3, 0.012 * s}, {1, 0.004}}, 6, metal, true)
		m.SetMat(MatFlat)
		m.GlowDot(red, top.Add(v3(0, 0, 0.3*s)), 0.022)
		return
	}

	c := centroid(best.P)
	x0, x1, y0, y1 := c.X, c.X, c.Y, c.Y
	for _, q := range best.P {
		x0, x1 = math.Min(x0, q.X), math.Max(x1, q.X)
		y0, y1 = math.Min(y0, q.Y), math.Max(y1, q.Y)
	}
	hx, hy := (x1-x0)*0.5*0.7, (y1-y0)*0.5*0.7
	z := bestZ
	seed := fp*31 + int(z*100)
	W := WorldFrame()

	for i := 0; i < 2+seed%2; i++ {
		bx := c.X + hx*(0.6*xteS(seed, i*3))
		by := c.Y + hy*(0.6*xteS(seed, i*3+1))
		sz := (0.05 + 0.03*xteH(seed, i*3+2)) * s
		m.SetMat(MatPaint)
		m.BevelBox(W.At(bx, by, z+sz*0.6), sz, sz*0.8, sz*0.6, sz*0.12, metal.Scale(0.9), metal)
		m.SetMat(MatGrate)
		m.Face(metal.Scale(0.5), v3(bx-sz*0.7, by-sz*0.55, z+sz*1.21), v3(bx+sz*0.7, by-sz*0.55, z+sz*1.21), v3(bx+sz*0.7, by+sz*0.55, z+sz*1.21), v3(bx-sz*0.7, by+sz*0.55, z+sz*1.21))
	}

	m.SetMat(MatMetal)
	vx, vy := c.X-hx*0.5, c.Y+hy*0.4
	r := 0.035 * s
	m.LatheAxis(v3(vx, vy, z), v3(0, 0, 1), 0.12*s, [][2]float64{{0, r}, {0.8, r}, {0.82, r * 1.5}, {1, r * 0.4}}, 8, metal.Scale(0.85), true)

	ax, ay := c.X+hx*0.45, c.Y-hy*0.35
	H := 0.38 * s
	m.LatheAxis(v3(ax, ay, z), v3(0, 0, 1), H, [][2]float64{{0, 0.016 * s}, {1, 0.006 * s}}, 6, metal.Scale(1.1), true)
	for _, t := range []float64{0.45, 0.7} {
		q := v3(ax, ay, z+H*t)
		w := 0.07 * s * (1.1 - t)
		m.BevelBox(W.At(q.X, q.Y, q.Z).Yaw(0.6), w, 0.006, 0.006, 0.002, metal, metal)
	}
	m.SetMat(MatFlat)
	m.GlowDot(red, v3(ax, ay, z+H+0.01), 0.02)

	lit := hexc(0xffd070)
	if p != nil && p.Lights != (RGB{}) {
		lit = p.Lights
	}
	m.GlowDot(lit, v3(c.X+hx, c.Y+hy, z+0.012), 0.014)
	m.GlowDot(lit, v3(c.X-hx, c.Y+hy, z+0.012), 0.014)
}

func xteArea(p []V3) float64 {
	var s V3
	for i := 1; i+1 < len(p); i++ {
		s = s.Add(p[i].Sub(p[0]).Cross(p[i+1].Sub(p[0])))
	}
	return s.Len() * 0.5
}
