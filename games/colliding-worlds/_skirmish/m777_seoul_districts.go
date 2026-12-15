package main

import "math"

// 먼저 도로와 각 본진, 확장 부지를 확정한 뒤 실제 빈 필지에 맞는 크기의
// 건물군을 넣는다. 인접한 건물군 사이에는 적어도 한 칸의 통행로가 남는다.
func (c *mapCtx) seoulInfill(b jongnoFrame) {
	n, m := c.n, c.m
	taken := make([]bool, n*n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := m.I(x, y)
			u, v := (float64(x)+.5-b.x)/b.s, (float64(y)+.5-b.y)/b.s
			park := math.Hypot((u-2.77)*1.25, v-.54) < .41 || math.Hypot(u+.27, v-1.82) < .23 || math.Hypot(u-.48, v-2.185) < .18
			ridge := int(m.Relief[y*(n+1)+x]) > n/4
			taken[i] = c.lanes[i] || m.Occ[i] != 0 || !isLandT(m.T[i]) || park || ridge || v < -1.57
		}
	}
	reserve := func(x, y, fp int) {
		for j := max(0, y-1); j < min(n, y+fp+1); j++ {
			for i := max(0, x-1); i < min(n, x+fp+1); i++ {
				taken[m.I(i, j)] = true
			}
		}
	}
	for _, o := range c.g.megas {
		if o.K != mkSeoulSquare {
			reserve(int(o.X), int(o.Y), int(o.FP))
		}
	}
	// 큰 업무·주거 단지를 먼저 놓는다. 큰길 사이에 남은 좁은 필지는 상점과 한옥으로 쓴다.
	sizes := [3]int{int(math.Round(b.s * .344)), int(math.Round(b.s * .217)), int(math.Round(b.s * .133))}
	for pass, fp := range sizes {
		for row := 0; row < n-fp-1; row++ {
			y := 1 + (row+n/3+pass*13)%(n-fp-1)
			for col := 0; col < n-fp-1; col++ {
				x := 1 + (col+n/2+pass*31)%(n-fp-1)
				if taken[m.I(x, y)] {
					continue
				}
				cx, cy := float64(x)+.5*float64(fp), float64(y)+.5*float64(fp)
				u, v := (cx-b.x)/b.s, (cy-b.y)/b.s
				h := int(uint32((x*73856093)^(y*19349663)^(pass*83492791)) % 997)
				if pass == 0 && (v < -.36 || (u > 1.36 && v < 1.08) || h%7 == 0) {
					continue
				}
				if pass == 2 && h%8 == 0 {
					continue
				}
				free := true
				for j := y; j < y+fp && free; j++ {
					for i := x; i < x+fp; i++ {
						if taken[m.I(i, j)] {
							free = false
							break
						}
					}
				}
				if !free {
					continue
				}
				// 북촌과 서촌, 인사동의 기와 지붕. 도로변은 저층 상가에서 사무동과 주거동으로 바뀐다.
				kind := 21 + h%4
				switch {
				case v < .04 && u > -1.55 && u < 1.53 || u > 1.38 && u < 2.26 && v < .86:
					kind = 17 + h%2
				case pass == 0 && v > 1.82 && (u < -1.2 || u > 1.97):
					kind = 25 + h%3
				case pass == 0 && math.Abs(u) < 1.4 || pass == 1 && v > .72 && v < 1.26:
					kind = 28 + h%4
				case pass == 0 || pass == 1 && v > 1.55 && h%2 == 1:
					kind = h % 12
				}
				reserve(x, y, fp)
				c.marker(cx, cy, fp, mkSeoulBlock, kind, 1)
				// 간선도로와 공원은 그대로 두고 블록 안의 흙과 수풀만 보도 색으로 맞춘다.
				for j := y; j < y+fp; j++ {
					for i := x; i < x+fp; i++ {
						m.T[m.I(i, j)] = TGrass2
					}
				}
			}
		}
	}
}

// 21–24 골목 상가, 25–27 주거 단지, 28–31 세종대로와 종로의 업무동.
func seoulFrontage(m *Mesh, v int) {
	glass := []RGB{hexc(0x456977), hexc(0x69818e), hexc(0x465b6a), hexc(0x486d83)}
	walls := []RGB{hexc(0xcdbfa6), hexc(0xb47963), hexc(0xc7c8bd), hexc(0x979992), hexc(0x8d7b71)}
	fascia := []RGB{hexc(0x97392d), hexc(0x2f7269), hexc(0xd8993e), hexc(0x315a84)}
	kerb, top := hexc(0x878e92), hexc(0xc4c2b9)
	m.SetMat(MatCut)
	m.Box(-.485, -.485, 0, .485, .485, .013, kerb, top)
	// 외벽에서 살짝 물린 창, 층별 띠, 차양, 출입구와 옥상 설비.
	house := func(x, y, w, d, rise float64, floors, index int) {
		c := walls[(index+v)%len(walls)]
		g := glass[(index+v)%4]
		shade := fascia[(v+3*index)%4]
		if v >= 25 && v < 28 {
			c = c.Mix(seoulIvory, .68)
		}
		m.SetMat(MatCut)
		m.Box(x-w, y-d, .013, x+w, y+d, .084, c.Scale(.72), c)
		m.SetMat(MatGlass)
		m.Box(x-w*.86, y+d, .016, x+w*.86, y+d+.003, .064, g.Scale(.78), g)
		m.SetMat(MatPanel)
		m.Box(x-w*.12, y+d+.003, .014, x+w*.12, y+d+.009, .063, kerb, g)
		m.Box(x-w, y+d, .064, x+w, y+d+.031, .083, shade, shade.Scale(1.13))
		z := .084
		for j := 0; j < floors; j++ {
			if v >= 28 && (j == floors-4 || j == floors-2) {
				w *= .875
				d *= .92
			}
			m.SetMat(MatGlass)
			m.Box(x-w, y-d, z, x+w, y+d, z+.76*rise, g.Scale(.93+.042*float64((j+index)%4)), c)
			m.SetMat(MatPanel)
			m.Box(x-w-.003, y-d-.003, z+.76*rise, x+w+.003, y+d+.003, z+rise, c, c)
			z += rise
		}
		// 연속 수직 창틀과 벽체가 저층 골목, 아파트 및 유리 사무동을 구분한다.
		frame := .009
		if v >= 28 {
			frame = .005
		}
		for k := -2; k <= 2; k++ {
			t := float64(k) * .457
			m.Box(x+t*w-frame, y+d, .084, x+t*w+frame, y+d+.005, z, c, c)
			m.Box(x+w, y+t*d-frame, .084, x+w+.005, y+t*d+frame, z, c, c)
		}
		m.SetMat(MatMetal)
		m.Box(x-w*.68, y-d*.73, z, x+w*.12, y+d*.033, z+.039, kerb, c)
		m.Box(x+.21*w, y+.27*d, z, x+w*.68, y+d*.76, z+.021, kerb, top)
		m.Cylinder(x+.448*w, y+.51*d, z+.021, .008, .14*math.Min(w, d), 8, g.Scale(.58))
	}
	switch {
	case v < 25:
		for row := 0; row < 2; row++ {
			for col := 0; col < 3; col++ {
				a := row*3 + col
				house(float64(col-1)*.295, -.222+.437*float64(row), .136, .172, .071, 1+(v*5+a*7)%4, a)
			}
		}
	case v < 28:
		for i := -1; i <= 1; i++ {
			house(0, .287*float64(i), .369, .093, .039, 11+(i+v)%5, i+1)
		}
	default:
		house(-.208, 0, .184, .341, .045, 14+(v-28)*2, 0)
		house(.212, -.121, .19, .237, .046, 10+v%5, 1)
		house(.21, .264, .186, .114, .047, 4+v%4, 2)
	}
	for i := 0; i < 3; i++ {
		seoulPine(m, -.414+.401*float64(i), .454, .014, .094, i+v)
	}
}
