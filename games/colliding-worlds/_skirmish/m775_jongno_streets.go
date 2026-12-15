package main

import "math"

// 차선, 보도와 수변 산책로를 바닥에 그린다. 길을 타일 경계에서 잘라 화면 밖
// 구간은 렌더링하지 않고, 유닛의 그림자와 선택 표시보다 아래에 배치한다.
func jongnoStreetMesh(m *Mesh, o megaObj) {
	v := int(o.V)
	m.SetMat(MatGround)
	cx, cy := float64(v%6-2), float64(v/6)-.5
	sx, sy := math.Max(0, float64(o.H)/float64(o.FP)), math.Max(0, -float64(o.H)/float64(o.FP))
	paint := func(col RGB, z float64, pts ...V3) {
		for _, n := range []V3{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
			if len(pts) < 3 {
				return
			}
			dot := func(p V3) float64 { return (p.X-cx)*n.X + (p.Y-cy)*n.Y - .5001 + math.Max(0, n.X*sx+n.Y*sy) }
			clipped := make([]V3, 0, len(pts)+2)
			a := pts[len(pts)-1]
			for _, b := range pts {
				da, db := dot(a), dot(b)
				if (da < 0) != (db < 0) {
					t := da / (da - db)
					clipped = append(clipped, v3(a.X+t*(b.X-a.X), a.Y+t*(b.Y-a.Y), 0))
				}
				if db < 0 {
					clipped = append(clipped, b)
				}
				a = b
			}
			pts = clipped
		}
		if len(pts) < 3 {
			return
		}
		for i := range pts {
			pts[i] = v3(pts[i].X-cx+sx, pts[i].Y-cy+sy, z)
		}
		m.Face(col, pts...)
	}
	strip := func(a jongnoLine, offset, width, begin, end, z float64, color RGB) {
		dx, dy := a.u-a.x, a.v-a.y
		l := math.Hypot(dx, dy)
		at := func(t, d float64) V3 { return v3(a.x+t*dx-dy*d/l, a.y+t*dy+dx*d/l, 0) }
		p, q := offset-width/2, offset+width/2
		paint(color, z, at(begin, p), at(end, p), at(end, q), at(begin, q))
	}
	asphalt, white, gold := hexc(0x464f59), hexc(0xe0dfd5), hexc(0xf8bd51)
	// 가로수 사이 보도와 차도, 정지선, 버스차로와 중앙선
	for _, a := range jongnoRoads {
		if math.Min(a.x, a.u) > cx+.61 || math.Max(a.x, a.u) < cx-.61 || math.Min(a.y, a.v) > cy+.61 || math.Max(a.y, a.v) < cy-.61 {
			continue
		}
		l := math.Hypot(a.x-a.u, a.y-a.v)
		strip(a, 0, a.w+.037, -.009/l, 1+.009/l, .0011, seoulGranite)
		strip(a, 0, a.w, -.005/l, 1+.005/l, .002, asphalt)
		if a.w < .053 {
			continue
		}
		for _, sg := range seoulSides {
			strip(a, sg*(a.w/2-.003), .0019, 0, 1, .003, white)
			if a.w < .09 {
				continue
			}
			strip(a, sg*.002, .0016, 0, 1, .003, gold)
			for d := .012; d < l-.018; d += .042 {
				strip(a, sg*a.w*.26, .0019, d/l, (d+.019)/l, .003, white)
			}
			if a.w > .122 {
				strip(a, sg*.053, .0023, 0, 1, .003, hexc(0x209fd8))
			}
		}
	}
	cross := func(x, y, w, h float64) {
		band := jongnoLine{x: x - w/2, y: y, u: x + w/2, v: y}
		strip(band, 0, h, 0, 1, .0036, asphalt)
		crossing := func(a jongnoLine, r float64) {
			for i := -5; i <= 5; i++ {
				strip(a, r*.082*float64(i), .0049, 0, 1, .0045, white)
			}
		}
		for _, sg := range seoulSides {
			xx, yy := x+(w/2+.026)*sg, y+(h/2+.026)*sg
			crossing(jongnoLine{x: xx - .017, y: y, u: xx + .017, v: y}, h)
			if y > .09 || sg > 0 {
				crossing(jongnoLine{x: x, y: yy - .017, u: x, v: yy + .017}, w)
			}
		}
	}
	if cy == .5 || cy == 1.5 {
		cross(.23, .064, .14, .109)
		cross(.23, 1.055, .14, .119)
		cross(1.39, 1.055, .087, .119)
		cross(1.89, 1.043, .084, .119)
		cross(2.30, 1.03, .068, .119)
	}
	if cy == 1.5 && cx >= 0 {
		// 청계광장, 청계천의 두 산책로, 낮은 낙차와 디딤돌
		for i := 0; i < 106; i++ {
			x := .34 + .03*float64(i)
			y := cheonggye(x)
			if math.Abs(x-cx) > .55 {
				continue
			}
			a := jongnoLine{x: x, y: y, u: x + .03, v: cheonggye(x + .03)}
			strip(a, 0, .165, -.028, 1.028, .0046, hexc(0xb5aba0))
			for _, sg := range seoulSides {
				strip(a, sg*.042, .014, -.03, 1.03, .005, hexc(0x80995a))
				strip(a, sg*.063, .012, -.03, 1.03, .005, hexc(0xd9cbb5))
				strip(a, sg*.036, .004, -.03, 1.03, .0055, seoulGranite)
			}
			strip(a, 0, .068, -.04, 1.04, .0058, hexc(0x378c96).Scale(.91+.043*float64(i%5)))
			strip(a, .019*math.Sin(float64(i)), .003, .19, .89, .0061, hexc(0x96ccc7))
			if i%19 == 1 || i < 4 {
				strip(a, 0, .062, .32, .51, .0063, hexc(0xd3e9db))
			}
		}
		for i, x := range jongnoBridges {
			if math.Abs(x-cx) > .6 {
				continue
			}
			y := cheonggye(x)
			a := jongnoLine{x: x, y: y - .091, u: x, v: y + .091}
			color := asphalt
			if i == 0 {
				color = hexc(0xa19381)
			}
			strip(a, 0, .117, 0, 1, .0068, color)
			for _, sg := range seoulSides {
				strip(a, sg*.055, .008, 0, 1, .007, seoulIvory)
				if i > 0 {
					strip(a, sg*.002, .002, 0, 1, .0071, gold)
				}
				for k := 0; k < 9; k++ {
					d := float64(k) / 9
					strip(a, sg*.055, .013, d, d+.042, .0075, seoulGranite)
				}
			}
		}
	}
	if cy == 2.5 {
		// 서울광장 타원 잔디와 바깥 보행 띠
		for i, col := range []RGB{seoulIvory, hexc(0x6b9948)} {
			var p []V3
			for j := 0; j < 36; j++ {
				t := math.Pi * float64(j) / 18
				p = append(p, v3(.484+(.157-.022*float64(i))*math.Cos(t), 2.098+(.101-.015*float64(i))*math.Sin(t), 0))
			}
			paint(col, .004+.001*float64(i), p...)
		}
	}
}
