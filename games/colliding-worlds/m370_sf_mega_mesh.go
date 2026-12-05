package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
)

func megaMesh(p *Planet, o megaObj) *Mesh {
	m := NewMesh()
	m.ZBuf = true
	seed := int64(o.K)*1000003 + int64(o.FP)*7919 + int64(o.V)*131 + int64(o.H)*17
	if o.Big {
		seed += 55
	}
	r := rand.New(rand.NewSource(seed))
	switch o.K {
	case mkTree:
		megaWorldTree(m, o, r)
	case mkTemple:
		m.Edges = true
		megaTemple(m, o, r)
	case mkSoridas:
		m.Edges = true
		soridasTemple(m, o, r)
	case mkOrvane:
		m.Edges = true
		orvaneTemple(m, o)
	case mkRuin:
		m.Edges = true
		megaRuin(m, p, o, r)
	case mkMount:
		megaMountain(m, p, o, r)
	default:
		skirmishLandmarkMesh(m, o)
	}

	m.Transform(func(q V3) V3 {
		if q.Z < 0 && o.K != mkWolfKeep { // 겨울 늑대 요새의 비탈길·다리는 언덕 아래 해자까지 내려간다
			q.Z = 0
		}
		return q
	})
	return m
}

func megaBlob(m *Mesh, c V3, rx, h float64, n int, col RGB) {
	prof := [][2]float64{{0, 0}, {0.12, rx * 0.62}, {0.32, rx * 0.95}, {0.55, rx}, {0.78, rx * 0.8}, {0.93, rx * 0.42}, {1, 0}}
	m.Lathe(c.X, c.Y, c.Z-h/2, h, prof, n, col, false)
}

func megaWorldTree(m *Mesh, o megaObj, r *rand.Rand) {
	s := float64(o.FP) / 8
	bark := hexc(0x5e544e)
	barkD := hexc(0x3c3632)
	barkL := hexc(0x7c7066)
	moss := hexc(0x3c5a48)
	leaves := []RGB{hexc(0x1b4250), hexc(0x225465), hexc(0x2a6274), hexc(0x183a48), hexc(0x1e4a62)}
	leafHi := hexc(0x3a7c86)
	glowBlue := hexc(0x8ad4ff)
	lantern := hexc(0xdcff70)
	rot := r.Float64() * 2 * math.Pi

	zSplit := 3.1 * s
	zb := 7.4 * s
	rc := 0.66 * float64(o.FP)
	nLimb := 5
	if o.Big {
		nLimb = 6
		zSplit, zb = 2.9*s, 6.8*s
	}

	m.SetMat(MatBark)
	nr := 7
	if o.Big {
		nr = 9
	}
	for i := 0; i < nr; i++ {
		a := rot + (float64(i)+0.3*r.Float64())/float64(nr)*2*math.Pi
		L := (2.6 + 0.6*r.Float64()) * s
		bend := (r.Float64() - 0.5) * 0.5
		dir := func(t, rr, z float64) V3 {
			aa := a + bend*t
			return v3(math.Cos(aa)*rr, math.Sin(aa)*rr, z)
		}
		path := Spline([]V3{dir(0, 0.45*s, 2.6*s), dir(0.3, 1.15*s, 1.25*s), dir(0.65, 1.85*s, 0.45*s), dir(1, L, 0.06*s)}, 5)
		m.SweepF(path, v3(0, 0, 1), func(k int, t float64) [][2]float64 {
			w := (0.46 - 0.32*t) * s
			h := (1.2*math.Pow(1-t, 1.2) + 0.12) * s
			return secCirc(w, h, 8)
		}, ternRGB(i%3 == 0, barkD, bark), true)
	}

	{
		const nz, na = 12, 20
		ring := func(k int) []V3 {
			z := zSplit * 1.08 * float64(k) / nz
			R := s * (0.95 + 0.7*math.Exp(-z/(0.85*s)))
			out := make([]V3, na)
			for j := 0; j < na; j++ {
				th := float64(j) / na * 2 * math.Pi
				lob := 1 + 0.15*math.Cos(6*th+rot+0.55*z/s) + 0.05*math.Cos(13*th+z/s)
				out[j] = v3(math.Cos(th)*R*lob, math.Sin(th)*R*lob, z)
			}
			return out
		}
		prev := ring(0)
		for k := 1; k <= nz; k++ {
			cur := ring(k)
			for j := 0; j < na; j++ {
				q := (j + 1) % na
				col := bark
				if (j+k)%5 == 0 {
					col = barkL
				} else if j%4 == 1 {
					col = barkD
				}
				if k <= 2 && j%3 == 0 {
					col = moss
				}
				m.Face(col, prev[j], prev[q], cur[q], cur[j])
			}
			prev = cur
		}
	}

	var tips []V3
	for i := 0; i < nLimb; i++ {
		a := rot + 0.4 + (float64(i)+0.25*r.Float64())/float64(nLimb)*2*math.Pi
		reach := rc * (0.68 + 0.12*r.Float64())
		tw := (r.Float64() - 0.5) * 0.9
		at := func(t, rr, z float64) V3 {
			aa := a + tw*t
			return v3(math.Cos(aa)*rr, math.Sin(aa)*rr, z)
		}
		path := Spline([]V3{at(0, 0.2*s, zSplit-0.7*s), at(0.3, 1.05*s, zSplit+0.9*s), at(0.6, reach*0.55, zb-1.7*s), at(1, reach, zb+0.1*s)}, 6)
		m.TubePath(path, 0.62*s, 0.15*s, 10, ternRGB(i%2 == 0, bark, barkL))
		tips = append(tips, path[len(path)-1])

		mid := path[len(path)*3/5]
		for k := -1; k <= 1; k += 2 {
			b := a + float64(k)*(0.55+0.2*r.Float64())
			end := v3(math.Cos(b)*reach*0.92, math.Sin(b)*reach*0.92, zb+0.45*s)
			mid2 := lerp3(mid, end, 0.5).Add(v3(0, 0, 0.25*s))
			m.TubePath(Spline([]V3{mid, mid2, end}, 3), 0.2*s, 0.06*s, 6, barkD)
			tips = append(tips, end)
		}
	}

	m.SetMat(MatLeaf)
	m.Lathe(0, 0, zb+0.1*s, 0.65*s, [][2]float64{{0, rc * 0.62}, {0.3, rc * 0.86}, {0.7, rc * 0.78}, {1, 0}}, 18, hexc(0x132a36), false)
	m.SetMat(MatFlat)
	for i := 0; i < 9; i++ {
		a := rot + float64(i)/9*2*math.Pi + 0.2
		c := v3(math.Cos(a)*rc*0.78, math.Sin(a)*rc*0.78, zb+0.45*s)
		megaBlob(m, c, 0.42*s, 0.4*s, 7, glowBlue)
		m.cur.F[len(m.cur.F)-1].Glow = true
		for f := len(m.cur.F) - 7*6; f < len(m.cur.F); f++ {
			if f >= 0 {
				m.cur.F[f].Glow = true
			}
		}
	}

	m.SetMat(MatLeaf)
	type ringSpec struct {
		n              int
		rad, z, rx, hf float64
		hi             bool
	}
	rings := []ringSpec{
		{22, 0.97, zb + 0.0*s, 0.75, 0.5, false},
		{18, 0.82, zb + 0.4*s, 1.0, 0.55, false},
		{14, 0.62, zb + 0.75*s, 1.1, 0.6, true},
		{10, 0.4, zb + 1.0*s, 1.15, 0.62, false},
		{5, 0.17, zb + 1.15*s, 1.1, 0.62, true},
	}
	if o.Big {
		rings[0].n, rings[1].n, rings[2].n, rings[3].n, rings[4].n = 28, 23, 18, 12, 5
	}
	for ri, rs := range rings {
		off := r.Float64() * 2 * math.Pi
		for i := 0; i < rs.n; i++ {
			a := off + (float64(i)+0.35*r.Float64())/float64(rs.n)*2*math.Pi
			rad := rc * rs.rad * (0.94 + 0.12*r.Float64())
			c := v3(math.Cos(a)*rad, math.Sin(a)*rad, rs.z+(r.Float64()-0.5)*0.45*s)
			rx := rs.rx * s * (0.85 + 0.3*r.Float64())
			col := leaves[(i+ri)%len(leaves)]
			if rs.hi && i%2 == 0 {
				col = leafHi
			}
			megaBlob(m, c, rx, rx*rs.hf, 9, col)
		}
	}

	m.SetMat(MatFlat)
	nl := 14
	if o.Big {
		nl = 22
	}
	for i := 0; i < nl; i++ {
		a := rot + (float64(i)+0.5*r.Float64())/float64(nl)*2*math.Pi
		rad := rc * (0.55 + 0.4*r.Float64())
		top := v3(math.Cos(a)*rad, math.Sin(a)*rad, zb+0.1*s)
		drop := (0.5 + 0.9*r.Float64()) * s
		bot := top.Add(v3(0, 0, -drop))
		m.Tube(top, bot, 0.025*s, 4, hexc(0x24342c))
		m.GlowDot(lantern, bot.Add(v3(0, 0, -0.06*s)), 0.12*s)
	}
	for _, t := range tips {
		m.GlowDot(lantern, t.Add(v3(0, 0, -0.12*s)), 0.07*s)
	}

	ns := 16
	if o.Big {
		ns = 26
	}
	for i := 0; i < ns; i++ {
		a := rot + (float64(i)+0.6*r.Float64())/float64(ns)*2*math.Pi
		rad := rc * (0.72 + 0.27*r.Float64())
		z := zb + 0.55*s*(1-(rad/rc-0.72)/0.27) + 0.25*s
		m.GlowDot(ternRGB(i%3 == 0, glowBlue, lantern), v3(math.Cos(a)*rad, math.Sin(a)*rad, z), 0.12*s)
	}
	for i := 0; i < 8; i++ {
		a := rot + float64(i)*2.4
		z := zSplit * (0.35 + 0.08*float64(i))
		R := s * (0.85 + 0.62*math.Exp(-z/(0.75*s)))
		m.GlowDot(lantern, v3(math.Cos(a)*R, math.Sin(a)*R, z), 0.09*s)
	}
}

func megaTemple(m *Mesh, o megaObj, r *rand.Rand) {
	s := float64(o.FP) / 8
	half := float64(o.FP) / 2 * 0.97
	stone := hexc(0x2c2432)
	stoneL := hexc(0x463a50)
	stoneD := hexc(0x1a141e)
	trim := hexc(0x5c4a66)
	glow := hexc(0xc46cff)
	glow2 := hexc(0xff5ad2)
	tiers := 5
	if o.Big {
		tiers = 7
	}
	topHalf := half * 0.3
	th := 0.62 * s
	W := WorldFrame()
	m.SetMat(MatCut)
	z := 0.0
	hs := make([]float64, tiers+1)
	for i := 0; i < tiers; i++ {
		h := half - (half-topHalf)*float64(i)/float64(tiers-1)
		hs[i] = h
		m.BevelBox(W.At(0, 0, z+th/2), h, h, th/2, 0.05*s, stone, stoneL)

		m.BevelBox(W.At(0, 0, z+th-0.05*s), h+0.06*s, h+0.06*s, 0.06*s, 0.02*s, trim, trim.Scale(1.15))

		m.SetMat(MatFlat)
		zz := z + th*0.55
		for k := -3; k <= 3; k++ {
			if (k+i)%3 == 0 {
				continue
			}
			u0 := float64(k)/3.5*h - 0.12*h
			u1 := u0 + 0.18*h
			e := 0.012 * s
			m.Glow(glow, v3(h+e, u0, zz), v3(h+e, u1, zz), v3(h+e, u1, zz+0.07*s), v3(h+e, u0, zz+0.07*s))
			m.Glow(glow, v3(u0, h+e, zz), v3(u1, h+e, zz), v3(u1, h+e, zz+0.07*s), v3(u0, h+e, zz+0.07*s))
		}
		m.SetMat(MatCut)
		z += th
	}
	H := z

	stairs := []Frame{W}
	if o.Big {
		stairs = append(stairs, W.Yaw(math.Pi/2))
	}
	for _, F := range stairs {
		w := float64(o.FP) * 0.11
		x0 := half + 0.7*s
		x1 := topHalf * 0.9
		n := int(H / (0.16 * s))
		var prof [][2]float64
		prof = append(prof, [2]float64{x1 - 0.6*s, 0}, [2]float64{x0, 0})
		for k := 0; k < n; k++ {
			fx := x0 - (x0-x1)*float64(k)/float64(n)
			fz := H * float64(k+1) / float64(n)
			fx2 := x0 - (x0-x1)*float64(k+1)/float64(n)
			prof = append(prof, [2]float64{fx, fz}, [2]float64{fx2, fz})
		}
		prof = append(prof, [2]float64{x1 - 0.6*s, H})
		m.Extrude(F, prof, -w, w, 0, stoneL, stone)

		for _, side := range []float64{-1, 1} {
			y0, y1 := side*w, side*(w+0.22*s)
			if side < 0 {
				y0, y1 = y1, y0
			}
			bal := [][2]float64{{x0 + 0.15*s, 0}, {x0 + 0.15*s, 0.45 * s}, {x1, H + 0.3*s}, {x1 - 0.5*s, H + 0.3*s}, {x1 - 0.5*s, H - 0.2*s}}
			m.Extrude(F, bal, y0, y1, 0.03*s, stoneD, trim)
			m.SetMat(MatFlat)
			yc := (y0 + y1) / 2
			for k := 0; k < 6; k++ {
				t0, t1 := float64(k)/6+0.03, float64(k)/6+0.11
				p0 := F.P(x0+0.15*s+(x1-x0-0.15*s)*t0, yc, 0.45*s+(H-0.15*s)*t0+0.02*s)
				p1 := F.P(x0+0.15*s+(x1-x0-0.15*s)*t1, yc, 0.45*s+(H-0.15*s)*t1+0.02*s)
				d := F.Y.Mul(0.05 * s)
				m.Glow(glow2, p0.Sub(d), p1.Sub(d), p1.Add(d), p0.Add(d))
			}
			m.SetMat(MatCut)

			{
				gp := F.P(x0-0.05*s, side*(w+1.3*s), 0)
				m.BevelBox(W.At(gp.X, gp.Y, 0.18*s), 0.42*s, 0.42*s, 0.18*s, 0.04*s, stoneD, trim)
				m.Lathe(gp.X, gp.Y, 0.36*s, 1.55*s, [][2]float64{{0, 0.36 * s}, {0.35, 0.27 * s}, {0.75, 0.22 * s}, {0.9, 0.25 * s}, {1, 0.17 * s}}, 10, stone, false)
				hd := v3(gp.X, gp.Y, 2.1*s)
				m.Lathe(hd.X, hd.Y, 1.85*s, 0.62*s, [][2]float64{{0, 0.24 * s}, {0.5, 0.2 * s}, {1, 0}}, 9, stoneD, false)
				fx := F.X
				m.SetMat(MatFlat)
				for _, e := range []float64{-1, 1} {
					m.GlowDot(glow2, hd.Add(fx.Mul(0.2*s)).Add(F.Y.Mul(e*0.07*s)).Add(v3(0, 0, -0.02*s)), 0.05*s)
				}
				qs := hd.Add(fx.Mul(0.3 * s))
				m.Glow(glow, qs.Add(v3(0, 0, -0.45*s)).Add(F.Y.Mul(-0.03*s)), qs.Add(v3(0, 0, -0.45*s)).Add(F.Y.Mul(0.03*s)), qs.Add(v3(0, 0, -1.95*s)).Add(F.Y.Mul(0.03*s)), qs.Add(v3(0, 0, -1.95*s)).Add(F.Y.Mul(-0.03*s)))
				m.SetMat(MatCut)
				m.BevelBox(W.At(qs.X, qs.Y, qs.Z-0.42*s), 0.05*s, 0.2*s, 0.04*s, 0.01*s, trim, stoneL)
			}

			bp := F.P(x0+0.35*s, side*(w+0.55*s), 0)
			m.Lathe(bp.X, bp.Y, 0, 0.5*s, [][2]float64{{0, 0.16 * s}, {0.6, 0.1 * s}, {0.8, 0.22 * s}, {1, 0.26 * s}}, 8, stoneD, true)
			m.SetMat(MatFlat)
			m.Lathe(bp.X, bp.Y, 0.5*s, 0.45*s, [][2]float64{{0, 0.2 * s}, {0.5, 0.13 * s}, {1, 0}}, 7, glow2, false)
			for f := len(m.cur.F) - 7*2; f < len(m.cur.F); f++ {
				m.cur.F[f].Glow = true
			}
			m.SetMat(MatCut)
		}
	}

	sh := topHalf * 0.72
	m.BevelBox(W.At(0, 0, H+0.55*s), sh, sh, 0.55*s, 0.04*s, stoneD, stone)
	for _, F := range stairs {
		for _, side := range []float64{-1, 1} {
			for k := 0; k < 2; k++ {
				py := side * (0.25*sh + float64(k)*0.45*sh)
				m.BevelBox(F.At(sh+0.12*s, py, H+0.6*s), 0.1*s, 0.1*s, 0.6*s, 0.03*s, stoneL, trim)
			}
		}
		m.SetMat(MatFlat)
		d0, d1 := F.P(sh+0.01*s, -0.22*sh, H), F.P(sh+0.01*s, 0.22*sh, H)
		m.Glow(glow, d0, d1, d1.Add(v3(0, 0, 0.85*s)), d0.Add(v3(0, 0, 0.85*s)))
		m.SetMat(MatCut)
	}
	m.BevelBox(W.At(0, 0, H+1.2*s), sh+0.2*s, sh+0.2*s, 0.1*s, 0.03*s, trim, stoneL)
	m.Pyramid(-sh*0.7, -sh*0.7, sh*0.7, sh*0.7, H+1.3*s, 0.7*s, stone)

	m.SetMat(MatFlat)
	cz := H + 2.5*s
	cr := 0.32 * s
	if o.Big {
		cz, cr = H+3.0*s, 0.55*s
	}
	tipT, tipB := v3(0, 0, cz+cr*1.9), v3(0, 0, cz-cr*1.6)
	for k := 0; k < 4; k++ {
		a0, a1 := float64(k)*math.Pi/2+0.4, float64(k+1)*math.Pi/2+0.4
		p0, p1 := v3(math.Cos(a0)*cr, math.Sin(a0)*cr, cz), v3(math.Cos(a1)*cr, math.Sin(a1)*cr, cz)
		m.Glow(ternRGB(k%2 == 0, glow, glow.Scale(0.75)), tipT, p0, p1)
		m.Glow(ternRGB(k%2 == 0, glow.Scale(0.8), glow2), tipB, p1, p0)
	}
	if o.Big {
		m.SetMat(MatMetal)
		m.Torus(v3(0, 0, cz), v3(0.25, 0.1, 1), cr*2.6, 0.07*s, 20, 5, hexc(0x3a2a44))
	}

	m.SetMat(MatCut)
	corners := [][2]float64{{1, 1}, {1, -1}, {-1, 1}}
	if o.Big {
		corners = append(corners, [2]float64{-1, -1})
	}
	for _, c := range corners {
		ox, oy := c[0]*(half+0.15*s), c[1]*(half+0.15*s)
		if !o.Big && c[0] < 0 && c[1] < 0 {
			continue
		}
		h := (2.6 + 0.6*r.Float64()) * s
		if o.Big {
			h = 3.4 * s
		}
		b0, b1 := 0.3*s, 0.18*s
		F := W.At(ox, oy, 0).Pitch(math.Pi / 2)
		sq := func(w float64) [][2]float64 { return [][2]float64{{-w, -w}, {w, -w}, {w, w}, {-w, w}} }
		m.BevelBox(W.At(ox, oy, 0.15*s), b0+0.12*s, b0+0.12*s, 0.15*s, 0.03*s, stone, trim)
		m.LoftF(F, []float64{0.3 * s, h}, [][][2]float64{sq(b0), sq(b1)}, stoneD, false)
		m.Pyramid(ox-b1, oy-b1, ox+b1, oy+b1, h, 0.35*s, trim)
		m.SetMat(MatFlat)
		for k := 0; k < 5; k++ {
			zz := 0.6*s + float64(k)*(h-0.9*s)/5
			e := b0 - (b0-b1)*(zz-0.3*s)/(h-0.3*s) + 0.01*s
			m.Glow(glow, v3(ox+e, oy-0.06*s, zz), v3(ox+e, oy+0.06*s, zz), v3(ox+e, oy+0.06*s, zz+0.22*s), v3(ox+e, oy-0.06*s, zz+0.22*s))
			m.Glow(glow, v3(ox-0.06*s, oy+e, zz), v3(ox+0.06*s, oy+e, zz), v3(ox+0.06*s, oy+e, zz+0.22*s), v3(ox-0.06*s, oy+e, zz+0.22*s))
		}
		m.SetMat(MatCut)
	}
}

func megaRuin(m *Mesh, p *Planet, o megaObj, r *rand.Rand) {
	s := float64(o.FP) / 5
	sand := hexc(0xc4ac84)
	sandD := hexc(0x9a8462)
	sandL := hexc(0xdcc8a0)
	marble := hexc(0xd6cec0)
	if p != nil {
		base := p.Pal[TSand][0]
		sand = sand.Mix(base, 0.35)
		sandD = sandD.Mix(p.Pal[TSand][1], 0.3)
	}
	W := WorldFrame()
	R := float64(o.FP) / 2 * 0.85
	rubble := func(cnt int, rad, size float64) {
		m.SetMat(MatStone)
		for i := 0; i < cnt; i++ {
			a := r.Float64() * 2 * math.Pi
			d := rad * math.Sqrt(r.Float64())
			sz := size * (0.5 + r.Float64())
			f := W.At(math.Cos(a)*d, math.Sin(a)*d, sz*0.35).Yaw(r.Float64() * 3).Roll((r.Float64() - 0.5) * 0.6)
			m.BevelBox(f, sz, sz*(0.6+0.5*r.Float64()), sz*0.45, sz*0.15, ternRGB(i%3 == 0, sandD, sand), sandL)
		}
	}
	switch o.V % 4 {
	case 0:
		tr := R * 0.42
		h := float64(o.FP) * (0.75 + 0.2*r.Float64())
		m.SetMat(MatCut)
		const na = 10
		for j := 0; j < na; j++ {
			a0, a1 := float64(j)/na*2*math.Pi, float64(j+1)/na*2*math.Pi
			hh := h * (0.55 + 0.45*math.Abs(math.Sin(float64(j)*1.7+float64(o.V))))
			if j%na == 3 {
				hh *= 0.5
			}
			p0, p1 := v3(math.Cos(a0)*tr, math.Sin(a0)*tr, 0), v3(math.Cos(a1)*tr, math.Sin(a1)*tr, 0)
			q0, q1 := v3(math.Cos(a0)*tr*0.78, math.Sin(a0)*tr*0.78, 0), v3(math.Cos(a1)*tr*0.78, math.Sin(a1)*tr*0.78, 0)
			up := v3(0, 0, hh)
			col := ternRGB(j%2 == 0, sand, sandD.Mix(sand, 0.5))
			m.Face(col, p0, p1, p1.Add(up), p0.Add(up))
			m.Face(sandD, q1, q0, q0.Add(up), q1.Add(up))
			m.Face(sandL, p0.Add(up), p1.Add(up), q1.Add(up), q0.Add(up))

			m.SetMat(MatFlat)
			for k := 1; float64(k)*1.3*s < hh-0.6*s; k++ {
				if (j+k)%3 != 0 {
					continue
				}
				mid := lerp3(p0, p1, 0.5)
				nrm := v3(math.Cos((a0+a1)/2), math.Sin((a0+a1)/2), 0).Mul(0.01)
				zz := float64(k) * 1.3 * s
				d := p1.Sub(p0).Mul(0.2)
				m.Face(hexc(0x241c14), mid.Sub(d).Add(nrm).Add(v3(0, 0, zz)), mid.Add(d).Add(nrm).Add(v3(0, 0, zz)), mid.Add(d).Add(nrm).Add(v3(0, 0, zz+0.5*s)), mid.Add(nrm).Add(v3(0, 0, zz+0.62*s)), mid.Sub(d).Add(nrm).Add(v3(0, 0, zz+0.5*s)))
			}
			m.SetMat(MatCut)
		}

		a := r.Float64() * 2 * math.Pi
		dir := v3(math.Cos(a), math.Sin(a), 0)
		for k := 0; k < 3; k++ {
			c0 := dir.Mul(tr + 0.4*s + float64(k)*1.05*tr)
			c1 := c0.Add(dir.Mul(0.9 * tr))
			m.Rod(c0.Add(v3(0, 0, tr*0.7)), c1.Add(v3(0, 0, tr*0.7)), tr*0.7, tr*0.7, 10, ternRGB(k%2 == 0, sand, sandD))
		}
		rubble(16, R*1.05, 0.22*s)
		rubble(14, R*1.15, 0.09*s)
	case 1:
		m.SetMat(MatMarble)
		if o.V >= 4 {
			ph := 0.6 * s
			m.BevelBox(W.At(0, 0, ph/2), R*0.62, R*0.42, ph/2, 0.06*s, sandD, sand)
			for _, side := range []float64{-1, 1} {
				hip := v3(0, side*R*0.18, ph+2.6*s)
				knee := v3(0.15*s, side*R*0.2, ph+1.4*s)
				ank := v3(0, side*R*0.2, ph+0.35*s)
				m.Rod(ank.Add(v3(0, 0, -0.35*s)), knee, 0.42*s, 0.5*s, 10, marble)
				m.Rod(knee, hip.Add(v3(0, 0, (r.Float64()-0.5)*0.6*s)), 0.52*s, 0.6*s, 10, marble.Scale(0.95))
				m.BevelBox(W.At(0.35*s, side*R*0.2, ph+0.17*s), 0.7*s, 0.32*s, 0.17*s, 0.06*s, marble.Scale(0.9), marble)
			}
		}

		hc := v3(-R*0.25, R*0.2, 0.95*s)
		if o.V >= 4 {
			hc = v3(R*0.55, -R*0.55, 0.85*s)
		}
		hr := 1.0 * s

		m.Ellipsoid(hc.Add(v3(-hr*1.2, 0, 0)), hc.Add(v3(hr*1.2, 0, 0)), hr, 14, marble)
		hollow := marble.Scale(0.42)
		for _, e := range []float64{-1, 1} {
			ec := hc.Add(v3(hr*0.12, e*0.42*hr, hr*0.74))
			m.Ellipsoid(ec.Add(v3(-0.2*hr, 0, 0)), ec.Add(v3(0.2*hr, 0, 0)), 0.2*hr, 8, hollow)
			m.Ellipsoid(ec.Add(v3(-0.06*hr, 0, 0.06*hr)), ec.Add(v3(0.06*hr, 0, 0.06*hr)), 0.1*hr, 6, marble.Scale(0.9))
		}
		m.BevelBox(W.At(hc.X-0.18*hr, hc.Y, hc.Z+hr*0.88), 0.12*hr, 0.68*hr, 0.1*hr, 0.04*hr, marble.Scale(0.95), marble)
		m.BevelBox(W.At(hc.X+0.42*hr, hc.Y, hc.Z+hr*0.9), 0.32*hr, 0.12*hr, 0.12*hr, 0.05*hr, marble.Scale(0.9), marble)
		m.BevelBox(W.At(hc.X+0.9*hr, hc.Y, hc.Z+hr*0.64), 0.06*hr, 0.32*hr, 0.05*hr, 0.02*hr, hollow, hollow)

		m.SetMat(MatMetal)
		m.Torus(hc.Add(v3(-0.5*hr, 0, 0)), v3(1, 0, 0), hr*0.93, 0.09*hr, 16, 5, hexc(0xb08a3a))
		m.SetMat(MatCut)
		m.Rod(hc.Add(v3(1.0*hr, 0, -0.35*hr)), hc.Add(v3(1.45*hr, 0, -0.45*hr)), 0.48*hr, 0.5*hr, 10, sandD)

		m.SetMat(MatMarble)
		a := r.Float64() * 2 * math.Pi
		a0 := v3(math.Cos(a)*R*0.15, math.Sin(a)*R*0.15, 0.45*s)
		a1 := a0.Add(v3(math.Cos(a+0.6)*R*0.75, math.Sin(a+0.6)*R*0.75, 0.05*s))
		m.Rod(a0, a1, 0.45*s, 0.38*s, 10, marble.Scale(0.96))
		m.BevelBox(W.At(a1.X, a1.Y, 0.35*s).Yaw(a), 0.45*s, 0.35*s, 0.3*s, 0.12*s, marble.Scale(0.9), marble)
		rubble(14, R*1.05, 0.2*s)
		rubble(14, R*1.15, 0.09*s)
	case 2:
		a := math.Pi/4 + (r.Float64()-0.5)*0.3
		dir := v3(math.Cos(a), math.Sin(a), 0)
		side := v3(-dir.Y, dir.X, 0)
		L := R * 1.0
		m.SetMat(MatCut)
		F := WorldFrame().At(0, 0, 0.2*s).Yaw(a)
		m.BevelBox(F, L, 0.9*s, 0.2*s, 0.05*s, sandD, sand)
		nc := 4 + int(o.FP)/2
		hcol := 2.8 * s
		var tops []V3
		for k := 0; k < nc; k++ {
			t := -L*0.88 + 2*L*0.88*float64(k)/float64(nc-1)
			for _, sd := range []float64{-0.45, 0.45} {
				if sd > 0 && o.FP < 5 {
					continue
				}
				b := dir.Mul(t).Add(side.Mul(sd * s)).Add(v3(0, 0, 0.4*s))
				h := hcol
				if (k*7+int(sd*10)+int(o.V))%3 == 0 {
					h = hcol * (0.25 + 0.4*r.Float64())
				}
				prof := [][2]float64{{0, 0.3 * s}, {0.05, 0.26 * s}, {1, 0.22 * s}}
				m.SetMat(MatMarble)
				m.Lathe(b.X, b.Y, b.Z, h, prof, 10, ternRGB(k%2 == 0, marble, marble.Scale(0.93)), true)
				if h == hcol {
					m.SetMat(MatCut)
					m.BevelBox(WorldFrame().At(b.X, b.Y, b.Z+h+0.1*s).Yaw(a), 0.32*s, 0.32*s, 0.1*s, 0.03*s, sand, sandL)
					tops = append(tops, b.Add(v3(0, 0, h+0.2*s)))
				}
			}
		}

		m.SetMat(MatCut)
		for k := 0; k+1 < len(tops); k++ {
			d := tops[k+1].Sub(tops[k])
			if d.Len() < 2.4*s && d.Len() > 0.5*s {
				c := lerp3(tops[k], tops[k+1], 0.5)
				m.BevelBox(WorldFrame().At(c.X, c.Y, c.Z+0.18*s).Yaw(math.Atan2(d.Y, d.X)), d.Len()/2+0.3*s, 0.3*s, 0.18*s, 0.04*s, sand, sandL)
				k++
			}
		}

		m.SetMat(MatMarble)
		for k := 0; k < 3; k++ {
			c := side.Mul((1.6 + 0.4*float64(k)) * s).Add(dir.Mul((r.Float64() - 0.5) * L))
			b := r.Float64() * math.Pi
			d := v3(math.Cos(b), math.Sin(b), 0).Mul(0.45 * s)
			m.Rod(c.Sub(d).Add(v3(0, 0, 0.26*s)), c.Add(d).Add(v3(0, 0, 0.26*s)), 0.26*s, 0.26*s, 10, marble.Scale(0.9))
		}
		rubble(12, R*1.05, 0.16*s)
		rubble(14, R*1.15, 0.08*s)
	default:
		m.SetMat(MatCut)
		bw := R * 0.8
		wallH := float64(o.FP) * 0.62
		th := 0.35 * s
		walls := [][4]float64{{-bw, -bw, bw, -bw}, {-bw, -bw, -bw, bw}, {-bw, bw, bw * 0.2, bw}, {bw, -bw, bw, -bw * 0.1}}
		for wi, w := range walls {
			ax, ay, bx, by := w[0], w[1], w[2], w[3]
			L := math.Hypot(bx-ax, by-ay)
			ns := int(L/(0.55*s)) + 1
			ang := math.Atan2(by-ay, bx-ax)
			for k := 0; k < ns; k++ {
				t := (float64(k) + 0.5) / float64(ns)
				hh := wallH * (0.45 + 0.55*math.Abs(math.Sin(float64(k)*0.9+float64(wi)*2.1+float64(o.V))))
				if wi >= 2 {
					hh *= 0.7
				}
				cx, cy := ax+(bx-ax)*t, ay+(by-ay)*t
				f := WorldFrame().At(cx, cy, hh/2).Yaw(ang)
				col := ternRGB((k+wi)%2 == 0, sand, sand.Mix(sandD, 0.4))

				if k%3 == 1 && hh > 2.2*s {
					m.BevelBox(WorldFrame().At(cx, cy, 0.5*s).Yaw(ang), L/float64(ns)/2, th, 0.5*s, 0.02*s, col, sandL)
					m.BevelBox(WorldFrame().At(cx, cy, (1.9*s+hh)/2).Yaw(ang), L/float64(ns)/2, th, (hh-1.9*s)/2, 0.02*s, col, sandL)
					continue
				}
				m.BevelBox(f, L/float64(ns)/2, th, hh/2, 0.02*s, col, sandL)
			}
		}

		m.SetMat(MatCut)
		dr := bw * 0.55
		prof := [][2]float64{}
		for i := 0; i <= 5; i++ {
			a := float64(i) / 5 * math.Pi / 2
			prof = append(prof, [2]float64{math.Sin(a), dr * math.Cos(a)})
		}
		m.Lathe(-bw*0.35, -bw*0.35, wallH*0.55, dr*0.9, prof, 12, sandL.Scale(0.95), false)
		m.Cylinder(-bw*0.35, -bw*0.35, 0, wallH*0.55, dr*0.95, 12, sandD)
		rubble(20, R*1.05, 0.24*s)
		rubble(16, R*1.15, 0.09*s)
	}
}

func megaMountain(m *Mesh, p *Planet, o megaObj, r *rand.Rand) {
	R := float64(o.FP) / 2 * 0.98
	Hp := float64(o.FP) * (0.55 + 0.12*float64(o.H))
	rock := hexc(0x6a645c)
	rockD := hexc(0x4a4540)
	snow := hexc(0xeef2f6)
	snowLine := 0.72
	seoul := p != nil && p.Key == "p_kolari"
	if p != nil {
		d := p.Pal[TDirt][1]
		rock = rock.Mix(d, 0.45).Scale(0.92)
		rockD = rockD.Mix(d, 0.35).Scale(0.75)
		switch {
		case seoul:

			rock, rockD = hexc(0x928b79), hexc(0x5c5e52)
			Hp *= .70
			snowLine = 2
		case p.Biome == bSnow || p.Key == "p_foburor" || p.Key == "p_nusolov" || p.Key == "e_ice":
			snowLine = 0.38
		case p.Key == "p_zefogi" || p.Key == "p_lemutol" || p.Key == "p_pebivo":
			snowLine = 2
		}
	}
	if o.H < 2 && snowLine > 0.5 {
		snowLine = 2
	}

	const K, N = 12, 30
	type peak struct{ x, y, h, rad, ph float64 }
	cx, cy := (r.Float64()-0.5)*R*0.25, (r.Float64()-0.5)*R*0.25
	pks := []peak{{cx, cy, Hp, R * 0.95, r.Float64() * 6}}
	for i, n := 0, 2+r.Intn(2); i < n; i++ {
		a := r.Float64() * 2 * math.Pi
		d := R * (0.38 + 0.2*r.Float64())
		pks = append(pks, peak{cx + math.Cos(a)*d, cy + math.Sin(a)*d, Hp * (0.6 + 0.25*r.Float64()), R * (0.5 + 0.15*r.Float64()), r.Float64() * 6})
	}
	nr := 3 + r.Intn(2)
	jit := make([]float64, (K+1)*N)
	for i := range jit {
		jit[i] = r.Float64() - 0.5
	}
	height := func(x, y float64) float64 {
		z := 0.0
		for _, pk := range pks {
			dx, dy := x-pk.x, y-pk.y
			u := math.Hypot(dx, dy) / pk.rad
			if u >= 1 {
				continue
			}
			th := math.Atan2(dy, dx)
			ridge := math.Pow(math.Max(0, math.Cos(float64(nr)*th+pk.ph)), 4)
			f := math.Pow(1-u, 1.15) * (1 + 0.6*ridge*u*(1-u)*4)
			z = math.Max(z, pk.h*f)
		}
		return z
	}
	vert := func(k, j int) V3 {
		t := float64(k) / K
		th := float64(j)/N*2*math.Pi + jit[k*N+j]*0.1
		rr := R * t * (1 + 0.07*jit[(k*N+j+7)%len(jit)])
		x := math.Cos(th)*rr + cx*(1-t)
		y := math.Sin(th)*rr + cy*(1-t)
		if k == K {
			return v3(x, y, 0)
		}
		z := height(x, y)
		z += jit[(k*N+j+3)%len(jit)] * Hp * 0.06 * (1 - t)
		z *= math.Min(1, (1-t)/0.12)
		return v3(x, y, math.Max(0, z))
	}
	m.SetMat(MatRock)
	colOf := func(pts ...V3) RGB {
		c := centroid(pts)
		n := faceNormal(pts)
		hf := c.Z / Hp
		col := rock
		if n.Z < 0.55 {
			col = rockD.Mix(rock, n.Z/0.55)
		}

		if int(c.Z/(0.45))%3 == 0 {
			col = col.Scale(0.93)
		}
		if hf < 0.14 {
			col = col.Mix(rock.Scale(1.25), 0.35*(1-hf/0.14))
		}
		if seoul {

			limit := .60 + .12*math.Sin(4*c.X/R+1.7*c.Y/R) - .07*math.Cos(5*c.Y/R)
			cover := clamp01((limit-hf)*3.3) * clamp01((n.Z-.17)*1.75)
			col = col.Mix(hexc(0x465c3d), cover*.9)
		}
		if hf > snowLine || hf > snowLine-0.12 && n.Z > 0.6 {
			col = snow.Mix(col, 0.1*(1-n.Z))
		}
		return col
	}
	top := v3(cx, cy, height(cx, cy)*1.02)
	for j := 0; j < N; j++ {
		q := (j + 1) % N
		a, b := vert(1, j), vert(1, q)
		m.Face(colOf(top, a, b), top, a, b)
	}
	for k := 1; k < K; k++ {
		for j := 0; j < N; j++ {
			q := (j + 1) % N
			a, b, c, d := vert(k, j), vert(k, q), vert(k+1, q), vert(k+1, j)
			m.Face(colOf(a, d, c), a, d, c)
			m.Face(colOf(a, c, b), a, c, b)
		}
	}

	m.SetMat(MatRock)
	for i := 0; i < 5+int(o.FP)/2; i++ {
		a := r.Float64() * 2 * math.Pi
		t := 0.22 + 0.55*r.Float64()
		x, y := cx+math.Cos(a)*R*t, cy+math.Sin(a)*R*t
		z := height(x, y)
		if z < Hp*0.12 {
			continue
		}
		sz := (0.35 + 0.35*r.Float64()) * math.Sqrt(float64(o.FP)) * 0.22
		f := WorldFrame().At(x, y, z-sz*0.45).Yaw(a + (r.Float64()-0.5)*0.8).Pitch(-0.35 - 0.4*r.Float64())
		col := rockD
		if z/Hp > snowLine+0.05 {
			col = rockD.Mix(snow, 0.25)
		}
		m.BevelBox(f, sz*1.3, sz*0.8, sz*0.55, sz*0.12, col, rock)
	}

	m.SetMat(MatRock)
	for i := 0; i < 5+int(o.FP)/2; i++ {
		a := r.Float64() * 2 * math.Pi
		d := R * (0.85 + 0.2*r.Float64())
		sz := (0.25 + 0.3*r.Float64()) * math.Sqrt(float64(o.FP)) * 0.45
		f := WorldFrame().At(math.Cos(a)*d, math.Sin(a)*d, sz*0.4).Yaw(r.Float64() * 3).Pitch((r.Float64() - 0.5) * 0.5)
		m.BevelBox(f, sz, sz*0.8, sz*0.6, sz*0.25, rockD, rock)
	}
	if seoul {
		seoulWoodedSlopes(m, R, Hp, height, r)
	}
}

func megaSheetCells() []*Sprite {
	S := 0.5
	if v, err := strconv.ParseFloat(os.Getenv("SHEET_SCALE"), 64); err == nil {
		S = v
	}
	only := os.Getenv("SHEET_ONLY")
	type it struct {
		pl string
		o  megaObj
	}
	var list []it
	if only == "" || only == "tree" {
		list = append(list, it{"e_zikikar", megaObj{FP: 8, K: mkTree, V: 1}}, it{"e_zikikar", megaObj{FP: 9, K: mkTree, V: 2}}, it{"e_zikikar", megaObj{FP: 14, K: mkTree, Big: true}})
	}
	if only == "" || only == "temple" {
		list = append(list, it{"e_senike", megaObj{FP: 7, K: mkTemple, V: 1}}, it{"e_senike", megaObj{FP: 8, K: mkTemple, V: 2}}, it{"e_senike", megaObj{FP: 12, K: mkTemple, Big: true}})
	}
	if only == "" || only == "orvane" {
		list = append(list, it{"p_pebivo", orvaneTempleObj(144, true)}, it{"p_pebivo", orvaneTempleObj(144, false)})
	}
	if only == "soridas" {
		list = append(list, it{"p_rulezim", megaObj{FP: int8(soridasTempleSpan(144)), K: mkSoridas, Big: true}})
	}
	if only == "" || only == "ruin" {
		for v := 0; v < 8; v++ {
			list = append(list, it{"e_ruins", megaObj{FP: int8(4 + v%3), K: mkRuin, V: int8(v)}})
		}
	}
	if only == "" || only == "mount" {
		list = append(list, it{"p_makura", megaObj{FP: 6, K: mkMount, V: 1, H: 1}}, it{"p_makura", megaObj{FP: 9, K: mkMount, V: 2, H: 3}},
			it{"p_foburor", megaObj{FP: 8, K: mkMount, V: 0, H: 2}}, it{"p_zefogi", megaObj{FP: 8, K: mkMount, V: 3, H: 2}})
	}
	var out []*Sprite
	for _, x := range list {
		p := sfPlanetByKey[x.pl]
		m := megaMesh(p, x.o)
		nf := 0
		for _, pt := range m.Parts {
			nf += len(pt.F)
		}
		fmt.Printf("MEGA %s k%d fp%d v%d h%d big=%v faces=%d\n", x.pl, x.o.K, x.o.FP, x.o.V, x.o.H, x.o.Big, nf)
		out = append(out, RenderMesh(m, S, false, 0.3))
	}
	return out
}
