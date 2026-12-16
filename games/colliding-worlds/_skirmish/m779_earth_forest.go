package main

import "math"

// All variation here is local to a cached sprite. Never advance the map generator.
func landscapeMesh() *Mesh {
	m := NewMesh()
	m.ZBuf, m.MapDetail = true, true
	return m
}

func radialXY(a float64) V3 { s, c := math.Sincos(a); return v3(c, s, 0) }

// Two folds and a raised midrib keep the leaf legible in side light.
func foldedLeaf(m *Mesh, base, tip, half V3, rise float64, c RGB) {
	mid := lerp3(base, tip, .46)
	rib := mid.Add(v3(0, 0, rise))
	l, r := mid.Sub(half), mid.Add(half)
	m.Face(c.Scale(.82), base, l, rib)
	m.Face(c.Scale(.96), l, tip, rib)
	m.Face(c.Scale(1.13), tip, r, rib)
	m.Face(c, r, base, rib)
}

func earthTree(kind, v int) *Mesh {
	m := landscapeMesh()
	seed := 211 + kind*977 + v*733
	bark := hexc(0x5a4028)
	col := []RGB{hexc(0x467430), hexc(0x548636), hexc(0x3e6a2c)}[v%3]
	h := 1 + .15*float64(v%3)
	switch kind {
	case 1:
		fir := col.Mix(hexc(0x1e4a3a), .44)
		xtePlConifer(m, fir, bark, h*1.39, seed, false)
		// A whorl of drooping boughs between successive tiers.
		m.SetMat(MatLeaf)
		for tier := 0; tier < 5; tier++ {
			z := h * (.37 + .22*float64(tier))
			r := .50 - .074*float64(tier)
			for j := 0; j < 9; j++ {
				d := radialXY(float64(j)*2*math.Pi/9 + .46*float64(tier) + .12*xteS(seed, tier*9+j))
				side := v3(-d.Y, d.X, 0)
				base := d.Mul(r * .32).Add(v3(0, 0, z+.13*h))
				end := d.Mul(r * (1.06 + .10*xteH(seed, j+44))).Add(v3(0, 0, z-.08*h))
				for k := -1; k <= 1; k++ {
					tip := end.Add(side.Mul(.18 * r * float64(k))).Sub(d.Mul(.055 * r * math.Abs(float64(k))))
					foldedLeaf(m, base, tip, side.Mul(r*.14), .046, fir.Scale(.79+.06*float64(tier)+.1*xteH(seed, 13*j+k)))
				}
			}
		}
		m.Transform(func(p V3) V3 { return v3(p.X*.79, p.Y*.79, p.Z) })
	case 2:
		earthPalm(m, col, bark, h, seed)
	case 3:
		// Segmented culms with paired sprays, retained for older saves.
		for j := 0; j < 5; j++ {
			d := radialXY(float64(j)*1.257 + .3*float64(v))
			side := v3(-d.Y, d.X, 0)
			end := v3(0, 0, h*(.88+.22*xteH(seed, j))).Add(d.Mul(.22))
			foot := d.Mul(.116)
			for k := 0; k < 6; k++ {
				a := lerp3(foot, end, float64(k)/6)
				b := lerp3(foot, end, float64(k+1)/6)
				m.SetMat(MatBark)
				m.Rod(a, b, .023, .021, 7, hexc(0x829b48))
				m.Rod(lerp3(a, b, .91), b, .025, .025, 7, hexc(0xb2bf6c))
				if k < 3 {
					continue
				}
				m.SetMat(MatLeaf)
				for i := -2; i <= 2; i++ {
					tip := b.Add(d.Mul(.18)).Add(side.Mul(.079 * float64(i))).Add(v3(0, 0, .05*xteS(seed, k*11+i)))
					foldedLeaf(m, b, tip, side.Mul(.024), .035, col.Scale(1+.12*float64(i)))
				}
			}
		}
	default:
		if v >= 3 {
			col = []RGB{hexc(0xb8702c), hexc(0xc89a3a), hexc(0xa0582a)}[v%3]
		}
		xtePlBroad(m, col, bark, h, seed, RGB{}, false, false)
		// Short outer twigs anchor leaf clusters to the crown instead of floating dots.
		centre := v3(.07*math.Cos(.5*xteS(seed, 1)), .07*math.Sin(.5*xteS(seed, 1)), .98*h)
		for j := 0; j < 22; j++ {
			a := float64(j)*2.39996 + float64(v)
			axis := xteDir(math.Asin(1.65*xteH(seed, j+171)-.71), a)
			side := radialXY(a + math.Pi/2)
			tip := centre.Add(axis.Mul(.45))
			m.SetMat(MatBark)
			m.Rod(centre.Add(axis.Mul(.26)), tip, .016, .007, 5, bark.Scale(.91))
			m.SetMat(MatLeaf)
			for k := -2; k <= 2; k++ {
				end := tip.Add(axis.Mul(.074 + .046*xteH(seed, 59*j+k))).Add(side.Mul(.057 * float64(k))).Add(v3(0, 0, -.026))
				foldedLeaf(m, tip.Sub(axis.Mul(.048)), end, side.Mul(.04), .024, col.Scale(.92+.25*axis.Z+.21*xteH(seed, 7*j+k)))
			}
		}
		m.Transform(func(p V3) V3 { return v3(p.X*.83, p.Y*.83, p.Z) })
	}
	return m
}

func earthPalm(m *Mesh, col, bark RGB, h float64, seed int) {
	trunk := bark.Mix(hexc(0xc39960), .48)
	at := func(t float64) V3 { return v3(.115*t+.06*math.Sin(2.4*t), .06*t, 1.15*h*t) }
	m.SetMat(MatBark)
	for i := 0; i < 11; i++ {
		u := float64(i) / 11
		a, b := at(u), at(u+1./11)
		r := .063 - .023*u
		m.LatheAxis(a, b.Sub(a), b.Sub(a).Len(), [][2]float64{{0, r}, {.82, r * .89}, {.93, r * 1.07}, {1, r}}, 8, trunk.Scale(.83+.22*xteH(seed, i)), false)
	}
	crown := at(1)
	for j := 0; j < 10; j++ {
		d := radialXY(float64(j)*math.Pi/5 + .25*xteS(seed, j))
		side := v3(-d.Y, d.X, 0)
		drop := .17 + .12*float64(j%3)
		rib := func(t float64) V3 { return crown.Add(d.Mul(.55 * t)).Add(v3(0, 0, .53*t*(1-t)-drop*t*t)) }
		m.SetMat(MatLeaf)
		tint := col.Mix(hexc(0xb4c662), .13+.18*xteH(seed, 80+j))
		for k := 1; k <= 9; k++ {
			t := float64(k) / 10
			p := rib(t)
			m.Rod(rib(t-.1), p, .014-.008*t, .013-.008*t, 4, tint.Scale(.8))
			for _, s := range []float64{-1, 1} {
				end := rib(t + .10).Add(side.Mul(s * (.03 + .115*math.Sin(math.Pi*t)))).Add(v3(0, 0, -.062))
				foldedLeaf(m, p, end, d.Mul(.027), .019, tint.Scale(.8+.27*xteH(seed, 13*j+k)))
			}
		}
	}
	m.SetMat(MatBark)
	for i := 0; i < 4; i++ {
		p := crown.Add(radialXY(1.57 * float64(i)).Mul(.058))
		m.Ellipsoid(p.Add(v3(0, 0, -.12)), p, .041, 7, hexc(0x796039))
	}
}

func earthGroundCover(kind, v int) *Mesh {
	m := landscapeMesh()
	seed := 311*v + kind*17 + 5
	green := hexc(0x658536)
	switch kind {
	case dPebbles, dRock:
		m.SetMat(MatRock)
		for i := 0; i < 7; i++ {
			d := radialXY(2.4*float64(i) + float64(v))
			r := .022 + .017*xteH(seed, i)
			p := d.Mul(.044 + .065*xteH(seed, i+12))
			if kind == dRock && i < 2 {
				r = .101 - .044*float64(i)
				p = d.Mul(.023 + .065*float64(i))
			}
			xteRock(m, p, r, r*(.6+.37*xteH(seed, i+3)), seed+23*i, hexc(0x9b958a).Scale(.84+.32*xteH(seed, i+26)))
		}
	case dFern:
		for i := 0; i < 7; i++ {
			d := radialXY(float64(i)*.898 + float64(v))
			side := v3(-d.Y, d.X, 0)
			m.SetMat(MatLeaf)
			p := v3(0, 0, .008)
			for j := 1; j <= 5; j++ {
				t := float64(j) / 5
				q := d.Mul(t * .217).Add(v3(0, 0, .015+.09*math.Sin(2.87*t)))
				m.Rod(p, q, .005, .004, 4, hexc(0x88ad53))
				for _, s := range []float64{-1, 1} {
					foldedLeaf(m, p, q.Add(side.Mul((.058-.033*t)*s)), d.Mul(.018), .01, hexc(0x41833c).Scale(.85+.29*t))
				}
				p = q
			}
		}
	default:
		m.SetMat(MatLeaf)
		h := .13
		if kind == dReeds {
			h = .29
			green = hexc(0x8d9a49)
		}
		for i := 0; i < 17; i++ {
			d := radialXY(float64(i)*2.4 + float64(v))
			p := d.Mul(.017 + .055*xteH(seed, i))
			tip := p.Add(d.Mul(.034 + .04*xteH(seed, i+33))).Add(v3(0, 0, h*(.61+.44*xteH(seed, i+11))))
			foldedLeaf(m, p, tip, v3(-d.Y, d.X, 0).Mul(.011), .024, green.Scale(.75+.54*xteH(seed, 101+i)))
		}
		if kind == dReeds {
			for i := 0; i < 4; i++ {
				d := radialXY(float64(i)*1.56 + float64(v))
				q := d.Mul(.06).Add(v3(0, 0, .23+.068*xteH(seed, i)))
				m.Rod(d.Mul(.037), q, .006, .005, 5, green)
				m.Ellipsoid(q, q.Add(v3(0, 0, .083)), .014, 6, hexc(0x784628))
			}
		}
		if kind == dFlowers {
			c := []RGB{hexc(0xfff7e4), hexc(0xffdb52), hexc(0xb17bdd), hexc(0xea6b70)}[v%4]
			for i := 0; i < 5; i++ {
				d := radialXY(float64(i)*1.25 + float64(v))
				q := d.Mul(.073).Add(v3(0, 0, .109+.04*xteH(seed, i)))
				m.Rod(d.Mul(.042), q, .005, .003, 5, green)
				for j := 0; j < 5; j++ {
					r := radialXY(float64(j)*1.257 + .7*float64(i))
					foldedLeaf(m, q, q.Add(r.Mul(.036)).Add(v3(0, 0, .011)), v3(-r.Y, r.X, 0).Mul(.014), .007, c)
				}
				m.Sphere(q.X, q.Y, q.Z+.006, .012, 5, hexc(0xeca333))
			}
		}
	}
	return m
}
