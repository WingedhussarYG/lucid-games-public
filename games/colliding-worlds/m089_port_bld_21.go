package main

import (
	"math"
	"sort"
)

func (b *gdmB) dress(x, y, z0, hx, hy, h float64, col RGB) {
	b.dressF(WorldFrame().At(x, y, z0+h/2), hx, hy, h/2, col)
}

func (b *gdmB) dressF(f Frame, hx, hy, hz float64, col RGB) {
	if math.Min(hx, hy) < 0.06 || hz < 0.035 {
		return
	}
	ln := gdmLineCol(col)
	w := 0.0035
	e := 0.006
	h := 2 * hz
	o := b.m.SetMat(MatFlat)
	for side := 0; side < 4; side++ {
		ax := []V3{f.X, f.Y, f.X.Mul(-1), f.Y.Mul(-1)}[side]
		if ax.X+ax.Y < -0.2 || math.Abs(ax.Z) > 0.5 {
			continue
		}
		d, l := hx, hy
		tg := f.Y
		if side%2 == 1 {
			d, l = hy, hx
			tg = f.X
		}
		P := func(u, z, off float64) V3 {
			return f.O.Add(ax.Mul(d + off)).Add(tg.Mul(u)).Add(f.Z.Mul(z))
		}
		n := max(1, int(l*2/0.11))
		rows := max(1, int(h/0.1))
		for i := 1; i < n; i++ {
			u := -l + 2*l*float64(i)/float64(n)
			b.m.Groove(P(u, -hz+e, 0), P(u, hz-e, 0), ax, w, ln)
		}
		for j := 1; j <= rows; j++ {
			z := -hz + h*float64(j)/float64(rows+1)
			b.m.Groove(P(-l+e, z, 0), P(l-e, z, 0), ax, w, ln)
		}
		for i := 0; i < n; i++ {
			for j := 0; j <= rows; j++ {
				if dtHash(i*7+int(f.O.X*100)+side*5, j*3+int(f.O.Y*100)) < 0.65 {
					continue
				}
				u0 := -l + 2*l*float64(i)/float64(n) + 0.012
				u1 := -l + 2*l*float64(i+1)/float64(n) - 0.012
				za := -hz + h*float64(j)/float64(rows+1) + 0.012
				zb := -hz + h*float64(j+1)/float64(rows+1) - 0.012
				if zb-za < 0.02 || u1-u0 < 0.02 {
					continue
				}
				pc := col.Scale(0.92)
				b.m.Face(pc, P(u0, za, 0.006), P(u1, za, 0.006), P(u1, zb, 0.006), P(u0, zb, 0.006))
				b.m.Face(pc.Scale(1.12), P(u0, zb, 0), P(u1, zb, 0), P(u1, zb, 0.006), P(u0, zb, 0.006))
				b.m.Face(pc.Scale(0.8), P(u0, za, 0), P(u0, za, 0.006), P(u1, za, 0.006), P(u1, za, 0))
				b.m.Face(pc.Scale(0.9), P(u0, za, 0), P(u0, zb, 0), P(u0, zb, 0.006), P(u0, za, 0.006))
				b.m.Face(pc.Scale(0.9), P(u1, za, 0), P(u1, za, 0.006), P(u1, zb, 0.006), P(u1, zb, 0))
			}
		}
		b.m.SetMat(MatMetal)
		for i := 0; i <= n; i++ {
			u := -l + 2*l*float64(i)/float64(n)
			if u < -l+0.02 || u > l-0.02 {
				continue
			}
			b.m.Stud(P(u, -hz+0.018, 0.001), ax, 0.006, 0.004, b.metal)
		}
		b.m.SetMat(MatFlat)
	}
	if math.Min(hx, hy) >= 0.09 && hz >= 0.05 && f.Z.Z > 0.9 {
		b.massTrim(f, hx, hy, hz, col)
	}
	if f.Z.Z > 0.9 {
		n := max(1, int(hx*2/0.12))
		for i := 1; i < n; i++ {
			xx := -hx + 2*hx*float64(i)/float64(n)
			b.m.Groove(f.P(xx, -hy+e, hz), f.P(xx, hy-e, hz), f.Z, w, ln)
		}
	}
	b.m.SetMat(o)
}

func (b *gdmB) bevel(f Frame, hx, hy, hz, bv float64, side, top RGB) {
	b.m.BevelBox(f, hx, hy, hz, bv, side, top)
	if side.R+side.G+side.B > 0.6 {
		b.dressF(f, hx, hy, hz, side)
	}
}

func (b *gdmB) ext(f Frame, prof [][2]float64, y0, y1, bv float64, side, cap RGB) {
	b.m.Extrude(f, prof, y0, y1, bv, side, cap)
	if side.R+side.G+side.B > 0.6 && y1-y0 > 0.06 {
		b.extDress(f, prof, y0, y1, side)
	}
}

func (b *gdmB) extDress(f Frame, pts [][2]float64, y0, y1 float64, col RGB) {
	for _, yy := range []float64{y0, y1} {
		n := f.Y
		if yy == y0 {
			n = n.Mul(-1)
		}
		if n.X+n.Y < -0.2 {
			continue
		}
		off := 0.0015
		if yy == y0 {
			off = -off
		}
		b.capGrid(func(u, v float64) V3 {
			return f.P(u, yy+off, v)
		}, n, pts, 0.1, col)
	}
	sg := 1.0
	if polyArea2(pts) < 0 {
		sg = -1
	}
	ln := gdmLineCol(col)
	o := b.m.SetMat(MatFlat)
	for i := range pts {
		p, q := pts[i], pts[(i+1)%len(pts)]
		dx, dz := q[0]-p[0], q[1]-p[1]
		l := math.Hypot(dx, dz)
		if l < 0.08 {
			continue
		}
		n := f.X.Mul(sg * dz / l).Add(f.Z.Mul(-sg * dx / l))
		if n.X+n.Y < -0.2 && n.Z < 0.3 {
			continue
		}
		k := max(1, int((y1-y0)/0.1))
		for j := 1; j <= k; j++ {
			yy := y0 + (y1-y0)*float64(j)/float64(k+1)
			b.m.Groove(f.P(p[0], yy, p[1]).Add(n.Mul(0.0015)), f.P(q[0], yy, q[1]).Add(n.Mul(0.0015)), n, 0.0035, ln)
		}
	}
	b.m.SetMat(o)
}

type gdmFaceInfo struct {
	c, n   V3
	sx, sy float64
}

func (b *gdmB) faces() []gdmFaceInfo {
	var out []gdmFaceInfo
	for _, p := range b.m.Parts {
		for _, f := range p.F {
			if len(f.P) < 3 {
				continue
			}
			var c V3
			lo, hi := f.P[0], f.P[0]
			for _, q := range f.P {
				c = c.Add(q)
				lo = v3(math.Min(lo.X, q.X), math.Min(lo.Y, q.Y), math.Min(lo.Z, q.Z))
				hi = v3(math.Max(hi.X, q.X), math.Max(hi.Y, q.Y), math.Max(hi.Z, q.Z))
			}
			c = c.Mul(1 / float64(len(f.P)))
			out = append(out, gdmFaceInfo{c: c, n: faceNormal(f.P), sx: hi.X - lo.X, sy: hi.Y - lo.Y})
		}
	}
	return out
}

func gdmFree(fs []gdmFaceInfo, x, y, r, zmin float64) bool {
	for _, f := range fs {
		if f.c.Z <= zmin {
			continue
		}
		if math.Abs(f.c.X-x) < r+f.sx/2 && math.Abs(f.c.Y-y) < r+f.sy/2 {
			return false
		}
	}
	return true
}

func gdmRoofSpots(fs []gdmFaceInfo) []gdmFaceInfo {
	var rs []gdmFaceInfo
	for _, f := range fs {
		if f.n.Z > 0.97 && f.c.Z > 0.12 && f.sx > 0.14 && f.sy > 0.14 && math.Abs(f.c.X) < 0.42 && math.Abs(f.c.Y) < 0.42 {
			rs = append(rs, f)
		}
	}
	sort.Slice(rs, func(i, j int) bool {
		return rs[i].sx*rs[i].sy > rs[j].sx*rs[j].sy
	})
	return rs
}

func gdmRoofFree(fs []gdmFaceInfo, x, y, r, z float64) bool {
	return gdmFree(fs, x, y, r, z+0.008)
}

func (b *gdmB) ageDress(k BKind) {
	if b.age <= 0 {
		return
	}
	fs := b.faces()
	fac := b.c.F.Key
	roofs := gdmRoofSpots(fs)
	used := 0
	for _, r := range roofs {
		if used >= 2 {
			break
		}
		cx, cy := r.c.X-r.sx*0.18, r.c.Y-r.sy*0.18
		rw := math.Min(0.11, math.Min(r.sx, r.sy)*0.35)
		if !gdmRoofFree(fs, cx, cy, rw*0.7, r.c.Z) {
			continue
		}
		used++
		b.roofUnit(cx, cy, r.c.Z, rw)
		if b.age >= 2 && used == 1 {
			ax, ay := r.c.X+r.sx*0.3, r.c.Y+r.sy*0.3
			if gdmRoofFree(fs, ax, ay, 0.03, r.c.Z) {
				b.mast(ax, ay, r.c.Z, 0.16, 0.022, hexc(0xff4030))
			}
		}
		if b.age >= 3 && used == 1 {
			dx, dy := r.c.X+r.sx*0.3, r.c.Y-r.sy*0.28
			if gdmRoofFree(fs, dx, dy, 0.05, r.c.Z) {
				b.dish(dx, dy, r.c.Z, 0.06, 0.055, 0.6)
			}
		}
	}
	type spot struct{ x, y float64 }
	var spots []spot
	for i := 0; i < 24; i++ {
		a := float64(i)/24*2*math.Pi + 0.13
		rx, ry := math.Cos(a)*0.41, math.Sin(a)*0.41
		rx = math.Max(-0.42, math.Min(0.42, rx*1.15))
		ry = math.Max(-0.42, math.Min(0.42, ry*1.15))
		spots = append(spots, spot{rx, ry})
	}
	sort.SliceStable(spots, func(i, j int) bool {
		return spots[i].x+spots[i].y > spots[j].x+spots[j].y
	})
	want := []int{0, 2, 4, 6}[min(3, b.age)]
	placed := 0
	for i, s := range spots {
		if placed >= want {
			break
		}
		if !gdmFree(fs, s.x, s.y, 0.045, 0.04) {
			continue
		}
		gz := b.groundAt(fs, s.x, s.y)
		switch (placed + i) % 3 {
		case 0:
			b.crates(s.x, s.y, gz, fac)
		case 1:
			if b.age >= 2 {
				b.lampPost(s.x, s.y, gz, fac)
			} else {
				b.drums(s.x, s.y, gz, fac)
			}
		default:
			if b.age >= 2 {
				b.barrier(s.x, s.y, gz, math.Atan2(s.y, s.x)+math.Pi/2, fac)
			} else {
				b.drums(s.x, s.y, gz, fac)
			}
		}
		placed++
		fs = append(fs, gdmFaceInfo{c: v3(s.x, s.y, 0.1), n: v3(0, 0, 1), sx: 0.08, sy: 0.08})
	}
	extra := []int{0, 0, 1, 2}[min(3, b.age)]
	cand := []spot{{0.37, -0.37}, {-0.37, 0.37}, {0.37, 0.37}, {-0.37, -0.37}, {0.38, 0}, {0, 0.38}, {0.38, -0.18}, {-0.18, 0.38}, {0.38, 0.18}, {0.18, 0.38}, {-0.38, 0}, {0, -0.38}}
	for _, s := range cand {
		if extra == 0 {
			break
		}
		if !gdmFree(fs, s.x, s.y, 0.07, 0.045) {
			continue
		}
		gz := b.groundAt(fs, s.x, s.y)
		if extra == 2 && b.age >= 3 {
			b.annex(s.x, s.y, gz, fac)
		} else if b.age >= 3 {
			b.tankOrGun(s.x, s.y, gz, fac)
		} else {
			b.annex(s.x, s.y, gz, fac)
		}
		extra--
		fs = append(fs, gdmFaceInfo{c: v3(s.x, s.y, 0.1), n: v3(0, 0, 1), sx: 0.18, sy: 0.18})
	}
	if b.age >= 3 {
		for _, s := range spots {
			if gdmFree(fs, s.x, s.y, 0.04, 0.04) {
				b.bltMast(s.x, s.y, b.groundAt(fs, s.x, s.y))
				break
			}
		}
	}
	_ = k
}

func (b *gdmB) groundAt(fs []gdmFaceInfo, x, y float64) float64 {
	z := 0.0
	for _, f := range fs {
		if f.n.Z > 0.97 && f.c.Z < 0.05 && math.Abs(f.c.X-x) < f.sx/2 && math.Abs(f.c.Y-y) < f.sy/2 && f.c.Z > z {
			z = f.c.Z
		}
	}
	return z
}

func (b *gdmB) roofUnit(x, y, z, r float64) {
	b.box(x, y, z, r, r*0.75, r*0.55, b.dark.Scale(1.9))
	o := b.m.SetMat(MatFlat)
	for i := 0; i < 4; i++ {
		zz := z + r*0.1 + float64(i)*r*0.1
		b.m.Face(b.dark, v3(x+r+0.001, y-r*0.6, zz), v3(x+r+0.001, y+r*0.6, zz), v3(x+r+0.001, y+r*0.6, zz+r*0.05), v3(x+r+0.001, y-r*0.6, zz+r*0.05))
	}
	b.m.SetMat(MatMetal)
	b.m.Lathe(x, y, z+r*0.55, 0.012, [][2]float64{{0, r * 0.5}, {1, r * 0.5}}, 12, b.metal, false)
	b.m.SetMat(MatFlat)
	var ring []V3
	for i := 0; i < 10; i++ {
		a := float64(i) / 10 * 2 * math.Pi
		ring = append(ring, v3(x+math.Cos(a)*r*0.44, y+math.Sin(a)*r*0.44, z+r*0.55+0.006))
	}
	b.m.Face(hexc(0x0c0e12), ring...)
	b.m.SetMat(o)
	b.m.Rod(v3(x-r*0.4, y, z+r*0.55+0.01), v3(x+r*0.4, y, z+r*0.55+0.01), 0.004, 0.004, 4, b.metal)
}

func (b *gdmB) crates(x, y, z float64, fac string) {
	switch fac {
	case "sn_rebels":
		b.box(x, y, z, 0.03, 0.025, 0.04, hexc(0x55684a))
		b.box(x+0.035, y-0.02, z, 0.022, 0.022, 0.03, hexc(0x6a3c54))
		b.box(x, y, z+0.04, 0.02, 0.018, 0.02, hexc(0x55684a).Scale(1.15))
	case "sn_council":
		b.ngon(x, y, z, 0.04, 0.032, 0.032, 6, 0, hexc(0x8a8fa8))
		b.ngon(x+0.04, y-0.025, z, 0.03, 0.024, 0.024, 6, 0.3, hexc(0x58a888))
		b.lamp(x, y, z+0.044, 0.008, b.glow)
	default:
		b.box(x, y, z, 0.03, 0.026, 0.035, hexc(0xd8d6c8))
		b.box(x, y+0.005, z+0.036, 0.004, 0.027, 0.001, hexc(0x2c5fa8))
		b.box(x+0.038, y-0.018, z, 0.024, 0.024, 0.028, hexc(0x8a8f7c))
		b.box(x+0.005, y+0.002, z+0.035, 0.02, 0.02, 0.022, hexc(0xd8d6c8).Scale(0.92))
	}
}

func (b *gdmB) drums(x, y, z float64, fac string) {
	col := hexc(0x3f6aa8)
	switch fac {
	case "sn_rebels":
		col = hexc(0x55684a)
	case "sn_council":
		col = hexc(0xc87848)
	}
	for i, p := range [][2]float64{{0, 0}, {0.03, 0.012}, {0.012, -0.03}} {
		b.m.Lathe(x+p[0], y+p[1], z, 0.045, [][2]float64{{0, 0.014}, {0.1, 0.016}, {0.5, 0.015}, {0.9, 0.016}, {1, 0.014}}, 10, col.Scale(1+0.08*float64(i)), true)
		b.m.Lathe(x+p[0], y+p[1], z+0.022, 0.004, [][2]float64{{0, 0.0165}, {1, 0.0165}}, 10, hexc(0xe8c23a), false)
	}
}

func (b *gdmB) lampPost(x, y, z float64, fac string) {
	b.pipe(v3(x, y, z), v3(x, y, z+0.16), 0.006, b.metal)
	b.box(x, y, z, 0.014, 0.014, 0.012, b.dark.Scale(1.6))
	col := hexc(0xfff0b0)
	if fac == "sn_rebels" {
		col = hexc(0xff8a70)
	} else if fac == "sn_council" {
		col = b.glow
	}
	b.m.Rod(v3(x, y, z+0.16), v3(x+0.03, y, z+0.165), 0.004, 0.004, 4, b.metal)
	b.box(x+0.035, y, z+0.152, 0.012, 0.01, 0.008, b.dark.Scale(1.4))
	b.lamp(x+0.035, y, z+0.146, 0.012, col)
}

func (b *gdmB) barrier(x, y, z, yaw float64, fac string) {
	switch fac {
	case "sn_rebels":
		b.boxR(x, y, z, 0.045, 0.012, 0.04, yaw, hexc(0x6a3c54))
		for _, s := range []float64{-1, 0, 1} {
			p := v3(x+math.Cos(yaw)*s*0.03, y+math.Sin(yaw)*s*0.03, z+0.04)
			b.spike(p, v3(0, 0, 1), 0.04, 0.01, hexc(0x8a9a7c))
		}
	case "sn_council":
		b.boxR(x, y, z, 0.045, 0.012, 0.035, yaw, hexc(0x8a8fa8))
		b.boxR(x, y, z+0.035, 0.044, 0.013, 0.006, yaw, b.glow.Scale(0.8))
	default:
		b.boxR(x, y, z, 0.045, 0.014, 0.035, yaw, hexc(0xc8ccc4))
		for i := 0; i < 3; i++ {
			s := -0.03 + 0.03*float64(i)
			b.boxR(x+math.Cos(yaw)*s, y+math.Sin(yaw)*s, z+0.012, 0.008, 0.015, 0.014, yaw, ternRGB(i%2 == 0, hexc(0xe8c23a), hexc(0x23262b)))
		}
	}
}

func (b *gdmB) bltMast(x, y, z float64) {
	b.box(x, y, z, 0.02, 0.02, 0.012, b.dark.Scale(1.6))
	b.pipe(v3(x, y, z), v3(x, y, z+0.26), 0.007, b.metal)
	for _, s := range []float64{-1, 1} {
		b.m.Rod(v3(x, y, z+0.24), v3(x+0.02, y+s*0.025, z+0.25), 0.004, 0.004, 4, b.metal)
		b.box(x+0.024, y+s*0.03, z+0.24, 0.012, 0.012, 0.018, b.dark.Scale(1.5))
		b.lamp(x+0.037, y+s*0.03, z+0.25, 0.012, hexc(0xfff6d0))
	}
	b.lamp(x, y, z+0.27, 0.008, hexc(0xff4030))
}

func polySpans(poly [][2]float64, c float64, axis int) [][2]float64 {
	var xs []float64
	a, o := 1, 0
	if axis == 1 {
		a, o = 0, 1
	}
	for i := range poly {
		p, q := poly[i], poly[(i+1)%len(poly)]
		if (p[a] <= c && q[a] > c) || (q[a] <= c && p[a] > c) {
			t := (c - p[a]) / (q[a] - p[a])
			xs = append(xs, p[o]+(q[o]-p[o])*t)
		}
	}
	sort.Float64s(xs)
	var out [][2]float64
	for i := 0; i+1 < len(xs); i += 2 {
		out = append(out, [2]float64{xs[i], xs[i+1]})
	}
	return out
}

func (b *gdmB) capGrid(P func(u, v float64) V3, n V3, poly [][2]float64, step float64, col RGB) {
	lo, hi := poly[0], poly[0]
	for _, p := range poly {
		lo = [2]float64{math.Min(lo[0], p[0]), math.Min(lo[1], p[1])}
		hi = [2]float64{math.Max(hi[0], p[0]), math.Max(hi[1], p[1])}
	}
	if hi[0]-lo[0] < 0.1 || hi[1]-lo[1] < 0.07 {
		return
	}
	ln := gdmLineCol(col)
	e := 0.01
	o := b.m.SetMat(MatFlat)
	for axis := 0; axis < 2; axis++ {
		a0, a1 := lo[1], hi[1]
		if axis == 1 {
			a0, a1 = lo[0], hi[0]
		}
		k := max(1, int((a1-a0)/step))
		for i := 1; i <= k; i++ {
			c := a0 + (a1-a0)*float64(i)/float64(k+1)
			for _, s := range polySpans(poly, c, axis) {
				if s[1]-s[0] < 2*e+0.01 {
					continue
				}
				if axis == 0 {
					b.m.Groove(P(s[0]+e, c), P(s[1]-e, c), n, 0.0035, ln)
				} else {
					b.m.Groove(P(c, s[0]+e), P(c, s[1]-e), n, 0.0035, ln)
				}
			}
		}
	}
	b.m.SetMat(o)
}

func (b *gdmB) profDress(y, hy float64, col RGB, pts [][2]float64) {
	if hy < 0.05 {
		return
	}
	b.capGrid(func(u, v float64) V3 {
		return v3(u, y+hy+0.0015, v)
	}, v3(0, 1, 0), pts, 0.1, col)
	sg := 1.0
	if polyArea2(pts) < 0 {
		sg = -1
	}
	ln := gdmLineCol(col)
	o := b.m.SetMat(MatFlat)
	for i := range pts {
		p, q := pts[i], pts[(i+1)%len(pts)]
		dx, dz := q[0]-p[0], q[1]-p[1]
		l := math.Hypot(dx, dz)
		if l < 0.08 {
			continue
		}
		nx, nz := sg*dz/l, -sg*dx/l
		if nx < 0.3 && nz < 0.3 {
			continue
		}
		n := v3(nx, 0, nz)
		k := max(1, int(2*hy/0.1))
		for j := 1; j <= k; j++ {
			yy := y - hy + 2*hy*float64(j)/float64(k+1)
			b.m.Groove(v3(p[0], yy, p[1]).Add(n.Mul(0.0015)), v3(q[0], yy, q[1]).Add(n.Mul(0.0015)), n, 0.0035, ln)
		}
	}
	b.m.SetMat(o)
}

func (b *gdmB) planDress(z0, z1 float64, col, top RGB, pts [][2]float64) {
	h := z1 - z0
	if h < 0.06 {
		return
	}
	sg := 1.0
	if polyArea2(pts) < 0 {
		sg = -1
	}
	ln := gdmLineCol(col)
	o := b.m.SetMat(MatFlat)
	for i := range pts {
		p, q := pts[i], pts[(i+1)%len(pts)]
		dx, dy := q[0]-p[0], q[1]-p[1]
		l := math.Hypot(dx, dy)
		if l < 0.08 {
			continue
		}
		nx, ny := sg*dy/l, -sg*dx/l
		if nx < 0.3 && ny < 0.3 {
			continue
		}
		n := v3(nx, ny, 0)
		k := max(1, int(l/0.11))
		for j := 1; j <= k; j++ {
			t := float64(j) / float64(k+1)
			x, y := p[0]+dx*t, p[1]+dy*t
			b.m.Groove(v3(x, y, z0+0.008).Add(n.Mul(0.0015)), v3(x, y, z1-0.008).Add(n.Mul(0.0015)), n, 0.0035, ln)
		}
		rows := max(1, int(h/0.1))
		for j := 1; j <= rows; j++ {
			z := z0 + h*float64(j)/float64(rows+1)
			b.m.Groove(v3(p[0], p[1], z).Add(n.Mul(0.0015)), v3(q[0], q[1], z).Add(n.Mul(0.0015)), n, 0.0035, ln)
		}
	}
	b.m.SetMat(o)
	b.capGrid(func(u, v float64) V3 {
		return v3(u, v, z1+0.0015)
	}, v3(0, 0, 1), pts, 0.12, top)
}

func (b *gdmB) ringDress(x, y, z0 float64, n int, rot float64, col RGB, prof [][2]float64) {
	if len(prof) < 2 {
		return
	}
	top := prof[len(prof)-1][0]
	rmax := 0.0
	for _, p := range prof {
		rmax = math.Max(rmax, p[1])
	}
	if top < 0.12 || rmax < 0.04 {
		return
	}
	ln := gdmLineCol(col)
	o := b.m.SetMat(MatFlat)
	k := max(1, int(top/0.1))
	for j := 1; j <= k; j++ {
		h := top * float64(j) / float64(k+1)
		r := prof[0][1]
		for i := 1; i < len(prof); i++ {
			if h <= prof[i][0] {
				t := (h - prof[i-1][0]) / math.Max(1e-6, prof[i][0]-prof[i-1][0])
				r = prof[i-1][1] + (prof[i][1]-prof[i-1][1])*t
				break
			}
		}
		if r < 0.03 {
			continue
		}
		for i := 0; i < n; i++ {
			a0 := rot + float64(i)/float64(n)*2*math.Pi
			a1 := rot + float64(i+1)/float64(n)*2*math.Pi
			am := (a0 + a1) / 2
			if math.Cos(am)+math.Sin(am) < -0.2 {
				continue
			}
			nr := v3(math.Cos(am), math.Sin(am), 0)
			rr := r + 0.002
			b.m.Groove(v3(x+math.Cos(a0)*rr, y+math.Sin(a0)*rr, z0+h), v3(x+math.Cos(a1)*rr, y+math.Sin(a1)*rr, z0+h), nr, 0.0035, ln)
		}
	}
	if top >= 0.16 && rmax >= 0.06 {
		h1, r1 := top*0.85, prof[len(prof)-1][1]
		for j := 1; j < len(prof); j++ {
			if prof[j][0] > 0.05 {
				h1, r1 = math.Min(h1, prof[j][0]), prof[j][1]
				break
			}
		}
		cs := math.Cos(math.Pi / float64(n))
		for i := 0; i < n; i++ {
			am := rot + (float64(i)+0.5)/float64(n)*2*math.Pi
			if math.Cos(am)+math.Sin(am) < 0 {
				continue
			}
			c, sn := math.Cos(am), math.Sin(am)
			tg, out := v3(-sn, c, 0), v3(c, sn, 0)
			p0 := v3(x+c*(prof[0][1]*cs+0.002), y+sn*(prof[0][1]*cs+0.002), z0+0.01)
			p1 := v3(x+c*(r1*cs+0.002), y+sn*(r1*cs+0.002), z0+h1-0.01)
			w, t := 0.006, 0.006
			b.m.Face(col.Scale(1.05), p0.Add(tg.Mul(-w)).Add(out.Mul(t)), p0.Add(tg.Mul(w)).Add(out.Mul(t)), p1.Add(tg.Mul(w)).Add(out.Mul(t)), p1.Add(tg.Mul(-w)).Add(out.Mul(t)))
			b.m.Face(col.Scale(0.8), p0.Add(tg.Mul(-w)), p0.Add(tg.Mul(-w)).Add(out.Mul(t)), p1.Add(tg.Mul(-w)).Add(out.Mul(t)), p1.Add(tg.Mul(-w)))
			b.m.Face(col.Scale(0.9), p0.Add(tg.Mul(w)), p1.Add(tg.Mul(w)), p1.Add(tg.Mul(w)).Add(out.Mul(t)), p0.Add(tg.Mul(w)).Add(out.Mul(t)))
		}
	}
	b.frustumPanels(x, y, z0, n, rot, col, prof)
	b.m.SetMat(o)
}

func gdmWallSeams(m *Mesh, fr Frame, hl, ht, h float64, col RGB) {
	ln := col.Scale(0.6)
	o := m.SetMat(MatFlat)
	for _, s := range []float64{-1, 1} {
		n := fr.Y.Mul(s)
		k := max(1, int(hl*2/0.2))
		for i := 1; i < k+1; i++ {
			u := -hl + 2*hl*float64(i)/float64(k+1)
			m.Groove(fr.P(u, s*(ht+0.001), -h/2+0.03), fr.P(u, s*(ht+0.001), h/2-0.03), n, 0.008, ln)
		}
		for _, z := range []float64{-h * 0.1, h * 0.25} {
			m.Groove(fr.P(-hl+0.03, s*(ht+0.001), z), fr.P(hl-0.03, s*(ht+0.001), z), n, 0.008, ln)
		}
		m.SetMat(MatMetal)
		for i := 0; i <= k+1; i++ {
			u := -hl + 2*hl*float64(i)/float64(k+1)
			if u < -hl+0.03 || u > hl-0.03 {
				continue
			}
			m.Stud(fr.P(u, s*(ht+0.001), -h/2+0.06), n, 0.014, 0.008, col.Scale(0.8))
		}
		m.SetMat(MatFlat)
	}
	m.SetMat(o)
}

func (b *gdmB) massTrim(f Frame, hx, hy, hz float64, col RGB) {
	o := b.m.SetMat(MatPaint)
	b.m.BevelBox(f.At(0, 0, -hz+0.018), hx+0.008, hy+0.008, 0.018, 0.005, col.Scale(0.7), col.Scale(0.78))
	b.m.BevelBox(f.At(0, 0, hz-0.01), hx+0.006, hy+0.006, 0.01, 0.004, col.Scale(1.12), col.Scale(1.18))
	vent, pipe := -1, -1
	for side := 0; side < 4; side++ {
		ax := []V3{f.X, f.Y, f.X.Mul(-1), f.Y.Mul(-1)}[side]
		if ax.X+ax.Y < 0.3 {
			continue
		}
		if vent < 0 {
			vent = side
		} else if pipe < 0 {
			pipe = side
		}
	}
	face := func(side int) (V3, V3, float64, float64) {
		ax := []V3{f.X, f.Y, f.X.Mul(-1), f.Y.Mul(-1)}[side]
		d, l, tg := hx, hy, f.Y
		if side%2 == 1 {
			d, l, tg = hy, hx, f.X
		}
		return ax, tg, d, l
	}
	seed := dtHash(int(f.O.X*131), int(f.O.Y*173))
	if vent >= 0 {
		ax, tg, d, l := face(vent)
		u := l * (0.55 - 0.3*seed)
		vh, vw := math.Min(0.05, hz*0.5), math.Min(0.06, l*0.3)
		z := -hz + 0.05
		P := func(uu, zz, off float64) V3 {
			return f.O.Add(ax.Mul(d + off)).Add(tg.Mul(uu)).Add(f.Z.Mul(zz))
		}
		b.m.SetMat(MatFlat)
		b.m.Face(hexc(0x0c0e12), P(u-vw, z, 0.002), P(u+vw, z, 0.002), P(u+vw, z+vh, 0.002), P(u-vw, z+vh, 0.002))
		b.m.SetMat(MatMetal)
		for i := 0; i < 4; i++ {
			zz := z + vh*(float64(i)+0.5)/4
			b.m.Face(b.metal.Scale(1.15), P(u-vw, zz+vh*0.1, 0.003), P(u+vw, zz+vh*0.1, 0.003), P(u+vw, zz-vh*0.08, 0.012), P(u-vw, zz-vh*0.08, 0.012))
		}
		fr := 0.006
		b.m.BevelBox(Frame{O: P(u, z+vh+fr/2, 0.006), X: ax, Y: tg, Z: f.Z}, 0.006, vw+fr, fr/2, 0, b.metal, b.metal)
		b.m.BevelBox(Frame{O: P(u, z-fr/2, 0.006), X: ax, Y: tg, Z: f.Z}, 0.006, vw+fr, fr/2, 0, b.metal, b.metal)
		b.m.GlowDot(ternRGB(seed > 0.5, hexc(0xff4030), b.glow), P(l-0.012, hz-0.03, 0.006), 0.008)
	}
	if vent >= 0 && hz > 0.06 {
		ax, tg, d, l := face(vent)
		u := -l * (0.25 + 0.2*seed)
		P := func(uu, zz, off float64) V3 {
			return f.O.Add(ax.Mul(d + off)).Add(tg.Mul(uu)).Add(f.Z.Mul(zz))
		}
		fr := Frame{O: P(u, hz*0.35, 0.022), X: ax, Y: tg, Z: f.Z}
		b.m.BevelBox(fr, 0.02, 0.03, 0.02, 0.004, b.metal.Scale(0.95), b.metal)
		b.m.LatheAxis(fr.P(0.02, 0, 0), ax, 0.004, [][2]float64{{0, 0.016}, {1, 0.015}}, 10, b.dark, true)
		b.m.Rod(fr.P(0.024, -0.015, 0), fr.P(0.024, 0.015, 0), 0.0015, 0.0015, 4, b.metal)
		b.m.Rod(fr.P(0.024, 0, -0.015), fr.P(0.024, 0, 0.015), 0.0015, 0.0015, 4, b.metal)
		b.m.BevelBox(Frame{O: P(u, -hz+0.03, 0.01), X: ax, Y: tg, Z: f.Z}, 0.01, 0.01, 0.002, 0, b.metal, b.metal)
		su := l * (0.1 - 0.3*seed)
		b.m.BevelBox(Frame{O: P(su, hz*0.7, 0.004), X: ax, Y: tg, Z: f.Z}, 0.003, 0.035, 0.012, 0, b.dark, b.dark)
		b.m.Glow(b.pc.Mix(hexc(0xffffff), 0.2), P(su-0.03, hz*0.7-0.008, 0.0075), P(su+0.03, hz*0.7-0.008, 0.0075), P(su+0.03, hz*0.7+0.008, 0.0075), P(su-0.03, hz*0.7+0.008, 0.0075))
	}
	if pipe >= 0 && hz > 0.08 {
		ax, tg, d, l := face(pipe)
		u := l * (0.55 - 0.2*seed)
		P := func(uu, zz, off float64) V3 {
			return f.O.Add(ax.Mul(d + off)).Add(tg.Mul(uu)).Add(f.Z.Mul(zz))
		}
		for _, s := range []float64{-1, 1} {
			b.m.Rod(P(u+s*0.012, -hz+0.01, 0.012), P(u+s*0.012, hz+0.03, 0.012), 0.0025, 0.0025, 4, b.metal)
		}
		k := max(3, int(2*hz/0.025))
		for i := 0; i <= k; i++ {
			zz := -hz + 0.02 + (2*hz)*float64(i)/float64(k+1)
			b.m.Rod(P(u-0.012, zz, 0.012), P(u+0.012, zz, 0.012), 0.002, 0.002, 4, b.metal)
		}
	}
	if pipe >= 0 && hz > 0.07 {
		ax, tg, d, l := face(pipe)
		u := -l * (0.7 - 0.2*seed)
		P := func(uu, zz, off float64) V3 {
			return f.O.Add(ax.Mul(d + off)).Add(tg.Mul(uu)).Add(f.Z.Mul(zz))
		}
		b.m.Rod(P(u, -hz+0.02, 0.014), P(u, hz-0.005, 0.014), 0.008, 0.008, 6, b.metal.Scale(0.9))
		b.m.Rod(P(u, hz-0.005, 0.014), P(u, hz+0.015, -0.03), 0.008, 0.008, 6, b.metal.Scale(0.9))
		for _, zz := range []float64{-hz * 0.4, hz * 0.4} {
			b.m.BevelBox(Frame{O: P(u, zz, 0.007), X: ax, Y: tg, Z: f.Z}, 0.007, 0.012, 0.005, 0, b.dark.Scale(1.5), b.dark.Scale(1.5))
		}
	}
	b.m.SetMat(o)
}

func gdmLineCol(col RGB) RGB {
	if col.R+col.G+col.B < 0.9 {
		return col.Scale(1.45)
	}
	return col.Scale(0.62)
}

func (b *gdmB) rectDress(x, y, z0 float64, col RGB, prof [][3]float64) {
	top := prof[len(prof)-1][0]
	if top < 0.08 {
		return
	}
	at := func(h float64) (float64, float64) {
		for i := 1; i < len(prof); i++ {
			if h <= prof[i][0] {
				t := (h - prof[i-1][0]) / math.Max(1e-6, prof[i][0]-prof[i-1][0])
				return prof[i-1][1] + (prof[i][1]-prof[i-1][1])*t, prof[i-1][2] + (prof[i][2]-prof[i-1][2])*t
			}
		}
		return prof[len(prof)-1][1], prof[len(prof)-1][2]
	}
	ln := gdmLineCol(col)
	o := b.m.SetMat(MatFlat)
	k := max(1, int(top/0.07))
	for j := 1; j <= k; j++ {
		h := top * float64(j) / float64(k+1)
		hx, hy := at(h)
		if hx < 0.05 || hy < 0.05 {
			continue
		}
		b.m.Groove(v3(x+hx+0.0015, y-hy*0.75, z0+h), v3(x+hx+0.0015, y+hy*0.75, z0+h), v3(1, 0, 0), 0.0035, ln)
		b.m.Groove(v3(x-hx*0.75, y+hy+0.0015, z0+h), v3(x+hx*0.75, y+hy+0.0015, z0+h), v3(0, 1, 0), 0.0035, ln)
	}
	for i := 1; i < len(prof); i++ {
		h0, h1 := prof[i-1][0], prof[i][0]
		if h1-h0 < 0.06 {
			continue
		}
		hx0, hy0 := prof[i-1][1], prof[i-1][2]
		hx1, hy1 := prof[i][1], prof[i][2]
		for _, s := range []float64{-0.4, 0.4} {
			b.m.Groove(v3(x+hx0+0.0015, y+s*hy0, z0+h0+0.008), v3(x+hx1+0.0015, y+s*hy1, z0+h1-0.008), v3(1, 0, 0), 0.0035, ln)
			b.m.Groove(v3(x+s*hx0, y+hy0+0.0015, z0+h0+0.008), v3(x+s*hx1, y+hy1+0.0015, z0+h1-0.008), v3(0, 1, 0), 0.0035, ln)
		}
	}
	b.m.SetMat(o)
}

func (b *gdmB) annex(x, y, z float64, fac string) {
	switch fac {
	case "sn_rebels":
		b.stack(x, y, z, 8, math.Pi/8, b.main.Scale(0.9), [2]float64{0, 0.07}, [2]float64{0.08, 0.07}, [2]float64{0.12, 0.045}, [2]float64{0.13, 0.02})
		b.ngon(x, y, z+0.05, 0.012, 0.073, 0.073, 8, math.Pi/8, b.dark.Scale(1.2))
		b.lamp(x+0.072, y, z+0.056, 0.01, b.glow)
		b.spike(v3(x, y, z+0.13), v3(0, 0, 1), 0.08, 0.014, b.sec)
		b.doorX(x+0.066, y, z, 0.022, 0.045, b.sec)
	case "sn_council":
		b.ngon(x, y, z, 0.1, 0.075, 0.07, 6, 0, b.main)
		b.ngon(x, y, z+0.1, 0.02, 0.06, 0.04, 6, 0, b.sec)
		b.m.Torus(v3(x, y, z+0.07), v3(0, 0, 1), 0.077, 0.006, 6, 4, b.glow.Scale(0.85))
		b.winX(x+0.066, y-0.03, y+0.03, z+0.05, 0.01, 2)
		b.lamp(x, y, z+0.125, 0.01, b.glow)
	default:
		b.box(x, y, z, 0.07, 0.06, 0.09, b.main)
		b.box(x, y, z+0.09, 0.075, 0.065, 0.012, b.sec)
		b.winX(x+0.071, y-0.045, y+0.045, z+0.06, 0.01, 3)
		b.doorY(y+0.061, x+0.02, z, 0.02, 0.05, b.sec)
		b.roofUnit(x-0.02, y-0.01, z+0.102, 0.035)
	}
}

func (b *gdmB) tankOrGun(x, y, z float64, fac string) {
	switch fac {
	case "sn_rebels":
		b.ngon(x, y, z, 0.05, 0.07, 0.06, 8, math.Pi/8, b.dark.Scale(1.4))
		b.box(x, y, z+0.05, 0.045, 0.04, 0.04, b.main)
		b.m.Rod(v3(x+0.03, y, z+0.075), v3(x+0.16, y, z+0.11), 0.012, 0.009, 6, b.metal)
		b.lamp(x+0.045, y+0.03, z+0.08, 0.008, b.glow)
		b.spike(v3(x-0.02, y, z+0.09), v3(-0.3, 0, 1), 0.06, 0.012, b.sec)
	default:
		b.tank(x, y, z, 0.16, 0.06, b.main, b.sec)
		b.pipe(v3(x+0.06, y, z+0.03), v3(x+0.1, y, z+0.03), 0.008, b.metal)
		b.lamp(x, y, z+0.17, 0.008, hexc(0xff4030))
	}
}

func gdmFreeRoofs(fs []gdmFaceInfo, minS float64) []gdmFaceInfo {
	var out []gdmFaceInfo
	for _, f := range fs {
		if f.n.Z > 0.97 && f.c.Z > 0.1 && f.sx >= minS && f.sy >= minS && math.Abs(f.c.X) < 0.45 && math.Abs(f.c.Y) < 0.45 {
			if gdmFree(fs, f.c.X, f.c.Y, math.Min(f.sx, f.sy)*0.3, f.c.Z+0.006) {
				out = append(out, f)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].sx*out[i].sy > out[j].sx*out[j].sy
	})
	return out
}

func (b *gdmB) detail2(k BKind) {
	fs := b.faces()
	roofs := gdmFreeRoofs(fs, 0.15)
	if b.age >= 2 && len(roofs) > 0 && k != BWonder {
		r := roofs[0]
		hx, hy := r.sx*0.3, r.sy*0.3
		x, y := r.c.X-r.sx*0.12, r.c.Y-r.sy*0.12
		hh := 0.06 + 0.02*float64(b.age-2)
		col := b.main.Scale(0.95)
		b.box(x, y, r.c.Z, hx, hy, hh, col)
		b.box(x, y, r.c.Z+hh, hx+0.008, hy+0.008, 0.012, b.sec)
		b.winX(x+hx+0.001, y-hy*0.8, y+hy*0.8, r.c.Z+hh*0.55, 0.011, max(2, int(hy*2/0.05)))
		b.winY(y+hy+0.001, x-hx*0.8, x+hx*0.8, r.c.Z+hh*0.55, 0.011, max(2, int(hx*2/0.05)))
		if b.age >= 3 {
			b.mast(x-hx*0.4, y-hy*0.4, r.c.Z+hh+0.012, 0.14, 0.02, hexc(0xff4030))
			b.lamp(x+hx, y+hy, r.c.Z+hh+0.02, 0.01, b.glow)
		}
		fs = b.faces()
		roofs = gdmFreeRoofs(fs, 0.15)
	}
	for i, r := range roofs {
		if i >= 3 {
			break
		}
		z := r.c.Z
		x0, x1 := r.c.X-r.sx/2+0.012, r.c.X+r.sx/2-0.012
		y0, y1 := r.c.Y-r.sy/2+0.012, r.c.Y+r.sy/2-0.012
		b.rail(v3(x1, y0, z), v3(x1, y1, z), 0.035)
		b.rail(v3(x0, y1, z), v3(x1, y1, z), 0.035)
		for j := 0; j < 2; j++ {
			sx := r.c.X - r.sx*0.15 + float64(j)*r.sx*0.22
			sy := r.c.Y + r.sy*0.18
			if gdmFree(fs, sx, sy, 0.03, z+0.004) {
				b.skylight(sx, sy, z, math.Min(0.04, r.sx*0.09), math.Min(0.03, r.sy*0.08))
			}
		}
		vx, vy := r.c.X+r.sx*0.25, r.c.Y-r.sy*0.25
		if gdmFree(fs, vx, vy, 0.025, z+0.004) {
			b.ventCap(vx, vy, z)
		}
	}
	n := 0
	for _, f := range fs {
		if n >= 4 {
			break
		}
		if f.n.Z < 0.35 || f.n.Z > 0.97 || f.c.Z < 0.1 || f.sx*f.sy < 0.02 || f.n.X+f.n.Y < -0.1 {
			continue
		}
		if !gdmFree(fs, f.c.X, f.c.Y, 0.02, f.c.Z+0.02) {
			continue
		}
		b.slopePanel(f)
		n++
	}
}

func (b *gdmB) rail(a, c V3, h float64) {
	l := c.Sub(a).Len()
	k := max(1, int(l/0.06))
	for i := 0; i <= k; i++ {
		p := a.Add(c.Sub(a).Mul(float64(i) / float64(k)))
		b.m.Rod(p, p.Add(v3(0, 0, h)), 0.0035, 0.0035, 4, b.metal)
	}
	for _, t := range []float64{0.55, 1} {
		b.m.Rod(a.Add(v3(0, 0, h*t)), c.Add(v3(0, 0, h*t)), 0.003, 0.003, 4, b.metal.Scale(1.15))
	}
}

func (b *gdmB) skylight(x, y, z, hx, hy float64) {
	b.m.BevelBox(WorldFrame().At(x, y, z+0.008), hx+0.006, hy+0.006, 0.008, 0.003, b.metal, b.metal.Scale(1.1))
	b.m.Glow(b.win.Scale(0.8), v3(x-hx, y-hy, z+0.017), v3(x+hx, y-hy, z+0.017), v3(x+hx, y+hy, z+0.017), v3(x-hx, y+hy, z+0.017))
	b.m.BevelBox(WorldFrame().At(x, y, z+0.018), 0.003, hy, 0.002, 0, b.dark, b.dark)
	b.m.BevelBox(WorldFrame().At(x, y, z+0.018), hx, 0.003, 0.002, 0, b.dark, b.dark)
}

func (b *gdmB) ventCap(x, y, z float64) {
	b.m.Lathe(x, y, z, 0.04, [][2]float64{{0, 0.016}, {0.7, 0.016}, {0.75, 0.026}, {0.9, 0.026}, {1, 0.01}}, 10, b.metal, true)
	b.m.Lathe(x, y, z, 0.006, [][2]float64{{0, 0.022}, {1, 0.022}}, 10, b.dark.Scale(1.5), false)
}

func (b *gdmB) slopePanel(f gdmFaceInfo) {
	nz := f.n
	h := v3(nz.X, nz.Y, 0)
	if h.Len() < 1e-3 {
		return
	}
	h = h.Norm()
	side := v3(-h.Y, h.X, 0)
	up := nz.Cross(side).Norm()
	o := f.c.Add(nz.Mul(0.006))
	fr := Frame{O: o, X: side, Y: up, Z: nz}
	w := math.Min(0.07, math.Max(f.sx, f.sy)*0.3)
	d := math.Min(0.05, math.Min(f.sx, f.sy)*0.3+0.02)
	b.m.BevelBox(fr, w, d, 0.005, 0.002, b.metal, b.metal)
	pc := hexc(0x23365a)
	if b.c.F.Key == "sn_rebels" {
		pc = hexc(0x3a2a30)
	}
	b.m.BevelBox(fr.At(0, 0, 0.004), w*0.92, d*0.88, 0.003, 0, pc, pc.Scale(1.25))
	for i := 1; i < 4; i++ {
		u := -w + 2*w*float64(i)/4
		b.m.Groove(fr.P(u, -d*0.88, 0.0075), fr.P(u, d*0.88, 0.0075), nz, 0.003, b.metal)
	}
	q := fr.P(w+0.025, 0, 0)
	b.m.Lathe(q.X, q.Y, q.Z-0.01, 0.05, [][2]float64{{0, 0.012}, {0.85, 0.012}, {0.9, 0.017}, {1, 0.017}}, 8, b.dark.Scale(1.6), true)
}

func (b *gdmB) slabDress(hx, hy, h float64) {
	o := b.m.SetMat(MatFlat)
	z := h + 0.0015
	yel := hexc(0xd8b028)
	e := 0.03
	b.m.Face(yel, v3(hx-e-0.008, -hy+e, z), v3(hx-e, -hy+e, z), v3(hx-e, hy-e, z), v3(hx-e-0.008, hy-e, z))
	b.m.Face(yel, v3(-hx+e, hy-e-0.008, z), v3(hx-e, hy-e-0.008, z), v3(hx-e, hy-e, z), v3(-hx+e, hy-e, z))
	for i := 0; i < 6; i++ {
		u := -hx + 2*hx*(float64(i)+0.5)/6
		b.m.Face(b.dark, v3(u-0.003, -hy+0.01, z), v3(u+0.003, -hy+0.01, z), v3(u+0.003, -hy+0.05, z), v3(u-0.003, -hy+0.05, z))
	}
	b.m.SetMat(MatMetal)
	for _, c := range [][2]float64{{hx - 0.06, hy - 0.06}, {-hx + 0.06, hy - 0.06}, {hx - 0.06, -hy + 0.06}} {
		b.m.Lathe(c[0], c[1], h, 0.004, [][2]float64{{0, 0.02}, {1, 0.018}}, 10, b.metal.Scale(0.8), true)
	}
	for _, c := range [][2]float64{{hx - 0.015, hy - 0.015}, {hx - 0.015, -hy + 0.015}, {-hx + 0.015, hy - 0.015}} {
		b.m.Lathe(c[0], c[1], h, 0.04, [][2]float64{{0, 0.009}, {0.85, 0.009}, {1, 0.004}}, 8, hexc(0xe8c23a), true)
	}
	b.m.SetMat(o)
}

func (b *gdmB) frustumPanels(x, y, z0 float64, n int, rot float64, col RGB, prof [][2]float64) {
	cs := math.Cos(math.Pi / float64(n))
	for j := 1; j < len(prof); j++ {
		h0, h1 := prof[j-1][0], prof[j][0]
		r0, r1 := prof[j-1][1]*cs, prof[j][1]*cs
		if h1-h0 < 0.07 || math.Min(r0, r1) < 0.07 {
			continue
		}
		side := 2 * math.Min(prof[j-1][1], prof[j][1]) * math.Sin(math.Pi/float64(n))
		for i := 0; i < n; i++ {
			am := rot + (float64(i)+0.5)/float64(n)*2*math.Pi
			c, sn := math.Cos(am), math.Sin(am)
			if c+sn < -0.3 {
				continue
			}
			out := v3(c, sn, 0)
			tg := v3(-sn, c, 0)
			pb := v3(x+c*r0, y+sn*r0, z0+h0)
			pt := v3(x+c*r1, y+sn*r1, z0+h1)
			up := pt.Sub(pb).Norm()
			nrm := tg.Cross(up).Norm()
			if nrm.Dot(out) < 0 {
				nrm = nrm.Mul(-1)
			}
			mid := pb.Add(pt).Mul(0.5)
			l := pt.Sub(pb).Len()
			fr := Frame{O: mid.Add(nrm.Mul(0.004)), X: nrm, Y: tg, Z: up}
			hw, hh := side*0.36, l*0.36
			b.m.BevelBox(fr, 0.004, hw, hh, 0.002, col.Scale(0.88), col.Scale(0.95))
			b.m.BevelBox(fr.At(0.003, 0, 0), 0.003, hw*0.82, hh*0.82, 0.0015, col.Scale(1.05), col.Scale(1.1))
			if (i+j)%2 == 0 {
				g := fr.At(0.0065, 0, hh*0.55)
				b.m.Glow(b.win.Scale(0.85), g.P(0, -hw*0.6, -0.006), g.P(0, hw*0.6, -0.006), g.P(0, hw*0.6, 0.006), g.P(0, -hw*0.6, 0.006))
			} else {
				b.m.Stud(fr.P(0.006, 0, -hh*0.6), nrm, 0.006, 0.004, b.metal)
				b.m.Stud(fr.P(0.006, 0, hh*0.6), nrm, 0.006, 0.004, b.metal)
			}
		}
	}
}

func sgdmWallSeg(m *Mesh, f *SFFaction, pc RGB, fr Frame, hl, h float64) {
	p := f.Pal
	main, sec, dark, metal := p.Main, p.Sec, p.Dark, p.Metal
	ht := 0.1
	m.SetMat(MatPaint)
	m.BevelBox(fr.At(0, 0, -h/2+0.06), hl, ht+0.03, 0.06, 0.02, dark.Scale(1.5), dark.Scale(1.7))
	m.BevelBox(fr, hl, ht, h/2, 0.025, main, main.Scale(1.1))
	gdmWallSeams(m, fr, hl, ht, h, main)
	m.BevelBox(fr.At(0, 0, h/2+0.02), hl, ht+0.025, 0.02, 0.008, sec, sec.Scale(1.1))
	n := max(2, int(hl*2/0.2))
	for _, s := range []float64{-1, 1} {
		for i := 0; i < n; i++ {
			u := -hl + (float64(i)+0.5)*2*hl/float64(n)
			w := hl/float64(n) - 0.02
			m.BevelBox(fr.At(u, s*(ht+0.006), -h*0.05), w, 0.006, h*0.28, 0.004, main.Scale(0.9), main)
			m.BevelBox(fr.At(u, s*(ht+0.012), -h*0.05), w*0.8, 0.004, h*0.22, 0.002, main.Scale(1.06), main.Scale(1.1))
		}
		m.BevelBox(fr.At(0, s*(ht+0.008), h*0.12), hl-0.02, 0.008, 0.04, 0, pc, pc)
		switch f.Key {
		case "sn_rebels":
			m.BevelBox(fr.At(0, s*(ht+0.012), h/2+0.07), hl, 0.012, 0.035, 0.004, sec.Scale(0.9), sec)
			for i := 0; i < n*2; i++ {
				u := -hl + (float64(i)+0.5)*hl/float64(n)
				m.LatheAxis(fr.P(u, s*(ht+0.012), h/2+0.1), fr.Z.Add(fr.Y.Mul(s*0.35)).Norm(), 0.1, [][2]float64{{0, 0.022}, {0.3, 0.017}, {1, 0.001}}, 4, main.Scale(1.15), true)
			}
		default:
			for i := 0; i < n*2; i++ {
				u := -hl + (float64(i)+0.5)*hl/float64(n)
				m.BevelBox(fr.At(u, s*(ht+0.012), h/2+0.075), hl/float64(n)*0.36, 0.014, 0.035, 0.005, main, main.Scale(1.1))
			}
			m.BevelBox(fr.At(0, s*(ht+0.016), -h/2+0.13), hl-0.03, 0.004, 0.012, 0, hexc(0xe8c23a), hexc(0xe8c23a))
		}
		for i := 0; i < n; i++ {
			u := -hl + (float64(i)+0.5)*2*hl/float64(n)
			m.SetMat(MatMetal)
			m.BevelBox(fr.At(u, s*(ht+0.02), h*0.35), 0.014, 0.01, 0.01, 0.003, metal, metal)
			m.SetMat(MatPaint)
			m.GlowDot(ternRGB(f.Key == "sn_rebels", hexc(0xff7a6a), hexc(0xfff0c0)), fr.P(u, s*(ht+0.032), h*0.34), 0.012)
		}
		switch f.Key {
		case "sn_rebels":
			m.LatheAxis(fr.P(0, s*(ht+0.02), -h/2+0.05), fr.Y.Mul(s).Add(fr.Z.Mul(0.4)).Norm(), 0.16, [][2]float64{{0, 0.04}, {0.4, 0.03}, {1, 0.002}}, 4, sec.Scale(1.1), true)
		default:
			a := fr.P(0, s*(ht+0.13), -h/2+0.02)
			b := fr.P(0, s*(ht+0.01), h*0.3)
			m.Rod(a, b, 0.02, 0.016, 6, metal)
			m.BevelBox(Frame{O: a, X: fr.X, Y: fr.Y, Z: fr.Z}, 0.03, 0.03, 0.015, 0.005, dark.Scale(1.6), dark.Scale(1.6))
		}
	}
}

func sgdmWall(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	m.dtBegin(0, DtArmor)
	m.SetMat(MatPaint)
	if mask == 0 {
		mask = 5
	}
	h := 0.8
	if fort {
		h = 1.05
	}
	for d := 0; d < 8; d++ {
		if mask&(1<<d) == 0 {
			continue
		}
		x, y := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
		l := math.Hypot(x, y)
		fr := WorldFrame().At(0.5+x/2, 0.5+y/2, h/2).Yaw(math.Atan2(y, x))
		sgdmWallSeg(m, f, pc, fr, l/2, h)
	}
	m.BevelBox(WorldFrame().At(0.5, 0.5, 0.05), 0.17, 0.17, 0.05, 0.015, f.Pal.Dark.Scale(1.5), f.Pal.Dark.Scale(1.7))
	gdmWallPost(m, f, 0.5, 0.5, h, 0.14)
	gdmWallSeams(m, WorldFrame().At(0.5, 0.5, h/2), 0.13, 0.13, h, f.Pal.Sec)
	m.GlowDot(f.Pal.Glow, v3(0.5+0.15, 0.5, h*0.55), 0.016)
	m.GlowDot(f.Pal.Glow, v3(0.5, 0.5+0.15, h*0.55), 0.016)
	return m
}

func sgdmGate(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	m.dtBegin(0, DtArmor)
	m.SetMat(MatPaint)
	p := f.Pal
	l, h := float64(gateLen(BGate)), 1.1
	if fort {
		h = 1.35
	}
	for i, x := range []float64{0.3, l - 0.3} {
		in := 1.0
		if i == 1 {
			in = -1
		}
		m.BevelBox(WorldFrame().At(x, 0.5, 0.06), 0.27, 0.26, 0.06, 0.02, p.Dark.Scale(1.5), p.Dark.Scale(1.7))
		snBox(m, x, 0.5, h/2, 0.24, 0.23, h/2, p.Main)
		gdmWallSeams(m, WorldFrame().At(x, 0.5, h/2), 0.24, 0.23, h, p.Main)
		snBox(m, x, 0.738, h*0.65, 0.19, 0.008, 0.055, pc)
		snBox(m, x, 0.262, h*0.65, 0.19, 0.008, 0.055, pc)
		gdmWallPost(m, f, x, 0.5, h, 0.2)
		for _, s := range []float64{-1, 1} {
			y := 0.5 + s*0.232
			m.Glow(p.Glow.Scale(0.85), v3(x-0.15, y+s*0.002, h*0.78), v3(x+0.15, y+s*0.002, h*0.78), v3(x+0.15, y+s*0.002, h*0.86), v3(x-0.15, y+s*0.002, h*0.86))
			for j := 0; j <= 5; j++ {
				xx := x - 0.15 + 0.06*float64(j)
				m.BevelBox(WorldFrame().At(xx, y+s*0.004, h*0.82), 0.005, 0.004, 0.045, 0, p.Dark, p.Dark)
			}
			m.BevelBox(WorldFrame().At(x, y+s*0.006, h*0.765), 0.17, 0.008, 0.008, 0.002, p.Metal, p.Metal)
			for j := 0; j < 6; j++ {
				xx := x - 0.2 + 0.08*float64(j)
				m.BevelBox(WorldFrame().At(xx, y+s*0.004, 0.17), 0.02, 0.004, 0.02, 0, ternRGB(j%2 == 0, hexc(0xe8c23a), hexc(0x23262b)), hexc(0xe8c23a))
			}
			m.BevelBox(WorldFrame().At(x+in*0.2, y, h+0.04), 0.03, 0.03, 0.04, 0.006, p.Dark.Scale(1.5), p.Dark.Scale(1.5))
			m.GlowDot(hexc(0xfff6d0), v3(x+in*0.2, y+s*0.035, h+0.05), 0.02)
		}
		m.BevelBox(WorldFrame().At(x+in*0.245, 0.5, h*0.43), 0.012, 0.12, h*0.43, 0.004, p.Metal, p.Metal)
		m.GlowDot(ternRGB(open, hexc(0x60ff90), hexc(0xff5040)), v3(x+in*0.26, 0.5+0.13, h*0.75), 0.018)
	}
	snBox(m, l/2, 0.5, h-0.06, l/2-0.1, 0.17, 0.1, p.Sec)
	gdmWallSeams(m, WorldFrame().At(l/2, 0.5, h-0.06), l/2-0.1, 0.17, 0.2, p.Sec)
	for _, s := range []float64{-1, 1} {
		y := 0.5 + s*0.172
		m.BevelBox(WorldFrame().At(l/2, y+s*0.006, h-0.06), 0.14, 0.006, 0.07, 0.003, p.Metal, p.Metal)
		m.BevelBox(WorldFrame().At(l/2, y+s*0.012, h-0.06), 0.12, 0.005, 0.055, 0.002, pc, pc)
		m.GlowDot(p.Glow, v3(l/2, y+s*0.02, h-0.06), 0.02)
		for j := 0; j <= 8; j++ {
			xx := 0.55 + (l-1.1)*float64(j)/8
			m.Rod(v3(xx, y, h+0.04), v3(xx, y, h+0.12), 0.007, 0.007, 4, p.Metal)
		}
		m.Rod(v3(0.55, y, h+0.12), v3(l-0.55, y, h+0.12), 0.007, 0.007, 4, p.Metal)
	}
	if !open {
		for i := 0; i < 2; i++ {
			x0 := 0.56 + float64(i)*(l-1.12)/2
			x1 := x0 + (l-1.12)/2 - 0.012
			xc := (x0 + x1) / 2
			hw := (x1 - x0) / 2
			m.BevelBox(WorldFrame().At(xc, 0.5, h*0.43), hw, 0.055, h*0.4, 0.008, p.Metal, p.Metal.Scale(1.1))
			for j := 0; j < 6; j++ {
				z := 0.1 + h*0.76*float64(j)/6
				for _, s := range []float64{-1, 1} {
					m.BevelBox(WorldFrame().At(xc, 0.5+s*0.058, z), hw*0.92, 0.004, 0.012, 0, p.Metal.Scale(0.7), p.Metal.Scale(0.7))
				}
			}
			for _, s := range []float64{-1, 1} {
				m.BevelBox(WorldFrame().At(xc, 0.5+s*0.06, h*0.06+0.03), hw*0.9, 0.004, 0.03, 0, hexc(0xe8c23a), hexc(0xe8c23a))
				m.BevelBox(WorldFrame().At(xc, 0.5+s*0.062, h*0.78), hw*0.5, 0.003, 0.02, 0, pc, pc)
			}
		}
	} else {
		snBox(m, l/2, 0.5, h-0.12, l/2-0.58, 0.065, 0.06, p.Metal)
		for _, s := range []float64{-1, 1} {
			m.BevelBox(WorldFrame().At(l/2, 0.5+s*0.05, 0.01), l/2-0.56, 0.01, 0.01, 0, p.Metal, p.Metal)
		}
	}
	if axis == 1 {
		m.Transform(func(q V3) V3 {
			return v3(q.Y, q.X, q.Z)
		})
	}
	return m
}

type sfHull struct {
	Bld, Veh Mat
	Org      Mat
}

var sfHulls = map[string]sfHull{"resistance": {MatPanel, MatPanel, 0}, "reconcorps": {MatCeramic, MatPanel, 0}, "remnant": {MatPanel, MatPanel, 0}, "obsidianguild": {MatPanel, MatPanel, 0}, "bronzex": {MatScrap, MatPanel, 0}, "iloin": {MatPanel, MatPanel, 0}, "capasia": {MatCeramic, MatPanel, 0}, "velokia": {MatScrap, MatPanel, 0}, "eva": {MatCeramic, MatPanel, 0}, "ironcohort": {MatFerro, MatPanel, 0}, "guard": {MatFerro, MatPanel, 0}, "eltha": {MatFerro, MatPanel, 0}, "krasia": {MatFerro, MatPanel, 0}, "barbarians": {MatScrap, MatScrap, 0}}

func sfSurface(m *Mesh, f *SFFaction, unit bool, minArea float64) {
	if f == nil {
		return
	}
	h, ok := sfHulls[f.Key]
	if !ok {
		return
	}
	to := h.Bld
	if unit {
		to = h.Veh
	}
	for _, p := range m.Parts {
		for i := range p.F {
			fc := &p.F[i]
			if fc.Glow || len(fc.P) < 3 || fc.Alpha > 0 && fc.Alpha < 1 {
				continue
			}
			var dst Mat
			switch {
			case fc.M == MatMetal && to != MatFlat && to != 0:
				dst = to
			case fc.M == MatSkin && h.Org != 0:
				dst = h.Org
			default:
				continue
			}
			a := 0.0
			for j := 1; j+1 < len(fc.P); j++ {
				a += fc.P[j].Sub(fc.P[0]).Cross(fc.P[j+1].Sub(fc.P[0])).Len() / 2
			}
			if a > minArea {
				fc.M = dst
			}
		}
	}
}

var sfGreebleOK = map[Mat]bool{MatPanel: true, MatFerro: true, MatCeramic: true, MatScrap: true, MatMetal: true}

func sfGreeble(m *Mesh, f *SFFaction, seed int) {
	if f == nil {
		return
	}
	h, ok := sfHulls[f.Key]
	if !ok || h.Org != 0 || h.Bld == MatFlat || h.Bld == MatCrystal {
		return
	}
	nf := 0
	var cx, cy float64
	for _, p := range m.Parts {
		for _, fc := range p.F {
			for _, q := range fc.P {
				cx += q.X
				cy += q.Y
				nf++
			}
		}
	}
	if nf == 0 {
		return
	}
	cx, cy = cx/float64(nf), cy/float64(nf)
	budget := 10
	if nf > 2400 {
		budget = 4
	}
	type cand struct {
		p0, p1, p2, p3 V3
		layer          int
		area           float64
	}
	var cs []cand
	for _, p := range m.Parts {
		for _, fc := range p.F {
			if len(fc.P) != 4 || fc.Glow || !sfGreebleOK[fc.M] || fc.Alpha < 1 {
				continue
			}
			n := faceNormal(fc.P)
			if math.Abs(n.Z) > 0.15 {
				continue
			}
			a := fc.P[1].Sub(fc.P[0]).Cross(fc.P[2].Sub(fc.P[0])).Len()/2 + fc.P[2].Sub(fc.P[0]).Cross(fc.P[3].Sub(fc.P[0])).Len()/2
			if a < 0.1 {
				continue
			}
			cs = append(cs, cand{fc.P[0], fc.P[1], fc.P[2], fc.P[3], p.Layer, a})
		}
	}
	glow := f.Pal.Glow
	if glow == (RGB{}) {
		glow = hexc(0x90d8ff)
	}
	dark := f.Pal.Dark
	if dark == (RGB{}) {
		dark = hexc(0x202020)
	}
	metal := f.Pal.Metal
	if metal == (RGB{}) {
		metal = hexc(0x808080)
	}
	for i, c := range cs {
		if budget <= 0 {
			break
		}
		hv := fxHash(i, seed, len(cs))
		if hv > 0.55 {
			continue
		}
		budget--
		ctr := c.p0.Add(c.p1).Add(c.p2).Add(c.p3).Mul(0.25)
		n := faceNormal([]V3{c.p0, c.p1, c.p2})
		if n.X*(ctr.X-cx)+n.Y*(ctr.Y-cy) < 0 {
			n = n.Mul(-1)
		}
		var t V3
		w := 0.0
		for _, e := range [][2]V3{{c.p0, c.p1}, {c.p1, c.p2}, {c.p2, c.p3}, {c.p3, c.p0}} {
			d := e[1].Sub(e[0])
			if math.Abs(d.Z) < 0.3*d.Len() && d.Len() > w {
				w, t = d.Len(), v3(d.X, d.Y, 0).Norm()
			}
		}
		if w < 0.25 {
			continue
		}
		zs := []float64{c.p0.Z, c.p1.Z, c.p2.Z, c.p3.Z}
		z0, z1 := zs[0], zs[0]
		for _, z := range zs {
			z0, z1 = math.Min(z0, z), math.Max(z1, z)
		}
		hgt := z1 - z0
		if hgt < 0.15 {
			continue
		}
		at := func(u, z float64, out float64) V3 {
			p := v3(ctr.X, ctr.Y, z).Add(t.Mul(u * w)).Add(n.Mul(out))
			return p
		}
		m.Parts = append(m.Parts, &Part{Layer: c.layer})
		m.cur = m.Parts[len(m.Parts)-1]
		off := (fxHash(i, seed+3, 7) - 0.5) * 0.4
		switch int(fxHash(i, seed+1, 5) * 4) {
		case 0:
			m.SetMat(MatGrate)
			uw, zh := math.Min(0.18, 0.3/w), math.Min(0.22, hgt*0.3)
			zc := z0 + hgt*0.45
			m.Face(dark.Mix(metal, 0.4), at(off-uw, zc-zh/2, 0.012), at(off+uw, zc-zh/2, 0.012), at(off+uw, zc+zh/2, 0.012), at(off-uw, zc+zh/2, 0.012))
		case 1:
			zc := z0 + hgt*0.8
			m.Face(glow, at(-0.4, zc-0.012, 0.01), at(0.4, zc-0.012, 0.01), at(0.4, zc+0.012, 0.01), at(-0.4, zc+0.012, 0.01))
			m.cur.F[len(m.cur.F)-1].Glow = true
		case 2:
			m.SetMat(MatMetal)
			for k := 0; k < 2; k++ {
				zc := z0 + hgt*(0.2+0.08*float64(k))
				m.Rod(at(-0.45, zc, 0.03), at(0.45, zc, 0.03), 0.018, 0.018, 6, metal.Scale(0.85+0.1*float64(k)))
			}
		case 3:
			uw, zh := math.Min(0.16, 0.25/w), math.Min(0.32, hgt*0.55)
			m.SetMat(MatPanel)
			m.Face(dark, at(off-uw, z0+0.01, 0.01), at(off+uw, z0+0.01, 0.01), at(off+uw, z0+zh, 0.01), at(off-uw, z0+zh, 0.01))
			m.Face(metal.Scale(0.9), at(off-uw*0.75, z0+0.02, 0.014), at(off+uw*0.75, z0+0.02, 0.014), at(off+uw*0.75, z0+zh*0.9, 0.014), at(off-uw*0.75, z0+zh*0.9, 0.014))
			m.GlowDot(glow, at(off, z0+zh+0.04, 0.02), 0.015)
		}
		m.SetMat(MatMetal)
	}
}

func stpADish(m *Mesh, p, ax V3, r float64, col RGB) {
	m.LatheAxis(p, ax, r*0.35, [][2]float64{{0, r * 0.15}, {1, r}}, 10, col, false)
	m.Rod(p, p.Add(ax.Mul(r*0.6)), 0.012, 0.008, 4, hexc(0x505050))
}

func stpBH(c *SFCtx) float64 {
	if c.U != nil && c.U.H > 0 {
		return c.U.H
	}
	return 1
}

func stpBCurve(m *Mesh, p0, p1, p2 V3, r0, r1 float64, n int, col RGB) {
	prev := p0
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		q := p0.Mul((1 - t) * (1 - t)).Add(p1.Mul(2 * (1 - t) * t)).Add(p2.Mul(t * t))
		ta := float64(i-1) / float64(n)
		m.Rod(prev, q, r0+(r1-r0)*ta, r0+(r1-r0)*t, 6, col)
		prev = q
	}
}

func stpCH(i int) float64 {
	v := math.Sin(float64(i)*12.9898+78.233) * 43758.5453
	return v - math.Floor(v)
}

func stpCVent(m *Mesh, b stpCBSty, x, y, z, w, d, h float64) {
	old := m.SetMat(MatGrate)
	m.Box(x-w, y-d, z, x+w, y+d, z+h, b.dark.Scale(1.9), b.dark.Scale(1.6))
	m.SetMat(old)
}

func stpCMast(m *Mesh, b stpCBSty, x, y, z, h float64) {
	m.Rod(v3(x, y, z), v3(x, y, z+h), 0.018, 0.01, 4, b.dark)
	for i, f := range []float64{0.55, 0.8} {
		w := 0.1 - 0.03*float64(i)
		m.Rod(v3(x, y-w, z+h*f), v3(x, y+w, z+h*f), 0.008, 0.008, 3, b.dark)
	}
	m.GlowDot(hexc(0xff3020), v3(x, y, z+h+0.02), 0.025)
}

func stpCRoofKit(m *Mesh, b stpCBSty, x0, y0, x1, y1, z float64, seed int) {
	w, d := x1-x0, y1-y0
	if w < 0.45 || d < 0.45 {
		return
	}
	px := func(f float64) float64 {
		return x0 + w*f
	}
	py := func(f float64) float64 {
		return y0 + d*f
	}
	r1, r2 := stpCH(seed), stpCH(seed+7)
	switch b.st {
	case stpFO:
		for i := 0; i < 2; i++ {
			fx, fy := 0.25+0.45*float64(i), 0.3+0.35*stpCH(seed+i)
			x, y := px(fx), py(fy)
			m.Box(x-0.09, y-0.07, z, x+0.09, y+0.07, z+0.07, b.wall2, b.trim.Scale(0.8))
			m.GlowDot(b.glow, v3(x+0.092, y, z+0.035), 0.012)
		}
		x, y := px(0.2+0.6*r1), py(0.75)
		m.Plate(b.wall2, v3(x-0.12, y, z), v3(x+0.08, y, z), v3(x-0.06, y, z+0.28))
		m.GlowDot(b.glow, v3(x-0.06, y, z+0.29), 0.02)
	case stpRes:
		x, y := px(0.25+0.3*r1), py(0.3+0.2*r2)
		m.Box(x-0.12, y-0.1, z, x+0.12, y+0.1, z+0.12, hexc(0x6a5a3a), hexc(0x7a6a44))
		old := m.SetMat(MatCloth)
		m.Face(b.wall2.Scale(1.1), v3(x-0.14, y-0.12, z+0.125), v3(x+0.14, y-0.12, z+0.125), v3(x+0.14, y+0.12, z+0.125), v3(x-0.14, y+0.12, z+0.125))
		m.SetMat(old)
		stpCVent(m, b, px(0.72), py(0.7), z, 0.08, 0.08, 0.08)
		if w > 0.9 {
			stpCMast(m, b, px(0.85), py(0.2), z, 0.45+0.2*r1)
		}
	case stpNR:
		x, y := px(0.3+0.2*r1), py(0.35)
		m.Cylinder(x, y, z, 0.04, 0.12, 10, b.wall2)
		m.Dome(x, y, z+0.04, 0.12, 0.08, 10, b.wall)
		old := m.SetMat(MatGlass)
		gx, gy := px(0.7), py(0.65)
		m.Face(b.camo, v3(gx-0.12, gy-0.08, z+0.006), v3(gx+0.12, gy-0.08, z+0.006), v3(gx+0.12, gy+0.08, z+0.006), v3(gx-0.12, gy+0.08, z+0.006))
		m.SetMat(old)
		m.Rod(v3(px(0.8), py(0.25), z), v3(px(0.8), py(0.25), z+0.35), 0.01, 0.006, 4, b.wall2)
		m.GlowDot(b.glow, v3(px(0.8), py(0.25), z+0.36), 0.018)
	default:
		stpCVent(m, b, px(0.3), py(0.3+0.3*r1), z, 0.09, 0.07, 0.07)
		stpCVent(m, b, px(0.7), py(0.7), z, 0.07, 0.07, 0.1)
		m.Rod(v3(px(0.15), py(0.85), z+0.04), v3(px(0.85), py(0.85), z+0.04), 0.025, 0.025, 5, b.wall.Scale(0.8))
		if w > 0.9 {
			stpCMast(m, b, px(0.15+0.1*r2), py(0.15), z, 0.4)
		}
	}
}

func stpCPwrnode(m *Mesh, b stpCBSty, x, y, z, h float64) {
	m.Prism(x, y, z, h, 0.07, 6, b.wall2)
	m.Prism(x, y, z+h*0.82, 0.03, 0.075, 6, b.trim)
	m.Cone(x, y, z+h, 0.12, 0.07, 6, b.wall)
	for _, a := range []float64{0, math.Pi / 3, -math.Pi / 3} {
		ca, sa := math.Cos(a), math.Sin(a)
		p := v3(x+ca*0.062, y+sa*0.062, z)
		n := v3(-sa, ca, 0).Mul(0.012)
		m.Glow(b.glow, p.Add(n).Add(v3(0, 0, h*0.15)), p.Sub(n).Add(v3(0, 0, h*0.15)), p.Sub(n).Add(v3(0, 0, h*0.7)), p.Add(n).Add(v3(0, 0, h*0.7)))
	}
	m.GlowDot(b.glow, v3(x, y, z+h+0.13), 0.03)
}

func stpCFin(m *Mesh, b stpCBSty, x, y, z, h, l float64) {
	pts := []V3{v3(x-l/2, y, z), v3(x+l/2, y, z), v3(x+l*0.15, y, z+h)}
	for _, d := range []float64{-1, 1} {
		q := make([]V3, 3)
		for i, p := range pts {
			q[i] = p.Add(v3(0, d*0.02, 0))
		}
		m.Face(b.wall2.Scale(1-0.1*d), q...)
	}
	m.Face(b.wall2, pts[1].Add(v3(0, -0.02, 0)), pts[1].Add(v3(0, 0.02, 0)), pts[2].Add(v3(0, 0.02, 0)), pts[2].Add(v3(0, -0.02, 0)))
	m.Glow(b.glow, lerp3(pts[1], pts[2], 0.2).Add(v3(0.004, 0, 0)), lerp3(pts[1], pts[2], 0.6).Add(v3(0.004, 0, 0)), lerp3(pts[1], pts[2], 0.6).Add(v3(-0.01, 0, -0.03)), lerp3(pts[1], pts[2], 0.2).Add(v3(-0.01, 0, -0.03)))
}

func stpCTree(m *Mesh, x, y, h float64, seed int) {
	m.SetMat(MatBark)
	m.Rod(v3(x, y, 0), v3(x+0.03, y, h*0.55), 0.05*h, 0.03*h, 5, hexc(0x5a4430))
	m.SetMat(MatLeaf)
	g := hexc(0x3f6a2c).Scale(0.9 + 0.2*stpCH(seed))
	for i := 0; i < 3; i++ {
		a := float64(i)*2.1 + stpCH(seed+i)*1.5
		r := h * (0.26 - 0.04*float64(i))
		cx, cy := x+math.Cos(a)*h*0.13, y+math.Sin(a)*h*0.13
		cz := h * (0.62 + 0.14*float64(i))
		m.Ellipsoid(v3(cx, cy, cz-r*0.8), v3(cx, cy, cz+r*0.8), r, 7, g.Scale(1+0.1*float64(i)))
	}
	m.SetMat(MatMetal)
}

func stpCDrums(m *Mesh, x, y float64, n int, col RGB) {
	for i := 0; i < n; i++ {
		px, py := x+float64(i%2)*0.13, y+float64(i/2)*0.13
		m.Cylinder(px, py, 0.05, 0.16, 0.055, 8, col.Scale(0.9+0.1*float64(i%3)))
		m.Lathe(px, py, 0.12, 0.015, [][2]float64{{0, 0.058}, {1, 0.058}}, 8, col.Scale(0.7), false)
	}
}

func stpCCrates(m *Mesh, b stpCBSty, x, y float64, n, seed int) {
	cols := map[int][]RGB{stpFO: {hexc(0x2a2c30), hexc(0x3a3c40), hexc(0x1e1f22)}, stpRes: {hexc(0x8a7a52), hexc(0x6a6e48), hexc(0xb07a3a)}, stpNR: {hexc(0xd8dade), hexc(0x9aa8b8), hexc(0x4a6a9a)}, stpIR: {hexc(0x6a6e72), hexc(0x5a5e3c), hexc(0x8a8a80)}}[b.st]
	for i := 0; i < n; i++ {
		px := x + float64(i%2)*0.24 + 0.03*stpCH(seed+i)
		py := y + float64((i/2)%2)*0.22
		pz := 0.05 + float64(i/4)*0.18
		col := cols[(i+seed)%3]
		m.Box(px, py, pz, px+0.21, py+0.19, pz+0.17, col, col.Scale(1.12))
		band := ternRGB(b.st == stpFO, b.trim, ternRGB(b.st == stpRes, b.acc, ternRGB(b.st == stpNR, b.trim, hexc(0xc8a030))))
		m.Face(band, v3(px+0.212, py+0.02, pz+0.07), v3(px+0.212, py+0.17, pz+0.07), v3(px+0.212, py+0.17, pz+0.1), v3(px+0.212, py+0.02, pz+0.1))
	}
}

func stpCTent(m *Mesh, b stpCBSty, x, y, l, w, h float64) {
	old := m.SetMat(MatCloth)
	col := b.wall2.Scale(1.05)
	m.Face(col, v3(x, y-w/2, 0.05), v3(x+l, y-w/2, 0.05), v3(x+l, y, h), v3(x, y, h))
	m.Face(col.Scale(0.9), v3(x, y+w/2, 0.05), v3(x+l, y+w/2, 0.05), v3(x+l, y, h), v3(x, y, h))
	m.Face(col.Scale(0.85), v3(x, y-w/2, 0.05), v3(x, y+w/2, 0.05), v3(x, y, h))
	m.SetMat(old)
	m.Face(b.dark, v3(x+l+0.002, y-w*0.25, 0.05), v3(x+l+0.002, y+w*0.25, 0.05), v3(x+l+0.002, y, h*0.75))
	m.Face(b.acc, v3(x+l*0.3, y-w*0.27, h*0.5+0.005), v3(x+l*0.7, y-w*0.27, h*0.5+0.005), v3(x+l*0.7, y-w*0.2, h*0.6+0.005), v3(x+l*0.3, y-w*0.2, h*0.6+0.005))
}

func stpCNRTower(m *Mesh, b stpCBSty, x, y, z0, h, r float64) {
	m.SetMat(MatCeramic)
	m.Lathe(x, y, z0, h*0.12, [][2]float64{{0, r * 1.5}, {1, r * 1.05}}, 10, b.wall2, false)
	m.Lathe(x, y, z0+h*0.12, h*0.62, [][2]float64{{0, r}, {0.5, r * 0.92}, {1, r * 0.85}}, 10, b.wall, false)
	hz := z0 + h*0.74
	m.Lathe(x, y, hz, h*0.16, [][2]float64{{0, r * 0.85}, {0.35, r * 1.55}, {0.75, r * 1.5}, {1, r * 1.1}}, 10, b.wall, false)
	m.Dome(x, y, hz+h*0.16, r*1.1, r*0.8, 10, b.wall2)
	m.SetMat(MatGlass)
	for _, f := range []float64{0.3, 0.52} {
		m.Lathe(x, y, z0+h*f, h*0.05, [][2]float64{{0, r * 0.95}, {1, r * 0.93}}, 10, b.camo, false)
	}
	m.Lathe(x, y, hz+h*0.06, h*0.06, [][2]float64{{0, r * 1.56}, {1, r * 1.54}}, 10, b.camo.Scale(0.9), false)
	m.SetMat(MatMetal)
	m.Lathe(x, y, z0+h*0.12, h*0.03, [][2]float64{{0, r * 1.06}, {1, r * 1.06}}, 10, b.trim, false)
	m.Lathe(x, y, hz-h*0.02, h*0.025, [][2]float64{{0, r * 0.9}, {1, r * 0.9}}, 10, b.trim, false)
	m.Rod(v3(x, y, hz+h*0.16+r*0.7), v3(x, y, z0+h+r*0.6+0.25), 0.012, 0.004, 4, b.wall2)
	m.GlowDot(b.glow, v3(x, y, z0+h+r*0.6+0.26), 0.02)
}

func stpCSkyBridge(m *Mesh, b stpCBSty, a, c V3, r float64) {
	m.Rod(a, c, r, r, 6, b.wall)
	old := m.SetMat(MatGlass)
	m.Rod(a.Add(v3(0, 0, r*0.3)), c.Add(v3(0, 0, r*0.3)), r*0.75, r*0.75, 6, b.camo)
	m.SetMat(old)
}

func stpCLandPad(m *Mesh, b stpCBSty, x, y, z, r float64, stem bool) {
	if stem {
		m.Lathe(x, y, 0.05, z-0.05, [][2]float64{{0, r * 0.3}, {0.7, r * 0.18}, {1, r * 0.5}}, 10, b.wall2, false)
	}
	m.Cylinder(x, y, z, 0.05, r, 14, b.wall)
	m.Cylinder(x, y, z+0.05, 0.008, r*0.82, 14, b.pad.Scale(1.15))
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		m.GlowDot(b.glow, v3(x+math.Cos(a)*r*0.92, y+math.Sin(a)*r*0.92, z+0.055), 0.02)
	}
	m.Face(b.trim, v3(x-r*0.4, y-0.03, z+0.06), v3(x+r*0.4, y-0.03, z+0.06), v3(x+r*0.4, y+0.03, z+0.06), v3(x-r*0.4, y+0.03, z+0.06))
}

func stpCGrime(m *Mesh, side int, f, a0, a1, z0, z1 float64, n, seed int) {
	for i := 0; i < n; i++ {
		t := (float64(i) + 0.3 + 0.4*stpCH(seed+i)) / float64(n)
		u := a0 + (a1-a0)*t
		w := 0.025 + 0.035*stpCH(seed+i*3)
		zt := z1 - 0.02
		zb := z0 + (z1-z0)*(0.15+0.5*stpCH(seed+i*5))
		col := hexc(0x2a2a26).Scale(0.8 + 0.5*stpCH(seed+i*7))
		if side == 0 {
			m.Face(col, v3(f, u-w, zb+0.04), v3(f, u+w, zb), v3(f, u+w*1.3, zt), v3(f, u-w*1.3, zt))
		} else {
			m.Face(col, v3(u-w, f, zb+0.04), v3(u+w, f, zb), v3(u+w*1.3, f, zt), v3(u-w*1.3, f, zt))
		}
	}
}

func stpCRubble(m *Mesh, x, y, r float64, seed int, col RGB) {
	old := m.SetMat(MatFerro)
	for i := 0; i < 5; i++ {
		a := float64(i)*1.3 + stpCH(seed+i)*2
		rr := r * (0.3 + 0.6*stpCH(seed+i*2))
		s := r * (0.18 + 0.15*stpCH(seed+i*3))
		m.OBox(v3(x+math.Cos(a)*rr, y+math.Sin(a)*rr, 0.05+s*0.5), v3(math.Cos(a*2), math.Sin(a*2), 0), s, s*0.7, s*0.55, col.Scale(0.85+0.3*stpCH(seed+i*4)), col)
	}
	m.SetMat(old)
}

func stpCSearchlight(m *Mesh, b stpCBSty, x, y, z, h float64) {
	m.Frustum(x, y, z, 0.08, 0.1, 0.06, 4, b.wall)
	m.Rod(v3(x, y, z+0.08), v3(x, y, z+h), 0.025, 0.02, 4, b.dark)
	m.LatheAxis(v3(x-0.04, y, z+h), v3(0.8, 0.3, -0.3).Norm(), 0.12, [][2]float64{{0, 0.04}, {1, 0.07}}, 8, b.wall2, false)
	m.GlowDot(hexc(0xfff4d0), v3(x+0.06, y+0.03, z+h-0.04), 0.045)
}

func stpCFuelTank(m *Mesh, b stpCBSty, x, y, l, r float64, col RGB) {
	for _, f := range []float64{0.2, 0.8} {
		m.Box(x+l*f-0.03, y-r*0.7, 0.05, x+l*f+0.03, y+r*0.7, 0.05+r*0.8, b.dark, b.dark)
	}
	m.LatheAxis(v3(x, y, 0.05+r*1.05), v3(1, 0, 0), l, [][2]float64{{0, r * 0.6}, {0.08, r}, {0.92, r}, {1, r * 0.6}}, 10, col, true)
	m.LatheAxis(v3(x+l*0.45, y, 0.05+r*1.05), v3(1, 0, 0), l*0.1, [][2]float64{{0, r * 1.03}, {1, r * 1.03}}, 10, b.acc, false)
}

func stpCPropTIE(m *Mesh, x, y, z, s, rot float64, frame, panel RGB) {
	n := NewMesh()
	n.SetMat(MatMetal)
	n.Sphere(0, 0, 0.42, 0.17, 10, frame.Scale(1.15))
	n.LatheAxis(v3(0.14, 0, 0.42), v3(1, 0, 0), 0.03, [][2]float64{{0, 0.09}, {1, 0.08}}, 8, hexc(0x101418), true)
	for _, d := range []float64{-1, 1} {
		n.Rod(v3(0, d*0.15, 0.42), v3(0, d*0.42, 0.42), 0.035, 0.035, 6, frame)
		var pts []V3
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 + math.Pi/6
			pts = append(pts, v3(math.Cos(a)*0.42, d*0.44, 0.42+math.Sin(a)*0.42))
		}
		n.Face(panel, pts...)
		for i := 0; i < 3; i++ {
			a := float64(i) * math.Pi / 3
			n.Rod(v3(math.Cos(a)*0.41, d*0.445, 0.42+math.Sin(a)*0.41), v3(-math.Cos(a)*0.41, d*0.445, 0.42-math.Sin(a)*0.41), 0.012, 0.012, 3, frame.Scale(1.3))
		}
	}
	n.Transform(func(p V3) V3 {
		return rotZ(p.Mul(s), rot).Add(v3(x, y, z))
	})
	m.Append(n)
}

func stpCPropXW(m *Mesh, x, y, z, s, rot float64, hull, paint RGB) {
	n := NewMesh()
	n.SetMat(MatMetal)
	n.Loft([]float64{-0.75, -0.5, 0.2, 0.95}, [][][2]float64{secOct(0.26, 0.22, 0.25, 0.05), secOct(0.28, 0.25, 0.23, 0.06), secOct(0.2, 0.2, 0.25, 0.05), secOct(0.05, 0.04, 0.31, 0.01)}, hull, true)
	n.Ellipsoid(v3(-0.1, 0, 0.45), v3(0.28, 0, 0.42), 0.08, 8, hexc(0x1c2430))
	n.Face(paint, v3(0.2, 0.101, 0.29), v3(0.7, 0.04, 0.3), v3(0.7, 0.04, 0.33), v3(0.2, 0.101, 0.34))
	for _, d := range []float64{-1, 1} {
		for _, e := range []float64{-1, 1} {
			root := v3(-0.45, d*0.12, 0.36+e*0.04)
			tip := v3(-0.5, d*0.75, 0.36+e*0.12)
			n.Plate(hull.Scale(0.95), root, root.Add(v3(0.3, 0, 0)), tip.Add(v3(0.25, 0, 0)), tip)
			n.Face(paint, tip.Add(v3(0.02, -d*0.12, 0.002)), tip.Add(v3(0.2, -d*0.12, 0.002)), tip.Add(v3(0.22, -d*0.02, 0.002)), tip.Add(v3(0.02, -d*0.02, 0.002)))
			n.Rod(tip.Add(v3(0.1, 0, 0)), tip.Add(v3(0.75, 0, 0)), 0.012, 0.01, 4, hexc(0x3a3a3a))
			n.Engine(v3(-0.3, d*0.2, 0.36+e*0.08), v3(-0.75, d*0.2, 0.36+e*0.08), 0.055, hull.Scale(0.85), hexc(0xff8060))
		}
	}
	for _, q := range [][2]float64{{0.5, 0}, {-0.4, -0.1}, {-0.4, 0.1}} {
		n.Rod(v3(q[0], q[1], 0.22), v3(q[0], q[1], 0.0), 0.012, 0.012, 3, hexc(0x404040))
	}
	n.Transform(func(p V3) V3 {
		return rotZ(p.Mul(s), rot).Add(v3(x, y, z))
	})
	m.Append(n)
}

func stpCBagWall(m *Mesh, a, c V3, col RGB) {
	d := c.Sub(a)
	n := max(2, int(d.Len()/0.17))
	u := d.Mul(1 / float64(n))
	dir := v3(d.X, d.Y, 0).Norm()
	old := m.SetMat(MatCloth)
	for k := 0; k < 2; k++ {
		for i := 0; i < n-k; i++ {
			p := a.Add(u.Mul(float64(i) + 0.5 + 0.5*float64(k))).Add(v3(0, 0, 0.09+0.075*float64(k)))
			cc := col.Scale(0.88 + 0.12*float64((i+k)%3)/2)
			m.OBox(p, dir, u.Len()*0.48, 0.065, 0.036, cc, cc.Scale(1.08))
		}
	}
	m.SetMat(old)
}

func stpCBarrierPosts(m *Mesh, b stpCBSty, a, c V3, n int) {
	for i := 0; i < n; i++ {
		p := lerp3(a, c, (float64(i)+0.5)/float64(n))
		m.Box(p.X-0.03, p.Y-0.03, 0.05, p.X+0.03, p.Y+0.03, 0.28, b.wall2, b.trim)
		m.Glow(b.glow, v3(p.X+0.032, p.Y-0.02, 0.22), v3(p.X+0.032, p.Y+0.02, 0.22), v3(p.X+0.032, p.Y+0.02, 0.25), v3(p.X+0.032, p.Y-0.02, 0.25))
	}
}

func stpCBanner(m *Mesh, x, y, z, w, h float64, col, trim RGB) {
	old := m.SetMat(MatCloth)
	m.Face(col, v3(x, y-w, z), v3(x, y+w, z), v3(x, y+w, z-h), v3(x, y, z-h*1.15), v3(x, y-w, z-h))
	m.SetMat(old)
	m.Rod(v3(x+0.005, y-w*1.2, z), v3(x+0.005, y+w*1.2, z), 0.01, 0.01, 4, trim)
}

func stpCExtra(m *Mesh, b stpCBSty, k BKind, c *SFBCtx, g, a float64) {
	m.SetMat(MatMetal)
	if k == BTower || k == BDefInf || k == BDefVeh || k == BDefAir {
		stpCDefDetail(m, b, k, c, g, a)
		m.SetMat(MatMetal)
	}
	m.Begin(2)
	switch b.st {
	case stpFO:
		stpCXFO(m, b, k, c, g, a)
	case stpRes:
		stpCXRes(m, b, k, c, g, a)
	case stpNR:
		stpCXNR(m, b, k, c, g, a)
	default:
		stpCXIR(m, b, k, c, g, a)
	}
	m.SetMat(MatMetal)
}

func stpCXFO(m *Mesh, b stpCBSty, k BKind, c *SFBCtx, g, a float64) {
	ph := 0.75 + 0.1*a
	switch k {
	case BTownCenter:
		for _, q := range [][2]float64{{0.35, 0.35}, {0.35, 3.65}, {3.65, 3.65}} {
			stpCPwrnode(m, b, q[0], q[1], 0.05, ph+0.2)
		}
		m.SetMat(MatCeramic)
		m.Prism(3.3, 0.62, 0.05, 0.05, 0.42, 6, b.wall2)
		m.Prism(3.3, 0.62, 0.1, 0.01, 0.36, 6, b.trim)
		m.SetMat(MatMetal)
		stpCPropTIE(m, 3.3, 0.62, 0.11, 0.7, 0.5, hexc(0x70747a), hexc(0x1c1e22))
		m.Begin(2)
		for _, y := range []float64{1.25, 2.75} {
			m.Glow(b.glow, v3(3.455, y-0.2, 0.15), v3(3.455, y+0.2, 0.15), v3(3.455, y+0.2, 0.18), v3(3.455, y-0.2, 0.18))
		}
		for _, y := range []float64{0.75, 3.25} {
			stpCFin(m, b, 1.9, y, 1.0*g, 0.35+0.05*a, 0.45)
		}
		stpCCrates(m, b, 0.12, 1.25, 4, 3)
	case BHouse:
		stpCPwrnode(m, b, 1.83, 0.18, 0.05, ph*0.7)
		stpCCrates(m, b, 0.13, 1.72, 2, 1)
		stpCFin(m, b, 1.25, 1.0, 0.7*g-0.02, 0.22, 0.32)
	case BBarracks:
		stpCPwrnode(m, b, 2.85, 0.15, 0.05, ph)
		stpCPwrnode(m, b, 2.85, 2.85, 0.05, ph)
		stpCBarrierPosts(m, b, v3(2.82, 0.35, 0), v3(2.82, 0.95, 0), 3)
		stpCBarrierPosts(m, b, v3(2.82, 2.05, 0), v3(2.82, 2.65, 0), 3)
		for _, y := range []float64{0.6, 2.4} {
			stpCFin(m, b, 2.15, y, 1.0*g, 0.3+0.05*a, 0.4)
		}
		stpCCrates(m, b, 0.06, 0.06, 2, 4)
	case BStable:
		stpCPwrnode(m, b, 2.88, 2.88, 0.05, ph)
		for _, y := range []float64{0.62, 2.38} {
			m.Glow(b.glow, v3(2.76, y-0.03, 0.1), v3(2.76, y+0.03, 0.1), v3(2.76, y+0.03, 0.95), v3(2.76, y-0.03, 0.95))
		}
		stpCFin(m, b, 1.2, 1.5, 1.25*g, 0.4+0.05*a, 0.6)
		stpCCrates(m, b, 0.05, 2.75, 2, 2)
		hd := v3(2.3, 0.45, 1.25*g+0.12)
		m.Rod(v3(2.3, 0.45, 1.55*g), hd.Add(v3(0, 0, 0.12)), 0.012, 0.012, 3, b.dark)
		m.Loft([]float64{hd.X - 0.24, hd.X + 0.14, hd.X + 0.26}, [][][2]float64{secShift(stpCTrap(0.36, 0.2, hd.Z-0.1, 0.28), hd.Y), secShift(stpCTrap(0.36, 0.2, hd.Z-0.1, 0.28), hd.Y), secShift(stpCTrap(0.22, 0.12, hd.Z-0.06, 0.16), hd.Y)}, hexc(0x5c5f64), true)
		m.Face(hexc(0x101010), v3(hd.X+0.2, hd.Y-0.08, hd.Z-0.01), v3(hd.X+0.2, hd.Y+0.08, hd.Z-0.01), v3(hd.X+0.2, hd.Y+0.07, hd.Z+0.02), v3(hd.X+0.2, hd.Y-0.07, hd.Z+0.02))
		for _, d := range []float64{-1, 1} {
			m.Rod(v3(hd.X+0.1, hd.Y+d*0.2, hd.Z-0.04), v3(hd.X+0.35, hd.Y+d*0.2, hd.Z-0.04), 0.02, 0.018, 5, b.dark)
		}
	case BSiege:
		for _, q := range [][2]float64{{3.85, 0.15}, {3.85, 3.85}} {
			stpCPwrnode(m, b, q[0], q[1], 0.05, ph+0.15)
		}
		zt := 1.35*g + 0.5
		for _, y := range []float64{0.5, 2.8} {
			m.Box(2.95, y-0.05, 1.35*g, 3.05, y+0.05, zt, b.wall2, b.trim)
		}
		m.Box(2.93, 0.45, zt, 3.07, 2.85, zt+0.08, b.wall2, b.trim)
		m.GlowDot(b.glow, v3(3.08, 1.65, zt+0.04), 0.03)
		for i := 0; i < 3; i++ {
			stpCFin(m, b, 1.35, 3.0+0.25*float64(i), 0.9*g, 0.28, 0.5)
		}
	case BAirbase:
		stpCPropTIE(m, 2.5, 1.5, 0.14, 0.95, 0.35, hexc(0x70747a), hexc(0x1c1e22))
		m.Begin(2)
		for _, q := range [][2]float64{{1.15, 0.2}, {3.85, 0.2}, {3.85, 2.55}} {
			stpCPwrnode(m, b, q[0], q[1], 0.05, ph)
		}
		for _, x := range []float64{1.0, 2.6} {
			stpCFin(m, b, x, 3.2, 1.0*g, 0.32, 0.5)
		}
		stpCCrates(m, b, 0.15, 1.7, 3, 6)
	case BUniversity:
		for _, q := range [][2]float64{{2.85, 0.15}, {2.85, 2.85}} {
			stpCPwrnode(m, b, q[0], q[1], 0.05, ph)
		}
		for i := 0; i < 3; i++ {
			an := float64(i)*2*math.Pi/3 + 0.4
			stpCFin(m, b, 1.3+math.Cos(an)*0.95, 1.4+math.Sin(an)*0.95, 0.9*g, 0.35+0.05*a, 0.3)
		}
		m.Lathe(1.3, 1.4, 0.9*g+0.005, 0.03, [][2]float64{{0, 0.82}, {1, 0.82}}, 6, b.glow.Scale(0.85), false)
		stpCGlowLast(m, 6)
		stpCMast(m, b, 2.2, 0.62, 0.9*g, 0.6+0.1*a)
		stpCMast(m, b, 0.62, 2.2, 0.9*g, 0.45+0.1*a)
		for _, q := range [][2]float64{{2.25, 1.1}, {2.25, 1.35}} {
			m.Sphere(q[0], q[1], 0.9*g+0.08, 0.08, 8, b.wall2.Scale(1.2))
		}
	case BCastle:
		for _, y := range []float64{1.45, 2.55} {
			stpCPwrnode(m, b, 3.88, y, 0.05, ph)
		}
		for _, y := range []float64{0.9, 3.1} {
			p := v3(3.55, y, 0.75*g)
			m.Prism(p.X, p.Y, p.Z, 0.12, 0.16, 6, b.wall2)
			m.Prism(p.X, p.Y, p.Z+0.12, 0.012, 0.17, 6, b.trim)
			for _, d := range []float64{-0.05, 0.05} {
				stpCBarrel(m, &SFCtx{Fight: false}, stpCLooks[stpFO], v3(p.X, p.Y+d, p.Z+0.1), v3(1, 0, 0.05), 0.45, 0.025)
			}
		}
		for _, x := range []float64{1.2, 2.4} {
			for _, y := range []float64{0.45, 3.55} {
				stpCFin(m, b, x, y, 0.75*g-0.02, 0.28, 0.45)
			}
		}
	case BMonastery:
		for _, d := range []float64{-1, 1} {
			p := v3(2.8, 1.5+d*0.95, 0.06)
			m.Frustum(p.X, p.Y, p.Z, 0.25, 0.07, 0.05, 6, hexc(0x121214))
			m.Lathe(p.X, p.Y, p.Z+0.25, 0.06, [][2]float64{{0, 0.05}, {1, 0.09}}, 6, hexc(0x2a2a2c), false)
			m.GlowDot(hexc(0xff4020), p.Add(v3(0, 0, 0.33)), 0.06)
			m.Rod(v3(2.6, 1.5+d*0.7, 0.06), v3(2.6, 1.5+d*0.7, 1.0), 0.015, 0.012, 4, hexc(0x121214))
			stpCBanner(m, 2.615, 1.5+d*0.7, 0.95, 0.1, 0.55, hexc(0x1a1416), b.glow.Scale(0.6))
		}
	case BSpecA:
		for _, q := range [][2]float64{{0.15, 1.6}, {0.15, 2.4}, {3.85, 1.6}, {3.85, 2.4}} {
			stpCPwrnode(m, b, q[0], q[1], 0.05, ph)
		}
	case BDefInf, BDefVeh, BDefAir:
		s := c.S
		if s > 1 {
			stpCPwrnode(m, b, 0.15, 0.15, 0.02, 0.55)
			stpCCrates(m, b, 0.08, s-0.3, 1, int(k))
		}
	}
	if k == BHouse {
		m.SetMat(MatCeramic)
		m.Prism(1.0, 1.3, 0.7*g, 0.18, 0.2, 6, b.wall2)
		m.Prism(1.0, 1.3, 0.7*g+0.18, 0.03, 0.21, 6, b.trim)
		m.SetMat(MatMetal)
		m.Lathe(1.0, 1.3, 0.7*g+0.07, 0.03, [][2]float64{{0, 0.205}, {1, 0.205}}, 6, b.glow, false)
		stpCGlowLast(m, 6)
		stpCPwrnode(m, b, 0.17, 1.82, 0.05, 0.6)
	}
}

func stpCXRes(m *Mesh, b stpCBSty, k BKind, c *SFBCtx, g, a float64) {
	bag := hexc(0x9a8a62)
	switch k {
	case BTownCenter:
		for i, q := range [][3]float64{{0.28, 0.3, 1.1}, {0.25, 3.72, 0.95}, {3.75, 3.78, 1.0}, {1.6, 3.82, 0.75}} {
			stpCTree(m, q[0], q[1], q[2], i+1)
		}
		stpCBNet(m, b, 3.25, 0.15, 3.9, 1.15, 0.78)
		stpCCrates(m, b, 3.35, 0.3, 4, 2)
		stpCDrums(m, 3.65, 2.85, 4, hexc(0x6a6e48))
		stpCBagWall(m, v3(3.88, 1.2, 0.0), v3(3.88, 1.55, 0.0), bag)
		stpCBagWall(m, v3(3.88, 2.45, 0.0), v3(3.88, 2.8, 0.0), bag)
		stpCMast(m, b, 0.25, 2.0, 0.05, 1.3+0.2*a)
	case BHouse:
		stpCTree(m, 0.22, 1.78, 0.8, 3)
		stpCDrums(m, 1.73, 1.45, 2, hexc(0x8a6a3a))
		stpCBNet(m, b, 1.72, 0.55, 1.95, 1.45, 0.55)
	case BBarracks:
		stpCBagWall(m, v3(2.82, 0.3, 0), v3(2.82, 1.0, 0), bag)
		stpCBagWall(m, v3(2.82, 2.0, 0), v3(2.82, 2.7, 0), bag)
		stpCTree(m, 0.15, 2.85, 0.85, 5)
		stpCTree(m, 0.15, 0.15, 0.7, 6)
		stpCBNet(m, b, 1.9, 0.45, 2.5, 1.25, 1.0*g+0.45)
		stpCCrates(m, b, 1.95, 1.85, 2, 1)
	case BStable:
		stpCBNet(m, b, 0.5, 0.6, 1.6, 1.6, 1.25*g+0.45)
		stpCTree(m, 0.12, 0.15, 0.75, 7)
		stpCBagWall(m, v3(2.85, 0.3, 0), v3(2.85, 0.65, 0), bag)
		stpCDrums(m, 2.75, 2.7, 2, hexc(0x6a6e48))
	case BSiege:
		stpCFuelTank(m, b, 2.35, 3.45, 1.35, 0.22, b.wall2.Scale(1.1))
		stpCTree(m, 3.85, 3.85, 0.9, 8)
		stpCBNet(m, b, 2.4, 1.8, 3.4, 2.8, 1.35*g+0.5)
		stpCCrates(m, b, 3.65, 0.08, 2, 3)
	case BAirbase:
		stpCPropXW(m, 2.5, 1.5, 0.12, 0.95, 0.4, hexc(0xd8d4c8), b.acc)
		m.Begin(2)
		stpCTree(m, 0.25, 1.65, 0.9, 9)
		stpCTree(m, 3.82, 0.2, 0.8, 10)
		stpCDrums(m, 1.25, 0.15, 4, hexc(0x6a6e48))
		stpCFuelTank(m, b, 1.95, 0.17, 0.75, 0.13, b.wall2)
	case BUniversity:
		stpCMast(m, b, 2.82, 0.2, 0.05, 1.2+0.2*a)
		stpCMast(m, b, 2.85, 2.8, 0.05, 0.9)
		stpCTree(m, 0.15, 2.85, 0.8, 11)
		stpCCrates(m, b, 0.06, 0.06, 2, 4)
		stpCTent(m, b, 2.62, 0.62, 0.3, 0.5, 0.32)
	case BCastle:
		for i, q := range [][2]float64{{0.85, 3.05}, {3.0, 0.85}} {
			stpCBNet(m, b, q[0]-0.3, q[1]-0.3, q[0]+0.3, q[1]+0.3, 0.75*g+0.4)
			stpCDrums(m, q[0]-0.12, q[1]-0.12, 3, hexc(0x6a6e48).Scale(1+0.1*float64(i)))
		}
		for _, y := range []float64{0.9, 3.1} {
			p := v3(3.55, y, 0.75*g)
			m.Box(p.X-0.12, p.Y-0.12, p.Z, p.X+0.12, p.Y+0.12, p.Z+0.12, b.wall2, b.wall2)
			for _, d := range []float64{-0.05, 0.05} {
				m.Rod(v3(p.X, p.Y+d, p.Z+0.1), v3(p.X+0.45, p.Y+d, p.Z+0.12), 0.022, 0.018, 5, b.dark)
			}
		}
		stpCBagWall(m, v3(3.9, 1.0, 0), v3(3.9, 1.55, 0), bag)
		stpCBagWall(m, v3(3.9, 2.45, 0), v3(3.9, 3.0, 0), bag)
	case BMonastery:
	case BDefInf, BDefVeh, BDefAir:
		s := c.S
		if s > 1 {
			stpCCrates(m, b, 0.06, 0.06, 1, int(k))
			stpCDrums(m, s-0.25, 0.12, 2, hexc(0x6a6e48))
			stpCTree(m, 0.18, s-0.2, 0.55, int(k))
		}
	case BWonder:
		for i, q := range [][3]float64{{0.6, 0.6, 1.3}, {0.5, 4.0, 1.1}, {0.7, 7.3, 1.25}, {4.0, 7.5, 1.0}, {7.4, 7.4, 1.2}, {7.5, 0.6, 1.15}, {4.2, 0.45, 1.05}} {
			stpCTree(m, q[0], q[1], q[2], 80+i)
		}
		stpCPropXW(m, 7.25, 2.1, 0.12, 1.0, 0.5, hexc(0xd8d4c8), b.acc)
		stpCPropXW(m, 7.25, 6.0, 0.12, 1.0, -0.4, hexc(0xd8d4c8), hexc(0x4a7ac0))
		m.Begin(2)
		stpCBNet(m, b, 6.7, 3.3, 7.8, 4.7, 0.85)
		stpCCrates(m, b, 6.85, 3.5, 4, 9)
		stpCFuelTank(m, b, 2.0, 0.45, 1.4, 0.2, b.wall2.Scale(1.1))
		stpCMast(m, b, 1.2, 6.9, 0.1, 1.6)
	case BSpecA:
		stpCTree(m, 0.2, 2.0, 0.85, 12)
		stpCTree(m, 3.8, 2.0, 0.8, 13)
		stpCDrums(m, 3.6, 1.5, 2, hexc(0x6a6e48))
	}
}

func stpCXNR(m *Mesh, b stpCBSty, k BKind, c *SFBCtx, g, a float64) {
	switch k {
	case BTownCenter:
		stpCNRTower(m, b, 0.72, 1.0, 0.8*g, 1.9+0.3*a, 0.2)
		stpCNRTower(m, b, 0.72, 3.0, 0.8*g, 1.5+0.25*a, 0.17)
		stpCSkyBridge(m, b, v3(0.75, 1.1, 0.8*g+1.0), v3(1.3, 1.45, 0.8*g+0.75), 0.035)
		stpCLandPad(m, b, 3.1, 0.9, 0.8*g+0.03, 0.36, false)
		stpCLandPad(m, b, 3.1, 3.1, 0.8*g+0.03, 0.3, false)
	case BHouse:
		stpCNRTower(m, b, 0.34, 1.66, 0.06, 1.1+0.15*a, 0.12)
		stpCCrates(m, b, 1.55, 0.15, 1, 2)
	case BBarracks:
		stpCNRTower(m, b, 2.2, 0.68, 1.0*g, 1.4+0.2*a, 0.17)
		for _, y := range []float64{0.4, 0.7, 1.0, 2.0, 2.3, 2.6} {
			m.Cylinder(2.8, y, 0.06, 0.62, 0.035, 8, b.wall)
		}
		m.Box(2.6, 0.3, 0.68, 2.9, 1.1, 0.74, b.wall2, b.wall)
		m.Box(2.6, 1.9, 0.68, 2.9, 2.7, 0.74, b.wall2, b.wall)
		m.Face(b.trim, v3(2.902, 0.3, 0.69), v3(2.902, 1.1, 0.69), v3(2.902, 1.1, 0.72), v3(2.902, 0.3, 0.72))
	case BStable:
		stpCNRTower(m, b, 0.55, 0.6, 1.25*g, 1.1+0.2*a, 0.15)
		stpCLandPad(m, b, 1.6, 1.8, 1.25*g+0.03, 0.4, false)
	case BSiege:
		stpCNRTower(m, b, 0.65, 3.3, 0.9*g, 1.6+0.25*a, 0.18)
		stpCNRTower(m, b, 3.3, 3.45, 0.06, 2.0+0.25*a, 0.2)
		stpCSkyBridge(m, b, v3(0.7, 3.3, 0.9*g+0.9), v3(3.2, 3.4, 1.4), 0.035)
	case BAirbase:
		stpCPropXW(m, 2.5, 1.5, 0.12, 0.95, 0.4, hexc(0xe8eaee), b.trim)
		m.Begin(2)
		stpCNRTower(m, b, 3.78, 0.25, 0.05, 1.6+0.2*a, 0.15)
		stpCLandPad(m, b, 1.0, 1.95, 0.9, 0.38, true)
	case BUniversity:
		stpCNRTower(m, b, 2.3, 0.6, 0.9*g, 1.8+0.3*a, 0.2)
		stpCSkyBridge(m, b, v3(2.2, 0.75, 0.9*g+0.7), v3(1.7, 1.1, 0.9*g+0.45), 0.03)
	case BCastle:
		stpCNRTower(m, b, 0.45, 0.45, 1.1*g+0.1*a+0.25, 1.4+0.3*a, 0.18)
		stpCNRTower(m, b, 0.45, 3.55, 1.1*g+0.1*a+0.25, 1.1+0.3*a, 0.16)
		stpCSkyBridge(m, b, v3(0.55, 0.55, 1.1*g+1.0), v3(1.35, 1.35, 1.0*g+0.6), 0.035)
		stpCSkyBridge(m, b, v3(0.55, 3.45, 1.1*g+0.9), v3(1.35, 2.65, 1.0*g+0.6), 0.035)
	case BDefInf, BDefVeh, BDefAir:
		s := c.S
		if s > 1 {
			m.Cylinder(0.25, s-0.25, 0.05, 0.08, 0.14, 10, b.pad.Scale(1.1))
			m.Dome(0.25, s-0.25, 0.13, 0.14, 0.1, 10, b.wall)
			m.GlowDot(b.glow, v3(0.39, s-0.25, 0.12), 0.02)
		}
	case BWonder:
		for i, q := range [][2]float64{{0.8, 0.8}, {0.8, 7.2}, {7.2, 0.8}, {7.2, 7.2}} {
			h := 3.6 + 0.8*float64(i%2) + 0.4*a
			stpCNRTower(m, b, q[0], q[1], 0.1, h, 0.32)
			d := v3(4-q[0], 4-q[1], 0).Norm()
			stpCSkyBridge(m, b, v3(q[0], q[1], 0.1+h*0.45).Add(d.Mul(0.3)), v3(4, 4, 0).Sub(d.Mul(2.6)).Add(v3(0, 0, 1.4)), 0.06)
		}
		stpCLandPad(m, b, 7.3, 4.0, 0.7, 0.5, true)
		for i, q := range [][2]float64{{4.0, 0.45}, {4.0, 7.55}, {0.45, 4.0}} {
			stpCTree(m, q[0], q[1], 0.8, 90+i)
		}
	case BSpecA:
		stpCNRTower(m, b, 0.55, 2.0, 0.06, 1.8+0.2*a, 0.18)
		stpCNRTower(m, b, 3.45, 2.0, 0.06, 1.5+0.2*a, 0.16)
	}
}

func stpCXIR(m *Mesh, b stpCBSty, k BKind, c *SFBCtx, g, a float64) {
	bag := hexc(0x8a7e5a)
	rub := b.wall.Scale(0.85)
	m.Begin(3)
	switch k {
	case BTownCenter:
		stpCGrime(m, 0, 3.708, 0.4, 3.6, 0.08, 0.6*g, 7, 11)
		stpCGrime(m, 1, 3.708, 0.4, 3.6, 0.08, 0.6*g, 6, 23)
		stpCGrime(m, 0, 3.158, 0.95, 3.05, 0.66*g, 1.1*g, 5, 31)
		m.Begin(2)
		stpCRubble(m, 0.22, 2.2, 0.25, 5, rub)
		stpCSearchlight(m, b, 3.5, 3.5, 0.62*g, 0.4)
		stpCSearchlight(m, b, 0.5, 0.5, 0.62*g, 0.35)
		stpCCrates(m, b, 3.72, 0.06, 1, 4)
		stpCVent(m, b, 1.1, 3.0, 1.12*g, 0.1, 0.08, 0.08)
	case BHouse:
		stpCGrime(m, 0, 1.758, 0.35, 1.65, 0.08, 0.66*g, 3, 3)
		m.Begin(2)
		stpCBagWall(m, v3(1.88, 0.2, 0), v3(1.88, 0.7, 0), bag)
		stpCCrates(m, b, 0.15, 1.72, 1, 5)
		stpCBDish(m, b, 1.25, 1.25, 0.7*g, 0.28)
		for i := 0; i < 5; i++ {
			x := 0.3 + float64(i)*0.32
			m.Rod(v3(x, 1.88, 0.05), v3(x, 1.88, 0.4), 0.012, 0.012, 3, b.dark)
		}
		m.Rod(v3(0.3, 1.88, 0.3), v3(1.58, 1.88, 0.3), 0.006, 0.006, 3, hexc(0x707070))
		m.Rod(v3(0.3, 1.88, 0.2), v3(1.58, 1.88, 0.2), 0.006, 0.006, 3, hexc(0x707070))
	case BBarracks:
		stpCGrime(m, 0, 2.608, 0.35, 2.65, 0.08, 0.68*g, 5, 7)
		stpCGrime(m, 1, 2.708, 0.35, 2.55, 0.08, 0.68*g, 4, 9)
		m.Begin(2)
		stpCSearchlight(m, b, 2.35, 0.55, 1.0*g, 0.35)
		stpCBagWall(m, v3(2.85, 0.3, 0), v3(2.85, 0.95, 0), bag)
		stpCBagWall(m, v3(2.85, 2.05, 0), v3(2.85, 2.7, 0), bag)
		stpCRubble(m, 0.15, 0.2, 0.15, 3, rub)
	case BStable:
		stpCGrime(m, 0, 2.708, 0.3, 0.68, 0.08, 1.1*g, 2, 5)
		stpCGrime(m, 0, 2.708, 2.32, 2.68, 0.08, 1.1*g, 2, 6)
		stpCGrime(m, 1, 2.708, 0.25, 2.65, 0.08, 0.85*g, 5, 8)
		m.Begin(2)
		stpCSearchlight(m, b, 2.4, 2.4, 1.25*g, 0.35)
		stpCRubble(m, 2.85, 2.85, 0.15, 9, rub)
		stpCCrates(m, b, 0.05, 2.75, 1, 6)
		m.Rod(v3(2.3, 0.45, 1.55*g), v3(2.3, 0.45, 1.25*g+0.3), 0.01, 0.01, 3, b.dark)
		m.Box(2.18, 0.35, 1.25*g+0.08, 2.42, 0.55, 1.25*g+0.3, hexc(0x6a6e72), hexc(0x7a7e82))
		m.Cylinder(1.0, 1.2, 1.25*g, 0.12, 0.2, 8, b.wall.Scale(1.1))
		m.Rod(v3(1.0, 1.2, 1.25*g+0.18), v3(1.4, 1.2, 1.25*g+0.2), 0.02, 0.018, 5, b.dark)
		m.Box(0.96, 1.05, 1.25*g+0.1, 1.04, 1.35, 1.25*g+0.26, b.roof, b.roof)
	case BSiege:
		stpCGrime(m, 0, 3.608, 0.35, 0.78, 0.08, 1.2*g, 2, 12)
		stpCGrime(m, 0, 3.608, 2.42, 2.95, 0.08, 1.2*g, 2, 13)
		m.Begin(2)
		stpCSearchlight(m, b, 3.3, 2.7, 1.35*g, 0.4)
		stpCRubble(m, 3.85, 3.8, 0.18, 14, rub)
		stpCBagWall(m, v3(3.85, 0.3, 0), v3(3.85, 0.75, 0), bag)
		stpCCrates(m, b, 2.4, 3.35, 2, 15)
	case BAirbase:
		stpCGrime(m, 1, 3.712, 0.4, 3.5, 0.82*g, 1.0*g, 6, 16)
		m.Begin(2)
		stpCPropTIE(m, 2.5, 1.5, 0.12, 0.95, 0.35, hexc(0x8a8e92), hexc(0x3a3e44))
		m.Begin(2)
		stpCRubble(m, 0.25, 2.2, 0.18, 17, rub)
		stpCSearchlight(m, b, 3.8, 0.2, 0.05, 0.5)
	case BUniversity:
		stpCGrime(m, 0, 2.608, 0.35, 2.55, 0.08, 0.62*g, 5, 18)
		m.Begin(2)
		stpCSearchlight(m, b, 2.4, 0.5, 0.9*g, 0.3)
		stpCRubble(m, 2.85, 2.8, 0.13, 19, rub)
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Rod(v3(2.55+q[0]*0.14, 0.45+q[1]*0.14, 0.05), v3(2.55+q[0]*0.05, 0.45+q[1]*0.05, 1.5), 0.015, 0.012, 4, b.dark)
		}
		for i := 1; i < 4; i++ {
			z := 0.05 + 1.45*float64(i)/4
			k := 0.14 - 0.09*float64(i)/4
			m.Box(2.55-k, 0.45-k, z-0.01, 2.55+k, 0.45+k, z+0.01, b.dark, b.dark)
		}
		m.OBox(v3(2.55, 0.45, 1.56), v3(0.5, 1, 0), 0.04, 0.3, 0.07, b.wall2, b.wall)
	case BCastle:
		stpCGrime(m, 0, 3.708, 0.35, 1.55, 0.08, 0.5*g, 3, 20)
		stpCGrime(m, 0, 3.708, 2.45, 3.65, 0.08, 0.5*g, 3, 21)
		m.Begin(2)
		for _, q := range [][2]float64{{3.55, 0.45}, {3.55, 3.55}} {
			stpCSearchlight(m, b, q[0], q[1], 1.1*g+0.1*a+0.36, 0.3)
		}
		stpCBagWall(m, v3(3.9, 1.1, 0), v3(3.9, 1.55, 0), bag)
		stpCBagWall(m, v3(3.9, 2.45, 0), v3(3.9, 2.9, 0), bag)
		stpCRubble(m, 0.15, 2.0, 0.14, 22, rub)
	case BDefInf, BDefVeh, BDefAir:
		s := c.S
		if s > 1 {
			stpCBagWall(m, v3(s-0.12, 0.2, 0), v3(s-0.12, 0.65, 0), bag)
			stpCRubble(m, 0.2, s-0.2, 0.12, int(k), rub)
		}
	case BWonder:
		m.Begin(3)
		for i := 0; i < 5; i++ {
			for j := 0; j < 3; j++ {
				y := 2.6 + float64(i)*0.6
				z := 1.3 + float64(j)*0.55*g
				m.Glow(hexc(0xff3020).Scale(0.55), v3(5.608, y-0.05, z), v3(5.608, y+0.05, z), v3(5.608, y+0.05, z+0.18), v3(5.608, y-0.05, z+0.18))
			}
		}
		m.Begin(2)
		m.Box(5.6, 0.6, 1.0, 7.4, 2.0, 1.12, hexc(0x2a2a2c), hexc(0x3a3a3e))
		for _, q := range [][2]float64{{5.9, 0.75}, {7.2, 0.75}, {7.2, 1.85}} {
			m.Rod(v3(q[0], q[1], 0.06), v3(q[0], q[1], 1.0), 0.05, 0.05, 6, hexc(0x2a2a2c))
		}
		stpCPropTIE(m, 6.6, 1.3, 1.12, 0.9, 0.3, hexc(0x8a8e92), hexc(0x3a3e44))
		m.Begin(2)
		for _, q := range [][2]float64{{1.0, 1.0}, {7.0, 7.0}} {
			stpCSearchlight(m, b, q[0], q[1], 0.06, 0.6)
		}
		stpCRubble(m, 7.2, 4.0, 0.4, 41, hexc(0x4a4440))
		stpCRubble(m, 1.0, 6.8, 0.35, 42, hexc(0x4a4440))
	case BSpecA:
		stpCGrime(m, 0, 3.708, 0.35, 1.25, 0.08, 0.6*g, 2, 24)
		stpCGrime(m, 0, 3.708, 2.75, 3.65, 0.08, 0.6*g, 2, 25)
		m.Begin(2)
		stpCSearchlight(m, b, 3.5, 3.4, 0.7*g, 0.3)
	}
}

func stpCPraetorian(m *Mesh, x, y, z, s float64) {
	red := hexc(0xa8141a)
	m.Box(x-0.12*s, y-0.12*s, z, x+0.12*s, y+0.12*s, z+0.12*s, hexc(0x1a1a1c), hexc(0x2a2a2c))
	z += 0.12 * s
	m.SetMat(MatCloth)
	m.Lathe(x, y, z, 0.42*s, [][2]float64{{0, 0.11 * s}, {0.5, 0.07 * s}, {1, 0.075 * s}}, 8, red.Scale(0.85), false)
	m.SetMat(MatMetal)
	m.OBox(v3(x, y, z+0.55*s), v3(1, 0, 0), 0.06*s, 0.1*s, 0.13*s, red, red.Scale(1.1))
	m.Lathe(x, y, z+0.68*s, 0.16*s, [][2]float64{{0, 0.05 * s}, {0.6, 0.055 * s}, {1, 0.01 * s}}, 6, red.Scale(1.1), false)
	m.Plate(red.Scale(0.9), v3(x-0.06*s, y, z+0.8*s), v3(x+0.04*s, y, z+0.82*s), v3(x-0.02*s, y, z+0.9*s))
	m.Rod(v3(x+0.08*s, y-0.08*s, z), v3(x+0.08*s, y-0.08*s, z+1.05*s), 0.012*s, 0.012*s, 4, hexc(0x9a9aa0))
	m.Rod(v3(x+0.08*s, y-0.08*s, z+1.05*s), v3(x+0.08*s, y-0.08*s, z+1.25*s), 0.03*s, 0.004, 4, hexc(0xc8c8d0))
}

func stpCWonderFO(m *Mesh, b stpCBSty, c *SFBCtx, g float64) {
	s := c.S
	cx, cy := s/2, s/2
	m.Begin(1)
	m.SetMat(MatCeramic)
	m.Prism(cx, cy, 0.06, 0.4, 3.4, 6, b.wall2)
	m.Prism(cx, cy, 0.42, 0.05, 3.0, 6, b.trim)
	m.Prism(cx, cy, 0.46, 0.4, 2.6, 6, b.wall)
	m.Prism(cx, cy, 0.82, 0.04, 2.3, 6, b.trim)
	m.SetMat(MatMetal)
	for i := 0; i < 6; i++ {
		an := float64(i) * math.Pi / 3
		p := v3(cx+math.Cos(an)*3.1, cy+math.Sin(an)*3.1, 0.46)
		stpCPwrnode(m, b, p.X, p.Y, 0.46-0.04, 0.7)
	}
	m.Begin(2)
	z0 := 0.86
	hx0, hx1, hy0, hy1 := cx-1.3, cx+1.0, cy-1.05, cy+1.05
	hh := 1.15 * g
	m.Box(hx0, hy0, z0, hx1, hy1, z0+0.03, b.dark, hexc(0x0c0c0e))
	red := hexc(0xb01818)
	m.SetMat(MatCloth)
	m.Box(hx0, hy0, z0, hx0+0.08, hy1, z0+hh, red.Scale(0.8), red)
	m.Box(hx0, hy0, z0, hx1-0.25, hy0+0.06, z0+hh, red.Scale(0.75), red)
	m.Box(hx0, hy1-0.06, z0, hx1-0.25, hy1, z0+hh, red.Scale(0.85), red)
	m.SetMat(MatMetal)
	for i := 0; i < 5; i++ {
		x := hx0 + 0.25 + float64(i)*0.38
		m.Face(red.Scale(1.25), v3(x, hy1+0.004, z0+0.05), v3(x+0.08, hy1+0.004, z0+0.05), v3(x+0.08, hy1+0.004, z0+hh-0.05), v3(x, hy1+0.004, z0+hh-0.05))
	}
	m.Box(hx0-0.05, hy0-0.05, z0+hh, hx1+0.05, hy1+0.05, z0+hh+0.12, b.wall, b.wall2)
	m.Face(b.trim, v3(hx1+0.052, hy0-0.05, z0+hh+0.03), v3(hx1+0.052, hy1+0.05, z0+hh+0.03), v3(hx1+0.052, hy1+0.05, z0+hh+0.07), v3(hx1+0.052, hy0-0.05, z0+hh+0.07))
	for i := 0; i < 5; i++ {
		y := hy0 + 0.1 + float64(i)*(hy1-hy0-0.2)/4
		m.Box(hx1-0.12, y-0.06, z0, hx1, y+0.06, z0+hh, hexc(0x141416), hexc(0x222226))
	}
	m.Box(hx0+0.15, cy-0.4, z0, hx0+0.65, cy+0.4, z0+0.15, hexc(0x1a1a1c), hexc(0x26262a))
	m.Box(hx0+0.2, cy-0.14, z0+0.15, hx0+0.32, cy+0.14, z0+0.75, hexc(0x2a2a2e), hexc(0x3a3a3e))
	m.Box(hx0+0.32, cy-0.14, z0+0.15, hx0+0.5, cy+0.14, z0+0.32, hexc(0x2a2a2e), hexc(0x3a3a3e))
	m.GlowDot(hexc(0xff3020), v3(hx0+0.7, cy, z0+0.8), 0.18)
	for _, d := range []float64{-1, 1} {
		stpCPraetorian(m, hx1+0.35, cy+d*0.75, z0, 0.9)
	}
	m.Begin(3)
	sz := z0 + hh + 0.12
	m.SetMat(MatCeramic)
	sh := 2.3 * g
	m.Loft([]float64{cx - 0.55, cx + 0.45}, [][][2]float64{{{cy - 0.4, sz}, {cy + 0.4, sz}, {cy + 0.06, sz + sh}, {cy - 0.06, sz + sh}}, {{cy - 0.4, sz}, {cy + 0.4, sz}, {cy + 0.04, sz + sh*0.85}, {cy - 0.04, sz + sh*0.85}}}, b.wall, true)
	m.SetMat(MatMetal)
	m.Glow(b.glow, v3(cx+0.455, cy-0.05, sz+0.1), v3(cx+0.455, cy+0.05, sz+0.1), v3(cx+0.455, cy+0.02, sz+sh*0.8), v3(cx+0.455, cy-0.02, sz+sh*0.8))
	zw := sz + 1.45*g
	A := v3(cx+3.1, cy, zw+0.1)
	L := v3(cx-1.8, cy+3.7, zw-0.3)
	R := v3(cx-1.8, cy-3.7, zw-0.3)
	N := v3(cx-0.7, cy, zw+0.2)
	C := v3(cx+0.7, cy, zw+0.42)
	dn := v3(0, 0, -0.16)
	wcol := hexc(0x2e3034)
	m.SetMat(MatPanel)
	m.Face(wcol.Scale(1.15), A, L, C)
	m.Face(wcol.Scale(1.05), C, L, N)
	m.Face(wcol.Scale(1.2), A, C, R)
	m.Face(wcol.Scale(1.0), C, N, R)
	m.Face(wcol.Scale(0.6), A.Add(dn), R.Add(dn), N.Add(dn), L.Add(dn))
	for _, e := range [][2]V3{{A, L}, {L, N}, {N, R}, {R, A}} {
		m.Face(wcol.Scale(0.8), e[0], e[1], e[1].Add(dn), e[0].Add(dn))
	}
	m.SetMat(MatMetal)
	m.Begin(4)
	for i := 0; i < 4; i++ {
		x := cx - 0.3 + float64(i)*0.32
		w := 0.45 - 0.08*float64(i)
		m.Box(x-0.14, cy-w, zw+0.25, x+0.14, cy+w, zw+0.42+0.06*float64(3-i), wcol.Scale(1.25), wcol.Scale(1.4))
	}
	for i := 1; i < 6; i++ {
		f := float64(i) / 6
		for _, e := range [][2]V3{{A, L}, {A, R}} {
			p := lerp3(e[0], e[1], f)
			m.GlowDot(b.glow, p.Add(v3(0.02, 0, -0.06)), 0.04)
		}
	}
	m.GlowDot(b.glow, v3(cx, cy, sz+sh+0.06), 0.08)
	for i := 1; i < 5; i++ {
		f := float64(i) / 5
		for _, e := range [][2]V3{{L, N}, {R, N}} {
			m.GlowDot(hexc(0x9ad0ff), lerp3(e[0], e[1], f).Add(v3(-0.04, 0, -0.06)), 0.06)
		}
	}
	for _, e := range [][2]V3{{A, L}, {A, R}} {
		u := e[1].Sub(e[0])
		in := v3(-0.35, 0, 0.02)
		m.Face(hexc(0x5a5e66), e[0].Add(v3(0, 0, 0.006)), e[1].Add(v3(0, 0, 0.006)), e[1].Add(in).Add(v3(0, 0, 0.03)).Add(u.Mul(-0.08)), e[0].Add(in).Add(v3(0, 0, 0.03)))
	}
	stpCBEmblem(m, b, cx+2.25, cy, 0.66, 0.2)
	stpCBSign(m, b, cx+2.25, cy-1.0, cy-0.6, 0.5, 0.8, c.PC)
}

func stpCTempleRes(m *Mesh, b stpCBSty, c *SFBCtx, g, a float64) {
	s := c.S
	cx, cy := s/2, s/2
	m.Begin(1)
	rock := hexc(0x7a786e)
	m.SetMat(MatRock)
	m.Lathe(cx, cy, 0.05, 0.75*g, [][2]float64{{0, 1.42}, {0.25, 1.3}, {0.55, 1.0}, {0.85, 0.6}, {1, 0.35}}, 9, rock, true)
	m.SetMat(MatLeaf)
	m.Lathe(cx, cy, 0.05+0.3*g, 0.46*g, [][2]float64{{0, 1.2}, {0.4, 0.98}, {0.8, 0.62}, {1, 0.36}}, 9, hexc(0x5a7a3a), true)
	m.SetMat(MatMetal)
	m.Begin(2)
	m.SetMat(MatStone)
	for i, q := range [][3]float64{{0.9, 0.45, 0.2}, {1.15, 2.6, 0.2}, {-0.4, 1.15, 0.45}, {0.2, -0.95, 0.4}} {
		an := math.Atan2(q[1], q[0])
		x, y := cx+math.Cos(an)*1.05, cy+math.Sin(an)*1.05
		if i >= 2 {
			x, y = cx+q[0], cy+q[1]
		}
		hz := 0.05 + q[2]*g
		r := 0.24 - 0.03*float64(i%2)
		m.Lathe(x, y, hz, r*1.5, [][2]float64{{0, r}, {0.4, r * 0.9}, {0.75, r * 0.55}, {1, 0.02}}, 8, hexc(0x8a8478).Scale(0.95+0.05*float64(i%2)), false)
		ux, uy := math.Cos(an), math.Sin(an)
		dp := v3(x+ux*r*0.95, y+uy*r*0.95, hz)
		m.Face(hexc(0x1a1814), dp.Add(v3(-uy*0.06, ux*0.06, 0)), dp.Add(v3(uy*0.06, -ux*0.06, 0)), dp.Add(v3(uy*0.05, -ux*0.05, 0.16)), dp.Add(v3(-uy*0.05, ux*0.05, 0.16)))
	}
	tz := 0.05 + 0.75*g
	m.OBox(v3(cx-0.05, cy, tz+0.2), v3(1, 0.2, 0), 0.38, 0.34, 0.26, rock.Scale(0.9), rock.Scale(1.05))
	m.OBox(v3(cx-0.15, cy+0.1, tz+0.48), v3(1, -0.3, 0), 0.25, 0.22, 0.12, rock.Scale(0.85), rock)
	m.SetMat(MatMetal)
	m.Face(hexc(0x0a0a08), v3(cx+0.34, cy-0.14, tz-0.04), v3(cx+0.37, cy+0.1, tz-0.04), v3(cx+0.37, cy+0.06, tz+0.28), v3(cx+0.35, cy-0.02, tz+0.34), v3(cx+0.34, cy-0.1, tz+0.28))
	m.GlowDot(hexc(0x80c0ff).Scale(0.6), v3(cx+0.38, cy-0.02, tz+0.12), 0.05)
	m.SetMat(MatBark)
	tr := v3(cx-0.45, cy-0.45, tz-0.1)
	m.Rod(tr, tr.Add(v3(0.05, -0.1, 0.45)), 0.08, 0.05, 6, hexc(0x5a4632))
	m.Rod(tr.Add(v3(0.05, -0.1, 0.45)), tr.Add(v3(-0.2, -0.25, 0.7)), 0.05, 0.03, 5, hexc(0x5a4632))
	m.Rod(tr.Add(v3(0.05, -0.1, 0.45)), tr.Add(v3(0.25, -0.05, 0.75)), 0.045, 0.025, 5, hexc(0x5a4632))
	m.SetMat(MatLeaf)
	for _, o := range []V3{v3(-0.22, -0.28, 0.78), v3(0.28, -0.05, 0.82), v3(0.0, -0.15, 0.92)} {
		p := tr.Add(o)
		m.Ellipsoid(p.Add(v3(0, 0, -0.1)), p.Add(v3(0, 0, 0.1)), 0.18, 7, hexc(0x4a6a30))
	}
	m.SetMat(MatStone)
	for i := 0; i < 6; i++ {
		f := float64(i) / 6
		x := cx + 1.35 - f*0.95
		z := 0.05 + f*0.72*g
		m.Box(x-0.08, cy-0.12, z, x+0.08, cy+0.12, z+0.05, hexc(0x8a8478), hexc(0x9a9488))
	}
	m.SetMat(MatMetal)
	stpCBEmblem(m, b, cx+1.1, cy+0.75, 0.45, 0.1)
	stpCBSign(m, b, s-0.15, 0.3, 0.6, 0.08, 0.26, c.PC)
}

func stpCTempleNR(m *Mesh, b stpCBSty, c *SFBCtx, g, a float64) {
	s := c.S
	cx, cy := s/2, s/2
	st := hexc(0x8e8674)
	moss := hexc(0x4e6a34)
	m.Begin(1)
	m.SetMat(MatStone)
	z := 0.05
	ws := []float64{2.5, 1.9, 1.35}
	hs := []float64{0.45, 0.4, 0.35}
	for i := range ws {
		w := ws[i] / 2
		h := hs[i] * g
		stpCBFrust(m, cx-w-0.1, cy-w, cx+w-0.1, cy+w, z, h, 0.08, st.Scale(1-0.04*float64(i)), st.Scale(1.06))
		z += h
	}
	m.Box(cx-0.55, cy-0.45, z, cx+0.35, cy+0.45, z+0.38*g, st.Scale(1.05), st.Scale(1.12))
	m.Box(cx-0.6, cy-0.5, z+0.38*g, cx+0.4, cy+0.5, z+0.44*g, st.Scale(0.95), st.Scale(1.15))
	m.SetMat(MatMetal)
	for i := 0; i < 4; i++ {
		y := cy - 0.33 + float64(i)*0.22
		m.Glow(hexc(0xd0e0ff).Scale(0.7), v3(cx+0.355, y-0.05, z+0.12*g), v3(cx+0.355, y+0.05, z+0.12*g), v3(cx+0.355, y+0.05, z+0.28*g), v3(cx+0.355, y-0.05, z+0.28*g))
	}
	m.Begin(2)
	m.SetMat(MatStone)
	top := z
	for i := 0; i < 8; i++ {
		f := float64(i) / 8
		x := cx + 1.15 - f*0.6
		zz := 0.05 + f*(top-0.05-0.35*g)
		m.Box(x-0.1, cy-0.3, zz, x+0.1, cy+0.3, zz+(top-0.05)/9, st.Scale(1.1), st.Scale(1.2))
	}
	m.SetMat(MatMetal)
	m.Face(hexc(0x141410), v3(cx-0.6, cy+1.25+0.006, 0.05), v3(cx+0.4, cy+1.25+0.006, 0.05), v3(cx+0.4, cy+1.25+0.006, 0.38*g), v3(cx-0.6, cy+1.25+0.006, 0.38*g))
	m.SetMat(MatLeaf)
	for i := 0; i < 6; i++ {
		f := stpCH(i + 40)
		y := cy - 1.2 + 2.4*f
		zz := 0.05 + 0.35*g*stpCH(i+50)
		m.Face(moss, v3(cx+1.155, y-0.12, zz), v3(cx+1.155, y+0.12, zz), v3(cx+1.155, y+0.06, zz+0.3), v3(cx+1.155, y-0.08, zz+0.25))
		x := cx - 1.3 + 2.4*stpCH(i+60)
		m.Face(moss.Scale(1.1), v3(x-0.12, cy+1.256, zz), v3(x+0.12, cy+1.256, zz), v3(x+0.08, cy+1.256, zz+0.32), v3(x-0.1, cy+1.256, zz+0.26))
	}
	m.SetMat(MatMetal)
	for i, q := range [][3]float64{{0.2, 0.2, 1.3}, {0.25, 2.8, 1.15}, {2.85, 2.85, 1.0}, {2.8, 0.18, 1.2}, {0.15, 1.5, 0.95}} {
		stpCTree(m, q[0], q[1], q[2]*(0.9+0.1*a/3), 70+i)
	}
	stpCBanner(m, cx+0.36, cy, z+0.36*g, 0.1, 0.3, b.trim, b.wall)
	stpCBSign(m, b, s-0.15, 0.95, 1.25, 0.08, 0.26, c.PC)
}

func stpCTempleIR(m *Mesh, b stpCBSty, c *SFBCtx, g float64) {
	s := c.S
	m.Begin(2)
	dk := hexc(0x1e1e22)
	for _, d := range []float64{-1, 1} {
		y := 1.5 + d*0.55
		x := s - 0.18
		m.Box(x-0.1, y-0.1, 0.06, x+0.1, y+0.1, 0.16, dk.Scale(1.3), dk.Scale(1.5))
		m.SetMat(MatCloth)
		m.Lathe(x, y, 0.16, 0.6, [][2]float64{{0, 0.11}, {0.6, 0.08}, {0.85, 0.065}, {1, 0.03}}, 8, dk, false)
		m.SetMat(MatMetal)
		m.Ellipsoid(v3(x-0.01, y, 0.7), v3(x+0.02, y, 0.86), 0.07, 7, dk.Scale(1.2))
		for _, e := range []float64{-1, 1} {
			m.GlowDot(hexc(0xff2010), v3(x+0.06, y+e*0.025, 0.78), 0.012)
		}
		ox, oy := 0.2, 1.5+d*1.25
		m.Lathe(ox, oy, 0.06, 1.3*g, [][2]float64{{0, 0.1}, {0.9, 0.07}, {1, 0.01}}, 4, dk, false)
		for i := 0; i < 4; i++ {
			m.Glow(hexc(0xff3020).Scale(0.8), v3(ox+0.095-0.03*float64(i)*0.05, oy-0.02, 0.25+float64(i)*0.25*g), v3(ox+0.095, oy+0.02, 0.25+float64(i)*0.25*g), v3(ox+0.09, oy+0.02, 0.33+float64(i)*0.25*g), v3(ox+0.09, oy-0.02, 0.33+float64(i)*0.25*g))
		}
	}
	m.SetMat(MatStone)
	m.Cylinder(s-0.2, 0.2, 0.06, 0.45, 0.07, 8, hexc(0x3a3a3e))
	m.OBox(v3(s-0.45, 0.2, 0.1), v3(1, 0.3, 0), 0.18, 0.06, 0.06, hexc(0x3a3a3e), hexc(0x4a4a4e))
	m.SetMat(MatMetal)
	m.Frustum(s-0.2, s-0.2, 0.06, 0.22, 0.08, 0.06, 6, dk)
	m.GlowDot(hexc(0xff4020), v3(s-0.2, s-0.2, 0.33), 0.06)
}

func stpCDefDetail(m *Mesh, b stpCBSty, k BKind, c *SFBCtx, g, a float64) {
	s := c.S
	cx, cy := s/2, s/2
	m.Begin(2)
	switch k {
	case BTower:
		h := 1.4 * g
		switch b.st {
		case stpFO:
			m.Loft([]float64{0.28, 0.72}, [][][2]float64{stpCTrap(0.42, 0.26, h-0.1, 0.32), stpCTrap(0.34, 0.22, h-0.1, 0.26)}, b.wall2, true)
			m.Glow(b.glow, v3(0.722, 0.38, h+0.04), v3(0.722, 0.62, h+0.04), v3(0.722, 0.6, h+0.09), v3(0.722, 0.4, h+0.09))
			m.Face(b.trim, v3(0.28, 0.29, h+0.16), v3(0.72, 0.33, h+0.16), v3(0.72, 0.67, h+0.16), v3(0.28, 0.71, h+0.16))
			stpCPwrnode(m, b, 0.15, 0.85, 0.02, 0.45)
		case stpRes:
			m.Box(0.28, 0.28, h, 0.72, 0.72, h+0.04, b.dark, hexc(0x6a5a3a))
			for _, q := range [][2]float64{{0.3, 0.3}, {0.7, 0.3}, {0.7, 0.7}, {0.3, 0.7}} {
				m.Rod(v3(q[0], q[1], h+0.04), v3(q[0], q[1], h+0.32), 0.012, 0.012, 3, b.dark)
			}
			old := m.SetMat(MatCloth)
			m.Face(b.wall2.Mix(b.camo, 0.4), v3(0.24, 0.24, h+0.32), v3(0.76, 0.24, h+0.32), v3(0.76, 0.76, h+0.32), v3(0.24, 0.76, h+0.32))
			m.Face(b.wall2.Scale(0.9), v3(0.72, 0.28, h+0.04), v3(0.72, 0.72, h+0.04), v3(0.72, 0.72, h+0.16), v3(0.72, 0.28, h+0.16))
			m.SetMat(old)
			m.Rod(v3(0.75, 0.42, 0.05), v3(0.73, 0.42, h), 0.01, 0.01, 3, b.dark)
			m.Rod(v3(0.75, 0.58, 0.05), v3(0.73, 0.58, h), 0.01, 0.01, 3, b.dark)
			stpCBagWall(m, v3(0.1, 0.12, 0), v3(0.9, 0.12, 0), hexc(0x9a8a62))
		case stpNR:
			stpCNRTower(m, b, 0.5, 0.5, h*0.5, h*0.75, 0.13)
			m.Lathe(0.5, 0.5, h*0.5, 0.05, [][2]float64{{0, 0.24}, {1, 0.24}}, 10, b.trim, false)
		default:
			for _, q := range [][2]float64{{0.2, 0.2}, {0.8, 0.2}, {0.8, 0.8}, {0.2, 0.8}} {
				m.Rod(v3(q[0], q[1], h+0.13), v3(q[0], q[1], h+0.28), 0.01, 0.01, 3, b.dark)
			}
			m.Box(0.19, 0.19, h+0.26, 0.81, 0.81, h+0.28, b.dark, b.dark)
			stpCSearchlight(m, b, 0.7, 0.7, h+0.13, 0.22)
			stpCBagWall(m, v3(0.12, 0.85, 0), v3(0.88, 0.85, 0), hexc(0x8a7e5a))
			stpCGrime(m, 0, 0.5+0.22*1.2+0.004, 0.32, 0.68, 0.1, h*0.9, 2, 3)
		}
		return
	}
	switch b.st {
	case stpFO:
		r := ternF(k == BDefInf, 0.42, 0.75)
		z := 0.06 + 0.4*g
		m.SetMat(MatCeramic)
		m.Prism(cx, cy, z-0.03, 0.03, r*1.03, 6, b.trim)
		m.Prism(cx, cy, 0.06, 0.05, r*1.12, 6, b.wall)
		m.SetMat(MatMetal)
		for i := 0; i < 6; i++ {
			an := float64(i)*math.Pi/3 + math.Pi/6
			p := v3(cx+math.Cos(an)*r*0.92, cy+math.Sin(an)*r*0.92, 0.2)
			m.GlowDot(b.glow, p, 0.018)
		}
		m.Begin(3)
		bx := cx - ternF(k == BDefInf, 0.28, 0.5)
		m.Box(bx-0.1, cy-0.12, z, bx+0.06, cy+0.12, z+0.18, b.wall2, b.trim.Scale(0.8))
		m.Glow(b.glow, v3(bx-0.102, cy-0.08, z+0.06), v3(bx-0.102, cy+0.08, z+0.06), v3(bx-0.102, cy+0.08, z+0.09), v3(bx-0.102, cy-0.08, z+0.09))
		if k == BDefVeh {
			for i := 0; i < 3; i++ {
				x := cx + 0.6 + float64(i)*0.15
				m.LatheAxis(v3(x, cy, z+0.2), v3(1, 0, 0), 0.05, [][2]float64{{0, 0.09}, {1, 0.09}}, 8, b.wall2, true)
			}
			for _, d := range []float64{-1, 1} {
				m.OBox(v3(cx-0.05, cy+d*0.44, z+0.16), v3(1, 0, 0), 0.32, 0.03, 0.14, b.wall, b.trim.Scale(0.85))
			}
		}
		if k == BDefInf {
			for _, d := range []float64{-1, 1} {
				m.OBox(v3(cx+0.0, cy+d*0.24, z+0.12), v3(1, 0, 0), 0.2, 0.025, 0.1, b.wall, b.trim.Scale(0.85))
				m.LatheAxis(v3(cx+0.25, cy+d*0.08, z+0.12), v3(1, 0, 0), 0.12, [][2]float64{{0, 0.04}, {1, 0.035}}, 8, b.wall2, true)
			}
		}
		if k == BDefAir {
			m.Plate(b.wall2, v3(cx+0.2, cy-0.4, z+0.25), v3(cx-0.15, cy-0.4, z+0.25), v3(cx+0.05, cy-0.4, z+0.75))
			m.GlowDot(b.glow, v3(cx+0.05, cy-0.4, z+0.76), 0.025)
		}
	case stpRes:
		if k != BDefInf {
			stpCBNet(m, b, cx-0.65, cy-0.65, cx+0.15, cy+0.65, 0.85)
			m.Begin(3)
			m.Box(cx-0.75, cy+0.5, 0.05, cx-0.5, cy+0.72, 0.2, hexc(0x6a6e48), hexc(0x7a7e58))
			m.Face(b.acc, v3(cx-0.498, cy+0.52, 0.1), v3(cx-0.498, cy+0.7, 0.1), v3(cx-0.498, cy+0.7, 0.14), v3(cx-0.498, cy+0.52, 0.14))
		} else {
			m.Box(0.08, 0.08, 0.05, 0.26, 0.24, 0.18, hexc(0x6a6e48), hexc(0x7a7e58))
			stpCDrums(m, 0.08, 0.72, 2, hexc(0x8a6a3a))
			m.Rod(v3(0.85, 0.85, 0.05), v3(0.85, 0.85, 0.75), 0.01, 0.008, 3, b.dark)
			m.GlowDot(hexc(0xff3020), v3(0.85, 0.85, 0.76), 0.02)
		}
		m.SetMat(MatCloth)
		m.Lathe(cx, cy, 0.33, 0.05, [][2]float64{{0, ternF(k == BDefInf, 0.37, 0.7)}, {1, ternF(k == BDefInf, 0.35, 0.68)}}, 10, hexc(0x8a7a52), false)
		m.SetMat(MatMetal)
	case stpNR:
		r := ternF(k == BDefInf, 0.35, 0.65)
		m.Cylinder(cx, cy, 0.05, 0.04, r*1.25, 12, b.pad.Scale(1.1))
		m.Lathe(cx, cy, 0.06+0.45*g*0.65, 0.04, [][2]float64{{0, r * 0.88}, {1, r * 0.86}}, 12, b.trim, false)
		m.Begin(3)
		z := 0.06 + 0.45*g
		stpADish(m, v3(cx-r*0.6, cy+r*0.5, z), v3(-0.3, 0.5, 0.8).Norm(), 0.1+0.05*float64(ternInt(k == BDefInf, 0, 1)), b.wall2)
		m.GlowDot(b.glow, v3(cx+r*0.82, cy, 0.2), 0.025)
	default:
		r := ternF(k == BDefInf, 0.4, 0.75)
		stpCGrime(m, 0, cx+r*1.2+0.004-0.02, cy-r*0.9, cy+r*0.9, 0.08, 0.06+0.35*g, 3, int(k)*7)
		m.Begin(3)
		z := 0.06 + 0.4*g
		if k == BDefInf {
			m.Box(0.06, 0.74, 0.05, 0.26, 0.94, 0.2, hexc(0x5a5e62), hexc(0x6a6e72))
			m.OBox(v3(cx+0.26, cy, z+0.12), v3(1, 0, 0), 0.02, 0.24, 0.12, b.wall.Scale(1.1), b.wall2)
			m.Cylinder(cx-0.05, cy-0.27, z, 0.16, 0.06, 8, b.wall2)
			stpCBagWall(m, v3(0.88, 0.12, 0), v3(0.88, 0.5, 0), hexc(0x8a7e5a))
		} else {
			stpCSearchlight(m, b, cx-0.45, cy+0.45, z, 0.3)
			stpCCrates(m, b, 0.08, 0.08, 1, int(k)+3)
		}
	}
}

type stpCBSty struct {
	st                                       int
	wall, wall2, roof, trim, glow, dark, pad RGB
	acc                                      RGB
	camo                                     RGB
}

var stpCBStys = [4]stpCBSty{{st: stpFO, wall: hexc(0x1c1d21), wall2: hexc(0x2c2e33), roof: hexc(0x232428), trim: hexc(0xe6e8ea), glow: hexc(0xff2a22), dark: hexc(0x08080a), pad: hexc(0x3a3c41), acc: hexc(0xd0021b), camo: hexc(0x9a9ea4)}, {st: stpRes, wall: hexc(0xa89a78), wall2: hexc(0x6a6c46), roof: hexc(0x5e6040), trim: hexc(0xd9782a), glow: hexc(0xffb050), dark: hexc(0x3a3a2c), pad: hexc(0x8a7a5a), acc: hexc(0xd9782a), camo: hexc(0x5d7a38)}, {st: stpNR, wall: hexc(0xe4e6e8), wall2: hexc(0xc4cad2), roof: hexc(0xd4d8dc), trim: hexc(0x2f5fa8), glow: hexc(0x70c8ff), dark: hexc(0x2a3038), pad: hexc(0xa8acb0), acc: hexc(0xe07a28), camo: hexc(0x8ab4d0)}, {st: stpIR, wall: hexc(0x7c8084), wall2: hexc(0x4f5834), roof: hexc(0x6a6e72), trim: hexc(0xd8d8d2), glow: hexc(0x8aff90), dark: hexc(0x1e2022), pad: hexc(0x66686a), acc: hexc(0x26385e), camo: hexc(0xa08e60)}}

func stpCBFrust(m *Mesh, x0, y0, x1, y1, z0, h, in float64, side, top RGB) {
	b := []V3{v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)}
	t := []V3{v3(x0+in, y0+in, z0+h), v3(x1-in, y0+in, z0+h), v3(x1-in, y1-in, z0+h), v3(x0+in, y1-in, z0+h)}
	m.Face(top, t...)
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		col := side
		if i == 0 || i == 3 {
			col = side.Scale(0.92)
		}
		m.Face(col, b[i], b[j], t[j], t[i])
	}
}

func stpCBSlopeQuad(m *Mesh, col RGB, glow bool, side int, x0, y0, x1, y1, z0, h, in, f0, f1, s0, s1 float64) {
	p := func(f, s float64) V3 {
		if side == 0 {
			return v3(x1-in*f+0.006, y0+in*f+(y1-y0-2*in*f)*s, z0+h*f)
		}
		return v3(x0+in*f+(x1-x0-2*in*f)*s, y1-in*f+0.006, z0+h*f)
	}
	pts := []V3{p(f0, s0), p(f0, s1), p(f1, s1), p(f1, s0)}
	if glow {
		m.Glow(col, pts...)
	} else {
		m.Face(col, pts...)
	}
}

func stpCBOct(m *Mesh, x0, y0, x1, y1, z0, h, ch float64, side, top RGB) {
	pts := []V3{v3(x0+ch, y0, 0), v3(x1-ch, y0, 0), v3(x1, y0+ch, 0), v3(x1, y1-ch, 0), v3(x1-ch, y1, 0), v3(x0+ch, y1, 0), v3(x0, y1-ch, 0), v3(x0, y0+ch, 0)}
	var tp []V3
	for i, p := range pts {
		q := pts[(i+1)%8]
		m.Face(side, v3(p.X, p.Y, z0), v3(q.X, q.Y, z0), v3(q.X, q.Y, z0+h), v3(p.X, p.Y, z0+h))
		tp = append(tp, v3(p.X, p.Y, z0+h))
	}
	m.Face(top, tp...)
}

func stpCBBlob(m *Mesh, col RGB, o, u, v V3, ru, rv float64, seed int) {
	pts := []V3{o}
	for i := 0; i <= 7; i++ {
		a := float64(i%7) * 2 * math.Pi / 7
		k := 0.6 + 0.4*math.Abs(math.Sin(float64(seed*7+i%7)*2.39+0.7))
		pts = append(pts, o.Add(u.Mul(math.Cos(a)*ru*k)).Add(v.Mul(math.Sin(a)*rv*k)))
	}
	m.Face(col, pts...)
}

func stpCBCamo(m *Mesh, b stpCBSty, x0, y0, x1, y1, z0, z1 float64, roof bool) {
	w, d, h := x1-x0, y1-y0, z1-z0
	seed := int(x0*17+y0*11+z0*7) & 63
	X, Y, Z := v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)
	cols := []RGB{b.wall2, b.camo, b.wall2.Scale(0.72)}
	nf := max(2, min(5, int(math.Max(w, d)/0.55)))
	for i := 0; i < nf; i++ {
		f := (float64(i) + 0.5) / float64(nf)
		fz := 0.3 + 0.4*math.Abs(math.Sin(float64(seed*3+i)*1.3))
		r := math.Min(0.24, h*0.32)
		ry := math.Min(r*1.5, d/float64(nf)*0.62)
		stpCBBlob(m, cols[(i+seed)%3], v3(x1+0.007, y0+d*f, z0+h*fz), Y, Z, ry, r, seed+i)
		rx := math.Min(r*1.5, w/float64(nf)*0.62)
		stpCBBlob(m, cols[(i+seed+1)%3], v3(x0+w*f, y1+0.007, z0+h*(1-fz)), X, Z, rx, r, seed+i+5)
	}
	if roof {
		for i := 0; i < 4; i++ {
			r := math.Min(w, d) * (0.15 + 0.03*float64(i%2))
			fx := 0.22 + 0.19*float64(i)
			fy := 0.25 + 0.5*math.Abs(math.Sin(float64(seed+i*2)*1.7))
			stpCBBlob(m, cols[(i+2)%3], v3(x0+w*fx, y0+d*fy, z1+0.006), X, Y, r*1.3, r, seed+i+11)
		}
	}
}

func stpCBBags(m *Mesh, a, b V3, col RGB) {
	d := b.Sub(a)
	n := max(2, int(d.Len()/0.22))
	u := d.Mul(1 / float64(n))
	for k := 0; k < 2; k++ {
		off := u.Mul(0.5 * float64(k))
		for i := 0; i < n-k; i++ {
			p := a.Add(u.Mul(float64(i))).Add(off).Add(v3(0, 0, 0.05+0.08*float64(k)))
			m.Ellipsoid(p, p.Add(u.Mul(0.95)), 0.055, 5, col.Scale(1-0.06*float64((i+k)%2)))
		}
	}
}

func stpCBNet(m *Mesh, b stpCBSty, x0, y0, x1, y1, z float64) {
	m.SetMat(MatCloth)
	xm, ym := (x0+x1)/2, (y0+y1)/2
	c := v3(xm, ym, z-0.12)
	cs := []V3{v3(x0, y0, z), v3(x1, y0, z), v3(x1, y1, z), v3(x0, y1, z)}
	mid := []V3{v3(xm, y0, z-0.05), v3(x1, ym, z-0.05), v3(xm, y1, z-0.05), v3(x0, ym, z-0.05)}
	col := b.wall2.Mix(b.camo, 0.3)
	for i := 0; i < 4; i++ {
		m.Face(col.Scale(0.9+0.08*float64(i%2)), cs[i], mid[i], c, mid[(i+3)%4])
	}
	m.SetMat(MatMetal)
	for _, p := range cs {
		m.Rod(v3(p.X, p.Y, z-0.6), p, 0.012, 0.01, 4, b.dark)
	}
}

func stpCBPad(m *Mesh, b stpCBSty, s, in float64) {
	m.Begin(0)
	m.SetMat(MatCut)
	switch b.st {
	case stpRes:
		m.SetMat(MatGround)
	case stpFO:
		ch := (s - 2*in) * 0.16
		m.SetMat(MatCeramic)
		stpCBOct(m, in, in, s-in, s-in, 0, 0.05, ch, b.pad.Scale(0.8), b.pad)
		m.SetMat(MatMetal)
		stpCBOct(m, in+0.06, in+0.06, s-in-0.06, s-in-0.06, 0.05, 0.012, ch*0.8, b.trim, b.pad.Scale(1.15))
		return
	case stpIR:
		m.SetMat(MatFerro)
	}
	m.Box(in, in, 0, s-in, s-in, 0.06, b.pad.Scale(0.85), b.pad)
	m.SetMat(MatMetal)
}

func stpCBlk(m *Mesh, b stpCBSty, x0, y0, x1, y1, z0, z1 float64) {
	h := z1 - z0
	in := math.Min(0.15, math.Min(x1-x0, y1-y0)*0.12)
	switch b.st {
	case stpFO:
		stpCBlkFO(m, b, x0, y0, x1, y1, z0, z1)
	case stpRes:
		m.Loft([]float64{x0, x1}, [][][2]float64{{{y0, z0}, {y1, z0}, {y1 - in*0.6, z1}, {y0 + in*0.6, z1}}, {{y0, z0}, {y1, z0}, {y1 - in*0.6, z1}, {y0 + in*0.6, z1}}}, b.wall, true)
		m.Box(x0-0.05, y0-0.05, z1, x1+0.05, y1+0.05, z1+0.03, b.roof, b.roof.Scale(1.1))
		m.SetMat(MatLeaf)
		m.Box(x0-0.02, y0-0.02, z1+0.03, x1-0.04, y1+0.02, z1+0.07, b.camo.Scale(0.85), b.camo.Scale(0.95))
		m.SetMat(MatMetal)
		m.Box(x1-0.02, y0+(y1-y0)*0.15, z0+h*0.35, x1+0.015, y0+(y1-y0)*0.42, z0+h*0.75, b.wall2, b.wall2)
		e := math.Min(0.45*h, 0.42)
		bh := h * 0.68
		if y1-y0 < 0.45 || x1-x0 < 0.45 {
			bh, e = h*0.4, math.Min(0.25*h, 0.2)
		}
		m.SetMat(MatLeaf)
		for _, d := range []float64{-1, 1} {
			yw := ternF(d > 0, y1, y0)
			tri := func(ith float64) [][2]float64 {
				return [][2]float64{{yw - d*0.01, z0}, {yw + d*e*ith, z0}, {yw - d*0.01, z0 + bh*ith}}
			}
			m.Loft([]float64{x0 - e, x0, x1 - e*0.3, x1 + e*0.5}, [][][2]float64{tri(0.15), tri(1), tri(1), tri(0.08)}, b.camo.Scale(0.95+0.08*d), true)
		}
		m.Face(b.camo.Scale(0.85), v3(x0-e, y0, z0), v3(x0-e, y1, z0), v3(x0-0.01, y1, z0+bh), v3(x0-0.01, y0, z0+bh))
		m.SetMat(MatGround)
		m.Face(hexc(0x6a5a3a), v3(x0-e*0.6, y1+e*0.3, z0+bh*0.35), v3(x0+(x1-x0)*0.4, y1+e*0.25, z0+bh*0.42), v3(x0+(x1-x0)*0.4, y1+e*0.12, z0+bh*0.7), v3(x0-e*0.2, y1+e*0.15, z0+bh*0.62))
		m.SetMat(MatMetal)
	case stpNR:
		ch := in * 1.2
		m.SetMat(MatCeramic)
		m.Loft([]float64{x0, x0 + ch, x1 - ch, x1}, [][][2]float64{secShift(secOct(y1-y0-2*ch, h-ch*0.5, z0, ch*0.4), (y0+y1)/2), secShift(secOct(y1-y0, h, z0, ch), (y0+y1)/2), secShift(secOct(y1-y0, h, z0, ch), (y0+y1)/2), secShift(secOct(y1-y0-2*ch, h-ch*0.5, z0, ch*0.4), (y0+y1)/2)}, b.wall, true)
		m.SetMat(MatMetal)
		m.Begin(m.cur.Layer)
		zb := z0 + h*0.62
		m.Face(b.trim, v3(x1+0.003, y0+ch, zb), v3(x1+0.003, y1-ch, zb), v3(x1+0.003, y1-ch, zb+0.07), v3(x1+0.003, y0+ch, zb+0.07))
		m.Face(b.trim, v3(x0+ch, y1+0.003, zb), v3(x1-ch, y1+0.003, zb), v3(x1-ch, y1+0.003, zb+0.07), v3(x0+ch, y1+0.003, zb+0.07))
		if h > 0.45 {
			zg := z0 + h*0.36
			m.SetMat(MatGlass)
			m.Face(b.camo, v3(x1+0.004, y0+ch*1.6, zg), v3(x1+0.004, y1-ch*1.6, zg), v3(x1+0.004, y1-ch*1.6, zg+h*0.16), v3(x1+0.004, y0+ch*1.6, zg+h*0.16))
			m.Face(b.camo, v3(x0+ch*1.6, y1+0.004, zg), v3(x1-ch*1.6, y1+0.004, zg), v3(x1-ch*1.6, y1+0.004, zg+h*0.16), v3(x0+ch*1.6, y1+0.004, zg+h*0.16))
			m.SetMat(MatMetal)
		}
	default:
		stpCBlkIR(m, b, x0, y0, x1, y1, z0, z1)
	}
	seed := int(x0*31+y0*17+z1*13) & 255
	prev := m.cur.Layer
	m.Begin(prev)
	switch b.st {
	case stpFO:
		fi := math.Min(0.24, math.Min(x1-x0, y1-y0)*0.14)
		stpCRoofKit(m, b, x0+fi+0.06, y0+fi+0.06, x1-fi-0.06, y1-fi-0.06, z1, seed)
	case stpRes:
		stpCRoofKit(m, b, x0, y0, x1, y1, z1+0.07, seed)
		m.SetMat(MatLeaf)
		for i := 0; i < 4; i++ {
			px := x0 - 0.06 + (x1-x0+0.12)*stpCH(seed+i*3)
			py := ternF(i%2 == 0, y0-0.07, y1+0.07)
			m.Cone(px, py, z0+h*0.2, 0.12, 0.06, 5, b.camo.Scale(1.1+0.1*float64(i%2)))
		}
		m.SetMat(MatMetal)
	case stpNR:
		ch := in * 1.2
		stpCRoofKit(m, b, x0+ch, y0+ch, x1-ch, y1-ch, z1, seed)
		if h > 0.45 {
			zg := z0 + h*0.36
			for i := 1; i < 6; i++ {
				f := float64(i) / 6
				yy := y0 + ch*1.6 + (y1-y0-ch*3.2)*f
				xx := x0 + ch*1.6 + (x1-x0-ch*3.2)*f
				m.Face(b.wall, v3(x1+0.006, yy-0.012, zg), v3(x1+0.006, yy+0.012, zg), v3(x1+0.006, yy+0.012, zg+h*0.16), v3(x1+0.006, yy-0.012, zg+h*0.16))
				m.Face(b.wall, v3(xx-0.012, y1+0.006, zg), v3(xx+0.012, y1+0.006, zg), v3(xx+0.012, y1+0.006, zg+h*0.16), v3(xx-0.012, y1+0.006, zg+h*0.16))
			}
		}
	default:
		ii := math.Min(0.22, math.Min(x1-x0, y1-y0)*0.16)
		stpCRoofKit(m, b, x0+ii, y0+ii, x1-ii, y1-ii, z1, seed)
		zt := z0 + h*0.68
		stpCGrime(m, 0, x1-ii+0.007, y0+ii+0.05, y1-ii-0.05, zt, z1, max(2, int((y1-y0)/0.5)), seed)
		stpCGrime(m, 1, y1-ii+0.007, x0+ii+0.05, x1-ii-0.05, zt, z1, max(2, int((x1-x0)/0.5)), seed+5)
	}
}

func stpCBlkFO(m *Mesh, b stpCBSty, x0, y0, x1, y1, z0, z1 float64) {
	h := z1 - z0
	dm := math.Min(x1-x0, y1-y0)
	m.SetMat(MatCeramic)
	sk := math.Min(0.08, dm*0.06)
	hs := math.Min(0.13, h*0.15)
	stpCBFrust(m, x0-sk, y0-sk, x1+sk, y1+sk, z0, hs, sk, b.trim.Scale(0.88), b.trim)
	in := math.Min(0.24, dm*0.14)
	hc := math.Min(0.15, h*0.13)
	zw := z0 + hs
	hw := z1 - hc - zw
	stpCBFrust(m, x0, y0, x1, y1, zw, hw, in, b.wall, b.roof)
	ci := math.Min(0.07, hc*0.55)
	cx0, cy0, cx1, cy1 := x0+in, y0+in, x1-in, y1-in
	stpCBFrust(m, cx0, cy0, cx1, cy1, z1-hc, hc, ci, b.trim, b.roof)
	m.SetMat(MatMetal)
	m.Begin(m.cur.Layer)
	if cx1-cx0 > 0.5 {
		yc := (cy0 + cy1) / 2
		zt := z1 + 0.004
		m.Face(b.trim.Scale(0.85), v3(cx0+ci+0.06, yc-0.035, zt), v3(cx1-ci-0.06, yc-0.035, zt), v3(cx1-ci-0.06, yc+0.035, zt), v3(cx0+ci+0.06, yc+0.035, zt))
	}
	for side := 0; side < 2; side++ {
		stpCBSlopeQuad(m, b.glow, true, side, x0, y0, x1, y1, zw, hw, in, 0.78, 0.82, 0.1, 0.9)
		if hw > 0.5 {
			stpCBSlopeQuad(m, b.wall2, false, side, x0, y0, x1, y1, zw, hw, in, 0.12, 0.45, 0.08, 0.3)
			stpCBSlopeQuad(m, b.wall2, false, side, x0, y0, x1, y1, zw, hw, in, 0.12, 0.45, 0.7, 0.92)
		}
		wl := ternF(side == 0, y1-y0, x1-x0)
		n := max(2, int(wl/0.32))
		for i := 1; i < n; i++ {
			sf := float64(i) / float64(n)
			if hw > 0.5 && (sf < 0.32 || sf > 0.68) {
				continue
			}
			stpCFORib(m, b, side, x0, y0, x1, y1, zw, hw, in, sf)
		}
		stpCBSlopeQuad(m, b.trim.Scale(0.9), true, side, x0, y0, x1, y1, zw, hw, in, 0.88, 0.91, 0.15, 0.85)
	}
}

func stpCFORib(m *Mesh, b stpCBSty, side int, x0, y0, x1, y1, z0, h, in, s float64) {
	p := func(f, ds, out float64) V3 {
		var q V3
		if side == 0 {
			q = v3(x1-in*f, y0+in*f+(y1-y0-2*in*f)*s+ds, z0+h*f)
			nv := v3(h, 0, in).Norm()
			return q.Add(nv.Mul(out))
		}
		q = v3(x0+in*f+(x1-x0-2*in*f)*s+ds, y1-in*f, z0+h*f)
		nv := v3(0, h, in).Norm()
		return q.Add(nv.Mul(out))
	}
	w, o := 0.018, 0.035
	m.Face(b.wall2.Scale(1.15), p(0.04, -w, o), p(0.04, w, o), p(0.86, w, o*0.6), p(0.86, -w, o*0.6))
	m.Face(b.wall2.Scale(0.85), p(0.04, -w, 0.004), p(0.04, -w, o), p(0.86, -w, o*0.6), p(0.86, -w, 0.004))
	m.Face(b.wall2.Scale(0.95), p(0.04, w, 0.004), p(0.04, w, o), p(0.86, w, o*0.6), p(0.86, w, 0.004))
}

func stpCBlkIR(m *Mesh, b stpCBSty, x0, y0, x1, y1, z0, z1 float64) {
	h := z1 - z0
	dm := math.Min(x1-x0, y1-y0)
	zt := z0 + h*0.68
	ib := math.Min(0.05, dm*0.04)
	m.SetMat(MatFerro)
	stpCBFrust(m, x0, y0, x1, y1, z0, zt-z0, ib, b.wall, b.roof)
	in := math.Min(0.22, dm*0.16)
	m.SetMat(MatPanel)
	m.Box(x0+in, y0+in, zt, x1-in, y1-in, z1, b.wall.Scale(1.07), b.roof.Scale(1.08))
	m.SetMat(MatMetal)
	m.Begin(m.cur.Layer)
	zs := zt + (z1-zt)*0.4
	hz := math.Min(0.06, (z1-zt)*0.3)
	fx, fy := x1-in+0.005, y1-in+0.005
	m.Face(b.dark, v3(fx, y0+in+0.05, zs), v3(fx, y1-in-0.05, zs), v3(fx, y1-in-0.05, zs+hz), v3(fx, y0+in+0.05, zs+hz))
	m.Face(b.dark, v3(x0+in+0.05, fy, zs), v3(x1-in-0.05, fy, zs), v3(x1-in-0.05, fy, zs+hz), v3(x0+in+0.05, fy, zs+hz))
	m.Glow(b.glow.Scale(0.75), v3(fx+0.002, y0+in+0.08, zs+hz*0.3), v3(fx+0.002, y0+in+0.2, zs+hz*0.3), v3(fx+0.002, y0+in+0.2, zs+hz*0.7), v3(fx+0.002, y0+in+0.08, zs+hz*0.7))
	zb := zt - math.Min(0.1, h*0.12)
	e := ib * 0.85
	m.Face(b.acc, v3(x1-e+0.006, y0+e, zb), v3(x1-e+0.006, y1-e, zb), v3(x1-e+0.006, y1-e, zb+0.06), v3(x1-e+0.006, y0+e, zb+0.06))
	m.Face(b.acc, v3(x0+e, y1-e+0.006, zb), v3(x1-e, y1-e+0.006, zb), v3(x1-e, y1-e+0.006, zb+0.06), v3(x0+e, y1-e+0.006, zb+0.06))
	stpCBCamo(m, b, x0, y0, x1, y1, z0+0.02, zb-0.03, false)
	if x1-x0 > 0.8 && y1-y0 > 0.8 {
		stpCBCamo(m, b, x0+in, y0+in, x1-in, y1-in, zt, z1, true)
	}
}

func stpCBDoor(m *Mesh, b stpCBSty, x, y0, y1, z0, h float64) {
	f := x + 0.006
	switch b.st {
	case stpFO:
		m.SetMat(MatCeramic)
		m.Box(x-0.3, y0-0.06, z0, x+0.05, y1+0.06, z0+h+0.07, b.wall2, b.trim.Scale(0.9))
		m.SetMat(MatMetal)
		f = x + 0.056
		m.Face(b.dark, v3(f, y0, z0), v3(f, y1, z0), v3(f, y1-0.04, z0+h), v3(f, y0+0.04, z0+h))
		m.Face(b.trim, v3(f, y0-0.05, z0+h+0.015), v3(f, y1+0.05, z0+h+0.015), v3(f, y1+0.05, z0+h+0.06), v3(f, y0-0.05, z0+h+0.06))
		m.Glow(b.glow, v3(f+0.003, y0+0.04, z0+h*0.92), v3(f+0.003, y1-0.04, z0+h*0.92), v3(f+0.003, y1-0.04, z0+h*0.97), v3(f+0.003, y0+0.04, z0+h*0.97))
	case stpRes:
		m.Face(b.dark, v3(f, y0, z0), v3(f, y1, z0), v3(f, y1, z0+h), v3(f, y0, z0+h))
		m.Box(x, y0-0.05, z0, x+0.06, y0, z0+h+0.04, b.trim, b.trim)
		m.Box(x, y1, z0, x+0.06, y1+0.05, z0+h+0.04, b.trim, b.trim)
	case stpNR:
		m.Face(b.dark, v3(f, y0, z0), v3(f, y1, z0), v3(f, y1, z0+h*0.8), v3(f, (y0+y1)/2, z0+h), v3(f, y0, z0+h*0.8))
		m.Glow(b.glow.Scale(0.8), v3(f+0.002, y0+0.04, z0+h*0.3), v3(f+0.002, y1-0.04, z0+h*0.3), v3(f+0.002, y1-0.04, z0+h*0.36), v3(f+0.002, y0+0.04, z0+h*0.36))
	default:
		m.SetMat(MatGrate)
		m.Face(b.dark.Scale(1.6), v3(f, y0, z0), v3(f, y1, z0), v3(f, y1, z0+h), v3(f, y0, z0+h))
		m.SetMat(MatMetal)
		m.Face(b.acc, v3(f+0.001, y0-0.04, z0+h), v3(f+0.001, y1+0.04, z0+h), v3(f+0.001, y1+0.04, z0+h+0.06), v3(f+0.001, y0-0.04, z0+h+0.06))
		m.Face(b.acc, v3(f+0.001, y0-0.04, z0), v3(f+0.001, y0, z0), v3(f+0.001, y0, z0+h), v3(f+0.001, y0-0.04, z0+h))
		m.Face(b.acc, v3(f+0.001, y1, z0), v3(f+0.001, y1+0.04, z0), v3(f+0.001, y1+0.04, z0+h), v3(f+0.001, y1, z0+h))
	}
}

func stpCBDome(m *Mesh, b stpCBSty, cx, cy, z, r float64) {
	switch b.st {
	case stpFO:
		m.Prism(cx, cy, z, r*0.3, r, 6, b.wall2)
		m.Prism(cx, cy, z+r*0.24, r*0.07, r*1.01, 6, b.trim)
		m.Cone(cx, cy, z+r*0.3, r*0.6, r, 6, b.wall)
		m.GlowDot(b.glow, v3(cx, cy, z+r*0.92), r*0.08)
	case stpRes:
		m.Dome(cx, cy, z, r, r*0.6, 10, b.roof)
		m.Box(cx+r*0.6, cy-r*0.3, z, cx+r*0.95, cy+r*0.3, z+r*0.15, b.dark, b.dark)
	case stpNR:
		m.Dome(cx, cy, z, r, r*0.75, 12, b.wall)
		m.Lathe(cx, cy, z, r*0.12, [][2]float64{{0, r * 1.02}, {1, r * 1.0}}, 12, b.trim, false)
	default:
		m.Cylinder(cx, cy, z, r*0.18, r*1.02, 10, b.wall)
		m.Dome(cx, cy, z+r*0.18, r, r*0.62, 10, b.roof.Scale(1.2))
		m.Lathe(cx, cy, z+r*0.12, r*0.08, [][2]float64{{0, r * 1.04}, {1, r * 1.03}}, 10, b.acc, false)
	}
}

func stpCBTower(m *Mesh, b stpCBSty, cx, cy, z0, h, r float64) {
	switch b.st {
	case stpFO:
		m.Loft([]float64{cx - r, cx + r}, [][][2]float64{{{cy - r*0.4, z0}, {cy + r*0.4, z0}, {cy, z0 + h}}, {{cy - r*0.4, z0}, {cy + r*0.4, z0}, {cy, z0 + h*0.75}}}, b.wall2, true)
		m.Glow(b.glow, v3(cx+r+0.004, cy-0.03, z0+h*0.2), v3(cx+r+0.004, cy+0.03, z0+h*0.2), v3(cx+r+0.004, cy+0.03, z0+h*0.6), v3(cx+r+0.004, cy-0.03, z0+h*0.6))
	case stpRes:
		for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Rod(v3(cx+q[0]*r, cy+q[1]*r, z0), v3(cx+q[0]*r*0.25, cy+q[1]*r*0.25, z0+h), 0.02, 0.015, 4, b.dark)
		}
		for i := 1; i < 4; i++ {
			z := z0 + h*float64(i)/4
			k := r * (1 - 0.75*float64(i)/4)
			m.Box(cx-k, cy-k, z-0.01, cx+k, cy+k, z+0.01, b.dark, b.dark)
		}
		m.GlowDot(hexc(0xff3020), v3(cx, cy, z0+h+0.03), 0.04)
	case stpNR:
		m.Cylinder(cx, cy, z0, h, r, 10, b.wall)
		m.Lathe(cx, cy, z0+h*0.7, h*0.08, [][2]float64{{0, r * 1.02}, {1, r * 1.02}}, 10, b.trim, false)
		m.Dome(cx, cy, z0+h, r*1.1, r*0.6, 10, b.wall2)
	default:
		m.Frustum(cx, cy, z0, h, r*1.2, r*0.8, 4, b.wall)
		m.Box(cx-r*1.3, cy-r*1.3, z0+h, cx+r*1.3, cy+r*1.3, z0+h+r*0.6, b.roof, b.roof.Scale(1.1))
		m.Glow(b.glow.Scale(0.7), v3(cx+r*1.3+0.004, cy-r, z0+h+r*0.2), v3(cx+r*1.3+0.004, cy+r, z0+h+r*0.2), v3(cx+r*1.3+0.004, cy+r, z0+h+r*0.4), v3(cx+r*1.3+0.004, cy-r, z0+h+r*0.4))
	}
}

func stpCBDish(m *Mesh, b stpCBSty, x, y, z, r float64) {
	m.Rod(v3(x, y, z), v3(x, y, z+r*0.8), 0.02, 0.02, 4, b.dark)
	m.LatheAxis(v3(x, y, z+r*0.8), v3(0.5, 0.3, 0.8).Norm(), r*0.4, [][2]float64{{0, r * 0.1}, {1, r}}, 10, ternRGB(b.st == stpFO, b.wall2, b.wall2.Mix(b.wall, 0.5)), false)
}

func stpCBFlag(m *Mesh, b stpCBSty, x, y, z, h float64, pc RGB) {
	m.Rod(v3(x, y, z), v3(x, y, z+h), 0.015, 0.01, 4, b.dark)
	sfFlag(m, x, y, z+h, pc)
}

func stpCBSign(m *Mesh, b stpCBSty, x, y0, y1, z0, z1 float64, pc RGB) {
	switch b.st {
	case stpFO:
		m.SetMat(MatCeramic)
		m.Box(x-0.14, y0, z0, x+0.025, y1, z1, pc.Scale(0.8), pc)
		m.SetMat(MatMetal)
		m.Face(b.trim, v3(x+0.03, y0, z1-0.025), v3(x+0.03, y1, z1-0.025), v3(x+0.03, y1, z1), v3(x+0.03, y0, z1))
	case stpIR:
		m.Face(b.acc, v3(x+0.006, y0-0.03, z0-0.03), v3(x+0.006, y1+0.03, z0-0.03), v3(x+0.006, y1+0.03, z1+0.03), v3(x+0.006, y0-0.03, z1+0.03))
		m.Face(pc, v3(x+0.009, y0, z0), v3(x+0.009, y1, z0), v3(x+0.009, y1, z1), v3(x+0.009, y0, z1))
	default:
		m.Face(pc, v3(x+0.007, y0, z0), v3(x+0.007, y1, z0), v3(x+0.007, y1, z1), v3(x+0.007, y0, z1))
	}
}

func stpCBEmblem(m *Mesh, b stpCBSty, x, cy, cz, r float64) {
	f := x + 0.008
	switch b.st {
	case stpRes:
		m.Face(b.acc, v3(f, cy, cz+r), v3(f, cy-r*0.55, cz-r*0.2), v3(f, cy, cz-r*0.8), v3(f, cy+r*0.55, cz-r*0.2))
		m.Face(hexc(0xf0e8d0), v3(f+0.001, cy, cz+r*0.4), v3(f+0.001, cy-r*0.25, cz-r*0.2), v3(f+0.001, cy, cz-r*0.5), v3(f+0.001, cy+r*0.25, cz-r*0.2))
	case stpNR:
		var pts []V3
		for i := 0; i < 10; i++ {
			a := float64(i) * math.Pi / 5
			pts = append(pts, v3(f, cy+math.Cos(a)*r, cz+math.Sin(a)*r))
		}
		m.Face(b.trim, pts...)
		m.Face(hexc(0xf0f0f0), v3(f+0.001, cy-r*0.15, cz-r*0.6), v3(f+0.001, cy+r*0.15, cz-r*0.6), v3(f+0.001, cy+r*0.15, cz+r*0.6), v3(f+0.001, cy-r*0.15, cz+r*0.6))
	case stpFO:
		m.LatheAxis(v3(x-0.16, cy, cz), v3(1, 0, 0), 0.18, [][2]float64{{0, r * 1.12}, {1, r * 1.12}}, 6, b.trim, true)
		f = x + 0.025
		var pts []V3
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			pts = append(pts, v3(f, cy+math.Cos(a)*r*0.92, cz+math.Sin(a)*r*0.92))
		}
		m.Face(b.acc, pts...)
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 + math.Pi/6
			m.Face(b.trim, v3(f+0.002, cy+math.Cos(a-0.12)*r*0.35, cz+math.Sin(a-0.12)*r*0.35), v3(f+0.002, cy+math.Cos(a)*r*0.85, cz+math.Sin(a)*r*0.85), v3(f+0.002, cy+math.Cos(a+0.12)*r*0.35, cz+math.Sin(a+0.12)*r*0.35))
		}
		m.LatheAxis(v3(f, cy, cz), v3(1, 0, 0), 0.004, [][2]float64{{0, r * 0.3}, {1, r * 0.3}}, 6, b.dark, true)
	default:
		var pts []V3
		for i := 0; i < 12; i++ {
			a := float64(i) * math.Pi / 6
			pts = append(pts, v3(f, cy+math.Cos(a)*r*1.12, cz+math.Sin(a)*r*1.12))
		}
		m.Face(b.acc, pts...)
		pts = pts[:0]
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 + math.Pi/6
			pts = append(pts, v3(f+0.001, cy+math.Cos(a)*r, cz+math.Sin(a)*r))
		}
		m.Face(b.trim, pts...)
		m.Face(b.dark, v3(f+0.002, cy-r*0.45, cz-r*0.45), v3(f+0.002, cy+r*0.45, cz-r*0.45), v3(f+0.002, cy+r*0.45, cz+r*0.45), v3(f+0.002, cy-r*0.45, cz+r*0.45))
		for i := 0; i < 3; i++ {
			a := float64(i) * math.Pi / 3
			dy, dz := math.Cos(a)*r*0.75, math.Sin(a)*r*0.75
			ny, nz := -math.Sin(a)*r*0.07, math.Cos(a)*r*0.07
			m.Face(b.trim, v3(f+0.003, cy-dy-ny, cz-dz-nz), v3(f+0.003, cy+dy-ny, cz+dz-nz), v3(f+0.003, cy+dy+ny, cz+dz+nz), v3(f+0.003, cy-dy+ny, cz-dz+nz))
		}
		m.Face(b.trim, v3(f+0.004, cy-r*0.18, cz-r*0.18), v3(f+0.004, cy+r*0.18, cz-r*0.18), v3(f+0.004, cy+r*0.18, cz+r*0.18), v3(f+0.004, cy-r*0.18, cz+r*0.18))
	}
}

func stpCBld(m *Mesh, k BKind, c *SFBCtx, st int) bool {
	b := stpCBStys[st]
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.08*a
	pc := c.PC
	m.SetMat(MatMetal)
	switch k {
	case BTownCenter:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		switch st {
		case stpFO:
			m.SetMat(MatCeramic)
			stpCBOct(m, 0.55, 0.55, 3.45, 3.45, 0.06, 0.2, 0.55, b.wall2, b.wall2.Scale(1.15))
			stpCBOct(m, 0.62, 0.62, 3.38, 3.38, 0.26, 0.03, 0.5, b.trim, b.trim)
			m.Begin(2)
			m.SetMat(MatCeramic)
			ht := 2.5 * g
			m.Loft([]float64{0.95, 2.35, 3.3}, [][][2]float64{{{1.0, 0.29}, {3.0, 0.29}, {2.5, ht}, {1.5, ht}}, {{1.0, 0.29}, {3.0, 0.29}, {2.5, ht}, {1.5, ht}}, {{1.0, 0.29}, {3.0, 0.29}, {2.4, 0.62}, {1.6, 0.62}}}, b.wall, true)
			m.SetMat(MatMetal)
			fp := func(t, s float64) V3 {
				z := ht + (0.62-ht)*t
				y0, y1 := 1.5+0.1*t, 2.5-0.1*t
				return v3(2.35+0.95*t+0.012, y0+(y1-y0)*s, z+0.012)
			}
			m.Face(b.trim, fp(0, 0), fp(0, 0.05), fp(1, 0.05), fp(1, 0))
			m.Face(b.trim, fp(0, 0.95), fp(0, 1), fp(1, 1), fp(1, 0.95))
			m.Face(b.dark, fp(0.08, 0.42), fp(0.08, 0.58), fp(0.55, 0.58), fp(0.55, 0.42))
			for _, t := range []float64{0.2, 0.45, 0.7} {
				m.Glow(b.glow, fp(t, 0.05), fp(t, 0.3), fp(t+0.03, 0.3), fp(t+0.03, 0.05))
				m.Glow(b.glow, fp(t, 0.7), fp(t, 0.95), fp(t+0.03, 0.95), fp(t+0.03, 0.7))
			}
			for _, x := range []float64{1.3, 1.8} {
				m.Glow(b.glow.Scale(0.85), v3(x, 2.995-0.0, 0.5), v3(x+0.05, 2.995, 0.5), v3(x+0.05, 2.53, ht-0.15), v3(x, 2.53, ht-0.15))
			}
			stpCBDoor(m, b, 3.3, 1.78, 2.22, 0.29, 0.36)
			for _, d := range []float64{-1, 1} {
				y := 2 + d*1.25
				stpCBlk(m, b, 0.75, y-0.33, 2.55, y+0.33, 0.26, 1.0*g)
			}
			m.Begin(3)
			for i, y := range []float64{1.7, 2, 2.3} {
				stpCBTower(m, b, 1.25, y, ht, 0.55+0.3*float64(i%2)+0.15*a, 0.12)
			}
			for _, d := range []float64{-0.07, 0.07} {
				m.Box(0.72, 2+d-0.025, 1.0*g, 0.82, 2+d+0.025, 1.0*g+1.9+0.2*a, b.wall2, b.trim)
			}
			m.GlowDot(b.glow, v3(0.77, 2, 1.0*g+1.95+0.2*a), 0.05)
			stpCBEmblem(m, b, 2.92, 2, 1.38*g, 0.17)
			stpCBSign(m, b, 2.55, 3.05, 3.4, 0.4, 0.75, pc)
			stpCBFlag(m, b, 0.75, 0.75, 1.0*g, 0.55, pc)
		case stpRes:
			stpCBlk(m, b, 0.5, 0.6, 3.1, 3.4, 0.06, 1.1*g)
			m.Begin(2)
			stpCBDome(m, b, 1.6, 2.0, 1.17*g, 0.9)
			stpCBDoor(m, b, 3.1, 1.6, 2.4, 0.06, 0.6)
			m.Box(3.1, 1.3, 0.66, 3.6, 2.7, 0.72, b.roof, b.roof.Scale(1.1))
			m.Glow(b.glow, v3(3.105, 0.8, 0.85*g), v3(3.105, 1.4, 0.85*g), v3(3.105, 1.4, 0.92*g), v3(3.105, 0.8, 0.92*g))
			m.Begin(3)
			stpCBDish(m, b, 1.0, 3.0, 1.17*g, 0.55)
			stpCBTower(m, b, 0.9, 1.0, 1.17*g, 1.2+0.3*a, 0.14)
			stpCBEmblem(m, b, 3.1, 2.9, 0.75*g, 0.17)
			stpCBSign(m, b, 3.1, 0.7, 1.3, 0.3, 0.55, pc)
			stpCBFlag(m, b, 2.6, 0.9, 1.17*g, 0.5, pc)
		case stpNR:
			m.Begin(1)
			stpCBlk(m, b, 0.4, 0.4, 3.6, 1.4, 0.06, 0.8*g)
			stpCBlk(m, b, 0.4, 2.6, 3.6, 3.6, 0.06, 0.8*g)
			m.Begin(2)
			m.Cylinder(2, 2, 0.06, 1.2*g, 1.15, 14, b.wall)
			m.Lathe(2, 2, 0.8*g, 0.12, [][2]float64{{0, 1.17}, {1, 1.17}}, 14, b.trim, false)
			stpCBDome(m, b, 2, 2, 1.26*g, 1.1)
			stpCBDoor(m, b, 3.1, 1.75, 2.25, 0.06, 0.6)
			m.Begin(3)
			stpCBTower(m, b, 2, 2, 1.26*g+0.75, 0.4+0.2*a, 0.12)
			stpCBEmblem(m, b, 3.12, 2.0, 0.95*g, 0.15)
			stpCBSign(m, b, 3.6, 0.6, 1.2, 0.3, 0.5, pc)
			stpCBFlag(m, b, 0.7, 0.7, 0.8*g, 0.6, pc)
		default:
			stpCBlk(m, b, 0.3, 0.3, 3.7, 3.7, 0.06, 0.62*g)
			m.Begin(2)
			stpCBlk(m, b, 0.85, 0.85, 3.15, 3.15, 0.62*g, 1.12*g)
			m.SetMat(MatPanel)
			m.Box(1.6, 1.7, 1.12*g, 2.15, 2.3, 1.62*g, b.wall, b.roof)
			m.Box(1.4, 1.0, 1.62*g, 2.35, 3.0, 1.9*g, b.wall.Scale(1.05), b.roof.Scale(1.1))
			m.SetMat(MatMetal)
			m.Begin(3)
			m.Face(b.dark, v3(2.355, 1.08, 1.7*g), v3(2.355, 2.92, 1.7*g), v3(2.355, 2.92, 1.8*g), v3(2.355, 1.08, 1.8*g))
			m.Glow(b.glow.Scale(0.8), v3(2.358, 1.3, 1.73*g), v3(2.358, 2.7, 1.73*g), v3(2.358, 2.7, 1.77*g), v3(2.358, 1.3, 1.77*g))
			m.Face(b.acc, v3(2.356, 1.0, 1.62*g), v3(2.356, 3.0, 1.62*g), v3(2.356, 3.0, 1.66*g), v3(2.356, 1.0, 1.66*g))
			for _, y := range []float64{1.35, 2.65} {
				m.Rod(v3(1.75, y, 1.9*g), v3(1.75, y, 2.0*g), 0.03, 0.03, 4, b.dark)
				m.Sphere(1.75, y, 2.0*g+0.13, 0.14, 8, b.wall.Scale(1.25))
			}
			stpCBDome(m, b, 0.75, 3.2, 0.62*g, 0.32)
			stpCBDish(m, b, 3.25, 0.75, 0.62*g, 0.4)
			m.Rod(v3(1.55, 2.85, 1.9*g), v3(1.55, 2.85, 1.9*g+0.8), 0.015, 0.01, 4, b.dark)
			stpCBNet(m, b, 0.4, 0.45, 1.3, 1.4, 0.62*g+0.55)
			stpCBBags(m, v3(3.85, 0.5, 0.06), v3(3.85, 1.45, 0.06), b.camo)
			stpCBBags(m, v3(3.85, 2.55, 0.06), v3(3.85, 3.5, 0.06), b.camo)
			stpCBDoor(m, b, 3.7, 1.6, 2.4, 0.06, 0.46)
			stpCBEmblem(m, b, 3.15, 2.0, 0.88*g, 0.19)
			stpCBSign(m, b, 3.7, 0.7, 1.3, 0.2, 0.42, pc)
			stpCBFlag(m, b, 0.55, 2.6, 0.62*g, 0.6, pc)
		}
	case BHouse:
		stpCBPad(m, b, s, 0.1)
		m.Begin(1)
		switch st {
		case stpNR:
			sfPod(m, 1.0, 1.0, 0.06, 0.65, 0.9*g, b.wall, b.wall2, c)
			m.Lathe(1, 1, 0.4, 0.06, [][2]float64{{0, 0.66}, {1, 0.66}}, 12, b.trim, false)
		case stpRes:
			stpCBlk(m, b, 0.3, 0.35, 1.7, 1.65, 0.06, 0.5*g)
			stpCBDome(m, b, 1.0, 1.0, 0.57*g, 0.55)
			stpCBDoor(m, b, 1.7, 0.8, 1.2, 0.06, 0.32)
		default:
			stpCBlk(m, b, 0.25, 0.3, 1.75, 1.7, 0.06, 0.7*g)
			stpCBDoor(m, b, 1.75, 0.8, 1.2, 0.06, 0.35)
			if st == stpIR {
				m.Rod(v3(0.5, 0.5, 0.7*g), v3(0.5, 0.5, 1.2*g), 0.015, 0.01, 4, b.dark)
			} else {
				stpCBTower(m, b, 0.6, 1.0, 0.7*g, 0.35, 0.1)
			}
		}
		stpCBSign(m, b, ternF(st == stpNR, 1.62, 1.7), 0.35, 0.65, 0.2, 0.35, pc)
	case BMill:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		stpCBlk(m, b, 0.2, 0.2, 1.3, 1.8, 0.06, 0.6*g)
		stpCBDoor(m, b, 1.3, 0.7, 1.3, 0.06, 0.4)
		m.Begin(2)
		for _, y := range []float64{0.55, 1.4} {
			m.Cylinder(1.6, y, 0.06, 0.8*g, 0.26, 10, b.wall2)
			stpCBDome(m, b, 1.6, y, 0.86*g, 0.26)
			m.Lathe(1.6, y, 0.5, 0.06, [][2]float64{{0, 0.27}, {1, 0.27}}, 10, ternRGB(st == stpFO, b.glow, b.trim), false)
		}
		stpCBSign(m, b, 1.3, 0.3, 0.6, 0.35, 0.5, pc)
	case BLumber:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		for _, q := range [][2]float64{{0.3, 0.3}, {1.3, 0.3}, {0.3, 1.2}, {1.3, 1.2}} {
			m.Box(q[0], q[1], 0.06, q[0]+0.08, q[1]+0.08, 0.7*g, b.wall2, b.wall2)
		}
		m.Begin(2)
		stpCBlk(m, b, 0.2, 0.2, 1.5, 1.4, 0.7*g, 0.85*g)
		m.Begin(3)
		m.Rod(v3(1.65, 1.0, 0.25), v3(1.65, 1.7, 0.25), 0.22, 0.22, 10, b.wall)
		m.Glow(b.glow, v3(1.88, 1.1, 0.15), v3(1.88, 1.6, 0.15), v3(1.88, 1.6, 0.3), v3(1.88, 1.1, 0.3))
		m.Cylinder(0.5, 1.6, 0.06, 1.0*g, 0.1, 8, b.dark)
		for i := 0; i < 3; i++ {
			m.Box(0.4+0.25*float64(i), 0.45, 0.06, 0.6+0.25*float64(i), 1.1, 0.2+0.04*float64(i%2), hexc(0x5a4a30), hexc(0x6a5a38))
		}
		stpCBSign(m, b, 1.5, 0.3, 0.6, 0.72*g, 0.8*g, pc)
	case BMining:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		stpCBlk(m, b, 0.2, 0.2, 1.2, 1.8, 0.06, 0.65*g)
		stpCBDoor(m, b, 1.2, 0.6, 1.2, 0.06, 0.4)
		m.Begin(2)
		m.Frustum(1.55, 0.6, 0.45, 0.35, 0.12, 0.32, 8, b.wall2)
		m.Rod(v3(1.55, 0.6, 0.06), v3(1.55, 0.6, 0.45), 0.05, 0.05, 6, b.dark)
		m.Rod(v3(1.55, 0.6, 0.75), v3(1.0, 0.6, 0.9*g), 0.04, 0.04, 6, b.dark)
		m.SetMat(MatCut)
		m.Cone(1.5, 1.4, 0.06, 0.35, 0.35, 8, hexc(0x8a8680))
		m.SetMat(MatMetal)
		m.Begin(3)
		m.Cylinder(0.7, 1.0, 0.65*g, 0.08, 0.2, 8, b.dark)
		m.Sphere(0.7, 1.0, 0.65*g+0.28, 0.2, 8, hexc(0x60e0ff))
		m.cur.F[len(m.cur.F)-1].Glow = true
		stpCBSign(m, b, 1.2, 0.3, 0.55, 0.45, 0.6, pc)
	case BFarm:
		m.Begin(0)
		m.SetMat(MatGround)
		m.Box(0.05, 0.05, 0, s-0.05, s-0.05, 0.03, hexc(0x6a5a3a), hexc(0x7a6a42))
		m.SetMat(MatFlat)
		crop := ternRGB(st == stpRes || st == stpIR, hexc(0x8aa040), hexc(0x6aa848))
		for i := 0; i < 5; i++ {
			y := 0.3 + float64(i)*0.55
			m.Box(0.25, y, 0.03, s-0.6, y+0.22, 0.12, crop.Scale(0.85), crop)
		}
		m.SetMat(MatMetal)
		m.Begin(2)
		m.Cylinder(s-0.35, s-0.35, 0.03, 0.9, 0.08, 8, b.wall2)
		m.Cylinder(s-0.35, s-0.35, 0.6, 0.12, 0.14, 8, b.wall)
		m.Rod(v3(s-0.35, s-0.35, 0.93), v3(s-0.35, s-0.35, 1.1), 0.015, 0.01, 4, b.dark)
		m.Box(s-0.5, 0.2, 0.03, s-0.2, 0.5, 0.25, b.wall, b.wall)
		stpCBSign(m, b, s-0.2, 0.25, 0.45, 0.1, 0.2, pc)
	case BNursery:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		for i := 0; i <= 6; i++ {
			t := 0.15 + float64(i)/6*(s-0.3)
			for _, p := range [][2]float64{{t, 0.15}, {t, s - 0.15}, {0.15, t}, {s - 0.15, t}} {
				m.Rod(v3(p[0], p[1], 0.06), v3(p[0], p[1], 0.4), 0.02, 0.02, 4, b.wall2)
			}
		}
		m.Box(0.15, 0.13, 0.32, s-0.15, 0.17, 0.36, b.trim, b.trim)
		m.Box(0.13, 0.15, 0.32, 0.17, s-0.15, 0.36, b.trim, b.trim)
		m.Begin(2)
		stpCBlk(m, b, 0.3, 1.8, 1.5, 2.7, 0.06, 0.65*g)
		stpCBDoor(m, b, 1.5, 2.0, 2.5, 0.06, 0.4)
		m.SetMat(MatGround)
		m.Box(1.6, 0.4, 0.06, 2.6, 1.4, 0.09, hexc(0x8a7a48), hexc(0x9a8a58))
		m.SetMat(MatMetal)
		stpCBSign(m, b, 1.5, 1.85, 2.0, 0.3, 0.5, pc)
	case BBarracks:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		stpCBlk(m, b, 0.3, 0.3, 2.6, 2.7, 0.06, 1.0*g)
		stpCBDoor(m, b, 2.6, 1.1, 1.9, 0.06, 0.6)
		m.Begin(2)
		if st == stpNR || st == stpRes {
			stpCBDome(m, b, 1.2, 1.5, 1.0*g+0.07, 0.6)
		} else {
			stpCBlk(m, b, 0.6, 0.7, 1.7, 2.3, 1.0*g, 1.35*g)
		}
		stpCBTower(m, b, 0.6, 2.4, 1.0*g, 0.5+0.2*a, 0.1)
		stpCBEmblem(m, b, 2.6, 2.3, 0.75*g, 0.15)
		stpCBSign(m, b, 2.6, 0.5, 0.9, 0.3, 0.55, pc)
		stpCBFlag(m, b, 0.5, 0.5, 1.0*g, 0.5, pc)
	case BStable:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		stpCBlk(m, b, 0.2, 0.3, 2.7, 2.7, 0.06, 1.25*g)
		stpCBDoor(m, b, 2.7, 0.7, 2.3, 0.06, 0.95)
		m.Begin(3)
		m.Box(0.4, 2.75, 0.06, 0.5, 2.85, 1.6*g, b.dark, b.dark)
		m.Box(0.4, 0.4, 1.55*g, 2.9, 0.5, 1.62*g, b.dark, b.dark)
		m.Box(2.8, 0.4, 0.06, 2.9, 0.5, 1.6*g, b.dark, b.dark)
		m.Rod(v3(2.3, 0.45, 1.55*g), v3(2.3, 0.45, 1.2), 0.01, 0.01, 3, b.dark)
		stpCBEmblem(m, b, 2.7, 2.5, 1.1*g, 0.12)
		stpCBSign(m, b, 2.7, 0.35, 0.6, 0.3, 0.7, pc)
	case BSiege:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		stpCBlk(m, b, 0.3, 0.3, 3.6, 3.0, 0.06, 1.35*g)
		stpCBDoor(m, b, 3.6, 0.8, 2.4, 0.06, 1.0)
		m.Begin(2)
		stpCBlk(m, b, 0.5, 2.9, 2.2, 3.7, 0.06, 0.9*g)
		for i, x := range []float64{0.8, 1.6} {
			m.Cylinder(x, 1.0, 1.35*g, 0.6+0.2*float64(i)+0.15*a, 0.17, 8, b.wall2)
			m.Glow(ternRGB(st == stpFO, b.glow, hexc(0xff8030)).Scale(0.6), v3(x-0.12, 0.88, 1.35*g+0.65+0.2*float64(i)+0.15*a), v3(x+0.12, 0.88, 1.35*g+0.65+0.2*float64(i)+0.15*a), v3(x+0.12, 1.12, 1.35*g+0.65+0.2*float64(i)+0.15*a), v3(x-0.12, 1.12, 1.35*g+0.65+0.2*float64(i)+0.15*a))
		}
		stpCBEmblem(m, b, 3.6, 2.6, 1.15*g, 0.15)
		stpCBSign(m, b, 3.6, 0.4, 0.7, 0.3, 0.7, pc)
		stpCBFlag(m, b, 3.3, 0.5, 1.35*g, 0.5, pc)
	case BAirbase:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		if st == stpFO {
			m.Prism(2.5, 1.5, 0.06, 0.06, 1.2, 6, b.wall2)
			m.Prism(2.5, 1.5, 0.12, 0.012, 1.05, 6, b.trim)
			m.Prism(2.5, 1.5, 0.132, 0.01, 0.95, 6, b.pad)
		} else {
			m.Cylinder(2.5, 1.5, 0.06, 0.06, 1.15, 12, b.pad.Scale(1.1))
		}
		m.SetMat(MatFlat)
		zm := ternF(st == stpFO, 0.146, 0.125)
		m.Face(b.trim, v3(2.0, 1.45, zm), v3(3.0, 1.45, zm), v3(3.0, 1.55, zm), v3(2.0, 1.55, zm))
		m.Face(b.trim, v3(2.45, 1.0, zm), v3(2.55, 1.0, zm), v3(2.55, 2.0, zm), v3(2.45, 2.0, zm))
		for i := 0; i < 8; i++ {
			an := float64(i) * math.Pi / 4
			m.GlowDot(b.glow, v3(2.5+math.Cos(an)*1.05, 1.5+math.Sin(an)*1.05, zm+0.005), 0.04)
		}
		m.SetMat(MatMetal)
		m.Begin(2)
		if st == stpRes {
			y0, y1 := 2.4, 3.85
			yc, hr, hh := (y0+y1)/2, (y1-y0)/2, 1.05*g
			arc := func(ith float64) [][2]float64 {
				var o [][2]float64
				for i := 0; i <= 8; i++ {
					an := math.Pi * float64(i) / 8
					o = append(o, [2]float64{yc - math.Cos(an)*hr*ith, 0.06 + math.Sin(an)*hh*ith})
				}
				return o
			}
			m.SetMat(MatLeaf)
			m.Loft([]float64{0.2, 3.35}, [][][2]float64{arc(1.1), arc(1.1)}, b.camo, true)
			m.SetMat(MatFerro)
			m.Loft([]float64{3.3, 3.6}, [][][2]float64{arc(1.0), arc(1.0)}, b.wall, true)
			m.SetMat(MatMetal)
			var op, tr []V3
			for i := 0; i <= 8; i++ {
				an := math.Pi * float64(i) / 8
				op = append(op, v3(3.606, yc-math.Cos(an)*hr*0.78, 0.06+math.Sin(an)*hh*0.78))
			}
			m.Face(b.dark, op...)
			for i := 0; i < 8; i++ {
				a0, a1 := math.Pi*float64(i)/8, math.Pi*float64(i+1)/8
				tr = []V3{v3(3.608, yc-math.Cos(a0)*hr*0.8, 0.06+math.Sin(a0)*hh*0.8), v3(3.608, yc-math.Cos(a1)*hr*0.8, 0.06+math.Sin(a1)*hh*0.8), v3(3.608, yc-math.Cos(a1)*hr*0.9, 0.06+math.Sin(a1)*hh*0.9), v3(3.608, yc-math.Cos(a0)*hr*0.9, 0.06+math.Sin(a0)*hh*0.9)}
				m.Face(b.trim, tr...)
			}
			m.Glow(b.glow.Scale(0.7), v3(3.61, yc-0.3, 0.62*g), v3(3.61, yc+0.3, 0.62*g), v3(3.61, yc+0.3, 0.68*g), v3(3.61, yc-0.3, 0.68*g))
		} else {
			stpCBlk(m, b, 0.3, 2.7, 3.6, 3.7, 0.06, 1.0*g)
			stpCBDoor(m, b, 3.6, 2.9, 3.5, 0.06, 0.7)
			m.Face(b.dark, v3(0.5, 3.706, 0.06), v3(3.3, 3.706, 0.06), v3(3.3, 3.706, 0.8*g), v3(0.5, 3.706, 0.8*g))
		}
		stpCBTower(m, b, 0.7, 0.8, 0.06, 1.5*g, 0.2)
		if st != stpFO {
			m.Box(0.45, 0.55, 1.5*g, 0.95, 1.05, 1.75*g, b.wall, b.roof)
			m.Glow(b.glow.Scale(0.8), v3(0.955, 0.6, 1.58*g), v3(0.955, 1.0, 1.58*g), v3(0.955, 1.0, 1.68*g), v3(0.955, 0.6, 1.68*g))
		}
		stpCBSign(m, b, 3.6, 3.0, 3.4, 0.82, 0.95, pc)
		stpCBFlag(m, b, 0.4, 2.8, 1.0*g, 0.5, pc)
	case BDock:
		m.Begin(0)
		m.Box(0.05, 0.05, -0.1, s-0.05, s-0.05, 0.12, b.pad.Scale(0.85), b.pad)
		m.Begin(1)
		stpCBlk(m, b, 0.2, 0.2, 1.4, 1.4, 0.12, 0.8*g)
		stpCBDoor(m, b, 1.4, 0.5, 1.1, 0.12, 0.4)
		m.Begin(3)
		m.Box(2.4, 0.4, 0.12, 2.5, 0.5, 1.3*g, b.dark, b.dark)
		m.Rod(v3(2.45, 0.45, 1.3*g), v3(1.6, 2.4, 1.3*g), 0.03, 0.03, 4, b.trim)
		m.Rod(v3(1.6, 2.4, 1.3*g), v3(1.6, 2.4, 0.5), 0.008, 0.008, 3, b.dark)
		for _, x := range []float64{0.3, 1.5, 2.7} {
			m.Cylinder(x, s-0.15, -0.1, 0.4, 0.07, 6, b.dark)
		}
		stpCBSign(m, b, 1.4, 0.25, 0.45, 0.4, 0.6, pc)
		stpCBFlag(m, b, 0.3, 1.3, 0.8*g, 0.5, pc)
	case BBlacksmith:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		stpCBlk(m, b, 0.3, 0.3, 2.5, 2.6, 0.06, 1.0*g)
		stpCBDoor(m, b, 2.5, 1.0, 1.8, 0.06, 0.55)
		m.Begin(3)
		m.Cylinder(1.0, 1.4, 1.0*g, 0.2, 0.35, 8, b.wall2)
		m.Rod(v3(1.0, 1.4, 1.0*g+0.12), v3(1.9, 1.4, 1.0*g+0.18), 0.06, 0.05, 6, b.dark)
		for _, y := range []float64{0.6, 2.2} {
			m.Box(2.1, y-0.12, 1.0*g, 2.35, y+0.12, 1.0*g+0.18, b.dark, b.wall2)
		}
		stpCBEmblem(m, b, 2.5, 2.25, 0.75*g, 0.13)
		stpCBSign(m, b, 2.5, 0.45, 0.85, 0.3, 0.5, pc)
	case BUniversity:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		stpCBlk(m, b, 0.3, 0.3, 2.6, 2.6, 0.06, 0.9*g)
		stpCBDoor(m, b, 2.6, 1.2, 1.8, 0.06, 0.5)
		m.Begin(2)
		stpCBDome(m, b, 1.3, 1.4, 0.9*g+0.07, 0.75)
		m.Begin(3)
		stpCBDish(m, b, 2.2, 2.2, 0.9*g, 0.45)
		stpCBTower(m, b, 0.6, 0.6, 0.9*g, 0.6+0.2*a, 0.08)
		stpCBSign(m, b, 2.6, 0.45, 0.85, 0.3, 0.5, pc)
	case BMarket:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		m.Cylinder(2.6, 2.4, 0.06, 0.08, 1.1, 12, b.pad.Scale(1.15))
		m.SetMat(MatFlat)
		for i := 0; i < 6; i++ {
			an := float64(i) * math.Pi / 3
			m.GlowDot(b.glow, v3(2.6+math.Cos(an)*1.0, 2.4+math.Sin(an)*1.0, 0.15), 0.04)
		}
		m.SetMat(MatMetal)
		m.Begin(2)
		m.Ellipsoid(v3(2.0, 2.4, 0.4), v3(3.2, 2.4, 0.4), 0.3, 10, hexc(0x8a8478))
		m.Box(2.0, 1.95, 0.15, 2.4, 2.85, 0.22, hexc(0x6a665c), hexc(0x7a766c))
		m.Begin(1)
		stpCBlk(m, b, 0.2, 0.2, 1.5, 3.8, 0.06, 0.8*g)
		stpCBDoor(m, b, 1.5, 1.6, 2.4, 0.06, 0.5)
		stpCBlk(m, b, 1.6, 0.2, 3.8, 1.1, 0.06, 0.6*g)
		m.Begin(3)
		stpCBTower(m, b, 0.7, 0.7, 0.8*g, 1.0*g, 0.18)
		for i, x := range []float64{2.0, 2.6, 3.2} {
			cc := []RGB{hexc(0x8a6a44), hexc(0x6a7078), hexc(0x9a8458)}[i]
			m.Box(x, 1.25, 0.06, x+0.4, 1.6, 0.36, cc, cc.Scale(1.1))
		}
		stpCBSign(m, b, 1.5, 0.5, 1.0, 0.3, 0.55, pc)
		stpCBFlag(m, b, 1.2, 3.6, 0.8*g, 0.6, pc)
	case BMonastery:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		switch st {
		case stpFO:
			cx := s / 2
			ob := hexc(0x121214)
			m.SetMat(MatCeramic)
			m.Prism(cx, cx, 0.06, 0.28, 1.3, 6, b.wall2)
			m.Prism(cx, cx, 0.34, 0.06, 1.12, 6, b.trim)
			m.Prism(cx, cx, 0.4, 0.22*g, 0.95, 6, ob)
			m.SetMat(MatMetal)
			m.Lathe(cx, cx, 0.2, 0.04, [][2]float64{{0, 1.31}, {1, 1.31}}, 6, b.glow, false)
			stpCGlowLast(m, 6)
			m.Begin(2)
			z0 := 0.4 + 0.22*g
			for i := 0; i < 5; i++ {
				an := float64(i)*2*math.Pi/5 + 0.3
				r0 := 0.62
				hgt := (1.5 + 0.45*float64(i%3)) * g
				bx, by := cx+math.Cos(an)*r0, cx+math.Sin(an)*r0
				ux, uy := math.Cos(an), math.Sin(an)
				tx, ty := -uy, ux
				w := 0.2
				ap := v3(bx+ux*0.35, by+uy*0.35, z0+hgt)
				p0 := v3(bx-tx*w-ux*0.12, by-ty*w-uy*0.12, z0)
				p1 := v3(bx+tx*w-ux*0.12, by+ty*w-uy*0.12, z0)
				p2 := v3(bx+tx*w*0.6+ux*0.14, by+ty*w*0.6+uy*0.14, z0)
				p3 := v3(bx-tx*w*0.6+ux*0.14, by-ty*w*0.6+uy*0.14, z0)
				m.Face(ob.Scale(1.1), p0, p1, ap)
				m.Face(ob.Scale(1.3), p1, p2, ap)
				m.Face(ob.Scale(1.0), p2, p3, ap)
				m.Face(ob.Scale(1.2), p3, p0, ap)
				m.Glow(b.glow.Scale(0.8), lerp3(p2, ap, 0.15).Add(v3(ux*0.01, uy*0.01, 0)), lerp3(p3, ap, 0.15).Add(v3(ux*0.01, uy*0.01, 0)), lerp3(p3, ap, 0.18).Add(v3(ux*0.01, uy*0.01, 0)), lerp3(p2, ap, 0.18).Add(v3(ux*0.01, uy*0.01, 0)))
			}
			m.Begin(3)
			m.Cylinder(cx, cx, z0, 0.35, 0.16, 6, ob)
			m.Ellipsoid(v3(cx, cx, z0+0.35), v3(cx, cx, z0+0.95), 0.13, 6, b.glow)
			stpCGlowLast(m, 36)
			stpCBSign(m, b, s-0.3, 0.45, 0.85, 0.08, 0.28, pc)
		case stpIR:
			col := hexc(0x2a2c2e)
			for i := 0; i < 3; i++ {
				in := 0.25 + 0.3*float64(i)
				z0 := 0.06 + 0.4*float64(i)*g
				m.Box(in, in, z0, s-in, s-in, z0+0.4*g, col, col.Scale(1.2))
			}
			m.Pyramid(1.15, 1.15, 1.85, 1.85, 1.26*g, 0.9*g, col)
			glw := hexc(0xff3020)
			m.Glow(glw, v3(s-0.24, 1.3, 0.1), v3(s-0.24, 1.7, 0.1), v3(s-0.24, 1.7, 0.45), v3(s-0.24, 1.3, 0.45))
			m.Glow(glw.Scale(0.8), v3(s-0.54, 1.4, 0.55*g), v3(s-0.54, 1.6, 0.55*g), v3(s-0.54, 1.6, 0.8*g), v3(s-0.54, 1.4, 0.8*g))
			stpCBSign(m, b, s-0.25, 0.4, 0.8, 0.1, 0.3, pc)
			stpCTempleIR(m, b, c, g)
		case stpRes:
			stpCTempleRes(m, b, c, g, a)
		default:
			stpCTempleNR(m, b, c, g, a)
		}
	case BCastle:
		stpCBCastle(m, b, c, g, a)
	case BTower:
		stpCBPad(m, b, s, 0.0)
		m.Begin(1)
		stpCBTower(m, b, 0.5, 0.5, 0.06, 1.4*g, 0.22)
		m.Begin(2)
		if st == stpFO {
			m.Box(0.2, 0.2, 1.1*g, 0.8, 0.8, 1.3*g, b.wall2, b.wall)
			m.Glow(b.glow, v3(0.805, 0.3, 1.18*g), v3(0.805, 0.7, 1.18*g), v3(0.805, 0.7, 1.24*g), v3(0.805, 0.3, 1.24*g))
		} else if st == stpRes {
			m.Box(0.2, 0.2, 1.4*g, 0.8, 0.8, 1.48*g, b.roof, b.roof)
			m.Box(0.25, 0.25, 1.48*g, 0.75, 0.75, 1.62*g, b.wall, b.wall)
		}
		m.Rod(v3(0.5, 0.5, 1.5*g), v3(0.5, 0.5, 1.9*g), 0.012, 0.01, 4, b.dark)
		sfFlag(m, 0.5, 0.5, 1.9*g, pc)
	case BDefInf, BDefVeh, BDefAir:
		stpCBTurret(m, b, k, c, g)
	case BSpecA:
		stpCBPad(m, b, s, 0.05)
		m.Begin(1)
		stpCBlk(m, b, 0.3, 0.3, 3.7, 1.3, 0.06, 0.7*g)
		stpCBlk(m, b, 0.3, 2.7, 3.7, 3.7, 0.06, 0.7*g)
		m.Begin(2)
		m.Cylinder(2, 2, 0.06, 1.8*g, 0.75, 12, b.wall)
		for i := 0; i < 3; i++ {
			z := 0.4 + 0.5*float64(i)*g
			m.Lathe(2, 2, z, 0.1, [][2]float64{{0, 0.78}, {1, 0.78}}, 12, b.glow, false)
			for j := len(m.cur.F) - 12; j < len(m.cur.F); j++ {
				m.cur.F[j].Glow = true
			}
		}
		stpCBDome(m, b, 2, 2, 1.86*g, 0.75)
		m.Begin(3)
		for _, q := range [][2]float64{{0.6, 0.6}, {3.4, 0.6}, {0.6, 3.4}, {3.4, 3.4}} {
			m.Rod(v3(q[0], q[1], 0.7*g), v3(2+(q[0]-2)*0.4, 2+(q[1]-2)*0.4, 1.4*g), 0.04, 0.04, 5, b.dark)
		}
		stpCBSign(m, b, 3.7, 0.5, 1.0, 0.3, 0.5, pc)
	case BWonder:
		stpCBWonder(m, b, c, g)
	default:
		return false
	}
	stpCExtra(m, b, k, c, g, a)
	return true
}

func stpCBCastle(m *Mesh, b stpCBSty, c *SFBCtx, g, a float64) {
	s := c.S
	pc := c.PC
	stpCBPad(m, b, s, 0.03)
	m.Begin(1)
	for _, w := range [][4]float64{{0.3, 0.3, 3.7, 0.6}, {0.3, 3.4, 3.7, 3.7}, {0.3, 0.3, 0.6, 3.7}, {3.4, 0.3, 3.7, 3.7}} {
		stpCBlk(m, b, w[0], w[1], w[2], w[3], 0.06, 0.75*g)
	}
	stpCBDoor(m, b, 3.7, 1.6, 2.4, 0.06, 0.55)
	m.Begin(2)
	switch b.st {
	case stpFO:
		m.SetMat(MatCeramic)
		m.Loft([]float64{1.0, 2.8, 3.1}, [][][2]float64{{{1.0, 0.06}, {3.0, 0.06}, {2.4, 2.2 * g}, {1.6, 2.2 * g}}, {{1.0, 0.06}, {3.0, 0.06}, {2.4, 2.2 * g}, {1.6, 2.2 * g}}, {{1.0, 0.06}, {3.0, 0.06}, {2.3, 0.5}, {1.7, 0.5}}}, b.wall, true)
		for i := 0; i < 3; i++ {
			z := 0.7 + 0.45*float64(i)*g
			m.Glow(b.glow, v3(2.85, 1.25+0.1*float64(i), z), v3(2.85, 2.75-0.1*float64(i), z), v3(2.85, 2.75-0.1*float64(i), z+0.05), v3(2.85, 1.25+0.1*float64(i), z+0.05))
		}
		m.SetMat(MatMetal)
		stpCBEmblem(m, b, 2.8, 2, 1.85*g, 0.18)
	case stpRes:
		stpCBlk(m, b, 1.0, 1.0, 3.0, 3.0, 0.06, 1.2*g)
		stpCBDome(m, b, 2.0, 2.0, 1.27*g, 0.8)
		stpCBDish(m, b, 1.3, 2.7, 1.27*g, 0.5)
		stpCBEmblem(m, b, 3.0, 2.0, 0.85*g, 0.2)
	case stpNR:
		m.Cylinder(2, 2, 0.06, 1.5*g, 0.95, 14, b.wall)
		m.Lathe(2, 2, 1.0*g, 0.12, [][2]float64{{0, 0.97}, {1, 0.97}}, 14, b.trim, false)
		stpCBDome(m, b, 2, 2, 1.56*g, 0.95)
		stpCBEmblem(m, b, 2.93, 2.0, 0.7*g, 0.18)
	default:
		stpCBlk(m, b, 1.0, 1.0, 3.0, 3.0, 0.06, 1.3*g)
		stpCBlk(m, b, 1.4, 1.4, 2.6, 2.6, 1.3*g, 1.9*g)
		m.Box(1.7, 1.2, 1.9*g, 2.3, 2.8, 2.15*g, b.wall, b.roof)
		m.Glow(b.glow.Scale(0.8), v3(2.305, 1.3, 2.0*g), v3(2.305, 2.7, 2.0*g), v3(2.305, 2.7, 2.07*g), v3(2.305, 1.3, 2.07*g))
		stpCBEmblem(m, b, 3.0, 2.0, 0.95*g, 0.22)
	}
	m.Begin(3)
	for _, q := range [][2]float64{{0.45, 0.45}, {3.55, 0.45}, {0.45, 3.55}, {3.55, 3.55}} {
		stpCBTower(m, b, q[0], q[1], 0.06, 1.1*g+0.1*a, 0.28)
	}
	stpCBSign(m, b, 3.7, 0.8, 1.4, 0.3, 0.6, pc)
	stpCBFlag(m, b, 2.0, 2.0, ternF(b.st == stpFO, 2.2*g, 1.9*g)+0.1, 0.6, pc)
}

func stpCBTurret(m *Mesh, b stpCBSty, k BKind, c *SFBCtx, g float64) {
	s := c.S
	cx, cy := s/2, s/2
	pc := c.PC
	stpCBPad(m, b, s, 0.02)
	m.Begin(1)
	gun := b.dark.Mix(hexc(0x505050), 0.4)
	switch b.st {
	case stpFO:
		base := ternF(k == BDefInf, 0.42, 0.75)
		m.Prism(cx, cy, 0.06, 0.4*g, base, 6, b.wall2)
		m.Glow(b.glow, v3(cx+base*0.87+0.004, cy-base*0.3, 0.3), v3(cx+base*0.87+0.004, cy+base*0.3, 0.3), v3(cx+base*0.87+0.004, cy+base*0.3, 0.34), v3(cx+base*0.87+0.004, cy-base*0.3, 0.34))
		m.Begin(3)
		z := 0.06 + 0.4*g
		switch k {
		case BDefInf:
			m.Loft([]float64{cx - 0.25, cx + 0.15, cx + 0.3}, [][][2]float64{{{cy - 0.22, z}, {cy + 0.22, z}, {cy + 0.12, z + 0.25}, {cy - 0.12, z + 0.25}}, {{cy - 0.22, z}, {cy + 0.22, z}, {cy + 0.12, z + 0.25}, {cy - 0.12, z + 0.25}}, {{cy - 0.12, z + 0.03}, {cy + 0.12, z + 0.03}, {cy + 0.06, z + 0.15}, {cy - 0.06, z + 0.15}}}, b.wall, true)
			for _, d := range []float64{-0.08, 0.08} {
				m.Rod(v3(cx+0.2, cy+d, z+0.12), v3(cx+0.6, cy+d, z+0.12), 0.025, 0.02, 6, gun)
			}
			m.GlowDot(b.glow, v3(cx+0.31, cy, z+0.18), 0.03)
		case BDefVeh:
			m.Loft([]float64{cx - 0.45, cx + 0.3, cx + 0.5}, [][][2]float64{{{cy - 0.4, z}, {cy + 0.4, z}, {cy + 0.25, z + 0.4}, {cy - 0.25, z + 0.4}}, {{cy - 0.4, z}, {cy + 0.4, z}, {cy + 0.25, z + 0.4}, {cy - 0.25, z + 0.4}}, {{cy - 0.2, z + 0.05}, {cy + 0.2, z + 0.05}, {cy + 0.1, z + 0.25}, {cy - 0.1, z + 0.25}}}, b.wall, true)
			m.Rod(v3(cx+0.4, cy, z+0.2), v3(cx+1.25, cy, z+0.2), 0.07, 0.06, 8, gun)
			m.Glow(b.glow, v3(cx+0.31, cy-0.25, z+0.3), v3(cx+0.31, cy+0.25, z+0.3), v3(cx+0.31, cy+0.25, z+0.34), v3(cx+0.31, cy-0.25, z+0.34))
		default:
			m.Box(cx-0.3, cy-0.35, z, cx+0.25, cy+0.35, z+0.25, b.wall, b.wall)
			for _, d := range []float64{-0.22, -0.08, 0.08, 0.22} {
				m.Rod(v3(cx, cy+d, z+0.2), v3(cx+0.45, cy+d, z+0.9), 0.04, 0.035, 6, gun)
			}
			m.Plate(b.wall2, v3(cx-0.25, cy, z+0.25), v3(cx-0.05, cy, z+0.25), v3(cx-0.3, cy, z+1.0))
			m.GlowDot(b.glow, v3(cx-0.28, cy, z+1.0), 0.04)
		}
	case stpRes:
		r := ternF(k == BDefInf, 0.4, 0.75)
		m.Lathe(cx, cy, 0.06, 0.3, [][2]float64{{0, r}, {0.5, r * 1.02}, {1, r * 0.92}}, 10, hexc(0x9a8a62), false)
		m.Cylinder(cx, cy, 0.06, 0.25, r*0.85, 10, b.wall)
		m.Begin(3)
		z := 0.31
		switch k {
		case BDefInf:
			for _, q := range [][2]float64{{-0.15, -0.15}, {-0.15, 0.15}, {0.15, 0}} {
				m.Rod(v3(cx, cy, z+0.25), v3(cx+q[0], cy+q[1], z), 0.015, 0.015, 4, b.dark)
			}
			m.Box(cx-0.12, cy-0.06, z+0.22, cx+0.1, cy+0.06, z+0.32, b.wall2, b.wall2)
			m.Rod(v3(cx+0.05, cy, z+0.27), v3(cx+0.5, cy, z+0.28), 0.025, 0.02, 6, gun)
			m.Box(cx+0.0, cy-0.15, z+0.18, cx+0.03, cy+0.15, z+0.36, b.trim, b.trim)
		case BDefVeh:
			m.Box(cx-0.4, cy-0.4, z, cx+0.3, cy+0.4, z+0.35, b.wall2, b.wall2.Scale(1.1))
			m.Box(cx+0.3, cy-0.42, z, cx+0.36, cy+0.42, z+0.42, b.wall, b.wall)
			m.Rod(v3(cx+0.2, cy, z+0.2), v3(cx+1.2, cy, z+0.24), 0.07, 0.06, 8, gun)
			m.Box(cx-0.1, cy-0.41, z+0.1, cx+0.1, cy-0.4, z+0.25, b.trim, b.trim)
		default:
			m.Cylinder(cx, cy, z, 0.15, 0.3, 8, b.wall2)
			for _, d := range []float64{-0.18, 0.18} {
				m.Box(cx-0.15, cy+d-0.06, z+0.15, cx+0.15, cy+d+0.06, z+0.4, b.wall2, b.wall2)
				m.Rod(v3(cx, cy+d, z+0.3), v3(cx+0.5, cy+d, z+1.0), 0.04, 0.035, 6, gun)
			}
			m.Box(cx-0.25, cy-0.05, z+0.15, cx-0.15, cy+0.05, z+0.5, b.dark, b.trim)
		}
	case stpNR:
		r := ternF(k == BDefInf, 0.35, 0.65)
		m.Frustum(cx, cy, 0.06, 0.45*g, r, r*0.8, 10, b.wall)
		m.Lathe(cx, cy, 0.3, 0.06, [][2]float64{{0, r * 0.92}, {1, r * 0.9}}, 10, b.trim, false)
		m.Begin(3)
		z := 0.06 + 0.45*g
		switch k {
		case BDefInf:
			m.Dome(cx, cy, z, 0.24, 0.24, 10, b.wall2)
			for _, d := range []float64{-0.07, 0.07} {
				m.Rod(v3(cx+0.15, cy+d, z+0.1), v3(cx+0.55, cy+d, z+0.1), 0.022, 0.018, 6, gun)
			}
			m.Glow(b.glow, v3(cx+0.2, cy-0.1, z+0.15), v3(cx+0.2, cy+0.1, z+0.15), v3(cx+0.17, cy+0.1, z+0.19), v3(cx+0.17, cy-0.1, z+0.19))
		case BDefVeh:
			m.LatheAxis(v3(cx-0.35, cy, z+0.25), v3(1, 0, 0), 0.7, [][2]float64{{0, 0.2}, {0.3, 0.28}, {1, 0.22}}, 10, b.wall, true)
			m.LatheAxis(v3(cx, cy, z+0.25), v3(1, 0, 0), 0.06, [][2]float64{{0, 0.285}, {1, 0.285}}, 10, b.trim, false)
			m.Rod(v3(cx+0.35, cy, z+0.25), v3(cx+1.2, cy, z+0.25), 0.065, 0.055, 8, gun)
			m.Cylinder(cx, cy, z, 0.05, 0.25, 8, b.wall2)
		default:
			m.Cylinder(cx, cy, z, 0.1, 0.32, 10, b.wall2)
			m.OBox(v3(cx, cy, z+0.4), v3(1, 0, 0.9), 0.25, 0.4, 0.2, b.wall, b.wall)
			for i := 0; i < 3; i++ {
				for j := 0; j < 2; j++ {
					m.GlowDot(b.glow, v3(cx+0.2, cy+(float64(i)-1)*0.22, z+0.55+float64(j)*0.13), 0.04)
				}
			}
		}
	default:
		r := ternF(k == BDefInf, 0.4, 0.75)
		m.Frustum(cx, cy, 0.06, 0.4*g, r*1.2, r*0.8, 4, b.wall)
		m.Face(b.wall2, v3(cx+r*0.6, cy-r*0.5, 0.15), v3(cx+r*0.6, cy+r*0.1, 0.12), v3(cx+r*0.55, cy, 0.35), v3(cx+r*0.55, cy-r*0.4, 0.3))
		m.Begin(3)
		z := 0.06 + 0.4*g
		switch k {
		case BDefInf:
			m.Box(cx-0.22, cy-0.2, z, cx+0.2, cy+0.2, z+0.25, b.roof, b.roof.Scale(1.15))
			for _, d := range []float64{-0.08, 0.08} {
				m.Rod(v3(cx+0.15, cy+d, z+0.13), v3(cx+0.6, cy+d, z+0.13), 0.025, 0.02, 6, gun)
			}
			m.Face(b.trim, v3(cx+0.205, cy-0.18, z+0.04), v3(cx+0.205, cy+0.18, z+0.04), v3(cx+0.205, cy+0.18, z+0.08), v3(cx+0.205, cy-0.18, z+0.08))
		case BDefVeh:
			m.Loft([]float64{cx - 0.45, cx + 0.35}, [][][2]float64{stpCTrap(0.8, 0.4, z, 0.5), stpCTrap(0.7, 0.35, z, 0.4)}, b.roof, true)
			for _, d := range []float64{-0.14, 0.14} {
				m.Rod(v3(cx+0.3, cy+d, z+0.2), v3(cx+1.2, cy+d, z+0.24), 0.06, 0.05, 8, gun)
			}
			m.Face(b.trim, v3(cx-0.45, cy-0.41, z+0.05), v3(cx+0.35, cy-0.36, z+0.05), v3(cx+0.35, cy-0.36, z+0.1), v3(cx-0.45, cy-0.41, z+0.1))
		default:
			m.Cylinder(cx, cy, z, 0.12, 0.3, 8, b.roof)
			m.Box(cx-0.2, cy-0.3, z+0.12, cx+0.2, cy+0.3, z+0.4, b.roof, b.roof.Scale(1.15))
			for _, d := range []float64{-0.2, -0.07, 0.07, 0.2} {
				m.Rod(v3(cx+0.05, cy+d, z+0.3), v3(cx+0.4, cy+d, z+1.05), 0.03, 0.025, 6, gun)
			}
			m.Rod(v3(cx-0.15, cy+0.25, z+0.4), v3(cx-0.15, cy+0.25, z+0.9), 0.012, 0.01, 4, b.dark)
		}
	}
	m.Glow(pc, v3(cx-s*0.3, cy-0.08, 0.2), v3(cx-s*0.3, cy+0.08, 0.2), v3(cx-s*0.3, cy+0.08, 0.27), v3(cx-s*0.3, cy-0.08, 0.27))
}

func stpCBWonder(m *Mesh, b stpCBSty, c *SFBCtx, g float64) {
	s := c.S
	pc := c.PC
	cx, cy := s/2, s/2
	stpCBPad(m, b, s, 0.1)
	m.Begin(1)
	switch b.st {
	case stpFO:
		stpCWonderFO(m, b, c, g)
		return
	case stpRes:
		stpCBlk(m, b, 1.5, 1.5, 6.5, 6.5, 0.1, 1.0*g)
		m.Begin(2)
		stpCBDome(m, b, 3.0, 4.6, 1.07*g, 1.1)
		stpCBDish(m, b, 5.3, 2.4, 1.07*g, 1.0)
		stpCBTower(m, b, cx, cy, 1.07*g, 4.2*g, 0.8)
		m.Begin(3)
		m.Box(6.5, cy-0.8, 1.2, 6.55, cy+0.8, 2.8, b.wall2, b.wall2)
		stpCBEmblem(m, b, 6.55, cy, 2.0, 0.6)
		stpCBDoor(m, b, 6.5, 2.2, 3.2, 0.1, 0.7)
		stpCBSign(m, b, 6.5, 4.6, 5.6, 0.3, 0.6, pc)
		stpCBFlag(m, b, 2.0, 2.0, 1.0*g, 0.8, pc)
	case stpNR:
		m.Cylinder(cx, cy, 0.06, 0.4, 3.3, 16, b.wall2)
		m.Begin(2)
		m.Cylinder(cx, cy, 0.46, 1.6*g, 2.5, 16, b.wall)
		for i := 0; i < 12; i++ {
			an := float64(i) * math.Pi / 6
			m.Cylinder(cx+math.Cos(an)*2.8, cy+math.Sin(an)*2.8, 0.46, 1.4*g, 0.12, 6, b.wall)
		}
		m.Lathe(cx, cy, 1.86*g, 0.15, [][2]float64{{0, 2.95}, {1, 2.95}}, 16, b.wall, true)
		m.Lathe(cx, cy, 1.2*g, 0.15, [][2]float64{{0, 2.52}, {1, 2.52}}, 16, b.trim, false)
		stpCBDome(m, b, cx, cy, 2.0*g, 2.3)
		m.Begin(3)
		m.Cylinder(cx, cy, 2.0*g+1.6, 1.2, 0.2, 8, b.wall)
		m.Cone(cx, cy, 2.0*g+2.8, 0.6, 0.2, 8, b.trim)
		stpCBEmblem(m, b, cx+2.5, cy, 1.0*g, 0.4)
		stpCBDoor(m, b, cx+2.5, cy-0.35, cy+0.35, 0.46, 0.7)
		stpCBSign(m, b, cx+3.3, cy-1.2, cy-0.6, 0.1, 0.35, pc)
	default:
		rock := hexc(0x4a4440)
		m.SetMat(MatCut)
		m.Frustum(cx, cy, 0.06, 1.0, 3.6, 2.8, 7, rock)
		m.Frustum(cx-0.6, cy+0.5, 1.0, 0.6, 2.4, 1.8, 6, rock.Scale(0.9))
		m.SetMat(MatMetal)
		m.Begin(2)
		dk := hexc(0x1e1c1e)
		m.Box(cx-1.6, cy-1.6, 1.0, cx+1.6, cy+1.6, 2.4*g, dk, dk.Scale(1.2))
		m.Box(cx-1.0, cy-1.0, 2.4*g, cx+1.0, cy+1.0, 3.5*g, dk, dk.Scale(1.2))
		m.Frustum(cx, cy, 3.5*g, 2.4*g, 0.7, 0.45, 4, dk)
		m.Pyramid(cx-0.45, cy-0.45, cx+0.45, cy+0.45, 3.5*g+2.4*g, 0.8, dk.Scale(1.1))
		for _, q := range [][2]float64{{-1.6, -1.6}, {1.6, -1.6}, {-1.6, 1.6}, {1.6, 1.6}} {
			m.Frustum(cx+q[0], cy+q[1], 1.0, 2.2*g, 0.35, 0.25, 6, dk)
			m.Cone(cx+q[0], cy+q[1], 1.0+2.2*g, 0.5, 0.3, 6, dk.Scale(1.15))
		}
		for i := 0; i < 4; i++ {
			z := 1.4 + 0.6*float64(i)*g
			m.Glow(hexc(0xff3020).Scale(0.7), v3(cx+1.605, cy-0.6, z), v3(cx+1.605, cy-0.4, z), v3(cx+1.605, cy-0.4, z+0.25), v3(cx+1.605, cy-0.6, z+0.25))
			m.Glow(hexc(0xff3020).Scale(0.7), v3(cx+0.4, cy+1.605, z), v3(cx+0.6, cy+1.605, z), v3(cx+0.6, cy+1.605, z+0.25), v3(cx+0.4, cy+1.605, z+0.25))
		}
		m.Face(b.trim, v3(cx+1.606, cy-1.6, 2.2*g), v3(cx+1.606, cy+1.6, 2.2*g), v3(cx+1.606, cy+1.6, 2.28*g), v3(cx+1.606, cy-1.6, 2.28*g))
		stpCBEmblem(m, b, cx+1.6, cy+0.6, 1.7*g, 0.3)
		stpCBSign(m, b, cx+1.6, cy-1.4, cy-0.8, 1.1, 1.4, pc)
		stpCBFlag(m, b, cx, cy, 3.5*g+3.2, 0.6, pc)
	}
}

const (
	stpFO = iota
	stpRes
	stpNR
	stpIR
)

type stpCLook struct {
	St                                    int
	Hull, Hull2, Trim, Dark, Stripe, Glow RGB
}

var stpCLooks = [4]stpCLook{{St: stpFO, Hull: hexc(0x1e1f22), Hull2: hexc(0xe6e8ea), Trim: hexc(0x4a4d52), Dark: hexc(0x0e0e10), Stripe: hexc(0xd0021b), Glow: hexc(0xff3a30)}, {St: stpRes, Hull: hexc(0xcbc6b8), Hull2: hexc(0x6a6e4a), Trim: hexc(0xd9782a), Dark: hexc(0x3a3a30), Stripe: hexc(0xd9782a), Glow: hexc(0xffa040)}, {St: stpNR, Hull: hexc(0xe2e5e8), Hull2: hexc(0xb4bcc6), Trim: hexc(0x2f5fa8), Dark: hexc(0x2a3038), Stripe: hexc(0xe07a28), Glow: hexc(0x70c8ff)}, {St: stpIR, Hull: hexc(0x4c4f52), Hull2: hexc(0x5a5e3c), Trim: hexc(0x223452), Dark: hexc(0x1c1e20), Stripe: hexc(0xe8e8e4), Glow: hexc(0x60ff70)}}

func stpCTrap(w, h, z0, tw float64) [][2]float64 {
	return [][2]float64{{-w / 2, z0}, {w / 2, z0}, {tw / 2, z0 + h}, {-tw / 2, z0 + h}}
}

func stpCGlowLast(m *Mesh, n int) {
	for i := len(m.cur.F) - n; i < len(m.cur.F); i++ {
		if i >= 0 {
			m.cur.F[i].Glow = true
		}
	}
}

func stpCMuzzle(m *Mesh, c *SFCtx, p V3, r float64) {
	if c.Fight && c.Atk > 0.6 {
		m.GlowDot(sfShotCol(c), p, r)
	}
}

func stpCBarrel(m *Mesh, c *SFCtx, L stpCLook, b0, d V3, l, r float64) V3 {
	d = d.Norm()
	rec := c.Atk * l * 0.08
	a := b0.Sub(d.Mul(rec))
	e := a.Add(d.Mul(l))
	m.Rod(a, e, r, r*0.85, 8, L.Trim.Mix(L.Dark, 0.6))
	m.Rod(e.Sub(d.Mul(r*2.5)), e, r*1.3, r*1.3, 8, L.Dark)
	stpCMuzzle(m, c, e.Add(d.Mul(r*1.5)), r*1.8)
	return e
}

func stpDContainer(m *Mesh, x, y, z, l, w, h float64, col RGB, alongY bool) {
	x1, y1 := x+l, y+w
	if alongY {
		x1, y1 = x+w, y+l
	}
	m.Box(x, y, z, x1, y1, z+h, col, col.Scale(1.12))
	n := 4
	for i := 1; i < n; i++ {
		f := float64(i) / float64(n)
		if alongY {
			yy := y + l*f
			m.Face(col.Scale(0.75), v3(x1+0.003, yy-0.01, z+0.02), v3(x1+0.003, yy+0.01, z+0.02), v3(x1+0.003, yy+0.01, z+h-0.02), v3(x1+0.003, yy-0.01, z+h-0.02))
		} else {
			xx := x + l*f
			m.Face(col.Scale(0.75), v3(xx-0.01, y1+0.003, z+0.02), v3(xx+0.01, y1+0.003, z+0.02), v3(xx+0.01, y1+0.003, z+h-0.02), v3(xx-0.01, y1+0.003, z+h-0.02))
		}
	}
}

func stpDCrane(m *Mesh, c *SFBCtx, x, y, h, l, ang float64) {
	col := hexc(0xc89a30)
	for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Rod(v3(x+q[0]*0.09, y+q[1]*0.09, 0.05), v3(x+q[0]*0.06, y+q[1]*0.06, h), 0.014, 0.012, 4, col)
	}
	for i := 1; i < 5; i++ {
		z := 0.05 + h*float64(i)/5
		m.Box(x-0.09, y-0.09, z-0.008, x+0.09, y+0.09, z+0.008, col.Scale(0.8), col.Scale(0.8))
	}
	d := v3(math.Cos(ang), math.Sin(ang), 0)
	tip := v3(x, y, h).Add(d.Mul(l))
	m.Rod(v3(x, y, h+0.05).Sub(d.Mul(l*0.3)), tip.Add(v3(0, 0, 0.05)), 0.03, 0.02, 4, col)
	m.Box(x-0.1-d.X*l*0.3, y-0.1-d.Y*l*0.3, h, x+0.1-d.X*l*0.3, y+0.1-d.Y*l*0.3, h+0.14, hexc(0x3a3c38), hexc(0x4a4c48))
	m.Rod(tip, tip.Add(v3(0, 0, -h*0.55)), 0.006, 0.006, 3, hexc(0x303030))
	m.Box(tip.X-0.04, tip.Y-0.04, tip.Z-h*0.6, tip.X+0.04, tip.Y+0.04, tip.Z-h*0.55, hexc(0x2a2a28), hexc(0x2a2a28))
	m.GlowDot(stpDLamp(stpDZ), v3(x, y, h+0.16), 0.03)
}

func stpDFence(m *Mesh, a, b V3, h float64) {
	d := b.Sub(a)
	n := max(2, int(d.Len()/0.35))
	for i := 0; i <= n; i++ {
		p := lerp3(a, b, float64(i)/float64(n))
		m.Rod(p, p.Add(v3(0, 0, h)), 0.012, 0.012, 3, hexc(0x5a5a54))
	}
	old := m.SetMat(MatGrate)
	m.Face(hexc(0x6a6a62), a.Add(v3(0, 0, 0.03)), b.Add(v3(0, 0, 0.03)), b.Add(v3(0, 0, h)), a.Add(v3(0, 0, h)))
	m.cur.F[len(m.cur.F)-1].Alpha = 0.55
	m.SetMat(old)
}

func stpDSpot(m *Mesh, c *SFBCtx, x, y, z, h float64) {
	m.Rod(v3(x, y, z), v3(x, y, z+h), 0.02, 0.016, 4, c.Metal)
	m.Box(x-0.06, y-0.05, z+h, x+0.06, y+0.05, z+h+0.08, c.Main, c.Acc)
	m.GlowDot(hexc(0xffe8b0), v3(x+0.065, y, z+h+0.04), 0.04)
}

func stpDScrapPile(m *Mesh, x, y, r float64, seed int) {
	old := m.SetMat(MatScrap)
	cols := []RGB{hexc(0x7a4a2a), hexc(0x4a4e46), hexc(0x8a6a34), hexc(0x5a3a26)}
	for i := 0; i < 6; i++ {
		a := float64(i)*1.1 + stpCH(seed+i)*2
		rr := r * (0.2 + 0.6*stpCH(seed+i*2))
		s := r * (0.15 + 0.15*stpCH(seed+i*3))
		col := cols[(i+seed)%4]
		m.OBox(v3(x+math.Cos(a)*rr, y+math.Sin(a)*rr, 0.05+s*0.6), v3(math.Cos(a*1.7), math.Sin(a*1.7), 0), s*1.4, s*0.6, s*0.5, col, col.Scale(1.15))
	}
	m.Rod(v3(x-r*0.5, y, 0.08), v3(x+r*0.4, y+r*0.3, r*0.5), 0.02, 0.02, 4, hexc(0x6a6a62))
	m.SetMat(old)
}

func stpDHazard(m *Mesh, x0, y0, x1, y1, z float64) {
	m.Face(hexc(0x1a1a18), v3(x0, y0, z), v3(x1, y0, z), v3(x1, y1, z), v3(x0, y1, z))
	w := y1 - y0
	for x := x0; x < x1-w; x += w * 2 {
		m.Face(hexc(0xe0b020), v3(x, y0, z+0.002), v3(x+w, y0, z+0.002), v3(x+w*2, y1, z+0.002), v3(x+w, y1, z+0.002))
	}
}

func stpDGothWin(m *Mesh, c *SFBCtx, side int, f, u, z0, w, h float64) {
	P := func(du, dz, out float64) V3 {
		if side == 0 {
			return v3(f+out, u+du, z0+dz)
		}
		return v3(u+du, f+out, z0+dz)
	}
	m.Face(c.Acc.Scale(0.8), P(-w*1.25, -0.02, 0.001), P(w*1.25, -0.02, 0.001), P(w*1.25, h*0.62, 0.001), P(0, h*1.12, 0.001), P(-w*1.25, h*0.62, 0.001))
	m.Glow(stpDLamp(stpDB).Scale(0.85), P(-w, 0, 0.004), P(w, 0, 0.004), P(w, h*0.6, 0.004), P(0, h, 0.004), P(-w, h*0.6, 0.004))
	m.Face(hexc(0x1a1012), P(-0.006, 0, 0.006), P(0.006, 0, 0.006), P(0.006, h*0.95, 0.006), P(-0.006, h*0.95, 0.006))
}

func stpDPinnacle(m *Mesh, c *SFBCtx, x, y, z, h, r float64) {
	m.Lathe(x, y, z, h*0.55, [][2]float64{{0, r}, {1, r * 0.85}}, 4, c.Main.Scale(1.1), false)
	m.Lathe(x, y, z+h*0.55, h*0.06, [][2]float64{{0, r * 1.05}, {1, r * 1.0}}, 4, c.Sec, false)
	m.Lathe(x, y, z+h*0.61, h*0.39, [][2]float64{{0, r * 0.95}, {1, 0.004}}, 4, c.Main.Scale(1.2), false)
	m.GlowDot(c.Acc, v3(x, y, z+h+0.01), r*0.35)
}

func stpDGothRoof(m *Mesh, c *SFBCtx, x0, y0, x1, y1, z, h float64) {
	ym := (y0 + y1) / 2
	m.GableX(x0, y0, x1, y1, z, h, 0.04, c.Main.Scale(0.72), c.Main.Scale(1.05))
	m.Rod(v3(x0-0.04, ym, z+h+0.005), v3(x1+0.04, ym, z+h+0.005), 0.018, 0.018, 4, c.Acc)
	var pts []V3
	r := math.Min(h*0.28, (y1-y0)*0.18)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		pts = append(pts, v3(x1+0.006, ym+math.Cos(a)*r, z+h*0.38+math.Sin(a)*r))
	}
	m.Glow(stpDLamp(stpDB).Scale(0.85), pts...)
	m.Face(c.Acc.Scale(0.8), v3(x1+0.009, ym-r*0.1, z+h*0.38-r), v3(x1+0.009, ym+r*0.1, z+h*0.38-r), v3(x1+0.009, ym+r*0.1, z+h*0.38+r), v3(x1+0.009, ym-r*0.1, z+h*0.38+r))
	m.Face(c.Acc.Scale(0.8), v3(x1+0.009, ym-r, z+h*0.38-r*0.1), v3(x1+0.009, ym+r, z+h*0.38-r*0.1), v3(x1+0.009, ym+r, z+h*0.38+r*0.1), v3(x1+0.009, ym-r, z+h*0.38+r*0.1))
	pr := math.Min(0.07, (y1-y0)*0.06)
	for _, q := range [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}} {
		stpDPinnacle(m, c, q[0], q[1], z-0.02, h*0.5, pr)
	}
	for _, x := range []float64{x0, x1} {
		stpDPinnacle(m, c, x, ym, z+h*0.95, h*0.35, pr*0.8)
	}
}

func stpDBanner(m *Mesh, c *SFBCtx, x, y, z, w, h float64) {
	old := m.SetMat(MatCloth)
	m.Face(c.Sec, v3(x, y-w, z), v3(x, y+w, z), v3(x, y+w, z-h), v3(x, y, z-h*1.18), v3(x, y-w, z-h))
	m.SetMat(old)
	m.Rod(v3(x+0.004, y-w*1.15, z), v3(x+0.004, y+w*1.15, z), 0.012, 0.012, 4, c.Acc)
	stpDSun(m, v3(x+0.006, y, z-h*0.45), v3(0, 1, 0), v3(0, 0, 1), w*0.75, c.Acc)
}

func stpDBrazier(m *Mesh, c *SFBCtx, x, y, z float64) {
	m.Lathe(x, y, z, 0.3, [][2]float64{{0, 0.07}, {0.3, 0.04}, {0.8, 0.04}, {1, 0.09}}, 6, c.Main.Scale(1.2), true)
	m.Lathe(x, y, z+0.28, 0.06, [][2]float64{{0, 0.09}, {1, 0.11}}, 6, c.Acc, false)
	m.GlowDot(hexc(0xff4020), v3(x, y, z+0.38), 0.06)
}

func stpDButtress(m *Mesh, c *SFBCtx, base, top V3) {
	d := top.Sub(base)
	m.OBox(lerp3(base, top, 0.5), v3(d.X, d.Y, 0), math.Hypot(d.X, d.Y)*0.5+0.03, 0.045, d.Z*0.5, c.Main.Scale(1.05), c.Main.Scale(1.15))
	m.Lathe(top.X, top.Y, top.Z, 0.12, [][2]float64{{0, 0.04}, {1, 0.004}}, 4, c.Main.Scale(1.2), false)
}

func stpDEggs(m *Mesh, c *SFBCtx, x, y float64, n int) {
	for i := 0; i < n; i++ {
		a := float64(i) * 2.4
		p := v3(x+math.Cos(a)*0.12*float64(i%3), y+math.Sin(a)*0.12*float64(i%3), 0.05)
		m.Ellipsoid(p, p.Add(v3(0, 0, 0.22)), 0.08, 6, c.Sec.Scale(0.9))
		m.GlowDot(stpDLamp(stpDG).Scale(0.7), p.Add(v3(0.07, 0, 0.11)), 0.02)
	}
}

func stpDExtra(m *Mesh, k BKind, c *SFBCtx, st int) {
	s := c.S
	a := float64(c.Age)
	g := 1 + 0.08*a
	m.SetMat(MatMetal)
	m.Begin(2)
	switch st {
	case stpDZ:
		stpDXBrz(m, k, c, s, g, a)
	case stpDB:
		stpDXBS(m, k, c, s, g, a)
	default:
		stpDXAmb(m, k, c, s, g, a)
	}
	m.SetMat(MatMetal)
}

func stpDXBrz(m *Mesh, k BKind, c *SFBCtx, s, g, a float64) {
	ct := []RGB{hexc(0x6a3a22), hexc(0x3a4a34), hexc(0x8a6a34), hexc(0x4a4e52)}
	switch k {
	case BTownCenter:
		stpDCrane(m, c, 3.6, 0.45, 1.9+0.2*a, 1.1, 2.5)
		stpDContainer(m, 1.85, 0.2, 0.05, 0.7, 0.32, 0.3, ct[0], false)
		stpDContainer(m, 1.85, 0.2, 0.35, 0.7, 0.32, 0.28, ct[2], false)
		stpDFence(m, v3(3.85, 1.0, 0.05), v3(3.85, 3.0, 0.05), 0.4)
		stpDSpot(m, c, 2.0, 3.75, 0.05, 0.9)
		stpDScrapPile(m, 0.35, 1.95, 0.25, 3)
		stpDHazard(m, 3.25, 1.6, 3.85, 1.7, 0.066)
		stpDHazard(m, 3.25, 2.3, 3.85, 2.4, 0.066)
	case BHouse:
		stpDStack(m, c, 0.5, 0.55, 0.75*g, 0.5, 0.07)
		stpDScrapPile(m, 1.7, 1.7, 0.15, 5)
		stpDContainer(m, 0.2, 1.68, 0.05, 0.55, 0.2, 0.22, ct[1], false)
		m.Rod(v3(1.62, 0.4, 0.4), v3(1.62, 1.55, 0.4), 0.025, 0.025, 5, c.Metal.Scale(0.85))
	case BBarracks:
		stpDFence(m, v3(2.85, 0.2, 0.05), v3(2.85, 1.05, 0.05), 0.4)
		stpDFence(m, v3(2.85, 1.95, 0.05), v3(2.85, 2.8, 0.05), 0.4)
		stpDContainer(m, 0.15, 2.65, 0.05, 0.7, 0.28, 0.28, ct[3], false)
		stpDSpot(m, c, 0.4, 0.4, 1.1*g, 0.35)
		stpDScrapPile(m, 2.7, 2.85, 0.15, 7)
	case BStable, BSiege:
		x1 := s - 0.5
		stpDHazard(m, x1, 0.5, s-0.05, 0.6, 0.085)
		stpDHazard(m, x1, s-0.6, s-0.05, s-0.5, 0.085)
		stpDSpot(m, c, x1+0.2, 0.25, 0.05, 0.9)
		if k == BSiege {
			stpDCrane(m, c, 3.75, 3.65, 2.0+0.2*a, 1.2, -2.4)
			stpDContainer(m, 0.3, 3.62, 0.05, 1.0, 0.3, 0.3, ct[0], false)
		} else {
			stpDScrapPile(m, 2.75, 2.8, 0.15, 9)
		}
		for i := 0; i < 2; i++ {
			y := s/2 - 0.12 + 0.24*float64(i)
			m.Rod(v3(0.35, y, ternF(k == BSiege, 1.5, 1.25)*g+0.03), v3(x1-0.1, y, ternF(k == BSiege, 1.5, 1.25)*g+0.03), 0.03, 0.03, 5, c.Metal.Scale(0.8))
		}
	case BAirbase:
		stpDCrane(m, c, 2.0, 3.6, 1.6+0.2*a, 0.9, -1.2)
		stpDContainer(m, 2.2, 1.85, 0.05, 0.3, 0.6, 0.3, ct[2], true)
		stpDSpot(m, c, 3.8, 0.15, 0.05, 0.9)
		stpDSpot(m, c, 3.8, 3.85, 0.05, 0.9)
		stpDStack(m, c, 1.5, 0.6, 1.0*g, 0.6, 0.08)
	case BUniversity:
		stpDStack(m, c, 0.6, 0.6, 1.0*g, 0.6, 0.08)
		stpDFence(m, v3(2.2, 0.2, 0.05), v3(2.85, 0.2, 0.05), 0.35)
		stpDScrapPile(m, 2.6, 1.3, 0.18, 11)
		stpDContainer(m, 0.15, 2.3, 0.05, 0.25, 0.55, 0.25, ct[1], true)
	case BCastle:
		for _, q := range [][2]float64{{s - 0.45, 0.45}, {s - 0.45, s - 0.45}} {
			stpDSpot(m, c, q[0], q[1], 1.4*g+0.18, 0.25)
		}
		stpDStack(m, c, 0.45, s-0.45, 1.4*g+0.18, 0.8, 0.1)
		stpDHazard(m, s-0.3, 1.6, s-0.05, 2.4, 0.066)
		for _, y := range []float64{0.7, 3.3} {
			m.Rod(v3(s-0.3, y, 0.7*g), v3(0.3, y, 0.7*g), 0.035, 0.035, 5, c.Metal.Scale(0.8))
		}
		stpDScrapPile(m, 3.85, 3.0, 0.15, 13)
	case BMonastery:
		cx := s / 2
		for _, d := range []float64{-1, 1} {
			stpDBrazier(m, c, cx+1.25, cx+d*0.55, 0.06)
		}
		m.SetMat(MatCrystal)
		m.Ellipsoid(v3(cx+0.7, cx, 0.9), v3(cx+0.7, cx, 1.15), 0.08, 6, hexc(0xff3020))
		m.SetMat(MatMetal)
		m.GlowDot(hexc(0xff3020), v3(cx+0.7, cx, 1.02), 0.1)
		m.Cylinder(cx+0.7, cx, 0.06+0.6*g, 0.84-0.6*g, 0.04, 6, c.Metal)
	case BWonder:
		cx := s / 2
		stpDCrane(m, c, 0.6, 7.4, 3.2, 1.8, -0.8)
		stpDCrane(m, c, 7.4, 0.6, 2.8, 1.6, 2.3)
		for i := 0; i < 3; i++ {
			stpDContainer(m, 6.6, 1.6+float64(i)*0.85, 0.05, 0.75, 0.35, 0.32, ct[i%4], true)
			stpDContainer(m, 6.6, 1.65+float64(i)*0.85, 0.37, 0.7, 0.33, 0.3, ct[(i+2)%4], true)
		}
		stpDFence(m, v3(7.75, 1.0, 0.05), v3(7.75, 7.0, 0.05), 0.5)
		for _, q := range [][2]float64{{1.0, 1.0}, {7.0, 7.0}, {1.0, 7.0}} {
			stpDSpot(m, c, q[0], q[1], 0.05, 1.4)
		}
		stpDScrapPile(m, 1.2, cx, 0.4, 15)
		stpDStack(m, c, cx+1.3, cx-1.3, 2.26, 2.0, 0.18)
	case BDefInf, BDefVeh, BDefAir:
		if s > 1 {
			stpDHazard(m, 0.12, 0.12, s-0.12, 0.2, 0.067)
			stpDScrapPile(m, s-0.25, s-0.25, 0.14, int(k))
		}
		stpDSpot(m, c, 0.15, s-0.15, 0.05, 0.5)
	case BTower:
		stpDSpot(m, c, 0.7, 0.3, 1.6+0.15*a, 0.1)
		stpDFence(m, v3(0.15, 0.85, 0.05), v3(0.85, 0.85, 0.05), 0.3)
	}
}

func stpDXBS(m *Mesh, k BKind, c *SFBCtx, s, g, a float64) {
	switch k {
	case BTownCenter:
		for i := 0; i < 3; i++ {
			w := (3.4 + (1.8-3.4)*float64(i)/2) / 2
			z := 0.06 + 0.4*g*float64(i+1)
			for _, q := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				in := 0.4 * g * 0.25
				stpDPinnacle(m, c, 2+q[0]*(w-in), 2+q[1]*(w-in), z, 0.32+0.04*float64(i), 0.06)
			}
		}
		for _, y := range []float64{1.2, 2.8} {
			stpDBanner(m, c, 3.62, y, 0.06+0.4*g*0.95, 0.12, 0.42)
		}
		in := math.Min(0.9*g*0.12, 1.0*0.12)
		stpDGothRoof(m, c, 2.6+in, 1.5+in, 3.6-in, 2.5-in, 0.06+0.9*g, 0.7)
		for _, d := range []float64{-1, 1} {
			stpDBrazier(m, c, 3.8, 2.0+d*0.7, 0.06)
		}
	case BHouse:
		in := math.Min(0.9*g*0.12, 1.3*0.12)
		stpDGothRoof(m, c, 0.35+in, 0.35+in, 1.65-in, 1.65-in, 0.06+0.9*g, 0.75)
		stpDBanner(m, c, 1.66, 0.62, 0.06+0.75*g, 0.09, 0.32)
	case BBarracks:
		in := math.Min(1.1*g*0.12, 2.15*0.12)
		stpDGothRoof(m, c, 0.35+in, 0.4+in, 2.5-in, 2.6-in, 0.06+1.1*g, 1.05)
		for _, y := range []float64{0.75, 2.25} {
			stpDButtress(m, c, v3(2.85, y, 0.05), v3(2.5-in*0.3, y, 0.06+0.85*g))
		}
		stpDBrazier(m, c, 2.8, 1.5-0.55, 0.06)
		stpDBrazier(m, c, 2.8, 1.5+0.55, 0.06)
	case BStable, BSiege:
		x1 := s - 0.5
		h := ternF(k == BSiege, 1.5, 1.25) * g
		in := math.Min(h*0.12, (s-0.6)*0.12)
		stpDGothRoof(m, c, 0.25+in, 0.3+in, x1-in, s-0.3-in, 0.06+h, ternF(k == BSiege, 1.3, 1.0))
		for _, y := range []float64{0.3 + in, s - 0.3 - in} {
			stpDButtress(m, c, v3(x1+0.35, y+ternF(y < s/2, -0.1, 0.1), 0.05), v3(x1-in*0.4, y, 0.06+h*0.75))
		}
		stpDBanner(m, c, x1-in*0.25+0.01, s/2, 0.06+h*0.92, 0.12, 0.3)
	case BAirbase:
		in := math.Min(1.0*g*0.12, 1.6*0.12)
		stpDGothRoof(m, c, 0.3+in, 0.3+in, 1.9-in, 2.6-in, 0.06+1.0*g, 0.95)
		for _, p := range [][2]float64{{2.9, 1.0}, {2.9, 2.9}} {
			for i := 0; i < 4; i++ {
				an := float64(i)*math.Pi/2 + math.Pi/4
				stpDPinnacle(m, c, p[0]+math.Cos(an)*0.82, p[1]+math.Sin(an)*0.82, 0.05, 0.4, 0.05)
			}
		}
	case BUniversity:
		in := math.Min(1.0*g*0.12, 1.7*0.12)
		for _, q := range [][2]float64{{0.3 + in, 0.3 + in}, {2.0 - in, 0.3 + in}, {2.0 - in, 2.0 - in}, {0.3 + in, 2.0 - in}} {
			stpDPinnacle(m, c, q[0], q[1], 0.06+1.0*g, 0.32, 0.06)
		}
		stpDBanner(m, c, 2.0-in*0.25+0.01, 1.15, 0.06+0.95*g, 0.1, 0.35)
	case BCastle:
		for _, q := range [][2]float64{{0.45, 0.45}, {s - 0.45, 0.45}, {s - 0.45, s - 0.45}, {0.45, s - 0.45}} {
			stpDPinnacle(m, c, q[0], q[1], 1.4*g+0.18, 0.5, 0.09)
		}
		for _, y := range []float64{1.2, 2.8} {
			stpDBanner(m, c, s-0.3-0.18*0.3+0.02, y, 0.06+0.95*g, 0.13, 0.45)
		}
		for _, d := range []float64{-1, 1} {
			stpDBrazier(m, c, s-0.12, s/2+d*0.5, 0.06)
			stpDButtress(m, c, v3(s-0.08, s/2+d*1.35, 0.05), v3(s-0.3-0.05, s/2+d*1.2, 0.06+0.75*g))
		}
	case BMonastery:
		cx := s / 2
		for i := 0; i < 6; i++ {
			an := float64(i)*math.Pi/3 + 0.3
			r := 1.15
			x, y := cx+math.Cos(an)*r, cx+math.Sin(an)*r
			h := 0.7 + 0.35*stpCH(i+20)
			m.LatheAxis(v3(x, y, 0.05), v3(math.Cos(an)*0.35, math.Sin(an)*0.35, 1).Norm(), h, [][2]float64{{0, 0.11}, {0.5, 0.07}, {1, 0.004}}, 5, c.Main.Mix(c.Sec, 0.3), false)
		}
		m.SetMat(MatCloth)
		for _, d := range []float64{-1, 1} {
			p := v3(cx+0.36, cx+d*0.22, 0.06+0.55*g+0.95)
			m.Face(c.Sec.Scale(0.85), p, p.Add(v3(0, d*0.2, 0)), p.Add(v3(0.3, d*0.3, -0.9)), p.Add(v3(0.3, d*0.05, -0.8)))
		}
		m.SetMat(MatMetal)
		m.Cylinder(cx+1.15, cx, 0.06, 0.03, 0.28, 10, hexc(0x1a2a1a))
		m.Glow(bsMagic.Scale(0.7), v3(cx+0.9, cx-0.22, 0.095), v3(cx+1.4, cx-0.22, 0.095), v3(cx+1.4, cx+0.22, 0.095), v3(cx+0.9, cx+0.22, 0.095))
		for _, d := range []float64{-1, 1} {
			p := v3(cx+1.25, cx+d*1.0, 0.05)
			m.Rod(p, p.Add(v3(0, 0, 0.7)), 0.02, 0.015, 4, hexc(0x4a3a30))
			m.Sphere(p.X, p.Y, p.Z+0.75, 0.06, 6, hexc(0xd8d0c0))
			m.GlowDot(bsMagic, p.Add(v3(0.05, 0, 0.76)), 0.015)
		}
	case BWonder:
		cx := s / 2
		for i := 0; i < 5; i++ {
			w := (6.4 + (2.0-6.4)*float64(i)/4) / 2
			z := 0.06 + 0.6*float64(i+1)
			in := 0.6 * 0.25
			for _, q := range [][2]float64{{1, -1}, {1, 1}, {-1, 1}, {-1, -1}} {
				stpDPinnacle(m, c, cx+q[0]*(w-in), cx+q[1]*(w-in), z, 0.5-0.05*float64(i), 0.09)
			}
		}
		for _, y := range []float64{cx - 1.6, cx + 1.6} {
			stpDBanner(m, c, cx+3.2-0.15+0.02, y, 0.55, 0.2, 0.5)
		}
		for i := 0; i < 3; i++ {
			for _, d := range []float64{-1, 1} {
				stpDBrazier(m, c, cx+3.5+float64(i)*0.0, cx+d*(0.6+0.2*float64(i)), 0.06)
			}
		}
		for i := 0; i < 4; i++ {
			stpDGothWin(m, c, 0, cx+3.2-0.15*1.3+0.003, cx-1.2+float64(i)*0.8, 0.85, 0.11, 0.35)
		}
	case BDefInf, BDefVeh, BDefAir:
		if s > 1 {
			for _, q := range [][2]float64{{0.15, 0.15}, {s - 0.15, s - 0.15}} {
				stpDPinnacle(m, c, q[0], q[1], 0.06, 0.45, 0.06)
			}
		}
	case BTower:
		stpDBanner(m, c, 0.66, 0.5, 1.2, 0.08, 0.3)
	}
}

func stpDXAmb(m *Mesh, k BKind, c *SFBCtx, s, g, a float64) {
	switch k {
	case BTownCenter:
		stpDEggs(m, c, 3.55, 0.5, 4)
		stpDSpire(m, c, stpDG, 3.4, 3.3, 0.06, 0.22, 1.2+0.15*a)
		stpDSpire(m, c, stpDG, 0.55, 0.6, 0.06, 0.2, 1.0+0.1*a)
	case BHouse:
		stpDEggs(m, c, 1.65, 0.4, 2)
	case BBarracks:
		stpDSpire(m, c, stpDG, 0.4, 2.6, 0.06, 0.18, 1.1+0.1*a)
		stpDEggs(m, c, 2.75, 0.3, 3)
	case BNursery:
		for i := 0; i < 3; i++ {
			an := float64(i)*2*math.Pi/3 + 0.6
			p := v3(s/2+math.Cos(an)*0.7, s/2+math.Sin(an)*0.7, 0.06)
			m.SetMat(MatRock)
			m.Lathe(p.X, p.Y, p.Z, 0.9, [][2]float64{{0, 0.1}, {0.8, 0.07}, {1, 0.09}}, 6, c.Main.Scale(1.05), true)
			m.SetMat(MatMetal)
			m.Rod(p.Add(v3(0, 0, 0.6)), v3(s/2, s/2, 0.3), 0.01, 0.01, 3, c.Metal)
		}
		stpDEggs(m, c, 0.5, 0.5, 4)
	case BAirbase, BUniversity:
		stpDEggs(m, c, s-0.5, 0.4, 3)
	case BDefInf, BDefVeh, BDefAir:
		if s > 1 {
			stpDSpire(m, c, stpDG, 0.3, 0.3, 0.06, 0.13, 0.7+0.1*a)
			stpDEggs(m, c, s-0.3, s-0.3, 2)
		}
	}
}
