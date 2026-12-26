package main

import (
	"math"
	"sync"
)

// ---- 카빌라 수확자: four flying ships, each a beast of its own kind ----

// kabShipSpan: the longest horizontal side of each ship as drawn, in tiles.
var kabShipSpan = map[string]float64{"khv_sovokur": 3.45, "khv_gosakav": 4.2, "khv_pac": 5.25, "khv_semavir": 7.5}

var kabShipModels = map[string]func(*kabBody){
	"khv_sovokur": kabFighter, "khv_gosakav": kabLance, "khv_pac": kabCarrier, "khv_semavir": kabHive,
}

var (
	kabFitMu sync.Mutex
	kabFits  = map[int][2]float64{} // scale and lowest point of the resting pose
)

// kabilaShipMesh draws one of the four at its size, or nil for any other unit.
func kabilaShipMesh(su *SFUnit, pc RGB, dir float64, anim, frame int) *Mesh {
	if su == nil || kabilaKind(su.f) != 1 || kabShipModels[su.Key] == nil {
		return nil
	}
	build := func(anim, frame int) *Mesh {
		m := NewMesh()
		m.Unit, m.ZBuf = true, true
		c := &SFCtx{U: su, F: su.f, PC: pc, Anim: anim, Frame: frame, Fight: anim == 2}
		if anim == 2 {
			c.Atk = []float64{0, .5, 1, .5}[frame%4]
		}
		kabShipModels[su.Key](kabNew(m, c, 1))
		return m
	}
	kabFitMu.Lock()
	fit, ok := kabFits[su.ID]
	kabFitMu.Unlock()
	if !ok {
		lo, hi := meshBounds(build(0, 0))
		fit = [2]float64{kabShipSpan[su.Key] / math.Max(hi.X-lo.X, hi.Y-lo.Y), lo.Z}
		kabFitMu.Lock()
		kabFits[su.ID] = fit
		kabFitMu.Unlock()
	}
	m := build(anim, frame)
	s, c := math.Sincos(dir)
	m.Transform(func(p V3) V3 {
		x, y := p.X*fit[0], p.Y*fit[0]
		return v3(x*c-y*s, x*s+y*c, (p.Z-fit[1])*fit[0])
	})
	return m
}

// kabFighter: a hornet dart. Two scythe wings sweep forward past the head, two short ones trail,
// a gland gun hangs under the thorax and the abdomen ends in a long sting.
func kabFighter(b *kabBody) {
	spine := func(t float64) V3 {
		return v3(-1.05+1.95*t, .05*math.Sin(b.ph+3*t)*(1-t), .55+.12*math.Sin(math.Pi*t))
	}
	w := func(t float64) float64 {
		return kabKey(t, [2]float64{0, .03}, [2]float64{.22, .2}, [2]float64{.42, .1}, [2]float64{.62, .27}, [2]float64{.8, .15}, [2]float64{.9, .17}, [2]float64{1, .03})
	}
	h := func(t float64) float64 { return w(t) * .95 }
	b.torso(26, 14, 9, spine, w, h)
	b.plates(6, 10, .12, .7, .3, .05, spine, w, h)
	flap := .16 * math.Sin(2*b.ph)
	for _, s := range []float64{-1, 1} {
		b.membrane(v3(.2, .2*s, .7), []V3{v3(1.15, 1.02*s, .06), v3(.62, 1.42*s, .1), v3(-.15, 1.3*s, .06), v3(-.4, .5*s, 0)}, s, flap, .055, 8)
		b.membrane(v3(-.25, .14*s, .66), []V3{v3(-.45, .8*s, .05), v3(-.95, .72*s, 0), v3(-.75, .2*s, -.02)}, s, -flap, .035, 6)
		b.horn(saCurve(v3(.72, .1*s, .58), v3(.2, .3*s, 0), v3(1.12, .05*s, .46), v3(.2, -.2*s, -.1), 6), .055, 6, b.bone)
		for i := 0; i < 2; i++ { // folded legs
			o := v3(.3-.3*float64(i), .16*s, .42)
			b.horn(saCurve(o, v3(-.1, .3*s, 0), o.Add(v3(-.4, .16*s, -.3)), v3(-.3, -.1*s, -.2), 5), .035, 5, b.shell)
		}
	}
	b.horn(saCurve(v3(-.95, 0, .56), v3(-.5, 0, .1), v3(-1.75, 0, .3), v3(-.3, 0, -.4), 8), .07, 6, b.bone)
	b.tube(saCurve(v3(.05, 0, .32), v3(.3, 0, -.06), v3(.62-.08*b.atk, 0, .28), v3(.3, 0, .02), 7), func(t float64) float64 { return .1 - .05*t }, 8, b.raw, b.bone, b.atk)
	b.sac(v3(-.02, 0, .84), .2, .12, .11, 8, 10, b.amber, b.flesh, true)
	b.eyes(v3(.78, 0, .68), .1, .1, .045, 2)
}

// kabLance: a long gun-whale. Three charging sacs feed one ribbed cannon organ that opens between
// two tusks; short paddles keep it level and a beard of tentacles trails from the stern.
func kabLance(b *kabBody) {
	spine := func(t float64) V3 { return v3(-1.7+2.7*t, .06*math.Sin(b.ph+3*t)*(1-t), .72+.16*math.Sin(math.Pi*t)) }
	w := func(t float64) float64 {
		return kabKey(t, [2]float64{0, .08}, [2]float64{.25, .32}, [2]float64{.6, .46}, [2]float64{.85, .34}, [2]float64{1, .2})
	}
	h := func(t float64) float64 { return w(t) * .9 }
	b.torso(34, 18, 12, spine, w, h)
	b.plates(9, 14, .06, .9, .36, .07, spine, w, h)
	// the cannon: neck, bell and bone rings
	gun := saCurve(v3(.75, 0, .74), v3(.6, 0, .02), v3(2.35-.14*b.atk, 0, .72), v3(.7, 0, 0), 16)
	b.tube(gun, func(t float64) float64 {
		return kabKey(t, [2]float64{0, .27}, [2]float64{.35, .17}, [2]float64{.8, .14}, [2]float64{1, .24})
	}, 14, b.raw, b.shell2, b.atk)
	for i := 0; i < 5; i++ {
		b.m.Torus(gun[3+i*2+i/3], v3(1, 0, 0), .2-.012*float64(i), .035, 14, 5, b.bone)
	}
	for i := 0; i < 3; i++ {
		t := .3 + .21*float64(i)
		b.sac(spine(t).Add(v3(0, 0, h(t)+.1)), .3, .24, .27+.03*b.atk, 12, 16, b.amber, b.flesh, true)
	}
	for _, s := range []float64{-1, 1} {
		b.horn(saCurve(v3(.7, .3*s, .72), v3(.6, .6*s, .1), v3(2.05, .24*s, .6), v3(.7, -.5*s, -.1), 12), .11, 8, b.bone)
		for i := 0; i < 3; i++ {
			t := .2 + .26*float64(i)
			o := spine(t).Add(v3(0, w(t)*.9*s, -.05))
			k := .62 + .14*float64(i)
			b.membrane(o, []V3{v3(.1, .8*k*s, -.05), v3(-.32, .98*k*s, -.06), v3(-.6, .5*k*s, -.04)}, s, .14*math.Sin(b.ph+float64(i)*1.6), .045, 6)
		}
		for i := 0; i < 4; i++ { // vents along the flank
			t := .25 + .15*float64(i)
			b.m.GlowDot(b.ember, spine(t).Add(v3(0, w(t)*1.03*s, .04)), .045)
		}
	}
	b.eyes(v3(.88, 0, .98), .22, .12, .05, 3)
	b.trail(v3(-1.6, 0, .7), .12, .1, 1.05, .055, 9, 10)
}

// kabCarrier: a broad shield-beast. A domed carapace spreads into two lobes, each holding a row of
// brood pods whose slits glow while the young wait; mandibles in front, three tail spines behind.
func kabCarrier(b *kabBody) {
	breath := 1 + .012*math.Sin(b.ph)
	// the shield: radius by direction, wide lobes swept back, a notch at the head
	rim := func(a float64) float64 {
		ca, sa := math.Cos(a), math.Abs(math.Sin(a))
		return (1.25 + 1.2*math.Pow(sa, 1.5) - .25*ca*sa - .15*math.Pow(math.Max(0, ca), 6)) * breath
	}
	const R, N = 9, 44
	top := func(q, a float64) V3 {
		r := rim(a) * q
		sw := -.55 * math.Pow(math.Abs(math.Sin(a)), 2) * q
		z := .62 + .58*math.Pow(1-math.Pow(q, 2.2), .8) + .035*math.Cos(11*a)*q
		return v3(r*math.Cos(a)+sw, r*math.Sin(a), z)
	}
	for i := 0; i < R; i++ {
		q0, q1 := float64(i)/R, float64(i+1)/R
		for k := 0; k < N; k++ {
			a0, a1 := 2*math.Pi*float64(k)/N, 2*math.Pi*float64(k+1)/N
			c := b.shell.Mix(b.shell2, .35+.35*math.Sin(11*a0)).Scale(.9 + .18*saHash(i*53+k))
			if i%3 == 2 {
				c = b.shell.Mix(b.bone, .3)
			}
			if i == R-1 {
				c = b.shell.Mix(b.bone, .5)
			}
			if i == R-2 && k%4 < 2 {
				c = b.pc.Mix(b.shell, .3)
			}
			b.m.Face(c, top(q0, a0), top(q1, a0), top(q1, a1), top(q0, a1))
			lo := func(q, a float64) V3 { p := top(q, a); p.Z = .56 - .3*(1-q*q); return p }
			b.m.Face(b.flesh.Scale(.85+.2*saHash(i*7+k)), lo(q0, a1), lo(q1, a1), lo(q1, a0), lo(q0, a0))
			if i == R-1 {
				b.m.Face(b.shell2, lo(1, a0), lo(1, a1), top(1, a1), top(1, a0))
			}
		}
	}
	for i := 0; i < 18; i++ { // spikes on the rim
		a := 2 * math.Pi * (float64(i) + .5) / 18
		if math.Cos(a) > .8 {
			continue
		}
		p := top(1, a)
		d := v3(math.Cos(a)-.5, math.Sin(a), 0).Norm()
		l := .22 + .16*math.Abs(math.Sin(a))
		b.horn(saCurve(p.Sub(d.Mul(.08)), d.Mul(l), p.Add(d.Mul(l)).Add(v3(-.08, 0, .02)), d.Mul(.5*l).Add(v3(-.12, 0, 0)), 4), .06, 5, b.bone)
	}
	// ridge of armour and sac down the middle
	spine := func(t float64) V3 { return v3(-1.25+2.5*t, 0, .98+.16*math.Sin(math.Pi*t)) }
	w := func(t float64) float64 {
		return kabKey(t, [2]float64{0, .14}, [2]float64{.4, .4}, [2]float64{.75, .36}, [2]float64{1, .2})
	}
	h := func(t float64) float64 { return w(t) * .75 }
	b.torso(18, 14, 8, spine, w, h)
	b.plates(7, 12, .08, .9, .4, .06, spine, w, h)
	b.sac(v3(-.05, 0, 1.4), .34, .26, .22, 12, 16, b.amber, b.flesh, true)
	// brood pods, four on each lobe
	for _, s := range []float64{-1, 1} {
		for i := 0; i < 4; i++ {
			o := top(.6, [4]float64{.95, 1.35, 1.72, 2.05}[i]*s).Add(v3(0, 0, .1))
			b.skin(9, 12, func(t, a float64) V3 {
				r := kabKey(t, [2]float64{0, .03}, [2]float64{.35, .2}, [2]float64{.8, .15}, [2]float64{1, .05})
				return o.Add(v3(-.1*(t-.5), (t-.5)*.95*s, .06*math.Sin(math.Pi*t))).Add(v3(r*math.Cos(a)*-s, 0, r*.9*math.Sin(a)))
			}, func(i, k int, t, a float64) RGB {
				return b.raw.Mix(b.flesh, .5+.4*math.Sin(4*a)).Scale(.9 + .15*saHash(i*9+k))
			})
			b.m.GlowDot(b.amber, o.Add(v3(.03, .1*s, .2)), .085+.03*b.atk)
			b.m.GlowDot(b.ember, o.Add(v3(.03, .3*s, .15)), .05+.03*b.atk)
		}
		for i := 0; i < 3; i++ { // grasping legs under the lobes
			o := v3(.45-.55*float64(i), .75*s, .5)
			g := .05 * math.Sin(b.ph+float64(i))
			b.horn(saCurve(o, v3(.1, .6*s, 0), o.Add(v3(-.25+g, .42*s, -.62)), v3(-.2, -.4*s, -.5), 7), .07, 6, b.shell)
		}
	}
	// head
	hd := v3(1.32, 0, .82)
	b.sac(hd, .34, .3, .24, 9, 14, b.flesh, b.shell, false)
	b.jaws(hd.Add(v3(.28, 0, -.04)), .17, .5, 5)
	b.eyes(hd.Add(v3(.12, 0, .2)), .18, .1, .055, 3)
	for i := -1; i <= 1; i++ {
		f := float64(i)
		b.horn(saCurve(v3(-1.35, .2*f, .85), v3(-.7, .3*f, .1), v3(-2.5+.35*math.Abs(f), .55*f+.05*math.Sin(b.ph+f), .72), v3(-.5, -.1*f, .1), 9), .1, 7, b.bone)
	}
	b.trail(v3(-.9, 0, .45), .55, .08, .8, .05, 8, 9)
}

// kabHive: the command ship, a floating hive. An amber heart sits in a crown of spires on a domed
// body; eight great sickle limbs sweep round it into a broken ring, webbed with membrane, and a
// forest of tentacles hangs from the maw below.
func kabHive(b *kabBody) {
	breath := 1 + .015*math.Sin(b.ph)
	// body of revolution with ribs
	const N = 48
	prof := [][2]float64{{.18, -.42}, {.5, -.5}, {.98, -.3}, {1.3, -.02}, {1.36, .16}, {1.18, .34}, {.98, .4}, {.92, .52}, {.7, .68}, {.62, .7}, {.5, .84}, {.3, .94}}
	ring := func(i int, a float64) V3 {
		r := prof[i][0] * breath * (1 + .05*math.Cos(8*a) + .015*math.Cos(24*a))
		return v3(r*math.Cos(a), r*math.Sin(a), 1.3+prof[i][1])
	}
	for i := 0; i+1 < len(prof); i++ {
		for k := 0; k < N; k++ {
			a0, a1 := 2*math.Pi*float64(k)/N, 2*math.Pi*float64(k+1)/N
			c := b.shell.Mix(b.shell2, .4+.4*math.Cos(8*a0))
			switch {
			case i < 2:
				c = b.raw.Mix(b.flesh, .5+.4*math.Cos(16*a0))
			case i == 4 || i == 7:
				c = b.shell.Mix(b.bone, .42)
			case i == 5 && k%6 < 2:
				c = b.pc.Mix(b.shell, .25)
			case i == 3 && k%6 == 3:
				c = b.mauve
			}
			b.m.Face(c.Scale(.9+.17*saHash(i*71+k)), ring(i, a0), ring(i, a1), ring(i+1, a1), ring(i+1, a0))
		}
	}
	// glowing vents round the waist
	for i := 0; i < 16; i++ {
		a := 2 * math.Pi * (float64(i) + .5) / 16
		b.m.GlowDot(ternRGB(i%2 == 0, b.amber, b.ember), v3(1.38*math.Cos(a), 1.38*math.Sin(a), 1.4), .075)
	}
	// the heart and its crown of spires
	b.sac(v3(0, 0, 2.3), .46, .46, .4+.04*b.atk, 16, 24, b.amber, b.ember, true)
	b.m.GlowDot(b.amber.Mix(hexc(0xffffff), .35), v3(.08, 0, 2.62), .2+.12*b.atk)
	for i := 0; i < 8; i++ {
		a := 2 * math.Pi * (float64(i) + .5) / 8
		d := v3(math.Cos(a), math.Sin(a), 0)
		l := 1.05
		if i%2 == 0 {
			l = .78
		}
		o := d.Mul(.66).Add(v3(0, 0, 1.96))
		b.horn(saCurve(o, d.Mul(.7).Add(v3(0, 0, .6*l)), d.Mul(.42).Add(v3(0, 0, 1.96+l)), d.Mul(-.5).Add(v3(0, 0, .5*l)), 9), .12, 8, b.bone)
	}
	// eight sickle limbs, each turning the same way round, with a web between hook and root
	for i := 0; i < 8; i++ {
		a := 2 * math.Pi * float64(i) / 8
		rot := func(p V3) V3 { return rotZ(p, a) }
		g := .07 * math.Sin(b.ph+float64(i)*.8)
		o := v3(1.12, 0, 1.36)
		mid := v3(2.62, .3, 1.62+g)
		tip := v3(2.15, 1.98, 1.0+1.4*g-.2*b.atk)
		up := saCurve(o, v3(1.1, -.55, .5), mid, v3(.35, 1.1, -.05), 9)
		dn := saCurve(mid, v3(.35, 1.1, -.05), tip, v3(-1.05, .85, -.5), 11)
		path := append(append([]V3{}, up...), dn[1:]...)
		for q := range path {
			path[q] = rot(path[q])
		}
		i0 := len(b.m.cur.F)
		rvTubeR(b.m, path, func(t float64) float64 {
			return kabKey(t, [2]float64{0, .3}, [2]float64{.3, .19}, [2]float64{.48, .25}, [2]float64{.8, .12}, [2]float64{1, .015})
		}, 10, b.shell, true)
		for q := i0; q < len(b.m.cur.F); q++ {
			row, k := (q-i0)/10, (q-i0)%10
			t := float64(row) / float64(len(path)-1)
			c := b.shell.Mix(b.shell2, .5*float64(row%2))
			if t > .55 {
				c = c.Mix(b.bone, 1.7*(t-.55))
			} else if k >= 6 {
				c = b.flesh
			}
			if row == 5 || row == 6 {
				c = b.pc.Mix(b.shell, .35)
			}
			b.m.cur.F[q].C = c.Scale(.9 + .15*saHash(q))
		}
		for q := 6; q < 17; q += 2 { // thorns on the outer edge
			d := v3(path[q].X, path[q].Y, 0).Norm()
			p := path[q].Add(d.Mul(.1))
			b.horn([]V3{p, p.Add(d.Mul(.16)), p.Add(d.Mul(.3)).Add(v3(0, 0, .06))}, .055, 5, b.bone)
		}
		b.m.GlowDot(b.amber, path[9].Add(v3(0, 0, .24)), .1)
		old := b.m.SetMat(MatFlat)
		const S = 5
		at := func(q, z int) V3 { // the web hangs between the limb and the body
			u := float64(z) / S
			aa := a + math.Pi/4*(.15+.75*float64(q)/9)
			in := v3(1.28*math.Cos(aa), 1.28*math.Sin(aa), 1.34)
			p := saLerp(path[3+q], in, u)
			p.Z -= .16 * math.Sin(math.Pi*u)
			return p
		}
		for q := 0; q < 9; q++ {
			for z := 0; z < S; z++ {
				if q > 6 && (z+q+i)%4 == 0 && z < 2 {
					continue // torn
				}
				c := b.wing.Mix(b.flesh, .15*float64(z)).Scale(.84 + .24*saHash(i*97+q*13+z))
				if (q*2+z)%5 == 0 {
					c = c.Mix(b.shell2, .4)
				}
				p := [4]V3{at(q, z), at(q, z+1), at(q+1, z+1), at(q+1, z)}
				b.m.Face(c, p[0], p[1], p[2], p[3])
				b.m.Face(c.Scale(.8), p[3], p[2], p[1], p[0])
			}
		}
		b.m.SetMat(old)
	}
	// below: the maw and what hangs from it
	b.m.GlowDot(b.ember, v3(0, 0, .8), .3+.3*b.atk)
	for i := 0; i < 22; i++ {
		a := 2*math.Pi*float64(i)/22 + .1
		r := .35 + .55*float64(i%3)/2
		l := .75 + .6*saHash(i*5)
		o := v3(r*math.Cos(a), r*math.Sin(a), .92+.12*r)
		w := math.Sin(b.ph + float64(i)*1.7)
		p := saCurve(o, v3(.2*math.Cos(a), .2*math.Sin(a), -.7), o.Add(v3(.35*math.Cos(a)-.1*w, .35*math.Sin(a)+.12*w, -l)), v3(-.3*math.Cos(a), .3*w, -.3), 10)
		writhe(p, .1, b.ph+float64(i)*1.9)
		b.arm(p, .06+.05*saHash(i*3), 6, b.flesh.Mix(b.shell, .3), b.mauve)
	}
}
