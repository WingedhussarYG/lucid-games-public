package main

import "math"

// 국내성의 돌쌓기와 고구려 성곽도의 목조 문루를 4칸 터에 재구성한다.
func goguryeoFortress(m *Mesh, c *eaCiv, pc RGB) {
	stone := hexc(0x9a9383)
	// 정문 왼쪽에서 시작해 성을 돌아 오른쪽 문설주에서 끝난다.
	// 굴곡진 서벽, 돌출된 치 두 곳과 앞마당이 한 성벽으로 이어진다.
	wall := []V3{
		{1.45, 3.38, .86}, {.94, 3.38, .86}, {.88, 3.62, .86},
		{.47, 3.62, .86}, {.39, 3.49, .86}, {.41, 3.06, .86},
		{.53, 2.92, .86}, {.35, 1.55, .98}, {.50, .69, 1.04},
		{1.08, .40, 1.04}, {2.85, .39, .98}, {3.41, .75, .92},
		{3.42, 1.44, .92}, {3.69, 1.44, .92}, {3.73, 1.87, .92},
		{3.63, 1.99, .92}, {3.44, 1.99, .92}, {3.45, 2.98, .86},
		{3.08, 3.38, .86}, {2.30, 3.38, .86},
	}
	goguryeoCurtain(m, wall, stone)

	// 안뜰보다 한 단 높은 지휘 누각. 낮은 뒤벽 위로 긴 용마루가 드러난다.
	m.Begin(1)
	m.SetMat(MatStone)
	batterBox(m, .65, .62, 2.91, 2.10, .08, .91, .12, stone.Scale(.90))
	f := rev57FortKit{m: m, wall: stone, mat: MatCut}
	f.stairs(1.38, 2.05, .66, .66, .08, .91, 7)
	roof := hallOf(c, func(r *eaRoofP) {
		r.o, r.pitch, r.lift, r.flare = .22, 1.02, .085, .025
		r.orn, r.ridgeH = ornNone, .058
		r.roof, r.rollSpacing = hexc(0x665754), .13
	})
	goguryeoPavilion(m, c, roof, .94, .87, 2.65, 1.78, .99, .73)

	// 개거식 문길. 두 석축 사이에 안으로 물린 판문을 달고 그 위에 문루를 건다.
	m.Begin(1)
	m.SetMat(MatStone)
	batterBox(m, 1.14, 2.91, 1.53, 3.59, .08, .79, .055, stone)
	batterBox(m, 2.22, 2.91, 2.61, 3.59, .08, .79, .055, stone)
	m.SetMat(MatPlank)
	wood := c.door
	for _, x := range []float64{1.47, 1.887} {
		m.Box(x, 3.06, .08, x+.396, 3.13, .84, wood.Scale(.82), wood)
		for _, z := range []float64{.26, .63} {
			m.Box(x+.012, 3.13, z, x+.384, 3.15, z+.045, c.lat, c.lat)
		}
	}
	m.Box(1.13, 2.92, .84, 2.62, 3.57, .96, c.col.Scale(.68), c.col)
	gateRoof := *roof
	gateRoof.o, gateRoof.pitch, gateRoof.roof = .21, .96, hexc(0x865748)
	goguryeoPavilion(m, c, &gateRoof, 1.19, 2.95, 2.56, 3.54, .96, .48)

	m.Begin(3)
	m.SetMat(MatCloth)
	m.Flag(3.52, 1.77, .08, 1.64, pc)
}

// 문루와 지휘 누각은 트인 기둥 칸, 가로 들보, 낮은 난간과 우진각 기와지붕으로 짓는다.
func goguryeoPavilion(m *Mesh, c *eaCiv, roof *eaRoofP, x0, y0, x1, y1, z, h float64) {
	top := z + h
	m.Begin(2)
	m.SetMat(MatPlank)
	m.Box(x0-.055, y0-.055, z, x1+.055, y1+.055, z+.075, c.col.Scale(.65), c.door)
	for _, y := range []float64{y0, y1} {
		for bay := 0; bay <= 3; bay++ {
			x := x0 + (x1-x0)*float64(bay)/3
			m.Rod(v3(x, y, z+.05), v3(x, y, top), .044, .039, 6, c.col)
			m.Box(x-.069, y-.085, top-.075, x+.069, y+.085, top-.035, c.col, c.beam2)
		}
		m.Box(x0-.065, y-.035, top-.045, x1+.065, y+.035, top+.035, c.col.Scale(.74), c.col)
		m.Box(x0, y-.016, z+.17, x1, y+.016, z+.205, c.col, c.col)
	}
	for _, x := range []float64{x0, x1} {
		m.Box(x-.033, y0-.08, top-.045, x+.033, y1+.08, top+.035, c.col.Scale(.74), c.col)
		m.Box(x-.016, y0, z+.17, x+.016, y1, z+.205, c.col, c.col)
	}
	m.Begin(3)
	eaRoof(m, roof, x0, y0, x1, y1, top+.035)
}

// 꼭짓점 Z는 벽 위 통로 높이다. 모서리의 안팎 윤곽을 이웃 면과 공유해
// 벽이 꺾이는 치성에서도 석축·통로·낮은 여장이 끊기지 않는다.
func goguryeoCurtain(m *Mesh, path []V3, stone RGB) {
	defer m.primBegin().primEnd()
	const foot = .08
	edgeNormal := func(a, b V3) V3 { return v3(b.Y-a.Y, a.X-b.X, 0).Norm() }
	normals := make([]V3, len(path))
	for i, p := range path {
		switch i {
		case 0:
			normals[i] = edgeNormal(p, path[i+1])
		case len(path) - 1:
			normals[i] = edgeNormal(path[i-1], p)
		default:
			a, b := edgeNormal(path[i-1], p), edgeNormal(p, path[i+1])
			normals[i] = a.Add(b).Mul(1 / (1 + a.Dot(b)))
		}
	}
	point := func(i int, offset, z float64) V3 {
		p := path[i].Add(normals[i].Mul(offset))
		p.Z = z
		return p
	}
	m.Begin(1)
	joint := stone.Scale(.69)
	for i := 0; i+1 < len(path); i++ {
		j := i + 1
		hi, hj := path[i].Z, path[j].Z
		outerA, outerB := point(i, .18, foot), point(j, .18, foot)
		capA, capB := point(i, .045, hi), point(j, .045, hj)
		innerA, innerB := point(i, -.24, hi), point(j, -.24, hj)
		m.SetMat(MatStone)
		m.Face(joint, outerA, outerB, capB, capA)
		m.Face(stone.Scale(.89), point(j, -.29, foot), point(i, -.29, foot), innerA, innerB)
		m.Face(stone, innerA, capA, capB, innerB)
		if i == 0 {
			m.Face(stone, outerA, capA, innerA, point(i, -.29, foot))
		}
		if j == len(path)-1 {
			m.Face(stone, outerB, point(j, -.29, foot), innerB, capB)
		}
		// 바깥면에만 줄을 엇물려 쌓는다. 줄눈 뒤에 연속된 면이 있어 틈이 비치지 않는다.
		length := math.Hypot(path[j].X-path[i].X, path[j].Y-path[i].Y)
		count := math.Max(1, math.Round(length/.32))
		faceNormal := edgeNormal(path[i], path[j]).Mul(.009)
		onWall := func(u, t float64) V3 {
			return lerp3(lerp3(outerA, capA, t), lerp3(outerB, capB, t), u).Add(faceNormal)
		}
		m.SetMat(MatCut)
		for row := 0; row < 5; row++ {
			shift := float64(row%2) * .5
			for col := 0; float64(col)-shift < count; col++ {
				u := math.Max(0, (float64(col)-shift)/count) + .005/length
				v := math.Min(1, (float64(col+1)-shift)/count) - .005/length
				lo, hi := float64(row)/5+.009, float64(row+1)/5-.009
				shade := .9 + .035*float64((row*7+col*3+i)%6)
				m.Face(stone.Scale(shade), onWall(u, lo), onWall(v, lo), onWall(v, hi), onWall(u, hi))
			}
		}
		// 통로의 바깥쪽에 넓고 낮은 가림벽을 놓는다.
		up := v3(0, 0, .145)
		backA, backB := point(i, -.065, hi), point(j, -.065, hj)
		m.Face(stone, capA, capB, capB.Add(up), capA.Add(up))
		m.Face(stone.Scale(.83), backB, backA, backA.Add(up), backB.Add(up))
		m.Face(stone.Scale(1.1), capA.Add(up), capB.Add(up), backB.Add(up), backA.Add(up))
		if i == 0 {
			m.Face(stone, capA, capA.Add(up), backA.Add(up), backA)
		}
		if j == len(path)-1 {
			m.Face(stone, capB, backB, backB.Add(up), capB.Add(up))
		}
	}
}
