package main

import (
	"math"
	"strings"
)

func stpDGround(k int) RGB {
	return []RGB{hexc(0x3c3e38), hexc(0x2a2426), hexc(0xa8683e)}[k]
}

func stpDLamp(k int) RGB {
	return []RGB{hexc(0xff8a2a), hexc(0xff3020), hexc(0xffb030)}[k]
}

func stpDPad(m *Mesh, c *SFBCtx, k int, x0, y0, x1, y1 float64) {
	m.Begin(0)
	m.SetMat(MatCut)
	g := stpDGround(k)
	switch k {
	case stpDZ:
		m.Box(x0, y0, 0, x1, y1, 0.05, g.Scale(0.9), g)
		m.SetMat(MatMetal)
		for _, q := range [][4]float64{{x0, y0, x1, y0 + 0.05}, {x0, y1 - 0.05, x1, y1}} {
			m.Box(q[0], q[1], 0.05, q[2], q[3], 0.065, c.Acc.Scale(0.7), c.Acc.Scale(0.8))
		}
	case stpDB:
		m.Box(x0, y0, 0, x1, y1, 0.06, g.Scale(0.9), g)
		m.SetMat(MatMetal)
		in := 0.08
		for _, q := range [][4]float64{{x0 + in, y0 + in, x1 - in, y0 + in + 0.03}, {x0 + in, y1 - in - 0.03, x1 - in, y1 - in}, {x0 + in, y0 + in, x0 + in + 0.03, y1 - in}, {x1 - in - 0.03, y0 + in, x1 - in, y1 - in}} {
			m.Face(c.Acc, v3(q[0], q[1], 0.062), v3(q[2], q[1], 0.062), v3(q[2], q[3], 0.062), v3(q[0], q[3], 0.062))
		}
	default:
		cx, cy := (x0+x1)/2, (y0+y1)/2
		r := math.Max(x1-x0, y1-y0) * 0.55
		m.Lathe(cx, cy, 0, 0.1, [][2]float64{{0, r}, {0.6, r * 0.96}, {1, r * 0.9}}, 9, g, true)
	}
	m.SetMat(MatMetal)
}

func stpDMass(m *Mesh, c *SFBCtx, k int, x0, y0, x1, y1, z0, h float64, door bool) {
	m.Begin(1)
	col := c.Main
	cy := (y0 + y1) / 2
	w := y1 - y0
	switch k {
	case stpDZ:
		hl := h * 0.78
		m.Box(x0, y0, z0, x1, y1, z0+hl, col, col.Scale(1.05))
		m.Face(col.Scale(1.1), v3(x0, y0, z0+hl), v3(x1, y0, z0+hl), v3(x1, y1, z0+h), v3(x0, y1, z0+h))
		m.Face(col.Scale(0.9), v3(x1, y0, z0+hl), v3(x1, y1, z0+hl), v3(x1, y1, z0+h))
		m.Face(col.Scale(0.85), v3(x0, y1, z0+hl), v3(x0, y0, z0+hl), v3(x0, y1, z0+h))
		m.Face(col.Scale(0.95), v3(x0, y1, z0+hl), v3(x1, y1, z0+hl), v3(x1, y1, z0+h), v3(x0, y1, z0+h))
		m.Box(x0-0.01, y0-0.01, z0+hl*0.55, x1+0.01, y1+0.01, z0+hl*0.55+0.05, c.Acc, c.Acc)
		m.Box(x1-0.01, y0+w*0.08, z0+hl*0.12, x1+0.015, y0+w*0.3, z0+hl*0.45, c.Metal.Scale(0.75), c.Metal)
		m.Box(x0+(x1-x0)*0.55, y1-0.01, z0+hl*0.1, x0+(x1-x0)*0.85, y1+0.015, z0+hl*0.4, c.Metal.Scale(0.65), c.Metal)
		for i := 0; i < 3; i++ {
			y := y0 - 0.03 - float64(i)*0.035
			m.Rod(v3(x0+0.05, y, z0+hl*(0.3+0.1*float64(i))), v3(x1-0.05, y, z0+hl*(0.3+0.1*float64(i))), 0.018, 0.018, 4, c.Metal.Scale(0.85))
		}
		m.Glow(stpDLamp(k).Scale(0.8), v3(x1+0.006, y0+w*0.35, z0+hl*0.65), v3(x1+0.006, y1-w*0.1, z0+hl*0.65), v3(x1+0.006, y1-w*0.1, z0+hl*0.72), v3(x1+0.006, y0+w*0.35, z0+hl*0.72))
		m.SetMat(MatScrap)
		m.Face(hexc(0x7a4a2a), v3(x1+0.008, y0+w*0.62, z0+hl*0.08), v3(x1+0.008, y0+w*0.9, z0+hl*0.08), v3(x1+0.008, y0+w*0.88, z0+hl*0.42), v3(x1+0.008, y0+w*0.64, z0+hl*0.4))
		sd := int(x0*13+y0*7+h*5) & 63
		L := x1 - x0
		pcs := []RGB{hexc(0x6a3a22), hexc(0x8a5a2e), hexc(0x4a4a3a)}
		for i := 0; i < 2; i++ {
			u := y0 + w*(0.12+0.4*stpCH(sd+i))
			zz := z0 + hl*(0.45+0.2*stpCH(sd+i+3))
			pw, ph := w*0.18, hl*0.25
			m.Face(pcs[(sd+i)%3], v3(x1+0.014, u, zz), v3(x1+0.014, u+pw, zz+ph*0.1), v3(x1+0.014, u+pw*0.9, zz+ph), v3(x1+0.014, u-pw*0.1, zz+ph*0.85))
			v := x0 + L*(0.15+0.5*stpCH(sd+i+5))
			m.Face(pcs[(sd+i+1)%3], v3(v, y1+0.014, zz-ph*0.6), v3(v+L*0.2, y1+0.014, zz-ph*0.5), v3(v+L*0.18, y1+0.014, zz+ph*0.4), v3(v-L*0.02, y1+0.014, zz+ph*0.3))
		}
		m.SetMat(MatMetal)
		if w > 0.6 {
			np := max(3, int(w/0.22))
			for i := 0; i < np; i++ {
				fa, fb := float64(i)/float64(np), (float64(i)+0.85)/float64(np)
				ya, yb := y0+w*fa, y0+w*fb
				za, zb := z0+hl+(h-hl)*fa, z0+hl+(h-hl)*fb
				ph := 0.08 + 0.12*stpCH(sd+i*7)
				col := pcs[(i+sd)%3].Scale(0.9)
				m.SetMat(MatScrap)
				m.Face(col, v3(x1-0.015, ya, za-0.02), v3(x1-0.015, yb, zb-0.02), v3(x1-0.015, yb-0.02, zb+ph*0.7), v3(x1-0.015, (ya+yb)/2, za+ph), v3(x1-0.015, ya+0.01, za+ph*0.8))
			}
			m.SetMat(MatMetal)
		}
		if x1-x0 > 0.8 && w > 0.8 {
			for i := 0; i < 2; i++ {
				vx := x0 + (x1-x0)*(0.3+0.35*float64(i))
				vy := y0 + w*0.35
				vz := z0 + hl + (h-hl)*0.35
				m.SetMat(MatGrate)
				m.Box(vx-0.1, vy-0.1, vz-0.04, vx+0.1, vy+0.1, vz+0.1, c.Metal.Scale(0.8), c.Metal)
				m.SetMat(MatMetal)
			}
		}
	case stpDB:
		in := math.Min(h*0.12, math.Min(x1-x0, w)*0.12)
		m.SetMat(MatMarble)
		stpCBFrust(m, x0, y0, x1, y1, z0, h, in, col, col.Scale(1.1))
		m.SetMat(MatMetal)
		for _, f := range []float64{0.3, 0.62} {
			e := in * f
			stpCBFrust(m, x0+e-0.012, y0+e-0.012, x1-e+0.012, y1-e+0.012, z0+h*f, 0.06, 0.06*in/h, c.Sec, c.Sec)
		}
		stpCBFrust(m, x0+in-0.03, y0+in-0.03, x1-in+0.03, y1-in+0.03, z0+h-0.04, 0.05, 0.0, c.Acc, col.Scale(1.1))
		m.Begin(m.cur.Layer)
		exu := math.Min(0.34, h*0.26)
		zw := z0 + h*0.52
		fx := x1 - in*0.56 + 0.004
		fy := y1 - in*0.56 + 0.004
		ww := math.Min(0.055, exu*0.22)
		nw := max(2, int(w/0.42))
		for i := 0; i < nw; i++ {
			u := y0 + in + (w-2*in)*(float64(i)+0.5)/float64(nw)
			stpDGothWin(m, c, 0, fx, u, zw, ww, exu)
		}
		nl := max(2, int((x1-x0)/0.42))
		for i := 0; i < nl; i++ {
			u := x0 + in + (x1-x0-2*in)*(float64(i)+0.5)/float64(nl)
			stpDGothWin(m, c, 1, fy, u, zw, ww, exu)
		}
		m.Begin(1)
		if h > 0.5 {
			stpDSun(m, v3(x1-in*0.3+0.01, cy, z0+h*0.82), v3(0, 1, 0), v3(0, 0, 1), math.Min(0.25, h*0.12), c.Acc)
		}
	default:
		L := x1 - x0
		cx := (x0 + x1) / 2
		n := 3
		for i := 0; i < n; i++ {
			f0 := float64(i) / float64(n)
			ith := 1 - 0.22*float64(i)
			zz := z0 + h*f0
			hh := h / float64(n) * 1.15
			sec := func(s float64) [][2]float64 {
				return secShift(secEll(w*ith*s, hh*2, zz, 9), cy)
			}
			m.SetMat(MatRock)
			m.Loft([]float64{cx - L*ith/2, cx - L*ith*0.38, cx + L*ith*0.38, cx + L*ith/2}, [][][2]float64{sec(0.55), sec(1), sec(1), sec(0.55)}, col.Scale(1-0.05*float64(i%2)), true)
			m.SetMat(MatMetal)
			if i < n-1 {
				for j := 0; j < 3; j++ {
					fy := (float64(j) - 1) * 0.3
					hz := zz + hh*(0.15+0.1*float64(j%2))
					m.Ellipsoid(v3(cx+L*ith*0.47, cy+w*ith*fy, hz-0.06), v3(cx+L*ith*0.47, cy+w*ith*fy, hz+0.07), 0.055, 6, c.Dark)
					fx := (float64(j) - 1) * 0.28
					m.Ellipsoid(v3(cx+L*ith*fx, cy+w*ith*0.47, hz-0.06), v3(cx+L*ith*fx, cy+w*ith*0.47, hz+0.07), 0.055, 6, c.Dark)
				}
			}
		}
		m.SetMat(MatRock)
		m.Dome(cx, cy, z0+h*0.9, math.Min(L, w)*0.25, h*0.25, 7, col.Scale(1.08))
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			a := float64(i)*1.7 + 0.4
			m.SetMat(MatRock)
			m.Sphere(cx+math.Cos(a)*L*0.42, cy+math.Sin(a)*w*0.42, z0+h*0.18, math.Min(L, w)*0.1, 5, col.Scale(0.9))
			m.SetMat(MatMetal)
		}
		for i := 0; i < 3; i++ {
			y := cy + (float64(i)-1)*w*0.22
			m.GlowDot(stpDLamp(k), v3(x1-L*0.16, y, z0+h*0.55), 0.04)
		}
	}
	if door {
		dw := math.Min(0.32, w*0.18)
		dh := math.Min(0.55, h*0.48)
		switch k {
		case stpDG:
			stpDArch(m, c, x1+0.01, cy, z0, dw*0.8, math.Min(dh, h*0.32))
		case stpDB:
			xd := x1 + 0.006
			m.Face(c.Dark, v3(xd, cy-dw, z0), v3(xd, cy+dw, z0), v3(xd, cy+dw, z0+dh), v3(xd, cy, z0+dh*1.2), v3(xd, cy-dw, z0+dh))
			m.Face(c.Acc, v3(xd+0.002, cy-dw-0.03, z0+dh), v3(xd+0.002, cy-dw, z0+dh), v3(xd+0.002, cy-dw, z0), v3(xd+0.002, cy-dw-0.03, z0))
			m.Face(c.Acc, v3(xd+0.002, cy+dw, z0+dh), v3(xd+0.002, cy+dw+0.03, z0+dh), v3(xd+0.002, cy+dw+0.03, z0), v3(xd+0.002, cy+dw, z0))
		default:
			xd := x1 + 0.012
			stpDHazardDoor(m, c, xd, cy, z0, dw, dh)
		}
	}
	m.Begin(2)
}

func stpDHazardDoor(m *Mesh, c *SFBCtx, x, cy, z0, dw, dh float64) {
	m.SetMat(MatGrate)
	m.Face(c.Metal.Scale(0.55), v3(x, cy-dw, z0), v3(x, cy+dw, z0), v3(x, cy+dw, z0+dh), v3(x, cy-dw, z0+dh))
	m.SetMat(MatMetal)
	yel, blk := hexc(0xe0b020), hexc(0x1a1a18)
	fw := math.Max(0.035, dw*0.16)
	m.Face(blk, v3(x+0.003, cy-dw-fw, z0+dh), v3(x+0.003, cy+dw+fw, z0+dh), v3(x+0.003, cy+dw+fw, z0+dh+fw), v3(x+0.003, cy-dw-fw, z0+dh+fw))
	n := max(3, int(2*(dw+fw)/(fw*1.4)))
	st := 2 * (dw + fw) / float64(n)
	for i := 0; i < n; i += 2 {
		ya := cy - dw - fw + float64(i)*st
		m.Face(yel, v3(x+0.005, ya, z0+dh), v3(x+0.005, ya+st, z0+dh), v3(x+0.005, ya+st*1.5, z0+dh+fw), v3(x+0.005, ya+st*0.5, z0+dh+fw))
	}
	for _, d := range []float64{-1, 1} {
		ya, yb := cy+d*dw, cy+d*(dw+fw)
		m.Face(yel, v3(x+0.003, ya, z0), v3(x+0.003, yb, z0), v3(x+0.003, yb, z0+dh), v3(x+0.003, ya, z0+dh))
		for i := 0; i < 3; i++ {
			z := z0 + dh*(0.15+0.3*float64(i))
			m.Face(blk, v3(x+0.005, ya, z), v3(x+0.005, yb, z+fw*0.8), v3(x+0.005, yb, z+fw*1.6), v3(x+0.005, ya, z+fw*0.8))
		}
	}
}

func stpDStepPyr(m *Mesh, cx, cy, z0 float64, w0, w1 float64, n int, h float64, col RGB) float64 {
	z := z0
	m.SetMat(MatMarble)
	for i := 0; i < n; i++ {
		w := w0 + (w1-w0)*float64(i)/float64(max(1, n-1))
		stpCBFrust(m, cx-w/2, cy-w/2, cx+w/2, cy+w/2, z, h, h*0.25, col.Scale(1-0.04*float64(i)), col.Scale(1.08))
		z += h
	}
	m.SetMat(MatMetal)
	return z
}

func stpDStack(m *Mesh, c *SFBCtx, x, y, z0, h, r float64) {
	m.SetMat(MatScrap)
	m.Lathe(x, y, z0, h, [][2]float64{{0, r * 1.15}, {0.12, r}, {1, r * 0.85}}, 8, c.Metal.Scale(0.85), false)
	m.SetMat(MatMetal)
	for _, f := range []float64{0.3, 0.62} {
		m.Lathe(x, y, z0+h*f, h*0.04, [][2]float64{{0, r * 1.05}, {1, r * 1.03}}, 8, c.Acc, false)
	}
	m.Lathe(x, y, z0+h*0.9, h*0.1, [][2]float64{{0, r * 0.88}, {1, r * 0.95}}, 8, hexc(0x1a1816), false)
	m.Cylinder(x, y, z0+h-0.005, 0.01, r*0.8, 8, hexc(0x0a0a0a))
	m.GlowDot(stpDLamp(stpDZ).Scale(0.8), v3(x, y, z0+h+0.01), r*0.45)
}

func stpDArch(m *Mesh, c *SFBCtx, x, cy, z0, w, h float64) {
	pts := []V3{v3(x, cy-w, z0)}
	for i := 0; i <= 6; i++ {
		an := math.Pi * float64(i) / 6
		pts = append(pts, v3(x, cy-math.Cos(an)*w, z0+h*0.55+math.Sin(an)*h*0.45))
	}
	pts = append(pts, v3(x, cy+w, z0))
	m.Face(c.Dark, pts...)
	m.GlowDot(stpDLamp(stpDG).Scale(0.7), v3(x+0.01, cy, z0+h*0.3), w*0.35)
}

func stpDSpire(m *Mesh, c *SFBCtx, k int, cx, cy, z0, r, h float64) {
	m.Begin(2)
	switch k {
	case stpDZ:
		m.Cylinder(cx, cy, z0, h*0.85, r*0.7, 8, c.Main.Scale(0.85))
		for _, f := range []float64{0.25, 0.55} {
			m.Lathe(cx, cy, z0+h*0.85*f, h*0.04, [][2]float64{{0, r * 0.74}, {1, r * 0.74}}, 8, c.Acc, false)
		}
		m.Lathe(cx, cy, z0+h*0.85, h*0.12, [][2]float64{{0, r}, {1, r * 1.1}}, 8, c.Main, true)
		m.Lathe(cx, cy, z0+h*0.88, h*0.05, [][2]float64{{0, r * 1.06}, {1, r * 1.09}}, 8, stpDLamp(k).Scale(0.7), false)
		for i := 0; i < 3; i++ {
			a := float64(i) * 2.1
			m.Rod(v3(cx+math.Cos(a)*r*0.5, cy+math.Sin(a)*r*0.5, z0+h*0.97), v3(cx+math.Cos(a)*r*0.6, cy+math.Sin(a)*r*0.6, z0+h*(1.15+0.08*float64(i))), 0.012, 0.007, 3, c.Metal)
		}
		m.GlowDot(stpDLamp(k), v3(cx, cy, z0+h*1.0), 0.04)
	case stpDB:
		m.Lathe(cx, cy, z0, h, [][2]float64{{0, r}, {0.8, r * 0.55}, {0.93, r * 0.4}, {1, 0.01}}, 4, c.Main, true)
		m.Lathe(cx, cy, z0+h*0.3, h*0.04, [][2]float64{{0, r * 0.88}, {1, r * 0.87}}, 4, c.Sec, false)
		m.Lathe(cx, cy, z0+h*0.8, h*0.06, [][2]float64{{0, r * 0.57}, {1, r * 0.53}}, 4, c.Acc, false)
		m.Lathe(cx, cy, z0+h*0.93, h*0.07, [][2]float64{{0, r * 0.41}, {1, 0.01}}, 4, c.Acc.Scale(1.1), true)
		s := r * 0.52
		stpDSun(m, v3(cx+s*0.72+0.01, cy+s*0.72+0.01, z0+h*0.62), v3(0.7, -0.7, 0), v3(0, 0, 1), math.Min(0.2, r*0.5), c.Acc)
		m.GlowDot(stpDLamp(k), v3(cx, cy, z0+h+0.03), 0.04)
	default:
		prof := [][2]float64{{0, r}, {0.12, r * 0.85}, {0.22, r * 0.95}, {0.38, r * 0.62}, {0.5, r * 0.7}, {0.66, r * 0.42}, {0.78, r * 0.46}, {0.92, r * 0.18}, {1, 0.01}}
		rad := func(f float64) float64 {
			for i := 1; i < len(prof); i++ {
				if f <= prof[i][0] {
					t := (f - prof[i-1][0]) / (prof[i][0] - prof[i-1][0])
					return prof[i-1][1] + (prof[i][1]-prof[i-1][1])*t
				}
			}
			return 0.01
		}
		m.SetMat(MatRock)
		m.Lathe(cx, cy, z0, h, prof, 7, c.Main.Scale(0.95), true)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + 0.4
			var pts []V3
			for _, f := range []float64{0.02, 0.22, 0.5, 0.78, 0.9} {
				rr := rad(f) * 1.02
				pts = append(pts, v3(cx+math.Cos(a)*rr, cy+math.Sin(a)*rr, z0+h*f))
			}
			for j := 0; j+1 < len(pts); j++ {
				rb := math.Max(0.012, rad(0.1+0.2*float64(j))*0.12)
				m.Rod(pts[j], pts[j+1], rb, rb*0.8, 4, c.Main.Scale(0.82))
			}
		}
		m.SetMat(MatMetal)
		for i, f := range []float64{0.16, 0.34, 0.56, 0.72} {
			a := 0.7 + 1.3*float64(i)
			if i%2 == 1 {
				a = 0.2 + 1.1*float64(i)
			}
			rr := rad(f) * 0.97
			p := v3(cx+math.Cos(a)*rr, cy+math.Sin(a)*rr, z0+h*f)
			hr := math.Max(0.03, rad(f)*0.22)
			m.Ellipsoid(p.Add(v3(0, 0, -hr*1.2)), p.Add(v3(0, 0, hr*1.2)), hr, 5, c.Dark)
			if i%2 == 0 {
				m.GlowDot(stpDLamp(k), p.Add(v3(math.Cos(a)*hr*0.6, math.Sin(a)*hr*0.6, 0)), hr*0.5)
			}
		}
	}
}

func stpDDome(m *Mesh, c *SFBCtx, k int, cx, cy, z0, r, h float64) {
	m.Begin(2)
	switch k {
	case stpDZ:
		m.Cylinder(cx, cy, z0, h*0.7, r, 10, c.Metal.Scale(0.8))
		m.Dome(cx, cy, z0+h*0.7, r, h*0.3, 10, c.Main)
		m.Lathe(cx, cy, z0+h*0.35, 0.04, [][2]float64{{0, r * 1.02}, {1, r * 1.02}}, 10, c.Acc, false)
	case stpDB:
		m.Cylinder(cx, cy, z0, h*0.3, r, 12, c.Sec.Scale(0.8))
		m.Dome(cx, cy, z0+h*0.3, r, h*0.7, 12, c.Main.Scale(1.1))
		m.Lathe(cx, cy, z0+h*0.28, 0.05, [][2]float64{{0, r * 1.02}, {1, r * 1.02}}, 12, c.Acc, false)
		m.Rod(v3(cx, cy, z0+h), v3(cx, cy, z0+h+0.25), 0.02, 0.005, 4, c.Acc)
	default:
		m.SetMat(MatRock)
		m.Lathe(cx, cy, z0, h, [][2]float64{{0, r}, {0.3, r * 0.92}, {0.45, r * 0.95}, {0.7, r * 0.65}, {0.85, r * 0.45}, {1, 0.02}}, 9, c.Main, true)
		m.SetMat(MatMetal)
		stpDArch(m, c, cx+r*0.97, cy, z0, r*0.22, h*0.3)
		m.GlowDot(stpDLamp(k), v3(cx+r*0.6, cy+r*0.6, z0+h*0.5), 0.04)
	}
}

func stpDMast(m *Mesh, c *SFBCtx, x, y, z, h float64) {
	m.Rod(v3(x, y, z), v3(x, y, z+h), 0.015, 0.01, 4, c.Metal)
	sfFlag(m, x, y, z+h, c.PC)
}

func stpDCrates(m *Mesh, c *SFBCtx, k int, x, y float64, n int) {
	m.Begin(2)
	for i := 0; i < n; i++ {
		px := x + float64(i%2)*0.42
		pz := 0.05 + float64(i/2)*0.28
		switch k {
		case stpDZ:
			col := []RGB{hexc(0x6a3a22), hexc(0x3a4a34), hexc(0x8a6a34), hexc(0x4a4e52)}[i%4]
			m.Box(px, y, pz, px+0.4, y+0.26, pz+0.27, col, col.Scale(1.15))
		case stpDB:
			m.Box(px, y, pz, px+0.4, y+0.26, pz+0.27, hexc(0x221c1e), hexc(0x302a2c))
			stpDSun(m, v3(px+0.2, y-0.005, pz+0.135), v3(1, 0, 0), v3(0, 0, 1), 0.1, c.Acc)
		default:
			m.Ellipsoid(v3(px+0.2, y+0.13, pz), v3(px+0.2, y+0.13, pz+0.3), 0.15, 6, c.Sec.Scale(0.9))
		}
	}
}

func stpDBldTurret(m *Mesh, c *SFBCtx, k int, kind BKind) {
	s := c.S
	cx, cy := s/2, s/2
	a := float64(c.Age)
	stpDPad(m, c, k, 0.05, 0.05, s-0.05, s-0.05)
	m.Begin(1)
	gun := hexc(0x262422)
	lamp := stpDLamp(k)
	switch k {
	case stpDZ:
		switch kind {
		case BDefInf:
			for i := 0; i < 3; i++ {
				w := 0.36 - 0.04*float64(i)
				m.OBox(v3(cx, cy, 0.12+float64(i)*0.15), v3(1, 0.1*float64(i-1), 0), w, w, 0.075, c.Main.Scale(0.85+0.08*float64(i)), c.Main)
			}
			m.Begin(3)
			tz := 0.5 + 0.04*a
			m.OBox(v3(cx, cy, tz+0.1), v3(1, 0, 0), 0.18, 0.16, 0.1, c.Main.Scale(1.1), c.Main.Scale(1.2))
			m.Box(cx-0.18, cy-0.17, tz+0.08, cx+0.18, cy+0.17, tz+0.11, c.Acc, c.Acc)
			for _, d := range []float64{-1, 1} {
				m.Rod(v3(cx+0.15, cy+d*0.07, tz+0.1), v3(cx+0.55, cy+d*0.07, tz+0.12), 0.03, 0.025, 6, gun)
			}
			m.GlowDot(lamp, v3(cx-0.15, cy, tz+0.22), 0.03)
		case BDefVeh:
			m.Box(cx-0.55, cy-0.55, 0.05, cx+0.55, cy+0.55, 0.45, c.Main.Scale(0.85), c.Main)
			m.Box(cx-0.56, cy-0.56, 0.3, cx+0.56, cy+0.56, 0.35, c.Acc, c.Acc)
			m.Begin(3)
			tz := 0.45
			m.Loft([]float64{cx - 0.45, cx - 0.3, cx + 0.3, cx + 0.45}, [][][2]float64{secShift(secOct(0.5, 0.3, tz, 0.08), cy), secShift(secOct(0.7, 0.42, tz, 0.12), cy), secShift(secOct(0.7, 0.42, tz, 0.12), cy), secShift(secOct(0.5, 0.3, tz+0.05, 0.08), cy)}, c.Main.Scale(1.1), true)
			m.Rod(v3(cx+0.3, cy, tz+0.22), v3(cx+1.25, cy, tz+0.24), 0.08, 0.065, 8, gun)
			m.Rod(v3(cx+1.1, cy, tz+0.24), v3(cx+1.3, cy, tz+0.24), 0.1, 0.1, 8, c.Acc.Scale(0.7))
			m.GlowDot(lamp, v3(cx-0.3, cy+0.3, tz+0.45), 0.04)
		default:
			m.Cylinder(cx, cy, 0.05, 0.4, 0.5, 8, c.Main.Scale(0.85))
			m.Lathe(cx, cy, 0.4, 0.05, [][2]float64{{0, 0.52}, {1, 0.52}}, 8, c.Acc, false)
			m.Begin(3)
			tz := 0.45
			m.OBox(v3(cx, cy, tz+0.15), v3(1, 0, 0), 0.25, 0.3, 0.15, c.Main.Scale(1.1), c.Main.Scale(1.2))
			up := v3(0.6, 0, 0.8).Norm()
			for i := 0; i < 4+int(a/2)*2; i++ {
				y := (float64(i%2) - 0.5) * 0.4
				z := float64(i/2) * 0.14
				p := v3(cx+0.1, cy+y, tz+0.15+z)
				m.Rod(p, p.Add(up.Mul(0.7)), 0.04, 0.035, 6, gun)
				m.GlowDot(lamp, p.Add(up.Mul(0.72)), 0.025)
			}
			m.Rod(v3(cx-0.3, cy, tz+0.3), v3(cx-0.3, cy, tz+0.9), 0.015, 0.012, 4, c.Metal)
			m.OBox(v3(cx-0.3, cy, tz+0.92), v3(0.3, 1, 0), 0.02, 0.2, 0.06, c.Metal, c.Acc)
		}
	case stpDB:
		switch kind {
		case BDefInf:
			m.Lathe(cx, cy, 0.06, 0.55+0.05*a, [][2]float64{{0, 0.3}, {1, 0.2}}, 4, c.Main, true)
			m.Lathe(cx, cy, 0.4, 0.05, [][2]float64{{0, 0.24}, {1, 0.235}}, 4, c.Sec, false)
			m.Begin(3)
			tz := 0.61 + 0.05*a
			m.Dome(cx, cy, tz, 0.2, 0.18, 8, c.Main.Scale(1.2))
			m.Lathe(cx, cy, tz, 0.03, [][2]float64{{0, 0.205}, {1, 0.205}}, 8, c.Acc, false)
			for _, d := range []float64{-1, 1} {
				m.Rod(v3(cx+0.12, cy+d*0.06, tz+0.08), v3(cx+0.55, cy+d*0.06, tz+0.1), 0.022, 0.018, 6, gun)
			}
		case BDefVeh:
			stpCBFrust(m, cx-0.6, cy-0.6, cx+0.6, cy+0.6, 0.06, 0.45, 0.12, c.Main, c.Main.Scale(1.1))
			stpCBFrust(m, cx-0.5, cy-0.5, cx+0.5, cy+0.5, 0.3, 0.05, 0.01, c.Sec, c.Sec)
			m.Begin(3)
			tz := 0.5
			m.Loft([]float64{cx - 0.45, cx - 0.35, cx + 0.25, cx + 0.45}, [][][2]float64{secShift(secOct(0.45, 0.25, tz, 0.08), cy), secShift(secOct(0.62, 0.36, tz, 0.12), cy), secShift(secOct(0.5, 0.3, tz, 0.1), cy), secShift(secOct(0.22, 0.14, tz+0.08, 0.04), cy)}, c.Main.Scale(1.25), true)
			stpDSun(m, v3(cx-0.1, cy+0.315, tz+0.18), v3(1, 0, 0), v3(0, 0, 1), 0.12, c.Acc)
			m.Rod(v3(cx+0.3, cy, tz+0.18), v3(cx+1.3, cy, tz+0.2), 0.06, 0.05, 8, gun)
			for i := 0; i < 3; i++ {
				x := cx + 0.55 + float64(i)*0.2
				m.LatheAxis(v3(x, cy, tz+0.185), v3(1, 0, 0), 0.06, [][2]float64{{0, 0.085}, {1, 0.085}}, 8, lamp, true)
				for j := len(m.cur.F) - 10; j < len(m.cur.F); j++ {
					m.cur.F[j].Glow = true
				}
			}
		default:
			stpDSpire(m, c, k, cx-0.35, cy-0.35, 0.06, 0.28, 1.6+0.15*a)
			m.Begin(3)
			m.Cylinder(cx+0.2, cy+0.2, 0.06, 0.4, 0.42, 8, c.Main.Scale(1.1))
			m.Lathe(cx+0.2, cy+0.2, 0.4, 0.04, [][2]float64{{0, 0.43}, {1, 0.43}}, 8, c.Acc, false)
			up := v3(0.4, 0, 0.9).Norm()
			for i := 0; i < 6; i++ {
				an := float64(i) * math.Pi / 3
				p := v3(cx+0.2+math.Cos(an)*0.22, cy+0.2+math.Sin(an)*0.22, 0.46)
				m.Rod(p, p.Add(up.Mul(0.55)), 0.05, 0.05, 6, c.Main.Scale(1.4))
				m.GlowDot(lamp, p.Add(up.Mul(0.57)), 0.025)
			}
		}
	default:
		switch kind {
		case BDefInf:
			m.SetMat(MatCut)
			m.Lathe(cx, cy, 0.06, 0.6+0.05*a, [][2]float64{{0, 0.34}, {0.4, 0.25}, {0.6, 0.3}, {1, 0.2}}, 7, c.Main, true)
			m.SetMat(MatMetal)
			m.Begin(3)
			tz := 0.66 + 0.05*a
			for _, d := range []float64{-1, 1} {
				p := v3(cx+0.05, cy+d*0.12, tz)
				ax := v3(1, d*0.2, 0.15).Norm()
				m.LatheAxis(p, ax, 0.3, [][2]float64{{0, 0.04}, {0.6, 0.08}, {1, 0.15}}, 7, c.Sec, false)
				m.GlowDot(lamp, p.Add(ax.Mul(0.12)), 0.04+0.02*a)
			}
		case BDefVeh:
			m.SetMat(MatCut)
			m.Lathe(cx, cy, 0.06, 0.55, [][2]float64{{0, 0.72}, {0.5, 0.62}, {1, 0.35}}, 9, c.Main, true)
			m.SetMat(MatMetal)
			m.Begin(3)
			tz := 0.6
			ax := v3(1, 0, 0.12).Norm()
			p := v3(cx-0.2, cy, tz)
			m.Sphere(p.X, p.Y, p.Z, 0.25, 8, c.Main.Scale(1.1))
			m.LatheAxis(p, ax, 1.25, [][2]float64{{0, 0.13}, {0.6, 0.12}, {0.8, 0.2}, {1, 0.36}}, 9, c.Sec, false)
			for _, f := range []float64{0.35, 0.6} {
				m.LatheAxis(p.Add(ax.Mul(1.25*f)), ax, 0.06, [][2]float64{{0, 0.16}, {1, 0.16}}, 8, c.Acc, true)
			}
			m.GlowDot(lamp, p.Add(ax.Mul(1.1)), 0.12)
		default:
			stpDSpire(m, c, k, cx, cy, 0.06, 0.45, 1.6+0.15*a)
			m.Begin(3)
			for i := 0; i < 3; i++ {
				an := float64(i)*2*math.Pi/3 + 0.5
				p := v3(cx+math.Cos(an)*0.4, cy+math.Sin(an)*0.4, 0.75)
				ax := v3(math.Cos(an)*0.4, math.Sin(an)*0.4, 0.9).Norm()
				m.Rod(v3(cx, cy, 0.6), p, 0.05, 0.04, 5, c.Main.Scale(0.9))
				m.LatheAxis(p, ax, 0.3, [][2]float64{{0, 0.05}, {0.6, 0.1}, {1, 0.18}}, 7, c.Sec, false)
				m.GlowDot(lamp, p.Add(ax.Mul(0.15)), 0.07)
			}
		}
	}
	m.Begin(4)
	z := 0.25
	m.Face(c.PC, v3(cx-0.15, 0.08, z), v3(cx+0.15, 0.08, z), v3(cx+0.15, 0.08, z+0.12), v3(cx-0.15, 0.08, z+0.12))
}

func stpDBld(m *Mesh, k BKind, c *SFBCtx, st int) bool {
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.08*a
	pc := c.PC
	main := c.Main
	switch k {
	case BTownCenter:
		stpDPad(m, c, st, 0.1, 0.1, s-0.1, s-0.1)
		switch st {
		case stpDZ:
			stpDMass(m, c, st, 0.4, 0.3, 1.5, 1.5, 0.06, 0.8*g, false)
			stpDMass(m, c, st, 0.4, 2.5, 1.5, 3.7, 0.06, 0.8*g, false)
			stpDMass(m, c, st, 0.8, 1.1, 3.2, 2.9, 0.06, 1.7*g, true)
			stpDSpire(m, c, st, 1.3, 2.4, 0.06+1.7*g, 0.22, 0.9+0.15*a)
			for i := 0; i < 3; i++ {
				m.Rod(v3(2.2+float64(i)*0.15, 2.6, 1.7*g), v3(2.2+float64(i)*0.18, 2.6, 1.7*g+0.9-0.2*float64(i)), 0.012, 0.008, 4, c.Metal)
			}
			stpDHook(m, v3(3.215, 2.0, 1.15*g), v3(0, 1, 0), v3(0, 0, 1), 0.28, c.Acc)
			stpDCrates(m, c, st, 2.9, 0.3, 3)
			stpDStack(m, c, 0.65, 3.35, 0.06, 2.3*g, 0.16)
			stpDStack(m, c, 0.65, 2.8, 0.06, 1.9*g, 0.12)
			m.SetMat(MatScrap)
			m.Cylinder(3.3, 3.25, 0.06, 0.7*g, 0.32, 10, c.Metal.Scale(0.95))
			m.SetMat(MatMetal)
			m.Dome(3.3, 3.25, 0.06+0.7*g, 0.32, 0.12, 10, c.Metal)
			m.Lathe(3.3, 3.25, 0.4*g, 0.05, [][2]float64{{0, 0.33}, {1, 0.33}}, 10, c.Acc, false)
			for i := 0; i < 3; i++ {
				z := 0.25 + 0.08*float64(i)
				m.Rod(v3(3.0, 3.25, z), v3(2.2, 2.95, z), 0.03, 0.03, 5, c.Metal.Scale(0.9-0.1*float64(i)))
			}
		case stpDB:
			top := stpDStepPyr(m, s/2, s/2, 0.06, 3.4, 1.8, 3, 0.4*g, main)
			stpCBFrust(m, 0.28, 0.28, s-0.28, s-0.28, 0.06+0.4*g, 0.05, 0.02, c.Sec, c.Sec)
			stpDSpire(m, c, st, s/2, s/2, top, 0.55, 2.3+0.25*a)
			stpDMass(m, c, st, 2.6, 1.5, 3.6, 2.5, 0.06, 0.9*g, true)
			stpDSun(m, v3(3.62, 2.0, 0.9*g+0.25), v3(0, 1, 0), v3(0, 0, 1), 0.3, c.Acc)
		default:
			stpDMass(m, c, st, 0.4, 0.4, 3.6, 3.6, 0.06, 1.3*g, true)
			stpDSpire(m, c, st, 1.6, 1.8, 0.06, 0.55, 3.0+0.3*a)
			stpDSpire(m, c, st, 1.1, 2.9, 0.06, 0.38, 2.2+0.2*a)
			stpDSpire(m, c, st, 2.4, 0.9, 0.06, 0.32, 1.9+0.2*a)
		}
		stpDMast(m, c, 0.4, 0.4, 0.06, 1.4)
	case BHouse:
		stpDPad(m, c, st, 0.15, 0.15, s-0.15, s-0.15)
		switch st {
		case stpDZ:
			stpDMass(m, c, st, 0.3, 0.35, 1.6, 1.65, 0.06, 0.75*g, true)
			m.Rod(v3(0.5, 1.4, 0.75*g), v3(0.5, 1.4, 0.75*g+0.45), 0.012, 0.008, 4, c.Metal)
			m.Rod(v3(0.6, 1.5, 0.75*g), v3(0.65, 1.5, 0.75*g+0.3), 0.012, 0.008, 4, c.Metal)
			stpDCrates(m, c, st, 1.0, 0.12, 1)
		case stpDB:
			stpDMass(m, c, st, 0.35, 0.35, 1.65, 1.65, 0.06, 0.9*g, true)
			stpDSpire(m, c, st, 0.55, 1.45, 0.06+0.9*g, 0.12, 0.45)
		default:
			stpDDome(m, c, st, 1.0, 1.0, 0.06, 0.65, 0.95*g)
			stpDSpire(m, c, st, 0.45, 1.5, 0.06, 0.18, 1.0)
		}
	case BMill, BLumber, BMining:
		stpDPad(m, c, st, 0.1, 0.1, s-0.1, s-0.1)
		stpDMass(m, c, st, 0.25, 0.25, 1.15, 1.75, 0.06, 0.75*g, true)
		m.Begin(2)
		switch k {
		case BMill:
			for _, y := range []float64{0.6, 1.3} {
				stpDDome(m, c, st, 1.5, y, 0.06, 0.25, 0.9*g)
			}
			m.SetMat(MatLeaf)
			m.Box(1.25, 0.2, 0.06, 1.45, 0.4, 0.2, hexc(0x8aa040), hexc(0xa0b850))
			m.SetMat(MatMetal)
		case BLumber:
			m.Box(1.2, 0.3, 0.75*g, 1.85, 1.7, 0.82*g, c.Sec, main)
			for _, y := range []float64{0.35, 1.65} {
				m.Rod(v3(1.8, y, 0.06), v3(1.8, y, 0.75*g), 0.025, 0.025, 4, c.Metal)
			}
			m.LatheAxis(v3(1.35, 0.5, 0.35), v3(0, 1, 0), 0.6, [][2]float64{{0, 0.2}, {1, 0.2}}, 8, ternRGB(st == stpDG, c.Sec, c.Metal), true)
			m.Cylinder(0.5, 0.5, 0.75*g, 0.5, 0.07, 6, c.Metal)
			for i := 0; i < 4; i++ {
				m.Sphere(1.55+float64(i%2)*0.12, 1.2+float64(i)*0.1, 0.12, 0.1, 5, hexc(0x3a3430))
			}
		case BMining:
			m.Lathe(1.5, 0.6, 0.35, 0.4, [][2]float64{{0, 0.08}, {1, 0.3}}, 8, c.Metal, false)
			for _, q := range [][2]float64{{1.3, 0.4}, {1.7, 0.4}, {1.5, 0.8}} {
				m.Rod(v3(q[0], q[1], 0.06), v3(q[0], q[1], 0.6), 0.02, 0.02, 4, c.Metal)
			}
			for i := 0; i < 5; i++ {
				m.Sphere(1.4+float64(i%3)*0.13, 1.3+float64(i/3)*0.15, 0.1, 0.11, 5, hexc(0x7a7e86))
			}
			m.Ellipsoid(v3(0.7, 1.0, 0.75*g+0.06), v3(0.7, 1.0, 0.75*g+0.5), 0.15, 7, hexc(0x70b8ff))
			m.cur.F[len(m.cur.F)-1].Glow = true
		}
		stpDMast(m, c, 0.4, 1.6, 0.75*g, 0.5)
	case BFarm:
		m.SetMat(MatGround)
		gr := stpDGround(st).Mix(hexc(0x6a5a3a), 0.6)
		m.Box(0.05, 0.05, 0, s-0.05, s-0.05, 0.03, gr, gr.Scale(1.1))
		m.SetMat(MatLeaf)
		crop := ternRGB(st == stpDG, hexc(0xb08a40), hexc(0x5a8a3a))
		for i := 0; i < 5; i++ {
			y := 0.3 + float64(i)*0.52
			m.Box(0.3, y, 0.03, s-0.6, y+0.22, 0.13, crop.Scale(0.85), crop)
		}
		m.SetMat(MatMetal)
		m.Begin(2)
		if st == stpDG {
			stpDSpire(m, c, st, s-0.3, s-0.3, 0.03, 0.18, 1.0)
		} else {
			vc := ternRGB(st == stpDZ, c.Metal, main.Scale(1.4))
			m.Cylinder(s-0.3, s-0.3, 0.03, 0.9, 0.08, 8, vc)
			for _, z := range []float64{0.3, 0.55, 0.8} {
				m.Lathe(s-0.3, s-0.3, z, 0.04, [][2]float64{{0, 0.14}, {1, 0.14}}, 8, c.Acc, true)
			}
		}
		m.Rod(v3(0.15, 0.15, 0), v3(0.15, 0.15, 0.6), 0.02, 0.02, 4, c.Metal)
		sfFlag(m, 0.15, 0.15, 0.6, pc)
	case BNursery:
		stpDPad(m, c, st, 0.1, 0.1, s-0.1, s-0.1)
		m.Begin(1)
		if st == stpDG {
			m.SetMat(MatCut)
			for i := 0; i < 10; i++ {
				an := float64(i) * math.Pi / 5
				m.Lathe(s/2+math.Cos(an)*1.15, s/2+math.Sin(an)*1.15, 0.06, 0.45+0.1*float64(i%3), [][2]float64{{0, 0.2}, {1, 0.12}}, 6, main.Scale(0.9+0.05*float64(i%2)), true)
			}
			m.SetMat(MatMetal)
			stpDDome(m, c, st, s/2-0.2, s/2+0.3, 0.06, 0.45, 0.7*g)
		} else {
			for i := 0; i < 4; i++ {
				for j := 0; j < 5; j++ {
					var p V3
					f := float64(j) / 4
					switch i {
					case 0:
						p = v3(0.2+f*(s-0.4), 0.2, 0)
					case 1:
						p = v3(s-0.2, 0.2+f*(s-0.4), 0)
					case 2:
						p = v3(0.2+f*(s-0.4), s-0.2, 0)
					default:
						p = v3(0.2, 0.2+f*(s-0.4), 0)
					}
					m.Rod(p, p.Add(v3(0, 0, 0.4)), 0.025, 0.025, 4, ternRGB(st == stpDB, c.Acc, c.Metal))
				}
			}
			for _, z := range []float64{0.2, 0.36} {
				for _, q := range [][4]float64{{0.2, 0.2, s - 0.2, 0.2}, {s - 0.2, 0.2, s - 0.2, s - 0.2}, {0.2, s - 0.2, s - 0.2, s - 0.2}, {0.2, 0.2, 0.2, s - 0.2}} {
					m.Rod(v3(q[0], q[1], z), v3(q[2], q[3], z), 0.015, 0.015, 4, c.Metal)
				}
			}
			stpDMass(m, c, st, 0.4, 1.6, 1.8, 2.6, 0.06, 0.7*g, true)
		}
	case BBarracks:
		stpDPad(m, c, st, 0.1, 0.1, s-0.1, s-0.1)
		stpDMass(m, c, st, 0.35, 0.4, 2.5, 2.6, 0.06, 1.1*g, true)
		switch st {
		case stpDZ:
			stpDSpire(m, c, st, 2.6, 2.65, 0.06, 0.18, 1.6+0.15*a)
			stpDCrates(m, c, st, 2.0, 0.08, 2)
			stpDStack(m, c, 0.6, 2.5, 1.1*g, 0.8, 0.1)
		case stpDB:
			stpDSpire(m, c, st, 0.75, 1.5, 0.06+1.1*g, 0.25, 1.0+0.15*a)
		default:
			stpDSpire(m, c, st, 2.55, 2.55, 0.06, 0.28, 1.8+0.15*a)
		}
		stpDMast(m, c, 0.6, 0.6, 1.1*g, 0.8)
	case BStable, BSiege:
		big := k == BSiege
		stpDPad(m, c, st, 0.1, 0.1, s-0.1, s-0.1)
		x1 := s - 0.5
		h := ternF(big, 1.5, 1.25) * g
		y0, y1 := 0.3, s-0.3
		switch st {
		case stpDZ:
			m.Begin(1)
			sec := func(ith float64) [][2]float64 {
				out := [][2]float64{}
				for i := 0; i <= 8; i++ {
					an := math.Pi * float64(i) / 8
					out = append(out, [2]float64{(y0+y1)/2 - math.Cos(an)*(y1-y0)/2*ith, 0.06 + math.Sin(an)*h*ith})
				}
				return out
			}
			m.Loft([]float64{0.25, x1}, [][][2]float64{sec(1), sec(1)}, main, true)
			for i := 0; i < 4; i++ {
				x := 0.3 + (x1-0.35)*float64(i)/3
				m.Loft([]float64{x, x + 0.05}, [][][2]float64{sec(1.03), sec(1.03)}, c.Acc.Scale(0.8), false)
			}
			m.OBox(v3(1.0, y0+0.2, h*0.6), v3(1, 0, 0), 0.3, 0.02, 0.15, c.Metal.Scale(0.7), c.Metal)
			stpDCrates(m, c, st, 0.3, 0.02, ternInt(big, 4, 2))
		default:
			stpDMass(m, c, st, 0.25, y0, x1, y1, 0.06, h, false)
		}
		m.Begin(2)
		dw := (s - 0.6) * 0.3
		xd := x1 + 0.012
		dz := 0.06
		dh := h * 0.55
		if st == stpDB {
			xd = x1 - math.Min(h*0.12, (s-0.6)*0.12)*0.3 + 0.006
		}
		if st == stpDG {
			stpDArch(m, c, x1+0.01, s/2, dz, dw*0.8, h*0.3)
		} else {
			m.Face(c.Dark, v3(xd, s/2-dw, dz), v3(xd, s/2+dw, dz), v3(xd, s/2+dw, dz+dh), v3(xd, s/2-dw, dz+dh))
			for i := 1; i < 4; i++ {
				z := dz + dh*float64(i)/4
				m.Face(ternRGB(st == stpDB, c.Sec, c.Acc.Scale(0.6)), v3(xd+0.004, s/2-dw, z), v3(xd+0.004, s/2+dw, z), v3(xd+0.004, s/2+dw, z+0.02), v3(xd+0.004, s/2-dw, z+0.02))
			}
		}
		m.Box(x1, 0.5, 0.0, s-0.05, s-0.5, 0.08, stpDGround(st).Scale(0.85), stpDGround(st))
		if big {
			switch st {
			case stpDG:
				stpDSpire(m, c, st, 0.6, s-0.6, 0.06, 0.4, h+1.2)
				stpDSpire(m, c, st, 1.4, s-0.45, 0.06, 0.28, h+0.6)
			default:
				if st == stpDZ {
					stpDStack(m, c, 0.5, s-0.45, 0.06, h+1.2, 0.15)
				}
				m.Rod(v3(2.6, 2.0, h), v3(2.6, 2.0, h+1.0), 0.04, 0.035, 5, c.Metal)
				m.Rod(v3(2.6, 2.0, h+1.0), v3(3.6, 2.4, h+0.8), 0.03, 0.03, 5, c.Metal)
				stpDSpire(m, c, st, 0.55, s-0.55, 0.06, 0.25, h+0.7)
			}
		} else if st == stpDG {
			stpDSpire(m, c, st, 0.5, s-0.5, 0.06, 0.25, h+0.8)
		}
		stpDMast(m, c, 0.4, 0.4, ternF(st == stpDZ, 0.06, h), 0.6)
	case BAirbase:
		stpDPad(m, c, st, 0.05, 0.05, s-0.05, s-0.05)
		m.Begin(1)
		for _, p := range [][2]float64{{2.9, 1.0}, {2.9, 2.9}} {
			r := 0.75
			pts := []V3{}
			nn := ternInt(st == stpDG, 9, 6)
			for i := 0; i < nn; i++ {
				an := float64(i) * 2 * math.Pi / float64(nn)
				pts = append(pts, v3(p[0]+math.Cos(an)*r, p[1]+math.Sin(an)*r, 0.11))
			}
			m.Face(stpDGround(st).Scale(ternF(st == stpDG, 0.8, 1.3)), pts...)
			for i, q := range pts {
				if i%2 == 0 {
					m.GlowDot(stpDLamp(st), q.Add(v3(0, 0, 0.02)), 0.03)
				}
			}
			if st == stpDB {
				stpDSun(m, v3(p[0], p[1], 0.115), v3(1, 0, 0), v3(0, 1, 0), 0.4, c.Acc)
			} else {
				m.Face(pc, v3(p[0]-0.1, p[1]-0.3, 0.115), v3(p[0]+0.1, p[1]-0.3, 0.115), v3(p[0]+0.1, p[1]+0.3, 0.115), v3(p[0]-0.1, p[1]+0.3, 0.115))
			}
		}
		stpDMass(m, c, st, 0.3, 0.3, 1.9, 2.6, 0.06, 1.0*g, true)
		stpDSpire(m, c, st, 0.8, 3.3, 0.06, 0.28, 2.0+0.2*a)
		if st == stpDB {
			m.Face(pc, v3(0.3, 2.6, 0.5), v3(0.3, 2.0, 0.5), v3(0.3, 2.0, 0.7), v3(0.3, 2.6, 0.7))
		}
	case BDock:
		m.Begin(0)
		m.SetMat(MatCut)
		m.Box(0.1, 0.1, 0, s-0.1, s-0.1, 0.22, stpDGround(st).Scale(0.8), stpDGround(st))
		m.SetMat(MatMetal)
		stpDMass(m, c, st, 0.3, 0.3, 1.5, 2.7, 0.22, 0.9*g, true)
		m.Begin(2)
		if st == stpDG {
			stpDSpire(m, c, st, 2.4, 0.5, 0.22, 0.25, 1.6)
		} else {
			m.Rod(v3(2.4, 0.4, 0.22), v3(2.4, 0.4, 1.6), 0.05, 0.04, 6, c.Acc.Mix(c.Metal, 0.5))
			m.Rod(v3(2.4, 0.4, 1.6), v3(2.4, 2.3, 1.6), 0.04, 0.04, 6, c.Acc.Mix(c.Metal, 0.5))
			m.Rod(v3(2.4, 2.1, 1.6), v3(2.4, 2.1, 0.9), 0.01, 0.01, 4, hexc(0x303030))
		}
		stpDMast(m, c, 0.4, 0.4, 0.22, 1.4)
	case BMonastery:
		stpDPad(m, c, st, 0.05, 0.05, s-0.05, s-0.05)
		cx := s / 2
		m.Begin(1)
		switch st {
		case stpDZ:
			m.Lathe(cx, cx, 0.06, 0.6*g, [][2]float64{{0, 1.3}, {1, 1.05}}, 8, c.Sec.Scale(1.4), true)
			m.Lathe(cx, cx, 0.06+0.45*g, 0.05, [][2]float64{{0, 1.11}, {1, 1.1}}, 8, c.Acc, false)
			z := 0.06 + 0.6*g
			m.Begin(2)
			m.Lathe(cx, cx, z, 1.6+0.2*a, [][2]float64{{0, 0.4}, {0.7, 0.25}, {1, 0.02}}, 6, c.Sec.Scale(1.6), true)
			m.GlowDot(stpDLamp(st), v3(cx, cx, z+1.0+0.15*a), 0.08)
			for _, q := range [][2]float64{{-0.85, -0.85}, {0.85, -0.85}, {0.85, 0.85}, {-0.85, 0.85}} {
				m.Lathe(cx+q[0], cx+q[1], 0.06, 1.0, [][2]float64{{0, 0.12}, {1, 0.02}}, 6, c.Sec.Scale(1.5), true)
				m.GlowDot(stpDLamp(st), v3(cx+q[0], cx+q[1], 0.9), 0.05)
			}
			m.Face(hexc(0x080808), v3(cx+1.2, cx-0.2, 0.06), v3(cx+1.2, cx+0.2, 0.06), v3(cx+1.08, cx+0.2, 0.55), v3(cx+1.08, cx-0.2, 0.55))
		case stpDB:
			rk := c.Main.Mix(c.Sec, 0.35)
			m.SetMat(MatRock)
			m.Lathe(cx, cx, 0.06, 0.55*g, [][2]float64{{0, 1.3}, {0.4, 1.15}, {0.8, 0.85}, {1, 0.7}}, 7, rk.Scale(0.85), true)
			m.SetMat(MatMetal)
			z := 0.06 + 0.55*g
			m.Begin(2)
			ht := 2.0 + 0.25*a
			n := 6
			prev := v3(cx, cx, z)
			for i := 0; i < n; i++ {
				f0, f1 := float64(i)/float64(n), float64(i+1)/float64(n)
				p1 := v3(cx-0.55*f1*f1, cx, z+ht*f1)
				r0, r1 := 0.68*(1-0.85*f0), 0.68*(1-0.85*f1)
				m.LatheAxis(prev, p1.Sub(prev), p1.Sub(prev).Len(), [][2]float64{{0, r0}, {0.85, r1 * 1.08}, {1, r1}}, 8, rk.Scale(1+0.06*float64(i%2)), i == n-1)
				if i < n-1 {
					d := p1.Sub(prev).Norm()
					m.LatheAxis(p1.Sub(d.Mul(0.04)), d, 0.05, [][2]float64{{0, r1 * 1.12}, {1, r1 * 1.1}}, 8, c.Sec.Scale(0.8), false)
					for k := 0; k < 2; k++ {
						an := float64(k)*math.Pi + 0.6*float64(i)
						q := p1.Add(v3(math.Cos(an)*r1, math.Sin(an)*r1, 0))
						m.Rod(q, q.Add(v3(math.Cos(an)*0.22, math.Sin(an)*0.22, 0.12)), r1*0.12+0.01, 0.003, 4, rk.Scale(0.8))
					}
				}
				prev = p1
			}
			for i, f := range []float64{0.2, 0.45, 0.7} {
				zz := z + ht*f
				x := cx - 0.55*f*f + 0.68*(1-0.85*f)*0.95
				m.Glow(bsMagic.Scale(0.8), v3(x, cx-0.05, zz), v3(x, cx+0.05, zz), v3(x, cx+0.03, zz+0.16-0.03*float64(i)), v3(x, cx-0.03, zz+0.16-0.03*float64(i)))
			}
			m.Lathe(cx, cx, z+0.3, 0.06, [][2]float64{{0, 0.6}, {1, 0.59}}, 8, c.Acc, false)
			for _, d := range []float64{-1, 1} {
				m.Rod(v3(cx+1.1, cx+d*0.7, 0.06), v3(cx+1.1, cx+d*0.7, 0.9), 0.03, 0.03, 4, c.Acc)
				m.GlowDot(bsMagic, v3(cx+1.1, cx+d*0.7, 0.95), 0.06)
			}
		default:
			m.SetMat(MatRock)
			m.Lathe(cx, cx, 0.06, 0.25, [][2]float64{{0, 1.3}, {1, 1.2}}, 9, c.Main.Scale(0.9), true)
			m.Lathe(cx, cx, 0.31, 0.2, [][2]float64{{0, 0.95}, {1, 0.85}}, 9, c.Main, true)
			m.Begin(2)
			top := 0.51 + 2.0*g
			for i := 0; i < 6; i++ {
				an := float64(i)*math.Pi/3 + 0.25
				p0 := v3(cx+math.Cos(an)*1.15, cx+math.Sin(an)*1.15, 0.2)
				p1 := v3(cx+math.Cos(an)*1.25, cx+math.Sin(an)*1.25, top*0.75)
				p2 := v3(cx+math.Cos(an)*0.15, cx+math.Sin(an)*0.15, top)
				stpBCurve(m, p0, p1, p2, 0.13, 0.05, 6, c.Main.Scale(0.95+0.06*float64(i%2)))
			}
			m.Lathe(cx, cx, top-0.05, 0.25, [][2]float64{{0, 0.2}, {1, 0.01}}, 7, c.Main.Scale(1.05), false)
			m.SetMat(MatCrystal)
			m.Ellipsoid(v3(cx, cx, 0.51), v3(cx, cx, 1.3), 0.2, 7, stpDLamp(stpDG))
			m.SetMat(MatMetal)
			m.GlowDot(stpDLamp(stpDG), v3(cx, cx, 0.95), 0.28)
			m.Lathe(cx, cx, 0.51, 0.08, [][2]float64{{0, 0.38}, {1, 0.3}}, 9, c.Acc, true)
			for _, q := range [][2]float64{{-1.05, -1.05}, {1.05, -1.05}, {1.05, 1.05}, {-1.05, 1.05}} {
				stpDSpire(m, c, st, cx+q[0], cx+q[1], 0.06, 0.16, 0.9+0.1*a)
			}
		}
	case BCastle:
		stpDPad(m, c, st, 0.05, 0.05, s-0.05, s-0.05)
		cx := s / 2
		switch st {
		case stpDZ:
			stpDMass(m, c, st, 0.3, 0.3, s-0.3, s-0.3, 0.06, 1.0*g, true)
		case stpDB:
			stpCBFrust(m, 0.3, 0.3, s-0.3, s-0.3, 0.06, 1.0*g, 0.18, main, main.Scale(1.08))
			stpCBFrust(m, 0.28, 0.28, s-0.28, s-0.28, 0.06+0.5*g, 0.07, 0.03, c.Sec, c.Sec)
			stpDSun(m, v3(s-0.3-0.09+0.02, cx, 0.06+0.65*g), v3(0, 1, 0), v3(0, 0, 1), 0.35, c.Acc)
		default:
			stpDMass(m, c, st, 0.3, 0.3, s-0.3, s-0.3, 0.06, 1.0*g, true)
		}
		for _, q := range [][2]float64{{0.45, 0.45}, {s - 0.45, 0.45}, {s - 0.45, s - 0.45}, {0.45, s - 0.45}} {
			th := 1.4 * g
			if st == stpDG {
				stpDSpire(m, c, st, q[0], q[1], 0.06, 0.35, th+0.8)
				continue
			}
			m.Begin(2)
			if st == stpDZ {
				m.Box(q[0]-0.28, q[1]-0.28, 0.06, q[0]+0.28, q[1]+0.28, th, main.Scale(0.9), main)
				m.Box(q[0]-0.3, q[1]-0.3, th*0.6, q[0]+0.3, q[1]+0.3, th*0.6+0.05, c.Acc, c.Acc)
			} else {
				m.Lathe(q[0], q[1], 0.06, th, [][2]float64{{0, 0.32}, {1, 0.24}}, 4, main.Scale(1.05), true)
				m.Lathe(q[0], q[1], 0.06+th-0.05, 0.05, [][2]float64{{0, 0.25}, {1, 0.25}}, 4, c.Acc, false)
			}
			m.Begin(3)
			m.Box(q[0]-0.15, q[1]-0.15, th, q[0]+0.15, q[1]+0.15, th+0.18, c.Sec.Scale(1.3), main)
			for _, d := range []float64{-0.05, 0.05} {
				m.Rod(v3(q[0]+0.1, q[1]+d, th+0.1), v3(q[0]+0.55, q[1]+d, th+0.12), 0.02, 0.018, 5, hexc(0x2a2826))
			}
			m.GlowDot(stpDLamp(st), v3(q[0], q[1], th+0.22), 0.04)
		}
		m.Begin(3)
		switch st {
		case stpDZ:
			z := 0.06 + 1.0*g
			stpDMass(m, c, st, cx-0.7, cx-0.6, cx+0.6, cx+0.7, z, 0.8, false)
			stpDSpire(m, c, st, cx-0.2, cx+0.2, z+0.8, 0.3, 1.2+0.2*a)
			stpDHook(m, v3(s-0.29, cx, 0.6*g), v3(0, 1, 0), v3(0, 0, 1), 0.35, c.Acc)
		case stpDB:
			stpDSpire(m, c, st, cx, cx, 0.06+1.0*g, 0.6, 2.6+0.3*a)
		default:
			stpDSpire(m, c, st, cx, cx, 0.06, 0.8, 3.4+0.3*a)
			stpDDome(m, c, st, cx+0.8, cx-0.7, 0.9*g, 0.45, 0.6)
		}
		stpDMast(m, c, 0.45, 0.45, 1.4*g+0.2, 0.8)
	case BBlacksmith:
		stpDPad(m, c, st, 0.1, 0.1, s-0.1, s-0.1)
		stpDMass(m, c, st, 0.3, 0.3, 1.8, 2.7, 0.06, 1.0*g, true)
		m.Begin(2)
		m.Box(2.0, 0.5, 0.06, 2.7, 1.2, 0.2, c.Sec, c.Sec.Scale(1.1))
		for _, x := range []float64{2.1, 2.6} {
			m.Rod(v3(x, 0.85, 0.2), v3(x, 0.85, 0.45), 0.03, 0.03, 4, c.Metal)
		}
		m.Rod(v3(1.9, 0.85, 0.48), v3(2.9, 0.85, 0.5), 0.07, 0.06, 8, hexc(0x3a3c40))
		if st == stpDG {
			stpDSpire(m, c, st, 2.4, 2.4, 0.06, 0.25, 1.4)
		} else {
			stpDDome(m, c, st, 2.4, 2.3, 0.06, 0.35, 0.8)
		}
		stpDMast(m, c, 2.7, 2.7, 0.06, 1.0)
	case BUniversity:
		stpDPad(m, c, st, 0.1, 0.1, s-0.1, s-0.1)
		stpDMass(m, c, st, 0.3, 0.3, 2.0, 2.0, 0.06, 1.0*g, true)
		stpDDome(m, c, st, 1.15, 1.15, 0.06+0.9*g, 0.45, 0.6)
		m.Begin(3)
		m.Rod(v3(2.4, 2.4, 0.06), v3(2.4, 2.4, 1.1), 0.05, 0.04, 6, c.Metal)
		stpADish(m, v3(2.4, 2.4, 1.1), v3(0.5, 0.3, 0.8).Norm(), 0.6+0.05*a, ternRGB(st == stpDG, c.Sec, c.Metal.Scale(1.4)))
		stpDSpire(m, c, st, 0.5, 2.5, 0.06, 0.18, 1.5)
	case BMarket:
		stpDPad(m, c, st, 0.05, 0.05, s-0.05, s-0.05)
		m.Begin(1)
		pad := stpDGround(st).Scale(ternF(st == stpDG, 0.85, 1.4))
		m.Lathe(2.4, 2.2, 0.05, 0.12, [][2]float64{{0, 1.3}, {1, 1.25}}, 12, pad, true)
		for i := 0; i < 8; i++ {
			an := float64(i) * math.Pi / 4
			m.GlowDot(stpDLamp(st), v3(2.4+math.Cos(an)*1.2, 2.2+math.Sin(an)*1.2, 0.18), 0.03)
		}
		m.Begin(2)
		m.Ellipsoid(v3(1.7, 2.2, 0.4), v3(3.1, 2.2, 0.45), 0.4, 10, main.Scale(1.2))
		m.Ellipsoid(v3(2.9, 2.2, 0.55), v3(3.2, 2.2, 0.5), 0.15, 8, hexc(0x203040))
		for _, y := range []float64{2.0, 2.4} {
			m.Engine(v3(1.8, y, 0.4), v3(1.6, y, 0.4), 0.09, c.Dark, stpDLamp(st))
		}
		stpDSpire(m, c, st, 0.6, 0.6, 0.06, 0.3, 2.0+0.2*a)
		stpDCrates(m, c, st, 0.4, 1.4, 4)
		stpDMass(m, c, st, 1.6, 0.3, 3.4, 1.0, 0.06, 0.7*g, true)
	case BTower:
		m.Begin(1)
		stpDPad(m, c, st, 0.15, 0.15, 0.85, 0.85)
		h := 1.6 + 0.15*a
		switch st {
		case stpDZ:
			m.Box(0.38, 0.38, 0.06, 0.62, 0.62, h, main.Scale(0.9), main)
			for _, z := range []float64{h * 0.35, h * 0.7} {
				m.Box(0.36, 0.36, z, 0.64, 0.64, z+0.05, c.Acc, c.Acc)
			}
			m.Begin(2)
			m.Box(0.28, 0.28, h, 0.72, 0.72, h+0.25, main, main.Scale(1.1))
			m.Glow(stpDLamp(st), v3(0.721, 0.32, h+0.1), v3(0.721, 0.68, h+0.1), v3(0.721, 0.68, h+0.17), v3(0.721, 0.32, h+0.17))
			m.Rod(v3(0.35, 0.35, h+0.25), v3(0.33, 0.33, h+0.7), 0.012, 0.008, 4, c.Metal)
		default:
			stpDSpire(m, c, st, 0.5, 0.5, 0.06, 0.3, h+0.3)
		}
		m.Face(pc, v3(0.5, 0.3, 0.3), v3(0.5, 0.42, 0.3), v3(0.5, 0.42, 0.45), v3(0.5, 0.3, 0.45))
	case BDefInf, BDefVeh, BDefAir:
		stpDBldTurret(m, c, st, k)
	case BSpecA:
		stpRPowerCoreD(m, c, st)
	case BWonder:
		stpDPad(m, c, st, 0.2, 0.2, s-0.2, s-0.2)
		cx := s / 2
		m.Begin(1)
		switch st {
		case stpDZ:
			stpDMass(m, c, st, cx-2.6, cx-2.6, cx+2.6, cx+2.6, 0.06, 1.0, true)
			stpDMass(m, c, st, cx-1.6, cx-1.6, cx+1.6, cx+1.6, 1.06, 1.2, false)
			stpDSpire(m, c, st, cx-1.9, cx+1.9, 1.06, 0.5, 3.2)
			stpDSpire(m, c, st, cx+1.9, cx+1.9, 1.06, 0.4, 2.4)
			m.Begin(3)
			m.Box(cx-0.25, cx-0.25, 2.2, cx+0.25, cx+0.25, 4.6, main.Scale(0.9), main)
			stpDHook(m, v3(cx+0.26, cx, 5.2), v3(0, 1, 0), v3(0, 0, 1), 1.0, c.Acc)
			stpDHook(m, v3(cx, cx+0.26, 5.2), v3(-1, 0, 0), v3(0, 0, 1), 1.0, c.Acc.Scale(0.9))
			stpDCrates(m, c, st, cx-2.4, cx-2.95, 4)
		case stpDB:
			top := stpDStepPyr(m, cx, cx, 0.06, 6.4, 2.0, 5, 0.6, main)
			m.Begin(2)
			m.Lathe(cx, cx, top, 1.2, [][2]float64{{0, 1.0}, {1, 0.02}}, 4, c.Acc, true)
			stpDSun(m, v3(cx+2.06, cx, 2.0), v3(0, 1, 0), v3(0, 0, 1), 1.0, c.Acc)
			stpDSun(m, v3(cx, cx+2.06, 2.0), v3(-1, 0, 0), v3(0, 0, 1), 1.0, c.Acc)
			for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				stpDSpire(m, c, st, cx+q[0]*2.9, cx+q[1]*2.9, 0.06, 0.4, 3.6)
			}
		default:
			stpDDome(m, c, st, cx, cx, 0.06, 3.0, 1.8)
			stpDSpire(m, c, st, cx, cx, 0.06, 1.3, 7.0)
			for i := 0; i < 5; i++ {
				an := float64(i)*2*math.Pi/5 + 0.3
				stpDSpire(m, c, st, cx+math.Cos(an)*1.9, cx+math.Sin(an)*1.9, 0.06, 0.6, 4.2-float64(i%2)*0.9)
			}
		}
		sfFlag(m, 0.5, 0.5, 2.0, pc)
		m.Rod(v3(0.5, 0.5, 0), v3(0.5, 0.5, 2.0), 0.03, 0.03, 4, c.Metal)
	default:
		return false
	}
	stpDExtra(m, k, c, st)
	return true
}

const (
	stpDZ = iota
	stpDB
	stpDG
)

func stpDSun(m *Mesh, p, u, v V3, r float64, col RGB) {
	pt := func(a, rr float64) V3 {
		return p.Add(u.Mul(math.Cos(a) * rr)).Add(v.Mul(math.Sin(a) * rr))
	}
	disc := []V3{}
	for i := 0; i < 8; i++ {
		disc = append(disc, pt(float64(i)*math.Pi/4, r*0.45))
	}
	m.Face(col, disc...)
	for i := 0; i < 8; i++ {
		a := float64(i)*math.Pi/4 + math.Pi/8
		l := ternF(i%2 == 0, 1.0, 0.75)
		m.Face(col.Scale(0.9), pt(a-0.22, r*0.42), pt(a, r*l), pt(a+0.22, r*0.42))
	}
	m.Face(hexc(0x101010), pt(0, r*0.22), pt(math.Pi/2, r*0.22), pt(math.Pi, r*0.22), pt(math.Pi*1.5, r*0.22))
}

func stpDHook(m *Mesh, p, u, v V3, r float64, col RGB) {
	q := func(x, y float64) V3 {
		return p.Add(u.Mul(x * r)).Add(v.Mul(y * r))
	}
	m.Face(col, q(-0.15, -1), q(0.15, -1), q(0.2, 0.6), q(0.75, 0.95), q(0.05, 1), q(-0.15, 0.5))
	m.Face(col.Scale(0.85), q(-0.2, 0.1), q(-0.95, 0.75), q(-0.6, 0.2), q(-0.2, -0.3))
}

func stpRGlowFrom(m *Mesh, n int, alpha float64) {
	for j := n; j < len(m.cur.F); j++ {
		m.cur.F[j].Glow = true
		if alpha > 0 {
			m.cur.F[j].Alpha = alpha
		}
	}
}

func stpRCore(m *Mesh, cx, cy, z0, r, h float64, n int, body, glow RGB) {
	m.Begin(2)
	m.Lathe(cx, cy, z0, h, [][2]float64{{0, r * 1.25}, {0.12, r}, {0.88, r * 0.92}, {1, r * 1.1}}, n, body, true)
	for i := 0; i < 3; i++ {
		k := len(m.cur.F)
		m.Lathe(cx, cy, z0+h*(0.28+0.22*float64(i)), h*0.06, [][2]float64{{0, r * 1.03}, {1, r * 1.03}}, n, glow, false)
		stpRGlowFrom(m, k, 0)
	}
	m.Begin(3)
	k := len(m.cur.F)
	m.Sphere(cx, cy, z0+h+r*0.55, r*0.62, 10, glow)
	stpRGlowFrom(m, k, 0.85)
}

func stpRPowerCoreD(m *Mesh, c *SFBCtx, st int) {
	s := c.S
	g := 1 + 0.08*float64(c.Age)
	cx, cy := s*0.58, s*0.5
	stpDPad(m, c, st, 0.1, 0.1, s-0.1, s-0.1)
	stpDMass(m, c, st, 0.3, 0.35, 1.25, s-0.35, 0.06, 0.7*g, true)
	z0 := 0.06
	m.Begin(1)
	var body, glow RGB
	switch st {
	case stpDZ:
		body, glow = c.Metal.Scale(0.85), hexc(0xffa040)
		m.SetMat(MatScrap)
		m.Lathe(cx, cy, z0, 0.3*g, [][2]float64{{0, 1.1}, {1, 0.9}}, 10, c.Main, true)
		m.SetMat(MatMetal)
		m.Lathe(cx, cy, z0+0.2*g, 0.05, [][2]float64{{0, 0.95}, {1, 0.93}}, 10, c.Acc, false)
	case stpDB:
		body, glow = c.Main.Scale(1.1), hexc(0xff5040)
		m.Lathe(cx, cy, z0, 0.3*g, [][2]float64{{0, 1.1}, {0.5, 1.05}, {1, 0.85}}, 8, c.Sec.Scale(0.8), true)
		m.Lathe(cx, cy, z0+0.24*g, 0.04, [][2]float64{{0, 0.9}, {1, 0.88}}, 8, c.Acc, false)
	default:
		body, glow = c.Main.Scale(0.85), hexc(0xffc050)
		m.SetMat(MatRock)
		m.Lathe(cx, cy, z0, 0.55*g, [][2]float64{{0, 1.15}, {0.4, 1.05}, {1, 0.65}}, 9, c.Main, true)
		m.SetMat(MatMetal)
	}
	zc := z0 + ternF(st == stpDG, 0.5*g, 0.28*g)
	hc := 1.5 * g
	stpRCore(m, cx, cy, zc, 0.42, hc, ternI(st == stpDB, 8, 10), body, glow)
	m.Begin(3)
	switch st {
	case stpDZ:
		stpDStack(m, c, 0.7, 0.7, 0.06+0.7*g, 0.6, 0.1)
		stpDCrates(m, c, st, s-0.8, s-0.9, 2)
	case stpDB:
		m.Lathe(cx, cy, zc+hc*0.92, 0.08, [][2]float64{{0, 0.52}, {1, 0.48}}, 8, c.Acc, true)
		m.Rod(v3(cx, cy, zc+hc+0.5), v3(cx, cy, zc+hc+0.9), 0.025, 0.005, 4, c.Acc)
	default:
		stpDSpire(m, c, st, 0.7, s-0.7, 0.06, 0.2, 1.2)
	}
	for i := 0; i < 4; i++ {
		an := float64(i)*math.Pi/2 + math.Pi/4
		p0 := v3(cx+math.Cos(an)*1.25, cy+math.Sin(an)*1.25, z0)
		p1 := v3(cx+math.Cos(an)*0.5, cy+math.Sin(an)*0.5, zc+hc*0.55)
		m.Rod(p0, p1, 0.05, 0.04, 5, c.Metal.Scale(0.75))
	}
	m.Begin(4)
	x := s - 0.3
	m.Box(x-0.04, 0.45, z0, x, 0.5, z0+0.6, c.Metal, c.Metal)
	m.Face(c.PC, v3(x+0.01, 0.3, z0+0.35), v3(x+0.01, 0.65, z0+0.35), v3(x+0.01, 0.65, z0+0.6), v3(x+0.01, 0.3, z0+0.6))
}

func v17PowerMesh(m *Mesh, c *SFBCtx) {
	s := c.S
	W := WorldFrame()
	m.Begin(1)
	m.SetMat(MatPaint)
	m.BevelBox(W.At(s/2, s/2, 0.15), s*0.46, s*0.46, 0.15, 0.04, c.Dark, c.Metal)
	m.Begin(2)
	m.BevelBox(W.At(s*0.35, s*0.36, 0.65), s*0.24, s*0.23, 0.38, 0.08, c.Main, c.Sec)
	m.Box(s*0.13, s*0.12, 0.86, s*0.56, s*0.18, 0.96, c.PC, c.PC)
	for _, x := range []float64{s * 0.28, s * 0.72} {
		m.Lathe(x, s*0.73, 0.3, 1.1, [][2]float64{{0, 0.24}, {0.2, 0.29}, {0.75, 0.18}, {1, 0.24}}, 12, c.Metal, true)
		m.Torus(v3(x, s*0.73, 1.25), v3(0, 0, 1), 0.22, 0.035, 12, 6, c.PC)
		m.GlowDot(c.Glow, v3(x, s*0.73, 1.42), 0.12)
	}
	m.Begin(3)
	m.Box(s*0.18, s*0.11, 0.52, s*0.48, s*0.12, 0.73, c.Glow, c.Glow)
}

func cwV17VacuumMesh(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	cx, cy := s/2, s/2
	m.SetMat(MatPaint)
	m.BevelBox(WorldFrame().At(cx, cy, .2), s*.48, s*.48, .2, .06, c.Dark, c.Sec)
	m.Lathe(cx, cy, .4, .6, [][2]float64{{0, s * .32}, {1, s * .21}}, 8, c.Main, true)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		x, y := cx+math.Cos(a)*s*.32, cy+math.Sin(a)*s*.32
		m.BevelBox(WorldFrame().At(x, y, .95), .22, .22, .55, .07, c.PC, c.Main)
		m.Rod(v3(x, y, 1.3), v3(cx+math.Cos(a)*.4, cy+math.Sin(a)*.4, 1.9), .11, .06, 8, c.Metal)
		m.GlowDot(hexc(0xa070ff), v3(x, y, 1.5), .12)
	}
	m.Torus(v3(cx, cy, 1.35), v3(0, 0, 1), s*.23, .1, 20, 6, c.Metal)
	m.Torus(v3(cx, cy, 1.7), v3(0, 0, 1), s*.15, .08, 16, 6, c.PC)
	m.GlowDot(hexc(0xa070ff), v3(cx, cy, 1.6), .32)
}

type v22FvaPalette struct{ stone, roof, wood, trim, dark, glow, team RGB }

func v22FvaPal(f *SFFaction, pc RGB) v22FvaPalette {
	p := v22FvaPalette{hexc(0xb4b0a2), hexc(0x365b9b).Mix(pc, .23), hexc(0x5d4030), hexc(0xd0b16c), hexc(0x222936), f.Pal.Glow, pc}
	switch f.Key {
	case "fva_tribes":
		p.stone, p.roof, p.wood, p.trim = hexc(0x7c7264), hexc(0x943f32).Mix(pc, .2), hexc(0x69422a), hexc(0xd6c8a0)
	}
	return p
}

func v22FvaBuilding(m *Mesh, k BKind, c *SFBCtx) bool {
	if c.F == nil || c.S <= 0 {
		return false
	}
	if fwbBuilding(m, k, c) {
		return true
	}
	local := NewMesh()
	local.ZBuf = true
	p := v22FvaPal(c.F, c.PC)
	local.SetMat(MatCut)
	local.BevelBox(WorldFrame().At(0, 0, .018), .485, .485, .018, .012, p.stone.Scale(.64), p.stone.Scale(.8))
	if fwaBld(local, k, c.Age, p, c.F.Key) {
	} else if k == BFarm {
		v22FvaFarm(local, p, c.F.Key)
	} else if k == BDock {
		v22FvaDock(local, p, c.F.Key)
	} else {
		switch c.F.Key {
		case "fva_valentine":
			v22FvaHuman(local, k, c.Age, p)
		case "fva_tribes":
			v22FvaOrc(local, k, c.Age, p)
		default:
			return false
		}
	}
	s := c.S
	local.Transform(func(v V3) V3 {
		return v3(s/2+v.X*s, s/2+v.Y*s, v.Z*s)
	})
	m.ZBuf = true
	m.Append(local)
	return true
}

func v22FvaBlock(m *Mesh, x, y, z, w, d, h float64, col RGB) {
	m.BevelBox(WorldFrame().At(x, y, z+h/2), w/2, d/2, h/2, math.Min(.012, h/5), col, col.Scale(1.13))
}

func v22FvaDoor(m *Mesh, x, y, z, w, h float64, p v22FvaPalette) {
	m.SetMat(MatPlank)
	m.Box(x, y-w/2, z, x+.012, y+w/2, z+h, p.dark, p.dark)
	for _, side := range []float64{-1, 1} {
		v22FvaBlock(m, x+.017, y+side*(w/2+.016), z, .035, .035, h, p.trim)
	}
	m.Rod(v3(x+.025, y-w/2-.02, z+h), v3(x+.025, y+w/2+.02, z+h), .022, .022, 5, p.trim)
	for i := 1; i < 4; i++ {
		m.Rod(v3(x+.016, y-w/2+w*float64(i)/4, z), v3(x+.016, y-w/2+w*float64(i)/4, z+h), .006, .006, 4, p.wood.Scale(1.2))
	}
	m.SetMat(MatMetal)
	m.Torus(v3(x+.025, y+.02, z+h*.44), v3(1, 0, 0), .017, .004, 8, 4, p.trim)
}

func v22FvaWindow(m *Mesh, x, y, z, w, h float64, p v22FvaPalette) {
	m.SetMat(MatGlass)
	m.Box(x, y-w/2, z, x+.008, y+w/2, z+h, p.dark, p.dark)
	m.Glow(p.glow.Mix(hexc(0xf0cc83), .65), v3(x+.01, y-w*.32, z+.014), v3(x+.01, y+w*.32, z+.014), v3(x+.01, y+w*.32, z+h-.014), v3(x+.01, y-w*.32, z+h-.014))
	m.Rod(v3(x+.015, y, z), v3(x+.015, y, z+h), .006, .006, 4, p.trim)
}

func v22FvaRoof(m *Mesh, x, y, z, w, d, h float64, p v22FvaPalette) {
	m.SetMat(MatTile)
	for _, side := range []float64{-1, 1} {
		for i := 0; i < 6; i++ {
			t0, t1 := float64(i)/6, float64(i+1)/6
			x0, x1 := x+side*w*.5*t0, x+side*w*.5*t1
			z0, z1 := z+h*(1-t0)+.012, z+h*(1-t1)+.012
			m.Face(p.roof.Scale(.86+.035*float64(i)), v3(x0, y-d/2, z0), v3(x1, y-d/2, z1), v3(x1, y+d/2, z1), v3(x0, y+d/2, z0))
			m.Rod(v3(x1, y-d/2, z1), v3(x1, y+d/2, z1), .006, .006, 4, p.roof.Scale(.7))
		}
	}
	for _, side := range []float64{-1, 1} {
		m.Face(p.stone, v3(x-w/2, y+side*d/2, z), v3(x+w/2, y+side*d/2, z), v3(x, y+side*d/2, z+h))
		m.Rod(v3(x-w/2, y+side*d/2, z), v3(x, y+side*d/2, z+h), .018, .018, 5, p.wood)
		m.Rod(v3(x+w/2, y+side*d/2, z), v3(x, y+side*d/2, z+h), .018, .018, 5, p.wood)
	}
	m.Rod(v3(x, y-d*.52, z+h+.01), v3(x, y+d*.52, z+h+.01), .022, .022, 6, p.trim)
}

func v22FvaHall(m *Mesh, x, y, w, d, h float64, p v22FvaPalette, timber bool) {
	m.SetMat(MatCut)
	v22FvaBlock(m, x, y, .036, w, d, h, p.stone)
	v22FvaBlock(m, x, y, .036, w+.04, d+.04, .055, p.stone.Scale(.8))
	if timber {
		m.SetMat(MatLog)
		for _, side := range []float64{-1, 1} {
			for i := -1; i <= 1; i++ {
				yy := y + float64(i)*d*.43
				m.Rod(v3(x+side*w*.505, yy, .08), v3(x+side*w*.505, yy, h+.03), .015, .015, 5, p.wood)
			}
			m.Rod(v3(x+side*w*.505, y-d*.45, h*.55), v3(x+side*w*.505, y+d*.45, h*.55), .014, .014, 5, p.wood)
		}
	}
	v22FvaRoof(m, x, y, h+.036, w*1.13, d*1.08, w*.38, p)
	v22FvaDoor(m, x+w*.505, y, .04, w*.24, h*.67, p)
	for _, side := range []float64{-1, 1} {
		v22FvaWindow(m, x+w*.51, y+side*d*.3, h*.43, .045, .075, p)
	}
}

func v22FvaBanner(m *Mesh, x, y, z, h float64, p v22FvaPalette) {
	m.SetMat(MatLog)
	m.Rod(v3(x, y, z), v3(x, y, z+h), .012, .009, 6, p.wood)
	m.SetMat(MatCloth)
	m.Face(p.team, v3(x, y, z+h-.025), v3(x, y+.12, z+h-.04), v3(x, y+.105, z+h-.2), v3(x, y, z+h-.17))
	m.Face(p.trim, v3(x+.002, y+.04, z+h-.07), v3(x+.002, y+.075, z+h-.07), v3(x+.002, y+.058, z+h-.14))
}

func v22FvaStoneTower(m *Mesh, x, y, r, h float64, p v22FvaPalette, roof bool) {
	m.SetMat(MatCut)
	v22FvaBlock(m, x, y, .036, r*2.15, r*2.15, .055, p.stone.Scale(.8))
	v22FvaBlock(m, x, y, .09, r*1.8, r*1.8, h-.09, p.stone)
	for z := .18; z < h-.06; z += .14 {
		v22FvaBlock(m, x, y, z, r*1.87, r*1.87, .015, p.stone.Scale(.72))
	}
	v22FvaWindow(m, x+r*.91, y, h*.56, r*.45, .095, p)
	v22FvaBlock(m, x, y, h-.02, r*2.2, r*2.2, .065, p.trim.Mix(p.stone, .65))
	if roof {
		v22FvaRoof(m, x, y, h+.045, r*2.45, r*2.45, r*1.3, p)
	} else {
		for i := -1; i <= 1; i++ {
			for _, side := range []float64{-1, 1} {
				v22FvaBlock(m, x+side*r, y+float64(i)*r*.75, h+.045, r*.45, r*.45, .07, p.stone)
				v22FvaBlock(m, x+float64(i)*r*.75, y+side*r, h+.045, r*.45, r*.45, .07, p.stone)
			}
		}
	}
}

func v22FvaSteps(m *Mesh, x, y, w float64, p v22FvaPalette) {
	m.SetMat(MatCut)
	for i := 0; i < 4; i++ {
		v22FvaBlock(m, x+float64(i)*.035, y, .035, .045, w, .12-float64(i)*.025, p.stone)
	}
}

func v22FvaWorkshop(m *Mesh, p v22FvaPalette, orc bool, siege bool) {
	if orc {
		v22FvaTent(m, -.1, -.04, .62, .6, .33, p)
	} else {
		v22FvaHall(m, -.1, -.05, .58, .6, .32, p, true)
	}
	m.SetMat(MatCut)
	v22FvaBlock(m, -.26, .19, .12, .115, .115, .62, p.stone.Scale(.65))
	for i := 0; i < 3; i++ {
		v22FvaBlock(m, -.26, .19, .58+float64(i)*.06, .14, .14, .025, p.trim.Mix(p.stone, .7))
	}
	m.SetMat(MatMetal)
	v22FvaBlock(m, .29, -.2, .07, .19, .15, .07, p.wood)
	m.Extrude(WorldFrame().At(.29, -.2, .15), [][2]float64{{-.1, 0}, {-.06, .045}, {-.06, .1}, {.1, .1}, {.13, .075}, {.04, .055}, {.04, 0}}, -.055, .055, .005, p.dark, p.trim)
	m.Glow(p.glow.Mix(hexc(0xff8b31), .8), v3(.2, .08, .12), v3(.3, .08, .12), v3(.3, .08, .2), v3(.2, .08, .2))
	if siege {
		m.SetMat(MatLog)
		m.Rod(v3(.28, .16, .04), v3(.28, .16, .55), .035, .035, 6, p.wood)
		m.Rod(v3(.28, .16, .55), v3(.44, -.1, .48), .035, .025, 6, p.wood)
		m.Rod(v3(.44, -.1, .48), v3(.44, -.1, .23), .006, .006, 4, p.dark)
		m.Torus(v3(.2, -.34, .2), v3(0, 1, 0), .12, .025, 12, 4, p.wood)
	}
}

func v22FvaHuman(m *Mesh, k BKind, age int, p v22FvaPalette) {
	switch k {
	case BTownCenter:
		v22FvaHall(m, -.06, 0, .57, .67, .4+.035*float64(age), p, age == 0)
		v22FvaStoneTower(m, .13, 0, .115, .75+.045*float64(age), p, true)
		m.SetMat(MatMetal)
		m.LatheAxis(v3(.237, 0, .62), v3(1, 0, 0), .014, [][2]float64{{0, .07}, {1, .07}}, 12, p.trim, true)
		m.Rod(v3(.255, 0, .62), v3(.255, 0, .67), .006, .006, 4, p.dark)
		m.Rod(v3(.257, 0, .62), v3(.257, .035, .6), .006, .006, 4, p.dark)
		v22FvaSteps(m, .28, 0, .25, p)
		for _, side := range []float64{-1, 1} {
			v22FvaBlock(m, 0, side*.41, .035, .8, .055, .11, p.stone)
			if age > 0 {
				v22FvaStoneTower(m, -.29, side*.29, .09, .48+.05*float64(age), p, true)
			}
		}
	case BBarracks, BSpecB:
		v22FvaHall(m, -.05, 0, .57, .52, .3, p, false)
		for _, x := range []float64{-.29, .23} {
			for _, y := range []float64{-.29, .29} {
				v22FvaStoneTower(m, x, y, .10, .45+.025*float64(age), p, true)
			}
		}
		v22FvaBanner(m, .37, -.14, .04, .4, p)
		v22FvaBanner(m, .37, .14, .04, .4, p)
		if k == BSpecB {
			v22FvaStoneTower(m, -.12, 0, .11, .67, p, false)
		}
	case BCastle:
		v22FvaAltar(m, p, false)
	case BMonastery:
		m.SetMat(MatCut)
		m.Frustum(0, 0, .035, .2, .34, .25, 8, p.stone)
		v22FvaDoor(m, .27, 0, .055, .13, .17, p)
		m.Cylinder(0, 0, .235, .055, .27, 12, p.trim)
		m.SetMat(MatMetal)
		m.Rod(v3(-.07, 0, .27), v3(-.03, 0, .88), .06, .04, 8, p.trim)
		for i := 0; i < 5; i++ {
			a := float64(i) * 1.8
			z := .36 + float64(i)*.115
			v := v3(math.Cos(a)*.16, math.Sin(a)*.16, z)
			m.Rod(v3(-.04, 0, z), v, .018, .012, 6, p.trim)
			m.Sphere(v.X, v.Y, v.Z, .045+.008*float64(i%2), 10, p.trim.Mix(p.stone, .5))
			m.Torus(v, v3(1, .4, .8), .065, .008, 12, 4, p.trim)
		}
		m.Torus(v3(0, 0, .27), v3(0, 0, 1), .26, .014, 16, 4, p.glow)
	case BWonder:
		v22FvaHall(m, -.06, 0, .57, .53, .44, p, false)
		for _, x := range []float64{-.3, .3} {
			for _, y := range []float64{-.3, .3} {
				v22FvaStoneTower(m, x, y, .11, .68, p, true)
			}
		}
		v22FvaStoneTower(m, -.15, 0, .12, 1.05, p, true)
		v22FvaSteps(m, .28, 0, .25, p)
	case BUniversity, BTech:
		v22FvaHall(m, -.12, 0, .45, .66, .42, p, false)
		v22FvaStoneTower(m, .2, .19, .12, ternF(k == BTech, .85, .66), p, true)
		v22FvaHall(m, .2, -.22, .26, .3, .25, p, false)
		m.SetMat(MatMetal)
		m.Torus(v3(.2, .19, ternF(k == BTech, 1.05, .86)), v3(1, 0, 0), .075, .014, 12, 4, p.trim)
	case BDefInf:
		v22FvaStoneTower(m, 0, 0, .26, .55, p, false)
		v22FvaBoltBattery(m, .64, p)
	case BDefAir:
		v22FvaStoneTower(m, 0, 0, .18, .65, p, false)
		v22FvaSkyBattery(m, .73, p)
	case BPowerGen:
		v22FvaCrystalGenerator(m, p, false)
	case BTower, BDefVeh, BShieldGen:
		v22FvaStoneTower(m, 0, 0, .2, .78, p, k == BTower)
		if k == BDefVeh {
			m.SetMat(MatMetal)
			m.Rod(v3(.03, 0, .84), v3(.4, 0, .83), .07, .05, 10, p.dark)
		} else if k == BShieldGen {
			v22FvaMagicCrown(m, 0, 0, .85, p, k == BShieldGen)
		}
	case BSiege, BBlacksmith:
		v22FvaWorkshop(m, p, false, k == BSiege)
	case BAirbase:
		v22FvaStoneTower(m, -.12, 0, .22, .53, p, false)
		v22FvaNest(m, -.12, 0, .64, .26, p)
		v22FvaWings(m, -.12, 0, .78, .32, p.trim)
		v22FvaBlock(m, .27, 0, .04, .15, .49, .12, p.stone)
	case BHouse:
		v22FvaHall(m, 0, -.06, .58, .54, .26, p, true)
		v22FvaBlock(m, -.14, .12, .29, .09, .1, .3, p.stone)
	case BStable:
		v22FvaHall(m, -.22, 0, .3, .67, .25, p, true)
		v22FvaFence(m, .13, 0, .42, .65, p)
		for _, y := range []float64{-.16, .16} {
			v22FvaBlock(m, .2, y, .04, .17, .12, .09, p.wood)
		}
	case BNursery:
		v22FvaFence(m, .02, 0, .76, .76, p)
		v22FvaHall(m, -.25, -.19, .24, .31, .18, p, true)
		v22FvaFeedingYard(m, p)
	case BArchery:
		v22FvaHall(m, -.25, 0, .28, .65, .26, p, true)
		v22FvaTargets(m, p)
	case BSpecA, BMarket:
		v22FvaHall(m, -.12, -.04, .5, .58, .34, p, true)
		v22FvaStalls(m, p, k == BSpecA)
	default:
		v22FvaHall(m, -.1, 0, .47, .59, .29, p, true)
		v22FvaUtility(m, k, p)
	}
}

func v22FvaTent(m *Mesh, x, y, w, d, h float64, p v22FvaPalette) {
	m.SetMat(MatLog)
	v22FvaBlock(m, x, y, .035, w, d, h*.55, p.wood)
	m.SetMat(MatCloth)
	for i := 0; i < 8; i++ {
		a, b := float64(i)*math.Pi/4, float64(i+1)*math.Pi/4
		r0 := v3(x+math.Cos(a)*w*.56, y+math.Sin(a)*d*.56, .035+h*.48)
		r1 := v3(x+math.Cos(b)*w*.56, y+math.Sin(b)*d*.56, .035+h*.48)
		t0 := v3(x+math.Cos(a)*w*.12, y+math.Sin(a)*d*.12, .035+h)
		t1 := v3(x+math.Cos(b)*w*.12, y+math.Sin(b)*d*.12, .035+h)
		m.Face(p.roof.Scale(.85+.04*float64(i%3)), r0, r1, t1, t0)
		m.Rod(r0, t0, .017, .012, 6, p.wood.Scale(1.2))
	}
	m.Face(p.roof, v3(x-w*.12, y-d*.12, .035+h), v3(x+w*.12, y-d*.12, .035+h), v3(x+w*.12, y+d*.12, .035+h), v3(x-w*.12, y+d*.12, .035+h))
	v22FvaDoor(m, x+w*.5, y, .04, w*.29, h*.49, p)
	for _, side := range []float64{-1, 1} {
		m.Rod(v3(x+w*.41, y+side*d*.4, .04), v3(x+w*.43, y+side*d*.43, h*.65), .035, .024, 6, p.wood)
		m.Rod(v3(x+w*.43, y+side*d*.43, h*.65), v3(x+w*.3, y+side*d*.48, h*.94), .024, .002, 6, p.trim)
	}
}

func v22FvaOrc(m *Mesh, k BKind, age int, p v22FvaPalette) {
	switch k {
	case BTownCenter, BWonder:
		v22FvaTent(m, -.06, 0, .66, .66, .58+.035*float64(age), p)
		v22FvaSteps(m, .28, 0, .25, p)
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			x, y := math.Cos(a)*.4, math.Sin(a)*.4
			m.Rod(v3(x, y, .035), v3(x, y, .33), .036, .03, 6, p.wood)
			m.Rod(v3(x, y, .33), v3(x*.9, y*.9, .55), .03, .002, 6, p.trim)
		}
		v22FvaBanner(m, -.16, .05, .52, .45, p)
		if k == BWonder {
			for _, side := range []float64{-1, 1} {
				v22FvaOrcTower(m, -.25, side*.28, .12, .72, p)
			}
		}
	case BHouse:
		m.SetMat(MatCut)
		m.Dome(0, 0, .035, .36, .22, 10, p.stone)
		v22FvaTent(m, -.08, 0, .42, .46, .34, p)
		for i := 0; i < 7; i++ {
			a := float64(i) * math.Pi / 3.5
			m.Rod(v3(math.Cos(a)*.35, math.Sin(a)*.35, .06), v3(math.Cos(a)*.41, math.Sin(a)*.41, .31), .025, .003, 6, p.trim)
		}
	case BBarracks, BSpecB:
		v22FvaTent(m, -.05, 0, .65, .7, .46, p)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(.32, side*.29, .04), v3(.32, side*.29, .62), .022, .013, 6, p.wood)
			v22FvaAxe(m, v3(.32, side*.29, .53), p)
		}
		if k == BSpecB {
			v22FvaTotem(m, -.27, .25, .62, p)
		}
	case BCastle:
		v22FvaAltar(m, p, true)
	case BTech:
		v22FvaTotem(m, 0, 0, .88, p)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(0, side*.09, .72), v3(-.02, side*.38, .85), .035, .007, 7, p.trim)
		}
		m.SetMat(MatLog)
		v22FvaBlock(m, 0, 0, .035, .6, .5, .1, p.wood)
	case BMonastery:
		v22FvaTent(m, -.07, 0, .59, .61, .4, p)
		v22FvaTotem(m, -.2, 0, .77, p)
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(.23, side*.25, .05), v3(.23, side*.25, .49), .02, .013, 6, p.wood)
			m.Torus(v3(.23, side*.25, .44), v3(1, 0, 0), .065, .009, 10, 4, p.trim)
		}
	case BUniversity:
		for _, side := range []float64{-1, 1} {
			v22FvaTent(m, -.16, side*.23, .43, .3, .32, p)
			v22FvaTotem(m, .23, side*.27, .57, p)
		}
		m.SetMat(MatLog)
		m.Cylinder(.1, 0, .035, .08, .22, 10, p.wood.Scale(.75))
		m.Cylinder(.1, 0, .115, .09, .075, 8, p.wood)
		m.Cylinder(.1, 0, .205, .035, .18, 10, p.trim)
	case BDefInf:
		v22FvaOrcBattleDeck(m, p)
		v22FvaBoltBattery(m, .66, p)
	case BDefAir:
		v22FvaOrcBattleDeck(m, p)
		v22FvaSkyBattery(m, .66, p)
	case BPowerGen:
		v22FvaCrystalGenerator(m, p, true)
	case BTower, BDefVeh, BShieldGen:
		v22FvaOrcTower(m, 0, 0, .24, .76, p)
		if k == BDefVeh {
			m.Rod(v3(.08, 0, .83), v3(.4, 0, .84), .065, .04, 8, p.dark)
		}
		if k == BShieldGen {
			v22FvaMagicCrown(m, 0, 0, .91, p, k == BShieldGen)
		}
	case BBlacksmith, BSiege:
		v22FvaWorkshop(m, p, true, k == BSiege)
		v22FvaAxe(m, v3(.3, .2, .5), p)
	case BStable, BAirbase:
		v22FvaTent(m, -.23, 0, .32, .65, .4, p)
		v22FvaFence(m, .13, 0, .42, .65, p)
		if k == BAirbase {
			v22FvaNest(m, .14, 0, .17, .25, p)
			v22FvaWings(m, -.22, 0, .52, .28, p.trim)
		}
	case BNursery:
		v22FvaFence(m, .02, 0, .76, .76, p)
		v22FvaTent(m, -.25, -.21, .25, .28, .21, p)
		v22FvaFeedingYard(m, p)
	case BSpecA, BMarket:
		v22FvaTent(m, -.11, -.06, .53, .59, .44, p)
		v22FvaStalls(m, p, k == BSpecA)
	case BArchery:
		v22FvaTent(m, -.24, 0, .3, .64, .39, p)
		v22FvaTargets(m, p)
	default:
		v22FvaTent(m, -.12, 0, .51, .62, .4, p)
		v22FvaUtility(m, k, p)
	}
}

func v22FvaOrcTower(m *Mesh, x, y, r, h float64, p v22FvaPalette) {
	m.SetMat(MatLog)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			m.Rod(v3(x+sx*r, y+sy*r, .035), v3(x+sx*r*.58, y+sy*r*.58, h), .04, .03, 7, p.wood)
		}
	}
	for _, side := range []float64{-1, 1} {
		m.Rod(v3(x-r, y+side*r, .18), v3(x+r*.65, y+side*r*.65, h*.83), .018, .018, 5, p.wood.Scale(1.25))
	}
	v22FvaBlock(m, x, y, h-.04, r*1.8, r*1.8, .08, p.wood)
	for _, side := range []float64{-1, 1} {
		v22FvaBlock(m, x, y+side*r*.8, h+.04, r*1.8, .035, .09, p.wood)
		v22FvaBlock(m, x+side*r*.8, y, h+.04, .035, r*1.8, .09, p.wood)
	}
	m.SetMat(MatCloth)
	m.Pyramid(x-r, y-r, x+r, y+r, h+.13, r*.7, p.roof)
	v22FvaBanner(m, x-.05, y, h+.24, .3, p)
}

func v22FvaAxe(m *Mesh, v V3, p v22FvaPalette) {
	m.SetMat(MatMetal)
	for _, side := range []float64{-1, 1} {
		m.Face(p.trim, v.Add(v3(0, 0, .1)), v.Add(v3(0, side*.14, .06)), v.Add(v3(0, side*.14, -.06)), v.Add(v3(0, 0, -.02)))
	}
}

func v22FvaTotem(m *Mesh, x, y, h float64, p v22FvaPalette) {
	m.SetMat(MatLog)
	m.Lathe(x, y, .04, h, [][2]float64{{0, .13}, {.15, .11}, {.5, .1}, {.85, .14}, {1, .1}}, 8, p.wood, true)
	for i := 0; i < 3; i++ {
		z := .18 + float64(i)*h*.23
		m.Rod(v3(x+.09, y-.1, z), v3(x+.09, y+.1, z), .02, .02, 5, p.trim)
		m.GlowDot(p.glow, v3(x+.115, y, z+.045), .022)
	}
	reach := math.Min(1, h/.72)
	for _, side := range []float64{-1, 1} {
		m.Rod(v3(x, y+side*.08, h*.7), v3(x, y+side*.27*reach, h*.8), .045, .025, 7, p.wood)
		m.Rod(v3(x, y+side*.27*reach, h*.8), v3(x-.02, y+side*.3*reach, h*.95), .025, .003, 7, p.trim)
	}
}

func v22FvaAltar(m *Mesh, p v22FvaPalette, orc bool) {
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		r := .37 - float64(i)*.065
		m.Frustum(0, 0, .035+float64(i)*.045, .045, r, r, 8, p.stone)
	}
	for _, side := range []float64{-1, 1} {
		if orc {
			v22FvaTotem(m, -.17, side*.27, .52, p)
		} else {
			v22FvaStoneTower(m, -.17, side*.27, .075, .48, p, false)
		}
	}
	stone := p.trim.Mix(p.stone, .55)
	for _, side := range []float64{-1, 1} {
		m.Rod(v3(0, side*.055, .17), v3(0, side*.06, .39), .04, .03, 7, stone)
	}
	v22FvaBlock(m, 0, 0, .37, .17, .19, .19, stone)
	m.Lathe(0, 0, .55, .13, [][2]float64{{0, .045}, {.2, .066}, {.75, .058}, {1, .025}}, 8, stone, true)
	m.Rod(v3(0, -.1, .52), v3(.1, -.2, .44), .04, .03, 7, stone)
	m.Rod(v3(0, .1, .52), v3(.05, .2, .66), .04, .03, 7, stone)
	m.Rod(v3(.06, .2, .39), v3(.06, .2, .82), .016, .016, 6, stone)
	if orc {
		v22FvaAxe(m, v3(.06, .2, .76), p)
	} else {
		v22FvaBlock(m, .06, .2, .75, .13, .18, .07, stone)
	}
	v22FvaSteps(m, .25, 0, .25, p)
}

func v22FvaFeedingYard(m *Mesh, p v22FvaPalette) {
	m.SetMat(MatLog)
	v22FvaBlock(m, .16, .25, .035, .43, .15, .045, p.wood)
	for _, side := range []float64{-1, 1} {
		v22FvaBlock(m, .16, .25+side*.064, .08, .43, .025, .065, p.wood)
		v22FvaBlock(m, .16+side*.202, .25, .08, .025, .13, .065, p.wood)
	}
	m.SetMat(MatGround)
	v22FvaBlock(m, .16, .25, .08, .37, .1, .018, hexc(0xb19e58))
	m.SetMat(MatThatch)
	m.Dome(.24, -.22, .035, .13, .18, 10, hexc(0xb7a064))
	m.Dome(.03, -.2, .035, .09, .12, 8, hexc(0xb7a064))
}

func v22FvaOrcBattleDeck(m *Mesh, p v22FvaPalette) {
	m.SetMat(MatLog)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			m.Rod(v3(sx*.25, sy*.23, .035), v3(sx*.2, sy*.18, .56), .055, .045, 7, p.wood)
		}
		m.Rod(v3(sx*.24, -.22, .12), v3(-sx*.2, .18, .54), .022, .022, 5, p.wood.Scale(1.2))
	}
	v22FvaBlock(m, 0, 0, .54, .59, .52, .07, p.wood)
	for _, side := range []float64{-1, 1} {
		v22FvaBlock(m, -.12, side*.24, .61, .34, .035, .09, p.wood)
		m.Rod(v3(-.23, side*.24, .68), v3(-.29, side*.29, .82), .025, .002, 6, p.trim)
	}
}

func v22FvaBoltBattery(m *Mesh, z float64, p v22FvaPalette) {
	m.SetMat(MatMetal)
	m.Cylinder(0, 0, z-.04, .08, .105, 10, p.dark)
	f := WorldFrame().At(0, 0, z+.07).Pitch(.12)
	m.SetMat(MatLog)
	m.BevelBox(f, .21, .045, .04, .01, p.wood, p.trim)
	for _, side := range []float64{-1, 1} {
		m.Rod(f.P(-.06, 0, 0), f.P(-.08, side*.23, .015), .026, .018, 6, p.wood)
		m.Rod(f.P(-.08, side*.23, .015), f.P(.05, side*.26, -.01), .018, .01, 6, p.trim)
		m.Rod(f.P(.05, side*.26, -.01), f.P(-.18, 0, .025), .004, .004, 4, p.dark)
	}
	m.Rod(f.P(-.2, 0, .05), f.P(.34, 0, .05), .011, .009, 6, p.wood)
	m.SetMat(MatMetal)
	m.Face(p.trim, f.P(.39, 0, .05), f.P(.28, -.035, .05), f.P(.29, 0, .075), f.P(.28, .035, .05))
}

func v22FvaSkyBattery(m *Mesh, z float64, p v22FvaPalette) {
	m.SetMat(MatMetal)
	m.Cylinder(0, 0, z-.045, .09, .15, 12, p.dark)
	m.Cylinder(0, 0, z+.045, .035, .19, 12, p.trim)
	for _, side := range []float64{-1, 1} {
		a, b := v3(-.11, side*.13, z+.1), v3(.3, side*.13, z+.36)
		m.Rod(v3(-.06, side*.13, z+.07), a.Add(v3(0, 0, .05)), .04, .04, 7, p.trim)
		m.LatheAxis(a, b.Sub(a), b.Sub(a).Len(), [][2]float64{{0, .06}, {.2, .055}, {.72, .038}, {1, .043}}, 10, p.dark, true)
		m.Torus(lerp3(a, b, .79), b.Sub(a), .066, .012, 12, 4, p.trim)
		m.GlowDot(p.glow, b.Add(v3(.008, 0, .005)), .035)
	}
	m.Torus(v3(-.08, 0, z+.26), v3(1, 0, .5), .115, .012, 12, 4, p.trim)
}

func v22FvaCrystalGenerator(m *Mesh, p v22FvaPalette, orc bool) {
	m.SetMat(MatCut)
	m.Frustum(0, 0, .035, .12, .37, .31, 8, p.stone)
	m.Cylinder(0, 0, .155, .07, .23, 12, p.trim)
	if orc {
		for _, x := range []float64{-.25, .25} {
			for _, y := range []float64{-.25, .25} {
				m.SetMat(MatLog)
				m.Rod(v3(x, y, .05), v3(x*.85, y*.85, .61), .05, .035, 7, p.wood)
				m.Rod(v3(x*.85, y*.85, .61), v3(x*.55, y*.55, .81), .035, .003, 7, p.trim)
			}
		}
	} else {
		m.SetMat(MatCut)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			x, y := math.Cos(a)*.31, math.Sin(a)*.31
			m.Rod(v3(x, y, .08), v3(x*.6, y*.6, .65), .045, .025, 8, p.stone)
		}
		m.SetMat(MatMetal)
		m.Torus(v3(0, 0, .46), v3(0, 0, 1), .23, .017, 16, 4, p.trim)
		m.Torus(v3(0, 0, .72), v3(0, 0, 1), .21, .014, 16, 4, p.trim)
	}
	m.SetMat(MatCrystal)
	m.Lathe(0, 0, .22, .84, [][2]float64{{0, .06}, {.2, .17}, {.67, .14}, {1, 0}}, 6, p.glow, true)
}

func v22FvaMagicCrown(m *Mesh, x, y, z float64, p v22FvaPalette, shield bool) {
	m.SetMat(MatMetal)
	m.Torus(v3(x, y, z), v3(0, 0, 1), .18, .018, 14, 4, p.trim)
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		v := v3(x+math.Cos(a)*.18, y+math.Sin(a)*.18, z-.07)
		m.Rod(v, v.Add(v3(0, 0, .25)), .022, .009, 6, p.trim)
	}
	m.SetMat(MatCrystal)
	m.Cone(x, y, z, .24, .08, 6, p.glow)
	if shield {
		m.Torus(v3(x, y, z+.1), v3(1, 0, 0), .19, .012, 16, 4, p.glow)
		m.Torus(v3(x, y, z+.1), v3(0, 1, 0), .19, .012, 16, 4, p.glow)
	}
}

func v22FvaDarkHall(m *Mesh, x, y, w, d, h float64, p v22FvaPalette) {
	m.SetMat(MatCut)
	v22FvaBlock(m, x, y, .035, w, d, h, p.stone)
	m.SetMat(MatPaint)
	m.Pyramid(x-w*.56, y-d*.56, x+w*.56, y+d*.56, h+.035, h*.6, p.roof)
	for _, side := range []float64{-1, 1} {
		m.Rod(v3(x+side*w*.52, y-d*.5, .04), v3(x+side*w*.38, y-d*.4, h+.2), .025, .009, 7, p.trim)
		m.Rod(v3(x+side*w*.52, y+d*.5, .04), v3(x+side*w*.38, y+d*.4, h+.2), .025, .009, 7, p.trim)
	}
	v22FvaDoor(m, x+w*.51, y, .04, w*.27, h*.75, p)
}

func v22FvaFelHall(m *Mesh, x, y, w, d, h float64, p v22FvaPalette) {
	m.SetMat(MatMetal)
	m.ExtrudeZ(WorldFrame().At(x, y, 0), [][2]float64{{-w * .5, -d * .4}, {w * .35, -d * .5}, {w * .5, 0}, {w * .35, d * .5}, {-w * .5, d * .4}}, .035, h, .015, p.stone, p.roof)
	for _, side := range []float64{-1, 1} {
		m.Rod(v3(x-w*.4, y+side*d*.38, .04), v3(x-w*.32, y+side*d*.31, h+.24), .034, .004, 7, p.trim)
		m.Glow(p.glow, v3(x+w*.39, y+side*d*.3, .11), v3(x+w*.43, y+side*d*.18, .11), v3(x+w*.43, y+side*d*.18, h*.8), v3(x+w*.39, y+side*d*.3, h*.8))
	}
	v22FvaDoor(m, x+w*.505, y, .04, w*.22, h*.72, p)
}

func v22FvaFarm(m *Mesh, p v22FvaPalette, key string) {
	m.SetMat(MatGround)
	m.Box(-.45, -.45, .036, .45, .45, .052, hexc(0x5d4631), hexc(0x71553b))
	for row := 0; row < 5; row++ {
		y := -.35 + float64(row)*.175
		m.Rod(v3(-.4, y, .058), v3(.4, y, .058), .014, .014, 5, hexc(0x8c6843))
		for j := 0; j < 5; j++ {
			x := -.34 + float64(j)*.17
			if key == "fva_warlords" || key == "fva_infernal" {
				m.Cylinder(x, y, .055, .07, .012, 5, p.wood)
				m.Dome(x, y, .12, .045, .035, 6, p.roof)
			} else {
				m.Rod(v3(x, y, .055), v3(x, y, .17), .008, .004, 4, hexc(0x739341))
				m.Cone(x, y, .14, .055, .022, 5, hexc(0xbcb354))
			}
		}
	}
}

func v22FvaDock(m *Mesh, p v22FvaPalette, key string) {
	m.SetMat(MatLog)
	for i := 0; i < 9; i++ {
		x := -.43 + float64(i)*.105
		v22FvaBlock(m, x, -.31, .035, .09, .2, .055, p.wood)
		v22FvaBlock(m, x, .31, .035, .09, .2, .055, p.wood)
	}
	for _, side := range []float64{-1, 1} {
		for _, x := range []float64{-.35, .35} {
			m.Cylinder(x, side*.32, .015, .18, .025, 7, p.wood)
		}
	}
	if key == "fva_tribes" {
		v22FvaTent(m, -.27, 0, .28, .47, .36, p)
	} else if key == "fva_infernal" {
		v22FvaFelHall(m, -.27, 0, .26, .46, .3, p)
	} else if key == "fva_warlords" {
		v22FvaDarkHall(m, -.27, 0, .27, .47, .28, p)
	} else {
		v22FvaHall(m, -.27, 0, .27, .46, .27, p, true)
	}
	m.Rod(v3(.12, .3, .08), v3(.12, .3, .47), .025, .025, 7, p.wood)
	m.Rod(v3(.12, .3, .47), v3(.3, 0, .4), .025, .018, 7, p.wood)
	m.Rod(v3(.3, 0, .4), v3(.3, 0, .14), .005, .005, 4, p.dark)
}

func v22FvaFence(m *Mesh, x, y, w, d float64, p v22FvaPalette) {
	m.SetMat(MatLog)
	for _, side := range []float64{-1, 1} {
		for i := 0; i < 5; i++ {
			xx := x - w/2 + w*float64(i)/4
			m.Rod(v3(xx, y+side*d/2, .035), v3(xx, y+side*d/2, .25), .018, .012, 5, p.wood)
		}
		m.Rod(v3(x-w/2, y+side*d/2, .17), v3(x+w/2, y+side*d/2, .17), .014, .014, 5, p.wood)
	}
	for i := 0; i < 4; i++ {
		yy := y - d/2 + d*float64(i)/3
		m.Rod(v3(x+w/2, yy, .035), v3(x+w/2, yy, .25), .018, .012, 5, p.wood)
	}
}

func v22FvaNest(m *Mesh, x, y, z, r float64, p v22FvaPalette) {
	m.SetMat(MatLog)
	m.Cylinder(x, y, z-.06, .06, r, 12, p.wood.Scale(.6))
	for i := 0; i < 16; i++ {
		a := float64(i) * math.Pi / 8
		b := a + .8
		m.Rod(v3(x+math.Cos(a)*r, y+math.Sin(a)*r, z), v3(x+math.Cos(b)*r, y+math.Sin(b)*r, z+.025), .015, .011, 5, p.wood.Scale(.8+.04*float64(i%4)))
	}
}

func v22FvaWings(m *Mesh, x, y, z, r float64, col RGB) {
	m.SetMat(MatStone)
	for _, side := range []float64{-1, 1} {
		for i := 0; i < 6; i++ {
			t := float64(i) / 5
			m.Rod(v3(x, y+side*.04, z), v3(x-.09+t*.17, y+side*r*(.58+t*.42), z+.15-t*.16), .024, .004, 6, col)
		}
	}
}

func v22FvaTargets(m *Mesh, p v22FvaPalette) {
	m.SetMat(MatLog)
	for _, y := range []float64{-.23, 0, .23} {
		m.Rod(v3(.22, y, .04), v3(.2, y, .35), .018, .018, 6, p.wood)
		m.LatheAxis(v3(.2, y, .34), v3(1, 0, 0), .025, [][2]float64{{0, .085}, {1, .085}}, 12, p.trim, true)
		m.Torus(v3(.23, y, .34), v3(1, 0, 0), .052, .012, 12, 4, p.roof)
		m.GlowDot(p.team, v3(.237, y, .34), .018)
	}
}

func v22FvaStalls(m *Mesh, p v22FvaPalette, tavern bool) {
	m.SetMat(MatLog)
	for _, y := range []float64{-.19, .19} {
		m.Lathe(.31, y, .04, .13, [][2]float64{{0, .055}, {.2, .065}, {.8, .065}, {1, .055}}, 8, p.wood, true)
		m.Torus(v3(.31, y, .075), v3(0, 0, 1), .063, .006, 10, 4, p.dark)
	}
	if tavern {
		m.Rod(v3(.22, .25, .32), v3(.44, .25, .32), .013, .013, 5, p.wood)
		v22FvaBlock(m, .38, .25, .16, .12, .025, .14, p.wood)
		m.SetMat(MatPaint)
		m.GlowDot(p.trim, v3(.38, .266, .24), .028)
	} else {
		m.SetMat(MatCloth)
		m.Face(p.team, v3(.12, -.32, .31), v3(.12, .32, .31), v3(.43, .32, .25), v3(.43, -.32, .25))
		for _, y := range []float64{-.32, .32} {
			m.Rod(v3(.43, y, .04), v3(.43, y, .25), .012, .012, 5, p.wood)
		}
	}
}

func v22FvaUtility(m *Mesh, k BKind, p v22FvaPalette) {
	switch k {
	case BLumber:
		m.SetMat(MatLog)
		for i := 0; i < 4; i++ {
			y := -.24 + float64(i)*.14
			m.Rod(v3(.19, y, .095), v3(.42, y, .095), .045, .045, 8, p.wood)
			m.LatheAxis(v3(.425, y, .095), v3(1, 0, 0), .005, [][2]float64{{0, .032}, {1, .032}}, 8, p.trim, true)
		}
	case BMining:
		m.SetMat(MatStone)
		for i := 0; i < 5; i++ {
			m.Cone(.22+float64(i%2)*.12, -.24+float64(i/2)*.18, .04, .14+float64(i%3)*.04, .075, 6, p.stone.Mix(p.trim, float64(i%3)*.25))
		}
	case BMill:
		m.SetMat(MatLog)
		v := v3(.18, 0, .35)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + .35
			b := v.Add(v3(0, math.Cos(a)*.32, math.Sin(a)*.32))
			m.Rod(v, b, .012, .027, 5, p.wood)
			m.Rod(v.Add(v3(0, math.Cos(a)*.18, math.Sin(a)*.18)), b, .022, .035, 5, p.trim)
		}
	default:
		v22FvaBanner(m, .31, .24, .04, .42, p)
	}
}

func v22FvaWall(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	if m := fwbWall(f, pc, mask, fort); m != nil {
		return m
	}
	if f.Key == "fva_valentine" || f.Key == "fva_tribes" {
		return fwaWall(f, pc, mask, fort)
	}
	m := NewMesh()
	m.ZBuf = true
	p := v22FvaPal(f, pc)
	h := ternF(fort, 1.08, .84)
	m.SetMat(MatCut)
	if f.Key == "fva_tribes" || f.Key == "fva_nightwood" {
		m.SetMat(MatLog)
		p.stone = p.wood
	}
	v22FvaBlock(m, .5, .5, 0, .28, .28, h, p.stone)
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*.5, float64(dirs8[d][1])*.5
		l := math.Hypot(ax, ay)
		dir := v3(ax/l, ay/l, 0)
		mid := v3(.5+ax/2, .5+ay/2, h/2)
		m.OBox(mid, dir, l/2, .115, h/2, p.stone, p.stone.Scale(1.15))
		for i := 0; i < 3; i++ {
			v := v3(.5, .5, h).Add(dir.Mul(l * float64(i) / 3))
			if f.Key == "fva_tribes" || f.Key == "fva_nightwood" {
				m.Cone(v.X, v.Y, h, .19, .065, 5, p.trim)
			} else {
				m.OBox(v.Add(v3(0, 0, .04)), dir, .055, .13, .065, p.stone, p.trim)
			}
		}
	}
	if f.Key == "fva_warlords" || f.Key == "fva_infernal" {
		m.Cone(.5, .5, h, .28, .12, 6, p.trim)
	}
	return m
}

func v22FvaGate(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
	if m := fwbGate(f, pc, axis, open, fort); m != nil {
		return m
	}
	if f.Key == "fva_valentine" || f.Key == "fva_tribes" {
		return fwaGate(f, pc, axis, open, fort)
	}
	m := NewMesh()
	m.ZBuf = true
	p := v22FvaPal(f, pc)
	L := float64(gateLen(BGate))
	h := ternF(fort, 1.35, 1.1)
	m.SetMat(MatCut)
	if f.Key == "fva_tribes" || f.Key == "fva_nightwood" {
		m.SetMat(MatLog)
		p.stone = p.wood
	}
	for _, x := range []float64{.4, L - .4} {
		v22FvaBlock(m, x, .5, 0, .65, .65, h, p.stone)
		m.Pyramid(x-.37, .13, x+.37, .87, h, .3, p.roof)
		v22FvaBanner(m, x, .5, h+.25, .3, p)
	}
	v22FvaBlock(m, L/2, .5, h-.23, L-.7, .25, .2, p.stone)
	if !open {
		m.SetMat(MatLog)
		for x := .77; x < L-.7; x += .16 {
			m.Rod(v3(x, .5, .03), v3(x, .5, h-.2), .027, .027, 6, p.wood)
		}
		m.Rod(v3(.75, .5, h*.4), v3(L-.75, .5, h*.4), .03, .03, 6, p.trim)
	}
	if axis == 1 {
		m.Transform(func(v V3) V3 {
			return v3(v.Y, v.X, v.Z)
		})
	}
	return m
}

func v22FvaBody(m *Mesh, c *SFCtx, race, kind string, o HumOpt) HDRig {
	return v22FvaBodyParts(m, c, race, kind, o, false)
}

func v22FvaBodyParts(m *Mesh, c *SFCtx, race, kind string, o HumOpt, centaur bool) HDRig {
	priorMat := m.SetMat(MatCloth)
	defer m.SetMat(priorMat)
	b := math.Max(.8, o.Bulk)
	key := ""
	if c.U != nil {
		key = c.U.Key
	}
	hero := c.U != nil && c.U.Hero
	naked := race == "orc" || race == "maghar" || race == "tauren" || race == "highmountain" || race == "troll" || race == "zandalari" || kind == "ghoul" || kind == "abomination" || kind == "demonhunter" || kind == "archimonde" || kind == "imp" || kind == "pitlord"
	worker := kind == "worker" || kind == "tool" || kind == "ganarg" || kind == "crew"
	plate := kind == "shield" || kind == "knight" || kind == "warden" || kind == "avatar" || kind == "felguard" || kind == "doomguard" || kind == "dreadlord" || kind == "hammer" || strings.Contains(key, "spellbreaker")
	bow := kind == "bow" || kind == "archer"
	pose := 3
	if o.Gun == GkRifle || o.Gun == GkLauncher {
		pose = 0
	}
	if o.Gun == GkBlade || o.Gun == GkTool || kind == "axe" || kind == "hammer" || kind == "totem" {
		pose = 2
	}
	if o.Gun == GkStaff || bow {
		pose = 1
	}
	r := hdHumanRig(c, RigOpt{Bulk: b, Pose: pose})
	if pose == 2 {
		r.ElR = v3(.07, -.24*b, .61+.11*c.Atk)
		r.HandR = v3(.23, -.22*b, .55+.29*c.Atk)
	}
	if bow {
		r.ElL, r.HandL = v3(.2, .18, .72), v3(.4, .14, .75)
		r.ElR, r.HandR = v3(-.08, -.22, .75), v3(.13-c.Atk*.1, .08, .76)
	}
	if o.Gun == GkStaff {
		r.ElR, r.HandR = v3(.08, -.24*b, .64), v3(.24, -.25*b, .64)
	}
	if kind == "ghoul" {
		r.Head.X += .13
		r.Head.Z -= .05
		r.Chest.X += .06
		r.HandL.Z = .34
		r.HandR.Z = .34
	}
	W := WorldFrame()
	leather, trim := hexc(0x533c2a), hexc(0xc4ab6b)
	body, arm := o.Body, o.Armor
	if naked {
		m.SetMat(MatSkin)
		body = o.Skin
	}
	if worker {
		body = hexc(0xa98a60)
		arm = leather
	}
	if kind == "archer" {
		body = hexc(0x465c57)
		arm = hexc(0x667d6a)
	}
	if kind == "demonhunter" {
		arm = hexc(0x434b42)
	}
	if !centaur {
		for _, lg := range [][3]V3{{r.HipL, r.KneeL, r.AnkL}, {r.HipR, r.KneeR, r.AnkR}} {
			col := leather
			if naked && kind != "abomination" {
				col = o.Skin.Scale(.88)
			}
			if o.Thin {
				col = o.Skin
			}
			w := .145 * b
			if o.Thin {
				w = .045
			}
			m.HDLimb(lg[0], lg[1], v3(1, 0, 0), w, w*.9, w*.92, w*.86, w*.7, w*.75, .025, col)
			m.HDLimb(lg[1], lg[2], v3(1, 0, 0), w*.72, w*.8, w*.82, w*.9, w*.55, w*.58, .02, ternRGB(plate, arm, col))
			if o.Thin {
				m.Rod(lg[1].Add(v3(0, .02, 0)), lg[2].Add(v3(0, .02, 0)), .012, .01, 6, col)
				m.Sphere(lg[1].X, lg[1].Y, lg[1].Z, .035, 8, col)
			}
			footCol := leather
			if plate {
				footCol = arm
			}
			if o.Thin {
				footCol = o.Skin
			}
			if race == "tauren" || race == "highmountain" || race == "draenei" || race == "lightforged" || race == "demon" {
				footCol = hexc(0x39332e)
			}
			m.BevelBox(W.At(lg[2].X+.045, lg[2].Y, lg[2].Z-.009), .105*b, .059*b, .041, .015, footCol, footCol.Scale(1.18))
			if plate {
				m.BevelBox(W.At(lg[1].X+.055, lg[1].Y, lg[1].Z), .035, .071*b, .055, .016, arm, trim)
			} else if !o.Thin {
				m.LatheAxis(lg[2].Add(v3(0, 0, .11)), v3(0, 0, 1), .035, [][2]float64{{0, .068 * b}, {1, .073 * b}}, 8, trim.Scale(.7), false)
			}
		}
	}
	if o.Thin {
		m.Rod(r.Pelvis, r.Neck, .025, .026, 8, o.Skin)
		for i := 0; i < 5; i++ {
			z := .61 + float64(i)*.041
			for _, s := range []float64{-1, 1} {
				m.TubePath([]V3{v3(-.02, 0, z), v3(-.055, s*.09, z+.01), v3(.045, s*.105, z), v3(.09, s*.03, z-.025)}, .015, .012, 5, o.Skin)
			}
		}
		m.Torus(r.Pelvis, v3(0, 0, 1), .085, .025, 10, 5, o.Skin)
	} else {
		m.LoftF(FrameAlong(r.Pelvis.Add(v3(0, 0, -.06)), r.Neck, v3(1, 0, 0)), []float64{0, .12, .29, .38}, [][][2]float64{secOctC(.27*b, .21*b, .045), secOctC(.25*b, .19*b, .04), secOctC(.4*b, .24*b, .06), secOctC(.18*b, .14*b, .03)}, body, true)
		if naked {
			for _, s := range []float64{-1, 1} {
				m.Ellipsoid(v3(.075*b, s*.09*b, .69), v3(.105*b, s*.095*b, .78), .094*b, 10, o.Skin)
				for i := 0; i < 2; i++ {
					m.BevelBox(W.At(.11*b, s*.045*b, .61+float64(i)*.055), .023, .04*b, .03, .012, o.Skin.Scale(.94), o.Skin)
				}
			}
		} else if plate {
			m.BevelBox(W.At(.115*b, 0, .718), .05, .176*b, .115, .035, arm, arm.Scale(1.25))
			m.Rod(v3(.17*b, 0, .62), v3(.17*b, 0, .81), .014, .009, 5, trim)
		} else {
			m.Rod(v3(.12*b, -.1*b, .79), v3(.12*b, .08*b, .5), .021, .022, 5, leather)
		}
		m.BevelBox(W.At(.006, 0, .493), .12*b, .145*b, .031, .015, leather, leather)
		m.BevelBox(W.At(.134*b, 0, .496), .014, .037, .028, .006, trim, trim)
	}
	if !centaur && o.Skirt != (RGB{}) {
		m.LoftF(Frame{r.Pelvis, v3(0, 0, -1), v3(0, 1, 0), v3(-1, 0, 0)}, []float64{0, .2, .43}, [][][2]float64{secOctC(.29*b, .22*b, .04), secOctC(.34*b, .3*b, .055), secOctC(.42*b, .35*b, .06)}, o.Skirt, false)
		for i := 0; i < 7; i++ {
			a := float64(i) * 2 * math.Pi / 7
			m.Rod(v3(math.Cos(a)*.12*b, math.Sin(a)*.15*b, .46), v3(math.Cos(a)*.18*b, math.Sin(a)*.21*b, .07), .012, .018, 5, o.Skirt.Scale(.78))
		}
	} else if !centaur && (naked || plate) {
		for _, s := range []float64{-1, 1} {
			m.Face(ternRGB(plate, o.Body, leather), v3(s*.124*b, -.13*b, .5), v3(s*.124*b, .13*b, .5), v3(s*.145*b, .11*b, .3), v3(s*.145*b, 0, .26), v3(s*.145*b, -.11*b, .3))
		}
	}
	if o.Cape != (RGB{}) {
		for i := 0; i < 6; i++ {
			y0, y1 := (-.18+float64(i)*.06)*b, (-.12+float64(i)*.06)*b
			x := -.16 - .02*float64(i%2)
			m.Face(o.Cape.Scale(.82+float64(i%2)*.18), v3(-.09, y0, .8), v3(-.09, y1, .8), v3(x-.08, y1*1.3, .13+.025*c.Walk), v3(x-.08, y0*1.3, .13-.025*c.Walk))
		}
	}
	for j, a := range [][3]V3{{r.ShL, r.ElL, r.HandL}, {r.ShR, r.ElR, r.HandR}} {
		col := body
		w := .14 * b
		if o.Thin {
			w = .04
			col = o.Skin
		}
		m.HDLimb(a[0], a[1], v3(0, 0, 1), w, w, w*1.14, w, w*.75, w*.72, .025, col)
		m.HDLimb(a[1], a[2], v3(0, 0, 1), w*.8, w*.85, w*.95, w*.85, w*.55, w*.55, .02, ternRGB(plate, arm, col))
		m.Ellipsoid(a[2].Add(v3(0, 0, -.025)), a[2].Add(v3(.035, 0, .015)), .043*b, 8, ternRGB(plate, arm, o.Skin))
		if plate || hero && kind != "abomination" && kind != "ghoul" || naked && j == 0 && !worker && kind != "abomination" && kind != "ghoul" && race != "troll" && race != "zandalari" {
			p := a[0].Add(v3(-.01, 0, .025))
			m.BevelBox(W.At(p.X, p.Y, p.Z), .115*b, .112*b, .072, .027, arm, arm.Scale(1.2))
			m.Rod(p.Add(v3(.106*b, -.08*b, -.025)), p.Add(v3(.106*b, .08*b, -.025)), .012, .012, 5, trim)
			if race == "orc" || race == "demon" {
				for i := 0; i < 3; i++ {
					m.Rod(p.Add(v3(-.07+float64(i)*.065, 0, .06)), p.Add(v3(-.11+float64(i)*.07, 0, .17)), .027, 0, 6, trim)
				}
			}
		}
		if !o.Thin {
			mid := lerp3(a[1], a[2], .67)
			m.LatheAxis(mid, a[2].Sub(a[1]).Norm(), .065, [][2]float64{{0, .057 * b}, {1, .05 * b}}, 8, ternRGB(plate, trim, leather), false)
		}
	}
	m.Rod(r.Neck.Add(v3(0, 0, -.025)), r.Head, .053*b, .058, 10, o.Skin)
	hp := r.Head
	if o.Thin || o.H == HkSkull && kind != "ghoul" {
		fvaDSkull(m, hp, .086, o.Skin, c.Glow)
		for i := 0; i < 4; i++ {
			m.Box(hp.X+.066, hp.Y-.04+float64(i)*.025, hp.Z-.072, hp.X+.099, hp.Y-.028+float64(i)*.025, hp.Z-.047, o.Skin, o.Skin)
		}
	} else {
		m.Ellipsoid(hp.Add(v3(-.01, 0, -.035)), hp.Add(v3(0, 0, .045)), .085, 12, o.Skin)
		m.BevelBox(W.At(hp.X+.055, hp.Y, hp.Z-.05), .056, .068, .038, .018, o.Skin, o.Skin.Scale(1.08))
		m.Rod(hp.Add(v3(.075, 0, .005)), hp.Add(v3(.12, 0, -.028)), .024, .017, 6, o.Skin)
		for _, s := range []float64{-1, 1} {
			m.BevelBox(W.At(hp.X+.075, hp.Y+s*.05, hp.Z+.017), .02, .032, .013, .006, o.Skin.Scale(.72), o.Skin)
			m.GlowDot(ternRGB(race == "nightelf" || race == "demon", c.Glow, hexc(0xe6d6b7)), hp.Add(v3(.091, s*.043, .004)), .01)
		}
	}
	if o.H == HkClosed || o.H == HkFin || plate && !naked && kind != "hammer" {
		m.LatheAxis(hp.Add(v3(-.006, 0, .006)), v3(0, 0, 1), .118, [][2]float64{{0, .102}, {.45, .097}, {.8, .07}, {1, .023}}, 12, arm, true)
		m.Rod(hp.Add(v3(.104, -.084, 0)), hp.Add(v3(.104, .084, 0)), .018, .018, 6, arm.Scale(1.3))
		m.BevelBox(W.At(hp.X+.107, 0, hp.Z-.03), .016, .012, .042, .004, arm, trim)
		for _, s := range []float64{-1, 1} {
			m.BevelBox(W.At(hp.X+.075, s*.08, hp.Z-.05), .023, .016, .06, .006, arm, arm)
		}
		m.Face(o.Body, hp.Add(v3(-.1, -.018, .06)), hp.Add(v3(.06, -.018, .1)), hp.Add(v3(.015, -.018, .23)), hp.Add(v3(-.16, -.018, .19)))
	} else if o.H == HkHood {
		m.LatheAxis(hp.Add(v3(-.025, 0, -.055)), v3(-.05, 0, 1), .21, [][2]float64{{0, .105}, {.55, .1}, {1, .017}}, 10, o.Helm, true)
		m.Face(hexc(0x24282a), hp.Add(v3(.088, -.066, -.045)), hp.Add(v3(.088, .066, -.045)), hp.Add(v3(.09, .055, .04)), hp.Add(v3(.09, 0, .075)), hp.Add(v3(.09, -.055, .04)))
		m.BevelBox(W.At(hp.X+.095, 0, hp.Z-.025), .015, .045, .039, .01, o.Skin, o.Skin)
	} else if !o.Thin && kind != "abomination" && kind != "ghoul" {
		hair := hexc(0x47382c)
		if race == "nightelf" {
			hair = hexc(0x263e46)
		}
		if kind == "staff" || kind == "mage" || kind == "hammer" {
			hair = hexc(0xb4b3a4)
		}
		if strings.Contains(key, "sorceress") {
			hair = hexc(0xdbbd6b)
		}
		m.Dome(hp.X-.015, hp.Y, hp.Z+.018, .092, .088, 10, hair)
		if race == "nightelf" || kind == "demonhunter" || strings.Contains(key, "sorceress") {
			for _, s := range []float64{-1, 1} {
				m.TubePath([]V3{hp.Add(v3(-.02, s*.07, .05)), hp.Add(v3(-.08, s*.1, -.08)), hp.Add(v3(-.15, s*.1, -.25))}, .035, .016, 7, hair)
			}
		}
	}
	if race == "tauren" || race == "highmountain" {
		m.Ellipsoid(v3(-.1, 0, .72), v3(-.07, 0, .95), .18, 12, o.Skin.Scale(.5))
		m.Ellipsoid(hp.Add(v3(.04, 0, -.02)), hp.Add(v3(.2, 0, -.08)), .105, 10, o.Skin.Scale(.75))
		m.Torus(hp.Add(v3(.25, 0, -.085)), v3(1, 0, 0), .035, .008, 10, 4, trim)
		for _, s := range []float64{-1, 1} {
			m.TubePath([]V3{hp.Add(v3(-.025, s*.09, .03)), hp.Add(v3(-.04, s*.27, .07)), hp.Add(v3(.06, s*.3, .22))}, .047, .003, 7, hexc(0xe0cc9a))
		}
	}
	if race == "orc" || race == "maghar" {
		m.BevelBox(W.At(hp.X+.105, 0, hp.Z-.055), .05, .085, .042, .014, o.Skin, o.Skin)
		for _, s := range []float64{-1, 1} {
			m.Rod(hp.Add(v3(.14, s*.06, -.06)), hp.Add(v3(.15, s*.068, .025)), .019, .002, 6, hexc(0xe9dcc0))
		}
		m.TubePath([]V3{hp.Add(v3(-.025, 0, .08)), hp.Add(v3(-.07, 0, .2)), hp.Add(v3(-.15, 0, .22))}, .038, .016, 7, hexc(0x29282b))
	}
	if race == "troll" || race == "zandalari" {
		for _, s := range []float64{-1, 1} {
			m.Face(o.Skin, hp.Add(v3(-.02, s*.06, .04)), hp.Add(v3(-.1, s*.23, .12)), hp.Add(v3(.01, s*.09, -.04)))
			m.TubePath([]V3{hp.Add(v3(.1, s*.05, -.06)), hp.Add(v3(.19, s*.07, .025)), hp.Add(v3(.2, s*.08, .13))}, .023, .002, 7, hexc(0xe5d7a7))
		}
		for i := 0; i < 5; i++ {
			x := hp.X - .08 + float64(i)*.035
			m.Face(hexc(0xb84426), v3(x, -.018, hp.Z+.075), v3(x, .018, hp.Z+.075), v3(x-.045, 0, hp.Z+.26))
		}
	}
	if kind == "demonhunter" {
		m.Rod(hp.Add(v3(.093, -.075, .01)), hp.Add(v3(.093, .075, .01)), .023, .023, 6, hexc(0x24282b))
		for _, s := range []float64{-1, 1} {
			m.TubePath([]V3{v3(.13, s*.14, .79), v3(.16, s*.08, .73), v3(.132, s*.1, .65)}, .012, .007, 5, hexc(0x5ce66a))
		}
	}
	m.SetMat(MatMetal)
	v22FvaWeapon(m, c, r, race, kind, o)
	return r
}

func v22FvaWeapon(m *Mesh, c *SFCtx, r HDRig, race, kind string, o HumOpt) {
	wood, steel, gold := hexc(0x715036), hexc(0xabb8bf), hexc(0xc4a76c)
	h := r.HandR
	axis := v3(.22+c.Atk*.45, 0, .9-c.Atk*.7).Norm()
	end := h.Add(axis.Mul(.5))
	bow := kind == "bow" || kind == "archer"
	if bow {
		h = r.HandL
		a, b := h.Add(v3(-.08, 0, -.34)), h.Add(v3(-.08, 0, .34))
		m.TubePath([]V3{a, h.Add(v3(.06, 0, -.18)), h, h.Add(v3(.06, 0, .18)), b}, .021, .015, 7, steel.Mix(wood, .5))
		m.Rod(a, r.HandR, .003, .003, 4, hexc(0xdacbb0))
		m.Rod(r.HandR, b, .003, .003, 4, hexc(0xdacbb0))
		m.Rod(r.HandR, h.Add(v3(.36, 0, .01)), .007, .006, 5, wood)
		m.Rod(h.Add(v3(.36, 0, .01)), h.Add(v3(.44, 0, .01)), .022, 0, 5, steel)
		q := v3(-.17, .11, .57)
		m.LatheAxis(q, v3(-.1, .1, 1).Norm(), .3, [][2]float64{{0, .045}, {1, .063}}, 8, wood, false)
		for i := 0; i < 5; i++ {
			p := q.Add(v3(-.035+float64(i%2)*.03, float64(i-2)*.018, .22))
			m.Rod(p, p.Add(v3(-.02, 0, .22)), .007, .005, 5, wood)
			m.Face(hexc(0xc8d1be), p.Add(v3(-.03, 0, .17)), p.Add(v3(.015, 0, .21)), p.Add(v3(.015, 0, .13)))
		}
		return
	}
	if o.Gun == GkRifle || o.Gun == GkLauncher {
		f := FrameAlong(h.Add(v3(-.16, 0, -.02)), h.Add(v3(.55, .03, .04)), v3(0, 0, 1))
		m.BevelBox(f.At(.17, 0, 0), .19, .032, .04, .013, wood, wood.Scale(1.3))
		m.Rod(f.P(.14, 0, .038), f.P(.72, 0, .038), .024, .019, 10, steel)
		m.Rod(f.P(.715, 0, .038), f.P(.73, 0, .038), .013, .013, 8, hexc(0x1a2326))
		m.BevelBox(f.At(.3, 0, .063), .025, .024, .02, .005, gold, gold)
		if o.Gun == GkLauncher {
			m.Rod(f.P(.25, 0, .07), f.P(.65, 0, .07), .085, .055, 10, steel)
		}
		return
	}
	if o.Gun == GkStaff || kind == "spear" || kind == "dryad" || kind == "totem" {
		lo, hi := h.Add(v3(-.08, 0, -.55)), h.Add(v3(.08, 0, .57))
		m.Rod(lo, hi, .023, .025, 8, wood)
		if kind == "spear" || kind == "dryad" {
			m.Rod(hi, hi.Add(v3(.03, 0, .23)), .055, 0, 7, steel)
		} else if kind == "totem" {
			m.LatheAxis(hi.Add(v3(0, 0, -.3)), v3(0, 0, 1), .43, [][2]float64{{0, .115}, {.15, .14}, {.7, .12}, {1, .14}}, 8, wood, true)
			for _, z := range []float64{-.26, .04} {
				m.LatheAxis(hi.Add(v3(0, 0, z)), v3(0, 0, 1), .035, [][2]float64{{0, .145}, {1, .145}}, 8, c.Team(.7), false)
			}
			m.Face(steel, hi.Add(v3(.13, -.09, -.2)), hi.Add(v3(.13, .09, -.2)), hi.Add(v3(.15, 0, -.08)))
		} else {
			m.Torus(hi, v3(0, 1, 0), .07, .014, 10, 5, gold)
			m.GlowDot(c.Glow, hi, .045)
		}
		return
	}
	if kind == "hammer" || kind == "axe" || o.Gun == GkTool || o.Gun == GkBlade && kind != "demonhunter" && kind != "warden" {
		m.Rod(h.Add(axis.Mul(-.12)), end, .025, .023, 8, wood)
		if kind == "hammer" {
			m.BevelBox(FrameAlong(end, end.Add(v3(0, 1, 0)), axis), .18, .075, .1, .025, steel, gold)
			m.BevelBox(WorldFrame().At(end.X+.09, end.Y, end.Z), .01, .05, .055, .007, c.Team(.6), gold)
		} else if o.Gun == GkTool {
			f := FrameAlong(end, end.Add(axis), v3(0, 1, 0))
			m.TubePath([]V3{f.P(-.09, -.22, 0), f.P(.025, -.09, 0), f.P(.03, .09, 0), f.P(-.06, .23, 0)}, .027, .003, 7, steel)
		} else if kind == "axe" {
			f := FrameAlong(end.Add(axis.Mul(-.06)), end.Add(axis), v3(0, 1, 0))
			for _, s := range []float64{-1, 1} {
				for _, z := range []float64{-.018, .018} {
					m.Face(steel, f.P(-.07, s*.025, z), f.P(.08, s*.025, z), f.P(.14, s*.16, z), f.P(.08, s*.25, z), f.P(-.08, s*.26, z), f.P(-.16, s*.15, z))
				}
				m.Rod(f.P(-.08, s*.26, -.018), f.P(.08, s*.25, -.018), .016, .016, 5, steel.Scale(1.2))
			}
		} else {
			m.Rod(h.Add(axis.Mul(.1)).Add(v3(0, -.1, 0)), h.Add(axis.Mul(.1)).Add(v3(0, .1, 0)), .018, .018, 6, gold)
			m.LoftF(FrameAlong(h.Add(axis.Mul(.13)), end, v3(0, 1, 0)), []float64{0, .3, .46}, [][][2]float64{secOctC(.022, .09, .008), secOctC(.018, .075, .006), secOctC(.002, .003, .001)}, steel, true)
		}
	}
	if kind == "shield" || kind == "knight" {
		p := r.HandL.Add(v3(.05, 0, .01))
		for _, d := range []float64{0, .028} {
			m.Face(ternRGB(d == 0, steel, c.Team(.8)), p.Add(v3(d, -.15, .2)), p.Add(v3(d, .15, .2)), p.Add(v3(d, .17, -.04)), p.Add(v3(d, 0, -.28)), p.Add(v3(d, -.17, -.04)))
		}
		m.Rod(p.Add(v3(.033, 0, -.22)), p.Add(v3(.033, 0, .16)), .018, .018, 6, gold)
		m.Rod(p.Add(v3(.033, -.12, .07)), p.Add(v3(.033, .12, .07)), .018, .018, 6, gold)
	}
	if kind == "demonhunter" || kind == "warden" {
		for _, hand := range []V3{r.HandL, r.HandR} {
			m.Rod(hand.Add(v3(0, -.065, 0)), hand.Add(v3(0, .065, 0)), .025, .025, 7, wood)
			for _, s := range []float64{-1, 1} {
				m.Face(steel, hand.Add(v3(0, s*.05, -.02)), hand.Add(v3(.08, s*.16, .01)), hand.Add(v3(-.08, s*.36, .04)), hand.Add(v3(-.14, s*.22, .035)))
				m.Rod(hand.Add(v3(0, s*.05, 0)), hand.Add(v3(-.07, s*.29, .03)), .013, .008, 5, c.Glow)
			}
		}
	}
	if o.Gun == GkClaws {
		for _, hand := range []V3{r.HandL, r.HandR} {
			for i := 0; i < 3; i++ {
				m.Rod(hand.Add(v3(.02, float64(i-1)*.025, 0)), hand.Add(v3(.18, float64(i-1)*.025, -.045)), .013, 0, 6, steel)
			}
		}
	}
}

func fvaAHRoof(m *Mesh, x, y, z, w, d, h float64, col RGB, horde bool) {
	if horde {
		m.Cone(x, y, z, h, math.Max(w, d)*.75, 8, col)
		return
	}
	m.Face(col, v3(x-w/2, y-d/2, z), v3(x-w/2, y+d/2, z), v3(x, y+d/2, z+h), v3(x, y-d/2, z+h))
	m.Face(col.Scale(.86), v3(x, y-d/2, z+h), v3(x, y+d/2, z+h), v3(x+w/2, y+d/2, z), v3(x+w/2, y-d/2, z))
	for _, s := range []float64{-1, 1} {
		m.Face(col.Scale(.75), v3(x-w/2, y+s*d/2, z), v3(x+w/2, y+s*d/2, z), v3(x, y+s*d/2, z+h))
	}
}

func fvaAHBldTower(m *Mesh, x, y, z, r, h float64, stone, roof, trim RGB, horde bool) {
	if horde {
		m.Cylinder(x, y, z, h, r, 8, stone)
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(x+s*r*.8, y, z), v3(x+s*r*.8, y, z+h), .055, .055, 6, trim)
		}
	} else {
		m.BevelBox(WorldFrame().At(x, y, z+h/2), r, r, h/2, .035, stone, stone.Scale(1.12))
	}
	fvaAHRoof(m, x, y, z+h, r*2.3, r*2.3, h*.45, roof, horde)
	m.BevelBox(WorldFrame().At(x+r+.005, y, z+h*.65), .012, r*.28, h*.18, .006, hexc(0x253047), trim)
}

func fvaAHBuildingMesh(m *Mesh, k BKind, c *SFBCtx) bool {
	m.ZBuf = true
	s := c.S
	horde := c.F.Key == "fva_tribes"
	stone := hexc(0xb2afa1)
	roof := hexc(0x4c6499)
	wood := hexc(0x785438)
	trim := hexc(0xcba657)
	if horde {
		stone = hexc(0x886549)
		roof = hexc(0x934338)
		trim = hexc(0xd3bb88)
	}
	roof = roof.Mix(c.PC, .25)
	m.BevelBox(WorldFrame().At(0, 0, .06), s*.48, s*.48, .06, .04, stone.Scale(.7), stone.Scale(.85))
	wall := func(x, y, w, d, h float64) {
		m.BevelBox(WorldFrame().At(x, y, .12+h/2), w/2, d/2, h/2, .025, stone, stone.Scale(1.1))
		fvaAHRoof(m, x, y, .12+h, w*1.12, d*1.12, .35*s, roof, horde)
	}
	switch k {
	case BFarm:
		m.Box(-s*.43, -s*.43, .12, s*.43, s*.43, .16, hexc(0x5c4933), hexc(0x7a5b38))
		for j := -3; j <= 3; j++ {
			y := float64(j) * s * .1
			for i := -3; i <= 3; i++ {
				x := float64(i) * s * .1
				m.Rod(v3(x, y, .16), v3(x, y, .4), .015, .008, 4, hexc(0x8b9e4b))
				m.Cone(x, y, .35, .12, .04, 5, hexc(0xd2b55b))
			}
		}
		return true
	case BWall, BPalisade:
		m.BevelBox(WorldFrame().At(0, 0, .45), s*.5, .17, .4, .02, stone, stone.Scale(1.1))
		for i := -2; i <= 2; i++ {
			m.Box(float64(i)*s*.2-.06, -.2, .83, float64(i)*s*.2+.06, .2, 1.02, stone, trim)
		}
		return true
	case BGate, BPalGate:
		for _, side := range []float64{-1, 1} {
			fvaAHBldTower(m, side*s*.35, 0, .12, s*.15, s*.55, stone, roof, trim, horde)
		}
		m.BevelBox(WorldFrame().At(0, 0, s*.6), s*.28, .14, .1, .025, stone, trim)
		for i := -2; i <= 2; i++ {
			m.Rod(v3(float64(i)*s*.08, 0, .1), v3(float64(i)*s*.08, 0, s*.6), .02, .02, 5, wood)
		}
		return true
	case BTower, BDefInf, BDefVeh, BDefAir, BPowerGen, BShieldGen:
		fvaAHBldTower(m, 0, 0, .12, s*.25, s*.85, stone, roof, trim, horde)
		switch k {
		case BDefVeh:
			m.Rod(v3(.1, 0, s*.9), v3(s*.55, 0, s*.85), .1, .075, 10, c.Metal)
		case BDefInf:
			m.Rod(v3(.2, 0, s*.8), v3(s*.4, 0, s*.85), .025, .025, 6, wood)
		case BPowerGen, BShieldGen, BDefAir:
			z := s * 1.15
			m.Cylinder(0, 0, z, .08, s*.16, 12, trim)
			m.Cone(0, 0, z+.08, s*.38, s*.14, 6, c.Glow)
			if k == BPowerGen {
				for i := 0; i < 3; i++ {
					a := float64(i) * 2 * math.Pi / 3
					m.Rod(v3(math.Cos(a)*s*.33, math.Sin(a)*s*.33, .15), v3(math.Cos(a)*s*.21, math.Sin(a)*s*.21, s*.55), .04, .02, 7, trim)
					m.GlowDot(c.Glow, v3(math.Cos(a)*s*.33, math.Sin(a)*s*.33, .2), .08)
				}
			}
			if k == BShieldGen {
				for i := 0; i < 4; i++ {
					a := float64(i) * math.Pi / 2
					x, y := math.Cos(a)*s*.32, math.Sin(a)*s*.32
					m.Rod(v3(x, y, .12), v3(x, y, s*.8), .06, .04, 8, stone)
					m.GlowDot(c.Glow, v3(x, y, s*.84), .1)
				}
			}
		}
		return true
	case BWonder:
		wall(0, 0, s*.65, s*.65, s*.5)
		for _, x := range []float64{-.32, .32} {
			for _, y := range []float64{-.32, .32} {
				fvaAHBldTower(m, x*s, y*s, .12, s*.13, s*.9, stone, roof, trim, horde)
			}
		}
		fvaAHBldTower(m, -s*.08, 0, s*.48, s*.17, s*.62, stone, roof, trim, horde)
		m.Box(s*.32, -s*.12, .12, s*.48, s*.12, s*.4, wood, trim)
	case BTownCenter:
		wall(-s*.08, 0, s*.65, s*.55, s*.38)
		fvaAHBldTower(m, -s*.25, s*.24, .12, s*.12, s*.62, stone, roof, trim, horde)
		wall(s*.28, -s*.08, s*.22, s*.32, s*.24)
	case BCastle:
		m.Cylinder(0, 0, .12, .22, s*.32, 8, stone)
		m.Cylinder(0, 0, .34, .16, s*.24, 8, trim)
		for _, side := range []float64{-1, 1} {
			fvaAHBldTower(m, -s*.15, side*s*.3, .12, s*.1, s*.4, stone, roof, trim, horde)
		}
		fig := NewMesh()
		fc := &SFCtx{U: &SFUnit{Hero: true}, Main: stone, Sec: stone, Metal: stone, PC: trim, Acc: trim, Glow: c.Glow}
		fvaAHFigure(fig, fc, ternS(horde, "orc", "human"), ternS(horde, "axe", "hammer"))
		fig.Transform(func(p V3) V3 {
			return p.Mul(s * .5).Add(v3(0, 0, .5))
		})
		m.Append(fig)
	case BNursery, BStable, BAirbase:
		wall(-s*.22, 0, s*.35, s*.6, s*.28)
		for _, side := range []float64{-1, 1} {
			for i := 0; i < 5; i++ {
				x := s * (-.05 + float64(i)*.1)
				m.Rod(v3(x, side*s*.35, .12), v3(x, side*s*.35, .45), .025, .025, 5, wood)
			}
			m.Rod(v3(0, side*s*.35, .36), v3(s*.4, side*s*.35, .36), .025, .025, 5, wood)
		}
		if k == BStable {
			m.BevelBox(WorldFrame().At(s*.18, 0, .25), s*.15, s*.1, .12, .025, wood, trim)
			m.Rod(v3(s*.1, 0, .3), v3(s*.35, 0, .65), .07, .04, 8, wood)
		}
		if k == BNursery {
			for _, off := range []float64{-.16, .16} {
				m.Dome(s*.2, off*s, .12, s*.13, s*.22, 8, hexc(0xc8ae66))
			}
		}
		if k == BAirbase {
			m.Cylinder(s*.2, 0, .15, .24, s*.2, 10, wood)
			for i := 0; i < 10; i++ {
				a := float64(i) * math.Pi / 5
				m.Rod(v3(s*.2+math.Cos(a)*s*.2, math.Sin(a)*s*.2, .35), v3(s*.2+math.Cos(a+.8)*s*.2, math.Sin(a+.8)*s*.2, .42), .025, .025, 5, wood)
			}
		}
	case BSiege, BBlacksmith:
		wall(-s*.1, 0, s*.65, s*.65, s*.32)
		m.Cylinder(-s*.25, s*.2, .2, s*.65, s*.08, 8, stone.Scale(.6))
		m.Box(s*.2, -s*.22, .12, s*.42, s*.08, .25, c.Metal, c.Metal.Scale(1.2))
		m.GlowDot(hexc(0xffa037), v3(s*.22, 0, .28), s*.09)
		if k == BSiege {
			m.Rod(v3(s*.26, 0, .28), v3(s*.42, .22, .7), .045, .07, 8, wood)
		}
	case BMonastery, BUniversity, BTech:
		wall(0, 0, s*.65, s*.65, s*.45)
		fvaAHBldTower(m, -s*.25, s*.22, .12, s*.12, s*.7, stone, roof, trim, horde)
		m.Cone(s*.12, 0, s*.76, s*.3, s*.1, 6, c.Glow)
		switch k {
		case BMonastery:
			m.Cylinder(s*.3, 0, .12, s*.16, s*.15, 8, trim)
			m.Sphere(s*.3, 0, s*.4, s*.08, 8, c.Glow)
		case BUniversity:
			for i := 0; i < 4; i++ {
				m.Box(s*.25, float64(i-2)*s*.08, .12, s*.38, float64(i-2)*s*.08+s*.055, s*.3, wood, trim)
			}
		case BTech:
			for _, off := range []float64{-.2, .2} {
				m.Rod(v3(s*.3, off*s, .12), v3(s*.3, off*s, s*.65), .025, .025, 6, trim)
				m.Sphere(s*.3, off*s, s*.7, s*.08, 8, c.Glow)
			}
		}
		if horde && k == BTech {
			m.Cylinder(s*.28, 0, .12, s*.8, s*.1, 8, wood)
			for _, z := range []float64{.35, .6} {
				m.Rod(v3(s*.28, 0, s*z), v3(s*.28, s*.25, s*z+.05), .035, .01, 7, trim)
			}
		}
	case BSpecA:
		wall(0, 0, s*.68, s*.6, s*.35)
		m.Rod(v3(s*.35, -s*.28, .12), v3(s*.35, -s*.28, s*.65), .025, .025, 6, wood)
		m.Box(s*.22, -s*.3, s*.43, s*.45, -s*.26, s*.6, wood, trim)
		for _, side := range []float64{-1, 1} {
			m.Cylinder(s*.33, side*s*.13, .12, s*.17, s*.08, 8, wood)
		}
	case BDock:
		wall(-s*.2, 0, s*.35, s*.7, s*.25)
		for _, side := range []float64{-1, 1} {
			m.Box(-s*.03, side*s*.32-s*.065, .15, s*.47, side*s*.32+s*.065, .24, wood, wood.Scale(1.2))
		}
	case BLumber:
		wall(-s*.2, 0, s*.4, s*.55, s*.3)
		for i := 0; i < 4; i++ {
			m.Rod(v3(s*.05, float64(i-2)*s*.1, .2), v3(s*.4, float64(i-2)*s*.1, .2), .06, .06, 8, wood)
		}
	case BMining:
		wall(-s*.18, 0, s*.43, s*.6, s*.3)
		for i := 0; i < 5; i++ {
			m.Cone(s*.2+float64(i%2)*s*.1, float64(i/2-1)*s*.12, .12, s*.22, s*.09, 6, ternRGB(i%2 == 0, c.Glow, trim))
		}
	case BMill:
		wall(0, 0, s*.48, s*.55, s*.4)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + .4
			m.Rod(v3(s*.27, 0, s*.5), v3(s*.27, math.Cos(a)*s*.38, s*.5+math.Sin(a)*s*.38), .025, .06, 6, wood)
		}
	case BMarket:
		wall(-s*.2, 0, s*.38, s*.65, s*.3)
		for _, side := range []float64{-1, 1} {
			wall(s*.2, side*s*.23, s*.28, s*.28, s*.15)
			m.Cylinder(s*.18, side*s*.2, .12, s*.12, s*.08, 8, trim)
		}
	case BBarracks, BArchery, BSpecB:
		wall(-s*.1, 0, s*.65, s*.7, s*.38)
		if k == BSpecB {
			m.Cylinder(s*.33, 0, .12, s*.18, s*.14, 10, stone)
			m.Rod(v3(s*.33, 0, s*.3), v3(s*.33, 0, s*.7), .035, .015, 6, trim)
			m.GlowDot(c.Glow, v3(s*.33, 0, s*.72), .07)
		}
		if k == BArchery {
			for _, off := range []float64{-.15, .15} {
				m.Cylinder(s*.35, off*s, .15, s*.2, s*.09, 8, wood)
				m.GlowDot(hexc(0xc96b4d), v3(s*.35, off*s, s*.4), .05)
			}
		}
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(s*.31, side*s*.2, .12), v3(s*.31, side*s*.2, s*.65), .025, .025, 6, wood)
			m.Face(roof, v3(s*.31, side*s*.2, s*.6), v3(s*.31, side*s*.2+s*.14, s*.6), v3(s*.31, side*s*.2+s*.14, s*.4), v3(s*.31, side*s*.2, s*.43))
		}
	default:
		wall(0, 0, s*.65, s*.65, s*.3)
	}
	m.BevelBox(WorldFrame().At(s*.3, 0, s*.2), .015, s*.08, s*.16, .01, wood, trim)
	for _, side := range []float64{-1, 1} {
		m.BevelBox(WorldFrame().At(s*.245, side*s*.19, s*.33), .012, s*.045, s*.06, .008, hexc(0xf1d58f), trim)
	}
	if horde {
		for _, side := range []float64{-1, 1} {
			m.Rod(v3(s*.38, side*s*.35, .12), v3(s*.35, side*s*.4, s*.55), .055, .008, 7, trim)
		}
	}
	return true
}

func fvaAHFigure(m *Mesh, c *SFCtx, race, kind string) {
	if race == "pitlord" {
		fvaAHPitLord(m, c)
		return
	}
	skin := hexc(0xd7ae8a)
	bulk := 1.0
	hunch := 0.0
	h := HkOpen
	armor := c.Metal
	cloth := c.Team(.65)
	glow := c.Glow
	switch race {
	case "orc":
		skin = hexc(0x678753)
		bulk = 1.25
		hunch = .13
	case "maghar":
		skin = hexc(0x965f42)
		bulk = 1.25
		hunch = .13
	case "dwarf", "darkiron", "earthen":
		bulk = 1.3
		skin = hexc(0xc69472)
		if race == "darkiron" {
			skin = hexc(0x6e6666)
			glow = hexc(0xf78c3b)
		}
		if race == "earthen" {
			skin = hexc(0x908c86)
			armor = hexc(0xa88e56)
			glow = hexc(0x7de6f2)
		}
	case "gnome", "mechagnome", "goblin", "vulpera":
		bulk = .95
		skin = hexc(0xd3b092)
		if race == "goblin" {
			skin = hexc(0x6f9a42)
		}
		if race == "vulpera" {
			skin = hexc(0xbf925b)
		}
		if race == "mechagnome" {
			armor = hexc(0xc8a86a)
		}
	case "tauren", "highmountain":
		skin = hexc(0x836246)
		bulk = 1.5
		hunch = .15
	case "troll", "zandalari":
		skin = hexc(0x6c9b9d)
		bulk = 1.05
		hunch = .2
		if race == "zandalari" {
			skin = hexc(0x698e80)
			hunch = 0
		}
	case "highelf", "bloodelf", "voidelf", "nightborne", "undeadelf":
		skin = hexc(0xdac1a2)
		bulk = .88
		if race == "voidelf" {
			skin = hexc(0xa195bf)
			glow = hexc(0xc292fa)
		}
		if race == "nightborne" {
			skin = hexc(0x8583b3)
			glow = hexc(0xa4caff)
		}
		if race == "undeadelf" {
			skin = hexc(0xa7a9ae)
			glow = hexc(0xd75e53)
		}
	case "draenei", "lightforged":
		skin = hexc(0x93a2c9)
		bulk = 1.15
		if race == "lightforged" {
			skin = hexc(0xb7b7c0)
			armor = hexc(0xe0c575)
			glow = hexc(0xffe6a4)
		}
	case "worgen":
		skin = hexc(0x6f737a)
		bulk = 1.2
		hunch = .23
	case "pandaren":
		skin = hexc(0xe0ddcc)
		bulk = 1.5
	case "dracthyr":
		skin = hexc(0x708b80)
		bulk = 1.08
	case "haranir":
		skin = hexc(0x9b829f)
		bulk = .95
		glow = hexc(0x86e7ca)
	case "undead", "skeleton":
		skin = hexc(0xa6ad94)
		bulk = .85
		hunch = .15
		h = HkSkull
	case "moknathal":
		skin = hexc(0xa89467)
		bulk = 1.4
	case "gnt":
		skin = hexc(0xb6a089)
		bulk = 1.7
	case "demon":
		skin = hexc(0x8f453b)
		bulk = 1.4
	case "naga":
		skin = hexc(0x709783)
		bulk = .95
	}
	gun := GkNone
	switch kind {
	case "sword", "shield", "knight", "glaive", "cleaver":
		gun = GkBlade
	case "staff", "mage", "spear", "storm":
		gun = GkStaff
	case "worker", "tool":
		gun = GkTool
	case "rifle":
		gun = GkRifle
	case "rocket":
		gun = GkLauncher
	case "claws":
		gun = GkClaws
	}
	robe := RGB{}
	cape := RGB{}
	if kind == "staff" || kind == "mage" || kind == "storm" {
		robe = cloth
		cape = cloth.Scale(.8)
	}
	if c.U.Hero {
		cape = cloth
		armor = armor.Mix(c.Acc, .2)
	}
	if kind == "shield" || kind == "knight" {
		h = HkClosed
	}
	if race == "voidelf" || race == "undeadelf" {
		h = HkHood
	}
	if race == "dwarf" && kind == "rifle" {
		cloth, cape, armor, h = hexc(0x4c6251), hexc(0x354638), hexc(0x62695e), HkHood
	}
	if c.U != nil && strings.HasSuffix(c.U.Key, "_priest") {
		cloth, robe, cape, armor = hexc(0xe0d7bc), hexc(0xd8cba8), hexc(0x94634c), hexc(0xc9b777)
	}
	if c.U != nil && strings.HasSuffix(c.U.Key, "_sorceress") {
		cloth, robe, cape, armor = hexc(0x5d7394), hexc(0x4b6589), hexc(0x849db7), hexc(0xd4be82)
		bulk = .82
	}
	if (race == "tauren" || race == "highmountain") && kind == "staff" {
		skin = hexc(0xc4c2ac)
	}
	sub := NewMesh()
	v22FvaBody(sub, c, race, kind, HumOpt{Body: cloth, Armor: armor, Helm: armor, Skin: skin, H: h, Gun: gun, GunCol: hexc(0x6c5742), Blade: armor, Bulk: bulk, Hunch: hunch, Pads: ternF(c.U.Hero, .9, .3), Cape: cape, Skirt: robe, Tail: race == "dracthyr", Horns: race == "demon", Legs: ternRGB(race == "mechagnome", armor, RGB{})})
	if race == "naga" {
		sub.Transform(func(p V3) V3 {
			if p.Z < .42 {
				p.Z = .42
			}
			return p.Add(v3(0, 0, .15))
		})
		for i := 0; i < 6; i++ {
			x := -float64(i) * .12
			z := .25 - float64(i)*.025
			sub.Sphere(x, math.Sin(float64(i)*.7)*.12, z, .16-float64(i)*.015, 8, skin)
		}
	}
	m.Append(sub)
	if race == "pandaren" || race == "worgen" || race == "vulpera" {
		col := skin.Scale(.7)
		if race == "pandaren" {
			col = hexc(0x343537)
		}
		for _, s := range []float64{-1, 1} {
			m.Sphere(0, s*.11, 1.02, .055, 8, col)
			m.Sphere(.09, s*.06, .92, .045, 8, col)
		}
		m.Ellipsoid(v3(.08, 0, .86), v3(.21, 0, .87), .085, 8, skin)
		if race == "vulpera" || race == "worgen" {
			for _, s := range []float64{-1, 1} {
				m.Cone(-.02, s*.1, 1, .2, .065, 6, skin)
			}
			m.Rod(v3(-.08, 0, .4), v3(-.4, 0, .25), .075, .12, 8, skin)
		}
	}
	if race == "draenei" || race == "lightforged" {
		for _, s := range []float64{-1, 1} {
			m.Rod(v3(-.02, s*.1, 1), v3(-.06, s*.25, 1.03), .045, .026, 7, hexc(0xd9cdae))
			m.Rod(v3(-.06, s*.25, 1.03), v3(.02, s*.28, 1.18), .026, .002, 6, hexc(0xd9cdae))
			if race == "highmountain" {
				m.Rod(v3(-.06, s*.22, 1.04), v3(-.2, s*.3, 1.24), .022, .004, 5, hexc(0xd9cdae))
			}
		}
	}
	if strings.Contains(race, "elf") || race == "nightborne" || race == "haranir" || race == "goblin" {
		for _, s := range []float64{-1, 1} {
			m.Face(skin, v3(-.02, s*.08, .96), v3(-.08, s*.27, 1.04), v3(.05, s*.09, .87))
			if race == "haranir" {
				m.GlowDot(glow, v3(.12, s*.07, .87), .02)
				m.Rod(v3(-.07, s*.08, 1), v3(-.15, s*.14, 1.18), .035, .005, 5, hexc(0x59464e))
			}
		}
	}
	if race == "dwarf" || race == "darkiron" || race == "earthen" {
		for _, y := range []float64{-.045, 0, .045} {
			m.TubePath([]V3{v3(.1, y, .87), v3(.15, y, .74), v3(.13, y, .59)}, .042, .016, 8, ternRGB(race == "darkiron", hexc(0xe96f35), hexc(0xb49672)))
			m.Torus(v3(.14, y, .67), v3(0, 0, 1), .026, .008, 8, 4, c.Acc)
		}
		if race == "earthen" {
			for _, s := range []float64{-1, 1} {
				m.GlowDot(glow, v3(.09, s*.18, .73), .05)
			}
		}
	}
	if race == "dracthyr" || kind == "wingeddemon" {
		fvaAHWings(m, v3(-.06, 0, .7), .85, hexc(0x454e56), skin, .05)
		m.Rod(v3(-.1, 0, .43), v3(-.65, 0, .2), .06, .01, 7, skin)
	}
	if race == "gnome" || race == "mechagnome" || race == "goblin" {
		for _, s := range []float64{-1, 1} {
			m.Cylinder(.11, s*.055, .89, .07, .05, 8, c.Acc)
			m.GlowDot(glow, v3(.15, s*.055, .94), .035)
		}
	}
	switch kind {
	case "flask":
		m.Sphere(.24, -.25, .62, .1, 8, hexc(0x6da53f))
		m.Cylinder(.24, -.25, .68, .1, .04, 8, hexc(0x9fc66a))
	case "banner":
		m.Rod(v3(0, -.25, .1), v3(0, -.25, 1.6), .02, .02, 6, c.Metal)
		m.Face(cloth, v3(0, -.25, 1.5), v3(-.55, -.25, 1.5), v3(-.5, -.25, 1.12), v3(0, -.25, 1.16))
	case "alchemist":
		rider := NewMesh()
		fvaAHFigure(rider, c, "goblin", "flask")
		rider.Transform(func(p V3) V3 {
			return p.Mul(.4).Add(v3(-.08, 0, .9))
		})
		m.Append(rider)
		m.Cylinder(-.15, .22, .45, .35, .12, 8, hexc(0x6a9c4c))
	}
	if race == "dwarf" || race == "darkiron" || race == "earthen" {
		m.Transform(func(p V3) V3 {
			p.Z *= .86
			return p
		})
	} else if hunch > 0 {
		m.Transform(func(p V3) V3 {
			p.X += math.Max(0, p.Z-.5) * hunch
			return p
		})
	}
}

func fvaAHPitLord(m *Mesh, c *SFCtx) {
	skin, horn := hexc(0x80533d), hexc(0xdac599)
	metal := hexc(0x494744)
	m.SetMat(MatSkin)
	m.Ellipsoid(v3(-.6, 0, .55), v3(.35, 0, .58), .31, 12, skin)
	m.Ellipsoid(v3(.22, 0, .62), v3(.22, 0, 1.04), .29, 12, skin.Scale(1.12))
	for i, x := range []float64{-.5, .31} {
		for _, s := range []float64{-1, 1} {
			step := c.Walk * .09 * s * ternF(i == 0, 1, -1)
			hip, knee := v3(x, s*.24, .57), v3(x-.06+step, s*.32, .28)
			foot := v3(x+.08+step, s*.35, .055)
			m.limb(hip, knee, .1, .085, skin)
			m.limb(knee, foot, .085, .07, skin.Scale(.84))
			m.BevelBox(WorldFrame().At(foot.X+.025, foot.Y, .05), .11, .085, .05, .015, metal, skin)
			for _, d := range []float64{-.04, .04} {
				m.Rod(foot.Add(v3(.06, d, 0)), foot.Add(v3(.18, d, -.01)), .025, .003, 5, horn)
			}
		}
	}
	m.Rod(v3(-.72, 0, .55), v3(-1.03, .04, .33), .1, .055, 8, skin)
	m.Rod(v3(-1.03, .04, .33), v3(-1.15, .15, .48), .055, .005, 7, skin)
	for i := 0; i < 5; i++ {
		m.Cone(-.64+float64(i)*.17, 0, .78, .15, .045, 6, horn)
	}
	m.BevelBox(WorldFrame().At(.38, 0, .93), .045, .22, .12, .025, metal, c.Team(.6))
	m.Ellipsoid(v3(.25, 0, 1.09), v3(.33, 0, 1.24), .16, 10, skin)
	m.Ellipsoid(v3(.38, 0, 1.12), v3(.51, 0, 1.11), .1, 10, skin.Scale(.9))
	for _, s := range []float64{-1, 1} {
		m.Rod(v3(.25, s*.1, 1.28), v3(.08, s*.23, 1.4), .06, .035, 7, horn)
		m.Rod(v3(.08, s*.23, 1.4), v3(.26, s*.25, 1.49), .035, .002, 7, horn)
		m.Rod(v3(.48, s*.075, 1.07), v3(.57, s*.11, 1.22), .035, .003, 7, horn)
		m.GlowDot(hexc(0xa3e35c), v3(.46, s*.078, 1.22), .03)
		shoulder := v3(.2, s*.3, 1.05)
		elbow := v3(.26, s*.47, .84)
		hand := v3(.44+c.Atk*.13, s*.47, .78+c.Atk*.12)
		m.limb(shoulder, elbow, .11, .09, skin)
		m.limb(elbow, hand, .09, .085, skin)
		m.Sphere(hand.X, hand.Y, hand.Z, .085, 8, skin)
		m.BevelBox(WorldFrame().At(.17, s*.31, 1.11), .15, .17, .1, .035, metal, c.Team(.65))
		m.Cone(.13, s*.35, 1.19, .16, .05, 6, horn)
		m.Face(skin.Scale(.75), v3(.04, s*.19, 1.02), v3(-.43, s*.57, 1.2), v3(-.28, s*.48, .82), v3(-.08, s*.22, .78))
		m.Rod(v3(.04, s*.19, 1.02), v3(-.43, s*.57, 1.2), .035, .008, 6, horn)
	}
	grip := v3(.44+c.Atk*.13, -.47, .78+c.Atk*.12)
	end := grip.Add(v3(.4, 0, .32))
	m.Rod(grip.Add(v3(-.12, 0, -.1)), end, .035, .03, 7, hexc(0x40342a))
	m.BevelBox(WorldFrame().At(end.X, end.Y, end.Z).Pitch(-.45), .23, .035, .17, .025, metal, c.Acc)
	m.SetMat(MatMetal)
}

func fvaAHWings(m *Mesh, root V3, span float64, edge, membrane RGB, flap float64) {
	for _, s := range []float64{-1, 1} {
		a := root.Add(v3(.18, s*.1, 0))
		b := root.Add(v3(-.05, s*span, .12+flap))
		d := root.Add(v3(-.35, s*span*.75, -.1+flap))
		tip := root.Add(v3(-.55, s*span*.25, -.1))
		m.Face(membrane, a, b, d, tip)
		for _, p := range []V3{b, d, tip} {
			m.Rod(a, p, .025, .008, 6, edge)
		}
	}
}

func fvaDSkull(m *Mesh, p V3, r float64, bone, glow RGB) {
	m.Sphere(p.X, p.Y, p.Z, r, 8, bone)
	m.Box(p.X+r*.3, p.Y-r*.6, p.Z-r*.9, p.X+r*.85, p.Y+r*.6, p.Z-r*.35, bone.Scale(.8), bone)
	for _, s := range []float64{-1, 1} {
		m.GlowDot(glow, p.Add(v3(r*.9, s*r*.4, r*.08)), r*.18)
	}
}

func fvaDBow(m *Mesh, p V3, wood, tip RGB) {
	a, b := p.Add(v3(-.06, -.32, 0)), p.Add(v3(-.06, .32, 0))
	mid := p.Add(v3(.13, 0, 0))
	m.Rod(a, mid, .02, .028, 6, wood)
	m.Rod(mid, b, .028, .02, 6, wood)
	m.Rod(a, b, .006, .006, 4, tip)
	m.Rod(p.Add(v3(-.13, 0, 0)), p.Add(v3(.32, 0, 0)), .009, .009, 5, wood)
	m.Rod(p.Add(v3(.32, 0, 0)), p.Add(v3(.4, 0, 0)), .035, 0, 5, tip)
}

var (
	exuHDGun   = hexc(0x3c3c3a)
	exuHDBrass = hexc(0xb08a3c)
	exuHDLamp  = hexc(0xfff2c0)
)

func exuHDRivets(m *Mesh, a, b, n V3, sp, r float64, c RGB) {
	l := b.Sub(a).Len()
	k := int(l / sp)
	for i := 0; i <= k; i++ {
		m.Stud(lerp3(a, b, float64(i)/math.Max(1, float64(k))), n, r, r*0.7, c)
	}
}

func exuHDSandbags(m *Mesh, a, b V3, rows int, col RGB) {
	d := b.Sub(a)
	l := d.Len()
	f := FrameAlong(a, b, v3(0, 0, 1))
	n := int(l / 0.085)
	for r := 0; r < rows; r++ {
		off := float64(r%2) * 0.04
		for i := 0; i < n; i++ {
			x := off + float64(i)*0.085 + 0.04
			if x > l-0.03 {
				break
			}
			k := 0.92 + 0.08*math.Sin(float64(i*7+r*3))
			m.BevelBox(Frame{f.P(x, 0, 0.022+float64(r)*0.042), f.X, f.Y, v3(0, 0, 1)}, 0.04, 0.032, 0.02, 0.014, col.Scale(k*0.9), col.Scale(k))
		}
	}
}

func exuHDGuardHQ(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	age := c.Age
	W := WorldFrame()
	stone := hexc(0x8c8a7c)
	wall := hexc(0x7a7c6c)
	olive := c.Main
	dk := hexc(0x4a4a44)
	gold := exuIGold
	win := hexc(0xffc860)
	pc := c.PC
	cx, cy := s/2, s/2
	m.SetMat(MatPaint)
	base := W.At(cx, cy, 0)
	m.SetMat(MatCut)
	m.ExtrudeZ(base, secOctC(s*0.96, s*0.96, s*0.12), 0, 0.12, 0.05, stone, stone.Scale(1.05))
	m.SetMat(MatPaint)
	bw := s * 0.62
	H := 1.3 + 0.1*float64(age)
	m.ExtrudeZ(base, secOctC(bw, bw, bw*0.18), 0.12, H, 0.03, wall, wall.Scale(1.04))
	m.LoftF(base.Pitch(math.Pi/2), []float64{0, 0.28}, [][][2]float64{secOctC(bw*1.12, bw*1.12, bw*0.2), secOctC(bw*1.0, bw*1.0, bw*0.18)}, wall.Scale(0.92), false)
	half := bw / 2
	for _, face := range []int{0, 1} {
		var fr Frame
		if face == 0 {
			fr = Frame{v3(cx+half, cy, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		} else {
			fr = Frame{v3(cx, cy+half, 0), v3(-1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		}
		wl := half - bw*0.18
		for _, z := range []float64{0.45, 0.8, H - 0.2} {
			m.Groove(fr.P(-wl, 0.001, z), fr.P(wl, 0.001, z), fr.Y, 0.012, dk)
		}
		for _, x := range []float64{-wl * 0.33, wl * 0.33} {
			m.Groove(fr.P(x, 0.001, 0.3), fr.P(x, 0.001, H-0.04), fr.Y, 0.012, dk)
		}
		for _, x := range []float64{-wl * 0.68, wl * 0.68} {
			bf := Frame{fr.P(x, 0, 0), fr.Y, fr.X, fr.Z}
			m.Extrude(bf, [][2]float64{{0, 0.12}, {0.24, 0.12}, {0.24, 0.35}, {0.12, 0.65}, {0.12, H - 0.25}, {0.06, H + 0.12}, {0.0, H + 0.12}}, -0.055, 0.055, 0.014, wall.Scale(0.95), wall)
			m.Stud(bf.P(0.12, 0, 0.8), bf.X, 0.022, 0.014, gold)
			exuISkullX2(m, bf.P(0.125, 0, H-0.35), bf.X, 0.04)
		}
		exuHDRivets(m, fr.P(-wl, 0.004, H-0.06), fr.P(wl, 0.004, H-0.06), fr.Y, 0.07, 0.01, wall.Scale(0.9))
		exuHDRivets(m, fr.P(-wl, 0.004, 0.33), fr.P(wl, 0.004, 0.33), fr.Y, 0.07, 0.01, wall.Scale(0.9))
		if face == 0 {
			for _, x := range []float64{-wl*0.33 - 0.12, -wl*0.33 + 0.12, wl*0.33 - 0.12, wl*0.33 + 0.12} {
				for _, z0 := range []float64{0.55, 0.92} {
					m.BevelBox(Frame{fr.P(x, 0.008, z0+0.09), fr.X, fr.Y, fr.Z}, 0.045, 0.012, 0.12, 0.008, dk, dk)
					m.Glow(win, fr.P(x-0.028, 0.021, z0), fr.P(x+0.028, 0.021, z0), fr.P(x+0.028, 0.021, z0+0.17), fr.P(x, 0.021, z0+0.21), fr.P(x-0.028, 0.021, z0+0.17))
				}
			}
		} else {
			m.BevelBox(Frame{fr.P(0, 0.03, 0.36), fr.X, fr.Y, fr.Z}, 0.34, 0.035, 0.26, 0.02, dk, dk)
			m.BevelBox(Frame{fr.P(0, 0.05, 0.35), fr.X, fr.Y, fr.Z}, 0.28, 0.02, 0.22, 0.01, olive, olive)
			m.Groove(fr.P(0, 0.071, 0.13), fr.P(0, 0.071, 0.57), fr.Y, 0.01, dk)
			m.SetMat(MatFlat)
			for i := 0; i < 7; i++ {
				x := -0.27 + float64(i)*0.09
				col := hexc(0xe0b020)
				if i%2 == 1 {
					col = hexc(0x1a1a1a)
				}
				m.Face(col, fr.P(x, 0.072, 0.13), fr.P(x+0.09, 0.072, 0.13), fr.P(x+0.06, 0.072, 0.2), fr.P(x-0.03, 0.072, 0.2))
			}
			m.SetMat(MatPaint)
			exuICrestY(m, v3(cx, cy+half+0.075, 0.92), 0.42, gold)
			m.Stud(fr.P(0, 0.07, 0.92), fr.Y, 0.06, 0.035, gold.Scale(0.9))
			exuHDSandbags(m, fr.P(-0.95, 0.62, 0.12), fr.P(-0.4, 0.45, 0.12), 3, hexc(0x9a8a62))
			exuHDSandbags(m, fr.P(0.4, 0.45, 0.12), fr.P(0.95, 0.62, 0.12), 3, hexc(0x9a8a62))
		}
	}
	roof := W.At(cx, cy, H)
	m.ExtrudeZ(roof, secOctC(bw*1.02, bw*1.02, bw*0.19), 0, 0.03, 0.01, dk, wall.Scale(0.9))
	oct := secOctC(bw*1.02, bw*1.02, bw*0.19)
	for i := range oct {
		j := (i + 1) % len(oct)
		for k := 0; k < 3; k++ {
			t := (float64(k) + 0.5) / 3
			q := [2]float64{oct[i][0] + (oct[j][0]-oct[i][0])*t, oct[i][1] + (oct[j][1]-oct[i][1])*t}
			ang := math.Atan2(oct[j][1]-oct[i][1], oct[j][0]-oct[i][0])
			m.BevelBox(roof.At(q[0], q[1], 0.11).Yaw(ang), 0.07, 0.035, 0.08, 0.012, wall, wall.Scale(1.05))
		}
	}
	for _, a := range []float64{-1, 1} {
		for _, b := range []float64{-1, 1} {
			p := v3(cx+a*half*0.78, cy+b*half*0.78, H+0.03)
			m.LatheAxis(p, v3(0, 0, 1), 0.07, [][2]float64{{0, 0.11}, {0.8, 0.1}, {1, 0.08}}, 12, wall, true)
			tf := Frame{p.Add(v3(0, 0, 0.1)), v3(math.Cos(math.Atan2(b, a)), math.Sin(math.Atan2(b, a)), 0), v3(-math.Sin(math.Atan2(b, a)), math.Cos(math.Atan2(b, a)), 0), v3(0, 0, 1)}
			m.BevelBox(tf, 0.06, 0.045, 0.035, 0.012, olive, olive)
			m.SetMat(MatMetal)
			for _, y := range []float64{-0.015, 0.015} {
				m.Tube(tf.P(0.05, y, 0.005), tf.P(0.17, y, 0.005), 0.009, 6, exuHDGun)
			}
			m.SetMat(MatPaint)
		}
	}
	th := 0.5 + 0.15*float64(age)
	tw := bw * 0.42
	m.ExtrudeZ(roof, secOctC(tw, tw, tw*0.2), 0.03, 0.03+th, 0.02, wall, wall.Scale(1.04))
	for _, d := range []float64{-0.08, 0.08} {
		x := roof.P(tw/2+0.001, d, 0.03+th*0.55)
		m.Glow(win, x.Add(v3(0, -0.03, -0.07)), x.Add(v3(0, 0.03, -0.07)), x.Add(v3(0, 0.03, 0.07)), x.Add(v3(0, 0, 0.1)), x.Add(v3(0, -0.03, 0.07)))
	}
	top := roof.At(0, 0, 0.03+th)
	m.ExtrudeZ(top, secOctC(tw*1.1, tw*1.1, tw*0.22), 0, 0.04, 0.012, dk, olive)
	m.SetMat(MatMetal)
	mb := top.P(-tw*0.2, -tw*0.2, 0.04)
	mh := 0.45 + 0.1*float64(age)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Tube(mb.Add(v3(q[0]*0.05, q[1]*0.05, 0)), mb.Add(v3(q[0]*0.015, q[1]*0.015, mh)), 0.008, 4, exuHDGun)
	}
	for i := 1; i < 5; i++ {
		z := mh * float64(i) / 5
		k := 0.05 - 0.035*float64(i)/5
		m.Tube(mb.Add(v3(-k, -k, z)), mb.Add(v3(k, k, z)), 0.005, 4, exuHDGun)
		m.Tube(mb.Add(v3(k, -k, z)), mb.Add(v3(-k, k, z)), 0.005, 4, exuHDGun)
	}
	m.Tube(mb.Add(v3(0, 0, mh)), mb.Add(v3(0, 0, mh+0.25)), 0.005, 4, exuHDGun)
	m.GlowDot(hexc(0xff3020), mb.Add(v3(0, 0, mh+0.26)), 0.018)
	dp := top.P(tw*0.25, tw*0.2, 0.1)
	m.Tube(top.P(tw*0.25, tw*0.2, 0.04), dp, 0.012, 6, exuHDGun)
	m.LatheAxis(dp, v3(0.5, 0.5, 0.7).Norm(), 0.06, [][2]float64{{0, 0.01}, {0.4, 0.07}, {1, 0.12}}, 14, hexc(0xb8b8b0), true)
	for _, d := range []float64{-1, 1} {
		sp := roof.P(half*0.55*d, half*0.95, 0.06)
		m.LatheAxis(sp, v3(0.3, 1, -0.3).Norm(), 0.07, [][2]float64{{0, 0.035}, {1, 0.045}}, 10, exuHDGun, true)
		m.GlowDot(hexc(0xfff4d0), sp.Add(v3(0.3, 1, -0.3).Norm().Mul(0.072)), 0.03)
	}
	m.SetMat(MatCloth)
	for _, x := range []float64{-half * 0.45, half * 0.45} {
		y := cy + half + 0.012
		m.Face(pc, v3(cx+x-0.1, y, H-0.02), v3(cx+x+0.1, y, H-0.02), v3(cx+x+0.1, y, H-0.4), v3(cx+x, y, H-0.47), v3(cx+x-0.1, y, H-0.4))
		m.Face(gold, v3(cx+x-0.1, y+0.002, H-0.02), v3(cx+x+0.1, y+0.002, H-0.02), v3(cx+x+0.1, y+0.002, H-0.05), v3(cx+x-0.1, y+0.002, H-0.05))
	}
	m.SetMat(MatMetal)
	fp := top.P(tw*0.3, -tw*0.3, 0.04)
	m.Tube(fp, fp.Add(v3(0, 0, 0.4)), 0.008, 5, exuHDGun)
	m.SetMat(MatCloth)
	m.Face(pc, fp.Add(v3(0, 0, 0.39)), fp.Add(v3(0.16, -0.16, 0.37)), fp.Add(v3(0.16, -0.16, 0.27)), fp.Add(v3(0, 0, 0.27)))
	m.SetMat(MatPaint)
	m.SetMat(MatMetal)
	for i, q := range [][2]float64{{0.35, 0.45}, {0.45, 0.4}, {0.4, 0.55}} {
		p := v3(cx-s*0.43+q[0]*0.4, cy+s*0.43-q[1]*0.4+0.3, 0.12)
		m.LatheAxis(p, v3(0, 0, 1), 0.13, [][2]float64{{0, 0.045}, {0.1, 0.048}, {0.9, 0.048}, {1, 0.045}}, 10, []RGB{hexc(0x6a3a2a), olive, hexc(0x6a3a2a)}[i], true)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(cx+s*0.4, cy-s*0.32, 0.17), 0.1, 0.07, 0.05, 0.012, olive.Scale(0.9), olive)
	m.BevelBox(W.At(cx+s*0.4, cy-s*0.32, 0.26), 0.08, 0.06, 0.04, 0.01, olive.Scale(0.85), olive.Scale(0.95))
}

func exuISkullX2(m *Mesh, p, n V3, r float64) {
	n = n.Norm()
	m.Sphere(p.X, p.Y, p.Z, r, 10, exuIBone)
	side := v3(0, 0, 1).Cross(n).Norm()
	for _, d := range []float64{-1, 1} {
		e := p.Add(n.Mul(r * 0.8)).Add(side.Mul(d * r * 0.38)).Add(v3(0, 0, r*0.1))
		m.Face(hexc(0x101010), e.Add(side.Mul(-r*0.18)), e.Add(side.Mul(r*0.18)), e.Add(v3(0, 0, -r*0.3)))
	}
}

type exuIBS struct {
	K                                     int
	Stone, Panel, Roof, Trim, Glass, Dark RGB
	Orn                                   RGB
	SM                                    Mat
}

func exuIStyle(k int, c *SFBCtx) exuIBS {
	switch k {
	case 1:
		return exuIBS{K: 1, Stone: hexc(0x8a8878), Panel: c.Main, Roof: c.Main.Scale(0.85), Trim: hexc(0xd0a020), Glass: hexc(0xffd070), Dark: c.Dark, Orn: exuIGold, SM: MatPlaster}
	case 2:
		return exuIBS{K: 2, Stone: hexc(0xddd6c8), Panel: c.Main, Roof: hexc(0x2a2a32), Trim: c.Metal, Glass: hexc(0xff9a50), Dark: c.Dark, Orn: exuIGold, SM: MatMarble}
	case 3:
		return exuIBS{K: 3, Stone: hexc(0x6e7278), Panel: c.Main, Roof: hexc(0x3a4048), Trim: c.Sec, Glass: hexc(0x70b8ff), Dark: c.Dark, Orn: hexc(0xd8dce0), SM: MatCut}
	}
	return exuIBS{K: 0, Stone: hexc(0x7a7670), Panel: c.Main, Roof: c.Main.Scale(0.8), Trim: c.Sec, Glass: hexc(0xffb050), Dark: c.Dark, Orn: exuIGold, SM: MatCut}
}

func exuIGlowLast(m *Mesh) {
	m.cur.F[len(m.cur.F)-1].Glow = true
}

func exuICrestY(m *Mesh, p V3, s float64, col RGB) {
	y := p.Y + 0.006
	for _, d := range []float64{-1, 1} {
		m.Face(col, v3(p.X+d*s*0.12, y, p.Z+s*0.1), v3(p.X+d*s, y, p.Z+s*0.42), v3(p.X+d*s*0.95, y, p.Z+s*0.1), v3(p.X+d*s*0.15, y, p.Z-s*0.22))
		m.Face(col, v3(p.X+d*s*0.05, y, p.Z+s*0.15), v3(p.X+d*s*0.22, y, p.Z+s*0.5), v3(p.X+d*s*0.32, y, p.Z+s*0.38), v3(p.X+d*s*0.12, y, p.Z+s*0.12))
	}
	m.Face(col, v3(p.X-s*0.1, y, p.Z+s*0.15), v3(p.X+s*0.1, y, p.Z+s*0.15), v3(p.X+s*0.06, y, p.Z-s*0.45), v3(p.X-s*0.06, y, p.Z-s*0.45))
}

func exuISkullX(m *Mesh, p V3, r float64) {
	m.Sphere(p.X, p.Y, p.Z, r, 8, exuIBone)
	for _, d := range []float64{-1, 1} {
		m.Face(hexc(0x101010), v3(p.X+r*0.98, p.Y+d*r*0.5, p.Z), v3(p.X+r*0.98, p.Y+d*r*0.1, p.Z), v3(p.X+r*0.98, p.Y+d*r*0.25, p.Z+r*0.35))
	}
}

func exuIWinY(m *Mesh, y, x, z0, z1, w float64, col RGB) {
	m.WinY(y, x, z0, z1, w, col, true)
	exuIGlowLast(m)
}

func exuIWinX(m *Mesh, x, y, z0, z1, w float64, col RGB) {
	m.WinX(x, y, z0, z1, w, col, true)
	exuIGlowLast(m)
}

func exuIRoseX(m *Mesh, x, y, z, r float64, col, frame RGB) {
	var pts []V3
	for i := 0; i < 10; i++ {
		a := float64(i) * math.Pi / 5
		pts = append(pts, v3(x+0.012, y+math.Cos(a)*r, z+math.Sin(a)*r))
	}
	m.Glow(col, pts...)
	m.Face(frame, v3(x+0.016, y-r, z-0.012), v3(x+0.016, y+r, z-0.012), v3(x+0.016, y+r, z+0.012), v3(x+0.016, y-r, z+0.012))
	m.Face(frame, v3(x+0.016, y-0.012, z-r), v3(x+0.016, y+0.012, z-r), v3(x+0.016, y+0.012, z+r), v3(x+0.016, y-0.012, z+r))
}

func exuIButtY(m *Mesh, x0, x1, y0, y1, h float64, n int, col RGB) {
	for i := 0; i < n; i++ {
		x := x0 + (x1-x0)*(float64(i)+0.5)/float64(n)
		for _, q := range [][2]float64{{y1, 1}, {y0, -1}} {
			y, d := q[0], q[1]
			pts := [][2]float64{{y, 0}, {y + d*0.22, 0}, {y + d*0.22, h * 0.3}, {y, h * 0.95}}
			if d < 0 {
				pts = [][2]float64{{y + d*0.22, 0}, {y, 0}, {y, h * 0.95}, {y + d*0.22, h * 0.3}}
			}
			exuIExtX(m, pts, x-0.05, x+0.05, col, col.Scale(1.05))
		}
	}
}

func exuISpire(m *Mesh, st exuIBS, x, y, z, r, h, sh float64, orn int) float64 {
	m.SetMat(st.SM)
	m.Box(x-r, y-r, z, x+r, y+r, z+h, st.Stone, st.Stone.Scale(1.05))
	m.SetMat(MatMetal)
	exuIWinY(m, y+r, x, z+h*0.55, z+h*0.85, r*0.7, st.Glass)
	exuIWinX(m, x+r, y, z+h*0.55, z+h*0.85, r*0.7, st.Glass)
	m.Pyramid(x-r*1.1, y-r*1.1, x+r*1.1, y+r*1.1, z+h, sh, st.Roof)
	top := z + h + sh
	switch orn {
	case 1:
		m.Rod(v3(x, y, top), v3(x, y, top+0.25), 0.02, 0.02, 4, st.Orn)
		m.Face(st.Orn, v3(x, y, top+0.45), v3(x+0.06, y, top+0.3), v3(x, y, top+0.2), v3(x-0.06, y, top+0.3))
		top += 0.45
	case 2:
		m.Box(x-0.02, y-0.02, top, x+0.02, y+0.02, top+0.35, hexc(0xc01818), hexc(0xc01818))
		m.Box(x-0.08, y-0.02, top+0.3, x+0.08, y+0.02, top+0.35, hexc(0xc01818), hexc(0xc01818))
		m.Sphere(x, y, top+0.18, 0.05, 6, exuIBone)
		top += 0.35
	case 3:
		m.Rod(v3(x, y, top), v3(x, y, top+0.5), 0.015, 0.01, 4, exuISteel)
		m.GlowDot(hexc(0xff3020), v3(x, y, top+0.5), 0.03)
		top += 0.5
	default:
		m.Rod(v3(x, y, top), v3(x, y, top+0.2), 0.02, 0.02, 4, st.Orn)
		m.Rod(v3(x, y-0.12, top+0.16), v3(x, y+0.12, top+0.16), 0.02, 0.02, 4, st.Orn)
		top += 0.2
	}
	return top
}

func exuIHall(m *Mesh, st exuIBS, x0, y0, x1, y1, h, rh float64, nWin int) float64 {
	m.Begin(1)
	m.SetMat(st.SM)
	m.Box(x0, y0, 0, x1, y1, h, st.Stone, st.Stone.Scale(1.05))
	m.SetMat(MatMetal)
	m.Box(x0-0.01, y0-0.01, h*0.06, x1+0.01, y1+0.01, h*0.16, st.Panel, st.Panel)
	m.Box(x0-0.01, y0-0.01, h-0.06, x1+0.01, y1+0.01, h, st.Trim, st.Trim)
	exuIButtY(m, x0, x1, y0, y1, h, nWin+1, st.Stone.Scale(0.9))
	for i := 0; i < nWin; i++ {
		x := x0 + (x1-x0)*(float64(i)+1)/float64(nWin+1)
		exuIWinY(m, y1, x+(x1-x0)/float64(nWin+1)*0.5-0.0, h*0.35, h*0.82, math.Min(0.22, (x1-x0)/float64(nWin+1)*0.45), st.Glass)
	}
	m.Begin(2)
	top := h
	switch st.K {
	case 1:
		m.Box(x0+0.05, y0+0.05, h, x1-0.05, y1-0.05, h+0.05, st.Roof, st.Roof)
		m.Crenel(x0, y0, x1, y1, h, 0.08, st.Stone.Scale(0.95))
		top = h + 0.08
	default:
		m.GableX(x0, y0, x1, y1, h, rh, 0.05, st.Roof, st.Stone.Scale(0.95))
		top = h + rh
	}
	return top
}

func exuIFins(m *Mesh, cx, cy, r, h float64, col RGB) {
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		dx, dy := math.Cos(a), math.Sin(a)
		p0 := v3(cx+dx*r*0.7, cy+dy*r*0.7, 0)
		p1 := v3(cx+dx*r*1.15, cy+dy*r*1.15, 0)
		p2 := v3(cx+dx*r*0.7, cy+dy*r*0.7, h)
		nrm := v3(-dy, dx, 0).Mul(0.04)
		m.Face(col, p0.Add(nrm), p1.Add(nrm), p2.Add(nrm))
		m.Face(col, p0.Sub(nrm), p1.Sub(nrm), p2.Sub(nrm))
		m.Face(col.Scale(0.9), p1.Add(nrm), p2.Add(nrm), p2.Sub(nrm), p1.Sub(nrm))
	}
}

func exuISandbags(m *Mesh, x0, y0, x1, y1 float64, rows int) {
	l := math.Hypot(x1-x0, y1-y0)
	n := int(l/0.22) + 1
	d := v3((x1-x0)/l, (y1-y0)/l, 0)
	for r := 0; r < rows; r++ {
		for i := 0; i < n; i++ {
			t := (float64(i) + 0.5*float64(r%2)) / float64(n)
			if t > 1 {
				continue
			}
			p := v3(x0+(x1-x0)*t, y0+(y1-y0)*t, 0.05+float64(r)*0.08)
			m.Ellipsoid(p.Sub(d.Mul(0.1)), p.Add(d.Mul(0.1)), 0.05, 6, hexc(0x9a8a62).Scale(0.95+0.05*float64((i+r)%3)))
		}
	}
}

func exuIFloor(m *Mesh, s float64, col RGB) {
	m.Begin(0)
	m.SetMat(MatFlat)
	m.Box(0.06, 0.06, 0, s-0.06, s-0.06, 0.05, col, col.Scale(1.15))
	m.SetMat(MatMetal)
}

func exuIBld(m *Mesh, k BKind, c *SFBCtx, st exuIBS) bool {
	s := c.S
	age := float64(c.Age)
	ag := 1 + 0.12*age
	cx, cy := s/2, s/2
	pc := c.PC
	orn := []int{0, 3, 1, 2}[st.K]
	switch k {
	case BWall, BGate, BPalisade, BPalGate:
		return false
	case BFarm:
		m.SetMat(MatGround)
		m.Box(0.05, 0.05, 0, s-0.05, s-0.05, 0.03, hexc(0x5a4a30), hexc(0x6a5838))
		m.SetMat(MatFlat)
		crop := []RGB{hexc(0xb89a40), hexc(0x7a9a40), hexc(0x9aa040), hexc(0x8a9048)}[st.K]
		for i := 0; i < 5; i++ {
			y := 0.3 + float64(i)*0.52
			m.Box(0.25, y, 0.03, s-0.25, y+0.26, 0.14, crop.Scale(0.85), crop)
		}
		m.SetMat(MatMetal)
		m.Rod(v3(0.2, 0.2, 0), v3(0.2, 0.2, 0.9), 0.025, 0.02, 5, exuISteel)
		m.Rod(v3(0.2, 0.05, 0.75), v3(0.2, 0.35, 0.75), 0.015, 0.015, 4, exuISteel)
		m.Sphere(0.2, 0.2, 0.95, 0.06, 8, exuIBone)
		sfFlag(m, 0.2, 0.2, 0.9, pc)
		return true
	case BHouse:
		exuIFloor(m, s, st.Dark)
		m.Begin(1)
		m.SetMat(MatFerro)
		m.Lathe(cx, cy, 0.05, 0.25, [][2]float64{{0, 0.86}, {1, 0.78}}, 8, st.Stone.Scale(0.9), true)
		m.SetMat(MatMetal)
		if st.K == 1 {
			for i := 0; i < 8; i++ {
				a := float64(i) * math.Pi / 4
				m.Face(ternRGB(i%2 == 0, hexc(0xd8b020), hexc(0x1a1a1a)), v3(cx+math.Cos(a)*0.84, cy+math.Sin(a)*0.84, 0.1), v3(cx+math.Cos(a+0.785)*0.84, cy+math.Sin(a+0.785)*0.84, 0.1), v3(cx+math.Cos(a+0.785)*0.84, cy+math.Sin(a+0.785)*0.84, 0.16), v3(cx+math.Cos(a)*0.84, cy+math.Sin(a)*0.84, 0.16))
			}
		}
		m.Begin(2)
		r := 0.36
		hh := 0.7 * ag
		m.Lathe(cx, cy, 0.3, hh, [][2]float64{{0, r * 1.1}, {0.15, r}, {0.85, r}, {1, r * 1.12}}, 10, st.Panel, true)
		gl := ternRGB(st.K == 3, hexc(0x70b8ff), hexc(0x90e0ff))
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			px, py := cx+math.Cos(a)*(r+0.1), cy+math.Sin(a)*(r+0.1)
			m.Cylinder(px, py, 0.3, hh, 0.06, 8, gl)
			exuIGlowLast(m)
			for _, z := range []float64{0.3, 0.3 + hh*0.5, 0.3 + hh - 0.05} {
				m.Cylinder(px, py, z, 0.05, 0.08, 8, exuISteel)
			}
		}
		m.Cylinder(cx, cy, 0.3+hh*0.45, 0.07, r*1.04, 10, gl)
		exuIGlowLast(m)
		m.SetMat(MatGrate)
		for _, d := range []float64{-1, 1} {
			m.Box(cx-0.18, cy+d*0.62-0.08, 0.3, cx+0.18, cy+d*0.62+0.08, 0.5, exuISteel.Scale(0.7), exuISteel.Scale(0.8))
		}
		m.Box(cx+0.55, cy-0.18, 0.3, cx+0.7, cy+0.18, 0.48, exuISteel.Scale(0.7), exuISteel.Scale(0.8))
		m.SetMat(MatMetal)
		zt := 0.3 + hh
		switch st.K {
		case 2:
			exuISpire(m, st, cx, cy, zt, 0.1, 0.15, 0.35, 1)
		case 1:
			m.Cylinder(cx, cy, zt, 0.06, r*0.8, 10, st.Stone.Scale(0.85))
			m.Box(cx-0.08, cy-0.3, zt+0.06, cx+0.08, cy+0.3, zt+0.14, exuISteel.Scale(0.7), exuISteel)
		default:
			m.Dome(cx, cy, zt, r*0.95, 0.24, 10, st.Panel.Scale(0.9))
			m.Rod(v3(cx, cy, zt+0.2), v3(cx, cy, zt+0.6), 0.03, 0.006, 4, exuISteel)
			for i := 0; i < 4; i++ {
				a := float64(i) * math.Pi / 2
				m.Rod(v3(cx+math.Cos(a)*r*0.7, cy+math.Sin(a)*r*0.7, zt+0.05), v3(cx+math.Cos(a)*r*1.2, cy+math.Sin(a)*r*1.2, zt+0.3), 0.025, 0.004, 4, exuISteel)
			}
		}
		exuIStack(m, 0.4, s-0.4, 0.3, 0.8*ag, 0.07, exuIGun)
		exuISkullX(m, v3(cx+r+0.03, cy, 0.3+hh*0.75), 0.06)
		return true
	case BMining, BLumber, BMill:
		exuIFloor(m, s, st.Dark)
		m.Begin(1)
		if st.K == 1 {
			exuISandbags(m, 0.2, 0.22, s-0.2, 0.22, 2)
			exuISandbags(m, s-0.22, 0.2, s-0.22, s-0.2, 2)
		}
		stn := st.Stone
		m.SetMat(st.SM)
		m.Lathe(cx, cy, 0.05, 0.28, [][2]float64{{0, 0.74}, {1, 0.64}}, 8, stn.Scale(0.88), true)
		mast := 1.55 + 0.15*float64(c.Age)
		if k != BMining {
			mast = 1.15 + 0.1*float64(c.Age)
		}
		z1 := 0.33 + (mast-0.33)*0.5
		m.Box(cx-0.4, cy-0.4, 0.33, cx+0.4, cy+0.4, z1, stn, stn.Scale(1.05))
		m.Box(cx-0.29, cy-0.29, z1, cx+0.29, cy+0.29, mast, stn.Scale(0.97), stn.Scale(1.05))
		m.SetMat(MatMetal)
		m.Box(cx-0.42, cy-0.42, z1-0.06, cx+0.42, cy+0.42, z1, st.Panel, st.Panel)
		m.Box(cx-0.31, cy-0.31, mast-0.06, cx+0.31, cy+0.31, mast, st.Trim, st.Trim)
		m.Crenel(cx-0.31, cy-0.31, cx+0.31, cy+0.31, mast, 0.06, stn)
		for _, f := range []float64{0.45, 0.78} {
			z := 0.33 + (mast-0.33)*f
			m.Glow(st.Glass, v3(cx+0.41, cy-0.025, z), v3(cx+0.41, cy+0.025, z), v3(cx+0.41, cy+0.025, z+0.14), v3(cx+0.41, cy-0.025, z+0.14))
			m.Glow(st.Glass, v3(cx-0.025, cy+0.41, z), v3(cx+0.025, cy+0.41, z), v3(cx+0.025, cy+0.41, z+0.14), v3(cx-0.025, cy+0.41, z+0.14))
		}
		exuICrestX(m, v3(cx+0.405, cy, 0.33+(z1-0.33)*0.45), 0.24, st.Orn)
		m.Face(st.Dark, v3(cx-0.12, cy+0.402, 0.33), v3(cx+0.12, cy+0.402, 0.33), v3(cx+0.12, cy+0.402, 0.55), v3(cx-0.12, cy+0.402, 0.55))
		m.Begin(2)
		spk := ternRGB(st.K == 2, exuIGold, exuISteel)
		for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
			a := v3(cx+q[0]*0.29, cy+q[1]*0.29, mast-0.05)
			m.Rod(a, a.Add(v3(q[0]*0.2, q[1]*0.2, 0.34)), 0.035, 0.004, 4, spk)
			b := v3(cx+q[0]*0.4, cy+q[1]*0.4, z1-0.04)
			m.Rod(b, b.Add(v3(q[0]*0.22, q[1]*0.22, 0.2)), 0.035, 0.004, 4, spk)
		}
		m.Rod(v3(cx-0.15, cy-0.15, mast), v3(cx-0.15, cy-0.15, mast+0.75), 0.022, 0.01, 4, exuISteel)
		m.Rod(v3(cx-0.15, cy-0.27, mast+0.5), v3(cx-0.15, cy-0.03, mast+0.5), 0.01, 0.01, 4, exuISteel)
		m.GlowDot(hexc(0xff3020), v3(cx-0.15, cy-0.15, mast+0.75), 0.035)
		if c.Age >= 1 || k == BMining {
			tz := mast + 0.02
			m.Cylinder(cx+0.06, cy+0.06, tz, 0.06, 0.12, 8, exuIGun)
			m.OBox(v3(cx+0.08, cy+0.06, tz+0.12), v3(1, 0, 0), 0.11, 0.09, 0.06, st.Panel, st.Panel.Scale(1.1))
			for _, d := range []float64{-0.035, 0.035} {
				m.Rod(v3(cx+0.18, cy+0.06+d, tz+0.13), v3(cx+0.42, cy+0.06+d, tz+0.13), 0.018, 0.016, 5, exuIGun)
			}
		}
		switch k {
		case BLumber:
			for i := 0; i < 3; i++ {
				m.Box(0.2+float64(i)*0.15, s-0.38, 0.05, 0.33+float64(i)*0.15, s-0.22, 0.2, hexc(0x4a3424), hexc(0x5a4030))
			}
		case BMill:
			m.Box(0.2, s-0.42, 0.05, 0.5, s-0.22, 0.3, hexc(0xb09040), hexc(0xc8a850))
			exuISeal(m, v3(0.5, s-0.32, 0.25), 0.03)
		}
		exuIBannerY(m, v3(cx-0.22, cy+0.4, z1-0.08), 0.1, (z1-0.33)*0.55, pc, st.Orn)
		return true
	case BDefInf, BDefVeh, BDefAir:
		exuITur(m, k, c, st)
		return true
	case BTower:
		exuIFloor(m, s, st.Dark)
		m.Begin(1)
		top := exuISpire(m, st, cx, cy, 0.05, 0.3, 1.5*ag, 0.4, orn)
		m.Box(cx-0.36, cy-0.36, 1.1*ag, cx+0.36, cy+0.36, 1.18*ag, st.Panel, st.Panel)
		m.Crenel(cx-0.36, cy-0.36, cx+0.36, cy+0.36, 1.18*ag, 0.06, st.Stone)
		sfFlag(m, cx, cy, top, pc)
		return true
	case BDock:
		exuIFloor(m, s, st.Dark)
		m.Begin(1)
		m.Box(0.1, 0.1, 0.05, s-0.1, s-0.1, 0.2, st.Stone.Scale(0.8), st.Stone.Scale(0.9))
		exuIHall(m, st, 0.3, 0.3, 1.5, 1.4, 0.7*ag, 0.4, 2)
		m.Begin(3)
		m.Rod(v3(s-0.4, 0.4, 0.2), v3(s-0.4, 0.4, 1.8), 0.06, 0.05, 6, exuISteel)
		m.Rod(v3(s-0.4, 0.4, 1.7), v3(0.9, s-0.5, 1.6), 0.04, 0.04, 6, exuISteel)
		m.Rod(v3(1.1, s-0.6, 1.6), v3(1.1, s-0.6, 0.9), 0.01, 0.01, 4, exuIGun)
		exuICrestY(m, v3(0.9, 1.4, 0.55*ag), 0.2, st.Orn)
		return true
	case BNursery:
		exuIFloor(m, s, hexc(0x6a5a3a))
		m.Begin(1)
		for i := 0; i <= 6; i++ {
			t := 0.15 + float64(i)/6*(s-0.3)
			for _, p := range [][2]float64{{t, 0.15}, {0.15, t}, {s - 0.15, t}} {
				m.Rod(v3(p[0], p[1], 0.05), v3(p[0], p[1], 0.35), 0.02, 0.02, 4, exuISteel)
			}
		}
		m.Box(0.15, 0.13, 0.28, s-0.15, 0.17, 0.32, st.Trim, st.Trim)
		exuIHall(m, st, 0.9, 0.9, s-0.25, s-0.25, 0.55, 0.45, 2)
		return true
	case BMarket:
		exuIFloor(m, s, st.Dark)
		exuIHall(m, st, 0.3, 0.3, 2.0, 1.6, 0.8*ag, 0.45, 2)
		m.Begin(2)
		m.SetMat(MatFlat)
		m.Cylinder(s-1.0, s-1.0, 0.05, 0.06, 0.75, 12, st.Stone.Scale(0.7))
		m.Glow(st.Trim, v3(s-1.3, s-1.0, 0.115), v3(s-1.0, s-1.3, 0.115), v3(s-0.7, s-1.0, 0.115), v3(s-1.0, s-0.7, 0.115))
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			x := 0.4 + float64(i%2)*0.35
			y := s - 0.8 + float64(i/2)*0.35
			m.Box(x, y, 0.05, x+0.28, y+0.28, 0.3, hexc(0x7a6a48), hexc(0x8a7a58))
		}
		top := exuISpire(m, st, 2.2, 0.6, 0.05, 0.22, 1.4*ag, 0.35, 3)
		sfFlag(m, 2.2, 0.6, top, pc)
		return true
	case BAirbase:
		exuIFloor(m, s, st.Dark)
		m.Begin(1)
		m.SetMat(MatFlat)
		m.Box(0.15, 0.15, 0.05, s-0.15, s-0.15, 0.1, st.Stone.Scale(0.6), st.Stone.Scale(0.7))
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			m.Glow(st.Glass, v3(cx+0.3+math.Cos(a)*1.1, cy+0.3+math.Sin(a)*1.1, 0.105), v3(cx+0.3+math.Cos(a)*1.1+0.06, cy+0.3+math.Sin(a)*1.1, 0.105), v3(cx+0.3+math.Cos(a)*1.1+0.03, cy+0.3+math.Sin(a)*1.1+0.06, 0.105))
		}
		m.Face(st.Trim, v3(cx-0.2, cy+0.25, 0.104), v3(cx+0.8, cy+0.25, 0.104), v3(cx+0.8, cy+0.35, 0.104), v3(cx-0.2, cy+0.35, 0.104))
		m.Face(st.Trim, v3(cx+0.25, cy-0.2, 0.104), v3(cx+0.35, cy-0.2, 0.104), v3(cx+0.35, cy+0.8, 0.104), v3(cx+0.25, cy+0.8, 0.104))
		m.SetMat(MatMetal)
		if st.K == 3 {
			m.Begin(2)
			m.Box(0.2, 0.2, 0.1, 1.3, 1.3, 0.8, st.Stone, st.Stone.Scale(1.05))
			m.Dome(0.75, 0.75, 0.8, 0.5, 0.5, 10, hexc(0x50c070))
			exuIGlowLast(m)
			exuISpire(m, st, 0.75, 0.75, 1.25, 0.06, 0.2, 0.25, 3)
		} else {
			exuIHall(m, st, 0.2, 0.2, 1.5, 1.2, 0.75*ag, 0.4, 1)
			exuISpire(m, st, 0.35, 1.45, 0.05, 0.16, 1.6*ag, 0.3, 3)
		}
		sfFlag(m, 0.35, 1.45, 2.0*ag, pc)
		return true
	}
	exuIFloor(m, s, st.Dark)
	switch st.K {
	case 0:
		return exuIMarBld(m, k, c, st, ag)
	case 1:
		return exuIGuardBld(m, k, c, st, ag)
	case 2:
		return exuISisBld(m, k, c, st, ag)
	}
	return exuIKrsBld(m, k, c, st, ag)
}

func exuITur(m *Mesh, k BKind, c *SFBCtx, st exuIBS) {
	s := c.S
	cx, cy := s/2, s/2
	exuIFloor(m, s, st.Dark)
	m.Begin(1)
	b := s * 0.38
	switch st.K {
	case 1:
		m.Loft([]float64{cx - b, cx - b*0.85, cx + b*0.85, cx + b}, [][][2]float64{secShift(secOct(b*1.7, 0.35, 0.05, 0.08), cy), secShift(secOct(b*2, 0.45, 0.05, 0.12), cy), secShift(secOct(b*2, 0.45, 0.05, 0.12), cy), secShift(secOct(b*1.7, 0.35, 0.05, 0.08), cy)}, st.Stone, true)
		exuISandbags(m, cx-b, cy+b+0.08, cx+b, cy+b+0.08, 2)
		m.Face(hexc(0x101010), v3(cx+b+0.003, cy-b*0.5, 0.3), v3(cx+b+0.003, cy+b*0.5, 0.3), v3(cx+b+0.003, cy+b*0.5, 0.36), v3(cx+b+0.003, cy-b*0.5, 0.36))
	case 2:
		m.SetMat(st.SM)
		m.Box(cx-b, cy-b, 0.05, cx+b, cy+b, 0.45, st.Stone, st.Stone.Scale(1.05))
		m.SetMat(MatMetal)
		m.Box(cx-b-0.02, cy-b-0.02, 0.4, cx+b+0.02, cy+b+0.02, 0.48, st.Panel, st.Panel)
		for _, d := range []float64{-1, 1} {
			m.Rod(v3(cx+b, cy+d*b, 0.48), v3(cx+b, cy+d*b, 0.65), 0.02, 0.02, 5, exuIBone)
			m.GlowDot(exuIFlame, v3(cx+b, cy+d*b, 0.68), 0.025)
		}
	default:
		m.Frustum(cx, cy, 0.05, 0.42, b*1.1, b*0.8, 8, st.Stone)
		m.Cylinder(cx, cy, 0.42, 0.05, b*0.85, 8, st.Panel)
		if st.K == 0 {
			exuIFins(m, cx, cy, b*1.1, 0.5, st.Panel)
		}
	}
	m.Begin(2)
	tz := 0.48
	tc := st.Panel
	if st.K == 1 {
		tc = st.Stone.Scale(0.85)
	}
	switch k {
	case BDefInf:
		m.Cylinder(cx, cy, tz, 0.08, 0.16, 8, exuIGun)
		m.OBox(v3(cx, cy, tz+0.2), v3(1, 0, 0), 0.2, 0.16, 0.12, tc, tc.Scale(1.1))
		m.Face(st.Trim, v3(cx+0.205, cy-0.16, tz+0.1), v3(cx+0.205, cy+0.16, tz+0.1), v3(cx+0.205, cy+0.16, tz+0.14), v3(cx+0.205, cy-0.16, tz+0.14))
		for _, d := range []float64{-0.06, 0.06} {
			m.Rod(v3(cx+0.2, cy+d, tz+0.22), v3(cx+0.55, cy+d, tz+0.22), 0.025, 0.02, 6, exuIGun)
		}
		if st.K == 2 {
			m.Rod(v3(cx-0.15, cy, tz+0.28), v3(cx-0.15, cy, tz+0.45), 0.06, 0.06, 8, hexc(0xa04020))
		}
	case BDefVeh:
		m.Cylinder(cx, cy, tz, 0.1, 0.3, 10, exuIGun)
		m.Loft([]float64{cx - 0.4, cx - 0.3, cx + 0.25, cx + 0.38}, [][][2]float64{secShift(secOct(0.5, 0.3, tz+0.1, 0.06), cy), secShift(secOct(0.6, 0.38, tz+0.08, 0.08), cy), secShift(secOct(0.6, 0.38, tz+0.08, 0.08), cy), secShift(secOct(0.45, 0.25, tz+0.12, 0.05), cy)}, tc, true)
		n := 1
		if st.K == 0 || st.K == 3 {
			n = 2
		}
		for i := 0; i < n; i++ {
			y := cy + (float64(i)-float64(n-1)/2)*0.18
			r := ternF(st.K == 2, 0.08, 0.05)
			m.Rod(v3(cx+0.3, y, tz+0.28), v3(cx+ternF(st.K == 2, 0.75, 1.15), y, tz+0.28), r, r*0.85, 8, exuIGun)
			if st.K == 3 {
				for j := 0; j < 3; j++ {
					m.LatheAxis(v3(cx+0.45+float64(j)*0.18, y, tz+0.28), v3(1, 0, 0), 0.04, [][2]float64{{0, 0.07}, {1, 0.07}}, 8, st.Glass, true)
					exuIGlowLast(m)
				}
			} else {
				m.LatheAxis(v3(cx+0.4, y, tz+0.28), v3(1, 0, 0), 0.18, [][2]float64{{0, r * 1.5}, {1, r * 1.5}}, 8, exuIGun.Scale(1.4), true)
			}
		}
		exuICrestX(m, v3(cx+0.38, cy, tz+0.36), 0.14, st.Orn)
	case BDefAir:
		m.Cylinder(cx, cy, tz, 0.12, 0.3, 10, exuIGun)
		m.OBox(v3(cx, cy, tz+0.25), v3(1, 0, 0), 0.25, 0.3, 0.12, tc, tc.Scale(1.1))
		for _, y := range []float64{-0.22, -0.08, 0.08, 0.22} {
			m.Rod(v3(cx+0.05, cy+y, tz+0.3), v3(cx+0.5, cy+y, tz+0.95), 0.035, 0.03, 6, exuIGun)
		}
		m.Rod(v3(cx-0.22, cy, tz+0.35), v3(cx-0.22, cy, tz+0.75), 0.015, 0.015, 4, exuISteel)
		m.LatheAxis(v3(cx-0.22, cy, tz+0.75), v3(-0.4, 0.3, 0.7), 0.06, [][2]float64{{0, 0.02}, {1, 0.18}}, 10, exuISteel.Scale(1.2), true)
	}
	m.Glow(c.PC, v3(cx-b, cy-0.08, 0.22), v3(cx-b, cy+0.08, 0.22), v3(cx-b, cy+0.08, 0.3), v3(cx-b, cy-0.08, 0.3))
}

func exuIButt(m *Mesh, b, out V3, h, w, dep float64, col RGB) {
	t := v3(-out.Y, out.X, 0)
	prof := [][2]float64{{0, 0}, {dep, 0}, {dep, h * 0.32}, {dep * 0.35, h * 0.75}, {0, h * 0.95}}
	n := len(prof)
	A, B := make([]V3, n), make([]V3, n)
	for i, p := range prof {
		q := b.Add(out.Mul(p[0])).Add(v3(0, 0, p[1]))
		A[i], B[i] = q.Add(t.Mul(-w)), q.Add(t.Mul(w))
	}
	m.Face(col, A...)
	m.Face(col, B...)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Face(col.Scale(0.93), A[i], A[j], B[j], B[i])
	}
}

func exuIPinn(m *Mesh, x, y, z, r, h float64, col, roof RGB) {
	m.Box(x-r, y-r, z, x+r, y+r, z+h, col, col.Scale(1.05))
	m.Pyramid(x-r*1.25, y-r*1.25, x+r*1.25, y+r*1.25, z+h, h*1.1, roof)
}

func exuIBannerX(m *Mesh, p V3, w, h float64, pc, orn RGB) {
	x := p.X + 0.014
	m.Rod(v3(x+0.01, p.Y-w*1.25, p.Z), v3(x+0.01, p.Y+w*1.25, p.Z), 0.016, 0.016, 4, orn)
	m.SetMat(MatCloth)
	m.Face(pc, v3(x, p.Y-w, p.Z), v3(x, p.Y+w, p.Z), v3(x, p.Y+w, p.Z-h*0.8), v3(x, p.Y, p.Z-h), v3(x, p.Y-w, p.Z-h*0.8))
	m.SetMat(MatMetal)
	x += 0.004
	m.Face(orn, v3(x, p.Y-w*0.15, p.Z-h*0.08), v3(x, p.Y+w*0.15, p.Z-h*0.08), v3(x, p.Y+w*0.15, p.Z-h*0.88), v3(x, p.Y-w*0.15, p.Z-h*0.88))
	m.Face(orn, v3(x, p.Y, p.Z-h*0.22), v3(x, p.Y+w*0.6, p.Z-h*0.38), v3(x, p.Y, p.Z-h*0.54), v3(x, p.Y-w*0.6, p.Z-h*0.38))
}

func exuIBannerY(m *Mesh, p V3, w, h float64, pc, orn RGB) {
	y := p.Y + 0.014
	m.Rod(v3(p.X-w*1.25, y+0.01, p.Z), v3(p.X+w*1.25, y+0.01, p.Z), 0.016, 0.016, 4, orn)
	m.SetMat(MatCloth)
	m.Face(pc, v3(p.X-w, y, p.Z), v3(p.X+w, y, p.Z), v3(p.X+w, y, p.Z-h*0.8), v3(p.X, y, p.Z-h), v3(p.X-w, y, p.Z-h*0.8))
	m.SetMat(MatMetal)
	y += 0.004
	m.Face(orn, v3(p.X-w*0.15, y, p.Z-h*0.08), v3(p.X+w*0.15, y, p.Z-h*0.08), v3(p.X+w*0.15, y, p.Z-h*0.88), v3(p.X-w*0.15, y, p.Z-h*0.88))
	m.Face(orn, v3(p.X, y, p.Z-h*0.22), v3(p.X+w*0.6, y, p.Z-h*0.38), v3(p.X, y, p.Z-h*0.54), v3(p.X-w*0.6, y, p.Z-h*0.38))
}

func exuIGateX(m *Mesh, x, y, z0, w, h float64, frame RGB) {
	xf := x + 0.012
	m.SetMat(MatGrate)
	m.Face(hexc(0x34302c), v3(xf, y-w, z0), v3(xf, y+w, z0), v3(xf, y+w, z0+h), v3(xf, y+w*0.55, z0+h*1.25), v3(xf, y, z0+h*1.38), v3(xf, y-w*0.55, z0+h*1.25), v3(xf, y-w, z0+h))
	m.SetMat(MatMetal)
	fw := math.Max(0.035, w*0.16)
	for _, d := range []float64{-1, 1} {
		m.Box(x-0.02, y+d*(w+fw*0.5)-fw*0.5, z0, x+fw*1.2, y+d*(w+fw*0.5)+fw*0.5, z0+h, frame, frame.Scale(1.1))
		m.Rod(v3(x+fw*0.6, y+d*(w+fw*0.5), z0+h), v3(x+fw*0.6, y, z0+h*1.42+fw*0.5), fw*0.55, fw*0.55, 4, frame)
	}
	m.Face(frame.Scale(0.8), v3(xf+0.003, y-0.008, z0), v3(xf+0.003, y+0.008, z0), v3(xf+0.003, y+0.008, z0+h*1.36), v3(xf+0.003, y-0.008, z0+h*1.36))
}

func exuIGateY(m *Mesh, y, x, z0, w, h float64, frame RGB) {
	yf := y + 0.012
	m.SetMat(MatGrate)
	m.Face(hexc(0x34302c), v3(x-w, yf, z0), v3(x+w, yf, z0), v3(x+w, yf, z0+h), v3(x+w*0.55, yf, z0+h*1.25), v3(x, yf, z0+h*1.38), v3(x-w*0.55, yf, z0+h*1.25), v3(x-w, yf, z0+h))
	m.SetMat(MatMetal)
	fw := math.Max(0.035, w*0.16)
	for _, d := range []float64{-1, 1} {
		m.Box(x+d*(w+fw*0.5)-fw*0.5, y-0.02, z0, x+d*(w+fw*0.5)+fw*0.5, y+fw*1.2, z0+h, frame, frame.Scale(1.1))
		m.Rod(v3(x+d*(w+fw*0.5), y+fw*0.6, z0+h), v3(x, y+fw*0.6, z0+h*1.42+fw*0.5), fw*0.55, fw*0.55, 4, frame)
	}
}

func exuIStack(m *Mesh, x, y, z, h, r float64, col RGB) {
	m.Cylinder(x, y, z, h, r, 8, col)
	m.Cylinder(x, y, z+h*0.3, r*0.7, r*1.18, 8, col.Scale(0.8))
	m.Cylinder(x, y, z+h-r*0.7, r*0.7, r*1.2, 8, col.Scale(0.8))
	m.Cylinder(x, y, z+h, 0.01, r*0.8, 8, hexc(0x141010))
}

func exuISpikes(m *Mesh, a, b V3, n int, h, r float64, col RGB) {
	for i := 0; i < n; i++ {
		p := lerp3(a, b, (float64(i)+0.5)/float64(n))
		m.Cone(p.X, p.Y, p.Z, h, r, 4, col)
	}
}

func exuICogX(m *Mesh, p V3, r float64) {
	dk, lt := hexc(0x2a2624), hexc(0xdcd6c8)
	m.LatheAxis(p.Add(v3(-0.05, 0, 0)), v3(1, 0, 0), 0.06, [][2]float64{{0, r}, {1, r}}, 12, dk, true)
	for i := 0; i < 10; i++ {
		a := float64(i) * math.Pi / 5
		m.OBox(p.Add(v3(-0.02, math.Cos(a)*r*1.06, math.Sin(a)*r*1.06)), v3(1, 0, 0), 0.03, r*0.12, r*0.12, dk.Scale(1.3), dk.Scale(1.5))
	}
	x := p.X + 0.016
	var L, R []V3
	for i := 0; i <= 6; i++ {
		a := -math.Pi/2 + float64(i)*math.Pi/6
		L = append(L, v3(x, p.Y+math.Cos(a)*r*0.84, p.Z+math.Sin(a)*r*0.84))
		R = append(R, v3(x, p.Y-math.Cos(a)*r*0.84, p.Z+math.Sin(a)*r*0.84))
	}
	m.Face(lt, L...)
	m.Face(hexc(0x141210), R...)
	exuISkullX(m, v3(x-r*0.18, p.Y, p.Z), r*0.36)
}

func exuIDropPod(m *Mesh, x, y, z, r float64, col, pc RGB) {
	m.Lathe(x, y, z, r*2.6, [][2]float64{{0, r}, {0.38, r * 1.02}, {0.62, r * 0.75}, {1, r * 0.18}}, 8, col, true)
	m.Cylinder(x, y, z+r*0.62, r*0.26, r*1.05, 8, pc)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		dx, dy := math.Cos(a), math.Sin(a)
		nrm := v3(-dy, dx, 0).Mul(r * 0.06)
		p0, p1 := v3(x+dx*r*0.7, y+dy*r*0.7, z), v3(x+dx*r*1.45, y+dy*r*1.45, z)
		p2, p3 := v3(x+dx*r*1.3, y+dy*r*1.3, z+r*0.9), v3(x+dx*r*0.6, y+dy*r*0.6, z+r*2.2)
		m.Face(col.Scale(0.85), p0.Add(nrm), p1.Add(nrm), p2.Add(nrm), p3.Add(nrm))
		m.Face(col.Scale(0.85), p0.Sub(nrm), p1.Sub(nrm), p2.Sub(nrm), p3.Sub(nrm))
		m.Face(col.Scale(0.75), p1.Add(nrm), p2.Add(nrm), p2.Sub(nrm), p1.Sub(nrm))
	}
	m.GlowDot(hexc(0xff3020), v3(x, y, z+r*2.65), r*0.12)
}

func exuIMarKeep(m *Mesh, st exuIBS, c *SFBCtx, k BKind, ag float64) {
	s := c.S
	u := s / 4
	P := func(f float64) float64 {
		return f * u
	}
	pc := c.PC
	stone, dk := st.Stone, st.Stone.Scale(0.78)
	cy := s / 2
	m.Begin(1)
	m.SetMat(MatFerro)
	m.Box(P(0.12), P(0.12), 0.05, s-P(0.12), s-P(0.12), P(0.2), dk, dk.Scale(1.1))
	m.Box(P(0.32), P(0.32), P(0.2), s-P(0.25), s-P(0.32), P(0.32), stone.Scale(0.9), stone)
	x0, y0, x1, y1 := P(0.5), P(0.62), P(3.05), P(3.38)
	z0 := P(0.32)
	h := P(1.0) * ag
	m.Box(x0, y0, z0, x1, y1, z0+h, stone, stone.Scale(1.05))
	m.SetMat(MatMetal)
	m.Box(x0-0.012, y0-0.012, z0+h*0.06, x1+0.012, y1+0.012, z0+h*0.16, st.Panel, st.Panel)
	m.Box(x0-0.016, y0-0.016, z0+h-P(0.07), x1+0.016, y1+0.016, z0+h, st.Trim, st.Trim)
	for i := 0; i < 4; i++ {
		x := x0 + (x1-x0)*(float64(i)+0.5)/4
		exuIButt(m, v3(x, y1, z0), v3(0, 1, 0), h*0.92, P(0.065), P(0.3), dk)
		exuIButt(m, v3(x, y0, z0), v3(0, -1, 0), h*0.92, P(0.065), P(0.3), dk)
		if i < 3 {
			xw := x0 + (x1-x0)*(float64(i)+1)/4
			exuIWinY(m, y1, xw, z0+h*0.3, z0+h*0.82, P(0.2), st.Glass)
		}
	}
	for _, y := range []float64{y0 + P(0.35), y1 - P(0.35)} {
		exuIButt(m, v3(x1, y, z0), v3(1, 0, 0), h*0.92, P(0.065), P(0.28), dk)
	}
	m.Begin(2)
	m.Crenel(x0, y0, x1, y1, z0+h, P(0.09), stone)
	m.SetMat(MatPanel)
	m.Hip(x0+P(0.12), y0+P(0.12), x1-P(0.12), y1-P(0.12), z0+h, P(0.6)*ag, 0, 0.3, st.Panel)
	m.SetMat(MatMetal)
	top := z0 + h
	gx0, gx1 := x1-P(0.15), x1+P(0.42)
	gy0, gy1 := cy-P(0.58), cy+P(0.58)
	gh := h * 1.2
	m.SetMat(MatFerro)
	m.Box(gx0, gy0, z0, gx1, gy1, z0+gh, stone.Scale(1.03), stone.Scale(1.08))
	m.SetMat(MatPanel)
	m.GableX(gx0, gy0, gx1, gy1, z0+gh, P(0.55), P(0.03), st.Panel, stone.Scale(1.02))
	m.SetMat(MatMetal)
	m.Box(gx1-0.01, gy0-0.01, z0+gh-P(0.06), gx1+0.012, gy1+0.01, z0+gh, st.Trim, st.Trim)
	exuIGateX(m, gx1, cy, z0, P(0.27), h*0.44, st.Trim)
	exuICrestX(m, v3(gx1+0.01, cy, z0+gh*0.8), P(0.82), st.Orn)
	exuIRoseX(m, gx1, cy, z0+gh+P(0.2), P(0.13), st.Glass, st.Orn)
	for _, y := range []float64{gy0 + P(0.06), gy1 - P(0.06)} {
		exuIPinn(m, gx1-P(0.06), y, z0+gh, P(0.07), P(0.3), stone, st.Panel)
	}
	for i := 0; i < 3; i++ {
		f := float64(i)
		m.Box(gx1, cy-P(0.32), P(0.2)+f*P(0.04), gx1+P(0.3)-f*P(0.09), cy+P(0.32), P(0.24)+f*P(0.04), stone.Scale(0.9), stone)
	}
	for _, d := range []float64{-1, 1} {
		exuIBannerX(m, v3(x1, cy+d*P(0.95), z0+h*0.94), P(0.15), h*0.62, pc, st.Orn)
	}
	exuIBannerY(m, v3(gx0-P(0.05), gy1, z0+gh*0.95), P(0.12), gh*0.45, pc, st.Orn)
	m.Begin(3)
	for _, y := range []float64{y0 + P(0.38), y1 - P(0.38)} {
		tp := exuISpire(m, st, x0+P(0.38), y, z0, P(0.3), h+P(0.75)*ag, P(0.75), 3)
		m.Crenel(x0+P(0.08), y-P(0.3), x0+P(0.68), y+P(0.3), z0+h+P(0.75)*ag, P(0.07), stone)
		_ = tp
	}
	sp := exuISpire(m, st, cy-P(0.15), cy, top, P(0.33), P(0.95)*ag, P(1.0)*ag, 0)
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		exuIPinn(m, cy-P(0.15)+q[0]*P(0.33), cy+q[1]*P(0.33), top+P(0.95)*ag, P(0.06), P(0.22), stone, st.Panel)
	}
	exuICrestX(m, v3(cy-P(0.15)+P(0.335), cy, top+P(0.95)*ag-P(0.2)), P(0.3), st.Orn)
	for _, y := range []float64{cy - P(0.6), cy + P(0.6)} {
		exuIStack(m, x0-P(0.08), y, z0, h+P(0.35)*ag, P(0.09), exuIGun)
	}
	if c.Age >= 2 {
		exuISpikes(m, v3(gx1-P(0.02), gy0, z0+gh), v3(gx1-P(0.02), gy1, z0+gh), 5, P(0.16), P(0.025), exuISteel)
	}
	sfFlag(m, cy-P(0.15), cy, sp, pc)
	if k == BWonder && c.Age >= 1 {
		for _, y := range []float64{P(0.45), s - P(0.45)} {
			exuISpire(m, st, s-P(0.45), y, P(0.2), P(0.26), P(2.0), P(0.9), 0)
		}
	}
}

func exuIMarRelay(m *Mesh, st exuIBS, c *SFBCtx, ag float64) {
	s := c.S
	pc := c.PC
	stone, dk := st.Stone, st.Stone.Scale(0.78)
	m.Begin(1)
	m.SetMat(MatFerro)
	m.Box(0.15, 0.15, 0.05, s-0.15, s-0.15, 0.18, dk, dk.Scale(1.1))
	x0, y0, x1, y1 := 0.35, 0.4, 2.2, 3.6
	z0, h := 0.18, 0.85*ag
	m.Box(x0, y0, z0, x1, y1, z0+h, stone, stone.Scale(1.05))
	m.SetMat(MatMetal)
	m.Box(x0-0.012, y0-0.012, z0+h*0.06, x1+0.012, y1+0.012, z0+h*0.16, st.Panel, st.Panel)
	m.Box(x0-0.016, y0-0.016, z0+h-0.06, x1+0.016, y1+0.016, z0+h, st.Trim, st.Trim)
	for i := 0; i < 4; i++ {
		y := y0 + (y1-y0)*(float64(i)+0.5)/4
		exuIButt(m, v3(x1, y, z0), v3(1, 0, 0), h*0.9, 0.06, 0.26, dk)
		if i < 3 {
			exuIWinX(m, x1, y0+(y1-y0)*(float64(i)+1)/4, z0+h*0.3, z0+h*0.8, 0.2, st.Glass)
		}
	}
	exuIButt(m, v3(1.27, y1, z0), v3(0, 1, 0), h*0.9, 0.06, 0.26, dk)
	exuIWinY(m, y1, 0.8, z0+h*0.3, z0+h*0.8, 0.2, st.Glass)
	exuIGateY(m, y1, 1.75, z0, 0.18, h*0.42, st.Trim)
	m.Begin(2)
	m.Crenel(x0, y0, x1, y1, z0+h, 0.09, stone)
	m.SetMat(MatPanel)
	m.Hip(x0+0.1, y0+0.1, x1-0.1, y1-0.1, z0+h, 0.45, 0, 0.5, st.Panel)
	m.SetMat(MatMetal)
	exuICrestX(m, v3(x1+0.01, 2.0, z0+h*0.62), 0.42, st.Orn)
	exuIBannerY(m, v3(0.8, y1, z0+h*0.95), 0.13, h*0.5, pc, st.Orn)
	m.Begin(3)
	tx, ty := 1.2, 2.0
	tz := z0 + h
	H := 2.4 * ag
	m.SetMat(MatFerro)
	m.Lathe(tx, ty, tz-0.1, H, [][2]float64{{0, 0.44}, {0.12, 0.38}, {1, 0.11}}, 8, stone, true)
	m.SetMat(MatMetal)
	for i, f := range []float64{0.28, 0.55, 0.82} {
		r := 0.44 - (0.33)*f + 0.12
		m.Cylinder(tx, ty, tz+H*f, 0.05, r, 8, ternRGB(i == 1, st.Trim, st.Panel))
		exuIWinX(m, tx+r*0.62, ty, tz+H*(f-0.13), tz+H*(f-0.04), 0.07, st.Glass)
	}
	m.LatheAxis(v3(tx+0.2, ty+0.18, tz+H*0.6), v3(0.55, 0.45, 0.6).Norm(), 0.16, [][2]float64{{0, 0.04}, {1, 0.4}}, 10, exuISteel.Scale(1.25), true)
	m.LatheAxis(v3(tx-0.18, ty-0.2, tz+H*0.35), v3(-0.3, -0.6, 0.7).Norm(), 0.14, [][2]float64{{0, 0.03}, {1, 0.32}}, 10, exuISteel.Scale(1.2), true)
	tt := tz + H
	m.Rod(v3(tx, ty, tt), v3(tx, ty, tt+0.7), 0.025, 0.012, 4, exuISteel)
	for _, z := range []float64{0.2, 0.42} {
		m.Rod(v3(tx, ty-0.18+z*0.2, tt+z), v3(tx, ty+0.18-z*0.2, tt+z), 0.012, 0.012, 4, exuISteel)
	}
	m.GlowDot(hexc(0xff3020), v3(tx, ty, tt+0.7), 0.05)
	m.Cylinder(tx, ty, tz+H*0.7, 0.05, 0.14, 8, hexc(0xff3020))
	exuIGlowLast(m)
	px, py := 3.05, 2.0
	m.Begin(1)
	m.SetMat(MatFlat)
	m.Cylinder(px, py, 0.18, 0.04, 0.78, 12, dk.Scale(0.8))
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		col := ternRGB(i%2 == 0, hexc(0xd8b020), hexc(0x1a1a1a))
		m.Face(col, v3(px+math.Cos(a)*0.62, py+math.Sin(a)*0.62, 0.225), v3(px+math.Cos(a+0.785)*0.62, py+math.Sin(a+0.785)*0.62, 0.225), v3(px+math.Cos(a+0.785)*0.74, py+math.Sin(a+0.785)*0.74, 0.225), v3(px+math.Cos(a)*0.74, py+math.Sin(a)*0.74, 0.225))
	}
	m.SetMat(MatMetal)
	m.Begin(3)
	exuIDropPod(m, px, py, 0.22, 0.34, st.Panel, pc)
	sfFlag(m, tx, ty, tt+0.5, pc)
}

func exuIMarBld(m *Mesh, k BKind, c *SFBCtx, st exuIBS, ag float64) bool {
	s := c.S
	cx, cy := s/2, s/2
	pc := c.PC
	stone, dk := st.Stone, st.Stone.Scale(0.78)
	switch k {
	case BTownCenter, BWonder:
		exuIMarKeep(m, st, c, k, ag)
		return true
	case BCastle:
		exuIMarRelay(m, st, c, ag)
		return true
	case BBarracks, BMonastery:
		h := 0.85 * ag
		top := exuIHall(m, st, 0.3, 0.68, 2.25, 2.32, h, 0.75, 3)
		_ = top
		m.Begin(3)
		tx := 2.5
		sp := exuISpire(m, st, tx, cy, 0.05, 0.3, h*1.55, 0.95, 0)
		m.Box(tx-0.33, cy-0.33, h*1.55-0.08, tx+0.33, cy+0.33, h*1.55, st.Trim, st.Trim)
		for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
			exuIPinn(m, tx+q[0]*0.3, cy+q[1]*0.3, h*1.55, 0.05, 0.18, stone, st.Panel)
		}
		exuIGateX(m, tx+0.3, cy, 0.05, 0.15, h*0.42, st.Trim)
		exuICrestX(m, v3(tx+0.31, cy, h*0.95), 0.3, st.Orn)
		exuIButt(m, v3(tx+0.3, cy-0.3, 0.05), v3(1, 0, 0), h*0.8, 0.05, 0.16, dk)
		exuIButt(m, v3(tx+0.3, cy+0.3, 0.05), v3(1, 0, 0), h*0.8, 0.05, 0.16, dk)
		exuIBannerY(m, v3(tx, cy+0.3, h*1.4), 0.11, h*0.55, pc, st.Orn)
		exuIBannerX(m, v3(2.25, 0.95, h*0.92), 0.12, h*0.55, pc, st.Orn)
		if k == BMonastery {
			m.Box(2.45, 0.25, 0.05, 2.85, 0.6, 0.18, stone, stone.Scale(1.05))
			m.Box(2.5, 0.3, 0.18, 2.8, 0.55, 0.36, st.Orn.Scale(0.8), st.Orn)
			m.GlowDot(hexc(0x80d0ff), v3(2.65, 0.43, 0.42), 0.05)
		}
		sfFlag(m, tx, cy, sp, pc)
		return true
	case BStable, BSiege, BSpecA:
		x0, y0, x1, y1 := 0.3, 0.42, s-0.35, s-0.42
		h := 0.95 * ag
		if k != BStable {
			h = 1.15 * ag
		}
		rh := (y1 - y0) * 0.42
		m.Begin(1)
		m.SetMat(MatFerro)
		m.Box(x0, y0, 0.05, x1, y1, h, stone, stone.Scale(1.05))
		m.SetMat(MatMetal)
		m.Box(x0-0.012, y0-0.012, h*0.06, x1+0.012, y1+0.012, h*0.15, st.Panel, st.Panel)
		m.Box(x0-0.016, y0-0.016, h-0.06, x1+0.016, y1+0.016, h, st.Trim, st.Trim)
		n := ternI(k == BStable, 3, 4)
		for i := 0; i < n; i++ {
			x := x0 + (x1-x0)*(float64(i)+0.5)/float64(n)
			exuIButt(m, v3(x, y1, 0.05), v3(0, 1, 0), h*0.9, 0.06, 0.26, dk)
			exuIButt(m, v3(x, y0, 0.05), v3(0, -1, 0), h*0.9, 0.06, 0.26, dk)
			if i < n-1 {
				exuIWinY(m, y1, x0+(x1-x0)*(float64(i)+1)/float64(n), h*0.45, h*0.85, 0.16, st.Glass)
			}
		}
		for _, z := range []float64{h * 0.25, h * 0.33} {
			m.Rod(v3(x0+0.1, y1+0.05, z), v3(x1-0.1, y1+0.05, z), 0.03, 0.03, 6, exuISteel.Scale(0.8))
		}
		m.Begin(2)
		m.SetMat(MatPanel)
		m.GableX(x0, y0, x1, y1, h, rh, 0.05, st.Panel, stone.Scale(1.02))
		m.SetMat(MatMetal)
		gw := (y1 - y0) * 0.28
		exuIGateX(m, x1, cy, 0.05, gw, h*0.5, st.Trim)
		for i := 0; i < 5; i++ {
			z := 0.1 + float64(i)*h*0.11
			m.Face(ternRGB(i%2 == 0, hexc(0xd8b020), hexc(0x1a1a1a)), v3(x1+0.02, cy-gw-0.08, z), v3(x1+0.02, cy-gw-0.03, z), v3(x1+0.02, cy-gw-0.03, z+h*0.07), v3(x1+0.02, cy-gw-0.08, z+h*0.07))
		}
		exuICogX(m, v3(x1+0.01, cy, h+rh*0.36), rh*0.42)
		for _, d := range []float64{-1, 1} {
			exuIBannerX(m, v3(x1, cy+d*(gw+0.3), h*0.9), 0.11, h*0.5, pc, st.Orn)
		}
		m.Begin(3)
		ns := ternI(k == BStable, 3, 4)
		for i := 0; i < ns; i++ {
			x := x0 + 0.25 + float64(i)*0.3
			exuIStack(m, x, y0+0.25, h*0.6, rh+0.75+0.15*float64(i%2), 0.09, exuIGun)
		}
		if k == BSpecA {
			m.Rod(v3(x1-0.3, y0-0.15, 0.05), v3(x1-0.3, y0-0.15, h+rh+0.5), 0.04, 0.035, 5, exuISteel)
			m.Rod(v3(x1-0.3, y0-0.15, h+rh+0.45), v3(x1+0.5, y0+0.6, h+rh+0.35), 0.035, 0.03, 5, exuISteel)
			m.Rod(v3(x1+0.45, y0+0.55, h+rh+0.35), v3(x1+0.45, y0+0.55, h*0.6), 0.008, 0.008, 4, exuIGun)
			exuICog(m, v3(cx-0.6, y1, h*0.62), 0.3, st.Trim)
		}
		sfFlag(m, x0+0.25, y0+0.25, h*0.6+rh+0.8, pc)
		return true
	case BBlacksmith:
		x0, y0, x1, y1 := 0.35, 0.35, s-0.35, s-0.35
		h := 0.85 * ag
		m.Begin(1)
		m.SetMat(MatFerro)
		m.Box(x0, y0, 0.05, x1, y1, h, stone.Scale(0.85), stone.Scale(0.95))
		m.SetMat(MatMetal)
		m.Box(x0-0.012, y0-0.012, h*0.55, x1+0.012, y1+0.012, h*0.65, st.Panel, st.Panel)
		for _, f := range []float64{0.2, 0.5, 0.8} {
			exuIButt(m, v3(x0+(x1-x0)*f, y1, 0.05), v3(0, 1, 0), h*0.85, 0.06, 0.24, dk)
			exuIButt(m, v3(x1, y0+(y1-y0)*f, 0.05), v3(1, 0, 0), h*0.85, 0.06, 0.24, dk)
		}
		for _, f := range []float64{0.35, 0.65} {
			exuIWinY(m, y1, x0+(x1-x0)*f, h*0.2, h*0.48, 0.15, hexc(0xff7a30))
		}
		m.Glow(hexc(0xff6a20), v3(x1+0.012, cy-0.32, 0.05), v3(x1+0.012, cy+0.32, 0.05), v3(x1+0.012, cy+0.32, h*0.42), v3(x1+0.012, cy, h*0.52), v3(x1+0.012, cy-0.32, h*0.42))
		exuIGateX(m, x1, cy, 0.05, 0.32, h*0.38, st.Trim)
		m.Begin(2)
		m.Crenel(x0, y0, x1, y1, h, 0.09, stone)
		m.Box(x0+0.1, y0+0.1, h, x1-0.1, y1-0.1, h+0.04, st.Panel, st.Panel)
		exuICog(m, v3(cx, y1, h*0.8), 0.18, st.Trim)
		exuICrestX(m, v3(x1+0.01, cy, h*0.78), 0.34, st.Orn)
		for _, y := range []float64{0.75, 1.35} {
			exuIStack(m, 0.7, y, h, 0.75*ag, 0.13, exuIGun)
			m.GlowDot(hexc(0xff7a30), v3(0.7, y, h+0.75*ag+0.03), 0.08)
		}
		m.Rod(v3(s-0.55, 0.55, h), v3(s-0.55, 0.55, h+0.7*ag), 0.04, 0.03, 5, exuISteel)
		m.Rod(v3(s-0.55, 0.55, h+0.65*ag), v3(s-0.2, 1.5, h+0.6*ag), 0.03, 0.03, 5, exuISteel)
		exuIBannerY(m, v3(cx, y1, h*0.95), 0.12, h*0.4, pc, st.Orn)
		return true
	case BUniversity:
		exuIHall(m, st, 0.4, 0.4, s-0.4, s-0.4, 0.8*ag, 0.0, 1)
		m.Begin(3)
		m.Dome(cx, cy, 0.8*ag, 0.75, 0.6, 12, st.Panel)
		exuISpire(m, st, cx, cy, 0.8*ag+0.55, 0.08, 0.2, 0.3, 0)
		for i := 0; i < 4; i++ {
			m.Cylinder(s-0.25, 0.6+float64(i)*0.6, 0.05, 0.75*ag, 0.06, 8, st.Trim)
		}
		exuIBannerY(m, v3(cx, s-0.4, 0.75*ag), 0.12, 0.4, pc, st.Orn)
		return true
	case BSpecB:
		return exuITitanYard(m, c, st, ag)
	}
	return false
}

func exuICog(m *Mesh, p V3, r float64, col RGB) {
	m.LatheAxis(p.Add(v3(0, -0.06, 0)), v3(0, 1, 0), 0.12, [][2]float64{{0, r}, {1, r}}, 12, col, true)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		m.OBox(p.Add(v3(math.Cos(a)*r*1.05, 0, math.Sin(a)*r*1.05)), v3(math.Cos(a), 0, 0).Add(v3(0.001, 0, 0)), r*0.15, 0.07, r*0.12, col.Scale(0.9), col)
	}
	m.Sphere(p.X, p.Y+0.07, p.Z, r*0.35, 8, exuIBone)
}

func exuITitanYard(m *Mesh, c *SFBCtx, st exuIBS, ag float64) bool {
	s := c.S
	m.Begin(1)
	m.Box(0.15, 0.15, 0.05, s-0.15, s-0.15, 0.2, st.Stone.Scale(0.8), st.Stone.Scale(0.9))
	h := 2.6 * ag
	for _, q := range [][2]float64{{0.4, 0.4}, {s - 0.4, 0.4}, {0.4, s - 0.4}, {s - 0.4, s - 0.4}} {
		for _, d := range [][2]float64{{-0.12, -0.12}, {0.12, -0.12}, {-0.12, 0.12}, {0.12, 0.12}} {
			m.Rod(v3(q[0]+d[0], q[1]+d[1], 0.2), v3(q[0]+d[0], q[1]+d[1], h), 0.025, 0.025, 4, exuISteel)
		}
		for z := 0.5; z < h; z += 0.5 {
			m.Box(q[0]-0.14, q[1]-0.14, z, q[0]+0.14, q[1]+0.14, z+0.04, st.Panel, st.Panel)
		}
	}
	m.Begin(2)
	for _, x := range []float64{0.4, s - 0.4} {
		m.Box(x-0.08, 0.3, h, x+0.08, s-0.3, h+0.14, st.Trim.Scale(0.8), st.Trim)
	}
	m.Box(0.3, s/2-0.08, h+0.14, s-0.3, s/2+0.08, h+0.26, hexc(0xd0a020), hexc(0xe0b030))
	m.Rod(v3(s/2, s/2, h+0.14), v3(s/2, s/2, h-0.8), 0.015, 0.015, 4, exuIGun)
	exuICog(m, v3(s/2, s-0.2, 1.0), 0.45, hexc(0x9a2018))
	m.SetMat(MatCloth)
	m.Face(hexc(0x9a1a14), v3(s-0.28, 0.4, h-0.2), v3(s-0.28, 0.8, h-0.2), v3(s-0.28, 0.8, h-1.2), v3(s-0.28, 0.4, h-1.2))
	m.SetMat(MatMetal)
	sfFlag(m, 0.4, 0.4, h+0.4, c.PC)
	return true
}

func exuIGuardBld(m *Mesh, k BKind, c *SFBCtx, st exuIBS, ag float64) bool {
	s := c.S
	cx, cy := s/2, s/2
	pc := c.PC
	bunker := func(x0, y0, x1, y1, h float64) {
		m.SetMat(st.SM)
		m.Loft([]float64{x0, x0 + 0.1, x1 - 0.1, x1}, [][][2]float64{secShift(secOct(y1-y0-0.15, h*0.9, 0.05, 0.12), (y0+y1)/2), secShift(secOct(y1-y0, h, 0.05, 0.15), (y0+y1)/2), secShift(secOct(y1-y0, h, 0.05, 0.15), (y0+y1)/2), secShift(secOct(y1-y0-0.15, h*0.9, 0.05, 0.12), (y0+y1)/2)}, st.Stone, true)
		m.SetMat(MatMetal)
		for i := 0; i < 6; i++ {
			y := y0 + 0.1 + float64(i)*(y1-y0-0.2)/6
			m.Face(ternRGB(i%2 == 0, st.Trim, hexc(0x1a1a1a)), v3(x1+0.004, y, 0.08), v3(x1+0.004, y+(y1-y0-0.2)/6, 0.08), v3(x1+0.004, y+(y1-y0-0.2)/6, 0.16), v3(x1+0.004, y, 0.16))
		}
	}
	switch k {
	case BTownCenter, BCastle, BWonder:
		if k == BWonder {
			m.Begin(1)
			for i := 0; i < 3; i++ {
				in := 0.3 + float64(i)*0.7
				m.SetMat(st.SM)
				m.Box(in, in, 0.05+float64(i)*0.45, s-in, s-in, 0.5+float64(i)*0.45, st.Stone.Scale(1-0.06*float64(i)), st.Stone)
				m.SetMat(MatMetal)
				m.Crenel(in, in, s-in, s-in, 0.5+float64(i)*0.45, 0.12, st.Stone)
			}
			m.Begin(2)
			z := 1.4
			m.Cylinder(cx, cy, z, 0.4, 1.3, 12, st.Panel)
			m.OBox(v3(cx, cy, z+0.8), v3(1, 0, 0), 1.0, 0.8, 0.45, st.Panel, st.Panel.Scale(1.1))
			d := v3(1, 0, 0.45).Norm()
			m.Rod(v3(cx, cy, z+0.9), v3(cx, cy, z+0.9).Add(d.Mul(4.5*ag)), 0.28, 0.22, 10, exuIGun)
			m.LatheAxis(v3(cx, cy, z+0.9).Add(d.Mul(4.2*ag)), d, 0.4, [][2]float64{{0, 0.3}, {1, 0.3}}, 10, exuIGun.Scale(1.3), true)
			exuICrestX(m, v3(cx+1.0, cy, z+0.9), 0.5, st.Orn)
			sfFlag(m, 0.6, 0.6, 2.2, pc)
			return true
		}
		m.Begin(1)
		in := 0.3
		h := 0.7 * ag
		bunker(in, in, s-in, s-in, h)
		x0, y0, x1, y1 := 0.75, 0.75, 2.95, 3.25
		h2 := 0.85 * ag
		m.SetMat(MatFerro)
		m.Box(x0, y0, h, x1, y1, h+h2, st.Stone.Scale(0.95), st.Stone)
		m.SetMat(MatMetal)
		m.Box(x0-0.015, y0-0.015, h+h2-0.07, x1+0.015, y1+0.015, h+h2, st.Panel, st.Panel)
		m.Crenel(x0, y0, x1, y1, h+h2, 0.1, st.Stone.Scale(0.9))
		for i := 0; i < 3; i++ {
			x := x0 + (x1-x0)*(float64(i)+0.5)/3
			exuIWinY(m, y1, x, h+h2*0.25, h+h2*0.72, 0.18, st.Glass)
			exuIButt(m, v3(x0+(x1-x0)*float64(i)/2, y1, h), v3(0, 1, 0), h2*0.85, 0.05, 0.18, st.Stone.Scale(0.85))
		}
		exuICrestX(m, v3(x1+0.01, cy, h+h2*0.58), 0.55, st.Orn)
		for _, d := range []float64{-1, 1} {
			exuIBannerX(m, v3(x1, cy+d*0.85, h+h2*0.95), 0.15, h2*0.7, pc, st.Orn)
		}
		gx := s - in
		m.SetMat(MatGrate)
		m.Face(exuISteel.Scale(0.8), v3(gx+0.006, cy-0.38, 0.05), v3(gx+0.006, cy+0.38, 0.05), v3(gx+0.006, cy+0.38, h*0.78), v3(gx+0.006, cy-0.38, h*0.78))
		m.SetMat(MatMetal)
		for i := 0; i < 8; i++ {
			y := cy - 0.48 + float64(i)*0.12
			m.Face(ternRGB(i%2 == 0, hexc(0xd8b020), hexc(0x1a1a1a)), v3(gx+0.01, y, h*0.78), v3(gx+0.01, y+0.12, h*0.78), v3(gx+0.01, y+0.12, h*0.88), v3(gx+0.01, y, h*0.88))
		}
		exuISandbags(m, s-in+0.2, in, s-in+0.2, cy-0.5, 2)
		exuISandbags(m, s-in+0.2, cy+0.5, s-in+0.2, s-in, 2)
		m.Begin(2)
		for _, q := range [][2]float64{{s - in, in}, {s - in, s - in}} {
			m.Cylinder(q[0], q[1], h, 0.2, 0.22, 8, st.Stone)
			m.Cylinder(q[0], q[1], h+0.2, 0.06, 0.24, 8, st.Panel)
			m.Rod(v3(q[0], q[1], h+0.12), v3(q[0]+0.42, q[1], h+0.12), 0.026, 0.026, 5, exuIGun)
		}
		for _, y := range []float64{y0 + 0.15, y1 - 0.15} {
			m.Cylinder(x1-0.15, y, h+h2, 0.12, 0.06, 6, exuIGun)
			m.LatheAxis(v3(x1-0.15, y, h+h2+0.14), v3(1, 0, -0.2), 0.12, [][2]float64{{0, 0.05}, {1, 0.08}}, 8, hexc(0xfff0c0), true)
			exuIGlowLast(m)
		}
		m.Begin(3)
		top := h + h2
		tx, ty := 1.45, cy
		sp := exuISpire(m, st, tx, ty, top, 0.38, 1.0*ag, 0.5, 3)
		m.Crenel(tx-0.38, ty-0.38, tx+0.38, ty+0.38, top+1.0*ag, 0.08, st.Stone)
		exuICrestX(m, v3(tx+0.385, ty, top+0.62*ag), 0.22, st.Orn)
		m.Rod(v3(x0+0.3, y0+0.3, top), v3(x0+0.3, y0+0.3, top+0.4), 0.04, 0.04, 5, exuISteel)
		m.LatheAxis(v3(x0+0.3, y0+0.3, top+0.4), v3(0.5, 0.3, 0.8), 0.15, [][2]float64{{0, 0.04}, {1, 0.4}}, 10, exuISteel.Scale(1.2), true)
		for i := 0; i < 3; i++ {
			m.Rod(v3(x1-0.45-float64(i)*0.22, y1-0.35, top), v3(x1-0.45-float64(i)*0.22, y1-0.35, top+0.9+0.25*float64(i)), 0.016, 0.008, 4, exuISteel)
		}
		sfFlag(m, tx, ty, sp, pc)
		if k == BCastle {
			m.Begin(4)
			for _, d := range []float64{-1, 1} {
				fy := cy + d*1.25
				m.Rod(v3(s-0.12, fy, 0.05), v3(s-0.12, fy, 1.9*ag), 0.025, 0.02, 5, exuIGold)
				m.Rod(v3(s-0.12, fy-0.22, 1.85*ag), v3(s-0.12, fy+0.22, 1.85*ag), 0.016, 0.016, 4, exuIGold)
				m.SetMat(MatCloth)
				m.Face(pc, v3(s-0.11, fy-0.2, 1.84*ag), v3(s-0.11, fy+0.2, 1.84*ag), v3(s-0.11, fy+0.2, 1.84*ag-0.7), v3(s-0.11, fy, 1.84*ag-0.85), v3(s-0.11, fy-0.2, 1.84*ag-0.7))
				m.SetMat(MatMetal)
				exuICrestX(m, v3(s-0.1, fy, 1.84*ag-0.3), 0.13, st.Orn)
			}
		}
		return true
	case BBarracks, BMonastery, BArchery:
		h := 0.8 * ag
		exuIHall(m, st, 0.3, 0.55, 2.25, 2.45, h, 0, 3)
		m.Begin(2)
		gx0, gx1 := 2.2, 2.72
		m.SetMat(MatFerro)
		m.Box(gx0, cy-0.42, 0.05, gx1, cy+0.42, h*1.3, st.Stone.Scale(1.02), st.Stone.Scale(1.07))
		m.SetMat(MatMetal)
		m.Crenel(gx0, cy-0.42, gx1, cy+0.42, h*1.3, 0.08, st.Stone)
		m.Box(gx1-0.01, cy-0.43, h*1.3-0.07, gx1+0.012, cy+0.43, h*1.3, st.Panel, st.Panel)
		m.SetMat(MatGrate)
		m.Face(exuISteel.Scale(0.8), v3(gx1+0.008, cy-0.2, 0.05), v3(gx1+0.008, cy+0.2, 0.05), v3(gx1+0.008, cy+0.2, h*0.55), v3(gx1+0.008, cy-0.2, h*0.55))
		m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			y := cy - 0.24 + float64(i)*0.12
			m.Face(ternRGB(i%2 == 0, hexc(0xd8b020), hexc(0x1a1a1a)), v3(gx1+0.012, y, h*0.55), v3(gx1+0.012, y+0.12, h*0.55), v3(gx1+0.012, y+0.12, h*0.63), v3(gx1+0.012, y, h*0.63))
		}
		exuICrestX(m, v3(gx1+0.01, cy, h*0.95), 0.3, st.Orn)
		exuIBannerY(m, v3((gx0+gx1)/2, cy+0.42, h*1.2), 0.12, h*0.6, pc, st.Orn)
		exuISandbags(m, s-0.12, 0.25, s-0.12, cy-0.45, 2)
		exuISandbags(m, s-0.12, cy+0.45, s-0.12, s-0.25, 2)
		m.Begin(3)
		vx, vy := 0.55, 0.75
		for _, d := range [][2]float64{{-0.08, -0.08}, {0.08, -0.08}, {-0.08, 0.08}, {0.08, 0.08}} {
			m.Rod(v3(vx+d[0]*1.6, vy+d[1]*1.6, h), v3(vx+d[0]*0.4, vy+d[1]*0.4, h+1.2*ag), 0.016, 0.012, 4, exuISteel)
		}
		for z := h + 0.3; z < h+1.2*ag; z += 0.3 {
			m.Box(vx-0.1, vy-0.1, z, vx+0.1, vy+0.1, z+0.025, exuISteel.Scale(0.8), exuISteel)
		}
		m.LatheAxis(v3(vx, vy, h+1.05*ag), v3(1, 0.4, -0.25), 0.16, [][2]float64{{0, 0.03}, {1, 0.1}}, 8, exuIGun, true)
		m.Rod(v3(vx, vy, h+1.2*ag), v3(vx, vy, h+1.75*ag), 0.012, 0.006, 4, exuISteel)
		m.GlowDot(hexc(0xff3020), v3(vx, vy, h+1.75*ag), 0.03)
		sfFlag(m, (gx0+gx1)/2, cy, h*1.3+0.5, pc)
		m.Rod(v3((gx0+gx1)/2, cy, h*1.3), v3((gx0+gx1)/2, cy, h*1.3+0.5), 0.016, 0.014, 4, exuISteel)
		return true
	case BStable, BSiege, BSpecA:
		m.Begin(1)
		h := 0.9 * ag
		if k != BStable {
			h = 1.15 * ag
		}
		bunker(0.25, 0.25, s-0.25, s-0.25, h)
		n := ternI(k == BStable, 1, 2)
		for i := 0; i < n; i++ {
			y := 0.4 + (s-0.8)*(float64(i)+0.5)/float64(n)
			w := (s - 0.8) / float64(n) * 0.38
			m.SetMat(MatGrate)
			m.Face(exuISteel.Scale(0.75), v3(s-0.245, y-w, 0.2), v3(s-0.245, y+w, 0.2), v3(s-0.245, y+w, h*0.75), v3(s-0.245, y-w, h*0.75))
			m.SetMat(MatMetal)
			for j := 0; j < 6; j++ {
				yy := y - w + float64(j)*w/3
				m.Face(ternRGB(j%2 == 0, hexc(0xd8b020), hexc(0x1a1a1a)), v3(s-0.24, yy, h*0.75), v3(s-0.24, yy+w/3, h*0.75), v3(s-0.24, yy+w/3, h*0.83), v3(s-0.24, yy, h*0.83))
			}
		}
		exuICrestX(m, v3(s-0.24, cy, h*0.98), 0.4, st.Orn)
		exuIBannerY(m, v3(cx+0.7, s-0.25, h*0.85), 0.14, h*0.5, pc, st.Orn)
		m.Begin(2)
		m.Rod(v3(0.5, 0.5, h), v3(0.5, 0.5, h+0.9), 0.04, 0.03, 5, exuISteel)
		m.Rod(v3(0.5, 0.5, h+0.85), v3(s-0.4, 0.8, h+0.75), 0.03, 0.03, 5, exuISteel)
		for i := 0; i < 3; i++ {
			m.Cylinder(0.25+float64(i)*0.18, s-0.12, 0.05, 0.25, 0.08, 8, ternRGB(i%2 == 0, hexc(0x8a3020), hexc(0x4a5a30)))
		}
		if k == BSpecA {
			exuICog(m, v3(cx, s-0.25, h*0.9), 0.4, hexc(0x9a2018))
		}
		sfFlag(m, 0.5, 0.5, h+1.0, pc)
		return true
	case BBlacksmith, BUniversity:
		m.Begin(1)
		h := 0.8 * ag
		bunker(0.4, 0.4, s-0.4, s-0.4, h)
		m.Begin(2)
		if k == BBlacksmith {
			m.Rod(v3(cx, cy, h), v3(cx, cy, h+1.4), 0.04, 0.02, 5, exuISteel)
			m.GlowDot(hexc(0xff3020), v3(cx, cy, h+1.4), 0.04)
			m.Glow(hexc(0x50ff80).Scale(0.7), v3(s-0.395, cy-0.35, h*0.4), v3(s-0.395, cy+0.35, h*0.4), v3(s-0.395, cy+0.35, h*0.75), v3(s-0.395, cy-0.35, h*0.75))
			m.Box(0.2, s-0.6, 0.05, 0.6, s-0.2, 0.4, hexc(0x4a5a30), hexc(0x5a6a40))
		} else {
			for i := 0; i < 3; i++ {
				m.Cylinder(0.7+float64(i)*0.6, 0.7, h, 0.8+0.15*float64(i), 0.12, 8, st.Stone.Scale(0.8))
			}
			exuICog(m, v3(cx, s-0.4, h*0.6), 0.3, st.Trim)
		}
		return true
	case BSpecB:
		return exuITitanYard(m, c, st, ag)
	}
	return false
}

func exuISisBld(m *Mesh, k BKind, c *SFBCtx, st exuIBS, ag float64) bool {
	s := c.S
	cx, cy := s/2, s/2
	pc := c.PC
	switch k {
	case BSpecB:
		exuIEmperor(m, v3(cx-0.2, cy, 0.05), 1.5*ag, st)
		m.Begin(1)
		m.SetMat(MatFlat)
		for _, y := range []float64{0.6, s - 0.6} {
			m.Cylinder(s-0.6, y, 0.05, 0.05, 0.35, 10, exuISteel)
			m.Face(st.Trim, v3(s-0.95, y-0.03, 0.105), v3(s-0.25, y-0.03, 0.105), v3(s-0.25, y+0.03, 0.105), v3(s-0.95, y+0.03, 0.105))
		}
		m.SetMat(MatMetal)
		for _, y := range []float64{0.4, s - 0.4} {
			exuISpire(m, st, 0.4, y, 0.05, 0.18, 1.2*ag, 0.5, 1)
		}
		return true
	case BTownCenter, BWonder:
		ith := 1.0
		if k == BWonder {
			ith = 1.7
		}
		top := exuIHall(m, st, 0.3*ith, cy-0.65*ith, s-0.3*ith, cy+0.65*ith, 1.1*ag*ith, 0.9*ith, 4)
		exuIHall(m, st, cx-0.5*ith, 0.25*ith, cx+0.5*ith, s-0.25*ith, 1.0*ag*ith, 0.8*ith, 0)
		m.Begin(3)
		x := s - 0.3*ith
		exuIRoseX(m, x, cy, 0.75*ag*ith, 0.28*ith, st.Glass, st.Trim)
		m.Face(st.Dark, v3(x+0.01, cy-0.2*ith, 0.05), v3(x+0.01, cy+0.2*ith, 0.05), v3(x+0.01, cy+0.2*ith, 0.35*ith), v3(x+0.01, cy, 0.45*ith), v3(x+0.01, cy-0.2*ith, 0.35*ith))
		for _, d := range []float64{-1, 1} {
			tx, ty := x-0.15*ith, cy+d*0.7*ith
			exuISpire(m, st, tx, ty, 0.05, 0.21*ith, 1.75*ag*ith, 1.25*ith, 1)
			for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
				exuIPinn(m, tx+q[0]*0.21*ith, ty+q[1]*0.21*ith, 1.75*ag*ith+0.05, 0.035*ith, 0.16*ith, st.Stone, st.Roof)
			}
			exuIBannerX(m, v3(x, cy+d*0.42*ith, 1.0*ag*ith), 0.1*ith, 0.55*ag*ith, pc, st.Orn)
			exuIPinn(m, cx+d*0.5*ith, s-0.25*ith, 1.0*ag*ith, 0.04*ith, 0.2*ith, st.Stone, st.Roof)
			m.Rod(v3(x+0.1, cy+d*0.32*ith, 0.05), v3(x+0.1, cy+d*0.32*ith, 0.5*ith), 0.03, 0.03, 6, exuIBone)
			m.GlowDot(exuIFlame, v3(x+0.1, cy+d*0.32*ith, 0.53*ith), 0.03)
		}
		sp := exuISpire(m, st, cx, cy, top-0.3*ith, 0.25*ith, 1.0*ag*ith, 1.1*ith, 1)
		sfFlag(m, cx, cy, sp, pc)
		return true
	case BBarracks, BMonastery, BSpecA:
		st2 := st
		if k == BSpecA {
			st2.Stone, st2.Roof = hexc(0x3a3a3e), hexc(0x1a1a1e)
		}
		top := exuIHall(m, st2, 0.3, 0.5, s-0.3, s-0.5, 0.85*ag, 0.6, 3)
		m.Begin(3)
		for i := 0; i < 4; i++ {
			x := 0.5 + float64(i)*(s-1.0)/3
			m.Cylinder(x, s-0.3, 0.05, 0.55, 0.05, 8, st2.Stone)
		}
		m.Box(0.4, s-0.36, 0.55, s-0.4, s-0.24, 0.62, st2.Roof, st2.Roof)
		sp := exuISpire(m, st2, s-0.55, cy, top-0.3, 0.16, 0.5, 0.45, ternI(k == BSpecA, 2, 1))
		for _, d := range []float64{-1, 1} {
			exuIBannerX(m, v3(s-0.3, cy+d*0.5, 0.78*ag), 0.1, 0.5*ag, pc, st.Orn)
		}
		sfFlag(m, s-0.55, cy, sp, pc)
		return true
	case BCastle:
		m.Begin(1)
		m.SetMat(st.SM)
		m.Lathe(cx, cy, 0.05, 0.3, [][2]float64{{0, s * 0.45}, {1, s * 0.42}}, 12, st.Stone, true)
		m.SetMat(MatMetal)
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			m.Cylinder(cx+math.Cos(a)*s*0.32, cy+math.Sin(a)*s*0.32, 0.35, 1.0*ag, 0.08, 8, st.Stone)
		}
		m.Begin(2)
		m.Lathe(cx, cy, 0.35+1.0*ag, 0.15, [][2]float64{{0, s * 0.38}, {1, s * 0.38}}, 12, st.Trim, true)
		m.Dome(cx, cy, 0.5+1.0*ag, s*0.34, 0.6, 12, st.Roof)
		z := 1.1 + 1.0*ag
		m.Begin(3)
		g := st.Orn
		m.Cylinder(cx, cy, z, 0.25, 0.15, 8, g.Scale(0.8))
		m.Ellipsoid(v3(cx, cy, z+0.25), v3(cx, cy, z+0.75), 0.12, 8, g)
		m.Sphere(cx, cy, z+0.85, 0.08, 8, g)
		for _, d := range []float64{-1, 1} {
			m.Face(g, v3(cx-0.05, cy+d*0.08, z+0.7), v3(cx-0.15, cy+d*0.6, z+1.15), v3(cx-0.2, cy+d*0.75, z+0.85), v3(cx-0.12, cy+d*0.35, z+0.4))
		}
		m.Rod(v3(cx+0.1, cy-0.1, z+0.6), v3(cx+0.25, cy-0.15, z+1.2), 0.02, 0.015, 5, exuIFlame)
		exuIGlowLast(m)
		sfFlag(m, cx-0.6, cy-0.6, 1.5, pc)
		return true
	case BStable, BSiege:
		h := ternF(k == BSiege, 1.2, 1.0) * ag
		top := exuIHall(m, st, 0.25, 0.4, s-0.25, s-0.4, h, 0.7, 2)
		m.Begin(3)
		x := s - 0.25
		m.Face(st.Dark, v3(x+0.01, cy-0.45, 0.05), v3(x+0.01, cy+0.45, 0.05), v3(x+0.01, cy+0.45, h*0.65), v3(x+0.01, cy, h*0.9), v3(x+0.01, cy-0.45, h*0.65))
		for _, y := range []float64{0.55, s - 0.55} {
			m.Cylinder(0.5, y, 0.05, top+0.6, 0.12, 8, st.Panel)
		}
		exuICog(m, v3(cx, cy+0.0, top-0.05), 0.3, st.Trim)
		m.Face(st.Orn, v3(x+0.012, cy, h*0.98), v3(x+0.012, cy+0.08, h*0.88), v3(x+0.012, cy, h*0.78), v3(x+0.012, cy-0.08, h*0.88))
		return true
	case BBlacksmith, BUniversity:
		m.Begin(1)
		m.SetMat(st.SM)
		m.Box(0.45, 0.45, 0.05, s-0.45, s-0.45, 0.8*ag, st.Stone, st.Stone.Scale(1.05))
		m.SetMat(MatMetal)
		exuIWinY(m, s-0.45, cx, 0.3, 0.7*ag, 0.3, st.Glass)
		exuIWinX(m, s-0.45, cy, 0.3, 0.7*ag, 0.3, st.Glass)
		m.Begin(2)
		if k == BBlacksmith {
			m.Dome(cx, cy, 0.8*ag, 0.7, 0.6, 12, st.Roof)
			exuISpire(m, st, cx, cy, 0.8*ag+0.55, 0.06, 0.15, 0.2, 1)
			m.Cylinder(s-0.2, cy, 0.05, 0.3, 0.15, 10, st.Stone)
			m.Cylinder(s-0.2, cy, 0.35, 0.03, 0.13, 10, hexc(0x80c0ff))
		} else {
			m.Pyramid(0.4, 0.4, s-0.4, s-0.4, 0.8*ag, 0.95, st.Roof)
			for _, q := range [][2]float64{{0.45, 0.45}, {0.45, s - 0.45}, {s - 0.45, 0.45}, {s - 0.45, s - 0.45}} {
				exuIPinn(m, q[0], q[1], 0.8*ag, 0.05, 0.22, st.Stone, st.Roof)
			}
			exuIBannerY(m, v3(cx-0.45, s-0.45, 0.75*ag), 0.1, 0.4*ag, pc, st.Orn)
			m.Box(s-0.4, cy-0.25, 0.05, s-0.1, cy+0.25, 0.25, st.Orn.Scale(0.8), st.Orn)
			for i := 0; i < 5; i++ {
				y := cy - 0.4 + float64(i)*0.2
				m.Rod(v3(s-0.15, y, 0.05), v3(s-0.15, y, 0.2+0.05*float64(i%2)), 0.015, 0.015, 4, exuIBone)
				m.GlowDot(exuIFlame, v3(s-0.15, y, 0.23+0.05*float64(i%2)), 0.02)
			}
		}
		return true
	}
	return false
}

func exuIEmperor(m *Mesh, p V3, ith float64, st exuIBS) {
	g := st.Orn
	m.Begin(3)
	m.Box(p.X-0.4*ith, p.Y-0.4*ith, p.Z, p.X+0.4*ith, p.Y+0.4*ith, p.Z+0.3*ith, st.Stone, st.Stone.Scale(1.05))
	z := p.Z + 0.3*ith
	m.Box(p.X-0.35*ith, p.Y-0.3*ith, z, p.X-0.2*ith, p.Y+0.3*ith, z+1.3*ith, g.Scale(0.75), g.Scale(0.85))
	m.Box(p.X-0.25*ith, p.Y-0.25*ith, z, p.X+0.2*ith, p.Y+0.25*ith, z+0.35*ith, g.Scale(0.8), g)
	m.Box(p.X-0.22*ith, p.Y-0.2*ith, z+0.35*ith, p.X+0.02*ith, p.Y+0.2*ith, z+0.85*ith, g, g.Scale(1.1))
	for _, d := range []float64{-1, 1} {
		m.Sphere(p.X-0.1*ith, p.Y+d*0.24*ith, z+0.8*ith, 0.1*ith, 8, g)
		m.Box(p.X+0.05*ith, p.Y+d*0.18*ith-0.06*ith, z+0.05*ith, p.X+0.3*ith, p.Y+d*0.18*ith+0.06*ith, z+0.35*ith, g.Scale(0.9), g)
	}
	m.Sphere(p.X-0.08*ith, p.Y, z+0.98*ith, 0.1*ith, 8, g)
	m.Rod(v3(p.X+0.25*ith, p.Y-0.25*ith, z), v3(p.X+0.25*ith, p.Y-0.25*ith, z+1.1*ith), 0.025*ith, 0.01*ith, 5, exuISteel.Scale(1.3))
	for i := 0; i < 10; i++ {
		a, b := float64(i)*math.Pi/5, float64(i+1)*math.Pi/5
		r0, r1 := 0.22*ith, 0.28*ith
		q := func(a, r float64) V3 {
			return v3(p.X-0.2*ith, p.Y+math.Cos(a)*r, z+0.98*ith+math.Sin(a)*r)
		}
		m.Glow(hexc(0xffe8a0), q(a, r0), q(b, r0), q(b, r1), q(a, r1))
	}
}

func exuIKrsBld(m *Mesh, k BKind, c *SFBCtx, st exuIBS, ag float64) bool {
	s := c.S
	cx, cy := s/2, s/2
	pc := c.PC
	silver := st.Panel
	switch k {
	case BTownCenter, BCastle, BWonder:
		if k == BWonder {
			exuIEmperor(m, v3(cx, cy, 0.05), 2.6, st)
			m.Begin(1)
			for _, q := range [][2]float64{{0.8, 0.8}, {s - 0.8, 0.8}, {0.8, s - 0.8}, {s - 0.8, s - 0.8}} {
				exuISpire(m, st, q[0], q[1], 0.05, 0.35, 2.0, 1.0, 2)
			}
			return true
		}
		m.Begin(1)
		m.SetMat(st.SM)
		m.Box(0.3, 0.3, 0.05, s-0.3, s-0.3, 0.7*ag, st.Stone, st.Stone.Scale(1.05))
		m.SetMat(MatMetal)
		m.Box(0.28, 0.28, 0.6*ag, s-0.28, s-0.28, 0.7*ag, silver, silver)
		m.Crenel(0.3, 0.3, s-0.3, s-0.3, 0.7*ag, 0.1, st.Stone)
		exuICrestX(m, v3(s-0.3, cy, 0.45*ag), 0.4, st.Orn)
		m.Face(st.Dark, v3(s-0.29, cy-0.25, 0.05), v3(s-0.29, cy+0.25, 0.05), v3(s-0.29, cy+0.25, 0.3), v3(s-0.29, cy, 0.38), v3(s-0.29, cy-0.25, 0.3))
		m.Begin(2)
		z := 0.7 * ag
		w := 0.75
		for i := 0; i < 3; i++ {
			h := 0.7 * ag
			m.SetMat(st.SM)
			m.Box(cx-w, cy-w, z, cx+w, cy+w, z+h, st.Stone.Scale(0.95+0.03*float64(i)), st.Stone)
			m.SetMat(MatMetal)
			m.Box(cx-w-0.02, cy-w-0.02, z+h-0.08, cx+w+0.02, cy+w+0.02, z+h, silver, silver)
			exuIWinY(m, cy+w, cx, z+h*0.25, z+h*0.8, w*0.45, st.Glass)
			exuIWinX(m, cx+w, cy, z+h*0.25, z+h*0.8, w*0.45, st.Glass)
			z += h
			w *= 0.78
		}
		sp := exuISpire(m, st, cx, cy, z, w, 0.3, 0.9, 2)
		for _, d := range []float64{-1, 1} {
			exuIBannerX(m, v3(s-0.3, cy+d*0.95, 0.66*ag), 0.13, 0.45*ag, pc, st.Orn)
		}
		sfFlag(m, cx, cy, sp, pc)
		if k == BCastle {
			exuIHall(m, st, 0.2, 0.2, s-0.2, 1.0, 0.9*ag, 0.6, 3)
		}
		return true
	case BBarracks:
		exuIHall(m, st, 0.3, 0.4, s-0.3, s-0.4, 0.8*ag, 0.5, 3)
		m.Begin(3)
		m.Face(silver, v3(s-0.29, cy-0.35, 0.05), v3(s-0.29, cy+0.35, 0.05), v3(s-0.29, cy+0.35, 0.6), v3(s-0.29, cy-0.35, 0.6))
		m.Cylinder(0.45, 0.45, 0.05, 1.8*ag, 0.15, 8, st.Stone)
		m.Cylinder(0.45, 0.45, 1.8*ag, 0.15, 0.2, 8, silver)
		m.LatheAxis(v3(0.5, 0.5, 1.88*ag), v3(1, 1, -0.3), 0.15, [][2]float64{{0, 0.06}, {1, 0.1}}, 8, hexc(0xfff0c0), true)
		exuIGlowLast(m)
		sfFlag(m, 0.45, 0.45, 2.1*ag, pc)
		return true
	case BArchery:
		m.Begin(1)
		m.Lathe(cx, cy, 0.05, 0.2, [][2]float64{{0, s * 0.45}, {1, s * 0.43}}, 12, silver, true)
		m.SetMat(MatFlat)
		m.Cylinder(cx, cy, 0.25, 0.01, s*0.3, 12, exuIPsy)
		exuIGlowLast(m)
		m.SetMat(MatMetal)
		m.Begin(2)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			x, y := cx+math.Cos(a)*s*0.33, cy+math.Sin(a)*s*0.33
			m.Box(x-0.1, y-0.1, 0.25, x+0.1, y+0.1, 1.5*ag, st.Stone, st.Stone.Scale(1.05))
			m.Pyramid(x-0.12, y-0.12, x+0.12, y+0.12, 1.5*ag, 0.3, silver)
			m.Rod(v3(x, y, 1.4*ag), v3(cx, cy, 2.0*ag), 0.04, 0.04, 6, silver)
		}
		for i := 0; i < 4; i++ {
			a0, a1 := float64(i)*math.Pi/2+math.Pi/4, float64(i+1)*math.Pi/2+math.Pi/4
			p0 := v3(cx+math.Cos(a0)*s*0.33, cy+math.Sin(a0)*s*0.33, 1.2*ag)
			p1 := v3(cx+math.Cos(a1)*s*0.33, cy+math.Sin(a1)*s*0.33, 1.2*ag)
			mid := lerp3(p0, p1, 0.5).Add(v3(0, 0, 0.32))
			m.Rod(p0, mid, 0.035, 0.03, 5, silver)
			m.Rod(p1, mid, 0.035, 0.03, 5, silver)
			m.Sphere(mid.X, mid.Y, mid.Z, 0.05, 6, st.Orn)
		}
		m.Sphere(cx, cy, 2.0*ag, 0.15, 10, exuIPsy)
		exuIGlowLast(m)
		for i := 0; i < 3; i++ {
			a := float64(i) * 2.1
			m.Glow(exuIPsy, v3(cx, cy, 0.3), v3(cx+math.Cos(a)*0.4, cy+math.Sin(a)*0.4, 1.0), v3(cx+math.Cos(a)*0.35+0.05, cy+math.Sin(a)*0.35, 1.0))
		}
		for _, q := range [][2]float64{{1, 1}, {1, -1}} {
			a := math.Atan2(q[1], q[0])
			x, y := cx+math.Cos(a)*s*0.33, cy+math.Sin(a)*s*0.33
			exuIBannerX(m, v3(x+0.1, y, 1.3*ag), 0.08, 0.5*ag, pc, st.Orn)
		}
		sfFlag(m, cx, cy, 2.4*ag, pc)
		return true
	case BStable, BSiege:
		top := exuIHall(m, st, 0.25, 0.3, s-0.25, s-0.3, 1.0*ag, 0.45, 2)
		m.Begin(3)
		m.Face(silver.Scale(0.8), v3(s-0.24, cy-0.5, 0.05), v3(s-0.24, cy+0.5, 0.05), v3(s-0.24, cy+0.5, 0.75*ag), v3(s-0.24, cy-0.5, 0.75*ag))
		for i := 0; i < 5; i++ {
			z := 0.1 + float64(i)*0.13*ag
			m.Face(st.Dark, v3(s-0.235, cy-0.5, z), v3(s-0.235, cy+0.5, z), v3(s-0.235, cy+0.5, z+0.02), v3(s-0.235, cy-0.5, z+0.02))
		}
		exuISpire(m, st, 0.5, 0.5, top-0.3, 0.15, 0.6, 0.4, 2)
		if k == BSiege {
			exuICog(m, v3(cx, s-0.3, top-0.2), 0.3, st.Trim)
		}
		return true
	case BBlacksmith, BUniversity:
		exuIHall(m, st, 0.4, 0.4, s-0.4, s-0.4, 0.85*ag, 0, 1)
		m.Begin(3)
		m.Dome(cx, cy, 0.85*ag, 0.72, 0.6, 12, ternRGB(k == BBlacksmith, silver, st.Roof))
		exuISpire(m, st, cx, cy, 0.85*ag+0.55, 0.08, 0.2, 0.3, 2)
		for i := 0; i < 4; i++ {
			m.Cylinder(s-0.25, 0.6+float64(i)*0.6, 0.05, 0.8*ag, 0.06, 8, silver)
		}
		m.LatheAxis(v3(s-0.2, 0.5, 0.15), v3(0, 1, 0), 0.5, [][2]float64{{0, 0.08}, {1, 0.08}}, 8, exuIPaper, true)
		return true
	case BSpecB:
		return exuITitanYard(m, c, st, ag)
	}
	return false
}
