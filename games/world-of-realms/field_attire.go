package main

import "math"

// 몸통과 같은 단면·자세 변환을 쓰도록 humanMesh에서 몸통을 보정하기 전에 그린다.
func fieldTunics(m *Mesh, l Look, base V3, s, tw, z float64) {
	if l.Equipment != kitTanko && l.Equipment != kitUnku && l.Equipment != kitJaguar {
		return
	}
	m.Begin(1)
	m.SetMat(MatCloth)
	point := func(t, a, dr float64) V3 {
		r, dx := chestAt(t, tw)
		if !hdModels {
			dx = 0
			r = .064 + .017*math.Sin(t*math.Pi*.72)
		}
		return base.Add(v3(dx+(r+dr)*math.Cos(a), (r+dr)*math.Sin(a), z+t*.24).Mul(s))
	}
	panel := func(t0, t1, a, b, dr float64, c RGB) {
		m.Face(c, point(t0, a, dr), point(t0, b, dr), point(t1, b, dr), point(t1, a, dr))
	}
	for row := 0; row < 6; row++ {
		t0, t1 := .076+.136*float64(row), .212+.136*float64(row)
		for i := 0; i < 16; i++ {
			a, b := float64(i)*math.Pi/8, float64(i+1)*math.Pi/8
			switch l.Equipment {
			case kitUnku:
				panel(t0, t1, a, b, .009, ternRGB((i+row)%2 == 0, hexc(0x28262a), hexc(0xffebce)))
			case kitTanko:
				m.SetMat(MatMetal)
				panel(t0, t1-.017, a, b, .009, ternRGB(row%2 == 0, hexc(0x45464b), hexc(0x36373e)))
				panel(t1-.017, t1, a, b, .011, hexc(0x17181a))
				if i%2 == 0 {
					k := t1 - .054
					panel(k-.014, k+.014, a-.045, a+.045, .013, hexc(0xc7b99c))
				}
			case kitJaguar:
				m.SetMat(MatFur)
				panel(t0, t1, a, b, .009, hexc(0xc99444))
				if (i+row)%2 == 0 {
					// 크기와 중심이 조금씩 다른 고리 모양 반점.
					k := float64((i+row*3)%5) - 2
					for _, radius := range []float64{1, .44} {
						var rim [7]V3
						for j := range rim {
							angle := 2 * math.Pi * float64(j) / 7
							rim[j] = point((t0+t1)*.5+.009*k+math.Sin(angle)*.051*radius, (a+b)*.5+.017*k+math.Cos(angle)*(.15+.01*k)*radius, .015-.003*radius)
						}
						m.Face(ternRGB(radius == 1, hexc(0x30231b), hexc(0xb47f3b)), rim[:]...)
					}
				}
			}
		}
	}
	if l.Equipment == kitUnku {
		for _, d := range []float64{-1, 1} {
			for i := 0; i < 4; i++ {
				a, b := float64(i), float64(i+1)
				m.Face(hexc(0xaf251f), point(.56+.079*a, .23*d*a, .014), point(.56+.079*b, .23*d*b, .014), point(.637+.079*b, .23*d*b, .014), point(.637+.079*a, .23*d*a, .014))
			}
		}
	}
}

func orderMantle(m *Mesh, neck V3, s, fl float64, pc RGB) {
	at := func(t, y, depth float64) V3 {
		return neck.Add(v3(-.06-(.04+fl)*t-depth, y*(.075+.025*t), -.02-.36*t).Mul(s))
	}
	patch := func(t0, t1, w0, w1, depth float64, c RGB) {
		m.Face(c, at(t0, w0, depth), at(t0, w1, depth), at(t1, w1, depth), at(t1, w0, depth))
	}
	patch(0, 1, -1, 1, 0, hexc(0xf6eee0))
	patch(.94, 1, -1, 1, .002, pc)
	patch(.09, .84, -.166, .166, .003, hexc(0x201e22))
	patch(.27, .358, -.79, .79, .004, hexc(0x201e22))
}

func fieldHeadgear(m *Mesh, l Look, h V3, s float64, pc RGB) bool {
	p := func(x, y, z float64) V3 { return h.Add(v3(x, y, z).Mul(s)) }
	switch l.Equipment {
	case kitTaj:
		m.Begin(1)
		m.SetMat(MatCloth)
		m.Lathe(h.X, h.Y, h.Z, .085*s, [][2]float64{{0, .058 * s}, {.25, .071 * s}, {.64, .074 * s}, {1, .038 * s}}, 12, hexc(0xe9dabe), true)
		m.Lathe(h.X, h.Y, h.Z+.06*s, .142*s, [][2]float64{{0, .04 * s}, {.26, .021 * s}, {1, .011 * s}}, 12, hexc(0xb72b1d), true)
		m.Lathe(h.X, h.Y, h.Z+.02*s, .01*s, [][2]float64{{0, .073 * s}, {1, .075 * s}}, 12, pc, false)
	case kitJade:
		m.Begin(1)
		m.SetMat(MatCloth)
		m.Lathe(h.X, h.Y, h.Z+.014*s, .032*s, [][2]float64{{0, .058 * s}, {1, .058 * s}}, 12, hexc(0xbc8932), false)
		m.SetMat(MatFur)
		for i := -3; i <= 3; i++ {
			d := float64(i) / 3
			col := ternRGB(i%2 == 0, hexc(0x16764b), hexc(0x20a572))
			var u, v V3
			for j := 0; j <= 7; j++ {
				t := float64(j) / 7
				c := p(-.022-.049*t-.17*t*t, d*.127*t, .035+(.344-.076*d*d)*math.Sin(1.76*t))
				w := (.004 + .021*math.Sin(math.Pi*t)) * s
				f, g := c.Sub(v3(.45, 1, 0).Mul(w)), c.Add(v3(.45, 1, 0).Mul(w))
				if j > 0 {
					m.Face(col, u, v, g, f)
				}
				u, v = f, g
			}
		}
	case kitJaguar:
		m.Begin(1)
		m.SetMat(MatFur)
		tan, dark := hexc(0xc99444), hexc(0x3c2819)
		m.Lathe(h.X, h.Y, h.Z+.012*s, .084*s, [][2]float64{{0, .06 * s}, {.35, .068 * s}, {.79, .055 * s}, {1, .024 * s}}, 12, tan, true)
		m.Ellipsoid(p(.015, 0, .055), p(.089, 0, .04), .028*s, 8, tan)
		m.Ellipsoid(p(.083, -.014, .043), p(.083, .014, .043), .011*s, 7, dark)
		for _, d := range []float64{-1, 1} {
			m.Ellipsoid(p(-.023, .044*d, .064), p(-.023, .052*d, .112), .02*s, 8, dark)
			m.Ellipsoid(p(.054, .031*d, .074), p(.061, .031*d, .054), .008*s, 6, dark)
			m.Ellipsoid(p(0, .052*d, .045), p(.005, .043*d, -.067), .02*s, 7, tan)
			m.Rod(p(.072, .021*d, .028), p(.071, .024*d, .003), .006*s, .001*s, 5, hexc(0xf4dfb6))
			for i := 0; i < 3; i++ {
				q := p(.007, .071*d, .032-.037*float64(i))
				m.Sphere(q.X, q.Y, q.Z, .008*s, 5, dark)
			}
		}
		m.Ellipsoid(p(.02, -.042, -.05), p(.02, .042, -.05), .015*s, 7, tan)
	default:
		return false
	}
	return true
}

func fieldBackGear(m *Mesh, l Look, neck V3, s float64, pc RGB) {
	p := func(x, y, z float64) V3 { return neck.Add(v3(x, y, z).Mul(s)) }
	switch l.Equipment {
	case kitJaguar:
		m.Begin(1)
		m.SetMat(MatFur)
		for _, side := range []float64{-1, 1} {
			top := p(0, .082*side, -.02)
			lower := p(.008, .102*side, -.091)
			m.Ellipsoid(top.Add(v3(0, 0, .02*s)), lower, .045*s, 9, hexc(0xc99444))
			for i := 0; i < 6; i++ {
				a := float64(i) * math.Pi / 3
				c := lerp3(top, lower, .35+.21*float64(i%2)).Add(v3(.042*math.Cos(a), .042*math.Sin(a), 0).Mul(s))
				m.Sphere(c.X, c.Y, c.Z, .009*s, 5, hexc(0x372719))
			}
		}
	case kitArcherGuard, kitJade, kitRattan, kitEbony:
		m.Begin(1)
		m.SetMat(MatCloth)
		leather := hexc(0x7b4322)
		q := p(-.112, -.082, .05)
		m.Rod(p(-.082, .058, -.29), q, .026*s, .031*s, 8, leather)
		m.Rod(p(-.11, -.078, .036), q, .033*s, .033*s, 8, pc)
		for i := -1; i <= 1; i++ {
			y := float64(i) * .014
			a, b := q.Add(v3(.01, y, -.05).Mul(s)), q.Add(v3(-.01, y-.033, .079).Mul(s))
			m.Rod(a, b, .003*s, .003*s, 4, hexc(0xd2b276))
			m.Face(hexc(0xf3e4c1), b, b.Add(v3(-.016, 0, -.009).Mul(s)), lerp3(a, b, .67))
		}
		if l.Equipment != kitArcherGuard {
			return
		}
		m.Rod(p(-.088, -.041, -.287), p(-.126, .072, -.018), .014*s, .029*s, 8, leather.Scale(.8))
		m.Rod(p(-.126, .072, -.018), p(-.125, .127, .047), .009*s, .005*s, 6, hexc(0xb58242))
	case kitSling:
		if l.Mount != MFoot {
			return
		}
		m.Begin(1)
		m.SetMat(MatCloth)
		for i := 0; i < 2; i++ {
			y := .078 + .011*float64(i)
			m.Rod(p(.033, y, -.204), p(.058, y, -.326), .003*s, .003*s, 3, hexc(0xc9a777))
			m.Rod(p(.058, y, -.326), p(-.025, y, -.211), .003*s, .003*s, 3, hexc(0xc9a777))
		}
	}
}

func fieldShield(m *Mesh, st *ArtStyle, l Look, pc RGB, base, el, hand V3, s, ws float64, rest bool) bool {
	center := hand.Add(v3(.02, .03, .02).Mul(s))
	n := v3(.25, 1, 0).Norm()
	u := v3(1, -.25, 0).Norm()
	at := func(x, z, out float64) V3 {
		return center.Add(u.Mul(x * ws)).Add(v3(0, 0, z*ws)).Add(n.Mul(out * ws))
	}
	switch l.Equipment {
	case kitDaneAxe:
		back := NewMesh()
		shieldMesh(back, 1, V3{}, ws, pc, st)
		back.Transform(func(p V3) V3 { return rotZ(p, math.Pi*.575).Add(base).Add(v3(-.103, 0, .459).Mul(s)) })
		m.Append(back)
	case kitFrancisca:
		style := *st
		style.Emblem = eNone
		shieldMesh(m, 1, center, ws, pc, &style)
	case kitSarissa:
		center = lerp3(el, hand, .51).Add(v3(.002, .047, .022).Mul(s))
		shieldMesh(m, 4, center, ws*.65, pc, st)
	case kitPavise:
		if rest {
			return false
		}
		// 쇠뇌의 좌우 활대보다 바깥쪽에 세우고 뒤쪽의 버팀목으로 받친다.
		center = base.Add(v3(.224, .217, .13).Mul(ws))
		shieldMesh(m, 3, center, ws, pc, st)
		m.SetMat(MatPlank)
		m.Rod(center.Add(v3(0, 0, .064*ws)), center.Add(v3(-.08, -.104, -.13).Mul(ws)), .008*ws, .008*ws, 4, st.Wood)
	case kitHussar:
		m.Begin(1)
		m.SetMat(MatPlank)
		points := [][2]float64{{-.105, .235}, {-.058, .184}, {.085, .076}, {.074, -.078}, {.012, -.125}, {-.077, -.082}}
		for i, k := range []float64{1, .875} {
			var pts []V3
			for _, p := range points {
				pts = append(pts, at(p[0]*k, p[1]*k, .009+.004*float64(i)))
			}
			m.Face(ternRGB(i == 0, hexc(0xb38754), pc), pts...)
		}
		m.Face(hexc(0xe5d19b), at(-.076, .175, .015), at(.063, .051, .015), at(.061, .022, .015), at(-.076, .146, .015))
	case kitAdarga:
		m.Begin(1)
		m.SetMat(MatCloth)
		for _, d := range []float64{-1, 1} {
			for i, k := range []float64{1, .9} {
				var pts []V3
				for j := 0; j < 16; j++ {
					a := float64(j) * math.Pi / 8
					pts = append(pts, at(.041*d+k*.064*math.Cos(a), .102*k*math.Sin(a), .012+d*.003+float64(i)*.002))
				}
				m.Face(ternRGB(i == 0, pc, hexc(0xae7547)), pts...)
			}
		}
		m.Rod(at(-.044, 0, .022), at(.044, 0, .022), .006*ws, .006*ws, 4, pc)
	case kitRattan:
		m.Begin(1)
		m.SetMat(MatThatch)
		// 궁수의 손목에서 바깥으로 비켜나게 고정한다.
		center = lerp3(el, hand, .45).Add(v3(0, .049, 0).Mul(s))
		for i := 0; i < 9; i++ {
			r0, r1 := .011*float64(i), .011*float64(i+1)
			for j := 0; j < 18; j++ {
				a, b := float64(j)*math.Pi/9, float64(j+1)*math.Pi/9
				point := func(a, r float64) V3 { return at(r*math.Cos(a), r*math.Sin(a), .032-2*r*r) }
				col := ternRGB(i%2 == 0, hexc(0xdfb36a), hexc(0x926338))
				if i == 8 {
					col = pc
				}
				if j%2 == 0 {
					col = col.Scale(.9)
				}
				if i == 0 {
					m.Face(col, point(a, 0), point(a, r1), point(b, r1))
				} else {
					m.Face(col, point(a, r0), point(a, r1), point(b, r1), point(b, r0))
				}
			}
		}
	case kitMarine:
		shieldMesh(m, 4, center, ws, pc, st)
		m.SetMat(MatMetal)
		gold := hexc(0xeac47b)
		m.Face(gold, at(-.051, -.04, .025), at(.049, -.04, .025), at(.03, -.061, .025), at(-.035, -.061, .025))
		m.Face(gold, at(-.009, -.033, .025), at(.029, -.033, .025), at(-.009, .005, .025))
	default:
		return false
	}
	return true
}
