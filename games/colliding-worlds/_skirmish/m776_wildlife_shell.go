package main

import "math"

func wildInvertebrate(k, v int) *Mesh {
	col := map[int]uint32{anWorm: 0xb68249, anBogale: 0x317568, anCentipede: 0x924d34, qhmAnSentinel: 0x445591}[k]
	skin := hexc(col)
	if curPlanet != nil && curPlanet.Fauna != (RGB{}) {
		skin = skin.Mix(curPlanet.Fauna, .22)
	}
	skin = skin.Scale(1 + .08*float64(v%3-1))
	a := wildArtist{NewMesh(), k*301 + v*7, nil, skin, skin.Mix(hexc(0xe2d5ac), .64), hexc(0xf0b14a), skin.Scale(.51)}
	a.mesh.ZBuf = true
	a.mesh.SetMat(MatChitin)
	switch k {
	case anWorm:
		a.sandBloom(v)
	case anCentipede:
		a.crawler(v)
	case anBogale:
		a.scarab(v)
	case qhmAnSentinel:
		a.lantern(v)
	}
	a.mesh.Transform(func(p V3) V3 { p.Z = math.Max(0, p.Z); return p })
	return a.mesh
}

// 지면에서 휘어져 나오는 주름진 몸통과 방사형 입술, 안쪽으로 좁아지는 입.
func (a *wildArtist) sandBloom(v int) {
	m := a.mesh
	lean := .16 + .046*float64(v%3)
	center := func(t float64) V3 { return v3(lean*(t*t*2-t), .05*math.Sin(t*4), t*.69) }
	rim := func(t, r, angle float64) V3 {
		s, c := math.Sincos(angle)
		axis := v3(lean*(4*t-1), .2*math.Cos(t*4), .69).Norm()
		side := axis.Cross(v3(0, 1, 0)).Norm()
		return center(t).Add(side.Mul(c * r)).Add(axis.Cross(side).Mul(s * r))
	}
	turn := math.Pi / 6
	var prev [12]V3
	for n := 0; n < 28; n++ {
		t := float64(n) / 22
		r := .237 - t*.064 + .014*math.Cos(float64(n)*2.1)
		c := a.coat.Scale(.92 + .112*math.Cos(float64(n)*2.1))
		if n > 22 {
			t = 1.029 - .039*float64(n-23)
			r = .164 - .027*float64(n-23)
			c = a.dark.Mix(hexc(0x2f1524), float64(n-23)*.25)
		}
		var next [12]V3
		for j := range next {
			next[j] = rim(t, r, turn*float64(j))
			if n == 0 {
				next[j].Z = 0
			}
		}
		if n > 0 {
			for j, p := range prev {
				k := (j + 1) % 12
				m.Face(c.Scale(.94+.081*float64(j%3)), p, prev[k], next[k], next[j])
			}
		}
		prev = next
	}
	for j, p := range prev {
		m.Face(hexc(0x24151f), p, prev[(j+1)%12], center(.786))
		u := turn * float64(j)
		root, tip := rim(.95, .17, u), rim(1.09+.045*float64(j%2), .227, u)
		left, right := rim(1.007, .174, u-.22), rim(1.007, .174, u+.22)
		mid := rim(1.034, .215, u)
		m.Face(a.accent, root, left, mid)
		m.Face(a.belly, mid, left, tip)
		m.Face(a.coat, root, mid, right)
		m.Face(a.accent, mid, tip, right)
		if j%4 == 0 {
			m.Face(a.belly, rim(.816, .193, u-.09), rim(.816, .193, u+.09), rim(.942, .198, u+.13), rim(.942, .198, u-.13))
		}
	}
	for i := 0; i < 21; i++ {
		u := float64(i) * 2 * math.Pi / 21
		m.Face(hexc(0xf4dca5), rim(1.022, .163, u-.14), rim(1.022, .163, u+.14), rim(.969, .091+.021*float64(i%2), u+.08))
	}
	for i := 0; i < 14; i++ {
		t := .17 + float64(i/2)*.097
		u := math.Pi * (.5 + float64(i%2))
		m.Face(a.belly, rim(t, .233-t*.055, u-.12), rim(t, .233-t*.055, u+.12), rim(t+.1, .309-t*.071, u))
	}
}

func (a *wildArtist) feeler(side, x, z, w float64, n int, long bool) {
	path := []wildSection{{x, side * w, z, .018, .017}, {x + .057, side * (w + .036), z + .043, .014, .014}, {x + .142, side * (w + .12), z + .059, .008, .008}, {x + .204, side * (w + .153), z + .01, 0, 0}}
	if long {
		path = append(path[:3], wildSection{x + .186, side * (w + .144), z + .044, .012, .012}, path[3])
	}
	a.tube(n, a.accent, path...)
}
func (a *wildArtist) foot(x, y, z, s, step float64) {
	a.tube(5, a.dark, wildSection{x, y, z, .023, .023}, wildSection{x + step*.35, y + s*.077, z + .043, .022, .022}, wildSection{x + step*.62, y + s*.115, z + .035, .021, .021}, wildSection{x + step, y + s*.143, .021, .012, .011}, wildSection{x + step + .025, y + s*.169, .001, 0, 0})
}
func (a *wildArtist) crawler(v int) {
	m := a.mesh
	body := make([]wildSection, 23)
	for i := range body {
		u := float64(i) / 22
		r := .074 + .049*math.Sin(math.Pi*u) - .018*float64(i%2)
		body[i] = wildSection{1.36 * (u - .5), .073 * math.Sin(6*u+.7*float64(v)), .117 + .013*math.Sin(u*11), r, .86 * r}
	}
	a.tube(12, a.coat, body...)
	for _, s := range []float64{-1, 1} {
		front := body[22]
		a.eye(.66, front.y+.07*s, front.z+.014, .021, a.accent)
		a.feeler(s, .641, .153, .038, 5, false)
		a.tube(4, a.accent, wildSection{.65, front.y + .054*s, .107, .031, .032}, wildSection{.72, front.y + .089*s, .09, .034, .031}, wildSection{.783, front.y + .073*s, .091, .022, .017}, wildSection{.824, front.y + .024*s, .116, 0, 0})
		for j := 0; j < 9; j++ {
			i := 2 + j*2
			p := body[i]
			a.foot(p.x, p.y+s*p.w*.68, p.z*.8, s, .09*math.Sin(float64(j)*.69+float64(v)*.4))
			for h := 0; h < 8; h++ {
				ang := math.Pi/2 + s*(float64(h)*.21+.094)
				b, n := a.pelt(float64(i)+.03, ang)
				l, _ := a.pelt(float64(i), ang-.109)
				r, _ := a.pelt(float64(i), ang+.109)
				ridge := b.Add(n.Mul(.027))
				tip := b.Add(v3(-.079, 0, 0)).Add(n.Mul(.011))
				c := a.coat.Mix(a.accent, .2+.07*float64((j+h)%5))
				m.Face(c, l, ridge, tip)
				m.Face(c.Scale(.81), r, tip, ridge)
			}
		}
		for i := 0; i < 7; i++ {
			u := math.Pi/2 + s*float64(i)*.212
			p, n := a.pelt(.21, u)
			m.Face(a.accent, p, p.Add(v3(.029, .006*s, .006)), p.Add(v3(-.063, s*.025, .01)).Add(n.Mul(.026)))
		}
	}
}

func (a *wildArtist) shell(n int, z, w float64) {
	path := make([]wildSection, 11)
	for i, r := range []float64{.32, .69, .9, 1, 1, .95, .88, .67, .708, .573, .329} {
		path[i] = wildSection{.072 * float64(i-5), 0, z + .012*math.Sin(float64(i)*.78), w * r, w * r * .806}
	}
	a.tube(n, a.coat, path...)
}
func (a *wildArtist) scarab(v int) {
	m := a.mesh
	a.shell(12, .175, .204)
	for _, s := range []float64{-1, 1} {
		a.eye(.258, .132*s, .206, .033, a.accent)
		a.feeler(s, .321, .198, .041, 4, true)
		for j := -1; j <= 1; j++ {
			a.foot(.20*float64(j), s*.135, .132, s, .101*float64(j)+.011*float64(v%3-1))
		}
		// 좌우로 갈라진 날개 덮개와 가장자리 무늬.
		shell := func(i, j int) V3 {
			p, out := a.pelt(.55+float64(i)*1.036, math.Pi/2+s*(.054+float64(j)*.294))
			return p.Add(out.Mul(.015 + .014*math.Sin(float64(j)*.58)))
		}
		for j := 0; j < 5; j++ {
			for i := 0; i < 6; i++ {
				c := a.coat.Mix(hexc(0x8bc8a1), .27+.126*math.Sin(float64(i+j)))
				if j == 4 {
					c = a.accent
				}
				m.Face(c, shell(i, j), shell(i+1, j), shell(i+1, j+1), shell(i, j+1))
			}
			m.Face(a.dark, shell(0, j), shell(0, j+1), v3(-.363, .035*s, .168))
			m.Face(a.dark, shell(6, j), shell(6, j+1), v3(.166, .051*s, .179))
		}
		for i := 0; i < 6; i++ {
			for j := 1; j < 4; j++ {
				p, q, r := shell(i, j), shell(i+1, j), shell(i+1, j+1)
				m.Face(a.belly, lerp3(p, q, .15), lerp3(p, q, .65), lerp3(p, r, .51).Add(v3(0, s*.009, .009)))
			}
		}
	}
	for i := 0; i < 3; i++ {
		x := -.24 + .112*float64(i)
		z := .342 + .036*math.Sin(float64(i)*1.7)
		m.Face(a.accent, v3(x, -.016, z-.015), v3(x+.103, -.012, z), v3(x+.103, .012, z), v3(x, .016, z-.015))
	}
	m.Face(a.dark, v3(.363, -.037, .18), v3(.366, .037, .18), v3(.364, 0, .151))
}

func (a *wildArtist) lantern(v int) {
	m := a.mesh
	z := .485 + .027*float64(v%3-1)
	a.accent = hexc(0x9cebd1)
	a.shell(9, z, .103)
	for _, s := range []float64{-1, 1} {
		a.eye(.265, .067*s, z+.017, .029, a.accent)
		a.feeler(s, .285, z+.036, .044, 5, false)
		a.tube(5, a.accent, wildSection{-.31, .03 * s, z, .019, .014}, wildSection{-.44, .061 * s, z - .058, .014, .014}, wildSection{-.52, .125 * s, z - .131, .011, .009}, wildSection{-.696, .122 * s, z - .119, 0, 0})
		for _, dir := range []float64{-1, 1} {
			wing := func(r, t float64) V3 {
				w := (.203 + .158*math.Sin(r*math.Pi)) * (1 - .32*r)
				x := dir * (.093 + .201*r + w*t)
				y := s * (.049 + r*(.552+.085*dir))
				return v3(x, y, z+.044+.157*math.Sin(r*2.12)+.082*r*float64(v%3-1)-.097*t*t*r)
			}
			for j := 0; j < 8; j++ {
				t := float64(j)*.125 - .5
				for i := 0; i < 5; i++ {
					r := float64(i) * .18
					col := a.coat.Mix(a.accent, .089+.58*r+.111*float64(j%2))
					if j == 0 || j == 7 || i == 4 {
						col = a.dark.Mix(a.accent, .237)
					}
					m.Face(col, wing(r, t), wing(r+.18, t), wing(r+.18, t+.125), wing(r, t+.125))
				}
				m.Face(a.accent, wing(.9, t), wing(.9, t+.125), wing(1, .067))
			}
			mid := wing(.66, 0).Add(v3(0, 0, .012))
			at := func(j int) V3 {
				sn, cs := math.Sincos(2 * math.Pi * float64(j) / 9)
				return wing(.66+.082*sn, .185*cs).Add(v3(0, 0, .006))
			}
			for j := 0; j < 9; j++ {
				m.Glow(a.accent, mid, at(j), at(j+1))
			}
		}
	}
	m.Glow(a.accent, v3(.256, 0, z+.071), v3(.283, -.033, z+.063), v3(.338, 0, z+.052), v3(.283, .033, z+.063))
	for i := 0; i < 3; i++ {
		x := .174 - .096*float64(i)
		m.Glow(a.accent, v3(x, -.029, z+.087), v3(x, .029, z+.087), v3(x-.086, 0, z+.108))
	}
}
