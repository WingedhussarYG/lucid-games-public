package main

import "math"

// Local art coordinates. The nose is +X. Only the finished mesh is scaled
// to the original selection footprint in periodUnit41.
type fieldPainter struct {
	m                                             *Mesh
	east                                          bool
	base, shade, band, metal, dark, canopy, ivory RGB
	phase, kick                                   float64
}

var flank42 = []float64{-1, 1}

func (p fieldPainter) panel(x, y, z, l, w, h float64, c RGB) {
	p.m.Box(x-l/2, y-w/2, z, x+l/2, y+w/2, z+h, c, c.Scale(1.13))
}
func (p fieldPainter) rod(a, b V3, r float64, c RGB) { p.m.Rod(a, b, r, r, 6, c) }
func (p fieldPainter) light(x, y, z, r float64, c RGB) {
	p.m.Glow(c, v3(x-r, y, z), v3(x, y-r, z+r), v3(x+r, y, z), v3(x, y+r, z-r))
}

// Tapered polygonal plates provide actual side walls at low camera angles.
func (p fieldPainter) plate(c RGB, h float64, pts ...V3) {
	n := len(pts)
	floor := make([]V3, n)
	for i, a := range pts {
		floor[i] = a.Sub(v3(0, 0, h))
	}
	if pts[1].Sub(pts[0]).Cross(pts[2].Sub(pts[0])).Z < 0 {
		for i := 0; i < n/2; i++ {
			j := n - 1 - i
			pts[i], pts[j] = pts[j], pts[i]
			floor[i], floor[j] = floor[j], floor[i]
		}
	}
	p.m.Face(c, pts...)
	for i := range pts {
		j := (i + 1) % n
		p.m.Face(c.Scale(.67), floor[i], floor[j], pts[j], pts[i])
	}
}
func (p fieldPainter) bevel(x, y, z, l, w, h, corner float64, c RGB) {
	a, b := l*.5, w*.5
	r := math.Min(corner, math.Min(a, b)*.83)
	p.plate(c, h, v3(x+a-r, y-b, z+h), v3(x+a, y-b+r, z+h), v3(x+a, y+b-r, z+h), v3(x+a-r, y+b, z+h), v3(x-a+r, y+b, z+h), v3(x-a, y+b-r, z+h), v3(x-a, y-b+r, z+h), v3(x-a+r, y-b, z+h))
}
func (p fieldPainter) fan(x, y, z, r float64, n int, phase float64, c RGB) {
	p.m.Cylinder(x, y, z-.01, .022, r*.145, 8, p.metal)
	for i := 0; i < n; i++ {
		a := phase + 2*math.Pi*float64(i)/float64(n)
		at := func(q, d float64) V3 { return v3(x, y, z).Add(rotZ(v3(q*r, d*r, 0), a)) }
		p.m.Face(c, at(.07, -.036), at(.98, -.082), at(1, .01), at(.1, .045))
		p.m.Face(p.ivory, at(.84, -.074), at(.96, -.08), at(.98, .014), at(.86, .021))
	}
}
func (p fieldPainter) engine(x, y, z, r, l float64, paint RGB) {
	a, b := v3(x+l*.5, y, z), v3(x-l*.5, y, z)
	p.m.Rod(b, a, r*.77, r, 9, paint)
	p.m.Rod(a, a.Add(v3(.025, 0, 0)), r, r*.94, 9, p.metal.Scale(1.35))
	p.m.Rod(a.Add(v3(.025, 0, 0)), a.Add(v3(.027, 0, 0)), r*.76, r*.77, 9, p.dark)
	p.m.Rod(b, b.Sub(v3(.052, 0, 0)), r*.81, r*.65, 9, p.dark)
	p.m.Rod(b.Sub(v3(.052, 0, 0)), b.Sub(v3(.055, 0, 0)), r*.49, r*.44, 7, hexc(0x75c8f6))
}
func (p fieldPainter) fin(x, y, z, l, h, rake float64, c RGB) {
	for _, side := range flank42 {
		root := v3(x, y+side*.009, z)
		tip := root.Add(v3(-rake, y*.23, h))
		p.m.Face(c, root, root.Add(v3(l, 0, 0)), tip.Add(v3(l*.39, 0, 0)), tip)
		p.m.Face(p.band, tip, tip.Add(v3(l*.39, 0, 0)), tip.Add(v3(l*.49, 0, -h*.22)), tip.Add(v3(.006, 0, -h*.22)))
	}
	p.rod(v3(x+l, y, z), v3(x-rake+l*.39, y*1.23, z+h), .006, p.ivory)
}
func (p fieldPainter) aircraft(s *SFUnit) {
	m := p.m
	hull := hexc(0x8999a2)
	if p.east {
		hull = hexc(0x587785)
	}
	if s.Role == RCapital || s.Key == "poza_folule" {
		p.skyDeck(s.Key == "poza_folule")
		return
	}
	if s.Key == "sofi_rozevir" {
		p.scoutRotor()
		return
	}
	if s.Key == "poza_rerobid" {
		p.troopFlight42()
		return
	}
	if s.Role == RGunship || s.Key == "poza_siege_d" {
		p.helicopter(s)
		return
	}
	type wing struct {
		span, root, sweep, tip, radius float64
		engines                        int
		twin, high                     bool
	}
	// Different planforms remain recognisable in a monochrome overhead view.
	w := wing{.47, .18, .31, .085, .063, 2, true, false}
	switch s.Key {
	case "sofi_budusas":
		w = wing{.62, .13, .083, .115, .121, 4, false, true}
		hull = hexc(0x808f79)
	case "sofi_strikejet":
		w = wing{.536, .196, .37, .137, .095, 1, false, false}
		hull = hexc(0x6d8078)
	case "sofi_rizapof":
		w = wing{.596, .20, .42, .132, .078, 2, false, false}
		hull = hexc(0x343e51)
	case "sofi_bekisaz":
		w = wing{.531, .095, .058, .132, .084, 2, true, false}
		hull = hexc(0x86866b)
	case "sofi_century":
		w = wing{.655, .185, .32, .12, .102, 4, false, false}
		hull = hexc(0xa2acaf)
	case "poza_mig":
		w = wing{.398, .26, .44, .034, .071, 2, true, false}
	}
	r := w.radius
	z := .158
	// Distinct upper and lower body rings, cockpit framing, radome and navigation strips.
	m.LatheAxis(v3(-.52, 0, z), v3(1, 0, 0), 1.067, [][2]float64{{0, r * .30}, {.14, r * .71}, {.36, r}, {.71, r}, {.85, r * .78}, {.94, r * .38}, {1, .002}}, 10, hull, true)
	m.Rod(v3(.418, 0, z), v3(.557, 0, z), r*.60, .002, 9, p.shade.Mix(p.dark, .65))
	if w.high || w.engines == 4 {
		m.Ellipsoid(v3(.234, 0, z+r*.64), v3(.462, 0, z+r*.47), r*.52, 9, p.canopy)
		for i := 0; i < 8; i++ {
			for _, k := range flank42 {
				p.panel(.23-.058*float64(i), k*r*.96, z+.008, .027, .012, .023, p.dark)
			}
		}
		p.bevel(-.365, 0, .073, .221, .16, .048, .026, p.metal)
	} else {
		m.Ellipsoid(v3(.054, 0, z+r*.78), v3(.384, 0, z+r*.61), r*.69, 10, p.dark)
		m.Ellipsoid(v3(.077, 0, z+r*.91), v3(.369, 0, z+r*.78), r*.57, 10, hexc(0x3c748c))
		p.rod(v3(.125, -r*.26, z+1.43*r), v3(.316, -r*.18, z+1.22*r), .006, hexc(0xc8e1dc))
		m.Rod(v3(.205, 0, z+r*.84), v3(.212, 0, z+r*.84), r*.64, r*.64, 10, hull)
	}
	if !w.twin && s.Key != "sofi_rizapof" {
		p.fin(-.484, 0, z, .21, .206, .056, hull)
	}
	for _, k := range flank42 {
		high := z + .017
		if w.high {
			high += .058
		}
		at := func(x, y, h float64) V3 { return v3(x, k*y, high+h) }
		a, b := w.root, w.root-w.sweep
		rear := -.212
		if s.Key == "sofi_strikejet" {
			rear = -.311
			p.plate(hexc(0x525e55), .012, at(.139, .078, .034), at(-.072, .319, .026), at(-.127, .305, .026), at(-.074, .072, .039))
			p.plate(hexc(0x9b997d), .009, at(-.116, .308, .03), at(-.17, .485, .035), at(-.25, .496, .034), at(-.197, .313, .035))
			p.rod(at(-.24, .472, -.021), at(-.049, .472, -.024), .029, p.metal)
			p.bevel(.021, k*.096, .124, .247, .081, .091, .019, p.shade)
			p.panel(.146, k*.096, .13, .009, .062, .073, p.dark)
			p.panel(-.231, k*.072, .199, .12, .036, .035, p.metal)
		}
		if s.Key == "sofi_rizapof" {
			rear = -.333
		}
		tip := w.span
		p.flightTrim(a, rear, b, w.tip, tip, high, k, hull, p.east, w.engines == 4)
		p.plate(hull, .026, at(a, .018, 0), at(b, tip, .012), at(b-w.tip, tip, .012), at(rear, .025, 0))
		p.plate(hull.Scale(.72), .005, at(rear+.01, .085, .003), at(b-w.tip+.009, tip*.93, .015), at(b-w.tip+.042, tip*.93, .015), at(rear+.068, .085, .003))
		p.plate(p.band, .009, at(b+.058*w.sweep, tip*.94, .016), at(b, tip, .017), at(b-w.tip, tip, .017), at(b-w.tip+.008, tip*.94, .016))
		p.rod(at(a, .038, .004), at(b, tip, .014), .006, hull.Scale(1.29))
		p.light(b, k*tip, high+.023, .013, hexc(0x7ae1d2))
		if k > 0 {
			p.light(b, k*tip, high+.025, .014, hexc(0xff6255))
		}
		if s.Key == "sofi_rizapof" {
			p.plate(p.dark, .018, at(-.02, .05, .01), at(-.245, .4, .014), at(-.319, .305, .013), at(-.264, .054, .01))
			p.plate(hull.Scale(1.15), .016, at(.19, .025, .02), at(-.296, .295, .015), at(-.225, .086, .022))
		} else if s.Key == "sofi_strikejet" {
			p.plate(hull, .017, at(-.29, .02, 0), at(-.449, .153, .011), at(-.49, .133, .011), at(-.414, .024, 0))
		} else {
			h := z + .031
			if w.high {
				h = .326
			}
			p.plate(hull.Scale(.96), .018, v3(-.253, k*.02, h), v3(-.417, k*tip*.48, h+.012), v3(-.497, k*tip*.48, h+.012), v3(-.462, k*.012, h))
			if w.twin {
				p.fin(-.449, k*.122, z+.027, .195, .148, .032, hull)
			}
		}
		if w.engines == 4 {
			for j := 0; j < 2; j++ {
				y := .202 + .194*float64(j)
				x := a - w.sweep*y/tip - .06
				p.panel(x, k*y, high-.087, .135, .021, .09, p.metal)
				p.engine(x, k*y, high-.1, .057, .213, hull)
				if w.high {
					for q := 0; q < 4; q++ {
						a := p.phase + math.Pi*.5*float64(q)
						p.rod(v3(x+.142, k*y, high-.1), v3(x+.142, k*y+.091*math.Cos(a), high-.1+.091*math.Sin(a)), .009, p.dark)
					}
				}
			}
		} else {
			if w.engines == 2 {
				ex, ey, ez := -.175, .085, z-.027
				if s.Key == "sofi_bekisaz" {
					ex, ey, ez = -.188, .137, z+.067
				}
				if s.Key == "sofi_rizapof" {
					ex, ey, ez = -.077, .124, z+.034
				}
				p.engine(ex, ey*k, ez, .059, .414, hull.Scale(.86))
			}
			if s.Key != "sofi_rizapof" {
				p.plate(hull.Scale(1.08), .016, at(.272, .032, .024), at(-.115, .223, .017), at(-.095, .043, .017))
				for j := 0; j < 2; j++ {
					y := .183 + .09*float64(j)
					x := a - w.sweep*y/tip - .112
					p.panel(x, k*y, high-.056, .093, .016, .049, p.metal)
					m.Rod(at(x-.11, y, -.063), at(x+.119, y, -.063), .019, .009, 6, p.ivory)
				}
			}
		}
		p.panel(-.174, k*r*.76, z+.033, .163, .021, .022, p.band)
	}
	if w.engines == 1 {
		p.engine(-.301, 0, z, .067, .39, hull)
	}
}
func (p fieldPainter) helicopter(s *SFUnit) {
	m := p.m
	c := p.base
	z := .173
	tandem := s.Key == "poza_siege" || s.Key == "poza_siege_d"
	if !p.east {
		c = hexc(0x475952)
		// Deep twin sponsons, a narrow blue-grey cabin and a bent tail.
		for _, k := range flank42 {
			p.bevel(.154, k*.101, .129, .344, .092, .067, .038, p.shade)
			p.plate(hexc(0x65705c), .028, v3(.312, k*.054, .224), v3(.169, k*.132, .208), v3(.046, k*.136, .199), v3(.085, k*.054, .217))
			p.panel(.195, k*.146, .146, .119, .012, .014, p.band)
			p.panel(-.094, k*.141, .239, .172, .054, .041, p.metal)
			p.rod(v3(-.211, k*.133, .27), v3(-.063, k*.133, .288), .033, p.dark)
			p.rod(v3(.331, k*.058, .118), v3(.382, k*.04, .103), .009, p.canopy)
		}
		p.bevel(-.052, 0, .293, .217, .133, .042, .033, c)
		p.rod(v3(-.581, 0, .266), v3(-.68, 0, .39), .029, c)
		p.rod(v3(.311, 0, .111), v3(.505, 0, .054), .016, p.dark)
		p.panel(.392, 0, .145, .12, .079, .051, p.dark)
		p.light(.452, 0, .175, .019, hexc(0xffc780))
	}
	m.Ellipsoid(v3(-.31, 0, z), v3(.443, 0, z), .129, 10, c)
	m.Rod(v3(-.10, 0, z), v3(-.648, 0, .274), .079, .028, 8, c)
	p.fin(-.645, 0, .234, .11, .177, .051, c)
	if p.east {
		p.panel(-.536, 0, .241, .094, .323, .02, p.band)
		for _, k := range flank42 {
			p.fin(-.633, k*.136, .239, .12, .111, .021, p.shade)
		}
	} else {
		p.panel(-.552, 0, .268, .072, .247, .014, c)
		p.panel(-.537, 0, .291, .065, .075, .043, p.band)
	}
	for j := 0; j < 2; j++ {
		x := .138 + .132*float64(j)
		h := .254 - .035*float64(j)
		m.Ellipsoid(v3(x-.108, 0, h), v3(x+.131, 0, h), .078, 8, p.canopy)
		p.rod(v3(x-.013, -.063, h+.038), v3(x+.062, .049, h+.045), .009, p.dark)
	}
	for _, k := range flank42 {
		if p.east {
			p.engine(-.084, k*.105, .28, .053, .253, p.shade)
		} else {
			p.engine(-.109, k*.147, .276, .062, .298, c)
		}
		p.plate(c, .032, v3(.159, k*.059, .2), v3(.058, k*.335, .158), v3(-.052, k*.346, .158), v3(-.076, k*.069, .2))
		for j := 0; j < 2; j++ {
			y := k * (.186 + .098*float64(j))
			if j == 0 || tandem {
				m.Rod(v3(-.115, y, .128), v3(.148, y, .128), .049, .05, 8, p.shade)
				for q := 0; q < 5; q++ {
					u := float64(q) * 2 * math.Pi / 5
					p.panel(.15, y+.027*math.Cos(u), .119+.027*math.Sin(u), .008, .015, .016, p.dark)
				}
			} else {
				for _, h := range flank42 {
					m.Rod(v3(-.091, y, .126+h*.023), v3(.137, y, .126+h*.023), .022, .01, 6, p.ivory)
				}
			}
		}
		p.rod(v3(-.108, k*.062, .109), v3(-.13, k*.146, .049), .013, p.dark)
		m.Rod(v3(-.13, k*.125, .048), v3(-.13, k*.17, .048), .042, .042, 8, p.dark)
		p.panel(.012, k*.119, .157, .102, .018, .067, p.band)
		p.panel(-.082, k*.132, .172, .081, .016, .047, p.canopy)
		for i := 0; i < 5; i++ {
			p.rod(v3(-.146+.023*float64(i), k*.151, .273), v3(-.118+.023*float64(i), k*.13, .327), .005, p.dark)
		}
		p.rod(v3(.154, k*.064, .273), v3(.255, k*.064, .255), .008, c)
		p.light(.056, k*.335, .168, .012, p.band)
	}
	m.Dome(.319, 0, .059, .063, .085, 8, p.dark)
	p.light(.361, 0, .094, .015, hexc(0x78d2e9))
	if tandem {
		p.rod(v3(.327, 0, .095), v3(.548-p.kick, 0, .128), .026, p.metal)
	}
	p.rod(v3(0, 0, .235), v3(0, 0, .433), .019, p.dark)
	if tandem {
		if s.Key == "poza_siege_d" {
			for _, k := range flank42 {
				p.rod(v3(.111, k*.081, .153), v3(.209, k*.281, .017), .026, p.metal)
				p.panel(.209, k*.281, .006, .159, .084, .025, c)
				p.panel(-.19, k*.192, .009, .236, .089, .029, c)
			}
			p.phase = .31
		}
		p.fan(0, 0, .368, .485, 3, p.phase, p.dark)
		p.fan(0, 0, .434, .485, 3, -p.phase+.66, p.metal)
	} else {
		n := 4
		if p.east {
			n = 5
		}
		p.fan(0, 0, .39, .532, n, p.phase, p.dark)
		if !p.east {
			m.Dome(0, 0, .437, .077, .048, 9, c)
		}
		for j := 0; j < 4; j++ {
			a := p.phase + float64(j)*math.Pi/2
			p.rod(v3(-.636, .023, .31), v3(-.636+.106*math.Cos(a), .023, .31+.106*math.Sin(a)), .01, p.metal)
		}
	}
}
func (p fieldPainter) skyDeck(battleship bool) {
	c := p.base.Mix(p.metal, .64)
	m := p.m
	m.LatheAxis(v3(-.53, 0, .176), v3(1, 0, 0), 1.109, [][2]float64{{0, .055}, {.18, .136}, {.67, .161}, {.9, .118}, {1, .012}}, 10, c, true)
	p.bevel(-.01, 0, .204, 1.02, .395, .111, .085, p.shade)
	for _, k := range flank42 {
		for j := 0; j < 4; j++ {
			x := -.423 + .276*float64(j)
			p.bevel(x, .209*k, .157, .201, .104, .131, .032, c)
			p.panel(x, k*.265, .186, .131, .007, .019, p.band)
			p.m.Cylinder(x, k*.246, .101, .054, .083, 10, p.dark)
			p.m.Cylinder(x, k*.246, .093, .017, .064, 10, hexc(0x6adced))
			p.fan(x, k*.245, .292, .087, 5, p.phase*k, p.metal)
		}
		p.engine(-.337, k*.135, .125, .062, .362, c)
	}
	if battleship {
		p.bevel(-.087, 0, .305, .282, .232, .081, .032, c)
		for _, x := range []float64{-.337, .172, .367} {
			m.Frustum(x, 0, .305, .079, .109, .076, 9, p.metal)
			for _, k := range flank42 {
				p.rod(v3(x, k*.039, .36), v3(x+.206-p.kick, k*.039, .406), .018, p.dark)
			}
		}
	} else {
		p.bevel(0, 0, .307, 1.124, .412, .025, .07, p.dark)
		for _, y := range []float64{-.149, .039, .148} {
			p.panel(0, y, .333, 1.023, .008, .005, p.ivory)
		}
		for i := 0; i < 10; i++ {
			p.panel(.45-.102*float64(i), -.054, .334, .053, .012, .005, hexc(0xeebb51))
		}
		for i := 0; i < 3; i++ {
			x := .107 + float64(i)*.136
			p.panel(x, .093, .336, .114, .017, .014, p.ivory)
			m.Face(c, v3(x+.054, .093, .355), v3(x-.044, .043, .355), v3(x-.044, .141, .355))
		}
	}
	y := .105
	if battleship {
		y = 0
	}
	p.bevel(-.176, y, .332, .235, .097, .122, .021, c)
	p.panel(-.163, y, .427, .214, .117, .031, p.canopy)
	p.panel(-.155, y, .458, .18, .125, .014, p.band)
	p.rod(v3(-.212, y, .453), v3(-.212, y, .604), .011, p.metal)
	p.panel(-.212, y, .534, .034, .147, .019, p.dark)
	p.light(-.212, y, .605, .016, hexc(0xf4bd62))
}

// Glazed scout pod, open skids and a tail hoop distinguish a light rotorcraft
// from the enclosed, wheeled gunships even when the team paint is hidden.
func (p fieldPainter) scoutRotor() {
	m := p.m
	c := p.base.Mix(p.metal, .64)
	m.Ellipsoid(v3(-.264, 0, .252), v3(.166, 0, .252), .149, 12, c)
	m.Ellipsoid(v3(-.071, 0, .244), v3(.326, 0, .23), .144, 14, hexc(0x407d92))
	for _, k := range flank42 {
		for _, x := range []float64{-.15, .144} {
			p.rod(v3(x, k*.065, .172), v3(x-.017, k*.156, .04), .014, p.metal)
		}
		m.TubePath([]V3{v3(-.267, k*.156, .039), v3(.209, k*.156, .039), v3(.267, k*.156, .079)}, .014, .012, 7, p.dark)
		m.TubePath([]V3{v3(.06, k*.094, .134), v3(.06, k*.155, .231), v3(.06, k*.113, .344), v3(.06, 0, .39)}, .008, .009, 6, c)
		p.panel(-.083, k*.146, .209, .169, .018, .038, p.band)
		p.bevel(-.068, k*.202, .142, .226, .066, .065, .016, c)
		p.light(-.072, k*.23, .179, .015, p.ivory)
	}
	m.TubePath([]V3{v3(.316, 0, .204), v3(.306, 0, .279), v3(.234, 0, .354), v3(.061, 0, .391)}, .009, .006, 6, p.metal)
	m.Rod(v3(-.112, 0, .217), v3(-.672, 0, .302), .066, .019, 10, c)
	m.Torus(v3(-.69, 0, .343), v3(0, 1, 0), .092, .018, 16, 6, c)
	for i := 0; i < 7; i++ {
		a := 2*p.phase + float64(i)*math.Pi*2/7
		p.rod(v3(-.69, 0, .343), v3(-.69+.086*math.Cos(a), 0, .343+.086*math.Sin(a)), .008, p.dark)
	}
	p.panel(-.508, 0, .284, .067, .273, .019, p.band)
	p.rod(v3(-.067, 0, .347), v3(-.067, 0, .462), .021, p.metal)
	p.fan(-.067, 0, .463, .512, 2, p.phase+.69, p.metal)
	m.Cylinder(-.067, 0, .461, .031, .036, 9, c)
	m.Dome(.219, 0, .071, .051, .067, 9, p.dark)
	p.light(.256, 0, .104, .016, hexc(0x76cdd9))
}
func (p fieldPainter) flightTrim(front, rear, tip, chord, span, h, side float64, paint RGB, eastern, heavy bool) {
	// Each strip follows the trapezoid and dihedral of its own wing.
	pt := func(t, u float64) V3 {
		x0 := rear*(1-t) + (tip-chord)*t
		x1 := front*(1-t) + tip*t
		return v3(x0+(x1-x0)*u, side*(.022+(span-.022)*t), h+.012*t+.0038)
	}
	shade := paint.Scale(.67)
	for i := 1; i < 6; i++ {
		t := .17 + .135*float64(i)
		p.m.Groove(pt(t, .095), pt(t, .904), v3(0, 0, 1), .0031, shade)
		p.m.Groove(pt(t+.013, .095), pt(t+.013, .904), v3(0, 0, 1), .0025, paint.Scale(1.23))
	}
	for _, u := range []float64{.247, .713, .9} {
		p.m.Groove(pt(.19, u), pt(.91, u), v3(0, 0, 1), .0031, shade)
	}
	for i := 0; i < 3; i++ {
		t := .431 + .148*float64(i)
		p.plate(paint.Scale(1+.075*float64(i)), .004, pt(t, .27), pt(t+.093, .27), pt(t+.093, .69), pt(t, .69))
	}
	// A pale roundel for the west and a three-part chevron for the east.
	loc := pt(.706, .489)
	r := .021
	if heavy {
		r = .027
	}
	if eastern {
		for i := 0; i < 3; i++ {
			v := .623 + float64(i)*.042
			p.rod(pt(v, .36), pt(v+.038, .651), .006, p.band)
		}
	} else {
		p.m.Cylinder(loc.X, loc.Y, loc.Z+.004, .004, r, 12, p.ivory)
		p.m.Cylinder(loc.X, loc.Y, loc.Z+.008, .004, r*.68, 10, p.band)
	}
}

// A broad, windowed troop cabin and a long raised boom distinguish the
// eastern transport from the short coaxial helicopter, even in silhouette.
func (p fieldPainter) troopFlight42() {
	m := p.m
	sage, clay, belly := hexc(0x737d51), hexc(0x998858), hexc(0x78898a)
	m.LatheAxis(v3(-.398, 0, .202), v3(1, 0, 0), .883, [][2]float64{{0, .052}, {.16, .139}, {.23, .151}, {.57, .15}, {.74, .127}, {.92, .093}, {1, .021}}, 12, sage, true)
	p.bevel(-.044, 0, .051, .557, .253, .087, .061, belly)
	p.bevel(-.062, 0, .257, .42, .238, .081, .055, clay)
	m.Rod(v3(-.263, 0, .218), v3(-.744, 0, .35), .088, .022, 9, sage)
	p.fin(-.718, 0, .303, .161, .174, .035, sage)
	p.rod(v3(-.706, 0, .366), v3(-.737, 0, .456), .021, p.shade)
	p.panel(-.574, 0, .306, .101, .337, .022, clay)
	for _, k := range flank42 {
		p.engine(-.061, k*.074, .339, .062, .301, p.shade)
		p.panel(-.56, k*.142, .329, .086, .051, .011, p.band)
		p.plate(clay, .041, v3(.117, k*.11, .236), v3(-.023, k*.409, .147), v3(-.126, k*.409, .147), v3(-.06, k*.105, .23))
		p.plate(p.band, .022, v3(.007, k*.364, .164), v3(-.023, k*.409, .152), v3(-.126, k*.409, .152), v3(-.115, k*.364, .164))
		m.Rod(v3(-.17, k*.296, .117), v3(.092, k*.296, .117), .044, .051, 9, belly)
		m.Rod(v3(.09, k*.296, .117), v3(.104, k*.296, .117), .043, .043, 9, p.dark)
		p.rod(v3(-.118, k*.401, .136), v3(.124, k*.401, .136), .017, p.metal)
		p.rod(v3(-.13, k*.113, .118), v3(-.203, k*.192, .052), .013, p.metal)
		m.Rod(v3(-.203, k*.179, .052), v3(-.203, k*.214, .052), .049, .049, 9, p.dark)
		// The cabin doors and segmented greenhouse remain visible at map zoom.
		p.bevel(-.096, k*.14, .107, .304, .022, .161, .01, p.shade)
		p.panel(-.094, k*.155, .13, .281, .009, .128, sage)
		for i := 0; i < 4; i++ {
			x := -.21 + .069*float64(i)
			p.panel(x, k*.161, .19, .052, .014, .051, p.dark)
			p.panel(x, k*.169, .198, .041, .006, .035, p.canopy)
		}
		p.rod(v3(-.228, k*.161, .134), v3(.035, k*.161, .134), .006, p.metal)
		p.panel(.096, k*.139, .159, .057, .018, .081, p.band)
		p.rod(v3(.173, k*.08, .329), v3(.249, k*.081, .235), .009, clay)
		p.light(-.038, k*.408, .156, .015, p.band)
	}
	for i := 0; i < 2; i++ {
		x, h := .185+.142*float64(i), .292-.069*float64(i)
		m.Ellipsoid(v3(x-.073, 0, h), v3(x+.102, 0, h-.02), .091, 10, p.dark)
		m.Ellipsoid(v3(x-.067, 0, h+.014), v3(x+.101, 0, h-.004), .082, 10, hexc(0x406772))
		p.rod(v3(x-.047, 0, h+.095), v3(x+.091, 0, h+.072), .009, clay)
	}
	p.rod(v3(.315, 0, .133), v3(.333, 0, .047), .014, p.metal)
	m.Rod(v3(.333, -.025, .042), v3(.333, .025, .042), .038, .038, 9, p.dark)
	p.rod(v3(-.041, 0, .326), v3(-.041, 0, .474), .025, p.metal)
	p.fan(-.041, 0, .469, .595, 5, p.phase, p.dark)
	for i := 0; i < 3; i++ {
		a := p.phase + float64(i)*math.Pi*2/3
		p.rod(v3(-.723, .028, .421), v3(-.723+.103*math.Cos(a), .028, .421+.103*math.Sin(a)), .012, p.ivory)
	}
}
