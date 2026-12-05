package main

import (
	"hash/fnv"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	xgTS  = 256
	xgW   = xgTS*3 + xgTS/2*3
	xgH   = xgTS * 2
	xgPer = 6.0
)

var xgState struct {
	key  string
	img  *ebiten.Image
	done chan []byte
	rift float32
}

func xteGround() (*ebiten.Image, float32) {
	p := curPlanet
	if p == nil || xteOld {
		return nil, 0
	}
	if xgState.key != p.Key {
		xgState.key = p.Key
		fx := curPlanetFX()
		xgState.rift = 0.18
		if fx.Detail == dtDeck {
			xgState.rift = 0
		}
		ch := make(chan []byte, 1)
		xgState.done = ch
		if shotPath != "" {
			ch <- xgBuild(p, fx)
		} else {
			go func() { ch <- xgBuild(p, fx) }()
		}
	}
	if xgState.done != nil {
		select {
		case pix := <-xgState.done:
			xgState.done = nil
			if xgState.img == nil {
				xgState.img = ebiten.NewImage(xgW, xgH)
			}
			xgState.img.WritePixels(pix)
		default:
			return nil, 0
		}
	}
	return xgState.img, xgState.rift
}

type xgB struct {
	n int
	c []float32
}

func newXgB(n int) *xgB {
	b := &xgB{n: n, c: make([]float32, n*n*3)}
	for i := range b.c {
		b.c[i] = 1
	}
	return b
}

func (b *xgB) at(x, y int) int {
	x = ((x % b.n) + b.n) % b.n
	y = ((y % b.n) + b.n) % b.n
	return (y*b.n + x) * 3
}

func (b *xgB) mul(x, y int, m [3]float64, a float64) {
	i := b.at(x, y)
	for k := 0; k < 3; k++ {
		b.c[i+k] *= float32(1 + a*(m[k]-1))
	}
}

func (b *xgB) mix(x, y int, m [3]float64, a float64) {
	i := b.at(x, y)
	for k := 0; k < 3; k++ {
		b.c[i+k] += float32(a) * (float32(m[k]) - b.c[i+k])
	}
}

func (b *xgB) disc(cx, cy, r float64, m [3]float64, a float64, multiply bool) {
	for y := int(math.Floor(cy - r - 1)); y <= int(math.Ceil(cy+r+1)); y++ {
		for x := int(math.Floor(cx - r - 1)); x <= int(math.Ceil(cx+r+1)); x++ {
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			sive := math.Max(0, math.Min(1, r-d+0.5))
			if sive <= 0 {
				continue
			}
			if multiply {
				b.mul(x, y, m, a*sive)
			} else {
				b.mix(x, y, m, a*sive)
			}
		}
	}
}

func (b *xgB) ellipse(cx, cy, rx, ry, ang float64, m [3]float64, a float64) {
	s, c := math.Sincos(ang)
	R := math.Max(rx, ry)
	for y := int(math.Floor(cy - R - 1)); y <= int(math.Ceil(cy+R+1)); y++ {
		for x := int(math.Floor(cx - R - 1)); x <= int(math.Ceil(cx+R+1)); x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			u, v := (dx*c+dy*s)/rx, (-dx*s+dy*c)/ry
			d := math.Sqrt(u*u + v*v)
			sive := math.Max(0, math.Min(1, (1-d)*math.Min(rx, ry)+0.5))
			if sive > 0 {
				b.mix(x, y, m, a*sive)
			}
		}
	}
}

func (b *xgB) line(x0, y0, x1, y1, w float64, m0, m1 [3]float64, a float64) {
	L := math.Hypot(x1-x0, y1-y0)
	n := int(L*2) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		m := [3]float64{m0[0] + (m1[0]-m0[0])*t, m0[1] + (m1[1]-m0[1])*t, m0[2] + (m1[2]-m0[2])*t}
		x, y := x0+(x1-x0)*t, y0+(y1-y0)*t
		xi, yi := int(math.Floor(x)), int(math.Floor(y))
		fx, fy := x-float64(xi), y-float64(yi)
		aa := a * math.Min(1, w) * 0.6
		b.mix(xi, yi, m, aa*(1-fx)*(1-fy)*1.6)
		b.mix(xi+1, yi, m, aa*fx*(1-fy)*1.6)
		b.mix(xi, yi+1, m, aa*(1-fx)*fy*1.6)
		b.mix(xi+1, yi+1, m, aa*fx*fy*1.6)
	}
}

func (b *xgB) pebble(cx, cy, r, tone float64, tint [3]float64) {
	b.disc(cx+r*0.45, cy+r*0.2, r*1.05, [3]float64{0.72, 0.72, 0.76}, 0.55, true)
	body := [3]float64{tone * tint[0], tone * tint[1], tone * tint[2]}
	b.disc(cx, cy, r, body, 0.92, false)
	hi := [3]float64{body[0] * 1.2, body[1] * 1.2, body[2] * 1.18}
	b.disc(cx-r*0.32, cy-r*0.15, r*0.5, hi, 0.7, false)
}

func (b *xgB) fill(f func(x, y int) [3]float64) {
	for y := 0; y < b.n; y++ {
		for x := 0; x < b.n; x++ {
			m := f(x, y)
			i := (y*b.n + x) * 3
			for k := 0; k < 3; k++ {
				b.c[i+k] *= float32(m[k])
			}
		}
	}
}

func xgVoronoi(r *rand.Rand, n, g int) func(x, y float64) (int, float64, float64) {
	pts := make([][2]float64, g*g)
	cs := float64(n) / float64(g)
	for j := 0; j < g; j++ {
		for i := 0; i < g; i++ {
			pts[j*g+i] = [2]float64{(float64(i) + 0.15 + 0.7*r.Float64()) * cs, (float64(j) + 0.15 + 0.7*r.Float64()) * cs}
		}
	}
	return func(x, y float64) (int, float64, float64) {
		ci, cj := int(math.Floor(x/cs)), int(math.Floor(y/cs))
		best, d1, d2 := 0, 1e9, 1e9
		for dj := -1; dj <= 1; dj++ {
			for di := -1; di <= 1; di++ {
				ii, jj := ci+di, cj+dj
				wi, wj := ((ii%g)+g)%g, ((jj%g)+g)%g
				p := pts[wj*g+wi]
				px := p[0] + float64(ii-wi)*cs
				py := p[1] + float64(jj-wj)*cs
				d := math.Hypot(x-px, y-py)
				if d < d1 {
					d2 = d1
					d1, best = d, wj*g+wi
				} else if d < d2 {
					d2 = d
				}
			}
		}
		return best, d1, d2
	}
}

func xgSmooth(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

const (
	xgsGrass = iota
	xgsDryGrass
	xgsMoss
	xgsSand
	xgsDirt
	xgsHardpan
	xgsGravel
	xgsLitter
	xgsNeedles
	xgsSnow
	xgsIce
	xgsAsh
	xgsBasalt
	xgsDeck
	xgsOrganic
	xgsFrozen
)

func xgStyle(p *Planet, fx planetFX, t int) int {
	c := p.Pal[min(t, 7)][0]
	green := c.G > c.R*1.04 && c.G > c.B*1.04
	snowy := p.Biome == bSnow || fx.Detail == dtSnow || fx.Detail == dtIce
	if fx.Detail == dtDeck {
		return xgsDeck
	}
	switch t {
	case 7:
		if fx.Detail == dtVolcano {
			return xgsAsh
		}
		return xgsSnow
	case 3:
		switch {
		case fx.Detail == dtVolcano:
			return xgsAsh
		case snowy:
			return xgsSnow
		case fx.Detail == dtRubble:
			return xgsGravel
		}
		return xgsSand
	case 2:
		switch {
		case fx.Detail == dtVolcano:
			return xgsBasalt
		case snowy:
			return xgsFrozen
		case fx.Detail == dtBiomat && !green:
			return xgsOrganic
		case fx.Detail == dtRubble:
			return xgsGravel
		}
		return xgsDirt
	case 4:
		switch {
		case fx.Detail == dtVolcano:
			return xgsBasalt
		case snowy:
			return xgsNeedles
		case fx.Detail == dtBiomat && !green:
			return xgsOrganic
		case p.Plant == plConifer || p.Plant == plRedwood:
			return xgsNeedles
		}
		return xgsLitter
	}

	switch {
	case fx.Detail == dtVolcano || p.Lava && !green:
		if t == 1 {
			return xgsBasalt
		}
		return xgsAsh
	case fx.Detail == dtIce:
		return xgsIce
	case snowy:
		return xgsSnow
	case fx.Detail == dtBiomat && !green:
		return xgsOrganic
	case fx.Detail == dtBiomat:
		return xgsMoss
	case green && t == 1:
		return xgsDryGrass
	case green:
		return xgsGrass
	case fx.Detail == dtSand:
		return xgsSand
	case fx.Detail == dtRubble:
		if t == 1 {
			return xgsGravel
		}
		return xgsHardpan
	case p.Biome == bSteppe || p.Biome == bTemperate:
		return xgsDryGrass
	}
	return xgsHardpan
}

var xgUp = [2]float64{-0.70710678, -0.70710678}

func xgPaint(b *xgB, r *rand.Rand, st int, flowers bool) {
	n := float64(b.n)
	nzA, nzB, nzC := tnoise(r, 8), tnoise(r, 32), tnoise(r, 128)
	fine := func() float64 { return 1 + (r.Float64()-0.5)*0.07 }
	switch st {
	case xgsGrass, xgsDryGrass, xgsMoss:
		dry := 0.0
		dens := 1.0
		if st == xgsDryGrass {
			dry, dens = 0.45, 0.75
		}
		if st == xgsMoss {
			dens = 0.5
		}
		b.fill(func(x, y int) [3]float64 {
			fx, fy := float64(x), float64(y)
			v := 0.93 + 0.1*nzB(fx, fy) + 0.05*(nzC(fx, fy)-0.5)
			d := xgSmooth(0.5, 0.8, nzA(fx, fy)) * (0.4 + dry)
			return [3]float64{v * (1 + 0.1*d), v * (1 + 0.03*d), v * (1 - 0.14*d)}
		})
		if st == xgsMoss {
			for i := 0; i < 260; i++ {
				x, y := r.Float64()*n, r.Float64()*n
				t := 0.85 + 0.3*r.Float64()
				b.disc(x+1, y+0.5, 3+3*r.Float64(), [3]float64{0.8, 0.82, 0.86}, 0.5, true)
				b.disc(x, y, 2.5+3*r.Float64(), [3]float64{t * 0.95, t * 1.08, t * 0.92}, 0.75, false)
			}
		}
		for i := 0; i < 260; i++ {
			b.disc(r.Float64()*n, r.Float64()*n, 2+3*r.Float64(), [3]float64{0.82, 0.86, 0.9}, 0.45, true)
		}

		up := math.Atan2(xgUp[1], xgUp[0])
		blade := func(x, y, ang, L, k float64) {
			ex, ey := x+math.Cos(ang)*L, y+math.Sin(ang)*L
			base := [3]float64{0.72 * k, 0.79 * k, 0.84 * k}
			tip := [3]float64{(1.16 + 0.1*dry) * k, 1.13 * k, (0.88 - 0.15*dry) * k}
			if r.Float64() < 0.1+dry*0.3 {
				tip = [3]float64{1.26 * k, 1.1 * k, 0.72 * k}
			}
			b.line(x, y, ex, ey, 0.9, base, tip, 0.9)
		}
		nt := int(2600 * dens)
		for i := 0; i < nt; i++ {
			x, y := r.Float64()*n, r.Float64()*n
			k := 0.86 + 0.28*r.Float64()
			b.disc(x+0.6, y+0.3, 1.3, [3]float64{0.8, 0.84, 0.88}, 0.5, true)
			nb := 3 + r.Intn(4)
			for j := 0; j < nb; j++ {
				ang := up + (float64(j)/float64(nb-1)-0.5)*1.5 + (r.Float64()-0.5)*0.3
				blade(x+(r.Float64()-0.5), y+(r.Float64()-0.5), ang, 1.8+2.6*r.Float64(), k*(0.94+0.12*r.Float64()))
			}
		}
		for i := 0; i < int(5000*dens); i++ {
			blade(r.Float64()*n, r.Float64()*n, up+(r.Float64()-0.5)*1.0, 1.2+2*r.Float64(), 0.88+0.24*r.Float64())
		}
		if flowers {
			cols := [][3]float64{{1.55, 1.55, 1.45}, {1.55, 1.38, 0.6}, {1.3, 1.0, 1.5}, {1.5, 0.85, 0.8}}
			for i := 0; i < 140; i++ {
				c := cols[r.Intn(len(cols))]
				x, y := r.Float64()*n, r.Float64()*n
				for k := 0; k < 3; k++ {
					b.disc(x+r.Float64()*4, y+r.Float64()*4, 0.8, c, 0.9, false)
				}
			}
		}
	case xgsSand:
		b.fill(func(x, y int) [3]float64 {
			fx, fy := float64(x), float64(y)
			ph := 2*math.Pi*(3*fx+8*fy)/n + nzA(fx, fy)*4
			s := ph/(2*math.Pi) - math.Floor(ph/(2*math.Pi))
			rip := 0.97 + 0.08*s/0.75
			if s > 0.75 {
				rip = 1.05 - 0.1*(s-0.75)/0.25
			}
			v := fine() * (0.96 + 0.08*nzB(fx, fy)) * (1 + (rip-1)*0.6)
			return [3]float64{v, v, v * 0.99}
		})
		for i := 0; i < 70; i++ {
			b.pebble(r.Float64()*n, r.Float64()*n, 0.8+1.1*r.Float64(), 0.78+0.4*r.Float64(), [3]float64{1, 0.97, 0.92})
		}
		for i := 0; i < 600; i++ {
			b.mul(r.Intn(b.n), r.Intn(b.n), [3]float64{0.82, 0.8, 0.78}, 0.8)
		}
	case xgsDirt, xgsHardpan, xgsFrozen:
		vor := xgVoronoi(r, b.n, ternI(st == xgsHardpan, 5, 7))
		tones := make([]float64, 100)
		for i := range tones {
			tones[i] = 0.93 + 0.14*r.Float64()
		}
		b.fill(func(x, y int) [3]float64 {
			fx, fy := float64(x), float64(y)
			id, d1, d2 := vor(fx, fy)
			v := (0.92 + 0.12*nzB(fx, fy) + 0.06*(nzC(fx, fy)-0.5)) * fine()
			v *= 1 + (tones[id%100]-1)*0.6
			if e := d2 - d1; e < 1.6 && nzA(fx, fy) > 0.38 {
				v *= 0.7 + 0.3*e/1.6
			} else if e < 3 {
				v *= 1.05
			}
			if st == xgsFrozen {
				return [3]float64{v * 0.97, v * 0.99, v * 1.05}
			}
			return [3]float64{v * 1.01, v, v * 0.97}
		})
		np := 110
		if st == xgsHardpan {
			np = 60
		}
		for i := 0; i < np; i++ {
			b.pebble(r.Float64()*n, r.Float64()*n, 1+2.2*r.Float64(), 0.8+0.45*r.Float64(), [3]float64{1.02, 1, 0.96})
		}
		if st == xgsDirt {
			for i := 0; i < 50; i++ {
				x, y := r.Float64()*n, r.Float64()*n
				a := r.Float64() * math.Pi * 2
				L := 3 + 5*r.Float64()
				b.line(x, y, x+math.Cos(a)*L, y+math.Sin(a)*L, 0.7, [3]float64{1.15, 1.08, 0.88}, [3]float64{1.2, 1.12, 0.9}, 0.6)
			}
		}
		if st == xgsFrozen {
			for i := 0; i < 500; i++ {
				b.mix(r.Intn(b.n), r.Intn(b.n), [3]float64{1.4, 1.45, 1.55}, 0.8)
			}
		}
	case xgsGravel:
		b.fill(func(x, y int) [3]float64 {
			fx, fy := float64(x), float64(y)
			v := (0.9 + 0.12*nzB(fx, fy)) * fine()
			return [3]float64{v, v, v}
		})
		for i := 0; i < 520; i++ {
			rr := 0.8 + 2.2*math.Pow(r.Float64(), 1.6)
			t := 0.75 + 0.5*r.Float64()
			tint := [3]float64{1, 1, 1}
			if r.Float64() < 0.3 {
				tint = [3]float64{1.06, 1, 0.92}
			}
			b.pebble(r.Float64()*n, r.Float64()*n, rr, t, tint)
		}
	case xgsLitter, xgsNeedles:
		b.fill(func(x, y int) [3]float64 {
			fx, fy := float64(x), float64(y)
			v := (0.88 + 0.16*nzB(fx, fy)) * fine()
			mo := xgSmooth(0.55, 0.75, nzA(fx, fy))
			return [3]float64{v * (1 - 0.08*mo), v * (1 + 0.06*mo), v * (1 - 0.06*mo)}
		})
		for i := 0; i < 70; i++ {
			x, y := r.Float64()*n, r.Float64()*n
			a := r.Float64() * math.Pi * 2
			L := 4 + 7*r.Float64()
			b.line(x+0.8, y+0.4, x+0.8+math.Cos(a)*L, y+0.4+math.Sin(a)*L, 1, [3]float64{0.7, 0.7, 0.72}, [3]float64{0.7, 0.7, 0.72}, 0.5)
			b.line(x, y, x+math.Cos(a)*L, y+math.Sin(a)*L, 1, [3]float64{0.95, 0.82, 0.68}, [3]float64{1.05, 0.9, 0.72}, 0.85)
		}
		if st == xgsNeedles {
			for i := 0; i < 5000; i++ {
				x, y := r.Float64()*n, r.Float64()*n
				a := r.Float64() * math.Pi * 2
				L := 2 + 2.5*r.Float64()
				k := 0.85 + 0.35*r.Float64()
				c := [3]float64{1.12 * k, 0.95 * k, 0.75 * k}
				if r.Float64() < 0.3 {
					c = [3]float64{0.8 * k, 0.9 * k, 0.78 * k}
				}
				b.line(x, y, x+math.Cos(a)*L, y+math.Sin(a)*L, 0.7, c, c, 0.75)
			}
			break
		}
		cols := [][3]float64{{1.2, 1.0, 0.74}, {1.32, 1.18, 0.74}, {1.25, 0.9, 0.7}, {0.78, 0.74, 0.7}, {0.95, 1.1, 0.88}, {1.1, 0.95, 0.8}}
		for i := 0; i < 2200; i++ {
			x, y := r.Float64()*n, r.Float64()*n
			a := r.Float64() * math.Pi
			rx := 1.3 + 1.6*r.Float64()
			ry := rx * (0.45 + 0.25*r.Float64())
			c := cols[r.Intn(len(cols))]
			k := 0.9 + 0.2*r.Float64()
			b.disc(x+rx*0.4, y+0.4, rx*0.8, [3]float64{0.8, 0.82, 0.86}, 0.35, true)
			b.ellipse(x, y, rx, ry, a, [3]float64{c[0] * k, c[1] * k, c[2] * k}, 0.9)
		}
	case xgsSnow:
		b.fill(func(x, y int) [3]float64 {
			fx, fy := float64(x), float64(y)
			v := 0.97 + 0.05*nzA(fx, fy) + 0.03*(nzC(fx, fy*4)-0.5)
			h := xgSmooth(0.45, 0.25, nzB(fx, fy))
			return [3]float64{v * (1 - 0.06*h), v * (1 - 0.03*h), v * (1 + 0.03*h)}
		})
		for i := 0; i < 90; i++ {
			x, y := r.Float64()*n, r.Float64()*n
			b.disc(x+0.6, y+0.3, 1.6, [3]float64{0.9, 0.93, 1.0}, 0.6, true)
			b.disc(x-0.5, y-0.2, 1.0, [3]float64{1.08, 1.08, 1.08}, 0.5, true)
		}
		for i := 0; i < 700; i++ {
			b.mix(r.Intn(b.n), r.Intn(b.n), [3]float64{1.35, 1.37, 1.42}, 0.9)
		}
	case xgsIce:
		b.fill(func(x, y int) [3]float64 {
			fx, fy := float64(x), float64(y)
			v := 0.98 + 0.05*nzA(fx, fy)
			cr := math.Abs(nzB(fx, fy) - 0.5)
			cr2 := math.Abs(nzC(fx, fy) - 0.5)
			if cr < 0.012 {
				v *= 1.18
			} else if cr < 0.025 {
				v *= 0.86
			}
			if cr2 < 0.01 {
				v *= 0.92
			}
			return [3]float64{v * 0.98, v, v * 1.03}
		})
		for i := 0; i < 160; i++ {
			b.disc(r.Float64()*n, r.Float64()*n, 0.6+0.8*r.Float64(), [3]float64{1.25, 1.27, 1.3}, 0.6, false)
		}
	case xgsAsh, xgsBasalt:
		vor := xgVoronoi(r, b.n, 9)
		b.fill(func(x, y int) [3]float64 {
			fx, fy := float64(x), float64(y)
			v := (0.88 + 0.16*nzB(fx, fy)) * (1 + (r.Float64()-0.5)*0.14)
			if st == xgsBasalt {
				_, d1, d2 := vor(fx, fy)
				if d2-d1 < 1.3 {
					v *= 0.68
				}
			} else {
				v *= 1 + 0.1*xgSmooth(0.55, 0.8, nzA(fx, fy))
			}
			return [3]float64{v, v * 0.98, v * 0.97}
		})
		for i := 0; i < 380; i++ {
			b.mix(r.Intn(b.n), r.Intn(b.n), [3]float64{1.4, 1.38, 1.4}, 0.7)
		}
		for i := 0; i < 90; i++ {
			b.pebble(r.Float64()*n, r.Float64()*n, 1+1.8*r.Float64(), 0.7+0.4*r.Float64(), [3]float64{1, 0.98, 0.98})
		}
	case xgsDeck:
		nzS := tnoise(r, 64)
		b.fill(func(x, y int) [3]float64 {
			fx, fy := float64(x), float64(y)
			v := 1 + 0.05*(nzS(fx, fy*8)-0.5)
			v *= 1 - 0.14*xgSmooth(0.55, 0.85, nzA(fx, fy)) - 0.05*xgSmooth(0.5, 0.9, nzB(fx, fy))
			return [3]float64{v, v, v * 1.01}
		})
		for i := 0; i < 40; i++ {
			b.disc(r.Float64()*n, r.Float64()*n, 3+7*r.Float64(), [3]float64{0.84, 0.83, 0.82}, 0.45, true)
		}
		for i := 0; i < 140; i++ {
			x, y := r.Float64()*n, r.Float64()*n
			a := r.Float64() * math.Pi * 2
			L := 4 + 10*r.Float64()
			b.line(x, y, x+math.Cos(a)*L, y+math.Sin(a)*L, 0.6, [3]float64{1.14, 1.14, 1.15}, [3]float64{1.08, 1.08, 1.1}, 0.5)
		}

		ps := n / 3
		for k := 0; k < 3; k++ {
			for t := 4.0; t < n; t += 8 {
				for _, q := range [][2]float64{{float64(k)*ps + 3.5, t}, {t, float64(k)*ps + 3.5}, {float64(k+1)*ps - 3.5, t}, {t, float64(k+1)*ps - 3.5}} {
					b.disc(q[0]+0.5, q[1]+0.3, 1.1, [3]float64{0.7, 0.7, 0.72}, 0.6, true)
					b.disc(q[0]-0.2, q[1]-0.2, 0.8, [3]float64{1.25, 1.25, 1.25}, 0.8, false)
				}
			}
		}
	case xgsOrganic:
		vor := xgVoronoi(r, b.n, 14)
		b.fill(func(x, y int) [3]float64 {
			fx, fy := float64(x), float64(y)
			_, d1, d2 := vor(fx, fy)
			e := d2 - d1
			v := 0.85 + 0.25*xgSmooth(0, 7, e)
			if e < 1.2 {
				v *= 0.7
			}
			vein := math.Abs(nzB(fx, fy) - 0.5)
			if vein < 0.02 {
				return [3]float64{v * 1.2, v * 0.85, v * 0.95}
			}
			return [3]float64{v, v * 0.98, v}
		})
		for i := 0; i < 160; i++ {
			b.disc(r.Float64()*n, r.Float64()*n, 0.7+0.7*r.Float64(), [3]float64{0.55, 0.5, 0.55}, 0.8, true)
		}
	}
}

func xgBuild(p *Planet, fx planetFX) []byte {
	pix := make([]byte, xgW*xgH*4)
	for i := 3; i < len(pix); i += 4 {
		pix[i] = 255
	}
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+1], pix[i+2] = 128, 128, 128
	}
	h := fnv.New64a()
	h.Write([]byte(p.Key))
	base := int64(h.Sum64() & 0x7fffffff)
	flowers := p.Biome == bTemperate || p.Biome == bTropical
	for slot, t := range []int{0, 1, 2, 3, 4, 7} {
		st := xgStyle(p, fx, t)
		r := rand.New(rand.NewSource(base + int64(slot)*7919 + int64(st)*104729))
		b := newXgB(xgTS)
		xgPaint(b, r, st, flowers && t == 0)
		ox, oy := (slot%3)*xgTS, (slot/3)*xgTS
		enc := func(v float32) byte {
			x := v * 0.5 * 255
			if x < 0 {
				x = 0
			}
			if x > 255 {
				x = 255
			}
			return byte(x + 0.5)
		}
		for y := 0; y < xgTS; y++ {
			for x := 0; x < xgTS; x++ {
				i := (y*xgTS + x) * 3
				o := ((oy+y)*xgW + ox + x) * 4
				pix[o], pix[o+1], pix[o+2] = enc(b.c[i]), enc(b.c[i+1]), enc(b.c[i+2])
			}
		}

		hs := xgTS / 2
		mx, my := xgTS*3+(slot%3)*hs, (slot/3)*hs
		for y := 0; y < hs; y++ {
			for x := 0; x < hs; x++ {
				o := ((my+y)*xgW + mx + x) * 4
				for k := 0; k < 3; k++ {
					s := b.c[((2*y)*xgTS+2*x)*3+k] + b.c[((2*y)*xgTS+2*x+1)*3+k] + b.c[((2*y+1)*xgTS+2*x)*3+k] + b.c[((2*y+1)*xgTS+2*x+1)*3+k]
					pix[o+k] = enc(s / 4)
				}
			}
		}
	}
	return pix
}
