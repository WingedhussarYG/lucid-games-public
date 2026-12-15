package main

import "math"

// 안개둑 산성의 바위 능선을 따라 절리와 이끼, 높은 산의 키 작은 침엽수를 붙인다.
// 산 정상의 원래 높이와 밑면을 기준으로 심는다.
func publicSummit(m *Mesh, span float64) {
	type ledge struct{ p, n V3 }
	var shelves []ledge
	for _, part := range m.Parts {
		for _, face := range part.F {
			if len(face.P) < 3 {
				continue
			}
			p := centroid(face.P)
			if p.Z < span*.08 || p.Z > span*.38 {
				continue
			}
			n := faceNormal(face.P)
			if n.Z < 0 {
				n = n.Mul(-1)
			}
			if n.Z > .26 {
				shelves = append(shelves, ledge{p, n})
			}
		}
	}
	if len(shelves) == 0 {
		return
	}
	for j := 0; j < min(108, len(shelves)); j++ {
		s := shelves[j*len(shelves)/min(108, len(shelves))]
		p := s.p
		w := span * (.011 + .019*xteH(61, j))
		if j%4 == 0 && s.n.Z > .52 {
			m.SetMat(MatBark)
			m.Cylinder(p.X, p.Y, p.Z-w*.95, w*2.4, w*.11, 6, hexc(0x504335))
			m.SetMat(MatLeaf)
			for k := 0; k < 4; k++ {
				m.Frustum(p.X, p.Y, p.Z+w*.53*float64(k), w*1.45, w*(.939-.139*float64(k)), w*.048, 11, hexc(0x3c5948).Scale(.91+.115*float64(k)))
			}
		} else {
			m.SetMat(MatRock)
			quarry27Rock(m, WorldFrame().At(p.X, p.Y, p.Z-.57*w).Yaw(5.2*xteH(j, 62)), w*1.37, w*.91, w*1.46, float64(j), hexc(0x655f53), hexc(0x838268))
		}
	}
}
func crownLakeIsland(m *Mesh, legacy bool) {
	a := publicPainter(m, megaObj{})
	a.stone, a.trim, a.slate = hexc(0x546064), hexc(0x818b85), hexc(0x373c52)
	a.courses(-.32, -.26, .28, .26, 0, .05, 2, 9)
	a.courses(-.26, -.21, .17, .22, .05, .12, 4, 8)
	a.courses(-.16, -.16, .09, .17, .17, .21, 6, 6)
	a.openings(-.16, -.16, .09, .17, .17, .21, 3, 2)
	a.tiles(-.19, -.19, .12, .20, .38, .16, 7)
	a.turret(.19, -.15, .05, .24, .072, 4, 15)
	a.pennant(-.035, .005, .535, .103, hexc(0x769b94))
	m.Crenel(-.255, -.207, .166, .216, .17, .027, a.trim)
	for j := 0; j < 9; j++ {
		t := float64(j) * .013
		m.Box(-.09, .213+t, 0, .042, .226+t, .093-t*.834, a.stone, a.trim)
	}
	if !legacy {
		return
	}
	// 직전 버전 세이브의 큰 표식에만 호수 표면을 추가한다. 기존 점유 정보는 건드리지 않는다.
	m.Transform(func(p V3) V3 { return p.Mul(.092 / .273) })
	m.SetMat(MatGround)
	for j := 0; j < 96; j++ {
		shore := func(i int, r float64) V3 {
			t := float64(i) * math.Pi / 48
			k := r * deremevLakeRim251(t) / .273
			return v3(deremevLavaRX*k*math.Cos(t), deremevLavaRY*k*math.Sin(t), .001)
		}
		for b, c := range []RGB{hexc(0x637f89), hexc(0x387280), hexc(0x5093a0), hexc(0x90b4af)} {
			lo, hi := [4]float64{.26, .33, .74, .954}[b], [4]float64{.33, .74, .954, 1}[b]
			m.Face(c, shore(j, lo), shore(j+1, lo), shore(j+1, hi), shore(j, hi))
		}
	}
}

// 두 동의 평행한 본체와 굴뚝, 연결 배관은 공개판 산업지구 실루엣에 맞춘다.
func (a sitePainter) works(o megaObj) {
	m := a.m
	v := int(o.V)
	metal, rust := hexc(0x667982), hexc(0x9a6549)
	for j := 0; j < 2; j++ {
		y := -.22 + .4*float64(j)
		h := .14 + .07*float64((j+v)%3)
		m.SetMat(MatPanel)
		for i := 0; i < 11; i++ {
			x := -.342 + float64(i)*.052
			m.Box(x, y-.008, .01, x+.006, y+.167, h+.006, metal, a.trim)
			for _, s := range []float64{-.003, .163} {
				m.Box(x+.008, y+s-.002, h*.41, x+.049, y+s+.002, h*.79, a.glass, metal)
				m.Box(x+.007, y+s-.004, h*.382, x+.05, y+s+.004, h*.422, a.trim, a.trim)
			}
			m.Box(x, y+.007, h, x+.009, y+.153, h+.032, metal, a.trim)
		}
		m.SetMat(MatMetal)
		a.turret(.3, y+.09, 0, h+.17, .043, 3, 12)
		for i := 0; i < 3; i++ {
			x := -.253 + .139*float64(i)
			m.Cylinder(x, y+.08, h+.024, .022, .043, 12, metal)
			for k := -3; k <= 3; k++ {
				dx := float64(k) * .01
				m.Box(x+dx, y+.055, h+.046, x+dx+.004, y+.105, h+.05, a.glass, metal)
			}
		}
		if o.K == mkStuttgartBlock {
			a.courses(-.35, y, .25, y+.16, 0, h, 5, 9)
			for i := 0; i < 5; i++ {
				x := -.32 + .134*float64(i)
				m.Rod(v3(x, y-.019, h), v3(x+.095, y-.026, .021), .006, .005, 8, rust)
				quarry27Rock(m, WorldFrame().At(x, y-.041, 0), .051, .036, .049, float64(i+v), a.stone, a.trim)
			}
		}
		for k := 0; k < 3; k++ {
			off := float64(k) * .021
			m.Rod(v3(-.17+off, y+.07, h+.047), v3(.19+off, y+.07, h+.047), .006, .006, 8, rust)
			m.Rod(v3(.19+off, y+.07, h+.047), v3(.19+off, y-.052, .06), .006, .006, 8, rust)
		}
	}
	m.SetMat(MatMetal)
	for j := 0; j < 4; j++ {
		x := -.15 + .081*float64(j)
		m.Rod(v3(x, -.065, .138), v3(x+.065, .189, .112), .012, .012, 10, metal)
		for i := 0; i < 3; i++ {
			f := float64(i) * .065
			m.Cylinder(x+.25*f, -.01+f, 0, .13-.089*f, .009, 6, rust)
		}
	}
}
func (a sitePainter) windTowers() {
	m := a.m
	for i := 0; i < 3; i++ {
		t := 2.094*float64(i) + .34
		x, y, h := .26*math.Cos(t), .26*math.Sin(t), .52+.21*float64(i)
		a.turret(x, y, 0, h, .077, 6+i, 24)
		a.courses(x-.10, y-.09, x+.10, y+.09, h, .055, 2, 7)
		m.SetMat(MatMetal)
		for j := 0; j < 12; j++ {
			b := float64(j) * math.Pi / 6
			at := func(u, r, z float64) V3 { return v3(x+r*math.Cos(u), y+r*math.Sin(u), z) }
			m.Rod(at(b, .1, .022), at(b, .082, h), .005, .004, 7, a.trim)
			for k := 0; k < 4; k++ {
				z := float64(k) * h / 4
				m.Rod(at(b, .088, z), at(b+math.Pi/6, .088, z+h/4), .0028, .0028, 6, a.slate)
			}
			m.Rod(at(b, .075, h+.055), at(b, .075, h+.09), .004, .004, 6, a.trim)
			m.Rod(at(b, .075, h+.09), at(b+math.Pi/6, .075, h+.09), .003, .003, 6, a.trim)
		}
		m.Lathe(x, y, h+.055, .077, [][2]float64{{0, .062}, {.21, .063}, {.32, .054}, {.66, .038}, {.75, .031}, {1, .024}}, 16, a.glass, true)
	}
	a.turret(0, 0, 0, .21, .14, 3, 18)
}
func (a sitePainter) span() {
	m := a.m
	m.SetMat(MatPlank)
	for i := 0; i < 24; i++ {
		x := -.43 + .0358*float64(i)
		m.Box(x, -.119, .149, x+.033, .119, .158, a.wood.Scale(.92+.03*float64(i%5)), a.wood)
	}
	for _, s := range []float64{-1, 1} {
		y := s * .122
		for j := -5; j <= 5; j++ {
			x := .08 * float64(j)
			m.Box(x-.008, y-.008, .146, x+.008, y+.008, .241, a.wood, a.trim)
			m.Cylinder(x, y, .24, .009, .012, 7, a.trim)
		}
		m.Box(-.43, y-.006, .218, .43, y+.006, .232, a.wood, a.trim)
	}
}
func (a sitePainter) harbour() {
	m := a.m
	for _, side := range []float64{-.291, -.073} {
		for j := 0; j < 6; j++ {
			x := -.32 + .1*float64(j)
			m.Rod(v3(x, side, .122), v3(x+.05, side, .099), .004, .004, 6, a.wood)
			m.Rod(v3(x+.05, side, .099), v3(x+.1, side, .122), .004, .004, 6, a.wood)
			m.Cylinder(x, side, 0, .128, .016, 8, a.wood)
		}
	}
	a.openings(.02, -.23, .22, -.11, .08, .13, 3, 1)
	a.tiles(.013, -.241, .231, -.1, .21, .073, 4)
	a.pennant(-.24, .17, .412, .081, a.slate)
	for i := 0; i < 20; i++ {
		x := -.34 + .032*float64(i)
		y := -.08 + .021*float64(i)
		c := a.wood.Scale(.94 + float64(i%4)*.063)
		m.Box(x, -.30, .08, x+.03, -.06, .089, c, c)
		m.Box(-.3, y, .08, -.16, y+.019, .089, c, c)
	}
	for i := 0; i < 7; i++ {
		m.Cylinder(-.32+.1*float64(i), -.291, 0, .13, .018, 9, a.wood)
	}
}
func (a sitePainter) terraces(o megaObj) {
	m := a.m
	for j := 0; j < 6; j++ {
		x := -.145 + .083*float64(j)
		for _, y := range []float64{-.193, .068, .209} {
			m.Cylinder(x, y, .006, .051, .011, 7, a.wood)
			m.Cylinder(x, y, .057, .011, .015, 7, a.trim)
		}
	}
	a.tiles(-.4, -.1, -.17, .18, .12, .085, 4)
	a.openings(-.38, -.08, -.19, .16, 0, .12, 2, 1)
	for j := 0; j < 4; j++ {
		y := -.28 + float64(j)*.13
		for i := 0; i < 6; i++ {
			yy := y + .012*float64(i)
			if o.K == mkTusevoLogging251 {
				m.Rod(v3(-.17, yy, .039), v3(.317, yy, .039), .008, .008, 8, a.wood)
			} else {
				c := hexc(0x999445)
				if o.K == mkIceLists251 {
					c = a.trim
				}
				m.Box(-.165, yy, .029, .321, yy+.008, .036+.011*float64((i+j)%2), c, c.Scale(1.21))
			}
		}
	}
	for i := 0; i < 12; i++ {
		x := -.17 + .047*float64(i)
		m.Box(x, -.32, 0, x+.013, -.303, .067, a.wood, a.wood)
		m.Box(x, .23, 0, x+.013, .247, .067, a.wood, a.wood)
	}
	for _, y := range []float64{-.32, .23} {
		m.Box(-.17, y, .038, .36, y+.014, .057, a.wood, a.trim)
	}
}
