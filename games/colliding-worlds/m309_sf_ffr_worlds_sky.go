package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type qhmSky struct {
	Top, Hor   RGB
	Ring       bool
	Giant      bool
	Sun        RGB
	SunX, SunY float64
	Inner      bool
	Galaxy     bool
	Petal      bool
	Ship       bool
	Wreck      bool
	Cloud      RGB
	City       bool
}

var qhmSkies = map[string]qhmSky{
	"p_desebeb": {Top: hexc(0x5a7aa8), Hor: hexc(0xe8c890), Ship: true, Cloud: hexc(0xf0e0c8), Sun: hexc(0xffe0a0), SunX: 0.3, SunY: 0.12},
	"p_mumivig": {Top: hexc(0x2a6ec8), Hor: hexc(0xb8e4f0), Cloud: hexc(0xffffff), Sun: hexc(0xfff4d0), SunX: 0.28, SunY: 0.3, City: true},
	"p_fadode":  {Top: hexc(0x6a94aa), Hor: hexc(0x9cbcb8), Inner: true, Sun: hexc(0xfff2c8), SunX: 0.08, SunY: 0.32},
	"p_zefogi":  {Top: hexc(0x1e2c58), Hor: hexc(0xe0b080), Galaxy: true, Petal: true},
	"p_bonume":  {Top: hexc(0x3a70c0), Hor: hexc(0xc4e0f0), Ring: true, Giant: true, Cloud: hexc(0xffffff)},
	"p_rekemod": {Top: hexc(0x30282a), Hor: hexc(0x9a8a50), Wreck: true, Petal: true},
}

type qhmTris struct {
	vs []ebiten.Vertex
	is []uint16
}

func (t *qhmTris) v(x, y float64, c RGB, a float64) uint16 {
	t.vs = append(t.vs, ebiten.Vertex{DstX: float32(x), DstY: float32(y), SrcX: 1.5, SrcY: 1.5,
		ColorR: float32(clamp01(c.R)), ColorG: float32(clamp01(c.G)), ColorB: float32(clamp01(c.B)), ColorA: float32(clamp01(a))})
	return uint16(len(t.vs) - 1)
}

func (t *qhmTris) tri(a, b, c uint16)     { t.is = append(t.is, a, b, c) }
func (t *qhmTris) quad(a, b, c, d uint16) { t.is = append(t.is, a, b, c, a, c, d) }

func (t *qhmTris) disc(cx, cy, rx, ry, rot float64, c0 RGB, a0 float64, c1 RGB, a1 float64, n int) {
	ci := t.v(cx, cy, c0, a0)
	s, co := math.Sincos(rot)
	var prev uint16
	for i := 0; i <= n; i++ {
		a := 2 * math.Pi * float64(i) / float64(n)
		x, y := math.Cos(a)*rx, math.Sin(a)*ry
		k := t.v(cx+x*co-y*s, cy+x*s+y*co, c1, a1)
		if i > 0 {
			t.tri(ci, prev, k)
		}
		prev = k
	}
}

func (t *qhmTris) draw(dst *ebiten.Image, blend ebiten.Blend) {
	if len(t.is) > 0 {
		dst.DrawTriangles(t.vs, t.is, qhmWhite(), &ebiten.DrawTrianglesOptions{Blend: blend})
	}
	t.vs, t.is = t.vs[:0], t.is[:0]
}

var (
	qhmWhiteImg *ebiten.Image
	qhmSkyBuf   *ebiten.Image
	qhmSkyT     qhmTris
)

func qhmWhite() *ebiten.Image {
	if qhmWhiteImg == nil {
		img := ebiten.NewImage(3, 3)
		img.Fill(color.White)
		qhmWhiteImg = img.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
	}
	return qhmWhiteImg
}

func qhmNoise(x, y float64, seed int) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	h := func(i, j float64) float64 { return fxHash(int(i)+1000, int(j)+1000, seed) }
	a, b := h(x0, y0), h(x0+1, y0)
	c, d := h(x0, y0+1), h(x0+1, y0+1)
	return a + (b-a)*fx + (c-a)*fy + (a-b-c+d)*fx*fy
}

func qhmSmooth(e0, e1, x float64) float64 {
	t := clamp01((x - e0) / (e1 - e0))
	return t * t * (3 - 2*t)
}

func (r *Renderer) drawPlanetSky(dst *ebiten.Image, g *Game) {
	p := curPlanet
	if p == nil || g == nil || g.Map == nil {
		return
	}
	sk, ok := qhmSkies[p.Key]
	if !ok {
		return
	}
	X0, Y0, W, H := float64(r.OX), float64(r.OY), float64(r.W), float64(r.H)
	tx, ty := r.ToScreen(0, 0, 0)
	rx, ry := r.ToScreen(float64(g.Map.W), 0, 0)
	lx, ly := r.ToScreen(0, float64(g.Map.H), 0)
	tx, ty, rx, ry, lx, ly = tx-X0, ty-Y0, rx-X0, ry-Y0, lx-X0, ly-Y0

	hor := func(x float64) float64 {
		switch {
		case x <= lx:
			return ly
		case x <= tx:
			return ly + (ty-ly)*(x-lx)/math.Max(tx-lx, 1)
		case x <= rx:
			return ty + (ry-ty)*(x-tx)/math.Max(rx-tx, 1)
		}
		return ry
	}
	if hor(0) <= 0 && hor(W) <= 0 {
		return
	}
	if qhmSkyBuf == nil || qhmSkyBuf.Bounds().Dx() != r.W || qhmSkyBuf.Bounds().Dy() != r.H {
		if qhmSkyBuf != nil {
			qhmSkyBuf.Deallocate()
		}
		qhmSkyBuf = ebiten.NewImage(r.W, r.H)
	}
	b := qhmSkyBuf
	b.Clear()
	t := &qhmSkyT
	S := H
	ax := W/2 + (tx-W/2)*0.4
	hz := ty
	skyCol := func(y float64) RGB {
		f := clamp01((hz - y) / (S * 0.95))
		return sk.Hor.Mix(sk.Top, math.Pow(f, 0.75))
	}

	const rows = 16
	var prevL, prevR uint16
	for k := 0; k <= rows; k++ {
		y := -2 + (H+4)*float64(k)/rows
		c := skyCol(y)
		l, rr := t.v(-2, y, c, 1), t.v(W+2, y, c, 1)
		if k > 0 {
			t.quad(prevL, prevR, rr, l)
		}
		prevL, prevR = l, rr
	}
	t.draw(b, ebiten.BlendSourceOver)

	if sk.Inner {
		qhmSkyInner(t, ax, hz, W, H, S, skyCol)
	}
	if sk.Galaxy {
		gx := ax + W*0.22
		qhmSkyGalaxy(t, gx, hor(gx)-S*0.27, S)
	}
	if sk.Giant {
		gx := ax - W*0.3
		qhmSkyGiant(t, gx, hor(gx)-S*0.2, S*0.13, skyCol)
	}
	if sk.Sun != (RGB{}) {
		sx := ax + W*sk.SunX
		sy := hor(sx) - S*sk.SunY
		t.disc(sx, sy, S*0.26, S*0.26, 0, sk.Sun, 0.5, sk.Sun, 0, 32)
		t.disc(sx, sy, S*0.05, S*0.05, 0, hexc(0xffffff), 1, sk.Sun, 1, 24)
	}
	t.draw(b, ebiten.BlendSourceOver)
	if sk.Ring {
		qhmSkyRing(t, ax, hz, W, S, skyCol)
	}
	if sk.Petal {
		qhmSkyPetal(t, ax-W*0.44, hor(ax-W*0.44), ax-W*0.16, hor(ax-W*0.16)-S*0.5, S*0.09, -1, skyCol, 0.35)
		qhmSkyPetal(t, ax+W*0.5, hor(ax+W*0.5), ax+W*0.3, hor(ax+W*0.3)-S*0.36, S*0.065, 1, skyCol, 0.55)
	}
	if sk.Ship {
		sx := ax - W*0.14
		qhmSkyShip(t, sx, hor(sx)-S*0.24, S*0.36, skyCol)
	}
	if p.Key == "p_paribuz" {
		v17FujiSky(t, ax-W*.08, hor(ax-W*.08), S, skyCol)
	}
	if sk.Cloud != (RGB{}) {
		for i := 0; i < 6; i++ {
			cx := ax + W*(-0.6+0.25*float64(i)) + W*0.1*fxHash(i, 3, 5)
			cy := hor(cx) - S*(0.05+0.07*float64(i%3)+0.04*fxHash(i, 4, 5))
			t.disc(cx, cy, W*(0.16+0.1*fxHash(i, 5, 5)), S*(0.012+0.012*fxHash(i, 6, 5)), 0, sk.Cloud, 0.4, sk.Cloud, 0, 20)
		}
	}
	t.draw(b, ebiten.BlendSourceOver)

	const cols = 24
	var pb, pt uint16
	for i := 0; i <= cols; i++ {
		x := -2 + (W+4)*float64(i)/cols
		y := hor(x)
		bb, tt := t.v(x, y+2, sk.Hor, 0.75), t.v(x, y-S*0.3, sk.Hor, 0)
		if i > 0 {
			t.quad(pb, bb, tt, pt)
		}
		pb, pt = bb, tt
	}
	t.draw(b, ebiten.BlendSourceOver)
	if sk.City {
		cx := ax + W*0.24
		qhmSkyCity(t, cx, hor(cx), S, skyCol)
		t.draw(b, ebiten.BlendSourceOver)
	}
	if sk.Wreck {
		qhmSkyWreck(t, ax+W*0.12, hor(ax+W*0.12), S, skyCol)
		t.draw(b, ebiten.BlendSourceOver)
	}

	const big = 4000.0
	z := RGB{}
	A, L, T, R := t.v(lx-big, ly, z, 1), t.v(lx, ly, z, 1), t.v(tx, ty, z, 1), t.v(rx, ry, z, 1)
	Bv, RB, Rb, Lb, AB := t.v(rx+big, ry, z, 1), t.v(rx+big, ry+big, z, 1), t.v(rx, ry+big, z, 1), t.v(lx, ly+big, z, 1), t.v(lx-big, ly+big, z, 1)
	t.quad(A, L, Lb, AB)
	t.tri(T, R, Rb)
	t.tri(T, Rb, Lb)
	t.tri(T, Lb, L)
	t.quad(R, Bv, RB, Rb)
	t.draw(b, ebiten.BlendClear)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(X0, Y0)
	dst.DrawImage(b, op)
}

func qhmSkyRing(t *qhmTris, ax, hz, W, S float64, skyCol func(float64) RGB) {
	cx, cy := ax+W*0.02, hz+S*0.3
	Rx, Ry := W*0.4, S*0.95
	s0 := 0.3 / 0.95
	rim, rimDk := hexc(0xd8dce0), hexc(0x6e7680)
	ocean, green, tan, cloud := hexc(0x2e62b0), hexc(0x4a8a3c), hexc(0xb89a62), hexc(0xf4f6f8)
	const n = 140
	var pv [6]uint16
	for i := 0; i <= n; i++ {
		th := -0.25 + (math.Pi+0.5)*float64(i)/n
		sn, cs := math.Sin(th), math.Cos(th)
		px, py := cx+Rx*cs, cy-Ry*sn
		nx, ny := cs/Rx, -sn/Ry
		l := math.Hypot(nx, ny)
		nx, ny = nx/l, ny/l
		up := clamp01((sn - s0) / (1 - s0))
		w := S * (0.095*(1-up) + 0.018*up)
		u := float64(i) * 0.11
		n1, n2, n3 := qhmNoise(u, 1.3, 11), qhmNoise(u*1.7, 4.1, 12), qhmNoise(u*2.3, 7.7, 13)
		land := ocean.Mix(green, qhmSmooth(0.35, 0.6, n1))
		land = land.Mix(tan, qhmSmooth(0.55, 0.85, n2)*0.6)
		land = land.Mix(cloud, qhmSmooth(0.5, 0.85, n3)*0.75)
		hc := skyCol(py)
		haze := 0.08 + 0.32*(1-qhmSmooth(0, 0.5, up))
		lc, rc, dc := land.Mix(hc, haze), rim.Mix(hc, haze*0.8), rimDk.Mix(hc, haze*0.8)
		offs := [6]float64{0.5, 0.36, 0.34, -0.36, -0.38, -0.5}
		cc := [6]RGB{rc, rc.Scale(0.92), lc.Scale(1.05), lc.Scale(0.85), dc, dc.Scale(0.9)}
		var cur [6]uint16
		for k := 0; k < 6; k++ {
			cur[k] = t.v(px+nx*w*offs[k], py+ny*w*offs[k], cc[k], 1)
		}
		if i > 0 {
			for k := 0; k < 5; k++ {
				t.quad(pv[k], cur[k], cur[k+1], pv[k+1])
			}
		}
		pv = cur
	}
}

func qhmSkyGiant(t *qhmTris, gx, gy, gr float64, skyCol func(float64) RGB) {
	c1, c2 := hexc(0xd0b496), hexc(0x9a7c8c)
	const strips, cols = 28, 8
	var prev [cols + 1]uint16
	for k := 0; k <= strips; k++ {
		lat := -1 + 2*float64(k)/strips
		y := gy + lat*gr
		hc := gr * math.Sqrt(math.Max(0, 1-lat*lat))
		band := c1.Mix(c2, 0.5+0.5*math.Sin(lat*9+0.7*math.Sin(lat*23)))
		var cur [cols + 1]uint16
		for j := 0; j <= cols; j++ {
			xn := -1 + 2*float64(j)/cols
			x := gx + xn*hc
			sh := 0.18 + 0.82*qhmSmooth(-0.8, 0.5, xn*0.85-lat*0.35)
			c := band.Scale(sh).Mix(skyCol(y), 0.28)
			cur[j] = t.v(x, y, c, 1)
		}
		if k > 0 {
			for j := 0; j < cols; j++ {
				t.quad(prev[j], prev[j+1], cur[j+1], cur[j])
			}
		}
		prev = cur
	}
}

func qhmSkyInner(t *qhmTris, ax, hz, W, H, S float64, skyCol func(float64) RGB) {
	teal, silver, sea, dark := hexc(0x3e8a64), hexc(0xa8b2ba), hexc(0x2e5e8e), hexc(0x24503c)
	const cols, rows = 30, 14
	top := hz - S*1.1
	var prev [cols + 1]uint16
	for k := 0; k <= rows; k++ {
		y0 := math.Max(hz, H) + 10
		y := y0 - (y0-top)*float64(k)/rows
		up := clamp01((hz - y) / (S * 1.1))
		var cur [cols + 1]uint16
		for j := 0; j <= cols; j++ {
			x := -W*0.1 + W*1.2*float64(j)/cols
			u, v := (x-ax)/S*6, (hz-y)/S*14
			n1, n2 := qhmNoise(u, v, 21), qhmNoise(u*1.9, v*1.9, 22)
			land := sea.Mix(teal, qhmSmooth(0.35, 0.6, n1)).Mix(dark, qhmSmooth(0.6, 0.85, n2)*0.5)
			land = land.Mix(silver, qhmSmooth(0.7, 0.9, qhmNoise(u*3.1, v*3.1, 23))*0.7)
			f := 0.62*math.Pow(1-up, 1.1) + 0.12
			cur[j] = t.v(x, y, skyCol(y).Mix(land, f), 1)
		}
		if k > 0 {
			for j := 0; j < cols; j++ {
				t.quad(prev[j], prev[j+1], cur[j+1], cur[j])
			}
		}
		prev = cur
	}

	for i := 0; i < 3; i++ {
		y0 := hz - S*(0.12+0.16*float64(i))
		a := 0.18 - 0.05*float64(i)
		var pb, pt uint16
		for j := 0; j <= 16; j++ {
			x := -W*0.1 + W*1.2*float64(j)/16
			yy := y0 + S*0.06*math.Sin((x-ax)/W*3+float64(i))
			bb, tt := t.v(x, yy+1.2, qhmGlowC, a), t.v(x, yy-1.2, qhmGlowC, a)
			if j > 0 {
				t.quad(pb, bb, tt, pt)
			}
			pb, pt = bb, tt
		}
	}
}

func qhmSkyGalaxy(t *qhmTris, cx, cy, S float64) {
	rot := -0.28
	t.disc(cx, cy, S*0.46, S*0.13, rot, hexc(0xb8c4ff), 0.22, hexc(0xb8c4ff), 0, 36)
	t.disc(cx, cy, S*0.3, S*0.085, rot, hexc(0xdcdcff), 0.35, hexc(0xdcdcff), 0, 30)
	s, c := math.Sincos(rot)
	for arm := 0; arm < 2; arm++ {
		for i := 0; i < 26; i++ {
			f := float64(i) / 26
			a := float64(arm)*math.Pi + f*4.2
			rr := S * (0.05 + 0.36*f)
			x, y := math.Cos(a)*rr, math.Sin(a)*rr*0.28
			px, py := cx+x*c-y*s, cy+x*s+y*c
			sz := S * (0.012 + 0.012*(1-f))
			t.disc(px, py, sz*1.6, sz, rot, hexc(0xe8ecff), 0.5*(1-f*0.6), hexc(0xc8d0ff), 0, 8)
		}
	}
	t.disc(cx, cy, S*0.08, S*0.04, rot, hexc(0xfff4d8), 0.95, hexc(0xffe8c0), 0, 24)
}

func qhmSkyPetal(t *qhmTris, bx, by, tx, ty, w0, side float64, skyCol func(float64) RGB, haze float64) {
	body, edge := hexc(0x4a5a70), hexc(0x9aaabe)
	cx, cy := bx+(tx-bx)*0.1-side*w0*1.5, ty+(by-ty)*0.25
	const n = 30
	var pa, pb, pc uint16
	for i := 0; i <= n; i++ {
		f := float64(i) / n
		g := 1 - f
		x := g*g*bx + 2*g*f*cx + f*f*tx
		y := g*g*by + 2*g*f*cy + f*f*ty
		if i == 0 {
			y += w0 * 6
		}
		dx := 2*g*(cx-bx) + 2*f*(tx-cx)
		dy := 2*g*(cy-by) + 2*f*(ty-cy)
		l := math.Hypot(dx, dy)
		nx, ny := -dy/l, dx/l
		w := w0 * math.Pow(1-f, 0.8)
		hc := skyCol(y)
		a := t.v(x-nx*w, y-ny*w, body.Mix(hc, haze), 1)
		b := t.v(x+nx*w*0.6, y+ny*w*0.6, body.Scale(1.15).Mix(hc, haze), 1)
		c := t.v(x+nx*w, y+ny*w, edge.Mix(hc, haze), 1)
		if i > 0 {
			t.quad(pa, a, b, pb)
			t.quad(pb, b, c, pc)
		}
		pa, pb, pc = a, b, c
	}
	for i := 1; i < 6; i++ {
		f := float64(i) / 6.5
		g := 1 - f
		x := g*g*bx + 2*g*f*cx + f*f*tx
		y := g*g*by + 2*g*f*cy + f*f*ty
		t.disc(x, y, w0*0.12, w0*0.12, 0, qhmGlowC, 0.8*(1-haze*0.6), qhmGlowC, 0, 8)
	}
}

func qhmSkyShip(t *qhmTris, cx, cy, L float64, skyCol func(float64) RGB) {
	hull := hexc(0x5a4a72).Mix(skyCol(cy), 0.45)
	top := hull.Scale(1.25)
	const n = 24
	var pt, pb uint16
	for i := 0; i <= n; i++ {
		f := float64(i) / n
		x := cx - L/2 + L*f
		h := L * 0.075 * math.Pow(math.Sin(math.Pi*math.Pow(f, 0.65)), 0.8) * (0.55 + 0.6*(1-f))
		low := h * (0.9 + 0.5*math.Exp(-math.Pow((f-0.3)/0.12, 2)))
		a, b := t.v(x, cy-h, top, 1), t.v(x, cy+low, hull, 1)
		if i > 0 {
			t.quad(pt, a, b, pb)
		}
		pt, pb = a, b
	}
	for i := 0; i < 5; i++ {
		x := cx - L*0.35 + L*0.16*float64(i)
		t.disc(x, cy, L*0.008, L*0.008, 0, qhmSiveG, 0.9, qhmSiveG, 0, 6)
	}
}

func qhmSkyWreck(t *qhmTris, cx, by, S float64, skyCol func(float64) RGB) {
	body := hexc(0x3a3040).Mix(skyCol(by-S*0.15), 0.42)
	rx, ry := S*0.27, S*0.2
	ctr := t.v(cx, by+S*0.3, body, 1)
	const n = 24
	var prev uint16
	for i := 0; i <= n; i++ {
		a := math.Pi * float64(i) / n
		rr := 1 - 0.18*fxHash(i, 7, 3)
		if i > 13 && i < 19 {
			rr *= 0.62
		}
		x, y := cx-math.Cos(a)*rx*rr, by-math.Sin(a)*ry*rr
		if i == 0 || i == n {
			y += S * 0.3
		}
		k := t.v(x, y, body.Scale(1+0.15*math.Sin(a)), 1)
		if i > 0 {
			t.tri(ctr, prev, k)
		}
		prev = k
	}
	for _, sp := range [][3]float64{{-0.2, 0.42, -0.25}, {0.05, 0.36, 0.15}, {0.26, 0.3, 0.4}} {
		bx := cx + sp[0]*S
		h := sp[1] * S
		tx := bx + math.Sin(sp[2])*h
		a, b2 := t.v(bx-S*0.02, by, body, 1), t.v(bx+S*0.02, by, body, 1)
		tip := t.v(tx, by-h*math.Cos(sp[2]), body.Scale(1.2), 1)
		t.tri(a, b2, tip)
		t.disc(bx+(tx-bx)*0.5, by-h*0.45, S*0.008, S*0.008, 0, hexc(0xc080ff), 0.8, hexc(0xc080ff), 0, 6)
	}
}

func qhmSkyCity(t *qhmTris, cx, by, S float64, skyCol func(float64) RGB) {
	for i := 0; i < 11; i++ {
		x := cx + S*(-0.42+0.085*float64(i)) + S*0.03*fxHash(i, 2, 9)
		bw := S * (0.025 + 0.025*fxHash(i, 3, 9))
		h := S * (0.06 + 0.17*fxHash(i, 4, 9)*(1-math.Abs(float64(i)-5)/7))
		hc := skyCol(by - h)
		wall := hexc(0xdce2e6).Mix(hc, 0.45)
		side := hexc(0xa8b4bc).Mix(hc, 0.45)
		a, b := t.v(x-bw, by+S*0.2, wall, 1), t.v(x, by+S*0.2, wall, 1)
		c, d := t.v(x, by-h, wall, 1), t.v(x-bw, by-h, wall, 1)
		t.quad(a, b, c, d)
		e, f := t.v(x+bw*0.5, by+S*0.2, side, 1), t.v(x+bw*0.5, by-h+bw*0.25, side, 1)
		t.quad(b, e, f, c)
		band := hexc(0x3a6a9a).Mix(hc, 0.4)
		yb := by - h*0.85
		g1, g2 := t.v(x-bw, yb, band, 1), t.v(x, yb, band, 1)
		g3, g4 := t.v(x, yb-S*0.006, band, 1), t.v(x-bw, yb-S*0.006, band, 1)
		t.quad(g1, g2, g3, g4)
	}
}
