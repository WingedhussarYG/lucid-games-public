package main

import "math"

// All coordinates here are in the existing five-unit wonder design space.
// The construction renderer owns the conversion to the eight-cell footprint.

// Long aisled nave, vaulted crossing, twin turrets at the gables and the
// priory cloister south of the church. The 1318 skyline is conjectural.
func stAndrews(m *Mesh, c *CivData, pc RGB) {
	wall, trim, roof, glass := hexc(0xc19c74), hexc(0xe6c9a3), hexc(0x52616b), hexc(0x233749)
	m.SetMat(MatGround)
	wplatform(m, hexc(0x89915c), .06)
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(.18, .94, .06, 4.7, 2.88, .14, wall, trim)
	basilicaA60(m, .32, 4.51, 1.95, .44, .83, .14, .88, 1.2, 1.74, .55, wall, roof, MatSlate)
	for x := .48; x < 4.47; x += .32 {
		if x > 1.44 && x < 2.49 {
			continue
		}
		wyA60(m, 2.39).win(glass, trim, x, 1.3, 1.62, .13, 2, true)
		wing := wyA60(m, 2.78)
		wing.win(glass, trim, x, .27, .77, .15, 2, true)
		wing.butt(wall, x-.13, .07, .14, .86, .1)
	}
	m.Box(1.47, .4, .06, 2.47, 3.39, 1.69, wall, wall)
	gableA60(m, false, 1.47, .4, 2.47, 3.39, 1.69, .59, .04, roof, wall, MatSlate)
	m.Begin(2)
	m.SetMat(MatCut)
	for _, w := range []wallA60{wxA60(m, 4.51), wyA60(m, 3.39)} {
		x := 1.95
		w.arch(trim, x, .13, .94, .53, true)
		w.arch(glass, x, .13, .85, .4, true)
		for i := -1; i <= 1; i++ {
			w.win(glass, trim, x+float64(i)*.26, 1.02, 1.66-.1*math.Abs(float64(i)), .18, 2, true)
		}
		w.rose(glass, trim, x, 1.86, .12, 8)
	}
	for _, x := range []float64{.33, 4.46} {
		for _, y := range []float64{1.5, 2.4} {
			turretA60(m, x, y, .14, 2.27, .135, .5, wall, roof)
			for _, z := range []float64{.83, 1.43, 2.18} {
				m.Cylinder(x, y, z, .05, .15, 8, trim)
			}
		}
	}
	m.Box(1.53, 1.51, 1.7, 2.41, 2.39, 2.96, wall, trim)
	for _, w := range []wallA60{wxA60(m, 2.41), wyA60(m, 2.39)} {
		for i := -1; i <= 1; i++ {
			w.win(glass, trim, 1.96+float64(i)*.24, 2.37, 2.82, .14, 1, true)
		}
	}
	m.Crenel(1.53, 1.51, 2.41, 2.39, 2.96, .075, trim)
	m.Pyramid(1.52, 1.5, 2.42, 2.4, 2.97, .56, roof)
	crossA60(m, 1.97, 1.95, 3.53, .24, true, cGold)
	m.Begin(3)
	// A low, open arcade keeps the transept visible.
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		for j := 0; j < 8; j++ {
			u := -.8 + .2*float64(j)
			x, y := 3.45+u*math.Cos(a)-.8*math.Sin(a), 3.69+u*math.Sin(a)+.8*math.Cos(a)
			m.SetMat(MatCut)
			m.Cylinder(x, y, .06, .27, .036, 6, wall)
			m.Cylinder(x, y, .32, .06, .056, 6, trim)
			m.SetMat(MatSlate)
			oboxB60(m, x+.1*math.Cos(a), y+.1*math.Sin(a), .38, .46, .102, .13, a, roof, roof)
		}
	}
	m.Flag(4.65, 3.22, .06, .94, pc)
}

// A court surrounded by a timber enclosure. The banquet hall, assembly hall
// and river palace have separate plans, roof profiles and access routes.
func timberCourt(m *Mesh, c *CivData, pc RGB) {
	wood, pale, roof := hexc(0x7a4b2c), hexc(0xc18c50), hexc(0x5d4031)
	river, norse := c.Key == "paurava", c.Key == "norse"
	m.SetMat(MatGround)
	wplatform(m, hexc(0xa79867), .07)
	right := 4.58
	if river {
		right = 4.05
		m.SetMat(MatFlat)
		m.Box(4.16, .1, .07, 4.91, 4.9, .095, cTeal, hexc(0x4e8a8d))
		for i := 0; i < 13; i++ {
			x := 4.3 + .4*hashF60(i)
			y := .24 + .34*float64(i)
			m.Box(x, y, .095, x+.02, y+.19, .1, cWhite, cWhite)
		}
		m.SetMat(MatPlank)
		for i := 0; i < 8; i++ {
			y := 2.75 + float64(i)*.074
			m.Box(4.03, y, .1, 4.72, y+.066, .16, wood, pale)
		}
		for _, y := range []float64{2.78, 3.28} {
			m.Cylinder(4.65, y, .09, .25, .04, 7, wood)
		}
		roof = hexc(0xb69754)
	} else if norse {
		roof = hexc(0x797844)
	}
	m.Begin(1)
	eaFenceRect(m, 3, .33, .33, right, 4.58, .54, .072, 1.0, wood, RGB{}, false)
	for _, x := range []float64{.4, right - .08} {
		for _, y := range []float64{.4, 4.5} {
			woodTower(m, x, y, .17, .93, wood, roof)
		}
	}
	x1 := right - .53
	m.SetMat(MatPlank)
	m.Box(.82, .79, .07, x1, 2.79, .29, wood, pale)
	stairD60(m, 2.26, 2.79, 0, 1, .07, .29, .5, .97, 5, pale)
	m.Box(.91, .89, .29, x1-.09, 2.46, 1.42, wood, wood)
	for i := 0; i < 11; i++ {
		x := .9 + float64(i)*(x1-1)/10
		m.Rod(v3(x, 2.68, .29), v3(x, 2.68, 1.45), .052, .042, 7, pale)
		m.Cylinder(x, 2.68, 1.32, .12, .068, 7, cGold)
		if i%2 == 1 {
			m.WinY(2.46, x, .7, 1.18, .15, darkDoor, false)
		}
	}
	door(m, wface{'y', 2.46}, 2.26, .48, .29, .83)
	for _, z := range []float64{.46, 1.18, 1.36} {
		m.Box(.89, 2.46, z, x1-.08, 2.49, z+.04, pale, pale)
		m.Box(x1-.09, .9, z, x1-.055, 2.46, z+.04, pale, pale)
	}
	m.Begin(2)
	if river {
		m.SetMat(MatThatch)
		m.Hip(.76, .74, x1+.09, 2.79, 1.41, .77, .12, .6, roof)
		m.Hip(1.18, 1.13, x1-.33, 2.4, 1.99, .53, .1, .55, roof)
	} else {
		m.SetMat(MatPlank)
		m.GableX(.8, .82, x1, 2.74, 1.42, .98, .16, roof, pale)
		for _, x := range []float64{.67, x1 + .13} {
			for _, sg := range []float64{-1, 1} {
				m.Rod(v3(x, 1.78+sg*1.07, 1.36), v3(x, 1.78-sg*.2, 2.61), .048, .031, 6, pale)
			}
		}
		m.Rod(v3(.62, 1.78, 2.44), v3(x1+.18, 1.78, 2.44), .044, .044, 6, pale)
		for i := 0; i < 11; i++ {
			x := .81 + float64(i)*(x1-.85)/10
			m.Rod(v3(x, 1.78, 2.43), v3(x, 2.89, 1.31), .024, .022, 4, roof.Scale(1.4))
		}
	}
	m.Begin(3)
	// Central hearth, long benches and vessels, or a pair of open pavilions.
	for _, x := range []float64{1.14, right - .77} {
		m.SetMat(MatPlank)
		if river {
			for _, dx := range []float64{-.29, .29} {
				for _, y := range []float64{3.28, 3.97} {
					m.Cylinder(x+dx, y, .07, .68, .04, 6, wood)
				}
			}
			m.SetMat(MatThatch)
			m.Pyramid(x-.42, 3.15, x+.42, 4.1, .75, .43, roof)
		} else {
			m.Box(x-.16, 3.24, .07, x+.16, 4.12, .28, wood, pale)
			for _, dx := range []float64{-.34, .34} {
				m.Box(x+dx-.05, 3.22, .07, x+dx+.05, 4.1, .18, wood, pale)
			}
			for j := 0; j < 5; j++ {
				m.Cylinder(x, 3.34+.16*float64(j), .28, .09, .043, 6, cGold)
			}
		}
	}
	for _, x := range []float64{1.61, 2.91} {
		m.Flag(x, 2.96, .07, 1.47, pc)
		if !norse && !river {
			tugH60(m, x, 4.5, .07, 1.22, hexc(0xe6d7ae))
		}
	}
	if norse {
		for i := 0; i < 7; i++ {
			discG60(m, true, 2.75, 1.15+.34*float64(i), .93, .12, 10, ternRGB(i%2 == 0, pc, cWhite))
		}
	}
}

// Thirteen rounded domes in three heights, five apses and lower galleries.
// The later Baroque cupolas and cladding are omitted.
func kyivSophia(m *Mesh, c *CivData, pc RGB) {
	brick, cream, lead := hexc(0x9c553b), hexc(0xdfc9a6), hexc(0x586e79)
	m.SetMat(MatGround)
	wplatform(m, hexc(0x97a06a), .08)
	m.Begin(1)
	m.SetMat(MatBrick)
	for i := 0; i < 3; i++ {
		a := .48 + .48*float64(i)
		h := .77 + .47*float64(i)
		stripedBoxB60(m, a, a, .08, 5-a, 5-a, h, 5, brick, cream)
		for j := 0; j < 9-2*i; j++ {
			s := a + (5-2*a)*(float64(j)+.5)/float64(9-2*i)
			for _, w := range []wallB60{wallYB60(5-a, 0), wallXB60(5-a, 0)} {
				winFB60(m, w, s, h-.35, .16, .28, .03, 1, cream, darkDoor)
			}
		}
	}
	for i := -2; i <= 2; i++ {
		y := 2.5 + .65*float64(i)
		h := 1.22 - .19*math.Abs(float64(i))
		m.Cylinder(4.44, y, .08, h, .31, 14, brick)
		for k := 1; k <= 5; k++ {
			m.Cylinder(4.44, y, .08+h*float64(k)/6, .045, .315, 14, cream)
		}
		m.Dome(4.44, y, h+.08, .33, .22, 14, lead)
		m.WinX(4.75, y, .33, .62, .083, darkDoor, true)
	}
	m.Begin(2)
	for i := -2; i <= 2; i++ {
		for j := -2; j <= 2; j++ {
			d := i*i + j*j
			if d > 4 {
				continue
			}
			x, y := 2.5+.78*float64(i), 2.5+.78*float64(j)
			r, z := .26, 1.86
			if d == 4 {
				z = 1.43
			}
			if d == 1 {
				r, z = .33, 2.16
			}
			if d == 0 {
				r, z = .52, 2.82
			}
			m.SetMat(MatBrick)
			m.Cylinder(x, y, .76, z-.76, r, 12, brick)
			for _, dz := range []float64{.04, .38} {
				m.Cylinder(x, y, z-dz, .037, r+.024, 12, cream)
			}
			for k := 0; k < 10; k++ {
				a := math.Pi * float64(k) / 5
				winB60(m, wallAB60(x, y, r, a, z-.32), 0, 0, r*.22, .22, 1, darkDoor)
			}
			m.SetMat(MatSlate)
			m.Dome(x, y, z, r+.034, r*.92, 14, lead)
			crossB60(m, x, y, z+r*.92, .19, cGold, true)
		}
	}
	m.Begin(3)
	m.SetMat(MatCut)
	stairD60(m, 2.5, 4.53, 0, 1, .08, .22, .37, 1.04, 5, cream)
	wyA60(m, 4.52).arch(darkDoor, 2.5, .22, .72, .34, false)
	m.Flag(.5, 4.63, .08, .89, pc)
}

func cumanKurgans(m *Mesh, c *CivData, pc RGB) {
	grass, stone := hexc(0x929455), hexc(0xcab68c)
	m.SetMat(MatGround)
	wplatform(m, grass.Scale(.84), .06)
	for i, q := range [][4]float64{{1.72, 1.69, 1.5, .95}, {3.8, 1.24, .87, .52}, {1.06, 3.75, .83, .48}} {
		x, y, r, h := q[0], q[1], q[2], q[3]
		m.Begin(1)
		m.SetMat(MatGround)
		m.Lathe(x, y, .06, h, [][2]float64{{0, r}, {.44, .79 * r}, {.77, .56 * r}, {1, .28 * r}}, 24, grass.Scale(1+.06*float64(i)), true)
		m.SetMat(MatRock)
		for k := 0; k < 23; k++ {
			a := 2 * math.Pi * float64(k) / 23
			rockF60(m, x+.92*r*math.Cos(a), y+.92*r*math.Sin(a), .08, .11*r, .08*r, .16*r, .62, 5, k+6*i, stone.Scale(.82))
		}
	}
	m.Begin(2)
	m.SetMat(MatGround)
	m.Box(2.17, 2.42, .06, 4.63, 4.68, .1, cMud, hexc(0xc2ab7d))
	m.Begin(3)
	m.SetMat(MatRock)
	for i, q := range [][3]float64{{1.72, 1.69, 1.01}, {3.8, 1.24, .58}, {1.06, 3.75, .54}, {2.47, 3.05, .1}, {3.11, 2.77, .1}, {3.78, 2.77, .1}, {4.27, 3.22, .1}, {2.45, 4.02, .1}, {4.23, 4.02, .1}} {
		x, y, z := q[0], q[1], q[2]
		h := .72 + hashF60(i)*.19
		if i == 0 {
			h = 1.26
		}
		col := stone.Scale(.88 + .13*hashF60(i+8))
		m.Frustum(x, y, z, h*.77, .136*h, .17*h, 8, col)
		m.Ellipsoid(v3(x, y, z+h*.7), v3(x, y, z+h), h*.124, 8, col)
		m.Cylinder(x, y, z+h*.35, h*.045, .16*h, 8, col.Scale(.7))
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x+s*.154*h, y, z+.64*h), v3(x+s*.07*h, y+.18*h, z+.45*h), .048*h, .039*h, 6, col)
			m.Sphere(x+s*.045*h, y+.117*h, z+.865*h, .015*h, 5, col.Scale(.47))
		}
		m.Frustum(x, y+.19*h, z+.38*h, .091*h, .04*h, .081*h, 8, col.Scale(.72))
	}
	slabF60(m, 3.38, 3.82, .45, .27, .1, .15, 0, 10, 21, stone)
	for j := 0; j < 3; j++ {
		m.Cylinder(3.2+.18*float64(j), 3.82, .26, .072, .06, 8, hexc(0xac6739))
	}
	m.Flag(.38, 2.8, .06, 1.1, pc)
}

// The Western Baray project is still BWonder. The spillway shows its function
// without representing the complete reservoir or claiming an exact gate plan.
func westBaray(m *Mesh, c *CivData, pc RGB) {
	earth, sand, stone, wood := hexc(0xa26e45), hexc(0xc4a67d), hexc(0x8a5b39), hexc(0x694329)
	m.SetMat(MatGround)
	wplatform(m, hexc(0x8f9957), .06)
	m.SetMat(MatFlat)
	m.Box(.13, .12, .06, 4.87, 2.26, .45, cTeal, hexc(0x498d95))
	m.Box(1.66, 2.23, .06, 3.34, 4.9, .11, cTeal, hexc(0x5f9e99))
	for i := 0; i < 33; i++ {
		x, y := .28+3.96*hashF60(i), .25+1.7*hashF60(2*i+4)
		m.Box(x, y, .45, x+.11+.16*hashF60(3*i), y+.017, .46, cTeal, hexc(0x97c4be))
	}
	m.Begin(1)
	m.SetMat(MatMud)
	for _, x := range []float64{.11, 3.21} {
		taperH60(m, x, 1.94, x+1.68, 3.58, .06, .78, .34, earth, sand)
		m.SetMat(MatCut)
		for row := 0; row < 4; row++ {
			z := .1 + .16*float64(row)
			y := 3.54 - .074*float64(row)
			for k := 0; k < 5; k++ {
				u := x + .14 + .28*float64(k)
				m.Box(u, y-.15, z, u+.272, y, z+.15, stone.Scale(1+.12*hashF60(k+row)), sand)
			}
		}
		stairD60(m, x+.75, 3.2, 0, 1, .06, .78, 1.02, .54, 8, sand)
		m.SetMat(MatMud)
	}
	// Three stepped piers divide two timber sluice leaves. Water falls into
	// the lower canal in separate strips, visible even at half scale.
	m.Begin(2)
	m.SetMat(MatCut)
	for _, x := range []float64{1.64, 2.5, 3.36} {
		for i := 0; i < 6; i++ {
			z := .06 + .16*float64(i)
			d := .21 - .012*float64(i)
			m.Box(x-d, 1.86+d, z, x+d, 3.61-.07*float64(i), z+.156, stone.Scale(1+.08*float64(i%2)), sand)
		}
		m.Box(x-.21, 2.03, 1.02, x+.21, 3.28, 1.11, sand, sand)
		for _, y := range []float64{2.29, 2.91} {
			m.Cylinder(x, y, 1.1, .78, .073, 8, wood)
		}
	}
	m.SetMat(MatPlank)
	for _, y := range []float64{2.29, 2.91} {
		m.Box(1.4, y-.062, 1.78, 3.6, y+.062, 1.9, wood, sand)
	}
	m.Begin(3)
	for _, x := range []float64{2.07, 2.93} {
		m.SetMat(MatPlank)
		for i := 0; i < 7; i++ {
			z := .33 + .099*float64(i)
			m.Box(x-.32, 2.51, z, x+.32, 2.69, z+.096, wood.Scale(1+.14*float64(i%2)), sand)
		}
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x+s*.16, 2.71, .4), v3(x+s*.16, 2.71, 1.73), .025, .026, 6, sand)
		}
		m.Rod(v3(x-.39, 2.63, 1.7), v3(x+.39, 2.63, 1.7), .067, .067, 9, wood)
		m.SetMat(MatFlat)
		for i := 0; i < 7; i++ {
			u := x - .287 + .082*float64(i)
			m.Face(ternRGB(i%2 == 0, hexc(0x9ad1cd), hexc(0x70aeb3)), v3(u, 2.68, .32), v3(u+.083, 2.68, .32), v3(u+.083, 3.64, .12), v3(u, 3.64, .12))
			m.Sphere(u, 3.66+hashF60(i)*.16, .12, .045, 5, hexc(0xd4e2d6))
		}
	}
	for _, x := range []float64{.44, 4.52} {
		palmH60(m, x, 4.45, .06, .95)
		m.Flag(x, 2.68, .78, .91, pc)
	}
}

func tsarevets(m *Mesh, c *CivData, pc RGB) {
	b := NewMesh()
	ebBulgar(b, BCastle, ageStyle(styleOf(c), 3), pc)
	b.Transform(func(p V3) V3 { return p.Mul(1.17).Add(v3(.16, .16, 0)) })
	m.Append(b)
	m.Begin(2)
	// A second, raised palace range above the ring wall.
	for _, y := range []float64{1.85, 2.82} {
		m.SetMat(MatCut)
		stripedBoxB60(m, 1.35, y, .48, 3.2, y+.46, 1.76, 7, cWhite, cBrick)
		for i := 0; i < 7; i++ {
			winFB60(m, wallYB60(y+.46, 0), 1.53+.247*float64(i), 1.28, .129, .28, .02, 1, cSand, darkDoor)
		}
		m.SetMat(MatTile)
		m.Hip(1.32, y-.03, 3.23, y+.49, 1.76, .29, .05, .74, cTerra)
	}
	m.Begin(3)
	for i := 0; i < 11; i++ {
		treeB60(m, .7+.33*float64(i), 4.4+.11*math.Sin(float64(i)), .56, .135, cGreen)
	}
}

func eastCourt(m *Mesh, c *CivData, pc RGB) {
	kit := eaCivs[c.Key]
	m.SetMat(MatCut)
	wplatform(m, kit.baseC, .07)
	m.Begin(1)
	eaBase(m, kit, .61, .55, 4.39, 2.68, .19, true)
	roof := hallOf(kit, func(r *eaRoofP) { r.o = .21 })
	if c.Key == "shuhan" {
		roof.pitch, roof.sag, roof.lift, roof.tip, roof.rSag = .48, 0, 0, 0, 0
		eaHall2(m, kit, roof, .9, .8, 4.1, 2.46, .32, .84, true)
		for _, x := range []float64{1.32, 3.68} {
			que(m, x, 3.75, .27, .18, .77, kit.baseC, roof.roof, true)
		}
	} else {
		eaHall2Story(m, kit, roof, &kit.hall, .9, .8, 4.1, 2.46, .32, .82, .46, .34)
	}
	stairD60(m, 2.5, 2.68, 0, 1, .07, .32, .7, .99, 7, kit.baseC)
	m.Begin(2)
	side := minorOf(kit, func(r *eaRoofP) { r.o = .1; r.pitch = .57 })
	for _, x := range []float64{.27, 4.34} {
		eaHall2(m, kit, side, x, 2.73, x+.39, 4.56, .11, .4, false)
	}
	gateHall(m, kit, side, 1.89, 4.12, 3.11, 4.61, .11, .58)
	m.Flag(4.02, 4.19, .07, 1.32, pc)
}

// Red-brick paduraksa gate and enclosing walls, inspired by Bajang Ratu.
func trowulanGate(m *Mesh, c *CivData, pc RGB) {
	brick, lite := hexc(0xa44d33), hexc(0xd77b50)
	m.SetMat(MatGround)
	wplatform(m, hexc(0x8e965c), .08)
	m.Begin(1)
	m.SetMat(MatBrick)
	for _, x := range []float64{.13, 3.43} {
		for i := 0; i < 8; i++ {
			z := .08 + .116*float64(i)
			m.Box(x, 1.78, z, x+1.44, 2.31, z+.114, brick.Scale(1+.07*float64(i%2)), lite)
		}
		m.Hip(x-.03, 1.74, x+1.47, 2.35, 1.01, .22, .03, .64, brick)
	}
	m.Box(1.43, 1.26, .08, 3.57, 2.95, .72, brick, lite)
	stairD60(m, 2.5, 2.95, 0, 1, .08, .72, 1.57, 1.13, 11, lite)
	for _, x := range []float64{1.82, 3.18} {
		for j := 0; j < 13; j++ {
			z := .72 + .112*float64(j)
			d := .31 + .061*math.Pow(math.Cos(float64(j)*math.Pi/6), 6)
			m.Box(x-d, 1.42, z, x+d, 2.79, z+.111, brick, lite)
		}
		for i := 0; i < 10; i++ {
			y := 2.97 + float64(i)*.15
			m.Box(x-.107, y, .08, x+.107, y+.15, .87-.06*float64(i), brick, lite)
		}
	}
	m.Begin(2)
	for i := 0; i < 15; i++ {
		d := 1.132 - .065*float64(i) + .071*float64(i%2)
		z := 2.17 + .108*float64(i)
		m.Box(2.5-d, 2.09-.79*d, z, 2.5+d, 2.09+.79*d, z+.11, brick, lite)
		for _, s := range []float64{-1, 1} {
			m.Pyramid(2.5+s*d-.073, 2.09+.79*d-.08, 2.5+s*d+.073, 2.09+.79*d+.08, z, .17, brick)
		}
	}
	m.Begin(3)
	m.SetMat(MatCut)
	// Projecting pilasters and a relief over the entrance.
	for _, x := range []float64{1.66, 1.98, 3.02, 3.34} {
		m.Box(x-.065, 2.78, .73, x+.065, 2.86, 2.17, brick, lite)
		for _, z := range []float64{.8, 1.28, 1.67, 2.06} {
			m.Box(x-.084, 2.79, z, x+.084, 2.887, z+.064, lite, brick)
		}
	}
	m.Box(2, 2.89, 2.21, 3, 3.06, 2.41, brick.Scale(.8), lite)
	for i := 0; i < 9; i++ {
		m.Sphere(2.1+.1*float64(i), 3.06, 2.31, .064, 6, lite)
	}
	for _, x := range []float64{.66, 4.34} {
		palmH60(m, x, 3.13, .08, 1.21)
		palmH60(m, x, .79, .08, 1.41)
	}
	m.Flag(3.72, 3.72, .08, 1, pc)
}
