package main

import "math"

// 양손 장비는 먼저 손잡이 축을 정한 뒤 두 손을 그 위에 놓는다.
// 팔꿈치는 어깨와 손목을 잇는 선에 수직인 면에서 바깥·아래로 굽힌다.
func fieldGrip(l Look, pose humanPose, right, left V3, s float64, er, hr, el, hl *V3) {
	bend := func(sh, h V3, side float64) V3 {
		d := h.Sub(sh)
		f := v3(-.35, side*.75, -1)
		n := d.Norm()
		f = f.Sub(n.Mul(n.Dot(f))).Norm()
		return lerp3(sh, h, .5).Add(f.Mul(math.Sqrt(math.Max(0, .126*.126*s*s-d.Dot(d)*.25))))
	}
	p := func(x, y, z float64) V3 { return lerp3(right, left, .5).Add(v3(x, y, z).Mul(s)) }
	t := pose.attack
	switch l.Equipment {
	case kitLongAxe, kitDaneAxe, kitRhomphaia:
		a := 1.24
		*hr = p(.122, -.051, -.168)
		if pose.fight {
			a = 1.76 - t*1.91
			*hr = p(.088+.037*t, -.058, .068-.142*t)
		}
		*hl = hr.Add(v3(.101*math.Cos(a), .067, .101*math.Sin(a)).Mul(s))
	case kitSarissa:
		a := 1.22
		*hr = p(.106, -.063, -.156)
		if pose.fight {
			a = .28 - .26*t
			*hr = p(.067+.025*t, -.055, -.111+.054*t)
		}
		*hl = hr.Add(v3(.119*math.Cos(a), .029, .119*math.Sin(a)).Mul(s))
	case kitArambai, kitAtlatl, kitBomb, kitSling, kitBolas:
		if !pose.fight {
			return
		}
		*hr = p(-.064+.279*t, -.165, .095+.064*math.Sin(math.Pi*t)-.105*t)
		*er = bend(right, *hr, -1)
		return
	case kitEbony:
		if pose.fight {
			return
		}
		*hl = p(.122, .133, -.14+.009*pose.walk)
		*el = bend(left, *hl, 1)
		return
	case kitBoltCrew:
		*hr = p(.13, -.09, -.159)
		*hl = p(.13, .09, -.159)
	case kitShock:
		if !pose.fight {
			return
		}
		*hr = p(.087+.135*t, -.155, .043-.092*t)
		*er = bend(right, *hr, -1)
		return
	case kitLadder:
		*hr = p(.13+.065*t, -.067, -.115+.19*t)
		*hl = p(.13+.065*t, .067, -.115+.19*t)
	default:
		return
	}
	*er, *el = bend(right, *hr, -1), bend(left, *hl, 1)
}

// 각 단면의 등과 날을 이어 그린다. 깊게 휜 칼날도 오목 다각형의
// 삼각 분할에 의존하지 않고, 손목이 회전할 때 곡률을 유지한다.
func fieldBlade(m *Mesh, base, d, edge V3, s float64, metal RGB, sections [][3]float64) {
	var a, b, c V3
	for i, k := range sections {
		q := base.Add(d.Mul(k[0] * s)).Add(edge.Mul(k[1] * s))
		p := q.Sub(edge.Mul(k[2] * s))
		r := q.Add(edge.Mul(k[2] * s))
		mid := lerp3(p, r, .73)
		if i > 0 {
			m.Face(metal, a, p, mid, b)
			m.Face(metal.Mix(hexc(0xffffff), .6), b, mid, r, c)
		}
		a, b, c = p, mid, r
	}
}

func fieldWeapon(m *Mesh, l Look, hand, left, swingDir V3, s, t float64, pc, metal RGB, rest bool) bool {
	d := swingDir
	if !rest {
		a := 1.45 - 1.72*t
		d = v3(math.Cos(a), -.09, math.Sin(a)).Norm()
	}
	if l.Equipment == kitLongAxe || l.Equipment == kitDaneAxe || l.Equipment == kitRhomphaia || l.Equipment == kitSarissa {
		d = left.Sub(hand).Norm()
	}
	edge := v3(d.Z, 0, -d.X).Norm()
	p := func(x, y float64) V3 { return hand.Add(d.Mul(x * s)).Add(edge.Mul(y * s)) }
	rod := func(a, b V3, r float64, col RGB) { m.Rod(a, b, r*s, r*s, 6, col) }
	shaft := func(a, b float64) {
		m.SetMat(MatPlank)
		rod(p(a, 0), p(b, 0), .009, hexc(0x80512c))
		m.SetMat(MatMetal)
	}
	leather := hexc(0x573620)
	switch l.Equipment {
	case kitLongAxe, kitDaneAxe, kitFrancisca, kitRoyalAxe:
		axeLen := .41
		if l.Equipment == kitFrancisca || l.Equipment == kitRoyalAxe {
			axeLen = .255
		}
		shaft(-.073, axeLen)
		blade := [][3]float64{{0, -.032, .005}, {.035, -.033, .031}, {.087, -.05, .073}, {.098, -.048, .024}}
		if l.Equipment == kitFrancisca || l.Equipment == kitRoyalAxe {
			blade = [][3]float64{{-.01, -.019, .018}, {.021, -.017, .021}, {.042, -.011, .025}, {.068, -.023, .046}, {.084, -.033, .052}, {.094, -.045, .019}}
		}
		fieldBlade(m, p(axeLen, 0), edge, d, s, metal, blade)
		rod(p(axeLen-.044, 0), p(axeLen-.004, 0), .015, metal.Scale(.68))
	case kitRhomphaia:
		shaft(-.063, .19)
		rod(p(.157, 0), p(.19, 0), .012, metal.Scale(.7))
		fieldBlade(m, p(.19, 0), d, edge, s, metal, [][3]float64{{0, 0, .012}, {.1, .002, .014}, {.21, .019, .015}, {.29, .045, .012}, {.346, .075, .0005}})
	case kitSarissa:
		shaft(-.265, .77)
		fieldBlade(m, p(.77, 0), d, edge, s, metal, [][3]float64{{0, 0, .005}, {.026, 0, .014}, {.092, 0, .0005}})
		m.Rod(p(-.26, 0), p(-.309, 0), .012*s, .002*s, 5, metal.Scale(.8))
	case kitShotel, kitKarambit:
		rod(p(-.046, 0), p(.035, 0), .009, leather)
		if l.Equipment == kitShotel {
			rod(p(.029, -.026), p(.029, .026), .006, hexc(0xb5853f))
			fieldBlade(m, p(.032, 0), d, edge, s, metal, [][3]float64{{0, 0, .009}, {.061, -.035, .013}, {.128, -.055, .014}, {.183, -.053, .014}, {.232, -.026, .013}, {.262, .021, .011}, {.27, .077, .007}, {.259, .119, .0005}})
		} else {
			fieldBlade(m, p(.028, 0), d, edge, s, metal, [][3]float64{{0, 0, .013}, {.039, .002, .015}, {.075, .02, .013}, {.096, .051, .009}, {.101, .087, .0005}})
			var prev V3
			for i := 0; i <= 8; i++ {
				a := float64(i) * math.Pi / 4
				q := p(-.056+.013*math.Cos(a), .013*math.Sin(a))
				if i > 0 {
					rod(prev, q, .0035, leather)
				}
				prev = q
			}
		}
	case kitHammer:
		shaft(-.065, .289)
		rod(p(.268, -.049), p(.268, .055), .017, metal.Scale(.74))
		rod(p(.268, .044), p(.268, .077), .024, metal)
		m.Rod(p(.268, -.042), p(.242, -.112), .017*s, .004*s, 5, metal)
	case kitPaddle:
		shaft(-.068, .13)
		m.SetMat(MatPlank)
		// 넓은 노 모양 타격부 전체를 목재로 깎는다.
		m.Loft(p(.081, 0), d, edge, .286*s, []ring{
			{0, .009 * s, .008 * s, 0, 0, 0}, {.19, .021 * s, .008 * s, 0, 0, 0},
			{.45, .04 * s, .009 * s, 0, 0, 0}, {.87, .05 * s, .009 * s, 0, 0, 0},
			{1, .047 * s, .008 * s, 0, 0, 0},
		}, 8, 0, hexc(0x502b19), true)
		rod(p(.05, 0), p(.074, 0), .012, pc)
	case kitBomb:
		b := hand.Add(v3(.005, -.018, .031).Mul(s))
		iron := hexc(0x36353a)
		m.Sphere(b.X, b.Y, b.Z, .043*s, 9, iron)
		rod(b.Add(v3(0, 0, .036*s)), b.Add(v3(0, 0, .052*s)), .012, iron.Scale(1.35))
		m.SetMat(MatCloth)
		rod(b.Add(v3(0, 0, .05*s)), b.Add(v3(-.022, 0, .073).Mul(s)), .004, hexc(0xc9ab75))
	case kitArambai, kitAtlatl:
		d = v3(.68, -.2, .72).Norm()
		if !rest {
			a := .48 - .57*t
			d = v3(math.Cos(a), -.09, math.Sin(a)).Norm()
		}
		edge = v3(d.Z, 0, -d.X).Norm()
		start, end := -.109, .13
		if l.Equipment == kitAtlatl {
			start, end = -.143, .179
			shaft(-.15, .032)
			rod(p(-.144, 0), p(-.144, -.018), .005, leather)
			hand = p(0, -.014)
		}
		rod(p(start, 0), p(end, 0), .0045, hexc(0xa67238))
		m.Rod(p(end-.01, 0), p(end+.036, 0), .011*s, .001*s, 5, metal)
		m.SetMat(MatFur)
		for _, a := range []float64{0, 2.094, -2.094} {
			w := edge.Mul(math.Cos(a)).Add(d.Cross(edge).Mul(math.Sin(a)))
			m.Face(hexc(0xe3d5ad), p(start, 0), p(start+.059, 0), p(start+.027, 0).Add(w.Mul(.017*s)), p(start-.008, 0).Add(w.Mul(.014*s)))
		}
	case kitSling, kitBolas:
		m.SetMat(MatCloth)
		d = v3(.08, -.25, -1).Norm()
		if !rest {
			a := math.Pi * (1 - .95*t)
			d = v3(math.Cos(a), -.44, math.Sin(a)).Norm()
		}
		knot := hand.Add(d.Mul(.085 * s))
		cord := hexc(0xd1b487)
		if l.Equipment == kitBolas {
			rod(hand, knot, .004, cord)
			for i := -1; i <= 1; i++ {
				q := knot.Add(d.Mul((.107 + .025*float64(i)) * s)).Add(v3(0, -.048*float64(i*i), .061*float64(i)).Mul(s))
				rod(knot, q, .0038, cord)
				m.Sphere(q.X, q.Y, q.Z, .017*s, 6, leather)
			}
		} else {
			center := hand.Add(d.Mul(.19 * s))
			across := d.Cross(v3(0, 1, 0)).Norm()
			for _, sgn := range []float64{-1, 1} {
				q := center.Add(across.Mul(.031 * s * sgn))
				rod(hand.Add(across.Mul(.005*s*sgn)), q, .0032, cord)
			}
			m.Ellipsoid(center.Sub(across.Mul(.035*s)), center.Add(across.Mul(.035*s)), .018*s, 7, leather)
			q := center.Sub(d.Mul(.011 * s))
			m.Sphere(q.X, q.Y, q.Z, .016*s, 6, hexc(0x91897d))
		}
	default:
		return false
	}
	return true
}
