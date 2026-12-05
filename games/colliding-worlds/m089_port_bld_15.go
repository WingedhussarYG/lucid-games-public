package main

import (
	"math"
)

type xwgBSty struct {
	Sis                                          bool
	Wall, Conc, Roof, Dark, Trim, Win, Metal, PC RGB
	Glass                                        []RGB
}

func xwgSty(c *SFBCtx, sis bool) xwgBSty {
	if sis {
		return xwgBSty{Sis: true, Wall: hwiMarble.Scale(0.95), Conc: hexc(0x9a968e), Roof: hwiRoofDk, Dark: hexc(0x2a2a30), Trim: hwiSoBGold, Win: hwiWin, Metal: hexc(0x34343a), PC: c.PC, Glass: []RGB{hexc(0xff6040), hexc(0xffc050), hexc(0x6090ff)}}
	}
	return xwgBSty{Wall: hexc(0x6e7058), Conc: hexc(0x8c8a7c), Roof: c.Main, Dark: hexc(0x3e4034), Trim: hwiBrass, Win: hwiWin, Metal: hwiGun, PC: c.PC, Glass: []RGB{hwiWin}}
}

func xwgWX(cx, cy, L float64) Frame {
	return hwiWallFrame(v3(cx+L/2, cy, 0), v3(0, 1, 0), v3(1, 0, 0))
}

func xwgWY(cx, cy, W float64) Frame {
	return hwiWallFrame(v3(cx, cy+W/2, 0), v3(-1, 0, 0), v3(0, 1, 0))
}

func xwgFr(fr Frame, x, y, z float64) Frame {
	return Frame{fr.P(x, y, z), fr.X, fr.Y, fr.Z}
}

func xwgPlinth(m *Mesh, s float64, st xwgBSty) {
	m.SetMat(MatCut)
	m.ExtrudeZ(WorldFrame().At(s/2, s/2, 0), secOctC(s*0.96, s*0.96, s*0.08), 0, 0.08, 0.03, st.Conc.Scale(0.9), st.Conc)
}

func xwgBlock(m *Mesh, cx, cy, L, W, z0, H float64, st xwgBSty) {
	f := WorldFrame().At(cx, cy, 0)
	ch := math.Min(L, W) * 0.12
	if st.Sis {
		m.SetMat(MatMarble)
		m.ExtrudeZ(f, secOctC(L+0.06, W+0.06, ch), z0, z0+0.08, 0.015, st.Wall.Scale(0.88), st.Wall)
		m.ExtrudeZ(f, secOctC(L, W, ch*0.5), z0, H, 0.02, st.Wall, st.Wall)
		m.ExtrudeZ(f, secOctC(L+0.06, W+0.06, ch), H-0.06, H, 0.012, st.Wall.Scale(0.9), st.Wall)
		return
	}
	m.SetMat(MatPaint)
	m.ExtrudeZ(f, secOctC(L, W, ch), z0, H, 0.025, st.Wall, st.Wall.Scale(1.04))
	sk := math.Min(0.24, (H-z0)*0.3)
	m.LoftF(f.At(0, 0, z0).Pitch(math.Pi/2), []float64{0, sk}, [][][2]float64{secOctC(W*1.08+0.06, L*1.08+0.06, ch*1.3), secOctC(W, L, ch)}, st.Wall.Scale(0.9), false)
	m.ExtrudeZ(f, secOctC(L+0.05, W+0.05, ch), H, H+0.05, 0.012, st.Dark, st.Wall.Scale(0.92))
	for i, fr := range []Frame{xwgWX(cx, cy, L), xwgWY(cx, cy, W)} {
		wl := []float64{W, L}[i]/2 - ch
		for _, z := range []float64{z0 + sk + 0.04, H - 0.14} {
			if z < H-0.05 {
				m.Groove(fr.P(-wl, 0.001, z), fr.P(wl, 0.001, z), fr.Y, 0.01, st.Dark)
			}
		}
		exuHDRivets(m, fr.P(-wl, 0.004, H-0.07), fr.P(wl, 0.004, H-0.07), fr.Y, math.Max(0.08, wl/14), 0.009, st.Wall.Scale(0.85))
	}
}

func xwgWin(m *Mesh, fr Frame, x, z, w, h float64, st xwgBSty, i int) {
	if st.Sis {
		old := m.SetMat(MatMarble)
		hwiWindow(m, fr, x, z, w, h, st.Wall, st.Glass[i%len(st.Glass)], h > w*2.6)
		m.SetMat(old)
		return
	}
	old := m.SetMat(MatFlat)
	m.BevelBox(xwgFr(fr, x, 0.008, z+h/2), w/2+0.016, 0.012, h/2+0.016, 0.006, st.Dark, st.Dark)
	m.Glow(st.Win, fr.P(x-w/2, 0.021, z), fr.P(x+w/2, 0.021, z), fr.P(x+w/2, 0.021, z+h), fr.P(x-w/2, 0.021, z+h))
	m.SetMat(MatPaint)
	m.BevelBox(xwgFr(fr, x, 0.03, z+h+0.022), w/2+0.03, 0.022, 0.01, 0.004, st.Dark, st.Dark)
	m.SetMat(old)
}

func xwgHazard(m *Mesh, fr Frame, x0, x1, z0, z1, y float64) {
	old := m.SetMat(MatFlat)
	n := int(math.Max(2, math.Round((x1-x0)/0.08)))
	dx := (x1 - x0) / float64(n)
	sl := (z1 - z0) * 0.6
	cl := func(x float64) float64 {
		return math.Max(x0, math.Min(x1, x))
	}
	for i := -1; i < n; i++ {
		col := hexc(0xe0b020)
		if (i+2)%2 == 1 {
			col = hexc(0x1a1a1a)
		}
		a := x0 + float64(i)*dx
		m.Face(col, fr.P(cl(a), y, z0), fr.P(cl(a+dx), y, z0), fr.P(cl(a+dx+sl), y, z1), fr.P(cl(a+sl), y, z1))
	}
	m.SetMat(old)
}

func xwgDoor(m *Mesh, fr Frame, x, z, w, h float64, st xwgBSty) {
	if st.Sis {
		gf := xwgFr(fr, x, 0, z)
		m.SetMat(MatMarble)
		m.Extrude(gf, hwiArch(w*1.35, h*1.12, 5), 0, 0.06, 0.015, st.Wall.Scale(0.9), st.Wall)
		m.SetMat(MatPaint)
		m.Extrude(gf, hwiArch(w, h, 5), 0.06, 0.075, 0.006, hwiSoBRed.Scale(0.8), hwiSoBRed)
		m.SetMat(MatMetal)
		m.Groove(gf.P(0, 0.077, 0), gf.P(0, 0.077, h*0.95), fr.Y, 0.01, st.Trim)
		return
	}
	m.SetMat(MatPaint)
	m.BevelBox(xwgFr(fr, x, 0.03, z+h/2+0.02), w/2+0.05, 0.035, h/2+0.04, 0.02, st.Dark, st.Dark)
	m.BevelBox(xwgFr(fr, x, 0.05, z+h/2), w/2, 0.02, h/2, 0.01, st.Roof, st.Roof)
	m.Groove(fr.P(x, 0.071, z), fr.P(x, 0.071, z+h), fr.Y, 0.01, st.Dark)
	xwgHazard(m, fr, x-w/2, x+w/2, z, z+math.Min(0.08, h*0.2), 0.072)
}

func xwgShutter(m *Mesh, fr Frame, x, z, w, h float64, st xwgBSty) {
	m.SetMat(MatPaint)
	m.BevelBox(xwgFr(fr, x, 0.03, z+h/2+0.03), w/2+0.07, 0.035, h/2+0.06, 0.02, st.Dark, st.Dark)
	m.SetMat(MatMetal)
	m.BevelBox(xwgFr(fr, x, 0.045, z+h/2), w/2, 0.02, h/2, 0.006, st.Wall.Scale(0.75), st.Wall.Scale(0.75))
	for zz := z + 0.05; zz < z+h-0.02; zz += 0.055 {
		m.Groove(fr.P(x-w/2, 0.066, zz), fr.P(x+w/2, 0.066, zz), fr.Y, 0.008, st.Dark)
	}
	xwgHazard(m, fr, x-w/2-0.05, x+w/2+0.05, z+h+0.02, z+h+0.08, 0.067)
	m.SetMat(MatPaint)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(xwgFr(fr, x+d*(w/2+0.07), 0.06, z+h/2+0.03), 0.035, 0.035, h/2+0.06, 0.008, st.Wall.Scale(0.9), st.Wall)
	}
}

func xwgGable(m *Mesh, cx, cy, H, L, W, rh float64, st xwgBSty) {
	m.SetMat(MatTile)
	hwiGable(m, WorldFrame().At(cx, cy, H), L, W, rh, 0.04, st.Roof)
	m.SetMat(MatMetal)
	m.Tube(v3(cx-L/2, cy, H+rh+0.004), v3(cx+L/2, cy, H+rh+0.004), 0.014, 6, st.Trim)
}

func xwgSHall(m *Mesh, cx, cy, z0, L, W, H, rh float64, n int, st xwgBSty, front bool) {
	xwgBlock(m, cx, cy, L, W, z0, H, st)
	xwgGable(m, cx, cy, H, L, W, rh, st)
	fr := xwgWY(cx, cy, W)
	m.SetMat(MatMarble)
	exu := (H - z0) * 0.48
	for i := 0; i < n; i++ {
		x := -L/2 + L*(float64(i)+0.5)/float64(n)
		hwiWindow(m, fr, x, z0+(H-z0)*0.28, math.Min(0.11, L/float64(n)*0.4), exu, st.Wall, st.Glass[i%3], exu > 0.3)
		if i > 0 {
			bx := -L/2 + L*float64(i)/float64(n)
			hwiButtress(m, fr, bx, z0, (H-z0)*0.92, 0.1, 0.06, st.Wall.Scale(0.95), st.Wall)
		}
	}
	m.SetMat(MatMarble)
	m.Extrude(Frame{v3(cx+L/2, cy, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-W/2 - 0.03, H}, {W/2 + 0.03, H}, {0, H + rh + 0.04}}, 0, 0.05, 0.01, st.Wall, st.Wall)
	if !front {
		return
	}
	ff := xwgWX(cx, cy, L)
	hwiRose(m, ff, 0, H-0.02+rh*0.15, math.Min(W*0.18, rh*0.45), st.Wall, hexc(0xff8050))
	xwgDoor(m, ff, 0, z0, math.Min(0.3, W*0.32), math.Min(0.48, (H-z0)*0.55), st)
	for _, d := range []float64{-1, 1} {
		hwiButtress(m, ff, d*(W/2-0.02), z0, (H-z0)*1.02, 0.12, 0.07, st.Wall.Scale(0.95), st.Wall)
		hwiSpire(m, ff.P(d*(W/2-0.02), 0.06, H+0.02), 0.04, 0.26, 6, st.Wall)
	}
}

func xwgSTower(m *Mesh, x, y, z0, w, h, sp float64, st xwgBSty, i int) {
	W := WorldFrame()
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(x, y, 0), secOctC(w+0.05, w+0.05, 0.03), z0, z0+0.08, 0.012, st.Wall.Scale(0.88), st.Wall)
	m.ExtrudeZ(W.At(x, y, 0), secOctC(w, w, 0.03), z0, h, 0.015, st.Wall, st.Wall.Scale(1.04))
	exu := math.Min(0.42, (h-z0)*0.24)
	for k, fr := range []Frame{xwgWX(x, y, w), xwgWY(x, y, w)} {
		hwiWindow(m, fr, 0, h-exu-0.16, w*0.24, exu, st.Wall, st.Glass[(i+k)%3], true)
		if h-z0 > 1 {
			hwiWindow(m, fr, 0, z0+(h-z0)*0.3, w*0.17, exu*0.55, st.Wall, st.Glass[(i+k+1)%3], false)
		}
		m.Groove(fr.P(-w/2, 0.001, h-exu-0.24), fr.P(w/2, 0.001, h-exu-0.24), fr.Y, 0.012, st.Wall.Scale(0.55))
		for _, d := range []float64{-1, 1} {
			hwiButtress(m, fr, d*w*0.44, z0, (h-z0)*0.5, 0.06, 0.05, st.Wall.Scale(0.95), st.Wall)
		}
	}
	m.SetMat(MatMetal)
	m.ExtrudeZ(W.At(x, y, 0), secOctC(w*1.1, w*1.1, 0.05), h, h+0.045, 0.01, st.Trim.Scale(0.75), st.Trim)
	m.SetMat(MatMarble)
	for _, a := range []float64{-1, 1} {
		for _, b := range []float64{-1, 1} {
			hwiSpire(m, v3(x+a*w*0.44, y+b*w*0.44, h+0.045), w*0.09, w*0.55, 6, st.Wall)
		}
	}
	if sp > 0 {
		m.SetMat(MatTile)
		m.LatheAxis(v3(x, y, h+0.045), v3(0, 0, 1), sp, [][2]float64{{0, w * 0.38}, {0.06, w * 0.4}, {0.1, w * 0.33}, {1, 0}}, 8, st.Roof, true)
		m.SetMat(MatMetal)
		hwiFleurTop(m, v3(x, y, h+0.045+sp), 0.05, st.Trim)
	}
}

func xwgBrazier(m *Mesh, p V3, h float64, gold RGB) {
	old := m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, h * 0.2}, {0.15, h * 0.1}, {0.8, h * 0.1}, {0.9, h * 0.26}, {1, h * 0.3}}, 10, gold.Scale(0.8), true)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xffa040), p.Add(v3(0, 0, h*1.18)), h*0.24)
	m.GlowDot(hexc(0xffe090), p.Add(v3(0, 0, h*1.1)), h*0.13)
	m.SetMat(old)
}

func xwgGTower(m *Mesh, tx, ty, z0, tw, th float64, st xwgBSty, age int) {
	W := WorldFrame()
	conc := st.Conc
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(tx, ty, 0), secOctC(tw, tw, tw*0.14), z0, th, 0.02, conc.Scale(0.92), conc)
	for face, tf := range []Frame{xwgWX(tx, ty, tw), xwgWY(tx, ty, tw)} {
		for _, z := range []float64{z0 + (th-z0)*0.35, th - 0.3} {
			m.SetMat(MatFlat)
			m.BevelBox(xwgFr(tf, 0, 0.008, z+0.04), tw*0.24, 0.01, 0.03, 0.005, st.Dark, st.Dark)
			m.Glow(st.Win, tf.P(-tw*0.19, 0.019, z+0.02), tf.P(tw*0.19, 0.019, z+0.02), tf.P(tw*0.19, 0.019, z+0.06), tf.P(-tw*0.19, 0.019, z+0.06))
		}
		m.SetMat(MatCut)
		m.Groove(tf.P(-tw/2, 0.001, (z0+th)*0.5), tf.P(tw/2, 0.001, (z0+th)*0.5), tf.Y, 0.012, st.Dark)
		if face == 1 {
			xwgHazard(m, tf, -tw/2+tw*0.14, tw/2-tw*0.14, z0+0.04, z0+0.12, 0.002)
		}
	}
	m.SetMat(MatPaint)
	cab := W.At(tx, ty, th)
	m.ExtrudeZ(cab, secOctC(tw*1.25, tw*1.25, tw*0.2), 0, 0.2, 0.015, st.Roof, st.Roof)
	m.SetMat(MatFlat)
	for _, q := range [][2]float64{{1, 0}, {0, 1}} {
		side := v3(-q[1], q[0], 0)
		p := cab.P(q[0]*tw*0.626, q[1]*tw*0.626, 0.1)
		m.Glow(st.Win, p.Add(side.Mul(-tw*0.36)).Add(v3(0, 0, -0.04)), p.Add(side.Mul(tw*0.36)).Add(v3(0, 0, -0.04)), p.Add(side.Mul(tw*0.36)).Add(v3(0, 0, 0.04)), p.Add(side.Mul(-tw*0.36)).Add(v3(0, 0, 0.04)))
	}
	m.SetMat(MatPaint)
	m.ExtrudeZ(cab, secOctC(tw*1.4, tw*1.4, tw*0.22), 0.2, 0.24, 0.012, st.Dark, st.Roof.Scale(0.9))
	ah := 0.4 + 0.1*float64(age)
	xwgAntenna(m, cab.P(-tw*0.25, -tw*0.25, 0.24), ah)
	xwgLamp(m, cab.P(tw*0.6, tw*0.3, 0.27), v3(1, 0.3, -0.3))
	if age >= 1 {
		xwgDish(m, cab.P(tw*0.2, tw*0.25, 0.24), v3(0.5, 0.5, 0.7), 0.09)
	}
}

func xwgAntenna(m *Mesh, p V3, h float64) {
	old := m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.008, 5, hwiGun)
	for i := 1; i <= 2; i++ {
		z := h * (0.35 + 0.25*float64(i))
		m.Tube(p.Add(v3(0, -0.05, z)), p.Add(v3(0, 0.05, z)), 0.004, 4, hwiGun)
	}
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xff3020), p.Add(v3(0, 0, h+0.01)), 0.018)
	m.SetMat(old)
}

func xwgDish(m *Mesh, p V3, dir V3, r float64) {
	old := m.SetMat(MatMetal)
	q := p.Add(v3(0, 0, r*0.9))
	m.Tube(p, q, r*0.1, 6, hwiGun)
	d := dir.Norm()
	m.LatheAxis(q, d, r*0.45, [][2]float64{{0, r * 0.1}, {0.4, r * 0.55}, {1, r}}, 12, hexc(0xb8b8b0), true)
	m.Tube(q, q.Add(d.Mul(r*0.9)), r*0.04, 4, hwiGun)
	m.SetMat(old)
}

func xwgLamp(m *Mesh, p V3, dir V3) {
	old := m.SetMat(MatMetal)
	d := dir.Norm()
	m.LatheAxis(p, d, 0.06, [][2]float64{{0, 0.03}, {1, 0.04}}, 10, hwiGun, true)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xfff4d0), p.Add(d.Mul(0.062)), 0.028)
	m.SetMat(old)
}

func xwgPad(m *Mesh, cx, cy, z, r float64, st xwgBSty) {
	W := WorldFrame()
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(2*r, 2*r, r*0.58), z-0.04, z+0.04, 0.02, st.Conc.Scale(0.8), st.Conc.Scale(0.92))
	z += 0.041
	m.SetMat(MatFlat)
	ring := func(r0, r1 float64, n int, cols []RGB) {
		for i := 0; i < n; i++ {
			a0, a1 := float64(i)/float64(n)*2*math.Pi, float64(i+1)/float64(n)*2*math.Pi
			m.Face(cols[i%len(cols)], v3(cx+math.Cos(a0)*r0, cy+math.Sin(a0)*r0, z), v3(cx+math.Cos(a1)*r0, cy+math.Sin(a1)*r0, z), v3(cx+math.Cos(a1)*r1, cy+math.Sin(a1)*r1, z), v3(cx+math.Cos(a0)*r1, cy+math.Sin(a0)*r1, z))
		}
	}
	ring(r*0.72, r*0.8, 24, []RGB{hexc(0xe0b020), hexc(0x1a1a1a)})
	ring(r*0.3, r*0.36, 16, []RGB{hexc(0xe8e4d8)})
	mark := st.Trim
	if !st.Sis {
		mark = hexc(0xe8e4d8)
	}
	if st.Sis {
		m.Face(mark, v3(cx-0.03, cy-0.18*r, z), v3(cx+0.03, cy-0.18*r, z), v3(cx+0.03, cy+0.18*r, z), v3(cx-0.03, cy+0.18*r, z))
		m.Face(mark, v3(cx-0.18*r, cy-0.03, z), v3(cx+0.18*r, cy-0.03, z), v3(cx+0.18*r, cy+0.03, z), v3(cx-0.18*r, cy+0.03, z))
	} else {
		for _, d := range []float64{-1, 1} {
			m.Face(mark, v3(cx-0.16*r, cy+d*0.12*r-0.02, z), v3(cx+0.16*r, cy+d*0.12*r-0.02, z), v3(cx+0.16*r, cy+d*0.12*r+0.02, z), v3(cx-0.16*r, cy+d*0.12*r+0.02, z))
		}
		m.Face(mark, v3(cx-0.02, cy-0.12*r, z), v3(cx+0.02, cy-0.12*r, z), v3(cx+0.02, cy+0.12*r, z), v3(cx-0.02, cy+0.12*r, z))
	}
	for i := 0; i < 8; i++ {
		a := (float64(i) + 0.5) / 8 * 2 * math.Pi
		m.GlowDot(hexc(0x80ff80).Mix(hexc(0xffd070), float64(i%2)), v3(cx+math.Cos(a)*r*0.88, cy+math.Sin(a)*r*0.88, z+0.01), 0.025)
	}
}

func xwgTank(m *Mesh, p V3, r, h float64, col, band RGB) {
	old := m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r}, {0.84, r}, {0.94, r * 0.75}, {1, r * 0.25}}, 12, col, true)
	for _, t := range []float64{0.18, 0.6} {
		m.LatheAxis(p.Add(v3(0, 0, h*t)), v3(0, 0, 1), 0.035, [][2]float64{{0, r * 1.05}, {1, r * 1.05}}, 12, band, false)
	}
	m.SetMat(old)
}

func xwgStack(m *Mesh, p V3, r, h float64, col RGB, glow bool) {
	old := m.SetMat(MatMetal)
	m.LatheAxis(p, v3(0, 0, 1), h, [][2]float64{{0, r * 1.25}, {0.1, r}, {0.92, r * 0.92}, {0.94, r * 1.15}, {1, r * 1.1}}, 10, col, false)
	for _, t := range []float64{0.35, 0.65} {
		m.LatheAxis(p.Add(v3(0, 0, h*t)), v3(0, 0, 1), 0.03, [][2]float64{{0, r * 1.02}, {1, r * 1.02}}, 10, col.Scale(0.75), false)
	}
	m.SetMat(MatFlat)
	m.LatheAxis(p.Add(v3(0, 0, h*0.97)), v3(0, 0, 1), 0.001, [][2]float64{{0, r * 0.9}, {1, r * 0.9}}, 10, hexc(0x1a1a1a), true)
	if glow {
		m.GlowDot(hexc(0xff8030), p.Add(v3(0, 0, h*0.99)), r*0.6)
	}
	m.SetMat(old)
}

func xwgCrates(m *Mesh, p V3, yaw float64, col RGB) {
	old := m.SetMat(MatPaint)
	f := WorldFrame().At(p.X, p.Y, p.Z).Yaw(yaw)
	for i, q := range [][4]float64{{0, 0, 0.05, 0.07}, {0.15, 0.01, 0.05, 0.06}, {0.07, 0, 0.15, 0.06}, {0.02, 0.13, 0.045, 0.05}} {
		k := 1 - 0.07*float64(i%3)
		m.BevelBox(f.At(q[0], q[1], q[2]), q[3], q[3]*0.8, 0.045, 0.01, col.Scale(0.85*k), col.Scale(k))
		m.Groove(f.P(q[0]-q[3], q[1]-q[3]*0.8-0.001, q[2]), f.P(q[0]+q[3], q[1]-q[3]*0.8-0.001, q[2]), v3(0, -1, 0), 0.008, col.Scale(0.5))
	}
	m.SetMat(old)
}

func xwgBarrels(m *Mesh, p, dir V3, n int, cols []RGB) {
	old := m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		q := p.Add(dir.Mul(float64(i) * 0.1))
		m.LatheAxis(q, v3(0, 0, 1), 0.13, [][2]float64{{0, 0.044}, {0.1, 0.047}, {0.5, 0.047}, {0.9, 0.047}, {1, 0.044}}, 10, cols[i%len(cols)], true)
	}
	m.SetMat(old)
}

func xwgPipe(m *Mesh, pts []V3, r float64, col RGB) {
	old := m.SetMat(MatMetal)
	for i := 0; i+1 < len(pts); i++ {
		m.Tube(pts[i], pts[i+1], r, 8, col)
		if i > 0 {
			m.Sphere(pts[i].X, pts[i].Y, pts[i].Z, r*1.25, 6, col.Scale(0.85))
		}
	}
	m.SetMat(old)
}

func xwgFlag(m *Mesh, p V3, h float64, pc, trim RGB) {
	old := m.SetMat(MatMetal)
	m.Tube(p, p.Add(v3(0, 0, h)), 0.012, 6, hwiGun)
	m.Sphere(p.X, p.Y, p.Z+h+0.01, 0.02, 6, hwiBrass)
	hwiBanner(m, Frame{p.Add(v3(0, -h*0.15, h*0.95)), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, h*0.27, h*0.46, pc, trim)
	m.SetMat(old)
}

func xwgGVent(m *Mesh, p V3, w float64, st xwgBSty) {
	old := m.SetMat(MatPaint)
	f := WorldFrame().At(p.X, p.Y, p.Z+w*0.4)
	m.BevelBox(f, w, w*0.7, w*0.4, w*0.12, st.Dark, st.Wall.Scale(0.85))
	m.SetMat(MatGrate)
	m.Face(hexc(0x2a2a26), f.P(w*1.002, -w*0.55, -w*0.25), f.P(w*1.002, w*0.55, -w*0.25), f.P(w*1.002, w*0.55, w*0.3), f.P(w*1.002, -w*0.55, w*0.3))
	m.Face(hexc(0x2a2a26), f.P(w*0.8, w*0.702, -w*0.25), f.P(-w*0.8, w*0.702, -w*0.25), f.P(-w*0.8, w*0.702, w*0.3), f.P(w*0.8, w*0.702, w*0.3))
	m.SetMat(old)
}

func xwgGHangar(m *Mesh, cx, cy, L, W, H float64, st xwgBSty) {
	f := WorldFrame().At(cx, cy, 0)
	z0 := 0.08
	m.SetMat(MatPaint)
	m.ExtrudeZ(f, secOctC(L, W, 0.04), z0, H, 0.02, st.Wall, st.Wall)
	rh := W * 0.16
	g := Frame{f.P(0, 0, H), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	m.Extrude(g, [][2]float64{{-W/2 - 0.05, -0.03}, {W/2 + 0.05, -0.03}, {W/2 + 0.05, 0.02}, {0, rh}, {-W/2 - 0.05, 0.02}}, -L/2-0.04, L/2+0.04, 0.012, st.Roof, st.Roof.Scale(0.9))
	nr := v3(0, rh, W/2).Norm()
	nl := v3(0, -rh, W/2).Norm()
	nseg := int(L / 0.18)
	for i := 0; i <= nseg; i++ {
		x := cx - L/2 + L*float64(i)/float64(nseg)
		w := 0.008
		if i%3 == 0 {
			w = 0.02
		}
		m.Groove(v3(x, cy+W/2+0.05, H+0.022), v3(x, cy, H+rh+0.001), nr, w, st.Roof.Scale(0.7))
		m.Groove(v3(x, cy-W/2-0.05, H+0.022), v3(x, cy, H+rh+0.001), nl, w, st.Roof.Scale(0.7))
	}
	m.Extrude(Frame{v3(cx+L/2, cy, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-W / 2, H}, {W / 2, H}, {0, H + rh - 0.01}}, 0, 0.04, 0.008, st.Wall, st.Wall)
	fr := xwgWY(cx, cy, W)
	nb := int(math.Max(2, math.Round(L/0.5)))
	for i := 0; i <= nb; i++ {
		x := -L/2 + 0.05 + (L-0.1)*float64(i)/float64(nb)
		bf := Frame{fr.P(x, 0, 0), fr.Y, fr.X, fr.Z}
		m.SetMat(MatPaint)
		m.Extrude(bf, [][2]float64{{0, z0}, {0.16, z0}, {0.16, z0 + 0.18}, {0.07, H * 0.55}, {0.07, H - 0.08}, {0, H}}, -0.045, 0.045, 0.012, st.Wall.Scale(0.92), st.Wall)
		if i < nb {
			xwgWin(m, fr, x+(L-0.1)/float64(nb)/2, H*0.55, 0.12, 0.06, st, i)
		}
	}
	m.SetMat(MatPaint)
	exuHDRivets(m, fr.P(-L/2+0.04, 0.004, H-0.05), fr.P(L/2-0.04, 0.004, H-0.05), fr.Y, 0.08, 0.009, st.Wall.Scale(0.85))
	m.Groove(fr.P(-L/2, 0.001, z0+0.12), fr.P(L/2, 0.001, z0+0.12), fr.Y, 0.012, st.Dark)
	ff := xwgWX(cx, cy, L)
	xwgShutter(m, ff, 0, z0, W*0.62, H*0.78, st)
	m.SetMat(MatPaint)
	hwiCrest(m, xwgFr(ff, 0, 0.045, H+rh*0.45), math.Min(0.3, W*0.22), 0.025, st.Trim)
}

func xwgSkullCog(m *Mesh, fr Frame, x, z, r float64, col, bone RGB) {
	old := m.SetMat(MatMetal)
	p := fr.P(x, 0.01, z)
	m.LatheAxis(p, fr.Y, 0.025, [][2]float64{{0, r * 0.8}, {1, r * 0.8}}, 16, col, true)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		d := fr.X.Mul(math.Cos(a)).Add(fr.Z.Mul(math.Sin(a)))
		m.BevelBox(Frame{p.Add(d.Mul(r * 0.88)).Add(fr.Y.Mul(0.012)), d, fr.Y, d.Cross(fr.Y)}, r*0.14, 0.012, r*0.1, 0.004, col, col)
	}
	m.SetMat(MatPaint)
	hwiSkull(m, p.Add(fr.Y.Mul(0.03)), fr.Y, r*0.5, bone)
	m.SetMat(MatMetal)
	m.BevelBox(Frame{p.Add(fr.Y.Mul(0.045)).Add(fr.X.Mul(-r * 0.22)), fr.X, fr.Y, fr.Z}, r*0.2, 0.01, r*0.42, 0.004, hwiSteel, hwiSteel)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xff3020), p.Add(fr.Y.Mul(0.06)).Add(fr.X.Mul(-r*0.2)).Add(fr.Z.Mul(r*0.08)), r*0.1)
	m.SetMat(old)
}

func xwgFence(m *Mesh, a, b V3, col RGB) {
	old := m.SetMat(MatMetal)
	d := b.Sub(a)
	n := int(math.Max(1, math.Round(d.Len()/0.3)))
	for i := 0; i <= n; i++ {
		p := a.Add(d.Mul(float64(i) / float64(n)))
		m.Tube(p, p.Add(v3(0, 0, 0.22)), 0.012, 4, col)
	}
	for _, z := range []float64{0.09, 0.19} {
		m.Tube(a.Add(v3(0, 0, z)), b.Add(v3(0, 0, z)), 0.006, 4, col.Scale(0.85))
	}
	m.SetMat(old)
}

func xwgLattice(m *Mesh, p V3, w0, w1, h float64, n int, col RGB) {
	old := m.SetMat(MatMetal)
	corner := func(t float64, i int) V3 {
		w := (w0 + (w1-w0)*t) / 2
		a := float64(i)*math.Pi/2 + math.Pi/4
		return p.Add(v3(math.Cos(a)*w*math.Sqrt2, math.Sin(a)*w*math.Sqrt2, h*t))
	}
	for i := 0; i < 4; i++ {
		m.Tube(corner(0, i), corner(1, i), 0.014, 5, col)
	}
	for k := 1; k <= n; k++ {
		t0, t1 := float64(k-1)/float64(n), float64(k)/float64(n)
		for i := 0; i < 4; i++ {
			j := (i + 1) % 4
			m.Tube(corner(t1, i), corner(t1, j), 0.007, 4, col)
			if i < 2 {
				m.Tube(corner(t0, i), corner(t1, j), 0.005, 4, col.Scale(0.9))
			}
		}
	}
	m.SetMat(old)
}

func xwgGantry(m *Mesh, a, b V3, h float64, col RGB) {
	old := m.SetMat(MatPaint)
	for _, p := range []V3{a, b} {
		m.BevelBox(Frame{p.Add(v3(0, 0, h/2)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.035, 0.035, h/2, 0.008, col, col)
	}
	f := FrameAlong(a.Add(v3(0, 0, h)), b.Add(v3(0, 0, h)), v3(0, 0, 1))
	l := b.Sub(a).Len()
	m.BevelBox(f.At(l/2, 0, 0.03), l/2+0.05, 0.04, 0.035, 0.01, col, col)
	xwgHazard(m, Frame{f.P(0, -0.041, 0), f.X, f.Y.Mul(-1), f.Z}, 0, l, 0.0, 0.06, 0)
	m.SetMat(MatMetal)
	mid := lerp3(a, b, 0.45).Add(v3(0, 0, h))
	m.BevelBox(Frame{mid.Add(v3(0, 0, -0.02)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.05, 0.05, 0.03, 0.008, hwiGun, hwiGun)
	m.Tube(mid, mid.Add(v3(0, 0, -h*0.45)), 0.005, 4, hwiGun)
	m.Tube(mid.Add(v3(0.02, 0, 0)), mid.Add(v3(0.02, 0, -h*0.45)), 0.005, 4, hwiGun)
	m.Torus(mid.Add(v3(0.01, 0, -h*0.48)), v3(0, 1, 0), 0.03, 0.008, 8, 4, hwiSteel)
	m.SetMat(old)
}

func xwgGMechCmd(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, false)
	age := c.Age
	xwgPlinth(m, s, st)
	hx, hy, L, Wd := s*0.4, s*0.4, s*0.6, s*0.5
	H := 0.72 + 0.05*float64(age)
	xwgGHangar(m, hx, hy, L, Wd, H, st)
	bx, by := s*0.8, s*0.82
	xwgBlock(m, bx, by, 0.5, 0.4, 0.08, 0.62, st)
	fr := xwgWY(bx, by, 0.4)
	xwgWin(m, fr, -0.1, 0.36, 0.14, 0.07, st, 0)
	xwgDoor(m, xwgWX(bx, by, 0.5), 0, 0.08, 0.16, 0.3, st)
	xwgAntenna(m, v3(bx-0.12, by-0.1, 0.67), 0.55+0.1*float64(age))
	xwgGantry(m, v3(s*0.86, s*0.12, 0.08), v3(s*0.86, s*0.56, 0.08), 1.1, st.Wall.Scale(0.9))
	xwgSub(m, func(sm *Mesh) {
		xwgSentinel(sm, &SFCtx{PC: c.PC}, hwiIGVeh, hwiIGCream, false)
	}, func(p V3) V3 {
		return v3(s*0.86+p.X*0.48, s*0.34+p.Y*0.48, 0.08+p.Z*0.48)
	})
	m.SetMat(MatFlat)
	m.Face(hexc(0x55554c), v3(hx+L/2, hy-Wd*0.35, 0.081), v3(s*0.97, hy-Wd*0.35, 0.081), v3(s*0.97, hy+Wd*0.35, 0.081), v3(hx+L/2, hy+Wd*0.35, 0.081))
	xwgBarrels(m, v3(s*0.12, s*0.82, 0.08), v3(1, 0, 0), 3, []RGB{hexc(0x6a3a2a), st.Roof, hexc(0x6a3a2a)})
	xwgCrates(m, v3(s*0.5, s*0.82, 0.08), 0.2, st.Roof)
	xwgFlag(m, v3(s*0.95, s*0.95, 0.08), 0.85, c.PC, hwiIGCream)
	if age >= 1 {
		xwgGVent(m, v3(hx-L*0.2, hy+Wd*0.18, H+Wd*0.08), 0.07, st)
		xwgGVent(m, v3(hx+L*0.1, hy+Wd*0.18, H+Wd*0.08), 0.07, st)
	}
	if age >= 2 {
		xwgDish(m, v3(hx-L*0.3, hy-Wd*0.15, H+Wd*0.1), v3(0.6, 0.4, 0.7), 0.14)
	}
	if age >= 3 {
		ep := v3(s*0.12, s*0.12, 0.08)
		m.SetMat(MatPaint)
		m.LatheAxis(ep, v3(0, 0, 1), 0.1, [][2]float64{{0, 0.16}, {1, 0.14}}, 12, hexc(0x9a8a62), true)
		hwiHeavyAutogunPost(m, ep.Add(v3(0, 0, 0.1)))
	}
}

func xwgGTankDepot(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, false)
	age := c.Age
	xwgPlinth(m, s, st)
	hx, hy, L, Wd := s*0.4, s*0.44, s*0.62, s*0.56
	H := 0.95 + 0.05*float64(age)
	xwgGHangar(m, hx, hy, L, Wd, H, st)
	xwgGTower(m, s*0.84, s*0.13, 0.08, 0.34, 1.35+0.15*float64(age), st, age)
	m.SetMat(MatFlat)
	x0 := hx + L/2
	m.Face(hexc(0x5a5a50), v3(x0, hy-Wd*0.32, 0.081), v3(s*0.98, hy-Wd*0.36, 0.081), v3(s*0.98, hy+Wd*0.36, 0.081), v3(x0, hy+Wd*0.32, 0.081))
	for _, d := range []float64{-1, 1} {
		for i := 0; i < 8; i++ {
			x := x0 + 0.06 + float64(i)*0.1
			if x > s*0.95 {
				break
			}
			y := hy + d*Wd*0.2
			m.Face(hexc(0x3c3c36), v3(x, y-0.06, 0.083), v3(x+0.04, y-0.06, 0.083), v3(x+0.04, y+0.06, 0.083), v3(x, y+0.06, 0.083))
		}
	}
	xwgTank(m, v3(s*0.12, s*0.86, 0.08), 0.16, 0.6, st.Roof.Scale(0.9), st.Dark)
	xwgTank(m, v3(s*0.33, s*0.88, 0.08), 0.13, 0.5, st.Roof.Scale(0.9), st.Dark)
	xwgPipe(m, []V3{v3(s*0.12, s*0.86, 0.5), v3(s*0.12, hy+Wd/2+0.02, 0.5), v3(hx-L*0.3, hy+Wd/2+0.02, 0.5)}, 0.025, hwiSteel.Scale(0.8))
	xwgCrates(m, v3(s*0.62, s*0.86, 0.08), -0.2, st.Roof)
	xwgBarrels(m, v3(s*0.8, s*0.9, 0.08), v3(1, 0, 0), 2, []RGB{hexc(0x6a3a2a)})
	xwgFlag(m, v3(s*0.95, s*0.95, 0.08), 1.0, c.PC, hwiIGCream)
	if age >= 1 {
		for _, t := range []float64{-0.25, 0.05, 0.3} {
			xwgGVent(m, v3(hx+L*t, hy-Wd*0.2, H+Wd*0.06), 0.08, st)
		}
	}
	if age >= 2 {
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			m.BevelBox(WorldFrame().At(hx, hy+d*Wd*0.3, H+Wd*0.06+0.06), L*0.48, 0.02, 0.02, 0.006, st.Dark, st.Dark)
		}
		m.BevelBox(WorldFrame().At(hx+L*0.1, hy, H+Wd*0.06+0.1), 0.05, Wd*0.34, 0.03, 0.008, hexc(0xc8a040), hexc(0xc8a040))
	}
}

func xwgGAirbase(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, false)
	age := c.Age
	xwgPlinth(m, s, st)
	xwgPad(m, s*0.6, s*0.56, 0.12, s*0.33, st)
	tp := v3(s*0.17, s*0.18, 0.08)
	th := 2.3 + 0.2*float64(age)
	m.SetMat(MatCut)
	m.ExtrudeZ(WorldFrame().At(tp.X, tp.Y, 0), secOctC(0.5, 0.5, 0.1), 0.08, 0.2, 0.02, st.Conc.Scale(0.9), st.Conc)
	xwgLattice(m, tp.Add(v3(0, 0, 0.12)), 0.4, 0.12, th, 6, st.Wall.Scale(0.85))
	m.SetMat(MatPaint)
	m.BevelBox(WorldFrame().At(tp.X, tp.Y, 0.2+th*0.62), 0.14, 0.14, 0.06, 0.015, st.Roof, st.Roof)
	xwgDish(m, tp.Add(v3(0.1, 0.1, 0.2+th*0.62)), v3(0.7, 0.6, 0.4), 0.16)
	if age >= 1 {
		xwgDish(m, tp.Add(v3(0.05, -0.08, 0.2+th*0.38)), v3(0.8, -0.2, 0.5), 0.12)
	}
	xwgAntenna(m, tp.Add(v3(0, 0, 0.12+th)), 0.45)
	bx, by := s*0.2, s*0.72
	xwgBlock(m, bx, by, 0.55, 0.62, 0.08, 0.6, st)
	xwgWin(m, xwgWX(bx, by, 0.55), -0.12, 0.36, 0.16, 0.08, st, 0)
	xwgWin(m, xwgWX(bx, by, 0.55), 0.12, 0.36, 0.16, 0.08, st, 1)
	xwgDoor(m, xwgWY(bx, by, 0.62), 0, 0.08, 0.16, 0.3, st)
	xwgLamp(m, v3(bx+0.25, by+0.2, 0.7), v3(1, 0.2, -0.2))
	xwgTank(m, v3(s*0.1, s*0.42, 0.08), 0.12, 0.42, st.Roof.Scale(0.9), st.Dark)
	xwgPipe(m, []V3{v3(s*0.1, s*0.42, 0.3), v3(s*0.3, s*0.42, 0.3), v3(s*0.3, s*0.42, 0.1)}, 0.018, hwiSteel.Scale(0.8))
	for _, q := range [][2]float64{{0.95, 0.2}, {0.95, 0.92}, {0.3, 0.95}} {
		p := v3(s*q[0], s*q[1], 0.08)
		m.SetMat(MatMetal)
		m.Tube(p, p.Add(v3(0, 0, 0.5)), 0.012, 5, hwiGun)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xfff4d0), p.Add(v3(0, 0, 0.52)), 0.03)
	}
	xwgFlag(m, v3(s*0.42, s*0.08, 0.08), 0.8, c.PC, hwiIGCream)
}

func xwgGRegHQ(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, false)
	age := float64(c.Age)
	W := WorldFrame()
	xwgPlinth(m, s, st)
	cx, cy := s*0.47, s*0.47
	L1 := s * 0.78
	H1 := 0.62
	xwgBlock(m, cx, cy, L1, L1, 0.08, H1, st)
	f1x, f1y := xwgWX(cx, cy, L1), xwgWY(cx, cy, L1)
	for i, x := range []float64{-0.9, -0.55, 0.55, 0.9} {
		xwgWin(m, f1x, x, 0.36, 0.1, 0.07, st, i)
		xwgWin(m, f1y, x, 0.36, 0.1, 0.07, st, i)
	}
	xwgDoor(m, f1x, 0, 0.08, 0.36, 0.38, st)
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		m.BevelBox(xwgFr(f1x, 0, 0.1+0.06*float64(3-i), 0.08+0.025*float64(i)), 0.3, 0.05, 0.0125+0.0125*float64(i)*0, 0.005, st.Conc, st.Conc.Scale(1.04))
	}
	L2 := s * 0.5
	H2 := H1 + 0.7
	xwgBlock(m, cx-0.1, cy-0.1, L2, L2, H1+0.05, H2, st)
	f2x, f2y := xwgWX(cx-0.1, cy-0.1, L2), xwgWY(cx-0.1, cy-0.1, L2)
	for i, x := range []float64{-0.5, -0.25, 0.25, 0.5} {
		xwgWin(m, f2x, x, H1+0.32, 0.08, 0.16, st, i)
		xwgWin(m, f2y, x, H1+0.32, 0.08, 0.16, st, i)
	}
	m.SetMat(MatPaint)
	hwiBanner(m, xwgFr(f2x, -0.0, 0.03, H2-0.06), 0.18, 0.5, c.PC, hwiIGCream)
	hwiBanner(m, xwgFr(f2y, 0.0, 0.03, H2-0.06), 0.18, 0.5, c.PC, hwiIGCream)
	tx, ty := cx-0.25, cy-0.25
	tw := 0.6
	TH := H2 + 1.0 + 0.2*age
	m.SetMat(MatPaint)
	m.ExtrudeZ(W.At(tx, ty, 0), secOctC(tw, tw, tw*0.28), H2, TH, 0.02, st.Wall.Scale(1.02), st.Wall)
	for k, tf := range []Frame{xwgWX(tx, ty, tw), xwgWY(tx, ty, tw)} {
		xwgWin(m, tf, 0, TH-0.42, 0.14, 0.2, st, k)
		m.Groove(tf.P(-tw*0.36, 0.001, TH-0.5), tf.P(tw*0.36, 0.001, TH-0.5), tf.Y, 0.012, st.Dark)
	}
	hwiCrest(m, xwgFr(xwgWX(tx, ty, tw), 0, 0.04, H2+0.3), 0.32, 0.025, st.Trim)
	hwiCrenels(m, W.At(tx, ty, 0), secOctC(tw+0.06, tw+0.06, tw*0.3), TH, 2, 0.035, st.Wall, st.Wall.Scale(1.05))
	m.ExtrudeZ(W.At(tx, ty, 0), secOctC(tw+0.06, tw+0.06, tw*0.3), TH-0.04, TH+0.01, 0.01, st.Dark, st.Wall.Scale(0.9))
	xwgAntenna(m, v3(tx-0.1, ty-0.1, TH+0.01), 0.8+0.1*age)
	xwgDish(m, v3(tx+0.12, ty+0.1, TH+0.01), v3(0.6, 0.6, 0.6), 0.16)
	xwgLamp(m, v3(tx+0.3, ty, TH+0.1), v3(1, 0, -0.3))
	for i, q := range [][2]float64{{0.28, -0.05}, {0.28, 0.22}, {-0.05, 0.28}, {0.22, 0.28}} {
		p := v3(cx+q[0]*s*0.6+0.12, cy+q[1]*s*0.6+0.12, H1+0.05)
		if i >= 2 {
			p = v3(cx+q[0]*s*0.6+0.12, cy+q[1]*s*0.6+0.12, H1+0.05)
		}
		m.SetMat(MatFlat)
		m.LatheAxis(p, v3(0, 0, 1), 0.02, [][2]float64{{0, 0.15}, {1, 0.15}}, 12, hexc(0xe0b020), true)
		m.SetMat(MatMetal)
		m.LatheAxis(p.Add(v3(0, 0, 0.02)), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.12}, {0.6, 0.11}, {1, 0.06}}, 12, st.Dark.Scale(1.3), true)
	}
	if c.Age >= 1 {
		for _, q := range [][2]float64{{0.5, -0.5}, {-0.5, 0.5}} {
			p := v3(cx+q[0]*L1*0.9, cy+q[1]*L1*0.9, H1+0.05)
			exuHDSandbags(m, p.Add(v3(-0.12, -0.12, 0)), p.Add(v3(0.12, 0.12, 0)), 2, hexc(0x9a8a62))
			hwiHeavyAutogunPost(m, p.Add(v3(0, 0, 0.12)))
		}
	}
	xwgFlag(m, v3(s*0.95, s*0.08, 0.08), 1.0, c.PC, hwiIGCream)
	xwgFlag(m, v3(s*0.08, s*0.95, 0.08), 1.0, c.PC, hwiIGCream)
}

func xwgGMars(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, false)
	st.Roof = hexc(0x6e2622)
	age := c.Age
	xwgPlinth(m, s, st)
	hx, hy, L, Wd := s*0.42, s*0.42, s*0.7, s*0.6
	H := 1.0 + 0.05*float64(age)
	xwgGHangar(m, hx, hy, L, Wd, H, st)
	ff := xwgWX(hx, hy, L)
	xwgSkullCog(m, ff, Wd*0.33, H+0.12, 0.16, hexc(0xb0a080), hwiBone)
	xwgSkullCog(m, ff, -Wd*0.33, H+0.12, 0.16, hexc(0xb0a080), hwiBone)
	n := 2 + int(math.Min(2, float64(age)))
	for i := 0; i < n; i++ {
		xwgStack(m, v3(hx-L*0.42, hy-Wd*0.3+float64(i)*Wd*0.6/float64(n-1), 0.08), 0.08, H+0.9+0.15*float64(i%2), hexc(0x5a5048), true)
	}
	for i := 0; i < 3; i++ {
		z := 0.3 + 0.08*float64(i)
		xwgPipe(m, []V3{v3(hx-L*0.42, hy+Wd/2+0.06, z), v3(hx+L*0.3, hy+Wd/2+0.06, z), v3(hx+L*0.3, hy+Wd/2+0.06+0.2*float64(i+1), z)}, 0.02, []RGB{hexc(0x8a6a4a), hwiSteel.Scale(0.8), hexc(0x8a2a20)}[i])
	}
	xwgGantry(m, v3(s*0.88, s*0.06, 0.08), v3(s*0.88, s*0.5, 0.08), 1.25, hexc(0x8a2a20))
	m.SetMat(MatMetal)
	xwgTrackSeg(m, v3(s*0.86, s*0.3, 0.08), 0.5)
	xwgCrates(m, v3(s*0.75, s*0.88, 0.08), 0.1, st.Wall)
	xwgFlag(m, v3(s*0.95, s*0.95, 0.08), 1.0, c.PC, hexc(0x8a2a20))
}

func xwgTrackSeg(m *Mesh, p V3, l float64) {
	old := m.SetMat(MatMetal)
	n := int(l / 0.06)
	for i := 0; i < n; i++ {
		x := p.X - l/2 + (float64(i)+0.5)*l/float64(n)
		m.BevelBox(WorldFrame().At(x, p.Y, p.Z+0.02), l/float64(n)*0.42, 0.11, 0.02, 0.005, hwiGun, hwiGun.Scale(1.2))
	}
	m.SetMat(old)
}

func xwgGGiantBunker(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, false)
	age := c.Age
	W := WorldFrame()
	xwgPlinth(m, s, st)
	xwgBlock(m, s*0.14, s*0.5, s*0.2, s*0.9, 0.08, 1.15, st)
	xwgBlock(m, s*0.55, s*0.13, s*0.66, s*0.2, 0.08, 1.0, st)
	fx := xwgWX(s*0.14, s*0.5, s*0.2)
	for i, y := range []float64{-1.2, -0.6, 0.6, 1.2} {
		xwgWin(m, fx, y, 0.6, 0.14, 0.08, st, i)
	}
	fy := xwgWY(s*0.55, s*0.13, s*0.2)
	for i, x := range []float64{-0.9, -0.3, 0.3, 0.9} {
		xwgWin(m, fy, x, 0.55, 0.14, 0.08, st, i)
	}
	tcx, tcy := s*0.56, s*0.56
	k := 3.0
	col, trim := xwgTiCol, xwgTiTrim
	xwgSub(m, func(sm *Mesh) {
		for _, d := range []float64{-1, 1} {
			xwgTiLeg(sm, v3(0, d*0.12, 0.5), 0, 1.04, 1, col, trim, c.PC)
		}
		sm.SetMat(MatPaint)
		sm.BevelBox(WorldFrame().At(0, 0, 0.53), 0.11, 0.17, 0.06, 0.015, col.Scale(0.7), col)
		sm.LatheAxis(v3(0, 0, 0.58), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.1}, {1, 0.09}}, 14, hwiJoint, true)
		sm.SetMat(MatMetal)
		for _, a := range [][2]float64{{-0.15, -0.18}, {0.12, -0.18}, {-0.15, 0.18}, {0.12, 0.18}} {
			sm.Tube(v3(a[0], a[1], 0.63), v3(a[0], a[1], 0.9), 0.012, 5, hwiSteel)
		}
		for _, z := range []float64{0.72, 0.88} {
			sm.Tube(v3(-0.15, -0.18, z), v3(0.12, -0.18, z), 0.008, 4, hwiSteel)
			sm.Tube(v3(-0.15, 0.18, z), v3(0.12, 0.18, z), 0.008, 4, hwiSteel)
			sm.Tube(v3(0.12, -0.18, z), v3(0.12, 0.18, z), 0.008, 4, hwiSteel)
		}
		sm.SetMat(MatPaint)
		sm.BevelBox(WorldFrame().At(0.14, 0, 0.72), 0.02, 0.14, 0.08, 0.008, col, col)
		exuICrestX(sm, v3(0.165, 0, 0.74), 0.1, trim)
		sm.SetMat(MatMetal)
		sm.LatheAxis(v3(-0.03, 0, 0.66), v3(0, 0, 1), 0.08, [][2]float64{{0, 0.07}, {1, 0.07}}, 10, hexc(0x404850), true)
		sm.SetMat(MatFlat)
		sm.GlowDot(hexc(0x80c0ff), v3(-0.03, 0, 0.75), 0.03)
	}, func(p V3) V3 {
		return v3(tcx+p.X*k, tcy+p.Y*k, 0.08+p.Z*k)
	})
	sh := 3.1 + 0.15*float64(age)
	m.SetMat(MatPaint)
	pts := [][2]float64{{tcx - 0.75, tcy - 0.85}, {tcx + 0.7, tcy - 0.85}, {tcx - 0.75, tcy + 0.85}, {tcx + 0.7, tcy + 0.85}}
	for _, q := range pts {
		m.BevelBox(W.At(q[0], q[1], 0.08+sh/2), 0.035, 0.035, sh/2, 0.008, st.Wall.Scale(0.8), st.Wall.Scale(0.8))
	}
	for i, z := range []float64{0.9, 1.7, 2.5} {
		for _, d := range []float64{-1, 1} {
			y := tcy + d*0.85
			m.BevelBox(W.At(tcx-0.02, y, z), 0.73, 0.06, 0.015, 0.005, st.Dark, hexc(0x6a6a5a))
			xwgHazard(m, hwiWallFrame(v3(tcx-0.02, y+d*0.06, 0), v3(-d, 0, 0), v3(0, d, 0)), -0.72, 0.72, z-0.015, z+0.015, 0.001)
		}
		m.SetMat(MatMetal)
		m.Tube(v3(tcx-0.75, tcy-0.85, z), v3(tcx-0.75, tcy+0.85, z), 0.012, 4, hwiGun)
		if i == 1 {
			m.SetMat(MatFlat)
			m.GlowDot(hexc(0xc0e0ff), v3(tcx+0.4, tcy-0.3, z+0.3), 0.05)
			m.GlowDot(hexc(0xffd080), v3(tcx+0.1, tcy+0.4, z+0.6), 0.04)
		}
		m.SetMat(MatPaint)
	}
	top := v3(tcx-0.75, tcy-0.85, 0.08+sh)
	m.BevelBox(W.At(tcx-0.02, tcy-0.85, 0.08+sh+0.03), 0.8, 0.05, 0.04, 0.01, hexc(0xc8a040), hexc(0xc8a040))
	m.BevelBox(W.At(tcx-0.02, tcy+0.85, 0.08+sh+0.03), 0.8, 0.05, 0.04, 0.01, hexc(0xc8a040), hexc(0xc8a040))
	m.BevelBox(W.At(tcx+0.2, tcy, 0.08+sh+0.09), 0.06, 0.92, 0.04, 0.01, hexc(0xc8a040), hexc(0xc8a040))
	m.SetMat(MatMetal)
	m.Tube(v3(tcx+0.2, tcy+0.2, 0.08+sh+0.05), v3(tcx+0.2, tcy+0.2, 2.0), 0.006, 4, hwiGun)
	_ = top
	ff := hwiWallFrame(v3(s*0.97, s*0.56, 0), v3(0, 1, 0), v3(1, 0, 0))
	m.SetMat(MatCut)
	m.Extrude(Frame{v3(s*0.92, s*0.56, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.25, 0.08}, {0.2, 0.08}, {-0.25, 0.14}}, -0.75, 0.75, 0.01, st.Conc.Scale(0.9), st.Conc)
	_ = ff
	xwgLamp(m, v3(s*0.12, s*0.12, 1.25), v3(1, 1, -0.6))
	xwgFlag(m, v3(s*0.95, s*0.05, 0.08), 1.1, c.PC, hwiIGCream)
}

func xwgDock(m *Mesh, c *SFBCtx, sis bool) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, sis)
	age := c.Age
	W := WorldFrame()
	m.SetMat(MatMetal)
	for _, q := range [][2]float64{{0.12, 0.12}, {0.5, 0.12}, {0.88, 0.12}, {0.12, 0.5}, {0.88, 0.5}, {0.12, 0.88}, {0.5, 0.88}, {0.88, 0.88}} {
		m.LatheAxis(v3(s*q[0], s*q[1], -0.3), v3(0, 0, 1), 0.4, [][2]float64{{0, 0.06}, {1, 0.06}}, 8, hexc(0x4a4a44), true)
	}
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.96, s*0.96, 0.06), 0.02, 0.12, 0.02, st.Conc.Scale(0.85), st.Conc)
	m.SetMat(MatFlat)
	for _, q := range [][4]float64{{0.03, 0.97, 0.03, 0.06}, {0.94, 0.97, 0.03, 0.97}} {
		_ = q
	}
	xwgHazard(m, xwgWX(s/2, s/2, s*0.96), -s*0.45, s*0.45, 0.07, 0.12, 0.002)
	xwgHazard(m, xwgWY(s/2, s/2, s*0.96), -s*0.45, s*0.45, 0.07, 0.12, 0.002)
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		t := 0.15 + 0.23*float64(i)
		for _, p := range []V3{v3(s*0.92, s*t, 0.12), v3(s*t, s*0.92, 0.12)} {
			m.LatheAxis(p, v3(0, 0, 1), 0.08, [][2]float64{{0, 0.035}, {0.6, 0.025}, {0.8, 0.04}, {1, 0.035}}, 8, hwiGun, true)
		}
	}
	bx, by := s*0.24, s*0.26
	if sis {
		xwgSHall(m, bx, by, 0.12, 0.8, 0.6, 0.75, 0.4, 3, st, true)
		xwgBrazier(m, v3(bx+0.5, by+0.36, 0.12), 0.22, st.Trim)
	} else {
		xwgBlock(m, bx, by, 0.8, 0.6, 0.12, 0.72, st)
		fx, fy := xwgWX(bx, by, 0.8), xwgWY(bx, by, 0.6)
		xwgDoor(m, fx, 0.0, 0.12, 0.16, 0.32, st)
		xwgWin(m, fy, -0.2, 0.42, 0.14, 0.08, st, 0)
		xwgWin(m, fy, 0.2, 0.42, 0.14, 0.08, st, 1)
		m.SetMat(MatPaint)
		hwiCrest(m, xwgFr(fx, 0, 0.03, 0.6), 0.2, 0.02, st.Trim)
		xwgAntenna(m, v3(bx-0.25, by-0.15, 0.77), 0.5)
	}
	lx, ly := s*0.12, s*0.72
	m.SetMat(xwgTernM(sis, MatMarble, MatCut))
	m.LatheAxis(v3(lx, ly, 0.12), v3(0, 0, 1), 1.5+0.1*float64(age), [][2]float64{{0, 0.16}, {1, 0.1}}, 8, st.Wall, false)
	m.SetMat(MatPaint)
	lt := 1.62 + 0.1*float64(age)
	m.LatheAxis(v3(lx, ly, lt), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.15}, {1, 0.15}}, 8, st.Dark, true)
	m.SetMat(MatFlat)
	m.LatheAxis(v3(lx, ly, lt+0.04), v3(0, 0, 1), 0.14, [][2]float64{{0, 0.08}, {1, 0.08}}, 8, hexc(0xfff0b0), false)
	m.GlowDot(hexc(0xfff0b0), v3(lx, ly, lt+0.11), 0.09)
	m.SetMat(MatPaint)
	m.LatheAxis(v3(lx, ly, lt+0.18), v3(0, 0, 1), 0.14, [][2]float64{{0, 0.12}, {1, 0.0}}, 8, xwgTernC(sis, st.Roof, st.Dark), true)
	for _, z := range []float64{0.5, 1.0} {
		m.LatheAxis(v3(lx, ly, 0.12+z), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.15 - z*0.04}, {1, 0.15 - z*0.04}}, 8, xwgTernC(sis, st.Trim, hexc(0xa02020)), false)
	}
	xwgGantry(m, v3(s*0.72, s*0.4, 0.12), v3(s*0.72, s*0.95, 0.12), 1.2, xwgTernC(sis, st.Dark, hexc(0xc8a040)))
	if age >= 2 {
		xwgGantry(m, v3(s*0.4, s*0.72, 0.12), v3(s*0.95, s*0.72, 0.12), 1.0, xwgTernC(sis, st.Dark, hexc(0xc8a040)))
	}
	xwgTank(m, v3(s*0.5, s*0.12, 0.12), 0.1, 0.4, xwgTernC(sis, st.Dark, st.Roof), st.Trim.Scale(0.8))
	xwgCrates(m, v3(s*0.55, s*0.55, 0.12), 0.3, xwgTernC(sis, hexc(0x6a4a30), st.Roof))
	xwgBarrels(m, v3(s*0.4, s*0.86, 0.12), v3(1, 0, 0), 3, []RGB{hexc(0x6a3a2a), hexc(0x3a3a3a)})
	xwgFlag(m, v3(s*0.92, s*0.08, 0.12), 0.8, c.PC, st.Trim)
}

func xwgTernC(c bool, a, b RGB) RGB {
	if c {
		return a
	}
	return b
}

func xwgTernM(c bool, a, b Mat) Mat {
	if c {
		return a
	}
	return b
}

func xwgGTactica(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, false)
	age := float64(c.Age)
	xwgPlinth(m, s, st)
	bx, by, L, Wd := s*0.4, s*0.38, s*0.56, s*0.5
	H := 0.9 + 0.05*age
	xwgBlock(m, bx, by, L, Wd, 0.08, H, st)
	fx, fy := xwgWX(bx, by, L), xwgWY(bx, by, Wd)
	m.SetMat(MatFlat)
	m.BevelBox(xwgFr(fx, 0, 0.01, H-0.25), Wd*0.36, 0.015, 0.07, 0.008, st.Dark, st.Dark)
	m.Glow(hexc(0x60ff90), fx.P(-Wd*0.33, 0.026, H-0.31), fx.P(Wd*0.33, 0.026, H-0.31), fx.P(Wd*0.33, 0.026, H-0.19), fx.P(-Wd*0.33, 0.026, H-0.19))
	for i := 0; i < 5; i++ {
		x := -Wd*0.33 + Wd*0.66*float64(i)/4
		m.Groove(fx.P(x, 0.028, H-0.31), fx.P(x, 0.028, H-0.19), fx.Y, 0.01, st.Dark)
	}
	xwgDoor(m, fx, 0, 0.08, 0.22, 0.34, st)
	m.SetMat(MatPaint)
	hwiCrest(m, xwgFr(fx, 0, 0.03, H-0.06), 0.22, 0.02, st.Trim)
	for i, x := range []float64{-0.3, 0, 0.3} {
		xwgWin(m, fy, x, 0.4, 0.14, 0.07, st, i)
	}
	for i, q := range [][2]float64{{-0.3, -0.25}, {-0.05, -0.3}, {0.2, -0.2}} {
		xwgAntenna(m, v3(bx+q[0]*L, by+q[1]*Wd, H+0.05), 0.5+0.15*float64(i)+0.1*age)
	}
	rp := v3(bx-L*0.15, by+Wd*0.15, H+0.05)
	m.SetMat(MatMetal)
	m.Tube(rp, rp.Add(v3(0, 0, 0.3)), 0.015, 6, hwiGun)
	cw := 0.6
	m.BevelBox(Frame{rp.Add(v3(0, 0, 0.32)), v3(math.Cos(cw), math.Sin(cw), 0), v3(-math.Sin(cw), math.Cos(cw), 0), v3(0, 0, 1)}, 0.24, 0.02, 0.05, 0.008, hexc(0xb8b8b0), hexc(0xb8b8b0))
	if c.Age >= 1 {
		xwgDish(m, v3(bx+L*0.25, by+Wd*0.2, H+0.05), v3(0.6, 0.6, 0.6), 0.14)
	}
	ax := bx
	ay := by + Wd/2 + 0.32
	m.SetMat(MatPaint)
	g := Frame{v3(ax, ay, 0.62), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.BevelBox(g.Pitch(0).Roll(-0.25), L*0.45, 0.34, 0.02, 0.006, c.Main, c.Main.Scale(1.05))
	m.SetMat(MatMetal)
	for _, x := range []float64{-L * 0.42, 0, L * 0.42} {
		m.Tube(v3(ax+x, ay+0.28, 0.08), v3(ax+x, ay+0.28, 0.56), 0.012, 5, hwiGun)
	}
	for i := 0; i < 2; i++ {
		rx := ax - L*0.22 + float64(i)*L*0.44
		m.SetMat(MatPlank)
		m.BevelBox(WorldFrame().At(rx, ay+0.05, 0.12), 0.16, 0.04, 0.04, 0.008, hexc(0x5a4028), hexc(0x6a4a30))
		m.SetMat(MatMetal)
		for k := 0; k < 5; k++ {
			x := rx - 0.13 + float64(k)*0.065
			m.Tube(v3(x, ay+0.05, 0.16), v3(x+0.01, ay+0.02, 0.42), 0.008, 4, hexc(0x3a3020))
		}
	}
	tp := v3(s*0.88, s*0.86, 0.08)
	m.SetMat(MatPlank)
	m.BevelBox(WorldFrame().At(tp.X, tp.Y, 0.3), 0.02, 0.11, 0.14, 0.004, hexc(0x8a7050), hexc(0x8a7050))
	m.SetMat(MatFlat)
	m.Face(hexc(0xc02020), tp.Add(v3(0.022, -0.05, 0.25)), tp.Add(v3(0.022, 0.05, 0.25)), tp.Add(v3(0.022, 0.05, 0.35)), tp.Add(v3(0.022, -0.05, 0.35)))
	cp := v3(s*0.86, s*0.18, 0.08)
	m.SetMat(MatPaint)
	m.BevelBox(WorldFrame().At(cp.X, cp.Y, 0.24), 0.08, 0.1, 0.16, 0.012, st.Dark, st.Wall)
	m.SetMat(MatFlat)
	m.Glow(hexc(0x60ff90), cp.Add(v3(0.082, -0.07, 0.24)), cp.Add(v3(0.082, 0.07, 0.24)), cp.Add(v3(0.082, 0.07, 0.36)), cp.Add(v3(0.082, -0.07, 0.36)))
	xwgFlag(m, v3(s*0.94, s*0.5, 0.08), 0.8, c.PC, hwiIGCream)
}

func xwgGDepot(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, false)
	xwgPlinth(m, s, st)
	W := WorldFrame()
	xwgGHangar(m, s*0.3, s*0.36, s*0.48, s*0.56, 0.8, st)
	cols := []RGB{hexc(0x6a7048), hexc(0x8a4a30), hexc(0x5a6068), hexc(0x9a8a5a)}
	box := func(x, y, z float64, i int, yaw float64) {
		col := cols[i%len(cols)]
		f := W.At(x, y, z+0.11).Yaw(yaw)
		m.SetMat(MatPaint)
		m.BevelBox(f, 0.24, 0.13, 0.11, 0.012, col.Scale(0.88), col)
		for _, t := range []float64{-0.16, -0.08, 0, 0.08, 0.16} {
			m.Groove(f.P(t, -0.131, -0.1), f.P(t, -0.131, 0.1), f.Y.Mul(-1), 0.008, col.Scale(0.65))
			m.Groove(f.P(t, 0.131, -0.1), f.P(t, 0.131, 0.1), f.Y, 0.008, col.Scale(0.65))
		}
		m.SetMat(MatFlat)
		m.Face(hexc(0xe0d8c0), f.P(0.241, -0.06, 0.02), f.P(0.241, 0.06, 0.02), f.P(0.241, 0.06, 0.08), f.P(0.241, -0.06, 0.08))
	}
	n := 0
	for _, q := range [][3]float64{{0.7, 0.18, 0}, {0.7, 0.3, 0}, {0.7, 0.18, 0.22}, {0.86, 0.3, 0}, {0.66, 0.82, 0}, {0.82, 0.82, 0}, {0.74, 0.82, 0.22}, {0.3, 0.84, 0}, {0.3, 0.84, 0.22}} {
		box(s*q[0], s*q[1], 0.08+q[2], n, 0)
		n++
	}
	xwgGantry(m, v3(s*0.6, s*0.06, 0.08), v3(s*0.6, s*0.94, 0.08), 1.3, hexc(0xc8a040))
	xwgHazard(m, Frame{v3(s*0.6, s*0.5, 0.081), v3(0, 1, 0), v3(0, 0, 1), v3(-1, 0, 0)}, -s*0.42, s*0.42, -0.05, 0.05, 0)
	bx, by := s*0.9, s*0.58
	xwgBlock(m, bx, by, 0.3, 0.34, 0.08, 0.5, st)
	xwgWin(m, xwgWX(bx, by, 0.3), 0, 0.28, 0.16, 0.08, st, 0)
	m.SetMat(MatCloth)
	hwiBanner(m, xwgFr(xwgWX(s*0.3, s*0.36, s*0.48), s*0.2, 0.02, 0.76), 0.16, 0.4, hexc(0x8a7a50), hwiBrass)
	xwgFlag(m, v3(s*0.95, s*0.95, 0.08), 0.9, c.PC, hwiIGCream)
}

func xwgGTelepathica(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	st.Wall = hexc(0x7a7e88)
	st.Roof = hexc(0x2a3448)
	st.Trim = hwiBrass
	psy := hexc(0x78c8ff)
	st.Glass = []RGB{psy, hexc(0x9a80ff), psy}
	age := float64(c.Age)
	xwgPlinth(m, s, st)
	hx, hy := s*0.48, s*0.46
	xwgSHall(m, hx, hy, 0.08, s*0.62, s*0.4, 1.0, 0.55, 4, st, true)
	tx, ty := s*0.2, s*0.78
	th := 2.1 + 0.2*age
	xwgSTower(m, tx, ty, 0.08, 0.5, th, 0, st, 0)
	cp := v3(tx, ty, th+0.05)
	m.SetMat(MatMetal)
	m.LatheAxis(cp, v3(0, 0, 1), 0.12, [][2]float64{{0, 0.18}, {1, 0.1}}, 8, st.Trim, true)
	m.SetMat(MatCrystal)
	ch := 0.55 + 0.1*age
	m.LatheAxis(cp.Add(v3(0, 0, 0.12)), v3(0, 0, 1), ch, [][2]float64{{0, 0.04}, {0.3, 0.1}, {1, 0}}, 6, psy, true)
	m.SetMat(MatFlat)
	m.GlowDot(psy, cp.Add(v3(0, 0, 0.12+ch*0.35)), 0.16)
	m.SetMat(MatMetal)
	m.Torus(cp.Add(v3(0, 0, 0.12+ch*0.4)), v3(0.2, 0.1, 1).Norm(), 0.22, 0.012, 16, 4, st.Trim)
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}} {
		m.Tube(v3(tx+q[0]*0.25, ty+q[1]*0.25, th+0.3), cp.Add(v3(q[0]*0.12, q[1]*0.12, 0.08)), 0.005, 4, hwiGun)
	}
	ff := xwgWX(hx, hy, s*0.62)
	for _, d := range []float64{-1, 1} {
		p := ff.P(d*s*0.16, 0.3, 0.08)
		m.SetMat(MatCut)
		m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+0.06), 0.07, 0.07, 0.06, 0.01, st.Wall.Scale(0.85), st.Wall)
		m.LatheAxis(p.Add(v3(0, 0, 0.12)), v3(0, 0, 1), 0.36, [][2]float64{{0, 0.07}, {0.6, 0.05}, {0.85, 0.04}, {1, 0.0}}, 8, st.Wall.Scale(0.9), true)
		m.Sphere(p.X+0.01, p.Y, p.Z+0.42, 0.04, 6, st.Wall.Scale(0.8))
		m.SetMat(MatFlat)
		m.GlowDot(psy, p.Add(v3(0.06, 0, 0.42)), 0.02)
		xwgBrazier(m, ff.P(d*s*0.3, 0.3, 0.08), 0.22, st.Trim)
	}
	m.SetMat(MatFlat)
	for _, d := range []float64{-1, 1} {
		m.GlowDot(psy, ff.P(d*s*0.3, 0.3, 0.08+0.26), 0.05)
	}
	xwgFlag(m, v3(s*0.94, s*0.94, 0.08), 0.8, c.PC, hwiIGCream)
}

func xwgGIndustry(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, false)
	age := float64(c.Age)
	xwgPlinth(m, s, st)
	W := WorldFrame()
	bx, by, L, Wd := s*0.42, s*0.42, s*0.62, s*0.56
	H := 0.75
	xwgBlock(m, bx, by, L, Wd, 0.08, H, st)
	nt := 4
	for i := 0; i < nt; i++ {
		x0 := bx - L/2 + L*float64(i)/float64(nt)
		x1 := x0 + L/float64(nt)
		g := Frame{v3(x0, by, H+0.05), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		m.SetMat(MatPaint)
		m.Extrude(g, [][2]float64{{0, 0}, {x1 - x0, 0}, {x1 - x0, 0.26}}, -Wd/2, Wd/2, 0.008, st.Roof, st.Roof.Scale(0.9))
		m.SetMat(MatFlat)
		m.Glow(st.Win.Scale(0.8), v3(x1+0.002, by-Wd/2+0.04, H+0.07), v3(x1+0.002, by+Wd/2-0.04, H+0.07), v3(x1+0.002, by+Wd/2-0.04, H+0.27), v3(x1+0.002, by-Wd/2+0.04, H+0.27))
	}
	fx, fy := xwgWX(bx, by, L), xwgWY(bx, by, Wd)
	m.SetMat(MatPaint)
	m.BevelBox(xwgFr(fx, 0, 0.03, 0.3), 0.24, 0.035, 0.22, 0.02, st.Dark, st.Dark)
	m.SetMat(MatFlat)
	m.Glow(hexc(0xff7020), fx.P(-0.18, 0.066, 0.1), fx.P(0.18, 0.066, 0.1), fx.P(0.18, 0.066, 0.42), fx.P(-0.18, 0.066, 0.42))
	xwgSkullCog(m, fx, Wd*0.32, H-0.25, 0.13, hexc(0xb0a080), hwiBone)
	for i, x := range []float64{-0.4, -0.15, 0.15, 0.4} {
		xwgWin(m, fy, x, 0.4, 0.12, 0.08, st, i)
	}
	for i := 0; i < 3; i++ {
		xwgStack(m, v3(bx-L*0.36+float64(i)*0.3, by-Wd*0.36, 0.08), 0.075, H+0.85+0.12*age+0.1*float64(i%2), hexc(0x5a5048), true)
	}
	a := v3(bx+L*0.2, by+Wd/2+0.45, 0.2)
	b := v3(bx+L*0.2, by+Wd/2-0.02, H-0.05)
	f := FrameAlong(a, b, v3(0, 0, 1))
	l := b.Sub(a).Len()
	m.SetMat(MatPaint)
	m.BevelBox(f.At(l/2, 0, 0), l/2, 0.07, 0.02, 0.006, st.Dark, hexc(0x3a3a34))
	m.SetMat(MatMetal)
	m.Tube(a.Add(v3(0, 0, -0.12)), a.Add(v3(0, 0, -0.02)), 0.012, 4, hwiGun)
	xwgTank(m, v3(a.X-0.25, a.Y+0.02, 0.08), 0.13, 0.4, hexc(0x8a6a4a), st.Dark)
	m.SetMat(MatRock)
	m.BevelBox(W.At(a.X+0.12, a.Y+0.05, 0.12), 0.1, 0.08, 0.04, 0.03, hexc(0x4a4440), hexc(0x5a5450))
	xwgPipe(m, []V3{v3(bx-L/2+0.1, by+Wd/2+0.05, 0.25), v3(bx+L*0.05, by+Wd/2+0.05, 0.25), v3(bx+L*0.05, by+Wd/2+0.05, H+0.1)}, 0.025, hexc(0x8a6a4a))
	xwgFlag(m, v3(s*0.94, s*0.94, 0.08), 0.8, c.PC, hwiIGCream)
}

func xwgGMagnus(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, false)
	age := float64(c.Age)
	W := WorldFrame()
	xwgPlinth(m, s, st)
	cx, cy := s*0.46, s*0.5
	tiers := []struct{ L, z0, z1 float64 }{{s * 0.84, 0.08, 0.85}, {s * 0.62, 0.9, 1.65}, {s * 0.4, 1.7, 2.3}}
	for i, t := range tiers {
		xwgBlock(m, cx, cy, t.L, t.L, t.z0, t.z1, st)
		fx, fy := xwgWX(cx, cy, t.L), xwgWY(cx, cy, t.L)
		nw := 4 - i
		for k := 0; k < nw; k++ {
			x := -t.L*0.38 + t.L*0.76*float64(k)/float64(nw-1)
			if i == 0 && math.Abs(x) < 0.5 {
				continue
			}
			xwgWin(m, fx, x, t.z0+(t.z1-t.z0)*0.45, 0.16, 0.1, st, k)
			xwgWin(m, fy, x, t.z0+(t.z1-t.z0)*0.45, 0.16, 0.1, st, k)
		}
		for _, fr := range []Frame{fx, fy} {
			if i == 2 {
				break
			}
			for _, x := range []float64{-t.L * 0.46, t.L * 0.46} {
				bf := Frame{fr.P(x, 0, 0), fr.Y, fr.X, fr.Z}
				m.SetMat(MatPaint)
				m.Extrude(bf, [][2]float64{{0, t.z0}, {0.3, t.z0}, {0.3, t.z0 + 0.2}, {0.12, t.z1 - 0.1}, {0, t.z1 + 0.05}}, -0.08, 0.08, 0.02, st.Wall.Scale(0.93), st.Wall)
			}
		}
	}
	fx0 := xwgWX(cx, cy, tiers[0].L)
	xwgDoor(m, fx0, 0, 0.08, 0.6, 0.6, st)
	m.SetMat(MatCut)
	for i := 0; i < 4; i++ {
		m.BevelBox(xwgFr(fx0, 0, 0.12+0.1*float64(4-i), 0.08+0.02*float64(i)), 0.5, 0.06, 0.02+0.02*float64(i), 0.005, st.Conc, st.Conc.Scale(1.04))
	}
	m.SetMat(MatPaint)
	hwiCrest(m, xwgFr(xwgWX(cx, cy, tiers[1].L), 0, 0.04, 1.4), 0.6, 0.035, st.Trim)
	gz := 2.35
	gp := v3(cx+0.1, cy, gz)
	m.SetMat(MatMetal)
	m.LatheAxis(gp.Add(v3(0, 0, -0.05)), v3(0, 0, 1), 0.12, [][2]float64{{0, 0.85}, {1, 0.8}}, 16, hwiJoint, true)
	m.SetMat(MatPaint)
	gf := W.At(gp.X, gp.Y, gp.Z+0.07)
	m.Extrude(gf, [][2]float64{{-0.8, 0}, {0.55, 0}, {0.7, 0.3}, {0.3, 0.75}, {-0.8, 0.75}}, -0.55, 0.55, 0.04, st.Roof, st.Roof.Scale(1.05))
	for _, d := range []float64{-1, 1} {
		m.Face(c.PC, gf.P(-0.75, d*0.551, 0.4), gf.P(0.5, d*0.551, 0.4), gf.P(0.5, d*0.551, 0.5), gf.P(-0.75, d*0.551, 0.5))
		exuHDRivets(m, gf.P(-0.75, d*0.552, 0.62), gf.P(0.25, d*0.552, 0.62), v3(0, d, 0), 0.1, 0.014, st.Roof.Scale(0.8))
		m.SetMat(MatMetal)
		m.LatheAxis(gf.P(0.2, d*0.55, 0.55), v3(0, d, 0), 0.12, [][2]float64{{0, 0.22}, {1, 0.2}}, 14, hwiJoint, true)
		m.SetMat(MatPaint)
	}
	el := 0.5 + 0.02*age
	bf := Frame{gf.P(0.2, 0, 0.55), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}.Pitch(el)
	m.SetMat(MatMetal)
	m.BevelBox(bf.At(-0.3, 0, 0), 0.45, 0.32, 0.3, 0.04, st.Roof.Scale(0.85), st.Roof)
	bl := 4.3
	m.LatheAxis(bf.P(0.1, 0, 0), bf.X, bl, [][2]float64{{0, 0.26}, {0.12, 0.24}, {0.13, 0.2}, {0.5, 0.18}, {0.88, 0.16}, {0.9, 0.22}, {0.97, 0.22}, {0.98, 0.2}, {1, 0.2}}, 12, hwiGun, true)
	for i := 0; i < 4; i++ {
		t := 0.18 + 0.18*float64(i)
		m.LatheAxis(bf.P(0.1+bl*t, 0, 0), bf.X, 0.08, [][2]float64{{0, 0.21 - 0.03*t}, {1, 0.21 - 0.03*t}}, 12, hwiGun.Scale(1.25), true)
	}
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		m.Tube(bf.P(-0.1, q[0]*0.2, q[1]*0.2), bf.P(1.0, q[0]*0.16, q[1]*0.16), 0.045, 8, hwiSteel)
	}
	m.SetMat(MatFlat)
	m.LatheAxis(bf.P(0.1+bl*0.985, 0, 0), bf.X, 0.02, [][2]float64{{0, 0.15}, {1, 0.15}}, 12, hexc(0x101010), true)
	ex, ey := cx-tiers[0].L*0.3, cy+tiers[0].L*0.42
	m.SetMat(MatCut)
	m.ExtrudeZ(W.At(ex, ey, 0), secOctC(0.5, 0.5, 0.08), 0.08, 2.6+0.1*age, 0.02, st.Conc.Scale(0.92), st.Conc)
	xwgWin(m, xwgWY(ex, ey, 0.5), 0, 1.6, 0.14, 0.2, st, 0)
	xwgWin(m, xwgWX(ex, ey, 0.5), 0, 2.0, 0.14, 0.2, st, 1)
	xwgAntenna(m, v3(ex, ey, 2.6+0.1*age), 0.8)
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		p := v3(s*0.9+float64(i%2)*0.18, s*0.12+float64(i/2)*0.18, 0.08)
		m.LatheAxis(p, v3(0, 0, 1), 0.45, [][2]float64{{0, 0.07}, {0.7, 0.07}, {0.85, 0.05}, {1, 0.0}}, 8, hwiBrass, true)
	}
	xwgFlag(m, v3(s*0.95, s*0.95, 0.08), 1.4, c.PC, hwiIGCream)
	xwgFlag(m, v3(s*0.95, s*0.35, 0.08), 1.4, c.PC, hwiIGCream)
}

func xwgGlowRing(m *Mesh, p V3, r, h float64, n int, col RGB) {
	old := m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		a0, a1 := float64(i)/float64(n)*2*math.Pi, float64(i+1)/float64(n)*2*math.Pi
		q0, q1 := v3(math.Cos(a0)*r, math.Sin(a0)*r, 0), v3(math.Cos(a1)*r, math.Sin(a1)*r, 0)
		m.Glow(col, p.Add(q0), p.Add(q1), p.Add(q1).Add(v3(0, 0, h)), p.Add(q0).Add(v3(0, 0, h)))
	}
	m.SetMat(old)
}

func xwgPlasmaGen(m *Mesh, c *SFBCtx, sis bool) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, sis)
	age := float64(c.Age)
	cx, cy := s/2, s/2
	xwgPlinth(m, s, st)
	bw := s * 0.66
	xwgBlock(m, cx, cy, bw, bw, 0.08, 0.38, st)
	plasma := hexc(0x80d0ff)
	core := xwgTernC(sis, hexc(0x2e2e34), hexc(0x4a5040))
	rr := s * 0.17
	h := 0.95 + 0.1*age
	if sis {
		h += 0.3
	}
	z := 0.42
	m.SetMat(MatMetal)
	m.LatheAxis(v3(cx, cy, 0.38), v3(0, 0, 1), 0.05, [][2]float64{{0, rr * 1.4}, {1, rr * 1.3}}, 14, core, true)
	for i := 0; i < 4; i++ {
		zz := z + h*float64(i)/4
		m.SetMat(MatMetal)
		ring := xwgTernC(sis, st.Trim, core.Scale(1.2))
		m.LatheAxis(v3(cx, cy, zz), v3(0, 0, 1), h*0.16, [][2]float64{{0, rr * 1.12}, {0.15, rr * 1.18}, {0.85, rr * 1.18}, {1, rr * 1.12}}, 14, ring, false)
		if i < 3 {
			xwgGlowRing(m, v3(cx, cy, zz+h*0.16), rr, h*0.09, 14, plasma)
			m.SetMat(MatMetal)
			m.LatheAxis(v3(cx, cy, zz+h*0.16), v3(0, 0, 1), h*0.09, [][2]float64{{0, rr * 0.96}, {1, rr * 0.96}}, 14, plasma.Scale(0.6), false)
		}
	}
	m.SetMat(MatMetal)
	top := z + h
	m.LatheAxis(v3(cx, cy, top), v3(0, 0, 1), 0.22, [][2]float64{{0, rr * 1.15}, {0.4, rr * 0.9}, {1, rr * 0.35}}, 14, core, true)
	m.SetMat(MatFlat)
	m.GlowDot(plasma, v3(cx, cy, top+0.24), 0.05)
	m.SetMat(MatPaint)
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + math.Pi/4
		d := v3(math.Cos(a), math.Sin(a), 0)
		bf := Frame{v3(cx, cy, 0).Add(d.Mul(rr * 1.05)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}
		m.Extrude(bf, [][2]float64{{0, 0.38}, {rr * 1.1, 0.38}, {rr * 0.9, 0.38 + h*0.55}, {0, top - 0.05}}, -0.025, 0.025, 0.008, st.Wall.Scale(0.9), st.Wall)
	}
	for _, d := range []V3{v3(1, 0, 0), v3(0, 1, 0)} {
		a := v3(cx, cy, z+h*0.3).Add(d.Mul(rr * 1.1))
		b := v3(cx, cy, 0.42).Add(d.Mul(bw * 0.42))
		xwgPipe(m, []V3{a, a.Add(d.Mul(0.12)), b}, 0.035, hwiSteel.Scale(0.8))
	}
	ff := xwgWX(cx, cy, bw)
	if sis {
		for _, a := range []float64{-1, 1} {
			for _, b := range []float64{-1, 1} {
				m.SetMat(MatMarble)
				hwiSpire(m, v3(cx+a*bw*0.42, cy+b*bw*0.42, 0.38), 0.05, 0.42+0.05*age, 6, st.Wall)
			}
		}
		m.SetMat(MatMetal)
		hwiFleurTop(m, v3(cx, cy, top+0.32), 0.06, st.Trim)
		hwiFleur(m, xwgFr(ff, 0, 0.02, 0.24), 0.08, 0.012, st.Trim)
		xwgBrazier(m, v3(cx+bw*0.62, cy+bw*0.62, 0.08), 0.2, st.Trim)
	} else {
		xwgHazard(m, ff, -bw*0.36, bw*0.36, 0.14, 0.22, 0.03)
		xwgHazard(m, xwgWY(cx, cy, bw), -bw*0.36, bw*0.36, 0.14, 0.22, 0.03)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff3020), v3(cx+bw*0.4, cy+bw*0.4, 0.44), 0.025)
		xwgBarrels(m, v3(cx+bw*0.6, cy-bw*0.3, 0.08), v3(0, 1, 0), 2, []RGB{hexc(0x6a3a2a)})
	}
}

func xwgListen(m *Mesh, c *SFBCtx, sis bool, v int) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, sis)
	age := float64(c.Age)
	xwgPlinth(m, s, st)
	cx, cy := s*0.44, s*0.44
	if sis {
		xwgSHall(m, cx, cy, 0.08, s*0.5, s*0.36, 0.7, 0.36, 2, st, true)
		tx, ty := cx-s*0.12, cy+s*0.34
		switch v {
		case 0:
			xwgSTower(m, tx, ty, 0.08, 0.3, 1.3+0.12*age, 0.5, st, 1)
		case 1:
			xwgSTower(m, tx, ty, 0.08, 0.3, 1.2+0.12*age, 0, st, 1)
			xwgDish(m, v3(tx, ty, 1.24+0.12*age), v3(0.6, 0.5, 0.6), 0.18)
			xwgAntenna(m, v3(tx-0.08, ty-0.08, 1.24+0.12*age), 0.4)
		default:
			xwgSTower(m, tx, ty, 0.08, 0.26, 1.0+0.1*age, 0.4, st, 2)
			xwgCrates(m, v3(s*0.8, s*0.2, 0.08), 0.3, hexc(0x6a4a30))
			xwgCart(m, v3(s*0.82, s*0.62, 0.08), hexc(0x5a3e28), hexc(0xe4ddcc))
		}
		xwgBrazier(m, v3(s*0.9, s*0.36, 0.08), 0.2, st.Trim)
		xwgBrazier(m, v3(s*0.9, s*0.56, 0.08), 0.2, st.Trim)
		xwgFlag(m, v3(s*0.92, s*0.92, 0.08), 0.7, c.PC, st.Trim)
		return
	}
	exuHDSandbags(m, v3(s*0.12, s*0.88, 0.08), v3(s*0.86, s*0.88, 0.08), 2, hexc(0x9a8a62))
	exuHDSandbags(m, v3(s*0.88, s*0.12, 0.08), v3(s*0.88, s*0.84, 0.08), 2, hexc(0x9a8a62))
	bl, bw := s*0.46, s*0.4
	xwgBlock(m, cx, cy, bl, bw, 0.08, 0.6, st)
	fx, fy := xwgWX(cx, cy, bl), xwgWY(cx, cy, bw)
	xwgDoor(m, fx, 0, 0.08, 0.16, 0.3, st)
	xwgWin(m, fy, -0.12, 0.36, 0.16, 0.06, st, 0)
	xwgWin(m, fy, 0.12, 0.36, 0.16, 0.06, st, 1)
	m.SetMat(MatPaint)
	hwiCrest(m, xwgFr(fx, 0, 0.03, 0.52), 0.14, 0.018, st.Trim)
	switch v {
	case 0:
		p := v3(cx-bl*0.25, cy-bw*0.2, 0.65)
		h := 1.5 + 0.15*age
		m.SetMat(MatMetal)
		m.Tube(p, p.Add(v3(0, 0, h)), 0.018, 6, hwiGun)
		for i := 1; i <= 3; i++ {
			z := h * (0.3 + 0.22*float64(i))
			m.Tube(p.Add(v3(-0.1, 0, z)), p.Add(v3(0.1, 0, z)), 0.006, 4, hwiGun)
		}
		for _, a := range []float64{0.6, 2.7, 4.6} {
			m.Tube(p.Add(v3(0, 0, h*0.7)), v3(p.X+math.Cos(a)*0.55, p.Y+math.Sin(a)*0.55, 0.62), 0.003, 3, hexc(0x2a2a26))
		}
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff3020), p.Add(v3(0, 0, h+0.02)), 0.025)
		xwgLamp(m, v3(cx+bl*0.4, cy+bw*0.4, 0.68), v3(1, 1, -0.4))
	case 1:
		p := v3(cx-bl*0.22, cy-bw*0.18, 0.65)
		h := 1.3 + 0.15*age
		xwgLattice(m, p, 0.24, 0.1, h, 4, st.Wall.Scale(0.85))
		xwgDish(m, p.Add(v3(0, 0, h)), v3(0.7, 0.4, 0.6), 0.2)
		xwgDish(m, v3(cx+bl*0.2, cy+bw*0.15, 0.65), v3(0.5, 0.8, 0.5), 0.14)
		xwgAntenna(m, v3(cx+bl*0.3, cy-bw*0.3, 0.65), 0.5)
	default:
		xwgAntenna(m, v3(cx-bl*0.25, cy-bw*0.2, 0.65), 1.0+0.12*age)
		xwgTank(m, v3(s*0.78, s*0.2, 0.08), 0.12, 0.45, st.Roof.Scale(0.9), st.Dark)
		xwgCrates(m, v3(s*0.66, s*0.66, 0.08), 0.3, st.Roof)
		xwgCrates(m, v3(s*0.2, s*0.76, 0.08), -0.4, st.Roof.Scale(0.9))
		m.SetMat(MatCloth)
		ca := v3(s*0.62, s*0.78, 0.08)
		m.Face(hexc(0x7a7458), ca.Add(v3(-0.25, -0.1, 0.42)), ca.Add(v3(0.25, -0.1, 0.42)), ca.Add(v3(0.25, 0.12, 0.32)), ca.Add(v3(-0.25, 0.12, 0.32)))
		m.SetMat(MatMetal)
		for _, q := range [][2]float64{{-0.24, -0.1}, {0.24, -0.1}, {-0.24, 0.12}, {0.24, 0.12}} {
			m.Tube(ca.Add(v3(q[0], q[1], 0)), ca.Add(v3(q[0], q[1], 0.42-0.45*(q[1]+0.1))), 0.008, 4, hwiGun)
		}
	}
	xwgFlag(m, v3(s*0.08, s*0.08, 0.08), 0.7, c.PC, hwiIGCream)
}

func xwgCart(m *Mesh, p V3, wood, cloth RGB) {
	old := m.SetMat(MatPlank)
	f := WorldFrame().At(p.X, p.Y, p.Z+0.14)
	m.BevelBox(f, 0.16, 0.1, 0.04, 0.01, wood, wood.Scale(1.1))
	m.SetMat(MatCloth)
	m.LatheAxis(f.P(-0.14, 0, 0.04), v3(1, 0, 0), 0.28, [][2]float64{{0, 0.08}, {1, 0.08}}, 8, cloth, true)
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.LatheAxis(f.P(0, d*0.11, -0.03), v3(0, d, 0), 0.02, [][2]float64{{0, 0.1}, {1, 0.1}}, 10, wood.Scale(0.7), true)
	}
	m.Tube(f.P(0.16, 0.06, 0), f.P(0.32, 0.06, -0.08), 0.008, 4, wood)
	m.Tube(f.P(0.16, -0.06, 0), f.P(0.32, -0.06, -0.08), 0.008, 4, wood)
	m.SetMat(old)
}

func xwgFarm(m *Mesh, c *SFBCtx, sis bool) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, sis)
	W := WorldFrame()
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.96, s*0.96, 0.08), 0, 0.05, 0.02, hexc(0x5a4632), hexc(0x6a5038))
	crop := []RGB{hexc(0x6a8a30), hexc(0x8a9a3a), hexc(0xb0a050)}
	n := 9
	for i := 0; i < n; i++ {
		y := s*0.08 + (s*0.6)*(float64(i)+0.5)/float64(n)
		m.SetMat(MatGround)
		m.BevelBox(W.At(s*0.47, y, 0.07), s*0.38, s*0.022, 0.025, 0.012, hexc(0x4e3c2a), hexc(0x5e4830))
		m.SetMat(MatLeaf)
		col := crop[(i/3)%3]
		for j := 0; j < 7; j++ {
			x := s*0.12 + s*0.7*(float64(j)+0.5)/7
			m.BevelBox(W.At(x, y, 0.12), s*0.045, s*0.02, 0.035, 0.015, col.Scale(0.85), col)
		}
	}
	xwgPipe(m, []V3{v3(s*0.08, s*0.71, 0.1), v3(s*0.86, s*0.71, 0.1)}, 0.02, hwiSteel.Scale(0.75))
	m.SetMat(MatMetal)
	for i := 0; i < 5; i++ {
		x := s*0.12 + s*0.7*float64(i)/4
		m.LatheAxis(v3(x, s*0.71, 0.1), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.03}, {1, 0.03}}, 6, hexc(0xa02020), true)
	}
	if sis {
		xwgSHall(m, s*0.3, s*0.85, 0.05, s*0.42, s*0.2, 0.55, 0.28, 2, st, true)
		xwgSTower(m, s*0.62, s*0.86, 0.05, 0.22, 0.8+0.08*float64(c.Age), 0.32, st, 0)
		if c.Age >= 1 {
			hwiSaintStatue(m, v3(s*0.9, s*0.86, 0.05), 0.5, st.Wall, st.Trim)
		}
	} else {
		xwgBlock(m, s*0.24, s*0.86, s*0.3, s*0.2, 0.05, 0.42, st)
		xwgDoor(m, xwgWY(s*0.24, s*0.86, s*0.2), 0, 0.05, 0.12, 0.24, st)
		xwgTank(m, v3(s*0.56, s*0.87, 0.05), 0.13, 0.75+0.08*float64(c.Age), hexc(0x9a9a88), st.Dark)
		if c.Age >= 1 {
			xwgTank(m, v3(s*0.72, s*0.87, 0.05), 0.11, 0.6, hexc(0x9a9a88), st.Dark)
		}
		xwgAntenna(m, v3(s*0.16, s*0.82, 0.48), 0.4)
	}
	xwgFlag(m, v3(s*0.92, s*0.92, 0.05), 0.7, c.PC, st.Trim)
}

func xwgGroxPen(m *Mesh, c *SFBCtx, sis bool) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, sis)
	W := WorldFrame()
	m.SetMat(MatGround)
	m.ExtrudeZ(W.At(s/2, s/2, 0), secOctC(s*0.96, s*0.96, 0.08), 0, 0.05, 0.02, hexc(0x4a3a28), hexc(0x5a4630))
	fc := xwgTernC(sis, st.Trim.Scale(0.6), hexc(0x5a5a50))
	e0, e1 := s*0.06, s*0.94
	xwgFence(m, v3(e1, e0, 0.05), v3(e1, s*0.42, 0.05), fc)
	xwgFence(m, v3(e1, s*0.58, 0.05), v3(e1, e1, 0.05), fc)
	xwgFence(m, v3(e0, e1, 0.05), v3(e1, e1, 0.05), fc)
	xwgFence(m, v3(e0, e0, 0.05), v3(e1, e0, 0.05), fc)
	xwgFence(m, v3(e0, e0, 0.05), v3(e0, e1, 0.05), fc)
	m.SetMat(MatMetal)
	tf := W.At(s*0.55, s*0.5, 0.11)
	m.BevelBox(tf, s*0.22, 0.07, 0.06, 0.01, hexc(0x6a6a60), hexc(0x6a6a60))
	m.SetMat(MatFlat)
	m.Face(hexc(0x7a8a3a), tf.P(-s*0.21, -0.055, 0.062), tf.P(s*0.21, -0.055, 0.062), tf.P(s*0.21, 0.055, 0.062), tf.P(-s*0.21, 0.055, 0.062))
	hx, hy := s*0.26, s*0.24
	if sis {
		xwgSHall(m, hx, hy, 0.05, s*0.4, s*0.3, 0.5, 0.3, 2, st, true)
	} else {
		m.SetMat(MatPaint)
		hl, hw := s*0.4, s*0.3
		rr := hw / 2
		sec := func() [][2]float64 {
			var p [][2]float64
			for i := 0; i <= 10; i++ {
				a := float64(i) / 10 * math.Pi
				p = append(p, [2]float64{math.Cos(a) * rr, math.Sin(a) * rr * 0.9})
			}
			return p
		}
		m.LoftF(W.At(hx-hl/2, hy, 0.05), []float64{0, hl}, [][][2]float64{sec(), sec()}, c.Main, true)
		for i := 0; i <= 6; i++ {
			x := hx - hl/2 + hl*float64(i)/6
			for j := 0; j < 10; j++ {
				a0, a1 := float64(j)/10*math.Pi, float64(j+1)/10*math.Pi
				m.Groove(v3(x, hy+math.Cos(a0)*rr*1.004, 0.05+math.Sin(a0)*rr*0.904), v3(x, hy+math.Cos(a1)*rr*1.004, 0.05+math.Sin(a1)*rr*0.904), v3(0, (math.Cos(a0)+math.Cos(a1))/2, (math.Sin(a0)+math.Sin(a1))/2), 0.008, c.Main.Scale(0.75))
			}
		}
		xwgDoor(m, xwgWX(hx, hy, hl), 0, 0.05, 0.16, 0.22, st)
	}
	xwgTank(m, v3(s*0.14, s*0.7, 0.05), 0.14, 0.8, xwgTernC(sis, st.Wall, hexc(0x8a8a78)), xwgTernC(sis, st.Trim, st.Dark))
	m.SetMat(MatThatch)
	for i, q := range [][2]float64{{0.3, 0.84}, {0.42, 0.86}, {0.36, 0.86}} {
		m.BevelBox(W.At(s*q[0], s*q[1], 0.1+0.08*float64(i/2)), 0.07, 0.05, 0.045, 0.02, hexc(0xb09a50), hexc(0xc8b060))
	}
	xwgFlag(m, v3(s*0.94, s*0.4, 0.05), 0.7, c.PC, st.Trim)
}

const (
	xwgTwHB = iota
	xwgTwInferno
	xwgTwLas
	xwgTwFusion
	xwgTwAA
)

func xwgTurret(m *Mesh, c *SFBCtx, sis bool, wpn int) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, sis)
	cx, cy := s/2, s/2
	W := WorldFrame()
	fire := false
	xwgPlinth(m, s, st)
	ck := &SFCtx{PC: c.PC}
	if wpn == xwgTwHB && !sis {
		bw := s * 0.78
		m.SetMat(MatCut)
		m.LoftF(W.At(cx, cy, 0.08).Pitch(math.Pi/2), []float64{0, 0.36, 0.42}, [][][2]float64{secOctC(bw, bw, bw*0.3), secOctC(bw*0.86, bw*0.86, bw*0.26), secOctC(bw*0.7, bw*0.7, bw*0.2)}, st.Conc, true)
		fx := xwgWX(cx, cy, bw*0.9)
		m.SetMat(MatFlat)
		m.BevelBox(xwgFr(fx, 0, -0.01, 0.3), bw*0.3, 0.04, 0.04, 0.01, hexc(0x141414), hexc(0x141414))
		hwiHeavyAutogun(m, ck, Frame{v3(cx+bw*0.4, cy, 0.3), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.9, false)
		exuHDSandbags(m, v3(cx+bw*0.55, cy-bw*0.5, 0.08), v3(cx+bw*0.55, cy-bw*0.12, 0.08), 2, hexc(0x9a8a62))
		exuHDSandbags(m, v3(cx+bw*0.55, cy+bw*0.12, 0.08), v3(cx+bw*0.55, cy+bw*0.5, 0.08), 2, hexc(0x9a8a62))
		m.SetMat(MatMetal)
		m.LatheAxis(v3(cx-bw*0.05, cy, 0.5), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.1}, {1, 0.08}}, 10, st.Wall, true)
		xwgAntenna(m, v3(cx-bw*0.2, cy-bw*0.15, 0.5), 0.35)
		return
	}
	bw := s * 0.6
	bh := ternF(wpn == xwgTwHB || wpn == xwgTwInferno, 0.42, 0.5)
	xwgBlock(m, cx, cy, bw, bw, 0.08, bh, st)
	ff := xwgWX(cx, cy, bw)
	if sis {
		m.SetMat(MatMetal)
		hwiFleur(m, xwgFr(ff, 0, 0.02, bh*0.5), 0.08, 0.012, st.Trim)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(bw*0.8, bw*0.8, bw*0.2), bh, bh+0.04, 0.01, st.Trim.Scale(0.75), st.Trim)
	} else {
		xwgHazard(m, ff, -bw*0.36, bw*0.36, 0.14, 0.22, 0.03)
		exuHDSandbags(m, v3(cx+bw*0.7, cy-bw*0.5, 0.08), v3(cx+bw*0.7, cy+bw*0.5, 0.08), 2, hexc(0x9a8a62))
	}
	tc := xwgTernC(sis, hexc(0x2a2a30), c.Main)
	tz := bh + 0.04
	m.SetMat(MatMetal)
	m.LatheAxis(v3(cx, cy, tz), v3(0, 0, 1), 0.05, [][2]float64{{0, bw * 0.3}, {1, bw * 0.28}}, 14, hwiJoint, true)
	tf := W.At(cx, cy, tz+0.05).Yaw(0.35)
	m.SetMat(MatPaint)
	switch wpn {
	case xwgTwAA:
		m.Extrude(tf, [][2]float64{{-0.22, 0}, {0.18, 0}, {0.24, 0.1}, {0.12, 0.24}, {-0.22, 0.24}}, -0.16, 0.16, 0.02, tc, tc.Scale(1.06))
		m.Face(c.PC, tf.P(-0.2, 0.161, 0.08), tf.P(0.15, 0.161, 0.08), tf.P(0.15, 0.161, 0.14), tf.P(-0.2, 0.161, 0.14))
		gf := Frame{tf.P(0.05, 0, 0.16), tf.X, tf.Y, tf.Z}.Pitch(0.7)
		m.SetMat(MatMetal)
		for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
			b := gf.P(0.1, q[0]*0.11, q[1]*0.045)
			e := gf.P(0.75, q[0]*0.11, q[1]*0.045)
			m.Tube(b, e, 0.016, 6, hwiGun)
			m.LatheAxis(gf.P(0.7, q[0]*0.11, q[1]*0.045), gf.X, 0.08, [][2]float64{{0, 0.024}, {1, 0.024}}, 6, hwiGun.Scale(1.2), true)
			if fire {
				m.GlowDot(hexc(0xffd070), e, 0.04)
			}
		}
		m.SetMat(MatPaint)
		for _, d := range []float64{-1, 1} {
			m.BevelBox(Frame{gf.P(0.2, d*0.11, 0), gf.X, gf.Y, gf.Z}, 0.12, 0.05, 0.08, 0.015, tc.Scale(0.9), tc)
		}
		m.SetMat(MatFlat)
		m.Glow(hexc(0x60c0ff), tf.P(0.2, -0.08, 0.18), tf.P(0.2, 0.08, 0.18), tf.P(0.14, 0.08, 0.235), tf.P(0.14, -0.08, 0.235))
	case xwgTwLas, xwgTwFusion:
		m.Extrude(tf, [][2]float64{{-0.2, 0}, {0.14, 0}, {0.2, 0.08}, {0.12, 0.2}, {-0.2, 0.2}}, -0.13, 0.13, 0.02, tc, tc.Scale(1.06))
		m.Face(c.PC, tf.P(-0.18, 0.131, 0.07), tf.P(0.12, 0.131, 0.07), tf.P(0.12, 0.131, 0.12), tf.P(-0.18, 0.131, 0.12))
		m.SetMat(MatMetal)
		if wpn == xwgTwLas {
			for _, d := range []float64{-1, 1} {
				b := tf.P(0.18, d*0.07, 0.11)
				m.LatheAxis(b, tf.X, 0.5, [][2]float64{{0, 0.035}, {0.15, 0.025}, {0.9, 0.022}, {0.95, 0.03}, {1, 0.03}}, 8, hwiGun, true)
				for i := 0; i < 3; i++ {
					m.LatheAxis(b.Add(tf.X.Mul(0.06+0.1*float64(i))), tf.X, 0.03, [][2]float64{{0, 0.033}, {1, 0.033}}, 8, hwiSteel, true)
				}
				m.SetMat(MatFlat)
				m.GlowDot(hexc(0xff5040), b.Add(tf.X.Mul(0.505)), 0.016)
				m.SetMat(MatMetal)
			}
		} else {
			for _, d := range []float64{-1, 1} {
				b := tf.P(0.18, d*0.05, 0.11)
				m.LatheAxis(b, tf.X, 0.36, [][2]float64{{0, 0.05}, {0.3, 0.045}, {0.8, 0.04}, {0.85, 0.055}, {1, 0.05}}, 10, hwiGun, true)
				m.SetMat(MatFlat)
				m.GlowDot(hexc(0xff9040), b.Add(tf.X.Mul(0.365)), 0.025)
				m.SetMat(MatMetal)
			}
			hwiFleur(m, Frame{tf.P(-0.05, 0, 0.22), tf.Y, tf.X.Mul(-1), tf.Z}, 0.06, 0.01, st.Trim)
		}
	default:
		m.LatheAxis(tf.P(0, 0, 0), v3(0, 0, 1), 0.22, [][2]float64{{0, 0.18}, {0.7, 0.17}, {1, 0.1}}, 12, tc, true)
		m.Face(c.PC, tf.P(0.172, -0.06, 0.08), tf.P(0.172, 0.06, 0.08), tf.P(0.17, 0.06, 0.12), tf.P(0.17, -0.06, 0.12))
		if wpn == xwgTwInferno {
			hwiFlamer(m, ck, Frame{tf.P(0.16, 0, 0.12), tf.X, tf.Y, tf.Z}, 1.6)
			m.SetMat(MatMetal)
			m.LatheAxis(tf.P(-0.12, 0, 0.08), tf.Y, 0.14, [][2]float64{{0, 0.06}, {1, 0.06}}, 10, hwiBrass, true)
			m.Tube(tf.P(-0.12, 0.07, 0.08), tf.P(0.14, 0.03, 0.12), 0.012, 5, hwiGun)
		} else {
			hwiHeavyAutogun(m, ck, Frame{tf.P(0.16, 0, 0.12), tf.X, tf.Y, tf.Z}, 1.2, true)
		}
		if sis {
			m.SetMat(MatMetal)
			hwiFleurTop(m, tf.P(0, 0, 0.26), 0.05, st.Trim)
		}
	}
	if sis {
		xwgBrazier(m, v3(cx+bw*0.7, cy+bw*0.7, 0.08), 0.18, st.Trim)
	}
}

func xwgWatch(m *Mesh, c *SFBCtx, sis bool) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, sis)
	xwgPlinth(m, s, st)
	cx, cy := s/2, s/2
	if sis {
		h := 2.1 + 0.15*float64(c.Age)
		xwgSTower(m, cx, cy, 0.08, s*0.58, h, 0.55, st, c.Age)
		hwiCrenels(m, WorldFrame().At(cx, cy, 0), secOctC(s*0.64, s*0.64, 0.03), h*0.55, 2, 0.03, st.Wall, st.Wall)
		hwiBanner(m, xwgFr(xwgWX(cx, cy, s*0.58), 0, 0.03, h*0.5), 0.14, 0.4, c.PC, st.Trim)
		return
	}
	exuHDSandbags(m, v3(cx-s*0.42, cy+s*0.42, 0.08), v3(cx+s*0.42, cy+s*0.42, 0.08), 2, hexc(0x9a8a62))
	exuHDSandbags(m, v3(cx+s*0.42, cy-s*0.42, 0.08), v3(cx+s*0.42, cy+s*0.38, 0.08), 2, hexc(0x9a8a62))
	th := 2.2 + 0.15*float64(c.Age)
	xwgGTower(m, cx, cy, 0.08, s*0.42, th, st, c.Age)
	hwiHeavyAutogun(m, &SFCtx{PC: c.PC}, Frame{v3(cx+s*0.32, cy+s*0.1, th+0.06), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.8, false)
	m.SetMat(MatPaint)
	hwiBanner(m, xwgFr(xwgWX(cx, cy, s*0.42), 0, 0.03, th-0.4), 0.12, 0.36, c.PC, hwiIGCream)
}

const (
	xwgHCadian = iota
	xwgHKasrkin
	_
	_
	_
	_
	_
	_
	xwgHOgryn
	_
	_
)

const (
	_ = iota
	xwgGHell
	_
	_
	_
	_
	_
	_
	xwgGMelta
	_
	_
	_
	_
	_
	_
	_
	_
	_
)

type xwgManOpt struct {
	Body, Armor, Helm, Skin, Hair RGB
	Head, Gun, Pack               int
	Coat, Robe, Sash, Cape        RGB
	Visor, Psy, Blade             RGB
	Pads                          float64
	NoPads, NoArmor, Bare         bool
	Goggles, Medic                bool
	Bulk, Thin, Hunch             float64
	Band                          RGB
	Seated                        bool
}

func xwgSub(m *Mesh, draw func(s *Mesh), tf func(V3) V3) {
	s := NewMesh()
	s.Unit, s.ZBuf = m.Unit, true
	draw(s)
	if tf != nil {
		s.Transform(tf)
	}
	m.Append(s)
}

func xwgOr(c, d RGB) RGB {
	if c == (RGB{}) {
		return d
	}
	return c
}

func xwgManRig(c *SFCtx, o xwgManOpt) HDRig {
	b := 1.0
	if o.Bulk > 0 {
		b = o.Bulk
	}
	pose := 0
	switch o.Gun {
	case xwgGPistol:
		pose = 1
	case xwgGSword, xwgGChain, xwgGAxe, xwgGTwin:
		pose = 2
	case xwgGStaff, xwgGNone, xwgGLance:
		pose = 3
	case xwgGEvisc, xwgGRipper, xwgGGrip:
		pose = 4
	}
	r := hdHumanRig(c, RigOpt{Pose: pose, Bulk: b})
	if o.Seated {
		for _, d := range []float64{-1, 1} {
			kn, an := v3(0.2, d*0.17, 0.44), v3(0.16, d*0.2, 0.2)
			if d < 0 {
				r.KneeR, r.AnkR = kn, an
			} else {
				r.KneeL, r.AnkL = kn, an
			}
		}
	}
	switch pose {
	case 0:
		r.ElR, r.HandR = v3(0.0, -0.17*b, 0.62), v3(0.12, -0.075, 0.645)
		r.ElL, r.HandL = v3(0.15, 0.1*b, 0.63), v3(0.3, -0.045, 0.665)
	case 2:
		if !c.Fight {
			r.ElR, r.HandR = v3(0.04, -0.2*b, 0.6), v3(0.17, -0.16*b, 0.62)
		}
	case 3:
		if o.Gun == xwgGStaff || o.Gun == xwgGLance {
			r.ElR, r.HandR = v3(0.04, -0.21*b, 0.6), v3(0.14, -0.2*b, 0.66)
		}
	}
	return r
}

func xwgManBody(m *Mesh, c *SFCtx, o xwgManOpt) {
	W := WorldFrame()
	fwd := v3(1, 0, 0)
	b := 1.0
	if o.Bulk > 0 {
		b = o.Bulk
	}
	th := 1.0
	if o.Thin > 0 {
		th = o.Thin
	}
	cloth := xwgOr(o.Body, xwgOlive)
	armor := xwgOr(o.Armor, xwgKhaki)
	helm := xwgOr(o.Helm, xwgHelmC)
	skin := xwgOr(o.Skin, xwgSkin)
	leath := xwgLeath
	band := xwgOr(o.Band, c.PC)
	r := xwgManRig(c, o)
	k := b * th
	for _, hp := range []struct{ h, k, a V3 }{{r.HipL, r.KneeL, r.AnkL}, {r.HipR, r.KneeR, r.AnkR}} {
		if o.Robe == (RGB{}) {
			m.SetMat(MatCloth)
			m.HDLimb(hp.h, hp.k, fwd, 0.1*k, 0.11*k, 0.095*k, 0.1*k, 0.08*k, 0.085*k, 0.025, cloth)
			sf := m.HDLimb(hp.k, hp.a, fwd, 0.08*k, 0.085*k, 0.085*k, 0.09*k, 0.07*k, 0.075*k, 0.022, cloth)
			if !o.NoArmor {
				m.SetMat(MatPaint)
				m.BevelBox(Frame{hp.k.Add(sf.Z.Mul(0.045 * k)), sf.X, sf.Y, sf.Z}, 0.035*k, 0.045*k, 0.014, 0.01, armor, armor)
			}
			m.SetMat(MatFlat)
			m.LatheAxis(v3(hp.a.X, hp.a.Y, 0.03), v3(0, 0, 1), math.Max(0.06, hp.a.Z+0.06-0.03), [][2]float64{{0, 0.045 * k}, {1, 0.043 * k}}, 10, leath, true)
		}
		m.SetMat(MatFlat)
		bf := W.At(hp.a.X+0.03, hp.a.Y, 0.03)
		m.BevelBox(bf, 0.065*b, 0.04*b, 0.03, 0.012, leath, leath.Scale(1.15))
		m.BevelBox(bf.At(0, 0, -0.024), 0.067*b, 0.042*b, 0.006, 0.002, hwiBlk, hwiBlk)
	}
	if o.Robe != (RGB{}) {
		m.SetMat(MatCloth)
		stp := c.Walk * 0.04
		rf := W.At(0, 0, 0.53).Pitch(-math.Pi / 2)
		secs := [][][2]float64{secOctC(0.22*k, 0.17*k, 0.05), secOctC(0.28*k, 0.22*k, 0.07), secOctC(0.36*k, 0.3*k, 0.1)}
		for i := range secs[2] {
			secs[2][i][1] += stp
		}
		m.LoftF(rf, []float64{0, 0.25, 0.49}, secs, o.Robe, true)
		m.Face(o.Robe.Scale(0.8), v3(0.15*k, -0.03, 0.06), v3(0.15*k, 0.03, 0.06), v3(0.1*k, 0.03, 0.45), v3(0.1*k, -0.03, 0.45))
	}
	if o.Coat != (RGB{}) {
		m.SetMat(MatCloth)
		stp := c.Walk * 0.03
		rf := W.At(0, 0, 0.56).Pitch(-math.Pi / 2)
		s2 := secOctC(0.32*k, 0.28*k, 0.08)
		for i := range s2 {
			s2[i][1] += stp
		}
		m.LoftF(rf, []float64{0, 0.2, 0.42}, [][][2]float64{secOctC(0.23*k, 0.17*k, 0.05), secOctC(0.27*k, 0.22*k, 0.06), s2}, o.Coat, false)
	}
	m.SetMat(MatCloth)
	torso := cloth
	if o.Coat != (RGB{}) {
		torso = o.Coat
	}
	if o.Robe != (RGB{}) {
		torso = o.Robe
	}
	hz := o.Hunch
	m.LoftF(W.At(0, 0, 0.45).Pitch(math.Pi/2-hz*0.5), []float64{0, 0.1, 0.3}, [][][2]float64{secOctC(0.2*k, 0.13*k, 0.04), secOctC(0.19*k, 0.12*k, 0.04), secOctC(0.24*k, 0.15*k, 0.05)}, torso, true)
	m.SetMat(MatFlat)
	m.ExtrudeZ(W, secOctC(0.155*k, 0.215*k, 0.04), 0.5, 0.54, 0.008, leath, leath)
	if o.Robe == (RGB{}) {
		for _, y := range []float64{-0.07, 0.0, 0.07} {
			m.BevelBox(W.At(0.075*k, y*k, 0.51), 0.012, 0.025, 0.022, 0.006, leath.Scale(1.2), leath.Scale(1.3))
		}
		m.BevelBox(W.At(0.0, 0.11*k, 0.49), 0.03, 0.012, 0.035, 0.008, leath.Scale(1.2), leath.Scale(1.3))
	}
	cz := 0.0
	if hz > 0 {
		cz = -hz * 0.06
	}
	cf := W.At(hz*0.08, 0, cz)
	if !o.NoArmor {
		m.SetMat(MatPaint)
		m.ExtrudeZ(cf, secOctC(0.16*k, 0.235*k, 0.05), 0.58, 0.79, 0.02, armor.Scale(0.95), armor)
		m.BevelBox(cf.At(0.07*k, 0, 0.7).Pitch(-0.12), 0.016, 0.1*k, 0.085, 0.014, armor.Scale(1.05), armor.Scale(1.05))
		m.Groove(cf.P(0.087*k, -0.08*k, 0.64), cf.P(0.087*k, 0.08*k, 0.64), v3(1, 0, 0.1), 0.006, armor.Scale(0.6))
	} else {
		m.SetMat(MatCloth)
		tc := torso
		if o.Bare {
			tc = skin
			m.SetMat(MatSkin)
		}
		m.ExtrudeZ(cf, secOctC(0.15*k, 0.23*k, 0.05), 0.56, 0.79, 0.02, tc.Scale(0.95), tc)
	}
	if o.Coat != (RGB{}) || o.Robe != (RGB{}) {
		m.SetMat(MatCloth)
		col := torso
		for _, d := range []float64{-1, 1} {
			m.Face(col.Scale(0.85), cf.P(0.082*k, d*0.02, 0.79), cf.P(0.082*k, d*0.1*k, 0.78), cf.P(0.09*k, d*0.06*k, 0.6))
		}
		if o.Coat != (RGB{}) {
			for _, z := range []float64{0.62, 0.68, 0.74} {
				m.Stud(cf.P(0.085*k, 0.04*k, z), v3(1, 0, 0), 0.007, 0.004, hwiBrass)
				m.Stud(cf.P(0.085*k, -0.04*k, z), v3(1, 0, 0), 0.007, 0.004, hwiBrass)
			}
		}
	}
	if o.Sash != (RGB{}) {
		m.SetMat(MatCloth)
		a, bb := cf.P(0.09*k, 0.1*k, 0.78), cf.P(0.088*k, -0.11*k, 0.56)
		s := v3(0, 0, 0.025)
		m.Face(o.Sash, a.Add(s), a.Sub(s), bb.Sub(s), bb.Add(s))
	}
	if o.Medic {
		m.SetMat(MatFlat)
		p := cf.P(0.095*k, 0.0, 0.7)
		m.Face(hexc(0xe8e4dc), p.Add(v3(0, -0.035, -0.035)), p.Add(v3(0, 0.035, -0.035)), p.Add(v3(0, 0.035, 0.035)), p.Add(v3(0, -0.035, 0.035)))
		q := p.Add(v3(0.001, 0, 0))
		m.Face(hexc(0xc01818), q.Add(v3(0, -0.01, -0.028)), q.Add(v3(0, 0.01, -0.028)), q.Add(v3(0, 0.01, 0.028)), q.Add(v3(0, -0.01, 0.028)))
		m.Face(hexc(0xc01818), q.Add(v3(0, -0.028, -0.01)), q.Add(v3(0, 0.028, -0.01)), q.Add(v3(0, 0.028, 0.01)), q.Add(v3(0, -0.028, 0.01)))
	}
	m.SetMat(MatCloth)
	m.LatheAxis(cf.P(0.005, 0, 0.79), v3(0, 0, 1), 0.04, [][2]float64{{0, 0.06 * k}, {1, 0.045 * k}}, 10, torso, true)
	if o.Cape != (RGB{}) {
		m.SetMat(MatCloth)
		stp := c.Walk * 0.03
		m.Face(o.Cape, cf.P(-0.085*k, -0.12*k, 0.79), cf.P(-0.085*k, 0.12*k, 0.79), cf.P(-0.17*k-stp, 0.17*k, 0.12), cf.P(-0.18*k-stp, 0, 0.1), cf.P(-0.17*k-stp, -0.17*k, 0.12))
	}
	xwgManPack(m, c, o, cf, k)
	xwgManHead(m, c, o, cf.P(0, 0, 0), k, skin, helm, band)
	sleeve := cloth
	if o.Coat != (RGB{}) {
		sleeve = o.Coat
	}
	if o.Robe != (RGB{}) {
		sleeve = o.Robe
	}
	if o.Bare {
		sleeve = skin
	}
	for _, d := range []float64{-1, 1} {
		sh, el, hd := r.ShR, r.ElR, r.HandR
		if d > 0 {
			sh, el, hd = r.ShL, r.ElL, r.HandL
		}
		sh = sh.Add(v3(hz*0.08, -d*0.03*th, -0.03+cz))
		m.SetMat(MatCloth)
		aw := 0.07 * b * th
		if o.Robe != (RGB{}) {
			aw *= 1.15
		}
		m.HDLimb(sh, el, v3(0, 0, 1), aw, aw, aw*0.93, aw*0.93, aw*0.86, aw*0.86, 0.018, sleeve)
		m.HDLimb(el, hd, v3(0, 0, 1), aw*0.86, aw*0.86, aw*0.86, aw*0.83, aw*0.72, aw*0.72, 0.015, sleeve)
		if !o.NoPads {
			pads := o.Pads
			if pads == 0 {
				pads = 1
			}
			m.SetMat(MatPaint)
			m.LatheAxis(sh.Add(v3(0, d*0.005, 0.015)), v3(0, d*0.7, 1).Norm(), 0.032*pads*b, [][2]float64{{0, 0.05 * pads * b}, {0.5, 0.047 * pads * b}, {1, 0.03 * pads * b}}, 12, band.Mix(armor, 0.3), true)
		}
		m.SetMat(MatFlat)
		gl := leath.Scale(0.9)
		if o.NoArmor && o.Robe != (RGB{}) {
			gl = skin
		}
		m.Sphere(hd.X, hd.Y, hd.Z, 0.028*b, 8, gl)
	}
	xwgManWeapon(m, c, o, r, b)
}

func xwgManHead(m *Mesh, c *SFCtx, o xwgManOpt, p0 V3, k float64, skin, helm, band RGB) {
	W := WorldFrame()
	hz := 0.885 + p0.Z
	hx := p0.X
	hs := 1.0
	if o.Bulk > 1.2 {
		hs = 0.85
		hz += 0.02
	}
	face := func() {
		m.SetMat(MatSkin)
		m.Ellipsoid(v3(hx+0.02, 0, hz-0.055*hs), v3(hx+0.02, 0, hz+0.06*hs), 0.052*hs, 10, skin)
		m.SetMat(MatFlat)
		eye := hexc(0x202020)
		if o.Visor != (RGB{}) {
			eye = o.Visor
		}
		for _, d := range []float64{-1, 1} {
			if o.Visor != (RGB{}) {
				m.GlowDot(eye, v3(hx+0.07*hs, d*0.02*hs, hz+0.005), 0.008)
			} else {
				m.GlowDot(eye, v3(hx+0.068*hs, d*0.02*hs, hz+0.005), 0.006)
			}
		}
	}
	m.SetMat(MatPaint)
	switch o.Head {
	case xwgHCadian, xwgHOgryn:
		face()
		m.SetMat(MatPaint)
		hc := v3(hx+0.012, 0, hz+0.015)
		m.LatheAxis(hc, v3(0, 0, 1), 0.075*hs, [][2]float64{{0, 0.075 * hs}, {0.15, 0.073 * hs}, {0.5, 0.066 * hs}, {0.85, 0.045 * hs}, {1, 0.012 * hs}}, 14, helm, true)
		m.LatheAxis(hc.Add(v3(0.004, 0, -0.004)), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.08 * hs}, {1, 0.077 * hs}}, 14, helm.Scale(0.9), true)
		m.LatheAxis(hc.Add(v3(0, 0, 0.012)), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.0745 * hs}, {1, 0.073 * hs}}, 14, band, false)
		m.BevelBox(W.At(hx-0.06*hs, 0, hz+0.04), 0.012, 0.028, 0.022, 0.006, helm.Scale(0.85), helm)
		if o.Goggles {
			m.SetMat(MatFlat)
			for _, d := range []float64{-1, 1} {
				m.LatheAxis(hc.Add(v3(0.06, d*0.025, 0.045)), v3(1, 0, 0.4).Norm(), 0.02, [][2]float64{{0, 0.017}, {1, 0.015}}, 8, hwiBlk, true)
				m.GlowDot(hexc(0x80c040), hc.Add(v3(0.08, d*0.025, 0.053)), 0.008)
			}
		}
		if o.Medic {
			m.SetMat(MatFlat)
			p := hc.Add(v3(0.074, 0, 0.035))
			m.Face(hexc(0xe8e4dc), p.Add(v3(0, -0.02, -0.015)), p.Add(v3(0, 0.02, -0.015)), p.Add(v3(-0.01, 0.02, 0.015)), p.Add(v3(-0.01, -0.02, 0.015)))
			m.Face(hexc(0xc01818), p.Add(v3(0.002, -0.006, -0.012)), p.Add(v3(0.002, 0.006, -0.012)), p.Add(v3(-0.008, 0.006, 0.012)), p.Add(v3(-0.008, -0.006, 0.012)))
		}
		m.SetMat(MatFlat)
		for _, d := range []float64{-1, 1} {
			m.Tube(v3(hx+0.02, d*0.052*hs, hz+0.01), v3(hx+0.04, d*0.04*hs, hz-0.06*hs), 0.004, 4, xwgLeath)
		}
	case xwgHKasrkin:
		hc := v3(hx+0.012, 0, hz-0.05)
		m.LatheAxis(hc, v3(0, 0, 1), 0.15, [][2]float64{{0, 0.06}, {0.3, 0.068}, {0.62, 0.072}, {0.85, 0.06}, {1, 0.02}}, 14, helm, true)
		m.LatheAxis(hc.Add(v3(0, 0, 0.09)), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.079}, {1, 0.077}}, 14, band, true)
		m.BevelBox(W.At(hx+0.06, 0, hz-0.02).Pitch(0.15), 0.025, 0.042, 0.035, 0.012, helm.Scale(0.85), helm)
		m.SetMat(MatMetal)
		m.LatheAxis(v3(hx+0.08, 0, hz-0.035), v3(1, 0, -0.3).Norm(), 0.03, [][2]float64{{0, 0.02}, {1, 0.016}}, 8, hwiGun, true)
		for _, d := range []float64{-1, 1} {
			m.Tube(v3(hx+0.07, d*0.025, hz-0.045), v3(hx-0.02, d*0.06, hz-0.08), 0.006, 5, hwiJoint)
		}
		m.SetMat(MatFlat)
		vis := xwgOr(o.Visor, hexc(0xff4020))
		m.Glow(vis, v3(hx+0.077, -0.045, hz+0.0), v3(hx+0.077, 0.045, hz+0.0), v3(hx+0.07, 0.045, hz+0.022), v3(hx+0.07, -0.045, hz+0.022))
	case xwgHCap, xwgHComm:
		face()
		capc := helm
		bandc := band
		if o.Head == xwgHComm {
			capc, bandc = hexc(0x18181a), hexc(0xb02020)
		}
		m.SetMat(MatCloth)
		cc := v3(hx+0.008, 0, hz+0.045)
		m.LatheAxis(cc, v3(0, 0, 1), 0.035, [][2]float64{{0, 0.06}, {1, 0.062}}, 14, bandc, false)
		top := cc.Add(v3(0.005, 0, 0.035))
		m.LatheAxis(top, v3(0.15, 0, 1).Norm(), 0.04, [][2]float64{{0, 0.062}, {0.5, 0.08}, {1, 0.078}}, 14, capc, true)
		m.SetMat(MatFlat)
		m.BevelBox(W.At(hx+0.065, 0, hz+0.04).Pitch(0.25), 0.03, 0.05, 0.004, 0.003, hwiBlk, hwiBlk)
		m.SetMat(MatMetal)
		if o.Head == xwgHComm {
			hwiSkull(m, top.Add(v3(0.065, 0, 0.012)), v3(1, 0, 0), 0.014, xwgSilver)
		} else {
			exuICrestX(m, top.Add(v3(0.07, 0, 0.012)), 0.03, hwiBrass)
		}
	case xwgHHood, xwgHSkull, xwgHMech:
		hood := xwgOr(o.Helm, o.Robe)
		if o.Head == xwgHSkull {
			hood = hexc(0x16161a)
		}
		if o.Head == xwgHMech {
			hood = xwgOr(o.Robe, xwgMarsR)
		}
		m.SetMat(MatFlat)
		m.Ellipsoid(v3(hx+0.02, 0, hz-0.05), v3(hx+0.02, 0, hz+0.055), 0.048, 10, hexc(0x141414))
		m.SetMat(MatCloth)
		hc := v3(hx-0.005, 0, hz-0.07)
		m.LatheAxis(hc, v3(-0.15, 0, 1).Norm(), 0.18, [][2]float64{{0, 0.075}, {0.4, 0.078}, {0.75, 0.06}, {1, 0.005}}, 12, hood, true)
		m.SetMat(MatFlat)
		fc := v3(hx+0.066, 0, hz-0.0)
		m.Face(hexc(0x0e0e0e), fc.Add(v3(0, -0.04, -0.05)), fc.Add(v3(0, 0.04, -0.05)), fc.Add(v3(-0.005, 0.042, 0.03)), fc.Add(v3(-0.01, 0, 0.055)), fc.Add(v3(-0.005, -0.042, 0.03)))
		switch o.Head {
		case xwgHSkull:
			m.SetMat(MatPaint)
			hwiSkull(m, fc.Add(v3(0.004, 0, -0.005)), v3(1, 0, 0), 0.034, hexc(0xe8e4dc))
			m.SetMat(MatFlat)
			for _, d := range []float64{-1, 1} {
				m.GlowDot(xwgOr(o.Visor, hexc(0xff2020)), fc.Add(v3(0.03, d*0.014, 0.0)), 0.008)
			}
		case xwgHMech:
			m.SetMat(MatMetal)
			for _, d := range []float64{-1, 1} {
				m.LatheAxis(fc.Add(v3(-0.01, d*0.017, 0.005)), v3(1, 0, 0), 0.02, [][2]float64{{0, 0.012}, {1, 0.01}}, 8, hwiGun, true)
				m.GlowDot(xwgOr(o.Visor, hexc(0x60ff60)), fc.Add(v3(0.013, d*0.017, 0.005)), 0.008)
				m.TubePath([]V3{fc.Add(v3(-0.005, d*0.01, -0.03)), fc.Add(v3(0.01, d*0.03, -0.07)), fc.Add(v3(-0.02, d*0.06, -0.11))}, 0.006, 0.006, 5, hwiGun)
			}
		default:
			if o.Visor != (RGB{}) || o.Psy != (RGB{}) {
				e := xwgOr(o.Visor, o.Psy)
				for _, d := range []float64{-1, 1} {
					m.GlowDot(e, fc.Add(v3(0.004, d*0.017, 0.0)), 0.009)
				}
			}
		}
	case xwgHBare:
		face()
		hair := xwgOr(o.Hair, skin.Scale(0.95))
		m.SetMat(MatCloth)
		m.LatheAxis(v3(hx+0.008, 0, hz-0.01), v3(-0.25, 0, 1).Norm(), 0.075, [][2]float64{{0, 0.054}, {0.5, 0.05}, {1, 0.012}}, 12, hair, true)
	case xwgHHat:
		face()
		m.SetMat(MatCloth)
		hc := v3(hx+0.01, 0, hz+0.04)
		m.LatheAxis(hc, v3(0, 0, 1), 0.012, [][2]float64{{0, 0.13}, {1, 0.12}}, 16, helm, true)
		m.LatheAxis(hc.Add(v3(0, 0, 0.01)), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.06}, {0.8, 0.055}, {1, 0.045}}, 14, helm, true)
		m.LatheAxis(hc.Add(v3(0, 0, 0.012)), v3(0, 0, 1), 0.015, [][2]float64{{0, 0.062}, {1, 0.062}}, 14, band, false)
		m.SetMat(MatPaint)
		m.Stud(hc.Add(v3(0.061, 0, 0.02)), v3(1, 0, 0), 0.012, 0.006, hwiGold)
	case xwgHMask:
		m.SetMat(MatPaint)
		hc := v3(hx+0.015, 0, hz-0.06)
		m.LatheAxis(hc, v3(0.1, 0, 1).Norm(), 0.15, [][2]float64{{0, 0.045}, {0.3, 0.056}, {0.7, 0.055}, {0.95, 0.03}, {1, 0.01}}, 12, helm, true)
		m.BevelBox(W.At(hx+0.0, 0, hz+0.07), 0.07, 0.008, 0.03, 0.006, helm.Scale(1.2), helm.Scale(1.2))
		m.SetMat(MatFlat)
		m.Glow(xwgOr(o.Visor, hexc(0xff40ff)), v3(hx+0.07, -0.03, hz+0.0), v3(hx+0.07, 0.03, hz+0.0), v3(hx+0.066, 0.03, hz+0.015), v3(hx+0.066, -0.03, hz+0.015))
	}
}

func xwgManPack(m *Mesh, c *SFCtx, o xwgManOpt, cf Frame, k float64) {
	cloth := xwgOr(o.Body, xwgOlive)
	switch o.Pack {
	case xwgPPack, xwgPMedic:
		m.SetMat(MatCloth)
		pk := cloth.Scale(0.85)
		if o.Pack == xwgPMedic {
			pk = hexc(0xd8d4c8)
		}
		m.BevelBox(cf.At(-0.11*k, 0, 0.66), 0.04, 0.09*k, 0.09, 0.02, pk, pk.Scale(1.1))
		m.LatheAxis(cf.P(-0.11*k, -0.1*k, 0.77), v3(0, 1, 0), 0.2*k, [][2]float64{{0, 0.032}, {1, 0.032}}, 10, hexc(0x6a5a40), true)
		m.SetMat(MatFlat)
		for _, y := range []float64{-0.05, 0.05} {
			m.Tube(cf.P(-0.107*k, y*k-0.006, 0.77), cf.P(-0.107*k, y*k+0.006, 0.77), 0.035, 10, xwgLeath)
		}
		if o.Pack == xwgPMedic {
			p := cf.P(-0.152*k, 0, 0.66)
			m.Face(hexc(0xc01818), p.Add(v3(0, 0.012, -0.04)), p.Add(v3(0, -0.012, -0.04)), p.Add(v3(0, -0.012, 0.04)), p.Add(v3(0, 0.012, 0.04)))
			m.Face(hexc(0xc01818), p.Add(v3(0, 0.04, -0.012)), p.Add(v3(0, -0.04, -0.012)), p.Add(v3(0, -0.04, 0.012)), p.Add(v3(0, 0.04, 0.012)))
		}
	case xwgPVox:
		m.SetMat(MatPaint)
		vc := cf.At(-0.13*k, 0, 0.66)
		m.BevelBox(vc, 0.06, 0.1*k, 0.12, 0.015, hexc(0x4a5236), hexc(0x56603e))
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			m.BevelBox(vc.At(-0.061, -0.04+float64(i)*0.04, 0.03), 0.003, 0.012, 0.012, 0.002, hwiBlk, hwiBlk)
		}
		m.GlowDot(hexc(0x60ff60), vc.P(-0.062, 0.05, -0.04), 0.008)
		m.SetMat(MatMetal)
		m.Tube(vc.P(-0.02, 0.07, 0.11), vc.P(-0.06, 0.09, 0.55), 0.004, 4, hwiGun)
		m.Tube(vc.P(-0.02, -0.06, 0.11), vc.P(-0.03, -0.06, 0.25), 0.006, 5, hwiGun)
		m.TubePath([]V3{vc.P(0.02, -0.08, -0.05), cf.P(0.0, -0.17*k, 0.58), cf.P(0.05, -0.16*k, 0.5)}, 0.004, 0.004, 4, hwiBlk)
	case xwgPGrav:
		m.SetMat(MatMetal)
		sn := cf.At(-0.13*k, 0, 0.68)
		m.BevelBox(sn, 0.05, 0.11*k, 0.1, 0.02, xwgSilver.Scale(0.7), xwgSilver.Scale(0.8))
		for _, d := range []float64{-1, 1} {
			b := sn.P(-0.02, d*0.09*k, -0.06)
			m.LatheAxis(b, v3(0, 0, -1), 0.1, [][2]float64{{0, 0.035}, {0.7, 0.032}, {1, 0.04}}, 10, hwiGun, true)
			m.GlowDot(hexc(0x80c0ff), b.Add(v3(0, 0, -0.11)), 0.03)
		}
	case xwgPServo:
		m.SetMat(MatMetal)
		ith := cf.At(-0.12*k, 0, 0.67)
		m.BevelBox(ith, 0.05, 0.09*k, 0.1, 0.02, hwiGun.Scale(1.4), hwiGun.Scale(1.6))
		for i := 0; i < 3; i++ {
			m.LatheAxis(ith.P(-0.051, -0.05+float64(i)*0.05, 0.02), v3(-1, 0, 0), 0.006, [][2]float64{{0, 0.016}, {1, 0.016}}, 10, hwiBrass, true)
		}
		a0 := ith.P(0, 0.06*k, 0.09)
		a1 := a0.Add(v3(0.0, 0.05, 0.2))
		a2 := a1.Add(v3(0.2, 0.02, -0.05))
		a3 := a2.Add(v3(0.06, 0, -0.12))
		m.Tube(a0, a1, 0.018, 8, hwiGun.Scale(1.3))
		m.Sphere(a1.X, a1.Y, a1.Z, 0.026, 8, hwiBrass)
		m.Tube(a1, a2, 0.015, 8, hwiGun.Scale(1.3))
		m.Sphere(a2.X, a2.Y, a2.Z, 0.022, 8, hwiBrass)
		m.Tube(a2, a3, 0.012, 6, hwiGun.Scale(1.3))
		for _, d := range []float64{-1, 1} {
			m.Tube(a3, a3.Add(v3(0.04, d*0.02, -0.04)), 0.006, 4, hwiSteel)
		}
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0x60ff60), ith.P(-0.052, 0.05, -0.05), 0.008)
	}
}

func xwgManWeapon(m *Mesh, c *SFCtx, o xwgManOpt, r HDRig, b float64) {
	gun := xwgGunC
	fire := c.Fight && c.Atk > 0.4
	switch o.Gun {
	case xwgGLas, xwgGHell, xwgGFlamer, xwgGMelta, xwgGGL, xwgGSniper, xwgGPlasma:
		gx := r.HandL.Sub(r.HandR).Norm()
		o0 := r.HandR.Add(v3(-0.01, 0, 0.022))
		gf := FrameAlong(o0, o0.Add(gx), v3(0, 0, 1))
		xwgRifle(m, c, gf, o.Gun, fire)
		if o.Gun == xwgGHell {
			m.SetMat(MatFlat)
			m.TubePath([]V3{gf.P(-0.02, 0, -0.03), r.HandR.Add(v3(-0.05, -0.04, -0.08)), v3(-0.1, -0.08, 0.6), v3(-0.12, -0.05, 0.64)}, 0.006, 0.006, 5, hwiBlk)
		}
	case xwgGRipper:
		gf := Frame{r.HandR.Add(v3(0, 0.04, 0.02)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		m.SetMat(MatMetal)
		m.BevelBox(gf.At(0.08, 0, 0), 0.12, 0.035, 0.045, 0.01, gun, gun.Scale(1.2))
		m.Tube(gf.P(0.18, 0, 0.012), gf.P(0.36, 0, 0.012), 0.022, 10, gun.Scale(0.9))
		m.LatheAxis(gf.P(0.34, 0, 0.012), gf.X, 0.04, [][2]float64{{0, 0.028}, {1, 0.03}}, 10, gun.Scale(1.15), true)
		m.LatheAxis(gf.P(0.08, -0.04, -0.06), v3(0, 1, 0), 0.08, [][2]float64{{0, 0.05}, {1, 0.05}}, 12, hwiBrass.Scale(0.8), true)
		m.SetMat(MatPaint)
		m.BevelBox(gf.At(0.25, 0, -0.04), 0.02, 0.03, 0.03, 0.006, xwgWood, xwgWood)
		m.SetMat(MatMetal)
		m.Extrude(gf, [][2]float64{{0.27, -0.03}, {0.44, -0.04}, {0.46, -0.05}, {0.27, -0.06}}, -0.006, 0.006, 0.002, xwgSilver, xwgSilver)
		if fire {
			m.GlowDot(hexc(0xffd070), gf.P(0.39, 0, 0.012), 0.05)
		}
	case xwgGPistol, xwgGSword, xwgGChain:
		ph := r.HandR
		if o.Gun != xwgGPistol {
			ph = r.HandL
		}
		pf := Frame{ph.Add(v3(0.0, 0, 0.018)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
		if o.Gun != xwgGPistol {
			pf = pf.Pitch(-0.5)
		}
		m.SetMat(MatMetal)
		m.BevelBox(pf.At(0.04, 0, 0.0), 0.05, 0.012, 0.02, 0.005, gun, gun.Scale(1.2))
		m.Tube(pf.P(0.08, 0, 0.006), pf.P(0.12, 0, 0.006), 0.008, 6, gun.Scale(0.9))
		m.BevelBox(pf.At(0.0, 0, -0.03).Pitch(-0.3), 0.012, 0.01, 0.025, 0.004, xwgWood, xwgWood)
		if fire && o.Gun == xwgGPistol {
			m.GlowDot(hexc(0xffd070), pf.P(0.13, 0, 0.006), 0.025)
		}
		if o.Gun != xwgGPistol {
			xwgBlade(m, c, r, o.Gun, o.Blade)
		}
	case xwgGAxe, xwgGTwin:
		xwgBlade(m, c, r, o.Gun, o.Blade)
		if o.Gun == xwgGTwin {
			d := v3(0.6, 0.1, -0.5).Norm()
			p := r.HandL
			m.SetMat(MatMetal)
			m.BevelBox(FrameAlong(p, p.Add(d), v3(0, 0, 1)).At(0.12, 0, 0), 0.12, 0.003, 0.012, 0.002, xwgSilver, xwgSilver)
		}
	case xwgGEvisc:
		xwgBlade(m, c, r, o.Gun, o.Blade)
	case xwgGStaff, xwgGLance:
		p := r.HandR
		top := p.Add(v3(0.03, 0, 0.42))
		bot := p.Add(v3(-0.01, 0, -0.6))
		if o.Gun == xwgGLance {
			top = p.Add(v3(0.55, 0.06, 0.12))
			bot = p.Add(v3(-0.25, -0.02, -0.06))
		}
		m.SetMat(MatMetal)
		m.Tube(bot, top, 0.012, 6, ternRGB(o.Gun == xwgGLance, xwgWood, hwiGun.Scale(1.3)))
		if o.Gun == xwgGStaff {
			psy := xwgOr(o.Psy, hwiBrass)
			m.SetMat(MatPaint)
			hwiSkull(m, top.Add(v3(0, 0, 0.02)), v3(1, 0, 0), 0.028, hwiBone)
			m.LatheAxis(top.Sub(v3(0, 0, 0.03)), v3(0, 0, 1), 0.03, [][2]float64{{0, 0.016}, {1, 0.024}}, 8, hwiBrass, true)
			if o.Psy != (RGB{}) {
				m.GlowDot(psy, top.Add(v3(0, 0, 0.08)), 0.03)
				if c.Fight {
					m.GlowDot(psy, top.Add(v3(0.05, 0, 0.08)), 0.05)
				}
			}
		} else {
			ld := top.Sub(bot).Norm()
			m.LatheAxis(top, ld, 0.09, [][2]float64{{0, 0.022}, {0.5, 0.03}, {1, 0.0}}, 8, hwiBrass, true)
			if fire {
				m.GlowDot(xwgFire, top.Add(ld.Mul(0.1)), 0.05)
			}
		}
	}
	if o.Psy != (RGB{}) && o.Gun != xwgGStaff {
		m.SetMat(MatFlat)
		m.GlowDot(o.Psy, r.HandL.Add(v3(0.02, 0, 0.02)), 0.025)
	}
}

func xwgRifle(m *Mesh, c *SFCtx, gf Frame, kind int, fire bool) {
	gun := xwgGunC
	m.SetMat(MatMetal)
	switch kind {
	case xwgGLas, xwgGHell, xwgGSniper:
		l := 1.0
		if kind == xwgGSniper {
			l = 1.45
			gun = hexc(0x1a1a1c)
		}
		if kind == xwgGHell {
			gun = hexc(0x222224)
		}
		m.BevelBox(gf.At(0.06, 0, 0), 0.08, 0.018, 0.026, 0.006, gun, gun.Scale(1.2))
		m.BevelBox(gf.At(0.2*l, 0, 0.002), 0.07*l, 0.015, 0.02, 0.005, gun.Scale(1.1), gun.Scale(1.25))
		m.Tube(gf.P(0.27*l, 0, 0.004), gf.P(0.34*l, 0, 0.004), 0.007, 8, gun.Scale(0.9))
		m.LatheAxis(gf.P(0.325*l, 0, 0.004), gf.X, 0.02, [][2]float64{{0, 0.011}, {1, 0.011}}, 8, gun.Scale(1.2), true)
		m.BevelBox(gf.At(0.06, 0, -0.045), 0.02, 0.014, 0.024, 0.005, gun.Scale(1.15), gun.Scale(1.3))
		m.BevelBox(gf.At(0.07, 0, 0.034), 0.03, 0.006, 0.008, 0.003, gun, gun)
		if kind == xwgGSniper {
			m.LatheAxis(gf.P(0.02, 0, 0.05), gf.X, 0.16, [][2]float64{{0, 0.014}, {0.2, 0.011}, {0.8, 0.011}, {1, 0.016}}, 8, hwiGun, true)
			m.GlowDot(hexc(0xff2020), gf.P(0.181, 0, 0.05), 0.006)
		}
		m.SetMat(MatPaint)
		stock := xwgWood
		if kind != xwgGLas {
			stock = gun.Scale(1.2)
		}
		m.Extrude(gf, [][2]float64{{-0.02, 0.012}, {-0.14, -0.01}, {-0.15, -0.055}, {-0.12, -0.06}, {-0.03, -0.025}}, -0.014, 0.014, 0.004, stock, stock.Scale(1.1))
		if fire {
			col := xwgLasR
			if kind == xwgGSniper {
				col = hexc(0xffd070)
			}
			m.GlowDot(col, gf.P(0.36*l, 0, 0.004), 0.025)
		}
	case xwgGFlamer:
		m.BevelBox(gf.At(0.08, 0, 0), 0.08, 0.02, 0.025, 0.006, gun, gun.Scale(1.2))
		m.LatheAxis(gf.P(0.14, 0, 0.004), gf.X, 0.16, [][2]float64{{0, 0.016}, {0.8, 0.014}, {1, 0.02}}, 8, gun.Scale(1.1), true)
		m.LatheAxis(gf.P(0.0, 0, -0.06), gf.X, 0.14, [][2]float64{{0, 0.022}, {0.1, 0.026}, {0.9, 0.026}, {1, 0.022}}, 10, hwiBrass, true)
		m.GlowDot(hexc(0x60a0ff), gf.P(0.305, 0, -0.01), 0.008)
		if c.Fight && c.Atk > 0.3 {
			for i := 1; i <= 3; i++ {
				t := float64(i)
				m.GlowDot(xwgFire, gf.P(0.3+0.08*t, 0, 0.004-0.008*t), 0.025+0.018*t)
			}
		}
	case xwgGMelta:
		m.BevelBox(gf.At(0.06, 0, 0), 0.08, 0.022, 0.03, 0.006, gun, gun.Scale(1.2))
		m.LatheAxis(gf.P(0.12, 0, 0.006), gf.X, 0.18, [][2]float64{{0, 0.03}, {0.3, 0.026}, {0.35, 0.032}, {0.45, 0.026}, {0.5, 0.032}, {0.6, 0.026}, {1, 0.02}}, 10, gun.Scale(1.15), true)
		m.LatheAxis(gf.P(-0.02, 0, -0.05), v3(0, 1, 0), 0.05, [][2]float64{{0, 0.025}, {1, 0.025}}, 10, hexc(0x6a6a6a), true)
		if fire {
			m.GlowDot(hexc(0xffe0a0), gf.P(0.32, 0, 0.006), 0.04)
		}
	case xwgGGL:
		m.BevelBox(gf.At(0.06, 0, 0), 0.08, 0.02, 0.026, 0.006, gun, gun.Scale(1.2))
		m.Tube(gf.P(0.12, 0, 0.006), gf.P(0.3, 0, 0.006), 0.022, 10, gun.Scale(1.1))
		m.LatheAxis(gf.P(0.05, 0, -0.04), gf.X, 0.06, [][2]float64{{0, 0.035}, {1, 0.035}}, 10, gun.Scale(1.25), true)
		m.SetMat(MatPaint)
		m.Extrude(gf, [][2]float64{{-0.02, 0.012}, {-0.14, -0.01}, {-0.15, -0.055}, {-0.12, -0.06}, {-0.03, -0.025}}, -0.014, 0.014, 0.004, xwgWood, xwgWood.Scale(1.1))
		if fire {
			m.GlowDot(hexc(0xffd070), gf.P(0.32, 0, 0.006), 0.035)
		}
	case xwgGPlasma:
		m.BevelBox(gf.At(0.06, 0, 0), 0.08, 0.022, 0.03, 0.006, gun, gun.Scale(1.2))
		m.Tube(gf.P(0.12, 0, 0.006), gf.P(0.32, 0, 0.006), 0.016, 10, gun.Scale(1.1))
		for i := 0; i < 4; i++ {
			x := 0.15 + float64(i)*0.04
			m.LatheAxis(gf.P(x, 0, 0.006), gf.X, 0.014, [][2]float64{{0, 0.026}, {1, 0.026}}, 10, gun.Scale(1.3), true)
		}
		m.SetMat(MatFlat)
		m.Glow(hexc(0x60c0ff), gf.P(0.15, 0.0265, -0.01), gf.P(0.29, 0.0265, -0.01), gf.P(0.29, 0.0265, 0.02), gf.P(0.15, 0.0265, 0.02))
		if fire {
			m.GlowDot(hexc(0x80d0ff), gf.P(0.34, 0, 0.006), 0.04)
		}
	}
}

func xwgBlade(m *Mesh, c *SFCtx, r HDRig, kind int, glow RGB) {
	p := r.HandR
	d := p.Sub(r.ElR).Norm()
	if !c.Fight && (kind == xwgGSword || kind == xwgGChain || kind == xwgGAxe || kind == xwgGTwin) {
		d = v3(0.55, 0, 0.83)
	}
	if kind == xwgGEvisc {
		d = r.HandL.Sub(r.HandR).Norm().Add(v3(0, 0, 0.6)).Norm()
	}
	bf := FrameAlong(p, p.Add(d), v3(0, 0, 1))
	m.SetMat(MatMetal)
	switch kind {
	case xwgGSword, xwgGTwin:
		m.Tube(p.Sub(d.Mul(0.05)), p.Add(d.Mul(0.03)), 0.01, 6, xwgLeath)
		m.BevelBox(bf.At(0.035, 0, 0), 0.008, 0.035, 0.008, 0.003, hwiBrass, hwiBrass)
		col := xwgSilver
		if glow != (RGB{}) {
			col = glow
		}
		m.SetMat(MatFlat)
		m.BevelBox(bf.At(0.2, 0, 0), 0.16, 0.012, 0.003, 0.002, col, col)
		if glow != (RGB{}) {
			m.Glow(col.Scale(1.1), bf.P(0.05, 0.004, 0.0035), bf.P(0.36, 0.0, 0.0035), bf.P(0.05, -0.004, 0.0035))
		}
	case xwgGChain, xwgGEvisc:
		l := 0.3
		w := 0.022
		if kind == xwgGEvisc {
			l, w = 0.55, 0.04
			m.Tube(p.Sub(d.Mul(0.12)), p.Add(d.Mul(0.04)), 0.012, 6, xwgLeath)
		} else {
			m.Tube(p.Sub(d.Mul(0.04)), p.Add(d.Mul(0.03)), 0.01, 6, xwgLeath)
		}
		m.BevelBox(bf.At(0.06, 0, 0), 0.04, w*0.9, 0.022, 0.006, hwiGun, hwiGun.Scale(1.2))
		m.BevelBox(bf.At(0.08+l/2, 0, 0), l/2, w*0.65, 0.008, 0.004, hwiSteel, hwiSteel)
		for i := 0; i < int(l/0.025); i++ {
			x := 0.1 + float64(i)*0.025
			m.Face(hwiSteel.Scale(0.75), bf.P(x, w*0.65, -0.008), bf.P(x+0.012, w*0.95, -0.008), bf.P(x+0.012, w*0.95, 0.008), bf.P(x, w*0.65, 0.008))
		}
		if kind == xwgGEvisc {
			m.SetMat(MatPaint)
			m.BevelBox(bf.At(0.02, 0, 0.0), 0.05, 0.04, 0.03, 0.01, xwgRed, xwgRed)
		}
	case xwgGAxe:
		top := p.Add(d.Mul(0.32))
		m.Tube(p.Sub(d.Mul(0.3)), top, 0.01, 6, hwiGun.Scale(1.3))
		af := FrameAlong(top, top.Add(d), v3(0, 0, 1))
		m.SetMat(MatPaint)
		var cog [][2]float64
		for i := 0; i <= 10; i++ {
			a := -math.Pi/2 + float64(i)/10*math.Pi
			rr := 0.075
			if i%2 == 1 {
				rr = 0.09
			}
			cog = append(cog, [2]float64{math.Cos(a) * rr, math.Sin(a) * rr})
		}
		m.ExtrudeZ(Frame{af.O, af.Y, af.X.Mul(-1), af.Z}, cog, -0.006, 0.006, 0.002, hwiSteel, hwiSteel.Scale(1.1))
		m.Sphere(top.X, top.Y, top.Z, 0.022, 8, hwiBrass)
	}
}

func xwgGuardBld(m *Mesh, k BKind, c *SFBCtx) bool {
	switch k {
	case BStable:
		xwgGMechCmd(m, c)
	case BSiege:
		xwgGTankDepot(m, c)
	case BAirbase:
		xwgGAirbase(m, c)
	case BCastle:
		xwgGRegHQ(m, c)
	case BSpecA:
		xwgGMars(m, c)
	case BSpecB:
		xwgGGiantBunker(m, c)
	case BDock:
		xwgDock(m, c, false)
	case BHouse:
		xwgPlasmaGen(m, c, false)
	case BLumber:
		xwgListen(m, c, false, 0)
	case BMining:
		xwgListen(m, c, false, 1)
	case BMill:
		xwgListen(m, c, false, 2)
	case BFarm:
		xwgFarm(m, c, false)
	case BNursery:
		xwgGroxPen(m, c, false)
	case BDefInf:
		xwgTurret(m, c, false, xwgTwHB)
	case BDefVeh:
		xwgTurret(m, c, false, xwgTwLas)
	case BDefAir:
		xwgTurret(m, c, false, xwgTwAA)
	case BTower:
		xwgWatch(m, c, false)
	case BBlacksmith:
		xwgGTactica(m, c)
	case BMarket:
		xwgGDepot(m, c)
	case BMonastery:
		xwgGTelepathica(m, c)
	case BUniversity:
		xwgGIndustry(m, c)
	case BWonder:
		xwgGMagnus(m, c)
	default:
		return false
	}
	return true
}

func xwgSisBld(m *Mesh, k BKind, c *SFBCtx) bool {
	switch k {
	case BDock:
		xwgDock(m, c, true)
	case BHouse:
		xwgPlasmaGen(m, c, true)
	case BLumber:
		xwgListen(m, c, true, 0)
	case BMining:
		xwgListen(m, c, true, 1)
	case BMill:
		xwgListen(m, c, true, 2)
	case BFarm:
		xwgFarm(m, c, true)
	case BNursery:
		xwgGroxPen(m, c, true)
	case BDefInf:
		xwgTurret(m, c, true, xwgTwInferno)
	case BDefVeh:
		xwgTurret(m, c, true, xwgTwFusion)
	case BDefAir:
		xwgTurret(m, c, true, xwgTwAA)
	case BTower:
		xwgWatch(m, c, true)
	case BStable:
		xwgSManufactorum(m, c)
	case BSiege:
		xwgSTankDepot(m, c)
	case BBlacksmith:
		xwgSSanctuary(m, c)
	case BMarket:
		xwgSDepot(m, c)
	case BMonastery:
		xwgSShrine(m, c)
	case BUniversity:
		xwgSReliquary(m, c)
	case BCastle:
		xwgSLivingSaint(m, c)
	case BSpecA:
		xwgSHereticus(m, c)
	case BSpecB:
		xwgSStatue(m, c)
	case BAirbase:
		xwgSAirbase(m, c)
	case BWonder:
		xwgSPalace(m, c)
	default:
		return false
	}
	return true
}

func xwgOrgan(m *Mesh, p V3, w, h float64, n int, gold, dark RGB) {
	old := m.SetMat(MatMetal)
	m.BevelBox(WorldFrame().At(p.X, p.Y, p.Z+0.05), 0.08, w/2+0.03, 0.05, 0.012, dark, dark)
	for i := 0; i < n; i++ {
		t := float64(i)/float64(n-1) - 0.5
		y := p.Y + t*w
		hh := h * (1 - 0.5*math.Abs(t)*2*0.6)
		r := w / float64(n) * 0.42
		q := v3(p.X, y, p.Z+0.1)
		m.LatheAxis(q, v3(0, 0, 1), hh, [][2]float64{{0, r}, {0.9, r}, {0.93, r * 1.25}, {1, r * 1.2}}, 8, gold.Scale(0.9+0.1*float64(i%2)), false)
		m.SetMat(MatFlat)
		m.LatheAxis(q.Add(v3(0, 0, hh*0.995)), v3(0, 0, 1), 0.001, [][2]float64{{0, r * 0.9}, {1, r * 0.9}}, 8, hexc(0x1a1010), true)
		m.SetMat(MatMetal)
	}
	m.SetMat(old)
}

func xwgRotunda(m *Mesh, cx, cy, z0, r, h float64, n int, st xwgBSty) float64 {
	c := v3(cx, cy, z0)
	m.SetMat(MatMarble)
	m.LatheAxis(c, v3(0, 0, 1), 0.12, [][2]float64{{0, r * 1.12}, {0.5, r * 1.1}, {0.55, r * 1.04}, {1, r * 1.04}}, 16, st.Wall.Scale(0.92), true)
	m.SetMat(MatFlat)
	m.LatheAxis(c.Add(v3(0, 0, 0.12)), v3(0, 0, 1), h-0.12, [][2]float64{{0, r * 0.7}, {1, r * 0.7}}, 12, st.Wall.Scale(0.45), false)
	m.SetMat(MatMarble)
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		q := c.Add(v3(math.Cos(a)*r*0.92, math.Sin(a)*r*0.92, 0.12))
		m.LatheAxis(q, v3(0, 0, 1), h-0.2, [][2]float64{{0, r * 0.07}, {0.05, r * 0.06}, {0.95, r * 0.05}, {1, r * 0.07}}, 6, st.Wall, false)
	}
	top := z0 + h - 0.08
	m.LatheAxis(v3(cx, cy, top), v3(0, 0, 1), 0.12, [][2]float64{{0, r * 1.02}, {1, r * 1.06}}, 16, st.Wall, true)
	m.SetMat(MatMetal)
	m.LatheAxis(v3(cx, cy, top+0.1), v3(0, 0, 1), 0.03, [][2]float64{{0, r * 1.08}, {1, r * 1.08}}, 16, st.Trim, false)
	m.SetMat(MatTile)
	dh := r * 0.85
	var prof [][2]float64
	for i := 0; i <= 6; i++ {
		a := float64(i) / 6 * math.Pi / 2
		prof = append(prof, [2]float64{math.Sin(a), r * 1.0 * math.Cos(a)})
	}
	m.LatheAxis(v3(cx, cy, top+0.12), v3(0, 0, 1), dh, prof, 16, st.Roof, true)
	return top + 0.12 + dh
}

func xwgEmperor(m *Mesh, p V3, h float64, stone, gold RGB) {
	old := m.SetMat(MatMetal)
	W := WorldFrame().At(p.X, p.Y, p.Z)
	k := h
	m.SetMat(MatMarble)
	m.BevelBox(W.At(-0.02*k, 0, 0.12*k), 0.2*k, 0.24*k, 0.12*k, 0.02*k, stone.Scale(0.9), stone)
	m.BevelBox(W.At(-0.17*k, 0, 0.55*k), 0.05*k, 0.22*k, 0.32*k, 0.02*k, stone, stone)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(W.At(-0.02*k, d*0.2*k, 0.34*k), 0.16*k, 0.03*k, 0.08*k, 0.01*k, stone, stone)
		hwiSpire(m, W.P(-0.17*k, d*0.2*k, 0.87*k), 0.03*k, 0.14*k, 6, stone)
	}
	m.SetMat(MatMetal)
	hp := W.P(-0.2*k, 0, 0.82*k)
	m.LatheAxis(hp, v3(1, 0, 0), 0.02*k, [][2]float64{{0, 0.2 * k}, {1, 0.2 * k}}, 16, gold.Scale(0.85), true)
	for i := 0; i < 12; i++ {
		a := float64(i) / 12 * 2 * math.Pi
		d := v3(0, math.Cos(a), math.Sin(a))
		m.Tube(hp.Add(d.Mul(0.18*k)), hp.Add(d.Mul(0.3*k)), 0.012*k, 4, gold)
	}
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		m.HDLimb(W.P(-0.06*k, d*0.08*k, 0.3*k), W.P(0.14*k, d*0.09*k, 0.3*k), v3(0, 0, 1), 0.08*k, 0.08*k, 0.075*k, 0.075*k, 0.065*k, 0.065*k, 0.01*k, gold)
		m.HDLimb(W.P(0.14*k, d*0.09*k, 0.3*k), W.P(0.16*k, d*0.09*k, 0.05*k), v3(1, 0, 0), 0.065*k, 0.065*k, 0.06*k, 0.06*k, 0.055*k, 0.06*k, 0.01*k, gold)
		m.BevelBox(W.At(0.19*k, d*0.09*k, 0.03*k), 0.06*k, 0.04*k, 0.03*k, 0.01*k, gold.Scale(0.9), gold)
		sp := W.P(-0.07*k, d*0.15*k, 0.63*k)
		m.LatheAxis(sp.Add(v3(0, -d*0.02*k, -0.02*k)), v3(0, d*0.6, 0.8).Norm(), 0.05*k, [][2]float64{{0, 0.075 * k}, {0.5, 0.065 * k}, {1, 0.03 * k}}, 10, gold.Scale(1.08), true)
		m.HDLimb(W.P(-0.07*k, d*0.18*k, 0.62*k), W.P(0.0, d*0.2*k, 0.44*k), v3(1, 0, 0), 0.05*k, 0.05*k, 0.045*k, 0.045*k, 0.04*k, 0.04*k, 0.008*k, gold)
		m.HDLimb(W.P(0.0, d*0.2*k, 0.44*k), W.P(0.12*k, d*0.14*k, 0.42*k), v3(0, 0, 1), 0.045*k, 0.045*k, 0.04*k, 0.04*k, 0.035*k, 0.035*k, 0.008*k, gold)
	}
	m.LatheAxis(W.P(-0.07*k, 0, 0.28*k), v3(0, 0, 1), 0.38*k, [][2]float64{{0, 0.11 * k}, {0.4, 0.1 * k}, {0.8, 0.135 * k}, {1, 0.1 * k}}, 12, gold, true)
	exuICrestX(m, W.P(0.05*k, 0, 0.55*k), 0.12*k, gold.Scale(1.15))
	m.Tube(W.P(-0.06*k, 0, 0.64*k), W.P(-0.06*k, 0, 0.72*k), 0.03*k, 6, gold.Scale(0.95))
	hp2 := W.P(-0.05*k, 0, 0.77*k)
	m.Ellipsoid(hp2.Add(v3(0, 0, -0.045*k)), hp2.Add(v3(0.005*k, 0, 0.045*k)), 0.045*k, 10, gold.Scale(1.05))
	m.Torus(hp2.Add(v3(0, 0, 0.02*k)), v3(0, 0, 1), 0.045*k, 0.008*k, 10, 4, gold.Scale(1.2))
	m.Tube(W.P(0.16*k, 0, 0.0), W.P(0.16*k, 0, 0.42*k), 0.012*k, 5, hwiSteel.Scale(1.2))
	m.BevelBox(W.At(0.16*k, 0, 0.43*k), 0.015*k, 0.07*k, 0.012*k, 0.004*k, gold, gold)
	m.SetMat(old)
}

func xwgSManufactorum(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	age := float64(c.Age)
	xwgPlinth(m, s, st)
	hx, hy, L, Wd := s*0.42, s*0.42, s*0.62, s*0.5
	H := 0.95 + 0.05*age
	xwgSHall(m, hx, hy, 0.08, L, Wd, H, 0.5, 4, st, false)
	ff := xwgWX(hx, hy, L)
	gf := xwgFr(ff, 0, 0, 0.08)
	m.SetMat(MatMarble)
	m.Extrude(gf, hwiArch(Wd*0.7, 0.86, 6), 0, 0.06, 0.015, st.Wall.Scale(0.9), st.Wall)
	m.SetMat(MatMetal)
	m.Extrude(gf, hwiArch(Wd*0.56, 0.72, 6), 0.06, 0.07, 0.006, st.Dark, st.Dark)
	for z := 0.06; z < 0.6; z += 0.1 {
		m.Groove(gf.P(-Wd*0.26, 0.072, z), gf.P(Wd*0.26, 0.072, z), ff.Y, 0.008, st.Trim.Scale(0.6))
	}
	xwgSkullCog(m, ff, 0, H+0.2, 0.13, st.Trim, hwiBone)
	for _, d := range []float64{-1, 1} {
		hwiButtress(m, ff, d*(Wd/2-0.02), 0.08, H, 0.12, 0.07, st.Wall.Scale(0.95), st.Wall)
		hwiSpire(m, ff.P(d*(Wd/2-0.02), 0.06, H+0.02), 0.04, 0.3, 6, st.Wall)
	}
	for i, y := range []float64{-0.25, 0.25} {
		p := v3(hx-L*0.38, hy+y*Wd, 0.08)
		xwgStack(m, p, 0.07, H+0.7+0.1*age, st.Metal, true)
		m.SetMat(MatMarble)
		m.ExtrudeZ(WorldFrame().At(p.X, p.Y, 0), secOctC(0.24, 0.24, 0.05), 0.08, H*0.6, 0.012, st.Wall, st.Wall)
		hwiSpire(m, v3(p.X+0.08, p.Y+0.08, H*0.6), 0.03, 0.2, 6, st.Wall)
		_ = i
	}
	xwgGantry(m, v3(s*0.86, s*0.12, 0.08), v3(s*0.86, s*0.6, 0.08), 1.05, st.Dark)
	xwgBarrels(m, v3(s*0.14, s*0.84, 0.08), v3(1, 0, 0), 3, []RGB{st.Dark, hexc(0x6a3a2a)})
	xwgCrates(m, v3(s*0.5, s*0.84, 0.08), 0.2, hexc(0x5a3e28))
	xwgBrazier(m, v3(s*0.9, s*0.74, 0.08), 0.22, st.Trim)
	xwgFlag(m, v3(s*0.95, s*0.95, 0.08), 0.85, c.PC, st.Trim)
}

func xwgSTankDepot(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	age := float64(c.Age)
	xwgPlinth(m, s, st)
	hx, hy, L, Wd := s*0.4, s*0.44, s*0.66, s*0.52
	H := 1.2 + 0.05*age
	xwgSHall(m, hx, hy, 0.08, L, Wd, H, 0.7, 5, st, false)
	ff := xwgWX(hx, hy, L)
	gf := xwgFr(ff, 0, 0, 0.08)
	m.SetMat(MatMarble)
	m.Extrude(gf, hwiArch(Wd*0.72, 1.15, 6), 0, 0.06, 0.015, st.Wall.Scale(0.9), st.Wall)
	m.SetMat(MatMetal)
	m.Extrude(gf, hwiArch(Wd*0.6, 1.0, 6), 0.06, 0.07, 0.006, st.Dark, st.Dark)
	m.Groove(gf.P(0, 0.072, 0), gf.P(0, 0.072, 0.95), ff.Y, 0.012, st.Trim)
	hwiRose(m, ff, 0, H+0.2, 0.16, st.Wall, hexc(0xff8050))
	for _, d := range []float64{-1, 1} {
		hwiButtress(m, ff, d*(Wd/2-0.02), 0.08, H, 0.14, 0.08, st.Wall.Scale(0.95), st.Wall)
		hwiSpire(m, ff.P(d*(Wd/2-0.02), 0.07, H+0.02), 0.045, 0.34, 6, st.Wall)
	}
	fr := xwgWY(hx, hy, Wd)
	for i := 1; i < 5; i++ {
		x := -L/2 + L*float64(i)/5
		hwiFlyingButtress(m, v3(hx-x, hy+Wd/2+0.3, 0.08), v3(hx-x, hy+Wd/2+0.01, H-0.12), 0.8, 0.06, st.Wall.Scale(0.95), st.Wall)
	}
	_ = fr
	xwgOrgan(m, v3(hx-L*0.25, hy, H+0.3), Wd*0.5, 0.75+0.1*age, 9, st.Trim, st.Dark)
	xwgSTower(m, s*0.86, s*0.14, 0.08, 0.36, 1.7+0.15*age, 0.6, st, 1)
	xwgBrazier(m, v3(s*0.9, s*0.42, 0.08), 0.24, st.Trim)
	xwgBrazier(m, v3(s*0.9, s*0.74, 0.08), 0.24, st.Trim)
	xwgFlag(m, v3(s*0.95, s*0.95, 0.08), 1.0, c.PC, st.Trim)
}

func xwgSSanctuary(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	age := float64(c.Age)
	xwgPlinth(m, s, st)
	hx, hy, L, Wd := s*0.38, s*0.44, s*0.5, s*0.48
	H := 0.95
	xwgSHall(m, hx, hy, 0.08, L, Wd, H, 0.5, 3, st, true)
	px := hx + L/2 + 0.22
	m.SetMat(MatMarble)
	m.ExtrudeZ(WorldFrame().At(px, hy, 0), secOctC(0.5, Wd*0.95, 0.02), 0.08, 0.14, 0.01, st.Wall.Scale(0.9), st.Wall)
	for _, y := range []float64{-0.42, -0.14, 0.14, 0.42} {
		q := v3(px+0.16, hy+y*Wd, 0.14)
		m.LatheAxis(q, v3(0, 0, 1), H-0.14, [][2]float64{{0, 0.05}, {0.05, 0.04}, {0.95, 0.035}, {1, 0.05}}, 8, st.Wall, false)
	}
	m.BevelBox(WorldFrame().At(px, hy, H+0.02), 0.25, Wd*0.5, 0.04, 0.01, st.Wall, st.Wall)
	m.Extrude(Frame{v3(px+0.25, hy, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-Wd * 0.5, H + 0.06}, {Wd * 0.5, H + 0.06}, {0, H + 0.36}}, 0, 0.5, 0.01, st.Wall, st.Wall)
	m.SetMat(MatTile)
	hwiGable(m, WorldFrame().At(px, hy, H+0.06), 0.5, Wd, 0.3, 0.03, st.Roof)
	m.SetMat(MatMetal)
	hwiFleur(m, Frame{v3(px+0.26, hy, H+0.18), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.08, 0.012, st.Trim)
	for _, d := range []float64{-1, 1} {
		p := v3(s*0.88, hy+d*0.4, 0.08)
		m.SetMat(MatMarble)
		m.BevelBox(WorldFrame().At(p.X, p.Y, 0.2), 0.08, 0.12, 0.12, 0.015, st.Wall.Scale(0.9), st.Wall)
		hwiStormAutogun(m, &SFCtx{PC: c.PC}, Frame{p.Add(v3(0, 0, 0.36)), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, 0.7)
		hwiPurity(m, p.Add(v3(0.081, 0, 0.22)), v3(1, 0, 0), 0.15)
	}
	xwgBrazier(m, v3(s*0.9, s*0.86, 0.08), 0.3, st.Trim)
	xwgSTower(m, s*0.16, s*0.84, 0.08, 0.3, 1.35+0.12*age, 0.5, st, 2)
	xwgFlag(m, v3(s*0.92, s*0.08, 0.08), 0.8, c.PC, st.Trim)
}

func xwgSDepot(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	xwgPlinth(m, s, st)
	hx, hy, L, Wd := s*0.32, s*0.4, s*0.5, s*0.5
	xwgSHall(m, hx, hy, 0.08, L, Wd, 0.85, 0.5, 3, st, true)
	fy := xwgWY(hx, hy, Wd)
	for _, x := range []float64{-L * 0.28, L * 0.28} {
		gf := xwgFr(fy, x, 0, 0.08)
		m.SetMat(MatMarble)
		m.Extrude(gf, hwiArch(0.36, 0.48, 5), 0, 0.05, 0.012, st.Wall.Scale(0.9), st.Wall)
		m.SetMat(MatPlank)
		m.Extrude(gf, hwiArch(0.28, 0.4, 5), 0.05, 0.062, 0.005, hexc(0x5a3e28), hexc(0x5a3e28))
	}
	xwgCart(m, v3(s*0.72, s*0.2, 0.08), hexc(0x5a3e28), hexc(0xe4ddcc))
	xwgCart(m, v3(s*0.82, s*0.72, 0.08), hexc(0x5a3e28), hexc(0xa02020))
	xwgCrates(m, v3(s*0.62, s*0.82, 0.08), 0.1, hexc(0x6a4a30))
	xwgCrates(m, v3(s*0.12, s*0.82, 0.08), -0.3, hexc(0x6a4a30))
	m.SetMat(MatCloth)
	for i := 0; i < 4; i++ {
		p := v3(s*0.4+float64(i%2)*0.12, s*0.86+float64(i/2)*0.06, 0.08)
		m.LatheAxis(p, v3(0, 0, 1), 0.16, [][2]float64{{0, 0.05}, {0.5, 0.06}, {0.85, 0.045}, {1, 0.02}}, 8, hexc(0xc8b890), true)
	}
	gx, gy := s*0.9, s*0.46
	m.SetMat(MatMarble)
	for _, d := range []float64{-1, 1} {
		m.BevelBox(WorldFrame().At(gx, gy+d*0.3, 0.55), 0.07, 0.07, 0.47, 0.015, st.Wall, st.Wall)
		hwiSpire(m, v3(gx, gy+d*0.3, 1.02), 0.05, 0.22, 6, st.Wall)
	}
	m.Extrude(Frame{v3(gx, gy, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.37, 0.8}, {0.37, 0.8}, {0.37, 0.9}, {0, 1.05}, {-0.37, 0.9}}, -0.05, 0.05, 0.01, st.Wall, st.Wall)
	m.SetMat(MatMetal)
	m.LatheAxis(v3(gx, gy, 0.58), v3(0, 0, 1), 0.18, [][2]float64{{0, 0.08}, {0.2, 0.07}, {0.7, 0.045}, {1, 0.02}}, 10, st.Trim.Scale(0.85), true)
	xwgBrazier(m, v3(s*0.92, s*0.1, 0.08), 0.22, st.Trim)
	xwgFlag(m, v3(s*0.95, s*0.95, 0.08), 0.85, c.PC, st.Trim)
}

func xwgSShrine(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	age := float64(c.Age)
	xwgPlinth(m, s, st)
	cx, cy := s*0.5, s*0.5
	W := WorldFrame()
	ar := s * 0.38
	H := 1.4 + 0.12*age
	m.SetMat(MatMarble)
	n := 7
	for i := 0; i < n; i++ {
		a0 := math.Pi/2 + float64(i)/float64(n)*math.Pi
		a1 := math.Pi/2 + float64(i+1)/float64(n)*math.Pi
		am := (a0 + a1) / 2
		p0 := v3(cx-0.1+math.Cos(a0)*ar, cy+math.Sin(a0)*ar, 0)
		p1 := v3(cx-0.1+math.Cos(a1)*ar, cy+math.Sin(a1)*ar, 0)
		f := FrameAlong(p0, p1, v3(0, 0, 1))
		l := p1.Sub(p0).Len()
		m.BevelBox(f.At(l/2, 0, (0.08+H)/2), l/2+0.02, 0.08, (H-0.08)/2, 0.012, st.Wall, st.Wall)
		nrm := v3(-math.Cos(am), -math.Sin(am), 0)
		wf := hwiWallFrame(f.P(l/2, 0, 0).Add(nrm.Mul(0.08)), f.X.Mul(-1), nrm)
		hwiWindow(m, wf, 0, H*0.35, l*0.3, H*0.4, st.Wall, st.Glass[i%3], true)
		op := v3(cx-0.1+math.Cos(a0)*(ar+0.1), cy+math.Sin(a0)*(ar+0.1), 0.08)
		m.BevelBox(W.At(op.X, op.Y, (0.08+H)/2+0.05), 0.07, 0.07, (H-0.08)/2+0.05, 0.012, st.Wall.Scale(0.95), st.Wall)
		hwiSpire(m, op.Add(v3(0, 0, H+0.02)), 0.05, 0.3+0.05*age, 6, st.Wall)
	}
	xwgHalfDome(m, v3(cx-0.1, cy, H), ar+0.1, ar*0.6, st.Roof)
	m.SetMat(MatMetal)
	hwiFleurTop(m, v3(cx-0.1-ar*0.3, cy, H+ar*0.55), 0.07, st.Trim)
	for i := 0; i < 3; i++ {
		w := s*0.5 - 0.14*float64(i)
		m.SetMat(MatMarble)
		m.ExtrudeZ(W.At(cx+0.05, cy, 0), secOctC(w, w*1.1, 0.04), 0.08+0.08*float64(i), 0.16+0.08*float64(i), 0.012, st.Wall.Scale(0.9), st.Wall)
	}
	m.SetMat(MatPaint)
	m.Face(hwiSoBRed, v3(cx+0.05+s*0.25, cy-0.15, 0.081), v3(s*0.98, cy-0.15, 0.081), v3(s*0.98, cy+0.15, 0.081), v3(cx+0.05+s*0.25, cy+0.15, 0.081))
	xwgEmperor(m, v3(cx+0.0, cy, 0.32), 1.15+0.08*age, st.Wall, hexc(0xd8b048))
	for _, q := range [][2]float64{{0.82, 0.2}, {0.82, 0.8}, {0.68, 0.12}, {0.68, 0.88}} {
		xwgBrazier(m, v3(s*q[0], s*q[1], 0.08), 0.2, st.Trim)
	}
	xwgFlag(m, v3(s*0.95, s*0.05, 0.08), 0.9, c.PC, st.Trim)
	xwgFlag(m, v3(s*0.05, s*0.95, 0.08), 0.9, c.PC, st.Trim)
}

func xwgHalfDome(m *Mesh, p V3, r, h float64, col RGB) {
	old := m.SetMat(MatTile)
	nu, nv := 8, 4
	pt := func(i, j int) V3 {
		a := math.Pi/2 + float64(i)/float64(nu)*math.Pi
		b := float64(j) / float64(nv) * math.Pi / 2
		return p.Add(v3(math.Cos(a)*math.Cos(b)*r, math.Sin(a)*math.Cos(b)*r, math.Sin(b)*h))
	}
	for i := 0; i < nu; i++ {
		for j := 0; j < nv; j++ {
			m.Face(col, pt(i, j), pt(i+1, j), pt(i+1, j+1), pt(i, j+1))
		}
	}
	m.SetMat(old)
}

func xwgSReliquary(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	age := float64(c.Age)
	W := WorldFrame()
	xwgPlinth(m, s, st)
	xwgSHall(m, s*0.2, s*0.5, 0.08, s*0.24, s*0.8, 0.75, 0.35, 0, st, false)
	fx := xwgWX(s*0.2, s*0.5, s*0.24)
	for i, y := range []float64{-0.8, -0.4, 0.4, 0.8} {
		hwiWindow(m, fx, y, 0.25, 0.1, 0.3, st.Wall, st.Glass[i%3], true)
	}
	xwgSHall(m, s*0.58, s*0.18, 0.08, s*0.56, s*0.24, 0.75, 0.35, 3, st, false)
	cx, cy := s*0.6, s*0.6
	m.SetMat(MatMarble)
	for i := 0; i < 2; i++ {
		w := 0.9 - 0.16*float64(i)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(w, w, 0.06), 0.08+0.08*float64(i), 0.16+0.08*float64(i), 0.012, st.Wall.Scale(0.9), st.Wall)
	}
	ch := 1.2 + 0.08*age
	cw := 0.32
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		p := v3(cx+q[0]*cw, cy+q[1]*cw, 0.24)
		m.BevelBox(W.At(p.X, p.Y, (0.24+ch)/2), 0.04, 0.04, (ch-0.24)/2, 0.01, st.Wall, st.Wall)
		hwiSpire(m, v3(p.X, p.Y, ch+0.08), 0.04, 0.28, 6, st.Wall)
	}
	for _, fr := range []Frame{xwgWX(cx, cy, 2*cw), xwgWY(cx, cy, 2*cw), hwiWallFrame(v3(cx-cw, cy, 0), v3(0, -1, 0), v3(-1, 0, 0)), hwiWallFrame(v3(cx, cy-cw, 0), v3(1, 0, 0), v3(0, -1, 0))} {
		m.SetMat(MatMarble)
		m.Extrude(Frame{fr.O, fr.X, fr.Y.Mul(-1), fr.Z}, [][2]float64{{-cw - 0.03, ch - 0.25}, {cw + 0.03, ch - 0.25}, {cw + 0.03, ch + 0.08}, {0, ch + 0.32}, {-cw - 0.03, ch + 0.08}, {-cw + 0.04, ch - 0.18}, {0, ch - 0.02}, {cw - 0.04, ch - 0.18}}, -0.02, 0.03, 0.008, st.Wall, st.Wall)
	}
	m.ExtrudeZ(W.At(cx, cy, 0), secOctC(2*cw+0.1, 2*cw+0.1, 0.08), ch, ch+0.08, 0.012, st.Wall, st.Wall)
	m.SetMat(MatTile)
	m.LatheAxis(v3(cx, cy, ch+0.08), v3(0, 0, 1), 0.75+0.1*age, [][2]float64{{0, cw * 1.05}, {0.1, cw * 0.9}, {1, 0}}, 8, st.Roof, true)
	m.SetMat(MatMetal)
	hwiFleurTop(m, v3(cx, cy, ch+0.83+0.1*age), 0.07, st.Trim)
	rp := W.At(cx, cy, 0.24)
	m.BevelBox(rp.At(0, 0, 0.14), 0.2, 0.13, 0.12, 0.02, st.Trim.Scale(0.85), st.Trim)
	m.Extrude(Frame{rp.P(0, 0, 0.26), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-0.13, 0}, {0.13, 0}, {0, 0.1}}, -0.2, 0.2, 0.01, st.Trim, st.Trim.Scale(1.1))
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xffe8a0), rp.P(0.21, 0, 0.16), 0.05)
	hwiSkull(m, rp.P(0.205, 0, 0.12), v3(1, 0, 0), 0.04, hwiBone)
	for i := 0; i < 4; i++ {
		xwgBrazier(m, v3(s*0.94, s*0.34+float64(i)*s*0.17, 0.08), 0.16, st.Trim)
	}
	xwgFlag(m, v3(s*0.08, s*0.08, 0.08), 0.85, c.PC, st.Trim)
}

func xwgSLivingSaint(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	age := float64(c.Age)
	W := WorldFrame()
	xwgPlinth(m, s, st)
	cx, cy := s*0.5, s*0.5
	m.SetMat(MatMarble)
	for i := 0; i < 3; i++ {
		r := s*0.42 - 0.12*float64(i)
		m.LatheAxis(v3(cx, cy, 0.08+0.07*float64(i)), v3(0, 0, 1), 0.07, [][2]float64{{0, r}, {1, r}}, 16, st.Wall.Scale(0.9+0.04*float64(i)), true)
	}
	top := xwgRotunda(m, cx, cy, 0.29, s*0.27, 1.25+0.08*age, 10, st)
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xffc060), v3(cx, cy, 0.7), 0.14)
	m.SetMat(MatMarble)
	m.LatheAxis(v3(cx, cy, top-0.04), v3(0, 0, 1), 0.2, [][2]float64{{0, 0.14}, {1, 0.1}}, 8, st.Wall, true)
	hwiSaintStatue(m, v3(cx, cy, top+0.16), 1.1+0.15*age, hexc(0xd8b048), hexc(0xffe080))
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		p := v3(cx+q[0]*s*0.38, cy+q[1]*s*0.38, 0.08)
		m.SetMat(MatMarble)
		m.BevelBox(W.At(p.X, p.Y, 0.35), 0.07, 0.07, 0.27, 0.012, st.Wall, st.Wall)
		hwiSpire(m, p.Add(v3(0, 0, 0.62)), 0.06, 0.4, 6, st.Wall)
	}
	xwgBrazier(m, v3(s*0.92, s*0.5, 0.08), 0.26, st.Trim)
	xwgFlag(m, v3(s*0.92, s*0.2, 0.08), 0.9, c.PC, st.Trim)
	xwgFlag(m, v3(s*0.92, s*0.8, 0.08), 0.9, c.PC, st.Trim)
}

func xwgSHereticus(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	st.Wall = hexc(0x3a383c)
	st.Roof = hexc(0x1e1c20)
	st.Trim = hexc(0xb8b8c0)
	st.Glass = []RGB{hexc(0xff3020), hexc(0xff6030), hexc(0xc02020)}
	age := float64(c.Age)
	xwgPlinth(m, s, st)
	hx, hy, L, Wd := s*0.4, s*0.42, s*0.62, s*0.44
	H := 1.15 + 0.05*age
	xwgSHall(m, hx, hy, 0.08, L, Wd, H, 0.65, 4, st, true)
	ff := xwgWX(hx, hy, L)
	xwgKrsI(m, xwgFr(ff, 0, 0.06, H+0.25), 0.22, st.Trim)
	for _, d := range []float64{-1, 1} {
		tx, ty := hx+L/2-0.15, hy+d*(Wd/2+0.16)
		xwgSTower(m, tx, ty, 0.08, 0.34, 2.0+0.2*age, 0.7, st, 0)
	}
	for _, d := range []float64{-1, 1} {
		p := v3(s*0.86, hy+d*0.55, 0.08)
		m.SetMat(MatLog)
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * math.Pi
			m.Tube(p.Add(v3(math.Cos(a)*0.14, math.Sin(a)*0.14-0.07, 0.03)), p.Add(v3(-math.Cos(a)*0.14, -math.Sin(a)*0.14+0.07, 0.06)), 0.025, 5, hexc(0x5a3e28))
		}
		m.Tube(p, p.Add(v3(0, 0, 0.6)), 0.025, 6, hexc(0x4a3420))
		m.Tube(p.Add(v3(0, -0.1, 0.48)), p.Add(v3(0, 0.1, 0.48)), 0.02, 5, hexc(0x4a3420))
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff6020), p.Add(v3(0, 0, 0.14)), 0.14)
		m.GlowDot(hexc(0xffc040), p.Add(v3(0, 0, 0.1)), 0.08)
	}
	m.SetMat(MatMetal)
	for i := 0; i < 7; i++ {
		y := hy - 0.3 + float64(i)*0.1
		m.Tube(v3(s*0.95, y, 0.08), v3(s*0.95, y, 0.5), 0.01, 4, hexc(0x2a2a2a))
		hwiSpire(m, v3(s*0.95, y, 0.5), 0.015, 0.06, 4, hexc(0x2a2a2a))
	}
	m.Tube(v3(s*0.95, hy-0.32, 0.3), v3(s*0.95, hy+0.32, 0.3), 0.01, 4, hexc(0x2a2a2a))
	xwgFlag(m, v3(s*0.08, s*0.92, 0.08), 1.0, hexc(0x8e1b1b), st.Trim)
	xwgFlag(m, v3(s*0.92, s*0.08, 0.08), 1.0, c.PC, st.Trim)
}

func xwgKrsI(m *Mesh, fr Frame, s float64, col RGB) {
	old := m.SetMat(MatMetal)
	m.BevelBox(fr, s*0.12, 0.02, s, s*0.03, col, col)
	for _, z := range []float64{-0.75, 0, 0.75} {
		w := 0.5
		if z == 0 {
			w = 0.7
		}
		m.BevelBox(xwgFr(fr, 0, 0.005, z*s), s*w, 0.022, s*0.08, s*0.02, col, col)
	}
	hwiSkull(m, fr.P(0, 0.03, 0), fr.Y, s*0.22, hwiBone)
	m.SetMat(old)
}

func xwgSStatue(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	age := float64(c.Age)
	W := WorldFrame()
	xwgPlinth(m, s, st)
	cx, cy := s*0.48, s*0.5
	z := 0.08
	for i := 0; i < 3; i++ {
		w := s*0.72 - 0.4*float64(i)
		h := 0.22
		m.SetMat(MatMarble)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(w, w, w*0.1), z, z+h, 0.015, st.Wall.Scale(0.92), st.Wall)
		m.SetMat(MatMetal)
		m.ExtrudeZ(W.At(cx, cy, 0), secOctC(w+0.03, w+0.03, w*0.1), z+h-0.03, z+h, 0.006, st.Trim.Scale(0.8), st.Trim)
		z += h
	}
	m.SetMat(MatPaint)
	m.Face(hwiSoBRed, v3(cx+s*0.36, cy-0.2, 0.081), v3(s*0.98, cy-0.2, 0.081), v3(s*0.98, cy+0.2, 0.081), v3(cx+s*0.36, cy+0.2, 0.081))
	for _, fr := range []Frame{xwgWX(cx, cy, s*0.72), xwgWY(cx, cy, s*0.72)} {
		for _, x := range []float64{-0.6, 0, 0.6} {
			m.SetMat(MatMetal)
			hwiFleur(m, xwgFr(fr, x, 0.01, 0.2), 0.07, 0.01, st.Trim)
		}
	}
	xwgEmperor(m, v3(cx, cy, z), 2.6+0.15*age, st.Wall, hexc(0xd8b048))
	for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		p := v3(cx+q[0]*s*0.42, cy+q[1]*s*0.42, 0.08)
		m.SetMat(MatMarble)
		m.BevelBox(W.At(p.X, p.Y, 0.4), 0.08, 0.08, 0.32, 0.012, st.Wall, st.Wall)
		hwiSpire(m, p.Add(v3(0, 0, 0.72)), 0.07, 0.45, 6, st.Wall)
	}
	xwgBrazier(m, v3(s*0.9, cy-0.35, 0.08), 0.26, st.Trim)
	xwgBrazier(m, v3(s*0.9, cy+0.35, 0.08), 0.26, st.Trim)
	xwgFlag(m, v3(s*0.95, s*0.95, 0.08), 1.0, c.PC, st.Trim)
}

func xwgSAirbase(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	age := float64(c.Age)
	xwgPlinth(m, s, st)
	xwgPad(m, s*0.6, s*0.58, 0.12, s*0.33, st)
	xwgSTower(m, s*0.16, s*0.16, 0.08, 0.42, 2.2+0.2*age, 0, st, 0)
	xwgDish(m, v3(s*0.16, s*0.16, 2.3+0.2*age), v3(0.6, 0.6, 0.6), 0.2)
	xwgAntenna(m, v3(s*0.1, s*0.1, 2.3+0.2*age), 0.5)
	xwgSHall(m, s*0.2, s*0.7, 0.08, s*0.3, s*0.42, 0.8, 0.45, 2, st, true)
	xwgTank(m, v3(s*0.5, s*0.1, 0.08), 0.11, 0.42, st.Dark, st.Trim)
	for _, q := range [][2]float64{{0.95, 0.2}, {0.95, 0.92}, {0.4, 0.95}} {
		xwgBrazier(m, v3(s*q[0], s*q[1], 0.08), 0.22, st.Trim)
	}
	xwgFlag(m, v3(s*0.4, s*0.06, 0.08), 0.85, c.PC, st.Trim)
}

func xwgSPalace(m *Mesh, c *SFBCtx) {
	m.ZBuf = true
	s := c.S
	st := xwgSty(c, true)
	age := float64(c.Age)
	W := WorldFrame()
	xwgPlinth(m, s, st)
	m.SetMat(MatMarble)
	m.ExtrudeZ(W.At(s*0.47, s*0.5, 0), secOctC(s*0.84, s*0.72, 0.3), 0.08, 0.3, 0.03, st.Wall.Scale(0.9), st.Wall)
	cx, cy := s*0.44, s*0.5
	L, Wd, H := s*0.7, s*0.25, 2.8+0.1*age
	xwgSHall(m, cx, cy, 0.3, L, Wd, H, 1.0, 5, st, true)
	tcx := cx - L*0.12
	xwgSHall(m, tcx, cy, 0.3, Wd, s*0.6, H, 1.0, 0, st, false)
	fy := xwgWY(tcx, cy, s*0.6)
	hwiRose(m, fy, 0, H+0.05, 0.32, st.Wall, hexc(0x7090ff))
	xwgDoor(m, fy, 0, 0.3, 0.5, 0.9, st)
	m.SetMat(MatMarble)
	m.Extrude(Frame{v3(tcx, cy+s*0.3, 0), v3(-1, 0, 0), v3(0, -1, 0), v3(0, 0, 1)}, [][2]float64{{-Wd/2 - 0.03, H}, {Wd/2 + 0.03, H}, {0, H + 1.04}}, 0, 0.05, 0.01, st.Wall, st.Wall)
	for i := 1; i < 5; i++ {
		x := cx - L/2 + L*float64(i)/5
		if math.Abs(x-tcx) < Wd*0.8 {
			continue
		}
		hwiFlyingButtress(m, v3(x, cy+Wd/2+0.55, 0.3), v3(x, cy+Wd/2+0.01, H-0.2), 1.6, 0.1, st.Wall.Scale(0.95), st.Wall)
	}
	m.SetMat(MatMarble)
	dz := H + 0.6
	m.LatheAxis(v3(tcx, cy, H), v3(0, 0, 1), 0.85, [][2]float64{{0, Wd * 0.75}, {1, Wd * 0.75}}, 12, st.Wall, false)
	dr := xwgWX(tcx, cy, Wd*1.5)
	for _, x := range []float64{-0.35, 0, 0.35} {
		hwiWindow(m, dr, x, H+0.3, 0.1, 0.38, st.Wall, st.Glass[1], true)
	}
	m.SetMat(MatMetal)
	m.LatheAxis(v3(tcx, cy, dz+0.25), v3(0, 0, 1), 0.06, [][2]float64{{0, Wd * 0.8}, {1, Wd * 0.8}}, 12, st.Trim, false)
	m.SetMat(MatTile)
	var prof [][2]float64
	for i := 0; i <= 6; i++ {
		a := float64(i) / 6 * math.Pi / 2
		prof = append(prof, [2]float64{math.Sin(a), Wd * 0.8 * math.Cos(a)})
	}
	dh := Wd * 0.9
	m.LatheAxis(v3(tcx, cy, dz+0.3), v3(0, 0, 1), dh, prof, 12, st.Roof, true)
	m.SetMat(MatMarble)
	m.LatheAxis(v3(tcx, cy, dz+0.3+dh-0.05), v3(0, 0, 1), 0.35, [][2]float64{{0, 0.14}, {1, 0.12}}, 8, st.Wall, false)
	m.SetMat(MatTile)
	m.LatheAxis(v3(tcx, cy, dz+0.6+dh), v3(0, 0, 1), 0.6, [][2]float64{{0, 0.16}, {1, 0}}, 8, st.Roof, true)
	m.SetMat(MatMetal)
	hwiFleurTop(m, v3(tcx, cy, dz+1.22+dh), 0.12, st.Trim)
	for _, d := range []float64{-1, 1} {
		xwgSTower(m, cx+L/2-0.25, cy+d*(Wd/2+0.34), 0.3, 0.68, 4.4+0.25*age, 1.9+0.2*age, st, int(d+1))
	}
	hwiSaintStatue(m, v3(s*0.9, cy, 0.08), 1.4, st.Wall, st.Trim)
	for _, d := range []float64{-1, 1} {
		xwgBrazier(m, v3(s*0.9, cy+d*0.9, 0.08), 0.35, st.Trim)
		xwgFlag(m, v3(s*0.92, cy+d*1.6, 0.08), 1.4, c.PC, st.Trim)
	}
}

var (
	xwgTiCol  = hexc(0x6a6a5a)
	xwgTiTrim = hexc(0xc8a850)
)

func xwgTiLeg(m *Mesh, hp V3, a, k, w float64, col, trim, pc RGB) {
	dk := col.Scale(0.7)
	th, sh := 0.24*k, 0.24*k
	kn := hp.Add(v3(math.Sin(a)*th+0.03*k, 0, -math.Cos(a)*th))
	bend := math.Max(0, -a) * 0.8
	an := kn.Add(v3(math.Sin(a-bend)*sh-0.03*k, 0, -math.Cos(a-bend)*sh))
	an.Z = math.Max(an.Z, 0.07*k)
	m.SetMat(MatMetal)
	m.Sphere(hp.X, hp.Y, hp.Z, 0.05*w, 10, hwiJoint)
	m.Sphere(kn.X, kn.Y, kn.Z, 0.045*w, 10, hwiJoint)
	m.SetMat(MatPaint)
	tf := m.HDLimb(hp, kn, v3(1, 0, 0), 0.1*w, 0.12*w, 0.11*w, 0.13*w, 0.08*w, 0.09*w, 0.015*w, col)
	sf := m.HDLimb(kn, an, v3(1, 0, 0), 0.09*w, 0.1*w, 0.1*w, 0.11*w, 0.08*w, 0.09*w, 0.015*w, col)
	m.BevelBox(Frame{lerp3(hp, kn, 0.45).Add(tf.Z.Mul(0.065 * w)), tf.X, tf.Y, tf.Z}, 0.09*w, 0.06*w, 0.01*w, 0.005*w, col.Scale(1.05), col)
	m.Face(pc, lerp3(hp, kn, 0.2).Add(tf.Z.Mul(0.076*w)).Add(tf.Y.Mul(-0.05*w)), lerp3(hp, kn, 0.2).Add(tf.Z.Mul(0.076*w)).Add(tf.Y.Mul(0.05*w)), lerp3(hp, kn, 0.3).Add(tf.Z.Mul(0.076*w)).Add(tf.Y.Mul(0.05*w)), lerp3(hp, kn, 0.3).Add(tf.Z.Mul(0.076*w)).Add(tf.Y.Mul(-0.05*w)))
	m.LatheAxis(kn.Add(v3(0.03*w, 0, 0.01)), v3(1, 0, 0.3).Norm(), 0.05*w, [][2]float64{{0, 0.07 * w}, {0.6, 0.06 * w}, {1, 0.03 * w}}, 12, col.Scale(1.08), true)
	m.Stud(kn.Add(v3(0.08*w, 0, 0.025)), v3(1, 0, 0.3), 0.015*w, 0.01*w, trim)
	m.BevelBox(Frame{lerp3(kn, an, 0.45).Add(sf.Z.Mul(0.055 * w)), sf.X, sf.Y, sf.Z}, 0.1*w, 0.055*w, 0.012*w, 0.006*w, col.Scale(1.06), col)
	exuHDRivets(m, lerp3(kn, an, 0.15).Add(sf.Z.Mul(0.068*w)), lerp3(kn, an, 0.8).Add(sf.Z.Mul(0.068*w)), sf.Z, 0.03*w, 0.006*w, trim)
	m.SetMat(MatMetal)
	m.Tube(lerp3(hp, kn, 0.3).Add(v3(-0.06*w, 0, 0)), lerp3(kn, an, 0.6).Add(v3(-0.05*w, 0, 0)), 0.012*w, 6, hwiSteel)
	m.SetMat(MatPaint)
	fz := 0.03 * k
	ff := WorldFrame().At(an.X+0.03*k, an.Y, fz)
	m.BevelBox(ff, 0.09*k, 0.07*w, fz, 0.01*k, dk, col)
	for _, t := range []float64{-1, 0, 1} {
		m.BevelBox(ff.At(0.11*k, t*0.045*w, -0.005*k).Yaw(t*0.25), 0.04*k, 0.02*w, 0.022*k, 0.008*k, dk, col)
	}
	m.BevelBox(ff.At(-0.1*k, 0, 0), 0.03*k, 0.04*w, 0.025*k, 0.008*k, dk, col)
	m.SetMat(MatMetal)
	m.Sphere(an.X, an.Y, an.Z, 0.04*w, 8, hwiJoint)
}

func xwgRuss(m *Mesh, c *SFCtx, L float64, wpn, spon int) {
	m.ZBuf = true
	W := WorldFrame()
	col, trim := hwiIGVeh, hwiIGCream
	paint, dk := col, col.Scale(0.72)
	pc := c.PC
	gunc := exuHDGun
	fire := c.Fight && c.Atk > 0.6
	m.SetMat(MatPaint)
	path := [][2]float64{{-0.41, 0.035}, {0.29, 0.035}, {0.5, 0.235}, {0.5, 0.29}, {0.455, 0.335}, {-0.45, 0.335}, {-0.5, 0.275}, {-0.5, 0.19}}
	plate := polyInset(path, 0.034)
	phase := 0.0
	if c.Anim == 1 {
		phase = c.Walk * 0.5
	}
	for _, d := range []float64{-1, 1} {
		ya, yb := d*0.17, d*0.35
		if d < 0 {
			ya, yb = yb, ya
		}
		m.SetMat(MatMetal)
		m.TrackLoop(W, path, ya, yb, 0.03, 0.045, phase, gunc)
		m.Wheel(W, v3(0.43, d*0.26, 0.255), 0.06, 0.15, 12, gunc.Scale(1.2), gunc.Scale(0.8))
		m.Wheel(W, v3(-0.45, d*0.26, 0.24), 0.05, 0.15, 12, gunc.Scale(1.2), gunc.Scale(0.8))
		m.SetMat(MatPaint)
		pa, pb := d*0.18, d*0.338
		if d < 0 {
			pa, pb = pb, pa
		}
		m.Extrude(W, plate, pa, pb, 0.008, paint, paint)
		outer := polyInset(plate, 0.035)
		oa, ob := d*0.338, d*0.348
		if d < 0 {
			oa, ob = ob, oa
		}
		m.Extrude(W, outer, oa, ob, 0.004, paint.Scale(1.04), paint.Scale(1.04))
		nrm := v3(0, d, 0)
		for i := range outer {
			j := (i + 1) % len(outer)
			a := v3(outer[i][0], d*0.349, outer[i][1])
			b := v3(outer[j][0], d*0.349, outer[j][1])
			if a.Sub(b).Len() > 0.06 {
				exuHDRivets(m, lerp3(a, b, 0.06), lerp3(a, b, 0.94), nrm, 0.045, 0.006, paint.Scale(0.9))
			}
		}
		m.Face(pc, v3(-0.36, d*0.3505, 0.255), v3(0.33, d*0.3505, 0.255), v3(0.36, d*0.3505, 0.275), v3(-0.36, d*0.3505, 0.275))
		m.BevelBox(W.At(0.42, d*0.26, 0.345).Pitch(-0.35), 0.06, 0.09, 0.008, 0.004, dk, paint)
	}
	hull := [][2]float64{{-0.47, 0.07}, {0.36, 0.07}, {0.44, 0.15}, {0.44, 0.19}, {0.22, 0.335}, {-0.43, 0.335}, {-0.47, 0.3}}
	m.Extrude(W, hull, -0.172, 0.172, 0.012, paint, paint)
	gl := FrameAlong(v3(0.44, 0, 0.19), v3(0.22, 0, 0.335), v3(0, 0, 1))
	m.BevelBox(gl.At(0.13, 0, 0.006), 0.11, 0.15, 0.007, 0.004, paint.Scale(1.05), paint.Scale(1.05))
	for _, d := range []float64{-1, 1} {
		exuHDRivets(m, gl.P(0.04, d*0.14, 0.014), gl.P(0.22, d*0.14, 0.014), gl.Z, 0.04, 0.006, paint.Scale(0.9))
	}
	exuICrestX(m, v3(0.37, 0, 0.27), 0.11, exuHDBrass)
	for _, d := range []float64{-1, 1} {
		lp := v3(0.445, d*0.12, 0.2)
		m.Tube(lp.Add(v3(-0.03, 0, 0)), lp, 0.022, 8, gunc)
		m.GlowDot(exuHDLamp, lp.Add(v3(0.004, 0, 0)), 0.014)
	}
	ball := v3(0.405, 0, 0.245)
	if wpn != xwgRLaserD {
		m.LatheAxis(ball.Add(v3(-0.03, 0, 0)), v3(1, 0, 0), 0.06, [][2]float64{{0, 0.035}, {0.5, 0.045}, {1, 0.03}}, 10, dk, true)
		m.SetMat(MatMetal)
		if wpn == xwgRInferno || wpn == xwgRPunish || wpn == xwgRExterm {
			hwiHeavyAutogun(m, c, Frame{ball.Add(v3(0.02, 0, 0)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.5, false)
		} else {
			m.Tube(ball, ball.Add(v3(0.16, 0, 0)), 0.012, 8, gunc)
			for i := 0; i < 3; i++ {
				m.Tube(ball.Add(v3(0.05+float64(i)*0.025, 0, 0)), ball.Add(v3(0.062+float64(i)*0.025, 0, 0)), 0.02, 8, gunc.Scale(1.25))
			}
			m.GlowDot(hexc(0xff4030), ball.Add(v3(0.165, 0, 0)), 0.01)
		}
	}
	m.SetMat(MatGrate)
	m.Face(hexc(0x2a2a28), v3(-0.41, -0.12, 0.337), v3(-0.2, -0.12, 0.337), v3(-0.2, 0.12, 0.337), v3(-0.41, 0.12, 0.337))
	m.SetMat(MatMetal)
	for _, d := range []float64{-1, 1} {
		b := v3(-0.43, d*0.155, 0.33)
		m.Tube(b, b.Add(v3(0, 0, 0.13)), 0.022, 10, gunc)
		m.Tube(b.Add(v3(0, 0, 0.13)), b.Add(v3(-0.03, 0, 0.16)), 0.022, 10, gunc)
		m.LatheAxis(b.Add(v3(0, 0, 0.04)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.03}, {1, 0.03}}, 10, gunc.Scale(0.8), true)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(-0.47, 0, 0.24), 0.02, 0.11, 0.045, 0.005, dk, paint)
	if wpn == xwgRInferno {
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			m.LatheAxis(v3(-0.42, d*0.08, 0.39), v3(1, 0, 0), 0.2, [][2]float64{{0, 0.03}, {0.1, 0.05}, {0.9, 0.05}, {1, 0.03}}, 12, hexc(0x6a6a5e), true)
			m.LatheAxis(v3(-0.36, d*0.08, 0.39), v3(1, 0, 0), 0.02, [][2]float64{{0, 0.052}, {1, 0.052}}, 12, xwgHaz, true)
		}
	}
	if wpn != xwgRLaserD {
		tf := W.At(0.03, 0, 0.335)
		plan := [][2]float64{{-0.16, -0.15}, {0.12, -0.165}, {0.19, -0.1}, {0.19, 0.1}, {0.12, 0.165}, {-0.16, 0.15}, {-0.19, 0.11}, {-0.19, -0.11}}
		m.SetMat(MatPaint)
		m.ExtrudeZ(tf, plan, 0, 0.13, 0.016, paint, paint.Scale(1.04))
		m.LatheAxis(tf.P(0, 0, -0.004), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.15}, {1, 0.15}}, 16, dk, false)
		for _, d := range []float64{-1, 1} {
			m.Face(pc, tf.P(-0.12, d*0.1585, 0.05), tf.P(0.1, d*0.1715, 0.05), tf.P(0.1, d*0.1715, 0.075), tf.P(-0.12, d*0.1585, 0.075))
			for i := 0; i < 3; i++ {
				b := tf.P(0.06+float64(i)*0.03, d*0.175, 0.08)
				m.Tube(b, b.Add(v3(0.02, d*0.03, 0.03)), 0.009, 6, gunc)
			}
			exuHDRivets(m, tf.P(-0.15, d*0.152, 0.11), tf.P(0.1, d*0.165, 0.11), v3(0, d, 0), 0.04, 0.005, paint.Scale(0.9))
		}
		mf := tf.At(0.205, 0, 0.065)
		m.BevelBox(mf, 0.035, 0.085, 0.05, 0.012, dk, paint)
		recoil := 0.0
		if c.Fight {
			recoil = c.Atk * 0.03
		}
		b0 := mf.P(0.03-recoil, 0, 0)
		xwgRussGun(m, c, b0, wpn, fire)
		m.SetMat(MatMetal)
		sl := mf.P(0.01, 0.1, 0.03)
		m.LatheAxis(sl, v3(1, 0, 0), 0.04, [][2]float64{{0, 0.016}, {1, 0.02}}, 8, gunc, true)
		m.GlowDot(exuHDLamp, sl.Add(v3(0.042, 0, 0)), 0.013)
		m.SetMat(MatPaint)
		cp := tf.P(-0.07, -0.07, 0.13)
		m.LatheAxis(cp, v3(0, 0, 1), 0.03, [][2]float64{{0, 0.055}, {1, 0.05}}, 14, dk, true)
		m.LatheAxis(cp.Add(v3(0, 0, 0.03)), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.045}, {1, 0.04}}, 14, paint, true)
		m.SetMat(MatMetal)
		if wpn == xwgRConq {
			hwiStormAutogun(m, c, Frame{cp.Add(v3(0.03, 0.0, 0.07)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.8)
		} else {
			m.Tube(cp.Add(v3(0.03, 0.03, 0.03)), cp.Add(v3(0.03, 0.03, 0.08)), 0.006, 6, gunc)
			m.Tube(cp.Add(v3(0.0, 0.03, 0.085)), cp.Add(v3(0.12, 0.03, 0.085)), 0.008, 6, gunc)
		}
		m.Tube(tf.P(-0.15, 0.1, 0.13), tf.P(-0.17, 0.1, 0.36), 0.004, 4, gunc)
	} else {
		cf := W.At(0.08, 0, 0.335)
		m.SetMat(MatPaint)
		m.Extrude(Frame{cf.O, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-0.25, 0}, {0.12, 0}, {0.2, -0.06}, {0.2, 0.0}, {0.12, 0.09}, {-0.25, 0.09}}, -0.17, 0.17, 0.012, paint, paint.Scale(1.04))
		for _, d := range []float64{-1, 1} {
			m.Face(pc, cf.P(-0.22, d*0.1705, 0.03), cf.P(0.1, d*0.1705, 0.03), cf.P(0.1, d*0.1705, 0.06), cf.P(-0.22, d*0.1705, 0.06))
			bp := cf.P(0.16, d*0.08, 0.03)
			m.SetMat(MatPaint)
			m.LatheAxis(bp.Add(v3(-0.03, 0, 0)), v3(1, 0, 0), 0.06, [][2]float64{{0, 0.05}, {1, 0.04}}, 12, dk, true)
			m.SetMat(MatMetal)
			m.LatheAxis(bp, v3(1, 0, 0), 0.42, [][2]float64{{0, 0.03}, {0.12, 0.026}, {0.88, 0.022}, {0.9, 0.032}, {1, 0.03}}, 12, gunc, true)
			for i := 0; i < 4; i++ {
				m.LatheAxis(bp.Add(v3(0.08+float64(i)*0.05, 0, 0)), v3(1, 0, 0), 0.018, [][2]float64{{0, 0.036}, {1, 0.036}}, 12, gunc.Scale(1.25), true)
			}
			m.SetMat(MatFlat)
			m.Glow(hexc(0x60c0ff), bp.Add(v3(0.06, d*0.037, -0.015)), bp.Add(v3(0.27, d*0.037, -0.015)), bp.Add(v3(0.27, d*0.037, 0.015)), bp.Add(v3(0.06, d*0.037, 0.015)))
			if fire {
				m.GlowDot(hexc(0x80d0ff), bp.Add(v3(0.44, 0, 0)), 0.05)
			}
		}
		hwiHatch(m, cf.P(-0.12, 0, 0.09), 0.05, paint)
	}
	if spon != xwgSpNone {
		for _, d := range []float64{-1, 1} {
			sp := v3(0.0, d*0.36, 0.2)
			m.SetMat(MatPaint)
			m.LatheAxis(sp.Add(v3(0, -d*0.012, 0)), v3(0, d, 0), 0.05, [][2]float64{{0, 0.075}, {0.6, 0.07}, {1, 0.045}}, 14, paint, true)
			m.BevelBox(W.At(0.06, sp.Y+d*0.03, sp.Z), 0.03, 0.03, 0.04, 0.008, dk, paint)
			m.SetMat(MatMetal)
			g := v3(0.08, sp.Y+d*0.03, sp.Z)
			switch spon {
			case xwgSpHB:
				for _, z := range []float64{-0.015, 0.015} {
					m.Tube(g.Add(v3(0, 0, z)), g.Add(v3(0.12, 0, z)), 0.009, 8, gunc)
				}
				m.LatheAxis(v3(0.0, sp.Y+d*0.03, sp.Z-0.06), v3(0, 0, 1), 0.03, [][2]float64{{0, 0.025}, {1, 0.025}}, 8, exuHDBrass, true)
			case xwgSpPlasma:
				m.LatheAxis(g, v3(1, 0, 0), 0.14, [][2]float64{{0, 0.022}, {0.2, 0.018}, {0.8, 0.018}, {0.85, 0.024}, {1, 0.02}}, 10, gunc, true)
				m.SetMat(MatFlat)
				m.GlowDot(hexc(0x60c0ff), g.Add(v3(0.06, d*0.02, 0)), 0.012)
			case xwgSpLas:
				m.Tube(g, g.Add(v3(0.2, 0, 0)), 0.01, 8, gunc)
				for i := 0; i < 2; i++ {
					m.LatheAxis(g.Add(v3(0.05+float64(i)*0.04, 0, 0)), v3(1, 0, 0), 0.015, [][2]float64{{0, 0.018}, {1, 0.018}}, 8, gunc.Scale(1.25), true)
				}
			case xwgSpFlamer:
				m.LatheAxis(g, v3(1, 0, 0), 0.1, [][2]float64{{0, 0.016}, {0.8, 0.014}, {1, 0.02}}, 10, gunc, true)
				if c.Fight && c.Atk > 0.3 {
					m.GlowDot(xwgFire, g.Add(v3(0.16, 0, 0)), 0.04)
				}
			}
			if fire && spon != xwgSpFlamer {
				m.GlowDot(hexc(0xffd070), g.Add(v3(0.16, 0, 0)), 0.025)
			}
		}
	}
	_ = trim
	m.Transform(func(p V3) V3 {
		return p.Mul(L)
	})
}

func xwgRussGun(m *Mesh, c *SFCtx, b0 V3, wpn int, fire bool) {
	gunc := exuHDGun
	X := v3(1, 0, 0)
	m.SetMat(MatMetal)
	muzzle := func(p V3, r float64) {
		m.SetMat(MatFlat)
		m.LatheAxis(p, X, 0.002, [][2]float64{{0, r}, {1, r}}, 10, hexc(0x0c0c0c), true)
		m.SetMat(MatMetal)
	}
	flash := func(p V3, r float64, col RGB) {
		if fire {
			m.GlowDot(col, p, r)
		}
	}
	yel := hexc(0xffd080)
	switch wpn {
	case xwgRBattle:
		m.LatheAxis(b0, X, 0.1, [][2]float64{{0, 0.036}, {0.7, 0.034}, {1, 0.028}}, 12, gunc, true)
		m.Tube(b0.Add(v3(0.1, 0, 0)), b0.Add(v3(0.36, 0, 0)), 0.022, 12, gunc)
		m.LatheAxis(b0.Add(v3(0.2, 0, 0)), X, 0.05, [][2]float64{{0, 0.022}, {0.2, 0.03}, {0.8, 0.03}, {1, 0.022}}, 12, gunc.Scale(1.15), true)
		m.LatheAxis(b0.Add(v3(0.35, 0, 0)), X, 0.04, [][2]float64{{0, 0.032}, {1, 0.032}}, 8, gunc.Scale(1.1), true)
		muzzle(b0.Add(v3(0.3905, 0, 0)), 0.018)
		flash(b0.Add(v3(0.43, 0, 0)), 0.05, yel)
	case xwgRExec:
		m.LatheAxis(b0, X, 0.34, [][2]float64{{0, 0.045}, {0.1, 0.042}, {0.9, 0.036}, {1, 0.04}}, 12, gunc, true)
		for i := 0; i < 5; i++ {
			m.LatheAxis(b0.Add(v3(0.06+float64(i)*0.05, 0, 0)), X, 0.02, [][2]float64{{0, 0.05}, {1, 0.05}}, 12, gunc.Scale(1.3), true)
		}
		m.SetMat(MatFlat)
		for _, d := range []float64{-1, 1} {
			m.Glow(hexc(0x60c0ff), b0.Add(v3(0.06, d*0.044, -0.015)), b0.Add(v3(0.28, d*0.038, -0.015)), b0.Add(v3(0.28, d*0.038, 0.015)), b0.Add(v3(0.06, d*0.044, 0.015)))
		}
		m.GlowDot(hexc(0x80d0ff), b0.Add(v3(0.345, 0, 0)), 0.02)
		flash(b0.Add(v3(0.38, 0, 0)), 0.06, hexc(0x80d0ff))
	case xwgRDemol:
		m.LatheAxis(b0, X, 0.2, [][2]float64{{0, 0.05}, {0.5, 0.05}, {0.75, 0.048}, {0.8, 0.06}, {1, 0.06}}, 14, gunc, true)
		muzzle(b0.Add(v3(0.201, 0, 0)), 0.04)
		flash(b0.Add(v3(0.25, 0, 0)), 0.07, yel)
	case xwgRVanq:
		m.LatheAxis(b0, X, 0.1, [][2]float64{{0, 0.036}, {0.7, 0.034}, {1, 0.028}}, 12, gunc, true)
		m.Tube(b0.Add(v3(0.1, 0, 0)), b0.Add(v3(0.6, 0, 0)), 0.019, 12, gunc)
		m.LatheAxis(b0.Add(v3(0.3, 0, 0)), X, 0.06, [][2]float64{{0, 0.022}, {0.2, 0.027}, {0.8, 0.027}, {1, 0.022}}, 12, gunc.Scale(1.15), true)
		m.LatheAxis(b0.Add(v3(0.57, 0, 0)), X, 0.06, [][2]float64{{0, 0.026}, {0.5, 0.03}, {1, 0.028}}, 10, gunc.Scale(1.1), true)
		muzzle(b0.Add(v3(0.6305, 0, 0)), 0.016)
		flash(b0.Add(v3(0.67, 0, 0)), 0.05, yel)
	case xwgRPunish:
		m.LatheAxis(b0, X, 0.12, [][2]float64{{0, 0.05}, {1, 0.045}}, 12, gunc, true)
		spin := float64(c.Frame) * 0.5
		for i := 0; i < 6; i++ {
			a := float64(i)/6*2*math.Pi + spin
			o := v3(0, math.Cos(a)*0.026, math.Sin(a)*0.026)
			m.Tube(b0.Add(o).Add(v3(0.1, 0, 0)), b0.Add(o).Add(v3(0.34, 0, 0)), 0.009, 6, gunc.Scale(1.1))
		}
		m.LatheAxis(b0.Add(v3(0.3, 0, 0)), X, 0.02, [][2]float64{{0, 0.04}, {1, 0.04}}, 12, gunc.Scale(1.25), true)
		flash(b0.Add(v3(0.37, 0, 0)), 0.05, yel)
	case xwgRExterm:
		for _, y := range []float64{-0.035, 0.035} {
			m.Tube(b0.Add(v3(0, y, 0)), b0.Add(v3(0.3, y, 0)), 0.014, 10, gunc)
			m.LatheAxis(b0.Add(v3(0.27, y, 0)), X, 0.05, [][2]float64{{0, 0.02}, {0.5, 0.024}, {1, 0.02}}, 10, gunc.Scale(1.2), true)
			m.LatheAxis(b0.Add(v3(0.02, y, 0)), X, 0.08, [][2]float64{{0, 0.024}, {1, 0.022}}, 10, gunc.Scale(1.1), true)
			flash(b0.Add(v3(0.34, y, 0)), 0.035, yel)
		}
	case xwgRErad:
		m.BevelBox(Frame{b0.Add(v3(0.06, 0, 0)), X, v3(0, 1, 0), v3(0, 0, 1)}, 0.07, 0.05, 0.045, 0.012, gunc.Scale(1.1), gunc.Scale(1.25))
		m.LatheAxis(b0.Add(v3(0.12, 0, 0)), X, 0.18, [][2]float64{{0, 0.04}, {0.85, 0.036}, {0.9, 0.045}, {1, 0.045}}, 12, gunc, true)
		m.SetMat(MatFlat)
		m.Glow(hexc(0xffa040), b0.Add(v3(0.03, 0.051, -0.02)), b0.Add(v3(0.1, 0.051, -0.02)), b0.Add(v3(0.1, 0.051, 0.02)), b0.Add(v3(0.03, 0.051, 0.02)))
		muzzle(b0.Add(v3(0.301, 0, 0)), 0.032)
		flash(b0.Add(v3(0.34, 0, 0)), 0.07, hexc(0xffa040))
	case xwgRConq:
		m.LatheAxis(b0, X, 0.08, [][2]float64{{0, 0.034}, {1, 0.03}}, 12, gunc, true)
		m.Tube(b0.Add(v3(0.08, 0, 0)), b0.Add(v3(0.24, 0, 0)), 0.02, 12, gunc)
		m.LatheAxis(b0.Add(v3(0.22, 0, 0)), X, 0.04, [][2]float64{{0, 0.03}, {1, 0.03}}, 10, gunc.Scale(1.1), true)
		muzzle(b0.Add(v3(0.261, 0, 0)), 0.016)
		flash(b0.Add(v3(0.3, 0, 0)), 0.05, yel)
	case xwgRInferno:
		m.LatheAxis(b0, X, 0.28, [][2]float64{{0, 0.04}, {0.3, 0.032}, {0.75, 0.03}, {0.8, 0.04}, {0.9, 0.04}, {1, 0.048}}, 12, gunc, true)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0x60a0ff), b0.Add(v3(0.29, 0, -0.035)), 0.012)
		if c.Fight && c.Atk > 0.3 {
			for i := 1; i <= 4; i++ {
				t := float64(i)
				m.GlowDot(xwgFire, b0.Add(v3(0.28+0.08*t, 0, -0.01*t)), 0.03+0.025*t)
			}
		}
	case xwgRAnnih:
		for _, y := range []float64{-0.035, 0.035} {
			m.Tube(b0.Add(v3(0, y, 0)), b0.Add(v3(0.34, y, 0)), 0.011, 10, gunc)
			for i := 0; i < 3; i++ {
				m.LatheAxis(b0.Add(v3(0.08+float64(i)*0.05, y, 0)), X, 0.018, [][2]float64{{0, 0.022}, {1, 0.022}}, 10, gunc.Scale(1.25), true)
			}
			m.SetMat(MatFlat)
			m.GlowDot(hexc(0xff4030), b0.Add(v3(0.345, y, 0)), 0.01)
			m.SetMat(MatMetal)
			flash(b0.Add(v3(0.37, y, 0)), 0.035, hexc(0xff6040))
		}
	}
}

func xwgSentinel(m *Mesh, c *SFCtx, col, trim RGB, armored bool) {
	m.ZBuf = true
	W := WorldFrame()
	paint, dk := col, col.Scale(0.7)
	gunc := hwiGun
	for _, d := range []float64{-1, 1} {
		a := c.Walk * 0.35 * d
		hip := v3(-0.05, d*0.2, 1.22)
		kn := v3(-0.3+math.Sin(a)*0.12, d*0.23, 0.78+0.04*math.Cos(a))
		an := v3(0.02+math.Sin(a)*0.25, d*0.24, 0.16+math.Max(0, math.Sin(a))*0.08)
		m.SetMat(MatMetal)
		m.Sphere(hip.X, hip.Y, hip.Z, 0.075, 10, hwiJoint)
		m.Sphere(kn.X, kn.Y, kn.Z, 0.065, 10, hwiJoint)
		m.Sphere(an.X, an.Y, an.Z, 0.05, 8, hwiJoint)
		m.SetMat(MatPaint)
		m.HDLimb(hip, kn, v3(0, 0, 1), 0.2, 0.24, 0.21, 0.26, 0.15, 0.18, 0.035, paint)
		sf := m.HDLimb(kn, an, v3(0, 0, 1), 0.17, 0.2, 0.15, 0.17, 0.11, 0.13, 0.03, paint)
		m.BevelBox(Frame{lerp3(kn, an, 0.35).Add(sf.Z.Mul(0.09)), sf.X, sf.Y, sf.Z}, 0.2, 0.1, 0.02, 0.01, dk, paint)
		m.BevelBox(Frame{lerp3(hip, kn, 0.5).Add(v3(0, d*0.12, 0)), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.12, 0.015, 0.08, 0.008, c.PC.Mix(paint, 0.3), paint)
		m.SetMat(MatMetal)
		m.Tube(lerp3(hip, kn, 0.2).Add(v3(0, d*0.06, 0)), lerp3(kn, an, 0.5).Add(v3(0, d*0.06, 0)), 0.015, 6, hwiSteel)
		fz := 0.04
		for _, t := range []float64{-0.35, 0, 0.35} {
			tp := v3(an.X+0.28*math.Cos(t), an.Y+0.15*math.Sin(t), fz)
			m.SetMat(MatPaint)
			m.HDLimb(v3(an.X, an.Y, 0.08), tp, v3(0, 0, 1), 0.07, 0.06, 0.06, 0.05, 0.04, 0.035, 0.01, dk)
		}
		m.HDLimb(v3(an.X, an.Y, 0.08), v3(an.X-0.18, an.Y, fz), v3(0, 0, 1), 0.06, 0.05, 0.05, 0.04, 0.035, 0.03, 0.008, dk)
	}
	m.SetMat(MatPaint)
	m.BevelBox(W.At(-0.05, 0, 1.25), 0.14, 0.17, 0.07, 0.02, dk, paint)
	cb := W.At(0.0, 0, 1.32)
	prof := [][2]float64{{-0.27, 0}, {0.22, 0}, {0.33, 0.1}, {0.29, 0.24}, {-0.27, 0.24}}
	if armored {
		prof = [][2]float64{{-0.27, 0}, {0.22, 0}, {0.33, 0.11}, {0.22, 0.44}, {-0.22, 0.46}, {-0.29, 0.4}}
	}
	m.Extrude(cb, prof, -0.2, 0.2, 0.015, paint, paint.Scale(1.05))
	for _, d := range []float64{-1, 1} {
		m.Face(c.PC, cb.P(-0.2, d*0.2005, 0.06), cb.P(0.16, d*0.2005, 0.06), cb.P(0.18, d*0.2005, 0.12), cb.P(-0.2, d*0.2005, 0.12))
		exuHDRivets(m, cb.P(-0.24, d*0.201, 0.19), cb.P(0.2, d*0.201, 0.19), v3(0, d, 0), 0.05, 0.006, trim)
	}
	exuICrestX(m, cb.P(0.29, 0, 0.12), 0.08, hwiBrass)
	if armored {
		m.SetMat(MatFlat)
		gl := FrameAlong(cb.P(0.3, 0, 0.1), cb.P(0.2, 0, 0.4), v3(0, 0, 1))
		m.Face(hexc(0x101012), gl.P(0.1, -0.12, 0.016), gl.P(0.1, 0.12, 0.016), gl.P(0.16, 0.12, 0.016), gl.P(0.16, -0.12, 0.016))
		m.SetMat(MatPaint)
		hwiHatch(m, cb.P(-0.05, 0, 0.41), 0.07, paint)
	} else {
		xwgSub(m, func(s *Mesh) {
			xwgManBody(s, c, xwgManOpt{Seated: true, Gun: xwgGNone, Pack: xwgPNone})
		}, func(p V3) V3 {
			return v3(p.X*0.9-0.06, p.Y*0.9, p.Z*0.9+1.32-0.38)
		})
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			m.TubePath([]V3{cb.P(-0.22, d*0.16, 0.22), cb.P(-0.2, d*0.15, 0.55), cb.P(0.1, d*0.14, 0.58), cb.P(0.22, d*0.15, 0.24)}, 0.014, 0.014, 6, gunc.Scale(1.3))
		}
		m.Tube(cb.P(-0.2, -0.15, 0.55), cb.P(-0.2, 0.15, 0.55), 0.012, 6, gunc.Scale(1.3))
	}
	gp := cb.P(0.22, -0.12, -0.02)
	m.SetMat(MatPaint)
	m.BevelBox(Frame{gp, v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.06, 0.05, 0.05, 0.012, dk, paint)
	m.SetMat(MatMetal)
	ml := gp.Add(v3(0.06, 0, 0))
	m.LatheAxis(ml, v3(1, 0, 0), 0.07, [][2]float64{{0, 0.03}, {1, 0.028}}, 10, gunc, true)
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		o := v3(0, math.Cos(a)*0.014, math.Sin(a)*0.014)
		m.Tube(ml.Add(o).Add(v3(0.06, 0, 0)), ml.Add(o).Add(v3(0.25, 0, 0)), 0.007, 6, gunc.Scale(1.1))
	}
	m.LatheAxis(ml.Add(v3(0.18, 0, 0)), v3(1, 0, 0), 0.025, [][2]float64{{0, 0.026}, {1, 0.026}}, 10, gunc.Scale(1.25), true)
	if c.Fight && c.Atk > 0.5 {
		m.GlowDot(hexc(0xff5030), ml.Add(v3(0.28, 0, 0)), 0.04)
	}
	for _, d := range []float64{-1, 1} {
		eb := cb.P(-0.22, d*0.14, 0.15)
		m.Tube(eb, eb.Add(v3(-0.04, 0, 0.3)), 0.022, 8, gunc)
	}
	sl := cb.P(0.27, 0.13, 0.2)
	m.LatheAxis(sl, v3(1, 0, -0.1).Norm(), 0.05, [][2]float64{{0, 0.025}, {1, 0.032}}, 10, gunc, true)
	m.GlowDot(exuHDLamp, sl.Add(v3(0.052, 0, -0.005)), 0.022)
}

func xwgVowBoxtrack(m *Mesh, c *SFCtx, L float64, immo bool) {
	m.ZBuf = true
	col, trim, red := hexc(0x2a2a30), hwiSoBGold, hwiSoBRed
	h := hwiBoxtrackHull(m, c, col, trim, true)
	W := WorldFrame()
	gl := FrameAlong(v3(0.43, 0, 0.34), v3(0.3, 0, 0.44), v3(0, 0, 1))
	hwiFleur(m, Frame{gl.P(0.07, 0, 0.012), v3(0, -1, 0), gl.Z, gl.X.Mul(-1)}, 0.06, 0.008, trim)
	for _, d := range []float64{-1, 1} {
		m.SetMat(MatCloth)
		y := d * 0.362
		m.Face(red, v3(0.12, y, 0.44), v3(0.22, y, 0.44), v3(0.22, y, 0.33), v3(0.17, y, 0.3), v3(0.12, y, 0.33))
		hwiPurity(m, v3(-0.3, d*0.365, 0.43), v3(0, d, 0), 0.025)
	}
	if immo {
		tf := W.At(-0.02, 0, h.Top)
		m.SetMat(MatPaint)
		m.LatheAxis(tf.P(0, 0, 0), v3(0, 0, 1), 0.06, [][2]float64{{0, 0.13}, {0.7, 0.12}, {1, 0.09}}, 16, col, true)
		m.LatheAxis(tf.P(0, 0, 0.045), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.124}, {1, 0.122}}, 16, trim, false)
		for _, d := range []float64{-1, 1} {
			hwiFlamer(m, c, Frame{tf.P(0.1, d*0.06, 0.04), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.9)
		}
		m.SetMat(MatPaint)
		hwiFleurTop(m, tf.P(-0.02, 0, 0.1), 0.04, trim)
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			m.LatheAxis(v3(-0.42, d*0.12, h.Top+0.05), v3(1, 0, 0), 0.22, [][2]float64{{0, 0.03}, {0.1, 0.045}, {0.9, 0.045}, {1, 0.03}}, 12, hwiBrass.Scale(0.8), true)
		}
	} else {
		hwiHatch(m, v3(0.08, 0, h.Top), 0.06, col)
		hwiStormAutogun(m, c, Frame{v3(0.1, 0, h.Top+0.06), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.7)
		hwiHatch(m, v3(-0.25, 0, h.Top), 0.07, col)
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			p := v3(-0.4, d*0.25, h.Top)
			m.Tube(p, p.Add(v3(0, 0, 0.12)), 0.006, 5, trim)
			m.Tube(p.Add(v3(0, 0, 0.12)), p.Add(v3(0.05, 0, 0.12)), 0.005, 4, trim)
			m.LatheAxis(p.Add(v3(0.05, 0, 0.05)), v3(0, 0, 1), 0.05, [][2]float64{{0, 0.01}, {0.4, 0.022}, {1, 0.008}}, 8, trim, true)
			m.GlowDot(hexc(0xffa040), p.Add(v3(0.05, 0, 0.07)), 0.01)
		}
	}
	for _, d := range []float64{-1, 1} {
		p := v3(0.22, d*0.3, h.Top)
		m.SetMat(MatMetal)
		m.LatheAxis(p, v3(0, 0, 1), 0.03, [][2]float64{{0, 0.02}, {0.3, 0.008}, {1, 0.016}}, 8, trim, true)
		m.SetMat(MatFlat)
		m.LatheAxis(p.Add(v3(0, 0, 0.03)), v3(0, 0, 1), 0.035, [][2]float64{{0, 0.005}, {1, 0.005}}, 6, hexc(0xf0e8d0), true)
		m.GlowDot(hexc(0xffc060), p.Add(v3(0, 0, 0.075)), 0.008)
	}
	m.Transform(func(p V3) V3 {
		return p.Mul(L)
	})
}

func xwgWallSty(f *SFFaction, pc RGB, sis bool) xwgBSty {
	return xwgSty(&SFBCtx{F: f, PC: pc, Main: f.Pal.Main, Age: 2}, sis)
}

func xwgWallMesh(f *SFFaction, pc RGB, mask int, fort, sis bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	st := xwgWallSty(f, pc, sis)
	h := 0.8
	if fort {
		h = 1.05
	}
	if mask == 0 {
		mask = 1 | 4
	}
	cx, cy := 0.5, 0.5
	wm := xwgTernM(sis, MatMarble, MatCut)
	wall := xwgTernC(sis, st.Wall, st.Conc)
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(ax, ay)
		dir := v3(ax/l, ay/l, 0)
		sd := v3(-dir.Y, dir.X, 0)
		fr := Frame{v3(cx, cy, 0).Add(dir.Mul(l / 2)), dir, sd, v3(0, 0, 1)}
		m.SetMat(wm)
		prof := [][2]float64{{-0.17, 0}, {0.17, 0}, {0.12, 0.22}, {0.12, h}, {-0.12, h}, {-0.12, 0.22}}
		if sis {
			prof = [][2]float64{{-0.15, 0}, {0.15, 0}, {0.15, 0.08}, {0.12, 0.12}, {0.12, h}, {-0.12, h}, {-0.12, 0.12}, {-0.15, 0.08}}
		}
		m.LoftF(fr, []float64{-l / 2, l/2 + 0.02}, [][][2]float64{prof, prof}, wall, true)
		for _, s := range []float64{-1, 1} {
			sf := Frame{fr.P(0, s*0.121, 0), dir.Mul(s), sd.Mul(s), v3(0, 0, 1)}
			if sis {
				m.SetMat(MatPaint)
				m.BevelBox(fr.At(0, s*0.124, h-0.12), l/2, 0.006, 0.03, 0.004, hwiSoBRed, hwiSoBRed)
				m.SetMat(MatMarble)
				m.Groove(fr.P(-l/2, s*0.121, h*0.45), fr.P(l/2, s*0.121, h*0.45), sd.Mul(s), 0.01, st.Wall.Scale(0.6))
			} else {
				xwgHazard(m, sf, -l/2, l/2, 0.24, 0.3, 0.002)
				m.SetMat(MatPaint)
				m.BevelBox(fr.At(0, s*0.124, h-0.1), l/2, 0.006, 0.025, 0.004, pc, pc)
				m.SetMat(MatCut)
				m.Groove(fr.P(-l/2, s*0.121, h*0.62), fr.P(l/2, s*0.121, h*0.62), sd.Mul(s), 0.01, st.Dark)
			}
		}
		m.SetMat(wm)
		m.BevelBox(fr.At(0, 0, h+0.015), l/2+0.01, 0.14, 0.02, 0.006, xwgTernC(sis, st.Wall.Scale(0.9), st.Dark), wall.Scale(0.92))
		if sis {
			n := int(math.Max(1, math.Round(l/0.25)))
			for i := 0; i < n; i++ {
				x := -l/2 + l*(float64(i)+0.5)/float64(n)
				m.BevelBox(fr.At(x+0.06, 0, h+0.085), 0.05, 0.12, 0.05, 0.01, st.Wall, st.Wall.Scale(1.05))
			}
		} else {
			exuHDSandbags(m, fr.P(-l/2+0.04, 0, h+0.035), fr.P(l/2, 0, h+0.035), 1, hexc(0x9a8a62))
			if fort {
				m.SetMat(MatMetal)
				for i := 0; i < 3; i++ {
					x := -l/2 + l*(float64(i)+0.5)/3
					m.Tube(fr.P(x, 0, h+0.08), fr.P(x, 0, h+0.22), 0.01, 4, hwiGun)
				}
				for _, z := range []float64{0.14, 0.2} {
					m.Tube(fr.P(-l/2, 0, h+z), fr.P(l/2, 0, h+z), 0.005, 3, hexc(0x5a5a50))
				}
			}
		}
	}
	W := WorldFrame().At(cx, cy, 0)
	m.SetMat(wm)
	m.ExtrudeZ(W, secOctC(0.38, 0.38, 0.08), 0, 0.12, 0.015, wall.Scale(0.9), wall)
	m.ExtrudeZ(W, secOctC(0.32, 0.32, 0.07), 0.12, h+0.12, 0.015, wall, wall.Scale(1.04))
	if sis {
		m.SetMat(MatMetal)
		m.ExtrudeZ(W, secOctC(0.36, 0.36, 0.08), h+0.12, h+0.16, 0.01, st.Trim.Scale(0.75), st.Trim)
		m.SetMat(MatTile)
		m.LatheAxis(v3(cx, cy, h+0.16), v3(0, 0, 1), 0.36, [][2]float64{{0, 0.13}, {0.1, 0.14}, {0.15, 0.11}, {1, 0}}, 8, st.Roof, true)
		m.SetMat(MatMetal)
		hwiFleurTop(m, v3(cx, cy, h+0.53), 0.05, st.Trim)
		hwiFleur(m, Frame{v3(cx+0.161, cy, h-0.15), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0.06, 0.01, st.Trim)
	} else {
		m.SetMat(MatPaint)
		m.ExtrudeZ(W, secOctC(0.36, 0.36, 0.08), h+0.12, h+0.16, 0.01, st.Dark, st.Wall)
		xwgLamp(m, v3(cx+0.05, cy+0.05, h+0.2), v3(1, 1, -0.4))
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0xff3020), v3(cx-0.08, cy-0.08, h+0.18), 0.02)
		hwiSkull(m, v3(cx+0.162, cy, h-0.08), v3(1, 0, 0), 0.04, hwiBone)
	}
	return m
}

func xwgGateMesh(f *SFFaction, pc RGB, axis int, open, fort, sis bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	st := xwgWallSty(f, pc, sis)
	L := float64(gateLen(BGate))
	h := 1.1
	if fort {
		h = 1.35
	}
	var fr Frame
	if axis == 1 {
		fr = Frame{v3(0.5, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
	} else {
		fr = Frame{v3(0, 0.5, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	}
	wm := xwgTernM(sis, MatMarble, MatCut)
	wall := xwgTernC(sis, st.Wall, st.Conc)
	for i, x := range []float64{0.42, L - 0.42} {
		c := fr.P(x, 0, 0)
		if sis {
			xwgSTower(m, c.X, c.Y, 0, 0.68, h+0.35, 0.6, st, i)
		} else {
			m.SetMat(MatCut)
			m.ExtrudeZ(WorldFrame().At(c.X, c.Y, 0), secOctC(0.74, 0.74, 0.12), 0, h+0.3, 0.02, st.Conc.Scale(0.92), st.Conc)
			m.SetMat(MatPaint)
			m.ExtrudeZ(WorldFrame().At(c.X, c.Y, 0), secOctC(0.8, 0.8, 0.14), h+0.3, h+0.36, 0.012, st.Dark, st.Wall)
			for _, s := range []float64{-1, 1} {
				wf := Frame{c.Add(fr.Y.Mul(s * 0.37)), fr.X.Mul(s), fr.Y.Mul(s), v3(0, 0, 1)}
				xwgWin(m, wf, 0, h-0.2, 0.2, 0.05, st, 0)
				xwgHazard(m, wf, -0.3, 0.3, 0.06, 0.14, 0.002)
			}
			xwgLamp(m, c.Add(fr.Y.Mul(0.3)).Add(v3(0, 0, h+0.4)), fr.Y.Add(v3(0, 0, -0.3)))
			xwgAntenna(m, c.Add(fr.Y.Mul(-0.2)).Add(v3(0, 0, h+0.36)), 0.4)
		}
	}
	m.SetMat(wm)
	m.BevelBox(fr.At(L/2, 0, h-0.06), L/2-0.75, 0.2, 0.08, 0.012, wall.Scale(0.95), wall)
	for _, s := range []float64{-1, 1} {
		if sis {
			af := Frame{fr.P(L/2, s*0.2, 0), fr.X.Mul(s), fr.Y.Mul(s), fr.Z}
			m.Extrude(af, [][2]float64{{-1.25, 0}, {-1.18, 0}, {-1.18, h * 0.5}, {0, h * 0.92}, {1.18, h * 0.5}, {1.18, 0}, {1.25, 0}, {1.25, h}, {-1.25, h}}, -0.03, 0.0, 0.01, st.Wall, st.Wall)
			m.SetMat(MatPaint)
			m.BevelBox(fr.At(L/2, s*0.204, h-0.03), L/2-0.75, 0.004, 0.025, 0.003, hwiSoBRed, hwiSoBRed)
			m.SetMat(MatMetal)
			hwiFleur(m, Frame{fr.P(L/2, s*0.2, h+0.12), fr.X.Mul(s), fr.Y.Mul(s), fr.Z}, 0.14, 0.015, st.Trim)
			m.SetMat(wm)
		} else {
			sf := Frame{fr.P(L/2, s*0.2, 0), fr.X.Mul(s), fr.Y.Mul(s), fr.Z}
			m.SetMat(MatPaint)
			m.BevelBox(fr.At(L/2, s*0.204, h-0.1), L/2-0.75, 0.004, 0.025, 0.003, pc, pc)
			xwgHazard(m, sf, -1.2, 1.2, h-0.2, h-0.14, 0.003)
			hwiCrest(m, Frame{fr.P(L/2, s*0.2, h+0.06), fr.X.Mul(s), fr.Y.Mul(s), fr.Z}, 0.32, 0.02, st.Trim)
		}
	}
	if !sis {
		exuHDSandbags(m, fr.P(0.85, 0, h+0.02), fr.P(L-0.85, 0, h+0.02), 1, hexc(0x9a8a62))
	} else {
		n := 8
		for i := 0; i < n; i++ {
			x := 0.85 + (L-1.7)*(float64(i)+0.5)/float64(n)
			m.SetMat(MatMarble)
			m.BevelBox(fr.At(x, 0, h+0.07), 0.07, 0.17, 0.05, 0.01, st.Wall, st.Wall.Scale(1.05))
		}
	}
	if sis {
		m.SetMat(MatPaint)
		for _, s := range []float64{-1, 1} {
			hx := L/2 + s*1.15
			ang := 0.0
			if open {
				ang = s * 1.3
			}
			dirv := fr.X.Mul(-s)
			dv := v3(dirv.X*math.Cos(ang)-dirv.Y*math.Sin(ang), dirv.X*math.Sin(ang)+dirv.Y*math.Cos(ang), 0)
			p := fr.P(hx, 0, 0)
			df := Frame{p.Add(dv.Mul(0.575)).Add(v3(0, 0, h*0.38)), dv, v3(-dv.Y, dv.X, 0), v3(0, 0, 1)}
			m.BevelBox(df, 0.57, 0.04, h*0.38, 0.01, hwiSoBRed.Scale(0.85), hwiSoBRed)
			m.SetMat(MatMetal)
			for _, z := range []float64{-0.2, 0.15} {
				m.BevelBox(df.At(0, 0, z), 0.56, 0.05, 0.02, 0.005, st.Trim.Scale(0.8), st.Trim)
			}
			m.SetMat(MatPaint)
		}
	} else {
		dz := 0.0
		if open {
			dz = h * 0.68
		}
		m.SetMat(MatMetal)
		df := fr.At(L/2, 0, dz+h*0.38)
		m.BevelBox(df, 1.15, 0.06, h*0.38, 0.012, st.Wall.Scale(0.8), st.Wall.Scale(0.85))
		for _, s := range []float64{-1, 1} {
			sf := Frame{fr.P(L/2, s*0.061, 0), fr.X.Mul(s), fr.Y.Mul(s), fr.Z}
			for z := dz + 0.12; z < dz+h*0.74; z += 0.12 {
				m.Groove(sf.P(-1.1, 0.001, z), sf.P(1.1, 0.001, z), sf.Y, 0.01, st.Dark)
			}
			xwgHazard(m, sf, -1.15, 1.15, dz, dz+0.1, 0.002)
		}
	}
	return m
}

type xwmBP struct {
	Stone, Wall, Dark, Roof, Trim, Gold, Win, Glow, PC RGB
	Krs                                                bool
	Age                                                int
	A                                                  float64
}

func xwmBPal(c *SFBCtx) xwmBP {
	p := xwmBP{PC: c.PC, Age: c.Age, A: float64(c.Age)}
	if c.F != nil && c.F.Key == "krasia" {
		p.Krs = true
		p.Stone, p.Wall, p.Dark = hexc(0x50545c), hexc(0x868c94), hexc(0x2a2e34)
		p.Roof, p.Trim, p.Gold = hexc(0x3a3e46), hwiAshRed, hwiAshGold
		p.Win, p.Glow = hexc(0x8ad0ff), hwiPsy
	} else {
		p.Stone, p.Wall, p.Dark = hexc(0x8a8a86), hexc(0x7c7e80), hexc(0x3c3c40)
		p.Roof, p.Trim, p.Gold = hexc(0x8a1c1c), hexc(0xc9b98a), hwiGold
		p.Win, p.Glow = hwiWin, hexc(0xffb050)
	}
	return p
}

func xwmBDummy(p xwmBP) *SFCtx {
	return &SFCtx{PC: p.PC}
}

func xwmBAt(m *Mesh, off V3, ith, yaw float64, draw func(tm *Mesh)) {
	tm := NewMesh()
	tm.Unit = m.Unit
	tm.ZBuf = true
	tm.SetMat(MatPaint)
	draw(tm)
	s, co := math.Sincos(yaw)
	tm.Transform(func(q V3) V3 {
		return v3(q.X*co-q.Y*s, q.X*s+q.Y*co, q.Z).Mul(ith).Add(off)
	})
	m.Append(tm)
}

func xwmBWall(cx, cy, w, d float64, side int) (Frame, float64) {
	switch side {
	case 0:
		return hwiWallFrame(v3(cx+w/2, cy, 0), v3(0, 1, 0), v3(1, 0, 0)), d / 2
	case 1:
		return hwiWallFrame(v3(cx, cy+d/2, 0), v3(-1, 0, 0), v3(0, 1, 0)), w / 2
	case 2:
		return hwiWallFrame(v3(cx-w/2, cy, 0), v3(0, -1, 0), v3(-1, 0, 0)), d / 2
	}
	return hwiWallFrame(v3(cx, cy-d/2, 0), v3(1, 0, 0), v3(0, -1, 0)), w / 2
}

func xwmBPlinth(m *Mesh, p xwmBP, cx, cy, w, d, h float64) {
	W := WorldFrame().At(cx, cy, 0)
	m.SetMat(MatCut)
	ch := math.Min(w, d) * 0.08
	m.ExtrudeZ(W, secOctC(w, d, ch), 0, h*0.6, 0.03, p.Stone.Scale(0.88), p.Stone)
	m.ExtrudeZ(W, secOctC(w-0.12, d-0.12, ch*0.8), h*0.6, h, 0.02, p.Stone, p.Stone.Scale(1.06))
	for side := 0; side < 2; side++ {
		fr, hl := xwmBWall(cx, cy, w, d, side)
		for i := -2; i <= 2; i++ {
			x := float64(i) * hl * 0.4
			m.Groove(fr.P(x, 0.001, 0.01), fr.P(x, 0.001, h*0.58), fr.Y, 0.012, p.Stone.Scale(0.6))
		}
	}
}

func xwmBBox(m *Mesh, p xwmBP, cx, cy, z0, w, d, h float64, band bool) {
	W := WorldFrame().At(cx, cy, z0)
	m.SetMat(MatCut)
	ch := math.Min(w, d) * 0.05
	m.ExtrudeZ(W, secOctC(w+0.07, d+0.07, ch), 0, 0.14, 0.02, p.Stone.Scale(0.9), p.Stone)
	m.ExtrudeZ(W, secOctC(w, d, ch), 0.14, h, 0.02, p.Wall, p.Wall.Scale(1.05))
	m.ExtrudeZ(W, secOctC(w+0.06, d+0.06, ch), h-0.05, h+0.02, 0.012, p.Dark, p.Wall.Scale(0.88))
	for side := 0; side < 2; side++ {
		fr, hl := xwmBWall(cx, cy, w, d, side)
		fr.O.Z = z0
		m.SetMat(MatCut)
		m.Groove(fr.P(-hl, 0.001, h*0.45), fr.P(hl, 0.001, h*0.45), fr.Y, 0.012, p.Wall.Scale(0.6))
		if band {
			col := p.Roof
			if p.Krs {
				col = p.Trim
			}
			m.SetMat(MatPaint)
			m.BevelBox(Frame{fr.P(0, 0.012, h-0.11), fr.X, fr.Y, fr.Z}, hl-0.04, 0.012, 0.035, 0.006, col, col)
			if p.Krs {
				m.SetMat(MatMetal)
				m.BevelBox(Frame{fr.P(0, 0.01, 0.2), fr.X, fr.Y, fr.Z}, hl-0.02, 0.01, 0.05, 0.008, hwiAshSilver, hwiAshSilver)
			}
		}
	}
	m.SetMat(MatCut)
}

func xwmBRoof(m *Mesh, p xwmBP, f Frame, L, W, H, o float64, gable bool) {
	t := 0.06
	k := H / (W / 2)
	Wo, e := W/2+o, o*k
	g := Frame{f.O, f.Y, f.X.Mul(-1), f.Z}
	prof := [][2]float64{{-Wo, -e - t}, {0, H - t}, {Wo, -e - t}, {Wo, -e}, {0, H}, {-Wo, -e}}
	old := m.SetMat(MatPaint)
	m.Extrude(g, prof, -L/2-o, L/2+o, 0.015, p.Roof, p.Roof.Scale(0.8))
	n := int(math.Max(2, H/0.14))
	ang := math.Atan2(H, W/2)
	for _, s := range []float64{1} {
		nrm := f.Z.Mul(math.Cos(ang)).Add(f.Y.Mul(s * math.Sin(ang)))
		for i := 1; i < n; i++ {
			u := float64(i) / float64(n)
			y, z := s*Wo*(1-u), -e+(H+e)*u
			m.Groove(f.P(-L/2-o, y, z+0.003), f.P(L/2+o, y, z+0.003), nrm, 0.014, p.Roof.Scale(0.6))
		}
	}
	m.SetMat(MatMetal)
	m.Tube(f.P(-L/2-o, 0, H+0.005), f.P(L/2+o, 0, H+0.005), 0.025, 6, p.Dark)
	if gable {
		fr := Frame{f.P(L/2, 0, 0), f.Y, f.X, f.Z}
		m.SetMat(MatCut)
		m.Extrude(fr, [][2]float64{{-W / 2, 0}, {W / 2, 0}, {0, H - t}}, -0.04, 0.005, 0.01, p.Wall, p.Wall)
	}
	m.SetMat(old)
}

func xwmBHall(m *Mesh, p xwmBP, cx, cy, z0, L, W, H, rh float64, nw, door int, rose bool) {
	xwmBBox(m, p, cx, cy, z0, L, W, H, true)
	f := WorldFrame().At(cx, cy, z0+H)
	xwmBRoof(m, p, f, L, W, rh, 0.08, true)
	fr, hl := xwmBWall(cx, cy, L, W, 1)
	fr.O.Z = z0
	m.SetMat(MatCut)
	for i := 0; i <= nw; i++ {
		x := -hl + 0.06 + (2*hl-0.12)*float64(i)/float64(nw)
		hwiButtress(m, fr, x, 0.14, H*0.92, 0.16, 0.09, p.Wall.Scale(0.94), p.Wall)
	}
	for i := 0; i < nw; i++ {
		x := -hl + 0.06 + (2*hl-0.12)*(float64(i)+0.5)/float64(nw)
		hwiWindow(m, fr, x, H*0.3, 0.1, H*0.45, p.Stone, p.Win, H > 0.9)
	}
	ff, fl := xwmBWall(cx, cy, L, W, 0)
	ff.O.Z = z0
	for _, x := range []float64{-fl * 0.86, fl * 0.86} {
		hwiButtress(m, ff, x, 0.14, H*0.95, 0.18, 0.1, p.Wall.Scale(0.94), p.Wall)
	}
	switch door {
	case 1:
		xwmBGate(m, p, ff, 0, math.Min(0.5, W*0.34), math.Min(H*0.75, 0.8), 0)
	case 2:
		xwmBGate(m, p, ff, 0, math.Min(0.9, W*0.6), math.Min(H*0.8, 0.85), 1)
	}
	if rose {
		hwiRose(m, ff, 0, H+rh*0.38, math.Min(rh*0.28, W*0.14), p.Stone, p.Win)
	}
}

func xwmBGate(m *Mesh, p xwmBP, fr Frame, x, w, h float64, kind int) {
	g := Frame{fr.P(x, 0, 0.14), fr.X, fr.Y, fr.Z}
	old := m.SetMat(MatCut)
	if kind == 0 {
		m.Extrude(g, hwiArchH(w*1.3, h*1.12, 5), 0, 0.07, 0.015, p.Stone.Scale(0.95), p.Stone)
		m.SetMat(MatPaint)
		door := p.Roof.Scale(0.85)
		if p.Krs {
			door = hexc(0x3a3226)
		}
		m.Extrude(g, hwiArchH(w, h, 5), 0.07, 0.09, 0.006, door, door)
		m.SetMat(MatMetal)
		m.Groove(g.P(0, 0.092, 0), g.P(0, 0.092, h*0.98), fr.Y, 0.012, p.Dark)
		for _, z := range []float64{0.22, 0.55} {
			m.BevelBox(Frame{g.P(0, 0.094, h*z), fr.X, fr.Y, fr.Z}, w*0.48, 0.006, 0.016, 0.004, p.Gold, p.Gold)
		}
	} else {
		m.BevelBox(Frame{g.P(-w/2-0.05, 0.035, h/2), fr.X, fr.Y, fr.Z}, 0.05, 0.05, h/2, 0.015, p.Stone, p.Stone)
		m.BevelBox(Frame{g.P(w/2+0.05, 0.035, h/2), fr.X, fr.Y, fr.Z}, 0.05, 0.05, h/2, 0.015, p.Stone, p.Stone)
		m.BevelBox(Frame{g.P(0, 0.04, h+0.06), fr.X, fr.Y, fr.Z}, w/2+0.1, 0.06, 0.07, 0.015, p.Stone.Scale(0.95), p.Stone)
		m.SetMat(MatMetal)
		m.BevelBox(Frame{g.P(0, 0.01, h/2), fr.X, fr.Y, fr.Z}, w/2, 0.01, h/2, 0.004, hexc(0x4a4c50), hexc(0x4a4c50))
		for i := 1; i < 6; i++ {
			z := h * float64(i) / 6
			m.Groove(g.P(-w/2, 0.021, z), g.P(w/2, 0.021, z), fr.Y, 0.012, hexc(0x26282c))
		}
		m.SetMat(MatFlat)
		n := 7
		for i := 0; i < n; i++ {
			x0 := -w/2 + w*float64(i)/float64(n)
			x1 := x0 + w/float64(n)*0.5
			m.Face(hexc(0xe0b020), g.P(x0, 0.024, 0.02), g.P(x1, 0.024, 0.02), g.P(x1+0.05, 0.024, 0.1), g.P(x0+0.05, 0.024, 0.1))
		}
		m.SetMat(MatPaint)
		m.BevelBox(Frame{g.P(0, 0.025, 0.06), fr.X, fr.Y, fr.Z}, w/2, 0.004, 0.045, 0.002, hexc(0x1a1a1a), hexc(0x1a1a1a))
	}
	m.SetMat(old)
}

func xwmBEmblem(m *Mesh, p xwmBP, fr Frame, x, z, s float64) {
	old := m.SetMat(MatPaint)
	g := Frame{fr.P(x, 0.01, z), fr.X, fr.Y, fr.Z}
	if p.Krs {
		hwiKrsI(m, g, s*0.8, s*0.08, p.Gold)
	} else {
		hwiCrest(m, g, s, s*0.08, p.Gold)
		m.LatheAxis(g.P(0, 0, 0), fr.Y, s*0.06, [][2]float64{{0, s * 0.26}, {1, s * 0.25}}, 14, hwiBRCream, true)
		m.LatheAxis(g.P(0, s*0.06, -0.01*s), fr.Y, s*0.03, [][2]float64{{0, s * 0.13}, {1, s * 0.12}}, 10, hexc(0x5a0e0e), true)
	}
	m.SetMat(old)
}

func xwmBCog(m *Mesh, fr Frame, x, z, r float64, n int, col, face RGB) {
	old := m.SetMat(MatMetal)
	g := Frame{fr.P(x, 0, z), fr.X, fr.Y, fr.Z}
	var prof [][2]float64
	ri, ro := r*0.8, r
	for i := 0; i < n; i++ {
		a0 := float64(i) / float64(n) * 2 * math.Pi
		da := 2 * math.Pi / float64(n)
		for _, q := range [][2]float64{{0, ri}, {0.18, ri}, {0.28, ro}, {0.62, ro}, {0.72, ri}} {
			a := a0 + q[0]*da
			prof = append(prof, [2]float64{math.Cos(a) * q[1], math.Sin(a) * q[1]})
		}
	}
	m.Extrude(g, prof, 0, r*0.16, r*0.04, col.Scale(0.85), col)
	m.SetMat(MatFlat)
	m.LatheAxis(g.P(0, r*0.16, 0), fr.Y, 0.004, [][2]float64{{0, r * 0.62}, {1, r * 0.6}}, 16, hexc(0x202022), true)
	m.SetMat(MatPaint)
	sk := g.At(0, r*0.17, 0)
	m.Extrude(sk, [][2]float64{{-r * 0.42, -r * 0.1}, {0, -r * 0.1}, {0, r * 0.45}, {-r * 0.28, r * 0.4}, {-r * 0.44, r * 0.15}}, 0, r*0.1, r*0.03, hwiBone.Scale(0.9), hwiBone)
	m.Extrude(sk, [][2]float64{{0, -r * 0.1}, {r * 0.42, -r * 0.1}, {r * 0.44, r * 0.15}, {r * 0.28, r * 0.4}, {0, r * 0.45}}, 0, r*0.1, r*0.03, hwiSteel.Scale(0.9), hwiSteel)
	m.Extrude(sk, [][2]float64{{-r * 0.26, -r * 0.42}, {r * 0.26, -r * 0.42}, {r * 0.3, -r * 0.1}, {-r * 0.3, -r * 0.1}}, 0, r*0.08, r*0.02, hwiBone.Scale(0.85), hwiBone)
	m.SetMat(MatFlat)
	m.Face(hexc(0x101010), sk.P(-r*0.3, r*0.105, r*0.12), sk.P(-r*0.08, r*0.105, r*0.12), sk.P(-r*0.18, r*0.105, r*0.0))
	m.GlowDot(hexc(0xff3020), sk.P(r*0.18, r*0.12, r*0.1), r*0.09)
	m.SetMat(old)
}

func xwmBStack(m *Mesh, p xwmBP, base V3, r, h float64, glow bool) {
	old := m.SetMat(MatMetal)
	m.LatheAxis(base, v3(0, 0, 1), h, [][2]float64{{0, r * 1.25}, {0.06, r * 1.25}, {0.08, r}, {0.45, r}, {0.47, r * 1.15}, {0.5, r * 1.15}, {0.52, r}, {0.9, r}, {0.92, r * 1.2}, {1, r * 1.2}}, 10, hexc(0x3a3836), true)
	m.SetMat(MatFlat)
	m.LatheAxis(base.Add(v3(0, 0, h)), v3(0, 0, 1), 0.004, [][2]float64{{0, r * 0.95}, {1, r * 0.9}}, 10, hexc(0x141414), true)
	if glow {
		m.GlowDot(hexc(0xff9040), base.Add(v3(0, 0, h+0.02)), r*0.9)
	}
	m.SetMat(old)
}

func xwmBMast(m *Mesh, p xwmBP, base V3, h float64, dish bool) {
	old := m.SetMat(MatMetal)
	m.LatheAxis(base, v3(0, 0, 1), h, [][2]float64{{0, 0.035}, {0.3, 0.025}, {1, 0.012}}, 6, hwiGun, true)
	for i, z := range []float64{0.45, 0.68, 0.86} {
		w := 0.16 - 0.04*float64(i)
		m.Tube(base.Add(v3(-w*0.5, -w, h*z)), base.Add(v3(w*0.5, w, h*z)), 0.008, 4, hwiGun)
	}
	m.GlowDot(hexc(0xff3020), base.Add(v3(0, 0, h+0.02)), 0.03)
	if dish {
		d := base.Add(v3(0.04, 0.04, h*0.6))
		m.LatheAxis(d, v3(0.6, 0.6, 0.5).Norm(), 0.08, [][2]float64{{0, 0.02}, {0.3, 0.12}, {1, 0.2}}, 12, hwiSteel, true)
		m.Tube(d, d.Add(v3(0.12, 0.12, 0.1)), 0.008, 4, hwiGun)
	}
	m.SetMat(old)
}

func xwmBPad(m *Mesh, p xwmBP, cx, cy, z, r float64) {
	W := WorldFrame().At(cx, cy, 0)
	old := m.SetMat(MatMetal)
	pts := secOctC(r*2, r*2, r*0.6)
	m.ExtrudeZ(W, pts, 0, z, 0.02, hexc(0x4a4c50), hexc(0x56585c))
	m.SetMat(MatFlat)
	in := secOctC(r*1.7, r*1.7, r*0.5)
	for i := range pts {
		j := (i + 1) % len(pts)
		for k := 0; k < 3; k++ {
			t0, t1 := float64(k)/3, (float64(k)+0.5)/3
			a := v3(pts[i][0]+(pts[j][0]-pts[i][0])*t0, pts[i][1]+(pts[j][1]-pts[i][1])*t0, 0)
			b := v3(pts[i][0]+(pts[j][0]-pts[i][0])*t1, pts[i][1]+(pts[j][1]-pts[i][1])*t1, 0)
			ai := v3(in[i][0]+(in[j][0]-in[i][0])*t0, in[i][1]+(in[j][1]-in[i][1])*t0, 0)
			bi := v3(in[i][0]+(in[j][0]-in[i][0])*t1, in[i][1]+(in[j][1]-in[i][1])*t1, 0)
			o := v3(cx, cy, z+0.003)
			m.Face(hexc(0xd8a818), a.Add(o), b.Add(o), bi.Add(o), ai.Add(o))
		}
	}
	m.Torus(v3(cx, cy, z+0.004), v3(0, 0, 1), r*0.45, 0.012, 16, 3, hexc(0xd8d0b0))
	m.SetMat(MatMetal)
	for i := 0; i < 8; i += 2 {
		q := pts[i]
		m.GlowDot(hexc(0xff6030), v3(cx+q[0]*0.97, cy+q[1]*0.97, z+0.02), 0.025)
	}
	m.SetMat(old)
}

func xwmBTower(m *Mesh, p xwmBP, x, y, z0, w, h, sp float64, crenel bool) {
	xwmBTowerW(m, p, x, y, z0, w, h, sp, crenel, h > 0.6)
}

func xwmBTowerW(m *Mesh, p xwmBP, x, y, z0, w, h, sp float64, crenel, win bool) {
	W := WorldFrame().At(x, y, z0)
	old := m.SetMat(MatCut)
	ch := w * 0.28
	m.ExtrudeZ(W, secOctC(w+0.05, w+0.05, ch), 0, 0.1, 0.015, p.Stone.Scale(0.9), p.Stone)
	m.ExtrudeZ(W, secOctC(w, w, ch), 0.1, h, 0.015, p.Wall, p.Wall.Scale(1.04))
	m.ExtrudeZ(W, secOctC(w+0.07, w+0.07, ch), h, h+0.05, 0.012, p.Dark, p.Wall.Scale(0.9))
	for side := 0; side < 2; side++ {
		fr, _ := xwmBWall(x, y, w, w, side)
		fr.O.Z = z0
		if win {
			hwiWindow(m, fr, 0, h*0.55, math.Min(0.09, w*0.25), h*0.25, p.Stone, p.Win, false)
		}
		m.SetMat(MatPaint)
		col := p.Roof
		if p.Krs {
			col = p.Trim
		}
		m.BevelBox(Frame{fr.P(0, 0.01, h-0.07), fr.X, fr.Y, fr.Z}, w*0.3, 0.01, 0.025, 0.005, col, col)
		m.SetMat(MatCut)
	}
	if crenel {
		hwiCrenels(m, W.At(0, 0, h+0.05), secOctC(w+0.05, w+0.05, ch), 0, 1, 0.06, p.Wall, p.Wall.Scale(1.06))
	}
	if sp > 0 {
		m.SetMat(MatPaint)
		hwiSpire(m, v3(x, y, z0+h+0.05), w*0.45, sp, 8, p.Roof)
	}
	m.SetMat(old)
}

func xwmBBunker(m *Mesh, p xwmBP, x, y, z0, w0, w1, h float64, col RGB) {
	old := m.SetMat(MatPaint)
	f := WorldFrame().At(x, y, z0).Pitch(math.Pi / 2)
	m.LoftF(f, []float64{0, h * 0.82, h}, [][][2]float64{secOctC(w0, w0, w0*0.3), secOctC(w1, w1, w1*0.3), secOctC(w1*0.96, w1*0.96, w1*0.29)}, col, true)
	m.SetMat(MatMetal)
	slope := (w0 - w1) / 2 / (h * 0.82)
	for side := 0; side < 2; side++ {
		fr, _ := xwmBWall(x, y, w0, w0, side)
		fr.O.Z = z0
		n := fr.Y.Add(v3(0, 0, slope)).Norm()
		z := h * 0.6
		in := (w0 - w1) / 2 * (z / (h * 0.82))
		c := fr.P(0, -in+0.004, z)
		m.Groove(c.Sub(fr.X.Mul(w1*0.3)), c.Add(fr.X.Mul(w1*0.3)), n, 0.05, hexc(0x0c0c0c))
		z2 := h * 0.25
		in2 := (w0 - w1) / 2 * (z2 / (h * 0.82))
		exuHDRivets(m, fr.P(-w0*0.3, -in2+0.004, z2), fr.P(w0*0.3, -in2+0.004, z2), n, 0.08, 0.012, col.Scale(0.8))
	}
	m.SetMat(old)
}

func xwmBCrates(m *Mesh, p xwmBP, base V3, s float64, n int) {
	old := m.SetMat(MatPaint)
	cols := []RGB{hexc(0x4a5040), p.Roof.Scale(0.8), hexc(0x5a5048)}
	for i := 0; i < n; i++ {
		a := float64(i) * 2.1
		q := base.Add(v3(math.Cos(a)*s*0.9*float64(i%3), math.Sin(a)*s*0.9*float64(i%3), 0))
		h := s * 0.4
		z := 0.0
		if i == 3 {
			q, z = base, s*0.8
		}
		f := WorldFrame().At(q.X, q.Y, q.Z+z+h).Yaw(a * 0.3)
		m.BevelBox(f, s*0.5, s*0.38, h, s*0.06, cols[i%3], cols[i%3].Scale(1.1))
		m.SetMat(MatMetal)
		m.BevelBox(f.At(0, 0, 0), s*0.52, s*0.08, h*1.02, s*0.02, hwiGun, hwiGun)
		m.SetMat(MatPaint)
	}
	m.SetMat(old)
}

func xwmBBrazier(m *Mesh, p xwmBP, base V3, h float64, fire RGB) {
	old := m.SetMat(MatMetal)
	m.LatheAxis(base, v3(0, 0, 1), h, [][2]float64{{0, 0.06}, {0.1, 0.05}, {0.15, 0.03}, {0.8, 0.025}, {0.85, 0.07}, {1, 0.09}}, 8, p.Dark.Scale(1.2), true)
	m.SetMat(MatFlat)
	m.GlowDot(fire, base.Add(v3(0, 0, h+0.04)), 0.07)
	m.GlowDot(fire.Scale(0.8), base.Add(v3(0, 0, h+0.1)), 0.045)
	m.SetMat(old)
}

func xwmBCandles(m *Mesh, base V3, s float64, n int) {
	old := m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		a := float64(i) * 2.4
		r := s * (0.3 + 0.2*float64(i%3))
		q := base.Add(v3(math.Cos(a)*r, math.Sin(a)*r, 0))
		h := s * (0.4 + 0.3*float64(i%2))
		m.Tube(q, q.Add(v3(0, 0, h)), s*0.06, 5, hwiBone)
		m.GlowDot(hexc(0xffd070), q.Add(v3(0, 0, h+s*0.06)), s*0.07)
	}
	m.SetMat(old)
}

func xwmBStatue(m *Mesh, p xwmBP, base V3, h, yaw float64, col, gold RGB, gk bool) {
	old := m.SetMat(MatCut)
	m.ExtrudeZ(WorldFrame().At(base.X, base.Y, base.Z), secOctC(h*0.5, h*0.5, h*0.12), 0, h*0.18, 0.02, p.Stone.Scale(0.9), p.Stone)
	xwmBAt(m, base.Add(v3(0, 0, h*0.18)), h/1.15, yaw, func(tm *Mesh) {
		o := xwmPAOpt{H: 1.15, Armor: col, Trim: gold, Eye: col.Scale(0.8), Head: 1, Hair: col.Scale(0.9), Skin: col, R: xwSword, Blade: col.Scale(1.1), Cape: col.Scale(0.92), Seals: false, PadCol: gold, Pack: 2}
		if gk {
			o.Head, o.R, o.Pack = 3, xwHalberd, 3
		}
		xwmPA(tm, &SFCtx{PC: p.PC}, o)
	})
	m.SetMat(old)
}

func xwmBPipes(m *Mesh, pts []V3, side V3, r float64, n int, col RGB) {
	old := m.SetMat(MatMetal)
	for i := 0; i < n; i++ {
		off := side.Mul((float64(i) - float64(n-1)/2) * r * 2.6)
		q := make([]V3, len(pts))
		for j, pt := range pts {
			q[j] = pt.Add(off)
		}
		m.TubePath(q, r, r, 6, col)
	}
	m.SetMat(old)
}

func xwmBCrenLine(m *Mesh, a, b, out V3, n int, s float64, side, top RGB) {
	d := b.Sub(a)
	f := Frame{a, d.Norm(), out.Norm(), v3(0, 0, 1)}
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.5) / float64(n)
		m.BevelBox(Frame{a.Add(d.Mul(t)).Add(v3(0, 0, s*0.6)), f.X, f.Y, f.Z}, s*0.75, s*0.4, s*0.6, s*0.12, side, top)
	}
}
