package main

import (
	"math"
)

var (
	exuIGold   = hexc(0xd4a72c)
	exuIBone   = hexc(0xe6dcc0)
	exuIGun    = hexc(0x2a2624)
	exuISteel  = hexc(0x6a6c70)
	exuIPaper  = hexc(0xe8dcb4)
	exuIWax    = hexc(0xa01818)
	exuIPsy    = hexc(0x70c0ff)
	exuIFlame  = hexc(0xffa030)
	exuIMarEye = hexc(0x50ff60)
)

func exuIExtX(m *Mesh, pts [][2]float64, x0, x1 float64, side, cap RGB) {
	n := len(pts)
	a, b := make([]V3, n), make([]V3, n)
	for i, p := range pts {
		a[i], b[i] = v3(x0, p[0], p[1]), v3(x1, p[0], p[1])
	}
	m.Face(cap, a...)
	m.Face(cap, b...)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Face(side, a[i], a[j], b[j], b[i])
	}
}

func exuICrestX(m *Mesh, p V3, s float64, col RGB) {
	x := p.X + 0.004
	for _, d := range []float64{-1, 1} {
		m.Face(col, v3(x, p.Y+d*s*0.12, p.Z+s*0.1), v3(x, p.Y+d*s, p.Z+s*0.42), v3(x, p.Y+d*s*0.95, p.Z+s*0.1), v3(x, p.Y+d*s*0.15, p.Z-s*0.22))
		m.Face(col, v3(x, p.Y+d*s*0.05, p.Z+s*0.15), v3(x, p.Y+d*s*0.22, p.Z+s*0.5), v3(x, p.Y+d*s*0.32, p.Z+s*0.38), v3(x, p.Y+d*s*0.12, p.Z+s*0.12))
	}
	m.Face(col, v3(x, p.Y-s*0.1, p.Z+s*0.15), v3(x, p.Y+s*0.1, p.Z+s*0.15), v3(x, p.Y+s*0.06, p.Z-s*0.45), v3(x, p.Y-s*0.06, p.Z-s*0.45))
}

func exuISeal(m *Mesh, p V3, s float64) {
	m.Face(exuIPaper, p.Add(v3(0.002, -s*0.35, 0)), p.Add(v3(0.002, s*0.35, 0)), p.Add(v3(0.004, s*0.3, -s*1.6)), p.Add(v3(0.004, -s*0.3, -s*1.5)))
	m.Face(exuIWax, p.Add(v3(0.006, -s*0.5, s*0.25)), p.Add(v3(0.006, s*0.5, s*0.25)), p.Add(v3(0.006, s*0.5, -s*0.4)), p.Add(v3(0.006, -s*0.5, -s*0.4)))
}

var (
	exuOkSkin   = hexc(0x4f7a26)
	exuOkCloth  = hexc(0x4a3a28)
	exuOkPlate  = hexc(0x6a6458)
	exuOkRust   = hexc(0x7a5034)
	exuOkRed    = hexc(0xb02018)
	exuOkYellow = hexc(0xd8a820)
	exuOkBlack  = hexc(0x181410)
	exuOkBone   = hexc(0xe8e0d0)
)

func exuUABrbShrine(m *Mesh, k BKind, c *SFBCtx) bool {
	if k != BMonastery {
		return false
	}
	s := c.S
	cx, cy := s/2, s/2
	h := 2.0 + 0.15*float64(c.Age)
	m.Begin(1)
	m.SetMat(MatScrap)
	m.Box(0.2, 0.2, 0, s-0.2, s-0.2, 0.25, exuOkRust, exuOkPlate)
	m.Begin(2)
	for i := 0; i < 4; i++ {
		w := 0.75 - 0.12*float64(i)
		z0 := 0.25 + float64(i)*h*0.2
		off := 0.06 * float64(i%2*2-1)
		m.Box(cx-w+off, cy-w, z0, cx+w+off, cy+w, z0+h*0.2, ternRGB(i%2 == 0, exuOkRust, exuOkPlate), exuOkPlate)
	}
	top := 0.25 + h*0.8
	m.Begin(3)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		b := v3(cx+d*0.35, cy+d*0.15, top)
		m.Rod(b, b.Add(v3(0, 0, 0.7)), 0.05, 0.02, 6, hexc(0x8a6a3a))
		for j := 0; j < 3; j++ {
			m.Cylinder(b.X, b.Y, top+0.15+0.18*float64(j), 0.05, 0.09, 8, hexc(0xb07030))
		}
		m.SetMat(MatCrystal)
		m.Sphere(b.X, b.Y, top+0.8, 0.12, 8, hexc(0x60ff40))
		m.SetMat(MatMetal)
	}
	m.Glow(hexc(0x90ff70), v3(cx-0.35, cy-0.15, top+0.8), v3(cx, cy, top+1.0), v3(cx+0.35, cy+0.15, top+0.8))
	m.Begin(4)
	exuWBanner(m, cx-0.3, cy+0.45, top, 1.1, 0.45, hexc(0x5a4028), c.PC, exuOkBlack)
	exuWSkull(m, v3(cx+0.75, cy, 0.25+h*0.45), 0.12, exuOkBone)
	m.SetMat(MatFlat)
	exuWGlyph(m, v3(cx+0.73, cy, 0.25+h*0.12), v3(0, 1, 0), v3(0, 0, 1), 0.22, c.PC, exuOkBlack)
	m.SetMat(MatMetal)
	return true
}

func exuUAKrsShrine(m *Mesh, k BKind, c *SFBCtx) bool {
	if k != BMonastery {
		return false
	}
	s := c.S
	cy := s / 2
	h := 1.3 + 0.12*float64(c.Age)
	stone, dark, gold, red := c.Main, c.Dark, hexc(0xc8a040), hexc(0x9a1a1a)
	m.SetMat(MatFerro)
	m.Begin(1)
	m.Box(0.15, 0.15, 0, s-0.15, s-0.15, 0.2, dark, dark.Scale(1.1))
	m.Begin(2)
	m.Box(0.45, 0.6, 0.2, s-0.75, s-0.6, 0.2+h, stone, stone.Scale(1.1))
	m.Pyramid(0.4, 0.55, s-0.7, s-0.55, 0.2+h, 0.55, dark)
	for i := 0; i < 3; i++ {
		x := 0.6 + float64(i)*(s-1.5)/2
		for _, y := range []float64{0.48, s - 0.48} {
			m.Box(x-0.08, y-0.12, 0.2, x+0.08, y+0.12, 0.2+h*0.8, stone.Scale(0.9), stone)
		}
	}
	tx := s - 0.55
	m.Box(tx-0.3, cy-0.3, 0.2, tx+0.3, cy+0.3, 0.2+h*1.6, stone, stone.Scale(1.1))
	m.Pyramid(tx-0.34, cy-0.34, tx+0.34, cy+0.34, 0.2+h*1.6, 0.7, dark)
	m.Begin(3)
	m.SetMat(MatGlass)
	for i := 0; i < 2; i++ {
		x := 0.85 + float64(i)*(s-1.9)
		for _, y := range []float64{0.57, s - 0.57} {
			m.Box(x-0.07, y-0.03, 0.45, x+0.07, y+0.03, 0.45+h*0.5, red, red)
		}
	}
	m.Begin(4)
	m.SetMat(MatMetal)
	ex := tx + 0.32
	m.Box(ex, cy-0.05, 0.2+h*1.05, ex+0.04, cy+0.05, 0.2+h*1.45, gold, gold)
	m.Box(ex, cy-0.17, 0.2+h*1.4, ex+0.04, cy+0.17, 0.2+h*1.46, gold, gold)
	m.Box(ex, cy-0.17, 0.2+h*1.0, ex+0.04, cy+0.17, 0.2+h*1.06, gold, gold)
	m.Box(0.2, cy-0.2, 0.2, 0.42, cy+0.2, 0.42, gold.Scale(0.8), gold)
	m.Rod(v3(0.3, 0.3, 0.2), v3(0.3, 0.3, 0.2+h+0.6), 0.02, 0.015, 5, c.Metal)
	sfFlag(m, 0.3, 0.3, 0.2+h+0.6, c.PC)
	return true
}

func exuWSlab(m *Mesh, s, in, z float64, side, top RGB) {
	m.Begin(0)
	m.SetMat(MatFlat)
	m.Box(in, in, 0, s-in, s-in, z, side, top)
	m.SetMat(MatMetal)
}

func exuWSmoke(m *Mesh, x, y, z, r float64, col RGB) {
	k := exuWMark(m)
	m.Ellipsoid(v3(x, y, z), v3(x-r*0.3, y+r*0.2, z+r*1.6), r, 6, col)
	m.Ellipsoid(v3(x-r*0.4, y+r*0.3, z+r*1.5), v3(x-r*0.9, y+r*0.5, z+r*2.8), r*0.8, 6, col.Scale(1.1))
	exuWAlphaSince(m, k, 0.45)
}

func exuWRing(m *Mesh, ctr V3, r, t float64, alongY bool, col RGB, n int) []V3 {
	var pts []V3
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		if alongY {
			pts = append(pts, ctr.Add(v3(math.Cos(a)*r, 0, math.Sin(a)*r)))
		} else {
			pts = append(pts, ctr.Add(v3(0, math.Cos(a)*r, math.Sin(a)*r)))
		}
	}
	for i := range pts {
		m.Rod(pts[i], pts[(i+1)%n], t, t, 6, col)
	}
	return pts
}

func exuWBrbBld(m *Mesh, k BKind, c *SFBCtx) bool {
	s := c.S
	cx, cy := s/2, s/2
	ag := float64(c.Age)
	rust, plate, wood := hexc(0x7a5034), hexc(0x6a6458), hexc(0x6a4a2a)
	red, yel, blk, bone := hexc(0xb02018), hexc(0xd8a820), hexc(0x181410), hexc(0xe8e0d0)
	dark := hexc(0x3a3430)
	pal := []RGB{rust, plate, hexc(0x8a6a3a), hexc(0x5a5a50), red.Scale(0.8)}
	shack := func(x0, y0, x1, y1, z0, h float64, col RGB, seed int) {
		m.Box(x0, y0, z0, x1, y1, z0+h, col, col.Scale(1.1))
		for i := 0; i < 3; i++ {
			pc := pal[(seed+i)%len(pal)]
			t0 := 0.08 + 0.3*float64(i)
			zz := z0 + h*(0.15+0.22*float64((seed+i)%3))
			m.Face(pc, v3(x1+0.004, y0+(y1-y0)*t0, zz), v3(x1+0.004, y0+(y1-y0)*(t0+0.24), zz+0.03), v3(x1+0.004, y0+(y1-y0)*(t0+0.22), zz+h*0.35), v3(x1+0.004, y0+(y1-y0)*t0, zz+h*0.33))
			m.Face(pc, v3(x0+(x1-x0)*t0, y1+0.004, zz+0.02), v3(x0+(x1-x0)*(t0+0.25), y1+0.004, zz), v3(x0+(x1-x0)*(t0+0.25), y1+0.004, zz+h*0.3), v3(x0+(x1-x0)*t0, y1+0.004, zz+h*0.36))
		}
		for _, zz := range []float64{z0 + h*0.1, z0 + h*0.9} {
			m.Box(x1, y0, zz, x1+0.012, y1, zz+0.025, dark, dark)
			m.Box(x0, y1, zz, x1, y1+0.012, zz+0.025, dark, dark)
		}
		exuWChecker(m, v3(x0+(x1-x0)*0.55, y1+0.008, z0+h*0.62), v3((x1-x0)*0.4, 0, 0), v3(0, 0, h*0.18), 6, 2, yel, blk)
		hz0, hz1 := z0+h, z0+h+0.25+(x1-x0)*0.12
		m.SetMat(MatScrap)
		m.Face(plate.Scale(1.05), v3(x0-0.08, y0-0.08, hz1), v3(x1+0.12, y0-0.08, hz0), v3(x1+0.12, y1+0.08, hz0+0.04), v3(x0-0.08, y1+0.08, hz1+0.04))
		m.SetMat(MatMetal)
		m.Face(col.Scale(0.9), v3(x0, y1, z0+h), v3(x0, y1, hz1), v3(x1, y1, hz0))
		m.Face(col.Scale(0.9), v3(x0, y0, z0+h), v3(x0, y0, hz1), v3(x1, y0, hz0))
		n := int(math.Max(2, (y1-y0)/0.18))
		for i := 0; i < n; i++ {
			y := y0 - 0.08 + (y1-y0+0.16)*(float64(i)+0.5)/float64(n)
			m.Face(rust.Scale(0.85), v3(x1+0.12, y-0.07, hz0+0.01), v3(x1+0.12, y+0.07, hz0+0.01), v3(x1+0.22, y, hz0-0.04))
		}
		for i := 1; i < 4; i++ {
			x := x0 + (x1-x0)*float64(i)/4
			z := hz1 + (hz0-hz1)*float64(i)/4
			m.Rod(v3(x, y0-0.08, z+0.015), v3(x, y1+0.08, z+0.02), 0.012, 0.012, 3, dark)
		}
	}
	chimney := func(x, y, z, h float64) {
		m.Cylinder(x, y, z, h, 0.07, 6, dark)
		m.Lathe(x, y, z+h, 0.08, [][2]float64{{0, 0.07}, {1, 0.1}}, 6, rust, false)
		exuWSmoke(m, x, y, z+h, 0.15, hexc(0x2a2a28))
	}
	glyphPlate := func(p V3, alongY bool, r float64, bgc RGB) {
		var u, n V3
		if alongY {
			u, n = v3(-1, 0, 0), v3(0, 1, 0)
		} else {
			u, n = v3(0, 1, 0), v3(1, 0, 0)
		}
		w := v3(0, 0, 1)
		pts := []V3{}
		for i := 0; i < 8; i++ {
			a := float64(i)*math.Pi/4 + math.Pi/8
			pts = append(pts, p.Add(u.Mul(math.Cos(a)*r*1.25)).Add(w.Mul(math.Sin(a)*r*1.25)))
		}
		m.Face(bgc, pts...)
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			q := p.Add(u.Mul(math.Cos(a) * r * 1.2)).Add(w.Mul(math.Sin(a) * r * 1.2)).Add(n.Mul(0.004))
			m.Box(q.X-0.012, q.Y-0.012, q.Z-0.012, q.X+0.012, q.Y+0.012, q.Z+0.012, dark, dark)
		}
		exuWGlyph(m, p.Add(n.Mul(0.006)), u, w, r, blk, bgc)
	}
	jawDoor := func(x, y, z, w, h float64) {
		m.Face(hexc(0x0e0c0a), v3(x, y-w/2, z), v3(x, y+w/2, z), v3(x, y+w/2, z+h), v3(x, y-w/2, z+h))
		exuWTeeth(m, v3(x+0.01, y-w/2, z+h), v3(x+0.01, y+w/2, z+h), 5, h*0.28, plate.Scale(1.4))
		for i := 0; i < 5; i++ {
			t := (float64(i) + 0.5) / 5
			p := v3(x+0.01, y-w/2+w*t, z)
			m.Face(plate.Scale(1.4), p.Add(v3(0, -w*0.09, 0)), p.Add(v3(0, w*0.09, 0)), p.Add(v3(0, 0, h*0.22)))
		}
		exuWChecker(m, v3(x+0.008, y-w/2-0.1, z), v3(0, 0.1, 0), v3(0, 0, h), 1, 4, yel, blk)
		exuWChecker(m, v3(x+0.008, y+w/2, z), v3(0, 0.1, 0), v3(0, 0, h), 1, 4, yel, blk)
	}
	jagged := func(x0, y0, x1, y1, z float64, n int) {
		for i := 0; i <= n; i++ {
			t := float64(i) / float64(n)
			for _, p := range [][2]float64{{x0 + (x1-x0)*t, y1}, {x1, y0 + (y1-y0)*t}} {
				d := v3(p[0]-cx, p[1]-cy, 0).Norm()
				exuWSpike(m, v3(p[0], p[1], z), v3(d.X*0.5, d.Y*0.5, 1), 0.22, 0.035, plate.Scale(1.2))
			}
		}
	}
	watch := func(x, y, z, h, r float64) {
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			m.Rod(v3(x+q[0]*r*1.2, y+q[1]*r*1.2, z), v3(x+q[0]*r*0.8, y+q[1]*r*0.8, z+h), 0.04, 0.035, 4, wood)
		}
		m.Rod(v3(x-r*1.1, y-r*1.1, z+h*0.3), v3(x+r*0.9, y+r*0.9, z+h*0.7), 0.02, 0.02, 4, wood)
		m.Rod(v3(x+r*1.1, y-r*1.1, z+h*0.3), v3(x-r*0.9, y+r*0.9, z+h*0.7), 0.02, 0.02, 4, wood)
		m.Box(x-r, y-r, z+h, x+r, y+r, z+h+r*0.9, rust, plate)
		exuWChecker(m, v3(x+r+0.004, y-r*0.8, z+h+r*0.1), v3(0, r*1.6, 0), v3(0, 0, r*0.3), 4, 1, yel, blk)
		m.Pyramid(x-r*1.2, y-r*1.2, x+r*1.2, y+r*1.2, z+h+r*0.9, r*1.0, red)
		exuWSpike(m, v3(x, y, z+h+r*1.9), v3(0, 0, 1), r*0.6, 0.03, plate)
	}
	barrel := func(x, y, z float64, col RGB) {
		m.Cylinder(x, y, z, 0.28, 0.1, 8, col)
		for _, h := range []float64{0.06, 0.2} {
			m.Lathe(x, y, z+h, 0.025, [][2]float64{{0, 0.105}, {1, 0.105}}, 8, dark, false)
		}
	}
	crate := func(x, y, z, sz float64, col RGB) {
		m.Box(x-sz, y-sz, z, x+sz, y+sz, z+sz*1.6, col, col.Scale(1.1))
		m.Box(x+sz, y-sz, z+sz*0.7, x+sz+0.01, y+sz, z+sz*0.9, col.Scale(0.65), col.Scale(0.65))
		m.Box(x-sz, y+sz, z+sz*0.7, x+sz, y+sz+0.01, z+sz*0.9, col.Scale(0.65), col.Scale(0.65))
	}
	sandbags := func(x, y, z, r float64, n int) {
		for i := 0; i < n; i++ {
			a := float64(i) * 2 * math.Pi / float64(n)
			for j := 0; j < 2; j++ {
				aa := a + float64(j)*math.Pi/float64(n)
				m.OBox(v3(x+math.Cos(aa)*r, y+math.Sin(aa)*r, z+0.05+0.09*float64(j)), v3(-math.Sin(aa), math.Cos(aa), 0), r*math.Pi/float64(n)*0.55, 0.07, 0.045, hexc(0x8a7a50), hexc(0x9a8a5a))
			}
		}
	}
	scrapPlate := func(p V3, a, w, h float64, col RGB) {
		u := v3(-math.Sin(a), math.Cos(a), 0)
		o := v3(math.Cos(a), math.Sin(a), 0).Mul(h * 0.25)
		m.Face(col, p.Add(u.Mul(-w/2)), p.Add(u.Mul(w/2)), p.Add(u.Mul(w/2)).Add(o).Add(v3(0, 0, h)), p.Add(u.Mul(-w/2)).Add(o).Add(v3(0, 0, h)))
		for _, t := range []float64{-0.35, 0.35} {
			q := p.Add(u.Mul(w * t)).Add(o.Mul(0.8)).Add(v3(0, 0, h*0.8))
			m.Box(q.X-0.012, q.Y-0.012, q.Z-0.012, q.X+0.012, q.Y+0.012, q.Z+0.012, dark, dark)
		}
	}
	exuWSlab(m, s, 0.08, 0.05, hexc(0x5a4a38), hexc(0x6a5a44))
	switch k {
	case BTownCenter, BCastle, BUniversity:
		m.Begin(1)
		bh := 0.85 + 0.1*ag
		shack(0.3, 0.35, s-0.45, s-0.35, 0.05, bh, rust, 0)
		jagged(0.3, 0.35, s-0.45, s-0.35, bh+0.05, 7)
		m.Begin(2)
		uh := 0.6 + 0.08*ag
		shack(0.55, 0.65, s-1.3, s-0.75, bh+0.3, uh, plate, 2)
		jawDoor(s-0.445, cy, 0.05, 0.8, 0.6)
		glyphPlate(v3(s-0.44, cy, bh*0.88), false, 0.32+0.03*ag, yel)
		glyphPlate(v3(cx-0.3, s-0.345, bh*0.62), true, 0.26, red)
		watch(0.95, 0.95, bh+0.3+uh*0.5, 1.15+0.25*ag, 0.32)
		exuWBrbBanner(m, 0.95, 0.95, bh+0.3+uh*0.5+1.15+0.25*ag+0.9*0.32, 1.0, 0.45, wood, c.PC)
		for i, q := range [][2]float64{{s - 0.55, 0.4}, {s - 0.55, s - 0.4}, {1.6, s - 0.3}} {
			exuWBrbBanner(m, q[0], q[1], 0.05, 1.5+0.15*ag+0.2*float64(i%2), 0.42, wood, c.PC)
		}
		chimney(2.3, 0.75, bh+0.3, 1.0+0.1*ag)
		chimney(2.55, 1.0, bh+0.3, 0.75)
		for _, y := range []float64{0.55, s - 0.55} {
			m.Box(s-0.45, y-0.2, 0.05, s-0.15, y+0.2, 0.35, plate, rust)
			exuWChecker(m, v3(s-0.149, y-0.18, 0.08), v3(0, 0.36, 0), v3(0, 0, 0.24), 4, 2, yel, blk)
		}
		if c.Age >= 1 || k != BTownCenter {
			m.Box(s-1.0, s-0.7, bh+0.05, s-0.55, s-0.4, bh+0.3, dark, rust)
			for _, d := range []float64{-0.05, 0.05} {
				m.Rod(v3(s-0.6, s-0.55+d, bh+0.2), v3(s-0.1, s-0.55+d, bh+0.22), 0.03, 0.025, 5, hexc(0x2a2a2a))
			}
		}
		if k == BCastle {
			for _, q := range [][2]float64{{0.3, 0.3}, {s - 0.3, 0.3}, {0.3, s - 0.3}, {s - 0.3, s - 0.3}} {
				m.Cylinder(q[0], q[1], 0.05, 1.5+0.1*ag, 0.3, 8, plate)
				m.Lathe(q[0], q[1], 1.55+0.1*ag, 0.12, [][2]float64{{0, 0.34}, {1, 0.34}}, 8, red, true)
				m.Cone(q[0], q[1], 1.67+0.1*ag, 0.35, 0.36, 8, red)
				exuWChecker(m, v3(q[0]+0.3, q[1]-0.15, 0.6), v3(0, 0.3, 0), v3(0, 0, 0.2), 3, 2, yel, blk)
			}
			m.Rod(v3(cx, cy+0.3, bh+0.6), v3(s+0.4, cy+0.3, bh+0.7), 0.14, 0.12, 8, hexc(0x2a2a2a))
			m.Rod(v3(s+0.3, cy+0.3, bh+0.7), v3(s+0.45, cy+0.3, bh+0.71), 0.16, 0.16, 8, red)
		}
		if k == BUniversity {
			m.Rod(v3(2.0, 2.2, bh+0.3+uh), v3(2.0, 2.2, bh+1.6+uh), 0.025, 0.02, 4, plate)
			m.LatheAxis(v3(2.0, 2.2, bh+1.2+uh), v3(0.6, 0.3, 0.7), 0.15, [][2]float64{{0, 0.05}, {1, 0.4}}, 8, plate.Scale(1.2), false)
			m.GlowDot(hexc(0x80ff40), v3(2.0, 2.2, bh+1.65+uh), 0.06)
		}
	case BWonder:
		m.Begin(1)
		shack(cx-1.1, cy-1.1, cx+1.1, cy+1.1, 0.05, 1.2, rust, 1)
		jagged(cx-1.1, cy-1.1, cx+1.1, cy+1.1, 1.25, 8)
		m.Lathe(cx, cy, 1.2, 4.5, [][2]float64{{0, 0.65}, {0.5, 0.45}, {1, 0.25}}, 8, plate, true)
		for i := 0; i < 4; i++ {
			m.Lathe(cx, cy, 1.6+float64(i)*1.0, 0.12, [][2]float64{{0, 0.62 - 0.09*float64(i)}, {1, 0.62 - 0.09*float64(i)}}, 8, ternRGB(i%2 == 0, red, yel), true)
		}
		for i := 0; i < 8; i++ {
			a := float64(i)*0.8 + 0.3
			z := 1.8 + float64(i)*0.45
			p := v3(cx+math.Cos(a)*0.4, cy+math.Sin(a)*0.4, z)
			e := p.Add(v3(math.Cos(a)*1.2, math.Sin(a)*1.2, 0.6))
			m.Rod(p, e, 0.1, 0.07, 6, ternRGB(i%2 == 0, rust, red))
			if i%2 == 0 {
				m.Rod(e, e.Add(v3(math.Cos(a)*0.5, math.Sin(a)*0.5, 0.1)), 0.06, 0.05, 6, hexc(0x2a2a2a))
			} else {
				m.Rod(e, e.Add(v3(0, 0, 0.6)), 0.015, 0.01, 4, plate)
				m.GlowDot(hexc(0x80ff40), e.Add(v3(0, 0, 0.62)), 0.06)
			}
		}
		glyphPlate(v3(cx+1.105, cy, 0.65), false, 0.45, yel)
		glyphPlate(v3(cx, cy+1.105, 0.65), true, 0.45, red)
		exuWBrbBanner(m, cx, cy, 5.7, 1.6, 1.0, wood, c.PC)
		shack(0.4, 0.4, 1.6, 1.4, 0.05, 0.6, red, 3)
		shack(s-1.6, s-1.5, s-0.4, s-0.4, 0.05, 0.6, rust, 4)
		for _, q := range [][2]float64{{s - 0.5, 0.6}, {0.6, s - 0.5}} {
			exuWBrbBanner(m, q[0], q[1], 0.05, 2.2, 0.6, wood, c.PC)
		}
		chimney(cx-0.8, cy+0.8, 1.25, 1.2)
	case BHouse:
		m.Begin(1)
		m.Box(0.55, 0.55, 0.05, 1.45, 1.45, 0.3, rust, plate)
		exuWChecker(m, v3(1.451, 0.6, 0.06), v3(0, 0.8, 0), v3(0, 0, 0.22), 6, 2, yel, blk)
		m.Cylinder(0.65, 1.35, 0.05, 0.38, 0.12, 8, red)
		m.Cylinder(0.85, 1.42, 0.05, 0.32, 0.1, 8, plate)
		m.Box(1.15, 0.5, 0.05, 1.5, 0.8, 0.22, wood, wood.Scale(1.2))
		for i := 0; i < 4; i++ {
			a := float64(i)*1.6 + 0.4
			exuWSpike(m, v3(1.0+math.Cos(a)*0.4, 1.0+math.Sin(a)*0.4, 0.3), v3(math.Cos(a), math.Sin(a), 0.8), 0.3, 0.04, plate.Scale(1.2))
		}
		m.Begin(2)
		ph := 2.3 + 0.25*ag
		m.Rod(v3(0.95, 1.0, 0.3), v3(0.97, 1.0, 0.3+ph), 0.06, 0.045, 6, wood)
		m.Rod(v3(1.05, 0.95, 0.3), v3(1.0, 1.02, 0.3+ph*0.7), 0.03, 0.03, 4, dark)
		for _, z := range []float64{0.6, 1.1} {
			m.Box(0.9, 0.93, z, 1.04, 1.07, z+0.06, dark, dark)
		}
		top := 0.3 + ph
		m.Rod(v3(1.0, 0.3, top-0.05), v3(1.0, 1.7, top-0.05), 0.035, 0.035, 4, wood)
		for _, d := range []float64{-1, 1} {
			exuWHorn(m, v3(1.0, 1.0+d*0.7, top-0.05), v3(0, d*0.3, 1), v3(0, d, 0.4), 0.4, 0.045, bone)
		}
		m.SetMat(MatCloth)
		f := 1.04
		m.Face(c.PC, v3(f, 0.35, top-0.08), v3(f, 1.65, top-0.08), v3(f, 1.65, top-1.25), v3(f, 1.3, top-1.45), v3(f, 1.0, top-1.3), v3(f, 0.7, top-1.45), v3(f, 0.35, top-1.25))
		m.Face(c.PC.Scale(0.85), v3(f-0.01, 0.35, top-0.08), v3(f-0.01, 1.65, top-0.08), v3(f-0.01, 1.65, top-1.25), v3(f-0.01, 0.35, top-1.25))
		m.SetMat(MatMetal)
		exuWChecker(m, v3(f+0.003, 0.35, top-0.22), v3(0, 1.3, 0), v3(0, 0, 0.1), 10, 1, yel, blk)
		exuWGlyph(m, v3(f+0.006, 1.0, top-0.75), v3(0, 1, 0), v3(0, 0, 1), 0.42, blk, c.PC)
		exuWSkull(m, v3(1.0, 1.0, top+0.15), 0.12, bone)
		exuWSpike(m, v3(1.0, 1.0, top+0.25), v3(0, 0, 1), 0.3, 0.04, plate)
		if c.Age >= 2 {
			for _, q := range []float64{-0.05, 0.05} {
				m.Rod(v3(1.2, 1.0+q, 0.45), v3(1.65, 1.0+q, 0.5), 0.03, 0.03, 4, hexc(0x2a2a2a))
			}
		}
		barrel(1.7, 1.55, 0.05, red)
		barrel(1.55, 1.75, 0.05, rust)
		crate(0.35, 0.4, 0.05, 0.12, wood)
		crate(0.32, 0.68, 0.05, 0.1, hexc(0x4a5a3a))
		glyphPlate(v3(1.452, 1.25, 0.18), false, 0.08, red)
	case BMining, BMill:
		m.Begin(1)
		watch(0.9, 0.9, 0.05, 1.05+0.12*ag, 0.4)
		exuWBrbBanner(m, 1.45, 1.45, 0.05, 1.4+0.1*ag, 0.4, wood, c.PC)
		m.Begin(2)
		if k == BMill {
			for i := 0; i <= 4; i++ {
				t := 0.2 + float64(i)*0.15
				m.Rod(v3(1.25, t+0.8, 0.05), v3(1.25, t+0.8, 0.35), 0.015, 0.015, 4, wood)
				m.Rod(v3(t+0.8, 1.85, 0.05), v3(t+0.8, 1.85, 0.35), 0.015, 0.015, 4, wood)
			}
			m.Sphere(1.6, 1.55, 0.15, 0.12, 6, hexc(0xc03020))
			m.Box(1.4, 0.3, 0.05, 1.8, 0.7, 0.3, wood, red)
			m.OBox(v3(1.6, 0.5, 0.42), v3(1, 0, 0), 0.12, 0.01, 0.08, plate.Scale(1.3), plate.Scale(1.4))
		} else if c.Age >= 2 {
			m.Rod(v3(0.9, 0.9, 1.3+0.12*ag), v3(1.4, 0.9, 1.35+0.12*ag), 0.04, 0.04, 5, hexc(0x2a2a2a))
		}
		if k == BMining {
			sandbags(0.9, 0.9, 0.05, 0.62, 8)
			glyphPlate(v3(0.9+0.4+0.004, 0.9, 1.25+0.12*ag), false, 0.12, yel)
		}
		barrel(1.65, 0.4, 0.05, rust)
		barrel(1.7, 0.68, 0.05, red)
		crate(0.35, 1.65, 0.05, 0.12, wood)
	case BLumber:
		m.Begin(1)
		m.Lathe(1.0, 1.0, 0.05, 0.55+0.05*ag, [][2]float64{{0, 0.75}, {0.6, 0.45}, {1, 0.12}}, 7, rust, false)
		for i := 0; i < 7; i++ {
			a := float64(i) * 0.9
			p := v3(1.0+math.Cos(a)*0.45, 1.0+math.Sin(a)*0.45, 0.2+float64(i%3)*0.1)
			m.OBox(p, v3(math.Cos(a+1), math.Sin(a+1), 0), 0.18, 0.1, 0.02, pal[i%len(pal)], pal[(i+1)%len(pal)])
		}
		exuWWheel(m, v3(1.3, 0.75, 0.3), 0.2, 0.08, hexc(0x1a1a1a), plate)
		m.Rod(v3(0.7, 1.2, 0.3), v3(1.4, 1.4, 0.55), 0.05, 0.04, 6, hexc(0x2a2a2a))
		m.Begin(2)
		m.Rod(v3(0.4, 0.4, 0.05), v3(0.4, 0.4, 1.7+0.1*ag), 0.06, 0.05, 6, yel)
		m.Rod(v3(0.4, 0.4, 1.7+0.1*ag), v3(1.2, 1.1, 1.5+0.1*ag), 0.05, 0.04, 6, yel)
		exuWChecker(m, v3(0.44, 0.3, 0.6), v3(0, 0.2, 0), v3(0, 0, 0.6), 1, 5, yel, blk)
		m.Rod(v3(1.2, 1.1, 1.5+0.1*ag), v3(1.2, 1.1, 0.9), 0.01, 0.01, 4, dark)
		for _, d := range []float64{-1, 1} {
			m.Rod(v3(1.2, 1.1, 0.9), v3(1.2+d*0.12, 1.1, 0.72), 0.02, 0.01, 4, plate)
		}
		exuWBrbBanner(m, 1.6, 0.4, 0.05, 1.3, 0.35, wood, c.PC)
		barrel(1.7, 1.65, 0.05, rust)
		barrel(1.45, 1.75, 0.05, plate)
		crate(0.35, 1.65, 0.05, 0.13, wood)
		scrapPlate(v3(1.75, 1.1, 0.05), 0, 0.35, 0.4, pal[2])
	case BBarracks:
		m.Begin(1)
		shack(0.3, 0.3, s-0.45, s*0.58, 0.05, 0.85+0.1*ag, rust, 0)
		shack(0.45, s*0.58, s-0.7, s-0.3, 0.05, 0.65+0.1*ag, plate, 2)
		m.Begin(2)
		jawDoor(s-0.445, s*0.3, 0.05, 0.42, 0.5)
		glyphPlate(v3(s-0.44, s*0.3, 0.78+0.08*ag), false, 0.18, yel)
		glyphPlate(v3(1.0, s-0.295, 0.42), true, 0.17, red)
		for i := 0; i < 3; i++ {
			m.Cylinder(s-0.3, s-0.65+float64(i)*0.2, 0.05, 0.3, 0.09, 6, ternRGB(i%2 == 0, red, plate))
		}
		exuWBrbBanner(m, 0.45, 0.45, 0.9+0.1*ag, 1.0+0.1*ag, 0.42, wood, c.PC)
		chimney(0.8, s*0.45, 1.0+0.1*ag, 0.6)
	case BStable, BSpecA:
		m.Begin(1)
		shack(0.25, 0.25, s-0.35, s-0.3, 0.05, 1.0+0.1*ag, plate, 1)
		m.Begin(2)
		m.SetMat(MatGrate)
		for i := 0; i < 5; i++ {
			z := 0.08 + float64(i)*0.14
			m.Face(ternRGB(i%2 == 0, hexc(0x4a4440), hexc(0x5a5450)), v3(s-0.345, cy-0.55, z), v3(s-0.345, cy+0.55, z), v3(s-0.345, cy+0.55, z+0.12), v3(s-0.345, cy-0.55, z+0.12))
		}
		m.SetMat(MatMetal)
		exuWChecker(m, v3(s-0.34, cy-0.55, 0.78), v3(0, 1.1, 0), v3(0, 0, 0.1), 8, 1, yel, blk)
		gz := 1.55 + 0.1*ag
		sn := v3(cx-0.2, cy+0.2, gz)
		pts := exuWRing(m, sn, 0.45, 0.07, true, rust, 10)
		m.LatheAxis(sn.Add(v3(0, -0.04, 0)), v3(0, 1, 0), 0.08, [][2]float64{{0, 0.2}, {1, 0.2}}, 8, red, true)
		for _, p := range pts {
			d := p.Sub(sn).Norm()
			m.OBox(p.Add(d.Mul(0.06)), v3(1, 0, 0), 0.05, 0.05, 0.05, rust, rust)
		}
		m.Rod(v3(0.4, 0.4, 1.1), v3(0.4, 0.4, 2.5+0.1*ag), 0.06, 0.05, 6, yel)
		m.Rod(v3(0.4, 0.4, 2.5+0.1*ag), v3(s+0.1, 0.6, 2.6+0.1*ag), 0.05, 0.04, 6, yel)
		exuWChecker(m, v3(0.45, 0.35, 1.3), v3(0, 0.1, 0), v3(0, 0, 1.0), 1, 6, yel, blk)
		m.Rod(v3(s+0.1, 0.6, 2.6+0.1*ag), v3(s+0.1, 0.6, 0.9), 0.012, 0.012, 4, dark)
		exuWHorn(m, v3(s+0.1, 0.6, 0.9), v3(0.3, 0, -1), v3(-1, 0, 0.6), 0.25, 0.03, plate)
		chimney(0.6, s-0.55, 1.15, 0.8)
		chimney(1.0, s-0.55, 1.15, 1.1)
		glyphPlate(v3(cx, s-0.295, 0.62), true, 0.22, yel)
		exuWBrbBanner(m, s-0.2, s-0.2, 0.05, 1.6, 0.4, wood, c.PC)
		if k == BSpecA {
			m.Lathe(s-0.6, 0.6, 1.15, 1.2, [][2]float64{{0, 0.15}, {0.8, 0.08}, {1, 0.2}}, 8, hexc(0xb07040), true)
			m.GlowDot(hexc(0x80ff40), v3(s-0.6, 0.6, 2.5), 0.15)
			for i := 0; i < 3; i++ {
				a := float64(i)*2.1 + 0.5
				m.Glow(hexc(0x9aff60), v3(s-0.6, 0.6, 2.5), v3(s-0.6+math.Cos(a)*0.4, 0.6+math.Sin(a)*0.4, 2.2), v3(s-0.6+math.Cos(a)*0.3, 0.6+math.Sin(a)*0.3, 2.1))
			}
		}
	case BSiege:
		m.Begin(1)
		m.Face(hexc(0x241a10), v3(0.4, 0.4, 0.06), v3(s-0.4, 0.4, 0.06), v3(s-0.4, s-0.4, 0.06), v3(0.4, s-0.4, 0.06))
		for _, x := range []float64{0.4, s - 0.4} {
			for _, y := range []float64{0.4, s - 0.4} {
				m.Rod(v3(x, y, 0.05), v3(x, y, 1.4+0.1*ag), 0.04, 0.04, 4, wood)
			}
		}
		for _, z := range []float64{0.7, 1.4 + 0.1*ag} {
			m.Box(0.35, 0.35, z, s-0.35, 0.45, z+0.05, wood, wood)
			m.Box(0.35, s-0.45, z, s-0.35, s-0.35, z+0.05, wood, wood)
		}
		m.Begin(2)
		m.Box(1.2, 1.4, 0.06, 2.8, 2.6, 0.55, rust, rust.Scale(1.1))
		for _, y := range []float64{1.3, 2.7} {
			exuWExtrudeY(m, [][2]float64{{1.1, 0.1}, {1.25, 0.0}, {2.75, 0.0}, {2.9, 0.12}, {2.85, 0.35}, {1.1, 0.35}}, y-0.1, y+0.1, dark, dark)
		}
		m.Box(1.6, 1.7, 0.55, 2.3, 2.3, 0.8, plate, red)
		m.Rod(v3(2.3, 2.0, 0.68), v3(3.1, 2.0, 0.72), 0.06, 0.05, 6, hexc(0x2a2a2a))
		for _, y := range []float64{0.8, s - 0.8} {
			m.Rod(v3(0.6, y, 0.05), v3(0.6, y, 2.6+0.1*ag), 0.06, 0.05, 6, yel)
			m.Rod(v3(0.6, y, 2.6+0.1*ag), v3(s-0.8, cy, 2.3+0.1*ag), 0.05, 0.04, 6, yel)
		}
		m.Rod(v3(s-0.8, cy, 2.3+0.1*ag), v3(s-0.8, cy, 1.0), 0.012, 0.012, 4, dark)
		shack(s-1.2, 0.45, s-0.45, 1.2, 0.05, 0.6, rust, 3)
		exuWBrbBanner(m, 0.5, cy, 0.05, 1.9, 0.5, wood, c.PC)
		glyphPlate(v3(s-0.44, 0.82, 0.38), false, 0.16, yel)
	case BBlacksmith:
		m.Begin(1)
		m.Lathe(cx, cy, 0.05, 0.9, [][2]float64{{0, 1.1}, {0.5, 0.75}, {1, 0.35}}, 9, plate.Scale(0.75), true)
		m.Begin(2)
		for i := 0; i < 16; i++ {
			a := float64(i) * 0.83
			f := float64(i) / 16
			r := 1.05 - f*0.6
			z := 0.08 + f*0.75
			p := v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z)
			d := v3(math.Cos(a+1.3), math.Sin(a+1.3), 0.25)
			m.Rod(p.Sub(d.Mul(0.25)), p.Add(d.Mul(0.4)), 0.045, 0.04, 5, ternRGB(i%3 == 0, rust, hexc(0x2e2c2a)))
			if i%4 == 1 {
				m.OBox(p.Add(v3(0, 0, 0.05)), v3(math.Cos(a), math.Sin(a), 0), 0.12, 0.09, 0.07, ternRGB(i%8 == 1, wood, hexc(0x4a5a3a)), yel.Scale(0.8))
			}
		}
		shack(cx-0.35, cy-0.35, cx+0.35, cy+0.35, 0.95, 0.4+0.1*ag, red, 2)
		m.Rod(v3(cx-0.1, cy, 1.5), v3(cx+0.2, cy, 2.7+0.12*ag), 0.09, 0.08, 6, hexc(0x2a2a2a))
		m.Rod(v3(cx+0.17, cy, 2.55+0.12*ag), v3(cx+0.21, cy, 2.75+0.12*ag), 0.11, 0.11, 6, red)
		glyphPlate(v3(cx+0.36, cy, 1.2), false, 0.13, yel)
		exuWBrbBanner(m, 0.35, s-0.35, 0.05, 1.7, 0.45, wood, c.PC)
	case BDock, BMarket:
		shack(0.3, 0.3, s*0.55, s*0.55, 0.05, 0.65, rust, 1)
		m.Box(0.2, s*0.6, 0.05, s-0.2, s-0.2, 0.2, wood, wood.Scale(1.15))
		for i := 0; i < 3; i++ {
			m.Cylinder(s*0.65+float64(i)*0.3, s*0.75, 0.2, 0.3, 0.1, 6, ternRGB(i%2 == 0, red, yel))
		}
		glyphPlate(v3(s*0.55+0.005, s*0.3, 0.42), false, 0.15, yel)
		if k == BMarket {
			for i := 0; i < 2; i++ {
				x := s*0.65 + float64(i)*0.7
				for _, q := range [][2]float64{{0, 0}, {0.5, 0}, {0, 0.5}, {0.5, 0.5}} {
					m.Rod(v3(x+q[0], 0.4+q[1], 0.05), v3(x+q[0], 0.4+q[1], 0.75), 0.02, 0.02, 4, wood)
				}
				m.Face(ternRGB(i == 0, red, yel), v3(x-0.05, 0.35, 0.8), v3(x+0.55, 0.35, 0.72), v3(x+0.55, 0.95, 0.72), v3(x-0.05, 0.95, 0.8))
			}
		}
		exuWBrbBanner(m, s-0.5, 0.5, 0.05, 1.6, 0.45, wood, c.PC)
		if k == BDock {
			barrel(s-0.35, s-0.35, 0.2, red)
			barrel(s-0.6, s-0.3, 0.2, rust)
			crate(0.45, s-0.4, 0.2, 0.13, wood)
			m.Rod(v3(s-0.3, s*0.55, 0.05), v3(s-0.3, s*0.55, 1.4), 0.04, 0.035, 5, yel)
			m.Rod(v3(s-0.3, s*0.55, 1.4), v3(s+0.2, s*0.55, 1.3), 0.035, 0.03, 5, yel)
			m.Rod(v3(s+0.2, s*0.55, 1.3), v3(s+0.2, s*0.55, 0.6), 0.008, 0.008, 4, dark)
			exuWHorn(m, v3(s+0.2, s*0.55, 0.6), v3(0.3, 0, -1), v3(-1, 0, 0.6), 0.15, 0.025, plate)
		}
	case BAirbase:
		m.Begin(1)
		m.Face(plate.Scale(0.9), v3(0.3, 0.6, 0.06), v3(s-0.3, 0.6, 0.6), v3(s-0.3, 1.6, 0.6), v3(0.3, 1.6, 0.06))
		for _, x := range []float64{1.4, 2.4, s - 0.4} {
			z := 0.06 + (x-0.3)/(s-0.6)*0.54
			m.Rod(v3(x, 0.7, 0.05), v3(x, 0.7, z), 0.03, 0.03, 4, wood)
			m.Rod(v3(x, 1.5, 0.05), v3(x, 1.5, z), 0.03, 0.03, 4, wood)
		}
		exuWChecker(m, v3(s-0.8, 0.6, 0.605), v3(0.5, 0, 0.0), v3(0, 1.0, 0), 2, 6, yel, blk)
		m.Rod(v3(0.9, s-0.9, 0.05), v3(1.0, s-0.9, 2.6+0.2*ag), 0.22, 0.15, 6, rust)
		for _, z := range []float64{0.8, 1.6} {
			m.Box(0.7, s-1.12, z, 1.25, s-0.68, z+0.06, wood, wood)
		}
		shack(0.6, s-1.25, 1.4, s-0.55, 2.6+0.2*ag, 0.5, red, 4)
		glyphPlate(v3(1.405, s-0.9, 2.85+0.2*ag), false, 0.15, yel)
		exuWBrbBanner(m, 2.0, s-0.6, 0.05, 2.0, 0.5, wood, c.PC)
		m.Rod(v3(1.0, s-0.9, 3.4+0.2*ag), v3(1.0, s-0.9, 4.0+0.2*ag), 0.015, 0.01, 4, plate)
		m.GlowDot(red, v3(1.0, s-0.9, 4.02+0.2*ag), 0.05)
		for i := 0; i < 4; i++ {
			barrel(s-0.35-float64(i%2)*0.24, s-0.4-float64(i/2)*0.24, 0.05, ternRGB(i%2 == 0, red, rust))
		}
		crate(2.2, s-1.5, 0.05, 0.15, wood)
		crate(2.5, s-1.45, 0.05, 0.12, hexc(0x4a5a3a))
	case BNursery:
		m.Begin(1)
		for i := 0; i <= 8; i++ {
			t := float64(i) / 8
			for _, p := range [][2]float64{{0.25 + (s-0.5)*t, 0.25}, {0.25 + (s-0.5)*t, s - 0.25}, {0.25, 0.25 + (s-0.5)*t}, {s - 0.25, 0.25 + (s-0.5)*t}} {
				m.Rod(v3(p[0], p[1], 0.05), v3(p[0], p[1], 0.55+0.06*float64(i%2)), 0.035, 0.03, 4, wood)
			}
		}
		for _, q := range [][4]float64{{0.25, 0.25, s - 0.25, 0.25}, {0.25, s - 0.25, s - 0.25, s - 0.25}, {0.25, 0.25, 0.25, s - 0.25}, {s - 0.25, 0.25, s - 0.25, s - 0.25}} {
			m.Rod(v3(q[0], q[1], 0.35), v3(q[2], q[3], 0.35), 0.02, 0.02, 4, plate)
		}
		m.Begin(2)
		shack(0.45, 0.45, 1.3, 1.3, 0.05, 0.5, rust, 2)
		m.Box(1.8, 0.5, 0.05, 2.5, 0.75, 0.2, wood, hexc(0x8a3020))
		for i := 0; i < 3; i++ {
			m.Sphere(1.7+float64(i)*0.35, 1.9+float64(i%2)*0.3, 0.17, 0.13, 6, hexc(0xc03020))
		}
		exuWBrbBanner(m, s-0.35, s-0.35, 0.05, 1.3, 0.35, wood, c.PC)
	case BTower:
		m.Begin(1)
		watch(0.5, 0.5, 0, 1.55+0.2*ag, 0.28)
		exuWBrbBanner(m, 0.75, 0.75, 0.05, 1.2, 0.3, wood, c.PC)
		sandbags(0.5, 0.5, 0, 0.42, 7)
		barrel(0.22, 0.78, 0.0, red)
		glyphPlate(v3(0.5+0.28+0.005, 0.5, 1.55+0.2*ag+0.12), false, 0.1, yel)
		for i := 0; i < 5; i++ {
			z := 0.25 + float64(i)*0.27
			m.Rod(v3(0.86, 0.38, z), v3(0.86, 0.62, z), 0.012, 0.012, 3, wood)
		}
	case BDefInf:
		m.Begin(1)
		m.Lathe(0.5, 0.5, 0, 0.5, [][2]float64{{0, 0.47}, {1, 0.42}}, 8, rust, true)
		exuWChecker(m, v3(0.95, 0.35, 0.08), v3(0, 0.3, 0), v3(0, 0, 0.3), 3, 2, yel, blk)
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 + 0.3
			exuWSpike(m, v3(0.5+math.Cos(a)*0.42, 0.5+math.Sin(a)*0.42, 0.45), v3(math.Cos(a), math.Sin(a), 0.6), 0.2, 0.03, plate.Scale(1.2))
		}
		m.Begin(3)
		m.Cylinder(0.5, 0.5, 0.5, 0.1, 0.15, 6, dark)
		m.Box(0.35, 0.38, 0.6, 0.65, 0.62, 0.78, plate, red)
		for _, d := range []float64{-0.05, 0.05} {
			m.Rod(v3(0.65, 0.5+d, 0.7), v3(1.05, 0.5+d, 0.72), 0.03, 0.025, 5, hexc(0x2a2a2a))
		}
		m.Face(plate.Scale(1.1), v3(0.66, 0.3, 0.6), v3(0.66, 0.7, 0.6), v3(0.66, 0.65, 0.95), v3(0.66, 0.35, 0.95))
		exuWGlyph(m, v3(0.665, 0.5, 0.8), v3(0, 1, 0), v3(0, 0, 1), 0.1, blk, plate.Scale(1.1))
		m.Glow(c.PC, v3(0.34, 0.42, 0.62), v3(0.34, 0.58, 0.62), v3(0.34, 0.58, 0.74), v3(0.34, 0.42, 0.74))
		m.Begin(1)
		for i := 0; i < 5; i++ {
			a := float64(i)*1.25 + 0.6
			scrapPlate(v3(0.5+math.Cos(a)*0.44, 0.5+math.Sin(a)*0.44, 0.35), a, 0.22, 0.28, pal[i%len(pal)])
		}
		crate(0.15, 0.85, 0, 0.09, hexc(0x4a5a3a))
		barrel(0.85, 0.12, 0, red)
		exuWBrbBanner(m, 0.15, 0.15, 0.0, 1.1, 0.25, wood, c.PC)
		crate(0.88, 0.85, 0, 0.08, wood)
		for _, d := range []float64{-0.05, 0.05} {
			m.Rod(v3(0.62, 0.5+d, 0.62), v3(0.9, 0.5+d*2, 0.08), 0.012, 0.012, 4, yel)
		}
	case BDefVeh:
		m.Begin(1)
		for _, q := range [][2]float64{{0.15, 0.15}, {s - 0.15, 0.15}, {0.15, s - 0.15}, {s - 0.15, s - 0.15}} {
			m.Rod(v3(q[0], q[1], 0), v3(q[0], q[1], 0.55), 0.06, 0.05, 4, wood)
		}
		m.Rod(v3(0.15, 0.15, 0.1), v3(s-0.15, s-0.15, 0.5), 0.025, 0.025, 4, wood)
		m.Rod(v3(s-0.15, 0.15, 0.1), v3(0.15, s-0.15, 0.5), 0.025, 0.025, 4, wood)
		m.Box(0.08, 0.08, 0.55, s-0.08, s-0.08, 0.65, wood, wood.Scale(1.15))
		exuWChecker(m, v3(s-0.079, 0.2, 0.55), v3(0, s-0.4, 0), v3(0, 0, 0.1), 8, 1, yel, blk)
		m.Begin(3)
		m.Box(cx-0.4, cy-0.35, 0.65, cx+0.3, cy+0.35, 1.05, rust, red)
		m.Rod(v3(cx+0.2, cy, 0.88), v3(cx+1.3, cy, 0.95), 0.13, 0.11, 8, hexc(0x2a2a2a))
		m.Rod(v3(cx+1.2, cy, 0.95), v3(cx+1.35, cy, 0.96), 0.15, 0.15, 8, red)
		glyphPlate(v3(cx+0.305, cy-0.22, 0.9), false, 0.09, yel)
		exuWBrbBanner(m, cx-0.35, cy+0.3, 1.05, 0.8, 0.3, wood, c.PC)
		m.Begin(1)
		for i := 0; i < 5; i++ {
			y := 0.35 + float64(i)*0.07
			m.Rod(v3(0.35, y, 0.7), v3(0.62, y, 0.7), 0.035, 0.03, 6, ternRGB(i%2 == 0, yel, plate))
			m.Cone(0.62, y, 0.665, 0.01, 0.035, 5, red)
		}
		crate(s-0.35, s-0.4, 0.65, 0.12, wood)
		barrel(0.3, s-0.35, 0.65, red)
		barrel(0.25, 0.35, 0.0, rust)
	case BDefAir:
		m.Begin(1)
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			m.Rod(v3(cx+q[0]*0.6, cy+q[1]*0.6, 0), v3(cx+q[0]*0.25, cy+q[1]*0.25, 1.4+0.1*ag), 0.05, 0.04, 4, wood)
		}
		m.Rod(v3(cx, cy, 0), v3(cx, cy, 1.4+0.1*ag), 0.15, 0.12, 6, rust)
		m.Box(cx-0.4, cy-0.4, 1.4+0.1*ag, cx+0.4, cy+0.4, 1.5+0.1*ag, plate, plate)
		m.Begin(3)
		tz := 1.5 + 0.1*ag
		m.Box(cx-0.25, cy-0.3, tz, cx+0.2, cy+0.3, tz+0.25, red, red.Scale(1.1))
		for _, d := range []float64{-0.2, -0.07, 0.07, 0.2} {
			m.Rod(v3(cx, cy+d, tz+0.2), v3(cx+0.4, cy+d, tz+0.85), 0.04, 0.035, 6, hexc(0x2a2a2a))
		}
		exuWChecker(m, v3(cx-0.25, cy+0.301, tz+0.02), v3(0.45, 0, 0), v3(0, 0, 0.2), 4, 2, yel, blk)
		exuWBrbBanner(m, cx-0.35, cy-0.35, tz, 0.8, 0.3, wood, c.PC)
		m.Begin(1)
		sandbags(cx, cy, 0, 0.8, 9)
		for _, q := range [][2]float64{{0.3, 0.3}, {s - 0.3, 0.35}} {
			crate(q[0], q[1], 0, 0.12, hexc(0x4a5a3a))
		}
		barrel(s-0.3, s-0.3, 0, red)
		glyphPlate(v3(cx+0.4+0.005, cy, tz-0.2), false, 0.11, yel)
		for _, z := range []float64{0.5, 1.0} {
			m.Rod(v3(cx-0.5, cy-0.5, z), v3(cx+0.5, cy-0.5, z+0.1), 0.018, 0.018, 4, wood)
		}
	case BSpecB:
		m.Begin(1)
		for _, y := range []float64{0.5, s - 0.5} {
			m.Box(cx-0.5, y-0.4, 0.05, cx+0.5, y+0.4, 3.0+0.2*ag, plate, rust)
			exuWChecker(m, v3(cx+0.501, y-0.35, 0.3), v3(0, 0.7, 0), v3(0, 0, 0.5), 4, 3, yel, blk)
			m.Lathe(cx, y, 3.0+0.2*ag, 0.8, [][2]float64{{0, 0.25}, {0.7, 0.15}, {1, 0.3}}, 8, hexc(0xb07040), true)
			exuWSpike(m, v3(cx, y, 3.8+0.2*ag), v3(0, 0, 1), 0.4, 0.05, plate)
		}
		m.Box(cx-0.45, 0.5, 2.7+0.2*ag, cx+0.45, s-0.5, 3.0+0.2*ag, rust, plate)
		glyphPlate(v3(cx+0.46, cy, 3.2+0.2*ag), false, 0.32, yel)
		m.Begin(2)
		k2 := exuWMark(m)
		m.Face(hexc(0x60ff40), v3(cx, 0.9, 0.05), v3(cx, s-0.9, 0.05), v3(cx, s-0.9, 2.7), v3(cx, 0.9, 2.7))
		exuWGlowSince(m, k2)
		exuWAlphaSince(m, k2, 0.45)
		for i := 0; i < 4; i++ {
			y := 1.0 + float64(i)*(s-2.0)/3
			m.Glow(hexc(0xc0ff80), v3(cx+0.01, y, 0.1), v3(cx+0.01, y+0.3, 1.3), v3(cx+0.01, y-0.1, 1.4), v3(cx+0.01, y+0.15, 2.6))
		}
		exuWBrbBanner(m, 0.3, 0.3, 0.05, 2.4, 0.5, wood, c.PC)
		for _, y := range []float64{0.6, s - 0.6} {
			gx := s - 0.55
			m.Cylinder(gx, y, 0.05, 0.6, 0.22, 8, plate)
			for j := 0; j < 3; j++ {
				m.Lathe(gx, y, 0.15+float64(j)*0.15, 0.06, [][2]float64{{0, 0.25}, {1, 0.25}}, 8, hexc(0xb07040), false)
			}
			m.GlowDot(hexc(0x80ff40), v3(gx, y, 0.72), 0.07)
			m.Rod(v3(gx, y, 0.6), v3(cx+0.5, y, 1.2), 0.02, 0.02, 4, dark)
		}
		barrel(0.35, s-0.35, 0.05, red)
		crate(0.6, s-0.35, 0.05, 0.12, wood)
	case BFarm:
		m.Begin(0)
		m.SetMat(MatGround)
		m.Box(0.08, 0.08, 0, s-0.08, s-0.08, 0.06, hexc(0x4a3a24), hexc(0x5a4a2c))
		m.SetMat(MatMetal)
		m.Begin(1)
		for i := 0; i <= 7; i++ {
			t := float64(i) / 7
			for _, q := range [][2]float64{{0.15 + (s-0.3)*t, 0.15}, {0.15, 0.15 + (s-0.3)*t}, {0.15 + (s-0.3)*t, s - 0.15}} {
				m.Rod(v3(q[0], q[1], 0.05), v3(q[0], q[1], 0.42+0.05*float64(i%2)), 0.03, 0.025, 4, wood)
			}
		}
		for _, q := range [][4]float64{{0.15, 0.15, s - 0.15, 0.15}, {0.15, 0.15, 0.15, s - 0.15}, {0.15, s - 0.15, s - 0.15, s - 0.15}} {
			m.Rod(v3(q[0], q[1], 0.3), v3(q[2], q[3], 0.3), 0.015, 0.015, 4, plate)
		}
		m.Begin(2)
		for i := 0; i < 9; i++ {
			a := float64(i) * 2.4
			r := 0.25 + 0.12*float64(i%4)
			x, y := 1.0+math.Cos(a)*r, 1.6+math.Sin(a)*r
			h := 0.12 + 0.05*float64(i%3)
			m.Cylinder(x, y, 0.06, h, 0.025, 5, hexc(0xd8d0b0))
			m.Dome(x, y, 0.06+h, 0.08+0.02*float64(i%2), 0.06, 6, ternRGB(i%3 == 0, hexc(0xc04020), hexc(0x8a6a3a)))
		}
		for i := 0; i < 3; i++ {
			p := v3(1.9+float64(i%2)*0.35, 0.6+float64(i)*0.45, 0.06)
			m.Sphere(p.X, p.Y, p.Z+0.11, 0.12, 6, hexc(0xc03020))
			m.Face(hexc(0x200808), p.Add(v3(0.1, -0.08, 0.12)), p.Add(v3(0.1, 0.08, 0.12)), p.Add(v3(0.08, 0, 0.04)))
			exuWTeeth(m, p.Add(v3(0.11, -0.07, 0.12)), p.Add(v3(0.11, 0.07, 0.12)), 4, 0.03, bone)
		}
		shack(s-0.95, s-1.0, s-0.3, s-0.3, 0.05, 0.45, rust, 1)
		exuWBrbBanner(m, s-0.4, 0.4, 0.05, 1.3, 0.35, wood, c.PC)
		barrel(0.4, s-0.45, 0.05, red)
	default:
		return false
	}
	return true
}

type exuWMarkT struct{ p, f int }

func exuWMark(m *Mesh) exuWMarkT {
	return exuWMarkT{len(m.Parts) - 1, len(m.cur.F)}
}

func exuWSince(m *Mesh, k exuWMarkT, fn func(f *Face)) {
	for pi := k.p; pi < len(m.Parts); pi++ {
		p := m.Parts[pi]
		st := 0
		if pi == k.p {
			st = k.f
		}
		for i := st; i < len(p.F); i++ {
			fn(&p.F[i])
		}
	}
}

func exuWAlphaSince(m *Mesh, k exuWMarkT, a float64) {
	exuWSince(m, k, func(f *Face) {
		f.Alpha = a
	})
}

func exuWGlowSince(m *Mesh, k exuWMarkT) {
	exuWSince(m, k, func(f *Face) {
		f.Glow = true
	})
}

func exuWExtrudeY(m *Mesh, pts [][2]float64, y0, y1 float64, side, capc RGB) {
	n := len(pts)
	a, b := make([]V3, n), make([]V3, n)
	for i, p := range pts {
		a[i], b[i] = v3(p[0], y0, p[1]), v3(p[0], y1, p[1])
	}
	m.Face(capc, a...)
	m.Face(capc, b...)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Face(side, a[i], a[j], b[j], b[i])
	}
}

func exuWSpike(m *Mesh, base, dir V3, l, r float64, col RGB) {
	m.Rod(base, base.Add(dir.Norm().Mul(l)), r, r*0.05, 5, col)
}

func exuWHorn(m *Mesh, base, d1, d2 V3, l, r float64, col RGB) {
	p1 := base.Add(d1.Norm().Mul(l * 0.5))
	p2 := p1.Add(d2.Norm().Mul(l * 0.55))
	m.Rod(base, p1, r, r*0.65, 5, col)
	m.Rod(p1, p2, r*0.65, r*0.05, 5, col)
}

func exuWSkull(m *Mesh, p V3, r float64, col RGB) {
	m.Sphere(p.X, p.Y, p.Z, r, 6, col)
	m.Box(p.X+r*0.2, p.Y-r*0.5, p.Z-r*1.25, p.X+r*0.85, p.Y+r*0.5, p.Z-r*0.55, col.Scale(0.9), col)
	for _, d := range []float64{-1, 1} {
		m.Face(hexc(0x100808), v3(p.X+r*0.98, p.Y+d*r*0.15, p.Z-r*0.1), v3(p.X+r*0.98, p.Y+d*r*0.6, p.Z-r*0.1), v3(p.X+r*0.98, p.Y+d*r*0.38, p.Z+r*0.3))
	}
}

func exuWTeeth(m *Mesh, a, b V3, n int, l float64, col RGB) {
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.5) / float64(n)
		p := lerp3(a, b, t)
		w := a.Sub(b).Len() / float64(n) * 0.45
		d := b.Sub(a).Norm()
		m.Face(col, p.Add(d.Mul(-w)), p.Add(d.Mul(w)), p.Add(v3(0, 0, -l)))
	}
}

func exuWChecker(m *Mesh, o, u, w V3, nu, nw int, a, b RGB) {
	du, dw := u.Mul(1/float64(nu)), w.Mul(1/float64(nw))
	for i := 0; i < nu; i++ {
		for j := 0; j < nw; j++ {
			c := a
			if (i+j)%2 == 1 {
				c = b
			}
			p := o.Add(du.Mul(float64(i))).Add(dw.Mul(float64(j)))
			m.Face(c, p, p.Add(du), p.Add(du).Add(dw), p.Add(dw))
		}
	}
}

func exuWBanner(m *Mesh, x, y, z0, h, w float64, pole, cloth, sym RGB) {
	m.Rod(v3(x, y, z0), v3(x, y, z0+h), 0.012+h*0.008, 0.01+h*0.006, 5, pole)
	m.Rod(v3(x, y-w*0.55, z0+h*0.97), v3(x, y+w*0.55, z0+h*0.97), 0.01+h*0.005, 0.01+h*0.005, 4, pole)
	m.SetMat(MatCloth)
	m.Face(cloth, v3(x-0.005, y-w*0.5, z0+h*0.96), v3(x-0.005, y+w*0.5, z0+h*0.96), v3(x-0.005, y+w*0.5, z0+h*0.5), v3(x-0.005, y, z0+h*0.42), v3(x-0.005, y-w*0.5, z0+h*0.5))
	m.Face(sym, v3(x-0.01, y-w*0.18, z0+h*0.85), v3(x-0.01, y+w*0.18, z0+h*0.85), v3(x-0.01, y+w*0.12, z0+h*0.62), v3(x-0.01, y-w*0.12, z0+h*0.62))
	m.SetMat(MatMetal)
}

func exuWGlyph(m *Mesh, ctr, u, w V3, r float64, col, bg RGB) {
	u, w = u.Norm(), w.Norm()
	n := u.Cross(w).Norm()
	P := func(a, b, o float64) V3 {
		return ctr.Add(u.Mul(a * r)).Add(w.Mul(b * r)).Add(n.Mul(o * r))
	}
	m.Face(col, P(-0.7, 0.15, 0), P(-0.6, 0.75, 0), P(-0.2, 1.0, 0), P(0.2, 1.0, 0), P(0.6, 0.75, 0), P(0.7, 0.15, 0))
	m.Face(col, P(-0.95, 0.18, 0), P(0.95, 0.18, 0), P(0.75, -0.85, 0), P(-0.75, -0.85, 0))
	for _, d := range []float64{-1, 1} {
		m.Face(bg, P(d*0.62, 0.6, 0.03), P(d*0.1, 0.3, 0.03), P(d*0.5, 0.18, 0.03))
		m.Face(col, P(d*0.45, -0.62, 0.06), P(d*0.3, -0.62, 0.06), P(d*0.4, -0.2, 0.06))
	}
	m.Face(bg, P(-0.62, -0.1, 0.03), P(0.62, -0.1, 0.03), P(0.55, -0.62, 0.03), P(-0.55, -0.62, 0.03))
	for i := 0; i < 4; i++ {
		x := -0.42 + float64(i)*0.28
		m.Face(col, P(x-0.1, -0.1, 0.06), P(x+0.1, -0.1, 0.06), P(x, -0.34, 0.06))
	}
}

func exuWBrbBanner(m *Mesh, x, y, z0, h, w float64, pole, cloth RGB) {
	m.Rod(v3(x, y, z0), v3(x, y, z0+h), 0.012+h*0.01, 0.01+h*0.007, 5, pole)
	top := z0 + h*0.97
	m.Rod(v3(x, y-w*0.6, top), v3(x, y+w*0.6, top), 0.01+h*0.006, 0.01+h*0.006, 4, pole)
	for _, d := range []float64{-1, 1} {
		exuWHorn(m, v3(x, y+d*w*0.6, top), v3(0, d*0.3, 1), v3(0, d, 0.4), w*0.35, w*0.04, hexc(0xe8e0d0))
	}
	m.SetMat(MatCloth)
	f := x + 0.006
	m.Face(cloth, v3(f, y-w*0.5, top-0.01), v3(f, y+w*0.5, top-0.01), v3(f, y+w*0.5, top-h*0.42), v3(f, y+w*0.25, top-h*0.5), v3(f, y, top-h*0.44), v3(f, y-w*0.25, top-h*0.5), v3(f, y-w*0.5, top-h*0.42))
	m.SetMat(MatMetal)
	exuWGlyph(m, v3(f+0.004, y, top-h*0.2), v3(0, 1, 0), v3(0, 0, 1), w*0.32, hexc(0x181410), cloth)
	exuWSkull(m, v3(x, y, z0+h+w*0.12), w*0.14, hexc(0xe8e0d0))
}

func exuWWheel(m *Mesh, p V3, r, w float64, tire, hub RGB) {
	m.LatheAxis(p.Add(v3(0, -w/2, 0)), v3(0, 1, 0), w, [][2]float64{{0, r * 0.85}, {0.15, r}, {0.85, r}, {1, r * 0.85}}, 10, tire, true)
	m.LatheAxis(p.Add(v3(0, -w*0.55, 0)), v3(0, 1, 0), w*1.1, [][2]float64{{0, r * 0.4}, {1, r * 0.4}}, 6, hub, true)
}

type exuXMarkT struct{ p, f int }

func exuXMark(m *Mesh) exuXMarkT {
	return exuXMarkT{len(m.Parts) - 1, len(m.cur.F)}
}

func exuXSince(m *Mesh, k exuXMarkT, fn func(f *Face)) {
	for pi := k.p; pi < len(m.Parts); pi++ {
		if pi < 0 {
			continue
		}
		p := m.Parts[pi]
		st := 0
		if pi == k.p {
			st = k.f
		}
		for i := st; i < len(p.F); i++ {
			fn(&p.F[i])
		}
	}
}

func exuXAlpha(m *Mesh, k exuXMarkT, a float64) {
	exuXSince(m, k, func(f *Face) {
		f.Alpha = a
	})
}

func exuXGlowS(m *Mesh, k exuXMarkT) {
	exuXSince(m, k, func(f *Face) {
		f.Glow = true
	})
}

func fhbdRoof(m *Mesh, x, y, z, w, d, h float64, col RGB) {
	m.Face(col, v3(x-w/2, y-d/2, z), v3(x-w/2, y+d/2, z), v3(x, y+d/2, z+h), v3(x, y-d/2, z+h))
	m.Face(col.Scale(.8), v3(x, y-d/2, z+h), v3(x, y+d/2, z+h), v3(x+w/2, y+d/2, z), v3(x+w/2, y-d/2, z))
	for _, s := range []float64{-1, 1} {
		m.Face(col.Scale(.9), v3(x-w/2, y+s*d/2, z), v3(x+w/2, y+s*d/2, z), v3(x, y+s*d/2, z+h))
	}
}

func fhbdBldTower(m *Mesh, x, y, z, r, h float64, stone, trim, glow RGB, spiked bool) {
	m.BevelBox(WorldFrame().At(x, y, z+h/2), r, r, h/2, .025, stone, stone.Scale(1.13))
	for j := 0; j < 3; j++ {
		m.Box(x-r-.012, y-r-.012, z+h*float64(j)/3, x+r+.012, y+r+.012, z+h*float64(j)/3+.045, trim, trim)
	}
	for _, s := range []float64{-1, 1} {
		m.Box(x+r+.008, y+s*r*.45-.025, z+h*.52, x+r+.015, y+s*r*.45+.025, z+h*.76, glow, glow)
	}
	if spiked {
		m.Cone(x, y, z+h, r*2.3, r*1.2, 6, trim)
	} else {
		for _, a := range []float64{-1, 1} {
			for _, b := range []float64{-1, 1} {
				m.Box(x+a*r*.72-r*.18, y+b*r*.72-r*.18, z+h, x+a*r*.72+r*.18, y+b*r*.72+r*.18, z+h+r*.5, stone, trim)
			}
		}
	}
}

func fhbdStandingStone(m *Mesh, x, y, z, h, w float64, col, glow RGB) {
	m.Lathe(x, y, z, h, [][2]float64{{0, w * .8}, {.25, w}, {.6, w * .7}, {.88, w * .55}, {1, 0}}, 5, col, true)
	for j := 0; j < 3; j++ {
		zz := z + h*(.3+float64(j)*.16)
		m.Rod(v3(x+w*.7, y-w*.2, zz), v3(x+w*.7, y+w*.2, zz+h*.06), .012, .012, 4, glow)
	}
}

func fhbdBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	m.ZBuf = true
	m.SetMat(MatStone)
	s := c.S
	defer m.Transform(func(p V3) V3 {
		return p.Add(v3(s/2, s/2, 0))
	})
	undead := c.F.Key == "fhb_sect"
	beast := c.F.Key == "fhb_horned"
	stone := hexc(0x64636b)
	wood := hexc(0x594938)
	roof := hexc(0x4d3f57)
	trim := c.Acc
	if !undead {
		stone = hexc(0x4d4b4a)
		roof = hexc(0x6c4137)
	}
	if beast {
		stone = hexc(0x62614f)
		roof = hexc(0x74634b)
	}
	m.BevelBox(WorldFrame().At(0, 0, .055), s*.47, s*.47, .055, .035, stone.Scale(.65), stone.Scale(.78))
	h := s * (.32 + float64(c.Age)*.025)
	hall := func(x, y, w, d, ht float64) {
		m.BevelBox(WorldFrame().At(x, y, .11+ht/2), w/2, d/2, ht/2, .03, stone, stone.Scale(1.1))
		fhbdRoof(m, x, y, .11+ht, w*1.1, d*1.1, ht*.5, roof.Mix(c.PC, .12))
		m.Box(x+w/2+.005, y-d*.15, .11, x+w/2+.012, y+d*.15, .11+ht*.7, c.Dark, c.Dark)
		for _, dy := range []float64{-.33, .33} {
			m.Box(x+w/2+.014, y+d*dy-.025, .11+ht*.48, x+w/2+.018, y+d*dy+.025, .11+ht*.74, c.Glow, c.Glow)
		}
		for _, xx := range []float64{-.4, .4} {
			m.Rod(v3(x+xx*w, y-d*.5, .1), v3(x+xx*w, y-d*.5, ht+.12), .027, .027, 6, trim)
		}
	}
	flag := func(x, y, z float64) {
		m.Rod(v3(x, y, z), v3(x, y, z+s*.27), .018, .014, 6, trim)
		m.Face(c.PC, v3(x, y, z+s*.27), v3(x, y+s*.16, z+s*.23), v3(x, y+s*.12, z+s*.13), v3(x, y, z+s*.16))
	}
	if k == BFarm {
		m.Box(-s*.43, -s*.43, .11, s*.43, s*.43, .13, hexc(0x443f30), hexc(0x5c5038))
		for j := -3; j <= 3; j++ {
			for i := -3; i <= 3; i++ {
				x, y := float64(i)*s*.11, float64(j)*s*.11
				m.Rod(v3(x, y, .13), v3(x, y, .25), .014, .014, 5, trim)
				if undead || beast {
					m.Dome(x, y, .23, .055, .045, 7, roof)
				} else {
					m.Cone(x, y, .22, .1, .04, 5, hexc(0xb4a469))
				}
			}
		}
		return true
	}
	if k == BWall || k == BPalisade {
		if beast || k == BPalisade {
			for i := -4; i <= 4; i++ {
				x := float64(i) * s * .11
				m.Rod(v3(x, 0, .11), v3(x, 0, .7+.08*math.Cos(float64(i))), .06, .025, 6, wood)
				m.Cone(x, 0, .7+.08*math.Cos(float64(i)), .14, .04, 5, trim)
			}
		} else {
			m.Box(-s*.49, -.15, .1, s*.49, .15, .75, stone, trim)
			for i := -3; i <= 3; i++ {
				x := float64(i) * s * .14
				m.Box(x-.04, -.18, .75, x+.04, .18, .9, stone, trim)
			}
		}
		return true
	}
	if k == BGate || k == BPalGate {
		for _, side := range []float64{-1, 1} {
			fhbdBldTower(m, side*s*.36, 0, .1, s*.12, s*.57, stone, trim, c.Glow, !undead)
		}
		m.Box(-s*.35, -.14, s*.53, s*.35, .14, s*.65, stone, trim)
		for i := -2; i <= 2; i++ {
			m.Rod(v3(float64(i)*s*.08, 0, .12), v3(float64(i)*s*.08, 0, s*.55), .02, .02, 5, wood)
		}
		return true
	}
	switch k {
	case BTower, BDefInf, BDefVeh, BDefAir, BPowerGen, BShieldGen:
		if beast {
			fhbdStandingStone(m, 0, 0, .1, s*.95, s*.23, stone, c.Glow)
		} else {
			fhbdBldTower(m, 0, 0, .1, s*.25, s*.78, stone, trim, c.Glow, k == BTower)
		}
		z := s * .91
		switch k {
		case BDefInf:
			m.Rod(v3(-s*.22, 0, z), v3(s*.4, 0, z), .022, .015, 6, wood)
			m.Rod(v3(s*.12, -s*.25, z), v3(s*.2, 0, z), .024, .024, 6, wood)
			m.Rod(v3(s*.2, 0, z), v3(s*.12, s*.25, z), .024, .024, 6, wood)
		case BDefVeh:
			if beast {
				m.Rod(v3(-s*.22, 0, z-.2), v3(s*.12, 0, z+.3), .045, .03, 6, wood)
				m.Sphere(s*.12, 0, z+.3, s*.12, 7, stone)
			} else {
				m.Rod(v3(-s*.14, 0, z), v3(s*.55, 0, z+.05), .095, .07, 9, c.Metal)
				m.Rod(v3(s*.55, 0, z+.05), v3(s*.56, 0, z+.05), .055, .055, 9, c.Dark)
			}
		case BDefAir:
			m.Cone(0, 0, z, .35*s, .12*s, 6, c.Glow)
			for _, side := range []float64{-1, 1} {
				m.Rod(v3(0, side*s*.23, z-.1), v3(0, side*s*.12, z+.24), .03, .01, 6, trim)
			}
		case BPowerGen:
			m.Cylinder(0, 0, z, .08, s*.23, 10, trim)
			m.GlowDot(c.Glow, v3(0, 0, z+.16), s*.14)
		case BShieldGen:
			for i := 0; i < 4; i++ {
				a := float64(i) * math.Pi / 2
				x, y := math.Cos(a)*s*.35, math.Sin(a)*s*.35
				fhbdStandingStone(m, x, y, .1, s*.65, s*.085, stone, c.Glow)
				m.GlowDot(c.Glow, v3(x, y, s*.75), s*.06)
			}
			m.Cone(0, 0, z, .24*s, .1*s, 6, c.Glow)
		}
	case BWonder:
		if undead {
			for j := 0; j < 4; j++ {
				w := s * (.43 - float64(j)*.075)
				z := .11 + float64(j)*s*.18
				m.BevelBox(WorldFrame().At(0, 0, z+s*.09), w, w, s*.09, .02, stone.Scale(.65), stone.Scale(.85))
			}
			m.Cone(0, 0, s*.82, s*.75, s*.21, 4, c.Dark)
			for _, x := range []float64{-.37, .37} {
				for _, y := range []float64{-.37, .37} {
					fhbdStandingStone(m, x*s, y*s, .1, s*.7, s*.055, c.Dark, c.Glow)
				}
			}
		} else if beast {
			fhbdStandingStone(m, -s*.08, 0, .1, s*1.3, s*.28, stone, c.Glow)
			for i := 0; i < 7; i++ {
				a := float64(i) * math.Pi * 2 / 7
				fhbdStandingStone(m, math.Cos(a)*s*.35, math.Sin(a)*s*.35, .1, s*(.25+.08*float64(i%3)), s*.08, stone, trim)
			}
			for _, side := range []float64{-1, 1} {
				fhbdHorn(m, v3(-s*.06, side*s*.2, s*.95), side, s*.8, trim)
			}
		} else {
			for i := 0; i < 8; i++ {
				a := float64(i) * math.Pi / 4
				r := s * .32
				fhbdBldTower(m, math.Cos(a)*r, math.Sin(a)*r, .1, s*.085, s*(.58+.17*float64(i%2)), stone, trim, c.Glow, true)
			}
			fhbdBldTower(m, 0, 0, .1, s*.16, s*1.18, c.Dark, trim, c.Glow, true)
			for _, side := range []float64{-1, 1} {
				m.Rod(v3(0, side*s*.1, s*.85), v3(s*.22, side*s*.3, s*.7), .07, .03, 7, stone)
			}
		}
		flag(-s*.34, -s*.3, .11)
	case BTownCenter, BCastle:
		if beast {
			if k == BCastle {
				hall(-s*.21, 0, s*.3, s*.55, h*.9)
				fhbdStandingStone(m, -s*.2, s*.25, .1, s*.7, s*.11, stone, c.Glow)
				m.SetMat(MatLog)
				post := func(x, y float64) {
					m.Rod(v3(x, y, .11), v3(x, y, .11+s*.44), s*.035, s*.03, 6, wood)
					m.Cone(x, y, .11+s*.44, s*.1, s*.03, 6, wood.Scale(1.2))
				}
				for i := -4; i <= 4; i++ {
					d := float64(i) * s * .1
					post(d, -s*.42)
					post(d, s*.42)
					if i > -4 && i < 4 {
						post(-s*.42, d)
						if i < -1 || i > 1 {
							post(s*.42, d)
						}
					}
				}
				for _, side := range []float64{-1, 1} {
					m.Rod(v3(-s*.42, side*s*.42, s*.28), v3(s*.42, side*s*.42, s*.28), s*.025, s*.025, 6, wood)
					m.Rod(v3(s*.42, side*s*.15, .11), v3(s*.42, side*s*.15, .11+s*.53), s*.045, s*.04, 7, wood)
				}
				m.Rod(v3(s*.42, -s*.18, .11+s*.51), v3(s*.42, s*.18, .11+s*.51), s*.035, s*.035, 7, wood)
				m.SetMat(MatStone)
			} else {
				hall(-s*.2, 0, s*.4, s*.65, h*.8)
				fhbdStandingStone(m, s*.2, 0, .1, s*.72, s*.12, stone, c.Glow)
				for _, side := range []float64{-1, 1} {
					m.Rod(v3(s*.17, side*s*.25, .1), v3(s*.12, side*s*.22, s*.48), .05, .03, 7, trim)
					fhbdHorn(m, v3(s*.12, side*s*.22, s*.48), side, s*.65, trim)
				}
			}
		} else {
			hall(0, 0, s*.62, s*.61, h*1.25)
			for _, side := range []float64{-1, 1} {
				fhbdBldTower(m, -s*.23, side*s*.3, .1, s*.12, s*.68, stone, trim, c.Glow, !undead)
			}
			if k == BCastle {
				fhbdBldTower(m, s*.23, 0, .1, s*.17, s*.85, stone, trim, c.Glow, !undead)
			}
		}
		if beast {
			if k == BCastle {
				flag(-s*.21, -s*.1, .11+h*1.35)
			} else {
				flag(-s*.2, -s*.2, .11+h*1.2)
			}
		} else {
			flag(-s*.25, -s*.2, h+s*.3)
		}
	case BSpecA:
		if undead {
			for i := 0; i < 3; i++ {
				w := s * (.34 - float64(i)*.07)
				m.Box(-w, -w, .1+float64(i)*s*.12, w, w, .1+float64(i+1)*s*.12, hexc(0x9d8c64), trim)
			}
			for _, side := range []float64{-1, 1} {
				fhbdStandingStone(m, s*.33, side*s*.25, .1, s*.55, s*.06, hexc(0x9d8c64), c.Glow)
			}
		} else if beast {
			for i := 0; i < 3; i++ {
				x := s * (-.28 + float64(i)*.28)
				hall(x, 0, s*.21, s*.55, h*.6)
			}
			fhbdSkull(m, v3(s*.33, 0, s*.35), s*.12, trim, c.Glow)
		} else {
			hall(-s*.12, 0, s*.52, s*.7, h)
			colors := []RGB{hexc(0xba4133), hexc(0x7d9449), hexc(0x517eaf), hexc(0x9961a8)}
			for i, col := range colors {
				y := s * (-.3 + float64(i)*.2)
				fhbdStandingStone(m, s*.28, y, .1, s*.4, s*.05, stone, col)
			}
		}
	case BSpecB:
		if undead {
			hall(-s*.18, 0, s*.38, s*.65, h)
			for _, side := range []float64{-1, 1} {
				m.Rod(v3(s*.2, side*s*.27, .1), v3(s*.2, side*s*.16, s*.7), .06, .04, 7, trim)
			}
			fhbdSkull(m, v3(s*.2, 0, s*.6), s*.13, trim, c.Glow)
		} else {
			m.Cylinder(0, 0, .11, .09, s*.32, 10, c.Dark)
			for i := 0; i < 7; i++ {
				a := float64(i) * math.Pi * 2 / 7
				fhbdStandingStone(m, math.Cos(a)*s*.34, math.Sin(a)*s*.34, .1, s*.5, s*.075, stone, c.Glow)
			}
		}
	case BMonastery, BUniversity, BTech:
		hall(-s*.12, 0, s*.52, s*.6, h)
		if k == BMonastery {
			fhbdBldTower(m, -s*.2, s*.24, .1, s*.11, s*.66, stone, trim, c.Glow, true)
		}
		if k == BUniversity {
			for i := 0; i < 3; i++ {
				m.Box(s*.18, -s*.22+float64(i)*s*.2, .12, s*.35, -s*.1+float64(i)*s*.2, s*.25, wood, trim)
			}
		}
		if k == BTech {
			for i := 0; i < 5; i++ {
				a := float64(i) * math.Pi * 2 / 5
				fhbdStandingStone(m, math.Cos(a)*s*.3, math.Sin(a)*s*.3, .1, s*.45, s*.05, stone, c.Glow)
			}
		}
	case BBarracks:
		hall(-s*.16, 0, s*.4, s*.7, h)
		for i := 0; i < 3; i++ {
			y := s * (-.25 + float64(i)*.25)
			if undead {
				m.Box(s*.05, y-.06, .12, s*.3, y+.06, .2, stone, trim)
				fhbdStandingStone(m, s*.07, y, .2, s*.15, s*.04, stone, c.Glow)
			} else {
				m.Rod(v3(s*.2, y, .1), v3(s*.2, y, s*.4), .025, .025, 6, wood)
				m.Rod(v3(s*.1, y, s*.32), v3(s*.3, y, s*.32), .018, .018, 5, trim)
			}
		}
	case BArchery:
		hall(-s*.28, 0, s*.25, s*.7, h*.7)
		for i := 0; i < 3; i++ {
			y := s * (-.28 + float64(i)*.28)
			m.Rod(v3(s*.22, y, .1), v3(s*.22, y, s*.5), .025, .025, 6, wood)
			m.Rod(v3(s*.22-.02, y, s*.4), v3(s*.22+.02, y, s*.4), s*.095, s*.095, 10, trim)
			m.Rod(v3(s*.25, y, s*.4), v3(s*.26, y, s*.4), s*.04, s*.04, 10, c.PC)
		}
	case BSiege:
		hall(-s*.22, 0, s*.33, s*.72, h*.8)
		if beast {
			for i := 0; i < 5; i++ {
				m.Sphere(s*(.1+.09*float64(i%2)), s*(-.24+.11*float64(i)), .2, s*.1, 7, stone)
			}
		} else {
			for _, side := range []float64{-1, 1} {
				m.Rod(v3(s*.03, side*s*.19, .25), v3(s*.4, side*s*.19, .32), .065, .05, 8, c.Metal)
			}
			m.Box(s*.01, -s*.32, .12, s*.42, s*.32, .19, wood, wood)
		}
	case BStable, BNursery, BAirbase:
		hall(-s*.25, 0, s*.3, s*.7, h*.7)
		for _, side := range []float64{-1, 1} {
			for i := 0; i < 5; i++ {
				x := s * (-.04 + float64(i)*.1)
				m.Rod(v3(x, side*s*.34, .1), v3(x, side*s*.34, s*.32), .02, .02, 5, wood)
			}
		}
		if k == BAirbase {
			fhbdStandingStone(m, s*.16, 0, .1, s*.8, s*.18, stone, trim)
			m.Cylinder(s*.16, 0, s*.78, .08, s*.22, 9, wood)
			m.Sphere(s*.16, 0, s*.85, s*.065, 8, c.Acc)
		} else if k == BStable {
			m.Box(s*.16, -s*.1, .12, s*.34, s*.1, .2, wood, trim)
		} else {
			for i := 0; i < 3; i++ {
				m.Cone(s*.16, s*(-.2+float64(i)*.2), .14, .18, .06, 6, hexc(0xa89c5e))
			}
		}
	case BDock:
		for j := -3; j <= 3; j++ {
			y := float64(j) * s * .1
			m.Box(-s*.43, y-.035, .11, s*.43, y+.035, .17, wood, wood.Scale(1.12))
		}
		hall(-s*.24, 0, s*.3, s*.5, h*.65)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(s*.33, side*s*.32, -.1), v3(s*.33, side*s*.32, s*.42), .04, .035, 6, wood)
		}
		flag(-s*.25, 0, h)
	case BMining:
		hall(-s*.22, s*.18, s*.35, s*.35, h*.65)
		for i := 0; i < 6; i++ {
			x, y := s*(.03+float64(i%3)*.12), s*(-.23+float64(i/3)*.25)
			fhbdStandingStone(m, x, y, .12, s*(.15+.03*float64(i%3)), s*.065, stone, c.Glow)
		}
	case BLumber:
		hall(-s*.2, s*.08, s*.38, s*.55, h*.65)
		for i := 0; i < 5; i++ {
			y := s * (-.3 + float64(i)*.13)
			m.Rod(v3(s*.02, y, .2), v3(s*.4, y, .2), .055, .055, 7, wood)
		}
	case BBlacksmith:
		hall(-s*.1, s*.14, s*.58, s*.42, h*.8)
		m.Box(-s*.1, -s*.28, .13, s*.24, -s*.05, .35, stone, c.Metal)
		m.GlowDot(hexc(0xf38940), v3(-s*.05, -s*.23, .25), s*.08)
		fhbdBldTower(m, -s*.29, s*.2, .1, s*.065, s*.7, stone, trim, c.Glow, false)
	case BMarket:
		for _, side := range []float64{-1, 1} {
			hall(-s*.12, side*s*.23, s*.48, s*.27, h*.55)
		}
		for i := 0; i < 3; i++ {
			m.Box(s*.21, s*(-.25+float64(i)*.2), .13, s*.36, s*(-.14+float64(i)*.2), .28, wood, trim)
		}
		flag(s*.25, 0, .28)
	case BMill:
		hall(-s*.12, 0, s*.54, s*.6, h*.85)
		for i := 0; i < 3; i++ {
			m.Cylinder(s*.28, s*(-.22+float64(i)*.22), .1, s*.26, s*.07, 8, wood)
		}
	case BHouse:
		hall(0, 0, s*.66, s*.63, h*.8)
		if undead {
			m.Box(s*.2, -s*.13, .11, s*.38, s*.13, .22, stone, trim)
		} else if beast {
			fhbdSkull(m, v3(s*.25, 0, h*.75), s*.075, trim, c.Glow)
		}
	default:
		return false
	}
	return true
}

func fhbdSkull(m *Mesh, p V3, r float64, bone, eye RGB) {
	m.Sphere(p.X, p.Y, p.Z, r, 8, bone)
	m.Box(p.X+r*.3, p.Y-r*.5, p.Z-r*.7, p.X+r*.9, p.Y+r*.5, p.Z-r*.2, bone, bone.Scale(.9))
	for _, s := range []float64{-1, 1} {
		m.Sphere(p.X+r*.82, p.Y+s*r*.4, p.Z+r*.08, r*.24, 6, hexc(0x202327))
		m.GlowDot(eye, p.Add(v3(r*.98, s*r*.4, r*.08)), r*.12)
	}
	for i := -1; i <= 1; i++ {
		m.Rod(p.Add(v3(r*.89, float64(i)*r*.24, -r*.3)), p.Add(v3(r*.92, float64(i)*r*.24, -r*.65)), r*.06, r*.04, 4, bone.Scale(1.12))
	}
}

func fhbdHorn(m *Mesh, p V3, side, scale float64, col RGB) {
	a := p.Add(v3(-.10*scale, side*.17*scale, .1*scale))
	b := p.Add(v3(.04*scale, side*.27*scale, .26*scale))
	m.Rod(p, a, .055*scale, .035*scale, 7, col)
	m.Rod(a, b, .035*scale, .002*scale, 7, col.Scale(1.2))
}

func fhboRoof(m *Mesh, x, y, z, w, d, h float64, col, trim RGB, kind string) {
	switch kind {
	case "fhb_seonhwan":
		for i := 0; i < 3; i++ {
			t := float64(i) / 3
			scale := 1 - t*.48
			hh := h * .29
			m.Hip(x-w*scale/2, y-d*scale/2, x+w*scale/2, y+d*scale/2, z+t*h, hh, .04, .32, col)
			m.Rod(v3(x-w*scale/2, y-d*scale/2, z+t*h), v3(x-w*scale*.56, y-d*scale*.56, z+t*h+.09), .025, .01, 6, trim)
			m.Rod(v3(x+w*scale/2, y+d*scale/2, z+t*h), v3(x+w*scale*.56, y+d*scale*.56, z+t*h+.09), .025, .01, 6, trim)
		}
	case "fhb_silien":
		m.Hip(x-w/2, y-d/2, x+w/2, y+d/2, z, h*1.3, .04, .15, col)
		m.Rod(v3(x, y, z+h*1.2), v3(x, y, z+h*1.65), .018, .005, 6, trim)
	default:
		m.GableX(x-w/2, y-d/2, x+w/2, y+d/2, z, h, .04, col, trim)
	}
}

func fhboBldTower(m *Mesh, x, y, z, r, h float64, c *SFBCtx, stone, roof RGB) {
	if c.F.Key == "fhb_silien" {
		m.Frustum(x, y, z, h, r, r*.65, 8, stone)
	} else {
		m.BevelBox(WorldFrame().At(x, y, z+h/2), r, r, h/2, .035, stone, stone.Scale(1.1))
	}
	fhboRoof(m, x, y, z+h, r*2.2, r*2.2, r*1.5, roof, c.Acc, c.F.Key)
	for _, s := range []float64{-1, 1} {
		m.BevelBox(WorldFrame().At(x+r+.006, y+s*r*.4, z+h*.65), .006, r*.17, h*.14, .008, hexc(0x243340), c.Acc)
	}
	m.Box(x+r+.01, y-r*.22, z+.06, x+r+.025, y+r*.22, z+h*.42, hexc(0x514536), c.Acc)
}

func fhboBuildingMesh(out *Mesh, k BKind, c *SFBCtx) bool {
	m := NewMesh()
	m.ZBuf = true
	s := c.S
	stone := hexc(0xaaa899)
	roof := hexc(0x943e35)
	wood := hexc(0x71553c)
	switch c.F.Key {
	case "fhb_seonhwan":
		stone = hexc(0xc9bba0)
		roof = hexc(0x398273)
	case "fhb_silien":
		stone = hexc(0xd3d9d2)
		roof = hexc(0x547f9b)
	}
	roof = roof.Mix(c.PC, .15)
	m.SetMat(MatStone)
	m.BevelBox(WorldFrame().At(0, 0, .035), s*.48, s*.48, .035, .025, stone.Scale(.75), stone.Scale(.9))
	hall := func(x, y, w, d, h float64) {
		m.BevelBox(WorldFrame().At(x, y, .07+h/2), w/2, d/2, h/2, .025, stone, stone.Scale(1.08))
		fhboRoof(m, x, y, .07+h, w*1.08, d*1.08, h*.65, roof, c.Acc, c.F.Key)
		for j := -1; j <= 1; j++ {
			yy := y + float64(j)*d*.25
			m.Box(x+w/2+.005, yy-.04, .07+h*.45, x+w/2+.015, yy+.04, .07+h*.75, hexc(0x34404a), c.Acc)
		}
		m.Box(x+w/2+.016, y-.09, .07, x+w/2+.027, y+.09, .07+h*.4, wood, wood)
	}
	fence := func() {
		for _, q := range []float64{-1, 1} {
			for i := 0; i < 7; i++ {
				x := s * (-.36 + float64(i)*.12)
				m.Rod(v3(x, q*s*.37, .07), v3(x, q*s*.37, .34), .02, .02, 5, wood)
			}
			m.Rod(v3(-s*.4, q*s*.37, .27), v3(s*.4, q*s*.37, .27), .022, .022, 5, wood)
		}
	}
	switch k {
	case BFarm:
		m.Box(-s*.44, -s*.44, .06, s*.44, s*.44, .09, hexc(0x6f5438), hexc(0x826141))
		for y := -3; y <= 3; y++ {
			for x := -3; x <= 3; x++ {
				px, py := float64(x)*s*.115, float64(y)*s*.115
				m.Rod(v3(px, py, .09), v3(px, py, .24), .012, .007, 4, hexc(0x7e9753))
				m.Cone(px, py, .2, .12, .035, 5, hexc(0xc6ad59))
			}
		}
	case BWall, BPalisade:
		if k == BPalisade {
			for i := 0; i < 8; i++ {
				x := -s*.45 + float64(i)*s*.13
				m.Cylinder(x, 0, .07, .62, .055, 6, wood)
				m.Cone(x, 0, .69, .13, .055, 6, wood)
			}
		} else {
			m.BevelBox(WorldFrame().At(0, 0, .45), s*.5, .17, .4, .025, stone, stone)
			for i := -2; i <= 2; i++ {
				x := float64(i) * s * .2
				m.Box(x-.065, -.2, .85, x+.065, .2, 1.02, stone, stone.Scale(1.1))
			}
		}
	case BGate, BPalGate:
		for _, q := range []float64{-1, 1} {
			fhboBldTower(m, q*s*.34, 0, .07, s*.12, s*.5, c, stone, roof)
		}
		m.Box(-s*.3, -s*.13, s*.43, s*.3, s*.13, s*.55, stone, c.Acc)
		for i := -3; i <= 3; i++ {
			x := float64(i) * s * .06
			m.Rod(v3(x, 0, .08), v3(x, 0, s*.45), .019, .019, 5, wood)
		}
	case BTower, BDefInf, BDefVeh, BDefAir:
		fhboBldTower(m, 0, 0, .07, s*.23, s*.72, c, stone, roof)
		switch k {
		case BDefVeh:
			m.Rod(v3(.05, 0, s*.78), v3(s*.5, 0, s*.78), .08, .065, 10, c.Metal)
		case BDefInf:
			fhboBow(m, v3(s*.23, 0, s*.69), wood, c.Acc, true)
		case BDefAir:
			m.Cone(0, 0, s*.98, s*.22, s*.09, 6, c.Glow)
		}
	case BPowerGen, BShieldGen:
		m.Cylinder(0, 0, .07, .15, s*.33, 8, stone)
		m.Cylinder(0, 0, .22, .12, s*.25, 8, c.Acc)
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			x, y := math.Cos(a)*s*.3, math.Sin(a)*s*.3
			m.Rod(v3(x, y, .1), v3(x*.8, y*.8, s*.6), .06, .04, 7, stone)
			m.GlowDot(c.Glow, v3(x*.8, y*.8, s*.62), .06)
		}
		if k == BShieldGen {
			m.Dome(0, 0, .3, s*.22, .18, 10, c.Glow)
			for i := 0; i < 8; i++ {
				a := float64(i) * math.Pi / 4
				b := a + math.Pi/4
				m.Rod(v3(math.Cos(a)*s*.22, math.Sin(a)*s*.22, .5), v3(math.Cos(b)*s*.22, math.Sin(b)*s*.22, .5), .018, .018, 5, c.Acc)
			}
		} else {
			m.Frustum(0, 0, .3, s*.4, s*.13, s*.08, 6, c.Acc)
			m.Cone(0, 0, s*.6, s*.25, s*.12, 6, c.Glow)
		}
	case BWonder:
		hall(0, 0, s*.56, s*.58, s*.43)
		if c.F.Key == "fhb_halfmen" {
			for i := 0; i < 5; i++ {
				step := float64(i)
				m.Box(s*.25+step*s*.035, -s*.27, .07, s*.47, s*.27, .07+(5-step)*s*.06, stone, stone.Scale(1.05))
			}
			for _, q := range []float64{-1, 1} {
				fhboBldTower(m, -s*.25, q*s*.29, .07, s*.12, s*.58, c, stone, roof)
				m.Box(s*.17, q*s*.23-.05, s*.1, s*.28, q*s*.23+.05, s*.6, c.Acc, c.Acc)
			}
			m.Rod(v3(s*.31, -s*.16, s*.66), v3(s*.31, s*.16, s*.66), .035, .035, 7, c.Acc)
			m.BevelBox(WorldFrame().At(s*.31, 0, s*.66), .05, s*.11, s*.08, .02, c.Acc, c.Acc)
		} else if c.F.Key == "fhb_seonhwan" {
			for _, q := range []float64{-1, 1} {
				hall(-s*.12, q*s*.32, s*.48, s*.2, s*.24)
				fhboBldTower(m, s*.3, q*s*.32, .07, s*.1, s*.44, c, stone, roof)
			}
			m.BevelBox(WorldFrame().At(0, 0, s*.7), s*.14, s*.14, s*.155, .035, stone, stone.Scale(1.08))
			fhboRoof(m, 0, 0, s*.85, s*.45, s*.45, s*.24, roof, c.Acc, c.F.Key)
		} else {
			for _, x := range []float64{-.3, .3} {
				for _, y := range []float64{-.3, .3} {
					fhboBldTower(m, x*s, y*s, .07, s*.11, s*.6, c, stone, roof)
				}
			}
			fhboBldTower(m, -s*.1, 0, s*.42, s*.12, s*.53, c, stone, roof)
		}
	case BTownCenter:
		hall(-s*.08, 0, s*.58, s*.58, s*.31)
		hall(s*.28, s*.16, s*.22, s*.29, s*.2)
		fhboBldTower(m, -s*.26, -s*.22, .07, s*.12, s*.52, c, stone, roof)
	case BHouse:
		hall(-s*.1, 0, s*.58, s*.62, s*.28)
		hall(s*.25, s*.18, s*.24, s*.27, s*.17)
		m.Cylinder(-s*.25, s*.13, .2, s*.48, s*.045, 6, stone.Scale(.7))
	case BBarracks:
		hall(-s*.18, 0, s*.4, s*.68, s*.33)
		fence()
		for i := 0; i < 4; i++ {
			y := s * (-.24 + float64(i)*.16)
			m.Rod(v3(s*.16, y, .08), v3(s*.2, y, s*.35), .018, .018, 5, wood)
			m.Box(s*.15, y-.055, s*.21, s*.22, y+.055, s*.3, c.Metal, c.Acc)
		}
	case BArchery:
		hall(-s*.24, 0, s*.32, s*.65, s*.25)
		for i := -1; i <= 1; i++ {
			y := float64(i) * s * .23
			m.Rod(v3(s*.3, y, .08), v3(s*.3, y, s*.25), .02, .02, 5, wood)
			m.Sphere(s*.3, y, s*.29, s*.07, 8, c.Sec)
			m.GlowDot(c.Acc, v3(s*.37, y, s*.29), s*.025)
		}
	case BStable, BNursery:
		hall(-s*.22, 0, s*.38, s*.64, s*.27)
		fence()
		for _, y := range []float64{-.2, .2} {
			m.Box(s*.05, y*s-.08, .08, s*.25, y*s+.08, .17, wood, hexc(0xb9a76b))
		}
		if k == BNursery {
			m.Dome(s*.22, 0, .08, s*.13, s*.2, 8, hexc(0xb9a76b))
		} else {
			m.Rod(v3(s*.2, 0, .1), v3(s*.2, 0, s*.45), .03, .03, 6, wood)
			m.Face(c.PC, v3(s*.2, 0, s*.45), v3(s*.35, 0, s*.42), v3(s*.2, 0, s*.34))
		}
	case BSiege, BBlacksmith:
		hall(-s*.16, 0, s*.5, s*.62, s*.3)
		m.Cylinder(-s*.31, s*.16, .1, s*.65, s*.07, 8, stone.Scale(.7))
		m.Box(s*.07, -s*.18, .08, s*.36, s*.18, s*.22, stone, c.Metal)
		m.GlowDot(hexc(0xffa33d), v3(s*.36, 0, s*.15), s*.065)
		if k == BSiege {
			m.Rod(v3(s*.13, 0, s*.25), v3(s*.43, 0, s*.34), .075, .06, 8, c.Metal)
		} else {
			m.BevelBox(WorldFrame().At(s*.24, s*.24, s*.18), s*.09, s*.05, s*.035, .01, c.Metal, c.Metal)
		}
	case BAirbase:
		hall(-s*.26, 0, s*.32, s*.7, s*.32)
		m.Cylinder(s*.16, 0, .08, s*.22, s*.22, 10, stone)
		if c.F.Key == "fhb_halfmen" || c.F.Key == "fhb_seonhwan" {
			for _, q := range []float64{-1, 1} {
				m.Rod(v3(s*.15, q*s*.3, .1), v3(s*.15, q*s*.3, s*.7), .035, .035, 7, c.Acc)
			}
			m.Rod(v3(s*.15, -s*.3, s*.7), v3(s*.15, s*.3, s*.7), .04, .04, 7, c.Acc)
			m.Rod(v3(s*.15, 0, s*.7), v3(s*.15, 0, s*.4), .008, .008, 4, c.Metal)
		} else {
			for i := 0; i < 12; i++ {
				a := float64(i) * math.Pi / 6
				m.Rod(v3(s*.16+math.Cos(a)*s*.23, math.Sin(a)*s*.23, s*.23), v3(s*.16+math.Cos(a+.9)*s*.23, math.Sin(a+.9)*s*.23, s*.3), .025, .025, 5, wood)
			}
		}
	case BCastle:
		hall(0, 0, s*.56, s*.54, s*.38)
		for _, q := range []float64{-1, 1} {
			fhboBldTower(m, s*.27, q*s*.28, .07, s*.11, s*.5, c, stone, roof)
		}
		m.Box(s*.2, -s*.14, .07, s*.37, s*.14, s*.31, wood, c.Acc)
	case BMonastery, BUniversity, BTech:
		hall(-s*.06, 0, s*.58, s*.6, s*.36)
		fhboBldTower(m, -s*.27, s*.21, .07, s*.12, s*.6, c, stone, roof)
		switch k {
		case BMonastery:
			m.Cylinder(s*.28, 0, .08, s*.12, s*.16, 8, c.Acc)
			m.Cone(s*.28, 0, s*.2, s*.27, s*.08, 6, c.Glow)
		case BUniversity:
			for i := 0; i < 3; i++ {
				m.Box(s*.22, s*(-.2+float64(i)*.15), .08, s*.36, s*(-.1+float64(i)*.15), s*.23, wood, c.Acc)
			}
		case BTech:
			m.Rod(v3(s*.25, 0, .08), v3(s*.25, 0, s*.5), .03, .03, 7, c.Acc)
			m.Sphere(s*.25, 0, s*.53, s*.12, 10, c.Glow)
		}
	case BSpecA:
		hall(-s*.16, -s*.12, s*.5, s*.45, s*.34)
		hall(s*.2, s*.2, s*.34, s*.33, s*.24)
		for i := 0; i < 3; i++ {
			y := s * (-.3 + float64(i)*.27)
			m.Rod(v3(s*.36, y, .07), v3(s*.36, y, s*.44), .017, .017, 5, c.Acc)
			m.Face(c.PC, v3(s*.36, y, s*.43), v3(s*.45, y, s*.37), v3(s*.36, y, s*.32))
		}
	case BSpecB:
		m.Cylinder(0, 0, .07, s*.14, s*.36, 10, stone)
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			fhboBldTower(m, math.Cos(a)*s*.31, math.Sin(a)*s*.31, .08, s*.07, s*.42, c, stone, roof)
		}
		m.Cone(0, 0, s*.23, s*.46, s*.2, 6, c.Glow)
	case BDock:
		for i := -3; i <= 3; i++ {
			x := float64(i) * s * .13
			m.Box(x-s*.05, -s*.44, .06, x+s*.05, s*.44, .12, wood, wood.Scale(1.1))
		}
		hall(-s*.23, 0, s*.35, s*.61, s*.26)
		m.Rod(v3(s*.22, s*.3, .1), v3(s*.22, s*.3, s*.55), .04, .04, 6, wood)
		m.Rod(v3(s*.22, s*.3, s*.55), v3(s*.22, -s*.2, s*.55), .035, .035, 6, wood)
		m.Rod(v3(s*.22, -s*.2, s*.55), v3(s*.22, -s*.2, .15), .007, .007, 4, c.Metal)
	case BMill:
		hall(-s*.12, 0, s*.55, s*.57, s*.3)
		m.Rod(v3(s*.2, 0, s*.45), v3(s*.3, 0, s*.45), .04, .04, 6, wood)
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			m.Rod(v3(s*.31, 0, s*.45), v3(s*.31, math.Cos(a)*s*.33, s*.45+math.Sin(a)*s*.33), .03, .03, 6, wood)
		}
	case BLumber:
		hall(-s*.2, 0, s*.4, s*.6, s*.23)
		for i := 0; i < 5; i++ {
			y := s * (-.24 + float64(i)*.12)
			m.Rod(v3(s*.02, y, .15), v3(s*.42, y, .15), .07, .07, 8, wood)
		}
	case BMining:
		hall(-s*.18, 0, s*.44, s*.5, s*.25)
		m.Cone(s*.2, 0, .07, s*.31, s*.2, 6, hexc(0x747b7c))
		m.Box(s*.28, -.11, .07, s*.4, .11, s*.24, c.Metal, c.Metal)
		m.Rod(v3(s*.1, s*.2, .08), v3(s*.1, s*.2, s*.6), .03, .03, 6, wood)
		m.Rod(v3(s*.1, s*.2, s*.6), v3(s*.4, s*.2, s*.6), .03, .03, 6, wood)
	case BMarket:
		hall(-s*.2, 0, s*.4, s*.7, s*.3)
		for i := -1; i <= 1; i++ {
			y := float64(i) * s * .27
			m.Box(s*.05, y-s*.1, .08, s*.37, y+s*.1, s*.19, wood, wood)
			m.Hip(s*.01, y-s*.13, s*.4, y+s*.13, s*.27, s*.13, .02, .4, c.PC)
			for _, yy := range []float64{-1, 1} {
				m.Rod(v3(s*.35, y+yy*s*.1, .08), v3(s*.35, y+yy*s*.1, s*.31), .012, .012, 5, wood)
			}
		}
	default:
		hall(0, 0, s*.62, s*.62, s*.3)
	}
	if k != BFarm && k != BWall && k != BGate && k != BPalisade && k != BPalGate {
		sfFlag(m, -s*.35, -s*.35, .08, c.PC)
	}
	m.Transform(func(p V3) V3 {
		return p.Add(v3(s/2, s/2, 0))
	})
	out.ZBuf = true
	out.Append(m)
	return true
}

func fhboBow(m *Mesh, p V3, wood, metal RGB, cross bool) {
	if cross {
		m.Rod(p.Add(v3(-.16, 0, 0)), p.Add(v3(.42, 0, 0)), .03, .025, 6, wood)
		p = p.Add(v3(.18, 0, 0))
	}
	a, b := p.Add(v3(-.05, -.28, -.02)), p.Add(v3(-.05, .28, .02))
	mid := p.Add(v3(.12, 0, 0))
	m.Rod(a, mid, .018, .023, 6, wood)
	m.Rod(mid, b, .023, .018, 6, wood)
	m.Rod(a, b, .004, .004, 4, metal)
	m.Rod(p.Add(v3(-.16, 0, 0)), p.Add(v3(.4, 0, 0)), .008, .006, 5, wood)
}

func fhbwRoleBuilding(dst *Mesh, k BKind, c *SFBCtx, stone, wood, bone, cloth RGB) bool {
	if k == BTownCenter || k == BCastle {
		return false
	}
	m := NewMesh()
	hall := func(x, y, w, d, h float64) {
		fhbwSmallHall(m, c, x, y, w, d, h, stone, wood, bone, cloth)
	}
	pole := func(x, y, h float64) {
		m.Rod(v3(x, y, .025), v3(x, y, h), .015, .012, 6, wood)
	}
	fence := func(x0, y0, x1, y1, h float64) {
		m.Rod(v3(x0, y0, h*.62), v3(x1, y1, h*.62), .014, .014, 6, wood)
		for i := 0; i <= 6; i++ {
			q := float64(i) / 6
			x, y := x0+(x1-x0)*q, y0+(y1-y0)*q
			pole(x, y, h)
			m.Cone(x, y, h, .045, .015, 5, bone)
		}
	}
	crystal := func(x, y, z, r, h float64) {
		m.Cylinder(x, y, z, .04, r*1.2, 8, c.Acc)
		m.Cone(x, y, z+.04, h, r, 6, c.Glow)
	}
	switch k {
	case BHouse:
		hall(-.16, -.1, .21, .22, .2)
		hall(.2, .18, .16, .18, .14)
		for _, y := range []float64{-.25, .05} {
			m.Box(-.36, y, .02, -.29, y+.12, .06, wood, wood)
		}
	case BMill:
		hall(-.2, -.17, .2, .22, .18)
		for i := 0; i < 3; i++ {
			x := -.12 + float64(i)*.22
			m.Cylinder(x, .22, .025, .25, .095, 10, bone.Mix(wood, .35))
			m.Cone(x, .22, .275, .09, .11, 8, cloth)
			m.Cylinder(x, .22, .06, .018, .098, 10, wood)
			m.Cylinder(x, .22, .2, .018, .098, 10, wood)
		}
	case BLumber:
		hall(-.24, 0, .17, .37, .16)
		for i := 0; i < 5; i++ {
			y := -.26 + float64(i)*.105
			m.Rod(v3(.02, y, .065), v3(.37, y, .065), .04, .04, 8, wood)
			m.Rod(v3(.06, y, .14), v3(.32, y, .14), .035, .035, 8, wood.Scale(1.15))
		}
		for _, y := range []float64{-.25, .25} {
			pole(.02, y, .35)
			pole(.35, y, .35)
		}
		m.Rod(v3(.02, -.25, .35), v3(.35, .25, .35), .02, .02, 6, c.Metal)
	case BMining:
		for i := 0; i < 7; i++ {
			a := float64(i) * math.Pi * 2 / 7
			m.Cone(math.Cos(a)*.18, math.Sin(a)*.2, .025, .22+float64(i%3)*.07, .14, 7, stone)
		}
		m.Box(.12, -.16, .025, .31, .16, .2, wood, wood)
		m.Box(.311, -.11, .025, .316, .11, .165, c.Dark, c.Dark)
		m.Rod(v3(.03, -.27, .02), v3(.03, -.27, .43), .025, .02, 7, wood)
		m.Rod(v3(.03, -.27, .43), v3(.34, -.27, .43), .025, .02, 7, wood)
		m.Rod(v3(.31, -.27, .42), v3(.31, -.27, .2), .005, .005, 5, c.Metal)
		m.Box(.24, -.34, .08, .37, -.2, .18, wood, c.Metal)
		if c.F.Key == "fhb_deep" {
			crystal(-.05, .05, .3, .08, .28)
		}
	case BBarracks:
		hall(-.17, -.05, .24, .34, .26)
		fence(.14, -.35, .4, -.35, .23)
		fence(.4, -.35, .4, .35, .23)
		for _, y := range []float64{-.2, .03, .25} {
			pole(.24, y, .3)
			m.Rod(v3(.18, y, .24), v3(.32, y, .24), .018, .018, 6, wood)
			fhbwShield(m, v3(.27, y, .18), .067, c.PC, c.Metal)
		}
	case BArchery:
		hall(-.27, 0, .15, .34, .19)
		for i := 0; i < 3; i++ {
			y := -.25 + float64(i)*.25
			pole(.25, y, .25)
			m.Rod(v3(.22, y, .24), v3(.28, y, .24), .1, .1, 10, bone)
			m.Rod(v3(.282, y, .24), v3(.29, y, .24), .045, .045, 10, c.PC)
			m.Rod(v3(-.02, y-.04, .025), v3(.18, y-.04, .025), .008, .004, 5, wood)
		}
		fence(-.1, -.4, .38, -.4, .18)
		fence(-.1, .4, .38, .4, .18)
	case BStable, BSpecB:
		hall(-.25, -.13, .16, .26, .21)
		fence(-.06, -.4, .4, -.4, .29)
		fence(.4, -.4, .4, .4, .29)
		fence(-.06, .4, .4, .4, .29)
		fhbwBoneArch(m, .13, 0, .025, .24, ternF(k == BSpecB, .58, .38), bone)
		if k == BSpecB {
			m.Cylinder(.16, 0, .025, .04, .21, 12, c.Dark)
			for i := 0; i < 8; i++ {
				a := float64(i) * math.Pi / 4
				m.Rod(v3(.16+math.Cos(a)*.2, math.Sin(a)*.2, .025), v3(.16+math.Cos(a)*.2, math.Sin(a)*.2, .2), .02, .012, 6, c.Metal)
			}
		}
	case BSiege:
		for _, x := range []float64{-.38, .02} {
			for _, y := range []float64{-.36, .28} {
				pole(x, y, .36)
			}
		}
		fhbwRoof(m, -.18, -.04, .36, .22, .35, .13, cloth)
		m.Box(-.35, -.3, .05, .06, .16, .09, wood, wood)
		m.Box(.04, -.23, .1, .37, .16, .16, wood, c.PC)
		for _, x := range []float64{.08, .3} {
			for _, y := range []float64{-.23, .16} {
				fhbwWheel(m, v3(x, y, .09), .085, wood)
			}
		}
		m.Rod(v3(.04, -.04, .23), v3(.39, -.04, .3), .075, .06, 10, c.Metal)
		pole(-.1, .36, .57)
		m.Rod(v3(-.1, .36, .56), v3(.34, .36, .56), .022, .018, 6, wood)
		m.Rod(v3(.32, .36, .55), v3(.32, .36, .28), .005, .005, 5, c.Metal)
		if c.F.Key == "fhb_orius" {
			crystal(.08, -.04, .31, .08, .2)
		}
	case BAirbase:
		if c.F.Key == "fhb_deep" {
			hall(-.19, 0, .23, .32, .18)
			m.Ellipsoid(v3(-.15, 0, .45), v3(.2, 0, .5), .19, 12, c.Sec)
			for _, y := range []float64{-.12, .12} {
				m.Rod(v3(-.05, y, .2), v3(-.05, y, .47), .01, .01, 5, c.Acc)
			}
			crystal(.25, .24, .03, .08, .19)
		} else {
			m.Frustum(-.15, 0, .025, .45, .26, .14, 9, stone)
			m.Dome(-.15, 0, .48, .23, .065, 10, wood)
			for i := 0; i < 10; i++ {
				a := float64(i) * math.Pi / 5
				m.Rod(v3(-.15+math.Cos(a)*.13, math.Sin(a)*.13, .49), v3(-.15+math.Cos(a)*.25, math.Sin(a)*.25, .6), .012, .006, 5, bone)
			}
			for i := 0; i < 3; i++ {
				m.Sphere(-.15+float64(i-1)*.075, 0, .54, .05, 8, bone)
			}
			hall(.23, .23, .16, .17, .12)
			m.Rod(v3(.06, -.1, .02), v3(.03, -.1, .49), .012, .012, 5, wood)
			m.Rod(v3(.16, -.1, .02), v3(.13, -.1, .49), .012, .012, 5, wood)
			for i := 0; i < 6; i++ {
				z := .05 + float64(i)*.07
				m.Rod(v3(.06-z*.06, -.1, z), v3(.16-z*.06, -.1, z), .009, .009, 5, wood)
			}
		}
	case BBlacksmith:
		hall(-.24, .1, .17, .28, .18)
		m.Frustum(.18, -.08, .025, .25, .19, .12, 10, stone)
		m.Cylinder(.18, -.08, .26, .38, .065, 8, stone)
		m.Box(.3, -.17, .06, .32, .02, .19, c.Dark, c.Dark)
		m.GlowDot(hexc(0xf19b38), v3(.324, -.08, .13), .055)
		m.Box(.06, .25, .03, .25, .36, .16, c.Metal, c.Metal)
		m.Rod(v3(-.01, -.12, .1), v3(.12, -.12, .1), .05, .025, 7, wood)
	case BMarket:
		for i, p := range []V3{v3(-.24, -.24, 0), v3(-.24, .24, 0), v3(.24, .16, 0)} {
			for _, dy := range []float64{-.14, .14} {
				pole(p.X, p.Y+dy, .24)
			}
			fhbwRoof(m, p.X, p.Y, .24, .15, .17, .07, c.PC.Mix(cloth, float64(i)*.25))
			m.Box(p.X-.1, p.Y-.13, .025, p.X+.1, p.Y+.13, .12, wood, bone)
			for j := 0; j < 3; j++ {
				m.Sphere(p.X, p.Y-.07+float64(j)*.065, .15, .025, 6, c.Acc)
			}
		}
		pole(.32, -.3, .38)
		m.Face(c.PC, v3(.32, -.3, .37), v3(.12, -.3, .33), v3(.12, -.3, .23), v3(.32, -.3, .25))
	case BMonastery:
		if c.F.Key == "fhb_orius" {
			fhbwPyramid(m, -.15, 0, .025, .26, .38, 5, stone, c.Acc)
			for _, y := range []float64{-.24, .24} {
				m.Cylinder(.17, y, .025, .37, .045, 7, stone)
				crystal(.17, y, .39, .045, .12)
			}
			crystal(-.15, 0, .42, .09, .2)
		} else {
			m.Cylinder(0, 0, .025, .07, .3, 12, stone)
			fhbwBoneArch(m, -.15, 0, .07, .29, .48, bone)
			fhbwBoneArch(m, .2, 0, .07, .23, .33, bone)
			m.Cylinder(0, 0, .1, .14, .15, 10, c.Metal)
			m.Dome(0, 0, .24, .15, .035, 10, ternRGB(c.F.Key == "fhb_deep", c.Glow, hexc(0x995044)))
			for i := 0; i < 6; i++ {
				a := float64(i) * math.Pi / 3
				m.Cone(math.Cos(a)*.3, math.Sin(a)*.3, .03, .17, .03, 6, bone)
			}
		}
	case BUniversity, BTech:
		hall(-.19, .06, .22, .27, .2)
		m.Cylinder(.22, -.15, .025, .09, .16, 10, stone)
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			b := a + math.Pi/4
			m.Rod(v3(.22+math.Cos(a)*.13, -.15, .3+math.Sin(a)*.13), v3(.22+math.Cos(b)*.13, -.15, .3+math.Sin(b)*.13), .012, .012, 6, c.Acc)
		}
		crystal(.22, -.15, .12, .05, .18)
		if k == BTech {
			m.Cylinder(-.18, .05, .3, .24, .08, 8, stone)
			crystal(-.18, .05, .55, .07, .22)
		}
	case BSpecA:
		hall(-.24, -.19, .18, .19, .2)
		hall(-.24, .23, .18, .17, .15)
		hall(.22, .22, .18, .17, .24)
		for i := 0; i < 3; i++ {
			x := -.05 + float64(i)*.18
			pole(x, -.3, .39)
			m.Face(c.PC.Mix(c.Acc, float64(i)*.25), v3(x, -.3, .38), v3(x+.12, -.3, .34), v3(x+.12, -.3, .21), v3(x, -.3, .24))
		}
	default:
		return false
	}
	m.Transform(func(p V3) V3 {
		return p.Mul(c.S)
	})
	dst.Parts = append(dst.Parts, m.Parts...)
	return true
}

func fhbwSmallHall(m *Mesh, c *SFBCtx, x, y, w, d, h float64, stone, wood, bone, cloth RGB) {
	switch c.F.Key {
	case "fhb_orius":
		for i := 0; i < 3; i++ {
			t := float64(i)
			m.Box(x-w+t*w*.18, y-d+t*d*.18, .025+t*h*.18, x+w-t*w*.18, y+d-t*d*.18, .025+(t+1)*h*.18, stone, stone.Scale(1.08))
		}
		m.Box(x-w*.5, y-d*.5, h*.55, x+w*.5, y+d*.5, h, stone, c.Acc)
		m.Box(x+w*.505, y-d*.22, h*.55, x+w*.52, y+d*.22, h*.88, c.Dark, c.Dark)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(x-w*.6, y+side*d*.55, h*.55), v3(x-w*.6, y+side*d*.55, h*1.18), .017, .012, 6, c.Acc)
			m.Cone(x-w*.6, y+side*d*.55, h*1.18, .05, .025, 5, c.Glow)
		}
	case "fhb_deep":
		m.Box(x-w, y-d, .025, x+w, y+d, h, stone, wood)
		fhbwRoof(m, x-w*.1, y, h, w*1.07, d*1.05, h*.6, cloth)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(x+w, y+side*d, .03), v3(x+w*.85, y+side*d, h*1.03), .013, .013, 6, wood)
			m.Rod(v3(x-w, y+side*d, .03), v3(x+w, y+side*d, h*.9), .012, .012, 6, wood)
		}
		m.Box(x+w+.001, y-d*.32, .03, x+w+.009, y+d*.32, h*.7, c.Dark, c.Dark)
		m.Cylinder(x-w*.5, y-d*.5, h*.5, h*.95, .035, 7, stone)
		m.Cone(x-w*.5, y-d*.5, h*1.45, .08, .04, 5, c.Glow)
	default:
		m.Box(x-w, y-d, .025, x+w, y+d, h*.55, wood, cloth)
		fhbwRoof(m, x, y, h*.55, w*1.05, d*1.04, h*.65, cloth)
		m.Box(x+w+.001, y-d*.4, .025, x+w+.008, y+d*.4, h*.5, c.Dark, c.Dark)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(x+side*w*.8, y-d, .025), v3(x+side*w*.65, y, h*1.13), .012, .01, 6, bone)
			m.Rod(v3(x+side*w*.65, y, h*1.13), v3(x+side*w*.8, y+d, .025), .01, .012, 6, bone)
		}
		fhbwBoneArch(m, x+w*.8, y, .025, d*.42, h*.7, bone)
	}
}

func fhbwRoof(m *Mesh, x, y, z, w, d, h float64, col RGB) {
	m.Face(col, v3(x-w, y-d, z), v3(x-w, y+d, z), v3(x, y+d, z+h), v3(x, y-d, z+h))
	m.Face(col.Scale(.8), v3(x, y-d, z+h), v3(x, y+d, z+h), v3(x+w, y+d, z), v3(x+w, y-d, z))
	for _, s := range []float64{-1, 1} {
		m.Face(col.Scale(.72), v3(x-w, y+s*d, z), v3(x+w, y+s*d, z), v3(x, y+s*d, z+h))
	}
}

func fhbwBoneArch(m *Mesh, x, y, z, w, h float64, bone RGB) {
	for _, s := range []float64{-1, 1} {
		p := v3(x, y+s*w, z)
		q := v3(x+.05, y+s*w*.8, z+h*.65)
		r := v3(x+.08, y+s*w*.23, z+h)
		m.Rod(p, q, w*.17, w*.13, 8, bone)
		m.Rod(q, r, w*.13, .008, 8, bone)
	}
}

func fhbwPyramid(m *Mesh, x, y, z, r, h float64, steps int, stone, trim RGB) {
	for i := 0; i < steps; i++ {
		w := r * (1 - float64(i)*.7/float64(steps))
		z0 := z + h*float64(i)/float64(steps)
		m.Box(x-w, y-w, z0, x+w, y+w, z0+h/float64(steps), stone, stone.Scale(1.08))
	}
	for i := 0; i < steps*2; i++ {
		t := float64(i) / float64(steps*2)
		m.Box(x+r*(1-t*.68), y-r*.2, z+h*t, x+r*(1-t*.68)+r*.1, y+r*.2, z+h*t+.04, trim, trim)
	}
}

func fhbwBuildingMesh(dst *Mesh, k BKind, c *SFBCtx) bool {
	m := NewMesh()
	m.ZBuf = true
	m.SetMat(MatPaint)
	s := c.S
	fac := c.F.Key
	defer func() {
		lim, ext := s/2+.08, 0.0
		for _, part := range m.Parts {
			for _, f := range part.F {
				for _, p := range f.P {
					ext = math.Max(ext, math.Max(math.Abs(p.X), math.Abs(p.Y)))
				}
			}
		}
		if ext > lim {
			k := lim / ext
			m.Transform(func(p V3) V3 {
				return v3(p.X*k, p.Y*k, p.Z)
			})
		}
		m.Transform(func(p V3) V3 {
			return p.Add(v3(s/2, s/2, 0))
		})
		dst.ZBuf = true
		dst.Parts = append(dst.Parts, m.Parts...)
	}()
	if fwwBld(m, k, c) {
		return true
	}
	stone := hexc(0x837e62)
	wood := hexc(0x735239)
	bone := hexc(0xd0bd94)
	cloth := c.Main.Mix(c.PC, .2)
	if fac == "fhb_orius" {
		stone = hexc(0x879b89)
	}
	if fac == "fhb_deep" {
		stone = hexc(0x615d4d)
	}
	m.Box(-s*.47, -s*.47, 0, s*.47, s*.47, .09, stone.Scale(.7), stone)
	if k == BWall || k == BPalisade {
		m.Box(-s*.49, -.13, .09, s*.49, .13, .7, stone, stone.Scale(1.1))
		for i := -3; i <= 3; i++ {
			x := float64(i) * s * .14
			m.Box(x-.04, -.16, .69, x+.04, .16, .89, stone, bone)
		}
		return true
	}
	if k == BGate || k == BPalGate {
		for _, q := range []float64{-1, 1} {
			m.Box(-s*.18, q*s*.37-.13, .08, s*.18, q*s*.37+.13, 1.3, stone, stone)
			m.Cone(0, q*s*.37, 1.3, .3, .22, 7, cloth)
		}
		m.Box(-s*.15, -s*.32, 1.05, s*.15, s*.32, 1.28, wood, cloth)
		for i := -3; i <= 3; i++ {
			m.Rod(v3(0, float64(i)*s*.09, .08), v3(0, float64(i)*s*.09, 1.08), .03, .03, 6, bone)
		}
		return true
	}
	if k == BFarm {
		for j := -3; j <= 3; j++ {
			y := float64(j) * s * .11
			m.Box(-s*.4, y-.025, .09, s*.4, y+.025, .13, wood, wood)
			for i := -3; i <= 3; i++ {
				x := float64(i) * s * .11
				if fac == "fhb_deep" || fac == "fhb_wasteland" {
					m.Cylinder(x, y, .12, .11, .018, 5, bone)
					m.Dome(x, y, .23, .06, .035, 7, cloth)
				} else {
					m.Rod(v3(x, y, .12), v3(x, y, .34), .016, .004, 5, cloth)
					m.Cone(x, y, .28, .13, .038, 6, bone)
				}
			}
		}
		return true
	}
	if k == BNursery {
		for _, side := range []float64{-1, 1} {
			for j := -3; j <= 3; j++ {
				a := float64(j) * s * .13
				m.Rod(v3(a, side*s*.42, .1), v3(a, side*s*.42, .55), .03, .025, 6, wood)
				m.Rod(v3(side*s*.42, a, .1), v3(side*s*.42, a, .55), .03, .025, 6, wood)
			}
			m.Rod(v3(-s*.42, side*s*.42, .4), v3(s*.42, side*s*.42, .4), .022, .022, 6, wood)
			m.Rod(v3(side*s*.42, -s*.42, .4), v3(side*s*.42, s*.42, .4), .022, .022, 6, wood)
		}
		m.Box(-s*.35, -s*.35, .1, -s*.03, -s*.02, .55, wood, cloth)
		fhbwRoof(m, -s*.19, -s*.18, .55, s*.18, s*.2, .25, cloth)
		return true
	}
	if k == BDock {
		for i := -3; i <= 3; i++ {
			x := float64(i) * s * .13
			m.Box(x-.05, -s*.42, .1, x+.05, s*.42, .2, wood, wood.Scale(1.2))
		}
		for _, x := range []float64{-s * .34, s * .34} {
			for _, y := range []float64{-s * .34, s * .34} {
				m.Cylinder(x, y, 0, .5, .045, 6, wood)
			}
		}
		m.Box(-s*.4, -s*.37, .2, -s*.04, s*.1, .68, wood, cloth)
		fhbwRoof(m, -s*.22, -s*.14, .68, s*.22, s*.28, .32, cloth)
		return true
	}
	if k == BWonder {
		fhbwWonder(m, c)
		return true
	}
	if k == BCastle {
		fhbwCastle(m, c, stone, wood, bone, cloth)
		return true
	}
	if k == BTower || k == BDefInf || k == BDefVeh || k == BDefAir || k == BPowerGen || k == BShieldGen {
		if fac == "fhb_orius" {
			fhbwPyramid(m, 0, 0, .09, s*.4, s*.8, 5, stone, c.Acc)
		} else {
			m.Cylinder(0, 0, .09, s*.8, s*.23, 8, stone)
			for _, q := range []float64{-1, 1} {
				m.Rod(v3(q*s*.23, 0, .1), v3(q*s*.16, 0, s*.96), .055, .04, 7, wood)
				m.Rod(v3(0, q*s*.23, .1), v3(0, q*s*.16, s*.96), .055, .04, 7, wood)
			}
		}
		z := s * .9
		m.Cylinder(0, 0, z, .1, s*.3, 8, c.Acc)
		switch k {
		case BDefInf:
			for _, q := range []float64{-1, 1} {
				m.Rod(v3(0, q*.12, z+.16), v3(s*.38, q*.12, z+.2), .035, .035, 7, c.Metal)
			}
		case BDefVeh:
			m.Rod(v3(-.12, 0, z+.16), v3(s*.45, 0, z+.23), .09, .07, 10, c.Metal)
		case BDefAir:
			m.Rod(v3(0, 0, z+.1), v3(s*.32, 0, z+.5), .04, .035, 7, c.Metal)
			fvaDBow(m, v3(s*.2, 0, z+.35), wood, c.Metal)
		case BPowerGen, BShieldGen:
			m.Cone(0, 0, z+.13, s*.42, s*.16, 6, c.Glow)
			if k == BShieldGen {
				for i := 0; i < 4; i++ {
					a := float64(i) * math.Pi / 2
					m.Rod(v3(math.Cos(a)*s*.22, math.Sin(a)*s*.22, z+.1), v3(math.Cos(a)*s*.28, math.Sin(a)*s*.28, z+.42), .03, .015, 7, c.Acc)
				}
			}
		default:
			fhbwRoof(m, 0, 0, z+.1, s*.3, s*.3, s*.32, cloth)
		}
		return true
	}
	if fhbwRoleBuilding(m, k, c, stone, wood, bone, cloth) {
		return true
	}
	big := k == BTownCenter || k == BSpecB
	h := s * (.22 + .035*float64(c.Age))
	if big {
		h = s * .39
	}
	if fac == "fhb_orius" {
		fhbwPyramid(m, -s*.06, -s*.06, .09, s*.39, h, ternI(big, 5, 3), stone, c.Acc)
		m.Box(-s*.2, -s*.2, h+.09, s*.12, s*.12, h+.36, stone, c.Acc)
		fhbwRoof(m, -s*.04, -s*.04, h+.36, s*.22, s*.22, .13, c.Acc)
		for _, q := range []float64{-1, 1} {
			m.Cone(-s*.07, q*s*.18, h+.4, .25, .065, 5, c.Glow)
		}
	} else if fac == "fhb_deep" {
		m.Box(-s*.35, -s*.31, .09, s*.18, s*.27, h, stone, wood)
		fhbwRoof(m, -s*.08, -s*.02, h, s*.3, s*.34, s*.28, cloth)
		for _, q := range []float64{-1, 1} {
			m.Rod(v3(-s*.32, q*s*.25, .1), v3(-s*.25, q*s*.24, h+.12), .035, .035, 6, wood)
			m.Rod(v3(s*.14, q*s*.25, .1), v3(s*.2, q*s*.24, h+.1), .035, .035, 6, wood)
		}
		m.Cylinder(-s*.2, -s*.2, h*.6, h*.85, .075, 7, stone)
		m.Cone(-s*.2, -s*.2, h*1.45, .18, .09, 6, c.Glow)
		m.Box(s*.181, -s*.09, .12, s*.19, s*.09, h*.7, c.Dark, c.Dark)
	} else {
		m.Cylinder(-s*.07, -s*.02, .09, h*.55, s*.32, 10, wood)
		m.Cone(-s*.07, -s*.02, h*.55, s*ternF(fac == "fhb_giants", .34, .49), s*.4, 10, cloth)
		fhbwBoneArch(m, s*.18, 0, .1, s*.17, h*.95, bone)
		m.Face(c.Dark, v3(s*.18, -s*.14, .1), v3(s*.18, s*.14, .1), v3(s*.18, s*.1, h*.7), v3(s*.18, -s*.1, h*.7))
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			m.Rod(v3(-s*.07+math.Cos(a)*s*.37, -s*.02+math.Sin(a)*s*.37, .12), v3(-s*.07+math.Cos(a)*s*.1, -s*.02+math.Sin(a)*s*.1, h*.55+s*.28), .022, .022, 6, bone)
		}
	}
	x, y := s*.27, s*.27
	switch k {
	case BBarracks:
		for _, q := range []float64{-1, 1} {
			m.Rod(v3(x, y+q*s*.07, .1), v3(x, y+q*s*.07, .75), .025, .012, 6, wood)
			fhbwShield(m, v3(x+.02, y+q*s*.07, .45), .12, c.PC, c.Metal)
		}
	case BArchery:
		m.Rod(v3(x, y, .1), v3(x, y, .6), .025, .02, 6, wood)
		m.Rod(v3(x-.04, y, .55), v3(x+.04, y, .55), .14, .14, 10, bone)
		m.Rod(v3(x+.045, y, .55), v3(x+.055, y, .55), .07, .07, 10, c.PC)
	case BStable, BSpecB:
		fhbwBoneArch(m, x, y, .1, s*.12, .68, bone)
		for i := -1; i <= 1; i++ {
			m.Rod(v3(x, y+float64(i)*s*.08, .1), v3(x, y+float64(i)*s*.08, .58), .02, .02, 5, c.Metal)
		}
	case BSiege:
		m.Box(x-.25, y-.15, .1, x+.25, y+.15, .24, wood, wood)
		m.Rod(v3(x-.1, y, .32), v3(x+.38, y, .43), .065, .055, 8, c.Metal)
		fhbwWheel(m, v3(x, y-.18, .2), .15, wood)
		fhbwWheel(m, v3(x, y+.18, .2), .15, wood)
	case BAirbase:
		m.Cylinder(x, y, .1, .65, .035, 7, wood)
		m.Dome(x, y, .7, .23, .09, 10, wood)
		for i := 0; i < 4; i++ {
			a := float64(i) * math.Pi / 2
			m.Rod(v3(x, y, .73), v3(x+math.Cos(a)*.27, y+math.Sin(a)*.27, .83), .015, .008, 5, bone)
		}
	case BMonastery:
		m.Cylinder(x, y, .1, .2, .19, 8, stone)
		m.Cone(x, y, .3, .4, .13, 6, c.Glow)
		fhbwBoneArch(m, x-.05, y, .1, .24, .75, bone)
	case BUniversity, BTech:
		m.Rod(v3(x, y, .1), v3(x, y, 1), .035, .025, 7, wood)
		m.Cylinder(x, y, .78, .1, .2, 10, c.Acc)
		m.Sphere(x, y, .95, .09, 9, c.Glow)
	case BMarket:
		m.Box(x-.21, y-.2, .1, x+.2, y+.2, .37, wood, c.Acc)
		fhbwRoof(m, x, y, .7, .24, .23, .12, c.PC)
		for _, q := range []float64{-1, 1} {
			m.Rod(v3(x, y+q*.2, .1), v3(x, y+q*.2, .7), .02, .02, 5, wood)
		}
	case BBlacksmith:
		m.Cylinder(x, y, .1, .45, .2, 8, stone)
		m.GlowDot(hexc(0xef9c35), v3(x+.2, y, .28), .08)
		m.Box(x-.18, y+.22, .1, x+.13, y+.38, .35, c.Metal, c.Metal)
	case BMining:
		for i := 0; i < 4; i++ {
			m.Cone(x+float64(i%2)*.15, y+float64(i/2)*.12, .1, .25+float64(i)*.03, .08, 6, c.Acc)
		}
	case BLumber:
		for i := 0; i < 4; i++ {
			m.Rod(v3(x-.2, y+float64(i)*.09, .15), v3(x+.22, y+float64(i)*.09, .15), .043, .043, 8, wood)
		}
	case BMill:
		for i := 0; i < 3; i++ {
			m.Cylinder(x, y+float64(i)*.15, .1, .28, .07, 8, bone)
		}
	case BSpecA:
		for i := -1; i <= 1; i++ {
			yy := y + float64(i)*.16
			m.Rod(v3(x, yy, .1), v3(x, yy, .9), .02, .02, 5, wood)
			m.Face(c.PC.Mix(c.Acc, float64(i+1)*.2), v3(x, yy, .87), v3(x+.2, yy, .82), v3(x+.18, yy, .59), v3(x, yy, .63))
		}
	case BTownCenter:
		for _, q := range []float64{-1, 1} {
			m.Cylinder(-s*.28, q*s*.3, .09, s*.55, s*.12, 8, stone)
			m.Cone(-s*.28, q*s*.3, s*.55, .3, s*.16, 7, cloth)
		}
	}
	m.Rod(v3(-s*.27, s*.27, .1), v3(-s*.27, s*.27, h+.55), .018, .018, 6, wood)
	m.Face(c.PC, v3(-s*.27, s*.27, h+.52), v3(-s*.08, s*.27, h+.47), v3(-s*.08, s*.27, h+.3), v3(-s*.27, s*.27, h+.35))
	return true
}

func fhbwWonder(m *Mesh, c *SFBCtx) {
	s := c.S
	stone := hexc(0x827f69)
	bone := hexc(0xd9c6a1)
	switch c.F.Key {
	case "fhb_orius":
		fhbwPyramid(m, 0, 0, .09, s*.44, s*.65, 7, stone, c.Acc)
		m.Box(-s*.12, -s*.12, s*.74, s*.12, s*.12, s*.95, stone, c.Acc)
		for _, q := range []float64{-1, 1} {
			m.Rod(v3(0, q*s*.1, s*.94), v3(0, q*s*.22, s*1.12), .07, .02, 7, c.Acc)
		}
		m.Sphere(0, 0, s*1.07, .16, 10, c.Glow)
	case "fhb_deep":
		m.Box(-s*.28, -s*.28, .09, s*.28, s*.28, s*.23, stone, stone)
		for _, x := range []float64{-s * .22, s * .22} {
			for _, y := range []float64{-s * .22, s * .22} {
				m.Rod(v3(x, y, s*.2), v3(x*.7, y*.7, s*.96), .085, .055, 7, hexc(0x694c34))
			}
		}
		m.Box(-s*.24, -s*.24, s*.78, s*.24, s*.24, s*.85, c.Metal, c.Acc)
		m.Lathe(0, 0, s*.38, s*.43, [][2]float64{{0, s * .19}, {.15, s * .17}, {.6, s * .1}, {1, s * .065}}, 12, c.Acc, true)
		m.Rod(v3(0, 0, s*.43), v3(0, 0, s*.9), .045, .03, 7, c.Metal)
		m.Cone(0, 0, s*.88, s*.5, s*.32, 7, c.Sec)
		for _, q := range []float64{-1, 1} {
			m.Cone(q*s*.31, 0, .09, s*.43, s*.09, 6, c.Glow)
		}
	default:
		for _, q := range []float64{-1, 1} {
			m.Frustum(q*s*.22, 0, .09, s*.47, s*.22, s*.16, 8, stone)
			m.Sphere(q*s*.22, 0, s*.66, s*.2, 10, stone)
			m.Box(q*s*.22-s*.14, -s*.18, s*.3, q*s*.22+s*.14, s*.18, s*.52, stone, stone)
			m.Box(q*s*.22+s*.1, -s*.12, s*.54, q*s*.22+s*.22, s*.12, s*.65, stone.Scale(.8), stone)
			for _, side := range []float64{-1, 1} {
				m.GlowDot(c.Glow, v3(q*s*.22+s*.18, side*s*.065, s*.72), s*.028)
				fhbwTusk(m, v3(q*s*.22+s*.2, side*s*.085, s*.59), v3(q*s*.22+s*.22, side*s*.11, s*.75), s*.03, bone)
				m.Rod(v3(q*s*.22, side*s*.18, s*.43), v3(q*s*.22+s*.12, side*s*.21, s*.26), s*.075, s*.065, 8, stone)
			}
			m.Box(q*s*.22-s*.12, s*.04, s*.5, q*s*.22+s*.12, s*.2, s*.62, stone, stone)
			for _, t := range []float64{-1, 1} {
				m.Cone(q*s*.22+t*s*.08, s*.17, s*.6, s*.14, s*.035, 6, bone)
			}
			m.GlowDot(c.Glow, v3(q*s*.22+s*.07, s*.17, s*.71), s*.025)
		}
	}
}

func fhbwCastle(dst *Mesh, c *SFBCtx, stone, wood, bone, cloth RGB) {
	m := NewMesh()
	m.SetMat(MatPaint)
	switch c.F.Key {
	case "fhb_wasteland":
		fhbwFortCurtain(m, .24, wood, c.Metal, false)
		for _, x := range []float64{-.34, .34} {
			for _, y := range []float64{-.34, .34} {
				m.Frustum(x, y, 0, .35, .105, .085, 8, wood)
				m.Cylinder(x, y, .32, .055, .12, 8, c.Metal)
				for i := 0; i < 6; i++ {
					a := float64(i) * math.Pi / 3
					m.Cone(x+math.Cos(a)*.1, y+math.Sin(a)*.1, .375, .14, .026, 5, c.Metal)
				}
				for _, q := range []float64{-1, 1} {
					m.Rod(v3(x+q*.07, y-.07, .04), v3(x-q*.065, y-.07, .29), .014, .014, 6, bone)
				}
			}
		}
		m.Box(-.29, -.24, 0, .13, .24, .36, stone, c.Metal)
		fhbwRoof(m, -.08, 0, .36, .25, .27, .25, cloth.Scale(.8))
		for _, q := range []float64{-1, 1} {
			m.Box(-.295, q*.19-.025, .12, .14, q*.19+.025, .4, c.Metal, c.Metal)
			m.Rod(v3(-.08, q*.21, .54), v3(-.08, q*.32, .73), .043, .005, 7, bone)
		}
		m.Box(.131, -.105, .015, .142, .105, .28, c.Dark, c.Dark)
		fhbwBoneArch(m, .405, 0, .015, .14, .36, bone)
		m.Box(.35, -.15, .285, .43, .15, .35, c.Metal, c.Metal)
		for _, y := range []float64{-.09, -.03, .03, .09} {
			m.Rod(v3(.435, y, .3), v3(.435, y, .22), .018, .002, 5, bone)
		}
		fhbwFortBanner(m, -.17, .04, .6, .2, wood, c.PC)
	case "fhb_deep":
		fhbwFortCurtain(m, .28, stone, c.Metal, true)
		for i, p := range []V3{v3(-.34, -.33, 0), v3(-.34, .33, 0), v3(.34, -.33, 0), v3(.34, .33, 0)} {
			h := .37 + float64((i+1)%3)*.075
			m.Frustum(p.X, p.Y, 0, h, .105, .08, 7, stone)
			m.Cylinder(p.X, p.Y, h, .045, .115, 7, c.Metal)
			m.Cone(p.X, p.Y, h+.045, .19, .13, 7, cloth.Scale(.75))
			m.Cone(p.X, p.Y, h+.235, .085, .026, 5, c.Glow)
			m.Rod(v3(p.X-.06, p.Y, .03), v3(p.X+.045, p.Y, h*.93), .018, .014, 6, wood)
		}
		m.Box(-.27, -.23, 0, .19, .23, .39, stone, wood)
		m.Box(-.22, -.19, .39, .15, .19, .59, stone.Scale(.9), c.Metal)
		fhbwRoof(m, -.06, 0, .59, .23, .23, .23, cloth)
		m.Box(-.24, -.18, .55, -.04, .05, .83, stone, c.Metal)
		fhbwRoof(m, -.14, -.065, .83, .14, .15, .21, cloth.Scale(.8))
		for _, y := range []float64{-.17, .17} {
			m.Rod(v3(-.24, y, .04), v3(.16, y, .56), .019, .019, 6, wood)
			m.Rod(v3(.08, y, .61), v3(.08, y, .84), .032, .032, 7, c.Metal)
			m.Cone(.08, y, .84, .12, .047, 6, c.Glow)
			m.Rod(v3(.1, y, .47), v3(.34, y*1.94, .29), .025, .025, 7, c.Metal)
		}
		m.Box(.315, -.14, 0, .44, -.105, .34, stone, c.Metal)
		m.Box(.315, .105, 0, .44, .14, .34, stone, c.Metal)
		m.Box(.315, -.14, .26, .44, .14, .34, stone, c.Metal)
		for i := -3; i <= 3; i++ {
			y := float64(i) * .03
			m.Rod(v3(.42, y, .02), v3(.42, y, .265), .009, .009, 5, c.Metal)
		}
		fhbwFortBanner(m, -.16, .065, .82, .22, wood, c.PC)
	case "fhb_orius":
		fhbwFortCurtain(m, .27, stone, c.Acc, true)
		for _, x := range []float64{-.34, .34} {
			for _, y := range []float64{-.34, .34} {
				for i := 0; i < 3; i++ {
					r := .115 - float64(i)*.015
					z := float64(i) * .11
					m.Box(x-r, y-r, z, x+r, y+r, z+.11, stone, stone.Scale(1.08))
				}
				m.Box(x-.105, y-.105, .33, x+.105, y+.105, .37, c.Acc, c.Acc)
				for _, dx := range []float64{-.078, .078} {
					for _, dy := range []float64{-.078, .078} {
						m.Box(x+dx-.026, y+dy-.026, .37, x+dx+.026, y+dy+.026, .46, stone, c.Acc)
					}
				}
				m.Cone(x, y, .37, .16, .04, 6, c.Glow)
			}
		}
		for i := 0; i < 4; i++ {
			r := .27 - float64(i)*.025
			z := float64(i) * .095
			m.Box(-.08-r, -r, z, -.08+r, r, z+.095, stone, stone.Scale(1.07))
		}
		m.Box(-.24, -.16, .38, .08, .16, .62, stone, c.Acc)
		m.Box(-.265, -.185, .61, .105, .185, .665, c.Acc, c.Acc)
		m.Box(-.17, -.12, .665, -.09, .12, .82, stone, c.Acc)
		m.Box(.081, -.065, .39, .086, .065, .565, c.Dark, c.Dark)
		for _, y := range []float64{-.14, .14} {
			m.Box(-.23, y-.025, .38, .1, y+.025, .67, stone.Scale(.82), c.Acc)
			m.Rod(v3(.035, y, .665), v3(.035, y, .8), .018, .012, 6, c.Acc)
			m.Cone(.035, y, .8, .07, .028, 5, c.Glow)
		}
		for i := 0; i < 8; i++ {
			x := .08 + float64(i)*.045
			h := .38 - float64(i)*.045
			m.Box(x, -.085, 0, x+.045, .085, h, stone, c.Acc)
		}
		for _, y := range []float64{-.14, .14} {
			m.Box(.34, y-.025, 0, .43, y+.025, .32, stone, c.Acc)
			m.Box(.34, y-.04, .32, .44, y+.04, .36, c.Acc, c.Acc)
		}
		fhbwFortBanner(m, -.19, .04, .78, .18, c.Acc, c.PC)
	}
	m.Transform(func(p V3) V3 {
		return p.Mul(c.S).Add(v3(0, 0, .09))
	})
	dst.Parts = append(dst.Parts, m.Parts...)
}

func fhbwFortCurtain(m *Mesh, h float64, wall, trim RGB, crenel bool) {
	m.Box(-.42, -.41, 0, -.34, .41, h, wall, trim)
	m.Box(-.34, -.42, 0, .42, -.34, h, wall, trim)
	m.Box(-.34, .34, 0, .42, .42, h, wall, trim)
	m.Box(.34, -.34, 0, .42, -.12, h, wall, trim)
	m.Box(.34, .12, 0, .42, .34, h, wall, trim)
	for i := -3; i <= 3; i++ {
		a := float64(i) * .105
		points := []V3{v3(-.38, a, h), v3(a, -.38, h), v3(a, .38, h)}
		if math.Abs(a) > .13 {
			points = append(points, v3(.38, a, h))
		}
		for _, p := range points {
			if crenel {
				m.Box(p.X-.031, p.Y-.031, p.Z, p.X+.031, p.Y+.031, p.Z+.075, wall, trim)
			} else {
				m.Rod(v3(p.X, p.Y, .015), p.Add(v3(0, 0, .055)), .024, .024, 6, wall)
				m.Cone(p.X, p.Y, p.Z+.055, .1, .024, 6, trim)
			}
		}
	}
}

func fhbwFortBanner(m *Mesh, x, y, z, h float64, pole, pc RGB) {
	m.Rod(v3(x, y, z-.06), v3(x, y, z+h), .01, .008, 6, pole)
	m.Face(pc, v3(x, y, z+h), v3(x+.14, y, z+h-.025), v3(x+.11, y, z+h-.12), v3(x, y, z+h-.1))
}

func fhbwTusk(m *Mesh, a, b V3, r float64, col RGB) {
	mid := lerp3(a, b, .55).Add(v3(.035, 0, -.04))
	m.Rod(a, mid, r, r*.6, 7, col)
	m.Rod(mid, b, r*.6, .002, 7, col)
}

func fhbwShield(m *Mesh, p V3, r float64, col, trim RGB) {
	m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z), .035, r*.7, r, .03, col, trim)
	m.Rod(p.Add(v3(.045, 0, -r*.8)), p.Add(v3(.045, 0, r*.8)), .015, .015, 5, trim)
	m.Sphere(p.X+.055, p.Y, p.Z, r*.22, 8, trim)
}

func fhbwWheel(m *Mesh, p V3, r float64, col RGB) {
	for i := 0; i < 12; i++ {
		a := float64(i) * math.Pi / 6
		b := a + math.Pi/6
		v := p.Add(v3(math.Cos(a)*r, 0, math.Sin(a)*r))
		w := p.Add(v3(math.Cos(b)*r, 0, math.Sin(b)*r))
		m.Rod(v, w, .035, .035, 6, col)
		if i%2 == 0 {
			m.Rod(p, v, .018, .018, 5, col)
		}
	}
	m.Rod(p.Add(v3(0, -.06, 0)), p.Add(v3(0, .06, 0)), r*.16, r*.16, 8, col)
}
