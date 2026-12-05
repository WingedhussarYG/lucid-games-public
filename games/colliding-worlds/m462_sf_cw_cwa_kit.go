package main

import "math"

var (
	sofiGrey     = hexc(0x86909a)
	sofiSteel    = hexc(0x6c7884)
	sofiBlue     = hexc(0x2f5fae)
	sofiNavy     = hexc(0x1e2e4a)
	sofiWhite    = hexc(0xdfe4ea)
	sofiGun      = hexc(0x34383e)
	sofiBlack    = hexc(0x15171a)
	sofiTrack    = hexc(0x2a2b2d)
	sofiRubber   = hexc(0x1c1d1f)
	sofiConc     = hexc(0xb4b2aa)
	sofiConcD    = hexc(0x8a8880)
	sofiGlass    = hexc(0x4a7ea8)
	sofiBeamtank = hexc(0x9ae4ff)
	sofiDapina   = hexc(0x70c8ff)
	sofiCryo     = hexc(0xb0f0ff)
	sofiLamp     = hexc(0xfff0b8)
	sofiOlive    = hexc(0x5a6650)
	sofiKhaki    = hexc(0x8a8466)
	sofiSkin     = hexc(0xd2a080)
)

func sofiFr(x, y, z float64) Frame { return WorldFrame().At(x, y, z) }

func sofiGlowFrom(m *Mesh, from int) {
	for i := from; i < len(m.cur.F); i++ {
		m.cur.F[i].Glow = true
	}
}

func sofiAlphaFrom(m *Mesh, from int, a float64) {
	for i := from; i < len(m.cur.F); i++ {
		m.cur.F[i].Alpha = a
	}
}

func sofiBeamtankN(m *Mesh, cx, cy, z0, h, r0, r1 float64, n int, side, top RGB) {
	ph := math.Pi / float64(n)
	for i := 0; i < n; i++ {
		a0 := float64(i)*2*math.Pi/float64(n) + ph
		a1 := float64(i+1)*2*math.Pi/float64(n) + ph
		p0, p1 := v3(cx+math.Cos(a0)*r0, cy+math.Sin(a0)*r0, z0), v3(cx+math.Cos(a1)*r0, cy+math.Sin(a1)*r0, z0)
		q0, q1 := v3(cx+math.Cos(a0)*r1, cy+math.Sin(a0)*r1, z0+h), v3(cx+math.Cos(a1)*r1, cy+math.Sin(a1)*r1, z0+h)
		m.Face(side, p0, p1, q1, q0)
	}
	pts := make([]V3, n)
	for i := 0; i < n; i++ {
		a := float64(i)*2*math.Pi/float64(n) + ph
		pts[n-1-i] = v3(cx+math.Cos(a)*r1, cy+math.Sin(a)*r1, z0+h)
	}
	m.Face(top, pts...)
}

func sofiWheel(m *Mesh, x, y, r, w float64) {
	s := 1.0
	if y < 0 {
		s = -1
	}
	m.SetMat(MatFlat)
	m.LatheAxis(v3(x, y-s*w/2, r), v3(0, s, 0), w, [][2]float64{{0, r * 0.88}, {0.15, r}, {0.85, r}, {1, r * 0.88}}, 10, sofiRubber, true)
	m.SetMat(MatMetal)
	m.LatheAxis(v3(x, y+s*w*0.45, r), v3(0, s, 0), w*0.12, [][2]float64{{0, r * 0.55}, {1, r * 0.45}}, 8, sofiSteel, true)
}

func sofiFuselage(m *Mesh, xs, ws, hs, zs []float64, col RGB) {
	var secs [][][2]float64
	for i := range xs {
		a, b := ws[i]/2, hs[i]/2
		z := zs[i]
		secs = append(secs, [][2]float64{{0, z - b}, {a, z - b*0.45}, {a * 0.92, z + b*0.4}, {0, z + b}, {-a * 0.92, z + b*0.4}, {-a, z - b*0.45}})
	}
	m.SetMat(MatPaint)
	m.LoftF(WorldFrame(), xs, secs, col, true)
}

func sofiWing(m *Mesh, prof [][2]float64, z, t float64, col RGB, both bool) {
	m.SetMat(MatPaint)
	m.ExtrudeZ(WorldFrame(), prof, z-t/2, z+t/2, t*0.3, col, col.Scale(1.05))
	if both {
		mir := make([][2]float64, len(prof))
		for i, q := range prof {
			mir[len(prof)-1-i] = [2]float64{q[0], -q[1]}
		}
		m.ExtrudeZ(WorldFrame(), mir, z-t/2, z+t/2, t*0.3, col, col.Scale(1.05))
	}
}

func sofiFin(m *Mesh, prof [][2]float64, y, t float64, col RGB) {
	m.SetMat(MatPaint)
	m.Extrude(WorldFrame(), prof, y-t/2, y+t/2, t*0.3, col, col.Scale(1.04))
}

func sofiCanopy(m *Mesh, x0, x1, w, h, z float64) {
	m.SetMat(MatGlass)
	xs := []float64{x0, x0 + (x1-x0)*0.3, x1}
	sec := func(k float64) [][2]float64 {
		a := w / 2 * k
		return [][2]float64{{-a, z}, {a, z}, {a * 0.7, z + h*k}, {-a * 0.7, z + h*k}}
	}
	m.LoftF(WorldFrame(), xs, [][][2]float64{sec(0.6), sec(1), sec(0.25)}, sofiGlass, true)
}

func sofiJetGlow(m *Mesh, c *SFCtx, p V3, r, l float64) {
	m.SetMat(MatMetal)
	m.LatheAxis(p, v3(-1, 0, 0), l, [][2]float64{{0, r}, {0.6, r * 0.95}, {1, r * 0.82}}, 8, sofiGun, true)
	if c.Anim == 1 || c.Fight {
		n0 := len(m.cur.F)
		m.LatheAxis(p.Add(v3(-l, 0, 0)), v3(-1, 0, 0), l*1.2, [][2]float64{{0, r * 0.75}, {1, r * 0.05}}, 8, hexc(0xffb860), true)
		sofiGlowFrom(m, n0)
		sofiAlphaFrom(m, n0, 0.7)
	}
}
