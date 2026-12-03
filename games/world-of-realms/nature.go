package main

import "math"

type ResKind int

const (
	RFood ResKind = iota
	RWood
	RGold
	RStone
)

var resNames = [4]string{"식량", "나무", "금", "석재"}

// 자연물 종류
type NatKind int

const (
	NTree NatKind = iota
	NGold
	NStone
	NBerry
	NSheep
	NDeer
	NBoar
	NFish
	NRelic
	NCarcass
	NMonument // 언덕의 왕 기념비
	NPeak     // 높은 산봉우리(통과 불가, elevation.go)
	NStump    // 파괴된 나무의 비점유 장식
)

// rock은 n각 돌덩이(위가 깎인 다면체)다. rot으로 돌린다.
func (m *Mesh) rock(cx, cy, z0, r, h, rot float64, n int, c RGB, seed int) {
	var bot, mid, top []V3
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*2*math.Pi + rot
		j := 0.8 + 0.4*math.Abs(math.Sin(float64(seed*7+i*3)))
		bot = append(bot, v3(cx+math.Cos(a)*r*j, cy+math.Sin(a)*r*j, z0))
		mid = append(mid, v3(cx+math.Cos(a+0.2)*r*j*0.92, cy+math.Sin(a+0.2)*r*j*0.92, z0+h*(0.55+0.2*math.Sin(float64(seed+i)))))
		top = append(top, v3(cx+math.Cos(a+0.35)*r*j*0.45, cy+math.Sin(a+0.35)*r*j*0.45, z0+h))
	}
	for i := 0; i < n; i++ {
		k := (i + 1) % n
		m.Face(c.Scale(0.95+0.1*math.Sin(float64(i+seed))), bot[i], bot[k], mid[k], mid[i])
		m.Face(c.Scale(1.0+0.08*math.Cos(float64(i*2+seed))), mid[i], mid[k], top[k], top[i])
	}
	m.Face(c.Scale(1.08), top...)
}

func treeMesh(kind int, variant int) *Mesh {
	m := NewMesh()
	m.SetMat(MatBark)
	trunk := hexc(0x5a4028)
	g := []RGB{hexc(0x467430), hexc(0x548636), hexc(0x3e6a2c)}[variant%3]
	autumn := variant >= 3 && kind == 0 // 단풍(위치로 정해지는 변형)
	if autumn {
		g = []RGB{hexc(0xb8702c), hexc(0xc89a3a), hexc(0xa0582a)}[variant%3]
	}
	h := 1.0 + float64(variant%3)*0.15
	rnd := func(i int) float64 { return math.Abs(math.Sin(float64(i*12+variant*7) * 1.37)) }
	switch kind {
	case 1: // 침엽수: 들쭉날쭉한 층
		m.Rod(v3(0, 0, 0), v3(0, 0, 0.4), 0.06, 0.045, 7, trunk)
		g = g.Mix(hexc(0x1e4a3a), 0.35)
		m.SetMat(MatLeaf)
		tiers := 5
		for i := 0; i < tiers; i++ {
			m.Begin(1)
			z := 0.22 + float64(i)*0.26*h
			r := 0.46 - float64(i)*0.075
			ht := 0.42 * h
			n := 14
			apex := v3(0, 0, z+ht)
			var ring []V3
			for k := 0; k < n; k++ {
				a := float64(k)/float64(n)*2*math.Pi + float64(i)*0.4
				rr := r
				zz := z
				if k%2 == 1 {
					rr, zz = r*0.68, z+0.06
				}
				ring = append(ring, v3(math.Cos(a)*rr, math.Sin(a)*rr, zz))
			}
			col := g.Scale(0.9 + float64(i)*0.05)
			for k := 0; k < n; k++ {
				j := (k + 1) % n
				m.Face(col.Scale(0.95+0.1*rnd(k+i)), ring[k], ring[j], apex)
			}
			m.Face(col.Scale(0.6), ring...)
		}
	case 2: // 야자: 마디 줄기와 잎
		base := v3(0, 0, 0)
		tip := v3(0.12, 0.06, 1.15*h)
		for i := 0; i < 6; i++ {
			a, b := float64(i)/6, float64(i+1)/6
			p0 := lerp3(base, tip, a).Add(v3(math.Sin(a*2.4)*0.06, 0, 0))
			p1 := lerp3(base, tip, b).Add(v3(math.Sin(b*2.4)*0.06, 0, 0))
			m.Rod(p0, p1, 0.055-a*0.02, 0.05-a*0.02, 6, trunk.Mix(hexc(0x9a7a50), 0.35+0.1*float64(i%2)))
		}
		top := tip.Add(v3(math.Sin(2.4)*0.06, 0, 0))
		m.SetMat(MatLeaf)
		m.Begin(1)
		for i := 0; i < 9; i++ {
			a := float64(i)/9*2*math.Pi + float64(variant)
			d := v3(math.Cos(a), math.Sin(a), 0)
			side := v3(-d.Y, d.X, 0)
			prev := top
			for k := 1; k <= 5; k++ {
				t := float64(k) / 5
				p := top.Add(d.Mul(0.55 * t)).Add(v3(0, 0, 0.1*t-0.45*t*t))
				w := 0.12 * math.Sin(t*math.Pi) * 0.9
				col := g.Mix(hexc(0x7aa040), 0.25+0.1*float64(i%3))
				m.Face(col, prev, p.Add(side.Mul(w)), p)
				m.Face(col.Scale(0.85), prev, p, p.Add(side.Mul(-w)))
				prev = p
			}
		}
		m.SetMat(MatBark)
		for i := 0; i < 3; i++ {
			a := float64(i) * 2.1
			m.Sphere(top.X+math.Cos(a)*0.05, top.Y+math.Sin(a)*0.05, top.Z-0.06, 0.035, 6, hexc(0x5a4020))
		}
	case 3: // 대나무
		for i := 0; i < 5; i++ {
			a := float64(i) * 1.3
			p := v3(math.Cos(a)*0.16, math.Sin(a)*0.16, 0)
			ht := (1.0 + 0.3*rnd(i)) * h
			for k := 0; k < 4; k++ {
				z0, z1 := ht*float64(k)/4, ht*float64(k+1)/4
				m.Rod(p.Add(v3(0.01*z0, 0, z0)), p.Add(v3(0.01*z1, 0, z1-0.01)), 0.024, 0.022, 6, hexc(0x8aa04a).Scale(0.9+0.1*float64(k%2)))
			}
			m.SetMat(MatLeaf)
			m.Sphere(p.X+0.02, p.Y, ht*0.95, 0.15, 7, hexc(0x6a9a3a))
			m.Sphere(p.X-0.06, p.Y+0.05, ht*0.75, 0.1, 6, hexc(0x5a8a32))
			m.SetMat(MatBark)
		}
	default: // 활엽수: 줄기·가지와 여러 잎 덩어리
		m.Rod(v3(0, 0, 0), v3(0, 0, 0.5), 0.075, 0.055, 8, trunk)
		for i := 0; i < 3; i++ {
			a := float64(i)*2.1 + float64(variant)
			m.Rod(v3(0, 0, 0.42), v3(math.Cos(a)*0.2, math.Sin(a)*0.2, 0.68), 0.035, 0.02, 5, trunk)
		}
		m.SetMat(MatLeaf)
		n := 16
		for i := 0; i < n; i++ {
			m.Begin(1)
			a := float64(i)*2.399 + float64(variant)
			r := 0.26 * math.Sqrt(float64(i+1)/float64(n))
			z := 0.62 + 0.35*rnd(i)*h + (1-float64(i)/float64(n))*0.15
			rad := 0.16 + 0.08*rnd(i+5)
			tone := 0.8 + 0.4*(z-0.6)/0.5 // 위쪽 잎이 밝다
			col := g.Scale(tone).Mix(hexc(0x7a9a38), 0.18*rnd(i+9))
			if autumn && i%4 == 0 {
				col = col.Mix(hexc(0x5a7a2e), 0.5) // 단풍 사이 남은 초록
			}
			m.Sphere(math.Cos(a)*r, math.Sin(a)*r, z*h, rad, 8, col)
		}
		// 햇빛 받는 왼쪽 위 잎의 밝은 덩어리
		m.Begin(2)
		hl := g.Mix(hexc(0xc8d070), 0.3)
		if autumn {
			hl = g.Mix(hexc(0xf0c060), 0.3)
		}
		for i := 0; i < 3; i++ {
			a := 2.0 + float64(i)*0.6
			m.Sphere(math.Cos(a)*0.14, math.Sin(a)*0.14, (0.98+0.06*float64(i))*h, 0.09, 7, hl)
		}
	}
	return m
}

func natMesh(k NatKind, variant int) *Mesh {
	if k == NStump {
		return stumpMesh58(variant)
	}
	m := NewMesh()
	switch k {
	case NGold, NStone:
		m.Edges = true
		rock := hexc(0x7a766e)
		if k == NGold {
			rock = hexc(0x857560)
		}
		m.SetMat(MatRock)
		// 바위 무더기
		for i := 0; i < 6; i++ {
			a := float64(i)*1.1 + float64(variant)
			d := 0.12 + 0.16*float64(i%3)/2
			m.Begin(1)
			m.rock(math.Cos(a)*d, math.Sin(a)*d, 0, 0.17-0.02*float64(i%3), 0.2+0.08*float64((i+variant)%3), a, 6, rock.Scale(0.9+0.05*float64(i%3)), i+variant)
		}
		if k == NGold {
			for i := 0; i < 9; i++ {
				a := float64(i)*2.39 + float64(variant)
				d := 0.06 + 0.22*float64(i%4)/3
				x, y := math.Cos(a)*d, math.Sin(a)*d
				z := 0.12 + 0.12*float64((i+1)%3)/2
				m.Begin(2)
				m.SetMat(MatMetal)
				m.rock(x, y, z, 0.055, 0.07, a, 5, hexc(0xe8b830), i)
				m.SetMat(MatFlat)
				m.Glow(hexc(0xfff4b0), v3(x-0.012, y, z+0.07), v3(x+0.012, y, z+0.07), v3(x, y, z+0.095))
			}
		} else {
			for i := 0; i < 5; i++ {
				a := float64(i)*1.7 + float64(variant)
				d := 0.05 + 0.15*float64(i%3)/2
				m.Begin(2)
				m.SetMat(MatCut)
				x, y := math.Cos(a)*d, math.Sin(a)*d
				c := hexc(0xc8c4bc)
				m.Box(x-0.07, y-0.06, 0.18, x+0.07, y+0.06, 0.3, c.Scale(0.95), c)
			}
		}
	case NBerry:
		m.SetMat(MatLeaf)
		for i := 0; i < 7; i++ {
			a := float64(i) * 2.4
			r := 0.14
			if i == 0 {
				r = 0
			}
			m.Begin(1)
			m.Sphere(math.Cos(a)*r, math.Sin(a)*r, 0.17+0.05*float64(i%2), 0.2, 8, hexc(0x3a6a2a).Scale(0.9+0.05*float64(i%3)))
		}
		m.SetMat(MatFlat)
		m.Begin(2)
		for i := 0; i < 16; i++ {
			a := float64(i) * 2.4
			r := 0.22 + 0.06*math.Sin(float64(i))
			z := 0.12 + 0.18*math.Abs(math.Sin(a*1.7))
			if hdModels {
				// 깊이 버퍼에서 덤불 속에 묻히지 않게 겉면으로 내놓는다
				r = 0.31 + 0.03*math.Sin(float64(i))
				z = 0.1 + 0.2*math.Abs(math.Sin(a*1.7))
			}
			c := hexc(0xb02a3a)
			if i%3 == 0 {
				c = hexc(0x8a2050)
			}
			m.Sphere(math.Cos(a)*r, math.Sin(a)*r, z, 0.032, 5, c)
			m.Glow(hexc(0xffb0b0), v3(math.Cos(a)*r, math.Sin(a)*r, z+0.02), v3(math.Cos(a)*r+0.01, math.Sin(a)*r, z+0.03), v3(math.Cos(a)*r, math.Sin(a)*r+0.01, z+0.035))
		}
	case NSheep:
		m.SetMat(MatFur)
		w := hexc(0xf0ece0)
		for _, p := range [][4]float64{{-0.1, 0, 0.18, 0.08}, {0.0, 0.03, 0.19, 0.085}, {0.08, -0.02, 0.18, 0.075}, {-0.02, -0.05, 0.17, 0.07}, {0.03, 0.05, 0.16, 0.065}} {
			m.Sphere(p[0], p[1], p[2], p[3], 7, w.Scale(0.95+p[3]))
		}
		m.SetMat(MatFlat)
		for _, lg := range [][2]float64{{0.08, 0.04}, {0.08, -0.04}, {-0.1, 0.04}, {-0.1, -0.04}} {
			m.Begin(1)
			m.Rod(v3(lg[0], lg[1], 0.12), v3(lg[0], lg[1], 0), 0.014, 0.012, 4, hexc(0x2a2a2a))
		}
		m.Begin(1)
		m.Ellipsoid(v3(0.13, 0, 0.2), v3(0.22, 0, 0.17), 0.04, 7, hexc(0x2a2a2a))
		m.Face(hexc(0x2a2a2a), v3(0.15, 0.03, 0.22), v3(0.14, 0.08, 0.2), v3(0.16, 0.03, 0.19))
		m.Face(hexc(0x2a2a2a), v3(0.15, -0.03, 0.22), v3(0.14, -0.08, 0.2), v3(0.16, -0.03, 0.19))
	case NDeer:
		m.SetMat(MatFur)
		c := hexc(0x9a6a3a)
		m.Ellipsoid(v3(-0.19, 0, 0.31), v3(0.17, 0, 0.33), 0.085, 9, c)
		m.SetMat(MatFlat)
		m.Ellipsoid(v3(-0.15, 0, 0.27), v3(0.12, 0, 0.28), 0.06, 7, hexc(0xe8dcc8))
		m.SetMat(MatFur)
		for _, lg := range [][3]float64{{0.11, 0.04, 1}, {0.11, -0.04, -1}, {-0.14, 0.04, -1}, {-0.14, -0.04, 1}} {
			m.Begin(1)
			knee := v3(lg[0]+0.01*lg[2], lg[1], 0.14)
			m.Rod(v3(lg[0], lg[1], 0.28), knee, 0.02, 0.013, 5, c.Scale(0.85))
			m.Rod(knee, v3(lg[0], lg[1], 0), 0.012, 0.009, 4, c.Scale(0.75))
		}
		m.Begin(1)
		m.Rod(v3(0.14, 0, 0.34), v3(0.22, 0, 0.5), 0.035, 0.026, 6, c)
		m.Ellipsoid(v3(0.19, 0, 0.53), v3(0.31, 0, 0.49), 0.03, 7, c)
		m.SetMat(MatFlat)
		ant := hexc(0xd8ccb0)
		for _, d := range []float64{-1, 1} {
			b := v3(0.21, d*0.02, 0.56)
			t := b.Add(v3(-0.04, d*0.08, 0.16))
			m.Rod(b, t, 0.007, 0.004, 3, ant)
			m.Rod(lerp3(b, t, 0.4), lerp3(b, t, 0.4).Add(v3(0.05, d*0.02, 0.06)), 0.005, 0.003, 3, ant)
			m.Rod(lerp3(b, t, 0.7), lerp3(b, t, 0.7).Add(v3(-0.04, d*0.03, 0.05)), 0.005, 0.003, 3, ant)
			m.Face(c, v3(0.2, d*0.03, 0.55), v3(0.18, d*0.08, 0.58), v3(0.21, d*0.04, 0.53))
		}
		m.Face(hexc(0xf0e8d8), v3(-0.2, -0.02, 0.36), v3(-0.2, 0.02, 0.36), v3(-0.25, 0, 0.3))
	case NBoar:
		m.SetMat(MatFur)
		c := hexc(0x4a3a2e)
		m.Ellipsoid(v3(-0.2, 0, 0.2), v3(0.16, 0, 0.23), 0.12, 9, c)
		m.Sphere(0.05, 0, 0.26, 0.11, 8, c.Scale(1.05))
		for _, lg := range [][2]float64{{0.1, 0.06}, {0.1, -0.06}, {-0.13, 0.06}, {-0.13, -0.06}} {
			m.Begin(1)
			m.Rod(v3(lg[0], lg[1], 0.13), v3(lg[0], lg[1], 0), 0.022, 0.016, 5, c.Scale(0.75))
		}
		m.Begin(1)
		m.Ellipsoid(v3(0.14, 0, 0.22), v3(0.3, 0, 0.16), 0.06, 8, c)
		m.SetMat(MatFlat)
		m.Lathe(0.3, 0, 0.13, 0.04, [][2]float64{{0, 0.03}, {1, 0.03}}, 6, hexc(0x8a6a5a), true)
		for _, d := range []float64{-1, 1} {
			m.Rod(v3(0.27, d*0.03, 0.14), v3(0.31, d*0.05, 0.2), 0.009, 0.003, 4, hexc(0xf0ead8))
			m.Face(c.Scale(0.8), v3(0.17, d*0.03, 0.28), v3(0.15, d*0.06, 0.33), v3(0.19, d*0.04, 0.27))
		}
		// 등 갈기
		for i := 0; i < 5; i++ {
			x := -0.12 + float64(i)*0.06
			m.Face(hexc(0x2a2018), v3(x, 0, 0.33), v3(x+0.05, 0, 0.33), v3(x+0.02, 0, 0.38))
		}
	case NRelic:
		m.Edges = true
		m.SetMat(MatPlank)
		gold := hexc(0xd8b040)
		m.Box(-0.13, -0.09, 0, 0.13, 0.09, 0.13, hexc(0x7a3a2a), hexc(0x8a4a30))
		m.SetMat(MatMetal)
		m.Box(-0.14, -0.1, 0.0, -0.11, 0.1, 0.14, gold, gold)
		m.Box(0.11, -0.1, 0.0, 0.14, 0.1, 0.14, gold, gold)
		m.LatheAxis(v3(-0.135, 0, 0.13), v3(1, 0, 0), 0.27, [][2]float64{{0, 0.095}, {1, 0.095}}, 10, gold.Scale(0.95), true)
		m.SetMat(MatFlat)
		m.Sphere(0, 0.1, 0.12, 0.022, 6, hexc(0xc02040))
		m.Glow(hexc(0xfff0b0), v3(-0.03, 0, 0.25), v3(0.03, 0, 0.25), v3(0, 0, 0.32))
	case NCarcass:
		m.SetMat(MatFur)
		m.Ellipsoid(v3(-0.15, 0, 0.06), v3(0.15, 0, 0.07), 0.07, 7, hexc(0xc89a8a))
		m.SetMat(MatFlat)
		m.Ellipsoid(v3(-0.05, 0.02, 0.1), v3(0.08, 0.02, 0.1), 0.03, 6, hexc(0xb04040))
	case NMonument:
		m.Edges = true
		m.SetMat(MatCut)
		st := hexc(0xc8bca0)
		m.Box(-1.4, -1.4, 0, 1.4, 1.4, 0.15, st.Scale(0.9), st)
		m.Box(-1.1, -1.1, 0.15, 1.1, 1.1, 0.3, st.Scale(0.92), st)
		m.Box(-0.8, -0.8, 0.3, 0.8, 0.8, 0.45, st.Scale(0.94), st)
		m.SetMat(MatMarble)
		m.Begin(2)
		m.Box(-0.35, -0.35, 0.45, 0.35, 0.35, 0.75, hexc(0xe8e0d0), hexc(0xf0ece0))
		m.Frustum(0, 0, 0.75, 1.6, 0.22, 0.12, 4, hexc(0xe8e0d0))
		m.SetMat(MatMetal)
		m.Pyramid(-0.12, -0.12, 0.12, 0.12, 2.35, 0.25, hexc(0xe0b840))
		for _, c := range [][2]float64{{-1.2, -1.2}, {1.2, -1.2}, {-1.2, 1.2}, {1.2, 1.2}} {
			m.Begin(2)
			m.SetMat(MatCut)
			m.Box(c[0]-0.1, c[1]-0.1, 0.15, c[0]+0.1, c[1]+0.1, 0.6, st, st.Scale(1.05))
			m.SetMat(MatFlat)
			m.Glow(hexc(0xffb040), v3(c[0]-0.06, c[1], 0.6), v3(c[0]+0.06, c[1], 0.6), v3(c[0], c[1], 0.78))
		}
	}
	return m
}

// ---- 지형 장식(잔디 포기·꽃·자갈·바위·고사리·갈대) ----

const (
	dTuft = iota
	dFlowers
	dPebbles
	dRock
	dFern
	dReeds
	numDoodads
)

func doodadMesh(kind, v int) *Mesh {
	m := NewMesh()
	rnd := func(i int) float64 { return math.Abs(math.Sin(float64(i*17+v*31) * 1.13)) }
	blades := func(n int, h float64, c RGB) {
		m.SetMat(MatFlat)
		for i := 0; i < n; i++ {
			a := float64(i)*2.4 + float64(v)
			r := 0.03 + 0.05*rnd(i)
			b := v3(math.Cos(a)*r, math.Sin(a)*r, 0)
			lean := v3(math.Cos(a)*0.04, math.Sin(a)*0.04, 0)
			tip := b.Add(lean).Add(v3(0, 0, h*(0.6+0.5*rnd(i+3))))
			side := v3(-math.Sin(a), math.Cos(a), 0).Mul(0.012)
			m.Face(c.Scale(0.8+0.35*rnd(i+7)), b.Add(side), b.Sub(side), tip)
		}
	}
	switch kind {
	case dTuft:
		blades(9, 0.13, hexc(0x5a7a2a))
	case dFlowers:
		blades(6, 0.1, hexc(0x5a7a2a))
		cols := []RGB{hexc(0xf0f0e0), hexc(0xf0d040), hexc(0xa070d0), hexc(0xe06060)}
		c := cols[v%len(cols)]
		for i := 0; i < 5; i++ {
			a := float64(i) * 1.9
			m.Sphere(math.Cos(a)*0.06, math.Sin(a)*0.06, 0.08+0.03*rnd(i), 0.017, 5, c)
		}
	case dPebbles:
		m.SetMat(MatRock)
		for i := 0; i < 4; i++ {
			a := float64(i)*1.7 + float64(v)
			m.rock(math.Cos(a)*0.08, math.Sin(a)*0.08, 0, 0.025+0.015*rnd(i), 0.025, a, 5, hexc(0x9a948a), i)
		}
	case dRock:
		m.SetMat(MatRock)
		m.rock(0, 0, 0, 0.1, 0.09, float64(v), 6, hexc(0x8a867e), v)
		m.rock(0.09, 0.05, 0, 0.05, 0.05, float64(v)+1, 5, hexc(0x96928a), v+3)
	case dFern:
		m.SetMat(MatLeaf)
		for i := 0; i < 6; i++ {
			a := float64(i)/6*2*math.Pi + float64(v)
			d := v3(math.Cos(a), math.Sin(a), 0)
			side := v3(-d.Y, d.X, 0)
			p0 := v3(0, 0, 0.02)
			p1 := d.Mul(0.14).Add(v3(0, 0, 0.1))
			p2 := d.Mul(0.24).Add(v3(0, 0, 0.04))
			m.Face(hexc(0x3a6a2a).Scale(0.9+0.2*rnd(i)), p0, p1.Add(side.Mul(0.04)), p2, p1.Add(side.Mul(-0.04)))
		}
	case dReeds:
		blades(12, 0.3, hexc(0x7a8a3a))
		m.SetMat(MatFlat)
		for i := 0; i < 3; i++ {
			a := float64(i) * 2.1
			m.Rod(v3(math.Cos(a)*0.05, math.Sin(a)*0.05, 0.25), v3(math.Cos(a)*0.05, math.Sin(a)*0.05, 0.33), 0.012, 0.012, 4, hexc(0x6a4a2a))
		}
	}
	return m
}

// doodadAt: 칸마다 정해진(해시) 장식 종류. 없으면 -1.
func doodadAt(t Terrain, x, y int) (int, int) {
	h := uint32(x*73856093) ^ uint32(y*19349663)
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	r := int(h % 1000)
	v := int(h>>10) % 4
	switch t {
	case TGrass, TGrass2:
		switch {
		case r < 55:
			return dTuft, v
		case r < 70:
			return dFlowers, v
		case r < 80:
			return dPebbles, v
		case r < 86:
			return dRock, v
		}
	case TDirt:
		switch {
		case r < 45:
			return dPebbles, v
		case r < 60:
			return dRock, v
		case r < 80:
			return dTuft, v
		}
	case TSand:
		if r < 25 {
			return dPebbles, v
		}
		if r < 35 {
			return dTuft, v
		}
	case TForest:
		if r < 120 {
			return dFern, v
		}
	case TShallow:
		if r < 90 {
			return dReeds, v
		}
	}
	return -1, 0
}
