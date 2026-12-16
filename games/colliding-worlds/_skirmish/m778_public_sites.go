package main

import "math"

// 공개판 원래 배치의 장방형 본채와 오른쪽 둥근 탑, 앞뒤 성벽을 기준으로
// 창호와 석재, 지붕을 붙인다. 지형, 점유 칸과 시작 위치는 변경하지 않는다.
type sitePainter struct {
	m                               *Mesh
	stone, trim, slate, wood, glass RGB
	variant                         int
}

func publicPainter(m *Mesh, o megaObj) sitePainter {
	a := sitePainter{m, hexc(0x747a79), hexc(0xa8ada1), hexc(0x506174), hexc(0x775948), hexc(0x243a48), int(o.V)}
	if o.K == mkFrostward || o.K >= mkIceVault251 && o.K <= mkIceHarbor251 {
		a.stone, a.trim, a.slate, a.glass = hexc(0x80949b), hexc(0xcad6d7), hexc(0x497584), hexc(0x24516c)
	} else if o.K == mkTifelit {
		a.stone, a.trim, a.slate, a.glass = hexc(0x8e735d), hexc(0xb89d79), hexc(0x645952), hexc(0x4a2b24)
	}
	return a
}

// 벽면을 따라 바깥쪽으로 돌출된 모서리와 줄눈을 한 단씩 엇갈리게 쌓는다.
func (a sitePainter) courses(x0, y0, x1, y1, z, h float64, rows, cols int) {
	m := a.m
	m.SetMat(MatBrick)
	for side := 0; side < 4; side++ {
		for j := 0; j < rows; j++ {
			offset := .48 * float64(j%2)
			z0 := z + h*float64(j)/float64(rows)
			z1 := z0 + .91*h/float64(rows)
			for i := 0; i <= cols; i++ {
				t0, t1 := math.Max(0, (float64(i)-offset)/float64(cols)), math.Min(1, (float64(i)+.952-offset)/float64(cols))
				if t0 >= t1 {
					continue
				}
				noise := xteH(a.variant+31*side, 113*i+j)
				d := .001 + .002*noise
				c := a.stone.Scale(.91 + .214*noise)
				if j == rows-1 {
					c = c.Mix(a.trim, .46)
				}
				u, v := x0+(x1-x0)*t0, x0+(x1-x0)*t1
				w, r := y0+(y1-y0)*t0, y0+(y1-y0)*t1
				switch side {
				case 0:
					m.Box(u, y0-d, z0, v, y0, z1, c, c)
				case 1:
					m.Box(u, y1, z0, v, y1+d, z1, c, c)
				case 2:
					m.Box(x0-d, w, z0, x0, r, z1, c, c)
				case 3:
					m.Box(x1, w, z0, x1+d, r, z1, c, c)
				}
			}
		}
	}
}
func (a sitePainter) openings(x0, y0, x1, y1, z, h float64, bays, tiers int) {
	m := a.m
	for j := 0; j < tiers; j++ {
		low, high := z+(float64(j)+.22)*h/float64(tiers), z+(float64(j)+.8)*h/float64(tiers)
		for i := 0; i < bays; i++ {
			f := (float64(i) + .5) / float64(bays)
			w := math.Min(x1-x0, y1-y0) * .25 / float64(bays)
			x, y := x0+(x1-x0)*f, y0+(y1-y0)*f
			c := a.glass
			if (i*13+j*3+a.variant)%5 == 0 {
				c = c.Mix(hexc(0xffc883), .52)
			}
			for _, s := range []float64{-1, 1} {
				xx, yy := (x0+x1)*.5+s*((x1-x0)*.5+.0038), (y0+y1)*.5+s*((y1-y0)*.5+.0038)
				m.SetMat(MatGlass)
				m.WinY(yy-.012, x, low, high, 2*w, c, true)
				m.WinX(xx-.012, y, low, high, 2*w, c, true)
				m.SetMat(MatCut)
				m.Box(x-w*1.32, yy-.004, low-.004, x+w*1.32, yy+.004, low+.001, a.trim, a.trim)
				m.Box(xx-.004, y-w*1.32, low-.004, xx+.004, y+w*1.32, low+.001, a.trim, a.trim)
				m.SetMat(MatPlank)
				m.Box(x-.0015, yy-.0012, low, x+.0015, yy+.0012, high, a.wood, a.wood)
				m.Box(xx-.0012, y-.0015, low, xx+.0012, y+.0015, high, a.wood, a.wood)
			}
		}
	}
}
func (a sitePainter) tiles(x0, y0, x1, y1, z, h float64, count int) {
	m := a.m
	m.SetMat(MatSlate)
	e := [4]V3{v3(x0, y0, z), v3(x1, y0, z), v3(x1, y1, z), v3(x0, y1, z)}
	tip := v3((x0+x1)/2, (y0+y1)/2, z+h)
	for k, start := range e {
		end := e[(k+1)%4]
		for row := 0; row < count; row++ {
			n := 2*(count-row) + 1
			p := float64(row) / float64(count)
			q := float64(row+1) / float64(count)
			for j := 0; j < n; j++ {
				lo, hi := float64(j)/float64(n), float64(j)/float64(n)+.954/float64(n)
				u, v := lerp3(start, end, lo), lerp3(start, end, hi)
				left, right := lerp3(u, tip, p), lerp3(v, tip, p)
				left.Z += .004
				right.Z += .004
				col := a.slate.Scale(.844 + .27*xteH(7*k+a.variant, 273*row+j))
				if row == count-1 {
					m.Face(col, left, right, tip)
				} else {
					lift := v3(0, 0, .001)
					m.Face(col, left, right, lerp3(v, tip, q).Add(lift), lerp3(u, tip, q).Add(lift))
				}
			}
		}
		m.Rod(start, tip, .0049, .0038, 7, a.trim)
		m.Rod(start, end, .0045, .0045, 7, a.wood)
	}
}

// 원형 탑의 띠돌, 나선형으로 엇갈리는 창과 돌출된 처마.
func (a sitePainter) turret(x, y, z, h, r float64, levels, n int) {
	m := a.m
	for j := 0; j < levels; j++ {
		bottom := z + h*float64(j)/float64(levels)
		top := bottom + h/float64(levels)
		m.SetMat(MatCut)
		m.Lathe(x, y, bottom, top-bottom, [][2]float64{{0, r * 1.07}, {.074, r * 1.07}, {.14, r}, {.90, r}, {.945, r * 1.048}, {1, r * 1.07}}, n, a.stone.Scale(.98+.062*float64(j%2)), false)
		for i := 0; i < n; i++ {
			ang := 2 * math.Pi * (float64(i) + .5*float64(j%2)) / float64(n)
			pt := func(offset, t, k float64) V3 {
				return v3(x+r*k*math.Cos(ang+offset), y+r*k*math.Sin(ang+offset), bottom+t*(top-bottom))
			}
			if i%3 == 0 {
				m.SetMat(MatGlass)
				m.Face(a.glass, pt(-.105, .26, 1.014), pt(.105, .26, 1.014), pt(.105, .68, 1.014), pt(0, .8, 1.014), pt(-.105, .68, 1.014))
				m.Rod(pt(-.13, .256, 1.014), pt(.13, .256, 1.014), r*.045, r*.045, 5, a.trim)
			} else {
				m.SetMat(MatBrick)
				m.Face(a.trim.Scale(.86), pt(-.019, .146, 1.006), pt(.019, .146, 1.006), pt(.019, .899, 1.006), pt(-.019, .899, 1.006))
			}
		}
	}
}
func (a sitePainter) parapet(y, z float64, n int) {
	m := a.m
	m.SetMat(MatCut)
	m.Box(-.328, y-.023, z-.004, .29, y+.023, z+.009, a.stone, a.trim)
	for i := 0; i < n; i++ {
		x := -.317 + .585*float64(i)/float64(n-1)
		m.Box(x-.012, y-.019, z+.008, x+.012, y+.019, z+.036, a.stone, a.trim)
		m.Box(x-.014, y-.021, z+.033, x+.014, y+.021, z+.04, a.trim, a.trim)
	}
}
func (a sitePainter) pennant(x, y, z, h float64, col RGB) {
	m := a.m
	m.SetMat(MatMetal)
	m.Rod(v3(x, y, z), v3(x, y, z+h), .0038, .0026, 7, a.trim)
	m.SetMat(MatCloth)
	for i := 0; i < 7; i++ {
		at := func(j int, d float64) V3 {
			t := float64(j) / 7
			return v3(x+t*h*.616, y+.011*math.Sin(7*t), z+h*(.95-.054*t-d*(1-.47*t)))
		}
		m.Face(col, at(i, 0), at(i+1, 0), at(i+1, .29), at(i, .29))
		m.Face(a.trim, at(i, .29), at(i+1, .29), at(i+1, .335), at(i, .335))
	}
}
func (a sitePainter) bastion(o megaObj) {
	m := a.m
	h := .18 + .045*float64(int(o.V)%3)
	if o.K == mkFrostward || o.K == mkRainkeep {
		h = .31
	}
	major := o.K == mkRainkeep || o.K == mkTifelit && o.V == 0
	n := 3
	if o.K == mkFrostward || o.K == mkTifelit && (o.V == 16 || o.V == 17) {
		n = 6
	}
	if major {
		n = 10
	}
	a.courses(-.24, -.18, .11, .12, .045, h-.045, n, n+2)
	a.openings(-.24, -.18, .11, .12, .045, h-.045, n/2+1, max(1, n/3))
	a.tiles(-.27, -.21, .14, .15, h, .11, n+2)
	a.turret(.22, .16, .045, h+.14, .068, n/2+1, 15)
	a.pennant(.22, .16, h+.31, .078, a.slate.Mix(a.trim, .18))
	for _, y := range []float64{-.233, .257} {
		a.parapet(y, .13, 10)
		if n >= 6 {
			a.courses(-.32, y-.017, .28, y+.017, .045, .084, n/2, n+3)
		}
	}
	m.SetMat(MatPlank)
	m.Box(-.138, .12, .045, -.033, .136, .135, a.wood, a.wood)
	for j := 0; j < 7; j++ {
		x := -.134 + .014*float64(j)
		m.Box(x, .136, .046, x+.011, .141, .132, a.wood.Scale(1.25), a.trim)
	}
	for j := 0; j < 5; j++ {
		z := .045 + .009*float64(j)
		y := .217 - .015*float64(j)
		m.Box(-.149, y, .045, -.02, y+.015, z+.009, a.stone, a.trim)
	}
	if major {
		a.courses(-.38, -.30, .32, .29, 0, .045, 4, 19)
		for _, x := range []float64{-.295, .235} {
			m.Cylinder(x, -.231, .035, .16, .046, 18, a.stone)
			a.turret(x, -.231, .035, .16, .046, 3, 18)
			m.Cone(x, -.231, .195, .094, .06, 14, a.slate)
		}
		a.pennant(-.065, -.03, h+.104, .143, hexc(0x997742))
	}
	if o.K == mkTusevoAbbey251 || o.K == mkIceBabebek251 {
		a.turret(-.237, .180, .043, .31, .034, 3, 12)
		m.Cone(-.237, .180, .353, .083, .048, 12, a.slate)
	}
	if o.K == mkTusevoTower251 || o.K == mkIceOutpost251 || o.K == mkTusevoGarrison251 {
		a.pennant(-.061, -.017, h+.103, .174, hexc(0x956445))
	}
	if o.K == mkIceForge251 || o.K == mkTusevoMine251 {
		for i := 0; i < 2; i++ {
			x := .18 + .073*float64(i)
			a.turret(x, -.12, .045, .23+.12*float64(i), .031, 3, 12)
		}
	}
	if o.K == mkTusevoVillage251 || o.K == mkIceSonu251 || o.K == mkIceVault251 || o.K == mkIceBabebek251 {
		m.Box(.144, -.16, .045, .265, .012, .142, a.stone, a.trim)
		a.tiles(.132, -.17, .281, .024, .142, .066, 4)
	}
}

func publicSiteDetails(m *Mesh, o megaObj) {
	a := publicPainter(m, o)
	m.SetMat(MatCut)
	if o.K == mkTifelit && o.V >= 18 && a.coast(o) {
		return
	}
	switch o.K {
	case mkRainkeep:
		portCity30(m, int(o.V))
		return
	case mkTifelit:
		if o.V == 0 || o.V == redcoastCapital251 || o.V == redcoastGate251 {
			coastFort30(m, int(o.V))
			return
		}
	case mkTemplePrime:
		quarry27Temple(m)
		return
	case mkThresholdTower:
		windGate30(m)
		return
	case mkFrostward:
		iceThrone251(m)
		return
	case mkPlaguehostWall, mkPlaguehostGate:
		frostwardWall27(m, o.K == mkPlaguehostGate, int(o.V)/4)
		return
	}
	publicMapLandmark(m, o)
	switch o.K {
	case mkIbrebelRuin, mkStuttgartBlock, mkStuttgartPower:
		a.works(o)

	case mkLigiSpire:
		for i := 0; i < 6; i++ {
			t := .96 * float64(i)
			f := WorldFrame().At(.18*math.Cos(t), .18*math.Sin(t), 0)
			quarry27Crystal(m, f, .082, .19+.045*float64(i%4), .042, t, hexc(0x699eaf), hexc(0xbed8e5))
			quarry27Rock(m, f, .107, .095, .046, t, a.stone, a.trim)
		}
	case mkIceCliff251, mkTusevoRock251, mkTusevoCairn251:
		for i := 0; i < 5; i++ {
			t := 1.28 * float64(i)
			quarry27Rock(m, WorldFrame().At(.22*math.Cos(t), .2*math.Sin(t), 0), .182, .159, .223+.112*float64(i%3), t+float64(o.V), a.stone, a.trim)
		}
	case mkTusevoBridge251:
		a.span()
	case mkIceHarbor251:
		a.harbour()
	case mkTusevoFarm251, mkTusevoLogging251, mkIceLists251:
		a.terraces(o)
	default:
		a.bastion(o)
	}
}
