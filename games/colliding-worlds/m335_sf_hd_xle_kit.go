package main

import (
	"math"
	"os"
)

var xteOld = os.Getenv("XTE_OLD") != ""

func xteH(seed, i int) float64 {
	x := math.Sin(float64(seed)*91.3458+float64(i)*47.8533+0.618) * 43758.5453
	return x - math.Floor(x)
}

func xteS(seed, i int) float64 { return xteH(seed, i)*2 - 1 }

func xteDir(la, lo float64) V3 {
	return v3(math.Cos(la)*math.Cos(lo), math.Cos(la)*math.Sin(lo), math.Sin(la))
}

func xteBlob(m *Mesh, c V3, rx, ry, rz float64, nl, nu int, amp float64, seed int, col RGB, shade, vary float64) {
	nl = min(max(nl, 2), 4)
	nu = min(max(nu, 4), 7)
	amp = math.Max(amp, 0.12)
	rot := 2 * math.Pi * xteH(seed, 7)
	pts := make([][]V3, nl+1)
	for i := 0; i <= nl; i++ {
		row := make([]V3, nu)
		for j := 0; j < nu; j++ {
			la := -math.Pi/2 + math.Pi*float64(i)/float64(nl)
			if i > 0 && i < nl {
				la += 0.35 * math.Pi / float64(nl) * xteS(seed, 50+i*13+j)
			}
			lo := rot + 2*math.Pi*(float64(j)+0.5*float64(i%2)+0.3*xteS(seed, 90+i*11+j))/float64(nu)
			d := xteDir(la, lo)
			k := 1 + amp*0.8*xteS(seed, i*17+j*5+3)
			if i == 0 || i == nl {
				d = v3(0, 0, math.Copysign(1, la))
				k = 1 + amp*0.4*xteS(seed, i*17+1)
			}
			row[j] = v3(c.X+d.X*rx*k, c.Y+d.Y*ry*k, c.Z+d.Z*rz*k)
		}
		pts[i] = row
	}
	fc := func(i, j, t int) RGB {
		zt := (float64(i) + 0.5) / float64(nl)
		return col.Scale(1 - shade*0.5 + shade*zt + (vary+0.05)*xteS(seed, 100+i*nu*2+j*2+t))
	}
	for i := 0; i < nl; i++ {
		for j := 0; j < nu; j++ {
			k := (j + 1) % nu
			a, b, cc, d := pts[i][j], pts[i][k], pts[i+1][k], pts[i+1][j]
			switch {
			case i == 0:
				xteFacet(m, fc(i, j, 0), a, cc, d)
			case i == nl-1:
				xteFacet(m, fc(i, j, 0), a, b, cc)
			case (i+j+seed)%2 == 0:
				xteFacet(m, fc(i, j, 0), a, b, cc)
				xteFacet(m, fc(i, j, 1), a, cc, d)
			default:
				xteFacet(m, fc(i, j, 0), a, b, d)
				xteFacet(m, fc(i, j, 1), b, cc, d)
			}
		}
	}
}

func xteFacet(m *Mesh, col RGB, pts ...V3) {
	ctr := V3{}
	for _, p := range pts {
		ctr = ctr.Add(p)
	}
	ctr = ctr.Mul(1 / float64(len(pts)))
	q := make([]V3, len(pts))
	for i, p := range pts {
		d := ctr.Sub(p)
		l := d.Len()
		if l < 1e-9 {
			q[i] = p
			continue
		}
		s := math.Max(0.00015, 0.003*l)
		q[i] = p.Add(d.Mul(math.Min(s, l*0.2) / l))
	}
	m.cur.F = append(m.cur.F, Face{P: q, C: col, Alpha: 1, M: m.M})
}

func xteTube(m *Mesh, pts []V3, seg int, r0, r1 float64, n int, flute float64, col RGB) {
	n = min(n, 8)
	path := pts
	if len(pts) >= 3 && seg > 1 {
		path = Spline(pts, seg)
	}
	up := v3(1, 0, 0)
	if d := path[len(path)-1].Sub(path[0]); math.Abs(d.Z) < 0.7*d.Len() {
		up = v3(0, 0, 1)
	}
	m.SweepF(path, up, func(i int, t float64) [][2]float64 {
		r := r0 + (r1-r0)*t
		sec := make([][2]float64, n)
		for j := 0; j < n; j++ {
			a := 2 * math.Pi * float64(j) / float64(n)
			rr := r
			if flute > 0 && j%2 == 1 {
				rr *= 1 - flute
			}
			sec[j] = [2]float64{math.Cos(a) * rr, math.Sin(a) * rr}
		}
		return sec
	}, col, true)
}

func xtePrism(m *Mesh, base, dir V3, L, r, tip float64, n int, col RGB, glowTip bool) {
	f := FrameAlong(base, base.Add(dir), v3(0.31, 0.17, 0.93))
	body := L * (1 - tip)
	ring := func(x, rr float64) []V3 {
		out := make([]V3, n)
		for j := 0; j < n; j++ {
			a := 2*math.Pi*float64(j)/float64(n) + 0.3
			out[j] = f.P(x, math.Cos(a)*rr, math.Sin(a)*rr)
		}
		return out
	}
	r0, r1 := ring(0, r*0.92), ring(body, r)
	apex := f.P(L, 0, 0)
	for j := 0; j < n; j++ {
		k := (j + 1) % n
		c := col.Scale(0.82 + 0.3*float64(j%2) + 0.08*float64(j%3))
		m.Face(c, r0[j], r0[k], r1[k], r1[j])
		m.Face(c.Scale(1.12), r1[j], r1[k], apex)
		if glowTip && j%2 == 0 {
			m.cur.F[len(m.cur.F)-1].Glow = true
		}
	}
	m.Face(col.Scale(0.6), r0...)
}

func xteRock(m *Mesh, c V3, r, h float64, seed int, col RGB) {
	n := 7 + seed%3
	rings := [][3]float64{{0, 1.0, 0}, {0.35, 1.04, 0.06}, {0.72, 0.82, 0.12}, {1.0, 0.38, 0.18}}
	var pts [][]V3
	for ri, q := range rings {
		row := make([]V3, n)
		for j := 0; j < n; j++ {
			a := 2*math.Pi*float64(j)/float64(n) + q[2] + 0.4*xteS(seed, j)
			k := q[1] * (0.78 + 0.36*xteH(seed, ri*31+j*7+5))
			z := h * q[0]
			if ri > 0 {
				z += h * 0.1 * xteS(seed, ri*17+j*3)
			}
			row[j] = v3(c.X+math.Cos(a)*r*k, c.Y+math.Sin(a)*r*k*0.85, c.Z+math.Max(0, z))
		}
		pts = append(pts, row)
	}
	for ri := 0; ri+1 < len(pts); ri++ {
		for j := 0; j < n; j++ {
			k := (j + 1) % n
			t := float64(ri) / float64(len(pts)-1)
			cc := col.Scale(0.8 + 0.28*t + 0.1*xteS(seed, 200+ri*n+j))
			m.Face(cc, pts[ri][j], pts[ri][k], pts[ri+1][k], pts[ri+1][j])
		}
	}
	top := pts[len(pts)-1]
	m.Face(col.Scale(1.12), top...)
}
