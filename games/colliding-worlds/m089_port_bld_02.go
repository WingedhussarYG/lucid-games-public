package main

import (
	"math"
)

func (b *flgBB) courses(x0, y0, x1, y1, z0, z1, in float64) {
	m, st := b.m, b.st
	h := z1 - z0
	if h < 0.1 {
		return
	}
	old := m.SetMat(MatFlat)
	ch, bl := 0.075, 0.17
	col := st.Wall.Scale(0.7)
	joints := true
	zs := z0
	switch st.K {
	case flgSDwarf:
		ch, bl, col = 0.12, 0.3, st.Wall.Scale(0.6)
	case flgSElf:
		ch, bl, col = 0.1, 0.26, st.Wall.Scale(0.84)
	case flgSHrs:
		ch, joints, col = 0.05, false, st.Wall.Scale(0.62)
		zs = z0 + h*0.18
	}
	n := max(2, int((z1-zs)/ch+0.5))
	for side := 0; side < 2; side++ {
		for i := 0; i < n; i++ {
			za := zs + (z1-zs)*float64(i)/float64(n)
			dz := (z1 - zs) / float64(n)
			da := in * (za - z0) / h
			f := b.faceFrame(x0+da, y0+da, x1-da, y1-da, side, 0.5, za)
			L := ternF(side == 0, x1-x0, y1-y0) - 2*da - 0.08
			if L < 0.08 {
				continue
			}
			if i > 0 {
				m.Groove(f.P(-L/2, 0.001, 0), f.P(L/2, 0.001, 0), f.Y, 0.007, col)
			}
			if !joints {
				continue
			}
			k := max(1, int(L/bl+0.5))
			for j := 0; j <= k; j++ {
				u := -L/2 + L*(float64(j)+0.5*float64(i%2))/float64(k)
				if u > L/2-0.02 || u < -L/2+0.02 {
					continue
				}
				m.Groove(f.P(u, 0.001, 0.005), f.P(u, 0.001, dz-0.005), f.Y, 0.005, col)
			}
			if st.K != flgSElf && k >= 2 {
				j := int(dtHash(i*3+side, int(x0*31+y0*17)) * float64(k-1))
				u0 := -L/2 + L*(float64(j)+0.5*float64(i%2))/float64(k)
				u1 := math.Min(L/2-0.02, u0+L/float64(k))
				if u0 > -L/2+0.02 && u1-u0 > 0.04 {
					c2 := st.Wall.Scale(0.9 + 0.2*dtHash(i, j+side*7))
					m.Face(c2, f.P(u0+0.004, 0.0008, 0.005), f.P(u1-0.004, 0.0008, 0.005), f.P(u1-0.004, 0.0008, dz-0.005), f.P(u0+0.004, 0.0008, dz-0.005))
				}
			}
		}
	}
	m.SetMat(old)
}

func roofVisible(f Frame, sd float64) bool {
	return f.Y.X*sd+f.Y.Y*sd > 0
}

func (b *flgBB) roofDetail(f Frame, cur [][2]float64, L, hw, h, ov, th float64) {
	m, st := b.m, b.st
	old := m.SetMat(st.RoofM)
	rowL := 0.065
	lift := 0.012
	if st.K == flgSHrs {
		rowL, lift = 0.085, 0.024
	}
	type pt struct{ y, z float64 }
	var pl []pt
	for _, q := range cur {
		pl = append(pl, pt{q[0] * (hw + ov), q[1]*h + th})
	}
	for _, sd := range []float64{-1, 1} {
		if !roofVisible(f, sd) {
			continue
		}
		row := 0
		for i := 0; i+1 < len(pl); i++ {
			a, c := pl[i], pl[i+1]
			sl := math.Hypot(c.y-a.y, c.z-a.z)
			ny, nz := (c.z-a.z)/sl, (a.y-c.y)/sl
			if nz < 0 {
				ny, nz = -ny, -nz
			}
			n := max(1, int(sl/rowL+0.5))
			for j := 0; j < n; j++ {
				t0, t1 := float64(j)/float64(n), float64(j+1)/float64(n)
				y0, z0 := a.y+(c.y-a.y)*t0, a.z+(c.z-a.z)*t0
				y1, z1 := a.y+(c.y-a.y)*t1, a.z+(c.z-a.z)*t1
				P := func(s, y, z, l float64) V3 {
					return f.P(s, sd*(y+ny*l), z+nz*l)
				}
				cc := st.Roof.Scale(0.93 + 0.12*float64(row%2))
				if st.K == flgSHrs {
					cc = st.Roof.Scale(0.88 + 0.2*dtHash(row, 5))
				}
				m.Face(cc, P(-ov, y0, z0, lift), P(L+ov, y0, z0, lift), P(L+ov, y1, z1, 0.002), P(-ov, y1, z1, 0.002))
				m.Face(st.Roof2.Scale(0.8), P(-ov, y0, z0, 0), P(L+ov, y0, z0, 0), P(L+ov, y0, z0, lift), P(-ov, y0, z0, lift))
				if st.K != flgSHrs {
					tw := 0.1
					k := max(1, int((L+2*ov)/tw+0.5))
					m.SetMat(MatFlat)
					for q := 0; q < k; q++ {
						s := -ov + (L+2*ov)*(float64(q)+0.5*float64(row%2)+0.25)/float64(k)
						if s > L+ov-0.02 {
							continue
						}
						m.Face(st.Roof2.Scale(0.78), P(s-0.003, y0, z0, lift+0.001), P(s+0.003, y0, z0, lift+0.001), P(s+0.003, y1, z1, 0.003), P(s-0.003, y1, z1, 0.003))
					}
					m.SetMat(st.RoofM)
				} else if row%2 == 0 {
					k := max(2, int((L+2*ov)/0.07))
					for q := 0; q < k; q++ {
						s := -ov + (L+2*ov)*(float64(q)+0.5)/float64(k)
						m.Face(st.Roof2.Scale(0.9), P(s-0.014, y0, z0, lift), P(s+0.014, y0, z0, lift), P(s, y0+(y0-y1)*0.35, z0+(z0-z1)*0.35, lift*0.6))
					}
				}
				row++
			}
		}
		if st.K == flgSElf && L > 0.3 {
			m.SetMat(MatMetal)
			k := max(2, int(L/0.28))
			for q := 0; q <= k; q++ {
				s := L * float64(q) / float64(k)
				for i := 0; i+1 < len(pl); i++ {
					m.Groove(f.P(s, sd*pl[i].y, pl[i].z+0.016), f.P(s, sd*pl[i+1].y, pl[i+1].z+0.016), v3(0, 0, 1), 0.014, st.Gold)
				}
			}
		}
	}
	e := L + ov + 0.004
	m.SetMat(MatCut)
	cop := st.Trim
	switch st.K {
	case flgSHrs:
		cop = st.Wood.Scale(0.8)
		m.SetMat(MatPlank)
	case flgSElf:
		cop = st.Gold
		m.SetMat(MatMetal)
	}
	for _, sd := range []float64{-1, 1} {
		for i := 0; i+1 < len(pl); i++ {
			a, c := pl[i], pl[i+1]
			m.Face(cop, f.P(e, sd*a.y, a.z+0.004), f.P(e, sd*c.y, c.z+0.004), f.P(e, sd*c.y, c.z-0.035), f.P(e, sd*a.y, a.z-0.035))
			m.Face(cop.Scale(1.1), f.P(e-0.03, sd*a.y, a.z+0.005), f.P(e-0.03, sd*c.y, c.z+0.005), f.P(e, sd*c.y, c.z+0.005), f.P(e, sd*a.y, a.z+0.005))
		}
	}
	if hw > 0.16 && h > 0.1 {
		gf := Frame{f.P(L, 0, h*0.22), f.Y, f.X, f.Z}
		if st.K == flgSHrs {
			m.SetMat(MatFlat)
			for q := -2; q <= 2; q++ {
				u := float64(q) * hw * 0.3
				top := h * 0.96 * (1 - math.Abs(u)/hw)
				m.Groove(gf.P(u, 0.002, -h*0.2), gf.P(u, 0.002, top-h*0.24), gf.Y, 0.006, st.Wood.Scale(0.6))
			}
			flgEmblem(m, gf.At(0, 0.004, h*0.2), flgESun, hw*0.34, st.Gold)
		} else {
			b.Opening(gf, hw*0.3, h*0.36, b.winKind(), false, b.A >= 1)
		}
	}
	big := L > 0.55 && hw > 0.17
	if b.A >= 1 && big && (st.K == flgSTln || st.K == flgSTrn) {
		sd := -1.0
		if roofVisible(f, 1) {
			sd = 1
		}
		cp := f.P(L*0.16, sd*hw*0.42, 0)
		cx := v3(cp.X, cp.Y, 0)
		zb, zt := f.O.Z+h*0.4, f.O.Z+h+th+0.1
		w := 0.045
		m.SetMat(st.WallM)
		m.ExtrudeZ(b.W.At(cx.X, cx.Y, 0), flgRect(-w, -w, w, w), zb, zt, 0.006, st.Wall.Scale(0.92), st.Wall2)
		m.SetMat(MatCut)
		m.ExtrudeZ(b.W.At(cx.X, cx.Y, 0), flgRect(-w-0.014, -w-0.014, w+0.014, w+0.014), zt, zt+0.025, 0.006, st.Trim, st.Trim.Scale(1.08))
		m.SetMat(MatFlat)
		m.Face(st.Dark, cx.Add(v3(-w*0.6, -w*0.6, zt+0.026)), cx.Add(v3(w*0.6, -w*0.6, zt+0.026)), cx.Add(v3(w*0.6, w*0.6, zt+0.026)), cx.Add(v3(-w*0.6, w*0.6, zt+0.026)))
		for _, q := range []float64{0.55, 0.75, 0.92} {
			za := zb + (zt-zb)*q
			m.Groove(cx.Add(v3(w+0.001, -w, za)), cx.Add(v3(w+0.001, w, za)), v3(1, 0, 0), 0.005, st.Wall.Scale(0.7))
			m.Groove(cx.Add(v3(-w, w+0.001, za)), cx.Add(v3(w, w+0.001, za)), v3(0, 1, 0), 0.005, st.Wall.Scale(0.7))
		}
	}
	if b.A >= 2 && big && len(cur) == 2 && st.K != flgSHrs && st.K != flgSDwarf {
		for _, sd := range []float64{-1, 1} {
			if !roofVisible(f, sd) {
				continue
			}
			k := max(1, int(L/0.5))
			for q := 0; q < k; q++ {
				s := L * (float64(q) + 0.5) / float64(k)
				if b.A >= 1 && q == 0 && k > 1 && s < L*0.3 {
					continue
				}
				b.dormer(f, s, sd, hw, h, th)
			}
		}
	}
	if b.A >= 3 && st.K != flgSHrs && st.K != flgSElf {
		m.SetMat(MatMetal)
		for _, s := range []float64{-ov * 0.5, L + ov*0.5} {
			p := f.P(s, 0, h+th+0.01)
			m.Lathe(p.X, p.Y, p.Z, 0.11, [][2]float64{{0, 0.016}, {0.2, 0.01}, {0.38, 0.024}, {0.55, 0.012}, {1, 0.002}}, 6, st.Gold, false)
		}
	}
	m.SetMat(old)
}

func (b *flgBB) dormer(f Frame, s, sd, hw, h, th float64) {
	m, st := b.m, b.st
	dw, dh := 0.1, 0.085
	yf := hw * 0.66
	zf := h*(1-0.66) + th
	yb := yf - (dh+dw*0.5)*hw/h
	if yb < 0.02 {
		yb = 0.02
	}
	P := func(u, y, z float64) V3 {
		return f.P(s+u, sd*y, z)
	}
	m.SetMat(st.WallM)
	m.Face(st.Wall2, P(-dw/2, yf, zf-0.02), P(dw/2, yf, zf-0.02), P(dw/2, yf, zf+dh), P(0, yf, zf+dh+dw*0.45), P(-dw/2, yf, zf+dh))
	for _, q := range []float64{-1, 1} {
		m.Face(st.Wall.Scale(0.88), P(q*dw/2, yf, zf-0.02), P(q*dw/2, yb, zf+dh), P(q*dw/2, yf, zf+dh))
	}
	m.SetMat(st.RoofM)
	for _, q := range []float64{-1, 1} {
		m.Face(st.Roof.Scale(1.06-0.1*(q+1)/2), P(q*(dw/2+0.022), yf+0.022, zf+dh-0.02), P(0, yf+0.022, zf+dh+dw*0.45+0.012), P(0, yb-0.03, zf+dh+dw*0.45+0.012), P(q*(dw/2+0.022), yb, zf+dh-0.02))
	}
	m.SetMat(MatFlat)
	e := 0.003
	m.Face(st.Win, P(-dw*0.3, yf+e, zf+dh*0.12), P(dw*0.3, yf+e, zf+dh*0.12), P(dw*0.3, yf+e, zf+dh*0.92), P(-dw*0.3, yf+e, zf+dh*0.92))
	m.Glow(st.Glow.Scale(0.9), P(-dw*0.22, yf+e*2, zf+dh*0.2), P(dw*0.22, yf+e*2, zf+dh*0.2), P(dw*0.22, yf+e*2, zf+dh*0.84), P(-dw*0.22, yf+e*2, zf+dh*0.84))
	m.Face(st.Trim, P(-0.006, yf+e*3, zf+dh*0.12), P(0.006, yf+e*3, zf+dh*0.12), P(0.006, yf+e*3, zf+dh*0.92), P(-0.006, yf+e*3, zf+dh*0.92))
}

func (b *flgBB) hipRows(ring func(q [2]float64) [][2]float64, cur [][2]float64, z, h float64) {
	m, st := b.m, b.st
	old := m.SetMat(st.RoofM)
	row := 0
	for i := 0; i+1 < len(cur); i++ {
		a, c := cur[i], cur[i+1]
		n := max(1, int(math.Hypot((a[0]-c[0])*0.4, (c[1]-a[1])*h)/0.07+0.5))
		if len(cur) == 2 {
			n = max(n, 4)
		}
		for j := 0; j < n; j++ {
			t0, t1 := float64(j)/float64(n), float64(j+1)/float64(n)
			q0 := [2]float64{a[0] + (c[0]-a[0])*t0, a[1] + (c[1]-a[1])*t0}
			q1 := [2]float64{a[0] + (c[0]-a[0])*t1, a[1] + (c[1]-a[1])*t1}
			r0, r1 := ring(q0), ring(q1)
			z0, z1 := z+q0[1]*h, z+q1[1]*h
			lift := 0.014
			for _, e := range [][2]int{{1, 2}, {2, 3}} {
				cc := st.Roof.Scale(0.93 + 0.12*float64(row%2))
				if e[0] == 1 {
					cc = cc.Scale(0.94)
				}
				p0, p1 := v3(r0[e[0]][0], r0[e[0]][1], z0), v3(r0[e[1]][0], r0[e[1]][1], z0)
				p2, p3 := v3(r1[e[1]][0], r1[e[1]][1], z1+0.002), v3(r1[e[0]][0], r1[e[0]][1], z1+0.002)
				up := v3(0, 0, lift)
				m.Face(cc, p0.Add(up), p1.Add(up), p2, p3)
				m.Face(st.Roof2.Scale(0.8), p0, p1, p1.Add(up), p0.Add(up))
			}
			row++
		}
	}
	m.SetMat(MatCut)
	for i := 0; i+1 < len(cur); i++ {
		r0, r1 := ring(cur[i]), ring(cur[i+1])
		for _, k := range []int{1, 2, 3} {
			m.Rod(v3(r0[k][0], r0[k][1], z+cur[i][1]*h+0.014), v3(r1[k][0], r1[k][1], z+cur[i+1][1]*h+0.014), 0.014, 0.014, 4, st.Roof2.Scale(0.85))
		}
	}
	m.SetMat(old)
}

func (b *flgBB) spireRows(cx, cy, z, h float64, prof [][2]float64, n, rows int) {
	m, st := b.m, b.st
	rad := func(t float64) float64 {
		for i := 1; i < len(prof); i++ {
			if t <= prof[i][0] {
				d := prof[i][0] - prof[i-1][0]
				if d < 1e-9 {
					return prof[i][1]
				}
				return prof[i-1][1] + (prof[i][1]-prof[i-1][1])*(t-prof[i-1][0])/d
			}
		}
		return prof[len(prof)-1][1]
	}
	for i := 0; i < rows; i++ {
		t0, t1 := float64(i)/float64(rows), float64(i+1)/float64(rows)
		r0, r1 := rad(t0), rad(t1)
		cc := st.Roof.Scale(0.93 + 0.12*float64(i%2))
		m.Lathe(cx, cy, z+h*t0, h*(t1-t0), [][2]float64{{0, r0 * 1.035}, {1, r1}}, n, cc, i == rows-1)
	}
}

func (b *flgBB) towerCourses(cx, cy, z0, z1, r0, r1 float64, n int) {
	m, st := b.m, b.st
	if z1-z0 < 0.12 {
		return
	}
	old := m.SetMat(MatFlat)
	ch := 0.08
	col := st.Wall.Scale(0.7)
	joints := true
	switch st.K {
	case flgSDwarf:
		ch, col = 0.13, st.Wall.Scale(0.6)
	case flgSElf:
		ch, col = 0.14, st.Wall.Scale(0.84)
	case flgSHrs:
		ch, joints, col = 0.05, false, st.Wall.Scale(0.62)
	}
	rows := max(2, int((z1-z0)/ch+0.5))
	vx := func(i int, z float64) V3 {
		a := math.Pi/float64(n) + float64(i)/float64(n)*2*math.Pi
		r := r0 + (r1-r0)*(z-z0)/(z1-z0)
		return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z)
	}
	for i := 0; i < n; i++ {
		am := math.Pi/float64(n) + (float64(i)+0.5)/float64(n)*2*math.Pi
		nr := v3(math.Cos(am), math.Sin(am), 0)
		if nr.X+nr.Y < -0.3 {
			continue
		}
		for k := 0; k < rows; k++ {
			za := z0 + (z1-z0)*float64(k)/float64(rows)
			zb := z0 + (z1-z0)*float64(k+1)/float64(rows)
			if k > 0 {
				m.Groove(vx(i, za), vx(i+1, za), nr, 0.007, col)
			}
			if joints && (k+i)%2 == 0 {
				m.Groove(lerp3(vx(i, za), vx(i+1, za), 0.5).Add(v3(0, 0, 0.004)), lerp3(vx(i, zb), vx(i+1, zb), 0.5).Add(v3(0, 0, -0.004)), nr, 0.005, col)
			}
		}
	}
	m.SetMat(old)
}

func (b *flgBB) yard(fence bool) {
	m, st, S := b.m, b.st, b.S
	if S < 1.9 {
		return
	}
	const cs = 0.125
	n := int(S/cs + 0.5)
	occ := make([]bool, n*n)
	for _, p := range m.Parts {
		for i := range p.F {
			fc := &p.F[i]
			x0, y0, x1, y1, zm := 1e9, 1e9, -1e9, -1e9, -1e9
			for _, q := range fc.P {
				x0, y0, x1, y1, zm = math.Min(x0, q.X), math.Min(y0, q.Y), math.Max(x1, q.X), math.Max(y1, q.Y), math.Max(zm, q.Z)
			}
			if zm < 0.085 || (x1-x0 > S*0.8 && y1-y0 > S*0.8) {
				continue
			}
			for iy := max(0, int((y0-0.04)/cs)); iy <= min(n-1, int((y1+0.04)/cs)); iy++ {
				for ix := max(0, int((x0-0.04)/cs)); ix <= min(n-1, int((x1+0.04)/cs)); ix++ {
					occ[iy*n+ix] = true
				}
			}
		}
	}
	free := func(x, y, r float64) bool {
		if x-r < 0.12 || y-r < 0.12 || x+r > S-0.12 || y+r > S-0.12 {
			return false
		}
		for iy := int((y - r) / cs); iy <= int((y+r)/cs); iy++ {
			for ix := int((x - r) / cs); ix <= int((x+r)/cs); ix++ {
				if iy < 0 || ix < 0 || iy >= n || ix >= n || occ[iy*n+ix] {
					return false
				}
			}
		}
		return true
	}
	mark := func(x, y, r float64) {
		for iy := max(0, int((y-r)/cs)); iy <= min(n-1, int((y+r)/cs)); iy++ {
			for ix := max(0, int((x-r)/cs)); ix <= min(n-1, int((x+r)/cs)); ix++ {
				occ[iy*n+ix] = true
			}
		}
	}
	z := 0.03
	P := dtBPalStone(b.c, st.Roof)
	P.Frame, P.Trim, P.Glow = st.Wood.Scale(0.8), st.Gold, st.Glow
	seed := int(S*7) + st.K*13 + int(b.c.K)*5
	want := int((2 + 2*b.A) * S * S / 9)
	put := 0
	for try := 0; try < 90 && put < want; try++ {
		x := 0.2 + (S-0.4)*dtHash(try, seed)
		y := 0.2 + (S-0.4)*dtHash(try, seed+31)
		if (math.Abs(x-S/2) < S*0.1 && y > S*0.5) || (math.Abs(y-S/2) < S*0.1 && x > S*0.5) {
			continue
		}
		r := 0.09
		if !free(x, y, r) {
			continue
		}
		kind := int(dtHash(try, seed+77) * 6)
		switch st.K {
		case flgSHrs:
			switch kind {
			case 0, 1:
				m.SetMat(MatThatch)
				m.LatheAxis(v3(x-0.07, y, z+0.055), v3(1, 0, 0), 0.14, [][2]float64{{0, 0.05}, {0.1, 0.056}, {0.9, 0.056}, {1, 0.05}}, 10, hexc(0xc8aa60), true)
				m.SetMat(MatFlat)
				for _, u := range []float64{0.04, 0.1} {
					m.LatheAxis(v3(x-0.07+u-0.004, y, z+0.055), v3(1, 0, 0), 0.008, [][2]float64{{0, 0.058}, {1, 0.058}}, 10, hexc(0x8a6a3a), false)
				}
			case 2:
				m.SetMat(MatBark)
				for q := 0; q < 6; q++ {
					row, col := q/3, q%3
					if row == 1 && col == 2 {
						continue
					}
					yy := y - 0.045 + 0.045*float64(col) + 0.022*float64(row)
					m.LatheAxis(v3(x-0.07, yy, z+0.022+0.04*float64(row)), v3(1, 0, 0), 0.14, [][2]float64{{0, 0.021}, {1, 0.021}}, 6, hexc(0x7a5a3a).Scale(0.9+0.2*dtHash(q, try)), true)
				}
			default:
				dtBBarrel(m, P, x, y, z, 0.045, 0.11, st.Wood)
			}
		case flgSElf:
			switch kind {
			case 0, 1:
				m.SetMat(MatMetal)
				m.Rod(v3(x, y, z), v3(x, y, z+0.26), 0.012, 0.008, 6, hexc(0xc8ccd0))
				m.Lathe(x, y, z, 0.03, [][2]float64{{0, 0.03}, {1, 0.012}}, 6, st.Wall2, true)
				m.Lathe(x, y, z+0.25, 0.08, [][2]float64{{0, 0.012}, {0.35, 0.034}, {0.8, 0.02}, {1, 0.002}}, 6, st.Gold, false)
				m.GlowDot(st.Glow, v3(x, y, z+0.285), 0.03)
			case 2, 3:
				m.SetMat(st.WallM)
				m.Lathe(x, y, z, 0.07, [][2]float64{{0, 0.03}, {0.3, 0.026}, {0.8, 0.05}, {1, 0.046}}, 8, st.Wall2, true)
				flgTuft(m, v3(x, y, z+0.12), 0.06, float64(try), hexc(0x5a7a48))
			default:
				if free(x, y, 0.16) {
					b.Tree(x, y, z, 0.4+0.1*dtHash(try, 3), true)
					r = 0.16
				} else {
					m.SetMat(st.WallM)
					m.BevelBox(b.W.At(x, y, z+0.05), 0.08, 0.03, 0.012, 0.004, st.Wall, st.Wall2)
					for _, d := range []float64{-0.06, 0.06} {
						m.BevelBox(b.W.At(x+d, y, z+0.02), 0.012, 0.026, 0.02, 0.003, st.Wall.Scale(0.9), st.Wall)
					}
				}
			}
		case flgSDwarf:
			switch kind {
			case 0:
				m.SetMat(MatCut)
				for q := 0; q < 3; q++ {
					m.BevelBox(b.W.At(x+0.05*float64(q-1), y+0.02*float64(q%2), z+0.03+0.0*float64(q)).Yaw(0.3*float64(q)), 0.04, 0.03, 0.03, 0.006, st.Wall.Scale(0.9+0.1*float64(q)), st.Wall2)
				}
				m.BevelBox(b.W.At(x, y+0.01, z+0.088).Yaw(0.5), 0.038, 0.03, 0.028, 0.006, st.Wall2, st.Wall2.Scale(1.06))
			case 1:
				dtBCrate(m, P, x, y, z, 0.1, 0.3*float64(try%3), st.Wood)
				m.SetMat(MatCrystal)
				for q := 0; q < 4; q++ {
					dtTaper(m, v3(x+0.025*float64(q%2*2-1), y+0.025*float64(q/2*2-1), z+0.09), v3(x+0.03*float64(q%2*2-1), y+0.03*float64(q/2*2-1), z+0.14), v3(0, 0, 0), 0.022, 0.004, 5, st.Gold)
				}
			case 2:
				b.Brazier(x, y, z, 0.07)
			default:
				dtBBarrel(m, P, x, y, z, 0.045, 0.11, st.Wood.Scale(0.85))
			}
		default:
			switch kind {
			case 0:
				dtBBarrel(m, P, x, y, z, 0.045, 0.11, st.Wood)
				if free(x+0.1, y+0.02, 0.05) {
					dtBBarrel(m, P, x+0.1, y+0.02, z, 0.04, 0.1, st.Wood.Scale(0.9))
				}
			case 1:
				dtBCrate(m, P, x, y, z, 0.1, 0.25*float64(try%4), st.Wood)
				dtBCrate(m, P, x+0.02, y+0.01, z+0.1, 0.07, 0.6, st.Wood.Scale(1.1))
			case 2:
				m.dtBegin(1, DtOrganic)
				m.SetMat(MatCloth)
				for q := 0; q < 3; q++ {
					dtBlobAt(m, v3(x+0.05*float64(q-1), y+0.02*float64(q%2), z+0.035), 0.04, 0.03, 0.035, 8, hexc(0xb8a47c).Scale(0.92+0.08*float64(q)))
				}
				dtBlobAt(m, v3(x, y+0.01, z+0.09), 0.04, 0.03, 0.03, 8, hexc(0xc4b088))
				m.dtBegin(1, DtArmor)
			case 3:
				m.SetMat(MatCut)
				m.Lathe(x, y, z, 0.07, [][2]float64{{0, 0.035}, {0.3, 0.03}, {0.8, 0.05}, {1, 0.046}}, 8, st.Wall2, true)
				flgTuft(m, v3(x, y, z+0.12), 0.06, float64(try), hexc(0x4e6e3a))
			case 4:
				if b.A >= 2 && free(x, y, 0.16) {
					dtBCart(m, P, x, y, z, 0.2, 0.5+float64(try))
					r = 0.16
				} else {
					dtBBarrel(m, P, x, y, z, 0.045, 0.11, st.Wood)
				}
			default:
				m.SetMat(MatPlank)
				m.BevelBox(b.W.At(x, y, z+0.05), 0.08, 0.028, 0.01, 0.003, st.Wood, st.Wood.Scale(1.1))
				for _, d := range []float64{-0.06, 0.06} {
					m.BevelBox(b.W.At(x+d, y, z+0.02), 0.01, 0.024, 0.02, 0.002, st.Wood.Scale(0.85), st.Wood)
				}
			}
		}
		mark(x, y, r+0.05)
		put++
	}
	if !fence || b.A < 2 {
		return
	}
	e := 0.26
	for side := 0; side < 2; side++ {
		seg := 0.25
		k := int((S - 2*e) / seg)
		for i := 0; i < k; i++ {
			t0, t1 := e+seg*float64(i), e+seg*float64(i+1)
			if (t0+t1)/2 > S*0.36 && (t0+t1)/2 < S*0.64 {
				continue
			}
			var a, c V3
			if side == 0 {
				a, c = v3(t0, S-e, z), v3(t1, S-e, z)
			} else {
				a, c = v3(S-e, t0, z), v3(S-e, t1, z)
			}
			mid := lerp3(a, c, 0.5)
			if !free(mid.X, mid.Y, 0.08) {
				continue
			}
			switch st.K {
			case flgSHrs:
				dtBFence(m, P, a, c, 0.12)
			case flgSElf:
				m.SetMat(st.WallM)
				for _, q := range []V3{a, c} {
					m.Lathe(q.X, q.Y, z, 0.13, [][2]float64{{0, 0.018}, {0.15, 0.012}, {0.85, 0.012}, {1, 0.02}}, 6, st.Wall2, true)
				}
				m.SetMat(MatMetal)
				m.Rod(a.Add(v3(0, 0, 0.11)), c.Add(v3(0, 0, 0.11)), 0.007, 0.007, 4, st.Gold)
				m.Rod(a.Add(v3(0, 0, 0.05)), c.Add(v3(0, 0, 0.05)), 0.005, 0.005, 4, st.Gold.Scale(0.85))
			default:
				m.SetMat(MatCut)
				d := c.Sub(a).Norm()
				fr := Frame{mid.Add(v3(0, 0, 0.045)), d, v3(-d.Y, d.X, 0), v3(0, 0, 1)}
				m.BevelBox(fr, seg/2, 0.022, 0.045, 0.006, st.Wall.Scale(0.9), st.Wall2)
				m.BevelBox(fr.At(0, 0, 0.05), seg/2+0.004, 0.03, 0.008, 0.003, st.Trim, st.Trim.Scale(1.08))
				m.SetMat(MatFlat)
				m.Groove(fr.P(0, 0.0225, -0.04), fr.P(0, 0.0225, 0.04), fr.Y, 0.005, st.Wall.Scale(0.65))
				m.Groove(fr.P(0, -0.0225, -0.04), fr.P(0, -0.0225, 0.04), fr.Y.Mul(-1), 0.005, st.Wall.Scale(0.65))
			}
			mark(mid.X, mid.Y, 0.1)
		}
	}
	m.SetMat(MatCut)
}

func (b *flgBB) crags(cx, cy, z, rx, ry, h float64, n int, rock RGB) {
	m := b.m
	m.dtBegin(1, DtFacet)
	m.SetMat(MatRock)
	seed := int(cx*13+cy*7) + n
	for i := 0; i < n; i++ {
		a := -0.5 + 2.6*(float64(i)+0.6*dtHash(i, seed))/float64(n)
		d := 0.82 + 0.2*dtHash(i, seed+1)
		x, y := cx+math.Cos(a)*rx*d, cy+math.Sin(a)*ry*d
		if x < 0.1 || y < 0.1 || x > b.S-0.1 || y > b.S-0.1 {
			continue
		}
		s := (0.1 + 0.12*dtHash(i, seed+2)) * math.Min(1, h/0.6)
		hh := s * (1.1 + 1.6*dtHash(i, seed+3))
		f := b.W.At(x, y, z).Yaw(a + dtHash(i, seed+4)).Pitch(math.Pi / 2)
		m.LoftF(f, []float64{0, hh * 0.45, hh * 0.85, hh}, [][][2]float64{flgIrr(s, s*0.8, 6, float64(i), 0.22), flgIrr(s*0.86, s*0.7, 6, float64(i)+1, 0.28), flgIrr(s*0.5, s*0.42, 6, float64(i)+2, 0.3), flgIrr(s*0.12, s*0.1, 6, float64(i)+3, 0.2)}, rock.Scale(0.88+0.22*dtHash(i, seed+5)), true)
	}
	m.SetMat(MatFlat)
	for k := 1; k <= 3; k++ {
		zz := z + h*0.16*float64(k)
		q := 1 - 0.22*float64(k)
		var prev V3
		for i := 0; i <= 8; i++ {
			a := -0.4 + 2.4*float64(i)/8
			p := v3(cx+math.Cos(a)*rx*q*1.02, cy+math.Sin(a)*ry*q*1.02, zz+0.02*math.Sin(float64(i)*1.7+float64(k)))
			if i > 0 {
				m.Groove(prev, p, v3(math.Cos(a), math.Sin(a), 0.5), 0.012, rock.Scale(0.6))
			}
			prev = p
		}
	}
	m.dtBegin(1, DtOrganic)
	m.SetMat(MatLeaf)
	for i := 0; i < n; i++ {
		a := -0.3 + 2.2*dtHash(i, seed+9)
		q := 0.45 + 0.4*dtHash(i, seed+10)
		p := v3(cx+math.Cos(a)*rx*q, cy+math.Sin(a)*ry*q, z+h*(1-q)*0.9)
		dtTuft(m, p, v3(math.Cos(a)*0.4, math.Sin(a)*0.4, 1).Norm(), v3(1, 0, 0), 0.05, hexc(0x5a6e3c).Scale(0.9+0.2*dtHash(i, 3)))
	}
	m.dtBegin(1, DtArmor)
	m.SetMat(MatCut)
}

func dltgWindmill(b *flgBB, z float64) {
	S, st, m := b.S, b.st, b.m
	cx, cy := S*0.46, S*0.44
	r := S * 0.2
	f := b.W.At(cx, cy, z)
	top := z + S*0.55
	if st.K == flgSHrs {
		m.SetMat(MatStone)
		m.ExtrudeZ(f, flgPoly(r*1.1, 8, math.Pi/8), 0, S*0.1, 0.012, hexc(0x8a867a), hexc(0x9a968a))
		b.towerCourses(cx, cy, z+0.02, z+S*0.1, r*1.1, r*1.1, 8)
		m.SetMat(MatPlank)
		b.loftPlan(b.shift(flgPoly(r, 8, math.Pi/8), cx, cy), b.shift(flgPoly(r*0.72, 8, math.Pi/8), cx, cy), z+S*0.1, top, st.Wall, st.Wall2)
		b.towerCourses(cx, cy, z+S*0.1, top-0.02, r, r*0.74, 8)
	} else {
		m.SetMat(st.WallM)
		b.loftPlan(b.shift(flgPoly(r*1.05, 8, math.Pi/8), cx, cy), b.shift(flgPoly(r*0.75, 8, math.Pi/8), cx, cy), z, top, st.Wall, st.Wall2)
		b.towerCourses(cx, cy, z+0.03, top-0.04, r*1.05, r*0.77, 8)
		b.Band(cx-r*0.78, cy-r*0.78, cx+r*0.78, cy+r*0.78, top-0.02, 0.03, 0.01, st.Trim)
	}
	m.SetMat(MatPlank)
	for i := 0; i < 8; i++ {
		a := math.Pi/8 + float64(i)/8*2*math.Pi
		if math.Cos(a)+math.Sin(a) < -0.5 {
			continue
		}
		z0 := z + ternF(st.K == flgSHrs, S*0.1, 0)
		r0 := ternF(st.K == flgSHrs, r, r*1.05)
		p0 := v3(cx+math.Cos(a)*r0, cy+math.Sin(a)*r0, z0)
		p1 := v3(cx+math.Cos(a)*r*0.74, cy+math.Sin(a)*r*0.74, top)
		m.Rod(p0, p1, 0.012, 0.01, 4, ternRGB(st.K == flgSHrs, st.Wood, st.Trim))
	}
	prof := [][2]float64{{0, r * 0.92}, {0.3, r * 0.8}, {0.7, r * 0.45}, {1, 0.01}}
	b.spireRows(cx, cy, top, S*0.2, prof, 12, 6)
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, top+S*0.19), v3(cx, cy, top+S*0.27), 0.01, 0.003, 5, st.Gold)
	b.Door(Frame{v3(cx, cy+r*0.98, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, S*0.1, S*0.17)
	b.Opening(Frame{v3(cx+r*0.86, cy, z+S*0.3), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)}, S*0.05, S*0.08, b.winKind(), false, b.A >= 2)
	b.Opening(Frame{v3(cx, cy+r*0.84, z+S*0.36), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, S*0.045, S*0.07, b.winKind(), false, b.A >= 1)
	a45 := math.Pi / 4
	n45 := v3(math.Cos(a45), math.Sin(a45), 0)
	b.Opening(Frame{v3(cx, cy, z+S*0.18).Add(n45.Mul(r * 0.94)), v3(-n45.Y, n45.X, 0), n45, v3(0, 0, 1)}, S*0.045, S*0.07, b.winKind(), false, b.A >= 3)
	m.SetMat(st.RoofM)
	dz := z + S*0.17 + 0.03
	m.Extrude(Frame{v3(cx, cy+r*0.98, dz), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-S * 0.08, 0}, {S * 0.08, 0}, {S * 0.08, 0.012}, {-S * 0.08, 0.012}}, 0, S*0.07, 0.004, st.Roof, st.Roof2)
	hub := v3(cx, cy+r*0.85, top+S*0.02)
	m.SetMat(MatPlank)
	m.Rod(v3(cx, cy, top+S*0.02), hub.Add(v3(0, 0.06, 0)), 0.025, 0.025, 8, st.Wood)
	m.SetMat(MatMetal)
	m.LatheAxis(hub.Add(v3(0, 0.03, 0)), v3(0, 1, 0), 0.04, [][2]float64{{0, 0.04}, {0.6, 0.035}, {1, 0.012}}, 8, hexc(0x3a3836), true)
	spin := 0.4
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + spin
		d := v3(math.Cos(a), 0, math.Sin(a))
		tip := hub.Add(d.Mul(S * 0.4))
		m.SetMat(MatPlank)
		m.Rod(hub, tip, 0.016, 0.01, 4, st.Wood)
		side := v3(-d.Z, 0, d.X)
		p0, p1 := hub.Add(d.Mul(S*0.08)), tip
		for h := 0; h < 2; h++ {
			q0, q1 := lerp3(p0, p1, float64(h)*0.5+0.02), lerp3(p0, p1, float64(h+1)*0.5-0.02)
			m.SetMat(MatCloth)
			m.Face(hexc(0xd8ccaa).Scale(0.94+0.08*float64(h)), q0.Add(v3(0, 0.01, 0)), q1.Add(v3(0, 0.01, 0)), q1.Add(side.Mul(S*0.08)).Add(v3(0, 0.01, 0)), q0.Add(side.Mul(S*0.08)).Add(v3(0, 0.01, 0)))
		}
		m.SetMat(MatPlank)
		for k := 1; k < 6; k++ {
			q := lerp3(p0, p1, float64(k)/6)
			m.Rod(q, q.Add(side.Mul(S*0.085)), 0.005, 0.005, 4, st.Wood)
		}
		m.Rod(p0.Add(side.Mul(S*0.08)), p1.Add(side.Mul(S*0.08)), 0.006, 0.006, 4, st.Wood)
		m.Rod(p0.Add(side.Mul(-S*0.02)), p1.Add(side.Mul(-S*0.02)), 0.004, 0.004, 3, st.Wood.Scale(0.9))
	}
	if b.A >= 1 {
		gz := z + S*0.24
		rg := r*0.92 + S*0.07
		m.SetMat(MatPlank)
		m.ExtrudeZ(f.At(0, 0, -z), flgPoly(rg, 8, math.Pi/8), gz, gz+0.018, 0.004, st.Wood.Scale(0.9), st.Wood.Scale(1.1))
		for i := 0; i < 8; i++ {
			a := math.Pi/8 + float64(i)/8*2*math.Pi
			if math.Cos(a)+math.Sin(a) < -0.6 {
				continue
			}
			o := v3(math.Cos(a), math.Sin(a), 0)
			ctr := v3(cx, cy, 0)
			m.Rod(ctr.Add(o.Mul(r*0.94)).Add(v3(0, 0, gz-S*0.07)), ctr.Add(o.Mul(rg*0.95)).Add(v3(0, 0, gz)), 0.006, 0.006, 4, st.Wood)
			a2 := a + math.Pi/8
			o2 := v3(math.Cos(a2), math.Sin(a2), 0)
			m.Rod(ctr.Add(o.Mul(rg)).Add(v3(0, 0, gz)), ctr.Add(o.Mul(rg)).Add(v3(0, 0, gz+S*0.07)), 0.005, 0.005, 4, st.Wood)
			m.Rod(ctr.Add(o2.Mul(rg*0.98)).Add(v3(0, 0, gz)), ctr.Add(o2.Mul(rg*0.98)).Add(v3(0, 0, gz+S*0.07)), 0.004, 0.004, 3, st.Wood)
			na := a + math.Pi/4
			m.Rod(ctr.Add(o.Mul(rg)).Add(v3(0, 0, gz+S*0.07)), ctr.Add(v3(math.Cos(na), math.Sin(na), 0).Mul(rg)).Add(v3(0, 0, gz+S*0.07)), 0.005, 0.005, 4, st.Wood)
		}
	}
	if b.A >= 2 {
		x0, y0, x1, y1 := S*0.66, S*0.14, S*0.92, S*0.42
		b.Block(x0, y0, x1, y1, z, z+S*0.17)
		b.Gable(x0, y0, x1, y1, z+S*0.17, S*0.12, 0.03, false)
		b.Door(b.faceFrame(x0, y0, x1, y1, 1, 0.5, z), S*0.08, S*0.12)
	}
	if b.A >= 3 {
		m.SetMat(MatPlank)
		m.Rod(v3(cx, cy-r*0.5, top+S*0.02), v3(cx, cy-r*1.6, z+0.02), 0.012, 0.01, 4, st.Wood)
		b.Banner(S*0.18, S*0.82, z, S*0.42)
	}
}

func dltgCorbels(b *flgBB, cx, cy, z, r float64, n int) {
	m, st := b.m, b.st
	m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		a := (float64(i) + 0.5) / float64(n) * 2 * math.Pi
		o := v3(math.Cos(a), math.Sin(a), 0)
		if o.X+o.Y < -0.4 {
			continue
		}
		p := v3(cx, cy, z).Add(o.Mul(r))
		f := Frame{p, v3(-o.Y, o.X, 0), o, v3(0, 0, 1)}
		m.Extrude(f, [][2]float64{{-0.016, -0.07}, {0.016, -0.07}, {0.016, 0}, {-0.016, 0}}, -0.01, 0.035, 0.004, st.Trim.Scale(0.95), st.Wall2)
	}
}

func dltgTorch(b *flgBB, f Frame) {
	m := b.m
	m.SetMat(MatMetal)
	m.Rod(f.P(0, 0.005, 0), f.P(0, 0.05, 0.03), 0.006, 0.005, 4, hexc(0x3a3836))
	m.Lathe(f.P(0, 0.05, 0.03).X, f.P(0, 0.05, 0.03).Y, f.P(0, 0.05, 0.03).Z, 0.03, [][2]float64{{0, 0.008}, {1, 0.018}}, 6, hexc(0x3a3836), false)
	m.GlowDot(hexc(0xffb050), f.P(0, 0.05, 0.075), 0.022)
}

func dltgWatchExtras(b *flgBB, zp, r, h float64) {
	S, m, st := b.S, b.m, b.st
	cx, cy := S/2, S/2
	top := zp + h
	dltgCorbels(b, cx, cy, top-0.05, r*1.08, 12)
	dltgTorch(b, Frame{v3(cx+r*0.7, cy+r*0.72, zp+S*0.2), v3(1, -1, 0).Norm(), v3(1, 1, 0).Norm(), v3(0, 0, 1)})
	if b.A >= 2 {
		b.Steps(cx, cy+r*1.05, S*0.14, zp-0.04, zp, 2, 1)
		if st.K != flgSTln && st.K != flgSDwarf {
			dltgTorch(b, Frame{v3(cx+r*0.98, cy, zp+S*0.42), v3(0, -1, 0), v3(1, 0, 0), v3(0, 0, 1)})
			return
		}
		for _, a := range []float64{0.15, 0.7, 1.25} {
			o := v3(math.Cos(a), math.Sin(a), 0)
			p := v3(cx, cy, top+0.03).Add(o.Mul(r * 1.16))
			m.SetMat(MatPaint)
			m.LatheAxis(p, o, 0.012, [][2]float64{{0, 0.04}, {0.6, 0.036}, {1, 0.012}}, 8, ternRGB(int(a*10)%2 == 0, st.Cloth, st.Wall2), true)
			m.SetMat(MatMetal)
			m.Stud(p.Add(o.Mul(0.012)), o, 0.01, 0.008, st.Gold)
		}
	}
	if b.A >= 3 {
		b.Brazier(cx+r*0.58, cy-r*0.58, top+0.01, 0.035)
	}
}

func dltgFitFootprint(m *Mesh, S float64) {
	lo, hi := meshBounds(m)
	c := S / 2
	ext := math.Max(math.Max(c-lo.X, hi.X-c), math.Max(c-lo.Y, hi.Y-c))
	lim := c - 0.01
	if ext <= lim+1e-9 {
		return
	}
	k := lim / ext
	m.Transform(func(p V3) V3 {
		return v3(c+(p.X-c)*k, c+(p.Y-c)*k, p.Z)
	})
}

func dltgMetal(c RGB) bool {
	return math.Max(c.R, math.Max(c.G, c.B))-math.Min(c.R, math.Min(c.G, c.B)) < 0.1
}

func dltgMat(c RGB) Mat {
	if dltgMetal(c) {
		return MatMetal
	}
	return MatCloth
}

func (r *flgRig) off(k, pad float64) float64 {
	return ((k-1)*0.09 + pad) * r.H
}

func (r *flgRig) ang(u, y float64) float64 {
	_, kk := r.D.Torso.at(u)
	return math.Acos(math.Max(-1, math.Min(1, y*r.H/math.Max(kk.W, 1e-6))))
}

func (r *flgRig) Shell(m *Mesh, us []float64, k, pad float64, col RGB, capEnds bool) {
	dtShell(m, r.D.Torso, us[0], us[len(us)-1], 0, 2*math.Pi, max(2, 2*(len(us)-1)), 16, r.off(k, pad), 0.004*r.H, 0, col, col)
}

func (r *flgRig) Front(u, y, off, k, pad float64) V3 {
	return r.D.Torso.P(u, r.ang(u, y), off*r.H+r.off(k, pad))
}

func (r *flgRig) Back(u, y, off, k, pad float64) V3 {
	return r.D.Torso.P(u, 2*math.Pi-r.ang(u, y), off*r.H+r.off(k, pad))
}

func flgBody(m *Mesh, c *SFCtx, o flgB) *flgRig {
	if o.H == 0 {
		o.H = 1
	}
	if o.Skin == (RGB{}) {
		o.Skin = flgSkin
	}
	if o.Sleeve == (RGB{}) {
		o.Sleeve = o.Top
	}
	if o.Boot == (RGB{}) {
		o.Boot = flgLeathD
	}
	r := flgMakeRig(c, o)
	t := r.H
	fig := DtFig{Skin: o.Skin, Shirt: o.Sleeve, Pants: o.Pants, Boots: o.Boot, Sleeve: 1, Bulk: 1, Head: o.Head}
	if o.Bare {
		fig.Boots = RGB{}
		fig.Belly = 0.35
	}
	if o.Glove != (RGB{}) && o.Glove != o.Skin {
		fig.Gloves = o.Glove
	}
	switch o.Head.Race {
	case DtElfR:
		fig.Bulk = 0.85
	case DtDwarfR:
		fig.Bulk, fig.Belly, fig.ArmScale, fig.LegScale, fig.NeckScale = 1.35, 0.4, 1.2, 1.25, 1.25
	}
	if o.Female {
		fig.Bulk *= 0.84
		fig.ArmScale, fig.LegScale = 0.9, 0.92
	}
	if o.Lo {
		fig.N = 7
		fig.NoHands = true
	}
	fig.HeadScale = 1 + (r.HeadK-1)*0.8
	switch o.Pose {
	case flgPSword, flgPThrow:
		fig.Hands = [2]int{0, 2}
	case flgPStaff:
		fig.Hands = [2]int{0, 1}
	case flgPCarry:
		fig.Hands = [2]int{1, 1}
	}
	b := dtHuman(m, r.HDRig, fig)
	r.D = b
	hr := b.HeadR
	wide := math.Pow(dtRace(o.Head).wide, 0.8)
	r.HC = b.HeadF.O.Add(v3(0.004*t, 0, 0.02*hr))
	r.HeadK = 1.03 * wide * hr / (0.064 * t)
	r.FX = 1.24 * hr / (0.068 * t * r.HeadK)
	if o.Top != o.Sleeve {
		m.dtBegin(2, DtOrganic)
		m.SetMat(MatCloth)
		dtShell(m, b.Torso, 0.26, 0.93, 0, 2*math.Pi, 6, 16, 0.003*t, 0.004*t, 0, o.Top, o.Top)
	}
	if o.Female {
		m.dtBegin(2, DtOrganic)
		m.SetMat(MatCloth)
		for _, d := range []float64{-1, 1} {
			a := DtFront + d*0.48
			p := b.Torso.P(0.66, a, -0.014*t)
			dtBlob(m, FrameAlong(p, p.Add(b.Torso.N(0.66, a)), v3(0, 0, 1)), 0.02*t, 0.034*t, 0.032*t, 8, o.Top)
		}
	}
	if o.Lo {
		m.dtBegin(3, DtOrganic)
		m.SetMat(MatSkin)
		for i := 0; i < 2; i++ {
			dtBlob(m, b.HandF[i].At(0.03*t, 0, 0), 0.034*t, 0.026*t, 0.022*t, 6, o.Skin)
		}
	}
	r.HandR, r.HandL = b.Grip[0], b.Grip[1]
	m.dtBegin(2, DtArmor)
	m.SetMat(MatMetal)
	return r
}

func flgBelt(m *Mesh, r *flgRig, k float64, col, buckle RGB) {
	t := r.H
	m.dtBegin(2, DtArmor)
	m.SetMat(MatCloth)
	dtBand(m, r.D.Torso, 0.288, 0.075, r.off(k, 0.008), 0.006*t, 16, col)
	p := r.Front(0.288, 0, 0.016, k, 0.008)
	m.SetMat(MatMetal)
	m.BevelBox(Frame{p, r.TF.X, r.TF.Y, r.TF.Z}, 0.019*t, 0.022*t, 0.005*t, 0.003*t, buckle, buckle.Scale(1.1))
}

func dltgFoldTube(m *Mesh, path []V3, up V3, ks []DtK, folds int, amp, a0, a1 float64, n, rings int, col, hem RGB) {
	s := dtLoft(nil, path, up, ks, n, rings, col)
	if s == nil {
		return
	}
	var prev []V3
	for i := 0; i < rings; i++ {
		t := float64(i) / float64(rings-1)
		f, k := s.at(t)
		cur := make([]V3, n+1)
		for j := 0; j <= n; j++ {
			a := a0 + (a1-a0)*float64(j)/float64(n)
			y, z, _, _ := dtSecPt(k, a)
			ith := 1 + amp*t*math.Cos(a*float64(folds))
			cy, cz := k.Dy, k.Dz+(k.F-k.B)/2
			cur[j] = f.P(0, cy+(y-cy)*ith, cz+(z-cz)*ith)
		}
		if i > 0 {
			cc := col
			if i == rings-1 && dtHas(hem) {
				cc = hem
			}
			for j := 0; j < n; j++ {
				m.Face(cc, prev[j], prev[j+1], cur[j+1], cur[j])
			}
		}
		prev = cur
	}
}

func flgSkirt(m *Mesh, r *flgRig, L, k, flare float64, split bool, mat Mat, col, hem RGB) {
	t := r.H
	s := r.D.Torso
	m.dtBegin(2, DtOrganic)
	old := m.SetMat(mat)
	f, kw := s.at(0.3)
	_, kh := s.at(0.14)
	top := f.O
	L = (L + 0.03) * t
	bot := top.Add(v3(0, 0, -L))
	stride := math.Abs(r.AnkL.X-r.AnkR.X) * 0.4
	fl := 1.16 + flare*1.1
	pad := r.off(k, 0.012)
	th := math.Min(0.5, 0.085*t/L)
	ks := []DtK{{T: 0, W: kw.W + pad, F: kw.F + pad, B: kw.B + pad}, {T: th, W: kh.W*1.05 + pad, F: kh.F*1.1 + pad + stride*th, B: kh.B*1.06 + pad + stride*th}, {T: 1, W: kh.W*fl + pad, F: kh.F*fl + pad + stride, B: kh.B*fl + pad + stride}}
	a0, a1 := 0.0, 2*math.Pi
	folds := 8
	if split {
		a0, a1 = DtFront+0.34, DtFront+2*math.Pi-0.34
		folds = 7
	}
	rings := 7
	if L > 0.34*t {
		rings = 9
	}
	dltgFoldTube(m, []V3{top, bot}, v3(1, 0, 0), ks, folds, 0.05+flare*0.12, a0, a1, 32, rings, col, hem)
	m.SetMat(old)
}

func flgTabard(m *Mesh, r *flgRig, u0, u1, w, k float64, col RGB) Frame {
	t := r.H
	m.dtBegin(2, DtOrganic)
	m.SetMat(MatCloth)
	us := []float64{u1, 0.84, 0.72, 0.6, 0.48, 0.38, 0.3, 0.18, u0}
	for _, side := range []float64{1, -1} {
		pt := func(u, y float64) V3 {
			uu := math.Max(u, 0.3)
			var p V3
			if side > 0 {
				p = r.Front(uu, y, 0.016, k, 0.004)
			} else {
				p = r.Back(uu, y, 0.016, k, 0.004)
			}
			if u < 0.3 {
				d := (0.3 - u) * r.TL
				p = p.Add(v3(side*(d*0.34+0.012*t), 0, -d))
			}
			return p
		}
		for i := 0; i+1 < len(us); i++ {
			w0, w1 := w, w
			if us[i] > 0.88 {
				w0 = w * 0.7
			}
			cc := col.Scale(1 - 0.03*float64(i%2))
			m.Face(cc, pt(us[i], w0), pt(us[i], -w0), pt(us[i+1], -w1), pt(us[i+1], w1))
		}
		e0, e1 := us[len(us)-1], us[len(us)-1]+0.035
		m.Face(col.Scale(0.62), pt(e1, w).Add(v3(side*0.002*t, 0, 0)), pt(e1, -w).Add(v3(side*0.002*t, 0, 0)), pt(e0, -w).Add(v3(side*0.002*t, 0, 0)), pt(e0, w).Add(v3(side*0.002*t, 0, 0)))
	}
	return Frame{r.Front(0.66, 0, 0.02, k, 0.004), r.TF.Y.Mul(-1), r.TF.Z, r.TF.X}
}

func flgCuirass(m *Mesh, r *flgRig, k float64, lames int, col, seam RGB) Frame {
	t := r.H
	s := r.D.Torso
	metal := dltgMetal(col)
	rim := col.Scale(1.2)
	if !metal {
		rim = col.Scale(0.66)
	}
	m.dtBegin(2, DtArmor)
	old := m.SetMat(dltgMat(col))
	dtShell(m, s, 0.43, 0.89, DtFront-1.34, DtFront+1.34, 7, 10, 0.007*t, 0.007*t, 0.55, col, rim)
	dtShell(m, s, 0.43, 0.89, DtBack-1.34, DtBack+1.34, 7, 10, 0.007*t, 0.007*t, 0.55, col.Scale(0.94), rim)
	a, c := s.P(0.46, DtFront, 0.0155*t), s.P(0.85, DtFront, 0.0155*t)
	m.Groove(a, c, s.N(0.64, DtFront), 0.006*t, col.Scale(0.55))
	if metal {
		dtBand(m, s, 0.955, 0.07, 0.005*t, 0.008*t, 12, col.Scale(0.9))
		for _, d := range []float64{-1, 1} {
			dtStuds(m, s, 0.62, DtFront+d*1.42, DtFront+d*1.44, 1, 0.012*t, 0.008*t, rim)
			dtStuds(m, s, 0.5, DtFront+d*1.42, DtFront+d*1.44, 1, 0.012*t, 0.008*t, rim)
		}
	} else {
		dtStuds(m, s, 0.84, DtFront-1.0, DtFront+1.0, 6, 0.015*t, 0.007*t, hexc(0x9a8a6a))
	}
	for i := 0; i < lames; i++ {
		t1 := 0.42 - float64(i)*0.07
		dtShell(m, s, t1-0.085, t1, 0, 2*math.Pi, 1, 16, (0.012-0.002*float64(i))*t, 0.005*t, 0, col.Scale(0.93-0.05*float64(i)), rim)
		dtBand(m, s, t1-0.085, 0.012, (0.013-0.002*float64(i))*t, 0.006*t, 16, ternRGB(metal, rim.Scale(0.9), seam))
	}
	m.SetMat(old)
	return Frame{r.Front(0.72, 0, 0.022, 1, 0), r.TF.Y.Mul(-1), r.TF.Z, r.TF.X}
}

func flgMailShirt(m *Mesh, r *flgRig, k float64, col RGB) {
	t := r.H
	m.dtBegin(2, DtArmor)
	m.SetMat(MatGrate)
	dtShell(m, r.D.Torso, 0.27, 0.955, 0, 2*math.Pi, 7, 16, 0.004*t, 0.004*t, 0, col, col)
	for i := 0; i < 2; i++ {
		dtShell(m, r.D.ArmU[i], 0.04, 0.72, 0, 2*math.Pi, 3, 10, 0.004*t, 0.004*t, 0, col, col)
		dtBand(m, r.D.ArmU[i], 0.72, 0.05, 0.005*t, 0.005*t, 10, col.Scale(0.72))
	}
	dtBand(m, r.D.Torso, 0.955, 0.03, 0.005*t, 0.006*t, 12, col.Scale(0.72))
}

func flgPauldrons(m *Mesh, r *flgRig, n, style int, sz float64, col, trim RGB) {
	t := r.H
	rim := trim
	if !dtHas(rim) {
		rim = col.Scale(1.18)
	}
	pc := DtPlateCol{col, rim}
	size := 0.9 * sz
	if r.B > 1.2 {
		size = 0.5 * sz
	}
	for i := 0; i < 2; i++ {
		dtPauldron(m, r.D, i, size, min(3, n-1), pc)
		d := ternF(i == 0, -1, 1)
		sh := r.ShR
		if i == 1 {
			sh = r.ShL
		}
		m.dtBegin(3, DtArmor)
		m.SetMat(MatMetal)
		switch style {
		case 1:
			a := sh.Add(v3(0, d*0.035*t*sz, 0.04*t*sz))
			tip := a.Add(v3(-0.012*t, d*0.05*t*sz, 0.075*t*sz))
			m.Face(rim, a.Add(v3(0.035*t, 0, 0)), tip, a.Add(v3(-0.035*t, 0, 0)))
			m.Face(rim.Scale(0.8), a.Add(v3(0.035*t, 0, 0)), a.Add(v3(0, -d*0.012*t, -0.01*t)), tip)
			m.Face(rim.Scale(0.7), a.Add(v3(-0.035*t, 0, 0)), tip, a.Add(v3(0, -d*0.012*t, -0.01*t)))
		case 2:
			for _, x := range []float64{-0.03, 0.03} {
				m.Stud(sh.Add(v3(x*t, d*0.03*t*sz, 0.062*t*sz)), v3(0, d*0.5, 1).Norm(), 0.011*t, 0.008*t, rim)
			}
		default:
			m.Stud(sh.Add(v3(0.028*t, d*0.02*t*sz, 0.056*t*sz)), v3(0.5, d*0.3, 1).Norm(), 0.009*t, 0.006*t, rim)
		}
	}
}

func flgVambraces(m *Mesh, r *flgRig, col RGB, both bool) {
	t := r.H
	n := 1
	if both {
		n = 2
	}
	for i := 0; i < n; i++ {
		if dltgMetal(col) {
			dtVambrace(m, r.D, i, DtPlateCol{col, col.Scale(1.18)})
			continue
		}
		m.dtBegin(3, DtArmor)
		m.SetMat(MatCloth)
		dtShell(m, r.D.ArmL[i], 0.14, 0.9, 0, 2*math.Pi, 4, 10, 0.004*t, 0.005*t, 0.45, col, col.Scale(0.66))
		for _, u := range []float64{0.34, 0.52, 0.7} {
			dtBand(m, r.D.ArmL[i], u, 0.03, 0.009*t, 0.003*t, 10, col.Scale(0.6))
		}
	}
}

func flgGreaves(m *Mesh, r *flgRig, col RGB) {
	t := r.H
	for i := 0; i < 2; i++ {
		if dltgMetal(col) {
			dtGreave(m, r.D, i, DtPlateCol{col, col.Scale(1.18)})
			continue
		}
		m.dtBegin(1, DtArmor)
		m.SetMat(MatCloth)
		dtShell(m, r.D.Shin[i], 0.06, 0.6, DtFront-1.9, DtFront+1.9, 4, 9, 0.009*t, 0.005*t, 0.45, col, col.Scale(0.66))
		for _, u := range []float64{0.2, 0.42} {
			dtBand(m, r.D.Shin[i], u, 0.03, 0.014*t, 0.003*t, 12, col.Scale(0.6))
		}
	}
}

func flgTassets(m *Mesh, r *flgRig, L float64, col, seam RGB) {
	t := r.H
	rim := col.Scale(1.16)
	m.dtBegin(1, DtArmor)
	m.SetMat(MatMetal)
	for i := 0; i < 2; i++ {
		d := ternF(i == 0, -1, 1)
		if s := r.D.Thigh[i]; s != nil {
			dtPlateOn(m, s, 0.02, 0.36, v3(0.75, d*0.66, 0), 1.5, 2, 7, 0.03*t, 0.006*t, 0.5, col, rim)
			dtPlateOn(m, s, 0.3, 0.3+L*2.2, v3(0.75, d*0.66, 0), 1.35, 2, 7, 0.022*t, 0.006*t, 0.5, col.Scale(0.93), rim)
		}
	}
	_ = seam
}

func flgCape(m *Mesh, r *flgRig, zEnd, wide float64, col RGB, mat Mat) {
	t, b := r.H, r.B
	a := r.ShL.Add(v3(-0.082*t, -0.015*t, 0.04*t))
	c := r.ShR.Add(v3(-0.082*t, 0.015*t, 0.04*t))
	L := a.Z - zEnd*t
	stp := math.Abs(a.Y - c.Y)
	flare := math.Max(0.15, wide*b*t/math.Max(stp, 1e-6)-1)
	dtCape(m, a, c, v3(-1, 0, 0), L, flare, 5, 0.02*t, (0.03+math.Abs(r.WalkStp)*0.05)*t, col)
	m.dtBegin(2, DtOrganic)
	m.SetMat(mat)
	n0 := r.Neck.Add(v3(-0.008*t, 0, -0.05*t))
	dtLoft(m, []V3{n0, n0.Add(v3(0, 0, 0.055*t))}, v3(1, 0, 0), []DtK{{T: 0, W: 0.118 * b * t, F: 0.07 * t, B: 0.1 * t, Sq: 0.2}, {T: 0.6, W: 0.085 * b * t, F: 0.06 * t, B: 0.08 * t}, {T: 1, W: 0.05 * t, F: 0.045 * t, B: 0.055 * t}}, 14, 4, col.Scale(1.06))
	m.SetMat(MatMetal)
	p := r.Front(0.93, 0, 0.03, 1, 0)
	m.Stud(p, v3(1, 0, 0.3).Norm(), 0.012*t, 0.008*t, flgGold.Scale(0.9))
}

func dltgFurCollar(m *Mesh, r *flgRig, col RGB) {
	t := r.H
	m.dtBegin(3, DtOrganic)
	m.SetMat(MatFur)
	c := r.Neck.Add(v3(-0.01*t, 0, -0.02*t))
	dtLoft(m, []V3{c.Add(v3(0, 0, -0.03*t)), c.Add(v3(0, 0, 0.03*t))}, v3(1, 0, 0), []DtK{{T: 0, W: 0.125 * r.B * t, F: 0.075 * t, B: 0.105 * t}, {T: 0.5, W: 0.115 * r.B * t, F: 0.075 * t, B: 0.1 * t}, {T: 1, W: 0.06 * t, F: 0.05 * t, B: 0.06 * t}}, 14, 4, col.Scale(0.9))
	dtFurRing(m, c.Add(v3(0, 0, 0.012*t)), v3(0, 0, 1), 0.125*r.B*t, 18, 0.05*t, col)
	dtFurRing(m, c.Add(v3(0, 0, 0.03*t)), v3(0, 0, 1), 0.095*r.B*t, 14, 0.045*t, col.Scale(1.08))
}

func flgHood(m *Mesh, r *flgRig, col RGB, up bool) {
	t := r.H
	hr := r.D.HeadR
	f := r.D.HeadF
	m.dtBegin(4, DtOrganic)
	m.SetMat(MatCloth)
	if !up {
		p := r.Neck.Add(v3(-0.085*t, 0, -0.03*t))
		dtLoft(m, []V3{p.Add(v3(0.03*t, 0, 0.04*t)), p, p.Add(v3(-0.03*t, 0, -0.1*t))}, v3(-1, 0, 0.3), []DtK{{T: 0, W: 0.07 * t, F: 0.03 * t, B: 0.03 * t}, {T: 0.4, W: 0.085 * t, F: 0.045 * t, B: 0.04 * t}, {T: 1, W: 0.02 * t, F: 0.012 * t, B: 0.012 * t}}, 12, 6, col)
		return
	}
	hs := dtHeadSurf(f, hr, r.D.fig.Head)
	dtShell(m, hs, 0.3, 0.995, DtFront+0.62, DtFront+2*math.Pi-0.62, 7, 14, 0.14*hr, 0.05*hr, 0, col, col)
	dtShell(m, hs, 0.72, 0.995, DtFront-0.62, DtFront+0.62, 3, 5, 0.14*hr, 0.05*hr, 0, col, col)
	m.Tube(hs.P(0.72, DtFront-0.62, 0.2*hr), hs.P(0.72, DtFront+0.62, 0.2*hr), 0.06*hr, 5, col.Scale(0.8))
	for _, d := range []float64{-1, 1} {
		m.Tube(hs.P(0.72, DtFront+d*0.62, 0.2*hr), hs.P(0.3, DtFront+d*0.66, 0.2*hr), 0.06*hr, 5, col.Scale(0.8))
	}
	top := f.P(-0.5*hr, 0, 1.2*hr)
	dtTaper(m, top, f.P(-1.7*hr, 0, 0.9*hr), v3(0, 0, 0.12*hr), 0.5*hr, 0.04*hr, 8, col.Scale(0.95))
	n0 := r.Neck.Add(v3(-0.01*t, 0, -0.045*t))
	dtLoft(m, []V3{n0, n0.Add(v3(0, 0, 0.07*t))}, v3(1, 0, 0), []DtK{{T: 0, W: 0.125 * r.B * t, F: 0.075 * t, B: 0.1 * t, Sq: 0.2}, {T: 0.6, W: 0.09 * r.B * t, F: 0.062 * t, B: 0.085 * t}, {T: 1, W: 0.075 * t, F: 0.05 * t, B: 0.08 * t}}, 14, 4, col.Scale(1.04))
}

func dltgHelmHair(m *Mesh, r *flgRig, style int, col RGB) {
	if style < 2 {
		return
	}
	f, hr := r.D.HeadF, r.D.HeadR
	m.dtBegin(4, DtOrganic)
	m.SetMat(MatFur)
	stp := r.WalkStp * 0.15 * hr
	switch style {
	case 4:
		pa := []V3{f.P(-1.0*hr, 0, -0.3*hr), f.P(-1.35*hr, 0, -1.6*hr), f.P(-1.3*hr-stp, 0, -3.2*hr)}
		dtRodK(m, pa, [][2]float64{{0, 0.2 * hr}, {0.2, 0.24 * hr}, {0.4, 0.18 * hr}, {0.6, 0.22 * hr}, {0.8, 0.15 * hr}, {1, 0.06 * hr}}, 6, 11, col)
	default:
		L := 2.3
		if style == 3 {
			L = 3.6
		}
		for i := -1; i <= 1; i++ {
			y := float64(i) * 0.55 * hr
			dtClump(m, []V3{f.P(-0.9*hr, y, -0.25*hr), f.P(-1.3*hr, y*1.1, -L*0.5*hr), f.P(-1.25*hr-stp, y*1.25, -(L-0.2*math.Abs(float64(i)))*hr)}, f.X.Mul(-1), 0.4*hr, 0.15*hr, col.Scale(1-0.06*math.Abs(float64(i))))
		}
		for _, sd := range []float64{-1, 1} {
			dtClump(m, []V3{f.P(0.1*hr, sd*1.02*hr, -0.3*hr), f.P(0.3*hr, sd*1.1*hr, -1.2*hr), f.P(0.45*hr, sd*0.95*hr, -(L-0.6)*hr)}, f.Y.Mul(sd), 0.2*hr, 0.09*hr, col.Scale(0.94))
		}
	}
}

func flgHelmDome(m *Mesh, r *flgRig, z0 float64, lv [][2]float64, grow float64, col RGB) {
	t, k := r.H, r.HeadK
	m.dtBegin(4, DtArmor)
	m.SetMat(MatMetal)
	const hz = 0.86
	base := r.HC.Add(v3(-0.006*t*k, 0, z0*t*k))
	H := lv[len(lv)-1][0] * t * k * hz
	ks := make([]DtK, len(lv))
	for i, l := range lv {
		q := l[1] * grow
		ks[i] = DtK{T: l[0] / lv[len(lv)-1][0], W: 0.0665 * t * k * q, F: 0.074 * t * k * q * r.FX, B: 0.079 * t * k * q}
	}
	dtLoft(m, []V3{base, base.Add(v3(0, 0, H))}, v3(1, 0, 0), ks, 16, 10, col)
}

func ternStr(c bool, a, b string) string {
	if c {
		return a
	}
	return b
}

func rypFade(m *Mesh, start int, a float64, glow bool) {
	for i := start; i < len(m.cur.F); i++ {
		m.cur.F[i].Alpha = a
		m.cur.F[i].Glow = glow
	}
}

const (
	rypHawk2 = iota
	rypGriffin2
	rypLion2
	rypLionP2
)

func rypMark(m *Mesh, kind int, o, n, du V3, s float64) {
	dv := n.Cross(du).Norm()
	if dv.Z < 0 || (dv.Z == 0 && dv.X < 0) {
		dv = dv.Mul(-1)
	}
	P := func(u, v, e float64) V3 {
		return o.Add(du.Mul(u * s)).Add(dv.Mul(v * s)).Add(n.Mul(e * s))
	}
	m.Begin(4)
	old := m.SetMat(MatFlat)
	switch kind {
	case rypHawk2:
		m.Face(hexc(0x2f6a3a), P(-0.5, 0.5, 0.01), P(0.5, 0.5, 0.01), P(0.5, -0.1, 0.01), P(0, -0.55, 0.01), P(-0.5, -0.1, 0.01))
		r := hexc(0xc8281e)
		m.Face(r, P(0, 0.3, 0.03), P(0.09, 0, 0.03), P(0, -0.4, 0.03), P(-0.09, 0, 0.03))
		for _, d := range []float64{-1, 1} {
			m.Face(r, P(d*0.05, 0.12, 0.03), P(d*0.44, 0.42, 0.03), P(d*0.38, 0.05, 0.03), P(d*0.08, -0.12, 0.03))
		}
		m.Face(r, P(-0.06, 0.28, 0.03), P(0.06, 0.28, 0.03), P(0.02, 0.42, 0.03), P(-0.06, 0.38, 0.03))
	case rypGriffin2:
		r := hexc(0xc01810)
		m.Face(hexc(0x141416), P(-0.5, 0.5, 0.01), P(0.5, 0.5, 0.01), P(0.5, -0.5, 0.01), P(-0.5, -0.5, 0.01))
		m.Face(r, P(-0.12, 0.2, 0.03), P(0.12, 0.2, 0.03), P(0.16, -0.15, 0.03), P(0, -0.42, 0.03), P(-0.16, -0.15, 0.03))
		for _, d := range []float64{-1, 1} {
			m.Face(r, P(d*0.1, 0.15, 0.03), P(d*0.46, 0.4, 0.03), P(d*0.42, 0.1, 0.03), P(d*0.3, -0.25, 0.03), P(d*0.14, -0.05, 0.03))
		}
		m.Face(r, P(-0.07, 0.2, 0.03), P(0.07, 0.2, 0.03), P(0.12, 0.42, 0.03), P(0, 0.34, 0.03), P(-0.12, 0.42, 0.03))
	case rypLion2, rypLionP2:
		g := hexc(0xe0b030)
		m.Face(ternRGB(kind == rypLionP2, hexc(0x5a2a80), hexc(0x8e1b1b)), P(-0.45, 0.5, 0.01), P(0.45, 0.5, 0.01), P(0.45, -0.3, 0.01), P(0, -0.55, 0.01), P(-0.45, -0.3, 0.01))
		var ring []V3
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			ring = append(ring, P(math.Cos(a)*0.2, 0.05+math.Sin(a)*0.2, 0.03))
			b := a + math.Pi/8
			m.Face(g, P(math.Cos(a)*0.18, 0.05+math.Sin(a)*0.18, 0.025), P(math.Cos(b)*0.36, 0.05+math.Sin(b)*0.36, 0.025), P(math.Cos(a+math.Pi/4)*0.18, 0.05+math.Sin(a+math.Pi/4)*0.18, 0.025))
		}
		m.Face(g.Scale(1.1), ring...)
	}
	m.SetMat(old)
}

type rypB struct {
	m                                 *Mesh
	c                                 *SFBCtx
	st                                int
	wall, wall2, roof, trim, dk, glow RGB
	wm                                Mat
}

func newRypB(m *Mesh, c *SFBCtx, st int) *rypB {
	b := &rypB{m: m, c: c, st: st}
	switch st {
	case 0:
		b.wall, b.wall2, b.roof, b.trim, b.dk, b.glow, b.wm = hexc(0xbfc5c3), hexc(0xd9dedc), hexc(0x3d7a4c), hexc(0x2c6038), hexc(0x56625e), hexc(0x8ad0ff), MatPanel
	case 1:
		b.wall, b.wall2, b.roof, b.trim, b.dk, b.glow, b.wm = hexc(0x2c2c2e), hexc(0x3c3c40), hexc(0x1e1e20), hexc(0x8e1414), hexc(0x141416), hexc(0xff3a20), MatMetal
	default:
		b.wall, b.wall2, b.roof, b.trim, b.dk, b.glow, b.wm = hexc(0xece4d0), hexc(0xf6f0e2), hexc(0xc9a227), hexc(0x8e1b1b), hexc(0x9a9080), hexc(0xffd070), MatMarble
	}
	return b
}

func (b *rypB) plinth(x0, y0, x1, y1, h float64) {
	b.m.Begin(0)
	b.m.SetMat(MatFlat)
	col := map[int]RGB{0: hexc(0xa8a698), 1: hexc(0x3a3836), 2: hexc(0xd8d0bc)}[b.st]
	b.m.Box(x0, y0, 0, x1, y1, h, col.Scale(0.85), col)
	b.m.SetMat(MatMetal)
}

func (b *rypB) trunc(x0, y0, x1, y1, z0, z1, in float64, side, top RGB) {
	m := b.m
	A := [4]V3{v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)}
	B := [4]V3{v3(x0+in, y0+in, z1), v3(x1-in, y0+in, z1), v3(x1-in, y1-in, z1), v3(x0+in, y1-in, z1)}
	m.Face(top, B[0], B[1], B[2], B[3])
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side, A[i], A[j], B[j], B[i])
	}
}

func (b *rypB) block(x0, y0, x1, y1, z0, z1 float64) {
	m := b.m
	m.Begin(1)
	m.SetMat(b.wm)
	h := z1 - z0
	switch b.st {
	case 0:
		m.Box(x0, y0, z0, x1, y1, z1, b.wall, b.wall2)
		m.SetMat(MatMetal)
		m.Box(x0-0.02, y0-0.02, z1-0.07, x1+0.02, y1+0.02, z1-0.02, b.trim, b.trim)
		sfWindows(m, x0, y0, x1, y1, z0+h*0.5, b.c)
	case 1:
		in := math.Min(h*0.18, math.Min(x1-x0, y1-y0)*0.2)
		b.trunc(x0, y0, x1, y1, z0, z1, in, b.wall, b.wall2)
		m.SetMat(MatMetal)
		f := 0.62
		ix := in * f
		m.Glow(b.glow, v3(x1-ix+0.005, y0+in+0.1, z0+h*f), v3(x1-ix+0.005, y1-in-0.1, z0+h*f), v3(x1-ix+0.005, y1-in-0.1, z0+h*f+0.05), v3(x1-ix+0.005, y0+in+0.1, z0+h*f+0.05))
		m.Glow(b.glow, v3(x0+in+0.1, y1-ix+0.005, z0+h*f), v3(x1-in-0.1, y1-ix+0.005, z0+h*f), v3(x1-in-0.1, y1-ix+0.005, z0+h*f+0.05), v3(x0+in+0.1, y1-ix+0.005, z0+h*f+0.05))
	default:
		m.Box(x0, y0, z0, x1, y1, z1, b.wall, b.wall2)
		m.SetMat(MatMetal)
		m.Box(x0-0.04, y0-0.04, z1-0.06, x1+0.04, y1+0.04, z1, b.roof, b.wall2.Scale(0.96))
		m.Box(x0-0.03, y0-0.03, z0, x1+0.03, y1+0.03, z0+0.05, b.roof, b.roof)
		sfWindows(m, x0, y0, x1, y1, z0+h*0.5, b.c)
	}
}

func (b *rypB) dome(cx, cy, z, r, h float64) {
	m := b.m
	m.Begin(3)
	switch b.st {
	case 0:
		m.Cylinder(cx, cy, z, 0.05, r*1.05, 12, b.trim)
		m.Dome(cx, cy, z+0.05, r, h, 12, b.roof)
	case 1:
		m.Pyramid(cx-r, cy-r, cx+r, cy+r, z, h*1.2, b.roof)
		m.GlowDot(b.glow, v3(cx, cy, z+h*1.2), 0.05)
	default:
		m.Cylinder(cx, cy, z, 0.06, r*1.06, 12, b.wall)
		m.Dome(cx, cy, z+0.06, r, h, 12, b.roof)
		m.Rod(v3(cx, cy, z+0.06+h), v3(cx, cy, z+0.26+h), 0.02, 0.005, 4, b.roof)
	}
}

func (b *rypB) tower(cx, cy, z0, h, r float64) {
	m := b.m
	m.Begin(2)
	switch b.st {
	case 0:
		m.SetMat(b.wm)
		m.Cylinder(cx, cy, z0, h, r, 10, b.wall2)
		m.SetMat(MatMetal)
		m.Lathe(cx, cy, z0+h*0.72, 0.08, [][2]float64{{0, r + 0.005}, {1, r + 0.005}}, 10, b.glow.Scale(0.8), false)
		for i := len(m.cur.F) - 10; i < len(m.cur.F); i++ {
			m.cur.F[i].Glow = true
		}
		b.dome(cx, cy, z0+h, r*1.05, r*0.8)
	case 1:
		b.trunc(cx-r, cy-r, cx+r, cy+r, z0, z0+h, r*0.25, b.wall, b.wall2)
		m.Glow(b.glow, v3(cx+r*0.78, cy-r*0.3, z0+h*0.85), v3(cx+r*0.78, cy+r*0.3, z0+h*0.85), v3(cx+r*0.78, cy+r*0.3, z0+h*0.9), v3(cx+r*0.78, cy-r*0.3, z0+h*0.9))
		b.spike(v3(cx+r*0.75, cy+r*0.75, z0+h), v3(1, 1, 1.2), 0.3)
	default:
		m.SetMat(b.wm)
		m.Prism(cx, cy, z0, h, r, 8, b.wall)
		m.SetMat(MatMetal)
		m.Cylinder(cx, cy, z0+h, 0.05, r*1.15, 8, b.roof)
		m.Cone(cx, cy, z0+h+0.05, r*2.2, r*0.9, 8, b.roof)
	}
}

func (b *rypB) spike(p, d V3, l float64) {
	if b.st != 1 {
		return
	}
	b.m.Begin(3)
	b.m.Rod(p, p.Add(d.Norm().Mul(l)), l*0.12, 0.003, 5, hexc(0x8a8e92))
}

func (b *rypB) corners(x0, y0, x1, y1, z float64) {
	for _, q := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
		b.spike(v3(q[0], q[1], z), v3(ternF(q[0] > x0, 1, -1), ternF(q[1] > y0, 1, -1), 0.5), 0.4)
	}
}

func (b *rypB) banner(x, y, z, h float64, onX bool) {
	m := b.m
	m.Begin(4)
	m.SetMat(MatCloth)
	col := map[int]RGB{0: hexc(0x2f6a3a), 1: hexc(0x8e1414), 2: hexc(0x8e1b1b)}[b.st]
	w := h * 0.32
	var n, du V3
	if onX {
		n, du = v3(1, 0, 0), v3(0, 1, 0)
		m.Face(col, v3(x, y-w, z), v3(x, y+w, z), v3(x, y+w, z-h*0.85), v3(x, y, z-h), v3(x, y-w, z-h*0.85))
	} else {
		n, du = v3(0, 1, 0), v3(1, 0, 0)
		m.Face(col, v3(x-w, y, z), v3(x+w, y, z), v3(x+w, y, z-h*0.85), v3(x, y, z-h), v3(x-w, y, z-h*0.85))
	}
	m.SetMat(MatMetal)
	kind := []int{rypHawk2, rypGriffin2, rypLion2}[b.st]
	rypMark(m, kind, v3(x, y, z-h*0.42).Add(n.Mul(0.006)), n, du, w*1.5)
}

func (b *rypB) flag(x, y, z, h float64) {
	b.m.Begin(3)
	b.m.Rod(v3(x, y, z), v3(x, y, z+h), 0.02, 0.012, 4, hexc(0x8a8e92))
	sfFlag(b.m, x, y, z+h, b.c.PC)
}

func (b *rypB) chimney(x, y, z, h, r float64) {
	m := b.m
	m.Begin(3)
	col := map[int]RGB{0: hexc(0xb4bab8), 1: hexc(0x222224), 2: hexc(0xe0d8c4)}[b.st]
	m.Cylinder(x, y, z, h, r, 8, col)
	m.Cylinder(x, y, z+h-0.08, 0.06, r*1.15, 8, b.trim)
	if b.st == 1 {
		m.GlowDot(hexc(0xff6020), v3(x, y, z+h+0.02), r*0.8)
	}
}

func (b *rypB) tank(x, y, z, h, r float64) {
	m := b.m
	m.Begin(2)
	body := map[int]RGB{0: hexc(0xc8ccd0), 1: hexc(0x3a3a3e), 2: hexc(0xf0ead8)}[b.st]
	m.Cylinder(x, y, z, h, r, 10, body)
	m.Cylinder(x, y, z+h*0.6, 0.06, r+0.01, 10, b.trim.Mix(b.roof, ternF(b.st == 2, 1, 0)))
	m.Dome(x, y, z+h, r, r*0.5, 10, ternRGB(b.st == 0, hexc(0x6f7f8c), body.Scale(0.9)))
}

func (b *rypB) pad(cx, cy, r float64, mark RGB) {
	m := b.m
	m.Begin(0)
	m.SetMat(MatFlat)
	base := map[int]RGB{0: hexc(0xa8aaa0), 1: hexc(0x2a2a2a), 2: hexc(0xe0d8c4)}[b.st]
	m.Lathe(cx, cy, 0, 0.08, [][2]float64{{0, r}, {1, r * 0.97}}, 16, base, true)
	m.Lathe(cx, cy, 0.08, 0.005, [][2]float64{{0, r * 0.8}, {1, r * 0.8}}, 16, mark, true)
	m.Lathe(cx, cy, 0.085, 0.005, [][2]float64{{0, r * 0.7}, {1, r * 0.7}}, 16, base.Scale(1.05), true)
	m.SetMat(MatMetal)
}

func (b *rypB) crane(x, y, z, l float64) {
	m := b.m
	m.Begin(3)
	col := map[int]RGB{0: hexc(0x6f7f8c), 1: hexc(0x4a4d52), 2: hexc(0xc9a227)}[b.st]
	m.Cylinder(x, y, z, 0.12, 0.12, 8, col)
	j := v3(x+l*0.25, y+l*0.25, z+l*0.8)
	t := v3(x+l*0.75, y+l*0.6, z+l*0.55)
	m.Rod(v3(x, y, z+0.1), j, 0.05, 0.045, 6, col)
	m.Rod(j, t, 0.045, 0.035, 6, col)
	m.Rod(t, t.Add(v3(0, 0, -l*0.3)), 0.008, 0.008, 4, hexc(0x202020))
	m.Box(t.X-0.05, t.Y-0.05, t.Z-l*0.36, t.X+0.05, t.Y+0.05, t.Z-l*0.3, hexc(0x303030), hexc(0x404040))
}

func rypBld(m *Mesh, k BKind, c *SFBCtx, st int) bool {
	b := newRypB(m, c, st)
	s := c.S
	cx, cy := s/2, s/2
	a := float64(c.Age)
	g := 1 + 0.12*a
	switch k {
	case BTownCenter:
		b.plinth(0.1, 0.1, s-0.1, s-0.1, 0.08)
		b.block(0.35, 0.35, s-0.35, s-0.9, 0.08, 0.9*g)
		if st == 2 {
			b.block(0.75, 0.75, s-0.75, s-1.3, 0.9*g, 1.4*g)
			b.dome(cx, cy-0.25, 1.4*g, 0.55, 0.5)
			for i := 0; i < 4; i++ {
				m.Begin(2)
				m.Cylinder(s-0.32, 0.6+float64(i)*0.55, 0.08, 0.75*g, 0.06, 6, b.wall2)
			}
		} else if st == 1 {
			b.block(0.7, 0.7, s-0.7, s-1.2, 0.9*g, 1.5*g)
			b.chimney(0.8, 0.8, 1.5*g, 0.6, 0.12)
			b.chimney(1.3, 0.8, 1.5*g, 0.5, 0.12)
			b.chimney(1.8, 0.8, 1.5*g, 0.7, 0.12)
			b.corners(0.35, 0.35, s-0.35, s-0.9, 0.85*g)
		} else {
			b.dome(cx-0.3, cy-0.3, 0.9*g, 0.85, 0.7)
		}
		b.tower(s-0.7, s-0.55, 0.08, 1.6*g, 0.32)
		b.crane(0.5, s-0.6, 0.08, 1.3)
		m.Begin(2)
		m.Box(s-0.36, 1.0, 0.08, s-0.33, 2.2, 0.6, hexc(0x1a1a1a), hexc(0x1a1a1a))
		b.banner(s-0.33, 0.6, 0.85*g, 0.6, true)
		b.flag(s-0.7, s-0.55, 1.6*g+0.4, 0.5)
	case BHouse:
		b.plinth(0.1, 0.1, s-0.1, s-0.1, 0.08)
		water := hexc(0x4aa0d0)
		switch st {
		case 0:
			b.block(0.2, 0.2, 1.25, 1.1, 0.08, 0.45*g)
			tx, ty := 1.1, 1.15
			m.Begin(2)
			m.SetMat(b.wm)
			m.Cylinder(tx, ty, 0.08, 1.45*g, 0.3, 10, b.wall2)
			m.SetMat(MatGrate)
			for i := 0; i < 6; i++ {
				m.Cylinder(tx, ty, 0.55*g+float64(i)*0.15*g, 0.06, 0.36, 10, hexc(0x8a9298))
			}
			m.SetMat(MatMetal)
			for i := 0; i < 4; i++ {
				an := float64(i)*math.Pi/2 + math.Pi/4
				d := v3(math.Cos(an), math.Sin(an), 0)
				bdaFin(m, v3(tx, ty, 0.1).Add(d.Mul(0.75)), v3(tx, ty, 0.1).Add(d.Mul(0.3)), v3(tx, ty, 1.4*g).Add(d.Mul(0.32)), 0.05, b.wall)
			}
			m.Cylinder(tx, ty, 1.53*g, 0.06, 0.4, 10, b.trim)
			m.Begin(3)
			m.Lathe(tx, ty, 1.59*g, 0.45, [][2]float64{{0, 0.38}, {0.6, 0.2}, {1, 0.05}}, 10, b.roof, false)
			m.GlowDot(b.glow, v3(tx, ty, 1.59*g+0.47), 0.04)
			for _, q := range [][2]float64{{0.45, s - 0.42}, {s - 0.38, 0.45}} {
				b.tank(q[0], q[1], 0.08, 0.42, 0.2)
				m.Glow(water, v3(q[0]-0.12, q[1], 0.52), v3(q[0], q[1]-0.12, 0.52), v3(q[0]+0.12, q[1], 0.52), v3(q[0], q[1]+0.12, 0.52))
			}
			m.Rod(v3(0.45, s-0.42, 0.3), v3(tx, ty, 0.3), 0.04, 0.04, 6, hexc(0x8a9298))
			b.banner(1.256, 0.65, 0.42*g, 0.3, true)
		case 1:
			b.block(0.2, 0.2, 1.2, 1.2, 0.08, 0.45*g)
			tx, ty := 1.05, 1.1
			m.Begin(2)
			m.Lathe(tx, ty, 0.08, 1.5*g, [][2]float64{{0, 0.42}, {1, 0.24}}, 8, b.wall, true)
			for i := 0; i < 4; i++ {
				z := 0.5*g + float64(i)*0.24*g
				r := 0.42 - (z-0.08)/(1.5*g)*0.18
				m.LatheAxis(v3(tx, ty, z), v3(0, 0, 1), 0.05, [][2]float64{{0, r + 0.012}, {1, r + 0.008}}, 8, b.glow, false)
				for j := len(m.cur.F) - 8; j < len(m.cur.F); j++ {
					m.cur.F[j].Glow = true
				}
			}
			for i := 0; i < 4; i++ {
				an := float64(i) * math.Pi / 2
				d := v3(math.Cos(an), math.Sin(an), 0)
				for k := 0; k < 3; k++ {
					z := 0.25*g + float64(k)*0.42*g
					rr := 0.42 - z/(1.5*g)*0.18
					bdaFin(m, v3(tx, ty, z).Add(d.Mul(rr)), v3(tx, ty, z).Add(d.Mul(rr+0.35)), v3(tx, ty, z+0.38*g).Add(d.Mul(rr-0.02)), 0.05, b.wall2)
				}
			}
			m.Cylinder(tx, ty, 1.58*g, 0.1, 0.3, 8, b.trim)
			for i := 0; i < 4; i++ {
				an := float64(i)*math.Pi/2 + math.Pi/4
				b.spike(v3(tx, ty, 1.68*g).Add(v3(math.Cos(an), math.Sin(an), 0).Mul(0.22)), v3(math.Cos(an)*0.4, math.Sin(an)*0.4, 1), 0.35)
			}
			b.chimney(0.4, 0.4, 0.45*g, 0.55, 0.1)
			b.tank(s-0.38, s-0.45, 0.08, 0.5, 0.2)
			m.Glow(water.Scale(0.7), v3(s-0.5, s-0.45, 0.6), v3(s-0.38, s-0.57, 0.6), v3(s-0.26, s-0.45, 0.6), v3(s-0.38, s-0.33, 0.6))
			b.corners(0.2, 0.2, 1.2, 1.2, 0.42*g)
		default:
			m.Begin(1)
			m.SetMat(MatMarble)
			m.Cylinder(cx, cy, 0.08, 0.15, 0.78, 12, b.wall)
			m.SetMat(MatMetal)
			m.Lathe(cx, cy, 0.23, 0.005, [][2]float64{{0, 0.6}, {1, 0.6}}, 12, water, true)
			m.cur.F[len(m.cur.F)-1].Glow = true
			for i := 0; i < 8; i++ {
				an := float64(i) * math.Pi / 4
				m.Cylinder(cx+math.Cos(an)*0.68, cy+math.Sin(an)*0.68, 0.23, 0.35, 0.04, 6, b.wall2)
			}
			m.Lathe(cx, cy, 0.58, 0.06, [][2]float64{{0, 0.74}, {1, 0.72}}, 12, b.roof, true)
			m.Begin(2)
			m.SetMat(b.wm)
			m.Frustum(cx, cy, 0.64, 1.0*g, 0.26, 0.16, 10, b.wall2)
			m.SetMat(MatMetal)
			for i := 0; i < 6; i++ {
				an := float64(i)*math.Pi/3 + math.Pi/6
				d := v3(math.Cos(an), math.Sin(an), 0)
				bdaFin(m, v3(cx, cy, 0.66).Add(d.Mul(0.5)), v3(cx, cy, 0.66).Add(d.Mul(0.24)), v3(cx, cy, 0.64+0.95*g).Add(d.Mul(0.17)), 0.04, b.roof)
			}
			m.Begin(3)
			m.Cylinder(cx, cy, 0.64+1.0*g, 0.05, 0.22, 10, b.roof)
			m.Cone(cx, cy, 0.69+1.0*g, 0.45, 0.2, 10, b.roof)
			m.GlowDot(b.glow, v3(cx, cy, 0.69+1.0*g+0.47), 0.04)
		}
	case BMining:
		spice := hexc(0xe07a28)
		b.plinth(0.05, 0.05, s-0.05, s-0.05, 0.04)
		b.pad(1.32, 1.3, 0.62, spice)
		b.block(0.1, 0.1, s-0.1, 0.72, 0.04, 0.62*g)
		m.Begin(2)
		m.SetMat(MatGrate)
		m.Face(hexc(0x2a2622), v3(0.9, 0.726, 0.04), v3(1.7, 0.726, 0.04), v3(1.7, 0.726, 0.4*g), v3(0.9, 0.726, 0.4*g))
		m.SetMat(MatMetal)
		silo := map[int]RGB{0: hexc(0xc8ccd0), 1: hexc(0x3a3a3e), 2: hexc(0xf0ead8)}[st]
		for _, y := range []float64{1.05, 1.62} {
			x := 0.36
			hh := 0.95 * g
			m.Begin(2)
			m.Cylinder(x, y, 0.04, hh, 0.25, 10, silo)
			m.Glow(spice, v3(x+0.18, y+0.17, 0.25), v3(x+0.25, y, 0.25), v3(x+0.25, y, hh-0.1), v3(x+0.18, y+0.17, hh-0.1))
			m.Cylinder(x, y, hh*0.55, 0.05, 0.26, 10, b.trim)
			switch st {
			case 1:
				m.Lathe(x, y, 0.04+hh, 0.25, [][2]float64{{0, 0.25}, {1, 0.04}}, 8, b.wall2, false)
				b.spike(v3(x, y, 0.29+hh), v3(0, 0, 1), 0.25)
			case 2:
				m.Dome(x, y, 0.04+hh, 0.25, 0.16, 10, b.roof)
			default:
				m.Dome(x, y, 0.04+hh, 0.25, 0.14, 10, b.roof)
			}
		}
		m.Begin(3)
		crane := map[int]RGB{0: hexc(0x6f7f8c), 1: hexc(0x4a4d52), 2: hexc(0xc9a227)}[st]
		m.Cylinder(1.55, 0.45, 0.62*g, 0.15, 0.12, 8, crane)
		j := v3(1.6, 0.85, 0.62*g+0.75)
		t := v3(1.4, 1.3, 0.62*g+0.45)
		m.Rod(v3(1.55, 0.45, 0.62*g+0.12), j, 0.05, 0.045, 6, crane)
		m.Rod(j, t, 0.045, 0.035, 6, crane)
		m.Rod(t, t.Add(v3(0, 0, -0.45)), 0.01, 0.01, 4, hexc(0x202020))
		m.Box(t.X-0.08, t.Y-0.08, t.Z-0.55, t.X+0.08, t.Y+0.08, t.Z-0.45, hexc(0x303030), spice)
		m.Loft([]float64{0.62, 1.05}, [][][2]float64{secShift(secRect(0.22, 0.1, 0.45), 1.15), secShift(secRect(0.22, 0.1, 0.12), 1.15)}, crane.Scale(0.85), true)
		m.Rod(v3(0.62, 1.15, 0.5), v3(0.62, 1.15, 0.04), 0.03, 0.03, 4, crane)
		b.chimney(s-0.3, 0.3, 0.62*g, 0.55, 0.08)
		b.chimney(s-0.55, 0.3, 0.62*g, 0.4, 0.07)
		if st == 1 {
			b.corners(0.1, 0.1, s-0.1, 0.72, 0.58*g)
		}
		b.flag(0.25, 0.25, 0.62*g, 0.6)
	case BLumber:
		b.plinth(0.15, 0.15, s-0.15, s-0.15, 0.06)
		for _, q := range [][2]float64{{0.6, 0.6}, {1.4, 1.4}, {0.6, 1.4}} {
			b.tank(q[0], q[1], 0.06, 0.6*g, 0.32)
		}
		m.Begin(3)
		m.Glow(hexc(0xd9692a), v3(1.4+0.33, 1.25, 0.25), v3(1.4+0.33, 1.55, 0.25), v3(1.4+0.33, 1.55, 0.35), v3(1.4+0.33, 1.25, 0.35))
	case BMill:
		b.plinth(0.15, 0.15, s-0.15, s-0.15, 0.06)
		b.block(0.25, 0.25, s-0.25, 1.1, 0.06, 0.5*g)
		m.Begin(2)
		wcol := hexc(0x4a8ab0)
		if st == 2 {
			for i := 0; i < 3; i++ {
				b.tower(0.5+float64(i)*0.5, 1.5, 0.06, 0.9*g, 0.12)
			}
		} else {
			m.Cylinder(cx, 1.5, 0.06, 0.45*g, 0.42, 12, b.wall2)
			m.Lathe(cx, 1.5, 0.06+0.45*g, 0.01, [][2]float64{{0, 0.38}, {1, 0.38}}, 12, wcol, true)
			m.cur.F[len(m.cur.F)-1].Glow = st == 0
		}
	case BFarm:
		m.SetMat(MatGround)
		m.Box(0.05, 0.05, 0, s-0.05, s-0.05, 0.03, hexc(0x8a7450), hexc(0x9a8458))
		for i := 0; i < 4; i++ {
			y := 0.35 + float64(i)*0.62
			m.SetMat(MatFlat)
			m.Box(0.3, y, 0.03, s-0.3, y+0.28, 0.1, hexc(0x5a7a3a), hexc(0x6e9a46))
			m.SetMat(MatMetal)
			for j := 0; j < 3; j++ {
				x := 0.6 + float64(j)*0.9
				col := map[int]RGB{0: hexc(0xc8ccd0), 1: hexc(0x3a3a3e), 2: hexc(0xc9a227)}[st]
				m.Rod(v3(x, y+0.14, 0.05), v3(x, y+0.14, 0.45), 0.025, 0.02, 5, col)
				m.Dome(x, y+0.14, 0.45, 0.09, 0.07, 6, col)
			}
		}
	case BDock:
		m.Begin(1)
		m.SetMat(b.wm)
		m.Box(0.1, 0.1, -0.05, s-0.1, s-0.1, 0.2, b.dk, b.wall)
		m.SetMat(MatMetal)
		b.block(0.3, 0.3, 1.3, 1.3, 0.2, 0.75*g)
		b.dome(0.8, 0.8, 0.75*g, 0.35, 0.3)
		b.crane(s-0.5, 0.5, 0.2, 1.2)
		b.flag(0.3, s-0.3, 0.2, 0.9)
	case BBarracks:
		b.plinth(0.1, 0.1, s-0.1, s-0.1, 0.06)
		switch st {
		case 0:
			b.block(0.3, 0.45, 2.1, s-0.45, 0.06, 0.65*g)
			m.Begin(2)
			m.SetMat(MatTile)
			m.GableY(0.25, 0.4, 2.15, s-0.4, 0.65*g, 0.4, 0.05, b.roof, b.wall2)
			m.SetMat(MatMetal)
			m.Box(2.1, 1.0, 0.06, 2.65, 2.0, 0.1, b.wall, b.wall2)
			for i := 0; i < 4; i++ {
				m.Cylinder(2.55, 1.08+float64(i)*0.28, 0.1, 0.45*g, 0.045, 6, b.wall2)
			}
			m.Box(2.1, 0.98, 0.1+0.45*g, 2.66, 2.02, 0.17+0.45*g, b.wall, b.wall2)
			m.Box(2.1, 0.98, 0.17+0.45*g, 2.66, 2.02, 0.19+0.45*g, b.trim, b.trim)
			m.Box(2.105, 1.3, 0.06, 2.12, 1.7, 0.42*g, hexc(0x2a2420), hexc(0x2a2420))
			b.banner(2.12, 1.15, 0.5*g, 0.35, true)
			b.banner(2.12, 1.85, 0.5*g, 0.35, true)
			for _, y := range []float64{0.75, s - 0.75} {
				b.tower(2.25, y, 0.06, 1.0*g, 0.17)
			}
			m.Begin(3)
			for i := 0; i < 2; i++ {
				x := 2.75
				y := 0.4 + float64(i)*0.3
				m.Rod(v3(x, y, 0.06), v3(x, y, 0.4), 0.015, 0.015, 4, hexc(0x5a4a30))
				m.LatheAxis(v3(x-0.01, y, 0.38), v3(1, 0, 0), 0.02, [][2]float64{{0, 0.08}, {1, 0.08}}, 8, hexc(0xc04030), true)
			}
			b.flag(0.45, 0.45, 0.65*g+0.4, 0.6)
		case 1:
			b.block(0.3, 0.3, s-0.3, s-0.3, 0.06, 0.7*g)
			m.Begin(2)
			bh := 0.7*g - 0.06
			z := 0.45 * g
			ix := bh * 0.18 * (z - 0.06) / bh
			for i := 0; i < 4; i++ {
				y := 0.6 + float64(i)*0.5
				if y > 1.0 && y < 1.9 {
					continue
				}
				m.Glow(hexc(0xff3a20), v3(s-0.3-ix+0.01, y, z), v3(s-0.3-ix+0.01, y+0.2, z), v3(s-0.3-ix+0.01, y+0.2, z+0.04), v3(s-0.3-ix+0.01, y, z+0.04))
				m.Glow(hexc(0xff3a20), v3(y, s-0.3-ix+0.01, z), v3(y+0.2, s-0.3-ix+0.01, z), v3(y+0.2, s-0.3-ix+0.01, z+0.04), v3(y, s-0.3-ix+0.01, z+0.04))
			}
			m.Box(s-0.42, 1.15, 0.06, s-0.2, 1.85, 0.42*g, b.wall2, b.wall2)
			m.SetMat(MatGrate)
			m.Face(hexc(0x0e0e10), v3(s-0.194, 1.25, 0.06), v3(s-0.194, 1.75, 0.06), v3(s-0.194, 1.75, 0.36*g), v3(s-0.194, 1.25, 0.36*g))
			m.SetMat(MatMetal)
			for _, y := range []float64{1.15, 1.85} {
				b.spike(v3(s-0.2, y, 0.42*g), v3(0.6, ternF(y > 1.5, 0.5, -0.5), 1), 0.35)
			}
			b.tower(0.75, 0.75, 0.7*g, 0.75, 0.22)
			m.GlowDot(hexc(0xff4020), v3(0.75, 0.75, 0.7*g+0.85), 0.07)
			b.chimney(0.7, s-0.7, 0.7*g, 0.6, 0.11)
			b.chimney(1.1, s-0.7, 0.7*g, 0.45, 0.09)
			b.corners(0.3, 0.3, s-0.3, s-0.3, 0.65*g)
		default:
			b.block(0.3, 0.3, s-0.3, s-0.3, 0.06, 0.5*g)
			b.block(0.6, 0.6, s-0.8, s-0.6, 0.5*g, 0.85*g)
			m.Begin(2)
			for i := 0; i < 5; i++ {
				m.Cylinder(s-0.22, 0.55+float64(i)*0.48, 0.06, 0.42*g, 0.045, 6, b.wall2)
			}
			m.Box(s-0.3, 0.45, 0.42*g+0.06, s-0.15, s-0.45, 0.5*g, b.wall, b.wall2)
			m.Box(s-0.31, 1.25, 0.06, s-0.29, 1.75, 0.4, hexc(0x3a2a20), hexc(0x3a2a20))
			b.dome(s-1.2, cy, 0.85*g, 0.42, 0.42)
			b.banner(s-0.29, 0.85, 0.48*g, 0.4, true)
			b.banner(s-0.29, 2.15, 0.48*g, 0.4, true)
			rypMark(m, rypLion2, v3(s-0.8+0.006, cy, 0.68*g), v3(1, 0, 0), v3(0, 1, 0), 0.3)
			b.flag(0.5, 0.5, 0.5*g, 0.8)
		}
	case BArchery:
		dark := hexc(0x3a3836)
		gold := hexc(0xc9a227)
		m.Begin(0)
		m.SetMat(MatRock)
		b.trunc(0.05, 0.05, s-0.05, s-0.05, 0, 0.18, 0.08, hexc(0x4a4440), hexc(0x55504a))
		m.SetMat(MatMetal)
		m.Begin(1)
		m.SetMat(MatCut)
		b.trunc(0.3, 0.3, s-0.3, s-0.3, 0.18, 0.95*g, 0.14, dark, dark.Scale(1.15))
		m.Crenel(0.44, 0.44, s-0.44, s-0.44, 0.95*g, 0.1, dark.Scale(1.1))
		m.SetMat(MatMetal)
		fx := s - 0.3 - 0.14*0.35
		m.Box(fx-0.04, 1.3, 0.18, fx+0.06, 1.7, 0.85*g, hexc(0x0a0a0a), hexc(0x0a0a0a))
		m.Box(fx+0.06, 1.26, 0.18, fx+0.09, 1.3, 0.88*g, gold, gold)
		m.Box(fx+0.06, 1.7, 0.18, fx+0.09, 1.74, 0.88*g, gold, gold)
		m.Box(fx+0.06, 1.26, 0.85*g, fx+0.09, 1.74, 0.89*g, gold, gold)
		rypMark(m, rypLion2, v3(fx+0.1, cy, 0.68*g), v3(1, 0, 0), v3(0, 1, 0), 0.22)
		for _, y := range []float64{0.75, 2.25} {
			m.Glow(hexc(0xff3020), v3(fx+0.02, y-0.02, 0.5*g), v3(fx+0.02, y+0.02, 0.5*g), v3(fx+0.02, y+0.02, 0.72*g), v3(fx+0.02, y-0.02, 0.72*g))
			m.Glow(hexc(0xff3020), v3(y-0.02, fx+0.02, 0.5*g), v3(y+0.02, fx+0.02, 0.5*g), v3(y+0.02, fx+0.02, 0.72*g), v3(y-0.02, fx+0.02, 0.72*g))
		}
		for _, q := range [][3]float64{{s - 0.45, 0.9, 1.45}, {s - 0.45, 2.1, 1.45}, {0.65, 0.65, 1.9}} {
			m.Begin(2)
			m.SetMat(MatCut)
			m.Prism(q[0], q[1], 0.18, q[2]*g, 0.2, 6, dark.Scale(0.95))
			m.SetMat(MatMetal)
			m.Prism(q[0], q[1], 0.18+q[2]*g, 0.05, 0.23, 6, gold)
			m.Cone(q[0], q[1], 0.23+q[2]*g, 0.55, 0.22, 6, hexc(0x2a2826))
			m.Glow(hexc(0xff3020), v3(q[0]+0.2, q[1]-0.03, q[2]*g*0.8), v3(q[0]+0.2, q[1]+0.03, q[2]*g*0.8), v3(q[0]+0.2, q[1]+0.03, q[2]*g*0.95), v3(q[0]+0.2, q[1]-0.03, q[2]*g*0.95))
		}
		b.banner(s-0.24, 0.9, 1.3*g, 0.6, true)
		b.banner(s-0.24, 2.1, 1.3*g, 0.6, true)
		b.banner(1.5, s-0.4, 0.85*g, 0.55, false)
		b.flag(0.65, 0.65, 0.78+1.9*g, 0.5)
	case BStable, BSiege:
		big := k == BSiege
		b.plinth(0.1, 0.1, s-0.1, s-0.1, 0.06)
		switch st {
		case 0:
			rypFactoryCap(b, s, g, big)
		case 1:
			rypFactoryHk(b, s, g, big)
		default:
			rypFactoryCor(b, s, g, big)
		}
	case BBlacksmith:
		rypRepairPad(b, s, g)
	case BUniversity:
		b.plinth(0.1, 0.1, s-0.1, s-0.1, 0.06)
		switch st {
		case 0:
			silver, green := hexc(0xb8c0c4), b.roof
			lx, ly := cx-0.25, cy-0.2
			m.Begin(1)
			m.SetMat(MatPanel)
			m.Lathe(lx, ly, 0.06, 0.72*g, [][2]float64{{0, 0.95}, {1, 0.9}}, 8, silver, true)
			m.SetMat(MatMetal)
			m.LatheAxis(v3(lx, ly, 0.72*g-0.06), v3(0, 0, 1), 0.07, [][2]float64{{0, 0.92}, {1, 0.92}}, 8, green, false)
			m.Begin(2)
			m.SetMat(MatGlass)
			m.LatheAxis(v3(lx, ly, 0.36*g), v3(0, 0, 1), 0.16*g, [][2]float64{{0, 0.955}, {1, 0.935}}, 8, hexc(0x6ab0d8), false)
			m.SetMat(MatMetal)
			b.dome(lx, ly, 0.72*g, 0.6, 0.5)
			m.Begin(1)
			m.Box(s-0.85, 0.3, 0.06, s-0.3, 1.0, 0.5*g, hexc(0x8a9098), hexc(0xa0a6b0))
			m.Begin(2)
			for i, y := range []float64{0.42, 0.62, 0.82} {
				m.Glow(ternRGB(i%2 == 0, hexc(0xa060ff), hexc(0x40e0d0)), v3(s-0.28, y, 0.12), v3(s-0.28, y+0.08, 0.12), v3(s-0.28, y+0.08, 0.44*g), v3(s-0.28, y, 0.44*g))
			}
			bdaDish(m, v3(s-0.55, 0.65, 0.5*g+0.25), v3(0.4, 0.3, 1), 0.28, hexc(0xd0d6dc))
			m.Rod(v3(s-0.55, 0.65, 0.5*g), v3(s-0.55, 0.65, 0.5*g+0.25), 0.03, 0.03, 6, hexc(0x8a9096))
			tx, ty := s-0.6, s-0.6
			th := 2.0 * g
			m.Begin(2)
			m.Cylinder(tx, ty, 0.06, 0.2, 0.32, 8, hexc(0x8a9098))
			m.Lathe(tx, ty, 0.26, th-0.26, [][2]float64{{0, 0.18}, {0.6, 0.13}, {1, 0.1}}, 8, hexc(0x5a6270), true)
			m.Begin(3)
			for i, z := range []float64{0.75, 1.2, 1.6} {
				r := 0.3 - 0.05*float64(i)
				bdaRing(m, v3(tx, ty, z*g), v3(0, 0, 1), r, 0.035, ternRGB(i%2 == 0, hexc(0xa060ff), hexc(0x40e0d0)), true)
			}
			m.Sphere(tx, ty, th+0.1, 0.14, 8, hexc(0xc0c6d0))
			m.LatheAxis(v3(tx, ty-0.03, th+0.25), v3(0, 1, 0), 0.06, [][2]float64{{0, 0.25}, {1, 0.25}}, 12, hexc(0xc0c6d0), false)
			m.GlowDot(hexc(0xa060ff), v3(tx, ty, th+0.25), 0.06)
			b.banner(lx+0.87, ly+0.15, 0.62*g, 0.42, true)
			b.flag(0.3, s-0.3, 0.06, 0.9)
		case 1:
			b.block(0.35, 0.35, s-0.35, s-0.35, 0.06, 0.8*g)
			m.Begin(3)
			m.Rod(v3(cx, cy, 0.8*g), v3(cx, cy, 1.4*g), 0.04, 0.03, 6, hexc(0x4a4d52))
			m.Lathe(cx, cy, 1.25*g, 0.25, [][2]float64{{0, 0.05}, {1, 0.45}}, 10, hexc(0x5a5d62), false)
			m.GlowDot(b.glow, v3(cx, cy, 1.45*g), 0.07)
			b.corners(0.35, 0.35, s-0.35, s-0.35, 0.75*g)
		default:
			b.block(0.35, 0.35, s-0.35, s-0.35, 0.06, 0.6*g)
			for i := 0; i < 5; i++ {
				m.Begin(2)
				m.Cylinder(s-0.25, 0.55+float64(i)*0.48, 0.06, 0.55*g, 0.06, 6, b.wall2)
			}
			b.dome(cx, cy, 0.6*g, 0.7, 0.55)
		}
	case BMarket:
		b.plinth(0.05, 0.05, s-0.05, s-0.05, 0.05)
		px, py := 2.25, 1.75
		m.Begin(1)
		m.SetMat(b.wm)
		m.Lathe(px, py, 0.05, 0.28, [][2]float64{{0, 1.55}, {1, 1.45}}, 8, b.wall, true)
		m.SetMat(MatMetal)
		m.Lathe(px, py, 0.33, 0.005, [][2]float64{{0, 1.2}, {1, 1.2}}, 16, b.trim, true)
		m.Lathe(px, py, 0.335, 0.005, [][2]float64{{0, 1.08}, {1, 1.08}}, 16, b.wall2, true)
		for i := 0; i < 8; i++ {
			an := float64(i)*math.Pi/4 + math.Pi/8
			m.GlowDot(hexc(0xffd040), v3(px+math.Cos(an)*1.42, py+math.Sin(an)*1.42, 0.34), 0.035)
		}
		m.Begin(3)
		hull := hexc(0xa8a8a0)
		fz := 0.95
		m.SetMat(MatPanel)
		m.Loft([]float64{px - 1.15, px - 0.8, px + 0.4, px + 1.0, px + 1.25}, [][][2]float64{secShift(secEll(0.5, 0.42, fz, 10), py), secShift(secEll(1.0, 0.75, fz, 10), py), secShift(secEll(1.05, 0.78, fz, 10), py), secShift(secEll(0.7, 0.55, fz-0.02, 10), py), secShift(secEll(0.2, 0.18, fz-0.05, 10), py)}, hull, true)
		m.SetMat(MatMetal)
		m.Box(px-0.6, py-0.62, fz-0.1, px+0.5, py+0.62, fz+0.02, hull.Scale(0.85), hull.Scale(0.95))
		m.Face(b.trim, v3(px-0.6, py+0.625, fz-0.08), v3(px+0.5, py+0.625, fz-0.08), v3(px+0.5, py+0.625, fz), v3(px-0.6, py+0.625, fz))
		m.Face(b.c.PC, v3(px-0.3, py+0.47, fz+0.15), v3(px+0.3, py+0.47, fz+0.15), v3(px+0.3, py+0.4, fz+0.3), v3(px-0.3, py+0.4, fz+0.3))
		m.Glow(b.glow.Scale(0.7), v3(px+1.0, py-0.2, fz+0.1), v3(px+1.0, py+0.2, fz+0.1), v3(px+1.12, py+0.12, fz+0.06), v3(px+1.12, py-0.12, fz+0.06))
		for _, d := range []float64{-0.32, 0, 0.32} {
			m.Engine(v3(px-1.0, py+d, fz+0.05-math.Abs(d)*0.2), v3(px-1.4, py+d, fz+0.05-math.Abs(d)*0.2), 0.14, hull.Scale(0.75), hexc(0x90c8ff))
		}
		for _, q := range [][2]float64{{-0.6, -0.45}, {-0.6, 0.45}, {0.55, -0.4}, {0.55, 0.4}} {
			m.Rod(v3(px+q[0], py+q[1], fz-0.3), v3(px+q[0]*1.15, py+q[1]*1.4, 0.34), 0.04, 0.03, 5, hexc(0x5a5a5e))
			m.Box(px+q[0]*1.15-0.08, py+q[1]*1.4-0.08, 0.33, px+q[0]*1.15+0.08, py+q[1]*1.4+0.08, 0.37, hexc(0x4a4a4e), hexc(0x5a5a5e))
		}
		tc := map[int]RGB{0: hexc(0xd8dcda), 1: hexc(0x2a2a2c), 2: hexc(0xf0ead8)}[st]
		m.Begin(2)
		m.Cylinder(0.55, s-0.55, 0.05, 1.7*g, 0.17, 8, tc)
		m.Lathe(0.55, s-0.55, 0.05+1.7*g, 0.3, [][2]float64{{0, 0.2}, {0.4, 0.34}, {1, 0.3}}, 8, tc.Scale(0.9), true)
		m.SetMat(MatGlass)
		m.Lathe(0.55, s-0.55, 0.1+1.7*g, 0.14, [][2]float64{{0, 0.29}, {1, 0.335}}, 8, hexc(0x3a5868), false)
		m.SetMat(MatMetal)
		m.GlowDot(b.glow, v3(0.55, s-0.55, 0.42+1.7*g), 0.05)
		b.block(0.15, 0.15, 1.0, 1.3, 0.05, 0.55*g)
		b.block(0.15, 3.6-1.9, 0.75, 3.0, 0.05, 0.45*g)
		b.crane(0.85, 1.45, 0.05, 1.1)
		if st == 1 {
			b.corners(0.15, 0.15, 1.0, 1.3, 0.5*g)
		} else {
			b.dome(0.58, 0.72, 0.55*g, 0.28, 0.24)
		}
		b.flag(s-0.25, s-0.25, 0.05, 1.0)
	case BCastle:
		b.plinth(0.05, 0.05, s-0.05, s-0.05, 0.08)
		switch st {
		case 0:
			b.block(0.2, 0.2, s-0.2, s-0.2, 0.08, 0.4)
			b.block(0.5, 0.5, s-0.5, s-0.5, 0.4, 0.75*g)
			b.block(0.9, 0.9, s-0.9, s-0.9, 0.75*g, 1.1*g)
			b.dome(cx, cy, 1.1*g, 0.85, 0.9)
			for _, q := range [][2]float64{{0.45, 0.45}, {s - 0.45, 0.45}, {0.45, s - 0.45}, {s - 0.45, s - 0.45}} {
				b.tower(q[0], q[1], 0.08, 1.6*g, 0.13)
			}
			m.Begin(2)
			for i := 0; i < 6; i++ {
				m.Cylinder(s-0.32, 1.0+float64(i)*0.4, 0.4, 0.4*g, 0.05, 6, b.wall2)
			}
			m.Begin(4)
			m.Plate(hexc(0xd8b040), v3(cx, cy, 2.05*g), v3(cx-0.1, cy-0.45, 2.3*g), v3(cx, cy, 2.2*g), v3(cx-0.1, cy+0.45, 2.3*g))
			b.banner(s-0.2, 0.7, 0.38, 0.3, true)
			b.banner(0.7, s-0.2, 0.38, 0.3, false)
		case 1:
			for i := 0; i < 4; i++ {
				in := 0.2 + float64(i)*0.32
				b.block(in, in, s-in, s-in, 0.08+float64(i)*0.32*g, 0.08+float64(i+1)*0.32*g)
			}
			b.tower(cx, cy, 0.08+1.28*g, 0.7, 0.3)
			b.corners(0.2, 0.2, s-0.2, s-0.2, 0.4*g)
			for _, y := range []float64{1.2, s - 1.2} {
				m.Begin(3)
				m.Frustum(s-0.15, y, 0.08, 0.35, 0.08, 0.14, 6, hexc(0x3a3a3c))
				m.Glow(hexc(0xff8020), v3(s-0.25, y, 0.43), v3(s-0.05, y, 0.43), v3(s-0.15, y, 0.7))
				m.Glow(hexc(0xffc040), v3(s-0.15, y-0.1, 0.43), v3(s-0.15, y+0.1, 0.43), v3(s-0.15, y, 0.62))
			}
			rypMark(m, rypGriffin2, v3(s-0.2-0.32*0.3, cy, 0.5*g), v3(1, 0, 0.3), v3(0, 1, 0), 0.8)
		default:
			gold := hexc(0xd8b040)
			b.block(0.2, 0.2, s-0.2, s-0.2, 0.08, 0.42*g)
			b.block(0.55, 0.55, s-0.55, s-0.55, 0.42*g, 0.78*g)
			m.Begin(2)
			m.SetMat(MatMarble)
			b.trunc(0.9, 0.9, s-0.9, s-0.9, 0.78*g, 1.08*g, 0.08, b.wall2, b.wall2)
			m.SetMat(MatMetal)
			m.Box(0.86, 0.86, 1.08*g, s-0.86, s-0.86, 1.13*g, gold, gold)
			pz := 1.13 * g
			m.Begin(3)
			b.trunc(1.0, 1.0, s-1.0, s-1.0, pz, pz+0.95*g, 0.82, gold, gold.Scale(1.1))
			m.Prism(cx, cy, pz+0.95*g, 0.08, 0.2, 4, gold.Scale(0.9))
			m.Lathe(cx, cy, pz+1.03*g, 0.7, [][2]float64{{0, 0.09}, {0.85, 0.06}, {1, 0}}, 4, gold.Scale(1.15), false)
			m.GlowDot(b.glow, v3(cx, cy, pz+1.03*g+0.72), 0.05)
			for _, side := range []int{0, 1} {
				run := 0.82
				hz := 0.95 * g
				nn := v3(hz, 0, run)
				if side == 1 {
					nn = v3(0, hz, run)
				}
				nn = nn.Norm().Mul(0.015)
				P := func(t, w float64) V3 {
					o := s - 1.0 - run*t
					if side == 0 {
						return v3(o, cy+w, pz+hz*t).Add(nn)
					}
					return v3(cx+w, o, pz+hz*t).Add(nn)
				}
				m.Face(b.trim, P(0.05, -0.2), P(0.05, 0.2), P(0.75, 0.08), P(0.75, -0.08))
			}
			m.Begin(2)
			for i := 0; i < 5; i++ {
				x0 := s - 0.1 - float64(i)*0.13
				z1 := 0.08 + float64(i+1)*0.155*g
				m.SetMat(MatMarble)
				m.Box(x0-0.13, cy-0.42, 0.08, x0, cy+0.42, z1, b.wall, b.wall2)
				m.SetMat(MatMetal)
				m.Box(x0-0.13, cy-0.16, z1, x0, cy+0.16, z1+0.006, b.trim, b.trim)
			}
			for i := 0; i < 8; i++ {
				y := 0.45 + float64(i)*0.4
				if math.Abs(y-cy) < 0.5 {
					continue
				}
				m.Cylinder(s-0.24, y, 0.08, 0.34*g, 0.045, 6, b.wall2)
				m.Cylinder(0.45+float64(i)*0.4, s-0.24, 0.08, 0.34*g, 0.045, 6, b.wall2)
			}
			for _, d := range []float64{-1, 1} {
				y := cy + d*0.56
				m.Box(s-0.32, y-0.12, 0.08, s-0.08, y+0.12, 0.24, b.wall, b.wall2)
				m.Ellipsoid(v3(s-0.3, y, 0.34), v3(s-0.08, y, 0.36), 0.08, 8, gold)
				m.Sphere(s-0.1, y, 0.42, 0.06, 8, gold)
			}
			for _, q := range [][2]float64{{0.35, 0.35}, {s - 0.35, 0.35}, {0.35, s - 0.35}, {s - 0.35, s - 0.35}} {
				m.Prism(q[0], q[1], 0.42*g, 0.8*g, 0.08, 4, b.wall2)
				m.Lathe(q[0], q[1], 0.42*g+0.8*g, 0.35, [][2]float64{{0, 0.08}, {1, 0}}, 4, gold, false)
			}
			b.banner(s-0.55, 0.95, 0.76*g, 0.42, true)
			b.banner(s-0.55, s-0.95, 0.76*g, 0.42, true)
			b.banner(0.95, s-0.55, 0.76*g, 0.42, false)
			b.banner(s-0.95, s-0.55, 0.76*g, 0.42, false)
			rypMark(m, rypLion2, v3(s-0.904, cy, 0.95*g), v3(1, 0, 0), v3(0, 1, 0), 0.28)
		}
		b.flag(cx, cy, ternF(st == 2, 2.3*g+0.8, 2.05*g+ternF(st == 1, 0.2, 0)), 0.6)
	case BTower:
		b.plinth(0.04, 0.04, s-0.04, s-0.04, 0.05)
		rot := float64(c.Variant)*0.7 + 0.4
		rd := v3(math.Cos(rot), math.Sin(rot), 0)
		switch st {
		case 1:
			m.Begin(1)
			b.trunc(0.12, 0.12, 0.88, 0.88, 0.05, 0.45*g, 0.1, b.wall, b.wall2)
			m.Glow(b.glow, v3(0.83, 0.3, 0.3*g), v3(0.83, 0.7, 0.3*g), v3(0.83, 0.7, 0.3*g+0.04), v3(0.83, 0.3, 0.3*g+0.04))
			b.corners(0.12, 0.12, 0.88, 0.88, 0.4*g)
		case 2:
			m.Begin(1)
			m.SetMat(MatMarble)
			m.Prism(cx, cy, 0.05, 0.4*g, 0.4, 8, b.wall)
			m.SetMat(MatMetal)
			m.Prism(cx, cy, 0.05+0.4*g, 0.04, 0.42, 8, b.roof)
		default:
			b.block(0.14, 0.14, 0.86, 0.86, 0.05, 0.42*g)
		}
		m.Begin(2)
		mc := map[int]RGB{0: hexc(0x8a9298), 1: hexc(0x4a4d52), 2: hexc(0xc9a227)}[st]
		mz := 0.45 * g
		top := mz + 0.85*g
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			m.Rod(v3(cx+q[0]*0.14, cy+q[1]*0.14, mz), v3(cx+q[0]*0.04, cy+q[1]*0.04, top), 0.015, 0.012, 4, mc)
		}
		for z := mz + 0.15; z < top-0.1; z += 0.22 {
			w := 0.14 - (z-mz)/(top-mz)*0.1
			m.Rod(v3(cx-w, cy-w, z), v3(cx+w, cy-w, z+0.16), 0.008, 0.008, 4, mc)
			m.Rod(v3(cx+w, cy-w, z), v3(cx+w, cy+w, z+0.16), 0.008, 0.008, 4, mc)
		}
		m.Begin(4)
		m.Cylinder(cx, cy, top, 0.08, 0.07, 8, mc)
		if st == 1 {
			m.OBox(v3(cx, cy, top+0.22), rd, 0.03, 0.32, 0.12, hexc(0x5a5d62), hexc(0x6a6d72))
			m.GlowDot(b.glow, v3(cx, cy, top+0.4), 0.04)
			b.spike(v3(cx, cy, top+0.36), v3(0, 0, 1), 0.25)
		} else {
			dish := ternRGB(st == 2, hexc(0xe0c060), hexc(0xd0d4d8))
			bdaDish(m, v3(cx, cy, top+0.1), v3(rd.X, rd.Y, 0.9), 0.36, dish)
			m.GlowDot(b.glow, v3(cx, cy, top+0.05), 0.03)
		}
		b.flag(0.2, 0.2, 0.45*g, 0.45)
	case BAirbase:
		b.plinth(0.05, 0.05, s-0.05, s-0.05, 0.05)
		if st != 1 {
			b.pad(s-1.0, 1.0, 0.85, b.trim)
		}
		switch st {
		case 0:
			m.Begin(1)
			m.SetMat(b.wm)
			rypArch(m, 0.3, s-0.3, s-1.25, 0.95, 0.05, b.wall2)
			m.SetMat(MatMetal)
			m.Box(s-0.32, s-2.0, 0.05, s-0.28, s-0.5, 0.75, hexc(0x3a3a3a), hexc(0x3a3a3a))
			for _, x := range []float64{0.9, 1.9, 2.9} {
				rypArch(m, x, x+0.25, s-1.25, 0.97, 0.05, hexc(0x6f7f8c))
			}
		case 1:
			hx1, hy1 := 1.75, s-1.35
			b.block(0.25, 0.25, hx1, hy1, 0.05, 0.95*g)
			yc, dw := (0.25+hy1)/2, (hy1-0.25)*0.32
			dh := 0.75 * g
			m.Begin(2)
			m.Box(hx1-0.06, yc-dw-0.1, 0.05, hx1+0.12, yc+dw+0.1, dh+0.08, hexc(0x2a2a2c), hexc(0x343438))
			m.Begin(3)
			m.SetMat(MatGrate)
			m.Face(hexc(0x1a1a1c), v3(hx1+0.14, yc-dw, 0.07), v3(hx1+0.14, yc+dw, 0.07), v3(hx1+0.14, yc+dw, dh-0.06), v3(hx1+0.14, yc-dw, dh-0.06))
			m.SetMat(MatMetal)
			bdaStripes(m, v3(hx1+0.145, yc-dw, dh-0.06), v3(0, 1, 0), v3(0, 0, 1), 2*dw, 0.09, 10, hexc(0xd8c020), hexc(0x141414))
			b.corners(0.25, 0.25, hx1, hy1, 0.9*g)
			b.chimney(0.45, 0.45, 0.95*g, 0.4, 0.08)
			for _, pc := range [][2]float64{{s - 1.0, 1.0}, {s - 1.0, s - 1.25}} {
				px, py := pc[0], pc[1]
				m.Begin(1)
				for i := 0; i < 3; i++ {
					a := float64(i)*2*math.Pi/3 + 0.5
					m.Box(px+math.Cos(a)*0.5-0.06, py+math.Sin(a)*0.5-0.06, 0.05, px+math.Cos(a)*0.5+0.06, py+math.Sin(a)*0.5+0.06, 0.2, hexc(0x2a2a2c), hexc(0x2a2a2c))
				}
				m.SetMat(MatPanel)
				m.Lathe(px, py, 0.2, 0.08, [][2]float64{{0, 0.74}, {1, 0.78}}, 6, hexc(0x2c2c30), true)
				m.SetMat(MatMetal)
				m.Begin(2)
				n0 := len(m.cur.F)
				m.LatheAxis(v3(px, py, 0.285), v3(0, 0, 1), 0.01, [][2]float64{{0, 0.6}, {1, 0.6}}, 16, b.glow, false)
				bdaGlowFrom(m, n0)
				m.SetMat(MatFlat)
				for i := 0; i < 3; i++ {
					a := float64(i)*2*math.Pi/3 + math.Pi/6
					u := v3(math.Cos(a), math.Sin(a), 0)
					t := v3(-u.Y, u.X, 0)
					p := v3(px, py, 0.287).Add(u.Mul(0.3))
					m.Face(hexc(0xd8c020), p.Add(u.Mul(0.16)), p.Add(t.Mul(0.1)), p.Add(t.Mul(-0.1)))
				}
				m.SetMat(MatMetal)
				for i := 0; i < 6; i++ {
					a := float64(i) * math.Pi / 3
					m.GlowDot(hexc(0xff3020), v3(px+math.Cos(a)*0.76, py+math.Sin(a)*0.76, 0.3), 0.03)
				}
			}
			tx, ty := 0.9, s-0.65
			th := 1.55 * g
			b.trunc(tx-0.3, ty-0.3, tx+0.3, ty+0.3, 0.05, th, 0.1, hexc(0x2c2c2e), hexc(0x3a3a3e))
			m.Begin(2)
			b.trunc(tx-0.2, ty-0.2, tx+0.2, ty+0.2, th, th+0.3, -0.12, hexc(0x343438), hexc(0x2a2a2c))
			m.Begin(3)
			for _, q := range [][2]float64{{1, 0}, {0, 1}} {
				if q[0] > 0 {
					m.Glow(b.glow, v3(tx+0.3, ty-0.24, th+0.12), v3(tx+0.3, ty+0.24, th+0.12), v3(tx+0.32, ty+0.26, th+0.2), v3(tx+0.32, ty-0.26, th+0.2))
				} else {
					m.Glow(b.glow, v3(tx-0.24, ty+0.3, th+0.12), v3(tx+0.24, ty+0.3, th+0.12), v3(tx+0.26, ty+0.32, th+0.2), v3(tx-0.26, ty+0.32, th+0.2))
				}
			}
			m.Rod(v3(tx, ty, th+0.3), v3(tx, ty, th+0.85), 0.02, 0.01, 4, hexc(0x5a5d62))
			m.GlowDot(hexc(0xff3020), v3(tx, ty, th+0.87), 0.04)
			b.spike(v3(tx+0.3, ty+0.3, th+0.3), v3(1, 1, 0.8), 0.35)
			b.banner((0.25+hx1)/2, hy1-0.12, 0.85*g, 0.45, false)
			for _, y := range []float64{s - 1.95, s - 2.45} {
				b.tank(s-0.35, y, 0.05, 0.45, 0.17)
			}
			m.Begin(3)
			m.Rod(v3(s-0.35, s-2.2, 0.3), v3(s-1.0, s-1.25, 0.25), 0.025, 0.025, 5, hexc(0x4a4a4e))
			bdaStripes(m, v3(0.06, s-0.055, 0.05), v3(1, 0, 0), v3(0, 0, 1), s-0.12, 0.06, 20, hexc(0xd8c020), hexc(0x141414))
			bdaStripes(m, v3(s-0.055, 0.06, 0.05), v3(0, 1, 0), v3(0, 0, 1), s-0.12, 0.06, 20, hexc(0xd8c020), hexc(0x141414))
		default:
			m.Begin(1)
			m.Cylinder(1.3, s-1.3, 0.05, 0.3, 1.1, 14, hexc(0xb0bcc8))
			m.Begin(2)
			m.Dome(1.3, s-1.3, 0.35, 1.05, 0.9*g, 14, hexc(0x9aaabb))
			m.Lathe(1.3, s-1.3, 0.35+0.9*g, 0.04, [][2]float64{{0, 0.25}, {1, 0.25}}, 12, hexc(0x4080c0), false)
			m.Begin(3)
			m.Frustum(0.4, 0.5, 0.05, 2.0*g, 0.1, 0.03, 8, hexc(0xb0bcc8))
			m.GlowDot(hexc(0x80c0ff), v3(0.4, 0.5, 2.0*g+0.07), 0.06)
		}
		b.flag(s-0.2, s-0.2, 0.05, 1.0)
	case BWonder:
		b.plinth(0.2, 0.2, s-0.2, s-0.2, 0.1)
		switch st {
		case 0:
			b.block(0.6, 0.6, s-0.6, s-0.6, 0.1, 0.7)
			b.block(1.4, 1.4, s-1.4, s-1.4, 0.7, 1.5)
			b.block(2.4, 2.4, s-2.4, s-2.4, 1.5, 2.6)
			b.dome(cx, cy, 2.6, 1.2, 1.2)
			for _, q := range [][2]float64{{1.4, 1.4}, {s - 1.4, 1.4}, {1.4, s - 1.4}, {s - 1.4, s - 1.4}} {
				b.dome(q[0], q[1], 1.5, 0.5, 0.5)
			}
			for _, q := range [][2]float64{{0.7, 0.7}, {s - 0.7, 0.7}, {0.7, s - 0.7}, {s - 0.7, s - 0.7}} {
				b.tower(q[0], q[1], 0.1, 3.0, 0.22)
			}
			b.banner(s-0.6, cy-1.0, 0.65, 0.5, true)
			b.banner(s-0.6, cy+1.0, 0.65, 0.5, true)
			b.flag(cx, cy, 3.8, 0.9)
		case 1:
			b.block(0.6, 0.6, s-0.6, s-0.6, 0.1, 0.8)
			b.block(1.3, 1.3, s-1.3, s-1.3, 0.8, 1.5)
			m.Begin(3)
			m.Cylinder(cx, cy, 1.5, 0.3, 1.6, 16, hexc(0x3a3a3e))
			for i := 0; i < 2; i++ {
				d := ternF(i == 0, -1, 1)
				m.Box(cx-1.3, cy+d*0.03, 1.8, cx+1.3, cy+d*1.25, 1.95, hexc(0x2a2a2c), ternRGB(i == 0, hexc(0xd0c020), hexc(0x1e1e20)))
			}
			m.Glow(b.glow, v3(cx-1.0, cy-0.02, 1.96), v3(cx+1.0, cy-0.02, 1.96), v3(cx+1.0, cy+0.02, 1.96), v3(cx-1.0, cy+0.02, 1.96))
			b.tower(1.0, s-1.0, 0.8, 2.6, 0.45)
			b.chimney(s-1.0, 1.0, 0.8, 1.2, 0.2)
			b.corners(0.6, 0.6, s-0.6, s-0.6, 0.75)
			rypMark(m, rypGriffin2, v3(s-0.6-0.1, cy, 0.45), v3(1, 0, 0.15), v3(0, 1, 0), 1.0)
		default:
			m.Begin(1)
			m.SetMat(MatMarble)
			for i := 0; i < 3; i++ {
				m.Cylinder(cx, cy, 0.1+float64(i)*0.35, 0.35, 3.4-float64(i)*0.8, 16, b.wall2.Scale(1-0.03*float64(i)))
			}
			m.SetMat(MatMetal)
			for i := 0; i < 8; i++ {
				an := float64(i) * math.Pi / 4
				x, y := cx+math.Cos(an)*3.1, cy+math.Sin(an)*3.1
				m.Begin(2)
				m.Cylinder(x, y, 0.45, 0.9, 0.12, 8, b.wall)
				m.Cylinder(x, y, 1.35, 0.08, 0.16, 8, b.roof)
				b.banner(x+0.13, y, 1.3, 0.6, true)
			}
			gold := hexc(0xd8b040)
			z := 1.15
			m.Begin(3)
			m.Lathe(cx, cy, z, 2.2, [][2]float64{{0, 0.55}, {0.5, 0.42}, {0.8, 0.35}, {1, 0.2}}, 12, gold, true)
			m.Sphere(cx, cy, z+2.5, 0.28, 10, gold)
			m.Rod(v3(cx+0.3, cy-0.3, z+1.7), v3(cx+0.55, cy-0.35, z+1.2), 0.08, 0.07, 6, gold)
			m.Rod(v3(cx+0.6, cy-0.35, z+0.2), v3(cx+0.6, cy-0.35, z+3.2), 0.05, 0.05, 6, gold)
			m.Sphere(cx+0.6, cy-0.35, z+3.25, 0.12, 8, gold)
			for _, d := range []float64{-1, 1} {
				m.Begin(3)
				m.Box(s-1.0, cy+d*1.2-0.25, 0.1, s-0.4, cy+d*1.2+0.25, 0.4, b.wall, b.wall2)
				m.Ellipsoid(v3(s-1.0, cy+d*1.2, 0.6), v3(s-0.45, cy+d*1.2, 0.7), 0.2, 8, gold)
			}
		}
	case BSpecA:
		b.plinth(0.1, 0.1, s-0.1, s-0.1, 0.08)
		if st == 1 {
			m.Begin(1)
			m.Box(0.5, 0.5, 0.08, s-0.5, s-0.5, 1.5*g, hexc(0x262628), hexc(0x303034))
			m.Box(s-0.52, cy-0.2, 0.08, s-0.49, cy+0.2, 0.7, hexc(0x4a4d52), hexc(0x4a4d52))
			b.tower(0.8, 0.8, 1.5*g, 0.6, 0.2)
			for i := 0; i <= 8; i++ {
				t := 0.25 + float64(i)/8*(s-0.5)
				m.Begin(2)
				m.Rod(v3(t, 0.25, 0.08), v3(t, 0.25, 0.5), 0.015, 0.015, 4, hexc(0x5a5d62))
				m.Rod(v3(0.25, t, 0.08), v3(0.25, t, 0.5), 0.015, 0.015, 4, hexc(0x5a5d62))
			}
			m.Box(0.24, 0.24, 0.42, s-0.25, 0.26, 0.45, hexc(0x8a8e92), hexc(0x8a8e92))
			m.Box(0.24, 0.24, 0.42, 0.26, s-0.25, 0.45, hexc(0x8a8e92), hexc(0x8a8e92))
			m.Glow(b.glow, v3(s-0.495, 0.8, 1.2*g), v3(s-0.495, s-0.8, 1.2*g), v3(s-0.495, s-0.8, 1.25*g), v3(s-0.495, 0.8, 1.25*g))
			b.corners(0.5, 0.5, s-0.5, s-0.5, 1.45*g)
		} else {
			b.block(0.2, 0.2, s-0.2, s-0.2, 0.08, 0.3)
			b.block(0.6, 0.6, s-0.8, s-0.6, 0.3, 1.1*g)
			m.Begin(2)
			for i := 0; i < 4; i++ {
				m.Cylinder(s-0.5, 0.9+float64(i)*0.73, 0.3, 0.8*g, 0.09, 8, b.wall2)
			}
			m.Box(s-0.8, 0.6, 1.1*g-0.1, s-0.4, s-0.6, 1.1*g+0.05, b.wall, b.wall2)
			b.dome(cx-0.2, cy, 1.1*g, 0.7, 0.4)
			b.banner(s-0.81, 1.25, 1.0*g, 0.6, true)
			b.banner(s-0.81, s-1.25, 1.0*g, 0.6, true)
		}
	case BDefInf, BDefVeh, BDefAir:
		rypTurret(b, k)
	default:
		return false
	}
	return true
}

func rypTurret(b *rypB, k BKind) {
	m, c := b.m, b.c
	s := c.S
	cx, cy := s/2, s/2
	gun := hexc(0x3a3c40)
	shoot := c.Age >= 0
	_ = shoot
	switch b.st {
	case 0:
		switch k {
		case BDefInf:
			m.Begin(1)
			for i := 0; i < 8; i++ {
				an := float64(i) * math.Pi / 4
				m.Ellipsoid(v3(cx+math.Cos(an)*0.42, cy+math.Sin(an)*0.42-0.08, 0.06), v3(cx+math.Cos(an)*0.42, cy+math.Sin(an)*0.42+0.08, 0.06), 0.07, 6, hexc(0xb8a070))
			}
			m.SetMat(b.wm)
			m.Frustum(cx, cy, 0, 0.35, 0.36, 0.32, 10, b.wall2)
			m.SetMat(MatMetal)
			m.Begin(3)
			m.Dome(cx, cy, 0.35, 0.26, 0.22, 10, hexc(0x6f7f8c))
			for _, d := range []float64{-0.05, 0.05} {
				m.Rod(v3(cx+0.15, cy+d, 0.45), v3(cx+0.55, cy+d, 0.45), 0.025, 0.02, 6, gun)
			}
		case BDefVeh:
			m.Begin(1)
			m.SetMat(b.wm)
			m.Prism(cx, cy, 0, 0.4, 0.75, 6, b.wall)
			m.SetMat(MatMetal)
			m.Begin(3)
			m.Cylinder(cx, cy, 0.4, 0.1, 0.45, 10, hexc(0x6f7f8c))
			m.Loft([]float64{cx - 0.4, cx - 0.3, cx + 0.25, cx + 0.4}, [][][2]float64{secShift(secOct(0.5, 0.3, 0.5, 0.06), cy), secShift(secOct(0.6, 0.35, 0.5, 0.08), cy), secShift(secOct(0.6, 0.35, 0.5, 0.08), cy), secShift(secOct(0.45, 0.25, 0.53, 0.05), cy)}, b.wall2, true)
			m.Rod(v3(cx+0.3, cy, 0.68), v3(cx+1.25, cy, 0.68), 0.06, 0.05, 8, gun)
			b.banner(cx-0.41, cy, 0.8, 0.3, true)
		default:
			m.Begin(1)
			m.SetMat(b.wm)
			m.Prism(cx, cy, 0, 0.25, 0.75, 6, b.wall)
			m.Cylinder(cx, cy, 0.25, 0.9, 0.25, 10, b.wall2)
			m.SetMat(MatMetal)
			m.Begin(3)
			m.Cylinder(cx, cy, 1.15, 0.12, 0.32, 10, hexc(0x6f7f8c))
			for _, d := range []float64{-1, 1} {
				p := v3(cx, cy+d*0.42, 1.4)
				m.Rod(p.Add(v3(-0.25, 0, -0.12)), p.Add(v3(0.35, 0, 0.2)), 0.14, 0.14, 4, b.wall2)
				m.Face(hexc(0xd9692a), p.Add(v3(0.36, -0.1, 0.12)), p.Add(v3(0.36, 0.1, 0.12)), p.Add(v3(0.36, 0.1, 0.28)), p.Add(v3(0.36, -0.1, 0.28)))
			}
			m.Rod(v3(cx-0.1, cy-0.42, 1.25), v3(cx-0.1, cy+0.42, 1.25), 0.04, 0.04, 6, gun)
		}
	case 1:
		switch k {
		case BDefInf:
			m.Begin(1)
			m.Cylinder(cx, cy, 0, 0.35, 0.42, 10, b.wall)
			m.Cylinder(cx, cy, 0.25, 0.05, 0.44, 10, b.trim)
			m.Begin(3)
			m.Box(cx-0.2, cy-0.18, 0.35, cx+0.2, cy+0.18, 0.6, b.wall2, b.wall2)
			m.Rod(v3(cx+0.15, cy, 0.48), v3(cx+0.55, cy, 0.46), 0.09, 0.08, 8, gun)
			m.GlowDot(hexc(0xff9030), v3(cx+0.58, cy, 0.46), 0.05)
			for _, d := range []float64{-1, 1} {
				m.Cylinder(cx-0.3, cy+d*0.15, 0.35, 0.4, 0.1, 8, hexc(0x5a1e18))
			}
		case BDefVeh:
			m.Begin(1)
			m.Prism(cx, cy, 0, 0.35, 0.78, 6, b.wall)
			m.Begin(3)
			b.trunc(cx-0.45, cy-0.4, cx+0.4, cy+0.4, 0.35, 0.8, 0.12, b.wall2, b.wall2)
			m.Rod(v3(cx+0.3, cy, 0.6), v3(cx+1.1, cy, 0.6), 0.1, 0.09, 8, gun)
			m.Rod(v3(cx+1.05, cy, 0.6), v3(cx+1.25, cy, 0.6), 0.13, 0.13, 8, hexc(0x1a1a1a))
			b.spike(v3(cx, cy-0.38, 0.7), v3(0, -1, 0.6), 0.35)
			b.spike(v3(cx, cy+0.38, 0.7), v3(0, 1, 0.6), 0.35)
			m.Glow(b.glow, v3(cx-0.44, cy-0.2, 0.55), v3(cx-0.44, cy+0.2, 0.55), v3(cx-0.44, cy+0.2, 0.6), v3(cx-0.44, cy-0.2, 0.6))
		default:
			m.Begin(1)
			b.trunc(cx-0.7, cy-0.7, cx+0.7, cy+0.7, 0, 0.35, 0.15, b.wall, b.wall2)
			for _, q := range [][2]float64{{-0.3, -0.3}, {0.3, -0.3}, {-0.3, 0.3}, {0.3, 0.3}} {
				m.Rod(v3(cx+q[0], cy+q[1], 0.35), v3(cx+q[0]*0.4, cy+q[1]*0.4, 1.0), 0.04, 0.04, 4, hexc(0x4a4d52))
			}
			m.Begin(3)
			m.Cylinder(cx, cy, 1.0, 0.12, 0.3, 8, b.trim)
			for _, y := range []float64{-0.22, -0.08, 0.08, 0.22} {
				m.Rod(v3(cx-0.1, cy+y, 1.15), v3(cx+0.35, cy+y, 1.75), 0.05, 0.05, 6, hexc(0xb02020))
				m.Cone(cx+0.35+0.03, cy+y, 1.75, 0.0001, 0.0001, 3, hexc(0xb02020))
			}
			m.GlowDot(b.glow, v3(cx-0.3, cy, 1.25), 0.06)
		}
	default:
		dark := hexc(0x3a3836)
		switch k {
		case BDefInf:
			m.Begin(1)
			m.SetMat(MatCut)
			m.Prism(cx, cy, 0, 1.4, 0.38, 8, dark)
			m.SetMat(MatMetal)
			m.Begin(3)
			m.Cylinder(cx, cy, 1.4, 0.06, 0.44, 8, b.roof)
			m.Dome(cx, cy, 1.46, 0.36, 0.3, 8, b.roof)
			for _, d := range []float64{-0.1, 0.1} {
				m.Rod(v3(cx+0.3, cy+d, 1.3), v3(cx+0.75, cy+d, 1.3), 0.03, 0.025, 6, gun)
				m.GlowDot(hexc(0xff4030), v3(cx+0.77, cy+d, 1.3), 0.03)
			}
			b.banner(cx+0.36, cy, 1.15, 0.5, true)
		case BDefVeh:
			m.Begin(1)
			m.SetMat(MatMarble)
			m.Cylinder(cx, cy, 0, 0.35, 0.75, 12, b.wall)
			m.SetMat(MatMetal)
			m.Cylinder(cx, cy, 0.3, 0.05, 0.77, 12, b.roof)
			m.Begin(3)
			m.Dome(cx, cy, 0.35, 0.45, 0.35, 10, b.wall2)
			m.Rod(v3(cx+0.25, cy, 0.55), v3(cx+1.2, cy, 0.58), 0.07, 0.055, 8, b.roof)
			m.Rod(v3(cx+1.1, cy, 0.58), v3(cx+1.25, cy, 0.58), 0.08, 0.08, 8, b.trim)
		default:
			m.Begin(1)
			m.SetMat(MatMarble)
			m.Prism(cx, cy, 0, 0.3, 0.75, 8, b.wall)
			m.Frustum(cx, cy, 0.3, 0.5, 0.4, 0.3, 8, b.wall2)
			m.SetMat(MatMetal)
			m.Begin(3)
			m.Sphere(cx, cy, 0.95, 0.28, 10, b.roof)
			for _, y := range []float64{-0.18, -0.06, 0.06, 0.18} {
				m.Rod(v3(cx+0.1, cy+y, 1.0), v3(cx+0.5, cy+y, 1.6), 0.03, 0.025, 6, b.roof)
				m.GlowDot(hexc(0xff6040), v3(cx+0.51, cy+y, 1.62), 0.025)
			}
			b.banner(cx-0.41, cy, 0.75, 0.35, true)
		}
	}
	m.Begin(4)
	m.Glow(c.PC, v3(cx-0.3, cy+0.3, 0.12), v3(cx+0.3, cy+0.3, 0.12), v3(cx+0.3, cy+0.3, 0.2), v3(cx-0.3, cy+0.3, 0.2))
}

func rypRib(m *Mesh, x0, x1, yc, r, z0 float64, col RGB) {
	var sec [][2]float64
	for i := 0; i <= 8; i++ {
		a := math.Pi * float64(i) / 8
		sec = append(sec, [2]float64{yc + r*math.Cos(a), z0 + r*math.Sin(a)})
	}
	for i := 1; i < len(sec); i++ {
		p, q := sec[i-1], sec[i]
		m.Face(col, v3(x0, p[0], p[1]), v3(x0, q[0], q[1]), v3(x1, q[0], q[1]), v3(x1, p[0], p[1]))
	}
}

func rypArch(m *Mesh, x0, x1, yc, r, z0 float64, col RGB) {
	var sec [][2]float64
	for i := 0; i <= 8; i++ {
		a := math.Pi * float64(i) / 8
		sec = append(sec, [2]float64{yc + r*math.Cos(a), z0 + r*math.Sin(a)})
	}
	m.Loft([]float64{x0, x1}, [][][2]float64{sec, sec}, col, true)
}

func rypArchDoor(m *Mesh, x, yc, r, za float64, inner, shutter, frame RGB) {
	pts := []V3{v3(x, yc-r, 0.06), v3(x, yc+r, 0.06)}
	fr := []V3{v3(x+0.004, yc+r+0.05, 0.06), v3(x+0.004, yc+r, 0.06)}
	var out []V3
	for i := 0; i <= 8; i++ {
		a := math.Pi * float64(i) / 8
		pts = append(pts, v3(x, yc+r*math.Cos(a), za+r*math.Sin(a)))
		fr = append(fr, v3(x+0.004, yc+r*math.Cos(a), za+r*math.Sin(a)))
		out = append(out, v3(x+0.004, yc+(r+0.05)*math.Cos(a), za+(r+0.05)*math.Sin(a)))
	}
	m.Face(inner, pts...)
	m.SetMat(MatGrate)
	m.Face(shutter, v3(x+0.002, yc-r*0.9, za-0.02), v3(x+0.002, yc+r*0.9, za-0.02), v3(x+0.002, yc+r*0.8, za+r*0.55), v3(x+0.002, yc-r*0.8, za+r*0.55))
	m.SetMat(MatMetal)
	for i := 0; i < 8; i++ {
		m.Face(frame, fr[2+i], fr[3+i], out[i+1], out[i])
	}
	m.Face(frame, v3(x+0.004, yc-r-0.05, 0.06), v3(x+0.004, yc-r, 0.06), fr[10], out[8])
	m.Face(frame, fr[0], fr[1], fr[2], out[0])
}

func rypGantry(b *rypB, x, yc, hw, h float64, col RGB) {
	m := b.m
	m.Begin(3)
	for _, d := range []float64{-1, 1} {
		m.Box(x-0.05, yc+d*hw-0.05, 0.06, x+0.05, yc+d*hw+0.05, h, col.Scale(0.9), col)
	}
	m.Box(x-0.07, yc-hw-0.07, h, x+0.07, yc+hw+0.07, h+0.09, col.Scale(0.9), col)
	m.Box(x-0.06, yc-0.12, h-0.12, x+0.06, yc+0.12, h, hexc(0x3a3a3c), hexc(0x4a4a4c))
	m.Rod(v3(x, yc, h-0.12), v3(x, yc, 0.45), 0.008, 0.008, 4, hexc(0x202020))
	m.Box(x-0.05, yc-0.08, 0.38, x+0.05, yc+0.08, 0.45, col.Scale(0.8), col)
	m.GlowDot(b.glow, v3(x, yc, h+0.12), 0.035)
}

func rypFactoryCap(b *rypB, s, g float64, big bool) {
	m := b.m
	white, silver, green := hexc(0xeef0ec), hexc(0xb8c0c2), b.roof
	nv := 2
	if big {
		nv = 3
	}
	xa, xb := 0.35, s-0.5
	ya, yb := 0.3, s-1.0
	z0 := 0.33
	m.Begin(1)
	m.SetMat(MatPanel)
	px0, py0, px1, py1 := xa-0.05, ya-0.05, xb+0.05, yb+0.05
	for _, q := range [][4]float64{{px0, py0, px1, py0}, {px1, py0, px1, py1}, {px1, py1, px0, py1}, {px0, py1, px0, py0}} {
		m.Face(silver, v3(q[0], q[1], 0.06), v3(q[2], q[3], 0.06), v3(q[2], q[3], z0-0.03), v3(q[0], q[1], z0-0.03))
	}
	m.SetMat(MatMetal)
	for _, q := range [][4]float64{{px0 - 0.02, py0 - 0.02, px1 + 0.02, py0 + 0.03}, {px0 - 0.02, py1 - 0.03, px1 + 0.02, py1 + 0.02}, {px0 - 0.02, py0, px0 + 0.03, py1}, {px1 - 0.03, py0, px1 + 0.02, py1}} {
		m.Box(q[0], q[1], z0-0.05, q[2], q[3], z0, green, green)
	}
	vw := (yb - ya) / float64(nv)
	r := vw * 0.47
	for i := 0; i < nv; i++ {
		yc := ya + vw*(float64(i)+0.5)
		m.Begin(1)
		m.SetMat(MatPanel)
		rypArch(m, xa, xb, yc, r, z0, white)
		m.SetMat(MatMetal)
		m.Begin(2)
		for x := xa + 0.08; x < xb-0.2; x += 0.55 {
			rypRib(m, x, x+0.06, yc, r+0.02, z0, green)
		}
		rypRib(m, xb-0.03, xb+0.05, yc, r+0.035, z0, green)
		m.Box(xa, yc-0.035, z0+r, xb, yc+0.035, z0+r+0.03, green, green)
		m.SetMat(MatGlass)
		a0, a1 := 0.95, 1.25
		for x := xa + 0.2; x < xb-0.3; x += 0.55 {
			p := func(xx, a float64) V3 {
				return v3(xx, yc+(r+0.012)*math.Cos(a), z0+(r+0.012)*math.Sin(a))
			}
			m.Face(hexc(0x7ab8e0), p(x, a0), p(x+0.3, a0), p(x+0.3, a1), p(x, a1))
		}
		m.SetMat(MatMetal)
		m.Begin(3)
		rypArchDoor(m, xb+0.06, yc, r*0.72, z0-0.05, hexc(0x1c2224), hexc(0xa8b0b4), green.Scale(1.15))
		m.Glow(b.glow, v3(xb+0.07, yc-0.12, z0+r*0.8), v3(xb+0.07, yc+0.12, z0+r*0.8), v3(xb+0.07, yc+0.12, z0+r*0.8+0.04), v3(xb+0.07, yc-0.12, z0+r*0.8+0.04))
	}
	ax0, ax1, ay0, ay1 := xa+0.15, xb-0.25, yb+0.15, s-0.3
	ah := 0.78 * g
	m.Begin(1)
	m.SetMat(MatPanel)
	m.Box(ax0, ay0, 0.06, ax1, ay1, ah, silver.Scale(1.05), white)
	m.SetMat(MatMetal)
	m.Box(ax0-0.02, ay0-0.02, ah-0.06, ax1+0.02, ay1+0.02, ah, green, green)
	m.Begin(2)
	m.SetMat(MatGlass)
	m.Face(hexc(0x6ab0d8), v3(ax0+0.1, ay1+0.02, ah*0.52), v3(ax1-0.1, ay1+0.02, ah*0.52), v3(ax1-0.1, ay1+0.02, ah*0.78), v3(ax0+0.1, ay1+0.02, ah*0.78))
	m.Face(hexc(0x6ab0d8), v3(ax1+0.02, ay0+0.08, ah*0.52), v3(ax1+0.02, ay1-0.08, ah*0.52), v3(ax1+0.02, ay1-0.08, ah*0.78), v3(ax1+0.02, ay0+0.08, ah*0.78))
	m.SetMat(MatGrate)
	m.Face(hexc(0x5a6266), v3(ax0+0.15, ay1+0.02, 0.1), v3(ax0+0.5, ay1+0.02, 0.1), v3(ax0+0.5, ay1+0.02, ah*0.42), v3(ax0+0.15, ay1+0.02, ah*0.42))
	m.SetMat(MatMetal)
	b.dome((ax0+ax1)/2+0.2, (ay0+ay1)/2, ah, 0.26, 0.24)
	b.banner(ax1+0.03, (ay0+ay1)/2, ah-0.08, 0.42, true)
	b.chimney(ax0+0.15, (ay0+ay1)/2, ah, 0.45*g, 0.06)
	rypGantry(b, s-0.2, ya+vw*0.5, r*0.85, 0.95*g, hexc(0x8a969c))
	if big {
		b.crane(0.3, s-0.95, ah, 1.0)
		b.tank(xa+0.2, ay0-0.02, z0, 0.32, 0.18)
	}
	b.flag(s-0.25, s-0.25, 0.06, 1.0)
}

func rypFactoryHk(b *rypB, s, g float64, big bool) {
	m := b.m
	x0, y0, x1, y1 := 0.3, 0.3, s-0.4, s-0.3
	if big {
		y1 = s - 1.1
	}
	h := 0.62 * g
	b.block(x0, y0, x1, y1, 0.06, h)
	in := math.Min((h-0.06)*0.18, math.Min(x1-x0, y1-y0)*0.2)
	tx0, tx1, ty0, ty1 := x0+in+0.02, x1-in-0.02, y0+in+0.04, y1-in-0.04
	n := 3
	if big {
		n = 4
	}
	w := (tx1 - tx0) / float64(n)
	hz := 0.42 * g
	steel, beam := hexc(0x3a3a3e), hexc(0x8e1414)
	for i := 0; i < n; i++ {
		x := tx0 + float64(i)*w
		xt := x + w*0.8
		m.Begin(2)
		m.SetMat(MatPanel)
		m.Face(steel, v3(x, ty0, h), v3(x, ty1, h), v3(xt, ty1, h+hz), v3(xt, ty0, h+hz))
		m.SetMat(MatMetal)
		m.Face(steel.Scale(0.75), v3(x, ty0, h), v3(xt, ty0, h), v3(xt, ty0, h+hz))
		m.Face(steel.Scale(0.75), v3(x, ty1, h), v3(xt, ty1, h), v3(xt, ty1, h+hz))
		m.Glow(hexc(0x9a2414), v3(xt+0.003, ty0+0.03, h+0.02), v3(xt+0.003, ty1-0.03, h+0.02), v3(xt+0.003, ty1-0.03, h+hz-0.03), v3(xt+0.003, ty0+0.03, h+hz-0.03))
		m.Begin(3)
		for y := ty0 + 0.22; y < ty1-0.1; y += 0.26 {
			m.Face(hexc(0x161618), v3(xt+0.012, y-0.018, h), v3(xt+0.012, y+0.018, h), v3(xt+0.012, y+0.018, h+hz), v3(xt+0.012, y-0.018, h+hz))
		}
		m.Face(hexc(0x161618), v3(xt+0.012, ty0, h+hz*0.48), v3(xt+0.012, ty1, h+hz*0.48), v3(xt+0.012, ty1, h+hz*0.54), v3(xt+0.012, ty0, h+hz*0.54))
		m.Box(xt-0.03, ty0-0.03, h+hz-0.02, xt+0.03, ty1+0.03, h+hz+0.04, beam, beam.Scale(1.2))
	}
	ns := 3
	if big {
		ns = 4
	}
	for i := 0; i < ns; i++ {
		y := y0 + 0.25 + float64(i)*(y1-y0-0.5)/float64(ns-1)
		sh := h + (0.75+0.15*float64(i%2))*g
		b.chimney(0.2, y, 0.06, sh, 0.1)
		m.Cylinder(0.2, y, sh*0.55, 0.06, 0.115, 8, beam)
		for j := 0; j < 2; j++ {
			n0 := len(m.cur.F)
			m.Sphere(0.15-0.1*float64(j), y+0.05*float64(j), sh+0.2+0.22*float64(j), 0.12+0.05*float64(j), 6, hexc(0x2a2624))
			bdaAlpha(m, n0, 0.55-0.2*float64(j))
		}
	}
	yc, dw := (y0+y1)/2, (y1-y0)*0.3
	dh := h * 0.85
	m.Begin(2)
	m.Box(x1-0.06, yc-dw-0.1, 0.06, x1+0.12, yc+dw+0.1, dh+0.08, hexc(0x2a2a2c), hexc(0x343438))
	m.Begin(3)
	m.SetMat(MatGrate)
	m.Face(hexc(0x1a1a1c), v3(x1+0.14, yc-dw, 0.08), v3(x1+0.14, yc+dw, 0.08), v3(x1+0.14, yc+dw, dh-0.06), v3(x1+0.14, yc-dw, dh-0.06))
	m.SetMat(MatMetal)
	bdaStripes(m, v3(x1+0.145, yc-dw, dh-0.06), v3(0, 1, 0), v3(0, 0, 1), 2*dw, 0.09, 8, hexc(0xd8c020), hexc(0x141414))
	for _, d := range []float64{-1, 1} {
		bdaStripes(m, v3(x1+0.145, yc+d*(dw+0.08)-0.04, 0.08), v3(0, 0, 1), v3(0, 1, 0), dh-0.1, 0.07, 6, hexc(0xd8c020), hexc(0x141414))
		m.GlowDot(b.glow, v3(x1+0.15, yc+d*(dw+0.05), dh+0.02), 0.035)
	}
	py := y1 + 0.06
	m.Begin(3)
	m.Rod(v3(x0+0.2, py, 0.32), v3(x1-0.25, py, 0.32), 0.04, 0.04, 6, hexc(0x4a4a4e))
	for _, x := range []float64{x0 + 0.2, x1 - 0.25} {
		m.Rod(v3(x, py, 0.06), v3(x, py, 0.32), 0.04, 0.04, 6, hexc(0x4a4a4e))
	}
	b.banner((x0+x1)/2, y1-in*0.6+0.03, h-0.06, 0.42, false)
	b.corners(x0, y0, x1, y1, h-0.04)
	if big {
		fy0, fy1 := s-0.95, s-0.25
		b.block(x0+0.4, fy0, x1-0.2, fy1, 0.06, 0.45*g)
		m.Begin(2)
		fx, fyc := (x0+x1)/2+0.2, (fy0+fy1)/2
		m.Cylinder(fx, fyc, 0.45*g, 0.55*g, 0.3, 10, hexc(0x2a2a2c))
		m.Lathe(fx, fyc, 1.0*g, 0.25, [][2]float64{{0, 0.3}, {1, 0.12}}, 10, hexc(0x3a3a3c), false)
		m.Glow(hexc(0xff8020), v3(fx+0.29, fyc-0.12, 0.55*g), v3(fx+0.29, fyc+0.12, 0.55*g), v3(fx+0.29, fyc+0.1, 0.8*g), v3(fx+0.29, fyc-0.1, 0.8*g))
		b.chimney(x0+0.6, fy1-0.15, 0.45*g, 0.9*g, 0.09)
		b.chimney(x1-0.4, fy1-0.15, 0.45*g, 0.8*g, 0.09)
	}
	b.flag(s-0.25, 0.25, 0.06, 1.0)
}

func rypFactoryCor(b *rypB, s, g float64, big bool) {
	m := b.m
	marble, marble2, gold := b.wall, b.wall2, b.roof
	purple := hexc(0x5a2a80)
	m.Begin(1)
	m.SetMat(MatMarble)
	m.Box(0.2, 0.2, 0.06, s-0.2, s-0.2, 0.16, marble.Scale(0.95), marble2)
	m.SetMat(MatMetal)
	m.Box(0.19, 0.19, 0.13, s-0.19, s-0.19, 0.165, gold, gold)
	hx0, hx1, hy0, hy1 := 0.35, s-0.85, 0.35, s-0.35
	exu := 0.62 * g
	yc := (hy0 + hy1) / 2
	m.SetMat(MatMarble)
	m.Box(hx0, hy0, 0.16, hx1, hy1, exu, marble, marble2)
	m.SetMat(MatMetal)
	m.Box(hx0-0.012, hy0-0.012, exu-0.15, hx1+0.012, hy1+0.012, exu-0.08, purple, purple)
	m.Box(hx0-0.035, hy0-0.035, exu-0.05, hx1+0.035, hy1+0.035, exu, gold, gold)
	r := (hy1 - hy0) / 2 * 0.9
	m.Begin(2)
	m.SetMat(MatMarble)
	rypArch(m, hx0+0.03, hx1-0.03, yc, r, exu, marble2)
	m.SetMat(MatMetal)
	for x := hx0 + 0.12; x < hx1-0.1; x += 0.45 {
		rypArch(m, x, x+0.05, yc, r+0.015, exu, gold)
	}
	m.Box(hx0+0.03, yc-0.03, exu+r-0.01, hx1-0.03, yc+0.03, exu+r+0.025, gold, gold)
	m.Begin(3)
	dx := hx0 + 0.45
	m.Cylinder(dx, yc, exu+r*0.6, r*0.5+0.12, 0.3, 12, marble2)
	m.Cylinder(dx, yc, exu+r*1.1+0.1, 0.04, 0.32, 12, gold)
	m.Dome(dx, yc, exu+r*1.1+0.14, 0.3, 0.3, 12, gold)
	m.Rod(v3(dx, yc, exu+r*1.1+0.44), v3(dx, yc, exu+r*1.1+0.66), 0.02, 0.005, 4, gold)
	m.Begin(2)
	for x := hx0 + 0.3; x < hx1-0.15; x += 0.45 {
		m.Face(gold, v3(x-0.09, hy1+0.015, 0.24), v3(x+0.09, hy1+0.015, 0.24), v3(x+0.09, hy1+0.015, exu-0.22), v3(x, hy1+0.015, exu-0.17), v3(x-0.09, hy1+0.015, exu-0.22))
	}
	m.Begin(3)
	for x := hx0 + 0.3; x < hx1-0.15; x += 0.45 {
		m.Face(hexc(0x2a2438), v3(x-0.06, hy1+0.025, 0.27), v3(x+0.06, hy1+0.025, 0.27), v3(x+0.06, hy1+0.025, exu-0.24), v3(x, hy1+0.025, exu-0.2), v3(x-0.06, hy1+0.025, exu-0.24))
	}
	px0, px1 := hx1, s-0.28
	py0, py1 := hy0+0.12, hy1-0.12
	colH := exu + 0.12
	m.Begin(1)
	m.SetMat(MatMarble)
	m.Box(px0, py0, 0.16, px1, py1, 0.21, marble2, marble2)
	m.SetMat(MatMetal)
	m.Begin(2)
	nc := 4
	if big {
		nc = 5
	}
	for i := 0; i < nc; i++ {
		y := py0 + 0.08 + float64(i)*(py1-py0-0.16)/float64(nc-1)
		x := px1 - 0.09
		m.Cylinder(x, y, 0.21, 0.04, 0.075, 8, gold)
		m.SetMat(MatMarble)
		m.Cylinder(x, y, 0.25, colH-0.1, 0.055, 8, marble2)
		m.SetMat(MatMetal)
		m.Cylinder(x, y, 0.15+colH, 0.06, 0.08, 8, gold)
	}
	ez := 0.21 + colH
	m.SetMat(MatMarble)
	m.Box(px0-0.02, py0, ez, px1+0.02, py1, ez+0.13, marble2, marble2)
	m.SetMat(MatMetal)
	m.Box(px1+0.02, py0-0.01, ez+0.03, px1+0.035, py1+0.01, ez+0.08, gold, gold)
	tz := ez + 0.13
	pk := tz + (py1-py0)*0.28
	m.Face(marble2, v3(px1+0.02, py0, tz), v3(px1+0.02, py1, tz), v3(px1+0.02, yc, pk))
	for _, d := range []float64{-1, 1} {
		ye := ternF(d < 0, py0-0.03, py1+0.03)
		m.Face(gold, v3(px0, ye, tz), v3(px1+0.04, ye, tz), v3(px1+0.04, yc, pk+0.03), v3(px0, yc, pk+0.03))
	}
	m.Begin(3)
	m.Face(purple, v3(px1+0.035, py0+0.1, tz+0.02), v3(px1+0.035, py1-0.1, tz+0.02), v3(px1+0.035, yc, pk-0.06))
	rypMark(m, rypLionP2, v3(px1+0.04, yc, tz+(pk-tz)*0.38), v3(1, 0, 0), v3(0, 1, 0), (pk-tz)*0.55)
	m.Begin(3)
	rypArchDoor(m, hx1+0.02, yc, (py1-py0)*0.22, 0.42*g, hexc(0x2a2018), hexc(0xb8a070), gold)
	for _, x := range []float64{hx0 + 0.52, hx1 - 0.3} {
		m.Begin(3)
		m.SetMat(MatCloth)
		bw := 0.13
		m.Face(purple, v3(x-bw, hy1+0.035, exu-0.1), v3(x+bw, hy1+0.035, exu-0.1), v3(x+bw, hy1+0.035, 0.3), v3(x, hy1+0.035, 0.22), v3(x-bw, hy1+0.035, 0.3))
		m.SetMat(MatMetal)
		rypMark(m, rypLionP2, v3(x, hy1+0.04, exu-0.3), v3(0, 1, 0), v3(1, 0, 0), 0.2)
	}
	if big {
		for _, y := range []float64{0.3, s - 0.3} {
			m.Begin(3)
			m.SetMat(MatMarble)
			m.Box(s-0.42, y-0.1, 0.16, s-0.22, y+0.1, 0.24, marble2, marble2)
			m.SetMat(MatMetal)
			m.Lathe(s-0.32, y, 0.24, 1.3*g, [][2]float64{{0, 0.07}, {0.9, 0.05}, {1, 0}}, 4, marble2, false)
			m.Lathe(s-0.32, y, 0.24+1.17*g, 0.13*g, [][2]float64{{0, 0.052}, {1, 0}}, 4, gold, false)
		}
	}
	b.flag(0.3, s-0.3, exu, 0.9)
}

func rypRepairPad(b *rypB, s, g float64) {
	m := b.m
	b.plinth(0.08, 0.08, s-0.08, s-0.08, 0.05)
	cx, cy := s-1.2, s/2+0.05
	switch b.st {
	case 0:
		green, silver := b.roof, hexc(0xb8c0c2)
		b.pad(cx, cy, 1.0, green)
		m.Begin(1)
		m.Lathe(cx, cy, 0.09, 0.06, [][2]float64{{0, 0.42}, {1, 0.4}}, 16, silver, true)
		n0 := len(m.cur.F)
		m.LatheAxis(v3(cx, cy, 0.15), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.41}, {1, 0.41}}, 16, b.glow, false)
		bdaGlowFrom(m, n0)
		m.SetMat(MatFlat)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			p := v3(cx+math.Cos(a)*0.66, cy+math.Sin(a)*0.66, 0.094)
			u := v3(math.Cos(a), math.Sin(a), 0)
			t := v3(-u.Y, u.X, 0)
			m.Face(hexc(0xf0f0e8), p.Add(u.Mul(0.12)), p.Add(t.Mul(0.12)), p.Add(u.Mul(-0.02)), p.Add(t.Mul(-0.12)))
		}
		m.SetMat(MatMetal)
		for _, d := range []float64{-1, 1} {
			base := v3(cx, cy+d*1.15, 0.05)
			m.Begin(2)
			m.Cylinder(base.X, base.Y, 0.05, 0.3, 0.13, 10, silver)
			sh := base.Add(v3(0, 0, 0.42))
			m.Sphere(sh.X, sh.Y, sh.Z, 0.09, 8, green)
			el := sh.Add(v3(0.1, -d*0.35, 0.45*g))
			tl := v3(cx+0.1, cy+d*0.25, 0.5)
			m.Rod(sh, el, 0.06, 0.05, 8, silver)
			m.Sphere(el.X, el.Y, el.Z, 0.07, 8, green)
			m.Rod(el, tl, 0.05, 0.035, 8, silver)
			m.Box(tl.X-0.06, tl.Y-0.06, tl.Z-0.12, tl.X+0.06, tl.Y+0.06, tl.Z, hexc(0x5a6266), green)
			m.GlowDot(hexc(0x9ad8ff), tl.Add(v3(0, 0, -0.16)), 0.04)
		}
		m.Begin(1)
		m.SetMat(MatPanel)
		m.Box(0.25, 0.25, 0.05, 0.95, 1.05, 0.62*g, silver, hexc(0xd9dedc))
		m.SetMat(MatMetal)
		m.Box(0.23, 0.23, 0.62*g-0.05, 0.97, 1.07, 0.62*g, green, green)
		m.Begin(2)
		m.SetMat(MatGlass)
		m.Face(hexc(0x6ab0d8), v3(0.97, 0.35, 0.34*g), v3(0.97, 0.95, 0.34*g), v3(0.97, 0.95, 0.52*g), v3(0.97, 0.35, 0.52*g))
		m.Face(hexc(0x6ab0d8), v3(0.35, 1.07, 0.34*g), v3(0.85, 1.07, 0.34*g), v3(0.85, 1.07, 0.52*g), v3(0.35, 1.07, 0.52*g))
		m.SetMat(MatMetal)
		b.dome(0.6, 0.65, 0.62*g, 0.25, 0.22)
		for _, y := range []float64{0.3, s - 0.3} {
			m.Begin(3)
			m.Rod(v3(s-0.3, y, 0.05), v3(s-0.3, y, 1.0*g), 0.025, 0.02, 6, silver)
			m.Box(s-0.36, y-0.08, 1.0*g, s-0.24, y+0.08, 1.0*g+0.06, silver, green)
			m.GlowDot(hexc(0xf0f0d0), v3(s-0.3, y, 1.0*g-0.02), 0.04)
		}
		b.banner(0.98, 0.65, 0.5*g, 0.35, true)
		b.flag(0.3, s-0.3, 0.05, 1.0)
	case 1:
		blk := hexc(0x2a2a2c)
		m.Begin(1)
		m.SetMat(MatPanel)
		m.Box(cx-1.0, cy-1.05, 0.05, cx+0.95, cy+1.05, 0.12, blk, hexc(0x323236))
		m.SetMat(MatMetal)
		m.Begin(2)
		n0 := len(m.cur.F)
		m.LatheAxis(v3(cx, cy, 0.125), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.72}, {1, 0.72}}, 16, b.glow, false)
		m.LatheAxis(v3(cx, cy, 0.125), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.45}, {1, 0.45}}, 16, hexc(0x8e1414), false)
		bdaGlowFrom(m, n0)
		bdaStripes(m, v3(cx+0.955, cy-1.05, 0.05), v3(0, 1, 0), v3(0, 0, 1), 2.1, 0.07, 14, hexc(0xd8c020), hexc(0x141414))
		bdaStripes(m, v3(cx-1.0, cy+1.055, 0.05), v3(1, 0, 0), v3(0, 0, 1), 1.95, 0.07, 13, hexc(0xd8c020), hexc(0x141414))
		m.Begin(3)
		gh := 1.15 * g
		for _, y := range []float64{cy - 1.1, cy + 1.1} {
			b.trunc(cx-0.12, y-0.12, cx+0.12, y+0.12, 0.05, gh, 0.03, hexc(0x2a2a2c), hexc(0x3a3a3c))
		}
		m.Box(cx-0.1, cy-1.15, gh, cx+0.1, cy+1.15, gh+0.14, hexc(0x8e1414), hexc(0xa01818))
		m.Box(cx-0.13, cy+0.1, gh-0.1, cx+0.13, cy+0.4, gh, hexc(0x3a3a3c), hexc(0x4a4a4c))
		hd := v3(cx+0.05, cy+0.25, 0.42)
		m.Rod(v3(cx, cy+0.25, gh-0.1), hd, 0.035, 0.03, 6, hexc(0x4a4a4e))
		m.Rod(hd, hd.Add(v3(0.2, -0.15, -0.12)), 0.025, 0.02, 6, hexc(0x4a4a4e))
		for i := 0; i < 3; i++ {
			m.GlowDot(hexc(0xffb040), hd.Add(v3(0.22+0.04*float64(i), -0.17+0.03*float64(i%2), -0.15-0.03*float64(i))), 0.03-0.006*float64(i))
		}
		for i := 0; i < 5; i++ {
			x, y := 0.35+float64(i%3)*0.2, s-0.35-float64(i/3)*0.2
			m.Cylinder(x, y, 0.05, 0.22, 0.08, 8, ternRGB(i%2 == 0, hexc(0x8e1414), hexc(0x3a3a3c)))
		}
		m.Box(0.25, 1.35, 0.05, 0.4, 2.0, 0.5, hexc(0x2a2a2c), hexc(0x3a3a3c))
		for _, z := range []float64{0.2, 0.35} {
			m.Box(0.4, 1.38, z, 0.46, 1.97, z+0.03, hexc(0x5a5d62), hexc(0x5a5d62))
		}
		h2 := v3(cx+0.05, cy-0.35, 0.45)
		m.Box(cx-0.13, cy-0.5, gh-0.1, cx+0.13, cy-0.2, gh, hexc(0x3a3a3c), hexc(0x4a4a4c))
		m.Rod(v3(cx, cy-0.35, gh-0.1), h2, 0.035, 0.03, 6, hexc(0x4a4a4e))
		m.Rod(h2, h2.Add(v3(0.18, 0.12, -0.12)), 0.025, 0.02, 6, hexc(0x4a4a4e))
		m.GlowDot(hexc(0xffb040), h2.Add(v3(0.2, 0.14, -0.15)), 0.028)
		b.block(0.22, 0.22, 1.0, 1.1, 0.05, 0.6*g)
		m.Begin(3)
		m.Glow(b.glow, v3(0.96, 0.4, 0.42*g), v3(0.96, 0.92, 0.42*g), v3(0.96, 0.92, 0.47*g), v3(0.96, 0.4, 0.47*g))
		b.chimney(0.4, 0.4, 0.6*g, 0.45, 0.07)
		b.corners(0.22, 0.22, 1.0, 1.1, 0.55*g)
		b.banner(0.6, 1.08, 0.55*g, 0.36, false)
		b.flag(0.3, s-0.3, 0.05, 1.0)
	default:
		marble, marble2, gold := b.wall, b.wall2, b.roof
		purple := hexc(0x5a2a80)
		m.Begin(1)
		m.SetMat(MatMarble)
		m.Lathe(cx, cy, 0.05, 0.08, [][2]float64{{0, 1.02}, {1, 0.98}}, 8, marble2, true)
		m.SetMat(MatMetal)
		m.LatheAxis(v3(cx, cy, 0.13), v3(0, 0, 1), 0.012, [][2]float64{{0, 0.86}, {1, 0.86}}, 8, gold, false)
		m.Lathe(cx, cy, 0.13, 0.008, [][2]float64{{0, 0.6}, {1, 0.6}}, 16, purple, true)
		m.LatheAxis(v3(cx, cy, 0.135), v3(0, 0, 1), 0.01, [][2]float64{{0, 0.3}, {1, 0.3}}, 12, gold, false)
		fx0, fx1, fy0, fy1 := 0.22, 0.95, 0.22, s-0.75
		fh := 0.62 * g
		m.SetMat(MatMarble)
		m.Box(fx0, fy0, 0.05, fx1, fy1, fh, marble, marble2)
		m.SetMat(MatMetal)
		m.Box(fx0-0.01, fy0-0.01, fh-0.14, fx1+0.01, fy1+0.01, fh-0.08, purple, purple)
		m.Box(fx0-0.03, fy0-0.03, fh-0.05, fx1+0.03, fy1+0.03, fh, gold, gold)
		m.Begin(3)
		m.SetMat(MatGrate)
		m.Face(hexc(0x4a4030), v3(fx1+0.02, fy0+0.4, 0.06), v3(fx1+0.02, fy1-0.4, 0.06), v3(fx1+0.02, fy1-0.4, 0.38*g), v3(fx1+0.02, fy0+0.4, 0.38*g))
		m.SetMat(MatMetal)
		m.Face(gold, v3(fx1+0.025, fy0+0.36, 0.38*g), v3(fx1+0.025, fy1-0.36, 0.38*g), v3(fx1+0.025, fy1-0.36, 0.42*g), v3(fx1+0.025, fy0+0.36, 0.42*g))
		for i, y := range []float64{s - 0.55, s - 0.25} {
			x := 0.4 + 0.35*float64(i)
			m.Begin(2)
			m.SetMat(MatMarble)
			m.Cylinder(x, y, 0.05, 0.85*g, 0.16, 10, marble2)
			m.SetMat(MatMetal)
			for _, z := range []float64{0.3, 0.6} {
				m.Cylinder(x, y, z*g, 0.04, 0.165, 10, gold)
			}
			m.Dome(x, y, 0.85*g+0.05, 0.16, 0.12, 10, gold)
		}
		m.Begin(3)
		m.Rod(v3(0.75, s-0.4, 0.85*g), v3(cx-0.3, s-0.4, 0.95*g), 0.03, 0.03, 5, gold)
		b.crane(1.3, 0.25, 0.05, 0.9)
		m.Begin(3)
		m.SetMat(MatCloth)
		m.Face(purple, v3(fx1+0.03, 0.42, fh-0.06), v3(fx1+0.03, 0.72, fh-0.06), v3(fx1+0.03, 0.72, 0.15), v3(fx1+0.03, 0.57, 0.08), v3(fx1+0.03, 0.42, 0.15))
		m.SetMat(MatMetal)
		rypMark(m, rypLionP2, v3(fx1+0.035, 0.57, fh-0.25), v3(1, 0, 0), v3(0, 1, 0), 0.22)
		b.flag(0.3, 0.3, fh, 0.8)
	}
}

func dwcaOSaw(m *Mesh, P fwaBP, c, nrm V3, r float64) {
	old := m.SetMat(MatMetal)
	f := FrameAlong(c, c.Add(nrm), v3(0, 0, 1))
	m.LatheAxis(c.Sub(nrm.Mul(.004)), nrm, .008, [][2]float64{{0, r}, {1, r}}, 16, hexc(0x9a9da5), true)
	for i := 0; i < 16; i++ {
		a := float64(i) / 16 * 2 * math.Pi
		d0 := f.Y.Mul(math.Cos(a)).Add(f.Z.Mul(math.Sin(a)))
		d1 := f.Y.Mul(math.Cos(a + .3)).Add(f.Z.Mul(math.Sin(a + .3)))
		p0, p1 := c.Add(d0.Mul(r*.98)), c.Add(d1.Mul(r*.98))
		tip := c.Add(d0.Mul(r * 1.16))
		m.Face(hexc(0xc8cbd3), p0.Add(nrm.Mul(.0045)), tip.Add(nrm.Mul(.0045)), p1.Add(nrm.Mul(.0045)))
		m.Face(hexc(0xb8bbc3), p1.Sub(nrm.Mul(.0045)), tip.Sub(nrm.Mul(.0045)), p0.Sub(nrm.Mul(.0045)))
	}
	m.LatheAxis(c.Sub(nrm.Mul(.03)), nrm, .06, [][2]float64{{0, r * .12}, {.3, r * .2}, {.7, r * .2}, {1, r * .12}}, 10, P.iron, true)
	m.SetMat(MatFlat)
	for i := 0; i < 3; i++ {
		a := float64(i)*2.1 + .4
		d := f.Y.Mul(math.Cos(a)).Add(f.Z.Mul(math.Sin(a)))
		e := f.Y.Mul(-math.Sin(a)).Add(f.Z.Mul(math.Cos(a)))
		q := c.Add(d.Mul(r * .6)).Add(nrm.Mul(.0055))
		m.Face(P.red, q.Add(e.Mul(-r*.12)), q.Add(e.Mul(r*.12)), q.Add(e.Mul(r*.1)).Add(d.Mul(r*.2)), q.Add(e.Mul(-r*.1)).Add(d.Mul(r*.2)))
	}
	m.SetMat(MatLog)
	for _, s := range []float64{-1, 1} {
		o := nrm.Mul(s * .045)
		top := c.Add(o).Add(v3(0, 0, r*.05))
		g := v3(c.X, c.Y, 0).Add(o)
		fwaBeam(m, g.Add(f.Y.Mul(r*.9)), top, .012, P.timber)
		fwaBeam(m, g.Add(f.Y.Mul(-r*.9)), top, .012, P.timber)
		fwaBeam(m, g.Add(f.Y.Mul(r*.55)).Add(v3(0, 0, c.Z*.4)), g.Add(f.Y.Mul(-r*.55)).Add(v3(0, 0, c.Z*.4)), .007, P.wood)
	}
	m.SetMat(MatMetal)
	fwaBeam(m, c.Add(nrm.Mul(-.06)), c.Add(nrm.Mul(.06)), .009, P.iron)
	m.SetMat(old)
}

func dwcaOLogs(m *Mesh, P fwaBP, x, y, l, r float64, n, ax int) {
	old := m.SetMat(MatLog)
	dir, side := v3(1, 0, 0), v3(0, 1, 0)
	if ax == 1 {
		dir, side = v3(0, 1, 0), v3(1, 0, 0)
	}
	for row := 0; row < n; row++ {
		for i := 0; i < n-row; i++ {
			u := (float64(i) - float64(n-row-1)/2) * r * 2.02
			c := v3(x, y, 0).Add(side.Mul(u)).Add(v3(0, 0, r+float64(row)*r*1.72))
			col := hexc(0x7a5230).Scale(.9 + .1*float64((i+row)%3)/2)
			m.LatheAxis(c.Sub(dir.Mul(l/2)), dir, l, [][2]float64{{0, r}, {1, r * .96}}, 8, col, true)
			m.SetMat(MatFlat)
			m.LatheAxis(c.Add(dir.Mul(l/2+.0005)), dir, .001, [][2]float64{{0, r * .8}, {1, r * .8}}, 8, hexc(0xc89a60), true)
			m.LatheAxis(c.Add(dir.Mul(l/2+.0012)), dir, .001, [][2]float64{{0, r * .3}, {1, r * .3}}, 6, hexc(0x9a6a3a), true)
			m.SetMat(MatLog)
		}
	}
	for _, s := range []float64{-1, 1} {
		p := v3(x, y, 0).Add(side.Mul(s * (float64(n)*r + .012)))
		fwaBeam(m, p, p.Add(v3(0, 0, r*2.2)), .006, P.timber)
	}
	m.SetMat(old)
}

func dwcaOCrane(m *Mesh, P fwaBP, x, y, h, yaw, l float64, log bool) {
	old := m.SetMat(MatLog)
	d := v3(math.Cos(yaw), math.Sin(yaw), 0)
	sd := v3(-d.Y, d.X, 0)
	base := v3(x, y, 0)
	for _, s := range []float64{-1, 1} {
		fwaBeam(m, base.Add(sd.Mul(s*.04)).Add(d.Mul(-.03)), base.Add(v3(0, 0, h)), .011, P.timber)
	}
	fwaBeam(m, base.Add(d.Mul(-.07)), base.Add(v3(0, 0, h*.9)), .009, P.timber)
	top := base.Add(v3(0, 0, h))
	tip := top.Add(d.Mul(l)).Add(v3(0, 0, .03))
	fwaBeam(m, top.Add(d.Mul(-.05)), tip, .009, P.wood)
	fwaBeam(m, base.Add(v3(0, 0, h*.55)), lerp3(top, tip, .55), .006, P.wood)
	m.SetMat(MatMetal)
	m.LatheAxis(tip.Sub(sd.Mul(.008)), sd, .016, [][2]float64{{0, .016}, {1, .016}}, 8, P.iron, true)
	m.LatheAxis(base.Add(v3(0, 0, h*.35)).Sub(sd.Mul(.03)), sd, .06, [][2]float64{{0, .02}, {1, .02}}, 8, P.timber, true)
	m.SetMat(MatFlat)
	hang := tip.Add(v3(0, 0, -h*.55))
	fwaBeam(m, tip, hang, .0025, hexc(0xb8a070))
	fwaBeam(m, top.Add(d.Mul(-.05)), base.Add(v3(0, 0, h*.35)), .0025, hexc(0xb8a070))
	if log {
		m.SetMat(MatLog)
		m.LatheAxis(hang.Add(v3(0, 0, -.025)).Sub(sd.Mul(.09)), sd, .18, [][2]float64{{0, .024}, {1, .022}}, 8, hexc(0x7a5230), true)
	} else {
		m.SetMat(MatRock)
		m.Lathe(hang.X, hang.Y, hang.Z-.06, .06, [][2]float64{{0, .02}, {.5, .035}, {1, .015}}, 6, hexc(0x6a665e), true)
	}
	m.SetMat(old)
}

func dwcaOMine(m *Mesh, P fwaBP, x, y, r, h float64) {
	old := m.SetMat(MatRock)
	m.Lathe(x, y, 0, h, [][2]float64{{0, r}, {.25, r * .92}, {.6, r * .62}, {.85, r * .32}, {1, r * .1}}, 11, hexc(0x6e665a), true)
	for i := 0; i < 9; i++ {
		a := float64(i)/9*2*math.Pi + .3
		if math.Cos(a) > .75 {
			continue
		}
		t := .2 + .25*float64(i%3)
		rr := r * (1 - t*.8)
		q := r * (.16 + .05*float64(i%2))
		m.Lathe(x+math.Cos(a)*rr, y+math.Sin(a)*rr, h*t-q*.4, q*1.2, [][2]float64{{0, q}, {.5, q * .9}, {1, q * .25}}, 5, hexc(0x7a7264).Scale(.9+.1*float64(i%3)), true)
	}
	m.SetMat(MatLeaf)
	m.Lathe(x-r*.1, y, h*.88, h*.1, [][2]float64{{0, r * .26}, {1, r * .1}}, 7, hexc(0x4e5a2e), true)
	px := x + r*.78
	pz := h * .02
	fr := Frame{v3(px, y, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	m.SetMat(MatRock)
	fwaBx(m, fr, -.1, .1, -.12, .02, pz, pz+.2, .02, hexc(0x6e665a))
	m.SetMat(MatFlat)
	m.Face(hexc(0x0c0a08), fr.P(-.06, .0215, pz), fr.P(.06, .0215, pz), fr.P(.055, .0215, pz+.15), fr.P(-.055, .0215, pz+.15))
	m.Glow(hexc(0xff9a40), fr.P(-.02, .0218, pz+.02), fr.P(.02, .0218, pz+.02), fr.P(.02, .0218, pz+.05), fr.P(-.02, .0218, pz+.05))
	m.SetMat(MatLog)
	for _, s := range []float64{-1, 1} {
		fwaBeam(m, fr.P(s*.07, .035, 0), fr.P(s*.065, .035, pz+.17), .014, P.timber)
		fwaBeam(m, fr.P(s*.07, .035, .02), fr.P(s*.07, -.02, .02), .01, P.timber)
	}
	fwaBeam(m, fr.P(-.1, .04, pz+.17), fr.P(.1, .04, pz+.17), .014, P.timber)
	fwaBeam(m, fr.P(-.09, .03, pz+.2), fr.P(.09, .03, pz+.2), .01, P.wood)
	fwaOSkull(m, P, fr.P(0, .06, pz+.2), fr, .016)
	m.SetMat(MatMetal)
	fwaBeam(m, fr.P(.085, .05, pz+.16), fr.P(.085, .05, pz+.12), .002, P.iron)
	m.GlowDot(hexc(0xffc060), fr.P(.085, .05, pz+.11), .012)
	m.SetMat(MatLog)
	x0, x1 := px+.03, math.Min(.47, px+.3)
	for xx := x0; xx < x1; xx += .035 {
		fwaBx(m, WorldFrame(), xx, xx+.016, y-.04, y+.04, 0, .008, 0, P.timber)
	}
	m.SetMat(MatMetal)
	for _, s := range []float64{-1, 1} {
		fwaBx(m, WorldFrame(), x0, x1, y+s*.026-.003, y+s*.026+.003, .008, .014, 0, P.iron.Scale(1.2))
	}
	m.SetMat(old)
}

func dwcaOCart(m *Mesh, P fwaBP, x, y, z float64, ore RGB) {
	old := m.SetMat(MatPlank)
	f := Frame{v3(x, y, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	m.Extrude(Frame{v3(x, y, z+.025), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, [][2]float64{{-.05, 0}, {.05, 0}, {.065, .055}, {-.065, .055}}, -.04, .04, .004, P.wood, P.wood.Scale(1.1))
	m.SetMat(MatMetal)
	fwaBx(m, f, -.066, .066, -.042, .042, .072, .08, 0, P.iron)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			m.LatheAxis(v3(x+sx*.035, y+sy*.042-.005*sy, z+.022), v3(0, sy, 0), .01, [][2]float64{{0, .022}, {1, .022}}, 8, P.iron.Scale(.8), true)
		}
	}
	m.SetMat(MatRock)
	for i := 0; i < 4; i++ {
		m.Lathe(x-.03+float64(i%2)*.05, y-.015+float64(i/2)*.03, z+.075, .03, [][2]float64{{0, .022}, {1, .006}}, 5, ternRGB(i%2 == 0, ore, hexc(0x6a645a)), true)
	}
	m.SetMat(old)
}

func dwcaORibs(m *Mesh, P fwaBP, x, y, z, r, h float64, n int) {
	old := m.SetMat(MatFlat)
	for i := 0; i < n; i++ {
		a := (float64(i) + .5) / float64(n) * math.Pi
		d := v3(math.Cos(a), math.Sin(a), 0)
		for _, s := range []float64{-1, 1} {
			b := v3(x, y, z).Add(d.Mul(s * r))
			t := v3(x, y, z+h).Add(d.Mul(s * r * .12))
			fwaSpike(m, b, t, d.Mul(s*r*.55).Add(v3(0, 0, h*.1)), .022, P.bone.Scale(.96+.04*float64(i%2)))
		}
	}
	for i := 0; i < 5; i++ {
		u := (float64(i) - 2) * r * .3
		m.BevelBox(WorldFrame().At(x+u*.2, y+u, z+h+.01), .022, .02, .016, .007, P.bone, P.bone.Scale(1.05))
	}
	m.SetMat(old)
}

func dwcaOFurnace(m *Mesh, P fwaBP, x, y, r, h float64) {
	old := m.SetMat(MatStone)
	m.Lathe(x, y, 0, h, [][2]float64{{0, r * 1.25}, {.2, r * 1.1}, {.55, r * .8}, {1, r * .62}}, 10, P.stoneD, true)
	m.SetMat(MatFlat)
	for t := .1; t < .95; t += .09 {
		rr := r * (1.25 - .7*t)
		if t > .2 {
			rr = r * (1.1 - (t-.2)/.35*.3)
			if t > .55 {
				rr = r * (.8 - (t-.55)/.45*.18)
			}
		}
		m.Lathe(x, y, h*t, .004, [][2]float64{{0, rr * 1.01}, {1, rr * 1.01}}, 10, P.stoneD.Scale(.72), false)
	}
	m.SetMat(MatMetal)
	m.Lathe(x, y, h*.45, .014, [][2]float64{{0, r * .9}, {1, r * .88}}, 10, P.iron, false)
	m.Lathe(x, y, h, .03, [][2]float64{{0, r * .7}, {1, r * .74}}, 10, P.iron, true)
	m.SetMat(MatFlat)
	m.Lathe(x, y, h+.03, .002, [][2]float64{{0, r * .55}, {1, r * .55}}, 10, hexc(0x140c08), true)
	m.GlowDot(hexc(0xffa040), v3(x, y, h+.04), r*.35)
	mx := x + r*1.12
	m.Face(hexc(0x140c08), v3(mx, y-r*.5, .02), v3(mx, y+r*.5, .02), v3(mx-.01, y+r*.4, r*.9), v3(mx-.01, y, r*1.15), v3(mx-.01, y-r*.4, r*.9))
	m.Glow(hexc(0xff7a20), v3(mx+.002, y-r*.42, .025), v3(mx+.002, y+r*.42, .025), v3(mx+.001, y+r*.3, r*.5), v3(mx+.001, y-r*.3, r*.5))
	m.SetMat(MatCut)
	m.Extrude(Frame{v3(mx, y, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, [][2]float64{{-r * .62, 0}, {-r * .5, 0}, {-r * .5, r * .9}, {0, r * 1.2}, {r * .5, r * .9}, {r * .5, 0}, {r * .62, 0}, {r * .62, r * .96}, {0, r * 1.34}, {-r * .62, r * .96}}, -.006, .012, .002, P.stoneL, P.stoneL.Scale(1.05))
	m.SetMat(old)
}

func dwcaOBellows(m *Mesh, P fwaBP, x, y, yaw float64) {
	old := m.SetMat(MatPlank)
	f := Frame{v3(x, y, .03), v3(math.Cos(yaw), math.Sin(yaw), 0), v3(-math.Sin(yaw), math.Cos(yaw), 0), v3(0, 0, 1)}
	pr := [][2]float64{{-.06, 0}, {.04, 0}, {.07, .006}, {.04, .012}, {-.06, .012}}
	m.Extrude(f, pr, -.035, .035, .002, P.wood, P.wood)
	m.SetMat(MatCloth)
	m.Extrude(f.At(0, 0, .012), [][2]float64{{-.06, 0}, {.05, 0}, {-.06, .04}}, -.03, .03, .002, P.hide.Scale(.7), P.hide.Scale(.8))
	m.SetMat(MatPlank)
	m.Extrude(Frame{f.P(0, 0, .012), f.X, f.Y, f.Z}, [][2]float64{{-.062, .038}, {.05, -.002}, {.054, .006}, {-.06, .048}}, -.035, .035, .002, P.wood.Scale(1.1), P.wood)
	m.SetMat(MatMetal)
	fwaBeam(m, f.P(.06, 0, .006), f.P(.12, 0, .006), .006, P.iron)
	m.SetMat(MatLog)
	fwaBeam(m, f.P(-.06, 0, .05), f.P(-.12, 0, .09), .005, P.timber)
	m.SetMat(old)
}

func dwcaOAnvil(m *Mesh, P fwaBP, x, y, yaw float64) {
	old := m.SetMat(MatLog)
	m.Lathe(x, y, 0, .045, [][2]float64{{0, .042}, {.2, .038}, {1, .036}}, 8, P.timber, true)
	m.SetMat(MatMetal)
	g := Frame{v3(x, y, .045), v3(math.Cos(yaw), math.Sin(yaw), 0), v3(-math.Sin(yaw), math.Cos(yaw), 0), v3(0, 0, 1)}
	m.Extrude(g, [][2]float64{{-.03, 0}, {.03, 0}, {.018, .02}, {.018, .035}, {.065, .042}, {.04, .055}, {-.045, .055}, {-.045, .042}, {-.018, .035}, {-.018, .02}}, -.018, .018, .003, hexc(0x3a3d45), hexc(0x5a5d65))
	m.SetMat(MatFlat)
	m.GlowDot(hexc(0xff9030), g.P(.01, 0, .058), .008)
	m.SetMat(old)
}

func dwcaOTrough(m *Mesh, P fwaBP, x, y, l, w float64, water RGB) {
	old := m.SetMat(MatPlank)
	f := WorldFrame()
	fwaBx(m, f, x-l, x+l, y-w, y+w, .012, .05, .003, P.wood)
	m.SetMat(MatFlat)
	m.Face(water, v3(x-l+.006, y-w+.006, .051), v3(x+l-.006, y-w+.006, .051), v3(x+l-.006, y+w-.006, .051), v3(x-l+.006, y+w-.006, .051))
	m.SetMat(MatMetal)
	for _, t := range []float64{-.6, .6} {
		fwaBx(m, f, x+t*l-.004, x+t*l+.004, y-w-.002, y+w+.002, .012, .052, 0, P.iron)
	}
	m.SetMat(MatLog)
	for _, s := range []float64{-1, 1} {
		fwaBx(m, f, x+s*l*.75-.01, x+s*l*.75+.01, y-w-.006, y+w+.006, 0, .014, 0, P.timber)
	}
	m.SetMat(old)
}

func dwcaODummy(m *Mesh, P fwaBP, x, y, h float64) {
	old := m.SetMat(MatLog)
	fwaBeam(m, v3(x, y, 0), v3(x, y, h), .008, P.timber)
	fwaBeam(m, v3(x, y-h*.32, h*.72), v3(x, y+h*.32, h*.72), .007, P.timber)
	m.SetMat(MatThatch)
	m.Lathe(x, y, h*.35, h*.45, [][2]float64{{0, h * .07}, {.3, h * .13}, {.8, h * .12}, {1, h * .07}}, 8, hexc(0xb8964a), true)
	m.SetMat(MatCloth)
	m.Lathe(x, y, h*.82, h*.2, [][2]float64{{0, h * .05}, {.4, h * .1}, {1, h * .04}}, 8, P.hide, true)
	m.SetMat(MatFlat)
	m.Face(P.red, v3(x+h*.125, y-h*.05, h*.6), v3(x+h*.125, y+h*.05, h*.6), v3(x+h*.125, y, h*.52))
	m.SetMat(MatPlank)
	for i := 0; i < 2; i++ {
		p := v3(x+h*.12, y-h*.04+float64(i)*h*.08, h*.55+float64(i)*h*.1)
		fwaBeam(m, p, p.Add(v3(h*.16, 0, h*.03)), .0025, P.timber)
	}
	m.SetMat(MatThatch)
	for _, s := range []float64{-1, 1} {
		m.Lathe(x, y+s*h*.32, h*.66, h*.08, [][2]float64{{0, h * .03}, {.5, h * .05}, {1, h * .02}}, 6, hexc(0xa8863a), true)
	}
	m.SetMat(old)
}

func dwcaODrum(m *Mesh, P fwaBP, x, y, r float64) {
	old := m.SetMat(MatLog)
	for _, s := range []float64{-1, 1} {
		fwaBeam(m, v3(x+s*r, y-r*.8, 0), v3(x-s*r*.2, y+r*.8, r*1.6), .007, P.timber)
	}
	m.SetMat(MatPlank)
	m.LatheAxis(v3(x, y, r*1.25).Add(v3(-r*.6, 0, 0)), v3(1, 0, .2).Norm(), r*1.2, [][2]float64{{0, r * .9}, {.5, r}, {1, r * .9}}, 12, P.red, true)
	m.SetMat(MatCloth)
	m.LatheAxis(v3(x+r*.62, y, r*1.37), v3(1, 0, .2).Norm(), .003, [][2]float64{{0, r * .92}, {1, r * .92}}, 12, P.hide.Scale(1.15), true)
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		a := float64(i) / 8 * 2 * math.Pi
		p0 := v3(x-r*.5, y+math.Cos(a)*r*.95, r*1.25+math.Sin(a)*r*.95)
		p1 := v3(x+r*.5, y+math.Cos(a+.4)*r*.95, r*1.37+math.Sin(a+.4)*r*.95)
		fwaBeam(m, p0, p1, .0018, hexc(0x3a2414))
	}
	m.SetMat(MatLog)
	fwaBeam(m, v3(x+r*.9, y+r*.3, r*1.2), v3(x+r*1.3, y+r*.5, r*1.8), .004, P.timber)
	m.SetMat(old)
}

func dwcaORack(m *Mesh, P fwaBP, x, y, l float64, n int) {
	old := m.SetMat(MatPlank)
	for _, s := range []float64{-1, 1} {
		fwaBeam(m, v3(x, y+s*l, 0), v3(x, y+s*l, .13), .006, P.timber)
	}
	fwaBeam(m, v3(x, y-l, .1), v3(x, y+l, .1), .006, P.timber)
	for i := 0; i < n; i++ {
		yy := y - l + (float64(i)+.5)*2*l/float64(n)
		fwaBeam(m, v3(x+.02, yy, 0), v3(x-.012, yy, .2), .005, P.wood)
		m.SetMat(MatMetal)
		if i%2 == 0 {
			m.Extrude(Frame{v3(x-.012, yy, .19), v3(0, 0, 1), v3(1, 0, 0), v3(0, 1, 0)}, [][2]float64{{-.02, 0}, {.02, 0}, {.03, .035}, {0, .045}, {-.03, .035}}, -.004, .004, .002, hexc(0x8a8d95), hexc(0xa8abb3))
		} else {
			xpcSpike(m, v3(x-.012, yy, .2), v3(x-.016, yy, .25), .008, hexc(0xa8abb3))
		}
		m.SetMat(MatPlank)
	}
	m.SetMat(old)
}

func dwcaOPlinth(m *Mesh, P fwaBP, cx, cy, w, d, h float64, steps bool) {
	old := m.SetMat(MatStone)
	fwaBx(m, WorldFrame(), cx-w/2, cx+w/2, cy-d/2, cy+d/2, 0, h, .008, P.stoneD)
	m.SetMat(MatCut)
	fwaBx(m, WorldFrame(), cx-w/2-.006, cx+w/2+.006, cy-d/2-.006, cy+d/2+.006, h-.012, h, .003, P.stone)
	m.SetMat(MatFlat)
	for dir := 0; dir < 2; dir++ {
		f, l := fwaFaceF(cx, cy, w, d, 0, dir)
		nz := max(1, int((h-.012)/.03))
		for i := 1; i <= nz; i++ {
			z := float64(i) * (h - .012) / float64(nz+1)
			m.Face(P.stoneD.Scale(.7), f.P(-l/2, .0012, z-.002), f.P(l/2, .0012, z-.002), f.P(l/2, .0012, z+.002), f.P(-l/2, .0012, z+.002))
		}
		for u := -l/2 + .05; u < l/2-.02; u += .07 {
			o := .035 * float64(int((u+1)/.07)%2)
			m.Face(P.stoneD.Scale(.7), f.P(u+o-.002, .0013, .004), f.P(u+o+.002, .0013, .004), f.P(u+o+.002, .0013, h*.5), f.P(u+o-.002, .0013, h*.5))
		}
	}
	m.SetMat(MatRock)
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			fwaBx(m, WorldFrame(), cx+sx*w/2-.025, cx+sx*w/2+.012, cy+sy*d/2-.025, cy+sy*d/2+.012, 0, h+.008, .008, P.stoneL.Scale(.9))
		}
	}
	if steps {
		fwaSteps(m, P, cx+w/2, cy, .16, h, 3)
	}
	m.SetMat(old)
}

func dwcaOBrazier(m *Mesh, P fwaBP, x, y, z, h float64, fire RGB) {
	old := m.SetMat(MatStone)
	m.Lathe(x, y, z, h, [][2]float64{{0, .03}, {.3, .02}, {.8, .022}, {1, .036}}, 8, P.stoneD, true)
	m.SetMat(MatMetal)
	m.Lathe(x, y, z+h-.004, .008, [][2]float64{{0, .038}, {1, .038}}, 8, P.iron, false)
	m.SetMat(MatFlat)
	m.Lathe(x, y, z+h, .06, [][2]float64{{0, .024}, {.4, .018}, {1, 0}}, 5, fire, false)
	m.GlowDot(fire.Mix(hexc(0xffffff), .5), v3(x, y, z+h+.03), .016)
	m.SetMat(old)
}

func dwcaOBones(m *Mesh, P fwaBP, x, y float64) {
	old := m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		a := float64(i) * 1.7
		p := v3(x+math.Cos(a)*.03, y+math.Sin(a)*.03, .006)
		fwaBeam(m, p, p.Add(v3(math.Cos(a+1)*.05, math.Sin(a+1)*.05, 0)), .0045, P.bone.Scale(.95))
	}
	fwaOSkull(m, P, v3(x, y, .012), Frame{v3(0, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, .012)
	m.SetMat(old)
}

func dwcaOStones(m *Mesh, P fwaBP, a, b V3, n int) {
	old := m.SetMat(MatCut)
	for i := 0; i < n; i++ {
		p := lerp3(a, b, (float64(i)+.5)/float64(n))
		s := .022 + .006*float64(i%3)
		m.Lathe(p.X+.008*float64(i%2), p.Y, 0, .008, [][2]float64{{0, s}, {1, s * .9}}, 6, P.stoneL.Scale(.85+.05*float64(i%3)), true)
	}
	m.SetMat(old)
}

func dwcaHordeGrow(m *Mesh, P fwaBP, k BKind) {
	age := P.age
	switch k {
	case BDock:
		if age >= 1 {
			dwcaOCrane(m, P, .44, .32, .34, math.Pi*.8, .16, false)
		}
		if age >= 2 {
			m.SetMat(MatLog)
			for _, y := range []float64{-.38, -.18} {
				fwaBeam(m, v3(.3, y, .085), v3(.3, y, .24), .006, P.timber)
			}
			fwaBeam(m, v3(.3, -.39, .23), v3(.3, -.17, .23), .005, P.timber)
			m.SetMat(MatCloth)
			for i := 0; i < 5; i++ {
				y0 := -.37 + float64(i)*.04
				m.Face(hexc(0x8a7a5a).Scale(.9+.05*float64(i%2)), v3(.301, y0, .225), v3(.301, y0+.04, .225), v3(.302, y0+.035, .11), v3(.302, y0+.005, .12))
			}
			fwaBarrel(m, P, .18, -.36, .085, .03, .07)
		}
		if age >= 3 {
			fwaOPole(m, P, .46, -.44, .085, .3)
			fwaCrate(m, P, .1, .3, .085, .03)
		}
	case BMill:
		if age >= 1 {
			m.SetMat(MatLog)
			for _, y := range []float64{-.1, .06} {
				fwaBeam(m, v3(.44, y, 0), v3(.44, y, .16), .006, P.timber)
			}
			fwaBeam(m, v3(.44, -.11, .15), v3(.44, .07, .15), .005, P.timber)
			m.SetMat(MatThatch)
			for i := 0; i < 4; i++ {
				m.Lathe(.44, -.08+float64(i)*.045, .07, .08, [][2]float64{{0, .008}, {.5, .016}, {1, .004}}, 5, hexc(0xc8a850), false)
			}
		}
		if age >= 2 {
			m.SetMat(MatLog)
			for _, q := range [][2]float64{{-.36, .24}, {-.24, .24}, {-.36, .36}, {-.24, .36}} {
				fwaBeam(m, v3(q[0], q[1], 0), v3(q[0], q[1], .1), .008, P.timber)
			}
			fwaBx(m, WorldFrame(), -.38, -.22, .22, .38, .1, .115, .003, P.wood)
			fwaOHut(m, P, -.3, .3, .115, .06, .06, .08, 6, P.hide)
		}
		if age >= 3 {
			fwaOPole(m, P, .46, .46, 0, .32)
		}
	case BMarket:
		if age >= 1 {
			fwaCrate(m, P, -.42, .4, 0, .03)
			fwaCrate(m, P, -.35, .42, 0, .025)
			fwaBarrel(m, P, -.42, .31, 0, .03, .07)
		}
		if age >= 2 {
			m.SetMat(MatLog)
			for _, q := range [][2]float64{{-.46, -.46}, {-.28, -.46}, {-.46, -.28}, {-.28, -.28}} {
				fwaBeam(m, v3(q[0], q[1], 0), v3(q[0], q[1], .2), .007, P.timber)
			}
			fwaOCanopy(m, P, -.37, -.37, .2, .1, .06)
			fwaBx(m, WorldFrame(), -.44, -.3, -.44, -.3, 0, .06, .004, P.wood)
			m.SetMat(MatFlat)
			for j := 0; j < 3; j++ {
				m.Lathe(-.41+float64(j)*.04, -.37, .06, .03, [][2]float64{{0, .016}, {1, .006}}, 6, []RGB{hexc(0x9a4a30), hexc(0xb89a40), hexc(0x6a7a40)}[j], true)
			}
		}
		if age >= 3 {
			fwaOPole(m, P, -.46, -.12, 0, .34)
		}
	case BMonastery:
		if age >= 1 {
			for _, s := range []float64{-1, 1} {
				dwcaOBrazier(m, P, -.42, s*.4, 0, .05, hexc(0x60c8ff))
			}
		}
		if age >= 2 {
			for i := 0; i < 3; i++ {
				y := -.16 + float64(i)*.16
				m.SetMat(MatRock)
				m.Lathe(-.44, y, 0, .13+.02*float64(i%2), [][2]float64{{0, .024}, {.8, .02}, {1, .006}}, 5, P.stoneD, true)
				m.SetMat(MatFlat)
				m.GlowDot(hexc(0x80d0ff), v3(-.418, y, .08), .007)
			}
		}
		if age >= 3 {
			fwaOPole(m, P, .46, .46, 0, .34)
		}
	case BNursery:
		if age >= 1 {
			dwcaOTrough(m, P, .04, 0, .07, .028, hexc(0x3a5a6a))
		}
		if age >= 2 {
			fwaOHut(m, P, .28, -.26, .036, .09, .09, .11, 6, P.roof)
		}
		if age >= 3 {
			fwaOPole(m, P, -.05, .38, 0, .32)
		}
	case BTownCenter:
		z := ternF(age >= 2, .12, .036)
		fwaOBanner(m, P, Frame{v3(.32, 0, z), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, 0, .26, .08, .1)
		dwcaOLogs(m, P, .26, -.33, .14, .018, 3, 0)
		dwcaORack(m, P, .3, .32, .05, 3)
		if age >= 1 {
			dwcaODrum(m, P, .2, .39, .028)
		}
		if age >= 3 {
			fwaOPole(m, P, .46, -.46, 0, .4)
			fwaOPole(m, P, .46, .46, 0, .4)
		}
	case BMining:
		dwcaOLogs(m, P, -.36, .42, .16, .016, 3, 0)
		fwaCrate(m, P, .06, .42, 0, .03)
		fwaCrate(m, P, .12, .37, 0, .022)
	case BCastle:
		for _, q := range [][2]float64{{0, .2}, {0, -.2}, {-.2, 0}} {
			dwcaOBrazier(m, P, q[0], q[1], .16, .05, hexc(0x60c8ff))
		}
		m.SetMat(MatFlat)
		for i := 0; i < 12; i++ {
			a := (float64(i) + .5) / 12 * 2 * math.Pi
			m.GlowDot(hexc(0x80d0ff), v3(math.Cos(a)*.305, math.Sin(a)*.305, .162), .006)
		}
		dwcaOBones(m, P, -.4, .3)
		dwcaOBones(m, P, .34, -.36)
	case BWonder:
		if age >= 1 {
			for _, s := range []float64{-1, 1} {
				dwcaOBrazier(m, P, .44, s*.44, 0, .06, hexc(0xff9a40))
			}
		}
		if age >= 2 {
			for _, s := range []float64{-1, 1} {
				dwcaODrum(m, P, .43, s*.35, .028)
			}
		}
		if age >= 3 {
			for _, q := range [][2]float64{{-.46, -.46}, {-.46, .46}, {.0, .47}, {.0, -.47}} {
				fwaOPole(m, P, q[0], q[1], 0, .36)
			}
		}
	case BFarm:
		if age >= 1 {
			fwaBarrel(m, P, .455, -.1, 0, .025, .06)
			fwaBarrel(m, P, .455, .05, 0, .025, .06)
		}
		if age >= 2 {
			for _, q := range [][2]float64{{-.25, .25}, {.25, -.25}} {
				m.SetMat(MatLog)
				fwaBeam(m, v3(q[0], q[1], .05), v3(q[0], q[1], .22), .006, P.timber)
				fwaBeam(m, v3(q[0], q[1]-.06, .18), v3(q[0], q[1]+.06, .18), .005, P.timber)
				fwaOSkull(m, P, v3(q[0], q[1], .235), Frame{v3(0, 0, 0), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}, .014)
			}
		}
		if age >= 3 {
			fwaOPole(m, P, .46, .46, 0, .3)
			fwaOPole(m, P, -.46, -.46, 0, .3)
		}
	}
}

func dwcaPave(m *Mesh, P fwaBP, r, h float64, col RGB) {
	old := m.SetMat(MatCut)
	m.Lathe(0, 0, 0, h, [][2]float64{{0, r}, {1, r * .985}}, 8, col, true)
	m.SetMat(MatFlat)
	for i := 0; i < 8; i++ {
		a := (float64(i) + .5) / 8 * 2 * math.Pi
		ca, sa := math.Cos(a), math.Sin(a)
		m.Face(col.Scale(.7), v3(ca*r*.35-sa*.002, sa*r*.35+ca*.002, h+.0008), v3(ca*r*.97-sa*.002, sa*r*.97+ca*.002, h+.0008), v3(ca*r*.97+sa*.002, sa*r*.97-ca*.002, h+.0008), v3(ca*r*.35+sa*.002, sa*r*.35-ca*.002, h+.0008))
	}
	for _, k := range []float64{.35, .66} {
		m.Lathe(0, 0, h, .0008, [][2]float64{{0, r * k}, {1, r*k - .004}}, 8, col.Scale(.7), true)
	}
	m.SetMat(MatStone)
	m.Lathe(0, 0, 0, h+.008, [][2]float64{{0, r * 1.02}, {1, r * 1.0}}, 8, P.stoneD, false)
	m.SetMat(old)
}

func dwcaATowerYard(m *Mesh, P fwaBP, r float64) {
	dwcaPave(m, P, r, .012, P.stoneL.Scale(.92))
	if P.age >= 1 {
		fwaLamp(m, P, .4, .26, 0, .16)
		fwaLamp(m, P, .26, .4, 0, .16)
	}
	if P.age >= 2 {
		fwaCrate(m, P, -.38, .38, 0, .03)
		fwaBarrel(m, P, -.42, .28, 0, .03, .07)
		fwaHedge(m, v3(.42, -.42, 0), v3(.42, -.2, 0), .05)
		fwaHedge(m, v3(.2, -.44, 0), v3(.42, -.44, 0), .05)
	}
	if P.age >= 3 {
		fwaFlag(m, P, -.42, -.42, 0, .34)
	}
}

func dwcaOWatchDeco(m *Mesh, P fwaBP, x, y, h, b, t float64) {
	old := m.SetMat(MatMud)
	m.Lathe(x, y, 0, .01, [][2]float64{{0, b * 1.9}, {1, b * 1.8}}, 9, hexc(0x5e4a36), true)
	rope := hexc(0xb8a070)
	for i := 0; i < 4; i++ {
		sx, sy := []float64{1, -1, -1, 1}[i], []float64{1, 1, -1, -1}[i]
		m.SetMat(MatRock)
		for j := 0; j < 3; j++ {
			a := float64(j)*2.1 + float64(i)
			m.Lathe(x+sx*b+math.Cos(a)*b*.18, y+sy*b+math.Sin(a)*b*.18, 0, b*.2, [][2]float64{{0, b * .14}, {.6, b * .11}, {1, b * .04}}, 5, P.stoneD.Scale(.9+.06*float64(j)), true)
		}
		m.SetMat(MatFlat)
		for _, u := range []float64{.2, .5, .72} {
			p := v3(x+sx*(b+(t-b)*u), y+sy*(b+(t-b)*u), h*u)
			m.Lathe(p.X, p.Y, p.Z-.008, .016, [][2]float64{{0, b * .13}, {1, b * .13}}, 6, rope, false)
		}
	}
	m.SetMat(MatFlat)
	for i := 1; i < 5; i++ {
		u := -t*1.5 + float64(i)*t*3/5
		m.Face(P.timber.Scale(.7), v3(x+u-.0015, y-t*1.5, h+.0205), v3(x+u+.0015, y-t*1.5, h+.0205), v3(x+u+.0015, y+t*1.5, h+.0205), v3(x+u-.0015, y+t*1.5, h+.0205))
	}
	if P.age >= 1 {
		fwaBarrel(m, P, x-b*1.6, y+b*1.2, 0, .03, .07)
		fwaCrate(m, P, x-b*1.2, y+b*1.7, 0, .025)
	}
	if P.age >= 2 {
		dwcaOBones(m, P, x+b*1.5, y-b*1.5)
		fwaOPalis(m, P, v3(x-b*2.1, y-b*2.1, 0), v3(x-b*2.1, y+b*.4, 0), .09)
	}
	if P.age >= 3 {
		fwaOPole(m, P, x-b*2.1, y+b*2.1, 0, .3)
	}
	m.SetMat(old)
}

func dwcaOShrineYard(m *Mesh, P fwaBP) {
	old := m.SetMat(MatRock)
	for i := 0; i < 4; i++ {
		a := float64(i) * math.Pi / 2
		ca, sa := math.Cos(a), math.Sin(a)
		x, y := ca*.42, sa*.42
		m.Lathe(x, y, 0, .1, [][2]float64{{0, .026}, {.7, .022}, {1, .008}}, 5, P.stoneD.Scale(.95), true)
		m.SetMat(MatFlat)
		m.GlowDot(hexc(0x80d0ff), v3(x-ca*.024, y-sa*.024, .06), .007)
		m.SetMat(MatRock)
	}
	if P.age >= 1 {
		dwcaOBrazier(m, P, .4, .3, 0, .05, hexc(0x60c8ff))
		dwcaOBrazier(m, P, .3, .4, 0, .05, hexc(0x60c8ff))
	}
	if P.age >= 2 {
		fwaOPalis(m, P, v3(-.46, -.3, 0), v3(-.46, .3, 0), .09)
		fwaOPalis(m, P, v3(-.3, -.46, 0), v3(.3, -.46, 0), .09)
		dwcaOBones(m, P, .3, -.3)
	}
	if P.age >= 3 {
		fwaOPole(m, P, -.42, .42, 0, .32)
	}
	m.SetMat(old)
}

func dwcbRound(n int) int {
	switch {
	case n < 0:
		return -n
	case n <= 4:
		return n
	case n <= 6:
		return 10
	case n <= 8:
		return 12
	}
	return n
}

func (b *fwbB) line(a, c, nrm V3, w float64, col RGB) {
	d := c.Sub(a)
	s := d.Cross(nrm)
	if s.Len() < 1e-9 {
		return
	}
	s = s.Norm().Mul(w / 2)
	b.m.Face(col, a.Sub(s), c.Sub(s), c.Add(s), a.Add(s))
}

func (b *fwbB) groundDeco(col RGB) {
	m := b.m
	old := m.SetMat(MatFlat)
	const z = 0.0228
	up := v3(0, 0, 1)
	switch b.fac {
	case 0, 2:
		jc := col.Scale(0.55)
		step := ternF(b.fac == 0, 0.14, 0.2)
		row := 0
		for y := -0.42; y < 0.45; y += step {
			b.line(v3(-0.46, y, z), v3(0.46, y, z), up, 0.006, jc)
			off := ternF(row%2 == 0, 0, step*0.8)
			for x := -0.4 + off; x < 0.44; x += step * 1.6 {
				b.line(v3(x, y, z), v3(x+0.01*float64(row%3-1), math.Min(y+step, 0.46), z), up, 0.006, jc)
			}
			row++
		}
		for i := 0; i < 6; i++ {
			x, y := -0.4+0.8*b.rnd(), -0.4+0.8*b.rnd()
			c := col.Scale(0.82 + 0.3*b.rnd())
			m.Face(c, v3(x-0.05, y-0.04, z-0.0004), v3(x+0.05, y-0.04, z-0.0004), v3(x+0.05, y+0.04, z-0.0004), v3(x-0.05, y+0.04, z-0.0004))
		}
	case 1:
		m.SetMat(MatLeaf)
		m.dtBegin(1, DtOrganic)
		for i := 0; i < 26; i++ {
			an := b.rnd() * 2 * math.Pi
			r := 0.36 + 0.1*b.rnd()
			x, y := math.Cos(an)*r, math.Sin(an)*r
			if math.Abs(x) > 0.46 || math.Abs(y) > 0.46 {
				continue
			}
			dtTuft(m, v3(x, y, z-0.004), v3(0.3*math.Cos(an), 0.3*math.Sin(an), 1).Norm(), v3(1, 0, 0), 0.03+0.025*b.rnd(), b.leaf.Scale(0.75+0.5*b.rnd()))
		}
		m.dtBegin(1, DtArmor)
		m.SetMat(MatCut)
		for i := 0; i < 5; i++ {
			x, y := 0.3+0.035*float64(i), 0.44-0.07*float64(i)
			m.BevelBox(WorldFrame().At(x, y, z+0.003).Yaw(0.4*float64(i)), 0.028, 0.022, 0.004, 0.002, b.stoneD, b.stone)
		}
	}
	m.SetMat(old)
}

func (b *fwbB) courses(x, y, w, d, z0, z1, k1 float64, col RGB) {
	m := b.m
	old := m.SetMat(MatFlat)
	const ch, stp, o = 0.036, 0.085, 0.0028
	for dir := 0; dir < 2; dir++ {
		half, l := w/2, d
		f := fwbWF(x+half, y, 0, 0)
		if dir == 1 {
			half, l = d/2, w
			f = fwbWF(x, y+half, 0, math.Pi/2)
		}
		out := func(z float64) float64 {
			return o - half*(1-k1)*(z-z0)/(z1-z0)
		}
		lu := func(z float64) float64 {
			return (l/2 - 0.022) * (1 - (1-k1)*(z-z0)/(z1-z0))
		}
		row := 0
		for z := z0 + ch; z < z1-0.01; z += ch {
			b.line(f.P(-lu(z), out(z), z), f.P(lu(z), out(z), z), f.Y, 0.0045, col)
			off := ternF(row%2 == 0, stp*0.5, 0)
			for u := -l/2 + off + stp*0.5; u < l/2-0.03; u += stp {
				if math.Abs(u) < lu(z) {
					b.line(f.P(u, out(z-ch/2), z-ch+0.003), f.P(u, out(z-ch/2), z-0.003), f.Y, 0.004, col)
				}
			}
			row++
		}
	}
	m.SetMat(old)
}

func (b *fwbB) hipTiles(x, y, w, d, z, h float64, n int, ridge float64, col RGB) {
	m := b.m
	old := m.SetMat(MatFlat)
	dim := func(t float64) (float64, float64) {
		k := 1 - t*0.96
		ww, dd := w*k, d*k
		if ridge > 0 {
			if w >= d {
				ww = w * (ridge + (1-ridge)*k)
			} else {
				dd = d * (ridge + (1-ridge)*k)
			}
		}
		return ww, dd
	}
	jc := col.Scale(0.62)
	for i := 0; i < n; i++ {
		t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
		w0, d0 := dim(t0)
		w1, d1 := dim(t1)
		z0, z1 := z+h*t0+0.002, z+h*t1+0.002
		const sp = 0.05
		for q := 0; q*2 < int(d0/sp)+1; q++ {
			for _, sg := range []float64{-1, 1} {
				v := (float64(q) + 0.5*float64(i%2)) * sp * sg
				if math.Abs(v) > d0/2-0.02 || (q == 0 && i%2 == 0 && sg < 0) {
					continue
				}
				b.line(v3(x+w0/2+0.004, y+v, z0), v3(x+w1/2+0.004, y+v*d1/d0, z1), v3(1, 0, 0.6), 0.004, jc)
			}
		}
		for q := 0; q*2 < int(w0/sp)+1; q++ {
			for _, sg := range []float64{-1, 1} {
				u := (float64(q) + 0.5*float64(i%2)) * sp * sg
				if math.Abs(u) > w0/2-0.02 || (q == 0 && i%2 == 0 && sg < 0) {
					continue
				}
				b.line(v3(x+u, y+d0/2+0.004, z0), v3(x+u*w1/w0, y+d1/2+0.004, z1), v3(0, 1, 0.6), 0.004, jc)
			}
		}
	}
	m.SetMat(MatSlate)
	wt, dt := dim(1)
	cap := col.Scale(0.72)
	for _, q := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}} {
		fwbRod(m, v3(x+q[0]*w/2, y+q[1]*d/2, z+0.012), v3(x+q[0]*wt/2, y+q[1]*dt/2, z+h+0.004), 0.011, 0.008, 5, cap)
	}
	if ridge > 0 {
		if w >= d {
			fwbBeam(m, v3(x-wt/2-0.01, y, z+h+0.004), v3(x+wt/2+0.01, y, z+h+0.004), 0.02, 0.016, cap)
		} else {
			fwbBeam(m, v3(x, y-dt/2-0.01, z+h+0.004), v3(x, y+dt/2+0.01, z+h+0.004), 0.02, 0.016, cap)
		}
	}
	m.SetMat(old)
}

func (b *fwbB) gableTiles(x, y, w, d, z, h float64, axis int, col, gable RGB) {
	m := b.m
	f := Frame{v3(x, y, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	span, l := w, d
	if axis == 0 {
		f = Frame{v3(x, y, z), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
		span, l = d, w
	}
	old := m.SetMat(MatFlat)
	jc := col.Scale(0.62)
	rows := int(math.Max(3, math.Round(math.Hypot(span/2, h)/0.045)))
	for _, sg := range []float64{-1, 1} {
		nr := v3(0, 0, 1)
		P := func(s, v float64) V3 {
			return f.P(sg*span/2*(1-s), v, 0.02+(h-0.02)*s+0.003)
		}
		for i := 1; i < rows; i++ {
			s := float64(i) / float64(rows)
			b.line(P(s, -l/2), P(s, l/2), nr, 0.005, jc)
		}
		for i := 0; i < rows; i++ {
			s0, s1 := float64(i)/float64(rows), float64(i+1)/float64(rows)
			for v := -l/2 + 0.03 + 0.03*float64(i%2); v < l/2-0.01; v += 0.06 {
				b.line(P(s0, v), P(s1, v), nr, 0.004, jc)
			}
		}
	}
	m.SetMat(MatPlank)
	fwbBeam(m, f.P(0, -l/2-0.012, h+0.006), f.P(0, l/2+0.012, h+0.006), 0.022, 0.018, col.Scale(0.7))
	for _, e := range []float64{-l/2 - 0.004, l/2 + 0.004} {
		for _, sg := range []float64{-1, 1} {
			fwbBeam(m, f.P(sg*(span/2+0.006), e, 0.012), f.P(0, e, h+0.002), 0.012, 0.024, gable.Scale(0.75))
		}
	}
	m.SetMat(old)
}

func (b *fwbB) neRoofTiles(x, y, span, l, z, h float64, axis int, col RGB) {
	m := b.m
	f := Frame{v3(x, y, z), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
	if axis == 0 {
		f = Frame{v3(x, y, z), v3(0, 1, 0), v3(1, 0, 0), v3(0, 0, 1)}
	}
	old := m.SetMat(MatFlat)
	jc := col.Scale(0.6)
	prof := func(t float64) V3 {
		at := math.Abs(t)
		return v3(t*span/2, 0, h*math.Pow(1-at, 1.6)+h*0.2*math.Pow(at, 4)+0.003)
	}
	const n = 12
	for i := 1; i < n; i++ {
		for _, sg := range []float64{-1, 1} {
			t := sg * float64(i) / n
			p := prof(t)
			b.line(f.P(p.X, -l/2, p.Z), f.P(p.X, l/2, p.Z), v3(0, 0, 1), 0.005, jc)
			q := prof(sg * float64(i+1) / n)
			if i == n-1 {
				q = prof(sg)
			}
			for v := -l/2 + 0.03 + 0.03*float64(i%2); v < l/2-0.01; v += 0.06 {
				b.line(f.P(p.X, v, p.Z), f.P(q.X, v, q.Z), v3(0, 0, 1), 0.004, jc)
			}
		}
	}
	m.SetMat(MatPlank)
	for _, sg := range []float64{-1, 1} {
		p := prof(sg)
		fwbBeam(m, f.P(p.X, -l/2, p.Z), f.P(p.X, l/2, p.Z), 0.014, 0.014, b.team.Scale(0.85))
	}
	m.SetMat(old)
}

func (b *fwbB) planks(x, y, w, d, z0, z1 float64, col RGB) {
	old := b.m.SetMat(MatFlat)
	for dir := 0; dir < 2; dir++ {
		l := d
		f := fwbWF(x+w/2, y, 0, 0)
		if dir == 1 {
			l = w
			f = fwbWF(x, y+d/2, 0, math.Pi/2)
		}
		for u := -l/2 + 0.03; u < l/2-0.02; u += 0.032 {
			b.line(f.P(u, 0.0028, z0+0.004), f.P(u, 0.0028, z1-0.004), f.Y, 0.0035, col)
		}
	}
	b.m.SetMat(old)
}

func (b *fwbB) chimney(x, y, z0, z1, r float64, col RGB) float64 {
	m := b.m
	old := m.SetMat(MatStone)
	b.tier(x, y, 0, [][4]float64{{z0, r * 2.2, r * 2.2, 0.006}, {z1 - 0.03, r * 1.9, r * 1.9, 0.006}}, col)
	m.SetMat(MatCut)
	b.tier(x, y, 0, [][4]float64{{z1 - 0.03, r * 2.5, r * 2.5, 0.006}, {z1, r * 2.5, r * 2.5, 0.006}}, col.Scale(0.8))
	m.SetMat(MatFlat)
	m.Face(b.dark, v3(x-r*0.8, y-r*0.8, z1+0.001), v3(x+r*0.8, y-r*0.8, z1+0.001), v3(x+r*0.8, y+r*0.8, z1+0.001), v3(x-r*0.8, y+r*0.8, z1+0.001))
	for z := z0 + 0.03; z < z1-0.04; z += 0.03 {
		b.line(v3(x+r*1.06, y-r, z), v3(x+r*1.06, y+r, z), v3(1, 0, 0), 0.004, col.Scale(0.6))
		b.line(v3(x-r, y+r*1.06, z), v3(x+r, y+r*1.06, z), v3(0, 1, 0), 0.004, col.Scale(0.6))
	}
	m.SetMat(old)
	return z1
}

func dwcbEnd(m *Mesh, mat Mat) {
	m.dtBegin(2, DtArmor)
	m.SetMat(mat)
}

func dwcbRock(m *Mesh, a, b V3, r0, rm, r1 float64, col RGB) {
	old := m.M
	seed := int(math.Abs(a.X*971+a.Y*613+a.Z*389+b.Z*211+b.X*97) * 10)
	h := func(i int) float64 {
		return dtHash(seed, i)
	}
	up := v3(0.3, 0.2, 1)
	if d := b.Sub(a).Norm(); math.Abs(d.Z) > 0.8 {
		up = v3(1, 0.2, 0.1)
	}
	m.dtBegin(2, DtFacet)
	m.SetMat(MatRock)
	rs := []float64{r0 * 0.6, r0 * 0.98, rm, r1 * 0.98, r1 * 0.6}
	ts := []float64{0, 0.16, 0.5, 0.84, 1}
	ks := make([]DtK, len(rs))
	for i, r := range rs {
		ks[i] = DtK{T: ts[i], W: r * (0.9 + 0.22*h(i)), F: r * (0.86 + 0.26*h(i+7)), B: r * (0.86 + 0.26*h(i+13)), Sq: 0.35, Dy: r * 0.14 * (h(i+19) - 0.5)}
	}
	s := dtLoft(m, []V3{a, b}, up, ks, 9, 7, col.Scale(0.86))
	if s == nil {
		m.SetMat(old)
		return
	}
	L := b.Sub(a).Len()
	rows := 1
	if L > rm*2.6 {
		rows = 2
	}
	const ns = 5
	for q := 0; q < rows; q++ {
		lo, hi := 0.06+float64(q)/float64(rows)*0.9, 0.04+float64(q+1)/float64(rows)*0.9
		for i := 0; i < ns; i++ {
			k := q*ns + i
			a0 := (float64(i) + 0.5*float64(q) + 0.3*h(k+31)) * 2 * math.Pi / ns
			dtShell(m, s, lo+0.06*h(k+41), hi-0.06*h(k+51), a0, a0+2*math.Pi/ns*0.84, 2, 3, rm*0.02, rm*(0.045+0.04*h(k+61)), 0, col.Scale(0.94+0.18*h(k+71)), col.Scale(0.7))
		}
	}
	dwcbEnd(m, old)
}

func dwcbFlame(m *Mesh, p V3, r, h float64, col RGB) {
	old := m.SetMat(MatFlat)
	part, n0 := m.cur, 0
	if part != nil {
		n0 = len(part.F)
	}
	seed := int(math.Abs(p.X*911+p.Y*577+p.Z*313) * 100)
	hs := func(i int) float64 {
		return dtHash(seed, i)
	}
	tongue := func(base V3, dir V3, l, w float64, sway float64, c RGB) {
		side := v3(-dir.Y, dir.X, 0)
		pts := []V3{base, base.Add(dir.Mul(w * 0.3)).Add(side.Mul(sway * w * 0.6)).Add(v3(0, 0, l*0.3)), base.Add(dir.Mul(-w * 0.1)).Add(side.Mul(-sway * w * 0.7)).Add(v3(0, 0, l*0.62)), base.Add(dir.Mul(-w * 0.5)).Add(side.Mul(sway * w * 0.5)).Add(v3(0, 0, l))}
		dtLoft(m, pts, dir, []DtK{{T: 0, W: w * 0.8, F: w * 0.55, B: w * 0.55}, {T: 0.28, W: w, F: w * 0.7, B: w * 0.6}, {T: 0.65, W: w * 0.45, F: w * 0.32, B: w * 0.3}, {T: 1, W: w * 0.02, F: w * 0.02, B: w * 0.02}}, 6, 7, c)
	}
	nt := 5
	if r < 0.035 {
		nt = 3
	}
	for k := 0; k < nt; k++ {
		a := (float64(k) + 0.4*hs(k)) * 2 * math.Pi / float64(nt)
		d := v3(math.Cos(a), math.Sin(a), 0)
		tongue(p.Add(d.Mul(r*0.5)), d, h*(0.5+0.25*hs(k+10)), r*0.42, 2*hs(k+20)-1, col.Scale(0.82+0.12*hs(k+30)))
	}
	tongue(p, v3(1, 0, 0), h, r*0.62, 0.6, col)
	tongue(p.Add(v3(0, 0, h*0.02)), v3(0, 1, 0), h*0.55, r*0.4, -0.5, col.Mix(hexc(0xffffff), 0.5))
	if part != nil && m.cur == part {
		for i := n0; i < len(part.F); i++ {
			part.F[i].Glow = true
		}
	}
	m.SetMat(old)
}

func dwcbLeaf(m *Mesh, p, dir, nrm V3, L, w float64, col RGB) {
	sd := dir.Cross(nrm).Norm()
	mid := p.Add(dir.Mul(L * 0.4))
	tip := p.Add(dir.Mul(L)).Sub(nrm.Mul(L * 0.12))
	l := mid.Add(sd.Mul(w)).Sub(nrm.Mul(w * 0.35))
	r := mid.Sub(sd.Mul(w)).Sub(nrm.Mul(w * 0.35))
	m.Face(col, p, l, tip)
	m.Face(col.Scale(0.9), p, tip, r)
}

func dwcbLeafClump(m *Mesh, q V3, r float64, n int, col RGB) {
	old := m.SetMat(MatLeaf)
	dtBlobAt(m, q, r*0.78, r*0.78, r*0.62, 8, col.Scale(0.85))
	ga := math.Pi * (3 - math.Sqrt(5))
	for i := 0; i < n; i++ {
		z := 1 - 1.6*(float64(i)+0.5)/float64(n)
		rr := math.Sqrt(math.Max(0, 1-z*z))
		a := float64(i)*ga + dtHash(i, int(q.X*100))
		o := v3(math.Cos(a)*rr, math.Sin(a)*rr, z)
		p := q.Add(v3(o.X*r*0.62, o.Y*r*0.62, o.Z*r*0.5))
		dir := o.Add(v3(0, 0, -0.35)).Norm()
		nrm := v3(0, 0, 1).Sub(dir.Mul(dir.Z)).Norm()
		if nrm.Len() < 0.5 {
			nrm = v3(1, 0, 0)
		}
		dwcbLeaf(m, p, dir, nrm, r*(0.55+0.25*dtHash(i, 3)), r*0.2, col.Scale(0.85+0.3*dtHash(i, 7)))
	}
	m.SetMat(old)
}

func (k *fwdBK) ground(col RGB, mat Mat) {
	m, s := k.m, k.s
	m.SetMat(mat)
	m.BevelBox(WorldFrame().At(0, 0, 0.03), s*0.485, s*0.485, 0.03, 0.02, col.Scale(0.8), col)
	h := s * 0.47
	key := ""
	if k.c.F != nil {
		key = k.c.F.Key
	}
	if key == "fhb_horned" {
		m.SetMat(MatGround)
		for i := 0; i < int(s*5); i++ {
			x, y := (dtHash(i, 3)*2-1)*h*0.92, (dtHash(i, 8)*2-1)*h*0.92
			r := 0.1 + 0.14*dtHash(i, 5)
			if i%3 == 0 {
				m.SetMat(MatRock)
				m.BevelBox(WorldFrame().At(x, y, 0.062).Yaw(dtHash(i, 1)*3), r*0.35, r*0.28, 0.012, 0.008, fwdBMRock.Scale(0.8), fwdBMRock.Scale(0.95))
				m.SetMat(MatGround)
				continue
			}
			var pts []V3
			for j := 0; j < 6; j++ {
				a := float64(j) / 6 * 2 * math.Pi
				rr := r * (0.7 + 0.5*dtHash(i, j+11))
				pts = append(pts, v3(clampF(x+math.Cos(a)*rr, -h, h), clampF(y+math.Sin(a)*rr*0.8, -h, h), 0.0615))
			}
			m.Face(col.Scale(1.12+0.2*dtHash(i, 2)), pts...)
		}
		m.SetMat(MatFur)
		for i := 0; i < int(s*10); i++ {
			x, y := (dtHash(i, 31)*2-1)*h*0.95, (dtHash(i, 37)*2-1)*h*0.95
			hh := 0.04 + 0.05*dtHash(i, 41)
			sn := hexc(0x5e6a38).Mix(hexc(0x8a7a48), dtHash(i, 43))
			for j := 0; j < 3; j++ {
				a := float64(j)*2.1 + dtHash(i, 47)*3
				ca, sa := math.Cos(a), math.Sin(a)
				m.Face(sn.Scale(0.9+0.1*float64(j)), v3(x-sa*0.012, y+ca*0.012, 0.062), v3(x+sa*0.012, y-ca*0.012, 0.062), v3(x+ca*hh*0.45, y+sa*hh*0.45, 0.062+hh))
			}
		}
		for i := 0; i < int(s*4); i++ {
			x, y := (dtHash(i, 51)*2-1)*h*0.9, (dtHash(i, 53)*2-1)*h*0.9
			if i%2 == 0 {
				fwdBoneSeg(m, v3(x, y, 0.07), v3(x+0.06*math.Cos(float64(i)), y+0.06*math.Sin(float64(i)), 0.07), 0.008, fwdBone.Scale(0.85))
			} else {
				m.SetMat(MatFur)
				m.Face(hexc(0x6a4a2a), v3(x, y, 0.0625), v3(x+0.04, y+0.01, 0.0625), v3(x+0.02, y+0.035, 0.0625))
			}
		}
		return
	}
	stone := hexc(0x56565a)
	if key == "fhb_cults" {
		stone = hexc(0x4e4a48)
	}
	if k.stoneMat == MatCut && k.stone == fwdUDSand {
		stone = fwdUDSandD
	}
	n := int(math.Max(4, math.Round(s*2.4)))
	d := 2 * h / float64(n)
	m.SetMat(MatCut)
	for j := 0; j < n; j++ {
		off := 0.0
		if j%2 == 1 {
			off = d / 2
		}
		for i := -1; i < n; i++ {
			if dtHash(i+7, j+3) < 0.12 {
				continue
			}
			x0 := clampF(-h+float64(i)*d+off+0.012, -h, h)
			x1 := clampF(-h+float64(i+1)*d+off-0.012, -h, h)
			if x1-x0 < 0.03 {
				continue
			}
			y0, y1 := -h+float64(j)*d+0.012, -h+float64(j+1)*d-0.012
			cc := stone.Scale(0.88 + 0.26*dtHash(i, j))
			m.Face(cc, v3(x0, y0, 0.0625), v3(x1, y0, 0.0625), v3(x1, y1, 0.0625), v3(x0, y1, 0.0625))
		}
	}
}

func clampF(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

func (k *fwdBK) courses(x0, y0, x1, y1, z0, z1 float64) {
	if k.stoneMat != MatStone && k.stoneMat != MatCut {
		return
	}
	m := k.m
	m.SetMat(MatFlat)
	dark := k.stone.Scale(0.62)
	h := z1 - z0
	rows := int(h / 0.085)
	if rows < 2 {
		return
	}
	dz := h / float64(rows)
	for ax := 0; ax < 2; ax++ {
		p, u0, u1 := x1+0.004, y0+0.05, y1-0.05
		if ax == 1 {
			p, u0, u1 = y1+0.004, x0+0.05, x1-0.05
		}
		if u1-u0 < 0.1 {
			continue
		}
		nb := int((u1-u0)/0.17) + 1
		for i := 1; i < rows; i++ {
			z := z0 + float64(i)*dz
			m.Face(dark, fwdBPt(ax, p, u0, z-0.005), fwdBPt(ax, p, u1, z-0.005), fwdBPt(ax, p, u1, z+0.005), fwdBPt(ax, p, u0, z+0.005))
		}
		for i := 0; i < rows; i++ {
			z := z0 + float64(i)*dz
			for j := 0; j < nb; j++ {
				u := u0 + (float64(j)+0.5*float64(i%2)+0.25)*(u1-u0)/float64(nb)
				if u > u1-0.02 || (i+j)%3 == 2 {
					continue
				}
				m.Face(dark, fwdBPt(ax, p, u-0.004, z+0.005), fwdBPt(ax, p, u+0.004, z+0.005), fwdBPt(ax, p, u+0.004, z+dz-0.005), fwdBPt(ax, p, u-0.004, z+dz-0.005))
			}
			u := u0 + dtHash(i, ax+int(x0*10))*(u1-u0-0.14)
			m.Face(k.stone.Scale(1.14), fwdBPt(ax, p-0.001, u, z+0.008), fwdBPt(ax, p-0.001, u+0.13, z+0.008), fwdBPt(ax, p-0.001, u+0.13, z+dz-0.008), fwdBPt(ax, p-0.001, u, z+dz-0.008))
		}
	}
}

func (k *fwdBK) roofGrow(x0, y0, x1, y1, z, h, o float64, mat Mat) {
	if (mat != MatSlate && mat != MatMetal) || k.age < 1 {
		return
	}
	m := k.m
	L := x1 - x0
	ym, hw := (y0+y1)/2, (y1-y0)/2
	if L < 0.5 || hw < 0.18 {
		return
	}
	xm := (x0 + x1) / 2
	var xs []float64
	switch {
	case k.age >= 2 && L >= 0.9:
		xs = []float64{x0 + L*0.22, x0 + L*0.78}
	case k.age >= 2:
		xs = []float64{x0 + L*0.25}
	default:
		xs = []float64{x0 + L*0.3}
	}
	slope := (hw + o) / (h + o*0.4)
	for _, xd := range xs {
		t := 0.36
		by := ym + (hw+o)*(1-t)
		bz := z - o*0.4 + (h+o*0.4)*t
		w, dh := 0.055, 0.1
		yf, yb := by+0.03, by-dh*slope
		m.SetMat(k.stoneMat)
		m.Face(k.stone.Scale(1.05), v3(xd-w, yf, bz-0.03), v3(xd+w, yf, bz-0.03), v3(xd+w, yf, bz+dh), v3(xd-w, yf, bz+dh))
		for _, s := range []float64{-1, 1} {
			m.Face(k.stone.Scale(0.85), v3(xd+s*w, yf, bz-0.03), v3(xd+s*w, yb, bz+dh), v3(xd+s*w, yf, bz+dh))
		}
		m.SetMat(mat)
		rz := bz + dh + 0.06
		ybr := by - (dh+0.06)*slope
		for _, s := range []float64{-1, 1} {
			m.Face(k.roof.Scale(0.95+0.1*s*0.5), v3(xd+s*(w+0.02), yf+0.02, bz+dh-0.01), v3(xd, yf+0.02, rz), v3(xd, ybr, rz), v3(xd+s*(w+0.02), yb, bz+dh-0.01))
		}
		m.SetMat(k.stoneMat)
		m.Face(k.stone, v3(xd-w, yf, bz+dh), v3(xd+w, yf, bz+dh), v3(xd, yf, rz-0.012))
		m.SetMat(MatFlat)
		m.Glow(k.glow, v3(xd-w*0.6, yf+0.004, bz+0.005), v3(xd+w*0.6, yf+0.004, bz+0.005), v3(xd+w*0.6, yf+0.004, bz+dh*0.7), v3(xd, yf+0.004, bz+dh*0.95), v3(xd-w*0.6, yf+0.004, bz+dh*0.7))
		m.Face(k.stone.Scale(0.5), v3(xd-0.005, yf+0.006, bz+0.005), v3(xd+0.005, yf+0.006, bz+0.005), v3(xd+0.005, yf+0.006, bz+dh*0.9), v3(xd-0.005, yf+0.006, bz+dh*0.9))
	}
	if k.age < 2 || L < 0.6 {
		return
	}
	r := math.Min(0.085, hw*0.3)
	bh, sh := 0.16, 0.3
	if k.age >= 3 {
		r, bh, sh = r*1.2, 0.24, 0.52
	}
	zb := z + h - r*0.9
	m.SetMat(k.stoneMat)
	m.Lathe(xm, ym, zb, bh+r*0.9, [][2]float64{{0, r}, {0.85, r}, {0.86, r * 1.2}, {1, r * 1.2}}, 6, k.stone.Scale(1.04), true)
	m.SetMat(MatFlat)
	for i := 0; i < 6; i++ {
		a := (float64(i) + 0.5) / 6 * 2 * math.Pi
		c, s := math.Cos(a), math.Sin(a)
		p := v3(xm+c*r*0.88, ym+s*r*0.88, zb+r*0.9+bh*0.25)
		tg := v3(-s, c, 0).Mul(r * 0.22)
		col := fwdVoid
		if i == 0 || i == 1 {
			col = k.glow
		}
		m.Glow(col, p.Add(tg), p.Sub(tg), p.Sub(tg).Add(v3(0, 0, bh*0.5)), p.Add(v3(0, 0, bh*0.62)), p.Add(tg).Add(v3(0, 0, bh*0.5)))
	}
	m.SetMat(mat)
	zt := zb + bh + r*0.9
	for i := 0; i < 4; i++ {
		u0, u1 := float64(i)/4, float64(i+1)/4
		m.Lathe(xm, ym, zt+sh*u0, sh*(u1-u0)+0.003, [][2]float64{{0, r * 1.32 * (1 - u0*0.97)}, {1, r * 1.25 * (1 - u1*0.97)}}, 6, k.roof.Scale(0.9+0.1*float64(i%2)), false)
	}
	m.SetMat(MatMetal)
	m.Rod(v3(xm, ym, zt+sh*0.95), v3(xm, ym, zt+sh+0.12), 0.008, 0.003, 4, k.trim)
	if k.age >= 3 {
		m.Lathe(xm, ym, zt+sh*0.96, 0.05, [][2]float64{{0, 0.01}, {0.5, 0.028}, {1, 0.008}}, 6, k.trim, true)
		n := int(L / 0.11)
		for i := 0; i <= n; i++ {
			x := x0 + L*float64(i)/float64(n)
			if math.Abs(x-xm) < r*1.5 {
				continue
			}
			fwdSpike(m, v3(x, ym, z+h+0.02), v3(x, ym, z+h+0.085), 0.012, k.trim)
		}
		for _, c := range [][2]float64{{x1, y1}, {x1, y0}, {x0, y1}} {
			k.pinnacle(v3(c[0], c[1], z-0.01), 0.75)
		}
	}
}

func (k *fwdBK) towerGrow(x, y, z0, r, h float64, n int) {
	m := k.m
	if k.stoneMat == MatStone || k.stoneMat == MatCut {
		m.SetMat(MatFlat)
		rows := int(h / 0.11)
		for i := 1; i < rows; i++ {
			u := float64(i) / float64(rows)
			rr := r*(1-0.06*u) + 0.004
			m.Lathe(x, y, z0+h*u, 0.008, [][2]float64{{0, rr}, {1, rr}}, n, k.stone.Scale(0.64), false)
		}
	}
	if r < 0.1 || h < 0.6 {
		return
	}
	if k.age >= 1 {
		m.SetMat(MatFlat)
		for _, a := range []float64{0.35, 1.2} {
			c, s := math.Cos(a), math.Sin(a)
			p := v3(x+c*(r*0.97+0.008), y+s*(r*0.97+0.008), z0+h*0.3)
			tg := v3(-s, c, 0).Mul(0.02)
			m.Glow(k.glow, p.Add(tg), p.Sub(tg), p.Sub(tg).Add(v3(0, 0, 0.09)), p.Add(v3(0, 0, 0.12)), p.Add(tg).Add(v3(0, 0, 0.09)))
		}
	}
	if k.age < 2 {
		return
	}
	angs := []float64{math.Pi / 4}
	if k.age >= 3 {
		angs = []float64{math.Pi / 4, -0.25, math.Pi/2 + 0.25}
	}
	for i, a := range angs {
		c, s := math.Cos(a), math.Sin(a)
		rr := r * 0.36
		zz := z0 + h*(0.62-0.14*float64(i%2)-0.1*float64(i/2))
		px, py := x+c*(r*0.93+rr*0.5), y+s*(r*0.93+rr*0.5)
		m.SetMat(k.stoneMat)
		m.Lathe(px, py, zz-rr*1.3, rr*1.3, [][2]float64{{0, 0.01}, {1, rr}}, 6, k.stone.Scale(0.82), false)
		m.Lathe(px, py, zz, 0.2, [][2]float64{{0, rr}, {0.9, rr}, {0.92, rr * 1.15}, {1, rr * 1.15}}, 6, k.stone.Scale(1.05), true)
		m.SetMat(k.roofMat)
		m.Lathe(px, py, zz+0.2, rr*3.2, [][2]float64{{0, rr * 1.3}, {1, 0}}, 6, k.roof, false)
		m.SetMat(MatFlat)
		p := v3(px+c*(rr+0.004), py+s*(rr+0.004), zz+0.06)
		tg := v3(-s, c, 0).Mul(rr * 0.3)
		m.Glow(k.glow, p.Add(tg), p.Sub(tg), p.Sub(tg).Add(v3(0, 0, 0.08)), p.Add(tg).Add(v3(0, 0, 0.08)))
		m.SetMat(MatMetal)
		fwdSpike(m, v3(px, py, zz+0.2+rr*3.1), v3(px, py, zz+0.2+rr*3.1+0.07), 0.008, k.trim)
	}
	if k.age >= 3 {
		m.SetMat(MatMetal)
		m.Lathe(x, y, z0+h*0.88, 0.03, [][2]float64{{0, r * 0.97}, {1, r * 0.97}}, n, k.trim, true)
	}
}

func (k *fwdBK) longGrow(x0, y0, x1, y1, h, rh float64) {
	m := k.m
	L, W := x1-x0, y1-y0
	ym, xm := (y0+y1)/2, (x0+x1)/2
	z := 0.06 + h
	if k.age >= 1 {
		m.SetMat(MatPlank)
		for _, d := range []float64{-1, 1} {
			p := v3(x1+0.05, ym+d*W*0.3, 0.06)
			m.BevelBox(WorldFrame().At(p.X, p.Y, 0.06+h*0.5), 0.022, 0.022, h*0.5, 0.006, fwdNorWood.Scale(0.8), fwdNorWood)
			fwdSpike(m, p.Add(v3(0, 0, h)), p.Add(v3(0.03, 0, h+0.09)), 0.02, fwdWoodD)
		}
		m.BevelBox(WorldFrame().At(x1+0.05, ym, z+0.01), 0.03, W*0.34, 0.015, 0.005, fwdWoodD, fwdNorWood)
	}
	if k.age < 2 || L < 0.55 {
		return
	}
	tiers := 1
	if k.age >= 3 {
		tiers = 2
	}
	zb := z + rh*0.52
	fl, fw := 0.62, 0.42
	so, sr, ss, srm := k.stone, k.roof, k.stoneMat, k.roofMat
	for t := 0; t < tiers; t++ {
		hl, hw := L*fl/2, W*fw/2
		exu := 0.1
		m.SetMat(MatLog)
		m.BevelBox(WorldFrame().At(xm, ym, zb+exu/2), hl, hw, exu/2+0.03, 0.01, fwdNorWood.Scale(0.95), fwdNorWood)
		m.SetMat(MatFlat)
		for i := -1; i <= 1; i++ {
			x := xm + float64(i)*hl*0.6
			m.Glow(fwdCHFire.Scale(0.9), v3(x-0.03, ym+hw+0.004, zb+0.02), v3(x+0.03, ym+hw+0.004, zb+0.02), v3(x+0.03, ym+hw+0.004, zb+exu-0.015), v3(x-0.03, ym+hw+0.004, zb+exu-0.015))
		}
		k.stone, k.roof, k.stoneMat = fwdNorWood.Scale(0.9), fwdNorRoof, MatPlank
		r2 := rh * (0.62 - 0.12*float64(t))
		k.roofX(xm-hl-0.03, ym-hw-0.04, xm+hl+0.03, ym+hw+0.04, zb+exu, r2, 0.06, fwdNorRoof.Scale(1.05+0.05*float64(t)), MatThatch)
		k.stone, k.roof, k.stoneMat, k.roofMat = so, sr, ss, srm
		for _, x := range []float64{xm - hl - 0.09, xm + hl + 0.09} {
			s := ternF(x > xm, 1.0, -1.0)
			zt := zb + exu + r2
			fwdHorn(m, []V3{v3(x, ym, zt+0.03), v3(x+s*0.05, ym, zt+0.12), v3(x+s*0.1, ym, zt+0.11), v3(x+s*0.12, ym, zt+0.05)}, 0.02, fwdWoodD)
		}
		zb += exu + r2*0.5
		fl, fw = fl*0.55, fw*0.6
	}
	if k.age >= 3 {
		top := zb + rh*0.3
		m.SetMat(MatBark)
		m.Rod(v3(xm, ym, top-0.05), v3(xm, ym, top+0.4), 0.014, 0.008, 5, fwdWoodD)
		fwdStar(m, v3(xm+0.012, ym, top+0.3), v3(1, 0, 0), 0.06, fwdBrass)
		m.SetMat(MatCloth)
		m.Face(k.c.PC, v3(xm, ym, top+0.4), v3(xm+0.01, ym-0.22, top+0.37), v3(xm+0.01, ym-0.2, top+0.24), v3(xm, ym, top+0.22))
	}
}

func (k *fwdBK) chGrow(x0, y0, x1, y1, z0, z1 float64) {
	m := k.m
	h := z1 - z0
	if k.age >= 1 {
		m.SetMat(MatFlat)
		for ax := 0; ax < 2; ax++ {
			p, u0, u1 := x1+0.006, y0, y1
			if ax == 1 {
				p, u0, u1 = y1+0.006, x0, x1
			}
			for _, t := range []float64{0.22, 0.78} {
				u := u0 + (u1-u0)*t
				m.Glow(fwdCHFire, fwdBPt(ax, p, u-0.022, z0+h*0.36), fwdBPt(ax, p, u+0.022, z0+h*0.36), fwdBPt(ax, p, u+0.022, z0+h*0.56), fwdBPt(ax, p, u, z0+h*0.62), fwdBPt(ax, p, u-0.022, z0+h*0.56))
			}
		}
	}
	if k.age < 2 || x1-x0 < 0.5 {
		return
	}
	for _, c := range [][2]float64{{x1, y1}, {x1, y0}, {x0, y1}} {
		r := 0.075
		m.SetMat(MatMetal)
		m.Lathe(c[0], c[1], z1-0.18, 0.12, [][2]float64{{0, 0.01}, {1, r}}, 6, fwdCHIronD, false)
		m.Lathe(c[0], c[1], z1-0.06, 0.24, [][2]float64{{0, r}, {0.85, r}, {0.87, r * 1.2}, {1, r * 1.2}}, 6, fwdCHIron.Scale(1.15), true)
		m.Lathe(c[0], c[1], z1-0.02, 0.03, [][2]float64{{0, r * 1.03}, {1, r * 1.03}}, 6, fwdBrass, true)
		m.Lathe(c[0], c[1], z1+0.18, 0.3, [][2]float64{{0, r * 1.25}, {0.35, r * 0.6}, {1, 0}}, 6, fwdCHIronD, false)
		for i := 0; i < 6; i++ {
			a := (float64(i) + 0.5) / 6 * 2 * math.Pi
			p := v3(c[0]+math.Cos(a)*r*1.2, c[1]+math.Sin(a)*r*1.2, z1+0.18)
			fwdSpike(m, p, p.Add(v3(math.Cos(a)*0.05, math.Sin(a)*0.05, 0.09)), 0.012, fwdCHIron.Scale(1.4))
		}
		m.SetMat(MatFlat)
		d := v3(math.Copysign(1, c[0]-(x0+x1)/2), math.Copysign(1, c[1]-(y0+y1)/2), 0).Norm()
		p := v3(c[0], c[1], z1+0.03).Add(d.Mul(r + 0.004))
		tg := v3(-d.Y, d.X, 0).Mul(0.018)
		m.Glow(fwdCHFire, p.Add(tg), p.Sub(tg), p.Sub(tg).Add(v3(0, 0, 0.08)), p.Add(tg).Add(v3(0, 0, 0.08)))
	}
	if k.age >= 3 {
		n := int((y1 - y0) / 0.2)
		for i := 1; i < n; i++ {
			y := y0 + (y1-y0)*float64(i)/float64(n)
			m.SetMat(MatMetal)
			m.Rod(v3(x1-0.03, y, z1), v3(x1-0.03, y, z1+0.2), 0.008, 0.004, 4, fwdCHIron.Scale(1.3))
			if i%2 == 1 {
				fwdSkull(m, v3(x1-0.03, y, z1+0.16), 0.5, fwdBone, RGB{})
			}
		}
		k.banner(1, y1, x0+(x1-x0)*0.3, z0+h*0.25, z0+h*0.85, math.Min(0.2, (x1-x0)*0.2))
		m.SetMat(MatMetal)
		m.BevelBox(WorldFrame().At((x0+x1)/2, (y0+y1)/2, z1-0.012), (x1-x0)/2+0.02, (y1-y0)/2+0.02, 0.012, 0.004, fwdBrass, fwdBrass)
	}
}

func (k *fwdBK) tentGrow(x, y, z0, r, h float64) {
	if r < 0.14 || k.age < 1 {
		return
	}
	m := k.m
	for _, s := range []float64{-1, 1} {
		p := v3(x, y+s*r*0.06, z0+h*0.98)
		fwdHorn(m, []V3{p, p.Add(v3(-s*0.02, s*r*0.3, 0.1)), p.Add(v3(0, s*r*0.42, 0.26))}, 0.03, fwdHornCol)
	}
	m.SetMat(MatCloth)
	m.Face(k.c.PC, v3(x, y, z0+h*1.2), v3(x+0.01, y-r*0.5, z0+h*1.16), v3(x+0.01, y-r*0.42, z0+h*1.05), v3(x, y, z0+h*1.04))
	if k.age < 2 {
		return
	}
	n := 9
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + math.Pi/4 + 0.5
		if math.Cos(a-math.Pi/4) > 0.75 {
			continue
		}
		p := v3(x+math.Cos(a)*r*1.12, y+math.Sin(a)*r*1.12, z0)
		q := p.Add(v3(math.Cos(a)*0.03, math.Sin(a)*0.03, 0.16+0.06*dtHash(i, 4)))
		m.SetMat(MatPaint)
		fwdSpike(m, p, q, 0.014, fwdBone.Scale(0.85+0.15*dtHash(i, 1)))
	}
	m.SetMat(MatPaint)
	m.Torus(v3(x, y, z0+h*0.5), v3(0, 0, 1), r*0.56, 0.01, 8, 3, fwdLeath)
	for i := 0; i < 3; i++ {
		a := math.Pi/4 + 0.9 + float64(i)*0.9
		p := v3(x+math.Cos(a)*r*0.57, y+math.Sin(a)*r*0.57, z0+h*0.5)
		fwdSkull(m, p.Add(v3(0, 0, -0.05)), 0.32, fwdBone, RGB{})
	}
	if k.age >= 3 && r >= 0.2 {
		a := math.Pi/4 + (float64(7)-0.5)/7*2*math.Pi
		_ = a
		ex, ey := x+r*0.72, y+r*0.72
		for _, s := range []float64{-1, 1} {
			b0 := v3(ex+s*r*0.28, ey-s*r*0.28, z0)
			fwdHorn(m, []V3{b0, b0.Add(v3(0.04, 0.04, h*0.3)), b0.Add(v3(-s*r*0.12, s*r*0.12, h*0.55)), v3(ex, ey, z0+h*0.62)}, 0.05, fwdHornCol.Scale(0.95))
		}
		m.SetMat(MatBark)
		m.Rod(v3(x, y, z0+h), v3(x-0.02, y, z0+h*1.45), 0.014, 0.008, 4, fwdBMBranch)
		l, rr, _ := fwdGoatHead(m, v3(x, y, z0+h*1.47), 0.5, fwdBone, fwdBone.Scale(0.6), k.glow, 1)
		fwdGoatHorns(m, l, rr, 0.5, 2, fwdHornCol, 1.2)
	}
}

func (k *fwdBK) lodgeGrow(x, y, l, w, h float64) {
	if k.age < 1 {
		return
	}
	m := k.m
	zr := 0.06 + h
	n := int(l/0.3) + 1
	for i := 0; i < n; i++ {
		xx := x - l/2 + l*(float64(i)+0.5)/float64(n)
		fwdSkull(m, v3(xx, y, zr+0.05), 0.42, fwdBone, RGB{})
	}
	if k.age < 2 {
		return
	}
	nr := int(l/0.22) + 2
	for i := 0; i < nr; i += 2 {
		xx := x - l/2 + l*float64(i)/float64(nr-1)
		for _, s := range []float64{-1, 1} {
			p := v3(xx, y-s*0.06*w, zr+0.12)
			fwdHorn(m, []V3{p, p.Add(v3(0, -s*0.05, 0.08)), p.Add(v3(0, -s*0.03, 0.2))}, 0.022, fwdHornCol)
		}
	}
	m.SetMat(MatBark)
	for _, dx := range []float64{-l * 0.3, l * 0.3} {
		m.Rod(v3(x+dx, y+w*1.5, 0.05), v3(x+dx, y+w*1.5, 0.06+h*0.42), 0.014, 0.012, 4, fwdBMBranch)
	}
	m.SetMat(MatFur)
	m.Face(fwdBMHide.Scale(1.1), v3(x-l*0.36, y+w*0.6, 0.06+h*0.62), v3(x+l*0.36, y+w*0.6, 0.06+h*0.62), v3(x+l*0.34, y+w*1.55, 0.06+h*0.4), v3(x-l*0.34, y+w*1.55, 0.06+h*0.4))
	m.Face(k.c.PC.Mix(fwdBMHide, 0.4), v3(x-l*0.1, y+w*0.62, 0.065+h*0.615), v3(x+l*0.1, y+w*0.62, 0.065+h*0.615), v3(x+l*0.1, y+w*1.5, 0.065+h*0.41), v3(x-l*0.1, y+w*1.5, 0.065+h*0.41))
	if k.age >= 3 {
		fx := x + l/2
		for _, s := range []float64{-1, 1} {
			fwdHorn(m, []V3{v3(fx+0.2, y+s*w*0.85, 0.05), v3(fx+0.24, y+s*w*0.8, 0.06+h*0.7), v3(fx+0.2, y+s*w*0.3, 0.06+h*1.15), v3(fx+0.16, y, 0.06+h*1.22)}, 0.045, fwdBone)
		}
		m.SetMat(MatBark)
		m.Rod(v3(x-l/2, y, zr+0.3), v3(x+l/2, y, zr+0.34), 0.006, 0.006, 3, fwdLeath)
		m.Rod(v3(x-l/2, y, zr), v3(x-l/2, y, zr+0.3), 0.012, 0.01, 4, fwdBMBranch)
		m.Rod(v3(x+l/2, y, zr), v3(x+l/2, y, zr+0.34), 0.012, 0.01, 4, fwdBMBranch)
		m.SetMat(MatCloth)
		for i := 0; i < 5; i++ {
			xx := x - l/2 + l*(float64(i)+0.5)/5
			zz := zr + 0.3 + 0.04*(float64(i)+0.5)/5
			m.Face(ternRGB(i%2 == 0, k.c.PC, fwdBMHide.Scale(1.2)), v3(xx-0.04, y, zz), v3(xx+0.04, y, zz), v3(xx, y, zz-0.11))
		}
	}
}

func (k *fwdBK) stoneGrow(x, y, z0, h, w float64) {
	if k.age < 1 || h < 0.5 {
		return
	}
	m := k.m
	k.skulls(x+w*1.5, y+w*0.8, z0+0.02, 4, 0.8)
	if k.age < 2 {
		return
	}
	n := 5
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + 0.6
		hh := h * (0.22 + 0.08*dtHash(i, 3))
		k.monolith(x+math.Cos(a)*w*2.3, y+math.Sin(a)*w*2.3, z0, hh, w*0.28, fwdBMRock.Scale(0.95), v3(-math.Cos(a)*0.08, -math.Sin(a)*0.08, 0), RGB{})
	}
	m.SetMat(MatFlat)
	for _, u := range []float64{0.35, 0.55} {
		ww := w * (1 - u*0.35)
		p := v3(x+ww*0.75, y+ww*0.55, z0+h*u)
		m.Glow(k.glow, p.Add(v3(0.02, -ww*0.5, 0)), p.Add(v3(-ww*0.5, 0.02, 0)), p.Add(v3(-ww*0.5, 0.02, 0.025)), p.Add(v3(0.02, -ww*0.5, 0.025)))
	}
	if k.age >= 3 {
		for i := 0; i < 4; i++ {
			a := float64(i)/4*2*math.Pi + 0.4
			p := v3(x+math.Cos(a)*w*0.35+0.03*h, y+math.Sin(a)*w*0.35-0.02*h, z0+h*0.9)
			fwdHorn(m, []V3{p, p.Add(v3(math.Cos(a)*0.12, math.Sin(a)*0.12, 0.1)), p.Add(v3(math.Cos(a)*0.2, math.Sin(a)*0.2, 0.3))}, 0.035, fwdHornCol)
		}
		k.brazier(x+w*1.6, y-w*1.2, z0, 1.0, hexc(0xff8a30))
		m.SetMat(MatCloth)
		m.Face(k.c.PC, v3(x+w*0.86, y-w*0.2, z0+h*0.75), v3(x+w*0.86, y+w*0.3, z0+h*0.75), v3(x+w*0.9, y+w*0.25, z0+h*0.45), v3(x+w*0.9, y+w*0.05, z0+h*0.38), v3(x+w*0.9, y-w*0.15, z0+h*0.45))
	}
}

func (k *fwdBK) kindProp(kind BKind, i int, x, y float64) bool {
	m := k.m
	z := 0.06
	bm := k.c.F != nil && k.c.F.Key == "fhb_horned"
	ix, iy := -math.Copysign(1, x), -math.Copysign(1, y)
	switch kind {
	case BBarracks, BArchery, BCastle, BSpecA:
		switch i {
		case 0:
			k.beam(v3(x, y, z), v3(x, y, z+0.34), 0.014, fwdWoodD)
			k.beam(v3(x, y+iy*0.3, z), v3(x, y+iy*0.3, z+0.34), 0.014, fwdWoodD)
			k.beam(v3(x, y, z+0.3), v3(x, y+iy*0.3, z+0.3), 0.012, fwdWoodD)
			for j := 0; j < 4; j++ {
				p := v3(x+ix*0.05, y+iy*(0.04+0.075*float64(j)), z)
				if j%2 == 0 {
					fwdPolearm(m, fwdWF(p, v3(-ix*0.12, 0, 1)), 1, 0, 0.5, j/2, fwdSteel, fwdWood)
				} else {
					fwdSword(m, p.Add(v3(0, 0, 0.05)), v3(-ix*0.12, 0, 1), 1, 0.32, 0.022, 0, fwdSteel, fwdBrass)
				}
			}
		case 1:
			k.beam(v3(x, y, z), v3(x, y, z+0.42), 0.016, fwdWoodD)
			k.beam(v3(x, y-0.14, z+0.32), v3(x, y+0.14, z+0.32), 0.013, fwdWoodD)
			m.SetMat(MatCloth)
			dtBlobAt(m, v3(x, y, z+0.27), 0.05, 0.065, 0.085, 7, hexc(0x8a7a58))
			dtBlobAt(m, v3(x, y, z+0.43), 0.04, 0.04, 0.045, 7, hexc(0x9a8a68))
			fwdShield(m, Frame{v3(x+ix*0.05, y+0.11, z+0.3), v3(ix, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}, 0.5, 0, k.c.PC, fwdIron, fwdIron)
		default:
			k.armorStand(x, y, 1, ternRGB(bm, fwdRust, fwdCHIron.Scale(1.3)), fwdBrass)
			k.flag(x+ix*0.2, y, z, 0.75)
		}
	case BStable, BNursery, BAirbase, BSpecB:
		switch i {
		case 0:
			m.SetMat(MatPlank)
			m.BevelBox(WorldFrame().At(x, y+iy*0.12, z+0.05), 0.06, 0.16, 0.05, 0.01, fwdWood, fwdWoodD)
			m.SetMat(MatThatch)
			dtBlobAt(m, v3(x+ix*0.2, y, z+0.07), 0.1, 0.1, 0.08, 7, hexc(0x9a8448))
			dtBlobAt(m, v3(x+ix*0.2, y+iy*0.16, z+0.06), 0.08, 0.09, 0.07, 7, hexc(0x8a7640))
		case 1:
			for _, d := range []float64{0, 0.26} {
				k.beam(v3(x, y+iy*d, z), v3(x, y+iy*d, z+0.26), 0.018, fwdWoodD)
			}
			k.beam(v3(x, y, z+0.22), v3(x, y+iy*0.26, z+0.22), 0.012, fwdWoodD)
			m.SetMat(MatMetal)
			m.Torus(v3(x+ix*0.02, y+iy*0.13, z+0.17), v3(1, 0, 0), 0.03, 0.006, 6, 3, fwdIron)
			k.skulls(x+ix*0.18, y+iy*0.1, z, 3, 0.9)
		default:
			k.cage(x, y+iy*0.05, 1)
		}
	case BBlacksmith, BSiege:
		switch i {
		case 0:
			m.SetMat(MatMetal)
			m.BevelBox(WorldFrame().At(x, y, z+0.16), 0.1, 0.045, 0.03, 0.01, fwdIron, fwdSteel)
			m.BevelBox(WorldFrame().At(x, y, z+0.08), 0.04, 0.035, 0.07, 0.01, fwdIron.Scale(0.8), fwdIron)
			m.SetMat(MatRock)
			for j := 0; j < 5; j++ {
				a := float64(j) * 1.3
				m.BevelBox(WorldFrame().At(x+ix*0.2+math.Cos(a)*0.05, y+iy*0.05+math.Sin(a)*0.05, z+0.03+0.03*float64(j/3)).Yaw(a), 0.035, 0.03, 0.03, 0.01, hexc(0x1e1c1c), hexc(0x2c2828))
			}
			m.GlowDot(hexc(0xff7030), v3(x+ix*0.2, y+iy*0.05, z+0.09), 0.02)
		case 1:
			k.barrel(x, y, z, 0.15)
			m.SetMat(MatMetal)
			for j := 0; j < 6; j++ {
				m.BevelBox(WorldFrame().At(x+ix*0.2, y+iy*(0.02+0.07*float64(j%3)), z+0.02+0.035*float64(j/3)), 0.07, 0.028, 0.016, 0.005, fwdIron.Scale(1.1), fwdSteel)
			}
		default:
			k.beam(v3(x-0.08, y, z), v3(x, y, z+0.2), 0.014, fwdWoodD)
			k.beam(v3(x+0.08, y, z), v3(x, y, z+0.2), 0.014, fwdWoodD)
			m.SetMat(MatRock)
			m.Torus(v3(x, y+iy*0.03, z+0.2), v3(0, 1, 0), 0.1, 0.035, 10, 4, hexc(0x8a8884))
			k.crate(x+ix*0.22, y, z, 0.16)
		}
	case BMarket, BDock, BMill, BHouse:
		switch i {
		case 0:
			k.crate(x, y, z, 0.18)
			k.crate(x+ix*0.2, y+iy*0.04, z, 0.15)
			k.crate(x+ix*0.08, y+iy*0.02, z+0.17, 0.13)
		case 1:
			k.barrel(x, y, z, 0.13)
			k.barrel(x+ix*0.17, y, z, 0.12)
			m.SetMat(MatCloth)
			for j := 0; j < 3; j++ {
				dtBlobAt(m, v3(x+ix*0.06*float64(j), y+iy*0.2, z+0.05+0.05*float64(j%2)), 0.06, 0.08, 0.05, 6, hexc(0x8a7a5c).Scale(0.9+0.1*float64(j)))
			}
		default:
			m.SetMat(MatPlank)
			m.BevelBox(WorldFrame().At(x, y+iy*0.1, z+0.13), 0.1, 0.17, 0.02, 0.006, fwdWood, fwdWood.Scale(1.15))
			m.BevelBox(WorldFrame().At(x, y+iy*0.1, z+0.18), 0.1, 0.17, 0.035, 0.006, fwdWoodD, fwdWood)
			for _, s := range []float64{-1, 1} {
				m.SetMat(MatPlank)
				m.Torus(v3(x+s*0.115, y+iy*0.1, z+0.09), v3(1, 0, 0), 0.075, 0.014, 10, 3, fwdWoodD)
			}
			k.beam(v3(x, y+iy*0.27, z+0.13), v3(x, y+iy*0.45, z+0.06), 0.01, fwdWoodD)
			k.crate(x, y+iy*0.08, z+0.2, 0.12)
		}
	case BUniversity, BMonastery, BTech, BWonder:
		switch i {
		case 0:
			k.beam(v3(x, y, z), v3(x, y, z+0.22), 0.016, fwdWoodD)
			m.SetMat(MatPaint)
			m.BevelBox(WorldFrame().At(x, y, z+0.24).Pitch(0.4), 0.05, 0.075, 0.008, 0.003, hexc(0x5a2a2a), hexc(0xd8ccb0))
			m.Rod(v3(x+ix*0.14, y, z), v3(x+ix*0.14, y, z+0.16), 0.012, 0.01, 5, hexc(0xd8d0b8))
			m.GlowDot(k.glow, v3(x+ix*0.14, y, z+0.19), 0.022)
		case 1:
			for j := 0; j < 3; j++ {
				k.monolith(x+ix*0.13*float64(j), y+iy*0.1*float64(j%2), z-0.02, 0.24+0.06*float64(j%2), 0.045, k.stone.Scale(0.9), v3(0, 0, 0), k.glow)
			}
		default:
			k.brazier(x, y, z, 1.3, k.glow)
			k.brazier(x+ix*0.3, y, z, 1.0, k.glow)
		}
	case BLumber, BMining, BTownCenter:
		switch i {
		case 0:
			for j := 0; j < 6; j++ {
				zz := z + 0.04 + 0.07*float64(j/3)
				yy := y + iy*(0.02+0.08*float64(j%3)+0.04*float64(j/3))
				k.log(v3(x-0.14, yy, zz), v3(x+0.14, yy, zz), 0.036, fwdWood.Scale(0.9+0.1*float64(j%2)))
			}
		case 1:
			m.SetMat(MatBark)
			m.Lathe(x, y, z, 0.12, [][2]float64{{0, 0.1}, {0.2, 0.08}, {1, 0.075}}, 8, fwdWood, true)
			fwdAxe(m, v3(x, y, z+0.1), v3(0.3*ix, 0.2, 1), 1, 0.3, 0.09, false, fwdSteel, fwdWoodD)
			k.rockPile(x+ix*0.24, y+iy*0.05, 0.8, 4)
		default:
			k.flag(x, y, z, 0.85)
			k.brazier(x+ix*0.22, y+iy*0.1, z, 1.1, k.glow)
		}
	default:
		return false
	}
	return true
}
