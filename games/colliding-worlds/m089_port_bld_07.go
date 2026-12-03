package main

import (
	"math"
)

func fwoBldFun(b *fwoB, k BKind) bool {
	switch k {
	case BHouse:
		b.funHouse()
	case BBarracks:
		b.funBarracks()
	case BStable:
		b.funStable(false)
	case BNursery:
		b.funStable(true)
	case BBlacksmith:
		b.funSmithy(false)
	case BSiege:
		b.funSmithy(true)
	case BMarket:
		b.funMarket()
	case BMonastery:
		b.funTemple()
	case BArchery:
		b.funArchery()
	case BShieldGen:
		b.funShrine()
	case BPowerGen:
		b.funMageTower()
	default:
		return false
	}
	return true
}

func (b *fwoB) yard(x0, y0, x1, y1 float64, col RGB) {
	b.m.SetMat(MatGround)
	b.m.Box(x0, y0, 0.05, x1, y1, 0.058, col, col)
}

func (b *fwoB) lowWall(x0, y0, x1, y1, h float64) {
	m := b.m
	alongX := math.Abs(x1-x0) >= math.Abs(y1-y0)
	t := 0.035
	if b.st == fwoSDwf {
		t = 0.05
	}
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	bx0, by0, bx1, by1 := x0, y0-t, x1, y0+t
	if !alongX {
		bx0, by0, bx1, by1 = x0-t, y0, x0+t, y1
	}
	switch b.st {
	case fwoSEmp:
		m.SetMat(MatStone)
		m.Box(bx0, by0, 0.05, bx1, by1, 0.05+h, b.stone, b.stone)
		m.Box(bx0-0.012, by0-0.012, 0.05+h, bx1+0.012, by1+0.012, 0.07+h, b.stone.Scale(1.1), b.stone.Scale(1.15))
	case fwoSCat:
		m.SetMat(MatPaint)
		m.Box(bx0, by0, 0.05, bx1, by1, 0.08, b.wood.Scale(0.8), b.wood.Scale(0.8))
		m.SetMat(MatPlaster)
		m.Box(bx0, by0, 0.08, bx1, by1, 0.05+h, b.wall, b.wall)
		m.SetMat(MatTile)
		if alongX {
			m.GableX(bx0, by0, bx1, by1, 0.05+h, 0.045, 0.03, b.roofC(), b.wall)
		} else {
			m.GableY(bx0, by0, bx1, by1, 0.05+h, 0.045, 0.03, b.roofC(), b.wall)
		}
	case fwoSElf:
		m.SetMat(MatMarble)
		m.Box(bx0, by0, 0.05, bx1, by1, 0.08, b.stone, b.stone.Scale(1.05))
		L := math.Max(bx1-bx0, by1-by0)
		n := int(math.Max(2, math.Round(L/0.07)))
		for i := 0; i <= n; i++ {
			f := float64(i) / float64(n)
			x, y := bx0+(bx1-bx0)*f, by0+(by1-by0)*f
			if alongX {
				y = (by0 + by1) / 2
			} else {
				x = (bx0 + bx1) / 2
			}
			m.Lathe(x, y, 0.08, h-0.04, [][2]float64{{0, 0.012}, {0.5, 0.017}, {1, 0.01}}, 5, b.wall, false)
		}
		m.SetMat(MatMetal)
		m.Box(bx0, by0, 0.05+h-0.04, bx1, by1, 0.05+h-0.02, b.trim, b.trim)
	default:
		m.SetMat(MatCut)
		m.Box(bx0, by0, 0.05, bx1, by1, 0.05+h, b.wall.Scale(0.95), b.wall)
		L := math.Max(bx1-bx0, by1-by0)
		n := int(math.Max(2, math.Round(L/0.12)))
		for i := 0; i < n; i += 2 {
			f0, f1 := float64(i)/float64(n), float64(i+1)/float64(n)
			if alongX {
				m.Box(bx0+(bx1-bx0)*f0, by0, 0.05+h, bx0+(bx1-bx0)*f1, by1, 0.09+h, b.stone, b.stone.Scale(1.1))
			} else {
				m.Box(bx0, by0+(by1-by0)*f0, 0.05+h, bx1, by0+(by1-by0)*f1, 0.09+h, b.stone, b.stone.Scale(1.1))
			}
		}
	}
}

func (b *fwoB) gatePosts(x, y0, y1, h float64) {
	m := b.m
	for _, y := range []float64{y0, y1} {
		switch b.st {
		case fwoSCat:
			m.SetMat(MatPaint)
			m.Cylinder(x, y, 0.05, h, 0.025, 6, b.wood)
		case fwoSElf:
			m.SetMat(MatMarble)
			m.Lathe(x, y, 0.05, h, [][2]float64{{0, 0.035}, {0.1, 0.026}, {0.9, 0.022}, {1, 0.032}}, 6, b.wall, true)
			m.SetMat(MatMetal)
			xpcSpike(m, v3(x, y, 0.05+h), v3(x, y, 0.13+h), 0.012, b.trim)
		default:
			m.SetMat(ternMat(b.st == fwoSEmp, MatStone, MatCut))
			m.Box(x-0.04, y-0.04, 0.05, x+0.04, y+0.04, 0.05+h, b.stone, b.stone.Scale(1.1))
			m.Box(x-0.05, y-0.05, 0.05+h, x+0.05, y+0.05, 0.075+h, b.stone.Scale(1.1), b.stone.Scale(1.2))
		}
	}
	if b.st == fwoSCat {
		m.SetMat(MatPaint)
		m.Box(x-0.02, y0, 0.05+h-0.05, x+0.02, y1, 0.05+h-0.02, b.wood, b.trim)
		m.SetMat(MatTile)
		b.pwCatRoof(x-0.05, y0-0.04, x+0.05, y1+0.04, 0.05+h, 0.07, 0.04, b.roofC())
	}
}

func (b *fwoB) lean(x0, y0, x1, y1, zl, zh float64) {
	m := b.m
	rc, rm := b.roofLook()
	pc := b.wood
	if b.st == fwoSElf {
		pc = b.wall
	}
	m.SetMat(ternMat(b.st == fwoSElf, MatMarble, ternMat(b.st == fwoSCat, MatPaint, MatPlank)))
	n := int(math.Max(2, math.Round((y1-y0)/0.25)))
	for i := 0; i <= n; i++ {
		y := y0 + (y1-y0)*float64(i)/float64(n)
		m.Tube(v3(x1-0.02, y, 0.05), v3(x1-0.02, y, zl), 0.016, 5, pc)
	}
	m.Box(x1-0.04, y0, zl-0.03, x1, y1, zl, pc, pc)
	m.SetMat(rm)
	o := 0.05
	m.Face(rc, v3(x0, y0-o, zh), v3(x1+o, y0-o, zl-0.01), v3(x1+o, y1+o, zl-0.01), v3(x0, y1+o, zh))
	m.Face(rc.Scale(0.6), v3(x1+o, y0-o, zl-0.01), v3(x1+o, y1+o, zl-0.01), v3(x1+o, y1+o, zl-0.03), v3(x1+o, y0-o, zl-0.03))
	m.Face(rc.Scale(0.8), v3(x0, y1+o, zh), v3(x1+o, y1+o, zl-0.01), v3(x1+o, y1+o, zl-0.03), v3(x0, y1+o, zh-0.02))
}

func (b *fwoB) hay(x, y float64, n int) {
	m := b.m
	m.SetMat(MatThatch)
	for i := 0; i < n; i++ {
		zz := 0.05 + 0.06*float64(i/2)
		yy := y + 0.11*float64(i%2) - 0.055*float64(min(1, n-1))
		if i/2 > 0 {
			yy = y
		}
		m.BevelBox(WorldFrame().At(x, yy, zz+0.03), 0.07, 0.05, 0.03, 0.01, hexc(0xc8b060), hexc(0xd8c070))
	}
}

func (b *fwoB) trough(x, y, l float64) {
	m := b.m
	m.SetMat(MatPlank)
	m.Box(x-0.04, y-l/2, 0.05, x+0.04, y+l/2, 0.12, b.wood.Scale(1.1), b.wood)
	m.SetMat(MatFlat)
	m.Face(hexc(0x4a7a8a), v3(x-0.03, y-l/2+0.01, 0.121), v3(x+0.03, y-l/2+0.01, 0.121), v3(x+0.03, y+l/2-0.01, 0.121), v3(x-0.03, y+l/2-0.01, 0.121))
}

func (b *fwoB) rack(x, y, l float64) {
	m := b.m
	m.SetMat(MatPlank)
	m.Tube(v3(x, y-l/2, 0.05), v3(x, y-l/2, 0.22), 0.01, 4, b.wood)
	m.Tube(v3(x, y+l/2, 0.05), v3(x, y+l/2, 0.22), 0.01, 4, b.wood)
	m.Tube(v3(x, y-l/2, 0.2), v3(x, y+l/2, 0.2), 0.008, 4, b.wood)
	for i := 0; i < 4; i++ {
		yy := y - l/2 + l*(float64(i)+0.5)/4
		m.SetMat(MatPlank)
		m.Tube(v3(x+0.04, yy, 0.05), v3(x-0.01, yy, 0.34), 0.006, 3, b.wood.Scale(1.2))
		m.SetMat(MatMetal)
		xpcSpike(m, v3(x-0.01, yy, 0.34), v3(x-0.018, yy, 0.4), 0.01, hexc(0xc0c4c8))
	}
	for _, f := range []float64{-0.25, 0.25} {
		m.SetMat(MatPaint)
		m.LatheAxis(v3(x+0.03, y+l*f, 0.13), v3(1, 0, 0.15).Norm(), 0.012, [][2]float64{{0, 0.05}, {1, 0.048}}, 8, b.c.PC, true)
		m.SetMat(MatMetal)
		m.Stud(v3(x+0.043, y+l*f, 0.13), v3(1, 0, 0.15), 0.014, 0.008, b.trim)
	}
}

func (b *fwoB) dummy(x, y float64) {
	m := b.m
	m.SetMat(MatPlank)
	m.Tube(v3(x, y, 0.05), v3(x, y, 0.36), 0.012, 4, b.wood)
	m.Tube(v3(x, y-0.08, 0.28), v3(x, y+0.08, 0.28), 0.009, 4, b.wood)
	m.SetMat(MatThatch)
	m.Lathe(x, y, 0.16, 0.14, [][2]float64{{0, 0.03}, {0.5, 0.042}, {1, 0.032}}, 6, hexc(0xc0a860), true)
	m.SetMat(MatCloth)
	m.Lathe(x, y, 0.31, 0.06, [][2]float64{{0, 0.022}, {0.5, 0.028}, {1, 0.012}}, 6, hexc(0xd8ccaa), true)
}

func (b *fwoB) anvil(x, y float64) {
	m := b.m
	m.SetMat(MatBark)
	m.Cylinder(x, y, 0.05, 0.07, 0.04, 6, hexc(0x6a4a2c))
	m.SetMat(MatMetal)
	m.Extrude(Frame{v3(x, y, 0.12), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.04, 0}, {0.04, 0}, {0.025, 0.025}, {0.025, 0.05}, {0.07, 0.065}, {0.07, 0.085}, {-0.055, 0.085}, {-0.055, 0.065}, {-0.025, 0.05}, {-0.025, 0.025}}, -0.022, 0.022, 0.006, hexc(0x4a4c52), hexc(0x6a6c72))
}

func (b *fwoB) bellows(x, y, z float64) {
	m := b.m
	m.SetMat(MatCloth)
	m.Extrude(Frame{v3(x, y, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.09, 0}, {0.05, -0.012}, {0.05, 0.012}, {-0.09, 0.06}}, -0.04, 0.04, 0.006, hexc(0x5a3c26), hexc(0x6a4a2e))
	m.SetMat(MatMetal)
	m.Tube(v3(x+0.05, y, z), v3(x+0.11, y, z-0.01), 0.008, 4, hexc(0x3a3a40))
}

func (b *fwoB) coal(x, y, r float64) {
	b.m.SetMat(MatRock)
	b.m.Lathe(x, y, 0.05, r*0.7, [][2]float64{{0, r}, {0.5, r * 0.6}, {1, r * 0.1}}, 6, hexc(0x2a2a2c), true)
}

func (b *fwoB) well(x, y float64) {
	m := b.m
	m.SetMat(ternMat(b.st == fwoSElf, MatMarble, MatStone))
	m.Lathe(x, y, 0.05, 0.1, [][2]float64{{0, 0.075}, {1, 0.07}}, 8, b.stone, false)
	m.SetMat(MatFlat)
	m.Lathe(x, y, 0.13, 0.002, [][2]float64{{0, 0.06}, {1, 0.06}}, 8, hexc(0x2a4a5a), true)
	m.SetMat(MatPlank)
	for _, d := range []float64{-1, 1} {
		m.Tube(v3(x, y+d*0.065, 0.1), v3(x, y+d*0.065, 0.28), 0.008, 4, b.wood)
	}
	m.Tube(v3(x, y-0.07, 0.24), v3(x, y+0.07, 0.24), 0.007, 4, b.wood)
	rc, rm := b.roofLook()
	m.SetMat(rm)
	m.GableY(x-0.06, y-0.08, x+0.06, y+0.08, 0.27, 0.06, 0.02, rc, b.wood)
	m.SetMat(MatPlank)
	m.Lathe(x, y, 0.15, 0.04, [][2]float64{{0, 0.016}, {1, 0.02}}, 6, b.wood.Scale(1.2), true)
}

func (b *fwoB) waterWheel(x, y, r float64) {
	m := b.m
	c := v3(x, y, 0.05+r*0.9)
	m.SetMat(MatFlat)
	m.Face(hexc(0x3a7a9a), v3(x-r*1.3, y-0.06, 0.06), v3(x+r*1.3, y-0.06, 0.06), v3(x+r*1.3, y+0.06, 0.06), v3(x-r*1.3, y+0.06, 0.06))
	m.SetMat(MatPlank)
	for _, d := range []float64{-0.04, 0.04} {
		m.Torus(c.Add(v3(0, d, 0)), v3(0, 1, 0), r, 0.012, 12, 4, b.wood.Scale(0.85))
	}
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		m.Tube(c, c.Add(v3(ca*r, 0, sa*r)), 0.007, 3, b.wood)
		p := c.Add(v3(ca*r, 0, sa*r))
		m.Face(b.wood.Scale(1.15), p.Add(v3(0, -0.05, 0)), p.Add(v3(0, 0.05, 0)), p.Add(v3(ca*0.05, 0.05, sa*0.05)), p.Add(v3(ca*0.05, -0.05, sa*0.05)))
	}
	m.SetMat(MatMetal)
	m.Tube(c.Add(v3(0, -0.09, 0)), c.Add(v3(0, 0.09, 0)), 0.014, 5, hexc(0x3a3a40))
}

func (b *fwoB) scaled(x, y, k float64, fn func()) {
	old := b.m
	nm := NewMesh()
	b.m = nm
	fn()
	b.m = old
	nm.Transform(func(p V3) V3 {
		return v3(x+(p.X-x)*k, y+(p.Y-y)*k, 0.05+(p.Z-0.05)*k)
	})
	old.Append(nm)
}

func (b *fwoB) stall(x, y, w float64, col RGB, i int) {
	m := b.m
	m.SetMat(MatPlank)
	m.Box(x-0.06, y-w/2, 0.05, x+0.06, y+w/2, 0.12, b.wood.Scale(1.25), b.wood.Scale(1.45))
	for _, d := range []float64{-1, 1} {
		m.Tube(v3(x+0.07, y+d*w/2, 0.05), v3(x+0.07, y+d*w/2, 0.26), 0.007, 4, b.wood)
		m.Tube(v3(x-0.07, y+d*w/2, 0.05), v3(x-0.07, y+d*w/2, 0.32), 0.007, 4, b.wood)
	}
	m.SetMat(MatCloth)
	m.Face(col, v3(x-0.09, y-w/2-0.02, 0.33), v3(x-0.09, y+w/2+0.02, 0.33), v3(x+0.11, y+w/2+0.02, 0.25), v3(x+0.11, y-w/2-0.02, 0.25))
	m.Face(col.Scale(0.8), v3(x+0.11, y-w/2-0.02, 0.25), v3(x+0.11, y+w/2+0.02, 0.25), v3(x+0.11, y+w/2+0.02, 0.21), v3(x+0.11, y-w/2-0.02, 0.21))
	m.SetMat(MatPaint)
	goods := []RGB{hexc(0xc85a30), hexc(0x7aa84a), hexc(0xd8c060), hexc(0x8a5aa0)}
	for j := 0; j < 3; j++ {
		m.Sphere(x, y-w/3+w/3*float64(j), 0.135, 0.018, 5, goods[(i+j)%4])
	}
	if b.st == fwoSCat && b.age >= 1 {
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff7040), v3(x+0.11, y, 0.2), 0.016)
	}
}

func (b *fwoB) cart(x, y float64) {
	m := b.m
	m.SetMat(MatPlank)
	m.BevelBox(WorldFrame().At(x, y, 0.13), 0.12, 0.07, 0.03, 0.008, b.wood.Scale(1.2), b.wood.Scale(1.3))
	m.Tube(v3(x+0.12, y-0.03, 0.12), v3(x+0.26, y-0.03, 0.07), 0.007, 3, b.wood)
	m.Tube(v3(x+0.12, y+0.03, 0.12), v3(x+0.26, y+0.03, 0.07), 0.007, 3, b.wood)
	for _, d := range []float64{-1, 1} {
		m.Wheel(WorldFrame(), v3(x, y+d*0.085, 0.1), 0.055, 0.016, 8, b.wood.Scale(0.8), hexc(0x3a3a40))
	}
	b.crate(x-0.03, y, 0.16, 0.035)
}

func (b *fwoB) roseWindow(P func(d, z, out float64) V3, d, z, r float64) {
	m := b.m
	var pts, rim []V3
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		pts = append(pts, P(d+math.Cos(a)*r, z+math.Sin(a)*r, 0.014))
		rim = append(rim, P(d+math.Cos(a)*r*1.18, z+math.Sin(a)*r*1.18, 0.01))
	}
	m.SetMat(MatStone)
	m.Face(b.stone.Scale(1.1), rim...)
	m.SetMat(MatFlat)
	m.Glow(ternRGB(b.age >= 2, hexc(0xd88aff).Mix(b.glowC, 0.5), hexc(0x4a5a8a)), pts...)
	m.SetMat(MatStone)
	for i := 0; i < 6; i++ {
		a := float64(i) / 6 * math.Pi
		ca, sa := math.Cos(a)*r, math.Sin(a)*r
		m.Face(b.stone, P(d-ca-sa*0.08, z-sa+ca*0.08, 0.018), P(d-ca+sa*0.08, z-sa-ca*0.08, 0.018), P(d+ca+sa*0.08, z+sa-ca*0.08, 0.018), P(d+ca-sa*0.08, z+sa+ca*0.08, 0.018))
	}
}

func (b *fwoB) buttress(P func(d, z, out float64) V3, d, z0, h float64) {
	m := b.m
	m.SetMat(MatStone)
	w := 0.025
	pr := [][2]float64{{0, 0}, {0.1, 0}, {0.1, h * 0.45}, {0.06, h * 0.6}, {0.06, h * 0.85}, {0.02, h}, {0, h}}
	for i := 0; i+1 < len(pr); i++ {
		a, e := pr[i], pr[i+1]
		m.Face(b.stone.Scale(0.92), P(d+w, z0+a[1], a[0]), P(d+w, z0+e[1], e[0]), P(d-w, z0+e[1], e[0]), P(d-w, z0+a[1], a[0]))
	}
	m.Face(b.stone.Scale(0.8), P(d+w, z0, 0.1), P(d+w, z0+h*0.45, 0.1), P(d+w, z0+h*0.45, 0), P(d+w, z0, 0))
	if b.age >= 3 {
		p := P(d, z0+h, 0.02)
		xpcSpike(m, p, p.Add(v3(0, 0, 0.1)), 0.014, b.stone.Scale(1.1))
	}
}

func (b *fwoB) bellTower(x, y, r, h float64) float64 {
	m := b.m
	switch b.st {
	case fwoSEmp:
		m.SetMat(MatStone)
		m.Box(x-r, y-r, 0.05, x+r, y+r, 0.05+h, b.stone, b.stone)
		for f := 0; f < 2; f++ {
			P, L := b.plane(f, x-r, y-r, x+r, y+r)
			m.SetMat(MatFlat)
			m.Face(hexc(0x1a1c20), P(L/2-r*0.3, 0.05+h*0.78, 0.01), P(L/2+r*0.3, 0.05+h*0.78, 0.01), P(L/2+r*0.3, 0.05+h*0.92, 0.01), P(L/2, 0.05+h*0.98, 0.01), P(L/2-r*0.3, 0.05+h*0.92, 0.01))
			m.Face(hexc(0x1a1c20), P(L/2-r*0.12, 0.05+h*0.4, 0.01), P(L/2+r*0.12, 0.05+h*0.4, 0.01), P(L/2+r*0.12, 0.05+h*0.52, 0.01), P(L/2-r*0.12, 0.05+h*0.52, 0.01))
			m.SetMat(MatStone)
			b.quad(P, -0.01, 0.05+h*0.7, L+0.01, 0.05+h*0.72, 0.012, b.stone.Scale(1.1))
		}
		m.Box(x-r-0.02, y-r-0.02, 0.05+h, x+r+0.02, y+r+0.02, 0.08+h, b.stone.Scale(1.1), b.stone)
		sh := r * 4.2
		m.SetMat(MatSlate)
		m.Lathe(x, y, 0.08+h, sh, [][2]float64{{0, r * 0.95}, {0.15, r * 0.7}, {0.5, r * 0.35}, {1, 0.004}}, 8, hexc(0x4a5560).Mix(b.c.PC, 0.2), true)
		for _, dx := range []float64{-1, 1} {
			for _, dy := range []float64{-1, 1} {
				xpcSpike(m, v3(x+dx*r, y+dy*r, 0.08+h), v3(x+dx*r, y+dy*r, 0.08+h+r*1.3), r*0.18, b.stone.Scale(1.05))
			}
		}
		m.SetMat(MatMetal)
		top := 0.08 + h + sh
		m.Tube(v3(x, y, top-0.02), v3(x, y, top+0.12), 0.007, 4, b.trim)
		m.Tube(v3(x, y-0.04, top+0.07), v3(x, y+0.04, top+0.07), 0.006, 4, b.trim)
		return top + 0.12
	case fwoSCat:
		m.SetMat(MatCut)
		m.Box(x-r*1.2, y-r*1.2, 0.05, x+r*1.2, y+r*1.2, 0.05+h*0.35, b.stone, b.stone.Scale(1.1))
		z := 0.05 + h*0.35
		m.SetMat(MatPaint)
		for _, dx := range []float64{-1, 1} {
			for _, dy := range []float64{-1, 1} {
				m.Cylinder(x+dx*r*0.9, y+dy*r*0.9, z, h*0.4, 0.02, 6, b.wood)
			}
		}
		m.SetMat(MatMetal)
		m.Lathe(x, y, z+h*0.12, h*0.24, [][2]float64{{0, r * 0.5}, {0.2, r * 0.45}, {0.8, r * 0.3}, {1, r * 0.1}}, 8, hexc(0xa8844a), true)
		z += h * 0.4
		m.SetMat(MatTile)
		b.pwCatRoof(x-r, y-r, x+r, y+r, z, r*0.55, 0.1, b.roofC())
		z += r * 0.3
		b.pwCatRoof(x-r*0.65, y-r*0.65, x+r*0.65, y+r*0.65, z, r*0.55, 0.08, b.roofC())
		m.SetMat(MatMetal)
		xpcSpike(m, v3(x, y, z+r*0.5), v3(x, y, z+r*0.9), 0.015, b.trim)
		return z + r*0.9
	case fwoSElf:
		return b.tower(x, y, 0.05, r, h, true)
	}
	top := b.tower(x, y, 0.05, r, h*0.7, false)
	m.SetMat(MatMetal)
	m.Tube(v3(x, y-r*0.6, top-0.08), v3(x, y-r*0.6, top+0.12), 0.01, 4, hexc(0x3a3a40))
	m.Tube(v3(x, y+r*0.6, top-0.08), v3(x, y+r*0.6, top+0.12), 0.01, 4, hexc(0x3a3a40))
	m.Tube(v3(x, y-r*0.6, top+0.12), v3(x, y+r*0.6, top+0.12), 0.01, 4, hexc(0x3a3a40))
	m.LatheAxis(v3(x, y, top+0.03), v3(1, 0, 0), 0.015, [][2]float64{{0, r * 0.45}, {1, r * 0.42}}, 10, b.trim, true)
	return top + 0.14
}

func (b *fwoB) funHouse() {
	m, s, age, st := b.m, b.s, b.age, b.st
	b.base(0.47)
	if st == fwoSDwf {
		m.SetMat(MatRock)
		m.Lathe(-s*0.3, -s*0.24, 0.05, s*0.36, [][2]float64{{0, s * 0.26}, {0.4, s * 0.22}, {0.8, s * 0.12}, {1, s * 0.03}}, 6, hexc(0x6a6c6a), true)
	}
	w, d := s*0.4, s*0.46
	cx, cy := -s*0.1, -s*0.06
	if st == fwoSCat {
		cx, cy, w, d = -s*0.2, 0, s*0.3, s*0.58
	}
	if age >= 2 {
		b.hall2(cx, cy, w, d, s*0.18, s*0.15, 1, 1)
	} else {
		b.hall(cx, cy, w, d, s*0.2+0.02*float64(age), 1, 1)
	}
	if age >= 1 {
		if st == fwoSCat {
			b.hall(s*0.12, -s*0.3, s*0.36, s*0.18, s*0.14, 0, 2)
			if age >= 2 {
				b.hall(s*0.12, s*0.3, s*0.36, s*0.18, s*0.14, 0, 0)
			}
		} else {
			b.hall(s*0.22, s*0.24, s*0.24, s*0.22, s*0.14, 0, 1)
		}
	}
	if st != fwoSCat {
		m.SetMat(MatGround)
		m.Box(s*0.12, -s*0.42, 0.05, s*0.42, -s*0.12, 0.06, hexc(0x5a4430), hexc(0x5a4430))
		m.SetMat(MatLeaf)
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				m.Sphere(s*(0.17+0.1*float64(i)), -s*(0.37-0.1*float64(j)), 0.075, 0.025, 5, hexc(0x5a8a3a).Scale(0.9+0.05*float64((i+j)%3)))
			}
		}
		if age < 3 {
			b.fence(s*0.12, -s*0.44, s*0.44, -s*0.44, 0.1)
			b.fence(s*0.44, -s*0.44, s*0.44, -s*0.12, 0.1)
		}
	}
	m.SetMat(MatLog)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3-i; j++ {
			m.LatheAxis(v3(cx+w/2+0.02, cy-d/2+0.04+0.05*float64(j)+0.025*float64(i), 0.08+0.045*float64(i)), v3(1, 0, 0), 0.14, [][2]float64{{0, 0.022}, {1, 0.022}}, 6, hexc(0x8a6a44), true)
		}
	}
	if age >= 2 {
		b.well(s*0.3, s*0.0)
	}
	if age >= 3 {
		e := s * 0.46
		b.lowWall(-e, e, e, e, 0.12)
		b.lowWall(e, -e, e, -s*0.12, 0.12)
		b.lowWall(e, s*0.12, e, e, 0.12)
		b.gatePosts(e, -s*0.12, s*0.12, 0.2)
		if st == fwoSEmp || st == fwoSElf {
			b.tower(-s*0.38, s*0.36, 0.05, s*0.055, s*0.36, true)
		}
	}
	if st == fwoSCat && age >= 1 {
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff6030), v3(s*0.02, -s*0.2, s*0.2), 0.03)
	}
}

func (b *fwoB) funBarracks() {
	m, s, age := b.m, b.s, b.age
	b.base(0.48)
	b.yard(s*0.0, -s*0.44, s*0.46, s*0.44, hexc(0xa89470))
	if age >= 2 {
		b.hall2(-s*0.26, 0, s*0.34, s*0.82, s*0.2, s*0.16, 1, 1)
	} else {
		b.hall(-s*0.26, 0, s*0.34, s*0.82, s*0.24, 1, 1)
	}
	b.rack(s*0.36, -s*0.3, s*0.2)
	b.rack(s*0.36, s*0.08, s*0.2)
	b.dummy(s*0.16, -s*0.24)
	b.dummy(s*0.16, -s*0.06)
	if age >= 1 {
		b.dummy(s*0.16, s*0.12)
		b.banner(s*0.06, s*0.38, 0.05, s*0.36)
		b.bellTower(-s*0.38, s*0.38, s*0.06, s*0.42)
	}
	if age >= 2 {
		e := s * 0.47
		b.lowWall(s*0.0, -e, e, -e, 0.12)
		b.lowWall(e, -e, e, -s*0.1, 0.12)
		b.lowWall(e, s*0.1, e, s*0.3, 0.12)
		b.gatePosts(e, -s*0.1, s*0.1, 0.24)
	}
	if age >= 3 {
		b.hall(s*0.24, s*0.38, s*0.42, s*0.16, s*0.14, 0, 0)
		b.tower(s*0.42, -s*0.42, 0.05, s*0.06, s*0.4, true)
	}
	b.banner(s*0.42, -s*0.2, 0.05, s*0.34)
	m.SetMat(MatMetal)
	m.Tube(v3(s*0.28, s*0.28, 0.05), v3(s*0.28, s*0.28, 0.22), 0.008, 4, b.wood)
	m.LatheAxis(v3(s*0.28, s*0.28, 0.16), v3(0, 0, 1), 0.09, [][2]float64{{0, 0.035}, {0.5, 0.045}, {1, 0.03}}, 6, hexc(0xb4bac0), true)
	m.Sphere(s*0.28, s*0.28, 0.28, 0.025, 6, hexc(0xb4bac0))
}

func (b *fwoB) funStable(pen bool) {
	m, s, age := b.m, b.s, b.age
	b.base(0.47)
	b.yard(s*0.02, -s*0.44, s*0.46, s*0.44, hexc(0x7a6448))
	x0, x1, y0, y1 := -s*0.42, -s*0.06, -s*0.4, s*0.4
	h := s * 0.22
	if pen {
		x1, h = -s*0.14, s*0.17
	}
	b.block(x0, y0, x1, y1, 0.05, h, 0)
	b.corners(x0, y0, x1, y1, 0.05, h)
	b.roofOn(x0, y0, x1, y1, 0.05+h, 1, 1)
	P, L := b.plane(0, x0, y0, x1, y1)
	n := 4
	for i := 0; i < n; i++ {
		dd := L * (float64(i) + 0.5) / float64(n)
		ww := L / float64(n) * 0.32
		m.SetMat(MatFlat)
		b.quad(P, dd-ww, 0.07, dd+ww, 0.05+h*0.72, 0.016, hexc(0x1e1a16))
		m.SetMat(MatPlank)
		b.quad(P, dd-ww, 0.07, dd+ww, 0.05+h*0.36, 0.022, b.wood.Scale(1.25))
		b.quad(P, dd-ww-0.012, 0.05, dd-ww, 0.05+h*0.74, 0.024, b.wood.Scale(0.8))
		b.quad(P, dd+ww, 0.05, dd+ww+0.012, 0.05+h*0.74, 0.024, b.wood.Scale(0.8))
		m.Face(b.wood.Scale(0.9), P(dd-ww, 0.07, 0.022), P(dd+ww, 0.05+h*0.36, 0.024), P(dd+ww, 0.05+h*0.33, 0.024), P(dd-ww, 0.07+0.025, 0.022))
	}
	Q, W := b.plane(1, x0, y0, x1, y1)
	m.SetMat(MatPlank)
	b.quad(Q, W/2-0.05, 0.05+h+0.01, W/2+0.05, 0.05+h+0.11, 0.012, b.wood.Scale(0.75))
	m.SetMat(MatThatch)
	b.quad(Q, W/2-0.04, 0.05+h+0.015, W/2+0.04, 0.05+h+0.06, 0.016, hexc(0xc8b060))
	m.SetMat(MatPlank)
	pb := Q(W/2, 0.05+h+0.16, 0.0)
	m.Tube(pb, pb.Add(v3(0, 0.12, 0)), 0.01, 4, b.wood)
	m.SetMat(MatMetal)
	m.Tube(pb.Add(v3(0, 0.11, 0)), pb.Add(v3(0, 0.11, -0.12)), 0.003, 3, hexc(0x3a3a3a))
	b.trough(s*0.1, -s*0.1, s*0.22)
	b.hay(s*0.32, s*0.3, 3)
	b.hay(s*0.12, s*0.34, 2)
	b.fence(s*0.02, -s*0.45, s*0.46, -s*0.45, 0.15)
	b.fence(s*0.46, -s*0.45, s*0.46, s*0.45, 0.15)
	b.fence(s*0.02, s*0.45, s*0.46, s*0.45, 0.15)
	if pen {
		b.fence(s*0.24, -s*0.45, s*0.24, s*0.0, 0.12)
		b.fence(s*0.02, s*0.0, s*0.46, s*0.0, 0.12)
		if age >= 1 {
			b.lean(-s*0.04, -s*0.44, s*0.16, -s*0.2, 0.2, 0.26)
		}
	}
	if age >= 2 && !pen {
		b.lean(s*0.04, s*0.22, s*0.3, s*0.44, s*0.17, s*0.25)
	}
	if age >= 3 {
		top := b.tower(x0+0.08, y0+0.08, 0.05, s*0.055, s*0.4, true)
		m.SetMat(MatMetal)
		m.Face(b.trim, v3(x0+0.04, y0+0.08, top), v3(x0+0.13, y0+0.08, top+0.01), v3(x0+0.12, y0+0.08, top+0.06), v3(x0+0.05, y0+0.08, top+0.05))
	}
	if !pen {
		b.banner(s*0.42, s*0.0, 0.05, s*0.32)
	}
}

func (b *fwoB) funSmithy(siege bool) {
	m, s, age, st := b.m, b.s, b.age, b.st
	b.base(0.48)
	b.yard(s*0.0, -s*0.44, s*0.46, s*0.44, hexc(0x6a604e))
	hw, hd := s*0.42, s*0.56
	hx, hy := -s*0.22, -s*0.14
	if siege {
		hw, hd, hy = s*0.44, s*0.7, -s*0.06
	}
	hh := s * (0.24 + 0.04*float64(age/2))
	if siege {
		hh = s * 0.3
	}
	b.block(hx-hw/2, hy-hd/2, hx+hw/2, hy+hd/2, 0.05, hh, ternI(siege, 0, 1))
	b.corners(hx-hw/2, hy-hd/2, hx+hw/2, hy+hd/2, 0.05, hh)
	b.roofOn(hx-hw/2, hy-hd/2, hx+hw/2, hy+hd/2, 0.05+hh, 1, 1)
	if siege {
		P, L := b.plane(0, hx-hw/2, hy-hd/2, hx+hw/2, hy+hd/2)
		m.SetMat(MatPlank)
		b.quad(P, L/2-s*0.16, 0.05, L/2+s*0.16, 0.05+hh*0.82, 0.014, b.wood.Scale(0.9))
		b.quad(P, L/2-0.006, 0.05, L/2+0.006, 0.05+hh*0.82, 0.02, b.wood.Scale(0.6))
		m.SetMat(MatMetal)
		for _, f := range []float64{0.25, 0.55} {
			b.quad(P, L/2-s*0.16, 0.05+hh*f, L/2+s*0.16, 0.05+hh*f+0.016, 0.02, hexc(0x3a3a40))
		}
	}
	cx, cy := hx-hw*0.3, hy+hd*0.32
	m.SetMat(ternMat(st == fwoSEmp, MatBrick, MatCut))
	ccol := ternRGB(st == fwoSEmp, hexc(0x8a5a48), b.stone.Scale(0.8))
	ctop := 0.05 + hh + s*0.32
	m.Box(cx-0.07, cy-0.07, 0.05, cx+0.07, cy+0.07, 0.05+hh+s*0.12, ccol, ccol)
	m.Box(cx-0.055, cy-0.055, 0.05+hh+s*0.12, cx+0.055, cy+0.055, ctop, ccol.Scale(0.95), ccol)
	m.Box(cx-0.07, cy-0.07, ctop, cx+0.07, cy+0.07, ctop+0.03, ccol.Scale(0.8), hexc(0x1a1a1c))
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xff8a30), v3(cx, cy, ctop+0.035), 0.03)
	if !siege {
		b.lean(s*0.0, -s*0.4, s*0.26, -s*0.04, s*0.2, s*0.3)
		m.SetMat(MatCut)
		m.Box(s*0.02, -s*0.34, 0.05, s*0.12, -s*0.14, 0.05+s*0.1, b.stone.Scale(0.75), b.stone.Scale(0.6))
		m.SetMat(MatFlat)
		m.Glow(hexc(0xff8a30), v3(s*0.122, -s*0.3, 0.07), v3(s*0.122, -s*0.18, 0.07), v3(s*0.122, -s*0.18, 0.05+s*0.07), v3(s*0.122, -s*0.3, 0.05+s*0.07))
		m.GlowDot(hexc(0xffb050), v3(s*0.07, -s*0.24, 0.05+s*0.11), 0.035)
		b.bellows(s*0.06, -s*0.06, 0.05+s*0.07)
		b.anvil(s*0.2, -s*0.22)
		b.barrel(s*0.22, -s*0.36, 0.05)
		m.SetMat(MatFlat)
		m.Lathe(s*0.22, -s*0.36, 0.181, 0.002, [][2]float64{{0, 0.05}, {1, 0.05}}, 8, hexc(0x2a4a5a), true)
		b.coal(s*0.38, s*0.08, 0.08)
		b.rack(s*0.4, -s*0.24, s*0.16)
		m.SetMat(MatStone)
		m.LatheAxis(v3(s*0.3, s*0.3, 0.05+0.07), v3(0, 1, 0), 0.03, [][2]float64{{0, 0.06}, {1, 0.06}}, 10, hexc(0x9a9488), true)
		m.SetMat(MatPlank)
		m.Box(s*0.3-0.03, s*0.3-0.04, 0.05, s*0.3+0.03, s*0.3+0.04, 0.08, b.wood, b.wood)
		if age >= 2 {
			b.waterWheel(hx+hw*0.15, hy+hd/2+0.08, s*0.13)
		}
		if age >= 3 {
			b.banner(s*0.42, s*0.4, 0.05, s*0.34)
		}
	} else {
		m.SetMat(MatPlank)
		for _, d := range []float64{-1, 1} {
			m.Tube(v3(s*0.34+d*0.08, s*0.32, 0.05), v3(s*0.34, s*0.32, s*0.56), 0.016, 5, b.wood)
		}
		m.Tube(v3(s*0.34, s*0.32, s*0.54), v3(s*0.12, s*0.06, s*0.48), 0.013, 5, b.wood)
		m.Tube(v3(s*0.12, s*0.06, s*0.48), v3(s*0.12, s*0.06, s*0.2), 0.004, 3, hexc(0x2a2a2a))
		b.crate(s*0.12, s*0.06, 0.12, s*0.04)
		cannon := st != fwoSElf
		wx := s * 0.24
		for _, y := range []float64{-0.34, -0.18} {
			m.Wheel(WorldFrame(), v3(wx, s*y, 0.05+s*0.06), s*0.06, 0.03, 10, b.wood, hexc(0x4a4a50))
		}
		m.SetMat(MatMetal)
		if cannon {
			m.LatheAxis(v3(wx-s*0.14, -s*0.26, 0.05+s*0.09), v3(1, 0, 0.15).Norm(), s*0.36, [][2]float64{{0, s * 0.03}, {0.1, s * 0.042}, {0.9, s * 0.03}, {0.94, s * 0.04}, {1, s * 0.038}}, 8, ternRGB(st == fwoSDwf || st == fwoSCat, hexc(0xa88a4a), hexc(0x3a3c42)), true)
		} else {
			m.SetMat(MatMarble)
			m.Tube(v3(wx-s*0.1, -s*0.26, 0.05+s*0.1), v3(wx+s*0.16, -s*0.26, 0.05+s*0.12), 0.012, 5, b.wall)
			m.TubePath([]V3{v3(wx+s*0.12, -s*0.42, 0.05+s*0.14), v3(wx+s*0.16, -s*0.26, 0.05+s*0.13), v3(wx+s*0.12, -s*0.1, 0.05+s*0.14)}, 0.01, 0.006, 4, b.wall)
		}
		m.SetMat(MatLog)
		for j := 0; j < 2; j++ {
			for i := 0; i < 3; i++ {
				m.LatheAxis(v3(s*0.04, s*0.3+0.05*float64(i)+0.025*float64(j), 0.075+0.045*float64(j)), v3(1, 0, 0), s*0.3, [][2]float64{{0, 0.022}, {1, 0.022}}, 6, hexc(0x8a6a44), true)
			}
		}
		if age >= 2 {
			b.lean(s*0.02, -s*0.44, s*0.42, -s*0.08, s*0.22, s*0.3)
		}
		if age >= 3 {
			b.tower(-s*0.42, s*0.42, 0.05, s*0.06, s*0.42, true)
		}
	}
}

func (b *fwoB) funMarket() {
	m, s, age := b.m, b.s, b.age
	b.base(0.48)
	b.yard(-s*0.1, -s*0.46, s*0.46, s*0.46, b.stone.Scale(0.95))
	if age >= 2 {
		b.hall2(-s*0.32, s*0.12, s*0.26, s*0.6, s*0.18, s*0.14, 1, 1)
	} else {
		b.hall(-s*0.32, s*0.12, s*0.26, s*0.6, s*0.22, 1, 1)
	}
	m.SetMat(MatPlank)
	m.Tube(v3(-s*0.19, s*0.12, s*0.38), v3(-s*0.1, s*0.12, s*0.38), 0.009, 4, b.wood)
	m.SetMat(MatMetal)
	m.Tube(v3(-s*0.11, s*0.12, s*0.38), v3(-s*0.11, s*0.12, s*0.16), 0.003, 3, hexc(0x2a2a2a))
	b.crate(-s*0.11, s*0.12, 0.1, 0.03)
	x0, y0, x1, y1 := -s*0.04, -s*0.42, s*0.3, -s*0.06
	m.SetMat(ternMat(b.st == fwoSElf, MatMarble, ternMat(b.st == fwoSCat, MatPaint, MatPlank)))
	pc := ternRGB(b.st == fwoSElf, b.wall, b.wood)
	for _, x := range []float64{x0, x1} {
		for i := 0; i < 3; i++ {
			y := y0 + (y1-y0)*float64(i)/2
			m.Cylinder(x, y, 0.05, s*0.2, 0.018, 6, pc)
		}
	}
	m.Box(x0-0.02, y0-0.02, 0.05+s*0.2, x1+0.02, y1+0.02, 0.05+s*0.22, pc, pc)
	b.roofOn(x0, y0, x1, y1, 0.05+s*0.22, 1, 0.8)
	for i := 0; i < 2; i++ {
		sx, sy := x0+(x1-x0)*0.5, y0+(y1-y0)*(0.27+0.46*float64(i))
		b.scaled(sx, sy, 1.4, func() {
			b.stall(sx, sy, s*0.09, b.c.PC.Mix(hexc(0xffffff), 0.3*float64(i)), i)
		})
	}
	cols := []RGB{b.c.PC, hexc(0xe0d8c0), hexc(0x8a3a3a), hexc(0x3a6a4a)}
	for i := 0; i < 1+age; i++ {
		sx, sy := s*(0.12+0.17*float64(i%2)), s*(0.08+0.18*float64(i/2))
		b.scaled(sx, sy, 1.5, func() {
			b.stall(sx, sy, s*0.08, cols[i%4], i+2)
		})
	}
	b.scaled(s*0.4, -s*0.36, 1.4, func() {
		b.well(s*0.4, -s*0.36)
	})
	if age >= 1 {
		b.scaled(s*0.36, s*0.36, 1.4, func() {
			b.cart(s*0.36, s*0.36)
		})
	}
	b.barrel(s*0.42, s*0.08, 0.05)
	b.barrel(s*0.36, s*0.04, 0.05)
	if age >= 3 {
		b.bellTower(-s*0.38, -s*0.36, s*0.06, s*0.46)
	}
	b.banner(s*0.44, -s*0.04, 0.05, s*0.3)
}

func (b *fwoB) funTemple() {
	m, s, age, st := b.m, b.s, b.age, b.st
	b.base(0.48)
	stat := []RGB{hexc(0xb0aa9c), hexc(0x8ab0a0), hexc(0xe8e8e2), hexc(0x8a9094)}[st]
	switch st {
	case fwoSEmp:
		x0, y0, x1, y1 := -s*0.36, -s*0.18, s*0.24, s*0.12
		h := s * (0.26 + 0.04*float64(age))
		m.SetMat(MatStone)
		m.Box(x0, y0, 0.05, x1, y1, 0.05+h, b.stone.Scale(1.05), b.stone)
		b.pw3RecBlock(x0, y0, x1, y1, 0.05, h)
		if b.rec {
			b.shells[len(b.shells)-1].NoWin = true
		}
		b.roofOn(x0, y0, x1, y1, 0.05+h, 0, 1.2)
		P, L := b.plane(1, x0, y0, x1, y1)
		nb := 4
		for i := 0; i <= nb; i++ {
			dd := L * float64(i) / float64(nb)
			b.buttress(P, math.Min(math.Max(dd, 0.03), L-0.03), 0.05, h*0.95)
			if i < nb {
				dm := L * (float64(i) + 0.5) / float64(nb)
				m.SetMat(MatFlat)
				m.Glow(ternRGB(age >= 2, hexc(0xb08aff).Mix(b.glowC, 0.4), hexc(0x3a4a6a)), P(dm-0.03, 0.05+h*0.3, 0.01), P(dm+0.03, 0.05+h*0.3, 0.01), P(dm+0.03, 0.05+h*0.72, 0.01), P(dm, 0.05+h*0.85, 0.01), P(dm-0.03, 0.05+h*0.72, 0.01))
			}
		}
		Q, W := b.plane(0, x0, y0, x1, y1)
		b.door(Q, W/2, 0.05, h*0.5, s*0.12)
		if age >= 1 {
			b.roseWindow(Q, W/2, 0.05+h*0.78, s*0.07)
		}
		for _, dd := range []float64{0.02, W - 0.02} {
			b.buttress(Q, dd, 0.05, h)
		}
		top := 0.0
		if age >= 2 {
			top = b.bellTower(x0+s*0.1, y1+s*0.1, s*0.1, s*0.5)
		} else {
			top = b.bellTower(x0+s*0.06, y1+s*0.08, s*0.07, s*0.34)
		}
		_ = top
		m.SetMat(MatMetal)
		c := v3(x1+0.02, (y0+y1)/2, 0.05+h+(y1-y0)*0.62*1.2*0.85)
		m.Stud(c, v3(1, 0, 0), s*0.03, 0.015, b.trim)
		for _, sg := range []float64{-1, 1} {
			m.Face(b.trim, c.Add(v3(0.01, sg*0.01, -0.02)), c.Add(v3(0.01, sg*0.03, 0)), c.Add(v3(0.01, sg*s*0.05, -s*0.12)))
		}
		if age >= 3 {
			b.statue(s*0.38, -s*0.34, 0.05, s*0.26, fwoHuman, "greathammer", stat)
			b.lowWall(s*0.46, -s*0.46, s*0.46, -s*0.12, 0.1)
			b.lowWall(s*0.46, s*0.12, s*0.46, s*0.46, 0.1)
		}
	case fwoSCat:
		b.hall(-s*0.08, -s*0.06, s*0.5, s*0.5, s*0.16, 0, 1)
		b.tower(-s*0.08, -s*0.06, 0.05+s*0.16, s*0.14, s*(0.4+0.06*float64(age)), true)
		m.SetMat(MatMetal)
		m.Lathe(s*0.32, -s*0.06, 0.08, 0.1, [][2]float64{{0, 0.05}, {0.5, 0.07}, {1, 0.06}}, 8, hexc(0xa8844a), true)
		for i := 0; i < 3; i++ {
			a := float64(i) * 2 * math.Pi / 3
			m.Tube(v3(s*0.32+math.Cos(a)*0.05, -s*0.06+math.Sin(a)*0.05, 0.05), v3(s*0.32+math.Cos(a)*0.04, -s*0.06+math.Sin(a)*0.04, 0.1), 0.008, 3, hexc(0x8a6a3a))
		}
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xffa040), v3(s*0.32, -s*0.06, 0.19), 0.025)
		if age >= 1 {
			b.bellTower(s*0.3, s*0.32, s*0.07, s*0.36)
		}
		if age >= 2 {
			b.gatePosts(s*0.45, -s*0.2, s*0.08, s*0.26)
			b.lowWall(s*0.45, -s*0.46, s*0.45, -s*0.2, 0.14)
		}
		if age >= 3 {
			fwoLionStatue(m, v3(s*0.4, -s*0.32, 0.05), s*0.12, hexc(0x4f9a80))
			fwoLionStatue(m, v3(s*0.4, s*0.2, 0.05), s*0.12, hexc(0x4f9a80))
		}
	case fwoSElf:
		m.SetMat(MatMarble)
		m.Lathe(-s*0.06, 0, 0.05, 0.06, [][2]float64{{0, s * 0.36}, {1, s * 0.34}}, 12, b.stone, true)
		for i := 0; i < 10; i++ {
			a := float64(i) / 10 * 2 * math.Pi
			m.Lathe(-s*0.06+math.Cos(a)*s*0.29, math.Sin(a)*s*0.29, 0.11, s*0.32, [][2]float64{{0, s * 0.03}, {0.06, s * 0.022}, {0.94, s * 0.02}, {1, s * 0.03}}, 6, b.wall, false)
		}
		m.Lathe(-s*0.06, 0, 0.11+s*0.32, 0.05, [][2]float64{{0, s * 0.33}, {1, s * 0.35}}, 12, b.wall, true)
		m.SetMat(MatMetal)
		m.Lathe(-s*0.06, 0, 0.13+s*0.32, 0.016, [][2]float64{{0, s * 0.352}, {1, s * 0.352}}, 12, b.trim, false)
		m.SetMat(MatSlate)
		m.Lathe(-s*0.06, 0, 0.16+s*0.32, s*0.38, [][2]float64{{0, s * 0.33}, {0.3, s * 0.27}, {0.65, s * 0.15}, {1, 0.01}}, 12, b.roofC(), true)
		m.SetMat(MatMetal)
		xpcSpike(m, v3(-s*0.06, 0, 0.14+s*0.7), v3(-s*0.06, 0, 0.32+s*0.7), 0.016, b.trim)
		b.crystal(-s*0.06, 0, 0.11, s*0.24, s*0.06, b.c.Glow)
		m.SetMat(MatFlat)
		m.Face(hexc(0x6aa8c8), v3(s*0.3, -s*0.2, 0.06), v3(s*0.44, -s*0.2, 0.06), v3(s*0.44, s*0.2, 0.06), v3(s*0.3, s*0.2, 0.06))
		if age >= 1 {
			b.tower(s*0.37, -s*0.36, 0.05, s*0.045, s*0.4, true)
			b.tower(s*0.37, s*0.36, 0.05, s*0.045, s*0.4, true)
		}
		if age >= 2 {
			b.lowWall(-s*0.46, s*0.46, s*0.46, s*0.46, 0.1)
			b.lowWall(-s*0.46, -s*0.46, s*0.46, -s*0.46, 0.1)
		}
		if age >= 3 {
			b.statue(s*0.37, 0, 0.05, s*0.26, fwoElf, "staff1", stat)
		}
	default:
		b.hall(-s*0.16, 0, s*0.44, s*0.62, s*(0.28+0.04*float64(age)), 0, 1)
		b.statue(s*0.3, -s*0.3, 0.05, s*0.28, fwoDwarf, "hammer", stat)
		b.statue(s*0.3, s*0.3, 0.05, s*0.28, fwoDwarf, "axe", stat)
		m.SetMat(MatCut)
		m.Box(s*0.24, -s*0.08, 0.05, s*0.38, s*0.08, 0.05+s*0.07, b.stone.Scale(0.9), b.stone)
		b.anvil(s*0.31, 0)
		m.SetMat(MatFlat)
		m.GlowDot(b.glowC, v3(s*0.31, 0, 0.05+s*0.12), s*0.03)
		for _, y := range []float64{-0.14, 0.14} {
			m.SetMat(MatMetal)
			m.Lathe(s*0.42, s*y, 0.05, 0.12, [][2]float64{{0, 0.02}, {0.7, 0.025}, {0.8, 0.05}, {1, 0.045}}, 6, hexc(0x3a3a40), true)
			m.SetMat(MatFlat)
			m.GlowDot(hexc(0xff8a30), v3(s*0.42, s*y, 0.19), 0.03)
		}
		if age >= 2 {
			b.bellTower(-s*0.38, -s*0.38, s*0.07, s*0.4)
		}
		if age >= 3 {
			b.tower(-s*0.38, s*0.38, 0.05, s*0.07, s*0.4, true)
		}
	}
	b.banner(s*0.44, s*0.42, 0.05, s*0.3)
}

func (b *fwoB) funArchery() {
	m, s, age := b.m, b.s, b.age
	b.base(0.48)
	b.yard(-s*0.02, -s*0.46, s*0.46, s*0.46, hexc(0x7a8a54))
	b.hall(-s*0.3, 0, s*0.26, s*0.76, s*0.22+0.02*float64(age), 1, 1)
	b.lean(-s*0.17, -s*0.36, s*0.02, s*0.36, s*0.17, s*0.24)
	m.SetMat(MatGround)
	m.Box(s*0.4, -s*0.44, 0.05, s*0.46, s*0.44, 0.05+s*0.12, hexc(0x6a5034), hexc(0x5a8a3a))
	n := 2 + age/2
	for i := 0; i < n; i++ {
		y := s * (-0.32 + 0.64*(float64(i)+0.5)/float64(n))
		m.SetMat(MatPlank)
		m.Tube(v3(s*0.37, y-0.05, 0.05), v3(s*0.35, y, s*0.2), 0.008, 4, b.wood)
		m.Tube(v3(s*0.37, y+0.05, 0.05), v3(s*0.35, y, s*0.2), 0.008, 4, b.wood)
		ax := v3(-1, 0, 0.25).Norm()
		m.SetMat(MatThatch)
		m.LatheAxis(v3(s*0.34, y, s*0.2), ax, 0.03, [][2]float64{{0, s * 0.07}, {1, s * 0.07}}, 10, hexc(0xd8c890), true)
		m.SetMat(MatFlat)
		m.LatheAxis(v3(s*0.34, y, s*0.2), ax, 0.033, [][2]float64{{0, s * 0.045}, {1, s * 0.045}}, 10, b.c.PC, true)
		m.LatheAxis(v3(s*0.34, y, s*0.2), ax, 0.036, [][2]float64{{0, s * 0.018}, {1, s * 0.018}}, 8, hexc(0xe8e0c0), true)
		for j := 1; j < 4; j++ {
			m.SetMat(MatPlank)
			m.Tube(v3(s*(0.04+0.08*float64(j)), y+s*0.1, 0.05), v3(s*(0.04+0.08*float64(j)), y+s*0.1, 0.1), 0.006, 3, b.wood.Scale(1.3))
		}
	}
	b.barrel(-s*0.08, -s*0.3, 0.05)
	for i := 0; i < 4; i++ {
		m.Tube(v3(-s*0.08+0.012*float64(i-2), -s*0.3, 0.15), v3(-s*0.08+0.025*float64(i-2), -s*0.3+0.01, 0.28), 0.004, 3, hexc(0xd8c890))
	}
	if age >= 2 {
		b.bellTower(-s*0.38, s*0.42, s*0.055, s*0.4)
	}
	b.banner(s*0.02, s*0.44, 0.05, s*0.32)
}

func (b *fwoB) funShrine() {
	m, s, age, st := b.m, b.s, b.age, b.st
	b.base(0.46)
	R := s * 0.34
	switch st {
	case fwoSEmp:
		m.SetMat(MatStone)
		m.Lathe(s*0.12, -s*0.04, 0.05, 0.05, [][2]float64{{0, s * 0.26}, {1, s * 0.25}}, 12, b.stone, false)
		m.SetMat(MatFlat)
		m.Lathe(s*0.12, -s*0.04, 0.095, 0.002, [][2]float64{{0, s * 0.24}, {1, s * 0.24}}, 12, hexc(0x5a9ac0), true)
		x0, y0, x1, y1 := -s*0.42, -s*0.14, -s*0.16, s*0.18
		m.SetMat(MatStone)
		m.Box(x0, y0, 0.05, x1, y1, 0.05+s*0.22, b.stone.Scale(1.08), b.stone)
		b.roofOn(x0, y0, x1, y1, 0.05+s*0.22, 0, 1.3)
		Q, W := b.plane(0, x0, y0, x1, y1)
		b.door(Q, W/2, 0.05, s*0.14, s*0.08)
		b.roseWindow(Q, W/2, 0.05+s*0.2, s*0.035)
		b.statue(s*0.12, -s*0.04, 0.08, s*0.26, fwoHuman, "sword", hexc(0xd8d4c8))
		m.SetMat(MatMetal)
		m.Lathe(s*0.12, -s*0.04, 0.08+s*0.3, s*0.06, [][2]float64{{0, 0.01}, {0.5, 0.008}, {0.7, 0.03}, {1, 0.035}}, 8, b.trim, true)
		m.SetMat(MatFlat)
		m.GlowDot(b.c.Glow, v3(s*0.12, -s*0.04, 0.08+s*0.37), s*0.03)
	case fwoSCat:
		m.SetMat(MatCut)
		m.Lathe(0, 0, 0.05, 0.05, [][2]float64{{0, R * 1.1}, {1, R * 1.05}}, 16, b.stone, true)
		m.SetMat(MatFlat)
		var lp, dp []V3
		for i := 0; i <= 8; i++ {
			a := math.Pi * float64(i) / 8
			lp = append(lp, v3(math.Cos(a)*R*0.6, math.Sin(a)*R*0.6, 0.102))
			dp = append(dp, v3(math.Cos(a+math.Pi)*R*0.6, math.Sin(a+math.Pi)*R*0.6, 0.102))
		}
		m.Face(hexc(0xf0ece0), lp...)
		m.Face(hexc(0x2a2a30), dp...)
		for i := 0; i < 8; i++ {
			a := float64(i) / 8 * 2 * math.Pi
			x, y := math.Cos(a)*R, math.Sin(a)*R
			m.SetMat(MatPaint)
			m.Cylinder(x, y, 0.1, s*0.2, 0.022, 6, b.wood)
			m.SetMat(MatMetal)
			m.Lathe(x, y, 0.1+s*0.2, 0.03, [][2]float64{{0, 0.03}, {1, 0.012}}, 6, b.trim, true)
			m.SetMat(MatFlat)
			m.GlowDot(b.c.Glow, v3(x, y, 0.1+s*0.24), 0.018)
		}
		if age >= 1 {
			m.SetMat(MatPaint)
			for _, dx := range []float64{-1, 1} {
				for _, dy := range []float64{-1, 1} {
					m.Cylinder(dx*s*0.1, dy*s*0.1, 0.1, s*0.2, 0.014, 6, b.wood)
				}
			}
			m.SetMat(MatTile)
			b.pwCatRoof(-s*0.12, -s*0.12, s*0.12, s*0.12, 0.1+s*0.2, s*0.1, 0.06, b.roofC())
		}
	case fwoSElf:
		m.SetMat(MatBark)
		m.Lathe(0, 0, 0.05, s*0.42, [][2]float64{{0, s * 0.12}, {0.15, s * 0.07}, {0.7, s * 0.05}, {1, s * 0.03}}, 7, hexc(0x6a5a3c), true)
		for i := 0; i < 5; i++ {
			a := float64(i)/5*2*math.Pi + 0.3
			m.TubePath([]V3{v3(math.Cos(a)*s*0.05, math.Sin(a)*s*0.05, 0.12), v3(math.Cos(a)*s*0.14, math.Sin(a)*s*0.14, 0.07), v3(math.Cos(a)*s*0.22, math.Sin(a)*s*0.22, 0.05)}, 0.03, 0.01, 5, hexc(0x6a5a3c))
		}
		m.SetMat(MatLeaf)
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			m.Lathe(math.Cos(a)*s*0.14, math.Sin(a)*s*0.14, s*(0.36+0.03*float64(i%2)), s*0.22, [][2]float64{{0, s * 0.08}, {0.4, s * 0.14}, {1, s * 0.02}}, 6, hexc(0x4e8a48).Scale(0.9+0.06*float64(i%3)), true)
		}
		for i := 0; i < 7; i++ {
			a := float64(i) / 7 * 2 * math.Pi
			x, y := math.Cos(a)*R, math.Sin(a)*R
			m.SetMat(MatMarble)
			m.Lathe(x, y, 0.05, s*0.16, [][2]float64{{0, 0.03}, {0.8, 0.022}, {1, 0.004}}, 5, b.wall, true)
			m.SetMat(MatFlat)
			m.GlowDot(b.c.Glow, v3(x, y, 0.05+s*0.1), 0.012)
		}
	default:
		for i := 0; i < 6; i++ {
			a := float64(i)/6*2*math.Pi + 0.5
			x, y := math.Cos(a)*R, math.Sin(a)*R
			m.SetMat(MatCut)
			m.BevelBox(WorldFrame().At(x, y, 0.05+s*0.1).Yaw(a), 0.03, 0.05, s*0.1, 0.01, b.stone, b.stone.Scale(1.1))
			m.SetMat(MatFlat)
			m.Glow(b.glowC, v3(x+math.Cos(a)*0.032, y+math.Sin(a)*0.032, 0.05+s*0.14), v3(x+math.Cos(a)*0.032-math.Sin(a)*0.015, y+math.Sin(a)*0.032+math.Cos(a)*0.015, 0.05+s*0.1), v3(x+math.Cos(a)*0.032, y+math.Sin(a)*0.032, 0.05+s*0.06), v3(x+math.Cos(a)*0.032+math.Sin(a)*0.015, y+math.Sin(a)*0.032-math.Cos(a)*0.015, 0.05+s*0.1))
		}
		b.statue(0, 0, 0.05, s*0.3, fwoDwarf, "hammer", hexc(0x8a9094))
	}
	if age >= 2 {
		m.SetMat(MatMetal)
		m.Torus(v3(0, 0, 0.12), v3(0, 0, 1), R*1.15, 0.01, 16, 4, b.trim)
	}
}

func (b *fwoB) funMageTower() {
	m, s, age, st := b.m, b.s, b.age, b.st
	b.base(0.44)
	r := s * 0.12
	h := s * (0.62 + 0.06*float64(age))
	switch st {
	case fwoSEmp:
		top := b.tower(0, 0, 0.05, r, h, false)
		m.SetMat(MatMetal)
		c := v3(0, 0, top+s*0.12)
		for i := 0; i < 3; i++ {
			a := float64(i) * math.Pi / 3
			m.Torus(c, v3(math.Cos(a), math.Sin(a), 0.6).Norm(), s*0.11, 0.008, 12, 4, b.trim)
		}
		m.Tube(v3(0, 0, top), c, 0.01, 4, b.trim)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xffd070), c, s*0.035)
	case fwoSCat:
		b.tower(0, 0, 0.05, r, h, true)
		m.SetMat(MatCrystal)
		m.Sphere(r*2.2, -r*2.2, 0.05+s*0.12, s*0.05, 8, hexc(0x5ab08a))
	case fwoSElf:
		top := b.tower(0, 0, 0.05, r, h, false)
		b.crystal(0, 0, top+s*0.04, s*0.22, s*0.06, b.c.Glow)
		m.SetMat(MatMetal)
		m.Torus(v3(0, 0, top+s*0.14), v3(0.2, 0, 1), s*0.1, 0.008, 12, 4, b.trim)
	default:
		top := b.tower(0, 0, 0.05, r*1.2, h*0.75, false)
		m.SetMat(MatMetal)
		m.Lathe(0, 0, top-0.05, s*0.12, [][2]float64{{0, r * 1.1}, {0.6, r * 0.7}, {1, r * 0.4}}, 8, b.roofC(), true)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff8a30), v3(0, 0, top+s*0.1), s*0.04)
		for _, z := range []float64{0.3, 0.55} {
			for i := 0; i < 8; i++ {
				a := float64(i) / 8 * 2 * math.Pi
				p := v3(math.Cos(a)*r*1.22, math.Sin(a)*r*1.22, 0.05+h*0.75*z)
				m.GlowDot(b.glowC, p, 0.012)
			}
		}
	}
	if age >= 2 {
		for i := 0; i < 2; i++ {
			a := float64(i)*math.Pi + 0.8
			b.tower(math.Cos(a)*s*0.34, math.Sin(a)*s*0.34, 0.05, s*0.045, s*0.3, true)
		}
	}
}

type fwoB struct {
	m                                         *Mesh
	c                                         *SFBCtx
	st, age                                   int
	s                                         float64
	stone, wall, wood, roof, trim, win, glowC RGB
	fine                                      bool
	rec                                       bool
	shells                                    []pw3Shell
}

func fwoStyleOf(key string) int {
	switch key {
	case "fhb_seonhwan":
		return fwoSCat
	case "fhb_silien":
		return fwoSElf
	}
	return fwoSEmp
}

func fwoNewB(m *Mesh, c *SFBCtx) *fwoB {
	b := &fwoB{m: m, c: c, st: fwoStyleOf(c.F.Key), age: c.Age, s: c.S, trim: hexc(0xd8b04a), glowC: c.Glow}
	switch b.st {
	case fwoSEmp:
		b.stone, b.wall, b.wood, b.roof, b.win = hexc(0xa29c8e), hexc(0xe4d8ba), hexc(0x4a3422), hexc(0x8e3c30).Mix(c.PC, 0.2), hexc(0x2a3038)
		b.glowC = hexc(0xffc868)
	case fwoSCat:
		b.stone, b.wall, b.wood, b.roof, b.win = hexc(0xb4ac9c), hexc(0xece4d4), hexc(0xa8322a), hexc(0x2f7a6a).Mix(c.PC, 0.18), hexc(0x4a2a22)
		b.glowC = hexc(0xffd070)
	case fwoSElf:
		b.stone, b.wall, b.wood, b.roof, b.win = hexc(0xd4d8da), hexc(0xf2f2ec), hexc(0xcfc8b0), hexc(0x3f6f9a).Mix(c.PC, 0.25), hexc(0x7ac8f0)
	case fwoSDwf:
		b.stone, b.wall, b.wood, b.roof, b.win = hexc(0x666c70), hexc(0x7e8488), hexc(0x4a3a2c), hexc(0x8a6a3c).Mix(c.PC, 0.22), hexc(0xffa040)
		b.trim = hexc(0xd5a550)
		b.glowC = hexc(0xffa040)
	}
	return b
}

func (b *fwoB) plane(f int, x0, y0, x1, y1 float64) (func(d, z, out float64) V3, float64) {
	if f == 0 {
		return func(d, z, out float64) V3 {
			return v3(x1+out, y0+d, z)
		}, y1 - y0
	}
	return func(d, z, out float64) V3 {
		return v3(x1-d, y1+out, z)
	}, x1 - x0
}

func (b *fwoB) quad(P func(d, z, out float64) V3, d0, z0, d1, z1, out float64, col RGB) {
	b.m.Face(col, P(d0, z0, out), P(d1, z0, out), P(d1, z1, out), P(d0, z1, out))
}

func (b *fwoB) window(P func(d, z, out float64) V3, d, z0, h, w float64) {
	m := b.m
	lit := true
	if b.age < 2 {
		sn := b.glowC
		b.glowC = sn.Scale(0.9)
		defer func() {
			b.glowC = sn
		}()
	}
	m.SetMat(MatFlat)
	switch b.st {
	case fwoSEmp:
		b.quad(P, d-w/2-0.012, z0-0.012, d+w/2+0.012, z0+h+0.012, 0.008, b.wood)
		if lit {
			m.Glow(b.glowC.Scale(0.8), P(d-w/2, z0, 0.012), P(d+w/2, z0, 0.012), P(d+w/2, z0+h, 0.012), P(d-w/2, z0+h, 0.012))
		} else {
			b.quad(P, d-w/2, z0, d+w/2, z0+h, 0.012, b.win)
		}
		b.quad(P, d-0.006, z0, d+0.006, z0+h, 0.015, b.wood)
		b.quad(P, d-w/2, z0+h*0.5-0.006, d+w/2, z0+h*0.5+0.006, 0.015, b.wood)
	case fwoSCat:
		b.quad(P, d-w/2-0.014, z0-0.014, d+w/2+0.014, z0+h+0.014, 0.008, b.wood)
		if lit {
			m.Glow(b.glowC.Scale(0.75), P(d-w/2, z0, 0.012), P(d+w/2, z0, 0.012), P(d+w/2, z0+h, 0.012), P(d-w/2, z0+h, 0.012))
		} else {
			b.quad(P, d-w/2, z0, d+w/2, z0+h, 0.012, b.win)
		}
		for i := 1; i < 4; i++ {
			x := d - w/2 + w*float64(i)/4
			b.quad(P, x-0.004, z0, x+0.004, z0+h, 0.015, b.trim.Scale(0.8))
		}
		b.quad(P, d-w/2, z0+h*0.62, d+w/2, z0+h*0.62+0.008, 0.015, b.trim.Scale(0.8))
	case fwoSElf:
		pts := []V3{P(d-w/2, z0, 0.012), P(d+w/2, z0, 0.012), P(d+w/2, z0+h*0.7, 0.012), P(d+w*0.28, z0+h*0.9, 0.012), P(d, z0+h, 0.012), P(d-w*0.28, z0+h*0.9, 0.012), P(d-w/2, z0+h*0.7, 0.012)}
		fr := []V3{P(d-w/2-0.014, z0-0.014, 0.008), P(d+w/2+0.014, z0-0.014, 0.008), P(d+w/2+0.014, z0+h*0.72, 0.008), P(d, z0+h+0.03, 0.008), P(d-w/2-0.014, z0+h*0.72, 0.008)}
		m.Face(b.trim, fr...)
		m.Glow(b.win.Scale(ternF(lit, 1, 0.7)), pts...)
	case fwoSDwf:
		b.quad(P, d-w/2-0.02, z0-0.02, d+w/2+0.02, z0+h+0.03, 0.008, b.stone.Scale(0.7))
		if lit {
			m.Glow(b.win.Scale(0.85), P(d-w/2, z0, 0.012), P(d+w/2, z0, 0.012), P(d+w/2, z0+h, 0.012), P(d-w/2, z0+h, 0.012))
		} else {
			b.quad(P, d-w/2, z0, d+w/2, z0+h, 0.012, hexc(0x1e2024))
		}
		b.quad(P, d-w/2-0.03, z0+h, d+w/2+0.03, z0+h+0.035, 0.016, b.trim.Scale(0.75))
	}
	b.winExtra(P, d, z0, h, w)
}

func (b *fwoB) door(P func(d, z, out float64) V3, d, z0, h, w float64) {
	m := b.m
	m.SetMat(MatPlank)
	switch b.st {
	case fwoSEmp:
		m.Face(b.stone.Scale(0.8), P(d-w/2-0.03, z0, 0.01), P(d+w/2+0.03, z0, 0.01), P(d+w/2+0.03, z0+h*0.8, 0.01), P(d, z0+h+0.04, 0.01), P(d-w/2-0.03, z0+h*0.8, 0.01))
		m.Face(b.wood.Scale(1.25), P(d-w/2, z0, 0.016), P(d+w/2, z0, 0.016), P(d+w/2, z0+h*0.78, 0.016), P(d, z0+h, 0.016), P(d-w/2, z0+h*0.78, 0.016))
		b.quad(P, d-0.005, z0, d+0.005, z0+h*0.95, 0.019, b.wood.Scale(0.7))
		m.SetMat(MatMetal)
		b.quad(P, d-w/2, z0+h*0.3, d+w/2, z0+h*0.3+0.012, 0.02, hexc(0x3a3a40))
		b.quad(P, d-w/2, z0+h*0.6, d+w/2, z0+h*0.6+0.012, 0.02, hexc(0x3a3a40))
	case fwoSCat:
		b.quad(P, d-w/2-0.03, z0, d+w/2+0.03, z0+h+0.04, 0.01, b.wood.Scale(0.75))
		b.quad(P, d-w/2, z0, d+w/2, z0+h, 0.016, b.wood)
		b.quad(P, d-0.005, z0, d+0.005, z0+h, 0.019, b.wood.Scale(0.6))
		m.SetMat(MatMetal)
		for _, sx := range []float64{-0.25, 0.25} {
			for i := 0; i < 3; i++ {
				m.Stud(P(d+sx*w, z0+h*(0.25+0.25*float64(i)), 0.018), P(0, 0, 1).Sub(P(0, 0, 0)), 0.012, 0.008, b.trim)
			}
		}
		b.quad(P, d-w/2-0.05, z0+h+0.04, d+w/2+0.05, z0+h+0.075, 0.018, b.trim)
	case fwoSElf:
		m.SetMat(MatMetal)
		m.Face(b.trim, P(d-w/2-0.02, z0, 0.01), P(d+w/2+0.02, z0, 0.01), P(d+w/2+0.02, z0+h*0.7, 0.01), P(d, z0+h+0.05, 0.01), P(d-w/2-0.02, z0+h*0.7, 0.01))
		m.SetMat(MatPaint)
		m.Face(b.roof.Scale(0.8), P(d-w/2, z0, 0.016), P(d+w/2, z0, 0.016), P(d+w/2, z0+h*0.68, 0.016), P(d, z0+h, 0.016), P(d-w/2, z0+h*0.68, 0.016))
		m.SetMat(MatFlat)
		m.Glow(b.win, P(d, z0+h*0.62, 0.02), P(d+w*0.12, z0+h*0.5, 0.02), P(d, z0+h*0.38, 0.02), P(d-w*0.12, z0+h*0.5, 0.02))
	case fwoSDwf:
		m.SetMat(MatCut)
		m.Face(b.stone.Scale(0.75), P(d-w/2-0.06, z0, 0.012), P(d+w/2+0.06, z0, 0.012), P(d+w/2+0.04, z0+h+0.03, 0.012), P(d+w*0.3, z0+h+0.09, 0.012), P(d-w*0.3, z0+h+0.09, 0.012), P(d-w/2-0.04, z0+h+0.03, 0.012))
		m.SetMat(MatMetal)
		m.Face(b.roof.Scale(0.8), P(d-w/2, z0, 0.018), P(d+w/2, z0, 0.018), P(d+w/2, z0+h*0.82, 0.018), P(d+w*0.28, z0+h, 0.018), P(d-w*0.28, z0+h, 0.018), P(d-w/2, z0+h*0.82, 0.018))
		b.quad(P, d-0.006, z0, d+0.006, z0+h, 0.021, b.trim)
		b.quad(P, d-w/2, z0+h*0.45, d+w/2, z0+h*0.45+0.02, 0.021, b.trim)
		m.SetMat(MatFlat)
		m.Glow(b.glowC, P(d, z0+h*0.78, 0.024), P(d+0.025, z0+h*0.7, 0.024), P(d, z0+h*0.62, 0.024), P(d-0.025, z0+h*0.7, 0.024))
	}
}

func (b *fwoB) block(x0, y0, x1, y1, z0, h float64, door int) {
	m := b.m
	b.pw3RecBlock(x0, y0, x1, y1, z0, h)
	if b.fine {
		defer b.pw2Fine(x0, y0, x1, y1, z0, h, door)
	}
	switch b.st {
	case fwoSEmp:
		hs := math.Min(h*0.36, 0.3)
		m.SetMat(MatStone)
		m.Box(x0-0.012, y0-0.012, z0, x1+0.012, y1+0.012, z0+hs, b.stone, b.stone)
		m.SetMat(MatPlaster)
		m.Box(x0, y0, z0+hs, x1, y1, z0+h, b.wall, b.wall)
	case fwoSCat:
		m.SetMat(MatCut)
		m.Box(x0-0.05, y0-0.05, z0, x1+0.05, y1+0.05, z0+0.07, b.stone, b.stone.Scale(1.08))
		m.SetMat(MatPlaster)
		m.Box(x0, y0, z0+0.07, x1, y1, z0+h, b.wall, b.wall)
	case fwoSElf:
		m.SetMat(MatMarble)
		m.Box(x0-0.02, y0-0.02, z0, x1+0.02, y1+0.02, z0+0.06, b.stone, b.stone)
		m.Box(x0, y0, z0+0.06, x1, y1, z0+h, b.wall, b.wall)
	case fwoSDwf:
		m.SetMat(MatCut)
		t := math.Min(0.07, h*0.14)
		a := []V3{v3(x0-t, y0-t, z0), v3(x1+t, y0-t, z0), v3(x1+t, y1+t, z0), v3(x0-t, y1+t, z0)}
		u := []V3{v3(x0, y0, z0+h), v3(x1, y0, z0+h), v3(x1, y1, z0+h), v3(x0, y1, z0+h)}
		for i := 0; i < 4; i++ {
			j := (i + 1) % 4
			m.Face(b.wall.Scale(1-0.04*float64(i%2)), a[i], a[j], u[j], u[i])
		}
		m.Face(b.wall, u...)
	}
	for f := 0; f < 2; f++ {
		P, L := b.plane(f, x0, y0, x1, y1)
		hasDoor := door == f+1
		n := int(math.Max(1, math.Round(L/0.42)))
		bay := L / float64(n)
		dbay := n / 2
		switch b.st {
		case fwoSEmp:
			hs := math.Min(h*0.36, 0.3)
			m.SetMat(MatPlank)
			for i := 0; i <= n; i++ {
				d := math.Min(math.Max(bay*float64(i), 0.02), L-0.02)
				b.quad(P, d-0.02, z0+hs, d+0.02, z0+h, 0.01, b.wood)
			}
			b.quad(P, 0, z0+hs, L, z0+hs+0.035, 0.012, b.wood)
			b.quad(P, 0, z0+h-0.035, L, z0+h, 0.012, b.wood)
			if h-hs > 0.4 {
				b.quad(P, 0, z0+(hs+h)/2-0.015, L, z0+(hs+h)/2+0.015, 0.012, b.wood)
			}
			for i := 0; i < n; i++ {
				d0, d1 := bay*float64(i), bay*float64(i+1)
				if hasDoor && i == dbay {
					continue
				}
				if (i == 0 || i == n-1) && n > 1 {
					za, zb := z0+hs+0.03, z0+h-0.03
					if i == n-1 {
						d0, d1 = d1, d0
					}
					m.Face(b.wood, P(d0+0.02*ternF(d1 > d0, 1, -1), za, 0.011), P(d0+0.06*ternF(d1 > d0, 1, -1), za, 0.011), P(d1, zb, 0.011), P(d1, zb-0.05, 0.011))
				} else {
					exu := math.Min(0.2, (h-hs)*0.4)
					b.window(P, (d0+d1)/2, z0+hs+(h-hs)*0.5-exu*0.2, exu, math.Min(0.16, bay*0.45))
				}
			}
		case fwoSCat:
			m.SetMat(MatPaint)
			for i := 0; i <= n; i++ {
				p := P(math.Min(math.Max(bay*float64(i), 0.0), L), z0+0.07, 0.012)
				m.Cylinder(p.X, p.Y, p.Z, h-0.07, 0.032, 6, b.wood)
			}
			b.quad(P, 0, z0+h-0.07, L, z0+h, 0.03, b.wood.Scale(0.85))
			b.quad(P, 0, z0+h-0.085, L, z0+h-0.07, 0.034, b.trim)
			for i := 0; i < n; i++ {
				if hasDoor && i == dbay {
					continue
				}
				exu := math.Min(0.24, (h-0.07)*0.42)
				b.window(P, bay*(float64(i)+0.5), z0+0.07+(h-0.07)*0.34, exu, math.Min(0.2, bay*0.55))
			}
		case fwoSElf:
			m.SetMat(MatMarble)
			for i := 0; i <= n; i++ {
				d := math.Min(math.Max(bay*float64(i), 0.015), L-0.015)
				b.quad(P, d-0.015, z0+0.06, d+0.015, z0+h, 0.012, b.stone.Scale(1.06))
			}
			m.SetMat(MatMetal)
			b.quad(P, 0, z0+h-0.03, L, z0+h, 0.016, b.trim)
			b.quad(P, 0, z0+0.06, L, z0+0.08, 0.016, b.roof.Scale(0.9))
			for i := 0; i < n; i++ {
				if hasDoor && i == dbay {
					continue
				}
				exu := math.Min(0.4, (h-0.06)*0.62)
				b.window(P, bay*(float64(i)+0.5), z0+0.06+(h-0.06)*0.2, exu, math.Min(0.11, bay*0.36))
			}
		case fwoSDwf:
			m.SetMat(MatMetal)
			sl := func(z float64) float64 {
				return math.Min(0.07, h*0.14) * (1 - (z-z0)/h)
			}
			zb := z0 + h*0.72
			b.quad(P, 0, zb, L, zb+0.045, sl(zb)+0.012, b.roof.Scale(0.85))
			for i := 0; i <= n; i++ {
				d := math.Min(math.Max(bay*float64(i), 0.03), L-0.03)
				m.Stud(P(d, zb+0.022, sl(zb)+0.014), P(0, 0, 1).Sub(P(0, 0, 0)), 0.016, 0.012, b.trim)
			}
			for i := 0; i < n; i++ {
				if hasDoor && i == dbay {
					continue
				}
				zw := z0 + h*0.36
				exu := math.Min(0.14, h*0.2)
				b.windowAt(P, bay*(float64(i)+0.5), zw, exu, math.Min(0.1, bay*0.3), sl(zw))
			}
		}
		if hasDoor {
			dz := z0
			if b.st == fwoSCat {
				dz = z0 + 0.07
			}
			dh := math.Min(0.42, h*0.62)
			o := 0.0
			if b.st == fwoSDwf {
				o = math.Min(0.07, h*0.14)
			}
			PP := func(d, z, out float64) V3 {
				return P(d, z, out+o*(1-(z-z0)/h))
			}
			b.door(PP, bay*(float64(dbay)+0.5), dz, dh, math.Min(0.26, bay*0.62))
			b.doorExtra(PP, bay*(float64(dbay)+0.5), dz, dh, math.Min(0.26, bay*0.62))
		}
	}
	b.dwhoBlockWeave(x0, y0, x1, y1, z0, h)
	b.blockExtra(x0, y0, x1, y1, z0, h, door)
	m.SetMat(MatStone)
}

func (b *fwoB) windowAt(P func(d, z, out float64) V3, d, z0, h, w, off float64) {
	b.window(func(dd, z, out float64) V3 {
		return P(dd, z, out+off)
	}, d, z0, h, w)
}

func (b *fwoB) roofOn0(x0, y0, x1, y1, z0 float64, ax int, rh float64) float64 {
	m := b.m
	span := y1 - y0
	if ax == 1 {
		span = x1 - x0
	}
	gab := func(h, o float64, roof, gable RGB) {
		if ax == 0 {
			m.GableX(x0, y0, x1, y1, z0, h, o, roof, gable)
		} else {
			m.GableY(x0, y0, x1, y1, z0, h, o, roof, gable)
		}
	}
	ridge := func(z, r float64, col RGB) {
		if ax == 0 {
			m.Box(x0-0.05, (y0+y1)/2-r, z-r, x1+0.05, (y0+y1)/2+r, z+r, col, col.Scale(1.1))
		} else {
			m.Box((x0+x1)/2-r, y0-0.05, z-r, (x0+x1)/2+r, y1+0.05, z+r, col, col.Scale(1.1))
		}
	}
	rc, rm := b.roofLook()
	switch b.st {
	case fwoSEmp:
		h := span * 0.62 * rh
		m.SetMat(rm)
		gab(h, 0.07, rc, b.wall)
		b.dwhoTiles(x0, y0, x1, y1, z0, h, 0.07, ax, rc)
		b.gableDetail(x0, y0, x1, y1, z0, h, 0.07, ax)
		if b.age >= 3 {
			for _, sg := range []float64{0, 1} {
				var p V3
				if ax == 0 {
					p = v3(x0+(x1-x0)*sg, (y0+y1)/2, z0+h)
				} else {
					p = v3((x0+x1)/2, y0+(y1-y0)*sg, z0+h)
				}
				m.SetMat(MatMetal)
				xpcSpike(m, p, p.Add(v3(0, 0, 0.14)), 0.014, b.trim)
			}
		}
		m.SetMat(MatPlank)
		ridge(z0+h, 0.014, b.wood)
		if ax == 0 {
			ym := (y0 + y1) / 2
			m.Face(b.wood, v3(x1+0.008, ym-0.018, z0), v3(x1+0.008, ym+0.018, z0), v3(x1+0.008, ym+0.018, z0+h*0.9), v3(x1+0.008, ym-0.018, z0+h*0.9))
			m.Face(b.wood, v3(x1+0.008, y0+span*0.2, z0+h*0.36), v3(x1+0.008, y1-span*0.2, z0+h*0.36), v3(x1+0.008, y1-span*0.2, z0+h*0.36+0.03), v3(x1+0.008, y0+span*0.2, z0+h*0.36+0.03))
		} else {
			xm := (x0 + x1) / 2
			m.Face(b.wood, v3(xm-0.018, y1+0.008, z0), v3(xm+0.018, y1+0.008, z0), v3(xm+0.018, y1+0.008, z0+h*0.9), v3(xm-0.018, y1+0.008, z0+h*0.9))
			m.Face(b.wood, v3(x0+span*0.2, y1+0.008, z0+h*0.36), v3(x1-span*0.2, y1+0.008, z0+h*0.36), v3(x1-span*0.2, y1+0.008, z0+h*0.36+0.03), v3(x0+span*0.2, y1+0.008, z0+h*0.36+0.03))
		}
		return h
	case fwoSCat:
		h := span * 0.42 * rh
		m.SetMat(rm)
		b.pwCatRoof(x0, y0, x1, y1, z0, h, 0.1, rc)
		b.catEaves(x0, y0, x1, y1, z0, h, ax)
		m.SetMat(MatMetal)
		if b.age == 0 {
		} else if ax == 0 {
			l := (x1 - x0) * 0.45 / 2
			xm, ym := (x0+x1)/2, (y0+y1)/2
			m.Box(xm-l, ym-0.02, z0+h-0.01, xm+l, ym+0.02, z0+h+0.035, b.trim, b.trim)
			for _, sg := range []float64{-1, 1} {
				xpcSpike(m, v3(xm+sg*l, ym, z0+h), v3(xm+sg*(l+0.06), ym, z0+h+0.1), 0.022, b.trim)
			}
		} else {
			l := (y1 - y0) * 0.45 / 2
			xm, ym := (x0+x1)/2, (y0+y1)/2
			m.Box(xm-0.02, ym-l, z0+h-0.01, xm+0.02, ym+l, z0+h+0.035, b.trim, b.trim)
			for _, sg := range []float64{-1, 1} {
				xpcSpike(m, v3(xm, ym+sg*l, z0+h), v3(xm, ym+sg*(l+0.06), z0+h+0.1), 0.022, b.trim)
			}
		}
		for _, cx := range []float64{x0 - 0.16, x1 + 0.16} {
			for _, cy := range []float64{y0 - 0.16, y1 + 0.16} {
				xpcSpike(m, v3(cx, cy, z0+h*0.22), v3(cx+math.Copysign(0.05, cx-(x0+x1)/2), cy+math.Copysign(0.05, cy-(y0+y1)/2), z0+h*0.22+0.07), 0.014, b.trim)
			}
		}
		return h + 0.03
	case fwoSElf:
		h := span * 1.05 * rh
		cx, cy, hw, hd := (x0+x1)/2, (y0+y1)/2, (x1-x0)/2, (y1-y0)/2
		rect := func(k, kz float64) [][2]float64 {
			a, bb := hw*k, hd*k
			if hw > hd {
				a = hd*k + (hw-hd)*math.Max(0, k-0.15)/0.85
			} else {
				bb = hw*k + (hd-hw)*math.Max(0, k-0.15)/0.85
			}
			_ = kz
			return [][2]float64{{-a, -bb}, {a, -bb}, {a, bb}, {-a, bb}}
		}
		zs := []float64{-0.03, 0.02, 0.18, 0.4, 0.65, 0.88, 1}
		ks := []float64{1.16, 1.04, 0.8, 0.55, 0.34, 0.16, 0.03}
		m.SetMat(rm)
		for i := 1; i < len(zs); i++ {
			cw, rb := rect(ks[i-1], 0), rect(ks[i], 0)
			za, zb := z0+zs[i-1]*h, z0+zs[i]*h
			for j := 0; j < 4; j++ {
				k := (j + 1) % 4
				m.Face(rc.Scale(1-0.05*float64(j%2)), v3(cx+cw[j][0], cy+cw[j][1], za), v3(cx+cw[k][0], cy+cw[k][1], za), v3(cx+rb[k][0], cy+rb[k][1], zb), v3(cx+rb[j][0], cy+rb[j][1], zb))
			}
		}
		b.dwhoSpireBands(cx, cy, z0, h, func(k float64) [][2]float64 {
			return rect(k, 0)
		}, zs, ks)
		m.SetMat(MatMetal)
		m.Box(x0-0.035, y0-0.035, z0-0.02, x1+0.035, y1+0.035, z0+0.012, b.trim, b.trim)
		if b.age >= 1 {
			for _, sx := range []float64{-1, 1} {
				for _, sy := range []float64{-1, 1} {
					var path []V3
					for i := 0; i < len(zs)-1; i++ {
						r := rect(ks[i], 0)
						path = append(path, v3(cx+sx*math.Abs(r[0][0])*1.01, cy+sy*math.Abs(r[0][1])*1.01, z0+zs[i]*h+0.005))
					}
					m.TubePath(path, 0.009, 0.006, 3, b.trim)
				}
			}
		}
		xpcSpike(m, v3(cx, cy, z0+h-0.03), v3(cx, cy, z0+h+0.2+0.04*float64(b.age)), 0.016, b.trim)
		return h + 0.12
	}
	h := span * 0.3 * rh
	m.SetMat(rm)
	gab(h, 0.05, rc, b.stone.Scale(0.9))
	b.dwhoTiles(x0, y0, x1, y1, z0, h, 0.05, ax, rc)
	b.gableDetail(x0, y0, x1, y1, z0, h, 0.05, ax)
	ridge(z0+h, 0.028, b.trim)
	n := 4
	for i := 1; i < n; i++ {
		t := float64(i) / float64(n)
		if ax == 0 {
			x := x0 + (x1-x0)*t
			m.Face(b.trim.Scale(0.8), v3(x-0.012, y1+0.052, z0-0.016), v3(x+0.012, y1+0.052, z0-0.016), v3(x+0.012, (y0+y1)/2, z0+h+0.004), v3(x-0.012, (y0+y1)/2, z0+h+0.004))
		} else {
			y := y0 + (y1-y0)*t
			m.Face(b.trim.Scale(0.8), v3(x1+0.052, y-0.012, z0-0.016), v3(x1+0.052, y+0.012, z0-0.016), v3((x0+x1)/2, y+0.012, z0+h+0.004), v3((x0+x1)/2, y-0.012, z0+h+0.004))
		}
	}
	m.SetMat(MatFlat)
	if ax == 0 {
		m.Glow(b.glowC, v3(x1+0.01, (y0+y1)/2, z0+h*0.7), v3(x1+0.01, (y0+y1)/2+0.03, z0+h*0.45), v3(x1+0.01, (y0+y1)/2, z0+h*0.2), v3(x1+0.01, (y0+y1)/2-0.03, z0+h*0.45))
	} else {
		m.Glow(b.glowC, v3((x0+x1)/2, y1+0.01, z0+h*0.7), v3((x0+x1)/2-0.03, y1+0.01, z0+h*0.45), v3((x0+x1)/2, y1+0.01, z0+h*0.2), v3((x0+x1)/2+0.03, y1+0.01, z0+h*0.45))
	}
	return h
}

func (b *fwoB) hall(cx, cy, w, d, h float64, ax, door int) float64 {
	x0, y0, x1, y1 := cx-w/2, cy-d/2, cx+w/2, cy+d/2
	b.block(x0, y0, x1, y1, 0.05, h, door)
	b.corners(x0, y0, x1, y1, 0.05, h)
	return 0.05 + h + b.roofOn(x0, y0, x1, y1, 0.05+h, ax, 1)
}

func (b *fwoB) corners(x0, y0, x1, y1, z0, h float64) {
	m := b.m
	for _, x := range []float64{x0, x1} {
		for _, y := range []float64{y0, y1} {
			switch b.st {
			case fwoSElf:
				m.SetMat(MatMarble)
				m.Lathe(x, y, z0, h+0.1, [][2]float64{{0, 0.045}, {0.9, 0.034}, {1, 0.044}}, 6, b.stone.Scale(1.05), true)
				m.SetMat(MatSlate)
				m.Lathe(x, y, z0+h+0.1, 0.22, [][2]float64{{0, 0.05}, {0.4, 0.024}, {1, 0.003}}, 6, b.roof, true)
			case fwoSDwf:
				if x == x0 && y == y0 {
					continue
				}
				m.SetMat(MatCut)
				m.Extrude(Frame{v3(x, y, z0), v3(math.Copysign(1, x-(x0+x1)/2), 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.05, 0}, {0.13, 0}, {0.05, h * 0.8}, {0.05, h + 0.04}, {-0.05, h + 0.04}}, -0.06, 0.06, 0.012, b.stone.Scale(0.92), b.stone.Scale(1.05))
				m.SetMat(MatMetal)
				m.BevelBox(WorldFrame().At(x, y, z0+h+0.055), 0.065, 0.065, 0.018, 0.006, b.trim, b.trim)
			}
		}
	}
}

func (b *fwoB) hall2(cx, cy, w, d, h1, h2 float64, ax, door int) float64 {
	x0, y0, x1, y1 := cx-w/2, cy-d/2, cx+w/2, cy+d/2
	b.block(x0, y0, x1, y1, 0.05, h1, door)
	z := 0.05 + h1
	switch b.st {
	case fwoSEmp:
		j := 0.045
		b.m.SetMat(MatPlank)
		b.m.Box(x0-j, y0-j, z-0.02, x1+j, y1+j, z+0.02, b.wood, b.wood)
		b.blockUp(x0-j, y0-j, x1+j, y1+j, z+0.02, h2)
		return z + 0.02 + h2 + b.roofOn(x0-j, y0-j, x1+j, y1+j, z+0.02+h2, ax, 1)
	case fwoSCat:
		b.m.SetMat(MatTile)
		b.pwCatRoof(x0, y0, x1, y1, z, 0.14, 0.1, b.roofC())
		k := 0.14
		b.blockUp(x0+w*k, y0+d*k, x1-w*k, y1-d*k, z+0.05, h2)
		return z + 0.05 + h2 + b.roofOn(x0+w*k, y0+d*k, x1-w*k, y1-d*k, z+0.05+h2, ax, 1)
	}
	k := 0.1
	b.m.SetMat(MatMetal)
	b.m.Box(x0-0.03, y0-0.03, z-0.015, x1+0.03, y1+0.03, z+0.02, b.trim, b.stone.Scale(1.05))
	b.blockUp(x0+w*k, y0+d*k, x1-w*k, y1-d*k, z+0.02, h2)
	return z + 0.02 + h2 + b.roofOn(x0+w*k, y0+d*k, x1-w*k, y1-d*k, z+0.02+h2, ax, 1)
}

func (b *fwoB) blockUp(x0, y0, x1, y1, z0, h float64) {
	if b.st != fwoSEmp {
		b.block(x0, y0, x1, y1, z0, h, 0)
		return
	}
	m := b.m
	b.pw3RecBlock(x0, y0, x1, y1, z0, h)
	m.SetMat(MatPlaster)
	m.Box(x0, y0, z0, x1, y1, z0+h, b.wall, b.wall)
	for f := 0; f < 2; f++ {
		P, L := b.plane(f, x0, y0, x1, y1)
		n := int(math.Max(1, math.Round(L/0.4)))
		bay := L / float64(n)
		m.SetMat(MatPlank)
		for i := 0; i <= n; i++ {
			d := math.Min(math.Max(bay*float64(i), 0.02), L-0.02)
			b.quad(P, d-0.018, z0, d+0.018, z0+h, 0.01, b.wood)
		}
		b.quad(P, 0, z0+h-0.03, L, z0+h, 0.012, b.wood)
		for i := 0; i < n; i++ {
			d0, d1 := bay*float64(i), bay*float64(i+1)
			if i%2 == 0 || n == 1 {
				b.window(P, (d0+d1)/2, z0+h*0.32, math.Min(0.18, h*0.45), math.Min(0.14, bay*0.45))
			} else {
				m.SetMat(MatPlank)
				m.Face(b.wood, P(d0+0.02, z0+0.01, 0.011), P(d0+0.05, z0+0.01, 0.011), P(d1-0.02, z0+h-0.04, 0.011), P(d1-0.05, z0+h-0.04, 0.011))
				m.Face(b.wood, P(d1-0.02, z0+0.01, 0.011), P(d1-0.05, z0+0.01, 0.011), P(d0+0.02, z0+h-0.04, 0.011), P(d0+0.05, z0+h-0.04, 0.011))
			}
		}
	}
}

func (b *fwoB) tower(x, y, z0, r, h float64, roofed bool) float64 {
	m := b.m
	if b.fine {
		defer b.pw2FineTower(x, y, z0, r, h)
	}
	switch b.st {
	case fwoSEmp:
		m.SetMat(MatStone)
		m.Box(x-r, y-r, z0, x+r, y+r, z0+h, b.stone, b.stone)
		m.Box(x-r-0.03, y-r-0.03, z0+h, x+r+0.03, y+r+0.03, z0+h+0.05, b.stone.Scale(0.92), b.stone)
		m.Crenel(x-r-0.03, y-r-0.03, x+r+0.03, y+r+0.03, z0+h+0.05, math.Max(0.045, r*0.3), b.stone)
		b.dwhoTowerSq(x, y, z0, r, h)
		b.towerExtra(x, y, z0, r, h)
		m.SetMat(MatFlat)
		for f := 0; f < 2; f++ {
			P, L := b.plane(f, x-r, y-r, x+r, y+r)
			b.quad(P, L/2-0.014, z0+h*0.5, L/2+0.014, z0+h*0.5+0.12, 0.012, hexc(0x1a1c20))
			b.quad(P, L/2-0.014, z0+h*0.82, L/2+0.014, z0+h*0.82+0.09, 0.012, hexc(0x1a1c20))
		}
		if roofed {
			m.SetMat(MatSlate)
			m.Hip(x-r*0.78, y-r*0.78, x+r*0.78, y+r*0.78, z0+h+0.06, r*2.3, 0.03, 0, hexc(0x4a5560).Mix(b.c.PC, 0.25))
			xpcSpike(m, v3(x, y, z0+h+r*2.3), v3(x, y, z0+h+r*2.3+0.14), 0.012, b.trim)
			return z0 + h + r*2.3 + 0.14
		}
		return z0 + h + 0.1
	case fwoSCat:
		m.SetMat(MatCut)
		m.Box(x-r-0.04, y-r-0.04, z0, x+r+0.04, y+r+0.04, z0+h*0.3, b.stone, b.stone)
		z := z0 + h*0.3
		tiers := 2
		if roofed {
			tiers = 3
		}
		hh := (h * 0.7) / float64(tiers)
		rr := r
		for i := 0; i < tiers; i++ {
			b.block(x-rr, y-rr, x+rr, y+rr, z-0.07, hh+0.07, 0)
			z += hh
			m.SetMat(MatTile)
			if i < tiers-1 {
				b.pwCatRoof(x-rr, y-rr, x+rr, y+rr, z, rr*0.55, 0.09, b.roofC())
				z += rr * 0.2
				rr *= 0.8
			}
		}
		return z + b.roofOn(x-rr, y-rr, x+rr, y+rr, z, 0, 1.5)
	case fwoSElf:
		m.SetMat(MatMarble)
		m.Lathe(x, y, z0, h, [][2]float64{{0, r * 1.12}, {0.06, r}, {0.8, r * 0.78}, {0.86, r * 0.98}, {0.9, r * 0.98}, {0.93, r * 0.8}, {1, r * 0.8}}, 14, b.wall, true)
		b.dwhoTowerRound(x, y, z0+h*0.06, h*0.74, func(t float64) float64 {
			return r * (1 - 0.22*(t*0.74+0.06)/0.8)
		}, 0.1, b.wall.Scale(0.84))
		m.SetMat(MatMetal)
		m.Lathe(x, y, z0+h*0.86, h*0.04, [][2]float64{{0, r * 1.0}, {1, r * 1.0}}, 14, b.trim, false)
		b.towerExtra(x, y, z0, r, h)
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			a := 0.25 + float64(i)*0.55
			ca, sa := math.Cos(a), math.Sin(a)
			for _, zz := range []float64{0.35, 0.62} {
				rr := r * (1 - 0.24*zz) * 0.985
				tx, ty := -sa, ca
				p := v3(x+ca*rr, y+sa*rr, z0+h*zz)
				w := r * 0.16
				m.Glow(b.win, p.Add(v3(-tx*w, -ty*w, 0)), p.Add(v3(tx*w, ty*w, 0)), p.Add(v3(tx*w, ty*w, h*0.1)), p.Add(v3(0, 0, h*0.15)), p.Add(v3(-tx*w, -ty*w, h*0.1)))
			}
		}
		if roofed {
			m.SetMat(MatSlate)
			m.Lathe(x, y, z0+h, r*3.4, [][2]float64{{0, r * 0.95}, {0.25, r * 0.6}, {0.6, r * 0.25}, {1, 0.004}}, 14, b.roofC(), true)
			xpcSpike(m, v3(x, y, z0+h+r*3.3), v3(x, y, z0+h+r*3.4+0.16), 0.012, b.trim)
			return z0 + h + r*3.4 + 0.16
		}
		return z0 + h
	}
	m.SetMat(MatCut)
	m.Lathe(x, y, z0, h, [][2]float64{{0, r * 1.25}, {0.12, r * 1.08}, {0.8, r}, {0.84, r * 1.14}, {1, r * 1.14}}, 14, b.wall, true)
	b.dwhoTowerRound(x, y, z0+h*0.12, h*0.68, func(t float64) float64 {
		return r * (1.08 - 0.08*t)
	}, 0.09, b.wall.Scale(0.62))
	m.SetMat(MatMetal)
	m.Lathe(x, y, z0+h*0.56, h*0.06, [][2]float64{{0, r * 1.07}, {1, r * 1.06}}, 14, b.roof.Scale(0.85), false)
	b.towerExtra(x, y, z0, r, h)
	m.SetMat(MatCut)
	for i := 0; i < 8; i += 2 {
		a := (float64(i) + 0.5) / 8 * 2 * math.Pi
		p := v3(x+math.Cos(a)*r*1.0, y+math.Sin(a)*r*1.0, z0+h+0.045)
		m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z).Yaw(a), r*0.16, r*0.3, 0.05, 0.012, b.stone, b.stone.Scale(1.1))
	}
	m.SetMat(MatFlat)
	for i := 0; i < 2; i++ {
		a := 0.39 + float64(i)*0.79
		p := v3(x+math.Cos(a)*r*1.02, y+math.Sin(a)*r*1.02, z0+h*0.32)
		tx, ty := -math.Sin(a)*r*0.12, math.Cos(a)*r*0.12
		m.Glow(b.win, p.Add(v3(-tx, -ty, 0)), p.Add(v3(tx, ty, 0)), p.Add(v3(tx, ty, h*0.12)), p.Add(v3(-tx, -ty, h*0.12)))
	}
	if roofed {
		m.SetMat(MatMetal)
		m.Lathe(x, y, z0+h+0.02, r*1.1, [][2]float64{{0, r * 1.2}, {0.4, r * 0.9}, {1, r * 0.2}}, 14, b.roofC(), true)
		m.GlowDot(b.glowC, v3(x, y, z0+h+r*1.1+0.06), r*0.3)
		return z0 + h + r*1.1 + 0.1
	}
	return z0 + h + 0.1
}

func (b *fwoB) base(k float64) {
	s, m := b.s, b.m
	if b.age == 0 {
		m.SetMat(MatGround)
		m.BevelBox(WorldFrame().At(0, 0, 0.02), s*k, s*k, 0.02, 0.015, hexc(0x6a5a40), hexc(0x7a6a4a))
		b.dwhoYard(k)
		return
	}
	m.SetMat(ternMat(b.st == fwoSEmp, MatStone, MatCut))
	m.BevelBox(WorldFrame().At(0, 0, 0.025), s*k, s*k, 0.025, 0.015, b.stone.Scale(0.72), b.stone.Scale(0.86))
	if b.age >= 2 {
		e := s * k
		for _, d := range []float64{-1, 1} {
			m.Box(-e, d*e-0.025, 0.04, e, d*e+0.025, 0.07, b.stone.Scale(0.95), b.stone.Scale(1.05))
			m.Box(d*e-0.025, -e, 0.04, d*e+0.025, e, 0.07, b.stone.Scale(0.95), b.stone.Scale(1.05))
		}
		if b.age >= 3 {
			for _, x := range []float64{-1, 1} {
				for _, y := range []float64{-1, 1} {
					p := v3(x*(e-0.04), y*(e-0.04), 0.07)
					m.SetMat(MatMetal)
					m.Tube(p, p.Add(v3(0, 0, 0.2)), 0.012, 5, hexc(0x3a3a40))
					m.Lathe(p.X, p.Y, p.Z+0.2, 0.06, [][2]float64{{0, 0.025}, {0.6, 0.035}, {1, 0.01}}, 6, b.trim, true)
					m.SetMat(MatFlat)
					m.GlowDot(b.glowC, p.Add(v3(0, 0, 0.22)), 0.02)
				}
			}
		}
	}
}

func (b *fwoB) roofC() RGB {
	c, _ := b.roofLook()
	return c
}

func (b *fwoB) roofLook() (RGB, Mat) {
	if b.age == 0 {
		switch b.st {
		case fwoSEmp:
			return hexc(0xa88c52), MatThatch
		case fwoSCat:
			return hexc(0x6e6c68), MatTile
		case fwoSElf:
			return hexc(0x8a96a2), MatSlate
		}
		return b.stone.Scale(0.85), MatSlate
	}
	switch b.st {
	case fwoSEmp, fwoSCat:
		return b.roof, MatTile
	case fwoSElf:
		return b.roof, MatSlate
	}
	return b.roof, MatMetal
}

func (b *fwoB) banner(x, y, z0, h float64) {
	m := b.m
	if b.age == 0 && h < b.s*0.5 {
		return
	}
	m.SetMat(MatPaint)
	m.Tube(v3(x, y, z0), v3(x, y, z0+h), 0.012, 5, b.wood.Scale(0.8))
	m.Tube(v3(x, y, z0+h-0.02), v3(x+0.13, y-0.13, z0+h-0.02), 0.008, 4, b.wood.Scale(0.8))
	m.SetMat(MatCloth)
	a, e := v3(x+0.012, y-0.012, z0+h-0.03), v3(x+0.125, y-0.125, z0+h-0.03)
	l := math.Min(h*0.5, 0.36)
	m.Face(b.c.PC, a, e, e.Add(v3(0, 0, -l)), lerp3(a, e, 0.5).Add(v3(0, 0, -l-0.05)), a.Add(v3(0, 0, -l)))
	c := lerp3(a, e, 0.5).Add(v3(0.004, 0.004, -l*0.45))
	m.Face(b.trim, c.Add(v3(0, 0, 0.045)), c.Add(v3(0.028, -0.028, 0)), c.Add(v3(0, 0, -0.045)), c.Add(v3(-0.028, 0.028, 0)))
	m.SetMat(MatMetal)
	xpcSpike(m, v3(x, y, z0+h), v3(x, y, z0+h+0.07), 0.012, b.trim)
}

func (b *fwoB) barrel(x, y, z float64) {
	b.m.SetMat(MatPlank)
	b.m.Lathe(x, y, z, 0.13, [][2]float64{{0, 0.045}, {0.5, 0.058}, {1, 0.045}}, 8, hexc(0x7a5a38), true)
	b.m.SetMat(MatMetal)
	b.m.Lathe(x, y, z+0.035, 0.012, [][2]float64{{0, 0.056}, {1, 0.056}}, 8, hexc(0x4a4a50), false)
	b.m.Lathe(x, y, z+0.085, 0.012, [][2]float64{{0, 0.056}, {1, 0.056}}, 8, hexc(0x4a4a50), false)
}

func (b *fwoB) crate(x, y, z, r float64) {
	b.m.SetMat(MatPlank)
	b.m.BevelBox(WorldFrame().At(x, y, z+r), r, r, r, 0.008, hexc(0x8a6a44), hexc(0x9a7a52))
}

func (b *fwoB) fence(x0, y0, x1, y1, h float64) {
	m := b.m
	a, e := v3(x0, y0, 0.05), v3(x1, y1, 0.05)
	n := int(math.Max(2, e.Sub(a).Len()/0.22))
	col := b.wood
	if b.st == fwoSElf {
		col = b.stone
	}
	m.SetMat(ternMat(b.st == fwoSDwf || b.st == fwoSElf, MatCut, MatPlank))
	for i := 0; i <= n; i++ {
		p := lerp3(a, e, float64(i)/float64(n))
		m.Box(p.X-0.016, p.Y-0.016, p.Z, p.X+0.016, p.Y+0.016, p.Z+h, col, col.Scale(1.15))
	}
	for _, z := range []float64{h * 0.45, h * 0.85} {
		m.Tube(a.Add(v3(0, 0, z)), e.Add(v3(0, 0, z)), 0.011, 4, col.Scale(0.9))
	}
}

func (b *fwoB) chimney(x, y, z0, h, r float64) {
	b.m.SetMat(ternMat(b.st == fwoSEmp, MatBrick, MatCut))
	col := b.stone.Scale(0.85)
	if b.st == fwoSEmp {
		col = hexc(0x8a5a48)
	}
	b.m.Box(x-r, y-r, z0, x+r, y+r, z0+h, col, col)
	b.m.Box(x-r-0.015, y-r-0.015, z0+h, x+r+0.015, y+r+0.015, z0+h+0.03, col.Scale(0.8), hexc(0x1a1a1c))
}

func (b *fwoB) statue(x, y, z, h float64, race int, w string, col RGB) {
	m := b.m
	m.SetMat(MatCut)
	m.BevelBox(WorldFrame().At(x, y, z+h*0.09), h*0.2, h*0.2, h*0.09, 0.012, b.stone, b.stone.Scale(1.1))
	k := h * 0.82
	if race == fwoDwarf {
		k = h * 0.7
	}
	dwhoStatue(m, v3(x, y, z+h*0.18), k, race, w, col)
}

func (b *fwoB) crystal(x, y, z, h, r float64, col RGB) {
	b.m.SetMat(MatCrystal)
	b.m.Lathe(x, y, z, h, [][2]float64{{0, r * 0.3}, {0.35, r}, {0.6, r * 0.9}, {1, 0.004}}, 6, col, true)
	b.m.GlowDot(col, v3(x, y, z+h*0.45), r*0.6)
}

func fwoBuilding(out *Mesh, k BKind, c *SFBCtx) bool {
	m := NewMesh()
	m.ZBuf = true
	b := fwoNewB(m, c)
	b.fine = pw2SmallKind(k)
	b.rec = pw3Bld(k)
	if !dwhoBldFun(b, k) && !fwoBldFun(b, k) {
		if !fwoBldKind(b, k) {
			return false
		}
		dwhoAfter(b, k)
	}
	if pw2Grows(c.F.Key, k) {
		b.pw2Grow(k)
	}
	switch k {
	case BLumber:
		b.pw2FineLumber()
	case BMining:
		b.pw2FineMine()
	case BMill:
		b.pw2FineMill()
	}
	b.pw3Finish(k)
	s := c.S
	m.Transform(func(p V3) V3 {
		return p.Add(v3(s/2, s/2, 0))
	})
	out.ZBuf = true
	out.Append(m)
	fwoBldDone[c.F.Key][k] = true
	return true
}

func fwoBldKind(b *fwoB, k BKind) bool {
	m, s, age, st := b.m, b.s, b.age, b.st
	race := []int{fwoHuman, fwoHuman, fwoElf, fwoDwarf}[st]
	stat := []RGB{hexc(0xb0aa9c), hexc(0x8ab0a0), hexc(0xe8e8e2), hexc(0x8a9094)}[st]
	switch k {
	case BTownCenter:
		b.base(0.48)
		if age >= 1 {
			b.hall2(-s*0.08, -s*0.04, s*0.5, s*0.56, s*0.2, s*0.16, 1, 1)
		} else {
			b.hall(-s*0.08, -s*0.04, s*0.5, s*0.56, s*0.24, 1, 1)
		}
		b.hall(s*0.24, s*0.26, s*0.3, s*0.3, s*0.17, 0, 1)
		top := b.tower(-s*0.3, s*0.33, 0.05, s*0.085, s*(0.42+0.06*float64(age)), true)
		_ = top
		m.SetMat(MatCut)
		for i := 0; i < 3; i++ {
			m.Box(s*0.17, -s*0.14, 0.05, s*(0.25-0.025*float64(i)), s*0.06, 0.05+0.035*float64(3-i), b.stone, b.stone.Scale(1.1))
		}
		b.banner(s*0.3, -s*0.2, 0.05, s*0.3)
		if age >= 2 {
			b.banner(s*0.3, s*0.02, 0.05, s*0.3)
			b.statue(s*0.36, -s*0.36, 0.05, s*0.2, race, "sword", stat)
		}
		if age >= 3 {
			b.tower(-s*0.36, -s*0.36, 0.05, s*0.06, s*0.3, true)
		}
	case BHouse:
		b.base(0.47)
		if age >= 2 {
			b.hall2(-s*0.08, -s*0.02, s*0.52, s*0.6, s*0.2, s*0.16, 1, 1)
		} else {
			b.hall(-s*0.08, -s*0.02, s*0.52, s*0.6, s*0.26, 1, 1)
		}
		b.hall(s*0.25, s*0.2, s*0.26, s*0.3, s*0.15, 0, 1)
		if st != fwoSElf {
			b.chimney(-s*0.24, s*0.1, 0.05+s*0.26, s*0.3, s*0.035)
		}
		b.barrel(s*0.3, -s*0.2, 0.05)
		if st == fwoSCat {
			m.GlowDot(hexc(0xff6030), v3(s*0.19, -s*0.22, s*0.2), 0.035)
		}
	case BMill:
		b.base(0.47)
		b.hall(-s*0.12, -s*0.06, s*0.46, s*0.5, s*0.25, 1, 2)
		if st == fwoSEmp || st == fwoSElf {
			top := b.tower(s*0.22, s*0.18, 0.05, s*0.12, s*0.5, true)
			_ = top
			hub := v3(s*0.36, s*0.18, s*0.56)
			m.SetMat(MatPlank)
			m.Tube(v3(s*0.22, s*0.18, s*0.56), hub, 0.02, 5, b.wood)
			for i := 0; i < 4; i++ {
				a := float64(i)*math.Pi/2 + 0.4
				d := v3(0, math.Cos(a), math.Sin(a))
				sd := v3(0, -math.Sin(a), math.Cos(a))
				m.Tube(hub, hub.Add(d.Mul(s*0.36)), 0.012, 4, b.wood)
				m.SetMat(MatCloth)
				m.Face(hexc(0xe0d8c0), hub.Add(d.Mul(s*0.08)), hub.Add(d.Mul(s*0.35)), hub.Add(d.Mul(s*0.35)).Add(sd.Mul(s*0.07)), hub.Add(d.Mul(s*0.08)).Add(sd.Mul(s*0.07)))
				m.SetMat(MatPlank)
			}
		} else {
			ctr := v3(s*0.3, s*0.12, s*0.2)
			m.SetMat(ternMat(st == fwoSDwf, MatCut, MatPlank))
			m.LatheAxis(ctr.Add(v3(-0.04, 0, 0)), v3(1, 0, 0), 0.08, [][2]float64{{0, s * 0.17}, {1, s * 0.17}}, 10, ternRGB(st == fwoSDwf, b.stone, b.wood), true)
			m.LatheAxis(ctr.Add(v3(-0.06, 0, 0)), v3(1, 0, 0), 0.12, [][2]float64{{0, s * 0.03}, {1, s * 0.03}}, 6, b.trim, true)
			for i := 0; i < 8; i++ {
				a := float64(i) / 8 * 2 * math.Pi
				m.Tube(ctr.Add(v3(0.042, 0, 0)), ctr.Add(v3(0.042, math.Cos(a)*s*0.17, math.Sin(a)*s*0.17)), 0.01, 4, b.wood.Scale(0.8))
			}
		}
		for i := 0; i < 3; i++ {
			m.SetMat(MatCloth)
			m.Lathe(s*(0.1+0.1*float64(i)), -s*0.32, 0.05, 0.11, [][2]float64{{0, 0.05}, {0.6, 0.055}, {1, 0.02}}, 6, hexc(0xc8b88a), true)
		}
	case BLumber:
		b.base(0.47)
		b.hall(-s*0.2, 0, s*0.34, s*0.6, s*0.22, 1, 1)
		m.SetMat(MatLog)
		for j := 0; j < 3; j++ {
			for i := 0; i < 4-j; i++ {
				y := s*(-0.3+0.085*float64(i)) + s*0.042*float64(j)
				m.LatheAxis(v3(s*0.05, y, 0.05+s*0.04+s*0.07*float64(j)), v3(1, 0, 0), s*0.36, [][2]float64{{0, s * 0.04}, {1, s * 0.037}}, 7, hexc(0x7a5a3a), true)
			}
		}
		m.SetMat(MatPlank)
		for _, x := range []float64{0.1, 0.34} {
			m.Box(s*x-0.02, s*0.16, 0.05, s*x+0.02, s*0.34, s*0.12, b.wood, b.wood)
		}
		m.LatheAxis(v3(s*0.05, s*0.25, s*0.15), v3(1, 0, 0), s*0.36, [][2]float64{{0, s * 0.035}, {1, s * 0.035}}, 7, hexc(0x9a7a4a), true)
		m.SetMat(MatMetal)
		m.Face(hexc(0xb0b4b8), v3(s*0.2, s*0.25, s*0.12), v3(s*0.26, s*0.25, s*0.12), v3(s*0.26, s*0.25, s*0.34), v3(s*0.2, s*0.25, s*0.3))
	case BMining:
		b.base(0.47)
		b.hall(-s*0.2, s*0.14, s*0.36, s*0.4, s*0.2, 0, 1)
		m.SetMat(MatRock)
		m.Lathe(-s*0.12, -s*0.2, 0.05, s*0.42, [][2]float64{{0, s * 0.3}, {0.3, s * 0.27}, {0.45, s * 0.19}, {0.8, s * 0.14}, {1, s * 0.03}}, 5, hexc(0x6e706c), true)
		P, _ := b.plane(0, -s*0.4, -s*0.36, s*0.13, -s*0.04)
		m.SetMat(MatPlank)
		b.quad(P, s*0.06, 0.05, s*0.26, s*0.24, 0.01, hexc(0x141416))
		b.quad(P, s*0.04, 0.05, s*0.07, s*0.25, 0.02, b.wood)
		b.quad(P, s*0.25, 0.05, s*0.28, s*0.25, 0.02, b.wood)
		b.quad(P, s*0.03, s*0.23, s*0.29, s*0.27, 0.02, b.wood)
		m.SetMat(MatMetal)
		m.BevelBox(WorldFrame().At(s*0.3, -s*0.2, 0.05+s*0.07), s*0.07, s*0.05, s*0.04, 0.01, hexc(0x5a5a60), hexc(0x4a4a50))
		col := []RGB{hexc(0x3a3a40), hexc(0x4f9a80), hexc(0x9ad8f0), hexc(0xd8b04a)}[st]
		m.SetMat(MatRock)
		m.Lathe(s*0.3, -s*0.2, 0.05+s*0.1, s*0.05, [][2]float64{{0, s * 0.05}, {1, s * 0.015}}, 5, col, true)
		for _, y := range []float64{-0.26, -0.14} {
			m.Tube(v3(s*0.14, s*y, 0.06), v3(s*0.46, s*y, 0.06), 0.008, 4, hexc(0x4a4a50))
		}
	case BFarm:
		m.SetMat(MatGround)
		m.Box(-s*0.46, -s*0.46, 0, s*0.46, s*0.46, 0.035, hexc(0x6a5034), hexc(0x7a5c3c))
		crop, tip := hexc(0x9aa84a), hexc(0xd8c060)
		if st == fwoSCat {
			m.SetMat(MatFlat)
			m.Face(hexc(0x5a8a9a), v3(-s*0.42, -s*0.42, 0.037), v3(s*0.42, -s*0.42, 0.037), v3(s*0.42, s*0.42, 0.037), v3(-s*0.42, s*0.42, 0.037))
			crop, tip = hexc(0x6aa84a), hexc(0x9ac85a)
		}
		m.SetMat(MatLeaf)
		for i := 0; i < 8; i++ {
			x := s * (-0.38 + 0.108*float64(i))
			h := 0.13 + 0.03*float64(i%2)
			m.Face(crop, v3(x, -s*0.42, 0.036), v3(x, s*0.42, 0.036), v3(x+0.01, s*0.42, 0.036+h), v3(x+0.01, -s*0.42, 0.036+h))
			m.Face(tip, v3(x+0.01, -s*0.42, 0.036+h), v3(x+0.01, s*0.42, 0.036+h), v3(x+0.05, s*0.42, 0.036+h*0.8), v3(x+0.05, -s*0.42, 0.036+h*0.8))
		}
		pw3Farm(m, pw3StyFor(b.c.F.Key, b.c.PC, b.glowC), s, age, true, true, 0.035)
	case BNursery, BStable:
		b.base(0.47)
		top := b.hall(-s*0.2, 0, s*0.36, s*0.7, s*0.22, 1, 0)
		_ = top
		P, L := b.plane(0, -s*0.38, -s*0.35, -s*0.02, s*0.35)
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			d := L * (0.18 + 0.32*float64(i))
			b.quad(P, d-s*0.07, 0.07, d+s*0.07, s*0.19, 0.012, hexc(0x1e1a16))
			m.SetMat(MatPlank)
			b.quad(P, d-s*0.07, 0.07, d+s*0.07, s*0.1, 0.018, b.wood.Scale(1.2))
			m.SetMat(MatFlat)
		}
		b.fence(s*0.02, -s*0.42, s*0.44, -s*0.42, 0.16)
		b.fence(s*0.44, -s*0.42, s*0.44, s*0.42, 0.16)
		b.fence(s*0.02, s*0.42, s*0.44, s*0.42, 0.16)
		m.SetMat(MatPlank)
		m.Box(s*0.1, -s*0.3, 0.05, s*0.3, -s*0.22, 0.12, b.wood, hexc(0x5a8a9a))
		m.SetMat(MatThatch)
		m.Lathe(s*0.26, s*0.22, 0.05, s*0.14, [][2]float64{{0, s * 0.1}, {0.5, s * 0.09}, {1, s * 0.02}}, 7, hexc(0xc8b060), true)
		if k == BStable {
			b.banner(s*0.4, 0, 0.05, s*0.34)
		} else {
			m.Lathe(s*0.14, s*0.05, 0.05, s*0.1, [][2]float64{{0, s * 0.08}, {0.5, s * 0.07}, {1, s * 0.02}}, 7, hexc(0xc8b060), true)
		}
	case BDock:
		m.SetMat(MatPlank)
		for i := 0; i < 7; i++ {
			x := s * (-0.42 + 0.14*float64(i))
			m.Box(x-s*0.065, -s*0.45, 0.03, x+s*0.065, s*0.45, 0.075, hexc(0x6a5034), hexc(0x8a6a48))
		}
		for _, x := range []float64{-0.44, 0, 0.44} {
			for _, y := range []float64{-0.44, 0.44} {
				m.Cylinder(s*x, s*y, 0, 0.2, 0.03, 6, b.wood)
			}
		}
		b.hall(-s*0.2, -s*0.08, s*0.36, s*0.5, s*0.2, 1, 1)
		m.Tube(v3(s*0.3, s*0.3, 0.07), v3(s*0.3, s*0.3, s*0.5), 0.022, 5, b.wood)
		m.Tube(v3(s*0.3, s*0.3, s*0.48), v3(s*0.3, -s*0.05, s*0.42), 0.016, 5, b.wood)
		m.Tube(v3(s*0.3, -s*0.05, s*0.42), v3(s*0.3, -s*0.05, s*0.16), 0.005, 4, hexc(0x2a2a2a))
		b.crate(s*0.3, -s*0.05, 0.075, s*0.045)
		m.SetMat(MatPlank)
		m.Loft([]float64{-s * 0.16, -s * 0.08, s * 0.1, s * 0.18}, [][][2]float64{{{0, 0.1}, {0.012, 0.16}, {-0.012, 0.16}}, {{0, 0.07}, {s * 0.05, 0.16}, {-s * 0.05, 0.16}}, {{0, 0.07}, {s * 0.05, 0.16}, {-s * 0.05, 0.16}}, {{0, 0.11}, {0.012, 0.17}, {-0.012, 0.17}}}, b.wood.Scale(1.2), true)
		b.barrel(s*0.1, s*0.3, 0.075)
	case BBarracks:
		b.base(0.48)
		if age >= 2 {
			b.hall2(-s*0.2, 0, s*0.36, s*0.74, s*0.2, s*0.15, 1, 1)
		} else {
			b.hall(-s*0.2, 0, s*0.36, s*0.74, s*0.26, 1, 1)
		}
		b.fence(s*0.02, -s*0.44, s*0.45, -s*0.44, 0.16)
		b.fence(s*0.45, -s*0.44, s*0.45, s*0.1, 0.16)
		for i := 0; i < 3; i++ {
			y := s * (-0.36 + 0.07*float64(i))
			m.SetMat(MatPlank)
			m.Tube(v3(s*0.3, y, 0.05), v3(s*0.33, y, s*0.3), 0.008, 4, b.wood)
			xpcSpike(m, v3(s*0.33, y, s*0.3), v3(s*0.335, y, s*0.36), 0.012, hexc(0xb0b4b8))
		}
		m.Tube(v3(s*0.31, -s*0.4, s*0.16), v3(s*0.31, -s*0.18, s*0.16), 0.01, 4, b.wood)
		m.Tube(v3(s*0.2, s*0.3, 0.05), v3(s*0.2, s*0.3, s*0.2), 0.016, 5, b.wood)
		m.SetMat(MatThatch)
		m.Lathe(s*0.2, s*0.3, s*0.1, s*0.1, [][2]float64{{0, s * 0.03}, {0.5, s * 0.045}, {1, s * 0.03}}, 6, hexc(0xb8a060), true)
		m.Sphere(s*0.2, s*0.3, s*0.23, s*0.03, 6, hexc(0xb8a060))
		b.banner(s*0.42, s*0.4, 0.05, s*0.36)
		if age >= 1 {
			b.banner(s*0.1, -s*0.44, 0.05, s*0.3)
		}
		if age >= 3 {
			b.tower(-s*0.38, -s*0.38, 0.05, s*0.07, s*0.36, true)
		}
	case BArchery:
		b.base(0.48)
		b.hall(-s*0.24, 0, s*0.3, s*0.7, s*0.24, 1, 1)
		for i := 0; i < 3; i++ {
			y := s * (-0.3 + 0.3*float64(i))
			m.SetMat(MatPlank)
			m.Tube(v3(s*0.36, y-0.06, 0.05), v3(s*0.34, y, s*0.2), 0.008, 4, b.wood)
			m.Tube(v3(s*0.36, y+0.06, 0.05), v3(s*0.34, y, s*0.2), 0.008, 4, b.wood)
			m.SetMat(MatThatch)
			m.LatheAxis(v3(s*0.33, y, s*0.2), v3(-1, 0, 0.25).Norm(), 0.03, [][2]float64{{0, s * 0.075}, {1, s * 0.075}}, 10, hexc(0xd8c890), true)
			m.SetMat(MatFlat)
			m.LatheAxis(v3(s*0.33, y, s*0.2), v3(-1, 0, 0.25).Norm(), 0.033, [][2]float64{{0, s * 0.048}, {1, s * 0.048}}, 10, b.c.PC, true)
			m.LatheAxis(v3(s*0.33, y, s*0.2), v3(-1, 0, 0.25).Norm(), 0.036, [][2]float64{{0, s * 0.02}, {1, s * 0.02}}, 8, hexc(0xe8e0c0), true)
		}
		b.barrel(-s*0.02, -s*0.36, 0.05)
		for i := 0; i < 4; i++ {
			m.Tube(v3(-s*0.02+0.015*float64(i-2), -s*0.36, 0.15), v3(-s*0.02+0.03*float64(i-2), -s*0.36+0.01, 0.3), 0.004, 3, hexc(0xd8c890))
		}
		b.fence(s*0.0, s*0.45, s*0.45, s*0.45, 0.14)
		b.banner(s*0.02, s*0.4, 0.05, s*0.32)
	case BSiege, BBlacksmith:
		b.base(0.48)
		b.hall(-s*0.16, -s*0.04, s*0.46, s*0.6, s*0.26, 1, 1)
		b.chimney(-s*0.3, s*0.16, 0.05+s*0.2, s*0.42, s*0.045)
		m.SetMat(MatCut)
		m.Box(s*0.12, s*0.2, 0.05, s*0.34, s*0.4, s*0.16, b.stone.Scale(0.8), b.stone.Scale(0.7))
		m.SetMat(MatFlat)
		m.Glow(hexc(0xff8a30), v3(s*0.342, s*0.24, 0.07), v3(s*0.342, s*0.36, 0.07), v3(s*0.342, s*0.36, s*0.12), v3(s*0.342, s*0.24, s*0.12))
		m.GlowDot(hexc(0xffb050), v3(s*0.23, s*0.3, s*0.17), s*0.04)
		m.SetMat(MatMetal)
		m.Extrude(Frame{v3(s*0.36, -s*0.02, 0.05), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.05, 0}, {0.05, 0}, {0.03, 0.035}, {0.03, 0.07}, {0.09, 0.09}, {0.09, 0.115}, {-0.07, 0.115}, {-0.07, 0.09}, {-0.03, 0.07}, {-0.03, 0.035}}, -0.03, 0.03, 0.008, hexc(0x4a4c52), hexc(0x5a5c62))
		if k == BSiege {
			wx := s * 0.3
			for _, y := range []float64{-0.3, -0.16} {
				m.Wheel(WorldFrame(), v3(wx, s*y, 0.05+s*0.06), s*0.06, 0.03, 10, b.wood, hexc(0x4a4a50))
			}
			m.SetMat(MatMetal)
			m.LatheAxis(v3(wx-s*0.12, -s*0.23, 0.05+s*0.09), v3(1, 0, 0.18).Norm(), s*0.34, [][2]float64{{0, s * 0.03}, {0.1, s * 0.04}, {0.9, s * 0.03}, {0.94, s * 0.038}, {1, s * 0.036}}, 8, ternRGB(st == fwoSDwf || st == fwoSCat, hexc(0xa88a4a), hexc(0x3a3c42)), true)
			m.Tube(v3(-s*0.44, -s*0.4, 0.05), v3(-s*0.44, -s*0.4, s*0.5), 0.02, 5, b.wood)
			m.Tube(v3(-s*0.44, -s*0.4, s*0.5), v3(-s*0.1, -s*0.4, s*0.44), 0.016, 5, b.wood)
		} else {
			b.barrel(s*0.36, -s*0.3, 0.05)
			m.SetMat(MatMetal)
			for i := 0; i < 3; i++ {
				y := s * (-0.2 + 0.05*float64(i))
				m.Face(hexc(0xc0c4c8), v3(s*0.08, y, 0.06), v3(s*0.08, y+0.02, 0.06), v3(s*0.075, y+0.01, 0.3))
			}
		}
	case BAirbase:
		b.base(0.48)
		b.hall(-s*0.28, -s*0.12, s*0.26, s*0.5, s*0.2, 1, 1)
		switch st {
		case fwoSEmp, fwoSElf:
			h := s * 0.62
			b.tower(s*0.08, s*0.1, 0.05, s*0.14, h, false)
			m.SetMat(MatThatch)
			m.Lathe(s*0.08, s*0.1, 0.05+h+0.06, s*0.08, [][2]float64{{0, s * 0.12}, {0.6, s * 0.17}, {1, s * 0.15}}, 9, hexc(0x8a7a4a), false)
			m.SetMat(MatPlank)
			for i := 0; i < 4; i++ {
				a := float64(i)*math.Pi/2 + 0.6
				m.Tube(v3(s*0.08, s*0.1, 0.05+h*0.78), v3(s*0.08+math.Cos(a)*s*0.3, s*0.1+math.Sin(a)*s*0.3, 0.05+h*0.86), 0.014, 4, b.wood)
			}
			b.banner(s*0.38, -s*0.36, 0.05, s*0.36)
		case fwoSCat:
			for _, y := range []float64{-0.14, 0.3} {
				m.SetMat(MatPaint)
				m.Tube(v3(s*0.14, s*y, 0.05), v3(s*0.14, s*y, s*0.7), 0.03, 6, b.wood)
			}
			m.Box(s*0.14-0.03, -s*0.2, s*0.66, s*0.14+0.03, s*0.36, s*0.7, b.wood, b.trim)
			m.SetMat(MatCloth)
			m.Lathe(s*0.14, s*0.08, s*0.36, s*0.24, [][2]float64{{0, s * 0.04}, {0.25, s * 0.11}, {0.75, s * 0.11}, {1, s * 0.04}}, 8, hexc(0xe0a050), true)
			m.Tube(v3(s*0.14, s*0.08, s*0.6), v3(s*0.14, s*0.08, s*0.67), 0.006, 4, hexc(0x2a2a2a))
			m.GlowDot(hexc(0xffd070), v3(s*0.14, s*0.08, s*0.48), s*0.05)
			m.SetMat(MatPlank)
			m.Box(s*0.02, -s*0.02, 0.05, s*0.3, s*0.2, 0.09, b.wood.Scale(0.7), b.wood)
		case fwoSDwf:
			for _, y := range []float64{-0.16, 0.32} {
				for _, x := range []float64{0.0, 0.3} {
					m.SetMat(MatMetal)
					m.Tube(v3(s*x, s*y, 0.05), v3(s*0.15, s*y, s*0.62), 0.022, 5, hexc(0x5a5c62))
				}
			}
			m.Box(s*0.15-0.03, -s*0.2, s*0.6, s*0.15+0.03, s*0.36, s*0.65, hexc(0x5a5c62), b.trim)
			m.LatheAxis(v3(s*0.15, -s*0.05, s*0.42), v3(0, 1, 0), s*0.26, [][2]float64{{0, s * 0.03}, {0.2, s * 0.09}, {0.8, s * 0.09}, {1, s * 0.03}}, 8, b.roof, true)
			m.Torus(v3(s*0.15, s*0.08, s*0.42), v3(0, 1, 0), s*0.092, 0.012, 10, 4, b.trim)
			m.GlowDot(b.c.Glow, v3(s*0.15, s*0.22, s*0.42), s*0.03)
			m.BevelBox(WorldFrame().At(s*0.15, s*0.08, 0.05+s*0.03), s*0.14, s*0.2, s*0.03, 0.01, hexc(0x5a5c62), hexc(0x6a6c72))
		}
	case BUniversity, BTech:
		b.base(0.48)
		b.hall2(-s*0.08, -s*0.06, s*0.5, s*0.5, s*0.2, s*0.15, 1, 1)
		h := s * 0.5
		if k == BTech {
			h = s * 0.66
		}
		top := b.tower(s*0.26, s*0.28, 0.05, s*0.1, h, k == BUniversity)
		if k == BTech {
			b.crystal(s*0.26, s*0.28, top-0.04, s*0.22, s*0.07, b.c.Glow)
			m.SetMat(MatMetal)
			m.Torus(v3(s*0.26, s*0.28, top+s*0.06), v3(1, 0.4, 0), s*0.11, 0.008, 10, 4, b.trim)
			m.Torus(v3(s*0.26, s*0.28, top+s*0.06), v3(0, 1, 0.6), s*0.09, 0.008, 10, 4, b.trim)
		} else {
			m.SetMat(MatMetal)
			m.LatheAxis(v3(-s*0.08, -s*0.06, s*0.52), v3(1, -0.3, 0.8).Norm(), s*0.2, [][2]float64{{0, 0.03}, {0.9, 0.04}, {1, 0.045}}, 6, b.trim, true)
		}
		b.banner(s*0.36, -s*0.34, 0.05, s*0.3)
	case BMarket:
		b.base(0.48)
		b.hall(-s*0.26, 0, s*0.3, s*0.72, s*0.22, 1, 1)
		for i := 0; i < 3; i++ {
			y := s * (-0.3 + 0.3*float64(i))
			m.SetMat(MatPlank)
			m.Box(s*0.04, y-s*0.09, 0.05, s*0.3, y+s*0.09, s*0.07, b.wood.Scale(1.3), b.wood.Scale(1.5))
			for _, yy := range []float64{-1, 1} {
				m.Tube(v3(s*0.3, y+yy*s*0.09, 0.05), v3(s*0.3, y+yy*s*0.09, s*0.2), 0.008, 4, b.wood)
			}
			m.SetMat(MatCloth)
			col := []RGB{b.c.PC, hexc(0xe0d8c0), b.c.PC.Mix(hexc(0xffffff), 0.4)}[i]
			m.Face(col, v3(s*0.02, y-s*0.11, s*0.27), v3(s*0.02, y+s*0.11, s*0.27), v3(s*0.33, y+s*0.11, s*0.19), v3(s*0.33, y-s*0.11, s*0.19))
			m.Face(col.Scale(0.8), v3(s*0.33, y-s*0.11, s*0.19), v3(s*0.33, y+s*0.11, s*0.19), v3(s*0.33, y+s*0.11, s*0.16), v3(s*0.33, y-s*0.11, s*0.16))
			for j := 0; j < 3; j++ {
				m.SetMat(MatPaint)
				m.Sphere(s*0.12+s*0.06*float64(j), y, s*0.085, s*0.02, 5, []RGB{hexc(0xc85a30), hexc(0x7aa84a), hexc(0xd8c060)}[(i+j)%3])
			}
		}
		b.crate(s*0.4, -s*0.4, 0.05, s*0.035)
		b.barrel(s*0.4, s*0.42, 0.05)
		b.banner(s*0.42, 0, 0.05, s*0.3)
	case BMonastery:
		b.base(0.48)
		switch st {
		case fwoSEmp:
			top := b.hall(-s*0.06, 0, s*0.4, s*0.7, s*0.36, 1, 2)
			t2 := b.tower(-s*0.06, -s*0.38, 0.05, s*0.1, s*0.62, true)
			_ = top
			m.SetMat(MatMetal)
			c := v3(-s*0.06, s*0.36, s*0.5)
			m.Stud(c, v3(0, 1, 0), s*0.045, 0.02, b.trim)
			for _, sg := range []float64{-1, 1} {
				m.Face(b.trim, c.Add(v3(sg*0.01, 0.01, -0.02)), c.Add(v3(sg*0.03, 0.01, 0)), c.Add(v3(sg*s*0.06, 0.01, -s*0.14)))
			}
			_ = t2
		case fwoSCat:
			b.hall(-s*0.02, -s*0.02, s*0.6, s*0.6, s*0.16, 0, 1)
			b.tower(-s*0.02, -s*0.02, 0.05+s*0.16, s*0.16, s*0.5, true)
		case fwoSElf:
			m.SetMat(MatMarble)
			m.Cylinder(0, 0, 0.05, 0.06, s*0.36, 12, b.stone)
			for i := 0; i < 8; i++ {
				a := float64(i) / 8 * 2 * math.Pi
				m.Cylinder(math.Cos(a)*s*0.3, math.Sin(a)*s*0.3, 0.11, s*0.34, s*0.028, 6, b.wall)
			}
			m.Cylinder(0, 0, 0.11+s*0.34, 0.05, s*0.35, 12, b.wall)
			m.SetMat(MatSlate)
			m.Lathe(0, 0, 0.16+s*0.34, s*0.34, [][2]float64{{0, s * 0.33}, {0.4, s * 0.26}, {0.75, s * 0.12}, {1, 0.01}}, 10, b.roof, true)
			xpcSpike(m, v3(0, 0, 0.14+s*0.68), v3(0, 0, 0.3+s*0.68), 0.016, b.trim)
			b.crystal(0, 0, 0.11, s*0.26, s*0.07, b.c.Glow)
		case fwoSDwf:
			b.hall(-s*0.1, 0, s*0.5, s*0.6, s*0.32, 0, 1)
			b.statue(s*0.32, -s*0.3, 0.05, s*0.3, fwoDwarf, "hammer", stat)
			b.statue(s*0.32, s*0.3, 0.05, s*0.3, fwoDwarf, "axe", stat)
			m.GlowDot(b.glowC, v3(s*0.3, 0, s*0.1), s*0.04)
		}
		b.banner(s*0.4, s*0.4, 0.05, s*0.3)
	case BCastle:
		b.base(0.49)
		b.block(-s*0.36, -s*0.36, s*0.36, s*0.36, 0.05, s*0.22, 1)
		m.SetMat(MatStone)
		if st == fwoSEmp || st == fwoSDwf {
			m.Crenel(-s*0.36, -s*0.36, s*0.36, s*0.36, 0.05+s*0.22, 0.07, b.stone)
		}
		b.blockUp(-s*0.2, -s*0.2, s*0.2, s*0.2, 0.05+s*0.22, s*(0.16+0.04*float64(age)))
		b.roofOn(-s*0.2, -s*0.2, s*0.2, s*0.2, 0.05+s*(0.38+0.04*float64(age)), 1, 0.9)
		for _, x := range []float64{-1, 1} {
			for _, y := range []float64{-1, 1} {
				b.tower(x*s*0.37, y*s*0.37, 0.05, s*0.085, s*(0.36+0.03*float64(age)), x+y >= 0 || age >= 2)
			}
		}
		b.banner(s*0.47, -s*0.12, 0.05+s*0.1, s*0.3)
		b.banner(s*0.47, s*0.12, 0.05+s*0.1, s*0.3)
	case BSpecA:
		b.base(0.48)
		b.hall2(-s*0.14, -s*0.1, s*0.48, s*0.5, s*0.2, s*0.14, 1, 1)
		b.hall(s*0.2, s*0.26, s*0.36, s*0.28, s*0.18, 0, 1)
		b.tower(-s*0.36, s*0.34, 0.05, s*0.08, s*0.44, true)
		switch st {
		case fwoSEmp:
			b.statue(s*0.32, -s*0.28, 0.05, s*0.34, fwoStorm, "hammer", hexc(0xd2b05a))
		case fwoSCat:
			for _, y := range []float64{-0.36, -0.12} {
				fwoLionStatue(m, v3(s*0.3, s*y, 0.05), s*0.16, hexc(0x4f9a80))
			}
		case fwoSElf:
			for i := 0; i < 3; i++ {
				b.tower(s*0.34, s*(-0.4+0.14*float64(i)), 0.05, s*0.03, s*0.3, true)
			}
		case fwoSDwf:
			b.statue(s*0.32, -s*0.28, 0.05, s*0.3, fwoDwarf, "greathammer", stat)
		}
		b.banner(s*0.44, -s*0.02, 0.05, s*0.32)
	case BSpecB:
		b.base(0.48)
		switch st {
		case fwoSEmp:
			m.SetMat(MatMetal)
			gold := hexc(0xd2b05a)
			for _, y := range []float64{-1, 1} {
				m.BevelBox(WorldFrame().At(0, y*s*0.2, 0.05+s*0.28), s*0.06, s*0.05, s*0.28, 0.02, gold, gold.Scale(1.1))
			}
			m.BevelBox(WorldFrame().At(0, 0, 0.05+s*0.6), s*0.07, s*0.3, s*0.05, 0.02, gold, gold.Scale(1.1))
			xpcSpike(m, v3(0, 0, 0.05+s*0.64), v3(0, 0, 0.05+s*0.86), s*0.04, gold)
			m.SetMat(MatFlat)
			m.Glow(b.c.Glow, v3(0, -s*0.15, 0.08), v3(0, s*0.15, 0.08), v3(0, s*0.15, 0.05+s*0.55), v3(0, -s*0.15, 0.05+s*0.55))
			for i := 0; i < 6; i++ {
				a := float64(i)/6*2*math.Pi + 0.5
				b.tower(math.Cos(a)*s*0.38, math.Sin(a)*s*0.38, 0.05, s*0.04, s*0.26, true)
			}
			b.statue(s*0.24, -s*0.24, 0.05, s*0.3, fwoStorm, "hammer", gold)
		case fwoSCat:
			b.hall(-s*0.14, 0, s*0.44, s*0.76, s*0.26, 1, 1)
			b.statue(s*0.28, -s*0.26, 0.05, s*0.44, fwoHuman, "halberd", hexc(0x6e7268))
			b.statue(s*0.28, s*0.26, 0.05, s*0.44, fwoHuman, "halberd", hexc(0x6e7268))
		case fwoSElf:
			m.SetMat(MatBark)
			m.Lathe(0, 0, 0.05, s*0.5, [][2]float64{{0, s * 0.14}, {0.2, s * 0.08}, {0.7, s * 0.06}, {1, s * 0.03}}, 7, hexc(0x6a5a3c), true)
			m.SetMat(MatLeaf)
			for i := 0; i < 5; i++ {
				a := float64(i) / 5 * 2 * math.Pi
				m.Lathe(math.Cos(a)*s*0.16, math.Sin(a)*s*0.16, s*(0.42+0.03*float64(i%2)), s*0.26, [][2]float64{{0, s * 0.1}, {0.4, s * 0.17}, {1, s * 0.02}}, 6, hexc(0x4e8a48).Scale(0.9+0.06*float64(i%3)), true)
			}
			m.Lathe(0, 0, s*0.6, s*0.3, [][2]float64{{0, s * 0.12}, {0.4, s * 0.18}, {1, s * 0.02}}, 6, hexc(0x5a9a50), true)
			for i := 0; i < 5; i++ {
				a := float64(i)/5*2*math.Pi + 0.3
				b.tower(math.Cos(a)*s*0.38, math.Sin(a)*s*0.38, 0.05, s*0.045, s*0.3, true)
			}
			m.GlowDot(b.c.Glow, v3(s*0.14, s*0.14, s*0.2), s*0.04)
		case fwoSDwf:
			b.hall(-s*0.2, 0, s*0.4, s*0.7, s*0.3, 1, 1)
			b.chimney(-s*0.2, -s*0.2, 0.05+s*0.3, s*0.4, s*0.07)
			m.SetMat(MatCut)
			m.Lathe(s*0.26, 0, 0.05, 0.08, [][2]float64{{0, s * 0.2}, {1, s * 0.18}}, 8, b.stone.Scale(0.7), false)
			m.SetMat(MatFlat)
			var pts []V3
			for i := 0; i < 8; i++ {
				a := float64(i) / 8 * 2 * math.Pi
				pts = append(pts, v3(s*0.26+math.Cos(a)*s*0.17, math.Sin(a)*s*0.17, 0.11))
			}
			m.Glow(hexc(0xff7a20), pts...)
			m.GlowDot(hexc(0xffc050), v3(s*0.26, 0, 0.14), s*0.07)
		}
		b.banner(s*0.44, s*0.44, 0.05, s*0.3)
	case BWonder:
		fwoWonder(b)
	case BTower, BDefInf, BDefVeh, BDefAir:
		r := s * 0.3
		if s >= 2 {
			r = s * 0.24
			b.base(0.44)
		}
		h := math.Max(0.75, s*0.5) + 0.06*float64(age)
		top := b.tower(0, 0, 0, r, h, k == BTower)
		switch k {
		case BDefInf:
			m.SetMat(MatPlank)
			m.Tube(v3(-r*0.3, 0, top), v3(r*1.3, 0, top+0.03), 0.02, 5, b.wood)
			for _, d := range []float64{-1, 1} {
				m.Tube(v3(r*1.1, 0, top+0.03), v3(r*0.7, d*r*1.2, top+0.03), 0.012, 4, b.wood)
				m.Tube(v3(r*0.7, d*r*1.2, top+0.03), v3(r*0.1, 0, top+0.02), 0.004, 3, hexc(0xe0d8c0))
			}
		case BDefVeh:
			m.SetMat(MatMetal)
			col := ternRGB(st == fwoSEmp, hexc(0x3a3c42), hexc(0xa88a4a))
			m.LatheAxis(v3(-r*0.5, 0, top+0.05), v3(1, 0, 0.12).Norm(), r*2.4, [][2]float64{{0, r * 0.22}, {0.1, r * 0.3}, {0.85, r * 0.2}, {0.9, r * 0.27}, {1, r * 0.25}}, 8, col, true)
			m.BevelBox(WorldFrame().At(0, 0, top-0.01), r*0.5, r*0.4, 0.04, 0.01, b.wood, b.wood.Scale(1.2))
		case BDefAir:
			b.crystal(0, 0, top-0.03, r*1.8, r*0.5, b.c.Glow)
			m.SetMat(MatMetal)
			m.Torus(v3(0, 0, top+r*0.8), v3(0.3, 0, 1), r*0.75, 0.012, 10, 4, b.trim)
		}
		if k == BTower && age >= 1 {
			m.Flag(0, 0, top-0.14, 0.3, b.c.PC)
		}
	case BPowerGen, BShieldGen:
		b.base(0.44)
		m.SetMat(MatCut)
		m.Lathe(0, 0, 0.05, 0.1, [][2]float64{{0, s * 0.34}, {1, s * 0.3}}, 8, b.stone, true)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			x, y := math.Cos(a)*s*0.28, math.Sin(a)*s*0.28
			m.SetMat(MatCut)
			m.HDLimb(v3(x, y, 0.1), v3(x*0.72, y*0.72, s*0.55), v3(-x, -y, 0), s*0.1, s*0.1, s*0.08, s*0.08, s*0.04, s*0.04, 0.02, b.wall)
			m.GlowDot(b.c.Glow, v3(x*0.7, y*0.7, s*0.57), s*0.03)
		}
		if k == BShieldGen {
			m.SetMat(MatGlass)
			m.Lathe(0, 0, 0.15, s*0.26, [][2]float64{{0, s * 0.2}, {0.5, s * 0.17}, {0.85, s * 0.09}, {1, 0.01}}, 8, b.c.Glow.Scale(0.8), true)
			m.SetMat(MatMetal)
			m.Torus(v3(0, 0, 0.17), v3(0, 0, 1), s*0.205, 0.014, 10, 4, b.trim)
		} else {
			b.crystal(0, 0, 0.15, s*0.6, s*0.11, b.c.Glow)
			m.SetMat(MatMetal)
			m.Torus(v3(0, 0, s*0.42), v3(0.2, 0.1, 1), s*0.17, 0.012, 10, 4, b.trim)
		}
	default:
		return false
	}
	return true
}

func fwoLionStatue(m *Mesh, p V3, h float64, col RGB) {
	m.SetMat(MatCut)
	m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+h*0.12), h*0.34, h*0.26, h*0.12, 0.012, hexc(0xb4ac9c), hexc(0xc4bcac))
	z := p.Z + h*0.24
	m.SetMat(MatCeramic)
	m.HDLimb(v3(p.X-h*0.16, p.Y, z+h*0.14), v3(p.X+h*0.1, p.Y, z+h*0.5), v3(0, 0, 1), h*0.34, h*0.3, h*0.36, h*0.32, h*0.28, h*0.26, 0.02, col)
	m.LatheAxis(v3(p.X+h*0.06, p.Y, z+h*0.44), v3(0.5, 0, 1).Norm(), h*0.34, [][2]float64{{0, h * 0.2}, {0.45, h * 0.24}, {0.8, h * 0.17}, {1, h * 0.06}}, 7, col.Scale(1.08), true)
	m.BevelBox(WorldFrame().At(p.X+h*0.3, p.Y, z+h*0.6), h*0.09, h*0.1, h*0.07, 0.01, col.Scale(1.12), col)
	for _, d := range []float64{-1, 1} {
		m.HDLimb(v3(p.X+h*0.14, p.Y+d*h*0.13, z+h*0.36), v3(p.X+h*0.22, p.Y+d*h*0.13, z), v3(1, 0, 0), h*0.1, h*0.1, h*0.09, h*0.09, h*0.11, h*0.12, 0.01, col.Scale(0.95))
		xpcSpike(m, v3(p.X+h*0.14, p.Y+d*h*0.12, z+h*0.74), v3(p.X+h*0.08, p.Y+d*h*0.18, z+h*0.86), h*0.05, col)
	}
}

func fwoWonder(b *fwoB) {
	m, s, st := b.m, b.s, b.st
	b.base(0.49)
	switch st {
	case fwoSEmp:
		b.hall2(-s*0.08, 0, s*0.34, s*0.5, s*0.2, s*0.16, 1, 1)
		for _, y := range []float64{-1, 1} {
			b.hall2(s*0.06, y*s*0.33, s*0.5, s*0.16, s*0.13, s*0.09, 0, 1)
			b.tower(s*0.36, y*s*0.42, 0.05, s*0.045, s*0.34, true)
			b.tower(-s*0.38, y*s*0.4, 0.05, s*0.05, s*0.4, true)
		}
		top := b.tower(-s*0.28, 0, 0.05, s*0.075, s*0.6, true)
		_ = top
		m.SetMat(MatMetal)
		m.Lathe(-s*0.08, 0, s*0.52, s*0.14, [][2]float64{{0, s * 0.07}, {0.4, s * 0.085}, {0.8, s * 0.05}, {1, 0.01}}, 8, hexc(0x4a8a7a), true)
		b.statue(s*0.36, 0, 0.05, s*0.22, fwoHuman, "hammer", hexc(0xd2b05a))
		for _, y := range []float64{-0.14, 0.14} {
			b.banner(s*0.2, s*y, 0.05, s*0.2)
		}
	case fwoSCat:
		for i := 0; i < 3; i++ {
			k := 0.44 - 0.05*float64(i)
			m.SetMat(MatCut)
			m.Box(-s*k, -s*k, 0.05+0.07*float64(i), s*k, s*k, 0.12+0.07*float64(i), b.stone, b.stone.Scale(1.08))
		}
		m.SetMat(MatCut)
		for i := 0; i < 6; i++ {
			m.Box(s*(0.3+0.03*float64(i)), -s*0.08, 0.05, s*(0.33+0.03*float64(i)), s*0.08, 0.26-0.035*float64(i), b.stone.Scale(0.95), b.stone.Scale(1.1))
		}
		z := 0.26
		w, d := s*0.5, s*0.44
		for i := 0; i < 3; i++ {
			h := s * (0.11 - 0.012*float64(i))
			b.block(-w/2, -d/2, w/2, d/2, z-0.07, h+0.07, ternI(i == 0, 1, 0))
			z += h
			if i < 2 {
				m.SetMat(MatTile)
				b.pwCatRoof(-w/2, -d/2, w/2, d/2, z, s*0.05, 0.14, b.roof)
				z += s * 0.02
				w, d = w*0.74, d*0.74
			}
		}
		b.roofOn(-w/2, -d/2, w/2, d/2, z, 1, 1.2)
		for _, y := range []float64{-1, 1} {
			b.tower(-s*0.1, y*s*0.37, 0.05, s*0.06, s*0.34, true)
			fwoLionStatue(m, v3(s*0.4, y*s*0.16, 0.05), s*0.1, hexc(0x4f9a80))
		}
		b.banner(s*0.42, -s*0.36, 0.05, s*0.2)
		b.banner(s*0.42, s*0.36, 0.05, s*0.2)
	case fwoSElf:
		m.SetMat(MatMarble)
		m.Cylinder(0, 0, 0.05, 0.08, s*0.4, 12, b.stone)
		b.hall2(0, 0, s*0.4, s*0.4, s*0.16, s*0.12, 1, 1)
		top := b.tower(0, 0, s*0.3, s*0.1, s*0.62, true)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			tx, ty := math.Cos(a)*s*0.34, math.Sin(a)*s*0.34
			th := s * (0.5 + 0.08*float64(i%2))
			b.tower(tx, ty, 0.05, s*0.055, th, true)
			za, zb := 0.05+th*0.8, s*0.3+s*0.62*0.45
			mid := v3(tx*0.5, ty*0.5, math.Max(za, zb)+s*0.06)
			m.SetMat(MatMarble)
			m.TubePath(Spline([]V3{v3(tx*0.86, ty*0.86, za), mid, v3(tx*0.28, ty*0.28, zb)}, 4), s*0.018, s*0.018, 5, b.wall)
			m.SetMat(MatMetal)
			m.TubePath(Spline([]V3{v3(tx*0.86, ty*0.86, za+s*0.03), mid.Add(v3(0, 0, s*0.03)), v3(tx*0.28, ty*0.28, zb+s*0.03)}, 4), s*0.005, s*0.005, 3, b.trim)
		}
		if b.age >= 2 {
			m.SetMat(MatMetal)
			for _, d := range []float64{-1, 1} {
				m.Face(b.trim, v3(0, 0, top+s*0.02), v3(0, d*s*0.12, top+s*0.1), v3(-s*0.03, d*s*0.08, top+s*0.03))
			}
		}
		for i := 0; i < 12; i++ {
			a := float64(i) / 12 * 2 * math.Pi
			if math.Abs(math.Sin(2*a)) > 0.9 {
				continue
			}
			m.SetMat(MatMarble)
			m.Cylinder(math.Cos(a)*s*0.4, math.Sin(a)*s*0.4, 0.13, s*0.14, s*0.014, 6, b.wall)
		}
		m.SetMat(MatFlat)
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			m.Glow(hexc(0xff9a30), v3(math.Cos(a)*s*0.03, math.Sin(a)*s*0.03, top-0.1), v3(math.Cos(a+1.2)*s*0.03, math.Sin(a+1.2)*s*0.03, top-0.1), v3(0, 0, top+s*0.08))
		}
		b.banner(s*0.3, 0, 0.05, s*0.2)
		b.banner(0, s*0.3, 0.05, s*0.2)
	case fwoSDwf:
		for i := 0; i < 3; i++ {
			k := 0.42 - 0.09*float64(i)
			b.block(-s*k, -s*k, s*k*0.9, s*k, 0.05+s*0.15*float64(i), s*0.15, ternI(i == 0, 1, 0))
		}
		b.roofOn(-s*0.24, -s*0.24, s*0.2, s*0.24, 0.05+s*0.45, 0, 1)
		for _, y := range []float64{-1, 1} {
			b.statue(s*0.42, y*s*0.2, 0.05, s*0.3, fwoDwarf, ternS(y < 0, "greathammer", "axe"), hexc(0x8a9094))
			b.tower(-s*0.4, y*s*0.4, 0.05, s*0.06, s*0.42, true)
			b.tower(s*0.34, y*s*0.42, 0.05, s*0.045, s*0.3, true)
		}
		m.SetMat(MatMetal)
		m.BevelBox(WorldFrame().At(s*0.4, 0, 0.05+s*0.24), 0.02, s*0.1, s*0.03, 0.008, b.trim, b.trim)
		b.banner(s*0.46, -s*0.36, 0.05, s*0.2)
	}
}

func fwoWallSeg(b *fwoB, a, dir V3, l, h float64) {
	m := b.m
	mid := a.Add(dir.Mul(l / 2)).Add(v3(0, 0, h/2))
	side := v3(-dir.Y, dir.X, 0)
	m.SetMat(ternMat(b.st == fwoSEmp, MatStone, MatCut))
	th := 0.13
	if b.st == fwoSDwf {
		th = 0.16
	}
	m.OBox(mid, dir, l/2, th, h/2, b.stone, b.stone.Scale(1.08))
	for _, sg := range []float64{-1, 1} {
		P := func(d, z, out float64) V3 {
			return a.Add(dir.Mul(d)).Add(side.Mul(sg * (th + out))).Add(v3(0, 0, z))
		}
		b.dwhoCourses(P, l, 0, h, ternF(b.st == fwoSEmp, 0.085, 0.12), nil, b.stone.Scale(0.68))
	}
	if b.fine {
		b.pw2FineWall(a, dir, l, h, th)
	}
	top := a.Add(dir.Mul(l / 2)).Add(v3(0, 0, h))
	switch b.st {
	case fwoSEmp, fwoSDwf:
		n := int(math.Max(2, math.Round(l/0.17)))
		for i := 0; i < n; i += 2 {
			p := a.Add(dir.Mul(l * (float64(i) + 0.5) / float64(n))).Add(v3(0, 0, h+0.06))
			for _, sg := range []float64{-1, 1} {
				m.OBox(p.Add(side.Mul(sg*(th-0.03))), dir, l/float64(n)/2, 0.03, 0.06, b.stone.Scale(0.95), b.stone.Scale(1.1))
			}
		}
		if b.st == fwoSDwf {
			m.SetMat(MatMetal)
			m.OBox(mid.Add(v3(0, 0, h*0.2)), dir, l/2, th+0.006, 0.025, b.roof.Scale(0.85), b.roof)
		}
	case fwoSCat:
		m.SetMat(MatTile)
		for _, sg := range []float64{-1, 1} {
			m.Face(b.roof, top.Sub(dir.Mul(l/2)).Add(v3(0, 0, 0.09)), top.Add(dir.Mul(l/2)).Add(v3(0, 0, 0.09)), top.Add(dir.Mul(l/2)).Add(side.Mul(sg*(th+0.07))), top.Sub(dir.Mul(l/2)).Add(side.Mul(sg*(th+0.07))))
		}
		m.SetMat(MatPaint)
		m.OBox(mid.Add(v3(0, 0, h*0.36)), dir, l/2, th+0.006, 0.02, b.wood, b.wood)
	case fwoSElf:
		m.SetMat(MatMetal)
		m.OBox(top.Add(v3(0, 0, 0.012)), dir, l/2, th+0.012, 0.014, b.trim, b.trim)
		m.OBox(mid.Add(v3(0, 0, -h*0.1)), dir, l/2, th+0.004, 0.012, b.roof, b.roof)
		n := int(math.Max(1, math.Round(l/0.3)))
		for i := 0; i <= n; i++ {
			p := a.Add(dir.Mul(l * float64(i) / float64(n)))
			m.SetMat(MatMarble)
			m.Lathe(p.X, p.Y, 0, h+0.05, [][2]float64{{0, th * 1.1}, {0.1, th * 0.75}, {0.9, th * 0.7}, {1, th * 0.85}}, 6, b.wall, false)
			m.SetMat(MatSlate)
			m.Lathe(p.X, p.Y, h+0.05, 0.2, [][2]float64{{0, th * 0.85}, {0.4, th * 0.45}, {1, 0.003}}, 6, b.roofC(), true)
		}
		m.SetMat(MatFlat)
		for i := 0; i < n; i++ {
			c := a.Add(dir.Mul(l * (float64(i) + 0.5) / float64(n)))
			w := l / float64(n) * 0.22
			for _, sg := range []float64{-1, 1} {
				o := side.Mul(sg * (th + 0.003))
				P := func(dd, z float64) V3 {
					return c.Add(o).Add(dir.Mul(dd)).Add(v3(0, 0, z))
				}
				m.Face(b.stone.Scale(0.75), P(-w, h*0.2), P(w, h*0.2), P(w, h*0.62), P(0, h*0.8), P(-w, h*0.62))
				m.Glow(b.win.Scale(0.8), P(-w*0.4, h*0.3), P(w*0.4, h*0.3), P(w*0.4, h*0.6), P(0, h*0.7), P(-w*0.4, h*0.6))
			}
		}
	}
}

func fwoWall(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	age := pw3WallAge()
	b := fwoNewB(m, sfBCtx(f, BWall, pc, age, 0))
	b.fine = true
	st := pw3StyFor(f.Key, pc, b.glowC)
	h := 0.8
	if fort {
		h = 1.05
	}
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		fwoWallSeg(b, v3(0.5, 0.5, 0), v3(ax/l, ay/l, 0), l, h)
		pw3WallGrow(m, st, v3(0.5, 0.5, 0).Add(v3(ax/l, ay/l, 0).Mul(0.17)), v3(0.5, 0.5, 0).Add(v3(ax/l, ay/l, 0).Mul(l)), h, ternF(b.st == fwoSDwf, 0.16, 0.13), age)
	}
	b.tower(0.5, 0.5, 0, 0.17, h+0.08, fort && b.st != fwoSEmp)
	pw3PostGrow(m, st, v3(0.5, 0.5, 0), 0.2, h+0.08, age)
	return m
}

func fwoGate(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	age := pw3WallAge()
	b := fwoNewB(m, sfBCtx(f, BGate, pc, age, 0))
	b.fine = true
	L := float64(gateLen(BGate))
	h := 1.1
	if fort {
		h = 1.35
	}
	b.tower(0.4, 0.5, 0, 0.3, h, true)
	b.tower(L-0.4, 0.5, 0, 0.3, h, true)
	m.SetMat(ternMat(b.st == fwoSEmp, MatStone, MatCut))
	m.Box(0.6, 0.3, h*0.62, L-0.6, 0.7, h*0.92, b.stone, b.stone.Scale(1.08))
	for _, yy := range []float64{0.3, 0.7} {
		sg := ternF(yy > 0.5, 1, -1)
		P := func(d, z, out float64) V3 {
			return v3(0.6+d, yy+sg*out, z)
		}
		b.dwhoCourses(P, L-1.2, h*0.62, h*0.92, 0.08, nil, b.stone.Scale(0.68))
	}
	if b.st == fwoSEmp || b.st == fwoSDwf {
		m.Crenel(0.6, 0.3, L-0.6, 0.7, h*0.92, 0.07, b.stone)
	} else {
		m.SetMat(MatTile)
		m.GableX(0.6, 0.3, L-0.6, 0.7, h*0.92, 0.2, 0.06, b.roof, b.wall)
	}
	if !open {
		m.SetMat(MatPlank)
		dc := ternRGB(b.st == fwoSElf, b.roof.Scale(0.8), ternRGB(b.st == fwoSCat, b.wood, hexc(0x5a4028)))
		m.Box(0.68, 0.44, 0, L-0.68, 0.56, h*0.62, dc, dc)
		m.SetMat(MatMetal)
		for _, z := range []float64{0.2, 0.5} {
			m.Box(0.68, 0.43, h*z, L-0.68, 0.57, h*z+0.03, b.trim.Scale(0.8), b.trim)
		}
		m.Box(L/2-0.012, 0.425, 0, L/2+0.012, 0.575, h*0.62, hexc(0x2a2420), hexc(0x2a2420))
	}
	m.SetMat(MatCloth)
	m.Face(pc, v3(L/2-0.12, 0.71, h*0.9), v3(L/2+0.12, 0.71, h*0.9), v3(L/2+0.12, 0.71, h*0.64), v3(L/2, 0.71, h*0.58), v3(L/2-0.12, 0.71, h*0.64))
	m.Face(pc, v3(L/2-0.12, 0.29, h*0.9), v3(L/2+0.12, 0.29, h*0.9), v3(L/2+0.12, 0.29, h*0.64), v3(L/2, 0.29, h*0.58), v3(L/2-0.12, 0.29, h*0.64))
	pw3GateGrow(m, pw3StyFor(f.Key, pc, b.glowC), Frame{v3(0, 0.5, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, L, h, 0.3, age)
	if axis == 1 {
		m.Transform(func(p V3) V3 {
			return v3(p.Y, p.X, p.Z)
		})
	}
	return m
}

var (
	fwoDone    = map[string]bool{}
	fwoBldDone = map[string]map[BKind]bool{}
)

func (b *fwwB) gable(x, y, z0, hx, hy, h float64, col RGB, mat Mat) {
	b.gableR(x, y, z0, hx, hy, h, 0, col, mat)
}

func (b *fwwB) gableR(x, y, z0, hx, hy, h, a float64, col RGB, mat Mat) {
	f := WorldFrame().At(x, y, z0).Yaw(a)
	crude := b.fac == fwwFGs || b.fac == fwwFSk
	n := 4
	if hy > 0.3 {
		n = 5
	}
	ov := 0.07
	for _, s := range []float64{-1, 1} {
		e := f.P(0, s*(hy+ov), -0.05)
		r := f.P(0, 0, h)
		L := r.Sub(e).Len()
		for i := 0; i < n; i++ {
			t := (float64(i) + 0.5) / float64(n)
			c := lerp3(e, r, t)
			jit := 0.0
			if crude {
				jit = 0.025 * math.Sin(float64(i)*2.3+s*1.7+x*3)
			}
			sd := r.Sub(e).Norm()
			g := Frame{c.Add(f.X.Mul(jit)), sd, f.X, sd.Cross(f.X)}
			if g.Z.Z < 0 {
				g.Z = g.Z.Mul(-1)
			}
			g = g.At(0, 0, 0.01*float64(i%2))
			b.m.SetMat(mat)
			cc := col.Scale(0.9 + 0.08*float64((i+int(s+1))%3))
			b.m.BevelBox(g, L/float64(n)*0.62, hx+ov+0.02*math.Abs(jit)/0.025, 0.018+0.004*b.s, 0.008, cc, cc.Scale(1.06))
		}
		if mat == MatTile && crude {
			b.m.SetMat(MatFlat)
			c := lerp3(e, r, 0.55).Add(f.X.Mul(hx * 0.4)).Add(v3(0, 0, 0.03))
			sd := r.Sub(e).Norm()
			nz := sd.Cross(f.X)
			if nz.Z < 0 {
				nz = nz.Mul(-1)
			}
			g := Frame{c, sd, f.X, nz}
			b.m.Face(fwwBlk, g.P(-0.04, -0.05, 0), g.P(-0.04, 0.05, 0), g.P(0.04, 0.04, 0), g.P(0.04, -0.06, 0))
			b.m.SetMat(MatScrap)
			b.bxF(Frame{lerp3(e, r, 0.3).Add(f.X.Mul(-hx * 0.45)).Add(nz.Mul(0.03)), sd, f.X, nz}, 0.07, 0.09, 0.008, b.iron.Mix(fwwRust, 0.5))
		}
	}
	b.roofDetail(f, hx, hy, h, ov, n, col, mat)
	switch {
	case mat == MatThatch || mat == MatFur:
		b.m.SetMat(mat)
		b.m.LoftF(Frame{f.P(-hx-ov-0.02, 0, h), f.X, f.Y, f.Z}, []float64{0, 2 * (hx + ov + 0.02)}, [][][2]float64{fwwHex(0.09, 0.07), fwwHex(0.09, 0.07)}, col.Scale(0.8), true)
	default:
		b.m.SetMat(MatBark)
		b.pole(f.P(-hx-0.1, 0, h+0.02), f.P(hx+0.1, 0, h+0.02), 0.03, b.woodD)
	}
	b.m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		b.m.Face(b.wood.Scale(0.9), f.P(s*hx, -hy, 0), f.P(s*hx, hy, 0), f.P(s*hx, 0, h))
		if b.fac != fwwFLz {
			b.m.SetMat(MatBark)
			for _, d := range []float64{-1, 1} {
				b.pole(f.P(s*(hx+0.05), d*(hy+0.05), -0.04), f.P(s*(hx+0.06), -d*0.12, h+0.14), 0.018, b.woodD)
			}
			b.m.SetMat(MatPlank)
		}
	}
}

func (b *fwwB) door(f Frame, hw, h float64) {
	b.m.SetMat(MatFlat)
	if b.fac == fwwFLz {
		b.m.Face(fwwBlk, f.P(0.012, -hw, 0), f.P(0.012, hw, 0), f.P(0.012, hw*0.45, h), f.P(0.012, -hw*0.45, h))
		b.m.SetMat(MatCut)
		for i, z := range []float64{0.35, 0.65, 0.88} {
			w := hw * (1 - 0.18*float64(i+1))
			for _, s := range []float64{-1, 1} {
				b.bxF(f.At(0.02, s*(w+0.025), h*z), 0.025, 0.03, h*0.13, b.stone.Scale(1.08))
			}
		}
		b.bxF(f.At(0.025, 0, h+0.03), 0.03, hw*0.75, 0.035, b.stone.Scale(1.12))
		return
	}
	b.m.Face(fwwBlk, f.P(0.012, -hw, 0), f.P(0.012, hw, 0), f.P(0.012, hw, h), f.P(0.012, -hw, h))
	leaf := f.At(0.03, hw*0.45, h*0.48).Yaw(-0.5)
	b.m.SetMat(MatPlank)
	b.bxF(leaf, 0.012, hw*0.5, h*0.47, b.woodD.Scale(1.2))
	b.m.SetMat(MatMetal)
	for _, z := range []float64{-0.3, 0.3} {
		b.bxF(leaf.At(0.012, 0, h*z), 0.005, hw*0.52, 0.012, b.iron)
	}
	b.m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		b.pole(f.P(0.02, s*hw, 0), f.P(0.02, s*hw, h+0.03), 0.025, b.woodD)
	}
	b.pole(f.P(0.02, -hw-0.05, h+0.02), f.P(0.02, hw+0.05, h+0.02), 0.03, b.woodD)
	b.m.SetMat(MatStone)
	b.bxF(f.At(0.05, 0, 0.012), 0.05, hw*1.1, 0.012, b.stone)
}

func (b *fwwB) window(f Frame, w, h float64) {
	b.m.SetMat(MatFlat)
	glow := hexc(0xc87a30).Scale(0.7 + 0.1*float64(b.age))
	if b.fac == fwwFSk {
		glow = fwwWarp.Scale(0.6)
	}
	b.m.Face(glow, f.P(0.008, -w, -h), f.P(0.008, w, -h), f.P(0.008, w, h), f.P(0.008, -w, h))
	switch b.fac {
	case fwwFSk:
		b.m.SetMat(MatMetal)
		for _, y := range []float64{-w * 0.4, w * 0.4} {
			b.pole(f.P(0.014, y, -h), f.P(0.014, y, h), 0.006, b.iron)
		}
	case fwwFLz:
		b.m.SetMat(MatCut)
		b.bxF(f.At(0.012, 0, h+0.015), 0.015, w*1.3, 0.015, b.stone.Scale(1.1))
	default:
		b.m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			b.bxF(f.At(0.02+0.015, s*(w+w*0.45), 0).Yaw(s*0.6), 0.006, w*0.5, h, b.wood.Scale(1.1))
		}
		b.m.SetMat(MatBark)
		b.pole(f.P(0.016, -w*1.2, h+0.01), f.P(0.016, w*1.2, h+0.01), 0.012, b.woodD)
		b.pole(f.P(0.016, -w*1.1, -h-0.01), f.P(0.016, w*1.1, -h-0.01), 0.01, b.woodD)
	}
}

func (b *fwwB) daub(f Frame, r float64) {
	b.m.SetMat(MatFlat)
	c := b.red.Scale(1.1)
	b.m.Face(c, f.P(0.006, -r*0.8, r*0.5), f.P(0.006, r*0.8, r*0.5), f.P(0.006, r*0.85, -r*0.1), f.P(0.006, r*0.4, -r*0.55), f.P(0.006, -r*0.4, -r*0.55), f.P(0.006, -r*0.85, -r*0.1))
	for _, s := range []float64{-1, 1} {
		b.m.Face(fwwBlk, f.P(0.008, s*r*0.15, r*0.2), f.P(0.008, s*r*0.55, r*0.25), f.P(0.008, s*r*0.4, -r*0.12))
		b.m.Face(c.Scale(0.9), f.P(0.006, s*r*0.9, -r*0.6), f.P(0.006, s*r*1.2, -r*0.9), f.P(0.006, s*r*1.05, -r*0.5))
	}
}

func (b *fwwB) hut(x, y, hx, hy, exu, rh, a float64) {
	f := WorldFrame().At(x, y, 0).Yaw(a)
	b.m.SetMat(MatMud)
	b.bxF(f.At(0, 0, 0.05+exu/2), hx*0.96, hy*0.96, exu/2, hexc(0x6e5a40))
	lr := math.Max(0.03, math.Min(0.05, exu/12))
	rows := int(exu / (lr * 1.9))
	b.m.SetMat(MatBark)
	for i := 0; i < rows; i++ {
		z := 0.05 + lr + float64(i)*lr*1.9
		ox := 0.06 * float64(i%2)
		col := b.wood.Scale(0.9 + 0.06*float64(i%3))
		for _, s := range []float64{-1, 1} {
			b.m.Tube(f.P(-hx-0.04-ox, s*hy, z), f.P(hx+0.04+ox, s*hy, z), lr, 6, col)
			b.m.Tube(f.P(s*hx, -hy-0.1+ox, z+lr*0.95), f.P(s*hx, hy+0.1-ox, z+lr*0.95), lr, 6, col.Scale(0.95))
		}
	}
	b.gableR(f.O.X, f.O.Y, exu+0.05, hx, hy, rh, a, b.roof, MatThatch)
	b.door(f.At(hx+lr, 0, 0.05), math.Min(hy*0.35, 0.16), math.Min(exu*0.8, 0.36))
	for _, s := range []float64{-1, 1} {
		b.window(FrameAlong(f.P(0, s*(hy+lr), 0.05+exu*0.58), f.P(0, s*(hy+1), 0.05+exu*0.58), v3(0, 0, 1)), 0.05, 0.045)
	}
	b.daub(f.At(hx+lr+0.004, -hy*0.6, 0.05+exu*0.6), 0.06)
	b.m.SetMat(MatScrap)
	b.bxF(f.At(-hx-lr-0.01, hy*0.3, 0.05+exu*0.55).Pitch(0.1), 0.012, hy*0.3, exu*0.2, fwwRust)
	b.skull(f.P(hx+0.04, 0, exu+0.12), 0.05)
}

func (b *fwwB) ziggurat(x, y, r, h float64, n int, top float64, stairs bool) (float64, float64) {
	dz := h / float64(n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		w := r * (1 - (1-top)*t)
		z := float64(i) * dz
		b.m.SetMat(MatCut)
		b.m.BevelBox(WorldFrame().At(x, y, z+dz*0.45), w, w, dz*0.45, 0.02, b.stone.Scale(0.95+0.05*float64(i%2)), b.stone.Scale(1.08))
		for k := 0; k < 4; k++ {
			a := float64(k) * math.Pi / 2
			nv := v3(math.Cos(a), math.Sin(a), 0)
			tv := v3(-math.Sin(a), math.Cos(a), 0)
			p := v3(x, y, z+dz*0.45).Add(nv.Mul(w + 0.004))
			b.m.SetMat(MatFlat)
			b.m.Face(b.stoneD.Scale(0.85), p.Add(tv.Mul(w*0.9)).Add(v3(0, 0, dz*0.3)), p.Add(tv.Mul(-w*0.9)).Add(v3(0, 0, dz*0.3)), p.Add(tv.Mul(-w*0.9)).Add(v3(0, 0, dz*0.22)), p.Add(tv.Mul(w*0.9)).Add(v3(0, 0, dz*0.22)))
			if i >= n-2 && dz > 0.12 && !(stairs && k == 0) {
				m := int(math.Max(2, math.Min(5, w/0.12)))
				for j := 0; j < m; j++ {
					off := (float64(j) - float64(m-1)/2) * w * 1.6 / float64(m)
					b.glyph(p.Add(tv.Mul(off)).Add(v3(0, 0, -dz*0.05)), nv, math.Min(dz*0.18, 0.05))
				}
			}
		}
		if b.age >= 1 || i == n-1 {
			b.m.SetMat(MatMetal)
			b.m.BevelBox(WorldFrame().At(x, y, z+dz*0.95), w*0.97, w*0.97, dz*0.06, 0.008, b.gold.Scale(0.9), b.gold)
		} else {
			b.m.SetMat(MatCut)
			b.m.BevelBox(WorldFrame().At(x, y, z+dz*0.95), w*0.97, w*0.97, dz*0.06, 0.008, b.stoneD, b.stoneD)
		}
	}
	wt := r * (1 - (1-top)*float64(n-1)/float64(n))
	if stairs {
		stp := math.Max(0.1, r*0.2)
		f := WorldFrame().At(x, y, 0)
		x0 := math.Min(r+h*0.32, b.s/2-x-0.22)
		prof := [][2]float64{{x0, 0}, {wt * 0.9, h}, {wt * 0.6, h}, {wt * 0.6, 0}}
		b.m.SetMat(MatCut)
		b.m.Extrude(f, prof, -stp, stp, 0.01, b.stone.Scale(1.1), b.stone.Scale(1.12))
		steps := 6 + 2*n
		for i := 0; i < steps; i++ {
			t := (float64(i) + 0.5) / float64(steps)
			px := x0 + (wt*0.9-x0)*t
			b.m.SetMat(MatCut)
			b.m.BevelBox(f.At(px+0.015, 0, h*t), 0.02, stp*0.98, 0.012, 0.004, b.stone.Scale(1.15), b.stone.Scale(1.2))
		}
		for _, s := range []float64{-1, 1} {
			b.m.SetMat(MatCut)
			b.m.Extrude(f.At(0, s*(stp+0.04), 0), [][2]float64{{x0 + 0.02, 0}, {wt * 0.9, h + 0.04}, {wt * 0.75, h + 0.04}, {wt * 0.75, 0}}, -0.04, 0.04, 0.01, b.stoneD, b.stoneD.Scale(1.1))
			if b.age >= 1 {
				b.serpent(f.P(x0+0.02, s*(stp+0.04), 0.02), v3(1, 0, 0), math.Min(0.12, r*0.12))
			}
			if b.age >= 2 {
				b.brazier(f.P(wt*0.9, s*(stp+0.04), h+0.04), 0.04)
			}
		}
	}
	return h, wt
}

func (b *fwwB) roofComb(p V3, w, h float64) {
	b.m.SetMat(MatCut)
	for _, s := range []float64{-1, 1} {
		b.bx(p.X, p.Y+s*w*0.85, p.Z, 0.03, w*0.15, h, b.stone.Scale(1.05))
	}
	for i := 0; i < 3; i++ {
		z := p.Z + h*(0.3+0.33*float64(i))
		b.bx(p.X, p.Y, z, 0.03, w*(1-0.15*float64(i)), h*0.07, b.stone.Scale(1.08))
	}
	for _, yy := range []float64{-0.35, 0.35} {
		b.bx(p.X, p.Y+w*yy, p.Z, 0.025, w*0.07, h*0.95, b.stone)
	}
	b.glyph(v3(p.X+0.035, p.Y, p.Z+h*0.5), v3(1, 0, 0), math.Min(w*0.25, h*0.18))
	if b.age >= 3 {
		b.m.SetMat(MatFlat)
		b.m.GlowDot(b.glow, v3(p.X, p.Y, p.Z+h*1.05), w*0.18)
	}
}

func (b *fwwB) shrine(x, y, z, w, h float64) {
	b.m.SetMat(MatCut)
	b.bx(x, y, z, w, w, h*0.75, b.stone.Scale(1.05))
	f := WorldFrame().At(x+w, y, z)
	b.door(f, w*0.38, h*0.55)
	b.m.SetMat(MatCut)
	for _, s := range []float64{-1, 1} {
		b.bx(x+w+0.03, y+s*w*0.55, z, 0.035, 0.035, h*0.72, b.stone.Scale(1.12))
	}
	b.bx(x, y, z+h*0.75, w*1.18, w*1.18, h*0.12, b.stoneD.Scale(1.1))
	for k := 0; k < 4; k++ {
		a := float64(k) * math.Pi / 2
		nv := v3(math.Cos(a), math.Sin(a), 0)
		tv := v3(-math.Sin(a), math.Cos(a), 0)
		for j := -1; j <= 1; j++ {
			b.glyph(v3(x, y, z+h*0.81).Add(nv.Mul(w*1.19)).Add(tv.Mul(float64(j)*w*0.7)), nv, math.Min(0.04, h*0.05))
		}
	}
	b.m.SetMat(MatCut)
	b.stack(x, y, z+h*0.87, 4, math.Pi/4, b.stone, [2]float64{0, w * 1.45}, [2]float64{h * 0.18, w * 0.75})
	if b.age >= 2 {
		b.roofComb(v3(x-w*0.1, y, z+h*1.05), w*0.8, h*0.6)
	} else {
		b.m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			xpcSpike(b.m, v3(x, y+s*w*0.6, z+h*1.0), v3(x, y+s*w*1.1, z+h*1.4), w*0.12, b.gold)
		}
	}
	b.m.SetMat(MatFlat)
	b.m.GlowDot(b.glow, v3(x+w*0.8, y, z+h*0.3), w*0.18)
}

func (b *fwwB) yurt(x, y, r, exu, rh float64) {
	n := 10
	for i := 0; i < n; i++ {
		a0 := float64(i) / float64(n) * 2 * math.Pi
		a1 := float64(i+1) / float64(n) * 2 * math.Pi
		am := (a0 + a1) / 2
		col := b.hide.Scale(0.92 + 0.08*float64(i%3))
		b.m.SetMat(MatCloth)
		P := func(a, rr, z float64) V3 {
			return v3(x+math.Cos(a)*rr, y+math.Sin(a)*rr, z)
		}
		b.m.Face(col, P(a0, r, 0.04), P(a1, r, 0.04), P(a1, r*1.02, exu), P(a0, r*1.02, exu))
		b.m.Face(col.Scale(0.97), P(a0, r, 0.04), P(am, r*1.05, 0.04), P(am, r*1.06, exu*0.5), P(a0, r, exu*0.5))
		b.m.SetMat(MatBark)
		b.pole(P(a0, r*1.01, 0.03), P(a0, r*1.03, exu+0.02), 0.015, b.woodD)
	}
	b.m.SetMat(MatCloth)
	b.stack(x, y, 0.04, n, 0, b.hide.Scale(0.8), [2]float64{0, r * 0.98}, [2]float64{exu, r * 1.0})
	b.m.SetMat(MatCloth)
	for _, z := range []float64{exu * 0.35, exu * 0.8} {
		b.m.Torus(v3(x, y, z), v3(0, 0, 1), r*1.06, 0.022, n*2, 4, fwwLeath.Scale(0.6))
	}
	for k := 0; k < 4; k++ {
		a := float64(k)*math.Pi/2 + math.Pi/4
		p := v3(x+math.Cos(a)*r*1.07, y+math.Sin(a)*r*1.07, 0)
		b.m.Groove(p.Add(v3(0, 0, 0.06)), p.Add(v3(0, 0, exu)), v3(math.Cos(a), math.Sin(a), 0), 0.03, fwwLeath.Scale(0.55))
		b.m.SetMat(MatCloth)
		q := v3(x+math.Cos(a+0.4)*r*1.075, y+math.Sin(a+0.4)*r*1.075, exu*0.55)
		t := v3(-math.Sin(a+0.4), math.Cos(a+0.4), 0)
		b.m.Face(b.hide.Scale(0.72), q.Add(t.Mul(-0.08)).Add(v3(0, 0, 0.08)), q.Add(t.Mul(0.08)).Add(v3(0, 0, 0.09)), q.Add(t.Mul(0.07)).Add(v3(0, 0, -0.08)), q.Add(t.Mul(-0.09)).Add(v3(0, 0, -0.07)))
	}
	b.m.SetMat(MatFur)
	b.stack(x, y, 0.04+exu, n, math.Pi/float64(n), b.roof, [2]float64{0, r * 1.14}, [2]float64{rh * 0.3, r * 0.82}, [2]float64{rh * 0.32, r * 0.78})
	b.stack(x, y, 0.04+exu+rh*0.28, n, 0, b.roof.Scale(0.9), [2]float64{0, r * 0.84}, [2]float64{rh * 0.7, r * 0.2})
	b.m.SetMat(MatBark)
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + math.Pi/float64(n)
		ca, sa := math.Cos(a), math.Sin(a)
		b.pole(v3(x+ca*r*1.16, y+sa*r*1.16, exu+0.02), v3(x+ca*r*0.12, y+sa*r*0.12, exu+rh+0.15), 0.018, b.woodD)
	}
	b.m.SetMat(MatBark)
	b.m.Torus(v3(x, y, exu+rh*0.98), v3(0, 0, 1), r*0.2, 0.02, 8, 3, b.woodD)
	b.m.SetMat(MatFlat)
	b.m.GlowDot(hexc(0x4a4440), v3(x, y, exu+rh+0.12), r*0.18)
	b.door(WorldFrame().At(x+r, y, 0.04), r*0.28, exu*0.85)
	b.m.SetMat(MatSkin)
	for _, s := range []float64{-1, 1} {
		b.tusk(v3(x+r*1.02, y+s*r*0.38, 0.04), v3(0.4, s*0.15, 1), exu*1.2, 0.05)
	}
	if b.age >= 1 {
		b.skull(v3(x+r*1.06, y, exu*0.98), math.Min(0.08, r*0.18))
	}
	if b.age >= 2 {
		for _, a := range []float64{1.6, 4.7} {
			p := v3(x+math.Cos(a)*r*1.06, y+math.Sin(a)*r*1.06, exu*0.6)
			b.m.SetMat(MatSkin)
			b.m.Tube(p, p.Add(v3(0, 0, -0.18)), 0.015, 4, b.bone)
			b.m.SetMat(MatCloth)
			b.m.Face(b.hide.Scale(0.7), p.Add(v3(0, -0.06, 0)), p.Add(v3(0, 0.06, 0)), p.Add(v3(0, 0.05, -0.15)), p.Add(v3(0, -0.05, -0.17)))
		}
	}
	b.yurt2(x, y, r, exu, rh)
}

func (b *fwwB) lean(x, y, z0, w float64, n int, fh float64, seed float64) (float64, float64, float64) {
	z := z0
	cx, cy := x, y
	for i := 0; i < n; i++ {
		ww := w * (1 - 0.08*float64(i))
		a := 0.12 * math.Sin(seed+float64(i)*1.7)
		f := WorldFrame().At(cx, cy, z).Yaw(a)
		b.m.SetMat(ternMat(i == 0, MatStone, MatPlank))
		col := ternRGB(i == 0, b.stone, b.wood.Scale(1+0.06*float64(i%2)))
		b.m.BevelBox(f.At(0, 0, fh/2).Roll(0.04*math.Sin(seed+float64(i))), ww, ww*0.9, fh/2, 0.015, col, col.Scale(1.1))
		if i > 0 {
			b.pw3RecLean(f, ww, fh)
			b.m.SetMat(MatBark)
			for _, s := range []float64{-1, 1} {
				b.pole(f.P(ww*1.01, s*ww*0.9, 0), f.P(ww*1.01, -s*ww*0.3, fh), 0.012, b.woodD)
			}
			b.window(Frame{f.P(ww+0.005, -ww*0.2, fh*0.5), f.X, f.Y, f.Z}, math.Min(0.05, ww*0.25), math.Min(0.06, fh*0.18))
			b.window(Frame{f.P(0, ww*0.9+0.005, fh*0.5), f.Y, f.X.Mul(-1), f.Z}, math.Min(0.045, ww*0.22), math.Min(0.055, fh*0.16))
		}
		b.m.SetMat(MatBark)
		for j := -1; j <= 1; j++ {
			b.pole(f.P(-ww*1.15, float64(j)*ww*0.6, fh), f.P(ww*1.2, float64(j)*ww*0.6+0.02, fh), 0.016, b.woodD)
		}
		b.m.SetMat(MatPlank)
		b.bxF(f.At(0.02, 0, fh+0.012), ww*1.12, ww*1.02, 0.012, b.woodD.Scale(1.1))
		z += fh + 0.024
		cx += 0.04 * math.Sin(seed*2+float64(i))
		cy += 0.03 * math.Cos(seed+float64(i)*2)
	}
	return cx, cy, z
}

func (b *fwwB) tinRoof(x, y, z, w, h, a float64) {
	b.m.SetMat(MatTile)
	b.stack(x, y, z, 4, math.Pi/4+a, b.roof, [2]float64{0, w * 1.55}, [2]float64{h * 0.22, w * 1.12}, [2]float64{h * 0.26, w * 1.0}, [2]float64{h, w * 0.06})
	b.m.SetMat(MatScrap)
	for k := 0; k < 2; k++ {
		an := a + math.Pi/4 + float64(k)*math.Pi
		p := v3(x+math.Cos(an)*w*0.9, y+math.Sin(an)*w*0.9, z+h*0.35)
		b.m.BevelBox(FrameAlong(p, v3(x, y, z+h), v3(0, 0, 1)), 0.06, w*0.3, 0.008, 0.003, b.iron.Mix(fwwRust, 0.4), b.iron)
	}
	b.m.SetMat(MatMetal)
	b.pole(v3(x, y, z+h*0.9), v3(x+0.02, y, z+h*1.35), 0.012, b.iron)
	b.m.Face(fwwWarp.Scale(0.7), v3(x+0.02, y, z+h*1.32), v3(x+0.02, y+0.08, z+h*1.28), v3(x+0.02, y, z+h*1.22))
}

func (b *fwwB) hall(x, y, hx, hy, exu, a float64) float64 {
	top := b.hallBase(x, y, hx, hy, exu, a)
	b.pw3Hall(x, y, hx, hy, exu, a)
	b.dress(WorldFrame().At(x, y, 0).Yaw(a), hx, hy, exu, top)
	return top
}

func (b *fwwB) dress(f Frame, hx, hy, exu, top float64) {
	A := b.age
	boxy := b.v == 0 || (b.v == 1 && (b.fac == fwwFGs || b.fac == fwwFLz)) || (b.v == 3 && (b.fac == fwwFSk || b.fac == fwwFLz)) || (b.v == 2 && b.fac == fwwFOg)
	front := f.P(hx*1.3, -hy*1.15, 0.04)
	switch b.fac {
	case fwwFGs:
		if boxy && A >= 1 {
			b.m.SetMat(MatBark)
			for _, s := range []float64{-1, 1} {
				b.pole(f.P(hx+0.22, s*hy*0.45, 0.04), f.P(hx+0.22, s*hy*0.45, exu*0.85), 0.02, b.woodD)
			}
			b.m.SetMat(MatPlank)
			b.bxF(f.At(hx+0.12, 0, exu*0.88).Pitch(0.3), 0.14, hy*0.55, 0.012, b.wood.Scale(1.1))
		}
		if A >= 2 {
			b.totem(front, 0.6+0.1*float64(A))
		}
		if A >= 3 {
			b.m.SetMat(MatSkin)
			for _, s := range []float64{-1, 1} {
				fwwHorn(b.m, f.P(hx*0.6, s*hy*0.3, top-0.02), v3(0.3, s, 0.6), v3(0, 0, 1), 0.3, 0.035, b.bone)
			}
		}
	case fwwFSk:
		if A >= 1 {
			b.warpLamp(f.P(hx*1.2, hy*1.1, 0.04), exu*0.7)
		}
		if boxy && A >= 2 {
			p := f.P(-hx*0.6, hy*0.5, 0)
			cx, cy, z := b.lean(p.X, p.Y, top*0.75, math.Min(hx, hy)*0.25, 2, 0.18, p.X)
			b.tinRoof(cx, cy, z, math.Min(hx, hy)*0.22, 0.22, 0.3)
		}
		if A >= 3 {
			b.coilSpire(front, 0.6, fwwWarp, b.iron)
		}
	case fwwFLz:
		if boxy && A >= 1 {
			b.m.SetMat(MatCut)
			for i := 0; i < 3; i++ {
				b.bxF(f.At(hx*1.15+0.04*float64(i), 0, 0.04+0.02*float64(2-i)), 0.04, hy*0.4, 0.02*float64(3-i), b.stone.Scale(1.05))
			}
		}
		if boxy && b.v == 0 && A >= 2 {
			b.roofComb(f.P(-hx*0.1, 0, top-0.02), math.Min(hy*0.6, 0.3), math.Min(0.35, exu*0.7))
		}
		if A >= 3 {
			b.brazier(front, 0.05)
			b.brazier(f.P(hx*1.3, hy*1.15, 0.04), 0.05)
		}
	case fwwFOg:
		if A >= 1 {
			b.meatRack(front, 0.15, 0.4)
		}
		if A >= 2 {
			b.cauldron(f.P(hx*1.35, hy*1.1, 0.04), 0.12)
		}
		if A >= 3 {
			b.banner(f.P(-hx*1.1, hy*1.15, 0.04), 1.0, 0.22, 2)
		}
	}
	b.dress2(f, hx, hy, exu, top, boxy)
}

const (
	_ = iota
	_
	_
	fwwFOg
)

type fwwB struct {
	m                                 *Mesh
	c                                 *SFBCtx
	s                                 float64
	age, fac, v                       int
	pc, main, sec, acc, metal, glow   RGB
	dark, wood, woodD, stone, stoneD  RGB
	roof, hide, bone, iron, gold, red RGB
	rec                               bool
	shells                            []pw3Shell
}

func fwwNewB(m *Mesh, c *SFBCtx) *fwwB {
	b := &fwwB{m: m, c: c, s: c.S, age: c.Age, pc: c.PC, main: c.Main, sec: c.Sec, acc: c.Acc, metal: c.Metal, glow: c.Glow, dark: c.Dark, wood: fwwWood, woodD: fwwWoodD, bone: fwwBone, iron: fwwIron, gold: fwwGold, red: fwwGsRed, rec: pw3Bld(c.K)}
	switch c.F.Key {
	case "fhb_deep":
		b.fac = fwwFSk
		b.stone, b.stoneD = hexc(0x6a665a), hexc(0x4a473f)
		b.wood, b.woodD = hexc(0x5e4a38), hexc(0x3e3026)
		b.roof, b.hide, b.iron = hexc(0x5a4034), hexc(0x6b5a40), hexc(0x6e4a36)
		b.red = hexc(0x7a2a24)
	case "fhb_orius":
		b.fac = fwwFLz
		b.stone, b.stoneD = hexc(0x8f9a86), hexc(0x6a7666)
		b.roof, b.hide = hexc(0x2f7a6a), hexc(0x8a7a50)
		b.red = hexc(0xa83a2a)
	default:
		b.fac = fwwFGs
		b.stone, b.stoneD = hexc(0x7e7a6a), hexc(0x5c584c)
		b.roof, b.hide = hexc(0x8e7a4c), hexc(0x9a7a52)
	}
	return b
}

func (b *fwwB) bv(hx, hy, hz float64) float64 {
	return math.Min(0.03, math.Min(hx, math.Min(hy, hz))*0.35)
}

func (b *fwwB) bx(x, y, z0, hx, hy, h float64, col RGB) {
	b.m.BevelBox(WorldFrame().At(x, y, z0+h/2), hx, hy, h/2, b.bv(hx, hy, h/2), col, col.Scale(1.1))
}

func (b *fwwB) bxR(x, y, z0, hx, hy, h, a float64, col RGB) {
	b.m.BevelBox(WorldFrame().At(x, y, z0+h/2).Yaw(a), hx, hy, h/2, b.bv(hx, hy, h/2), col, col.Scale(1.1))
}

func (b *fwwB) bxF(f Frame, hx, hy, hz float64, col RGB) {
	b.m.BevelBox(f, hx, hy, hz, b.bv(hx, hy, hz), col, col.Scale(1.1))
}

func (b *fwwB) pole(a, c V3, r float64, col RGB) {
	b.m.Tube(a, c, r, 6, col)
}

func (b *fwwB) ngon(x, y, z0, h, r0, r1 float64, n int, rot float64, col RGB) {
	sec := func(r float64) [][2]float64 {
		o := make([][2]float64, n)
		for i := range o {
			a := rot + float64(i)/float64(n)*2*math.Pi
			o[i] = [2]float64{math.Cos(a) * r, math.Sin(a) * r}
		}
		return o
	}
	f := Frame{O: v3(x, y, z0), X: v3(0, 0, 1), Y: v3(1, 0, 0), Z: v3(0, 1, 0)}
	b.m.LoftF(f, []float64{0, h}, [][][2]float64{sec(r0), sec(r1)}, col, true)
}

func (b *fwwB) stack(x, y, z0 float64, n int, rot float64, col RGB, prof ...[2]float64) {
	xs := make([]float64, len(prof))
	secs := make([][][2]float64, len(prof))
	for i, p := range prof {
		xs[i] = p[0]
		o := make([][2]float64, n)
		for j := range o {
			a := rot + float64(j)/float64(n)*2*math.Pi
			o[j] = [2]float64{math.Cos(a) * p[1], math.Sin(a) * p[1]}
		}
		secs[i] = o
	}
	f := Frame{O: v3(x, y, z0), X: v3(0, 0, 1), Y: v3(1, 0, 0), Z: v3(0, 1, 0)}
	b.m.LoftF(f, xs, secs, col, true)
}

func (b *fwwB) ground(r float64) {
	b.m.SetMat(MatGround)
	col := hexc(0x6e6248)
	switch b.fac {
	case fwwFSk:
		col = hexc(0x4e4a3c)
	case fwwFLz:
		col = hexc(0x5e6a4c)
	case fwwFOg:
		col = hexc(0x8a8070)
	}
	q := [][2]float64{{r, -r * 0.8}, {r, r * 0.8}, {r * 0.8, r}, {-r * 0.8, r}, {-r, r * 0.8}, {-r, -r * 0.8}, {-r * 0.8, -r}, {r * 0.8, -r}}
	b.m.ExtrudeZ(WorldFrame(), q, 0, 0.05, 0.02, col.Scale(0.85), col)
	if b.fac == fwwFLz {
		b.m.SetMat(MatCut)
		b.ngon(0, 0, 0, 0.07, r*0.86, r*0.84, 4, math.Pi/4, b.stone.Scale(0.85))
	}
	b.groundDetail(r)
}

func (b *fwwB) skull(p V3, r float64) {
	b.m.SetMat(MatSkin)
	f := WorldFrame().At(p.X, p.Y, p.Z)
	b.bxF(f, r*0.9, r*0.8, r*0.75, b.bone)
	b.bxF(f.At(r*0.3, 0, -r*0.75), r*0.55, r*0.55, r*0.3, b.bone.Scale(0.9))
	b.m.SetMat(MatFlat)
	for _, s := range []float64{-1, 1} {
		b.m.Face(fwwBlk, f.P(r*0.92, s*r*0.12, 0), f.P(r*0.92, s*r*0.55, 0), f.P(r*0.92, s*r*0.5, r*0.35), f.P(r*0.92, s*r*0.15, r*0.35))
	}
}

func (b *fwwB) spikeRing(cx, cy, z, r float64, n int, l float64, col RGB) {
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + 0.2
		p := v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z)
		xpcSpike(b.m, p, p.Add(v3(math.Cos(a)*l*0.7, math.Sin(a)*l*0.7, l*0.7)), 0.035, col)
	}
}

func (b *fwwB) palisade(a, c V3, h, r float64) {
	d := c.Sub(a)
	L := d.Len()
	n := int(L/(r*2.1)) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		p := a.Add(d.Mul(t))
		hh := h * (0.9 + 0.12*math.Sin(float64(i)*2.7))
		b.m.SetMat(MatBark)
		b.pole(p, p.Add(v3(0, 0, hh)), r, b.wood.Scale(0.9+0.1*math.Sin(float64(i)*1.3)))
		xpcSpike(b.m, p.Add(v3(0, 0, hh-0.01)), p.Add(v3(0, 0, hh+r*3)), r*0.95, b.woodD.Scale(1.25))
	}
	b.m.SetMat(MatBark)
	for _, z := range []float64{0.3, 0.75} {
		b.pole(a.Add(v3(0, 0, h*z)), c.Add(v3(0, 0, h*z)), r*0.55, b.woodD)
	}
}

func (b *fwwB) banner(p V3, h, w float64, icon int) {
	mark := b.bone
	if b.fac == fwwFLz {
		mark = b.gold
	}
	fwwBanner(b.m, p, h, w, b.woodD, b.pc, mark, icon)
}

func (b *fwwB) icon() int {
	return [...]int{1, 3, 4, 2}[b.fac]
}

func (b *fwwB) brazier(p V3, r float64) {
	b.m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		a := float64(i) * 2 * math.Pi / 3
		b.pole(p.Add(v3(math.Cos(a)*r*0.8, math.Sin(a)*r*0.8, 0)), p.Add(v3(math.Cos(a)*r*0.5, math.Sin(a)*r*0.5, r*2)), r*0.12, b.iron)
	}
	b.stack(p.X, p.Y, p.Z+r*1.8, 6, 0, b.iron.Scale(0.8), [2]float64{0, r * 0.5}, [2]float64{r * 0.6, r})
	fire := hexc(0xff9030)
	if b.fac == fwwFSk {
		fire = fwwWarp
	} else if b.fac == fwwFLz {
		fire = b.glow
	}
	b.m.SetMat(MatFlat)
	b.m.GlowDot(fire, p.Add(v3(0, 0, r*2.7)), r*0.75)
}

func (b *fwwB) barrel(p V3, r, h float64) {
	b.m.SetMat(MatPlank)
	b.stack(p.X, p.Y, p.Z, 8, 0, b.wood.Scale(1.1), [2]float64{0, r * 0.85}, [2]float64{h * 0.5, r}, [2]float64{h, r * 0.85})
	b.m.SetMat(MatMetal)
	for _, z := range []float64{0.18, 0.82} {
		b.ngon(p.X, p.Y, p.Z+h*z-0.012, 0.024, r*0.98, r*0.98, 8, 0, b.iron)
	}
}

func (b *fwwB) crate(p V3, r, a float64) {
	b.m.SetMat(MatPlank)
	f := WorldFrame().At(p.X, p.Y, p.Z+r).Yaw(a)
	b.bxF(f, r, r, r, b.wood.Scale(1.15))
	b.m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		b.pole(f.P(r*1.01, s*r, -r), f.P(r*1.01, -s*r, r), r*0.1, b.woodD)
	}
}

func (b *fwwB) sacks(p V3, n int, r float64, col RGB) {
	b.m.SetMat(MatCloth)
	for i := 0; i < n; i++ {
		a := float64(i) * 2.4
		q := p.Add(v3(math.Cos(a)*r*1.2*float64(i%3), math.Sin(a)*r*1.2*float64(i%3), float64(i/3)*r*0.9))
		b.m.BevelBox(WorldFrame().At(q.X, q.Y, q.Z+r*0.45).Yaw(a), r, r*0.7, r*0.45, r*0.3, col.Scale(0.9+0.05*float64(i%3)), col)
	}
}

func (b *fwwB) logs(p V3, l float64, n int, a float64) {
	b.m.SetMat(MatBark)
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(a)
	r := 0.055
	for row := 0; row < n; row++ {
		k := n - row
		for i := 0; i < k; i++ {
			y := (float64(i) - float64(k-1)/2) * r * 2.05
			z := r + float64(row)*r*1.75
			b.m.Tube(f.P(-l/2, y, z), f.P(l/2, y, z), r, 7, b.wood.Scale(0.95+0.05*float64(i%2)))
			b.m.SetMat(MatFlat)
			b.m.GlowDot(b.hide.Scale(1.2), f.P(l/2+0.005, y, z), r*0.7)
			b.m.SetMat(MatBark)
		}
	}
}

func (b *fwwB) ore(p V3, r float64, col, gl RGB) {
	b.m.SetMat(MatRock)
	for i := 0; i < 6; i++ {
		a := float64(i) * 1.9
		q := p.Add(v3(math.Cos(a)*r*0.6*float64(i%3), math.Sin(a)*r*0.6*float64(i%3), 0))
		b.m.BevelBox(WorldFrame().At(q.X, q.Y, q.Z+r*0.3).Yaw(a).Roll(0.3*float64(i%2)), r*0.45, r*0.35, r*0.3, r*0.12, col.Scale(0.9+0.06*float64(i%3)), col)
	}
	b.m.SetMat(MatCrystal)
	for i := 0; i < 3; i++ {
		a := float64(i)*2.1 + 0.5
		q := p.Add(v3(math.Cos(a)*r*0.4, math.Sin(a)*r*0.4, r*0.35))
		xpcSpike(b.m, q, q.Add(v3(math.Cos(a)*r*0.2, math.Sin(a)*r*0.2, r*0.6)), r*0.18, gl)
	}
}

func (b *fwwB) anvil(p V3, s float64) {
	b.m.SetMat(MatBark)
	b.ngon(p.X, p.Y, p.Z, 0.16*s, 0.1*s, 0.09*s, 7, 0, b.woodD)
	b.m.SetMat(MatMetal)
	f := WorldFrame().At(p.X, p.Y, p.Z+0.16*s)
	b.m.Extrude(Frame{f.O, f.X, f.Y, f.Z}, [][2]float64{{-0.12 * s, 0}, {0.06 * s, 0}, {0.08 * s, 0.05 * s}, {0.2 * s, 0.09 * s}, {0.06 * s, 0.11 * s}, {-0.12 * s, 0.11 * s}}, -0.045*s, 0.045*s, 0.008*s, b.iron.Scale(0.8), b.iron)
}

func (b *fwwB) forge(x, y, r, h float64) {
	b.m.SetMat(MatStone)
	b.stack(x, y, 0.04, 8, math.Pi/8, b.stone, [2]float64{0, r}, [2]float64{h * 0.4, r * 0.95}, [2]float64{h * 0.55, r * 0.6}, [2]float64{h, r * 0.35}, [2]float64{h * 1.05, r * 0.42})
	b.m.SetMat(MatFlat)
	b.m.Face(hexc(0xff7a20), v3(x+r*0.97, y-r*0.35, 0.1), v3(x+r*0.97, y+r*0.35, 0.1), v3(x+r*0.97, y+r*0.25, h*0.32), v3(x+r*0.97, y-r*0.25, h*0.32))
	b.m.GlowDot(hexc(0xffa040), v3(x+r*0.9, y, h*0.2), r*0.3)
}

func (b *fwwB) cauldron(p V3, r float64) {
	b.m.SetMat(MatMetal)
	for i := 0; i < 3; i++ {
		a := float64(i) * 2 * math.Pi / 3
		b.pole(p.Add(v3(math.Cos(a)*r*0.7, math.Sin(a)*r*0.7, 0)), p.Add(v3(math.Cos(a)*r*0.8, math.Sin(a)*r*0.8, r*0.6)), r*0.08, b.iron)
	}
	b.stack(p.X, p.Y, p.Z+r*0.25, 10, 0, b.iron.Scale(0.75), [2]float64{0, r * 0.5}, [2]float64{r * 0.35, r * 0.95}, [2]float64{r * 0.8, r}, [2]float64{r * 0.9, r * 1.06})
	b.m.SetMat(MatFlat)
	b.ngon(p.X, p.Y, p.Z+r*1.08, 0.01, r*0.95, r*0.95, 10, 0, hexc(0x8a5a2a))
	b.m.SetMat(MatSkin)
	b.bxR(p.X+r*0.3, p.Y-r*0.2, p.Z+r*1.05, r*0.2, r*0.08, r*0.08, 0.6, b.bone)
	b.m.SetMat(MatFlat)
	b.m.GlowDot(hexc(0xff7a28), p.Add(v3(0, 0, r*0.15)), r*0.45)
}

func (b *fwwB) cage(p V3, r, h float64) {
	b.m.SetMat(MatPlank)
	b.bx(p.X, p.Y, p.Z, r, r, 0.05, b.woodD)
	b.bx(p.X, p.Y, p.Z+h, r*1.05, r*1.05, 0.05, b.woodD)
	b.m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		t := -r + float64(i)*2*r/3
		for _, s := range []float64{-1, 1} {
			b.pole(v3(p.X+t, p.Y+s*r, p.Z+0.04), v3(p.X+t, p.Y+s*r, p.Z+h), 0.012, b.iron)
			b.pole(v3(p.X+s*r, p.Y+t, p.Z+0.04), v3(p.X+s*r, p.Y+t, p.Z+h), 0.012, b.iron)
		}
	}
}

func (b *fwwB) target(p V3, r, a float64) {
	b.m.SetMat(MatBark)
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(a)
	for _, s := range []float64{-1, 1} {
		b.pole(f.P(-0.05, s*r*0.6, 0), f.P(0.02, s*r*0.5, r*2.1), 0.02, b.woodD)
	}
	b.m.SetMat(MatThatch)
	b.m.LatheAxis(f.P(0, 0, r*1.3), f.X, 0.08, [][2]float64{{0, r}, {1, r}}, 10, hexc(0xb89a58), true)
	b.m.SetMat(MatFlat)
	for i, rr := range []float64{0.7, 0.45, 0.2} {
		col := b.pc
		if i == 1 {
			col = hexc(0xe8dcc0)
		}
		b.m.LatheAxis(f.P(0.08+0.002*float64(i), 0, r*1.3), f.X, 0.003, [][2]float64{{0, r * rr}, {1, r * rr}}, 10, col, true)
	}
}

func (b *fwwB) totem(p V3, h float64) {
	b.m.SetMat(MatBark)
	b.ngon(p.X, p.Y, p.Z, h, 0.09, 0.07, 6, 0, b.wood)
	n := 3
	for i := 0; i < n; i++ {
		z := p.Z + h*(0.3+0.25*float64(i))
		f := WorldFrame().At(p.X+0.06, p.Y, z)
		col := ternRGB(i%2 == 0, b.red, b.main)
		b.m.SetMat(MatPaint)
		b.bxF(f, 0.05, 0.1, 0.075, col)
		b.bxF(f.At(0.04, 0, -0.05), 0.03, 0.08, 0.025, col.Scale(0.8))
		b.m.SetMat(MatFlat)
		for _, s := range []float64{-1, 1} {
			b.m.GlowDot(hexc(0xffe060), f.P(0.055, s*0.045, 0.025), 0.016)
			xpcSpike(b.m, f.P(0.06, s*0.06, -0.06), f.P(0.075, s*0.075, -0.0), 0.014, b.bone)
		}
	}
	b.m.SetMat(MatSkin)
	for _, s := range []float64{-1, 1} {
		fwwHorn(b.m, v3(p.X, p.Y+s*0.06, p.Z+h*0.98), v3(0, s, 0.7), v3(0, 0, 1), 0.28, 0.035, b.bone)
	}
}

func (b *fwwB) tusk(a, dir V3, l, w float64) {
	b.m.SetMat(MatSkin)
	dir = dir.Norm()
	bend := v3(-dir.X, -dir.Y, 0).Norm().Mul(0.35).Add(v3(0, 0, 0.1))
	fwwTube(b.m, []V3{a, a.Add(dir.Mul(l * 0.5)).Add(bend.Mul(l * 0.1)), a.Add(dir.Mul(l * 0.85)).Add(bend.Mul(l * 0.35)), a.Add(dir.Mul(l)).Add(bend.Mul(l * 0.65))}, v3(0, 0, 1), w, w, w*0.12, w*0.12, b.bone)
}

func (b *fwwB) ribArch(x, y, w, h, a float64) {
	f := WorldFrame().At(x, y, 0).Yaw(a)
	for _, s := range []float64{-1, 1} {
		b.m.SetMat(MatSkin)
		fwwTube(b.m, []V3{f.P(0, s*w, 0), f.P(0, s*w*1.05, h*0.5), f.P(0, s*w*0.7, h*0.9), f.P(0, s*w*0.12, h)}, f.X, w*0.2, w*0.22, w*0.06, w*0.07, b.bone)
	}
}

func (b *fwwB) warpLamp(p V3, h float64) {
	b.m.SetMat(MatMetal)
	b.pole(p, p.Add(v3(0, 0, h)), 0.018, b.iron)
	b.pole(p.Add(v3(0, 0, h)), p.Add(v3(0.1, 0, h+0.02)), 0.014, b.iron)
	b.m.SetMat(MatCrystal)
	q := p.Add(v3(0.1, 0, h-0.1))
	b.m.LatheAxis(q, v3(0, 0, 1), 0.12, [][2]float64{{0, 0.005}, {0.4, 0.04}, {1, 0.005}}, 5, fwwWarp, true)
	b.m.SetMat(MatFlat)
	b.m.GlowDot(fwwWarp, q.Add(v3(0, 0, 0.05)), 0.05)
}

func (b *fwwB) pipe(pts []V3, r float64, col RGB) {
	b.m.SetMat(MatMetal)
	b.m.SweepF(pts, v3(0, 0, 1), func(_ int, _ float64) [][2]float64 {
		return fwwHex(r*2, r*2)
	}, col, true)
}

func (b *fwwB) glyph(p, n V3, r float64) {
	f := FrameAlong(p, p.Add(n), v3(0, 0, 1))
	b.m.SetMat(MatMetal)
	b.bxF(f, 0.012, r, r, b.gold)
	b.m.SetMat(MatFlat)
	b.m.Face(b.gold.Scale(0.55), f.P(0.014, -r*0.6, r*0.2), f.P(0.014, 0, r*0.7), f.P(0.014, r*0.6, r*0.2), f.P(0.014, r*0.3, -r*0.6), f.P(0.014, -r*0.3, -r*0.6))
	b.m.Face(b.gold.Scale(1.15), f.P(0.016, -r*0.2, 0), f.P(0.016, 0, r*0.25), f.P(0.016, r*0.2, 0), f.P(0.016, 0, -r*0.25))
}

func (b *fwwB) serpent(p, d V3, r float64) {
	f := FrameAlong(p, p.Add(d), v3(0, 0, 1))
	b.m.SetMat(MatCut)
	b.m.LoftF(f, []float64{0, r * 0.8, r * 1.6, r * 2.1}, [][][2]float64{fwwSn(r*0.5, r*0.55), fwwSn(r*0.55, r*0.5), fwwSn(r*0.42, r*0.36), fwwSn(r*0.25, r*0.18)}, b.stone.Scale(1.05), true)
	b.m.LoftF(f.At(0, 0, -r*0.45).Pitch(-0.25), []float64{r * 0.6, r * 1.9}, [][][2]float64{fwwSn(r*0.45, r*0.15), fwwSn(r*0.2, r*0.08)}, b.stone.Scale(0.9), true)
	b.m.SetMat(MatFlat)
	for _, s := range []float64{-1, 1} {
		b.m.GlowDot(b.glow, f.P(r*1.1, s*r*0.45, r*0.3), r*0.12)
		xpcSpike(b.m, f.P(r*0.4, s*r*0.3, r*0.4), f.P(-r*0.3, s*r*0.5, r*1.0), r*0.15, b.gold)
	}
}

func (b *fwwB) maw(f Frame, r float64) {
	b.m.SetMat(MatMetal)
	b.m.LatheAxis(f.O, f.X, 0.03, [][2]float64{{0, r}, {1, r * 0.95}}, 10, b.iron.Scale(1.1), true)
	b.m.SetMat(MatFlat)
	var mouth []V3
	for i := 0; i < 10; i++ {
		a := float64(i) / 10 * 2 * math.Pi
		mouth = append(mouth, f.P(0.032, math.Cos(a)*r*0.7, math.Sin(a)*r*0.45-r*0.05))
	}
	b.m.Face(hexc(0x5a1414), mouth...)
	b.m.SetMat(MatSkin)
	for i := -2; i <= 2; i++ {
		y := float64(i) * r * 0.24
		b.m.Face(b.bone, f.P(0.036, y-r*0.1, r*0.38), f.P(0.036, y+r*0.1, r*0.38), f.P(0.036, y, r*0.05))
		b.m.Face(b.bone, f.P(0.036, y-r*0.1, -r*0.48), f.P(0.036, y+r*0.1, -r*0.48), f.P(0.036, y, -r*0.15))
	}
}

func (b *fwwB) meatRack(p V3, w float64, a float64) {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(a)
	b.m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		b.pole(f.P(0, s*w, 0), f.P(0, s*w, 0.6), 0.025, b.woodD)
	}
	b.pole(f.P(0, -w-0.05, 0.58), f.P(0, w+0.05, 0.58), 0.022, b.woodD)
	b.m.SetMat(MatSkin)
	for i := 0; i < 3; i++ {
		y := (float64(i) - 1) * w * 0.6
		b.m.BevelBox(f.At(0, y, 0.42), 0.05, 0.04, 0.11, 0.025, hexc(0x9a3a2e), hexc(0xb05040))
		b.m.Tube(f.P(0, y, 0.56), f.P(0, y, 0.52), 0.02, 5, b.bone)
	}
}

func (b *fwwB) catapult(p V3, s, a float64) {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(a)
	b.m.SetMat(MatPlank)
	for _, y := range []float64{-1, 1} {
		b.bxF(f.At(0, y*0.14*s, 0.12*s), 0.3*s, 0.03*s, 0.03*s, b.wood)
		b.m.Wheel(Frame{f.O, f.X, f.Y, f.Z}, f.P(0.2*s, y*0.2*s, 0.11*s), 0.11*s, 0.03*s, 8, b.woodD, b.iron)
		b.m.Wheel(Frame{f.O, f.X, f.Y, f.Z}, f.P(-0.2*s, y*0.2*s, 0.11*s), 0.11*s, 0.03*s, 8, b.woodD, b.iron)
		b.m.SetMat(MatBark)
		b.pole(f.P(-0.05*s, y*0.14*s, 0.14*s), f.P(0.02*s, y*0.1*s, 0.42*s), 0.025*s, b.woodD)
		b.m.SetMat(MatPlank)
	}
	b.m.SetMat(MatBark)
	b.pole(f.P(0.15*s, 0, 0.16*s), f.P(-0.3*s, 0, 0.55*s), 0.03*s, b.wood)
	b.m.SetMat(MatPlank)
	b.bxF(f.At(-0.33*s, 0, 0.58*s), 0.06*s, 0.07*s, 0.03*s, b.woodD)
	b.m.SetMat(MatRock)
	b.bxF(f.At(-0.33*s, 0, 0.64*s), 0.05*s, 0.05*s, 0.04*s, b.stone)
}

func (b *fwwB) ratSign(f Frame, r float64) {
	b.m.SetMat(MatMetal)
	b.bxF(f, 0.01, r, r, b.iron)
	b.m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		a := float64(i)*2*math.Pi/3 + math.Pi/2
		c, s := math.Cos(a), math.Sin(a)
		b.m.Face(fwwWarp.Scale(0.8), f.P(0.012, c*r*0.2, s*r*0.2), f.P(0.012, c*r*0.85-s*r*0.25, s*r*0.85+c*r*0.25), f.P(0.012, c*r*0.85+s*r*0.25, s*r*0.85-c*r*0.25))
	}
}

func (b *fwwB) bell(p V3, r float64) {
	b.m.SetMat(MatMetal)
	b.stack(p.X, p.Y, p.Z-r*1.3, 8, 0, b.gold.Mix(fwwRust, 0.35), [2]float64{0, r}, [2]float64{r * 0.2, r * 0.85}, [2]float64{r * 0.9, r * 0.55}, [2]float64{r * 1.25, r * 0.3})
	b.m.SetMat(MatFlat)
	b.ngon(p.X, p.Y, p.Z-r*1.31, 0.005, r*0.8, r*0.8, 8, 0, fwwBlk)
}

func (b *fwwB) flagTop(p V3, h float64) {
	b.m.SetMat(MatBark)
	b.pole(p, p.Add(v3(0, 0, h)), 0.015, b.woodD)
	b.m.SetMat(MatCloth)
	b.m.Face(b.pc, p.Add(v3(0, 0, h*0.95)), p.Add(v3(0, h*0.45, h*0.85)), p.Add(v3(0, h*0.38, h*0.68)), p.Add(v3(0, 0, h*0.6)))
}

func fwwBld(m *Mesh, k BKind, c *SFBCtx) bool {
	b := fwwNewB(m, c)
	ok := fwwBldIcon(b, k) || fwwBldGen(b, k)
	if ok {
		b.pw3Finish(k)
		dwhwBldFit(m, k, c.S)
		pwWildGrow(b, k)
	}
	return ok
}

func (b *fwwB) hallBase(x, y, hx, hy, exu, a float64) float64 {
	if b.v > 0 {
		return b.hallV(x, y, hx, hy, exu, a)
	}
	f := WorldFrame().At(x, y, 0).Yaw(a)
	switch b.fac {
	case fwwFSk:
		b.m.SetMat(MatStone)
		b.bxF(f.At(0, 0, 0.04+exu*0.22), hx, hy, exu*0.22, b.stone)
		b.m.SetMat(MatPlank)
		b.bxF(f.At(0.03, 0.02, 0.04+exu*0.44+exu*0.28).Roll(0.035), hx*1.08, hy*1.08, exu*0.28, b.wood)
		b.m.SetMat(MatBark)
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				b.pole(f.P(sx*hx*0.95, sy*hy, 0.04+exu*0.3), f.P(sx*hx*1.1, sy*hy*1.12, 0.04+exu*0.46), 0.02, b.woodD)
			}
		}
		rh := hy * 1.1
		b.gableR(f.O.X, f.O.Y, 0.04+exu, hx*1.05, hy*1.1, rh, a+0.05, b.roof, MatTile)
		b.door(f.At(hx, 0, 0.04), math.Min(hy*0.3, 0.14), exu*0.38)
		b.ratSign(f.At(hx*1.09, 0, 0.04+exu*0.72), math.Min(0.1, hy*0.3))
		b.warpLamp(f.P(hx+0.06, hy*0.6, 0.04), exu*0.6)
		b.pipe([]V3{f.P(-hx*0.5, -hy*1.08, 0.2), f.P(-hx*0.5, -hy*1.25, exu*0.6), f.P(-hx*0.6, -hy*1.2, exu+rh*0.9)}, 0.03, b.iron)
		b.m.SetMat(MatFlat)
		b.m.GlowDot(fwwWarp, f.P(-hx*0.6, -hy*1.2, exu+rh*0.95), 0.05)
		return 0.04 + exu + rh
	case fwwFLz:
		b.m.SetMat(MatCut)
		b.bxF(f.At(0, 0, 0.06), hx*1.18, hy*1.18, 0.06, b.stone.Scale(0.92))
		b.bxF(f.At(0, 0, 0.12+exu/2), hx, hy, exu/2, b.stone)
		trim := ternRGB(b.age >= 1, b.gold, b.stoneD)
		b.m.SetMat(ternMat(b.age >= 1, MatMetal, MatCut))
		b.bxF(f.At(0, 0, 0.12+exu*0.93), hx*1.04, hy*1.04, exu*0.06, trim)
		b.m.SetMat(MatCut)
		b.bxF(f.At(0, 0, 0.12+exu+0.04), hx*1.12, hy*1.12, 0.04, b.stoneD.Scale(1.15))
		b.bxF(f.At(0, 0, 0.12+exu+0.12), hx*0.8, hy*0.8, 0.05, b.stone)
		b.bxF(f.At(0, 0, 0.12+exu+0.2), hx*0.5, hy*0.5, 0.04, b.stone.Scale(1.05))
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				xpcSpike(b.m, f.P(sx*hx*1.05, sy*hy*1.05, 0.12+exu+0.07), f.P(sx*hx*1.12, sy*hy*1.12, 0.12+exu+0.22), 0.035, b.stone.Scale(1.1))
			}
		}
		dw := math.Min(hy*0.32, 0.15)
		b.m.SetMat(MatFlat)
		b.m.Face(fwwBlk, f.P(hx+0.005, -dw, 0.12), f.P(hx+0.005, dw, 0.12), f.P(hx+0.005, dw*0.45, 0.12+exu*0.72), f.P(hx+0.005, -dw*0.45, 0.12+exu*0.72))
		b.glyph(f.P(hx+0.01, -hy*0.62, 0.12+exu*0.55), f.X, math.Min(0.07, hy*0.18))
		b.glyph(f.P(hx+0.01, hy*0.62, 0.12+exu*0.55), f.X, math.Min(0.07, hy*0.18))
		b.glyph(f.P(0, hy+0.01, 0.12+exu*0.55), f.Y, math.Min(0.08, hx*0.2))
		b.glyph(f.P(0, -hy-0.01, 0.12+exu*0.55), f.Y.Mul(-1), math.Min(0.08, hx*0.2))
		return 0.12 + exu + 0.24
	case fwwFOg:
		r := math.Min(hx, hy) * 1.1
		b.yurt(x, y, r, exu, r*0.85)
		if hx > hy*1.3 {
			f2 := f.P(-hx*0.55, 0, 0)
			b.yurt(f2.X, f2.Y, r*0.7, exu*0.8, r*0.6)
		}
		b.maw(f.At(r*1.03, 0, exu*0.95), math.Min(0.12, r*0.3))
		return exu + r*0.85
	}
	rh := hy * 0.95
	b.hut(x, y, hx, hy, exu, rh, a)
	if b.age >= 2 {
		b.spikeRing(x, y, exu+0.05, math.Max(hx, hy)*0.9, 6, 0.18, b.bone)
	}
	return exu + 0.05 + rh
}

func (b *fwwB) fence(a, c V3, h float64) {
	switch b.fac {
	case fwwFLz:
		d := c.Sub(a)
		f := FrameAlong(a, c, v3(0, 0, 1))
		b.m.SetMat(MatCut)
		b.bxF(f.At(d.Len()/2, 0, h*0.35), d.Len()/2, 0.05, h*0.35, b.stone.Scale(0.95))
		b.bxF(f.At(d.Len()/2, 0, h*0.74), d.Len()/2+0.02, 0.065, h*0.05, b.stoneD.Scale(1.1))
	case fwwFSk:
		b.m.SetMat(MatMetal)
		d := c.Sub(a)
		n := int(d.Len()/0.12) + 1
		for i := 0; i <= n; i++ {
			p := a.Add(d.Mul(float64(i) / float64(n)))
			b.pole(p, p.Add(v3(0.02*math.Sin(float64(i)), 0, h*(0.85+0.15*math.Sin(float64(i)*2.3)))), 0.012, b.iron)
		}
		b.pole(a.Add(v3(0, 0, h*0.7)), c.Add(v3(0, 0, h*0.65)), 0.015, b.iron.Scale(0.8))
		b.m.SetMat(MatBark)
		b.pole(a, a.Add(v3(0, 0, h*1.1)), 0.03, b.woodD)
		b.pole(c, c.Add(v3(0, 0, h*1.1)), 0.03, b.woodD)
	case fwwFOg:
		b.palisade(a, c, h*0.9, 0.04)
		d := c.Sub(a)
		for _, t := range []float64{0.25, 0.75} {
			p := a.Add(d.Mul(t))
			b.tusk(p, v3(-d.Y, d.X, 0.8).Norm(), h*0.9, 0.035)
		}
	default:
		b.palisade(a, c, h, 0.035)
	}
}

func (b *fwwB) pen(x, y, hx, hy, h float64, gap bool) {
	b.fence(v3(x-hx, y-hy, 0.04), v3(x-hx, y+hy, 0.04), h)
	b.fence(v3(x-hx, y-hy, 0.04), v3(x+hx, y-hy, 0.04), h)
	b.fence(v3(x-hx, y+hy, 0.04), v3(x+hx, y+hy, 0.04), h)
	if gap {
		b.fence(v3(x+hx, y-hy, 0.04), v3(x+hx, y-hy*0.35, 0.04), h)
		b.fence(v3(x+hx, y+hy*0.35, 0.04), v3(x+hx, y+hy, 0.04), h)
	} else {
		b.fence(v3(x+hx, y-hy, 0.04), v3(x+hx, y+hy, 0.04), h)
	}
}

func (b *fwwB) towerBody(x, y, r, h float64) V3 {
	switch b.fac {
	case fwwFSk:
		n := int(h/0.4) + 1
		cx, cy, z := b.lean(x, y, 0.04, r, n, h/float64(n), x*3+y)
		b.m.SetMat(MatPlank)
		b.bx(cx, cy, z, r*1.15, r*1.15, 0.05, b.woodD)
		return v3(cx, cy, z+0.05)
	case fwwFLz:
		zt, wt := b.ziggurat(x, y, r*1.25, h*0.75, 4, 0.55, false)
		b.m.SetMat(MatCut)
		b.bx(x, y, zt, wt*0.8, wt*0.8, h*0.25, b.stone.Scale(1.05))
		b.glyph(v3(x+wt*0.8+0.01, y, zt+h*0.14), v3(1, 0, 0), wt*0.35)
		b.glyph(v3(x, y+wt*0.8+0.01, zt+h*0.14), v3(0, 1, 0), wt*0.35)
		b.bx(x, y, zt+h*0.25, wt*1.05, wt*1.05, 0.04, b.stoneD)
		return v3(x, y, zt+h*0.25+0.04)
	case fwwFOg:
		b.m.SetMat(MatRock)
		b.stack(x, y, 0.03, 7, 0.3, b.stone, [2]float64{0, r * 1.2}, [2]float64{h * 0.2, r * 1.05}, [2]float64{h * 0.25, r * 0.9})
		b.m.SetMat(MatBark)
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				b.pole(v3(x+sx*r*0.8, y+sy*r*0.8, h*0.2), v3(x+sx*r*0.65, y+sy*r*0.65, h), 0.06, b.wood)
			}
			b.pole(v3(x+sx*r*0.75, y-r*0.75, h*0.55), v3(x+sx*r*0.7, y+r*0.7, h*0.6), 0.025, b.woodD)
			b.pole(v3(x-r*0.75, y+sx*r*0.75, h*0.58), v3(x+r*0.7, y+sx*r*0.7, h*0.55), 0.025, b.woodD)
		}
		for i := 0; i < 3; i++ {
			a := float64(i)*2*math.Pi/3 + 0.4
			b.tusk(v3(x+math.Cos(a)*r*1.05, y+math.Sin(a)*r*1.05, h*0.2), v3(math.Cos(a)*0.3, math.Sin(a)*0.3, 1), h*0.7, 0.05)
		}
		b.m.SetMat(MatPlank)
		b.bx(x, y, h, r*1.0, r*1.0, 0.05, b.woodD)
		b.m.SetMat(MatCloth)
		b.stack(x, y, h+0.05, 8, math.Pi/8, b.hide, [2]float64{0, r * 1.05}, [2]float64{0.16, r * 1.12})
		b.skull(v3(x+r*1.15, y, h+0.12), 0.05)
		return v3(x, y, h+0.05)
	}
	b.m.SetMat(MatBark)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			b.pole(v3(x+sx*r*1.1, y+sy*r*1.1, 0.03), v3(x+sx*r*0.75, y+sy*r*0.75, h), 0.06, b.wood)
		}
		b.pole(v3(x+sx*r, y-r, h*0.45), v3(x+sx*r*0.85, y+r*0.85, h*0.75), 0.025, b.woodD)
		b.pole(v3(x-r, y+sx*r, h*0.75), v3(x+r*0.85, y+sx*r*0.85, h*0.45), 0.025, b.woodD)
	}
	b.m.SetMat(MatPlank)
	b.bx(x, y, h, r*1.0, r*1.0, 0.05, b.woodD)
	b.m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		b.bxR(x+s*r*0.95, y, h+0.05, 0.02, r*0.95, 0.12, 0.04*s, b.wood)
		b.bxR(x, y+s*r*0.95, h+0.05, r*0.95, 0.02, 0.12, -0.04*s, b.wood)
	}
	b.m.SetMat(MatBark)
	for _, s := range []float64{-0.07, 0.07} {
		b.pole(v3(x+r*1.5, y+s, 0.03), v3(x+r*1.0, y+s, h), 0.015, b.wood)
	}
	for i := 1; i < 6; i++ {
		t := float64(i) / 6
		b.pole(v3(x+r*(1.5-0.5*t), y-0.07, h*t), v3(x+r*(1.5-0.5*t), y+0.07, h*t), 0.01, b.wood)
	}
	b.m.SetMat(MatScrap)
	b.bxR(x+r*0.98, y+r*0.2, h+0.08, 0.012, r*0.4, 0.1, 0.1, fwwRust)
	b.skull(v3(x+r*1.0, y-r*0.4, h+0.14), 0.04)
	return v3(x, y, h+0.05)
}

func fwwBldGen(b *fwwB, k BKind) bool {
	s := b.s
	A := float64(b.age)
	b.ground(s * 0.48)
	b.v = fwwHallV[k]
	switch k {
	case BHouse:
		top := b.hall(-s*0.05, 0, s*0.26, s*0.2, 0.42+0.03*A, 0)
		b.barrel(v3(s*0.26, s*0.25, 0.04), 0.07, 0.16)
		b.brazier(v3(s*0.3, -s*0.25, 0.04), 0.06)
		b.logs(v3(-s*0.3, -s*0.3, 0.04), s*0.2, 2, 0.6)
		if b.age >= 1 {
			b.flagTop(v3(-s*0.05, 0, top), 0.25)
		}
		if b.age >= 2 {
			b.crate(v3(s*0.22, s*0.08, 0.04), 0.06, 0.4)
			b.sacks(v3(-s*0.32, s*0.3, 0.04), 3, 0.05, b.hide)
		}
	case BLumber:
		b.hall(-s*0.15, -s*0.1, s*0.2, s*0.17, 0.4, 0)
		b.logs(v3(s*0.15, s*0.2, 0.04), s*0.45, 3, 0.1)
		b.m.SetMat(MatBark)
		b.ngon(s*0.25, -s*0.18, 0.04, 0.12, 0.09, 0.09, 8, 0, b.wood)
		b.m.SetMat(MatMetal)
		fwwAxe(b.m, FrameAlong(v3(s*0.25, -s*0.18, 0.16), v3(s*0.3, -s*0.1, 0.5), v3(1, 0, 0)), 0.3, 0.07, false, b.iron, b.woodD)
		if b.age >= 1 {
			b.logs(v3(-s*0.25, s*0.28, 0.04), s*0.3, 2, -0.2)
		}
		if b.age >= 2 {
			b.banner(v3(-s*0.38, -s*0.36, 0.04), 0.8, 0.22, b.icon())
		}
	case BMining:
		b.mineMouth(-s*0.15, 0, s*0.28)
		b.ore(v3(s*0.22, s*0.2, 0.04), 0.14, b.stone, ternRGB(b.fac == fwwFSk, fwwWarp, b.acc))
		b.ore(v3(s*0.25, -s*0.2, 0.04), 0.1, b.stone, b.acc)
		b.cart(v3(s*0.12, 0, 0.04), 0.18, 0.2)
		if b.age >= 2 {
			b.brazier(v3(s*0.02, s*0.33, 0.04), 0.06)
		}
	case BMill:
		top := b.hall(-s*0.08, -s*0.05, s*0.24, s*0.2, 0.46, 0)
		b.sacks(v3(s*0.24, s*0.22, 0.04), 5, 0.06, b.hide.Scale(1.1))
		b.barrel(v3(s*0.28, -s*0.25, 0.04), 0.07, 0.16)
		b.barrel(v3(s*0.18, -s*0.3, 0.04), 0.07, 0.16)
		if b.age >= 1 {
			b.flagTop(v3(-s*0.08, -s*0.05, top), 0.25)
		}
	case BFarm:
		b.farm()
	case BDock:
		b.dock()
	case BBarracks:
		top := b.hall(-s*0.12, -s*0.04, s*0.27, s*0.22, 0.55+0.04*A, 0)
		b.weaponRack(v3(s*0.25, s*0.27, 0.04), 0.25, 0)
		b.dummy(v3(s*0.25, -s*0.05, 0.04))
		b.dummy(v3(s*0.33, -s*0.22, 0.04))
		b.fence(v3(s*0.4, -s*0.4, 0.04), v3(s*0.4, s*0.15, 0.04), 0.32)
		b.banner(v3(-s*0.38, s*0.32, 0.04), 0.95+0.1*A, 0.25, b.icon())
		if b.age >= 1 {
			b.flagTop(v3(-s*0.12, -s*0.04, top), 0.3)
		}
		if b.age >= 2 {
			b.brazier(v3(s*0.1, s*0.38, 0.04), 0.07)
		}
	case BArchery:
		b.hall(-s*0.18, s*0.1, s*0.22, s*0.2, 0.5+0.03*A, 0)
		for i := 0; i < 3; i++ {
			b.target(v3(s*0.32, -s*0.3+float64(i)*s*0.2, 0.04), 0.1, math.Pi)
		}
		b.weaponRack(v3(s*0.05, -s*0.32, 0.04), 0.2, 0.3)
		b.banner(v3(-s*0.38, -s*0.3, 0.04), 0.9, 0.22, b.icon())
		if b.age >= 2 {
			b.barrel(v3(s*0.05, s*0.32, 0.04), 0.06, 0.15)
		}
	case BStable, BNursery:
		b.hall(-s*0.22, -s*0.18, s*0.18, s*0.16, 0.45, 0)
		b.pen(s*0.12, s*0.08, s*0.3, s*0.3, 0.3, true)
		b.trough(v3(s*0.1, s*0.2, 0.04), 0.18)
		if k == BStable {
			b.cage(v3(-s*0.28, s*0.25, 0.04), 0.12, 0.26)
			b.archGate(s*0.42, s*0.08, 0.6)
		} else {
			b.sacks(v3(-s*0.3, s*0.28, 0.04), 3, 0.05, b.hide)
		}
		if b.age >= 2 {
			b.banner(v3(-s*0.4, -s*0.4, 0.04), 0.8, 0.2, b.icon())
		}
	case BBlacksmith:
		b.hall(-s*0.15, -s*0.12, s*0.22, s*0.2, 0.48+0.03*A, 0)
		b.forge(s*0.22, s*0.18, 0.14, 0.75+0.1*A)
		b.anvil(v3(s*0.25, -s*0.15, 0.04), 1.1)
		b.weaponRack(v3(-s*0.1, s*0.32, 0.04), 0.22, 0)
		b.barrel(v3(s*0.05, s*0.35, 0.04), 0.07, 0.15)
		if b.age >= 2 {
			b.ore(v3(s*0.35, -s*0.35, 0.04), 0.09, b.iron, b.metal)
		}
	case BMarket:
		b.market()
	case BMonastery:
		b.temple()
	case BUniversity:
		b.lore()
	case BSiege:
		b.workshop()
	case BAirbase:
		b.nest()
	case BSpecA:
		top := b.hall(-s*0.08, 0, s*0.3, s*0.24, 0.65+0.05*A, 0)
		for i := -1; i <= 1; i++ {
			b.banner(v3(s*0.32, float64(i)*s*0.18, 0.04), 1.0+0.15*float64(1-fwwAbsI(i)), 0.2, [...]int{1, 3, 4, 2}[(b.fac+i+4)%4])
		}
		b.weaponRack(v3(-s*0.3, s*0.34, 0.04), 0.25, 0)
		b.brazier(v3(s*0.2, -s*0.35, 0.04), 0.07)
		b.brazier(v3(s*0.2, s*0.35, 0.04), 0.07)
		b.flagTop(v3(-s*0.08, 0, top), 0.35)
	case BSpecB:
		b.monsterPit()
	case BTech:
		b.arcane(true)
	case BShieldGen:
		b.ward()
	case BPowerGen:
		b.arcane(false)
	default:
		top := b.hall(0, 0, s*0.25, s*0.2, 0.5, 0)
		b.flagTop(v3(0, 0, top), 0.3)
	}
	return true
}

func fwwAbsI(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

func (b *fwwB) mineMouth(x, y, r float64) {
	b.m.SetMat(MatRock)
	b.stack(x-r*0.3, y, 0.03, 7, 0.2, b.stone.Scale(0.85), [2]float64{0, r * 1.04}, [2]float64{r * 0.6, r * 0.9}, [2]float64{r * 0.95, r * 0.3})
	f := WorldFrame().At(x+r*0.55, y, 0.04)
	b.m.SetMat(MatFlat)
	b.m.Face(fwwBlk, f.P(0.02, -r*0.32, 0), f.P(0.02, r*0.32, 0), f.P(0.02, r*0.25, r*0.55), f.P(0.02, -r*0.25, r*0.55))
	b.m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		b.pole(f.P(0.04, s*r*0.34, 0), f.P(0.04, s*r*0.3, r*0.6), 0.035, b.woodD)
	}
	b.pole(f.P(0.04, -r*0.42, r*0.6), f.P(0.04, r*0.42, r*0.6), 0.04, b.woodD)
	switch b.fac {
	case fwwFSk:
		b.warpLamp(f.P(0.1, r*0.45, 0), 0.45)
		b.ratSign(f.At(0.06, 0, r*0.75), 0.08)
	case fwwFLz:
		b.glyph(f.P(0.06, 0, r*0.72), v3(1, 0, 0), 0.07)
	case fwwFOg:
		b.tusk(f.P(0.05, -r*0.4, 0), v3(0.3, 0.2, 1), r*0.8, 0.04)
		b.tusk(f.P(0.05, r*0.4, 0), v3(0.3, -0.2, 1), r*0.8, 0.04)
	default:
		b.skull(f.P(0.08, 0, r*0.68), 0.05)
	}
	b.m.SetMat(MatPlank)
	b.m.BevelBox(f.At(0.2, 0, r*0.72).Pitch(-0.25), 0.22, r*0.5, 0.015, 0.006, b.woodD.Scale(1.1), b.wood)
	b.m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		b.pole(f.P(0.38, s*r*0.42, 0), f.P(0.38, s*r*0.42, r*0.62), 0.025, b.woodD)
	}
	w := f.At(-r*0.2, r*0.95, 0)
	for _, s := range []float64{-1, 1} {
		b.pole(w.P(s*0.18, -0.08, 0), w.P(0, 0, 0.7), 0.025, b.wood)
		b.pole(w.P(s*0.18, 0.08, 0), w.P(0, 0, 0.7), 0.025, b.wood)
	}
	b.pole(w.P(0, -0.12, 0.66), w.P(0, 0.12, 0.66), 0.02, b.woodD)
	b.m.SetMat(MatFlat)
	b.m.Tube(w.P(0, 0, 0.66), w.P(0, 0, 0.28), 0.005, 3, b.woodD)
	b.barrel(w.P(0, 0, 0.16), 0.05, 0.12)
	b.hall(x-r*0.2, y-r*1.05, r*0.32, r*0.26, 0.38, 0)
	b.crate(f.P(r*0.5, -r*0.7, 0), 0.06, 0.4)
	b.m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		b.pole(f.P(0.02, s*0.06, 0.01), f.P(r*1.2, s*0.06, 0.01), 0.008, b.iron)
	}
	b.mine2(x, y, r)
}

func (b *fwwB) cart(p V3, l, a float64) {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(a)
	b.m.SetMat(MatPlank)
	b.m.Extrude(Frame{f.O, f.X, f.Y, f.Z}, [][2]float64{{-l / 2, 0.08}, {l / 2, 0.08}, {l * 0.6, 0.2}, {-l * 0.6, 0.2}}, -l*0.3, l*0.3, 0.008, b.wood, b.wood.Scale(1.1))
	for _, s := range []float64{-1, 1} {
		b.m.Wheel(f, f.P(0, s*l*0.32, 0.07), 0.07, 0.025, 8, b.woodD, b.iron)
	}
	b.m.SetMat(MatRock)
	b.bxF(f.At(0, 0, 0.21), l*0.4, l*0.22, 0.03, b.stone)
}

func (b *fwwB) weaponRack(p V3, w, a float64) {
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(a)
	b.m.SetMat(MatBark)
	for _, s := range []float64{-1, 1} {
		b.pole(f.P(0, s*w, 0), f.P(0, s*w, 0.4), 0.02, b.woodD)
	}
	b.pole(f.P(0, -w, 0.35), f.P(0, w, 0.35), 0.018, b.woodD)
	b.pole(f.P(0.02, -w, 0.1), f.P(0.02, w, 0.1), 0.015, b.woodD)
	for i := 0; i < 4; i++ {
		y := -w*0.75 + float64(i)*w*0.5
		W := FrameAlong(f.P(0.03, y, 0.05), f.P(0.06, y, 0.6), v3(1, 0, 0))
		if i%2 == 0 {
			fwwSpear(b.m, W, 0.5, b.wood, b.iron)
		} else {
			fwwAxe(b.m, W, 0.4, 0.06, false, b.iron, b.woodD)
		}
	}
}

func (b *fwwB) dummy(p V3) {
	b.m.SetMat(MatBark)
	b.pole(p, p.Add(v3(0, 0, 0.5)), 0.02, b.woodD)
	b.pole(p.Add(v3(0, -0.12, 0.38)), p.Add(v3(0, 0.12, 0.38)), 0.016, b.woodD)
	b.m.SetMat(MatThatch)
	b.m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+0.33), 0.05, 0.07, 0.1, 0.03, hexc(0xb89a58), hexc(0xc8aa68))
	b.m.SetMat(MatMetal)
	b.stack(p.X, p.Y, p.Z+0.45, 6, 0, b.iron, [2]float64{0, 0.055}, [2]float64{0.05, 0.05}, [2]float64{0.08, 0.02})
}

func (b *fwwB) trough(p V3, l float64) {
	b.m.SetMat(MatPlank)
	b.m.Extrude(WorldFrame().At(p.X, p.Y, p.Z), [][2]float64{{-l / 2, 0}, {l / 2, 0}, {l/2 + 0.03, 0.09}, {-l/2 - 0.03, 0.09}}, -0.05, 0.05, 0.008, b.woodD, b.wood)
	b.m.SetMat(MatFlat)
	b.m.Face(hexc(0x4a5a3a), v3(p.X-l/2, p.Y-0.04, p.Z+0.085), v3(p.X+l/2, p.Y-0.04, p.Z+0.085), v3(p.X+l/2, p.Y+0.04, p.Z+0.085), v3(p.X-l/2, p.Y+0.04, p.Z+0.085))
}

func (b *fwwB) archGate(x, y, h float64) {
	switch b.fac {
	case fwwFLz:
		b.m.SetMat(MatCut)
		for _, s := range []float64{-1, 1} {
			b.bx(x, y+s*0.16, 0.04, 0.06, 0.06, h, b.stone)
		}
		b.bx(x, y, 0.04+h, 0.08, 0.26, 0.07, b.stoneD.Scale(1.1))
		b.glyph(v3(x+0.08, y, 0.04+h+0.035), v3(1, 0, 0), 0.05)
	case fwwFSk:
		b.m.SetMat(MatMetal)
		for _, s := range []float64{-1, 1} {
			b.pole(v3(x, y+s*0.16, 0.04), v3(x, y+s*0.15, 0.04+h), 0.025, b.iron)
		}
		b.pole(v3(x, y-0.2, 0.04+h), v3(x, y+0.2, 0.04+h*0.95), 0.025, b.iron)
		b.ratSign(WorldFrame().At(x+0.03, y, 0.04+h*0.85), 0.07)
	default:
		b.ribArch(x, y, 0.18, h, 0)
		if b.fac == fwwFGs {
			b.skull(v3(x+0.02, y, 0.04+h+0.02), 0.045)
		}
	}
}

func (b *fwwB) farm() {
	s := b.s
	b.m.SetMat(MatGround)
	soil := hexc(0x5a4632)
	b.bx(0, 0, 0.02, s*0.45, s*0.45, 0.04, soil)
	if b.fac == fwwFLz {
		b.m.SetMat(MatCut)
		b.bx(0, 0, 0.05, s*0.46, s*0.46, 0.06, b.stone.Scale(0.9))
		b.bx(-s*0.1, 0, 0.11, s*0.34, s*0.4, 0.06, b.stone.Scale(0.95))
	}
	z0 := 0.07
	if b.fac == fwwFLz {
		z0 = 0.17
	}
	rows := 5
	for j := 0; j < rows; j++ {
		y := -s*0.36 + float64(j)*s*0.18
		b.m.SetMat(MatGround)
		b.m.Extrude(Frame{v3(0, y, z0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.06, 0}, {0.06, 0}, {0.03, 0.04}, {-0.03, 0.04}}, -s*0.38, s*0.3, 0.005, soil.Scale(1.15), soil.Scale(1.2))
		for i := 0; i < 5; i++ {
			x := -s*0.32 + float64(i)*s*0.15
			p := v3(x, y, z0+0.04)
			switch b.fac {
			case fwwFSk:
				b.m.SetMat(MatSkin)
				b.pole(p, p.Add(v3(0, 0, 0.1)), 0.015, hexc(0xc8c0a0))
				b.stack(p.X, p.Y, p.Z+0.09, 6, 0, hexc(0x6a8a4a), [2]float64{0, 0.07}, [2]float64{0.04, 0.05}, [2]float64{0.06, 0.01})
				if (i+j)%3 == 0 {
					b.m.SetMat(MatFlat)
					b.m.GlowDot(fwwWarp.Scale(0.8), p.Add(v3(0, 0, 0.14)), 0.025)
				}
			case fwwFLz:
				b.m.SetMat(MatLeaf)
				b.pole(p, p.Add(v3(0, 0, 0.26)), 0.012, hexc(0x5a8a3a))
				for q := 0; q < 3; q++ {
					a := float64(q)*2.1 + float64(i)
					b.m.Face(hexc(0x6a9a42), p.Add(v3(0, 0, 0.08+0.06*float64(q))), p.Add(v3(math.Cos(a)*0.1, math.Sin(a)*0.1, 0.16+0.06*float64(q))), p.Add(v3(math.Cos(a+0.3)*0.04, math.Sin(a+0.3)*0.04, 0.1+0.06*float64(q))))
				}
				b.m.SetMat(MatPaint)
				b.bx(p.X+0.015, p.Y, p.Z+0.14, 0.012, 0.012, 0.06, hexc(0xe0c040))
			case fwwFOg:
				b.m.SetMat(MatLeaf)
				for q := 0; q < 3; q++ {
					a := float64(q)*2.1 + float64(i*j)
					xpcSpike(b.m, p.Add(v3(math.Cos(a)*0.02, math.Sin(a)*0.02, 0)), p.Add(v3(math.Cos(a)*0.06, math.Sin(a)*0.06, 0.12)), 0.02, hexc(0x8a9a52))
				}
			default:
				b.m.SetMat(MatLeaf)
				if (i+j)%2 == 0 {
					b.stack(p.X, p.Y, p.Z, 6, float64(i), hexc(0x6a9442), [2]float64{0, 0.05}, [2]float64{0.04, 0.075}, [2]float64{0.08, 0.03})
				} else {
					b.m.SetMat(MatSkin)
					b.pole(p, p.Add(v3(0, 0, 0.07)), 0.014, hexc(0xd8d0b0))
					b.stack(p.X, p.Y, p.Z+0.06, 6, 0, hexc(0xa83a2a), [2]float64{0, 0.06}, [2]float64{0.04, 0.045}, [2]float64{0.055, 0.01})
				}
			}
		}
	}
	if b.age >= 2 {
		b.v = 3
		b.hall(-s*0.36, s*0.36, s*0.09, s*0.08, 0.3, 0)
		b.v = 0
	}
	switch b.fac {
	case fwwFOg:
		b.m.SetMat(MatThatch)
		b.stack(s*0.34, s*0.32, 0.04, 8, 0, hexc(0xc0a060), [2]float64{0, 0.14}, [2]float64{0.18, 0.12}, [2]float64{0.26, 0.02})
	case fwwFLz:
		if b.age >= 1 {
			b.serpent(v3(s*0.4, -s*0.4, 0.11), v3(1, -1, 0), 0.08)
		}
	default:
		if b.age >= 3 {
			b.dummy(v3(s*0.38, s*0.38, 0.04))
		}
	}
	pw3Farm(b.m, pw3StyFor(b.c.F.Key, b.pc, b.glow), s, b.age, false, b.fac == fwwFOg || b.fac == fwwFLz, ternF(b.fac == fwwFLz, 0.11, 0.06))
	if b.age >= 1 {
		b.barrel(v3(s*0.4, -s*0.3, 0.04), 0.06, 0.14)
	}
}

func (b *fwwB) dock() {
	s := b.s
	b.m.SetMat(MatPlank)
	b.bx(s*0.08, 0, 0.12, s*0.38, s*0.36, 0.05, b.wood.Scale(1.05))
	b.m.SetMat(MatBark)
	for _, x := range []float64{-s * 0.25, s * 0.08, s * 0.42} {
		for _, y := range []float64{-s * 0.34, 0, s * 0.34} {
			b.pole(v3(x, y, -0.2), v3(x, y, 0.25), 0.04, b.woodD)
		}
	}
	b.m.SetMat(MatPlank)
	for i := 0; i < 6; i++ {
		x := -s*0.28 + float64(i)*s*0.13
		b.m.SetMat(MatFlat)
		b.m.Face(b.woodD.Scale(0.7), v3(x, -s*0.36, 0.171), v3(x+0.01, -s*0.36, 0.171), v3(x+0.01, s*0.36, 0.171), v3(x, s*0.36, 0.171))
	}
	top := b.hall(-s*0.3, -s*0.15, s*0.15, s*0.18, 0.42, 0)
	b.crate(v3(s*0.05, s*0.2, 0.17), 0.07, 0.3)
	b.crate(v3(s*0.12, s*0.27, 0.17), 0.05, 0.9)
	b.barrel(v3(-s*0.05, s*0.28, 0.17), 0.06, 0.15)
	b.m.SetMat(MatBark)
	b.pole(v3(s*0.35, -s*0.28, 0.17), v3(s*0.35, -s*0.28, 0.95), 0.035, b.wood)
	b.pole(v3(s*0.35, -s*0.28, 0.9), v3(s*0.5, -s*0.05, 0.85), 0.03, b.wood)
	b.m.SetMat(MatFlat)
	b.m.Tube(v3(s*0.5, -s*0.05, 0.85), v3(s*0.5, -s*0.05, 0.45), 0.006, 4, b.woodD)
	b.crate(v3(s*0.5, -s*0.05, 0.37), 0.045, 0)
	if b.age >= 1 {
		b.flagTop(v3(-s*0.3, -s*0.15, top), 0.25)
	}
	if b.fac == fwwFSk {
		b.warpLamp(v3(s*0.4, s*0.3, 0.17), 0.4)
	} else {
		b.brazier(v3(s*0.4, s*0.3, 0.17), 0.05)
	}
}

func (b *fwwB) market() {
	s := b.s
	for i, p := range [][3]float64{{-0.2, -0.22, 0.2}, {0.2, -0.2, -0.3}, {-0.1, 0.24, 1.6}} {
		b.stall(s*p[0], s*p[1], p[2], i)
	}
	b.sacks(v3(s*0.3, s*0.28, 0.04), 5, 0.06, b.hide.Scale(1.1))
	b.crate(v3(s*0.12, s*0.05, 0.04), 0.07, 0.3)
	b.v = 1
	b.hall(-s*0.34, -s*0.05, s*0.1, s*0.14, 0.42, 0)
	b.v = 0
	b.barrel(v3(-s*0.25, s*0.38, 0.04), 0.06, 0.15)
	b.barrel(v3(-s*0.18, s*0.4, 0.04), 0.06, 0.15)
	b.barrel(v3(s*0.38, -s*0.38, 0.04), 0.07, 0.16)
	switch b.fac {
	case fwwFLz:
		b.ziggurat(s*0.05, s*0.04, 0.22, 0.32, 3, 0.5, false)
		b.m.SetMat(MatFlat)
		b.m.GlowDot(b.glow, v3(s*0.05, s*0.04, 0.4), 0.06)
	case fwwFOg:
		b.cauldron(v3(s*0.05, s*0.05, 0.04), 0.15)
	case fwwFSk:
		b.warpLamp(v3(s*0.05, s*0.04, 0.04), 0.7)
		b.cage(v3(s*0.32, s*0.02, 0.04), 0.08, 0.2)
	default:
		b.totem(v3(s*0.05, s*0.04, 0.04), 0.9)
	}
	if b.age >= 2 {
		b.banner(v3(-s*0.4, s*0.4, 0.04), 1.0, 0.22, b.icon())
	}
}

func (b *fwwB) stall(x, y, a float64, i int) {
	sub := NewMesh()
	sub.ZBuf = true
	o := b.m
	b.m = sub
	defer func() {
		sub.Transform(func(p V3) V3 {
			return v3(x+(p.X-x)*1.6, y+(p.Y-y)*1.6, p.Z*1.6)
		})
		o.Parts = append(o.Parts, sub.Parts...)
		b.m = o
	}()
	f := WorldFrame().At(x, y, 0.04).Yaw(a)
	if b.pwStall(f, i) {
		return
	}
	b.m.SetMat(MatBark)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			b.pole(f.P(sx*0.2, sy*0.15, 0), f.P(sx*0.2, sy*0.15, 0.42+0.04*sx), 0.018, b.woodD)
		}
	}
	b.m.SetMat(MatPlank)
	b.bxF(f.At(0.05, 0, 0.17), 0.08, 0.15, 0.04, b.wood)
	b.m.SetMat(MatCloth)
	col := ternRGB(i%2 == 0, b.pc, b.pc.Mix(b.hide, 0.4))
	b.m.Face(col, f.P(-0.24, -0.19, 0.38), f.P(-0.24, 0.19, 0.38), f.P(0.25, 0.19, 0.48), f.P(0.25, -0.19, 0.48))
	b.m.Face(col.Scale(0.8), f.P(0.25, -0.19, 0.48), f.P(0.25, 0.19, 0.48), f.P(0.28, 0.19, 0.4), f.P(0.28, -0.19, 0.4))
	b.m.SetMat(MatPaint)
	goods := []RGB{hexc(0xc8a040), hexc(0x9a3a2a), b.acc}
	for j := 0; j < 3; j++ {
		b.bxF(f.At(0.05, -0.1+float64(j)*0.1, 0.23), 0.03, 0.03, 0.025, goods[(i+j)%3])
	}
}

func (b *fwwB) temple() {
	s := b.s
	A := float64(b.age)
	switch b.fac {
	case fwwFLz:
		zt, wt := b.ziggurat(-s*0.05, 0, s*0.33, 0.7+0.08*A, 4, 0.45, true)
		b.shrine(-s*0.05, 0, zt, wt*0.75, 0.42)
	case fwwFSk:
		top := b.hall(-s*0.12, 0, s*0.25, s*0.2, 0.55+0.05*A, 0)
		_ = top
		cx, cy, z := b.lean(s*0.25, s*0.25, 0.04, 0.11, 3, 0.32, 1.3)
		b.tinRoof(cx, cy, z, 0.11, 0.3, 0.2)
		b.bell(v3(cx, cy, z-0.04), 0.06)
		for _, y := range []float64{-s * 0.3, s * 0.05} {
			p := v3(s*0.3, y, 0.04)
			b.m.SetMat(MatBark)
			b.pole(p, p.Add(v3(0, 0, 0.55)), 0.02, b.woodD)
			b.m.SetMat(MatMetal)
			b.m.Tube(p.Add(v3(0, 0, 0.55)), p.Add(v3(0.08, 0, 0.35)), 0.005, 4, b.iron)
			b.stack(p.X+0.08, p.Y, p.Z+0.24, 6, 0, b.iron, [2]float64{0, 0.03}, [2]float64{0.05, 0.05}, [2]float64{0.1, 0.02})
			b.m.SetMat(MatFlat)
			b.m.GlowDot(hexc(0x9adf40), p.Add(v3(0.08, 0, 0.3)), 0.05)
		}
	case fwwFOg:
		b.hall(-s*0.15, -s*0.1, s*0.22, s*0.2, 0.5, 0)
		b.cauldron(v3(s*0.2, s*0.15, 0.04), 0.22+0.02*A)
		b.meatRack(v3(-s*0.25, s*0.3, 0.04), 0.2, 0)
		b.meatRack(v3(s*0.3, -s*0.25, 0.04), 0.16, 1.2)
		b.m.SetMat(MatSkin)
		b.skull(v3(s*0.38, s*0.38, 0.1), 0.07)
	default:
		n := 6 + b.age
		for i := 0; i < n; i++ {
			a := float64(i) / float64(n) * 2 * math.Pi
			p := v3(s*0.08+math.Cos(a)*s*0.3, math.Sin(a)*s*0.3, 0.04)
			b.m.SetMat(MatRock)
			b.m.BevelBox(WorldFrame().At(p.X, p.Y, 0.04+0.3).Yaw(a).Roll(0.1*math.Sin(a*3)), 0.07, 0.05, 0.3, 0.03, b.stone, b.stone.Scale(1.1))
			b.m.SetMat(MatFlat)
			b.m.GlowDot(b.glow, p.Add(v3(math.Cos(a)*0.06, math.Sin(a)*0.06, 0.5)), 0.025)
		}
		b.m.SetMat(MatRock)
		b.ngon(s*0.08, 0, 0.04, 0.12, 0.2, 0.17, 8, 0, b.stoneD)
		b.m.SetMat(MatCrystal)
		b.m.LatheAxis(v3(s*0.08, 0, 0.16), v3(0, 0, 1), 0.45, [][2]float64{{0, 0.12}, {0.5, 0.07}, {1, 0}}, 6, b.glow, true)
		b.m.SetMat(MatFlat)
		b.m.GlowDot(b.glow, v3(s*0.08, 0, 0.35), 0.14)
		b.hut(-s*0.33, -s*0.28, 0.16, 0.13, 0.32, 0.18, 0.6)
		b.totem(v3(-s*0.35, s*0.32, 0.04), 0.85)
	}
	if b.age >= 1 {
		b.brazier(v3(s*0.4, -s*0.4, 0.04), 0.06)
	}
}

func (b *fwwB) lore() {
	s := b.s
	switch b.fac {
	case fwwFLz:
		zt, wt := b.ziggurat(-s*0.1, -s*0.05, s*0.3, 0.6, 3, 0.55, true)
		b.m.SetMat(MatCut)
		b.ngon(-s*0.1, -s*0.05, zt, 0.06, wt*0.8, wt*0.8, 8, 0, b.stoneD)
		b.m.SetMat(MatMetal)
		c := v3(-s*0.1, -s*0.05, zt+0.35)
		b.m.Torus(c, v3(1, 0, 0), 0.24, 0.015, 14, 4, b.gold)
		b.m.Torus(c, v3(0.5, 0.86, 0.3).Norm(), 0.2, 0.013, 14, 4, b.gold)
		b.m.SetMat(MatFlat)
		b.m.GlowDot(b.glow, c, 0.07)
		for _, y := range []float64{-s * 0.35, s * 0.35} {
			b.m.SetMat(MatCut)
			b.bx(s*0.3, y, 0.04, 0.06, 0.06, 0.5, b.stone)
			b.glyph(v3(s*0.36+0.01, y, 0.38), v3(1, 0, 0), 0.04)
		}
	case fwwFSk:
		b.hall(-s*0.15, -s*0.1, s*0.22, s*0.2, 0.5, 0)
		cx, cy, z := b.lean(s*0.22, s*0.2, 0.04, 0.12, 3, 0.35, 2.2)
		b.m.SetMat(MatMetal)
		b.stack(cx, cy, z, 8, 0, b.iron, [2]float64{0, 0.14}, [2]float64{0.1, 0.12}, [2]float64{0.18, 0.05})
		b.m.SetMat(MatCrystal)
		b.m.LatheAxis(v3(cx, cy, z+0.18), v3(0, 0, 1), 0.3, [][2]float64{{0, 0.06}, {0.5, 0.04}, {1, 0}}, 5, fwwWarp, true)
		b.m.SetMat(MatFlat)
		b.m.GlowDot(fwwWarp, v3(cx, cy, z+0.28), 0.1)
		b.pipe([]V3{v3(-s*0.05, -s*0.1, 0.4), v3(s*0.1, s*0.05, 0.6), v3(cx, cy, z*0.7)}, 0.025, fwwBrass)
		b.barrel(v3(s*0.3, -s*0.3, 0.04), 0.07, 0.16)
	case fwwFOg:
		b.hall(-s*0.1, 0, s*0.24, s*0.24, 0.5, 0)
		for i := 0; i < 5; i++ {
			a := float64(i)/5*2*math.Pi + 0.3
			b.tusk(v3(s*0.05+math.Cos(a)*s*0.38, math.Sin(a)*s*0.38, 0.04), v3(-math.Cos(a)*0.2, -math.Sin(a)*0.2, 1), 0.55, 0.05)
		}
		b.skull(v3(s*0.32, s*0.3, 0.1), 0.06)
	default:
		top := b.hall(-s*0.1, -s*0.05, s*0.26, s*0.2, 0.5, 0)
		for i := 0; i < 5; i++ {
			a := float64(i) * 1.3
			b.skull(v3(s*0.28+math.Cos(a)*0.08*float64(i%3), s*0.25+math.Sin(a)*0.08*float64(i%3), 0.08+0.07*float64(i/3)), 0.05)
		}
		b.totem(v3(s*0.3, -s*0.3, 0.04), 0.95)
		b.flagTop(v3(-s*0.1, -s*0.05, top), 0.3)
	}
}

func (b *fwwB) workshop() {
	s := b.s
	f := WorldFrame().At(-s*0.1, -s*0.05, 0.04)
	b.m.SetMat(MatBark)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			b.pole(f.P(sx*s*0.28, sy*s*0.22, 0), f.P(sx*s*0.28, sy*s*0.22, 0.7), 0.04, b.wood)
		}
	}
	rm := MatThatch
	switch b.fac {
	case fwwFSk:
		rm = MatTile
	case fwwFLz:
		rm = MatThatch
	case fwwFOg:
		rm = MatFur
	}
	b.gable(f.O.X, f.O.Y, 0.72, s*0.3, s*0.25, 0.4, b.roof, rm)
	b.m.SetMat(MatPlank)
	b.bxF(f.At(-s*0.28, 0, 0.3), 0.025, s*0.22, 0.3, b.wood)
	b.bxF(f.At(0, s*0.22, 0.2), s*0.28, 0.025, 0.2, b.wood.Scale(0.95))
	for i := 0; i < 3; i++ {
		W := FrameAlong(f.P(-s*0.25, -s*0.1+float64(i)*s*0.1, 0.25), f.P(-s*0.24, -s*0.1+float64(i)*s*0.1, 0.65), v3(1, 0, 0))
		fwwAxe(b.m, W, 0.35, 0.06, i == 1, b.iron, b.woodD)
	}
	b.catapult(v3(-s*0.08, -s*0.05, 0.04), 2.4, 0.3)
	b.logs(v3(s*0.3, s*0.3, 0.04), s*0.3, 2, 0.4)
	b.m.Wheel(WorldFrame().Yaw(0.6), v3(s*0.35, -s*0.32, 0.17), 0.13, 0.04, 10, b.woodD, b.iron)
	b.anvil(v3(s*0.25, s*0.02, 0.04), 1)
	switch b.fac {
	case fwwFSk:
		b.warpLamp(v3(s*0.4, s*0.05, 0.04), 0.5)
		b.pipe([]V3{v3(-s*0.38, s*0.2, 0.1), v3(-s*0.4, s*0.25, 0.8), v3(-s*0.35, s*0.2, 1.15)}, 0.035, b.iron)
	case fwwFLz:
		b.m.SetMat(MatCrystal)
		b.m.LatheAxis(v3(s*0.38, s*0.1, 0.04), v3(0, 0, 1), 0.5, [][2]float64{{0, 0.08}, {0.6, 0.06}, {1, 0}}, 6, b.glow, true)
	case fwwFOg:
		b.forge(s*0.38, s*0.1, 0.12, 0.6)
	default:
		b.banner(v3(s*0.4, s*0.12, 0.04), 1.0, 0.22, b.icon())
	}
	b.workshop2()
}

func (b *fwwB) nest() {
	s := b.s
	A := float64(b.age)
	if b.fac == fwwFSk {
		cx, cy, z := b.lean(-s*0.1, -s*0.05, 0.04, 0.22, 4, 0.36, 0.7)
		b.m.SetMat(MatPlank)
		b.bx(cx, cy, z, 0.36, 0.36, 0.05, b.woodD)
		b.m.SetMat(MatCloth)
		b.stack(cx, cy, z+0.35, 8, 0, hexc(0x8a7a5a), [2]float64{0, 0.08}, [2]float64{0.08, 0.26}, [2]float64{0.3, 0.3}, [2]float64{0.5, 0.18}, [2]float64{0.58, 0.02})
		b.m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			b.m.Tube(v3(cx+math.Cos(a)*0.3, cy+math.Sin(a)*0.3, z+0.06), v3(cx+math.Cos(a)*0.24, cy+math.Sin(a)*0.24, z+0.5), 0.005, 4, b.iron)
		}
		b.warpLamp(v3(s*0.3, s*0.3, 0.04), 0.6)
		b.hall(s*0.25, -s*0.2, s*0.14, s*0.12, 0.4, 0)
		return
	}
	h := 1.1 + 0.15*A
	var top V3
	switch b.fac {
	case fwwFLz:
		zt, wt := b.ziggurat(-s*0.08, -s*0.05, s*0.3, h*0.7, 4, 0.5, true)
		top = v3(-s*0.08, -s*0.05, zt)
		_ = wt
	default:
		top = b.towerBody(-s*0.08, -s*0.05, 0.22, h)
	}
	b.m.SetMat(MatBark)
	for i := 0; i < 10; i++ {
		a := float64(i) / 10 * 2 * math.Pi
		b.pole(top.Add(v3(math.Cos(a)*0.3, math.Sin(a)*0.3, 0.02)), top.Add(v3(math.Cos(a+0.9)*0.32, math.Sin(a+0.9)*0.32, 0.1)), 0.02, b.wood.Scale(0.9+0.1*float64(i%2)))
	}
	b.m.SetMat(MatSkin)
	for i := 0; i < 3; i++ {
		a := float64(i) * 2.1
		q := top.Add(v3(math.Cos(a)*0.1, math.Sin(a)*0.1, 0.06))
		b.stack(q.X, q.Y, q.Z, 6, 0, ternRGB(b.fac == fwwFLz, hexc(0xc8d0a0), b.bone), [2]float64{0, 0.03}, [2]float64{0.04, 0.05}, [2]float64{0.1, 0.02})
	}
	b.m.SetMat(MatBark)
	b.pole(top.Add(v3(-0.1, 0, -0.2)), top.Add(v3(0.5, 0.2, 0.1)), 0.025, b.woodD)
	b.pole(top.Add(v3(0, -0.1, -0.35)), top.Add(v3(-0.3, -0.45, 0.0)), 0.025, b.woodD)
	b.hall(s*0.25, s*0.22, s*0.13, s*0.12, 0.38, 0)
	b.banner(v3(s*0.35, -s*0.35, 0.04), 0.9, 0.2, b.icon())
}

func (b *fwwB) monsterPit() {
	s := b.s
	A := float64(b.age)
	b.m.SetMat(ternMat(b.fac == fwwFLz, MatCut, MatRock))
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		b.m.BevelBox(WorldFrame().At(math.Cos(a)*s*0.3, math.Sin(a)*s*0.3, 0.14).Yaw(a), 0.06, 0.16, 0.1, 0.03, b.stone.Scale(0.9+0.05*float64(i%3)), b.stone)
	}
	b.m.SetMat(MatFlat)
	b.ngon(0, 0, 0.045, 0.01, s*0.26, s*0.26, 12, 0, hexc(0x2a2018))
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		p := v3(math.Cos(a)*s*0.4, math.Sin(a)*s*0.4, 0.04)
		b.m.SetMat(ternMat(b.fac == fwwFOg || b.fac == fwwFGs, MatBark, MatCut))
		b.ngon(p.X, p.Y, p.Z, 0.9+0.1*A, 0.07, 0.06, 6, 0, ternRGB(b.fac == fwwFOg || b.fac == fwwFGs, b.wood, b.stone))
		b.m.SetMat(MatMetal)
		b.m.Tube(p.Add(v3(0, 0, 0.75)), v3(math.Cos(a)*s*0.12, math.Sin(a)*s*0.12, 0.2), 0.012, 4, b.iron)
	}
	b.m.SetMat(MatRock)
	b.bx(0, 0, 0.05, 0.12, 0.12, 0.15, b.stoneD)
	switch b.fac {
	case fwwFLz:
		b.archGate(s*0.42, 0, 1.0)
		b.serpent(v3(-s*0.42, 0, 0.1), v3(-1, 0, 0), 0.1)
	case fwwFSk:
		b.cage(v3(-s*0.33, -s*0.3, 0.04), 0.14, 0.4)
		b.warpLamp(v3(s*0.38, -s*0.32, 0.04), 0.7)
		b.pipe([]V3{v3(-s*0.4, s*0.35, 0.05), v3(-s*0.2, s*0.25, 0.45), v3(0, 0, 0.3)}, 0.035, b.iron)
	default:
		b.ribArch(s*0.42, 0, 0.3, 1.1+0.1*A, 0)
		b.ribArch(-s*0.42, 0, 0.3, 1.0+0.1*A, 0)
		b.skull(v3(s*0.44, 0, 1.15+0.1*A), 0.08)
	}
	b.banner(v3(-s*0.38, s*0.42, 0.04), 1.1, 0.24, b.icon())
	if b.fac == fwwFLz {
		zt, wt := b.ziggurat(-s*0.34, -s*0.32, s*0.13, 0.45, 3, 0.55, false)
		b.shrine(-s*0.34, -s*0.32, zt, wt*0.7, 0.3)
	} else {
		b.hall(-s*ternF(b.fac == fwwFSk, 0.31, 0.34), -s*0.32, s*0.12, s*0.1, 0.42, 0.4)
	}
	b.m.SetMat(MatSkin)
	for i := 0; i < 4; i++ {
		a := float64(i) * 1.7
		b.m.BevelBox(WorldFrame().At(s*0.3+math.Cos(a)*0.08, -s*0.36+math.Sin(a)*0.08, 0.08).Yaw(a), 0.07, 0.04, 0.035, 0.015, hexc(0x9a3a2e), hexc(0xb05040))
	}
	b.skull(v3(s*0.36, -s*0.3, 0.1), 0.06)
}

func (b *fwwB) arcane(tall bool) {
	s := b.s
	A := float64(b.age)
	if tall {
		switch b.fac {
		case fwwFLz:
			zt, wt := b.ziggurat(0, 0, s*0.36, 0.85+0.1*A, 5, 0.4, true)
			b.shrine(0, 0, zt, wt*0.8, 0.45)
		case fwwFSk:
			b.hall(-s*0.1, 0, s*0.26, s*0.22, 0.55, 0)
			cx, cy, z := b.lean(s*0.25, -s*0.25, 0.04, 0.1, 3, 0.4, 3.1)
			b.m.SetMat(MatCrystal)
			b.m.LatheAxis(v3(cx, cy, z), v3(0, 0, 1), 0.4, [][2]float64{{0, 0.08}, {0.4, 0.06}, {1, 0}}, 5, fwwWarp, true)
			b.m.SetMat(MatFlat)
			b.m.GlowDot(fwwWarp, v3(cx, cy, z+0.15), 0.12)
		case fwwFOg:
			b.hall(-s*0.05, 0, s*0.3, s*0.26, 0.55, 0)
			b.cauldron(v3(s*0.32, s*0.3, 0.04), 0.14)
			b.cauldron(v3(s*0.32, -s*0.3, 0.04), 0.12)
		default:
			top := b.hall(-s*0.1, 0, s*0.26, s*0.22, 0.6, 0)
			b.m.SetMat(MatCrystal)
			b.m.LatheAxis(v3(-s*0.1, 0, top), v3(0, 0, 1), 0.35, [][2]float64{{0, 0.07}, {0.5, 0.05}, {1, 0}}, 5, b.glow, true)
			b.totem(v3(s*0.3, s*0.3, 0.04), 1.0)
			b.totem(v3(s*0.3, -s*0.3, 0.04), 0.9)
		}
		return
	}
	top := b.towerBody(0, 0, s*0.14, 0.9+0.1*A)
	g := b.glow
	if b.fac == fwwFSk {
		g = fwwWarp
	}
	b.m.SetMat(MatCrystal)
	b.m.LatheAxis(top, v3(0, 0, 1), 0.5, [][2]float64{{0, 0.06}, {0.35, 0.11}, {1, 0}}, 6, g, true)
	b.m.SetMat(MatFlat)
	b.m.GlowDot(g, top.Add(v3(0, 0, 0.2)), 0.13)
	if b.fac == fwwFSk {
		b.pipe([]V3{v3(s*0.3, s*0.2, 0.05), v3(s*0.15, s*0.1, 0.5), top.Add(v3(0.05, 0, -0.1))}, 0.025, fwwBrass)
		b.barrel(v3(s*0.3, -s*0.3, 0.04), 0.07, 0.16)
		b.warpLamp(v3(-s*0.32, s*0.3, 0.04), 0.5)
	}
	for i := 0; i < 3; i++ {
		a := float64(i) * 2 * math.Pi / 3
		p := v3(math.Cos(a)*s*0.36, math.Sin(a)*s*0.36, 0.04)
		b.m.SetMat(MatRock)
		b.m.BevelBox(WorldFrame().At(p.X, p.Y, 0.04+0.18).Yaw(a), 0.05, 0.04, 0.18, 0.02, b.stone, b.stone)
		b.m.SetMat(MatFlat)
		b.m.GlowDot(g, p.Add(v3(0, 0, 0.4)), 0.03)
	}
}

func (b *fwwB) ward() {
	s := b.s
	g := b.glow
	if b.fac == fwwFSk {
		g = fwwWarp
	}
	switch b.fac {
	case fwwFLz:
		zt, _ := b.ziggurat(0, 0, s*0.34, 0.4, 3, 0.55, true)
		b.m.SetMat(MatCut)
		b.ngon(0, 0, zt, 0.1, 0.16, 0.12, 8, 0, b.stoneD)
		b.m.SetMat(MatCrystal)
		b.m.LatheAxis(v3(0, 0, zt+0.1), v3(0, 0, 1), 0.4, [][2]float64{{0, 0.05}, {0.5, 0.13}, {1, 0}}, 6, g, true)
	default:
		b.m.SetMat(MatRock)
		b.stack(0, 0, 0.04, 8, 0, b.stoneD, [2]float64{0, 0.3}, [2]float64{0.15, 0.24}, [2]float64{0.2, 0.2})
		b.m.SetMat(MatCrystal)
		b.m.LatheAxis(v3(0, 0, 0.24), v3(0, 0, 1), 0.55, [][2]float64{{0, 0.05}, {0.4, 0.14}, {1, 0}}, 6, g, true)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			p := v3(math.Cos(a)*s*0.34, math.Sin(a)*s*0.34, 0.04)
			switch b.fac {
			case fwwFOg:
				b.tusk(p, v3(-math.Cos(a)*0.4, -math.Sin(a)*0.4, 1), 0.6, 0.05)
			case fwwFSk:
				b.warpLamp(p, 0.5)
			default:
				b.m.SetMat(MatRock)
				b.m.BevelBox(WorldFrame().At(p.X, p.Y, 0.04+0.22).Yaw(a), 0.05, 0.04, 0.22, 0.02, b.stone, b.stone)
			}
		}
	}
	b.m.SetMat(MatFlat)
	b.m.GlowDot(g, v3(0, 0, 0.55), 0.18)
	b.m.SetMat(ternMat(b.fac == fwwFLz, MatCut, MatRock))
	for i := 0; i < 2; i++ {
		b.bx(s*0.3+float64(i)*0.08, 0, 0.04, 0.06, 0.18-0.04*float64(i), 0.06*float64(2-i), b.stone.Scale(0.95))
	}
	b.brazier(v3(s*0.36, s*0.3, 0.04), 0.05)
	b.brazier(v3(s*0.36, -s*0.3, 0.04), 0.05)
	switch b.fac {
	case fwwFSk:
		b.ratSign(WorldFrame().At(-s*0.36, 0, 0.3).Yaw(math.Pi), 0.1)
		b.pipe([]V3{v3(-s*0.3, s*0.3, 0.05), v3(-s*0.15, s*0.15, 0.3), v3(0, 0, 0.25)}, 0.025, b.iron)
	case fwwFOg:
		b.maw(WorldFrame().At(-s*0.36, 0, 0.3).Yaw(math.Pi), 0.12)
	case fwwFLz:
		b.serpent(v3(-s*0.36, 0, 0.1), v3(-1, 0, 0), 0.08)
	default:
		b.skull(v3(-s*0.36, 0.1, 0.1), 0.06)
		b.skull(v3(-s*0.36, -0.1, 0.1), 0.05)
		b.totem(v3(-s*0.36, 0, 0.04), 0.7)
	}
}
