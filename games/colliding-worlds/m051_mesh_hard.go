package main

import (
	"math"
	"os"
)

type Frame struct{ O, X, Y, Z V3 }

func (f Frame) P(x, y, z float64) V3 {
	return f.O.Add(f.X.Mul(x)).Add(f.Y.Mul(y)).Add(f.Z.Mul(z))
}

//go:noinline
func (f Frame) At(x, y, z float64) Frame { g := f; g.O = f.P(x, y, z); return g }

func (f Frame) Yaw(a float64) Frame {
	s, c := math.Sincos(a)
	g := f
	g.X = f.X.Mul(c).Add(f.Y.Mul(s))
	g.Y = f.Y.Mul(c).Sub(f.X.Mul(s))
	return g
}

func (f Frame) Pitch(a float64) Frame {
	s, c := math.Sincos(a)
	g := f
	g.X = f.X.Mul(c).Add(f.Z.Mul(s))
	g.Z = f.Z.Mul(c).Sub(f.X.Mul(s))
	return g
}

func (f Frame) Roll(a float64) Frame {
	s, c := math.Sincos(a)
	g := f
	g.Y = f.Y.Mul(c).Add(f.Z.Mul(s))
	g.Z = f.Z.Mul(c).Sub(f.Y.Mul(s))
	return g
}

//go:noinline
func WorldFrame() Frame { return Frame{V3{}, V3{1, 0, 0}, V3{0, 1, 0}, V3{0, 0, 1}} }

func FrameAlong(a, b, up V3) Frame {
	x := b.Sub(a).Norm()
	y := up.Cross(x)
	if y.Len() < 1e-6 {
		y = V3{0, 1, 0}.Cross(x)
		if y.Len() < 1e-6 {
			y = V3{0, 0, 1}.Cross(x)
		}
	}
	y = y.Norm()
	return Frame{a, x, y, x.Cross(y)}
}

func (m *Mesh) BevelBox(f Frame, hx, hy, hz, bv float64, side, top RGB) {
	sfKit("bevel")
	bv = math.Min(bv, math.Min(hx, math.Min(hy, hz))*0.95)
	type c3 struct{ px, py, pz V3 }
	var C [2][2][2]c3
	for i, sx := range []float64{-1, 1} {
		for j, sy := range []float64{-1, 1} {
			for k, sz := range []float64{-1, 1} {
				C[i][j][k] = c3{
					f.P(sx*hx, sy*(hy-bv), sz*(hz-bv)),
					f.P(sx*(hx-bv), sy*hy, sz*(hz-bv)),
					f.P(sx*(hx-bv), sy*(hy-bv), sz*hz),
				}
			}
		}
	}
	face := func(pts ...V3) {
		n := faceNormal(pts)
		col := side
		if math.Abs(n.Z) > 0.6 && n.Dot(f.Z) > 0.5 {
			col = top
		}
		m.Face(col, pts...)
	}
	for i := 0; i < 2; i++ {
		face(C[i][0][0].px, C[i][1][0].px, C[i][1][1].px, C[i][0][1].px)
	}
	for j := 0; j < 2; j++ {
		face(C[0][j][0].py, C[1][j][0].py, C[1][j][1].py, C[0][j][1].py)
	}
	for k := 0; k < 2; k++ {
		face(C[0][0][k].pz, C[1][0][k].pz, C[1][1][k].pz, C[0][1][k].pz)
	}
	if bv <= 1e-6 {
		return
	}
	for j := 0; j < 2; j++ {
		for k := 0; k < 2; k++ {
			face(C[0][j][k].py, C[1][j][k].py, C[1][j][k].pz, C[0][j][k].pz)
		}
	}
	for i := 0; i < 2; i++ {
		for k := 0; k < 2; k++ {
			face(C[i][0][k].px, C[i][1][k].px, C[i][1][k].pz, C[i][0][k].pz)
		}
	}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			face(C[i][j][0].px, C[i][j][1].px, C[i][j][1].py, C[i][j][0].py)
		}
	}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			for k := 0; k < 2; k++ {
				face(C[i][j][k].px, C[i][j][k].py, C[i][j][k].pz)
			}
		}
	}
}

func polyArea2(p [][2]float64) float64 {
	a := 0.0
	for i := range p {
		j := (i + 1) % len(p)
		a += p[i][0]*p[j][1] - p[j][0]*p[i][1]
	}
	return a / 2
}

func polyInset(p [][2]float64, d float64) [][2]float64 {
	n := len(p)
	ccw := polyArea2(p) > 0
	out := make([][2]float64, n)
	for i := 0; i < n; i++ {
		a, b, c := p[(i+n-1)%n], p[i], p[(i+1)%n]
		in := func(u, v [2]float64) [2]float64 {
			dx, dy := v[0]-u[0], v[1]-u[1]
			l := math.Hypot(dx, dy)
			if l < 1e-12 {
				return [2]float64{}
			}
			if ccw {
				return [2]float64{-dy / l, dx / l}
			}
			return [2]float64{dy / l, -dx / l}
		}
		n1, n2 := in(a, b), in(b, c)
		mx, my := n1[0]+n2[0], n1[1]+n2[1]
		ml := math.Hypot(mx, my)
		if ml < 1e-9 {
			out[i] = [2]float64{b[0] + n1[0]*d, b[1] + n1[1]*d}
			continue
		}
		mx, my = mx/ml, my/ml
		k := d / math.Max(0.33, mx*n1[0]+my*n1[1])
		out[i] = [2]float64{b[0] + mx*k, b[1] + my*k}
	}
	return out
}

func triangulate(p [][2]float64) [][3]int {
	n := len(p)
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	ccw := polyArea2(p) > 0
	cross := func(a, b, c [2]float64) float64 {
		return (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
	}
	inTri := func(q, a, b, c [2]float64) bool {
		d1, d2, d3 := cross(a, b, q), cross(b, c, q), cross(c, a, q)
		neg := d1 < 0 || d2 < 0 || d3 < 0
		pos := d1 > 0 || d2 > 0 || d3 > 0
		return !(neg && pos)
	}
	var out [][3]int
	guard := 0
	for len(idx) > 3 && guard < 10000 {
		guard++
		cut := false
		for i := range idx {
			ia, ib, ic := idx[(i+len(idx)-1)%len(idx)], idx[i], idx[(i+1)%len(idx)]
			cr := cross(p[ia], p[ib], p[ic])
			if (ccw && cr <= 1e-12) || (!ccw && cr >= -1e-12) {
				continue
			}
			ok := true
			for _, o := range idx {
				if o != ia && o != ib && o != ic && inTri(p[o], p[ia], p[ib], p[ic]) {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			out = append(out, [3]int{ia, ib, ic})
			idx = append(idx[:i], idx[i+1:]...)
			cut = true
			break
		}
		if !cut {
			break
		}
	}
	if len(idx) == 3 {
		out = append(out, [3]int{idx[0], idx[1], idx[2]})
	}
	return out
}

func (m *Mesh) Extrude(f Frame, prof [][2]float64, y0, y1, bv float64, side, cap RGB) {
	sfKit("extrude")
	n := len(prof)
	if n < 3 {
		return
	}
	bv = math.Min(bv, (y1-y0)*0.45)
	in := prof
	if bv > 1e-6 {
		in = polyInset(prof, bv)
	}
	P := func(q [2]float64, y float64) V3 { return f.P(q[0], y, q[1]) }
	ya, yb := y0+bv, y1-bv
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Face(side, P(prof[i], ya), P(prof[j], ya), P(prof[j], yb), P(prof[i], yb))
		if bv > 1e-6 {
			m.Face(side, P(prof[i], ya), P(prof[j], ya), P(in[j], y0), P(in[i], y0))
			m.Face(side, P(prof[i], yb), P(prof[j], yb), P(in[j], y1), P(in[i], y1))
		}
	}
	for _, t := range triangulate(in) {
		m.Face(cap, P(in[t[0]], y0), P(in[t[1]], y0), P(in[t[2]], y0))
		m.Face(cap, P(in[t[0]], y1), P(in[t[1]], y1), P(in[t[2]], y1))
	}
}

func (m *Mesh) ExtrudeZ(f Frame, prof [][2]float64, z0, z1, bv float64, side, top RGB) {
	g := Frame{f.O, f.X, f.Z.Mul(-1), f.Y}
	m.Extrude(g, prof, -z1, -z0, bv, side, top)
}

func (m *Mesh) Stud(p, nrm V3, r, h float64, c RGB) {
	nrm = nrm.Norm()
	m.LatheAxis(p, nrm, h, [][2]float64{{0, r}, {0.55, r * 0.92}, {1, r * 0.45}}, 6, c, true)
}

func (m *Mesh) Groove(a, b, nrm V3, w float64, c RGB) {
	nrm = nrm.Norm()
	d := b.Sub(a).Norm()
	s := nrm.Cross(d).Norm().Mul(w / 2)
	o := nrm.Mul(0.0015)
	m.Face(c, a.Add(o).Sub(s), b.Add(o).Sub(s), b.Add(o).Add(s), a.Add(o).Add(s))
}

func (m *Mesh) Tube(a, b V3, r float64, n int, c RGB) {
	m.LatheAxis(a, b.Sub(a).Norm(), b.Sub(a).Len(), [][2]float64{{0, r}, {1, r}}, n, c, true)
}

func (m *Mesh) TrackLoop(f Frame, path [][2]float64, y0, y1, th, link float64, phase float64, c RGB) {
	sfKit("track")
	out := polyInset(path, -th)
	n := len(path)
	P := func(q [2]float64, y float64) V3 { return f.P(q[0], y, q[1]) }
	dk := c.Scale(0.75)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Face(c, P(out[i], y0), P(out[j], y0), P(out[j], y1), P(out[i], y1))
		m.Face(dk, P(path[i], y0), P(out[i], y0), P(out[j], y0), P(path[j], y0))
		m.Face(dk, P(path[i], y1), P(out[i], y1), P(out[j], y1), P(path[j], y1))
	}

	total := 0.0
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		total += math.Hypot(out[j][0]-out[i][0], out[j][1]-out[i][1])
	}
	if link <= 0 {
		return
	}
	cnt := int(total / link)
	s := (phase - math.Floor(phase)) * link
	seg, acc := 0, 0.0
	for k := 0; k < cnt; k++ {
		t := s + float64(k)*link
		for seg < n {
			j := (seg + 1) % n
			l := math.Hypot(out[j][0]-out[seg][0], out[j][1]-out[seg][1])
			if t <= acc+l {
				u := (t - acc) / math.Max(l, 1e-9)
				a, b := out[seg], out[j]
				q := [2]float64{a[0] + (b[0]-a[0])*u, a[1] + (b[1]-a[1])*u}
				dx, dz := (b[0]-a[0])/math.Max(l, 1e-9), (b[1]-a[1])/math.Max(l, 1e-9)

				nx, nz := dz, -dx
				if polyArea2(path) < 0 {
					nx, nz = -dz, dx
				}
				h := th * 0.6
				w := link * 0.32
				p0 := [2]float64{q[0] - dx*w, q[1] - dz*w}
				p1 := [2]float64{q[0] + dx*w, q[1] + dz*w}
				p2 := [2]float64{p1[0] + nx*h, p1[1] + nz*h}
				p3 := [2]float64{p0[0] + nx*h, p0[1] + nz*h}
				m.Face(c.Scale(1.15), P(p3, y0), P(p2, y0), P(p2, y1), P(p3, y1))
				if inSFUnit && !hdLimbOld {
					g := link * 0.5
					if u*l+g+link*0.1 < l {
						s0 := [2]float64{q[0] + dx*(g-link*0.07) + nx*th*0.04, q[1] + dz*(g-link*0.07) + nz*th*0.04}
						s1 := [2]float64{q[0] + dx*(g+link*0.07) + nx*th*0.04, q[1] + dz*(g+link*0.07) + nz*th*0.04}
						m.Face(c.Scale(0.45), P(s0, y0), P(s1, y0), P(s1, y1), P(s0, y1))
					}
					e := (y1 - y0) * 0.012
					pm := [2]float64{q[0] - nx*th*0.5, q[1] - nz*th*0.5}
					for _, y := range []float64{y0 - e, y1 + e} {
						m.Face(c.Scale(1.3), P([2]float64{pm[0] - dx*w*0.5, pm[1] - dz*w*0.5}, y), P([2]float64{pm[0] + dx*w*0.5, pm[1] + dz*w*0.5}, y),
							P([2]float64{pm[0] + dx*w*0.5 + nx*th*0.35, pm[1] + dz*w*0.5 + nz*th*0.35}, y), P([2]float64{pm[0] - dx*w*0.5 + nx*th*0.35, pm[1] - dz*w*0.5 + nz*th*0.35}, y))
					}
				}
				m.Face(dk, P(p0, y0), P(p3, y0), P(p3, y1), P(p0, y1))
				m.Face(dk, P(p1, y0), P(p2, y0), P(p2, y1), P(p1, y1))
				break
			}
			acc += l
			seg++
		}
	}
}

func (m *Mesh) Wheel(f Frame, c V3, r, w float64, n int, rim, hub RGB) {
	sfKit("wheel")
	ax := f.Y
	base := c.Sub(ax.Mul(w / 2))
	if hdLimbOld || !inSFUnit || r < 0.03 {
		m.LatheAxis(base, ax, w, [][2]float64{{0, r * 0.92}, {0.12, r}, {0.88, r}, {1, r * 0.92}}, n, rim, true)
		m.LatheAxis(base.Sub(ax.Mul(0.002)), ax, w+0.004, [][2]float64{{0, r * 0.45}, {1, r * 0.45}}, n, hub, true)
		return
	}

	n = max(n, 12)
	m.LatheAxis(base, ax, w, [][2]float64{{0, r * 0.7}, {0.05, r * 0.9}, {0.16, r}, {0.84, r}, {0.95, r * 0.9}, {1, r * 0.7}}, n, rim, true)
	m.LatheAxis(base.Sub(ax.Mul(0.002)), ax, w+0.004, [][2]float64{{0, r * 0.6}, {1, r * 0.6}}, n, hub.Scale(0.82), true)
	m.LatheAxis(base.Sub(ax.Mul(0.006)), ax, w+0.012, [][2]float64{{0, r * 0.2}, {0.03, r * 0.27}, {0.97, r * 0.27}, {1, r * 0.2}}, 8, hub.Scale(1.15), true)
	var u V3
	if math.Abs(ax.Z) < 0.9 {
		u = ax.Cross(V3{0, 0, 1}).Norm()
	} else {
		u = ax.Cross(V3{1, 0, 0}).Norm()
	}
	v := ax.Cross(u).Norm()
	at := func(ang, rad, y float64) V3 {
		sn, cs := math.Sincos(ang)
		return base.Add(ax.Mul(y)).Add(u.Mul(cs * rad)).Add(v.Mul(sn * rad))
	}
	old := m.SetMat(MatFlat)
	dk := rim.Scale(0.55)
	for i := 0; i < n; i++ {
		a0 := 2 * math.Pi * (float64(i) + 0.32) / float64(n)
		a1 := 2 * math.Pi * (float64(i) + 0.68) / float64(n)
		m.Face(dk, at(a0, r*1.004, w*0.2), at(a1, r*1.004, w*0.2), at(a1, r*1.004, w*0.8), at(a0, r*1.004, w*0.8))
	}
	bolt := hub.Scale(0.5)
	for i := 0; i < 5; i++ {
		a0 := 2 * math.Pi * float64(i) / 5
		for _, y := range []float64{-0.0035, w + 0.0035} {
			m.Face(bolt, at(a0-0.16, r*0.38, y), at(a0+0.16, r*0.38, y), at(a0+0.13, r*0.5, y), at(a0-0.13, r*0.5, y))
		}
	}
	m.SetMat(old)
}

func (m *Mesh) LoftF(f Frame, xs []float64, secs [][][2]float64, c RGB, capEnds bool) {
	sfKit("loft")
	for i := 1; i < len(xs); i++ {
		a, b := secs[i-1], secs[i]
		n := len(a)
		for j := 0; j < n; j++ {
			k := (j + 1) % n
			m.Face(c, f.P(xs[i-1], a[j][0], a[j][1]), f.P(xs[i-1], a[k][0], a[k][1]), f.P(xs[i], b[k][0], b[k][1]), f.P(xs[i], b[j][0], b[j][1]))
		}
	}
	if capEnds {
		for _, i := range []int{0, len(xs) - 1} {
			pts := make([]V3, len(secs[i]))
			for j, q := range secs[i] {
				pts[j] = f.P(xs[i], q[0], q[1])
			}
			m.Face(c, pts...)
		}
	}
}

func secOctC(w, h, ch float64) [][2]float64 {
	a, b := w/2, h/2
	ch = math.Min(ch, math.Min(a, b)*0.9)
	return [][2]float64{{-a + ch, -b}, {a - ch, -b}, {a, -b + ch}, {a, b - ch}, {a - ch, b}, {-a + ch, b}, {-a, b - ch}, {-a, -b + ch}}
}

func Spline(pts []V3, seg int) []V3 {
	if len(pts) < 3 || seg < 2 {
		return pts
	}
	var out []V3
	n := len(pts)
	at := func(i int) V3 { return pts[max(0, min(n-1, i))] }
	for i := 0; i < n-1; i++ {
		p0, p1, p2, p3 := at(i-1), at(i), at(i+1), at(i+2)
		for k := 0; k < seg; k++ {
			t := float64(k) / float64(seg)
			t2, t3 := t*t, t*t*t
			p := p0.Mul(-0.5*t3 + t2 - 0.5*t).Add(p1.Mul(1.5*t3 - 2.5*t2 + 1)).Add(p2.Mul(-1.5*t3 + 2*t2 + 0.5*t)).Add(p3.Mul(0.5*t3 - 0.5*t2))
			out = append(out, p)
		}
	}
	return append(out, pts[n-1])
}

func (m *Mesh) SweepF(path []V3, up V3, secs func(i int, t float64) [][2]float64, c RGB, capEnds bool) {
	sfKit("sweep")
	n := len(path)
	if n < 2 {
		return
	}
	frames := make([]Frame, n)
	tan := func(i int) V3 {
		a, b := path[max(0, i-1)], path[min(n-1, i+1)]
		return b.Sub(a).Norm()
	}
	t0 := tan(0)
	z := up.Sub(t0.Mul(up.Dot(t0)))
	if z.Len() < 1e-6 {
		z = V3{0, 0, 1}.Sub(t0.Mul(t0.Z))
		if z.Len() < 1e-6 {
			z = V3{0, 1, 0}
		}
	}
	z = z.Norm()
	for i := 0; i < n; i++ {
		t := tan(i)
		z = z.Sub(t.Mul(z.Dot(t)))
		if z.Len() < 1e-6 {
			z = frames[max(0, i-1)].Z
		}
		z = z.Norm()
		frames[i] = Frame{path[i], t, z.Cross(t).Norm(), z}
	}
	var prev [][2]float64
	for i := 0; i < n; i++ {
		sec := secs(i, float64(i)/float64(n-1))
		if i > 0 {
			a, b := frames[i-1], frames[i]
			k := len(sec)
			for j := 0; j < k; j++ {
				q := (j + 1) % k
				m.Face(c, a.P(0, prev[j][0], prev[j][1]), a.P(0, prev[q][0], prev[q][1]), b.P(0, sec[q][0], sec[q][1]), b.P(0, sec[j][0], sec[j][1]))
			}
		}
		if capEnds && (i == 0 || i == n-1) {
			pts := make([]V3, len(sec))
			for j, s := range sec {
				pts[j] = frames[i].P(0, s[0], s[1])
			}
			m.Face(c, pts...)
		}
		prev = sec
	}
}

func secCirc(rx, rz float64, n int) [][2]float64 {
	out := make([][2]float64, n)
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		out[i] = [2]float64{math.Cos(a) * rx, math.Sin(a) * rz}
	}
	return out
}

func (m *Mesh) TubePath(path []V3, r0, r1 float64, n int, c RGB) {
	m.SweepF(path, V3{0, 0, 1}, func(i int, t float64) [][2]float64 {
		r := r0 + (r1-r0)*t
		return secCirc(r, r, n)
	}, c, true)
}

func (m *Mesh) Torus(c, ax V3, R, r float64, n, k int, col RGB) {
	f := FrameAlong(c, c.Add(ax), V3{1, 0.3, 0.1})
	path := make([]V3, n+1)
	for i := 0; i <= n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		path[i] = f.O.Add(f.Y.Mul(math.Cos(a) * R)).Add(f.Z.Mul(math.Sin(a) * R))
	}
	m.SweepF(path, f.X, func(int, float64) [][2]float64 { return secCirc(r, r, k) }, col, false)
}

type HDRig struct {
	Pelvis, Chest, Neck, Head            V3
	HipL, HipR, KneeL, KneeR, AnkL, AnkR V3
	ShL, ShR, ElL, ElR, HandL, HandR     V3
	H                                    float64
}

func (m *Mesh) HDLimb(a, b, up V3, w0, h0, w1, h1, w2, h2, ch float64, col RGB) Frame {
	sfKit("limb")
	f := FrameAlong(a, b, up)
	l := b.Sub(a).Len()
	big := math.Max(math.Max(w0, h0), math.Max(math.Max(w1, h1), math.Max(w2, h2)))
	if hdLimbOld || !inSFUnit || big < 0.026 || l < 1e-6 {

		m.LoftF(f, []float64{0, l * 0.5, l}, [][][2]float64{secOctC(w0, h0, ch), secOctC(w1, h1, ch), secOctC(w2, h2, ch)}, col, true)
		return f
	}

	n, ts := 12, []float64{0, 0.07, 0.29, 0.5, 0.71, 0.93, 1}
	if big < 0.06 {
		n, ts = 10, []float64{0, 0.08, 0.5, 0.92, 1}
	}
	quad := func(t, v0, v1, v2 float64) float64 {
		return v0*(1-t)*(1-2*t) + v1*4*t*(1-t) + v2*t*(2*t-1)
	}
	lo := func(v0, v1, v2 float64) float64 { return math.Min(v0, math.Min(v1, v2)) * 0.9 }
	xs := make([]float64, len(ts))
	secs := make([][][2]float64, len(ts))
	for i, t := range ts {
		w := math.Max(quad(t, w0, w1, w2), lo(w0, w1, w2))
		h := math.Max(quad(t, h0, h1, h2), lo(h0, h1, h2))
		if i == 0 || i == len(ts)-1 {
			w, h = w*0.84, h*0.84
		}
		xs[i] = t * l
		secs[i] = secRound(w, h, ch, n)
	}
	m.LoftF(f, xs, secs, col, true)
	return f
}

var hdLimbOld = os.Getenv("DSFH_OLD") != ""

func secRound(w, h, ch float64, n int) [][2]float64 {
	a, b := w/2, h/2
	q := ch / math.Max(1e-9, math.Min(a, b))
	e := math.Max(2.3, math.Min(6, 1.45/math.Max(q, 0.05)))
	out := make([][2]float64, n)
	for i := 0; i < n; i++ {
		t := 2*math.Pi*(float64(i)+0.5)/float64(n) - math.Pi/2
		s, c := math.Sincos(t)
		out[i] = [2]float64{a * math.Copysign(math.Pow(math.Abs(c), 2/e), c), b * math.Copysign(math.Pow(math.Abs(s), 2/e), s)}
	}
	return out
}
