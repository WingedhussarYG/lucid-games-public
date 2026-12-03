package main

import "math"

const (
	DtFacesInfantry = 8000
	DtFacesHero     = 12000
	DtFacesGiant    = 16000
	DtFacesBld      = 12000
	DtFacesHardUnit = 18000
	DtFacesHardBld  = 14000
)

const (
	DtOrganic = 0.34
	DtArmor   = 0.766
	DtFacet   = 0.985
)

const (
	DtLeft  = 0.0
	DtFront = math.Pi / 2
	DtRight = math.Pi
	DtBack  = math.Pi * 3 / 2
)

func (m *Mesh) dtBegin(layer int, crease float64) *Part {
	p := m.Begin(layer)
	p.Crease = crease
	return p
}

type DtK struct{ T, W, F, B, Sq, Dy, Dz float64 }

type DtSurf struct {
	fr  []Frame
	ts  []float64
	ks  []DtK
	Len float64
}

func dtHerm(t, t0, t1, v0, v1, m0, m1 float64) float64 {
	h := t1 - t0
	if h < 1e-9 {
		return v0
	}
	u := (t - t0) / h
	u2, u3 := u*u, u*u*u
	return (2*u3-3*u2+1)*v0 + (u3-2*u2+u)*h*m0 + (-2*u3+3*u2)*v1 + (u3-u2)*h*m1
}

func dtKeyAt(ks []DtK, t float64) DtK {
	n := len(ks)
	if n == 1 || t <= ks[0].T {
		k := ks[0]
		k.T = t
		return k
	}
	if t >= ks[n-1].T {
		k := ks[n-1]
		k.T = t
		return k
	}
	i := 0
	for i < n-2 && t > ks[i+1].T {
		i++
	}
	a, b := ks[i], ks[i+1]
	sl := func(get func(DtK) float64, j int) float64 {

		if j <= 0 || j >= n-1 {
			return 0
		}
		d0 := (get(ks[j]) - get(ks[j-1])) / math.Max(1e-9, ks[j].T-ks[j-1].T)
		d1 := (get(ks[j+1]) - get(ks[j])) / math.Max(1e-9, ks[j+1].T-ks[j].T)
		if d0*d1 <= 0 {
			return 0
		}
		return 2 * d0 * d1 / (d0 + d1)
	}
	ip := func(get func(DtK) float64) float64 {
		return dtHerm(t, a.T, b.T, get(a), get(b), sl(get, i), sl(get, i+1))
	}
	return DtK{T: t,
		W:  ip(func(k DtK) float64 { return k.W }),
		F:  ip(func(k DtK) float64 { return k.F }),
		B:  ip(func(k DtK) float64 { return k.B }),
		Sq: ip(func(k DtK) float64 { return k.Sq }),
		Dy: ip(func(k DtK) float64 { return k.Dy }),
		Dz: ip(func(k DtK) float64 { return k.Dz })}
}

func dtSecPt(k DtK, a float64) (y, z, ny, nz float64) {
	c, s := math.Cos(a), math.Sin(a)
	e := 1.0
	if k.Sq > 0 {
		e = 1 / (1 + 2.2*k.Sq)
	}
	pw := func(v float64) float64 {
		if e == 1 {
			return v
		}
		if v < 0 {
			return -math.Pow(-v, e)
		}
		return math.Pow(v, e)
	}
	hd := (k.F + k.B) / 2
	y = k.Dy + pw(c)*k.W
	z = k.Dz + (k.F-k.B)/2 + pw(s)*hd

	ny, nz = c*math.Max(hd, 1e-6), s*math.Max(k.W, 1e-6)
	l := math.Hypot(ny, nz)
	if l < 1e-12 {
		return y, z, c, s
	}
	return y, z, ny / l, nz / l
}

func dtFrames(path []V3, up V3) ([]Frame, []float64) {
	n := len(path)
	fr := make([]Frame, n)
	acc := make([]float64, n)
	tan := func(i int) V3 { return path[min(n-1, i+1)].Sub(path[max(0, i-1)]).Norm() }
	t0 := tan(0)
	z := up.Sub(t0.Mul(up.Dot(t0)))
	if z.Len() < 1e-6 {
		z = V3{0, 0, 1}.Sub(t0.Mul(t0.Z))
		if z.Len() < 1e-6 {
			z = V3{1, 0, 0}
		}
	}
	z = z.Norm()
	for i := 0; i < n; i++ {
		t := tan(i)
		z2 := z.Sub(t.Mul(z.Dot(t)))
		if z2.Len() > 1e-6 {
			z = z2.Norm()
		}
		fr[i] = Frame{path[i], t, z.Cross(t).Norm(), z}
		if i > 0 {
			acc[i] = acc[i-1] + path[i].Sub(path[i-1]).Len()
		}
	}
	return fr, acc
}

func dtResample(path []V3, ts []float64) []V3 {
	n := len(path)
	acc := make([]float64, n)
	for i := 1; i < n; i++ {
		acc[i] = acc[i-1] + path[i].Sub(path[i-1]).Len()
	}
	L := acc[n-1]
	out := make([]V3, len(ts))
	j := 0
	for i, t := range ts {
		d := clamp01(t) * L
		for j < n-2 && acc[j+1] < d {
			j++
		}
		seg := acc[j+1] - acc[j]
		u := 0.0
		if seg > 1e-12 {
			u = (d - acc[j]) / seg
		}
		out[i] = lerp3(path[j], path[j+1], u)
	}
	return out
}

func dtLoft(m *Mesh, path []V3, up V3, ks []DtK, n, rings int, col RGB) *DtSurf {
	if len(path) < 2 || len(ks) == 0 {
		return nil
	}
	if n < 3 {
		n = 12
	}
	if rings < 2 {
		rings = 2
	}
	if len(path) > 2 {
		path = Spline(path, 6)
	}
	ts := make([]float64, rings)
	for i := range ts {
		ts[i] = float64(i) / float64(rings-1)
	}
	pts := dtResample(path, ts)
	fr, acc := dtFrames(pts, up)
	s := &DtSurf{fr: fr, ts: ts, ks: ks, Len: acc[len(acc)-1]}
	ring := func(i int) []V3 {
		k := dtKeyAt(ks, ts[i])
		out := make([]V3, n)
		for j := 0; j < n; j++ {
			y, z, _, _ := dtSecPt(k, float64(j)/float64(n)*2*math.Pi)
			out[j] = fr[i].P(0, y, z)
		}
		return out
	}
	if m == nil {
		return s
	}
	prev := ring(0)
	m.Face(col, prev...)
	for i := 1; i < rings; i++ {
		cur := ring(i)
		for j := 0; j < n; j++ {
			q := (j + 1) % n
			m.Face(col, prev[j], prev[q], cur[q], cur[j])
		}
		prev = cur
	}
	m.Face(col, prev...)
	return s
}

func (s *DtSurf) at(t float64) (Frame, DtK) {
	t = clamp01(t)
	n := len(s.ts)
	x := t * float64(n-1)
	i := min(n-2, int(x))
	u := x - float64(i)
	a, b := s.fr[i], s.fr[i+1]
	f := Frame{lerp3(a.O, b.O, u), lerp3(a.X, b.X, u).Norm(), lerp3(a.Y, b.Y, u).Norm(), lerp3(a.Z, b.Z, u).Norm()}
	return f, dtKeyAt(s.ks, t)
}

func (s *DtSurf) P(t, a, off float64) V3 {
	f, k := s.at(t)
	y, z, ny, nz := dtSecPt(k, a)
	return f.P(0, y+ny*off, z+nz*off)
}

func (s *DtSurf) N(t, a float64) V3 {
	f, k := s.at(t)
	_, _, ny, nz := dtSecPt(k, a)
	return f.Y.Mul(ny).Add(f.Z.Mul(nz)).Norm()
}

func dtBlob(m *Mesh, f Frame, rx, ry, rz float64, n int, col RGB) {
	if n < 4 {
		n = 8
	}
	st := max(3, n/2)
	var prev []V3
	for i := 0; i <= st; i++ {
		la := -math.Pi/2 + math.Pi*float64(i)/float64(st)
		cz, r := math.Sin(la), math.Cos(la)
		if i == 0 || i == st {
			r = 0.18
			cz *= 0.985
		}
		cur := make([]V3, n)
		for j := 0; j < n; j++ {
			a := float64(j) / float64(n) * 2 * math.Pi
			cur[j] = f.P(math.Cos(a)*r*rx, math.Sin(a)*r*ry, cz*rz)
		}
		if i == 0 {
			m.Face(col, cur...)
		} else {
			for j := 0; j < n; j++ {
				q := (j + 1) % n
				m.Face(col, prev[j], prev[q], cur[q], cur[j])
			}
		}
		prev = cur
	}
	m.Face(col, prev...)
}

func dtBlobAt(m *Mesh, c V3, rx, ry, rz float64, n int, col RGB) {
	f := WorldFrame()
	f.O = c
	dtBlob(m, f, rx, ry, rz, n, col)
}

func dtShell(m *Mesh, s *DtSurf, t0, t1, a0, a1 float64, nt, na int, off, th, rim float64, col, rimCol RGB) {
	if s == nil {
		return
	}
	nt, na = max(1, nt), max(1, na)
	full := a1-a0 >= 2*math.Pi-1e-6

	us := make([]float64, 0, nt+3)
	vs := make([]float64, 0, na+3)
	ft, fa := 0.0, 0.0
	if rim > 0 {
		lt := s.P(t0, (a0+a1)/2, off).Sub(s.P(t1, (a0+a1)/2, off)).Len()
		la := 0.0
		for j := 0; j < 6; j++ {
			la += s.P((t0+t1)/2, a0+(a1-a0)*float64(j)/6, off).Sub(s.P((t0+t1)/2, a0+(a1-a0)*float64(j+1)/6, off)).Len()
		}
		bw := 0.09 * math.Min(lt, la)
		if full {
			bw = 0.09 * lt
		}
		if lt > 1e-9 {
			ft = math.Min(0.3, bw/lt)
		}
		if la > 1e-9 && !full {
			fa = math.Min(0.3, bw/la)
		}
	}
	grid := func(n int, f float64) []float64 {
		var o []float64
		o = append(o, 0)
		for i := 0; i <= n; i++ {
			if f > 0 {
				o = append(o, f+(1-2*f)*float64(i)/float64(n))
			} else if i > 0 {
				o = append(o, float64(i)/float64(n))
			}
		}
		if f > 0 {
			o = append(o, 1)
		}
		return o
	}
	us, vs = grid(nt, ft), grid(na, fa)
	NT, NA := len(us)-1, len(vs)-1
	tAt := func(i int) float64 { return t0 + (t1-t0)*us[i] }
	aAt := func(j int) float64 { return a0 + (a1-a0)*vs[j] }
	g := make([][]V3, NT+1)
	gr := make([][]V3, NT+1)
	for i := 0; i <= NT; i++ {
		g[i], gr[i] = make([]V3, NA+1), make([]V3, NA+1)
		for j := 0; j <= NA; j++ {
			g[i][j] = s.P(tAt(i), aAt(j), off+th)
			gr[i][j] = s.P(tAt(i), aAt(j), off+th*(1+rim))
		}
	}
	isRim := func(i, j int) bool {
		if i < 0 || j < 0 || i >= NT || j >= NA {
			return false
		}
		return (ft > 0 && (i == 0 || i == NT-1)) || (fa > 0 && (j == 0 || j == NA-1))
	}
	wall := rimCol.Scale(0.78)
	for i := 0; i < NT; i++ {
		for j := 0; j < NA; j++ {
			if !isRim(i, j) {
				m.Face(col, g[i][j], g[i][j+1], g[i+1][j+1], g[i+1][j])
				continue
			}
			m.Face(rimCol, gr[i][j], gr[i][j+1], gr[i+1][j+1], gr[i+1][j])

			if i+1 < NT && !isRim(i+1, j) {
				m.Face(wall, gr[i+1][j], gr[i+1][j+1], g[i+1][j+1], g[i+1][j])
			}
			if i > 0 && !isRim(i-1, j) {
				m.Face(wall, gr[i][j], gr[i][j+1], g[i][j+1], g[i][j])
			}
			if j+1 < NA && !isRim(i, j+1) {
				m.Face(wall, gr[i][j+1], gr[i+1][j+1], g[i+1][j+1], g[i][j+1])
			}
			if j > 0 && !isRim(i, j-1) {
				m.Face(wall, gr[i][j], gr[i+1][j], g[i+1][j], g[i][j])
			}
		}
	}

	ec := col.Scale(0.62)
	top := g
	if rim > 0 {
		ec = rimCol.Scale(0.7)
		top = gr
	}
	in := func(i, j int) V3 { return s.P(tAt(i), aAt(j), off-th*0.3) }
	for j := 0; j < NA; j++ {
		m.Face(ec, top[0][j], top[0][j+1], in(0, j+1), in(0, j))
		m.Face(ec, top[NT][j], top[NT][j+1], in(NT, j+1), in(NT, j))
	}
	if !full {
		for i := 0; i < NT; i++ {
			tp := g
			if fa > 0 {
				tp = gr
			}
			m.Face(ec, tp[i][0], tp[i+1][0], in(i+1, 0), in(i, 0))
			m.Face(ec, tp[i][NA], tp[i+1][NA], in(i+1, NA), in(i, NA))
		}
	}
}

func dtTaper(m *Mesh, a, b, bend V3, r0, r1 float64, n int, col RGB) {
	mid := lerp3(a, b, 0.5).Add(bend)
	dtLoft(m, []V3{a, mid, b}, V3{0, 0, 1}, []DtK{{T: 0, W: r0, F: r0, B: r0}, {T: 1, W: r1, F: r1, B: r1}}, n, 5, col)
}

func dtRodK(m *Mesh, path []V3, rs [][2]float64, n, rings int, col RGB) *DtSurf {
	ks := make([]DtK, len(rs))
	for i, r := range rs {
		ks[i] = DtK{T: r[0], W: r[1], F: r[1], B: r[1]}
	}
	return dtLoft(m, path, V3{0, 0, 1}, ks, n, rings, col)
}

func dtHash(i, j int) float64 {
	h := uint32(i)*374761393 + uint32(j)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	return float64((h^(h>>16))&0xffff) / 65535
}
