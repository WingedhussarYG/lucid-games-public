package main

import "math"

var (
	seoulGranite = hexc(0xbdbab0)
	seoulIvory   = hexc(0xe5deca)
	seoulTimber  = hexc(0x983e2c)
	seoulJade    = hexc(0x246356)
	seoulGold    = hexc(0xe0ac55)
	seoulTile    = hexc(0x384c5c)
	seoulSides   = [...]float64{-1, 1}
)

// 단청과 처마, 기왓골, 내림마루를 따로 만든다. 모서리는 솟고 지붕 중앙은 휜다.
func seoulRoof(m *Mesh, x, y, z, w, d, h float64, royal bool) {
	m.SetMat(MatSlate)
	n := 10
	if royal {
		n = 24
	}
	at := func(u, t, side float64) V3 {
		offset := .32 * math.Pow(math.Abs(u), 3) * (1 - .6*t)
		return v3(x+w*u*(1-.38*t), y+d*side*(1-t), z+h*(.31*t+.69*t*t+offset))
	}
	for _, sign := range seoulSides {
		for i := 0; i < n; i++ {
			u, v := float64(2*i)/float64(n)-1, float64(2*i+2)/float64(n)-1
			for j := 0; j < 3; j++ {
				a, b := float64(j)/3, float64(j+1)/3
				m.Face(seoulTile.Scale(.89+.11*float64((i+1)%3)+.04*float64(j)), at(u, a, sign), at(v, a, sign), at(v, b, sign), at(u, b, sign))
			}
			a, b := at(u, 0, sign), at(v, 0, sign)
			dz := v3(0, 0, -h*.12)
			m.Face(hexc(0x859499), a, b, b.Add(dz), a.Add(dz))
			if royal && i%2 == 0 {
				m.Rod(a, a.Add(v3(0, -sign*.006, 0)), .0017, .0017, 5, seoulIvory)
			}
		}
		for _, edge := range seoulSides {
			for j := 0; j < 3; j++ {
				a, b := at(edge, float64(j)/3, sign), at(edge, float64(j+1)/3, sign)
				m.Face(seoulTile.Scale(.83), a, b, v3(x+edge*.90*w, y, z+.11*h))
				m.Rod(a, b, h*.053, h*.055, 5, hexc(0x72838b))
			}
		}
		peak := at(sign, 1, 1)
		m.Rod(v3(x, y, z+h), peak, h*.073, h*.086, 6, hexc(0x80929a))
		if royal {
			m.Rod(peak, peak.Add(v3(sign*h*.08, 0, h*.14)), h*.085, h*.052, 6, hexc(0x596c75))
		}
	}
}

func seoulHall(m *Mesh, x, y, z, w, d, h float64, bays int, royal, open bool) {
	m.SetMat(MatCut)
	m.Box(x-w, y-d, z, x+w, y+d, z+.005, seoulGranite, seoulIvory)
	floor := func(z, w, d, h float64) {
		m.SetMat(MatPlank)
		if !open {
			m.Box(x-w*.9, y-d*.90, z, x+w*.9, y+d*.90, z+h*.84, hexc(0x554436), seoulJade)
		}
		for i := 0; i <= bays; i++ {
			pitch := w * 1.84 / float64(bays)
			px := x - w*.92 + float64(i)*pitch
			for _, sign := range seoulSides {
				py := y + sign*d*.92
				m.Cylinder(px, py, z, h*.94, math.Min(.004, pitch*.09), 6, seoulTimber)
				m.Box(px-.005, py-.005, z+h*.73, px+.005, py+.005, z+h*.93, seoulJade, seoulGold)
			}
			if !open && i < bays {
				a, b := px+pitch*.14, px+pitch*.86
				front := y + .91*d
				m.Face(hexc(0xd5c09a), v3(a, front, z+.20*h), v3(b, front, z+.20*h), v3(b, front, z+.70*h), v3(a, front, z+.70*h))
				for _, t := range []float64{.34, .66} {
					u := a + (b-a)*t
					m.Box(u-.0008, front, z+.20*h, u+.0008, front+.001, z+.70*h, seoulTimber, seoulTimber)
				}
			}
		}
		m.Box(x-w, y-d, z+h*.82, x+w, y+d, z+h, seoulJade, seoulTimber)
		m.Box(x-1.03*w, y-1.04*d, z+h*.89, x+1.03*w, y+1.04*d, z+h*.93, hexc(0x549587), seoulGold)
		seoulRoof(m, x, y, z+h, w*1.18, d*1.26, h*.65, royal)
	}
	floor(z+.005, w, d, h)
	if royal {
		floor(z+.005+h*1.22, w*.78, d*.72, h*.73)
	}
}

// 석축의 세 홍예는 실제로 열린 곡면이다. 가운데 통로를 양쪽보다 높였다.
func seoulSouthGate(m *Mesh) {
	m.SetMat(MatCut)
	for i := -1; i <= 1; i++ {
		x := float64(i) * .081
		r := .020
		if i == 0 {
			r = .025
		}
		for _, s := range seoulSides {
			u, v := x+s*r, x+s*.0405
			m.Box(math.Min(u, v), .381, .009, math.Max(u, v), .454, .071, seoulGranite, seoulIvory)
		}
		p := func(j int, y, e float64) V3 {
			a := math.Pi * float64(j) / 12
			return v3(x+(r+e)*math.Cos(a), y, .031+(r+e)*math.Sin(a))
		}
		for j := 0; j < 12; j++ {
			a, b := p(j, .454, 0), p(j+1, .454, 0)
			m.Face(hexc(0x70665c), a, b, p(j+1, .381, 0), p(j, .381, 0))
			for _, y := range []float64{.381, .454} {
				u, v := p(j, y, 0), p(j+1, y, 0)
				m.Face(seoulGranite, u, v, v3(v.X, y, .071), v3(u.X, y, .071))
			}
			m.Face(seoulIvory.Scale(.90+.09*float64(j%2)), p(j, .455, 0), p(j+1, .455, 0), p(j+1, .455, .006), p(j, .455, .006))
		}
	}
	m.Box(-.125, .379, .069, .125, .456, .075, seoulGranite, seoulIvory)
	seoulHall(m, 0, .416, .075, .108, .031, .033, 5, true, true)
	m.Box(-.031, .449, .110, .031, .453, .124, hexc(0x202829), seoulGold)
	for i := -1; i <= 1; i++ {
		x := .017 * float64(i)
		m.Box(x-.003, .453, .113, x+.003, .454, .121, seoulGold, seoulGold)
	}
	// 월대와 중앙 어도
	for i := 0; i < 4; i++ {
		t := float64(i)
		m.Box(-.102+t*.004, .454, .001, .102-t*.004, .501-t*.007, .003+t*.0023, seoulGranite, seoulIvory)
	}
	m.Box(-.017, .455, .01, .017, .499, .011, seoulGranite, hexc(0xc5b9a2))
	for _, s := range seoulSides {
		x := s * .089
		for j := 0; j < 6; j++ {
			m.Cylinder(x, .455+.006*float64(j), .01, .011, .0024, 6, seoulIvory)
		}
		m.Rod(v3(x, .454, .019), v3(x, .489, .019), .0018, .0018, 5, seoulIvory)
	}
}

func seoulPine(m *Mesh, x, y, z, h float64, seed int) {
	m.SetMat(MatBark)
	m.Rod(v3(x, y, z), v3(x+h*.07, y, z+h*.81), h*.057, h*.032, 6, hexc(0x6b4833))
	m.SetMat(MatLeaf)
	for j := 0; j < 3; j++ {
		a := float64(j)*2.34 + float64(seed)
		c := v3(x+math.Cos(a)*h*.14, y+math.Sin(a)*h*.14, z+h*(.62+float64(j)*.155))
		xteBlob(m, c, h*.27, h*.24, h*.17, 3, 6, .23, seed*41+j, hexc(0x326446).Scale(.88+.13*float64(j)), .51, .10)
	}
}

func seoulPalace(m *Mesh) {
	m.SetMat(MatGround)
	sand := hexc(0xcbbb9a)
	m.Box(-.46, -.457, .009, .46, -.444, .036, seoulGranite, seoulTile)
	m.Box(-.466, -.459, 0, .466, .454, .009, seoulGranite, sand)
	// 외곽 궁장과 궐내각사, 동궁, 교태전 뒤 후원
	for _, s := range seoulSides {
		x := .459 * s
		m.SetMat(MatBrick)
		m.Box(x-.006, -.45, .009, x+.006, .445, .036, seoulGranite, seoulTile)
		u, v := .121*s, .46*s
		m.Box(math.Min(u, v), .431, .009, math.Max(u, v), .445, .037, seoulGranite, seoulTile)
		m.SetMat(MatSlate)
		m.GableY(x-.008, -.45, x+.008, .445, .036, .008, .002, seoulTile, seoulGranite)
		m.GableX(math.Min(u, v), .43, math.Max(u, v), .446, .037, .008, .002, seoulTile, seoulGranite)
		seoulHall(m, .424*s, .405, .014, .032, .029, .031, 3, false, false)
		for j := 0; j < 5; j++ {
			y := -.339 + .14*float64(j)
			if s < 0 && j <= 2 {
				continue
			}
			seoulHall(m, s*.328, y, .009, .069, .027, .03, 5, false, false)
		}
		for j := 0; j < 4; j++ {
			seoulHall(m, s*.215, -.089+float64(j)*.089, .009, .016, .035, .023, 2, false, true)
		}
		for j := 0; j < 9; j++ {
			seoulPine(m, s*(.409+.012*math.Sin(float64(j)*3)), -.37+.089*float64(j), .009, .053+.012*float64(j%3), j)
		}
		for j := 0; j < 5; j++ {
			seoulPine(m, s*(.069+.073*float64(j)), -.397, .009, .07, j+10)
		}
	}
	// 서쪽 연못과 경회루의 돌기둥, 동쪽으로 난 다리
	m.SetMat(MatCut)
	m.Box(-.411, -.238, .009, -.226, .061, .013, seoulGranite, hexc(0x477f7d))
	for j := 0; j < 12; j++ {
		y := -.232 + .024*float64(j)
		x := -.394 + .053*math.Mod(float64(j)*.73, 2)
		m.Box(x, y, .013, x+.019, y+.002, .014, hexc(0x88b5a1), hexc(0x88b5a1))
	}
	m.Box(-.389, -.147, .013, -.245, -.019, .019, seoulGranite, seoulIvory)
	for i := -3; i <= 3; i++ {
		for j := -2; j <= 2; j++ {
			m.Cylinder(-.317+.019*float64(i), -.083+.021*float64(j), .019, .032, .003, 6, seoulIvory)
		}
	}
	for _, y := range []float64{-.122, -.083, -.044} {
		m.Box(-.249, y-.007, .014, -.222, y+.007, .019, seoulGranite, seoulIvory)
	}
	seoulHall(m, -.317, -.083, .051, .068, .047, .039, 6, false, true)
	// 강녕전과 교태전
	seoulHall(m, 0, -.303, .01, .092, .036, .039, 7, false, false)
	seoulHall(m, 0, -.198, .01, .105, .034, .037, 7, false, false)
	for _, s := range seoulSides {
		for j := 0; j < 2; j++ {
			seoulHall(m, .153*s, -.31+.11*float64(j), .01, .032, .032, .029, 3, false, false)
		}
	}
	// 근정전의 이중 월대, 답도, 품계석
	m.SetMat(MatCut)
	m.Box(-.192, -.127, .009, .192, .141, .011, seoulGranite, hexc(0xb8afa1))
	for k := -5; k <= 5; k++ {
		x := float64(k) * .033
		m.Box(x, -.125, .011, x+.001, .14, .012, seoulGranite, seoulGranite)
	}
	m.Box(-.133, -.115, .012, .133, .039, .029, seoulGranite, seoulIvory)
	m.Box(-.113, -.103, .029, .113, .029, .044, seoulGranite, seoulIvory)
	m.Box(-.02, .035, .012, .02, .365, .014, seoulGranite, seoulIvory)
	for _, s := range seoulSides {
		x := s * .127
		for j := 0; j <= 8; j++ {
			m.Cylinder(x, -.108+.017*float64(j), .029, .014, .0024, 6, seoulIvory)
		}
		m.Rod(v3(x, -.108, .041), v3(x, .031, .041), .0018, .0018, 5, seoulIvory)
		for j := 0; j < 7; j++ {
			y := .062 + .012*float64(j)
			m.Box(.053*s-.003, y, .012, .053*s+.003, y+.003, .023, seoulGranite, seoulIvory)
		}
	}
	for _, x := range []float64{-.079, 0, .079} {
		for j := 0; j < 7; j++ {
			y := .058 - float64(j)*.0047
			m.Box(x-.014, .019, .012, x+.014, y, .017+float64(j)*.0046, seoulGranite, seoulIvory)
		}
	}
	seoulHall(m, 0, -.038, .044, .099, .051, .058, 5, true, false)
	// 근정문, 영제교, 흥례문, 광화문
	for _, y := range []float64{.151, .286} {
		for _, s := range seoulSides {
			m.SetMat(MatPlank)
			x := s * .145
			m.Box(x-.065, y-.01, .009, x+.065, y+.01, .032, seoulTimber, seoulJade)
			m.GableX(x-.066, y-.014, x+.066, y+.014, .033, .013, .003, seoulTile, seoulIvory)
		}
		seoulHall(m, 0, y, .011, .072, .023, .031, 3, true, true)
	}
	m.SetMat(MatCut)
	m.Box(-.206, .203, .01, .204, .223, .015, seoulGranite, hexc(0x629991))
	m.Box(-.034, .191, .015, .034, .235, .021, seoulGranite, seoulIvory)
	for _, s := range seoulSides {
		m.Box(.031*s-.002, .191, .021, .031*s+.002, .235, .03, seoulGranite, seoulIvory)
	}
	seoulSouthGate(m)
}
