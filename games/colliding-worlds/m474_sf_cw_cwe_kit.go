package main

import "math"

var (
	kabuJoint = hexc(0x30343e)
	kabuUnder = hexc(0x2c3038)
	kabuSeam  = hexc(0x1c1e24)
	kabuGold  = hexc(0xd8b048)
	kabuVisor = hexc(0x40e0ff)
)

func kabuBox(m *Mesh, f Frame, hx, hy, hz float64, col RGB) {
	bv := math.Min(hx, math.Min(hy, hz)) * 0.3
	m.BevelBox(f, hx, hy, hz, bv, col, col.Scale(1.04))
}

func kabuSlab(m *Mesh, f Frame, prof [][2]float64, w float64, col RGB) {
	m.Extrude(f, prof, -w/2, w/2, math.Min(w*0.3, 0.02), col, col.Scale(1.05))
}

func kabuPlan(m *Mesh, f Frame, prof [][2]float64, z0, z1 float64, col, top RGB) {
	m.ExtrudeZ(f, prof, z0, z1, math.Min((z1-z0)*0.3, 0.03), col, top)
}

func kabuFin(m *Mesh, base, tip, side V3, w, th float64, col RGB) {
	d := tip.Sub(base)
	s := side.Norm()
	u := d.Cross(s).Norm().Mul(w / 2)
	t := s.Mul(th / 2)
	a0, a1 := base.Add(u).Add(t), base.Sub(u).Add(t)
	b0, b1 := base.Add(u).Sub(t), base.Sub(u).Sub(t)
	tp, tn := tip.Add(t.Mul(0.3)), tip.Sub(t.Mul(0.3))
	m.Face(col, a0, a1, tp)
	m.Face(col, b1, b0, tn)
	m.Face(col.Scale(0.9), a0, tp, tn, b0)
	m.Face(col.Scale(0.85), a1, b1, tn, tp)
	m.Face(col.Scale(0.8), a0, b0, b1, a1)
}

func kabuTube(m *Mesh, a, b V3, r float64, n int, col RGB) {
	m.LatheAxis(a, b.Sub(a).Norm(), b.Sub(a).Len(), [][2]float64{{0, r}, {1, r}}, n, col, true)
}

func kabuSun(m *Mesh, c, nrm, up V3, r float64, n int, col RGB) {
	nrm = nrm.Norm()
	u := up.Sub(nrm.Mul(up.Dot(nrm))).Norm()
	v := nrm.Cross(u).Norm()
	o := c.Add(nrm.Mul(0.002))
	pt := func(a, rr float64) V3 { return o.Add(u.Mul(math.Cos(a) * rr)).Add(v.Mul(math.Sin(a) * rr)) }
	var disc []V3
	for i := 0; i < 10; i++ {
		disc = append(disc, pt(float64(i)/10*2*math.Pi, r*0.36))
	}
	m.Face(col, disc...)
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + math.Pi/float64(n)*0.5
		w := math.Pi / float64(n) * 0.5
		m.Face(col, pt(a-w*0.5, r*0.38), pt(a+w*0.5, r*0.38), pt(a+w, r), pt(a-w, r))
	}
}

func kabuHex(w, h, k float64) [][2]float64 {
	a, b := w/2, h/2
	return [][2]float64{{-a * (1 - k), -b}, {a * (1 - k), -b}, {a, 0}, {a * (1 - k), b}, {-a * (1 - k), b}, {-a, 0}}
}

func kabuHull(m *Mesh, f Frame, xs, ws, hs, zs []float64, sec func(w, h float64) [][2]float64, col RGB) {
	secs := make([][][2]float64, len(xs))
	for i := range xs {
		s := sec(ws[i], hs[i])
		out := make([][2]float64, len(s))
		for j, q := range s {
			out[j] = [2]float64{q[0], q[1] + zs[i]}
		}
		secs[i] = out
	}
	m.LoftF(f, xs, secs, col, true)
}

func kabuLerp(a, b V3, t float64) V3 { return a.Add(b.Sub(a).Mul(t)) }
